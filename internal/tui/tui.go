// Package tui is the Bubbletea interface of alicante for people (UX-01):
// the home screen with the banner, the grouped index and the keys of its
// footer. It renders only what a person at a terminal sees: no banner and
// no colour ever reach a pipe, CI or an agent, and the package holds no
// business logic — the cli package hands in the index and the usage lines
// through the composition root (AGENTS.md §5.1), and both the screens
// below the index and the search of TUI-03 read through the functions that
// composition root installs over internal/app.
package tui

import (
	"fmt"
	"io"

	tea "github.com/charmbracelet/bubbletea"
)

// Run opens the home screen for a person at a terminal (UX-01). It blocks
// until the person quits and reports the process exit code: 0 on a normal
// quit, 1 when the program cannot start. The cli package calls it through
// the composition root (cmd/alicante) only after checking that both stdio
// ends are terminals and that the JSON contract flags are unset (S8). The
// search screen of TUI-03 and the tramitar session screen of TRAMITA-07
// read through the use-case layer too: when the options carry none, Run
// installs the default ones over internal/app and closes their App when the
// program ends.
func Run(stdin io.Reader, stdout, stderr io.Writer, sections []Section, usage func(string) string, opts ...Option) int {
	m := NewHome(sections, usage, opts...)
	if model, ok := m.(*homeModel); ok {
		if model.search == nil {
			searcher, closeSearcher := defaultSearcher(sections)
			defer closeSearcher()
			model.search = searcher
		}
		if model.sessions == nil {
			sessions, closeSessions := defaultSessions()
			defer closeSessions()
			model.sessions = sessions
		}
	}
	p := tea.NewProgram(m, tea.WithInput(stdin), tea.WithOutput(stdout))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(stderr, "alicante: la interfaz no pudo abrirse: %v\n", err)
		return 1
	}
	return 0
}
