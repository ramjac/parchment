package spreadsheet_test

import (
	"reflect"
	"testing"

	"github.com/ramjac/parchment/internal/spreadsheet"
)

// BenchmarkSpreadsheetStages profiles decode, validate, encode, clone,
// comparison, and recalculation separately on the mortgage-budget fixture.
func BenchmarkSpreadsheetStages(b *testing.B) {
	book := loadMortgageBudget(b)
	data, err := spreadsheet.Encode(book)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("Decode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := spreadsheet.Decode(data); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Encode", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := spreadsheet.Encode(book); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Normalize", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			clone := book.Workbook()
			view := clone.Spreadsheet(book.Artifact)
			if err := spreadsheet.Normalize(&view); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("CloneWorkbook", func(b *testing.B) {
		wb := book.Workbook()
		b.ReportAllocs()
		for range b.N {
			_ = wb.Clone()
		}
	})
	b.Run("DeepEqualSheets", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if !reflect.DeepEqual(book.Sheets, book.Sheets) {
				b.Fatal("unequal")
			}
		}
	})
	b.Run("EvaluateAllFormulasSheet0", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			ev := spreadsheet.NewEvaluator(&book)
			for row, cells := range book.Sheets[0].Rows {
				for col, cell := range cells {
					if cell.Formula == "" {
						continue
					}
					if _, err := ev.Evaluate(0, row+1, col+1); err != nil {
						b.Fatal(err)
					}
				}
			}
		}
	})
	b.Run("EvaluateAllFormulasAllSheets", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			ev := spreadsheet.NewEvaluator(&book)
			for si := range book.Sheets {
				for row, cells := range book.Sheets[si].Rows {
					for col, cell := range cells {
						if cell.Formula == "" {
							continue
						}
						if _, err := ev.Evaluate(si, row+1, col+1); err != nil {
							b.Fatal(err)
						}
					}
				}
			}
		}
	})
	b.Run("SetCellInBookPlusNormalize", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			clone := book.Workbook().Spreadsheet(book.Artifact)
			if err := spreadsheet.SetCellInBook(&clone, spreadsheet.SetCellOptions{
				Sheet: "Mortgage", Row: 1, Column: 2, Cell: spreadsheet.Cell{Value: "300000"},
			}); err != nil {
				b.Fatal(err)
			}
			if err := spreadsheet.Normalize(&clone); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("SetCellInBookPlusNormalizeCell", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			clone := book.Workbook().Spreadsheet(book.Artifact)
			if err := spreadsheet.SetCellInBook(&clone, spreadsheet.SetCellOptions{
				Sheet: "Mortgage", Row: 1, Column: 2, Cell: spreadsheet.Cell{Value: "300000"},
			}); err != nil {
				b.Fatal(err)
			}
			index, err := spreadsheet.SheetIndex(clone, "Mortgage")
			if err != nil {
				b.Fatal(err)
			}
			if err := spreadsheet.NormalizeCell(&clone, index, 1, 2); err != nil {
				b.Fatal(err)
			}
		}
	})
}
