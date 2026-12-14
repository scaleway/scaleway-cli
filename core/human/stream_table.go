package human

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// StreamTable writes rows immediately. The first row sets column widths for
// the stream. Longer values wrap inside their column on subsequent rows.
type StreamTable struct {
	widths []int
}

func (t *StreamTable) Write(w io.Writer, rows any, layout Layout) error {
	blocks, err := layout.Resolve(rows)
	if err != nil {
		return err
	}
	for _, block := range blocks {
		if len(block.Header) == 0 || (t.widths != nil && len(t.widths) != len(block.Header)) {
			return errors.New("expected a stream of table rows with the same columns")
		}
		for _, row := range block.Rows {
			if t.widths == nil {
				t.widths = make([]int, len(block.Header))
				for i, header := range block.Header {
					t.widths[i] = max(
						utf8.RuneCountInString(header),
						utf8.RuneCountInString(row[i]),
						1,
					)
				}
				if !layout.NoHeaders {
					headers := make([]string, len(block.Header))
					for i, h := range block.Header {
						headers[i] = strings.ToUpper(h)
					}
					if err := t.writeRow(w, headers); err != nil {
						return err
					}
				}
			}
			if err := t.writeRow(w, row); err != nil {
				return err
			}
		}
	}

	return nil
}

func (t *StreamTable) writeRow(w io.Writer, cells []string) error {
	columns := make([][]string, len(cells))
	height := 0
	for i, cell := range cells {
		for line := range strings.SplitSeq(cell, "\n") {
			if i == len(cells)-1 || len(line) <= t.widths[i] {
				columns[i] = append(columns[i], line)

				continue
			}
			runes := []rune(line)
			for len(runes) > t.widths[i] {
				columns[i] = append(columns[i], string(runes[:t.widths[i]]))
				runes = runes[t.widths[i]:]
			}
			columns[i] = append(columns[i], string(runes))
		}
		height = max(height, len(columns[i]))
	}
	for line := range height {
		var out strings.Builder
		for i, column := range columns {
			var value string
			if line < len(column) {
				value = column[line]
			}
			if i == len(columns)-1 {
				out.WriteString(value)
			} else {
				fmt.Fprintf(&out, "%-*s  ", t.widths[i], value)
			}
		}
		if _, err := fmt.Fprintln(w, out.String()); err != nil {
			return err
		}
	}

	return nil
}
