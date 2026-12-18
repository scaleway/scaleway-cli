package human_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/stretchr/testify/require"
)

func TestRender(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   any
		layout human.Layout
		want   string
	}{
		{
			name: "nil",
			data: nil,
			want: "-",
		},
		{
			name: "nil pointer",
			data: (*DummyStruct)(nil),
			want: "-",
		},
		{
			name: "pointer to struct",
			data: &DummyStruct{Foo: "foo", Bar: 1},
			want: `Foo  foo
Bar  1`,
		},
		{
			name: "multi-level pointer to struct",
			data: new(new(&DummyStruct{Foo: "foo", Bar: 1})),
			want: `Foo  foo
Bar  1`,
		},
		{
			name: "scalar",
			data: 42,
			want: "42",
		},
		{
			name: "table without headers",
			data: []DummyStruct{
				{Foo: "foo", Bar: 1},
				{Foo: "bar", Bar: 2},
			},
			layout: human.Layout{NoHeaders: true},
			want: `foo  1
bar  2`,
		},
		{
			name: "table",
			data: []DummyStruct{
				{Foo: "foo", Bar: 1},
				{Foo: "bar", Bar: 2},
			},
			want: `FOO  BAR
foo  1
bar  2`,
		},
		{
			name: "layout title with table",
			data: []DummyStruct{
				{Foo: "foo", Bar: 1},
				{Foo: "bar", Bar: 2},
			},
			layout: human.Layout{Title: "Required List"},
			want: `Required List:
FOO  BAR
foo  1
bar  2`,
		},
		{
			name: "plain struct",
			data: DummyStruct{Foo: "foo", Bar: 1},
			want: `Foo  foo
Bar  1`,
		},
		{
			name: "registry layout fallback",
			data: RegistryDummyStruct{
				RegistryField:   "value",
				RegistrySection: FirstLevelDummyStruct{FirstLevelFieldA: "aaa", FirstLevelFieldB: "bbb"},
			},
			want: `RegistryField  value

Custom:
FirstLevelFieldA  aaa
FirstLevelFieldB  bbb`,
		},
		{
			name: "joined sections",
			data: RootDummyStruct{
				RootA: "aaa",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
				RootB: "bbb",
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Sub", Title: "Sub"},
				},
			},
			want: `RootA  aaa
RootB  bbb

Sub:
X  one
Y  two`,
		},
		{
			name: "scalar sections joined with blank line",
			data: DummyStruct{Foo: "foo", Bar: 1},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Foo", Title: "A"},
					{Path: "Bar", Title: "B"},
				},
			},
			// Consecutive scalar sections get a blank line between them.
			want: `A:
foo

B:
1`,
		},
		{
			name: "omittable skipped between two sections",
			data: RootDummyStruct{
				RootA: "aaa",
				// Sub zero -> omitted
				RootB: "bbb",
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Sub", Title: "B", Omittable: true},
					{Path: "RootB", Title: "C"},
				},
			},
			// The skipped omittable section leaves no orphan blank line.
			want: `RootA  aaa

C:
bbb`,
		},
		{
			name: "layout title before main section",
			data: DummyStruct{Foo: "foo", Bar: 1},
			layout: human.Layout{
				Title: "Policy",
			},
			want: `Policy:
Foo  foo
Bar  1`,
		},
		{
			name: "layout title wraps sections",
			data: RootDummyStruct{
				RootA: "aaa",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
				RootB: "bbb",
			},
			layout: human.Layout{
				Title: "Details",
				Sections: []human.Section{
					{Path: "Sub", Title: "Sub"},
				},
			},
			want: `Details:
RootA  aaa
RootB  bbb

Sub:
X  one
Y  two`,
		},
		{
			name: "layout title wraps leaf",
			data: "text",
			layout: human.Layout{
				Title: "Details",
			},
			want: `Details:
text`,
		},
		{
			// A registered struct escapes through Format at the top level instead
			// of flattening into its raw fields.
			name: "registered format func top-level",
			data: RegistryFormatted{Foo: "x"},
			want: "registered-x",
		},
		{
			// Nested as a struct field, it formats in place rather than
			// flattening.
			name: "registered format func nested",
			data: RegistryNestedStruct{Root: "r", Sub: RegistryFormatted{Foo: "s"}},
			want: "Root  r\nSub   registered-s",
		},
		{
			// Unexported fields are skipped by walk: reflect panics if a visitor
			// calls Interface() on them.
			name: "unexported struct field skipped",
			data: UnexportedFieldStruct{Exported: "v", hidden: "secret"},
			want: "Exported  v",
		},
		{
			// Same for error values: an error struct is a leaf rendering its
			// message, so unexported fields aren't the point here anymore.
			name: "error struct with unexported field",
			data: UnexportedFieldError{Message: "boom", hidden: "secret"},
			want: "boom",
		},
		{
			// A plain error renders its message through the error case.
			name: "error message",
			data: errors.New("boom"),
			want: "boom",
		},
		{
			// Wrapped errors keep the chain in the message.
			name: "wrapped error message",
			data: fmt.Errorf("could not open file: %w", errors.New("no such file")),
			want: "could not open file: no such file",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := human.Render(tc.data, tc.layout)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestFitColumns(t *testing.T) {
	// Column max display widths: 2, 6, 8, 7, 8, 9. Zero-chrome prefix totals
	// are 2, 8, 16, 23, 31, 40.
	header := []string{"ID", "NAME", "TYPE", "STATE", "ZONE", "PUBLIC IP"}
	row := []string{"1", "xavier", "instance", "running", "fr-par-1", "1.2.3.4"}

	green := "\x1b[32m"
	reset := "\x1b[0m"

	for _, tc := range []struct {
		name   string
		header []string
		rows   [][]string
		width  int
		chrome human.TableChrome
		want   int
	}{
		{
			name:   "non-positive width keeps all",
			header: header,
			rows:   [][]string{row},
			width:  0,
			want:   6,
		},
		{
			name:   "negative width keeps all",
			header: header,
			rows:   [][]string{row},
			width:  -1,
			want:   6,
		},
		{
			name:   "exact fit keeps all",
			header: header,
			rows:   [][]string{row},
			width:  40,
			want:   6,
		},
		{
			name:   "drop last column",
			header: header,
			rows:   [][]string{row},
			width:  39,
			want:   5,
		},
		{
			name:   "exact prefix fit",
			header: header,
			rows:   [][]string{row},
			width:  23,
			want:   4,
		},
		{
			name:   "drop to two columns",
			header: header,
			rows:   [][]string{row},
			width:  15,
			want:   2,
		},
		{
			name:   "first column only",
			header: header,
			rows:   [][]string{row},
			width:  2,
			want:   1,
		},
		{
			name:   "degenerate width keeps all",
			header: header,
			rows:   [][]string{row},
			width:  1,
			want:   6,
		},
		{
			name:   "header row is measured",
			header: []string{"ID", "NAME"},
			rows:   [][]string{{"a", "b"}},
			width:  3,
			want:   1,
		},
		{
			name:   "header only, no rows",
			header: header,
			width:  15,
			want:   4,
		},
		{
			name:   "ansi cells measured by display width",
			header: header,
			rows:   [][]string{{"1", "xavier", "instance", green + "running" + reset, "fr-par-1", "1.2.3.4"}},
			// The STATE cell is 21 bytes but 7 display cells; a byte-length
			// measurement would drop STATE at this width.
			width: 23,
			want:  4,
		},
		{
			name:   "multiline cell measured by longest line",
			header: []string{"A", "B"},
			rows:   [][]string{{"x\nabcd", "y"}},
			width:  4,
			want:   1,
		},
		{
			name:   "multiline cell fits on longest line",
			header: []string{"A", "B"},
			rows:   [][]string{{"x\nabcd", "y"}},
			width:  5,
			want:   2,
		},
		{
			name:   "empty cells count zero",
			header: []string{"A123", "B123"},
			rows:   [][]string{{"", ""}},
			width:  7,
			want:   1,
		},
		{
			name:   "current table chrome", // First 2, Next 1, as rendered by newTable.
			header: header,
			rows:   [][]string{row},
			width:  47, // 2 + 5 + (2+6+8+7+8+9)
			chrome: human.TableChrome{First: 2, Next: 1},
			want:   6,
		},
		{
			name:   "chrome shifts the drop point",
			header: header,
			rows:   [][]string{row},
			width:  45,
			chrome: human.TableChrome{First: 2, Next: 1},
			want:   5,
		},
		{
			name:   "chrome exact prefix fit",
			header: header,
			rows:   [][]string{row},
			width:  28, // 2 + 3 + (2+6+8+7)
			chrome: human.TableChrome{First: 2, Next: 1},
			want:   4,
		},
		{
			name:   "chrome degenerate keeps all",
			header: header,
			rows:   [][]string{row},
			width:  3, // first column alone is 2 + 2
			chrome: human.TableChrome{First: 2, Next: 1},
			want:   6,
		},
		{
			name:   "separator chrome",
			header: header,
			rows:   [][]string{row},
			width:  26, // 3 + (2+6+8+7)
			chrome: human.TableChrome{First: 0, Next: 1},
			want:   4,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, human.FitColumns(tc.header, tc.rows, tc.width, tc.chrome))
		})
	}
}

func TestCurrentTableChrome(t *testing.T) {
	// The derived chrome must match what newTable actually renders: a single
	// empty column at width First, plus Next for a second column. This fails
	// when newTable's styling changes, to force a review of the projection.
	require.Equal(t, human.TableChrome{First: 0, Next: 2}, human.CurrentTableChrome())
}
