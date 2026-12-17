package human

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/scaleway/scaleway-cli/v2/internal/tabwriter"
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

	// Width-driven shrinking only applies to tables and only when the output
	// is a terminal; disabling it (wide output) or a missing width keeps
	// every column.
	width := terminal.GetWidth()
	if layout.NoShrinking {
		width = 0
	}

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
		b.WriteString(block.Draw(width))
		written += 1
	}

	return b.String(), nil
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

// Draw renders the block to text: an optional title line followed by its
// lines or table, aligned to columns. Only table blocks shrink to fit the
// given width (0 or negative keeps every column). It
// is the layout hook of the package: lipgloss styling later would only touch
// this method and terminal-width shrinking.
func (b Block) Draw(width int) string {
	const colPadding = 2 // default spaces between columns

	// A single-cell block is a pre-formatted string (a Formatter, format func
	// or leaf escaping to one cell, possibly containing newlines); echo it
	// verbatim, tabulating it would pad every line to the widest one.
	if len(b.Header) == 0 && len(b.Rows) == 1 && len(b.Rows[0]) == 1 {
		var s strings.Builder
		if b.Title != "" {
			s.WriteString(b.Title)
			s.WriteString(":\n")
		}
		s.WriteString(strings.TrimSpace(b.Rows[0][0]))
		if b.Footer != "" {
			s.WriteString("\n\n")
			s.WriteString(b.Footer)
		}

		return s.String()
	}

	var s strings.Builder
	if b.Title != "" {
		s.WriteString(b.Title)
		s.WriteRune(':')
		s.WriteRune('\n')
	}

	lines := make([][]string, 0, len(b.Rows)+1)
	if len(b.Header) > 0 && !b.NoHeaders {
		// Headers are ALL-CAPS as a draw concern, so labels are written in any
		// case (see deriveLabel: spacing derives from the path, case from here).
		headers := make([]string, len(b.Header))
		for i, h := range b.Header {
			headers[i] = strings.ToUpper(h)
		}
		lines = append(lines, headers)
	}
	lines = append(lines, b.Rows...)

	cols := len(b.Header)
	if cols == 0 && len(b.Rows) > 0 {
		cols = len(b.Rows[0])
	}
	if cols > 0 && width > 0 && len(b.Header) > 0 {
		if fit := MaxCols(lines, width, colPadding); fit < cols {
			cols = fit
		}
	}

	w := tabwriter.NewWriter(&s, 5, 1, colPadding, ' ', tabwriter.ANSIGraphicsRendition)
	for _, line := range lines {
		if cols > 0 && len(line) > cols {
			line = line[:cols]
		}
		fmt.Fprintln(w, strings.Join(line, "\t"))
	}
	w.Flush()

	out := strings.TrimSpace(s.String())
	if b.Footer != "" {
		if out != "" {
			out += "\n\n"
		}
		out += b.Footer
	}

	return out
}

// Empty reports whether block draws nothing at all.
func (b Block) Empty() bool {
	return b.Title == "" && len(b.Header) == 0 && len(b.Rows) == 0 && b.Footer == ""
}

// MaxCols returns the number of columns that fit within width: each column
// takes its widest cell plus colPadding, and the first column whose running
// width exceeds width is dropped.
func MaxCols(lines [][]string, width, colPadding int) int {
	cols := len(lines[0])
	colMaxSize := make([]int, len(lines[0]))

	for _, line := range lines {
		lineSize := 0
		for j := 0; j < cols; j++ {
			size := len(line[j]) + colPadding
			if size >= colMaxSize[j] {
				colMaxSize[j] = size
			}
			lineSize += colMaxSize[j]
			if lineSize > width {
				cols = j
			}
		}
	}

	return cols
}
