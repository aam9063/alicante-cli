package store

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func seedRegulationWithArticles(t *testing.T, db *DB, id string, articles []ArticleRow) {
	t.Helper()
	if err := db.UpsertRegulation(RegulationRow{
		ID:    id,
		Title: "Ordenanza reguladora de la tasa por ocupación de terreno",
		Kind:  "ordenanza_fiscal",
	}); err != nil {
		t.Fatalf("UpsertRegulation(%s): %v", id, err)
	}
	if err := db.ReplaceArticles(id, articles); err != nil {
		t.Fatalf("ReplaceArticles(%s): %v", id, err)
	}
}

// S7, T4, T5: the FTS index folds accents, case and Valencian diacritics, so
// `inhabil` finds `inhàbils`.
func TestSearchFoldsAccentsAndValencian(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-1", []ArticleRow{
		{
			Number:  "1",
			Heading: "Días inhábiles",
			Text:    "A efectos de cómputo de plazos, no se cuentan los sábados ni los días inhàbils del calendario valenciano.",
			Path:    "Título I > Capítulo I",
		},
		{
			Number:  "2",
			Heading: "Periodo vacacional",
			Text:    "Durante el mes de agosto no se admitirán trámites.",
			Path:    "Título I > Capítulo II",
		},
	})

	hits, err := db.SearchArticles("inhabil", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, want 1 (%+v)", len(hits), hits)
	}
	hit := hits[0]
	if hit.RegulationID != "ord-1" || hit.ArticleNumber != "1" {
		t.Errorf("hit = %s/%s, want ord-1/1", hit.RegulationID, hit.ArticleNumber)
	}
	if hit.Heading != "Días inhábiles" {
		t.Errorf("Heading = %q, want %q", hit.Heading, "Días inhábiles")
	}
	if hit.Path != "Título I > Capítulo I" {
		t.Errorf("Path = %q, want %q", hit.Path, "Título I > Capítulo I")
	}
	// S7, T4: the fragment keeps the original accented text.
	if !strings.Contains(hit.Fragment, "inhàbils") {
		t.Errorf("Fragment = %q, want it to contain the original %q", hit.Fragment, "inhàbils")
	}

	// Uppercase and accented queries fold to the same token.
	for _, query := range []string{"INHABIL", "inhàbil", "días inhábiles"} {
		hits, err := db.SearchArticles(query, 10)
		if err != nil {
			t.Fatalf("SearchArticles(%q): %v", query, err)
		}
		if len(hits) != 1 {
			t.Errorf("SearchArticles(%q) = %d hits, want 1", query, len(hits))
		}
	}
}

// S7: plain accents on the query and the document do not hide matches.
func TestSearchFoldsPlainAccents(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-2", []ArticleRow{
		{Number: "5", Text: "La tasa se devenga cuando se solicite la autorización.", Path: "Artículo 5"},
	})

	hits, err := db.SearchArticles("devenga", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, want 1", len(hits))
	}
	if hits[0].ArticleNumber != "5" {
		t.Errorf("ArticleNumber = %q, want %q", hits[0].ArticleNumber, "5")
	}
}

func TestSearchEmptyQueryReturnsNothing(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-3", []ArticleRow{
		{Number: "1", Text: "Texto cualquiera.", Path: ""},
	})

	hits, err := db.SearchArticles("   ,.;:  ", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 0 {
		t.Errorf("len(hits) = %d, want 0 for a query without tokens", len(hits))
	}
}

func TestSearchRespectsLimit(t *testing.T) {
	db := openTestDB(t)
	articles := make([]ArticleRow, 0, 5)
	for i := 1; i <= 5; i++ {
		articles = append(articles, ArticleRow{
			Number: string(rune('0' + i)),
			Text:   "El pleno aprueba cada año la tasa de basura.",
			Path:   "Artículo " + string(rune('0'+i)),
		})
	}
	seedRegulationWithArticles(t, db, "ord-4", articles)

	hits, err := db.SearchArticles("basura", 2)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("len(hits) = %d, want 2", len(hits))
	}
}

// BLOCKER: fragment() used to locate the match on the folded text and slice
// the original text with those byte offsets, but folding shortens the text (a
// precomposed `á` folds from 2 bytes to 1 and NFD combining marks disappear),
// so with enough accents after the match `strings.IndexByte(folded[end:], ' ')`
// sliced out of range and the panic escaped SearchArticles with no recovery.
// This is the exact input that used to panic: a match followed by 100
// decomposed `ó` (`o` + U+0301).
func TestFragmentNFDBoundaryDoesNotPanic(t *testing.T) {
	db := openTestDB(t)
	nfdTail := strings.Repeat("o\u0301", 100) // 100 decomposed `ó`
	seedRegulationWithArticles(t, db, "ord-nfd", []ArticleRow{
		{Number: "1", Text: "El plazo se computa" + nfdTail, Path: "Artículo 1"},
	})

	hits, err := db.SearchArticles("plazo", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, want 1", len(hits))
	}
	f := hits[0].Fragment
	if !utf8.ValidString(f) {
		t.Errorf("Fragment is not valid UTF-8 (a multi-byte rune was cut in half): %q", f)
	}
	if !strings.Contains(f, "plazo") {
		t.Errorf("Fragment = %q, want it to contain the match %q", f, "plazo")
	}
	t.Logf("Fragment for the input that used to panic: %q", f)
}

// BLOCKER: the same offset mismatch used to cut multi-byte runes in half.
// Here the match sits at the start and the rest of the body is accented
// precomposed text, so the old byte-slicing landed inside a 2-byte rune.
func TestFragmentKeepsOriginalTextOfAccentedDocument(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-nfd-2", []ArticleRow{
		{Number: "1", Text: "Tasa por la ocupación de terreno con veladores y terrazas del municipio. " +
			strings.Repeat("áñóüç", 40), Path: ""},
	})

	hits, err := db.SearchArticles("veladores", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, want 1", len(hits))
	}
	frag := hits[0].Fragment
	if !utf8.ValidString(frag) {
		t.Errorf("Fragment is not valid UTF-8: %q", frag)
	}
	if !strings.Contains(frag, "veladores") || !strings.Contains(frag, "ocupación") {
		t.Errorf("Fragment = %q, want the original accented words around the match", frag)
	}
}

// BLOCKER: a match at the very end of the body must produce a fragment, not
// an empty or truncated string.
func TestFragmentMatchAtEndOfBody(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-end", []ArticleRow{
		{Number: "1", Text: "Los plazos se interrumpen los días inhàbils", Path: ""},
	})

	hits, err := db.SearchArticles("inhabil", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, want 1", len(hits))
	}
	frag := hits[0].Fragment
	if !utf8.ValidString(frag) {
		t.Errorf("Fragment is not valid UTF-8: %q", frag)
	}
	if !strings.Contains(frag, "inhàbils") {
		t.Errorf("Fragment = %q, want it to contain the match at the end of the body", frag)
	}
}

// MINOR: a match that exists only in the heading used to return an empty
// fragment; fall back to the heading so the hit is never an empty snippet.
func TestSearchFragmentFallsBackToHeading(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-heading", []ArticleRow{
		{Number: "7", Heading: "Multas por incumplimiento",
			Text: "El procedimiento se ajusta a lo dispuesto en la normativa general.", Path: ""},
	})

	hits, err := db.SearchArticles("multas", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, want 1", len(hits))
	}
	if hits[0].Fragment == "" {
		t.Errorf("Fragment = %q, want the heading fallback %q", hits[0].Fragment, "Multas por incumplimiento")
	}
	if !strings.Contains(hits[0].Fragment, "Multas") {
		t.Errorf("Fragment = %q, want it to contain the heading", hits[0].Fragment)
	}
}

// S7: the folding trade-off, pinned: `año` and `ano` fold to the same token,
// so a query finds both spellings in either direction. The search folds; the
// displayed fragment keeps the original text.
func TestSearchFoldingTradeOffAno(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-ano", []ArticleRow{
		{Number: "1", Text: "La tasa se revisa cada año presupuestario.", Path: ""},
		{Number: "2", Text: "El expediente del ano anterior queda archivado.", Path: ""},
	})

	for _, query := range []string{"año", "ano"} {
		hits, err := db.SearchArticles(query, 10)
		if err != nil {
			t.Fatalf("SearchArticles(%q): %v", query, err)
		}
		if len(hits) != 2 {
			t.Errorf("SearchArticles(%q) = %d hits, want 2 (both spellings fold to the same token)", query, len(hits))
		}
	}
}

// Re-syncing a regulation must not leave stale FTS rows behind: replacing the
// articles drops the old text from the index.
func TestReplaceArticlesRemovesStaleIndexEntries(t *testing.T) {
	db := openTestDB(t)
	seedRegulationWithArticles(t, db, "ord-5", []ArticleRow{
		{Number: "1", Text: "Contiene la palabra farola en su texto.", Path: ""},
	})
	hits, err := db.SearchArticles("farola", 10)
	if err != nil || len(hits) != 1 {
		t.Fatalf("before replace: hits = %+v, err = %v, want 1 hit", hits, err)
	}

	seedRegulationWithArticles(t, db, "ord-5", []ArticleRow{
		{Number: "1", Text: "Ahora habla de bancos del parque.", Path: ""},
	})
	hits, err = db.SearchArticles("farola", 10)
	if err != nil {
		t.Fatalf("SearchArticles: %v", err)
	}
	if len(hits) != 0 {
		t.Errorf("after replace, len(hits) = %d, want 0", len(hits))
	}
}
