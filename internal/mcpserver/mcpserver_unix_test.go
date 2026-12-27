//go:build !windows

package mcpserver_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/note"
	"golang.org/x/sys/unix"
)

func TestHeldWriteLockDistinguishedFromConflict(t *testing.T) {
	// Hold the repository's global write lock, then attempt a write with a
	// short deadline. The error must be ErrLockHeld (mapped to
	// write_lock_held by every MCP handler), not ErrChanged.
	state := t.TempDir()
	repo, err := filerepo.New(state, filerepo.Options{UndoLimit: 100})
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(filepath.Join(state, "write.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		t.Skipf("cannot hold lock for test: %v", err)
	}
	svc := note.NewService(repo, 100)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, err = svc.Create(ctx, filepath.Join(t.TempDir(), "locked.md"), "x")
	if !errors.Is(err, filerepo.ErrLockHeld) {
		t.Fatalf("write under held lock err = %v, want ErrLockHeld", err)
	}
	if errors.Is(err, filerepo.ErrChanged) {
		t.Fatal("lock error misclassified as external-edit conflict")
	}
}
