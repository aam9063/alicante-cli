package store

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// S8, T6: `regs search` over the full local index must answer in well under
// 100 ms (ARRANQUE §8.2). The reference index is 250 regulations with 20
// articles each (5,000 articles), roughly a synced municipal index.
func TestSearchPerformanceOnReferenceIndex(t *testing.T) {
	db := openTestDB(t)
	buildReferenceIndex(t, db, 250, 20)

	queries := []string{"inhabil", "tasa devenga", "ordenanza"}
	start := time.Now()
	for i := 0; i < 10; i++ {
		for _, query := range queries {
			hits, err := db.SearchArticles(query, 50)
			if err != nil {
				t.Fatalf("SearchArticles(%q): %v", query, err)
			}
			if len(hits) == 0 {
				t.Fatalf("SearchArticles(%q) over the reference index returned no hits", query)
			}
		}
	}
	elapsed := time.Since(start)
	perQuery := elapsed / (10 * time.Duration(len(queries)))
	if perQuery > 100*time.Millisecond {
		t.Errorf("average search time = %s per query, want < 100ms over the reference index", perQuery)
	}
	t.Logf("average search time over %d articles: %s per query", 250*20, perQuery)
}

func BenchmarkSearchArticles(b *testing.B) {
	dir := b.TempDir()
	db, err := Open(dir + "/bench.db")
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			b.Errorf("Close: %v", err)
		}
	}()

	articles := make([]ArticleRow, 0, 20)
	for i := 1; i <= 20; i++ {
		articles = append(articles, ArticleRow{
			Number:  fmt.Sprintf("%d", i),
			Heading: fmt.Sprintf("Artículo %d", i),
			Text:    "El plazo se computa en días inhàbils según la tasa municipal reguladora del servicio.",
			Path:    "Título I",
		})
	}
	for r := 1; r <= 250; r++ {
		id := fmt.Sprintf("reg-%d", r)
		if err := db.UpsertRegulation(RegulationRow{ID: id, Title: "Ordenanza municipal", Kind: "ordenanza"}); err != nil {
			b.Fatalf("UpsertRegulation: %v", err)
		}
		if err := db.ReplaceArticles(id, articles); err != nil {
			b.Fatalf("ReplaceArticles: %v", err)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := db.SearchArticles("inhabil tasa", 50); err != nil {
			b.Fatalf("SearchArticles: %v", err)
		}
	}
}

func buildReferenceIndex(t *testing.T, db *DB, regulations, articlesPer int) {
	t.Helper()
	for r := 0; r < regulations; r++ {
		id := fmt.Sprintf("reg-%d", r)
		reg := RegulationRow{
			ID:    id,
			Title: fmt.Sprintf("Ordenanza municipal número %d del Ayuntamiento de Alicante", r),
			Kind:  "ordenanza",
		}
		if err := db.UpsertRegulation(reg); err != nil {
			t.Fatalf("UpsertRegulation: %v", err)
		}
		articles := make([]ArticleRow, 0, articlesPer)
		for a := 1; a <= articlesPer; a++ {
			articles = append(articles, ArticleRow{
				Number:  fmt.Sprintf("%d", a),
				Heading: fmt.Sprintf("Artículo %d", a),
				Text: fmt.Sprintf("La tasa %d se devenga por la ocupación de terreno y los días inhàbils "+
					"no interrumpen el plazo; el texto %d repite términos como ordenanza, terraza y basura para "+
					"llenar el índice de prueba con %d caracteres.", a, a, len(strings.Repeat("x", 40))),
				Path: "Título I > Capítulo I",
			})
		}
		if err := db.ReplaceArticles(id, articles); err != nil {
			t.Fatalf("ReplaceArticles: %v", err)
		}
	}
}
