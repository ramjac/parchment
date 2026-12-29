package tui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

const (
	activityTickInterval = 100 * time.Millisecond
	activitySuccessTTL   = 3 * time.Second
	activityInfoTTL      = 3 * time.Second
)

type activityKind int

const (
	activityIdle activityKind = iota
	activitySuccess
	activityError
	activityInfo
)

// activityTickMsg advances the shared indicator and expires transient
// notifications. At carries the tick time so tests can control expiry
// explicitly instead of depending on wall-clock sleeps.
type activityTickMsg struct {
	generation uint64
	at         time.Time
}

// activity is the one shared feedback component for long-running
// typed-result operations. Indeterminate work uses bubbles/spinner;
// bubbles/progress is rendered statelessly via ViewAs only when a
// determinate fraction is explicitly supplied, since most operations
// (open, save, PDF export, reader render/search, chart previews, image
// processing) have no honest fraction. Success and info notifications
// self-dismiss after their TTL; errors persist until replaced or dismissed.
type activity struct {
	spinner       spinner.Model
	progress      progress.Model
	busy          bool
	label         string
	cancelHint    string
	kind          activityKind
	text          string
	expiresAt     time.Time
	generation    uint64
	owner         string
	hasProgress   bool
	progressValue float64
	now           func() time.Time
}

func newActivity() activity {
	return activity{
		spinner:  spinner.New(spinner.WithSpinner(spinner.Line)),
		progress: progress.New(progress.WithWidth(20), progress.WithoutPercentage()),
		now:      time.Now,
	}
}

func (a *activity) ensure() {
	if len(a.spinner.Spinner.Frames) == 0 {
		a.spinner = spinner.New(spinner.WithSpinner(spinner.Line))
	}
	if a.progress.Width() == 0 {
		a.progress = progress.New(progress.WithWidth(20), progress.WithoutPercentage())
	}
	if a.now == nil {
		a.now = time.Now
	}
}

func (a *activity) tickCmd() tea.Cmd {
	generation := a.generation
	return tea.Tick(activityTickInterval, func(at time.Time) tea.Msg {
		return activityTickMsg{generation: generation, at: at}
	})
}

func (a *activity) start(label, cancelHint string) tea.Cmd {
	return a.startOwned("", label, cancelHint)
}

func (a *activity) startOwned(owner, label, cancelHint string) tea.Cmd {
	a.ensure()
	a.generation++
	a.busy = true
	a.owner = owner
	a.label = label
	a.cancelHint = cancelHint
	a.kind = activityIdle
	a.text = ""
	a.hasProgress = false
	return a.tickCmd()
}

func (a *activity) setProgress(frac float64) {
	if !a.busy {
		return
	}
	a.hasProgress = true
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	a.progressValue = frac
}

func (a *activity) finish() {
	if !a.busy {
		return
	}
	a.generation++
	a.busy = false
	a.owner = ""
	a.label = ""
	a.cancelHint = ""
	a.hasProgress = false
}

// finishOwned clears busy state only when the current operation belongs to
// owner, so a late result cannot stop newer foreground work.
func (a *activity) finishOwned(owner string) {
	if a.busy && a.owner == owner {
		a.finish()
	}
}

func (a *activity) notify(kind activityKind, text string, ttl time.Duration) tea.Cmd {
	a.ensure()
	a.finish()
	a.generation++
	a.owner = ""
	a.kind = kind
	a.text = text
	if ttl > 0 {
		now := a.now
		if now == nil {
			now = time.Now
		}
		a.expiresAt = now().Add(ttl)
	}
	if kind == activitySuccess || kind == activityInfo {
		return a.tickCmd()
	}
	return nil
}

func (a *activity) succeed(text string) tea.Cmd {
	return a.notify(activitySuccess, text, activitySuccessTTL)
}
func (a *activity) info(text string) tea.Cmd { return a.notify(activityInfo, text, activityInfoTTL) }

// fail records a persistent error; it is not dismissed by ticks.
func (a *activity) fail(text string) tea.Cmd { return a.notify(activityError, text, 0) }

func (a *activity) dismiss() {
	a.generation++
	a.kind = activityIdle
	a.text = ""
}

func (a *activity) update(msg tea.Msg) tea.Cmd {
	tick, ok := msg.(activityTickMsg)
	if !ok || tick.generation != a.generation {
		return nil
	}
	at := tick.at
	if at.IsZero() {
		at = time.Now()
	}
	if a.busy {
		a.spinner, _ = a.spinner.Update(a.spinner.Tick())
	}
	if (a.kind == activitySuccess || a.kind == activityInfo) && !at.Before(a.expiresAt) {
		a.kind = activityIdle
		a.text = ""
	}
	if a.busy || a.kind == activitySuccess || a.kind == activityInfo {
		return a.tickCmd()
	}
	return nil
}

func (a activity) active() bool {
	return a.busy || a.kind != activityIdle
}

func (a activity) View() string {
	if a.busy {
		var b strings.Builder
		b.WriteString(a.spinner.View())
		b.WriteString(" ")
		b.WriteString(a.label)
		if a.hasProgress {
			b.WriteString(" ")
			b.WriteString(a.progress.ViewAs(a.progressValue))
		}
		if a.cancelHint != "" {
			b.WriteString(" · ")
			b.WriteString(a.cancelHint)
		}
		return b.String()
	}
	switch a.kind {
	case activitySuccess:
		return "✓ " + a.text
	case activityError:
		return "Error: " + a.text
	case activityInfo:
		return a.text
	}
	return ""
}
