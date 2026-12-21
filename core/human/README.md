# core/human — the human-readable output renderer

`core/human` renders any Go value as terminal-friendly text: the tables behind
`scw instance server list`, the keyed lists behind `scw instance server get`,
etc.

Two entry points:

- `Render(data, layouts...)` a whole value: resolves a `Layout`, breaks the
  data into `Block`s, draws them.
- `Format(data)` — renders one value into one string (a cell, a leaf, an
  error or hint line).

The engine has three moving parts:

- the **layout system** (`layout.go`): transforming a payload into blocks;
- the **format functions** (`format.go`): how a single value renders;
- the **rendering step** (`human.go`): how a resolved block becomes text.

## Layout system

### Layout: the shape of the output

```go
type Layout struct {
	Title       string    // rendered alone above everything
	NoHeaders   bool      // drop table header rows
	NoShrinking bool      // keep every column regardless of terminal width
	Sections    []Section // the blocks of the output
}
```

`Render` uses the given layout or looks one up in the registry
(`RegisterLayout(t, l)`) for the data's type. `Resolve` passes the payload
through two gates first: a leaf value escapes to a single cell, and pointers
are dereferenced (nil → one `-` cell). Then the payload kind decides the
shape:

- **slice / array** renders exactly one section, no `Path`; the section renders a
  table of the items (or an inlined scalar slice);
- **struct / map** renders one block per section; a section with a `Path` renders that
  subtree, the rest flattens into the other blocks.

### Block: one resolved section

`Section.Resolve` turns a section into a `Block`: table (header + rows), keyed
list rows, or single cell, plus `Title` and `Footer`. `Render` draws the
blocks: table blocks are first projected onto the columns that fit the
terminal width (`FitColumns` with the chrome derived from the table styling
via `CurrentTableChrome`; `NoShrinking` disables it), then rendered. An empty
block draws nothing; `Render` joins the non-empty blocks with a blank line.

### Section: one logical part of the data

```go
type Section struct {
	Path       string  // dotted path into the payload; empty = data root
	Main       bool    // the main section, at most one
	Title      string  // header, omitted if empty; derived from Path when not Main
	Omittable  bool    // skip the block when the payload is empty
	Fields     []Field // table columns, or selected struct/map lines
	Footer     string  // free text below the block
}
```

A section with a `Path` resolves that subtree and the main walk skips those
paths, so no field renders twice. `Omittable` follows `encoding/json`'s
omitempty: zero values, nil pointers and length-zero slices, arrays and maps
render nothing at all.

### Field

```go
type Field struct {
	Path  string // dotted path, e.g. "PlacementGroup.ID" or "Zones.0"
	Label string // overrides the derived header (spacing and real renames; case is applied at draw time)
}
```

In a table, `Fields` select the columns; in a struct or map section they select
the lines to keep. Without `Fields`, a table uses every exported field of
the item: anonymous (embedded) fields contribute their promoted leaf fields,
matching what the list walk emits. Selected fields are validated against the
payload type: an unknown path returns `UnknownFieldError`, so the printer can
suggest the valid fields.

### Format: value-level string-coercion

`Format` converts the iven value into a string. Nil pointers are
represented as `-`, and it supports in order a `FormatFunc` registry (via
`RegisterFormatFunc`), the `Formatter` interface as well as the `error` and
`fmt.Stringer` as fallback.

#### EnumFormats: enum-specific shortcut

`EnumFormats` and `RegisterEnumFormat` are shortcuts for overriding the value or
setting colors for enum types as this is a frequent need.

#### FormatCell: table-specific alternative

`FormatCell` is an alternative formatting function used to coerce values in
a tbale context, which supports `RegisterFormatCellFunc` in addition to the
standard `Format` interfaces.
