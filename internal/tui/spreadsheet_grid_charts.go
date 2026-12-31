package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ramjac/parchment/internal/spreadsheet"
)

type spreadsheetGridChartsMsg struct {
	seq    uint64
	charts map[[2]int][]string
	info   map[[2]int]string
}

func gridChartOwner(seq uint64) string { return fmt.Sprintf("grid-chart-%d", seq) }

func (m *spreadsheetModel) prepareGridCharts() tea.Cmd {
	seq := m.gridChartSeq
	tick := m.chartActivity.startOwned(gridChartOwner(seq), "Rendering charts…", "")
	book := cloneSpreadsheetState(m.book)
	sheet := m.sheet
	theme := m.theme
	op := func() tea.Msg {
		result := spreadsheetGridChartsMsg{seq: seq, charts: make(map[[2]int][]string), info: make(map[[2]int]string)}
		for _, chart := range book.Charts {
			if !strings.EqualFold(chart.PlaceSheet, book.Sheets[sheet].Name) {
				continue
			}
			width, height := spreadsheetColumnWidth, 1
			if span, ok := spreadsheet.SpanAt(book.Sheets[sheet], chart.PlaceRow, chart.PlaceColumn); ok {
				width = (span.LastColumn-span.FirstColumn+1)*(spreadsheetColumnWidth+1) - 1
				height = span.LastRow - span.FirstRow + 1
			}
			lines := []string{"[Chart: expand span]"}
			coordinate := [2]int{chart.PlaceRow - 1, chart.PlaceColumn - 1}
			result.info[coordinate] = "Span more cells to display the chart"
			data, err := spreadsheet.EvaluateChart(&book, chart)
			if err != nil {
				lines = []string{"[Chart error]"}
				result.info[coordinate] = "Chart: " + err.Error()
			} else if width >= 20 && height >= 6 {
				rendered, renderErr := renderSpreadsheetChart(data, min(width, 256), min(height, 100), theme)
				if renderErr == nil {
					lines = strings.Split(rendered, "\n")
					if width > 256 || height > 100 {
						result.info[coordinate] = "Chart rendering limited to 256 columns and 100 rows"
					} else {
						delete(result.info, coordinate)
					}
				} else if renderErr != errSpreadsheetChartPreviewTooSmall {
					lines = []string{"[Chart error]"}
					result.info[coordinate] = "Chart: " + renderErr.Error()
				}
			}
			result.charts[coordinate] = lines
		}
		return result
	}
	return tea.Batch(op, tick)
}
