package human

import (
	"fmt"
	"reflect"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/scaleway/scaleway-cli/v2/internal/terminal"
)

func Render(data any, layouts ...Layout) (string, error) {
	// It's a bit ugly but it avoids lots of unnecessary empty parameters being
	// passed around (or using a pointer).
	var layout Layout
	switch len(layouts) {
	case 0:
		// nothing to do here.
	case 1:
		layout = layouts[0]
	default:
		return "", fmt.Errorf("human: expecting only one layout, received %d", len(layouts))
	}
	if len(layout.Sections) == 0 {
		t := reflect.TypeOf(data)

		for {
			if v, ok := layoutRegistry.Load(t); ok {
				layout.Sections = v.(Layout).Sections

				break
			}

			if t != nil && t.Kind() == reflect.Pointer {
				t = t.Elem()

				continue
			}

			break
		}
	}

	// Pass the raw data through: Resolve checks isLeaf on the pointer type,
	// whose error and Formatter methods are often pointer-receiver.
	blocks, err := layout.Resolve(data)
	if err != nil {
		return "", err
	}

	// Terminal-width shrinking keeps only the columns that fit; NoShrinking
	// or a missing width keeps every column.
	// NOTE: GetWidth probes stderr, not stdout where the output lands;
	// historical quirk.
	width := terminal.GetWidth()
	if layout.NoShrinking {
		width = 0
	}
	chrome := CurrentTableChrome()

	var b strings.Builder
	if layout.Title != "" {
		b.WriteString(layout.Title)
		b.WriteString(":\n")
	}
	written := 0
	for _, block := range blocks {
		if block.Empty() {
			continue
		}
		if written != 0 {
			b.WriteString("\n\n")
		}

		// Headers are ALL-CAPS as a draw concern, so labels are written in
		// any case (see deriveLabel: spacing derives from the path). Uppercase
		// before projecting so the measurement matches what is drawn.
		if len(block.Header) > 0 {
			headers := make([]string, len(block.Header))
			for i, h := range block.Header {
				headers[i] = strings.ToUpper(h)
			}
			block.Header = headers
		}

		// Project the table onto the columns that fit the width. The header
		// counts toward the measurement even when it is not drawn.
		if len(block.Header) > 0 {
			cols := FitColumns(block.Header, block.Rows, width, chrome)
			if cols < len(block.Header) {
				block.Header = block.Header[:cols]
				for i, row := range block.Rows {
					if len(row) > cols {
						block.Rows[i] = row[:cols]
					}
				}
			}
		}

		if len(block.Title) != 0 {
			b.WriteString(block.Title)
			b.WriteString(":\n")
		}
		t := newTable()
		if !block.NoHeaders {
			t.Headers(block.Header...)
		}
		t.Rows(block.Rows...)
		b.WriteString(trimTrailingSpaces(t.Render()))
		if len(block.Footer) != 0 {
			b.WriteString("\n")
			b.WriteString(block.Footer)
		}
		written += 1
	}

	return b.String(), nil
}

func newTable() *table.Table {
	return table.New().
		Width(0).
		Border(lipgloss.Border{
			Top:          "  ",
			Bottom:       "  ",
			Left:         "  ",
			Right:        "  ",
			TopLeft:      "  ",
			TopRight:     "  ",
			BottomLeft:   "  ",
			BottomRight:  "  ",
			MiddleLeft:   "  ",
			MiddleRight:  "  ",
			Middle:       "  ",
			MiddleTop:    "  ",
			MiddleBottom: "  ",
		}).
		BorderHeader(false).
		BorderLeft(false).
		BorderRight(false).
		BorderTop(false).
		BorderBottom(false)
}

// trimTrailingSpaces removes unstyled trailing spaces at the end of each
// line of a rendered table. lipgloss pads every cell to the width of the
// widest cell of its column, so rows with shorter content end with spurious
// trailing spaces. This mirrors lipgloss's canvas renderer and
// ultraviolet's uv.TrimSpace, which already trim trailing spaces upstream.
// Only plain spaces are trimmed: padding painted with a background color
// carries ANSI sequences, and is left untouched (the trim is then a
// harmless no-op).
func trimTrailingSpaces(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}

	return strings.Join(lines, "\n")
}

func singleCell(str string) []Block {
	return []Block{{Rows: [][]string{{str}}}}
}

// Resolve splits data into the content blocks of the layout, without any
// rendering. It is exposed so tests and a future layout engine can reuse the
// resolution part of Render. Pointers are dereferenced first, so direct
// callers can pass them too; leaves and nil values fold into single-cell
// blocks.
type Block struct {
	Title  string
	Header []string
	Rows   [][]string

	// NoHeaders skips the header row when drawing a table block.
	NoHeaders bool

	// Footer is free text drawn below the block, after a blank line.
	Footer string
}

// Empty reports whether block draws nothing at all.
func (b Block) Empty() bool {
	return b.Title == "" && len(b.Header) == 0 && len(b.Rows) == 0 && b.Footer == ""
}

// TableChrome describes the horizontal cost of a table's chrome (cell
// padding, column separators, outer borders), in display cells, as rendered
// by newTable. It keeps the column projection in step with the table
// styling.
type TableChrome struct {
	// First is the chrome cost of the first column (outer border plus cell
	// padding).
	First int

	// Next is the chrome cost of every column after the first (cell padding
	// plus the separator before it).
	Next int
}

// CurrentTableChrome returns the details of space overhead for the table
// decorations: padding, borders, etc. It's expressed as the number of the first
// column, then each subsequent column.
func CurrentTableChrome() TableChrome {
	probe := func(cols int) int {
		headers := make([]string, cols)
		row := make([]string, cols)
		t := newTable().Headers(headers...).Rows(row)

		return lipgloss.Width(strings.SplitN(t.String(), "\n", 2)[0])
	}
	first := probe(1)
	next := probe(2) - first

	return TableChrome{First: first, Next: next}
}

// FitColumns identifies the number of columns that can fit in the given
// terminal width. It uses lipgloss's width function (handles ANSI chars and
// other edge-cases).
func FitColumns(header []string, rows [][]string, width int, chrome TableChrome) int {
	if width <= 0 {
		return len(header)
	}

	// Widest cell display width per column, header row included.
	colWidths := make([]int, len(header))
	for j, h := range header {
		colWidths[j] = lipgloss.Width(h)
	}
	for _, row := range rows {
		for j, cell := range row {
			if w := lipgloss.Width(cell); w > colWidths[j] {
				colWidths[j] = w
			}
		}
	}

	// Longest prefix whose natural rendered width fits.
	fit := 0
	total := 0
	for j, w := range colWidths {
		if j == 0 {
			total += chrome.First
		} else {
			total += chrome.Next
		}
		total += w
		if total > width {
			break
		}
		fit = j + 1
	}
	if fit == 0 {
		return len(header)
	}

	return fit
}
