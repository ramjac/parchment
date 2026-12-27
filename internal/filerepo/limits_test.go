package filerepo

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ramjac/parchment/internal/artifactfile"
	"github.com/ramjac/parchment/internal/document"
	"github.com/ramjac/parchment/internal/recovery"
)

// A document between the old 16 MiB and new 32 MiB file caps must open, save
// with history, and round-trip through a recovery draft. Above the cap,
// creation must fail without writing a file.
func TestLargeDocumentBetweenOldAndNewFileCaps(t *testing.T) {
	ctx := context.Background()
	repo, err := New(t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	service := document.NewService(repo, 20)
	path := filepath.Join(t.TempDir(), "large.md")
	body := strings.Repeat("word ", 4_000_000) // 20 MiB
	if _, err := service.Create(ctx, path, document.Draft{Body: body, Layout: document.DefaultLayout()}); err != nil {
		t.Fatalf("create 20 MiB document: %v", err)
	}
	loaded, err := service.Get(ctx, path)
	if err != nil || loaded.Body != body {
		t.Fatalf("reopen 20 MiB document: err=%v match=%v", err, loaded.Body == body)
	}
	saved, err := service.Save(ctx, loaded, document.Draft{Body: body + "more", Layout: loaded.Layout})
	if err != nil {
		t.Fatalf("save 20 MiB document: %v", err)
	}
	if _, err := service.Undo(ctx); err != nil {
		t.Fatalf("undo 20 MiB save: %v", err)
	}
	reopened, err := service.Get(ctx, path)
	if err != nil || reopened.Body != body {
		t.Fatalf("undo did not restore 20 MiB document: err=%v match=%v", err, reopened.Body == body)
	}
	_ = saved

	payload, err := json.Marshal(struct {
		Body string `json:"body"`
	}{Body: body})
	if err != nil {
		t.Fatal(err)
	}
	draft := recovery.Draft{Path: path, Kind: "document", Data: payload}
	if err := repo.SaveRecovery(ctx, draft); err != nil {
		t.Fatalf("save recovery draft for 20 MiB document: %v", err)
	}
	found, ok, err := repo.LoadRecovery(ctx, path)
	if err != nil || !ok || !bytes.Equal(found.Data, draft.Data) {
		t.Fatalf("load recovery draft: found=%v ok=%v err=%v", found, ok, err)
	}

	oversizedPath := filepath.Join(t.TempDir(), "oversized.md")
	if _, err := service.Create(ctx, oversizedPath, document.Draft{
		Body: strings.Repeat("x", artifactfile.MaxFileSize), Layout: document.DefaultLayout(),
	}); err == nil {
		t.Fatal("create above the file cap unexpectedly succeeded")
	}
	if _, err := os.Stat(oversizedPath); !os.IsNotExist(err) {
		t.Fatalf("rejected oversized create left a file: %v", err)
	}
}
