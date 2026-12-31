// Print a new help entry and a sample result for a fictional backup tool.
package main

import (
	"fmt"

	"github.com/j2-ms/cli"
)

func main() {
	history := cli.Command{Text: "shelf history notes", Description: "Find an earlier copy"}
	check := cli.Command{Text: "shelf check notes", Description: "Check a backup before restoring it"}

	help := cli.Section{Title: "Backups", Commands: []cli.Command{history, check}}
	result := cli.Section{
		Title:  "Latest backup of notes",
		Fields: []cli.Field{{Label: "Host", Value: "cedar"}},
		Checks: []cli.Check{
			{Name: "File list", Result: cli.Passed},
			{Name: "File contents", Result: cli.Unverified, Detail: "I couldn't open the saved files. The backup may be incomplete."},
		},
		Steps: []cli.NextStep{{Title: "Find a verified copy", Literal: history.Text}},
	}

	view := cli.Renderer{Width: 44}
	fmt.Print(view.Render(help, result))
}
