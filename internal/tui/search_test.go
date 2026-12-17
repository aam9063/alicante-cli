package tui

// This file pins the search screen of TUI-03: the key `/` opens a real
// search box, the submit runs the universal search of internal/app (UX-03)
// through the Searcher the composition root or Run installs, the results
// come back grouped by type with their Spanish labels, enter opens the
// screen of the hit (the detail screen of the index when one exists, the
// summary of the hit otherwise), esc walks back, and the honest states —
// no results and the missing-index notice of internal/app — are on screen
// instead of a silent empty list.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/output"
	tea "github.com/charmbracelet/bubbletea"
)

// searchFixtureNotice is the notice the use case puts on an empty answer.
const searchFixtureNotice = "La búsqueda lee el índice local: si no hay resultados, ejecuta `alicante regs sync` para llenarlo."

// metaWithNotice is the meta block of the canned answers: only the notice
// reaches the screen, so the fixture needs no timestamps.
func metaWithNotice(notice string) output.Meta {
	return output.Meta{Notice: &notice}
}

// cannedSearcher is a Searcher that answers every query with the same
// result: the fixture of the goldens, without network and without touching
// the app data dir of the owner.
func cannedSearcher(res app.SearchResult, err error) Searcher {
	return func(context.Context, string) (app.SearchResult, error) {
		return res, err
	}
}

// searchFixtureResult is the canned answer the goldens and the assertions
// pin: one command hit of the index and one article hit of the local FTS,
// in the order the use case returns them.
func searchFixtureResult() app.SearchResult {
	return app.SearchResult{
		Text: "cita",
		Hits: []app.SearchHit{
			{
				Type:    app.SearchHitCommand,
				Key:     "cita",
				Name:    "appointments",
				Row:     "cita",
				Group:   "CITAS Y TRÁMITES",
				Number:  1,
				Aliases: []string{"cita"},
				Short:   "Cita previa: huecos, reservar, anular",
			},
			{
				Type:         app.SearchHitArticle,
				RegulationID: "normativa-120",
				Title:        "Ordenanza reguladora de la contaminación acústica",
				Kind:         "ordenanza",
				Area:         "medio-ambiente",
				Article:      "23",
				Heading:      "Terrazas y veladores",
				Path:         "Título III · Capítulo II",
				Fragment:     "Las terrazas no podrán superar los límites de ruido que esta ordenanza fija.",
			},
		},
		Meta: metaWithNotice(searchFixtureNotice),
	}
}

// searchEmptyResult is the canned answer of an index without anything: no
// hits and the notice of the use case that names `regs sync`.
func searchEmptyResult() app.SearchResult {
	return app.SearchResult{Text: "terrazas ruido", Meta: metaWithNotice(searchFixtureNotice)}
}

// searchModelWith builds the home model with the fixture index, the
// navigation loader and the given searcher, at the fixed size of the
// goldens.
func searchModelWith(s Searcher) *homeModel {
	return NewHome(testSections(), testUsage, WithoutAnimation(), WithSize(80, 24), WithLoader(testLoader()), WithSearcher(s)).(*homeModel)
}

// openSearch opens the search box the way a person does: pressing `/` on
// the home screen.
func openSearch(m *homeModel) *homeModel {
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	return next.(*homeModel)
}

// typeSearch types a query one rune at a time, the way a person types.
func typeSearch(m *homeModel, text string) *homeModel {
	for _, r := range text {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(*homeModel)
	}
	return m
}

// submitSearch submits the query and runs the searcher the submit starts.
func submitSearch(t *testing.T, m *homeModel) *homeModel {
	t.Helper()
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("enter on the search box did not submit the query")
	}
	next, _ = m.Update(cmd())
	return next.(*homeModel)
}

// TestSlashOpensTheSearchBox: `/` on the home screen opens the search box,
// not the answer that said the search was pending (T1).
func TestSlashOpensTheSearchBox(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchFixtureResult(), nil)))
	if m.view != viewSearch {
		t.Fatalf("/ opened view %d, want the search screen", m.view)
	}
	v := m.View()
	for _, want := range []string{"Buscar:", "enter  buscar", "esc  cerrar"} {
		if !strings.Contains(v, want) {
			t.Errorf("the search box does not show %q:\n%s", want, v)
		}
	}
	// The home help no longer says the search is pending in the TUI.
	if help := m.helpView(); strings.Contains(help, "pendiente") {
		t.Errorf("the help still says the search is pending:\n%s", help)
	}
}

// TestSearchSubmitsAndGroupsResults: enter runs the searcher and the answer
// comes back grouped by type, commands first with the Spanish label and
// articles after with theirs (T1, S2).
func TestSearchSubmitsAndGroupsResults(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchFixtureResult(), nil)))
	m = typeSearch(m, "cita")
	if m.view != viewSearch || m.submitted {
		t.Fatalf("typing left the search box in view %d submitted %v", m.view, m.submitted)
	}
	m = submitSearch(t, m)
	v := m.View()
	for _, want := range []string{
		"Comandos",
		"Normativa",
		"cita · CITAS Y TRÁMITES",
		"Cita previa: huecos, reservar, anular",
		"Ordenanza reguladora de la contaminación acústica · artículo 23",
		"Las terrazas no podrán superar los límites de ruido",
		"alicante normativa show normativa-120 --article 23",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("the results screen does not show %q:\n%s", want, v)
		}
	}
	// The command block comes before the article block.
	if strings.Index(v, "Comandos") > strings.Index(v, "Normativa") {
		t.Errorf("the article block precedes the command block:\n%s", v)
	}
}

// TestSearchEnterOpensTheDetailScreenOfACommand: enter on a command hit
// opens the screen the index opens for that row, and esc walks back to the
// results and then to the home screen (T1).
func TestSearchEnterOpensTheDetailScreenOfACommand(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchFixtureResult(), nil)))
	m = typeSearch(m, "cita")
	m = submitSearch(t, m)
	if m.cursor != 0 {
		t.Fatalf("the results do not start at the first hit, cursor is %d", m.cursor)
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("enter on the command hit did not start the loader")
	}
	next, _ = m.Update(cmd())
	m = next.(*homeModel)
	if v := m.View(); !strings.Contains(v, "Cita previa · servicios") {
		t.Fatalf("the command hit did not open the detail screen of the index:\n%s", v)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if v := m.View(); !strings.Contains(v, "Comandos") || !strings.Contains(v, "Normativa") {
		t.Errorf("esc did not return to the results:\n%s", v)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewHome {
		t.Errorf("esc did not close the search, view is %d", m.view)
	}
}

// TestSearchEnterOnACommandWithoutScreenShowsTheSummary: a command hit
// whose row has no screen in the interface falls back to the summary of the
// hit — its description and the command to run — with the loader's message
// kept as the note (T1).
func TestSearchEnterOnACommandWithoutScreenShowsTheSummary(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	res := searchFixtureResult()
	res.Hits = []app.SearchHit{{
		Type:    app.SearchHitCommand,
		Key:     "aire",
		Name:    "air",
		Row:     "aire",
		Group:   "CIUDAD",
		Number:  0,
		Aliases: []string{"aire"},
		Short:   "Calidad del aire ahora",
	}}
	m := openSearch(searchModelWith(cannedSearcher(res, nil)))
	m = typeSearch(m, "aire")
	m = submitSearch(t, m)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("enter on the command hit did not start the loader")
	}
	next, _ = m.Update(cmd())
	m = next.(*homeModel)
	if m.view != viewNode {
		t.Fatalf("enter on the hit opened view %d, want a screen", m.view)
	}
	v := m.View()
	for _, want := range []string{"aire", "Calidad del aire ahora", "Uso: alicante aire [flags]"} {
		if !strings.Contains(v, want) {
			t.Errorf("the summary screen does not show %q:\n%s", want, v)
		}
	}
	if !strings.Contains(v, "sin pantalla para aire") {
		t.Errorf("the summary lost the note of the loader:\n%s", v)
	}
}

// TestSearchEnterOnAnArticleShowsTheFichaWithItsCommand: enter on an article
// hit shows the ficha of the hit with its fragment and the equivalent
// command of the CLI, and esc returns to the results (T1).
func TestSearchEnterOnAnArticleShowsTheFichaWithItsCommand(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchFixtureResult(), nil)))
	m = typeSearch(m, "cita")
	m = submitSearch(t, m)
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd != nil {
		t.Error("enter on the article hit started a loader; the ficha is local")
	}
	v := m.View()
	for _, want := range []string{
		"Ordenanza reguladora de la contaminación acústica",
		"Terrazas y veladores",
		"Las terrazas no podrán superar los límites de ruido",
		"alicante normativa show normativa-120 --article 23",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("the ficha does not show %q:\n%s", want, v)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewSearch {
		t.Errorf("esc did not return to the results, view is %d", m.view)
	}
}

// TestSearchEmptyStateIsHonest: an answer without hits says so and carries
// the notice of the use case, which proposes `alicante regs sync`; it is
// never a silent empty list (T1, S2).
func TestSearchEmptyStateIsHonest(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchEmptyResult(), nil)))
	m = typeSearch(m, "terrazas ruido")
	m = submitSearch(t, m)
	v := m.View()
	if !strings.Contains(v, "Sin resultados.") {
		t.Errorf("the empty answer does not say so:\n%s", v)
	}
	if !strings.Contains(v, "regs sync") {
		t.Errorf("the empty answer lost the notice of the missing index:\n%s", v)
	}
}

// TestSearchErrorShowsItsNote: a searcher that fails leaves its message on
// the screen, never a crash or a frozen interface.
func TestSearchErrorShowsItsNote(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(app.SearchResult{}, errors.New("el buscador no respondió"))))
	m = typeSearch(m, "cita")
	m = submitSearch(t, m)
	if !strings.Contains(m.View(), "el buscador no respondió") {
		t.Errorf("the failed search does not show its note:\n%s", m.View())
	}
}

// TestSearchQIsATextCharacterUntilTheResultsAreShown: while the person is
// typing, `q` is a character of the query; once the results are on screen,
// `q` quits the interface (T1).
func TestSearchQIsATextCharacterUntilTheResultsAreShown(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchFixtureResult(), nil)))
	m = typeSearch(m, "quimica")
	if string(m.query) != "quimica" {
		t.Fatalf("q was not a character while typing: query is %q", string(m.query))
	}
	if m.quitting {
		t.Error("q while typing quit the interface")
	}
	m = submitSearch(t, m)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("q after the results did not quit the interface")
	}
	if !m.quitting {
		t.Error("q after the results did not set the quitting state")
	}
}

// TestSearchEscWalksHomeAndDropsTheStaleResult: esc closes the search back
// to the home screen, and a result that arrives after the person left is
// dropped instead of replacing the screen they look at (S3).
func TestSearchEscWalksHomeAndDropsTheStaleResult(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchFixtureResult(), nil)))
	m = typeSearch(m, "cita")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("enter did not submit the query")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewHome {
		t.Fatalf("esc did not close the search, view is %d", m.view)
	}
	next, _ = m.Update(cmd())
	m = next.(*homeModel)
	if m.view != viewHome || m.submitted && m.searching {
		t.Errorf("the stale result replaced the screen the person looks at (view %d)", m.view)
	}
}

// TestSearchWithoutSearcherSaysSo: a model built without a searcher answers
// honestly instead of pretending to search (T1).
func TestSearchWithoutSearcherSaysSo(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(NewHome(testSections(), testUsage, WithoutAnimation(), WithSize(80, 24)).(*homeModel))
	m = typeSearch(m, "cita")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd != nil {
		t.Error("a model without searcher started a search")
	}
	if !strings.Contains(m.View(), "El buscador no está disponible en esta sesión.") {
		t.Errorf("the model without searcher does not say so:\n%s", m.View())
	}
}

// The golden screens of the search screen at 80x24 (T2): the box with
// text, the grouped results and the honest empty state. Like the screens
// below the index, they are pinned from the model state a person really
// reaches, driven at the fixed size of the golden.
func TestSmokeSearchBox80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchFixtureResult(), nil)))
	m = typeSearch(m, "cita")
	checkGolden(t, "smoke-search-box-80x24.txt", m.View())
}

func TestSmokeSearchResults80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchFixtureResult(), nil)))
	m = typeSearch(m, "cita")
	m = submitSearch(t, m)
	checkGolden(t, "smoke-search-results-80x24.txt", m.View())
}

func TestSmokeSearchEmpty80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openSearch(searchModelWith(cannedSearcher(searchEmptyResult(), nil)))
	m = typeSearch(m, "terrazas ruido")
	m = submitSearch(t, m)
	checkGolden(t, "smoke-search-empty-80x24.txt", m.View())
}

// TestDefaultSearcherAnswersThroughTheApp: the searcher Run installs calls
// the same use case the CLI search calls — the command block from the index
// of the interface, the article block from the local index, and the honest
// notice of an index that has nothing (T1, S2, S3). It runs with a
// temporary XDG_DATA_HOME, so no test ever opens the data dir of the owner.
func TestDefaultSearcherAnswersThroughTheApp(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	searcher, closeSearcher := defaultSearcher(testSections())
	defer closeSearcher()
	res, err := searcher(context.Background(), "cita")
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res.Hits) == 0 || res.Hits[0].Type != app.SearchHitCommand || res.Hits[0].Key != "cita" {
		t.Fatalf("the command block did not come from the index of the interface: %+v", res.Hits)
	}
	res, err = searcher(context.Background(), "terrazas ruido")
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res.Hits) != 0 {
		t.Fatalf("an empty index answered %d hits", len(res.Hits))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "regs sync") {
		t.Errorf("the missing index carries no notice that names `regs sync`: %v", res.Meta.Notice)
	}
}
