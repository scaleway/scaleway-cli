package autocomplete_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/autocomplete"
	"github.com/stretchr/testify/assert"
)

func TestSuggestions(t *testing.T) {
	tests := map[string]struct {
		Response *core.AutocompleteResponse
		Fish     string
		Zsh      string
	}{
		"no description": {
			Response: &core.AutocompleteResponse{
				Suggestions: core.AutocompleteSuggestions{{Value: "id1"}, {Value: "id2"}},
			},
			Fish: "id1\nid2",
			Zsh:  "id1\nid2",
		},
		"with description": {
			Response: &core.AutocompleteResponse{
				Suggestions: core.AutocompleteSuggestions{
					{Value: "id1", Description: "flower1"},
					{Value: "id2"},
				},
			},
			Fish: "id1\tflower1\nid2",
			Zsh:  "id1:flower1\nid2",
		},
		"arg value suggestion": {
			Response: &core.AutocompleteResponse{
				Suggestions: core.AutocompleteSuggestions{
					{Value: "flower-id=id1", Description: "flower1"},
				},
			},
			Fish: "flower-id=id1\tflower1",
			Zsh:  "flower-id=id1:flower1",
		},
		"sanitized description": {
			Response: &core.AutocompleteResponse{
				Suggestions: core.AutocompleteSuggestions{
					{Value: "id1", Description: "flower\t1\n2"},
				},
			},
			Fish: "id1\tflower 1 2",
			Zsh:  "id1:flower 1 2",
		},
		"escaped value": {
			Response: &core.AutocompleteResponse{
				Suggestions: core.AutocompleteSuggestions{
					{Value: "id:1", Description: "flower1"},
				},
			},
			Fish: "id:1\tflower1",
			Zsh:  `id\:1:flower1`,
		},
		"sanitized control characters": {
			Response: &core.AutocompleteResponse{
				Suggestions: core.AutocompleteSuggestions{
					{Value: "id1", Description: "flower\x1b[31m1\r"},
				},
			},
			Fish: "id1\tflower [31m1 ",
			Zsh:  "id1:flower [31m1 ",
		},
		"space kept and control value rejected": {
			Response: &core.AutocompleteResponse{
				Suggestions: core.AutocompleteSuggestions{
					{Value: "species=virginia bluebell", Description: "spaced"},
					{Value: "id\x1b[31m2"},
					{Value: "id3", Description: "safe"},
				},
			},
			Fish: "species=virginia bluebell\tspaced\nid3\tsafe",
			Zsh:  "species=virginia bluebell:spaced\nid3:safe",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.Fish, autocomplete.FishSuggestions(tc.Response))
			assert.Equal(t, tc.Zsh, autocomplete.ZshSuggestions(tc.Response))
		})
	}
}

func TestTrimText(t *testing.T) {
	type testCase struct {
		Script        string
		TrimmedScript string
	}

	run := func(tc *testCase) func(*testing.T) {
		return func(t *testing.T) {
			t.Helper()
			result := autocomplete.TrimText(tc.Script)
			assert.Equal(t, tc.TrimmedScript, result)
		}
	}

	t.Run("empty script", run(&testCase{
		Script:        "",
		TrimmedScript: "",
	}))
	t.Run("no indentation on first line", run(&testCase{
		Script: `aaaaa
		bb bb bbbbb
            ccccccccc`,
		TrimmedScript: `aaaaa
		bb bb bbbbb
            ccccccccc`,
	}))
	t.Run("trim start, end, left", run(&testCase{
		Script: `
	aaaaa
		b bbbbbbbb
			ccccccccc
	
	`,
		TrimmedScript: `aaaaa
	b bbbbbbbb
		ccccccccc`,
	}))
	t.Run("trim mix of spaces and tabs", run(&testCase{
		Script: `
  	  	aaa  aa
  	  		bb bbbbbbb
  	  			ccccccc	cc
  	  	
  	  	`,
		TrimmedScript: `aaa  aa
	bb bbbbbbb
		ccccccc	cc`,
	}))
	t.Run("trim bash script", run(&testCase{
		Script: `
			_scw()
			{
				output=$(scw autocomplete complete bash "$COMP_LINE" "$COMP_CWORD" "${COMP_WORDS[@]}")
				COMPREPLY=($output)
				[[ $COMPREPLY == *= ]] && compopt -o nospace
				return
			}
			complete -F _scw scw
		`,
		TrimmedScript: `_scw()
{
	output=$(scw autocomplete complete bash "$COMP_LINE" "$COMP_CWORD" "${COMP_WORDS[@]}")
	COMPREPLY=($output)
	[[ $COMPREPLY == *= ]] && compopt -o nospace
	return
}
complete -F _scw scw`,
	}))
}
