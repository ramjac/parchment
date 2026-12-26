package cli

// commandLongs supplies Long descriptions for group commands that only
// carried a Short. Applied in New only when Long is empty.
var commandLongs = map[string]string{
	"parchment note": "Notes are flat Markdown files you name and place anywhere.\n" +
		"Plain Markdown opens as a note and stays plain Markdown when saved.",
	"parchment history": "History records saved states of a file so edits can be\n" +
		"undone, redone, or restored. History lives in Parchment's own state,\n" +
		"never beside the artifact.",
	"parchment image": "Crop and resize standalone PNG and JPEG files. Edits are\n" +
		"written to a new output file unless --in-place is given.",
	"parchment presentation": "Presentations are Markdown slide decks: slides are\n" +
		"separated by horizontal rules. Use `presentation preview` for a\n" +
		"plain-text slide-by-slide view.",
	"parchment spreadsheet": "Spreadsheets are text workbooks with formulas, sheets,\n" +
		"spanning, and charts. Cells are addressed by A1 reference.",
	"parchment spreadsheet chart": "Charts live in spreadsheet cells and draw from a\n" +
		"source range. Use --sheet to place or find a chart on a named sheet.",
	"parchment convert": "Convert a plain Markdown file into a typed Parchment\n" +
		"artifact in place. The file is rewritten with a Parchment envelope;\n" +
		"use --yes to skip the confirmation prompt.",
}

// commandExamples supplies one realistic example per command. Applied in
// New only when Example is empty, so constructors may still set their own.
var commandExamples = map[string]string{
	"parchment convert":                    "  parchment convert ~/Documents/report.md --kind document --yes",
	"parchment document":                   "  parchment document create ~/Documents/report.md --body-file draft.md",
	"parchment document accept":            "  parchment document accept ~/Documents/report.md --all",
	"parchment document changes":           "  parchment document changes ~/Documents/report.md",
	"parchment document column-break":      "  parchment document column-break ~/Documents/report.md",
	"parchment document create":            "  parchment document create ~/Documents/report.md --page-size a4 --margin 20",
	"parchment document edit":              "  parchment document edit ~/Documents/report.md --body-file draft.md",
	"parchment document export":            "  parchment document export ~/Documents/report.md -o ~/Documents/report.docx",
	"parchment document image":             "  parchment document image ~/Documents/report.md ~/Pictures/chart.png --alt \"Chart\"",
	"parchment document image-extract":     "  parchment document image-extract ~/Documents/report.md chart.png -o ~/Pictures/chart.png",
	"parchment document image-remove":      "  parchment document image-remove ~/Documents/report.md chart.png",
	"parchment document images":            "  parchment document images ~/Documents/report.md",
	"parchment document import":            "  parchment document import ~/Documents/report.docx ~/Documents/report.md",
	"parchment document layout":            "  parchment document layout ~/Documents/report.md --page-size letter --header \"{title} | {page}\"",
	"parchment document page-break":        "  parchment document page-break ~/Documents/report.md",
	"parchment document print":             "  parchment document print ~/Documents/report.md --format pdf -o ~/Documents/report.pdf",
	"parchment document reject":            "  parchment document reject ~/Documents/report.md --all",
	"parchment document review":            "  parchment document review ~/Documents/report.md change-1",
	"parchment document section-break":     "  parchment document section-break ~/Documents/report.md --columns 2",
	"parchment document show":              "  parchment document show ~/Documents/report.md",
	"parchment document tracking":          "  parchment document tracking ~/Documents/report.md on",
	"parchment history":                    "  parchment history log ~/Documents/report.md",
	"parchment history clean":              "  parchment history clean ~/Documents/report.md",
	"parchment history gc":                 "  parchment history gc",
	"parchment history log":                "  parchment history log ~/Documents/report.md",
	"parchment history redo":               "  parchment history redo ~/Documents/report.md",
	"parchment history restore":            "  parchment history restore ~/Documents/report.md 2",
	"parchment history undo":               "  parchment history undo ~/Documents/report.md",
	"parchment image":                      "  parchment image resize ~/Pictures/photo.jpg --width 800 -o ~/Pictures/photo-small.jpg",
	"parchment image crop":                 "  parchment image crop ~/Pictures/photo.jpg --x 10 --y 10 --width 400 --height 300 -o ~/Pictures/crop.jpg",
	"parchment image resize":               "  parchment image resize ~/Pictures/photo.jpg --width 800 -o ~/Pictures/photo-small.jpg",
	"parchment note":                       "  parchment note create ~/Documents/ideas.md --body \"First idea\"",
	"parchment note create":                "  parchment note create ~/Documents/ideas.md --body \"First idea\"",
	"parchment note edit":                  "  parchment note edit ~/Documents/ideas.md --body \"Updated idea\"",
	"parchment note print":                 "  parchment note print ~/Documents/ideas.md --format pdf -o ~/Documents/ideas.pdf",
	"parchment note show":                  "  parchment note show ~/Documents/ideas.md",
	"parchment presentation":               "  parchment presentation create ~/Documents/deck.md --body-file slides.md",
	"parchment presentation create":        "  parchment presentation create ~/Documents/deck.md --body-file slides.md --font times",
	"parchment presentation edit":          "  parchment presentation edit ~/Documents/deck.md --body-file slides.md",
	"parchment presentation image":         "  parchment presentation image ~/Documents/deck.md ~/Pictures/slide.png --alt \"Slide\"",
	"parchment presentation image-extract": "  parchment presentation image-extract ~/Documents/deck.md slide.png -o ~/Pictures/slide.png",
	"parchment presentation image-remove":  "  parchment presentation image-remove ~/Documents/deck.md slide.png",
	"parchment presentation images":        "  parchment presentation images ~/Documents/deck.md",
	"parchment presentation layout":        "  parchment presentation layout ~/Documents/deck.md --font helvetica",
	"parchment presentation preview":       "  parchment presentation preview ~/Documents/deck.md",
	"parchment presentation print":         "  parchment presentation print ~/Documents/deck.md --format pdf -o ~/Documents/deck.pdf",
	"parchment presentation show":          "  parchment presentation show ~/Documents/deck.md",
	"parchment spreadsheet":                "  parchment spreadsheet create ~/Documents/budget.csv.md --csv-file ~/Documents/budget.csv",
	"parchment spreadsheet add-sheet":      "  parchment spreadsheet add-sheet ~/Documents/budget.md Expenses",
	"parchment spreadsheet cell":           "  parchment spreadsheet cell ~/Documents/budget.md A1 \"Rent\"",
	"parchment spreadsheet chart":          "  parchment spreadsheet chart create ~/Documents/budget.md E1 bar A1:B12 --header --labels",
	"parchment spreadsheet chart create":   "  parchment spreadsheet chart create ~/Documents/budget.md E1 bar A1:B12 --header --labels --title \"Monthly\"",
	"parchment spreadsheet chart delete":   "  parchment spreadsheet chart delete ~/Documents/budget.md E1",
	"parchment spreadsheet chart edit":     "  parchment spreadsheet chart edit ~/Documents/budget.md E1 --title \"Monthly total\"",
	"parchment spreadsheet chart export":   "  parchment spreadsheet chart export ~/Documents/budget.md E1 -o ~/Documents/chart.svg",
	"parchment spreadsheet create":         "  parchment spreadsheet create ~/Documents/budget.md --csv-file ~/Documents/budget.csv",
	"parchment spreadsheet delete-column":  "  parchment spreadsheet delete-column ~/Documents/budget.md 2",
	"parchment spreadsheet delete-row":     "  parchment spreadsheet delete-row ~/Documents/budget.md 3",
	"parchment spreadsheet delete-sheet":   "  parchment spreadsheet delete-sheet ~/Documents/budget.md Expenses",
	"parchment spreadsheet export":         "  parchment spreadsheet export ~/Documents/budget.md --csv -o ~/Documents/budget.csv",
	"parchment spreadsheet insert-column":  "  parchment spreadsheet insert-column ~/Documents/budget.md 2",
	"parchment spreadsheet insert-row":     "  parchment spreadsheet insert-row ~/Documents/budget.md 3",
	"parchment spreadsheet print":          "  parchment spreadsheet print ~/Documents/budget.md --format pdf -o ~/Documents/budget.pdf",
	"parchment spreadsheet show":           "  parchment spreadsheet show ~/Documents/budget.md",
	"parchment spreadsheet span":           "  parchment spreadsheet span ~/Documents/budget.md A1:B1",
	"parchment spreadsheet unspan":         "  parchment spreadsheet unspan ~/Documents/budget.md A1",
	"parchment logs":                       "  parchment logs --level warn --operation save",
	"parchment mcp":                        "  parchment mcp --root ~/Documents",
	"parchment tui":                        "  parchment tui ~/Documents/report.md --kind document",
	"parchment settings":                   "  parchment settings",
}
