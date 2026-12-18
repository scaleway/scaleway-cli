package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/scaleway/scaleway-cli/v2/commands"
	"github.com/scaleway/scaleway-cli/v2/internal/qa"
)

func main() {
	cmds := commands.GetCommands(context.Background())
	errors := qa.LintCommands(cmds)

	style := lipgloss.NewStyle().Bold(true)

	lipgloss.Println(style.Render("Errors:"))
	for _, err := range errors {
		lipgloss.Println(err)
	}

	errorCounts := map[string]int{}
	for _, err := range errors {
		errorCounts[fmt.Sprintf("%T", err)]++
	}

	lipgloss.Println("")
	lipgloss.Println(style.Render("Summary:"))
	t := table.New()
	t.Headers("Key", "Count")
	for key, count := range errorCounts {
		t.Row(strings.TrimPrefix(key, "*qa."), strconv.Itoa(count))
	}
	lipgloss.Println(t.Render())
}
