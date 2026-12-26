package tui

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/filerepo"
	"github.com/ramjac/parchment/internal/presentation"
	"github.com/ramjac/parchment/internal/spreadsheet"
)

func loadHistoryPresentationForRecoveryTest(t *testing.T) (presentation.Presentation, *filerepo.Repository, string) {
	t.Helper()
	item, err := presentation.Decode(historyArtifact)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := filerepo.New(t.TempDir(), filerepo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "history.md")
	if err := os.WriteFile(path, historyArtifact, 0600); err != nil {
		t.Fatal(err)
	}
	service := presentation.NewService(repo, 10)
	loaded, err := service.Get(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.Images, item.Images) || !loaded.Workbook.Equal(item.Workbook) {
		t.Fatal("fixture did not round-trip through the repository")
	}
	return loaded, repo, path
}

func decodeStoredPresentationDraft(t *testing.T, repo *filerepo.Repository, path string) presentationRecoveryData {
	t.Helper()
	draft, found, err := repo.LoadRecovery(context.Background(), path)
	if err != nil || !found {
		t.Fatalf("stored recovery draft: found=%t err=%v", found, err)
	}
	var data presentationRecoveryData
	if err := json.Unmarshal(draft.Data, &data); err != nil {
		t.Fatalf("decode stored recovery draft: %v", err)
	}
	return data
}

func runPresentationAutosave(t *testing.T, m *presentationModel) {
	t.Helper()
	cmd := m.saveRecovery(m.autosaveSession)
	if cmd == nil {
		t.Fatal("saveRecovery returned nil cmd for a dirty editor")
	}
	msg, ok := cmd().(presentationAutosaveFinishedMsg)
	if !ok || msg.err != nil {
		t.Fatalf("autosave cmd returned %+v", msg)
	}
	_, _ = m.Update(msg)
}

func TestPresentationRecoveryDraftCachesBaselineAndOmitsUnchangedWorkbook(t *testing.T) {
	loaded, repo, path := loadHistoryPresentationForRecoveryTest(t)
	loaded.Blocks = map[string]json.RawMessage{"parchment-custom": json.RawMessage(`{"x":1}`)}
	service := presentation.NewService(repo, 10)
	m := newPresentationModel(service, path, Theme{}, 10)
	m.recoveryStore = repo
	m.setItem(loaded)
	m.beginEdit()
	m.editor.InsertString("\n: first recovery edit\n")
	runPresentationAutosave(t, m)
	first := decodeStoredPresentationDraft(t, repo, path)

	var top map[string]json.RawMessage
	if err := json.Unmarshal(mustDraftBytes(t, repo, path), &top); err != nil {
		t.Fatal(err)
	}
	if _, present := top["workbook"]; present {
		t.Fatal("unchanged workbook was stored separately from the baseline")
	}
	if string(first.BaselineBlocks["parchment-custom"]) != `{"x":1}` {
		t.Fatalf("baseline blocks not preserved: %s", first.BaselineBlocks)
	}
	baseline, err := first.baseline()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(baseline.Images, loaded.Images) || !baseline.Workbook.Equal(loaded.Workbook) ||
		!reflect.DeepEqual(baseline.Blocks, loaded.Blocks) {
		t.Fatal("decoded baseline lost images, workbook, or blocks")
	}
	if !first.workbook(baseline).Equal(loaded.Workbook) {
		t.Fatal("unchanged draft did not fall back to the baseline workbook")
	}

	// An unchanged tick must not rewrite the draft.
	if cmd := m.saveRecovery(m.autosaveSession); cmd != nil {
		t.Fatal("unchanged autosave was not skipped")
	}
	m.editor.InsertString("\n: second recovery edit\n")
	runPresentationAutosave(t, m)
	second := decodeStoredPresentationDraft(t, repo, path)
	if !bytes.Equal(first.Baseline, second.Baseline) {
		t.Fatal("baseline was re-encoded on the second autosave")
	}
	if second.Source == first.Source || !strings.Contains(second.Source, "second recovery edit") {
		t.Fatalf("second draft source = %q", second.Source)
	}
}

func mustDraftBytes(t *testing.T, repo *filerepo.Repository, path string) []byte {
	t.Helper()
	draft, found, err := repo.LoadRecovery(context.Background(), path)
	if err != nil || !found {
		t.Fatalf("stored recovery draft: found=%t err=%v", found, err)
	}
	return draft.Data
}

func TestPresentationRecoveryDraftStoresChangedWorkbook(t *testing.T) {
	loaded, repo, path := loadHistoryPresentationForRecoveryTest(t)
	service := presentation.NewService(repo, 10)
	m := newPresentationModel(service, path, Theme{}, 10)
	m.recoveryStore = repo
	m.setItem(loaded)
	m.beginEdit()
	changed := m.workbook.Clone()
	changed.Charts = changed.Charts[:len(changed.Charts)-1]
	m.workbook = changed
	m.workbookDirty = true
	m.editor.InsertString("\n: workbook edit\n")
	runPresentationAutosave(t, m)
	data := decodeStoredPresentationDraft(t, repo, path)
	if data.Workbook == nil || data.Workbook.Equal(loaded.Workbook) {
		t.Fatalf("changed workbook was not stored: %+v", data.Workbook)
	}
	baseline, err := data.baseline()
	if err != nil {
		t.Fatal(err)
	}
	if !data.workbook(baseline).Equal(changed) || baseline.Workbook.Equal(changed) {
		t.Fatal("restored workbook does not match the dirty workbook")
	}
}

func TestPresentationRecoveryDataDecodesLegacyDraft(t *testing.T) {
	loaded, _, _ := loadHistoryPresentationForRecoveryTest(t)
	type legacyPresentationRecoveryData struct {
		Baseline presentation.Presentation `json:"baseline"`
		Source   string                    `json:"source"`
		Workbook spreadsheet.Workbook      `json:"workbook,omitempty"`
	}
	encoded, err := json.Marshal(legacyPresentationRecoveryData{
		Baseline: loaded, Source: loaded.Source + "\n: legacy edit\n", Workbook: loaded.Workbook,
	})
	if err != nil {
		t.Fatal(err)
	}
	var data presentationRecoveryData
	if err := json.Unmarshal(encoded, &data); err != nil {
		t.Fatalf("decode legacy draft: %v", err)
	}
	baseline, err := data.baseline()
	if err != nil {
		t.Fatal(err)
	}
	if baseline.Source != loaded.Source || !reflect.DeepEqual(baseline.Images, loaded.Images) ||
		!baseline.Workbook.Equal(loaded.Workbook) || data.Source != loaded.Source+"\n: legacy edit\n" {
		t.Fatal("legacy draft did not round-trip")
	}
	if !data.workbook(baseline).Equal(loaded.Workbook) {
		t.Fatal("legacy draft workbook fallback failed")
	}
}

func TestPresentationRecoveryDraftRestoresThroughHarness(t *testing.T) {
	ctx := context.Background()
	h := newHarness(t, artifact.PresentationKind)
	h.key("e")
	if !h.m.deck.editing {
		t.Fatal("not in edit mode")
	}
	original := h.m.deck.item
	h.m.deck.editor.SetValue(original.Source + "\n---\n\n## Recovered Slide\n")
	h.run(h.m.deck.saveRecovery(h.m.deck.autosaveSession))
	if !h.hasDraft() {
		t.Fatal("failed to store recovery draft")
	}
	h.open(artifact.PresentationKind)
	h.key("r")
	if !strings.Contains(h.m.deck.editor.Value(), "Recovered Slide") {
		t.Fatalf("editor value = %q", h.m.deck.editor.Value())
	}
	if !reflect.DeepEqual(h.m.deck.item.Images, original.Images) || !h.m.deck.item.Workbook.Equal(original.Workbook) {
		t.Fatal("recovered baseline lost images or workbook")
	}
	// Saving the recovered draft must preserve the baseline media.
	h.key("ctrl+s")
	if h.m.deck.editing {
		t.Fatalf("editor did not close after save: %q", h.m.deck.errMessage)
	}
	saved, err := h.decks.Get(ctx, h.path)
	if err != nil || !reflect.DeepEqual(saved.Images, original.Images) || !saved.Workbook.Equal(original.Workbook) {
		t.Fatalf("saved presentation lost baseline media: %v", err)
	}
}
