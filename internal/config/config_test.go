package config_test

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigOutputSchemaPattern(t *testing.T) {
	field, ok := reflect.TypeFor[config.Config]().FieldByName("Output")
	require.True(t, ok)
	tag := field.Tag.Get("jsonschema")

	var pattern string
	for part := range strings.SplitSeq(tag, ",") {
		if rest, ok := strings.CutPrefix(part, "pattern="); ok {
			pattern = rest
		}
	}
	require.NotEmpty(t, pattern)

	re := regexp.MustCompile(pattern)
	for _, value := range []string{
		"human",
		"wide",
		"json",
		"json=",
		"json=pretty",
		"yaml",
		"human=Name",
		"human=Name,ID",
		"wide=Name",
		"template={{ .Name }}",
		"template={{ .Name }}\n{{ .ID }}",
	} {
		assert.True(t, re.MatchString(value), "expected valid output %q", value)
	}

	for _, value := range []string{
		"",
		"template",
		"template=",
		"json=invalid",
		"invalid",
		"humanx",
	} {
		assert.False(t, re.MatchString(value), "expected invalid output %q", value)
	}
}
