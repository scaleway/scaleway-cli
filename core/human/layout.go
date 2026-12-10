package human

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/scaleway/scaleway-sdk-go/strcase"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var layoutRegistry sync.Map

// RegisterLayout stores a custom layout for a particular type. This custom
// layout sections will override the default ones, and be eventually
// overridden by the render layout themselves.
func RegisterLayout(t reflect.Type, l Layout) {
	layoutRegistry.Store(t, l)
}

// Layout describes the structure of the rendered data. Sections define
// blocks that will be rendered individually from the data in their path.
// Sections order is conserved, with the main section being prepended if
// it isn't found in the list.
type Layout struct {
	// Title, when set, is rendered on its own line above the whole output.
	Title string

	// NoHeaders skips the header row of table blocks.
	NoHeaders bool

	// NoShrinking keeps every table column regardless of the terminal width.
	NoShrinking bool

	Sections []Section
}

func (l Layout) Resolve(data any) ([]Block, error) {
	if data == nil {
		return singleCell("-"), nil
	}

	value := reflect.ValueOf(data)

	// A formattable value on its raw type escapes to a single-cell block.
	// This is the main escape hatch for whole values that want a non-standard
	// rendering.
	if isLeaf(value.Type()) {
		str, err := Format(data)
		if err != nil {
			return nil, err
		}

		return singleCell(str), nil
	}

	for {
		if value.Kind() != reflect.Pointer {
			break
		}

		if value.IsNil() {
			return singleCell("-"), nil
		}

		value = value.Elem()
	}

	data = value.Interface()

	// Resolve the section list.
	sections, err := l.ResolveSections()
	if err != nil {
		return nil, err
	}

	switch value.Kind() {
	// A slice or array is a single pathless section, rendered as a table.
	case reflect.Slice, reflect.Array:
		if len(sections) != 1 {
			return nil, fmt.Errorf("found %d sections for %T payload", len(sections), data)
		}

		if sections[0].Path != "" {
			return nil, fmt.Errorf("unknown path %q for %T payload", sections[0].Path, data)
		}

		block, err := sections[0].Resolve(data, nil)
		if err != nil {
			return nil, fmt.Errorf("rendering section: %w", err)
		}
		if block.Empty() {
			return nil, nil
		}

		block.NoHeaders = l.NoHeaders

		return []Block{block}, nil

	// A struct resolves into one block per section.
	case reflect.Struct:
		claimed := make(map[string]bool, len(sections))
		for _, section := range sections {
			if section.Path != "" {
				claimed[section.Path] = true
			}
		}

		blocks := make([]Block, 0, len(sections))
		for i, section := range sections {
			sectionData := data
			if section.Path != "" {
				var err error
				sectionData, err = valueAtPath(data, section.Path)
				if err != nil {
					return nil, fmt.Errorf("path %q not found in %T: %w", section.Path, data, err)
				}
			}

			block, err := section.Resolve(sectionData, claimed)
			if err != nil {
				return nil, fmt.Errorf("rendering section %d: %w", i, err)
			}
			if !block.Empty() {
				block.NoHeaders = l.NoHeaders
				blocks = append(blocks, block)
			}
		}

		return blocks, nil
	}

	return nil, fmt.Errorf("unresolvable type %T", data)
}

// ResolveSections returns the layout's sections following Layout.Sections rules.
func (l Layout) ResolveSections() ([]Section, error) {
	var mains []int
	for i, s := range l.Sections {
		if s.Main {
			mains = append(mains, i)
		}
	}

	if len(mains) > 1 {
		return nil, fmt.Errorf("only one main section allowed, found %v", mains)
	}

	var sections []Section
	if len(mains) == 0 {
		sections = append(sections, Section{
			Path: "",
			Main: true,
		})
	}

	return append(sections, l.Sections...), nil
}

type Section struct {
	// Path is the dotted-path to the field composing the section in the data. An
	// empty field denotes the data root.
	Path string

	// Main marks this section as the layout's main section. At most one main
	// section is allowed in a layout, and if not found it will be prepended
	// with an empty Path.
	Main bool

	// Title is the string for the section's header. It will be omitted if empty.
	Title string

	// Omittable controls whether the section is rendered when empty.
	Omittable bool

	// Fields limits the section to the selected dotted field paths: for a
	// table it selects the columns, for a struct or map it selects the lines.
	// Empty means all fields.
	Fields []Field

	// Footer is free text drawn below the block, after a blank line.
	Footer string
}

// Resolve renders section into a block from data, without drawing. claimed
// tracks the dotted paths resolved as their own section so the flattening
// skips them. An omitted or empty section resolves to an empty block, a slice
// or array to a table, and a struct or map to a list of keyed rows.
func (s Section) Resolve(data any, claimed map[string]bool) (Block, error) {
	value := reflect.ValueOf(data)
	for value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	if s.Omittable && isOmittable(value) {
		return Block{}, nil
	}

	block := Block{Title: s.Title}
	if block.Title == "" && !s.Main {
		block.Title = deriveTitle(s.Path)
	}

	// isLeaf on the raw data type, not the dereferenced one: errors and
	// Formatter methods often hang on the pointer.
	var err error
	if !value.IsValid() || isLeaf(reflect.TypeOf(data)) {
		str, err := Format(data)
		if err != nil {
			return Block{}, err
		}
		block.Rows = [][]string{{str}}
	} else {
		switch value.Kind() {
		case reflect.Slice, reflect.Array:
			itemType := value.Type().Elem()
			for itemType.Kind() == reflect.Pointer {
				itemType = itemType.Elem()
			}
			switch itemType.Kind() {
			case reflect.Struct:
				block.Header, block.Rows, err = s.resolveTable(value)
				if err != nil {
					return Block{}, err
				}
			default:
				// Non-struct item slices inline: []string -> "[a b]", nil -> "[]".
				str, err := Format(data)
				if err != nil {
					return Block{}, err
				}
				block.Rows = [][]string{{str}}
			}
		case reflect.Map, reflect.Struct:
			block.Rows, err = s.resolveList(value, claimed)
			if err != nil {
				return Block{}, err
			}
		default:
			return block, fmt.Errorf("unresolvable type %T", value.Interface())
		}
	}

	block.Footer = s.Footer

	return block, nil
}

// resolveList renders a struct or map section into dotted keyed rows: one walk
// flattens composite values into dotted keys, formats formattable leaves in
// place, and skips paths claimed by other sections. Maps are just walked as
// keyed leaves.
func (s Section) resolveList(value reflect.Value, claimed map[string]bool) ([][]string, error) {
	valueType := value.Type()
	for valueType.Kind() == reflect.Pointer {
		valueType = valueType.Elem()
	}
	if valueType.Kind() == reflect.Struct {
		if err := validateFields(valueType, s.Fields); err != nil {
			return nil, err
		}
	}

	var rows [][]string
	err := walk(value, "", func(path string, node reflect.Value) (bool, error) {
		if path != "" && claimed[joinKeys(s.Path, path)] {
			return false, nil
		}

		// Field selection keeps only the selected subtrees: a node above
		// one still descends, a branch without selection is pruned.
		if len(s.Fields) > 0 && path != "" {
			under := false
			for _, f := range s.Fields {
				if path == f.Path || strings.HasPrefix(path, f.Path+".") {
					under = true

					break
				}
			}
			if !under {
				for _, f := range s.Fields {
					if strings.HasPrefix(f.Path, path+".") {
						return true, nil
					}
				}

				return false, nil
			}
		}

		// Leaves render in place; everything else descends into dotted rows.
		// Slices are never leaves, so a walk always flattens them into
		// indexed rows; scalar-slice inlining lives in the section, cell and
		// layout resolvers.
		if isLeaf(node.Type()) {
			str, err := Format(node.Interface())
			if err != nil {
				return false, err
			}
			rows = append(rows, []string{path, str})

			return false, nil
		}

		return true, nil
	})
	if err != nil {
		return nil, err
	}

	return rows, nil
}

// resolveTable renders a slice or array section as a table. With no selected
// Fields the item's fields become the columns; values are formatted per cell.
func (s Section) resolveTable(value reflect.Value) ([]string, [][]string, error) {
	itemType := value.Type().Elem()
	for itemType.Kind() == reflect.Pointer {
		itemType = itemType.Elem()
	}

	// Resolve the selected fields. If no field was selected, initialize the
	// list with the item's fields.
	fields := s.Fields
	if len(s.Fields) == 0 {
		fields = defaultTableFields(itemType)
	}

	if itemType.Kind() == reflect.Struct {
		if err := validateFields(itemType, fields); err != nil {
			return nil, nil, err
		}
	}

	header := make([]string, len(fields))
	for fieldIndex, field := range fields {
		header[fieldIndex] = field.getLabel()
	}

	var rows [][]string
	for index := range value.Len() {
		item := value.Index(index)

		// Dereference the item's value until it is either nil or not a
		// pointer so we can access the underlying's fields.
		for (item.Kind() == reflect.Pointer || item.Kind() == reflect.Interface) && !item.IsNil() {
			item = item.Elem()
		}
		isNil := item.Kind() == reflect.Pointer || item.Kind() == reflect.Interface

		row := make([]string, len(fields))
		for fieldIndex, field := range fields {
			if isNil {
				row[fieldIndex] = "-"

				continue
			}

			cell, err := valueAtPath(item.Interface(), field.Path)
			if err != nil {
				// Field paths are pre-validated, so only per-item missing values
				// (nil intermediate, absent map key) land here: degrade to "-"
				// instead of failing the whole table.
				row[fieldIndex] = "-"

				continue
			}

			str, err := FormatCell(cell)
			if err != nil {
				return nil, nil, err
			}
			row[fieldIndex] = str
		}
		rows = append(rows, row)
	}

	return header, rows, nil
}

// Field selects one column of a table or one line of a struct or map.
type Field struct {
	// Path is the dotted path of the field in the data.
	Path string

	// Label overrides the derived column header. Empty derives it from Path.
	Label string
}

// getLabel returns the field's display label: the explicit Label if set,
// otherwise the Path bash-arg spaced and uppercased.
func (f Field) getLabel() string {
	if f.Label != "" {
		return f.Label
	}

	return deriveLabel(f.Path)
}

// Block is the resolved content of one section, free of any rendering
// concern. It is either a table (Header non-empty, Rows are cells) or a set
// of lines (Header empty, Rows are [key, value] pairs or a single cell).
func isLeaf(t reflect.Type) (ok bool) {
	// A registered format function or formatter interface on this type escapes
	// through Format. getFormatFunc resolves pointer types itself; the
	// interface checks walk pointer levels because *T promotes T's methods but
	// **T promotes nothing.
	if _, ok := getFormatFunc(t); ok {
		return true
	}
	for {
		if t.Implements(reflect.TypeFor[Formatter]()) {
			return true
		}

		if t.Implements(reflect.TypeFor[error]()) {
			return true
		}

		if t.Implements(reflect.TypeFor[fmt.Stringer]()) {
			return true
		}

		if t.Kind() == reflect.Pointer {
			t = t.Elem()

			continue
		}

		break
	}

	switch t.Kind() {
	case reflect.Struct, reflect.Slice, reflect.Array, reflect.Map, reflect.Func, reflect.Chan:
		return false
	default:
		return true
	}
}

// deriveLabel renders a path as an ALL-CAPS column header.
func deriveLabel(path string) string {
	label := strings.ReplaceAll(path, ".", " ")
	label = strcase.ToBashArg(label)
	label = strings.ReplaceAll(label, "-", " ")

	return strings.ToUpper(label)
}

// isOmittable reports whether v is empty per encoding/json's omitempty:
// an invalid or zero value, or a length-zero slice, array or map.
func isOmittable(v reflect.Value) bool {
	// IsZero and Len panic on invalid values or non-container kinds.
	if !v.IsValid() || v.IsZero() {
		return true
	}

	switch v.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() == 0
	default:
		return false
	}
}

// derefType follows pointer types to the concrete type they point to.
func derefType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	return t
}

// defaultTableFields lists the default columns for a table of t: each field
// becomes one column, and anonymous (embedded) fields contribute their
// promoted leaf fields instead of a single column, so tables agree with the
// list walk on embedded structs.
func defaultTableFields(t reflect.Type) []Field {
	t = derefType(t)

	if t.Kind() != reflect.Struct {
		return nil
	}

	fields := []Field(nil)
	for field := range t.Fields() {
		if field.PkgPath != "" {
			continue
		}
		if field.Anonymous {
			fields = append(fields, defaultTableFields(field.Type)...)

			continue
		}
		fields = append(fields, Field{Path: field.Name})
	}

	return fields
}

// validateFields returns an UnknownFieldError for the first selected field
// whose path does not resolve through fields of t.
func validateFields(t reflect.Type, fields []Field) error {
	for _, field := range fields {
		if !hasField(t, field.Path) {
			return &UnknownFieldError{FieldName: field.Path, ValidFields: listFields(t)}
		}
	}

	return nil
}

// hasField reports whether the dotted path resolves through t's fields.
func hasField(t reflect.Type, path string) bool {
	for part := range strings.SplitSeq(path, ".") {
		t = derefType(t)
		if t.Kind() != reflect.Struct {
			return false
		}

		field, ok := t.FieldByName(part)
		if !ok {
			return false
		}
		t = field.Type
	}

	return true
}

// listFields returns the selectable dotted field paths of t: structs recurse,
// other leaves (scalars, slices, maps) contribute their own path.
func listFields(t reflect.Type) []string {
	t = derefType(t)

	res := []string(nil)
	collectFields(t, "", &res)

	return res
}

func collectFields(t reflect.Type, prefix string, res *[]string) {
	t = derefType(t)

	if t.Kind() == reflect.Struct {
		for field := range t.Fields() {
			if field.PkgPath != "" {
				continue
			}

			parent := prefix
			if !field.Anonymous {
				parent = joinKeys(prefix, field.Name)
			}
			collectFields(field.Type, parent, res)
		}

		return
	}

	if prefix != "" {
		*res = append(*res, prefix)
	}
}

// deriveTitle renders a section's dotted path as a titled section header.
func deriveTitle(path string) string {
	v := path
	v = strcase.ToBashArg(v)
	v = strings.ReplaceAll(v, "-", " ")
	v = strings.ReplaceAll(v, ".", " - ")
	v = cases.Title(language.English).String(v)

	return v
}

// walk visits value depth-first, calling f for each step. if f returns true, walk
// will descend into the elements of the current value (struct fields, slice items,
// map values, etc), while maintaning the dotted-path of the current field in keys.
func walk(
	value reflect.Value,
	keys string,
	f func(keys string, value reflect.Value) (bool, error),
) error {
	if (value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface) && value.IsNil() {
		return nil
	}

	descend, err := f(keys, value)
	if err != nil {
		return err
	}
	if !descend {
		return nil
	}

	switch value.Kind() {
	case reflect.Pointer, reflect.Interface:
		return walk(value.Elem(), keys, f)

	case reflect.Struct:
		for i := range value.NumField() {
			field := value.Type().Field(i)
			if !value.Field(i).CanInterface() {
				// Unexported fields cannot be turned into an interface by the
				// visitor; reflect would panic on Interface(). Match
				// encoding/json, which still flattens the promoted exported
				// fields of an anonymous embedded struct or pointer (e.g. a
				// *customServer embed) even when its own type is unexported.
				// NOTE: we only descend into struct-like embeds; an unexported
				// leaf could not be formatted anyway.
				if !field.Anonymous {
					continue
				}
				switch value.Field(i).Kind() {
				case reflect.Struct, reflect.Pointer, reflect.Interface:
				default:
					continue
				}
			}
			parent := keys
			if !field.Anonymous {
				parent = joinKeys(keys, field.Name)
			}
			err := walk(value.Field(i), parent, f)
			if err != nil {
				return err
			}
		}

		return nil

	case reflect.Slice, reflect.Array:
		for i := range value.Len() {
			err := walk(value.Index(i), joinKeys(keys, strconv.Itoa(i)), f)
			if err != nil {
				return err
			}
		}

		return nil

	case reflect.Map:
		mapKeys := value.MapKeys()
		slices.SortFunc(mapKeys, func(i, j reflect.Value) int {
			return strings.Compare(i.String(), j.String())
		})
		for _, mapKey := range mapKeys {
			err := walk(value.MapIndex(mapKey), joinKeys(keys, mapKey.String()), f)
			if err != nil {
				return err
			}
		}

		return nil

	default:
		// Leaf: f already decided whether to descend.
		return nil
	}
}

// joinKeys appends part to keys, dropping the separator at the root.
func joinKeys(keys, part string) string {
	if keys == "" {
		return part
	}

	return keys + "." + part
}

// valueAtPath returns the value at the given dotted path, dereferencing
// pointers and interfaces along the way.
func valueAtPath(data any, path string) (any, error) {
	value := reflect.ValueOf(data)

	for part := range strings.SplitSeq(path, ".") {
		for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
			if value.IsNil() {
				return nil, fmt.Errorf("path %q not found in %T: nil value", path, data)
			}
			value = value.Elem()
		}

		switch value.Kind() {
		case reflect.Struct:
			value = value.FieldByName(part)
		case reflect.Slice, reflect.Array:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= value.Len() {
				return nil, pathNotFound(path, data)
			}
			value = value.Index(index)
		case reflect.Map:
			value = value.MapIndex(reflect.ValueOf(part))
		default:
			return nil, pathNotFound(path, data)
		}
		if !value.IsValid() || !value.CanInterface() {
			return nil, pathNotFound(path, data)
		}
	}

	return value.Interface(), nil
}

// pathNotFound reports a dotted path component that does not resolve in data.
func pathNotFound(path string, data any) error {
	return fmt.Errorf("path %q not found in %T", path, data)
}
