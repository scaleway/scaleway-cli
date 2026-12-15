package human_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/stretchr/testify/require"
)

func TestBlock_Draw(t *testing.T) {
	for _, tc := range []struct {
		name  string
		block human.Block
		width int
		want  string
	}{
		{
			name: "table",
			block: human.Block{
				Header: []string{"Foo", "Bar"},
				Rows:   [][]string{{"foo", "1"}, {"bar", "2"}},
			},
			want: `FOO  BAR
foo  1
bar  2`,
		},
		{
			name: "key value lines",
			block: human.Block{
				Rows: [][]string{{"Foo", "foo"}, {"Bar", "1"}},
			},
			want: `Foo  foo
Bar  1`,
		},
		{
			name: "title and table",
			block: human.Block{
				Title:  "Required List",
				Header: []string{"FirstLevelFieldA", "FirstLevelFieldB"},
			},
			want: `Required List:
FIRSTLEVELFIELDA  FIRSTLEVELFIELDB`,
		},
		{
			name: "title and lines",
			block: human.Block{
				Title: "Fields",
				Rows:  [][]string{{"a", "one"}, {"b", "two"}},
			},
			want: `Fields:
a    one
b    two`,
		},
		{
			name: "single cell",
			block: human.Block{
				Rows: [][]string{{"-"}},
			},
			want: `-`,
		},
		{
			name: "table without headers",
			block: human.Block{
				Header:    []string{"Foo", "Bar"},
				Rows:      [][]string{{"foo", "1"}, {"bar", "2"}},
				NoHeaders: true,
			},
			want: `foo  1
bar  2`,
		},
		{
			name: "table shrinks to fit width",
			block: human.Block{
				Header: []string{"ID", "NAME", "TYPE"},
				Rows:   [][]string{{"1", "xavier", "instance"}},
			},
			// Columns beyond the second drop once the running column width
			// exceeds the given width; tabwriter pads 2-char cells to 5.
			want: `ID   NAME
1    xavier`,
			width: 12,
		},
		{
			name: "no-headers table shrinks data rows",
			block: human.Block{
				Header:    []string{"ID", "NAME", "TYPE"},
				Rows:      [][]string{{"1", "xavier", "instance"}},
				NoHeaders: true,
			},
			want:  `1    xavier`,
			width: 12,
		},
		{
			name:  "empty block draws nothing",
			block: human.Block{},
			want:  ``,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.block.Draw(tc.width))
		})
	}
}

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
X    one
Y    two`,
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
X    one
Y    two`,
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

func TestMaxCols(t *testing.T) {
	grid := [][]string{
		{"ID", "NAME", "TYPE", "STATE", "ZONE", "PUBLIC IP"},
		{"1", "xavier", "instance", "running", "fr-par-1", "1.2.3.4"},
	}
	for _, tc := range []struct {
		width      int
		colPadding int
		want       int
	}{
		{width: 3, colPadding: 2, want: 0},
		{width: 30, colPadding: 2, want: 3},
		{width: 40, colPadding: 2, want: 4},
		{width: 51, colPadding: 2, want: 5},
		{width: 60, colPadding: 2, want: 6},
		// colPadding is part of each column's estimated width: without it the
		// same width fits every column.
		{width: 40, colPadding: 0, want: 6},
	} {
		require.Equal(t, tc.want, human.MaxCols(grid, tc.width, tc.colPadding))
	}
}
