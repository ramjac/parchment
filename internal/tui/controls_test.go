package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/ramjac/parchment/internal/config"
)

func testTheme() Theme { return resolveTheme(config.Theme{Mode: "dark"}) }

// TestButtonHitAreasMatchDrawnExtents verifies every hit rect covers exactly
// the bracketed text drawn for that button, and gaps hit nothing.
func TestButtonHitAreasMatchDrawnExtents(t *testing.T) {
	theme := testTheme()
	line, areas := renderButtons([]string{"Cancel", "Overwrite"}, []string{"cancel", "confirm"}, 0, theme)
	plain := ansi.Strip(line)
	if len(areas) != 2 {
		t.Fatalf("areas = %v", areas)
	}
	for i, a := range areas {
		drawn := plain[a.x : a.x+a.width]
		if drawn != buttonText([]string{"Cancel", "Overwrite"}[i]) {
			t.Fatalf("area %d covers %q, want %q (line %q)", i, drawn, buttonText([]string{"Cancel", "Overwrite"}[i]), plain)
		}
		if got, ok := hitAt(areas, a.x, 0); !ok || got != []string{"cancel", "confirm"}[i] {
			t.Fatalf("hitAt(%d) = %q,%v", a.x, got, ok)
		}
		if got, ok := hitAt(areas, a.x+a.width-1, 0); !ok || got != []string{"cancel", "confirm"}[i] {
			t.Fatalf("hitAt(%d) = %q,%v", a.x+a.width-1, got, ok)
		}
	}
	if _, ok := hitAt(areas, areas[0].x+areas[0].width, 0); ok {
		t.Fatal("gap between buttons should not hit")
	}
	if _, ok := hitAt(areas, 0, 1); ok {
		t.Fatal("row below buttons should not hit")
	}
}

func TestButtonRowHitMatchesRenderButtons(t *testing.T) {
	labels := []string{"Cancel", "Overwrite"}
	_, areas := renderButtons(labels, []string{"cancel", "confirm"}, 0, testTheme())
	for i, a := range areas {
		for x := a.x; x < a.x+a.width; x++ {
			if got, ok := buttonRowHit(x, labels); !ok || got != i {
				t.Fatalf("buttonRowHit(%d) = %d,%v, want %d", x, got, ok, i)
			}
		}
	}
	if _, ok := buttonRowHit(areas[0].x+areas[0].width, labels); ok {
		t.Fatal("gap between buttons should not hit")
	}
	if _, ok := buttonRowHit(-1, labels); ok {
		t.Fatal("negative x should not hit")
	}
}

func TestChoiceRowHitAreasMatchDrawnExtents(t *testing.T) {
	theme := testTheme()
	line, areas := renderChoiceRow("Type", []string{"Bar", "Line"}, 1, true, theme)
	plain := ansi.Strip(line)
	runes := []rune(plain)
	for _, a := range areas {
		drawn := string(runes[a.x : a.x+a.width])
		if !strings.HasPrefix(drawn, "[ ") || !strings.HasSuffix(drawn, " ]") {
			t.Fatalf("area covers %q in %q", drawn, plain)
		}
		if _, ok := hitAt(areas, a.x, 0); !ok {
			t.Fatalf("no hit at %d", a.x)
		}
	}
	if !strings.Contains(plain, "▸ Type:") || !strings.Contains(plain, "[ Line ]") {
		t.Fatalf("choice row missing focus marker or option: %q", plain)
	}
	if got := renderToggle("Header", true, false, theme); !strings.Contains(ansi.Strip(got), "● On") {
		t.Fatalf("toggle on = %q", got)
	}
	if got := renderToggle("Header", false, true, theme); !strings.Contains(ansi.Strip(got), "○ Off") {
		t.Fatalf("toggle off = %q", got)
	}
}

func TestConfirmFocusKeys(t *testing.T) {
	var c confirmFocus
	if action, decided, ok := c.handleKey("enter"); !ok || !decided || action != 0 {
		t.Fatalf("default Enter should cancel, got %d,%v,%v", action, decided, ok)
	}
	// Arrow keys move focus without deciding: the caller must keep the
	// confirm open. Regression: movement was treated as a cancel.
	if _, decided, ok := c.handleKey("right"); !ok || decided || c.focus != 1 {
		t.Fatalf("right should focus confirm without deciding: focus=%d decided=%v ok=%v", c.focus, decided, ok)
	}
	if _, decided, ok := c.handleKey("left"); !ok || decided || c.focus != 0 {
		t.Fatalf("left should focus cancel without deciding: focus=%d decided=%v ok=%v", c.focus, decided, ok)
	}
	c.handleKey("down")
	if action, decided, ok := c.handleKey("enter"); !ok || !decided || action != 1 {
		t.Fatalf("Enter on confirm should confirm, got %d,%v,%v", action, decided, ok)
	}
	var d confirmFocus
	if action, decided, ok := d.handleKey("y"); !ok || !decided || action != 1 {
		t.Fatalf("y accelerator should confirm, got %d,%v,%v", action, decided, ok)
	}
	if action, decided, ok := d.handleKey("n"); !ok || !decided || action != 0 {
		t.Fatalf("n accelerator should cancel, got %d,%v,%v", action, decided, ok)
	}
	if _, _, ok := d.handleKey("x"); ok {
		t.Fatal("unrelated key should be unhandled")
	}
}

func TestPickerAcceleratorsAndNavigation(t *testing.T) {
	p := &picker{title: "Break", options: []pickerOption{
		{label: "Page break", value: "p", accelerator: "p"},
		{label: "Next column", value: "cb", accelerator: "cb"},
		{label: "Continuous, 2 columns", value: "2c", accelerator: "2c"},
	}}
	if v, sel, ok := p.handleKey("cb"); !ok || !sel || v != "cb" {
		t.Fatalf("cb accelerator = %q,%v,%v", v, sel, ok)
	}
	if _, _, ok := p.handleKey("down"); !ok {
		t.Fatal("down should move selection")
	}
	if p.selected != 1 {
		t.Fatalf("selected = %d, want 1", p.selected)
	}
	if v, sel, _ := p.handleKey("enter"); !sel || v != "cb" {
		t.Fatalf("enter = %q,%v", v, sel)
	}
	view := p.view(testTheme(), 40)
	if !strings.Contains(ansi.Strip(view), "▸ Next column (cb)") {
		t.Fatalf("picker view missing selected row:\n%s", view)
	}
	if runewidth.StringWidth(ansi.Strip(strings.Split(view, "\n")[0])) > 40 {
		t.Fatal("picker title exceeds width")
	}
}
