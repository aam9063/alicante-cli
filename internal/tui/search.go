package tui

// This file holds the search screen of TUI-03: the key `/` opens a real
// search box, the submit runs the universal search of internal/app (UX-03)
// with the same default the CLI search keeps, and the results come back
// grouped by type. The screen holds no search logic of its own: the searcher
// is the only way it reaches the use case (AGENTS.md §5.1), and it never
// parses a source.

import (
	"context"
	"fmt"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

// Searcher runs the universal search (UX-03) for the text a person typed and
// answers the same result the CLI search renders. The composition root
// supplies it (Run installs the default one over internal/app); tests install
// a stand-in, so no test touches the network or the data dir of the owner.
type Searcher func(ctx context.Context, text string) (app.SearchResult, error)

// WithSearcher installs the searcher of the search screen (tests).
func WithSearcher(s Searcher) Option {
	return func(m *homeModel) { m.search = s }
}

// searchMsg carries the answer of one search back to the model. seq is the
// screen generation that submitted the query, so a result that arrives after
// the person left that screen is dropped instead of landing on another one.
type searchMsg struct {
	seq int
	res app.SearchResult
	err error
}

// searchGroupLabels are the Spanish labels of the result groups, the same
// words the CLI search prints.
var searchGroupLabels = map[string]string{
	app.SearchHitCommand: "Comandos",
	app.SearchHitArticle: "Normativa",
}

// openArticleCommandFmt is the command that opens one article of a norm, the
// same literal the CLI search prints under every article hit.
const openArticleCommandFmt = "alicante normativa show %s --article %s"

// searcherNotInstalled is what a model without a searcher says when the
// person submits a query: honest, never a pretended search.
const searcherNotInstalled = "El buscador no está disponible en esta sesión."

// defaultSearcher builds the searcher Run installs: the use case
// a.Search of internal/app over one App of its own, closed when the program
// ends. The query carries no --in, so the answer covers the same blocks the
// CLI search covers by default: every block the use case serves — the
// commands of the index and the article FTS today — and the closed
// vocabulary refuses anything else.
func defaultSearcher(sections []Section) (Searcher, func()) {
	a := app.New("", app.WithCommandIndex(commandIndexOf(sections)))
	return func(ctx context.Context, text string) (app.SearchResult, error) {
		return a.Search(ctx, app.SearchQuery{Text: text})
	}, func() { _ = a.Close() }
}

// commandIndexOf projects the grouped index the home screen shows into the
// entries the universal search matches over, in the shape the CLI builds for
// the same use case: one entry per display key of a row, keyed by that key,
// with the description the index prints for the row (a row that lists
// several commands shows no description in the index, and its entries carry
// none either) and every key of the row as aliases, so a query that matches
// the description in Spanish or any display key of the row finds it
// (JD-A-007). Two differences from the CLI projection: the CLI carries each
// command's own cobra aliases, so a multi-key row yields ONE hit there while
// here it yields one hit per display key of the row (the same row repeated,
// each labelled with its own key and opening that key's usage); and it
// carries no English command names because the index of the interface never
// shows them (D-01): a person in the TUI searches the words the index prints.
func commandIndexOf(sections []Section) []app.SearchCommand {
	out := make([]app.SearchCommand, 0, 64)
	for _, s := range sections {
		for _, r := range s.Rows {
			if len(r.Keys) == 0 {
				continue
			}
			row := strings.Join(r.Keys, " · ")
			for _, key := range r.Keys {
				out = append(out, app.SearchCommand{
					Key:     key,
					Aliases: append([]string{}, r.Keys...),
					Short:   r.Desc,
					Group:   s.Title,
					Number:  r.Number,
					Row:     row,
				})
			}
		}
	}
	return out
}

// openSearch opens the search box over the home screen with no answer from
// the last submission: the previous query text stays in the box to edit,
// but its results, its searching state and its error do not survive the
// closing (JD-A-002).
func (m *homeModel) openSearch() {
	m.push()
	m.submitted = false
	m.searching = false
	m.searchErr = ""
	m.view = viewSearch
}

// submitSearch runs the query: the box shows its loading state and the
// answer lands through searchMsg, guarded by the screen generation.
func (m *homeModel) submitSearch() tea.Cmd {
	text := strings.TrimSpace(string(m.query))
	if text == "" {
		return nil
	}
	m.submitted = true
	m.cursor, m.offset = 0, 0
	if m.search == nil {
		m.searching = false
		m.searchErr = searcherNotInstalled
		return nil
	}
	m.loadSeq++
	seq := m.loadSeq
	m.searching = true
	m.searchErr = ""
	searcher := m.search
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), LoadTimeout)
		defer cancel()
		res, err := searcher(ctx, text)
		return searchMsg{seq: seq, res: res, err: err}
	}
}

// searchLoaded applies one answer, unless the person already left the screen
// that submitted the query.
func (m *homeModel) searchLoaded(msg searchMsg) {
	if msg.seq != m.loadSeq {
		return
	}
	m.searching = false
	if msg.err != nil {
		m.searchErr = msg.err.Error()
		return
	}
	m.searchErr = ""
	m.searchResult = msg.res
}

// searchKey handles one key press on the search screen. While the person is
// typing, every printable key is a character of the query and `q` too; once
// the results are on screen, the arrows move between hits, `q` quits and a
// new character resumes the editing of the query.
func (m *homeModel) searchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		if !m.pop() {
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil
	case "enter":
		if !m.submitted {
			return m, m.submitSearch()
		}
		return m, m.openSearchHit()
	case "up":
		if m.submitted {
			m.move(-1)
			return m, nil
		}
	case "down":
		if m.submitted {
			m.move(1)
			return m, nil
		}
	case "pgup":
		m.offset -= m.bodyHeight()
		if m.offset < 0 {
			m.offset = 0
		}
		return m, nil
	case "pgdown":
		m.offset += m.bodyHeight()
		return m, nil
	case "backspace", "ctrl+h":
		// The terminal sends the backspace key with no runes (and 0x08 as
		// ctrl+h): the deletion is of the last rune of the query itself,
		// never a rune that arrived with the key (JD-A-001).
		if len(m.query) > 0 {
			m.query = m.query[:len(m.query)-1]
		}
		m.submitted = false
		m.cursor, m.offset = 0, 0
		return m, nil
	}
	if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
		// Once the results are on screen, `q` quits and `j`/`k` move; every
		// other character goes back into the query box.
		runes := msg.Runes
		if m.submitted && len(runes) == 1 {
			switch runes[0] {
			case 'q':
				m.quitting = true
				return m, tea.Quit
			case 'j':
				m.move(1)
				return m, nil
			case 'k':
				m.move(-1)
				return m, nil
			}
		}
		m.query = append(m.query, runes...)
		m.submitted = false
		m.cursor, m.offset = 0, 0
		return m, nil
	}
	return m, nil
}

// openSearchHit opens what the hit under the cursor points at: a command hit
// opens the screen the index opens for its row — the detail screen when one
// exists — and falls back to the summary of the hit with the command to run
// when the loader has no screen for it; an article hit shows its ficha with
// the fragment and the equivalent command of the CLI, both local.
func (m *homeModel) openSearchHit() tea.Cmd {
	hits := m.searchResult.Hits
	if m.cursor < 0 || m.cursor >= len(hits) {
		return nil
	}
	hit := hits[m.cursor]
	switch hit.Type {
	case app.SearchHitCommand:
		key := hit.Key
		// The tramitar row opens the session screen (TRAMITA-07), the same
		// screen its row of the index opens.
		if m.isTramitarRow(key) {
			return m.openTramitar()
		}
		if m.loader == nil {
			m.openRowUsage(key)
			return nil
		}
		loader := m.loader
		summary := commandSummary(hit, m.usageOf(key))
		m.push()
		m.node = Node{Title: key}
		m.view = viewNode
		return m.loadNode(func(ctx context.Context) (Node, error) {
			n, err := loader(ctx, key)
			if err != nil {
				// The row has no screen yet, or its source did not answer:
				// the summary of the hit with the loader's message kept as
				// the note answers more than an error screen alone.
				summary.Note = err.Error()
				return summary, nil
			}
			return n, err
		})
	case app.SearchHitArticle:
		summary := articleSummary(hit)
		m.push()
		m.node = summary
		m.view = viewNode
		return nil
	}
	return nil
}

// commandSummary builds the fallback screen of a command hit: its
// description, its group, its shortcut, its row and the command to run.
func commandSummary(hit app.SearchHit, usage string) Node {
	var lines []string
	if hit.Short != "" {
		lines = append(lines, hit.Short)
	}
	if hit.Group != "" {
		lines = append(lines, "Grupo: "+hit.Group)
	}
	if hit.Number > 0 {
		lines = append(lines, fmt.Sprintf("Atajo: %d", hit.Number))
	}
	if len(hit.Aliases) > 1 {
		lines = append(lines, "Fila: "+strings.Join(hit.Aliases, " · "))
	}
	return Node{Title: hit.Key, Lines: append(lines, "", "Uso: "+usage)}
}

// articleSummary builds the ficha of an article hit: the section and the
// route of the article, the fragment around the match and the command that
// opens it, the same words the CLI search prints.
func articleSummary(hit app.SearchHit) Node {
	var lines []string
	if hit.Heading != "" {
		lines = append(lines, hit.Heading)
	}
	if hit.Path != "" {
		lines = append(lines, "("+hit.Path+")")
	}
	if hit.Fragment != "" {
		lines = append(lines, hit.Fragment)
	}
	command := fmt.Sprintf(openArticleCommandFmt, hit.RegulationID, hit.Article)
	return Node{Title: hit.Title, Lines: append(lines, "", command)}
}

// searchFooterOf is the hint line of the search screen: what the keys do
// depends on whether the results are already on screen.
func searchFooterOf(submitted bool) string {
	if submitted {
		return "  ↑/↓  mover       enter  abrir       esc  cerrar       q  salir"
	}
	return "  enter  buscar       esc  cerrar"
}

// searchView renders the search screen: the query box, the honest state of
// the answer — searching, error, empty with its notice — and the hits
// grouped by type with their Spanish labels.
func (m *homeModel) searchView() string {
	box := "  Buscar: " + string(m.query)
	if !m.submitted {
		box += "█"
	}
	header := []string{"", box, ""}
	body := make([]string, 0, 16)
	cursorRow := 0
	switch {
	case m.searching:
		body = append(body, "  buscando…")
	case m.searchErr != "":
		body = append(body, "  "+m.searchErr)
	case m.submitted && len(m.searchResult.Hits) == 0:
		body = append(body, "  Sin resultados.")
	case m.submitted:
		body, cursorRow = m.searchHitLines()
	default:
		if len(m.query) == 0 {
			body = append(body, "  Escribe lo que buscas y pulsa enter.")
		}
	}
	// The notice of the use case — the missing-index notice that proposes
	// `alicante regs sync` among others — rides under the answer it
	// qualifies, whether it brought hits or not.
	if m.submitted && !m.searching && m.searchErr == "" && m.searchResult.Meta.Notice != nil {
		body = append(body, "", "  "+*m.searchResult.Meta.Notice)
	}
	height := m.height - len(header) - 1
	if height < 1 {
		height = 1
	}
	start, end := window(cursorRow, m.offset, len(body), height)
	m.offset = start
	lines := append(append(header, body[start:end]...), searchFooterOf(m.submitted))
	return strings.Join(lines, "\n")
}

// searchHitLines renders the hits grouped by type: the label of each group,
// then one block per hit with its number in the ordered list, and the body
// row the cursor points at.
func (m *homeModel) searchHitLines() ([]string, int) {
	var lines []string
	cursorRow := 0
	lastType := ""
	for i, hit := range m.searchResult.Hits {
		if hit.Type != lastType {
			lines = append(lines, "  "+searchGroupLabel(hit.Type), "")
			lastType = hit.Type
		}
		mark := "  "
		if i == m.cursor {
			mark = "> "
			cursorRow = len(lines)
		}
		switch hit.Type {
		case app.SearchHitCommand:
			line := fmt.Sprintf("  %s%d  %s · %s", mark, i+1, hit.Key, hit.Group)
			if hit.Number > 0 {
				line += fmt.Sprintf(" · atajo %d", hit.Number)
			}
			lines = append(lines, line)
			if hit.Short != "" {
				lines = append(lines, "       "+hit.Short)
			}
			if len(hit.Aliases) > 1 {
				lines = append(lines, "       fila: "+strings.Join(hit.Aliases, " · "))
			}
		case app.SearchHitArticle:
			lines = append(lines, fmt.Sprintf("  %s%d  %s · artículo %s", mark, i+1, hit.Title, hit.Article))
			if hit.Heading != "" {
				lines = append(lines, "       "+hit.Heading)
			}
			if hit.Path != "" {
				lines = append(lines, "       ("+hit.Path+")")
			}
			if hit.Fragment != "" {
				lines = append(lines, "       "+hit.Fragment)
			}
			lines = append(lines, "       "+fmt.Sprintf(openArticleCommandFmt, hit.RegulationID, hit.Article))
		}
		lines = append(lines, "")
	}
	return lines, cursorRow
}

// searchGroupLabel is the Spanish label of one result group.
func searchGroupLabel(t string) string {
	if label, ok := searchGroupLabels[t]; ok {
		return label
	}
	return t
}
