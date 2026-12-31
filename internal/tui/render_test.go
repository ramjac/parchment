package tui

import (
	"os"
	"testing"

	"github.com/charmbracelet/colorprofile"
)

func TestTerminalColorProfileForIsEnvOnly(t *testing.T) {
	tests := []struct {
		name  string
		env   []string
		isTTY bool
		want  colorprofile.Profile
	}{
		{name: "kitty tty", env: []string{"TERM=xterm-kitty"}, isTTY: true, want: colorprofile.TrueColor},
		{name: "256color tty", env: []string{"TERM=xterm-256color"}, isTTY: true, want: colorprofile.ANSI256},
		{name: "tmux tty stays env level", env: []string{"TERM=tmux-256color", "TMUX=/tmp/tmux-1000/default,1,0"}, isTTY: true, want: colorprofile.ANSI256},
		{name: "dumb tty", env: []string{"TERM=dumb"}, isTTY: true, want: colorprofile.NoTTY},
		{name: "no TERM tty", env: []string{}, isTTY: true, want: colorprofile.NoTTY},
		{name: "non-tty", env: []string{"TERM=xterm-kitty"}, isTTY: false, want: colorprofile.NoTTY},
		{name: "non-tty NO_COLOR", env: []string{"TERM=xterm-kitty", "NO_COLOR=1"}, isTTY: false, want: colorprofile.NoTTY},
		{name: "non-tty CLICOLOR", env: []string{"TERM=xterm-kitty", "CLICOLOR=1"}, isTTY: false, want: colorprofile.NoTTY},
		{name: "non-tty CLICOLOR_FORCE kitty", env: []string{"TERM=xterm-kitty", "CLICOLOR_FORCE=1"}, isTTY: false, want: colorprofile.TrueColor},
		{name: "non-tty CLICOLOR_FORCE kitty NO_COLOR", env: []string{"TERM=xterm-kitty", "CLICOLOR_FORCE=1", "NO_COLOR=1"}, isTTY: false, want: colorprofile.TrueColor},
		{name: "non-tty CLICOLOR_FORCE 256color", env: []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1"}, isTTY: false, want: colorprofile.ANSI256},
		{name: "non-tty CLICOLOR_FORCE 256color NO_COLOR", env: []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1", "NO_COLOR=1"}, isTTY: false, want: colorprofile.ANSI256},
		{name: "non-tty CLICOLOR_FORCE dumb", env: []string{"TERM=dumb", "CLICOLOR_FORCE=1"}, isTTY: false, want: colorprofile.ANSI},
		{name: "non-tty CLICOLOR_FORCE dumb NO_COLOR", env: []string{"TERM=dumb", "CLICOLOR_FORCE=1", "NO_COLOR=1"}, isTTY: false, want: colorprofile.ANSI},
		{name: "non-tty CLICOLOR_FORCE disabled", env: []string{"TERM=xterm-kitty", "CLICOLOR_FORCE=0"}, isTTY: false, want: colorprofile.NoTTY},
		{name: "tty CLICOLOR_FORCE NO_COLOR", env: []string{"TERM=xterm-kitty", "CLICOLOR_FORCE=1", "NO_COLOR=1"}, isTTY: true, want: colorprofile.ASCII},
		{name: "NO_COLOR tty", env: []string{"TERM=xterm-kitty", "NO_COLOR=1"}, isTTY: true, want: colorprofile.ASCII},
		{name: "COLORTERM truecolor", env: []string{"TERM=xterm", "COLORTERM=truecolor"}, isTTY: true, want: colorprofile.TrueColor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := terminalColorProfileFor(tt.env, tt.isTTY); got != tt.want {
				t.Errorf("terminalColorProfileFor(%v, %v) = %v, want %v", tt.env, tt.isTTY, got, tt.want)
			}
		})
	}
}

func TestDetectTerminalColorProfileNonTTY(t *testing.T) {
	file, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Skipf("cannot open %s: %v", os.DevNull, err)
	}
	defer file.Close()
	if got := detectTerminalColorProfile(file, []string{"TERM=xterm-kitty"}); got != colorprofile.NoTTY {
		t.Errorf("non-TTY profile = %v, want NoTTY", got)
	}
	if got := detectTerminalColorProfile(file, []string{"TERM=xterm-kitty", "TTY_FORCE=1"}); got != colorprofile.TrueColor {
		t.Errorf("TTY_FORCE profile = %v, want TrueColor", got)
	}
	if got := detectTerminalColorProfile(file, []string{"TERM=xterm-kitty", "CLICOLOR_FORCE=1"}); got != colorprofile.TrueColor {
		t.Errorf("CLICOLOR_FORCE non-TTY profile = %v, want TrueColor", got)
	}
}
