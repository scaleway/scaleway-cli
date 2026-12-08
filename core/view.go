package core

import (
	human "github.com/scaleway/scaleway-cli/v2/core/human"
)

// View hydrates human.Layout
type View struct {
	Title    string
	Fields   []*ViewField
	Sections []*ViewSection
}

type ViewField struct {
	// Label is the string displayed as header or key for a field.
	Label string

	// FieldName is the key used to retrieve the value from a field (or nested field) of a structure.
	FieldName string
}

type ViewSection struct {
	Title       string
	FieldName   string
	HideIfEmpty bool
}

func (v *View) getHumanLayout() *human.Layout {
	if v == nil {
		return nil
	}

	main := human.Section{Path: "", Main: true}
	for _, field := range v.Fields {
		main.Fields = append(main.Fields, human.Field{
			Path:  field.FieldName,
			Label: field.Label,
		})
	}
	sections := []human.Section{main}
	for _, section := range v.Sections {
		sections = append(sections, human.Section{
			Title:     section.Title,
			Path:      section.FieldName,
			Omittable: section.HideIfEmpty,
		})
	}

	return &human.Layout{
		Title:    v.Title,
		Sections: sections,
	}
}
