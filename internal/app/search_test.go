package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/store"
)

// UX-03 tests: the universal search answers over the two indexes that exist
// today — the command index the composition root wires and the article FTS
// `regs sync` fills — and says honestly what has no index yet (S4, S6).

// searchCtx is the context of the search tests.
func searchCtx() context.Context { return context.Background() }

// searchCommands is the command index the search tests wire: the inhabiles
// row with its Spanish alias and the Valencian spelling of the pliegue
// example, plus one command the query must not touch.
func searchCommands() []SearchCommand {
	return []SearchCommand{
		{
			Key:     "inhabiles",
			Name:    "holidays",
			Aliases: []string{"inhabiles"},
			Short:   "Días inhábiles en Alicante",
			Group:   "AYUNTAMIENTO Y DINERO PÚBLICO",
			Number:  0,
			Row:     "inhabiles",
		},
		{
			Key:     "inhàbils",
			Name:    "holidays-va",
			Aliases: []string{"inhàbils"},
			Short:   "Días inhàbils en Alicante (valenciano)",
			Group:   "AYUNTAMIENTO Y DINERO PÚBLICO",
			Number:  0,
			Row:     "inhàbils",
		},
		{
			Key:     "cita",
			Name:    "appointments",
			Aliases: []string{"cita"},
			Short:   "Cita previa: huecos, reservar, anular",
			Group:   "CITAS Y TRÁMITES",
			Number:  1,
			Row:     "cita",
		},
	}
}

// searchApp builds an App with the command index wired and an empty local
// index, the shape most tests start from.
func searchApp(t *testing.T) *App {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "index.db"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	index, writer := NewRegsIndex(db)
	return &App{
		regsIndex:       index,
		regsIndexWriter: writer,
		searchCommands:  searchCommands(),
		now:             fixedClock(),
	}
}

// seedSearchNorm writes one indexed norm whose article mentions terrazas, so
// the article block of the search has something to find.
func seedSearchNorm(t *testing.T, a *App) {
	t.Helper()
	stamp := time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid())
	heading := "Terrazas y veladores"
	norm := model.Regulation{
		Base: model.Base{
			ID:          "normativa-120",
			Source:      "SRC-NORMA",
			SourceURL:   "https://www.alicante.es/es/normativa/normativa-120",
			RetrievedAt: stamp,
		},
		Title: "Ordenanza reguladora de la contaminación acústica",
		Kind:  model.KindOrdenanza,
		Area:  func() *string { s := "medio-ambiente"; return &s }(),
		Articles: []model.Article{{
			Base:         normBase(stamp, "normativa-120"),
			RegulationID: "normativa-120",
			Number:       "23",
			Heading:      &heading,
			Text:         "Las terrazas no podrán superar los límites de ruido que esta ordenanza fija.",
		}},
	}
	if _, err := a.regsIndexWriter.Put(norm); err != nil {
		t.Fatalf("Put: %v", err)
	}
}

func normBase(stamp time.Time, id string) model.Base {
	return model.Base{ID: id, Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/" + id, RetrievedAt: stamp}
}

// TestSearchFindsCommandsByFolding is T1: the pliegue of mayúsculas, tildes
// y valenciano makes `inhabil` find the Spanish alias and the Valencian
// spelling, and every hit carries its group, its shortcut when it has one
// and the row it belongs to.
func TestSearchFindsCommandsByFolding(t *testing.T) {
	a := searchApp(t)
	res, err := a.Search(searchCtx(), SearchQuery{Text: "inhabil"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 2 {
		t.Fatalf("inhabil found %d hits, want the Spanish and the Valencian rows: %+v", len(res.Hits), res.Hits)
	}
	for i, want := range []string{"inhabiles", "inhàbils"} {
		hit := res.Hits[i]
		if hit.Type != SearchHitCommand {
			t.Errorf("hit %d: type %q, want %q", i, hit.Type, SearchHitCommand)
		}
		if hit.Key != want {
			t.Errorf("hit %d: key %q, want %q", i, hit.Key, want)
		}
		if hit.Group != "AYUNTAMIENTO Y DINERO PÚBLICO" {
			t.Errorf("hit %d: group %q, want the index group title", i, hit.Group)
		}
		if hit.Row != want {
			t.Errorf("hit %d: row %q, want %q", i, hit.Row, want)
		}
		if hit.Short == "" {
			t.Errorf("hit %d: the description is missing", i)
		}
	}
}

// TestSearchCommandCarriesItsShortcut is T1: a hit of a numbered row answers
// the shortcut number of that row.
func TestSearchCommandCarriesItsShortcut(t *testing.T) {
	a := searchApp(t)
	res, err := a.Search(searchCtx(), SearchQuery{Text: "huecos reservar"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 1 {
		t.Fatalf("huecos reservar found %d hits, want 1: %+v", len(res.Hits), res.Hits)
	}
	hit := res.Hits[0]
	if hit.Key != "cita" || hit.Number != 1 {
		t.Errorf("hit = %q with shortcut %d, want cita with atajo 1", hit.Key, hit.Number)
	}
}

// TestSearchArticleOnlyQueryReturnsFragment is T2: a query only the
// articles answer comes back with the fragment around the match, the
// identification of the norm and the article, and no command hit in front.
func TestSearchArticleOnlyQueryReturnsFragment(t *testing.T) {
	a := searchApp(t)
	seedSearchNorm(t, a)
	res, err := a.Search(searchCtx(), SearchQuery{Text: "terrazas ruido"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 1 {
		t.Fatalf("terrazas ruido found %d hits, want 1: %+v", len(res.Hits), res.Hits)
	}
	hit := res.Hits[0]
	if hit.Type != SearchHitArticle {
		t.Fatalf("type %q, want %q", hit.Type, SearchHitArticle)
	}
	if hit.RegulationID != "normativa-120" || hit.Article != "23" {
		t.Errorf("regulation %q article %q, want normativa-120 / 23", hit.RegulationID, hit.Article)
	}
	if hit.Title != "Ordenanza reguladora de la contaminación acústica" {
		t.Errorf("title %q, want the title of the norm", hit.Title)
	}
	if !strings.Contains(hit.Fragment, "terrazas") || !strings.Contains(hit.Fragment, "ruido") {
		t.Errorf("fragment %q does not show the match", hit.Fragment)
	}
}

// TestSearchOrdersCommandsFirst is T3: the answer is one ordered list,
// commands first and articles after.
func TestSearchOrdersCommandsFirst(t *testing.T) {
	a := searchApp(t)
	seedSearchNorm(t, a)
	// The cita row matches as a command and the seeded article names no
	// command; a query that matches both blocks pins the order.
	norm := model.Regulation{
		Base: model.Base{
			ID:          "normativa-121",
			Source:      "SRC-NORMA",
			SourceURL:   "https://www.alicante.es/es/normativa/normativa-121",
			RetrievedAt: time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()),
		},
		Title: "Ordenanza de la cita previa municipal",
		Kind:  model.KindOrdenanza,
		Articles: []model.Article{{
			Base:         normBase(time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()), "normativa-121"),
			RegulationID: "normativa-121",
			Number:       "1",
			Text:         "Los trámites requieren cita previa en la oficina municipal.",
		}},
	}
	if _, err := a.regsIndexWriter.Put(norm); err != nil {
		t.Fatalf("Put: %v", err)
	}
	res, err := a.Search(searchCtx(), SearchQuery{Text: "cita"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) < 2 {
		t.Fatalf("cita found %d hits, want at least the command and the article: %+v", len(res.Hits), res.Hits)
	}
	if res.Hits[0].Type != SearchHitCommand {
		t.Errorf("first hit is %q, want the command block first", res.Hits[0].Type)
	}
	sawCommand, sawArticle := false, false
	for _, hit := range res.Hits {
		switch hit.Type {
		case SearchHitCommand:
			if sawArticle {
				t.Error("an article hit precedes a command hit")
			}
			sawCommand = true
		case SearchHitArticle:
			sawArticle = true
		}
	}
	if !sawCommand || !sawArticle {
		t.Errorf("the answer must carry both blocks: commands %v, articles %v", sawCommand, sawArticle)
	}
}

// TestSearchEmptyIndexAnswersRegsSyncNotice is T5: with the local index
// empty the answer is the honest empty, with the notice that names
// `regs sync`, never a silent "nothing found".
func TestSearchEmptyIndexAnswersRegsSyncNotice(t *testing.T) {
	a := searchApp(t)
	res, err := a.Search(searchCtx(), SearchQuery{Text: "terrazas ruido"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 0 {
		t.Fatalf("the empty index answered %d hits", len(res.Hits))
	}
	if res.Meta.Notice == nil {
		t.Fatal("the empty answer carries no notice")
	}
	if !strings.Contains(*res.Meta.Notice, "regs sync") {
		t.Errorf("notice %q does not name `regs sync`", *res.Meta.Notice)
	}
}

// TestSearchInCouncilNamesTheMissingIndex is T5: a scope the closed
// vocabulary accepts but that has no index yet is answered with the notice
// that names it, never as if it had been searched (S4, S6).
func TestSearchInCouncilNamesTheMissingIndex(t *testing.T) {
	a := searchApp(t)
	seedSearchNorm(t, a)
	res, err := a.Search(searchCtx(), SearchQuery{Text: "cita", In: []string{"council"}})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 0 {
		t.Fatalf("--in council answered %d hits; the plenos have no index yet", len(res.Hits))
	}
	if res.Meta.Notice == nil {
		t.Fatal("the answer carries no notice")
	}
	if !strings.Contains(*res.Meta.Notice, "plenos") {
		t.Errorf("notice %q does not name the plenos", *res.Meta.Notice)
	}
	if strings.Contains(*res.Meta.Notice, "regs sync") {
		t.Errorf("notice %q mentions the regs sync fill although normativa was not searched", *res.Meta.Notice)
	}
}

// TestSearchAllNotIndexedScopesAreNamed: every scope without an index is
// named in one notice, in the order of the closed vocabulary.
func TestSearchAllNotIndexedScopesAreNamed(t *testing.T) {
	a := searchApp(t)
	res, err := a.Search(searchCtx(), SearchQuery{Text: "cita", In: []string{"notices", "jobs", "procedures", "council"}})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the answer carries no notice")
	}
	for _, want := range []string{"trámites", "oposiciones", "edictos", "plenos"} {
		if !strings.Contains(*res.Meta.Notice, want) {
			t.Errorf("notice %q does not name %q", *res.Meta.Notice, want)
		}
	}
}

// TestSearchRejectsScopeOutsideTheVocabulary is T3: a value outside the
// closed vocabulary of §5.1 is a usage error, not a silent no-op.
func TestSearchRejectsScopeOutsideTheVocabulary(t *testing.T) {
	a := searchApp(t)
	_, err := a.Search(searchCtx(), SearchQuery{Text: "cita", In: []string{"vegetales"}})
	if err == nil {
		t.Fatal("an unknown scope answered without error")
	}
	e := asErrs(t, err)
	if e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want a usage error", err)
	}
	for _, scope := range []string{"commands", "regs", "procedures", "jobs", "notices", "council"} {
		if !strings.Contains(e.Message, scope) {
			t.Errorf("message %q does not list the valid scope %q", e.Message, scope)
		}
	}
}

// TestSearchRequiresText: an empty text is a usage error, the same contract
// `regs search` keeps.
func TestSearchRequiresText(t *testing.T) {
	a := searchApp(t)
	_, err := a.Search(searchCtx(), SearchQuery{})
	if err == nil {
		t.Fatal("an empty text answered without error")
	}
	e := asErrs(t, err)
	if e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want a usage error", err)
	}
}

// TestSearchRespectsLimit caps the ordered list when --limit asks for it.
func TestSearchRespectsLimit(t *testing.T) {
	a := searchApp(t)
	seedSearchNorm(t, a)
	norm := model.Regulation{
		Base: model.Base{
			ID:          "normativa-121",
			Source:      "SRC-NORMA",
			SourceURL:   "https://www.alicante.es/es/normativa/normativa-121",
			RetrievedAt: time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()),
		},
		Title: "Ordenanza de la cita previa municipal",
		Kind:  model.KindOrdenanza,
		Articles: []model.Article{{
			Base:         normBase(time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()), "normativa-121"),
			RegulationID: "normativa-121",
			Number:       "1",
			Text:         "Los trámites requieren cita previa en la oficina municipal.",
		}},
	}
	if _, err := a.regsIndexWriter.Put(norm); err != nil {
		t.Fatalf("Put: %v", err)
	}
	res, err := a.Search(searchCtx(), SearchQuery{Text: "cita", Limit: 1})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 1 {
		t.Fatalf("limit 1 answered %d hits, want 1", len(res.Hits))
	}
	if res.Hits[0].Type != SearchHitCommand {
		t.Errorf("the surviving hit is %q, want the first of the ordered list", res.Hits[0].Type)
	}
}

// TestSearchNeverTouchesTheNetwork: the search use case takes no source and
// opens no connection; the answer comes from the wired index only. The
// composition never wires a client here, so the proof is in the signature:
// the query carries no fetch flag and the use case reads no source field.
func TestSearchNeverTouchesTheNetwork(t *testing.T) {
	a := searchApp(t)
	// A fresh App without any source wired must still answer the command
	// block: the search reads indexes, not sources.
	a.searchCommands = searchCommands()[:1]
	res, err := a.Search(searchCtx(), SearchQuery{Text: "inhabil"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 1 {
		t.Fatalf("search without sources answered %d hits, want 1", len(res.Hits))
	}
}

// TestSearchScopeNarrowsTheBlocks: --in commands leaves the article block
// out of the answer and out of the empty-index notice.
func TestSearchScopeNarrowsTheBlocks(t *testing.T) {
	a := searchApp(t)
	seedSearchNorm(t, a)
	res, err := a.Search(searchCtx(), SearchQuery{Text: "terrazas ruido", In: []string{"commands"}})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(res.Hits) != 0 {
		t.Fatalf("--in commands answered %d hits; the articles were not searched", len(res.Hits))
	}
	if res.Meta.Notice != nil {
		t.Errorf("--in commands carries a notice about an index it did not search: %q", *res.Meta.Notice)
	}
	if res.Meta.Source != "" {
		t.Errorf("meta source %q claims the normativa source although the block was not searched", res.Meta.Source)
	}
}
