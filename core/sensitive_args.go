package core

import (
	"slices"
	"strings"
)

func redactArgs(specs ArgSpecs, args []string) []string {
	redacted := slices.Clone(args)
	for _, spec := range specs {
		if !spec.Sensitive {
			continue
		}

		for i, arg := range args {
			name, _, named := strings.Cut(arg, "=")
			switch {
			case !named && spec.Positional:
				redacted[i] = "REDACTED"
			case named && overlapsArgPath(spec.Name, name):
				redacted[i] = name + "=REDACTED"
			}
		}
	}

	return redacted
}

// An argument may set an entire object containing a sensitive field.
// Compare the shared path segments so both objects and individual fields are masked.
func overlapsArgPath(spec, name string) bool {
	specParts, nameParts := strings.Split(spec, "."), strings.Split(name, ".")
	for i := range min(len(specParts), len(nameParts)) {
		switch specParts[i] {
		case nameParts[i], sliceSchema, mapSchema:
		default:
			return false
		}
	}

	return true
}
