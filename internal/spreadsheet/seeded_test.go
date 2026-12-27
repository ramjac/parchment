package spreadsheet

import (
	"context"
	"testing"
)

func seededBook(t *testing.T) (Spreadsheet, *Service, string) {
	t.Helper()
	ctx := context.Background()
	service := NewService(newMemoryRepository(), 10)
	book, err := service.Create(ctx, "seeded.md", [][]Cell{
		{{Value: "10"}, {Formula: "=A1*2"}},
		{{Formula: "=B1+1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddSheet(ctx, book.Path, "Other"); err != nil {
		t.Fatal(err)
	}
	book, err = service.Get(ctx, book.Path)
	if err != nil {
		t.Fatal(err)
	}
	return book, service, book.Path
}

func TestNormalizeCellRejectsCycleThroughDependencies(t *testing.T) {
	book, _, _ := seededBook(t)
	book.Sheets[0].Rows[0][0] = Cell{Formula: "=A2"}
	if err := NormalizeCell(&book, 0, 1, 1); err == nil {
		t.Fatal("NormalizeCell accepted a cycle reachable from the changed cell")
	}
	if err := Normalize(&book); err == nil {
		t.Fatal("Normalize accepted the same cycle")
	}
}

func TestNormalizeCellRejectsUnrelatedInvalidFormula(t *testing.T) {
	book, _, _ := seededBook(t)
	book.Sheets[0].Rows[1][0] = Cell{Formula: "=A1+"}
	book.Sheets[0].Rows[0][0] = Cell{Value: "42"}
	if err := NormalizeCell(&book, 0, 1, 1); err == nil {
		t.Fatal("NormalizeCell accepted an unrelated invalid formula")
	}
	if err := Normalize(&book); err == nil {
		t.Fatal("Normalize should still reject the unrelated invalid formula")
	}
}

func TestNormalizeCellRejectsCycleActivatedInDependent(t *testing.T) {
	_, service, path := seededBook(t)
	ctx := context.Background()
	if _, err := service.SetCellInSheet(ctx, path, SetCellOptions{
		Sheet: "Sheet1", Row: 1, Column: 1, Cell: Cell{Value: "0"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetCellInSheet(ctx, path, SetCellOptions{
		Sheet: "Sheet1", Row: 1, Column: 2, Cell: Cell{Formula: "=IF(A1=0,1,B1)"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetCellInSheet(ctx, path, SetCellOptions{
		Sheet: "Sheet1", Row: 1, Column: 1, Cell: Cell{Value: "1"},
	}); err == nil {
		t.Fatal("SetCellInSheet accepted a value that activates a cycle in a dependent")
	}
}

func TestSetCellInSheetSeededValidationPreservesResultsAndCanonicalFile(t *testing.T) {
	ctx := context.Background()
	book, service, path := seededBook(t)
	updated, err := service.SetCellInSheet(ctx, path, SetCellOptions{
		Sheet: "Sheet1", Row: 1, Column: 1, Cell: Cell{Value: "20"},
	})
	if err != nil {
		t.Fatal(err)
	}
	value, err := Evaluate(&updated, 0, 2, 1)
	if err != nil || value.Num != 41 {
		t.Fatalf("dependent value = %v, %v; want 41", value, err)
	}
	data, err := Encode(updated)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(data)
	if err != nil || len(decoded.Sheets) != len(updated.Sheets) ||
		decoded.Sheets[0].Rows[0][0].Value != "20" {
		t.Fatalf("canonical round-trip = %v, %v", decoded, err)
	}
	if _, err := service.SetCellInSheet(ctx, path, SetCellOptions{
		Sheet: "Sheet1", Row: 1, Column: 1, Cell: Cell{Formula: "=A2"},
	}); err == nil {
		t.Fatal("seeded SetCellInSheet accepted a circular formula")
	}
	if _, err := service.SetCellInSheet(ctx, path, SetCellOptions{
		Sheet: "Other", Row: 1, Column: 1, Cell: Cell{Formula: "=Sheet1!A1+1"},
	}); err != nil {
		t.Fatalf("cross-sheet formula rejected: %v", err)
	}
	_ = book
}
