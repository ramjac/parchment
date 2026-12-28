package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// firstCmdMsg executes cmd and returns the first non-tick message, unwrapping
// tea.Batch results produced when a launcher also schedules activity ticks.
func firstCmdMsg(cmd tea.Cmd) tea.Msg {
	if cmd == nil {
		return nil
	}
	switch result := cmd().(type) {
	case tea.BatchMsg:
		for _, sub := range result {
			if msg := firstCmdMsg(sub); msg != nil {
				return msg
			}
		}
	case activityTickMsg:
		return nil
	default:
		return result
	}
	return nil
}

func tickAt(a *activity, at time.Time) {
	if cmd := a.update(activityTickMsg{generation: a.generation, at: at}); cmd != nil {
		// Rescheduling is expected while busy or transient; tests drive
		// ticks explicitly and discard the returned command.
		_ = cmd
	}
}

func TestActivityFastWorkShowsSuccessWithoutSpinner(t *testing.T) {
	a := newActivity()
	_ = a.start("Saving…", "Ctrl+C cancels")
	if !strings.Contains(a.View(), "Saving…") || !strings.Contains(a.View(), "Ctrl+C cancels") {
		t.Fatalf("busy view = %q", a.View())
	}
	_ = a.succeed("Saved")
	if a.busy || !strings.Contains(a.View(), "Saved") {
		t.Fatalf("fast success view = %q busy=%v", a.View(), a.busy)
	}
}

func TestActivityIdleAndStaleTicksAreNoOps(t *testing.T) {
	a := newActivity()
	if cmd := a.update(activityTickMsg{generation: 99, at: time.Now()}); cmd != nil {
		t.Fatal("stale tick scheduled work")
	}
	if a.active() {
		t.Fatal("idle tick activated activity")
	}
	_ = a.start("Opening…", "")
	gen := a.generation
	_ = a.update(activityTickMsg{generation: gen - 1, at: time.Now()})
	if a.spinner.View() != "|" {
		t.Fatalf("stale tick advanced spinner: %q", a.spinner.View())
	}
}

func TestActivitySpinnerAdvancesOnTicksAndStopsWhenFinished(t *testing.T) {
	a := newActivity()
	_ = a.start("Loading…", "Esc cancels")
	if !strings.Contains(a.View(), "Esc cancels") {
		t.Fatalf("cancel hint missing: %q", a.View())
	}
	tickAt(&a, time.Now())
	if a.spinner.View() == "|" {
		t.Fatal("tick did not advance spinner")
	}
	a.finish()
	if a.active() || a.View() != "" {
		t.Fatalf("finished activity view = %q active=%v", a.View(), a.active())
	}
}

func TestActivitySuccessSelfDismissesWithControlledTime(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a := newActivity()
	a.now = func() time.Time { return base }
	_ = a.succeed("Saved")
	tickAt(&a, base.Add(time.Second))
	if !strings.Contains(a.View(), "Saved") {
		t.Fatalf("success dismissed early: %q", a.View())
	}
	tickAt(&a, base.Add(activitySuccessTTL))
	if a.View() != "" {
		t.Fatalf("success did not self-dismiss: %q", a.View())
	}
}

func TestActivityFailureIsPersistent(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a := newActivity()
	a.now = func() time.Time { return base }
	_ = a.fail("save failed")
	for i := 0; i < 5; i++ {
		tickAt(&a, base.Add(time.Duration(i+1)*time.Second))
	}
	if !strings.Contains(a.View(), "Error: save failed") {
		t.Fatalf("failure dismissed by ticks: %q", a.View())
	}
	a.dismiss()
	if a.View() != "" {
		t.Fatalf("dismissed failure still visible: %q", a.View())
	}
}

func TestActivityProgressOnlyWhileBusy(t *testing.T) {
	a := newActivity()
	a.setProgress(0.5)
	if a.View() != "" {
		t.Fatalf("idle progress view = %q", a.View())
	}
	_ = a.start("Rendering…", "")
	a.setProgress(0.5)
	if !strings.Contains(a.View(), "▰") && !strings.Contains(a.View(), "█") && !strings.Contains(a.View(), "░") {
		t.Fatalf("progress bar missing: %q", a.View())
	}
	a.finish()
	if a.View() != "" {
		t.Fatalf("progress outlived busy state: %q", a.View())
	}
}

func TestActivitySuccessReplacesBusyAndFailure(t *testing.T) {
	a := newActivity()
	_ = a.start("Saving…", "")
	_ = a.fail("boom")
	if !strings.Contains(a.View(), "Error: boom") {
		t.Fatalf("failure view = %q", a.View())
	}
	_ = a.succeed("Saved")
	if strings.Contains(a.View(), "Error") || !strings.Contains(a.View(), "Saved") {
		t.Fatalf("success did not replace failure: %q", a.View())
	}
}

func TestActivityFinishPreservesNotification(t *testing.T) {
	a := newActivity()
	a.now = func() time.Time { return time.Unix(100, 0) }
	_ = a.succeed("Saved")
	gen := a.generation
	a.finish()
	if a.generation != gen || !strings.Contains(a.View(), "Saved") {
		t.Fatalf("finish cleared notification: generation=%d view=%q", a.generation, a.View())
	}
	_ = a.update(activityTickMsg{generation: gen, at: time.Unix(104, 0)})
	if a.View() != "" {
		t.Fatalf("notification did not expire: %q", a.View())
	}
}

func TestActivityFinishOwnedOnlyClearsOwner(t *testing.T) {
	a := newActivity()
	_ = a.startOwned("reader-render", "Rendering…", "")
	a.finishOwned("reader-search")
	if !a.busy {
		t.Fatal("finishOwned cleared another owner's work")
	}
	a.finishOwned("reader-render")
	if a.busy {
		t.Fatal("finishOwned did not clear the owning work")
	}
}
