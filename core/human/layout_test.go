package human_test

import (
	"reflect"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/stretchr/testify/require"
)

type DummyStruct struct {
	Foo string
	Bar int
}

// CellDummyInner and CellDummyStruct exercise table-cell slice formatting:
// scalar slices inline, nil slices fold to "-", composite slices count.
type CellDummyInner struct{ ID string }

type CellDummyStruct struct {
	Name    string
	Tags    []string
	NilTags []string
	Servers []CellDummyInner
}

type UnexportedFieldStruct struct {
	Exported string
	hidden   string
}

type UnexportedFieldError struct {
	Message string
	hidden  string
}

func (e UnexportedFieldError) Error() string {
	return e.Message
}

type RootLevelDummyStruct struct {
	RootLevelFieldA   string
	RootLevelFieldB   string
	FirstLevelSection FirstLevelDummyStruct
}

type FirstLevelDummyStruct struct {
	FirstLevelFieldA string
	FirstLevelFieldB string
}

type ListDummyStruct struct {
	OmittableList []FirstLevelDummyStruct
	RequiredList  []FirstLevelDummyStruct
}

type RegistryDummyStruct struct {
	RegistryField   string
	RegistrySection FirstLevelDummyStruct
}

type ScalarSliceDummyStruct struct {
	Fields []string
}

type NestedDummyStruct struct {
	X string
	Y string
}

type RootDummyStruct struct {
	RootA string
	Sub   NestedDummyStruct
	RootB string
}

type EmbeddedSubDummyStruct struct {
	InnerA string
	InnerB string
}

type EmbeddedDummyStruct struct {
	TopLevel string
	*EmbeddedSubDummyStruct
}

type RootSliceDummyStruct struct {
	RootA   string
	Strings []string
}

type RootMapDummyStruct struct {
	RootA  string
	Labels map[string]string
}

type NestedFormatterDummyStruct struct {
	RootA string
	Sub   FormatterStruct
}

type pointerRecvFormatter struct {
	Foo string
}

func (s *pointerRecvFormatter) FormatHuman() (string, error) {
	return "pointer-formatted", nil
}

type NestedPointerFormatterDummyStruct struct {
	RootA string
	Sub   *pointerRecvFormatter
}

type MapDummyStruct struct {
	Fields map[string]string
}

type MapListDummyStruct struct {
	Fields map[string][]string
}

func init() {
	// Registered once for the whole table; only the two registry cases use
	// RegistryDummyStruct, so no other case is affected.
	human.RegisterLayout(reflect.TypeFor[RegistryDummyStruct](), human.Layout{
		Sections: []human.Section{
			{Path: "RegistrySection", Title: "Custom"},
		},
	})
	human.RegisterFormatFunc(func(v RegistryFormatted) (string, error) {
		return "registered-" + v.Foo, nil
	})
}

func TestLayout_ResolveSections(t *testing.T) {
	for _, tc := range []struct {
		name    string
		layout  human.Layout
		want    []human.Section
		wantErr string // substring of the expected error, empty to expect success
	}{
		{
			name:   "empty layout",
			layout: human.Layout{},
			want: []human.Section{
				{Path: "", Title: "", Omittable: false, Main: true},
			},
		},
		{
			name: "non empty layout",
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Foo"},
				},
			},
			want: []human.Section{
				{Path: "", Title: "", Omittable: false, Main: true},
				{Path: "Foo", Title: "", Omittable: false},
			},
		},
		{
			name: "overridden default",
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "", Title: "Default", Main: true},
					{Path: "Foo"},
				},
			},
			want: []human.Section{
				{Path: "", Title: "Default", Omittable: false, Main: true},
				{Path: "Foo", Title: "", Omittable: false},
			},
		},
		{
			name: "main section path",
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Sub", Main: true},
				},
			},
			want: []human.Section{
				{Path: "Sub", Title: "", Omittable: false, Main: true},
			},
		},
		{
			name: "two main sections",
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Sub", Main: true},
					{Path: "", Main: true},
				},
			},
			wantErr: "only one main section allowed",
		},
		{
			name: "out-of-order default",
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Foo"},
					{Path: "", Main: true},
				},
			},
			want: []human.Section{
				{Path: "Foo", Title: "", Omittable: false},
				{Path: "", Title: "", Omittable: false, Main: true},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.layout.ResolveSections()

			if tc.wantErr != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.wantErr)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestLayout_Resolve(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    any
		layout  human.Layout
		want    []human.Block
		wantErr string // substring of the expected error, empty to expect success
	}{
		{
			name: "simple struct",
			data: []DummyStruct{
				{Foo: "foo", Bar: 1},
				{Foo: "bar", Bar: 2},
			},
			want: []human.Block{
				{
					Header: []string{"FOO", "BAR"},
					Rows: [][]string{
						{"foo", "1"},
						{"bar", "2"},
					},
				},
			},
		},
		{
			name: "simple struct without headers",
			data: []DummyStruct{
				{Foo: "foo", Bar: 1},
			},
			layout: human.Layout{
				NoHeaders: true,
			},
			want: []human.Block{
				{
					Header: []string{"FOO", "BAR"},
					Rows: [][]string{
						{"foo", "1"},
					},
					NoHeaders: true,
				},
			},
		},
		{
			name: "slice of pointer to struct",
			data: []*FirstLevelDummyStruct{
				{FirstLevelFieldA: "a", FirstLevelFieldB: "b"},
				{FirstLevelFieldA: "c", FirstLevelFieldB: "d"},
			},
			want: []human.Block{
				{
					Header: []string{"FIRST LEVEL FIELD A", "FIRST LEVEL FIELD B"},
					Rows: [][]string{
						{"a", "b"},
						{"c", "d"},
					},
				},
			},
		},
		{
			name: "slice with nil struct item",
			data: []*FirstLevelDummyStruct{
				nil,
				{FirstLevelFieldA: "c", FirstLevelFieldB: "d"},
			},
			want: []human.Block{
				{
					Header: []string{"FIRST LEVEL FIELD A", "FIRST LEVEL FIELD B"},
					Rows: [][]string{
						{"-", "-"},
						{"c", "d"},
					},
				},
			},
		},
		{
			name: "empty string cell formatted",
			data: []DummyStruct{
				{Foo: "", Bar: 1},
			},
			want: []human.Block{
				{
					Header: []string{"FOO", "BAR"},
					Rows: [][]string{
						{"-", "1"},
					},
				},
			},
		},
		{
			name: "struct default layout",
			data: DummyStruct{Foo: "foo", Bar: 1},
			want: []human.Block{
				{
					Rows: [][]string{
						{"Foo", "foo"},
						{"Bar", "1"},
					},
				},
			},
		},
		{
			name: "pointer to struct",
			data: &DummyStruct{Foo: "foo", Bar: 1},
			want: []human.Block{
				{
					Rows: [][]string{
						{"Foo", "foo"},
						{"Bar", "1"},
					},
				},
			},
		},
		{
			name: "nil pointer",
			data: (*DummyStruct)(nil),
			want: []human.Block{
				{
					Rows: [][]string{
						{"-"},
					},
				},
			},
		},
		{
			name: "untyped nil",
			data: nil,
			want: []human.Block{
				{
					Rows: [][]string{
						{"-"},
					},
				},
			},
		},
		{
			name: "multi-level pointer to struct",
			data: new(new(&DummyStruct{Foo: "foo", Bar: 1})),
			want: []human.Block{
				{
					Rows: [][]string{
						{"Foo", "foo"},
						{"Bar", "1"},
					},
				},
			},
		},
		{
			name: "formatter value",
			data: FormatterStruct{Foo: "ignored"},
			want: []human.Block{
				{
					Rows: [][]string{
						{"cell-formatted"},
					},
				},
			},
		},
		{
			name: "scalar",
			data: 42,
			want: []human.Block{
				{
					Rows: [][]string{
						{"42"},
					},
				},
			},
		},
		{
			name: "struct with titled struct section",
			data: RootLevelDummyStruct{
				RootLevelFieldA: "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA",
				RootLevelFieldB: "aaaaaaaa-aaaaaa-aaaaaa",
				FirstLevelSection: FirstLevelDummyStruct{
					FirstLevelFieldA: "BBBBBBBB-BBBB-BBBB-BBBB-BBBBBBBBBBBB",
					FirstLevelFieldB: "BBBBB",
				},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "FirstLevelSection", Title: "First Level"},
				},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootLevelFieldA", "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA"},
						{"RootLevelFieldB", "aaaaaaaa-aaaaaa-aaaaaa"},
					},
				},
				{
					Title: "First Level",
					Rows: [][]string{
						{"FirstLevelFieldA", "BBBBBBBB-BBBB-BBBB-BBBB-BBBBBBBBBBBB"},
						{"FirstLevelFieldB", "BBBBB"},
					},
				},
			},
		},
		{
			name: "omittable empty section",
			data: ListDummyStruct{},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "OmittableList", Title: "Omittable List", Omittable: true},
					{Path: "RequiredList", Title: "Required List", Omittable: false},
				},
			},
			// The omittable section is empty so it is dropped, the required one
			// keeps its header-only table.
			want: []human.Block{
				{
					Title:  "Required List",
					Header: []string{"FIRST LEVEL FIELD A", "FIRST LEVEL FIELD B"},
				},
			},
		},
		{
			name: "omittable empty but allocated slice section",
			data: ListDummyStruct{
				OmittableList: []FirstLevelDummyStruct{},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "OmittableList", Title: "Omittable List", Omittable: true},
					{Path: "RequiredList", Title: "Required List", Omittable: false},
				},
			},
			// An empty-but-allocated slice is still empty for an omittable
			// section (encoding/json omitempty), so it is dropped like the nil one.
			want: []human.Block{
				{
					Title:  "Required List",
					Header: []string{"FIRST LEVEL FIELD A", "FIRST LEVEL FIELD B"},
				},
			},
		},
		{
			name: "omittable non-empty section",
			data: ListDummyStruct{
				OmittableList: []FirstLevelDummyStruct{
					{FirstLevelFieldA: "x", FirstLevelFieldB: "y"},
				},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "OmittableList", Title: "Omittable List", Omittable: true},
					{Path: "RequiredList", Title: "Required List", Omittable: false},
				},
			},
			want: []human.Block{
				{
					Title:  "Omittable List",
					Header: []string{"FIRST LEVEL FIELD A", "FIRST LEVEL FIELD B"},
					Rows: [][]string{
						{"x", "y"},
					},
				},
				{
					Title:  "Required List",
					Header: []string{"FIRST LEVEL FIELD A", "FIRST LEVEL FIELD B"},
				},
			},
		},
		{
			name: "scalar slice section",
			data: ScalarSliceDummyStruct{
				Fields: []string{"poweron", "backup"},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Fields", Title: "Allowed"},
				},
			},
			want: []human.Block{
				{
					Title: "Allowed",
					Rows: [][]string{
						{"[poweron backup]"},
					},
				},
			},
		},
		{
			name: "map section",
			data: MapDummyStruct{
				Fields: map[string]string{
					"b": "two",
					"a": "one",
				},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Fields", Title: "Fields"},
				},
			},
			want: []human.Block{
				{
					Title: "Fields",
					Rows: [][]string{
						{"a", "one"},
						{"b", "two"},
					},
				},
			},
		},
		{
			name: "map section with slice value",
			data: MapListDummyStruct{
				Fields: map[string][]string{
					"b": {"y", "x"},
					"a": {"one"},
				},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Fields", Title: "Fields"},
				},
			},
			want: []human.Block{
				{
					Title: "Fields",
					Rows: [][]string{
						{"a.0", "one"},
						{"b.0", "y"},
						{"b.1", "x"},
					},
				},
			},
		},
		{
			name: "flattened struct fields",
			data: RootDummyStruct{
				RootA: "aaa",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
				RootB: "bbb",
			},
			layout: human.Layout{},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"Sub.X", "one"},
						{"Sub.Y", "two"},
						{"RootB", "bbb"},
					},
				},
			},
		},
		{
			name: "embedded struct fields flattened",
			data: EmbeddedDummyStruct{
				TopLevel:               "top",
				EmbeddedSubDummyStruct: &EmbeddedSubDummyStruct{InnerA: "a", InnerB: "b"},
			},
			// Anonymous fields promote to the parent level, no "Embedded." prefix.
			want: []human.Block{
				{
					Rows: [][]string{
						{"TopLevel", "top"},
						{"InnerA", "a"},
						{"InnerB", "b"},
					},
				},
			},
		},
		{
			name: "nil embedded pointer flattened away",
			data: EmbeddedDummyStruct{
				TopLevel: "top",
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"TopLevel", "top"},
					},
				},
			},
		},
		{
			name: "table default columns flatten embedded fields",
			data: []EmbeddedDummyStruct{
				{
					TopLevel:               "top",
					EmbeddedSubDummyStruct: &EmbeddedSubDummyStruct{InnerA: "a", InnerB: "b"},
				},
			},
			layout: human.Layout{},
			want: []human.Block{
				{
					Header: []string{"TOP LEVEL", "INNER A", "INNER B"},
					Rows: [][]string{
						{"top", "a", "b"},
					},
				},
			},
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
					{Path: "", Title: "A", Main: true},
					{Path: "Sub", Title: "B", Omittable: true},
					{Path: "RootB", Title: "C"},
				},
			},
			// The skipped omittable section leaves no block at all.
			want: []human.Block{
				{
					Title: "A",
					Rows: [][]string{
						{"RootA", "aaa"},
					},
				},
				{
					Title: "C",
					Rows: [][]string{
						{"bbb"},
					},
				},
			},
		},
		{
			name: "section footer drawn below the block",
			data: RootDummyStruct{
				RootA: "aaa",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "RootA", Title: "A", Footer: "WARNING: shown only once"},
				},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"Sub.X", "one"},
						{"Sub.Y", "two"},
						{"RootB", "-"},
					},
				},
				{
					Title: "A",
					Rows: [][]string{
						{"aaa"},
					},
					Footer: "WARNING: shown only once",
				},
			},
		},
		{
			name: "dotted section path",
			data: RootDummyStruct{
				RootA: "aaa",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
				RootB: "bbb",
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Sub.Y", Title: "Y"},
				},
			},
			// Sub.Y is claimed by the section, Sub.X keeps flattening into
			// the main block.
			want: []human.Block{
				{Rows: [][]string{{"RootA", "aaa"}, {"Sub.X", "one"}, {"RootB", "bbb"}}},
				{Title: "Y", Rows: [][]string{{"two"}}},
			},
		},
		{
			name: "section derives title from path",
			data: RootDummyStruct{
				RootA: "aaa",
				RootB: "bbb",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "RootB"}, // no Title: derived from the field name
				},
			},
			// Layout.ResolveSections prepends the main block; only the selected
			// path is claimed, the rest flattens into it.
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"Sub.X", "one"},
						{"Sub.Y", "two"},
					},
				},
				{
					Title: "Root B",
					Rows: [][]string{
						{
							"bbb",
						},
					},
				},
			},
		},
		{
			name: "section derives dotted title from path",
			data: RootDummyStruct{
				RootA: "aaa",
				RootB: "bbb",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Sub.X"},
				},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"Sub.Y", "two"},
						{"RootB", "bbb"},
					},
				},
				{
					Title: "Sub - X",
					Rows: [][]string{
						{"one"},
					},
				},
			},
		},
		{
			// A Main section with a path renders its field as the whole payload
			// (Create*Response wrappers rely on this).
			name: "main section renders field as payload",
			data: RootDummyStruct{
				RootA: "aaa",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
				RootB: "bbb",
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "Sub", Main: true},
				},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"X", "one"},
						{"Y", "two"},
					},
				},
			},
		},
		{
			name: "nested formatter struct rendered inline",
			data: NestedFormatterDummyStruct{
				RootA: "aaa",
				Sub:   FormatterStruct{Foo: "ignored"},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"Sub", "cell-formatted"},
					},
				},
			},
		},
		{
			name: "nested pointer-receiver formatter rendered inline",
			data: NestedPointerFormatterDummyStruct{
				RootA: "aaa",
				Sub:   &pointerRecvFormatter{Foo: "x"},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"Sub", "pointer-formatted"},
					},
				},
			},
		},
		{
			name: "dotted section path for a whole struct",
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
			// Claiming the whole Sub struct also prunes its leaves from the main
			// block, not just the exact dotted path.
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"RootB", "bbb"},
					},
				},
				{
					Title: "Sub",
					Rows: [][]string{
						{"X", "one"},
						{"Y", "two"},
					},
				},
			},
		},
		{
			name: "flattened slice fields",
			data: RootSliceDummyStruct{
				RootA:   "aaa",
				Strings: []string{"s1", "s2"},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"Strings.0", "s1"},
						{"Strings.1", "s2"},
					},
				},
			},
		},
		{
			name: "flattened map fields",
			data: RootMapDummyStruct{
				RootA: "aaa",
				Labels: map[string]string{
					"b": "two",
					"a": "one",
				},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"Labels.a", "one"},
						{"Labels.b", "two"},
					},
				},
			},
		},
		{
			name: "nil composite field dropped",
			data: RootSliceDummyStruct{
				RootA: "aaa",
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
					},
				},
			},
		},
		{
			name: "flat table with fields",
			data: []DummyStruct{
				{Foo: "f", Bar: 1},
				{Foo: "b", Bar: 2},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Main: true, Fields: []human.Field{{Path: "Bar"}}},
				},
			},
			want: []human.Block{
				{
					Header: []string{"BAR"},
					Rows: [][]string{
						{"1"},
						{"2"},
					},
				},
			},
		},
		{
			name: "table cells render slices",
			data: []CellDummyStruct{
				{Name: "a", Tags: []string{"x", "y"}, Servers: []CellDummyInner{{ID: "1"}, {ID: "2"}}},
				{Name: "b"},
			},
			// Scalar slices inline, nil slices fold to "-", composite slices count.
			want: []human.Block{
				{
					Header: []string{"NAME", "TAGS", "NIL TAGS", "SERVERS"},
					Rows: [][]string{
						{"a", "[x y]", "-", "2"},
						{"b", "-", "-", "-"},
					},
				},
			},
		},
		{
			name: "table column with explicit label",
			data: []DummyStruct{
				{Foo: "f", Bar: 1},
				{Foo: "b", Bar: 2},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Main: true, Fields: []human.Field{{Path: "Bar", Label: "Size"}}},
				},
			},
			want: []human.Block{
				{
					Header: []string{"Size"},
					Rows: [][]string{
						{"1"},
						{"2"},
					},
				},
			},
		},
		{
			name: "table column with dotted path",
			data: []RootDummyStruct{
				{RootA: "a", Sub: NestedDummyStruct{X: "x", Y: "y"}},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Main: true, Fields: []human.Field{{Path: "RootA"}, {Path: "Sub.X"}}},
				},
			},
			want: []human.Block{
				{
					Header: []string{"ROOT A", "SUB X"},
					Rows: [][]string{
						{"a", "x"},
					},
				},
			},
		},
		{
			name: "table column with nil intermediate",
			data: []NestedPointerFormatterDummyStruct{
				{RootA: "a"},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Main: true, Fields: []human.Field{{Path: "Sub.Foo"}}},
				},
			},
			// The path is valid, but this item's Sub is nil: the cell degrades
			// to "-" instead of failing the whole table.
			want: []human.Block{
				{
					Header: []string{"SUB FOO"},
					Rows: [][]string{
						{"-"},
					},
				},
			},
		},
		{
			name: "struct lines filtered",
			data: RootDummyStruct{
				RootA: "aaa",
				Sub:   NestedDummyStruct{X: "one", Y: "two"},
				RootB: "bbb",
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Main: true, Fields: []human.Field{{Path: "RootA"}, {Path: "Sub.X"}}},
				},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"RootA", "aaa"},
						{"Sub.X", "one"},
					},
				},
			},
		},
		{
			name: "selected composite subtree flattens",
			data: RootSliceDummyStruct{
				RootA:   "a",
				Strings: []string{"s1", "s2"},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Main: true, Fields: []human.Field{{Path: "Strings"}}},
				},
			},
			want: []human.Block{
				{
					Rows: [][]string{
						{"Strings.0", "s1"},
						{"Strings.1", "s2"},
					},
				},
			},
		},
		{
			name: "explicit layout overrides registry",
			data: RegistryDummyStruct{
				RegistryField:   "value",
				RegistrySection: FirstLevelDummyStruct{FirstLevelFieldA: "aaa", FirstLevelFieldB: "bbb"},
			},
			layout: human.Layout{
				Sections: []human.Section{
					{Path: "RegistrySection", Title: "Explicit"},
				},
			},
			want: []human.Block{
				{Rows: [][]string{{"RegistryField", "value"}}},
				{Title: "Explicit", Rows: [][]string{{"FirstLevelFieldA", "aaa"}, {"FirstLevelFieldB", "bbb"}}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.layout.Resolve(tc.data)

			if tc.wantErr != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.wantErr)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
