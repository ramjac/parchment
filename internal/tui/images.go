package tui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/imageedit"
	"github.com/ramjac/parchment/internal/tui/termimg"
)

type imagePrompt int

const (
	imageBrowse imagePrompt = iota
	imageCrop
	imageResize
	imageSaveAs
	imageConfirmSave
	imageConfirmQuit
)

type imageEditedMsg struct {
	seq uint64
	img *imageedit.Image
	err error
}

type imagePreparedMsg struct {
	seq     uint64
	img     *imageedit.Image
	target  *imageedit.SaveTarget
	confirm bool
	err     error
}

type imageSavedMsg struct {
	seq uint64
	img *imageedit.Image
	err error
}

type imagePreviewMsg struct {
	seq      uint64
	output   string
	rows     int
	graphics bool
}

type imageModel struct {
	service   *imageedit.Service
	session   *imageedit.Session
	theme     Theme
	width     int
	height    int
	prompt    imagePrompt
	fields    []textinput.Model
	focus     int
	status    string
	err       string
	errField  int
	onButtons bool
	btnFocus  int
	confirm   confirmFocus
	pending   bool
	activity  activity
	seq       uint64
	quitting  bool

	newOperationContext func() (context.Context, context.CancelFunc)
	cancelOperation     context.CancelFunc
	cancelPreview       context.CancelFunc
	renderSeq           uint64
	frame               uint64
	protocol            termimg.GraphicsProtocol
	graphicsUsed        bool
	helpState           helpOverlay
	preview             string
	previewRows         int
	previewGraphics     bool
	prepared            imagePreparedMsg
}

func newImageModel(service *imageedit.Service, img *imageedit.Image, theme Theme, undoLimit int) *imageModel {
	return &imageModel{
		service: service, session: imageedit.NewSession(img, undoLimit), theme: theme,
		activity: newActivity(),
		protocol: termimg.DetectProtocol(),
		newOperationContext: func() (context.Context, context.CancelFunc) {
			return context.WithCancel(context.Background())
		},
	}
}

func (m *imageModel) Init() tea.Cmd { return m.renderPreview() }

func (m *imageModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case activityTickMsg:
		return m, m.activity.update(msg)
	case tea.WindowSizeMsg:
		if m.width == msg.Width && m.height == msg.Height {
			return m, nil
		}
		m.width, m.height = msg.Width, msg.Height
		for i := range m.fields {
			m.fields[i].SetWidth(m.imageFieldWidth(i, m.prompt))
		}
		return m, m.renderPreview()
	case imagePreviewMsg:
		if msg.seq == m.renderSeq {
			m.preview, m.previewRows = msg.output, msg.rows
			m.previewGraphics = msg.graphics
			m.frame++
			if msg.graphics {
				m.graphicsUsed = true
			}
		}
		return m, nil
	case imageEditedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			m.err = ""
			if errors.Is(msg.err, context.Canceled) {
				return m, m.activity.info("Cancelled")
			}
			m.activity.fail(msg.err.Error())
			return m, nil
		}
		changed := m.session.Apply(msg.img)
		text := "Image unchanged"
		if changed {
			text = "Edited image"
			if !m.session.CanUndo() {
				text += "; undo unavailable (history memory limit)"
			}
		}
		return m, tea.Batch(m.activity.succeed(text), m.closePrompt())
	case imagePreparedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			m.err = ""
			m.activity.fail(msg.err.Error())
			return m, nil
		}
		m.prepared = msg
		if msg.confirm {
			m.activity.finish()
			m.prompt, m.fields = imageConfirmSave, nil
			m.confirm.reset()
			return m, m.renderPreview()
		}
		return m, m.save()
	case imageSavedMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.finishOperation()
		if msg.err != nil {
			m.err = ""
			m.activity.fail(msg.err.Error())
			// A new attempt must prepare a fresh target and ask again.
			m.prepared = imagePreparedMsg{}
			if m.prompt == imageConfirmSave {
				return m, m.closePrompt()
			}
			return m, nil
		}
		m.session.Saved(msg.img)
		m.status = ""
		m.prepared = imagePreparedMsg{}
		return m, tea.Batch(m.activity.succeed("Saved "+msg.img.Path()), m.closePrompt())
	case tea.KeyPressMsg:
		return m, m.updateKey(msg)
	case mouseEvent:
		return m, m.updateMouse(msg)
	}
	if m.helpState.open {
		if msg, ok := message.(mouseEvent); ok && m.helpState.handleWheel(msg) {
			_, defs := m.imageBindings()
			m.helpState.clampScroll(len(defs), m.height)
		}
		return m, nil
	}
	if len(m.fields) > 0 && !m.pending {
		var cmd tea.Cmd
		m.fields[m.focus], cmd = m.fields[m.focus].Update(message)
		return m, cmd
	}
	return m, nil
}

func compactCropFor(prompt imagePrompt, height int) bool {
	return prompt == imageCrop && height < 13
}

func (m *imageModel) compactCrop() bool {
	return compactCropFor(m.prompt, m.height)
}

func (m *imageModel) formMetadataVisible(lines []string) bool {
	return len(lines)+1 <= max(m.height-5, 1)
}

// fieldLineOffset returns a field's offset within formLines, mirroring the
// error-line insertion and compact X/Y sharing used by formLines.
func (m *imageModel) fieldLineOffset(index int) (int, bool) {
	hasErr := m.errField >= 0 && m.err != ""
	switch m.prompt {
	case imageCrop:
		if m.compactCrop() {
			if index < 0 || index > 3 {
				return 0, false
			}
			offset := []int{0, 0, 1, 2}[index]
			if hasErr {
				at := 1
				if m.errField >= 2 {
					at = m.errField
				}
				if offset >= at {
					offset++
				}
			}
			return offset, true
		}
		offset := index + 1
		if hasErr && index > m.errField {
			offset++
		}
		return offset, true
	case imageResize:
		offset := index + 1
		if hasErr && index > m.errField {
			offset++
		}
		return offset, true
	case imageSaveAs:
		if index == 0 {
			return 1, true
		}
	}
	return 0, false
}

func (m *imageModel) updateMouse(msg mouseEvent) tea.Cmd {
	if msg.Action != mousePress || msg.Button != mouseLeft || m.width < 40 || m.height < 10 {
		return nil
	}
	lines := m.formLines()
	if len(lines) == 0 {
		return nil
	}
	formStart := 3
	if m.formMetadataVisible(lines) {
		formStart++
	}
	buttonRow := formStart + len(lines) - 1
	if msg.Y == buttonRow {
		switch m.prompt {
		case imageConfirmSave, imageConfirmQuit:
			labels := []string{"Cancel", "Replace"}
			if m.prompt == imageConfirmQuit {
				labels[1] = "Discard"
			}
			if action, ok := buttonHitAt(msg.X, msg.Y, buttonRow, labels, []string{"cancel", "confirm"}, m.confirm.focus, m.theme); ok {
				if action == "confirm" {
					if m.prompt == imageConfirmQuit {
						return m.quit()
					}
					return m.save()
				}
				m.prepared = imagePreparedMsg{}
				return m.closePrompt()
			}
			return nil
		default:
			if len(m.fields) == 0 {
				return nil
			}
			hitX := msg.X
			if m.onButtons {
				hitX = msg.X - 2
			}
			if action, ok := buttonHitAt(hitX, msg.Y, buttonRow, []string{"Cancel", "Apply"}, []string{"cancel", "apply"}, m.btnFocus, m.theme); ok {
				m.onButtons = true
				if action == "apply" {
					m.btnFocus = 1
					return m.submit()
				}
				m.btnFocus = 0
				m.err = ""
				return m.closePrompt()
			}
			return nil
		}
	}
	if len(m.fields) == 0 {
		return nil
	}
	if m.compactCrop() {
		if offset, ok := m.fieldLineOffset(0); ok && msg.Y == formStart+offset {
			focus := 0
			if yStart := strings.Index(ansi.Strip(lines[offset]), "  Y: "); yStart >= 0 && msg.X >= 2+yStart+len("  Y: ") {
				focus = 1
			}
			m.onButtons = false
			m.focus = focus
			return m.fields[focus].Focus()
		}
	}
	for i := range m.fields {
		if offset, ok := m.fieldLineOffset(i); ok && msg.Y == formStart+offset {
			m.onButtons = false
			m.focus = i
			return m.fields[i].Focus()
		}
	}
	return nil
}

func (m *imageModel) updateKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	wasOpen := m.helpState.open
	if m.helpState.handleKey(msg, m.prompt == imageBrowse && len(m.fields) == 0) {
		_, defs := m.imageBindings()
		m.helpState.clampScroll(len(defs), m.height)
		if m.helpState.open != wasOpen {
			m.frame++
		}
		return nil
	}
	if m.pending {
		if key == "ctrl+c" && m.cancelOperation != nil {
			m.cancelOperation()
			m.status = "Cancelling operation"
		}
		return nil
	}
	if (m.width < 40 || m.height < 10) && m.prompt != imageBrowse && m.prompt != imageConfirmQuit {
		if key == "esc" || key == "ctrl+c" {
			m.prepared = imagePreparedMsg{}
			return m.closePrompt()
		}
		return nil
	}
	if m.prompt == imageConfirmSave || m.prompt == imageConfirmQuit {
		if action, handled := m.confirm.handleKey(key); handled {
			if action == 1 {
				if m.prompt == imageConfirmQuit {
					return m.quit()
				}
				return m.save()
			}
			m.prepared = imagePreparedMsg{}
			return m.closePrompt()
		}
		return nil
	}
	if len(m.fields) > 0 {
		if m.onButtons {
			switch key {
			case "left", "up":
				m.btnFocus = 0
			case "right", "down":
				m.btnFocus = 1
			case "shift+tab":
				m.onButtons = false
				return m.fields[m.focus].Focus()
			case "tab":
				if m.btnFocus == 1 {
					m.btnFocus = 0
				} else {
					m.onButtons = false
					m.focus = 0
					return m.fields[0].Focus()
				}
				return nil
			case "enter", "space", " ":
				if m.btnFocus == 1 {
					return m.submit()
				}
				m.err = ""
				return m.closePrompt()
			case "esc", "ctrl+c":
				m.err = ""
				return m.closePrompt()
			}
			return nil
		}
		if id, ok := matchHelpID(msg, imageFormBindings()); ok {
			switch id {
			case "cancel":
				m.err = ""
				return m.closePrompt()
			case "fieldNext":
				if m.focus == len(m.fields)-1 {
					m.fields[m.focus].Blur()
					m.onButtons, m.btnFocus = true, 1
					return nil
				}
				m.fields[m.focus].Blur()
				m.focus++
				return m.fields[m.focus].Focus()
			case "fieldPrev":
				m.fields[m.focus].Blur()
				m.focus = (m.focus + len(m.fields) - 1) % len(m.fields)
				return m.fields[m.focus].Focus()
			case "submit":
				return m.submit()
			}
			return nil
		}
		var cmd tea.Cmd
		m.fields[m.focus], cmd = m.fields[m.focus].Update(msg)
		return cmd
	}
	if _, ok := matchHelpID(msg, filterHelp(imageBrowseBindings(), "quit")); ok {
		if m.session.Dirty() {
			m.prompt = imageConfirmQuit
			m.confirm.reset()
			return m.renderPreview()
		}
		return m.quit()
	}
	if m.width < 40 || m.height < 10 {
		return nil
	}
	m.err = ""
	if id, ok := matchHelpID(msg, imageBrowseBindings()); ok {
		switch id {
		case "crop":
			b := m.session.Image().Bounds()
			return m.openForm(imageCrop, "0", "0", strconv.Itoa(b.Dx()), strconv.Itoa(b.Dy()))
		case "resize":
			return m.openForm(imageResize, "", "")
		case "saveAs":
			return m.openForm(imageSaveAs, "")
		case "save":
			if !m.session.Dirty() {
				m.status = "No unsaved changes"
				return nil
			}
			return m.prepareSave("", true)
		case "undo", "redo":
			var err error
			if id == "undo" {
				err = m.session.Undo()
				m.status = "Undid image edit"
			} else {
				err = m.session.Redo()
				m.status = "Redid image edit"
			}
			if err != nil {
				m.err = err.Error()
				return nil
			}
			return m.renderPreview()
		}
	}
	return nil
}

func (m *imageModel) imageFieldWidth(index int, prompt imagePrompt) int {
	if compactCropFor(prompt, m.height) && index < 2 {
		return max(1, (m.width-4-8)/2)
	}
	return max(1, m.width-18)
}

func (m *imageModel) openForm(prompt imagePrompt, values ...string) tea.Cmd {
	m.prompt, m.focus, m.err = prompt, 0, ""
	m.errField, m.onButtons, m.btnFocus = -1, false, 1
	m.fields = make([]textinput.Model, len(values))
	for i, value := range values {
		field := textinput.New()
		field.Prompt = ""
		field.CharLimit = 12
		if prompt == imageSaveAs {
			field.CharLimit = 64 << 10
			field.Placeholder = "output.png or output.jpg"
		}
		field.SetWidth(m.imageFieldWidth(i, prompt))
		setTextInputStyles(&field, m.theme.Chrome, m.theme.Image)
		styles := field.Styles()
		styles.Cursor.Color = m.theme.Accent.GetForeground()
		field.SetStyles(styles)
		field.Blur()
		field.SetValue(value)
		m.fields[i] = field
	}
	return tea.Batch(m.fields[0].Focus(), m.renderPreview())
}

func (m *imageModel) closePrompt() tea.Cmd {
	m.prompt, m.fields, m.focus = imageBrowse, nil, 0
	m.errField, m.onButtons = -1, false
	return m.renderPreview()
}

func (m *imageModel) submit() tea.Cmd {
	m.err, m.errField, m.onButtons = "", -1, false
	if m.prompt == imageSaveAs {
		path := m.fields[0].Value()
		if strings.TrimSpace(path) == "" {
			m.err, m.errField, m.focus = "An output path is required", 0, 0
			return m.fields[0].Focus()
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			m.err, m.errField, m.focus = err.Error(), 0, 0
			return m.fields[0].Focus()
		}
		return m.prepareSave(abs, false)
	}
	labels := []string{"X", "Y", "Width", "Height"}
	values := make([]int, len(m.fields))
	for i, field := range m.fields {
		text := strings.TrimSpace(field.Value())
		if text == "" && m.prompt == imageResize {
			continue
		}
		value, err := strconv.Atoi(text)
		if err != nil || value < 0 || (value == 0 && (m.prompt == imageResize || i >= 2)) {
			m.err, m.errField = labels[i]+" must be a whole number"+func() string {
				if m.prompt == imageResize || i >= 2 {
					return " greater than 0"
				}
				return " of 0 or more"
			}(), i
			m.focus = i
			return m.fields[i].Focus()
		}
		values[i] = value
	}
	if m.prompt == imageResize && values[0] == 0 && values[1] == 0 {
		m.err, m.errField = "Enter width or height; leave the other blank to preserve proportions", 0
		m.focus = 0
		return m.fields[0].Focus()
	}
	img, prompt := m.session.Image(), m.prompt
	ctx, seq := m.startOperation()
	tick := m.activity.start("Processing image…", "Ctrl+C cancels")
	op := func() tea.Msg {
		if err := ctx.Err(); err != nil {
			return imageEditedMsg{seq: seq, err: err}
		}
		var result *imageedit.Image
		var err error
		if prompt == imageCrop {
			result, err = img.Crop(values[0], values[1], values[2], values[3])
		} else {
			result, err = img.Resize(values[0], values[1])
		}
		if err == nil {
			err = ctx.Err()
		}
		return imageEditedMsg{seq: seq, img: result, err: err}
	}
	return tea.Batch(op, tick)
}

func (m *imageModel) startOperation() (context.Context, uint64) {
	if m.cancelOperation != nil {
		m.cancelOperation()
	}
	ctx, cancel := m.newOperationContext()
	m.cancelOperation, m.pending = cancel, true
	m.seq++
	return ctx, m.seq
}

func (m *imageModel) finishOperation() {
	if m.cancelOperation != nil {
		m.cancelOperation()
		m.cancelOperation = nil
	}
	m.pending = false
}

func (m *imageModel) prepareSave(path string, inPlace bool) tea.Cmd {
	img, service := m.session.SavingImage(), m.service
	ctx, seq := m.startOperation()
	tick := m.activity.start("Preparing save…", "Ctrl+C cancels")
	op := func() tea.Msg {
		target, err := service.PrepareSave(ctx, img, path, inPlace, false)
		confirm := inPlace
		if !inPlace && errors.Is(err, fs.ErrExist) {
			confirm = true
			target, err = service.PrepareSave(ctx, img, path, false, true)
		}
		return imagePreparedMsg{seq: seq, img: img, target: target, confirm: confirm, err: err}
	}
	return tea.Batch(op, tick)
}

func (m *imageModel) save() tea.Cmd {
	prepared, service := m.prepared, m.service
	ctx, seq := m.startOperation()
	tick := m.activity.start("Saving image…", "Ctrl+C cancels")
	op := func() tea.Msg {
		img, err := service.SaveRebased(ctx, prepared.img, prepared.target)
		return imageSavedMsg{seq: seq, img: img, err: err}
	}
	return tea.Batch(op, tick)
}

func (m *imageModel) quit() tea.Cmd {
	m.quitting = true
	if m.cancelPreview != nil {
		m.cancelPreview()
	}
	m.frame++
	return tea.Quit
}

func (m *imageModel) formLines() []string {
	buttons, _ := renderButtons([]string{"Cancel", "Apply"}, []string{"cancel", "apply"}, m.btnFocus, m.theme)
	if m.onButtons {
		buttons = "▸ " + buttons
	}
	switch m.prompt {
	case imageCrop:
		lines := []string{"Crop (oriented pixels)",
			"X: " + m.fields[0].View(), "Y: " + m.fields[1].View(),
			"Width: " + m.fields[2].View(), "Height: " + m.fields[3].View(), buttons}
		if m.errField >= 0 && m.err != "" {
			lines = append(lines[:m.errField+2], append([]string{fieldErrorLine(m.err, m.theme)}, lines[m.errField+2:]...)...)
		}
		if m.compactCrop() {
			compact := []string{"X: " + m.fields[0].View() + "  Y: " + m.fields[1].View(),
				"Width: " + m.fields[2].View(), "Height: " + m.fields[3].View(), buttons}
			if m.errField >= 0 && m.err != "" {
				at := 1
				if m.errField >= 2 {
					at = m.errField
				}
				compact = append(compact[:at], append([]string{fieldErrorLine(m.err, m.theme)}, compact[at:]...)...)
			}
			return compact
		}
		return lines
	case imageResize:
		lines := []string{"Resize: blank dimension keeps ratio; both set exact size",
			"Width: " + m.fields[0].View(), "Height: " + m.fields[1].View(), buttons}
		if m.errField >= 0 && m.err != "" {
			lines = append(lines[:m.errField+2], append([]string{fieldErrorLine(m.err, m.theme)}, lines[m.errField+2:]...)...)
		}
		return lines
	case imageSaveAs:
		lines := []string{"Save as: .png / .jpg / .jpeg", m.fields[0].View(), buttons}
		if m.errField >= 0 && m.err != "" {
			lines = append(lines[:2], append([]string{fieldErrorLine(m.err, m.theme)}, lines[2:]...)...)
		}
		return lines
	case imageConfirmSave:
		confirmLine, _ := renderButtons([]string{"Cancel", "Replace"}, []string{"cancel", "confirm"}, m.confirm.focus, m.theme)
		return []string{"Replace image?", sanitizeTerminalLine(m.prepared.target.Path()), confirmLine}
	case imageConfirmQuit:
		confirmLine, _ := renderButtons([]string{"Cancel", "Discard"}, []string{"cancel", "confirm"}, m.confirm.focus, m.theme)
		return []string{"Discard unsaved image edits and quit?", confirmLine}
	}
	return nil
}

func (m *imageModel) previewSize() (int, int) {
	if m.width < 40 || m.height < 10 || m.quitting {
		return 0, 0
	}
	return max(0, m.width-4), max(0, m.height-6-len(m.formLines()))
}

func (m *imageModel) renderPreview() tea.Cmd {
	if m.cancelPreview != nil {
		m.cancelPreview()
	}
	m.renderSeq++
	m.frame++
	m.preview, m.previewRows = "", 0
	cols, rows := m.previewSize()
	if cols == 0 || rows == 0 {
		return nil
	}
	ctx, cancel := m.newOperationContext()
	m.cancelPreview = cancel
	img, seq, protocol := m.session.Image(), m.renderSeq, m.protocol
	return func() tea.Msg {
		if ctx.Err() != nil {
			return imagePreviewMsg{seq: seq}
		}
		// Avoid transmitting a full-resolution PNG for a small terminal preview.
		preview := img
		b := img.Bounds()
		pw, ph := min(cols, imageedit.MaxDimension/8)*8, min(rows, imageedit.MaxDimension/16)*16
		if protocol != termimg.ProtocolNone && (b.Dx() > pw || b.Dy() > ph) {
			var err error
			if int64(b.Dx())*int64(ph) > int64(b.Dy())*int64(pw) {
				preview, err = img.Resize(pw, 0)
			} else {
				preview, err = img.Resize(0, ph)
			}
			if err != nil {
				return imagePreviewMsg{seq: seq}
			}
		}
		output, height := termimg.RenderPixels(preview, cols, rows, protocol)
		if ctx.Err() != nil {
			return imagePreviewMsg{seq: seq}
		}
		graphics := protocol != termimg.ProtocolNone &&
			(strings.Contains(output, "\x1b_G") || strings.Contains(output, "\x1b]1337;") ||
				strings.Contains(output, "\x1bP"))
		if !graphics {
			output = strings.TrimSuffix(strings.TrimPrefix(output, "\x1b[s"), "\x1b[u")
		}
		return imagePreviewMsg{seq: seq, output: output, rows: height, graphics: graphics}
	}
}

func (m *imageModel) View() tea.View {
	return tea.NewView(m.viewContent())
}

func (m *imageModel) viewContent() string {
	clear := ""
	if m.graphicsUsed && m.protocol == termimg.ProtocolKitty {
		clear = termimg.ClearKittyPlacements()
	}
	if m.width < 40 || m.height < 10 {
		message := "Terminal too small (40x10). Resize; q quits."
		if m.prompt == imageConfirmQuit {
			message = "Discard edits? [y/N]"
		}
		lines := []string{message}
		if m.session.Dirty() {
			lines = append(lines, "Unsaved image edits")
		}
		if m.err != "" {
			lines = append(lines, "Error: "+sanitizeTerminalLine(m.err))
		}
		if view := m.activity.View(); view != "" {
			lines = append(lines, sanitizeTerminalLine(view))
		}
		for i := range lines {
			lines[i] = ansi.Truncate(lines[i], max(m.width, 0), "")
		}
		view := strings.Join(lines[:min(len(lines), max(m.height, 0))], "\n")
		if m.graphicsUsed {
			view = repaintImageFrame(view, m.frame)
		}
		return clear + view
	}
	img := m.session.SavingImage()
	b := m.session.Image().Bounds()
	header := m.theme.Chrome.Render(ansi.Truncate("parchment image  "+sanitizeTerminalLine(img.Path()), m.width, "..."))
	spec := focusedFrame(frameTitle(img.Path()), unsavedState(m.session.Dirty()), fmt.Sprintf("%dx%d", b.Dx(), b.Dy()))
	if m.helpState.open {
		title, defs := m.imageBindings()
		view := chromeLayout(m.width, m.height, header, m.imageStrip(), m.helpState.view(defs, title, m.width, m.height, m.theme), m.theme.Muted.Render(ansi.Truncate(sanitizeTerminalLine(m.status), m.width, "...")), "", spec, m.theme)
		if m.graphicsUsed {
			view = repaintImageFrame(view, m.frame)
		}
		return clear + view
	}
	help := m.imageStrip()
	forms := m.formLines()
	showMetadata := m.formMetadataVisible(forms)
	content := []string{}
	if showMetadata {
		metadata := fmt.Sprintf("%s  saved file: %d bytes", strings.ToUpper(img.Format()), img.FileSize())
		content = append(content, m.theme.Image.Render(ansi.Truncate(metadata, m.width-4, "...")))
	}
	for _, line := range forms {
		content = append(content, ansi.Truncate(line, m.width-4, "..."))
	}
	if m.quitting {
		content = nil
	} else if !m.previewGraphics {
		if m.preview != "" {
			content = append(content, m.preview)
		}
	}
	status := m.activity.View()
	if m.pending && m.status == "Cancelling operation" {
		status = m.status
	} else if status == "" {
		status = m.status
	}
	if status == "" {
		status = "Ready"
	}
	status = sanitizeTerminalLine(status)
	if m.err != "" {
		status = "Error: " + sanitizeTerminalLine(m.err)
	}
	undo, redo := "undo unavailable", "redo unavailable"
	if m.session.CanUndo() {
		undo = "undo available"
	}
	if m.session.CanRedo() {
		redo = "redo available"
	}
	status += "  |  " + undo + "  |  " + redo
	status = ansi.Truncate(status, m.width, "...")
	if m.err != "" {
		status = m.theme.Error.Render(status)
	} else {
		status = m.theme.Muted.Render(status)
	}
	view := chromeLayout(m.width, m.height, header, help, strings.Join(content, "\n"), status, "", spec, m.theme)
	if m.previewGraphics && m.preview != "" && !m.quitting {
		lines := strings.Split(view, "\n")
		top := 3 + len(forms)
		if showMetadata {
			top++
		}
		last := top + m.previewRows - 1
		if last < len(lines)-2 && m.previewRows > 0 {
			payload := strings.TrimSuffix(strings.TrimPrefix(m.preview, "\x1b[s"), "\x1b[u")
			// All covered background rows must precede the graphical paint.
			position := "\x1b[s\r"
			if m.previewRows > 1 {
				position += fmt.Sprintf("\x1b[%dA", m.previewRows-1)
			}
			lines[last] += position + "\x1b[2C" + payload + "\x1b[u"
		}
		view = strings.Join(lines, "\n")
	}
	if m.graphicsUsed {
		view = repaintImageFrame(view, m.frame)
	}
	return clear + view
}
