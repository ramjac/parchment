package cli

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ramjac/parchment/internal/artifact"
	"github.com/ramjac/parchment/internal/artifactfile"
	"github.com/ramjac/parchment/internal/spreadsheet"
)

func addSpreadsheetCommands(root *cobra.Command, streams output) {
	group := &cobra.Command{Use: "spreadsheet", Aliases: []string{"sheet"}, Short: "Create and manage text spreadsheets"}
	root.AddCommand(groupCommand(group))

	group.AddCommand(newSpreadsheetCreateCmd(streams))
	group.AddCommand(newSpreadsheetShowCmd(streams))
	group.AddCommand(newSpreadsheetCellCmd(streams))
	group.AddCommand(newSpreadsheetSpanCmd(false))
	group.AddCommand(newSpreadsheetSpanCmd(true))
	addSpreadsheetInsertCommands(group)
	addSpreadsheetDeleteCommands(group)
	group.AddCommand(newSpreadsheetDeleteSheetCmd())
	group.AddCommand(newSpreadsheetAddSheetCmd())
	group.AddCommand(newSpreadsheetExportCmd(streams))
	addSpreadsheetChartCommands(group, streams)
	group.AddCommand(newPrintCmd(artifact.SpreadsheetKind, streams))
}

func newSpreadsheetSpanCmd(split bool) *cobra.Command {
	name, argument := "span", "<A1:B2>"
	if split {
		name, argument = "unspan", "<cell>"
	}
	cmd := &cobra.Command{
		Use: name + " <file> " + argument, Short: "Change spreadsheet cell spanning",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			parts := strings.Split(args[1], ":")
			if split && len(parts) != 1 || !split && len(parts) != 2 {
				return errors.New("invalid cell or range")
			}
			row, col, err := spreadsheet.CellCoordinates(parts[0])
			if err != nil {
				return err
			}
			repo, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			sheet, _ := cmd.Flags().GetString("sheet")
			if split {
				_, err = service.SplitCell(cmd.Context(), args[0], sheet, row, col)
			} else {
				lastRow, lastCol, parseErr := spreadsheet.CellCoordinates(parts[1])
				if parseErr != nil {
					return parseErr
				}
				_, err = service.SpanCells(cmd.Context(), args[0], sheet, spreadsheet.CellSpan{
					FirstRow: row, FirstColumn: col, LastRow: lastRow, LastColumn: lastCol,
				})
			}
			if err == nil {
				drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			}
			return err
		},
	}
	cmd.Flags().String("sheet", "Sheet1", "sheet to edit")
	return cmd
}

func newSpreadsheetCreateCmd(streams output) *cobra.Command {
	create := &cobra.Command{
		Use: "create <file>", Short: "Create a spreadsheet file", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			csvPath, _ := cmd.Flags().GetString("csv-file")
			var rows [][]spreadsheet.Cell
			if csvPath != "" {
				var input io.Reader
				var file *os.File
				if csvPath == "-" {
					input = cmd.InOrStdin()
				} else {
					var err error
					file, err = os.Open(csvPath)
					if err != nil {
						return err
					}
					input = file
				}
				var readErr error
				rows, readErr = readSpreadsheetCSV(input, artifactfile.MaxFileSize)
				if file != nil {
					if closeErr := file.Close(); readErr == nil && closeErr != nil {
						return fmt.Errorf("close CSV input: %w", closeErr)
					} else if readErr != nil {
						return errors.Join(readErr, closeErr)
					}
				} else if readErr != nil {
					return readErr
				}
			}
			path, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			book, err := service.Create(cmd.Context(), path, rows)
			if err != nil {
				return err
			}
			drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			return finishCreate(cmd, streams, book.Path, artifact.SpreadsheetKind)
		},
	}
	create.Flags().String("csv-file", "", "initialize cells from a CSV file (- for standard input)")
	addEditFlag(create)
	return create
}

func newSpreadsheetShowCmd(streams output) *cobra.Command {
	return &cobra.Command{
		Use: "show <file>", Short: "Show the complete text workbook", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			book, err := service.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			data, err := spreadsheet.Encode(book)
			if err != nil {
				return err
			}
			_, err = streams.out.Write(data)
			return err
		},
	}
}

func newSpreadsheetExportCmd(streams output) *cobra.Command {
	cmd := &cobra.Command{
		Use: "export <file>", Short: "Export a spreadsheet", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			csvFlag, _ := cmd.Flags().GetBool("csv")
			if !csvFlag {
				return errors.New("--csv is required")
			}
			repo, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			book, err := service.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			sheetName, _ := cmd.Flags().GetString("sheet")
			sheetIndex := 0
			if sheetName != "" {
				sheetIndex, err = spreadsheet.SheetIndex(book, sheetName)
				if err != nil {
					return err
				}
			}

			outputPath, _ := cmd.Flags().GetString("output")
			var data bytes.Buffer
			writer := csv.NewWriter(&data)
			sheet := book.Sheets[sheetIndex]
			evaluator := spreadsheet.NewEvaluator(&book)
			spills, err := evaluator.SpillCells(sheetIndex)
			if err != nil {
				return err
			}
			rows, columns := len(sheet.Rows), 0
			for _, row := range sheet.Rows {
				columns = max(columns, len(row))
			}
			for cell := range spills {
				rows, columns = max(rows, cell[0]), max(columns, cell[1])
			}
			for r := 0; r < rows; r++ {
				record := make([]string, columns)
				for c := 0; c < columns; c++ {
					cell := spreadsheet.Cell{}
					if r < len(sheet.Rows) && c < len(sheet.Rows[r]) {
						cell = sheet.Rows[r][c]
					}
					_, spilled := spills[[2]int{r + 1, c + 1}]
					if cell.Formula != "" || spilled {
						value, err := evaluator.Evaluate(sheetIndex, r+1, c+1)
						if err != nil {
							return err
						}
						record[c] = value.Display()
					} else {
						record[c] = cell.Value
					}
				}
				if err := writer.Write(record); err != nil {
					return err
				}
			}
			writer.Flush()
			if err := writer.Error(); err != nil {
				return err
			}
			if outputPath == "" {
				_, err = streams.out.Write(data.Bytes())
				return err
			}
			force, _ := cmd.Flags().GetBool("force")
			err = repo.WriteTextExport(cmd.Context(), outputPath, book.Path, data.Bytes(), false)
			if errors.Is(err, os.ErrExist) {
				if !force {
					return fmt.Errorf("output file exists: %w", err)
				}
				err = repo.WriteTextExport(cmd.Context(), outputPath, book.Path, data.Bytes(), true)
			}
			return err
		},
	}
	cmd.Flags().Bool("csv", false, "export as CSV (required)")
	cmd.Flags().String("sheet", "", "sheet to export (defaults to the first sheet)")
	cmd.Flags().StringP("output", "o", "", "output file (defaults to stdout)")
	cmd.Flags().Bool("force", false, "overwrite output file if it exists")
	return cmd
}

func newSpreadsheetCellCmd(streams output) *cobra.Command {
	cell := &cobra.Command{
		Use: "cell <file> <A1-reference> [value-or-formula]", Short: "Read or set a cell",
		Args: cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			row, column, err := spreadsheet.CellCoordinates(args[1])
			if err != nil {
				return err
			}
			book, err := service.Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			sheetName, _ := cmd.Flags().GetString("sheet")
			sheetIndex, err := spreadsheet.SheetIndex(book, sheetName)
			if err != nil {
				return err
			}
			if len(args) == 2 {
				return readSpreadsheetCell(streams.out, cmd, book, sheetIndex, row, column, args[1])
			}
			value := args[2]
			formula, _ := cmd.Flags().GetBool("formula")
			cellValue := spreadsheet.Cell{Value: value}
			if formula {
				cellValue = spreadsheet.Cell{Formula: value}
			}
			_, err = service.SetCellInSheet(cmd.Context(), args[0], spreadsheet.SetCellOptions{
				Sheet:  sheetName,
				Row:    row,
				Column: column,
				Cell:   cellValue,
			})
			return err
		},
	}
	cell.Flags().Bool("formula", false, "store the supplied expression as a formula")
	cell.Flags().String("sheet", "Sheet1", "sheet to read or edit")
	return cell
}

func addSpreadsheetInsertCommands(group *cobra.Command) {
	for _, operation := range []struct {
		name string
		run  func(*cobra.Command, string, string, int) error
	}{
		{name: "insert-row", run: func(cmd *cobra.Command, id, sheet string, index int) error {
			repo, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			_, err = service.InsertRowInSheet(cmd.Context(), id, sheet, index)
			if err == nil {
				drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			}
			return err
		}},
		{name: "insert-column", run: func(cmd *cobra.Command, id, sheet string, index int) error {
			repo, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			_, err = service.InsertColumnInSheet(cmd.Context(), id, sheet, index)
			if err == nil {
				drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			}
			return err
		}},
	} {
		operation := operation
		command := &cobra.Command{
			Use: operation.name + " <file> <index>", Short: "Insert a spreadsheet " + strings.TrimPrefix(operation.name, "insert-"),
			Args: cobra.ExactArgs(2),
			RunE: func(cmd *cobra.Command, args []string) error {
				index, err := strconv.Atoi(args[1])
				if err != nil {
					return fmt.Errorf("invalid index %q: %w", args[1], err)
				}
				sheet, _ := cmd.Flags().GetString("sheet")
				return operation.run(cmd, args[0], sheet, index)
			},
		}
		command.Flags().String("sheet", "Sheet1", "sheet to edit")
		group.AddCommand(command)
	}
}

func newSpreadsheetAddSheetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "add-sheet <file> <name>", Short: "Add a named worksheet", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			_, err = service.AddSheet(cmd.Context(), args[0], args[1])
			if err == nil {
				drainWarnings(repo, output{err: cmd.ErrOrStderr()})
			}
			return err
		},
	}
}

func readSpreadsheetCell(out io.Writer, cmd *cobra.Command, book spreadsheet.Spreadsheet, sheetIndex, row, column int, cellRef string) error {
	if cmd.Flags().Changed("formula") {
		return errors.New("--formula is only valid when setting a cell")
	}
	cellValue := spreadsheet.Cell{}
	if row <= len(book.Sheets[sheetIndex].Rows) && column <= len(book.Sheets[sheetIndex].Rows[row-1]) {
		cellValue = book.Sheets[sheetIndex].Rows[row-1][column-1]
	}
	if cellValue.Formula != "" {
		value, err := spreadsheet.Evaluate(&book, sheetIndex, row, column)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s\t= %s\t%s\n", cellRef,
			strings.TrimPrefix(cellValue.Formula, "="), value.Display())
		return err
	}
	value, err := spreadsheet.Evaluate(&book, sheetIndex, row, column)
	if err != nil {
		return err
	}
	if cellValue == (spreadsheet.Cell{}) && value.Kind != spreadsheet.EmptyKind {
		_, err = fmt.Fprintln(out, value.Display())
		return err
	}
	_, err = fmt.Fprintln(out, cellValue.Value)
	return err
}

func readSpreadsheetCSV(input io.Reader, maxBytes int64) ([][]spreadsheet.Cell, error) {
	limited := &io.LimitedReader{R: input, N: maxBytes + 1}
	reader := csv.NewReader(limited)
	reader.FieldsPerRecord = -1
	var rows [][]spreadsheet.Cell
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			if limited.N == 0 {
				return nil, fmt.Errorf("CSV input is larger than %d bytes", maxBytes)
			}
			return rows, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read CSV input: %w", err)
		}
		if limited.N == 0 {
			return nil, fmt.Errorf("CSV input is larger than %d bytes", maxBytes)
		}
		if len(rows) >= spreadsheet.MaxRows {
			return nil, fmt.Errorf("CSV input cannot exceed %d rows", spreadsheet.MaxRows)
		}
		if len(record) > spreadsheet.MaxColumns {
			return nil, fmt.Errorf("CSV input cannot exceed %d columns", spreadsheet.MaxColumns)
		}
		row := make([]spreadsheet.Cell, len(record))
		for i, value := range record {
			row[i] = spreadsheet.Cell{Value: value}
		}
		rows = append(rows, row)
	}
}

func addSpreadsheetDeleteCommands(group *cobra.Command) {
	for _, operation := range []struct {
		name string
		run  func(*cobra.Command, string, string, int) error
	}{
		{name: "delete-row", run: func(cmd *cobra.Command, id, sheet string, index int) error {
			_, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			_, err = service.DeleteRowInSheet(cmd.Context(), id, sheet, index)
			return err
		}},
		{name: "delete-column", run: func(cmd *cobra.Command, id, sheet string, index int) error {
			_, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			_, err = service.DeleteColumnInSheet(cmd.Context(), id, sheet, index)
			return err
		}},
	} {
		operation := operation
		command := &cobra.Command{
			Use: operation.name + " <file> <index>", Short: "Delete a spreadsheet " + strings.TrimPrefix(operation.name, "delete-"),
			Args: cobra.ExactArgs(2),
			RunE: func(cmd *cobra.Command, args []string) error {
				index, err := strconv.Atoi(args[1])
				if err != nil {
					return fmt.Errorf("invalid index %q: %w", args[1], err)
				}
				sheet, _ := cmd.Flags().GetString("sheet")
				return operation.run(cmd, args[0], sheet, index)
			},
		}
		command.Flags().String("sheet", "Sheet1", "sheet to edit")
		group.AddCommand(command)
	}
}

func newSpreadsheetDeleteSheetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete-sheet <file> <name>", Short: "Delete a named worksheet", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, service, err := openSpreadsheets(cmd)
			if err != nil {
				return err
			}
			_, err = service.DeleteSheet(cmd.Context(), args[0], args[1])
			return err
		},
	}
}
