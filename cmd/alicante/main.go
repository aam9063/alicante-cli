// Command alicante is the CLI and MCP server that gathers what the Ajuntament
// d'Alacant publishes or allows to be consulted without identifying yourself,
// normalizes it into stable JSON and serves it to people and agents.
//
// This entry point builds the command tree of UX-02: the grouped index, the
// help template and `help TEMA`. It is also the composition root of the TUI
// home (UX-01) and of the MCP server (MCP-01 stdio, MCP-03 HTTP):
// internal/cli cannot import internal/tui or internal/mcp (AGENTS.md §5.1),
// so both cross hooks installed here.
package main

import (
	"context"
	"io"
	"os"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/cli"
	"github.com/aam9063/alicante-cli/internal/mcp"
	"github.com/aam9063/alicante-cli/internal/tui"
)

// version is the build version. Release builds override it with
// -ldflags "-X main.version=<tag>".
var version = "0.2.2"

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
	// The MCP server of MCP-01 (stdio, ARRANQUE §9) and MCP-03 (streamable
	// HTTP): the read-only tools over internal/app, served on the streams
	// the `mcp` row passes in. In stdio, stdout is the protocol channel; in
	// HTTP nothing is written to stdout and the token never appears in any
	// output (S5, S8). The use-case layer owns one App for the time the
	// server lives, so its in-process caches survive between calls.
	cli.RunMCP = func(version string, commands []app.SearchCommand, opts cli.MCPOptions, stdin io.Reader, stdout, stderr io.Writer) error {
		a := app.New(version, app.WithCommandIndex(commands))
		defer func() { _ = a.Close() }()
		r, err := mcp.NewRegistry(a, mcp.WithAllowTramitar(opts.AllowTramitar))
		if err != nil {
			return err
		}
		if opts.HTTP {
			_, err := mcp.RunHTTP(context.Background(), r, version, mcp.HTTPOptions{
				Addr:  opts.HTTPAddr,
				Token: opts.Token,
				Diag:  stderr,
			})
			return err
		}
		return mcp.Run(context.Background(), r, version, stdin, stdout, stderr)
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
