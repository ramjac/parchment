package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/ramjac/parchment/internal/spreadsheet"
)

func addSheetsAndReload(t *testing.T, m *spreadsheetModel, service *spreadsheet.Service, path string, names ...string) {
	t.Helper()
	for _, name := range names {
		if _, err := service.AddSheet(context.Background(), path, name); err != nil {
			t.Fatal(err)
		}
	}
	driveSheet(t, m, sheetKey("r"))
	if !m.loaded {
		t.Fatalf("reload after adding sheets failed: %q", m.errMessage)
	}
}

func sheetTabLine(t *testing.T, m *spreadsheetModel) string {
	t.Helper()
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	if len(lines) < 3 {
		t.Fatalf("view too short for a tab row:\n%s", m.View().Content)
	}
	return lines[len(lines)-3]
}

func clickSheetTabHit(t *testing.T, m *spreadsheetModel, index int) {
	t.Helper()
	layout := m.computeSheetTabLayout(m.sheetTabStart)
	for _, hit := range layout.hits {
		if hit.index == index {
			m.Update(mouseEvent{X: hit.start + 2, Y: m.sheetTabRow(), Action: mousePress, Button: mouseLeft})
			return
		}
	}
	t.Fatalf("sheet %d not in tab layout %+v", index, layout)
}

func clickSheetTabChevron(t *testing.T, m *spreadsheetModel, next bool) {
	t.Helper()
	layout := m.computeSheetTabLayout(m.sheetTabStart)
	start := layout.prevStart
	if next {
		start = layout.nextStart
	}
	if start < 0 {
		t.Fatalf("no %s chevron in layout %+v", map[bool]string{true: "next", false: "prev"}[next], layout)
	}
	m.Update(mouseEvent{X: start + 2, Y: m.sheetTabRow(), Action: mousePress, Button: mouseLeft})
}

func TestSpreadsheetSheetTabsRenderAndKeyboardMouseAgree(t *testing.T) {
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "first"}}})
	addSheetsAndReload(t, m, service, path, "Beta", "Gamma")

	line := sheetTabLine(t, m)
	if !strings.Contains(line, "[ Sheet1 ]") || !strings.Contains(line, "  Beta  ") || !strings.Contains(line, "  Gamma  ") {
		t.Fatalf("tab row does not show all sheets with the active bracketed: %q", line)
	}

	clickSheetTabHit(t, m, 1)
	if m.sheet != 1 || !strings.Contains(sheetTabLine(t, m), "[ Beta ]") {
		t.Fatalf("mouse click did not select Beta: sheet=%d tab=%q", m.sheet, sheetTabLine(t, m))
	}
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.sheet != 2 || !strings.Contains(sheetTabLine(t, m), "[ Gamma ]") {
		t.Fatalf("Tab did not select Gamma: sheet=%d tab=%q", m.sheet, sheetTabLine(t, m))
	}
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if m.sheet != 1 {
		t.Fatalf("Shift+Tab expected sheet 1, got %d", m.sheet)
	}
	clickSheetTabHit(t, m, 0)
	if m.sheet != 0 {
		t.Fatalf("mouse click expected sheet 0, got %d", m.sheet)
	}
}

func TestSpreadsheetSheetTabsOverflowKeepsActiveVisible(t *testing.T) {
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "first"}}})
	addSheetsAndReload(t, m, service, path, "SecondQuarter", "ThirdQuarter", "FourthQuarter", "FifthQuarter")
	driveSheet(t, m, tea.WindowSizeMsg{Width: 40, Height: 20})

	line := sheetTabLine(t, m)
	if !strings.Contains(line, "[ Sheet1 ]") || !strings.Contains(line, ">") {
		t.Fatalf("overflow tab row should show the active tab and a next chevron: %q", line)
	}
	for want := 1; want <= 4; want++ {
		clickSheetTabChevron(t, m, true)
		if m.sheet != want {
			t.Fatalf("next chevron expected sheet %d, got %d", want, m.sheet)
		}
		if line := sheetTabLine(t, m); !strings.Contains(line, "[ "+m.book.Sheets[want].Name+" ]") {
			t.Fatalf("active tab %q not visible after chevron: %q", m.book.Sheets[want].Name, line)
		}
	}
	clickSheetTabChevron(t, m, false)
	if m.sheet != 3 {
		t.Fatalf("prev chevron expected sheet 3, got %d", m.sheet)
	}
	driveSheet(t, m, tea.WindowSizeMsg{Width: 30, Height: 20})
	if line := sheetTabLine(t, m); !strings.Contains(line, "[ FourthQuarter ]") {
		t.Fatalf("active tab lost on narrow resize: %q", line)
	}
}

func TestSpreadsheetSheetTabsTruncateLongNames(t *testing.T) {
	previous := terminalColorProfile
	terminalColorProfile = colorprofile.TrueColor
	t.Cleanup(func() { terminalColorProfile = previous })
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "first"}}})
	addSheetsAndReload(t, m, service, path, "Other")
	m.book.Sheets[0].Name = "AveryLongSheetName"
	driveSheet(t, m, tea.WindowSizeMsg{Width: 30, Height: 20})

	line := sheetTabLine(t, m)
	if !strings.Contains(line, "[ AveryLongSheetN… ]") || !strings.Contains(line, ">") {
		t.Fatalf("long active name should truncate with an overflow cue: %q", line)
	}
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if line := sheetTabLine(t, m); !strings.Contains(line, "[ Other ]") {
		t.Fatalf("active tab not identifiable after switching from a long name: %q", line)
	}
}

func TestSpreadsheetSheetTabSwitchPreservesBufferedEditWithoutSaving(t *testing.T) {
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{}}})
	addSheetsAndReload(t, m, service, path, "Second")

	driveSheet(t, m, sheetKey("enter"))
	driveSheet(t, m, sheetKey("buffered"))
	driveSheet(t, m, sheetKey("enter"))
	if !m.dirty() || len(m.bufferUndo) != 1 {
		t.Fatalf("staged edit should be buffered and dirty: dirty=%v undo=%d", m.dirty(), len(m.bufferUndo))
	}

	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.sheet != 1 || !m.dirty() || len(m.bufferUndo) != 1 ||
		m.book.Sheets[0].Rows[0][0].Value != "buffered" {
		t.Fatalf("keyboard switch lost the buffered edit: sheet=%d dirty=%v undo=%d book=%#v",
			m.sheet, m.dirty(), len(m.bufferUndo), m.book.Sheets[0].Rows)
	}
	clickSheetTabHit(t, m, 0)
	if m.sheet != 0 || m.book.Sheets[0].Rows[0][0].Value != "buffered" {
		t.Fatalf("mouse switch lost the buffered edit: sheet=%d book=%#v", m.sheet, m.book.Sheets[0].Rows)
	}
	stored, err := service.Get(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Sheets[0].Rows[0][0].Value != "" {
		t.Fatalf("switching wrote the file: %#v", stored.Sheets[0].Rows)
	}
	driveSheet(t, m, sheetKey("u"))
	if got := m.cell(0, 0).Value; got != "" {
		t.Fatalf("undo after switching expected original, got %q", got)
	}
}

func TestSpreadsheetSheetTabClickWhileEditingKeepsBufferedInput(t *testing.T) {
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{}}})
	addSheetsAndReload(t, m, service, path, "Second")

	driveSheet(t, m, sheetKey("enter"))
	driveSheet(t, m, sheetKey("draft"))
	clickSheetTabHit(t, m, 1)
	if m.sheet != 0 || !m.editing || m.input.Value() != "draft" {
		t.Fatalf("tab click while editing switched or lost input: sheet=%d editing=%v input=%q",
			m.sheet, m.editing, m.input.Value())
	}
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.sheet != 0 || !m.editing || m.input.Value() != "draft" {
		t.Fatalf("Tab while editing switched or lost input: sheet=%d editing=%v input=%q",
			m.sheet, m.editing, m.input.Value())
	}
}

func TestSpreadsheetFindJumpActivatesSheetTab(t *testing.T) {
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "haystack"}}})
	addSheetsAndReload(t, m, service, path, "Second")

	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	driveSheet(t, m, sheetKey("enter"))
	driveSheet(t, m, sheetKey("needle"))
	driveSheet(t, m, sheetKey("enter"))
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.sheet != 0 {
		t.Fatalf("expected to be back on sheet 0, got %d", m.sheet)
	}
	m.searchSpreadsheet("needle")
	if m.sheet != 1 || m.row != 0 || m.column != 0 {
		t.Fatalf("Find jump expected sheet 1 at A1, got sheet=%d row=%d col=%d", m.sheet, m.row, m.column)
	}
	if line := sheetTabLine(t, m); !strings.Contains(line, "[ Second ]") {
		t.Fatalf("Find jump did not activate the Second tab: %q", line)
	}
}

func TestSpreadsheetDeleteSheetLeavesCorrectTabActive(t *testing.T) {
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "first"}}})
	addSheetsAndReload(t, m, service, path, "Second", "Third")

	clickSheetTabHit(t, m, 1)
	driveSheet(t, m, sheetKey("d"))
	driveSheet(t, m, sheetKey("s"))
	if len(m.book.Sheets) != 2 || m.sheet != 1 || m.book.Sheets[m.sheet].Name != "Third" {
		t.Fatalf("deleting the middle sheet should leave Third active: sheets=%#v active=%d",
			m.book.Sheets, m.sheet)
	}
	if line := sheetTabLine(t, m); !strings.Contains(line, "[ Third ]") || strings.Contains(line, "Second") {
		t.Fatalf("tab row after deletion: %q", line)
	}
	stored, err := service.Get(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Sheets) != 3 {
		t.Fatalf("deletion was persisted before Ctrl+S: %d sheets", len(stored.Sheets))
	}

	driveSheet(t, m, sheetKey("d"))
	driveSheet(t, m, sheetKey("s"))
	if len(m.book.Sheets) != 1 || m.sheet != 0 || m.book.Sheets[0].Name != "Sheet1" {
		t.Fatalf("deleting the last sheet should leave Sheet1 active: sheets=%#v active=%d", m.book.Sheets, m.sheet)
	}
	if line := sheetTabLine(t, m); !strings.Contains(line, "[ Sheet1 ]") {
		t.Fatalf("tab row after last deletion: %q", line)
	}
}

func TestSpreadsheetSheetTabSwitchResetsDoubleClickTracking(t *testing.T) {
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "first"}}})
	addSheetsAndReload(t, m, service, path, "Second")

	clickA1 := mouseEvent{X: m.rowHeaderWidth() + 3, Y: 4, Action: mousePress, Button: mouseLeft}
	m.Update(clickA1)
	if m.editing {
		t.Fatal("single click unexpectedly started editing")
	}
	clickSheetTabHit(t, m, 1)
	if m.sheet != 1 {
		t.Fatalf("tab click expected sheet 1, got %d", m.sheet)
	}
	m.Update(clickA1)
	if m.editing {
		t.Fatal("clicking A1 after a mouse sheet switch was treated as a double-click on the old sheet")
	}
	if m.sheet != 1 || m.row != 0 || m.column != 0 {
		t.Fatalf("second click should select A1 on sheet 1: sheet=%d row=%d col=%d", m.sheet, m.row, m.column)
	}
}

func TestSpreadsheetSheetTabsResetWindowWhenWidened(t *testing.T) {
	m, service, _, path := newSheetModel(t, [][]spreadsheet.Cell{{{Value: "first"}}})
	addSheetsAndReload(t, m, service, path, "Beta", "Gamma")
	driveSheet(t, m, tea.WindowSizeMsg{Width: 20, Height: 20})
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	driveSheet(t, m, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.sheet != 2 || m.sheetTabStart != 2 {
		t.Fatalf("narrow overflow should window to Gamma: sheet=%d start=%d", m.sheet, m.sheetTabStart)
	}
	driveSheet(t, m, tea.WindowSizeMsg{Width: 80, Height: 20})
	if m.sheetTabStart != 0 {
		t.Fatalf("widening to fit all tabs should reset the window start, got %d", m.sheetTabStart)
	}
	line := sheetTabLine(t, m)
	if !strings.Contains(line, "  Sheet1  ") || !strings.Contains(line, "  Beta  ") || !strings.Contains(line, "[ Gamma ]") {
		t.Fatalf("all tabs should render once they fit: %q", line)
	}
	clickSheetTabHit(t, m, 0)
	if m.sheet != 0 {
		t.Fatalf("Sheet1 should be reachable by mouse after widening, got sheet %d", m.sheet)
	}
}
