package store

import (
	"strings"
	"testing"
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
