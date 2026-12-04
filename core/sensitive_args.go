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

// argIsSensitive reports whether the named argument maps to a Sensitive ArgSpec.
// It handles nested and indexed paths the same way redactArgs does.
func argIsSensitive(specs ArgSpecs, name string) bool {
	for _, spec := range specs {
		if spec.Sensitive && overlapsArgPath(spec.Name, name) {
			return true
		}
	}

	return false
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
