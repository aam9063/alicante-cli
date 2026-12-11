// Command alicante is the CLI and MCP server that gathers what the Ajuntament
// d'Alacant publishes or allows to be consulted without identifying yourself,
// normalizes it into stable JSON and serves it to people and agents.
//
// This entry point builds the command tree of UX-02: the grouped index, the
// help template and `help TEMA`. It is also the composition root of the TUI
// home (UX-01): internal/cli and internal/tui cannot import each other
// (AGENTS.md §5.1), so the index data crosses here, converted from the cli
// shape to the tui one.
package main

import (
	"io"
	"os"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/cli"
	"github.com/aam9063/alicante-cli/internal/tui"
)

// version is the build version. Release builds override it with
// -ldflags "-X main.version=<tag>".
var version = "0.1.0"

func main() {
	// The TUI home of UX-01 and the screens below the index of TUI-01: the
	// cli gate only calls it when both stdio ends are terminals and the JSON
	// contract flags are unset; a pipe, CI or an agent keeps printing the
	// grouped index (S8).
	cli.RunTUI = func(stdin io.Reader, stdout, stderr io.Writer, groups []cli.IndexGroup, usage func(string) string) int {
		// The screens read through the use-case layer, so the interface owns
		// one App for the time the person stays in it.
		a := app.New(version)
		defer func() { _ = a.Close() }()
		return tui.Run(stdin, stdout, stderr, homeSections(groups), usage, tui.WithLoader(screenLoader(a)))
	}
	os.Exit(cli.Main(version, os.Args[1:], os.Stdout, os.Stderr))
}

// homeSections converts the grouped index from the cli shape into the shape
// the TUI home renders.
func homeSections(groups []cli.IndexGroup) []tui.Section {
	out := make([]tui.Section, 0, len(groups))
	for _, g := range groups {
		s := tui.Section{Title: g.Title, Rows: make([]tui.Row, 0, len(g.Rows))}
		for _, r := range g.Rows {
			s.Rows = append(s.Rows, tui.Row{Number: r.Number, Keys: r.Keys, Desc: r.Desc})
		}
		out = append(out, s)
	}
	return out
}
