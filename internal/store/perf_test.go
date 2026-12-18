package store

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// S8, T6: `regs search` over the full local index must answer in well under
// 100 ms (ARRANQUE §8.2). The reference index is 250 regulations with 20
// article-sized (2-4 KB) texts each (5,000 articles), roughly a synced
// municipal index. The assertion is on the worst of the runs, not the mean: a
// single slow query is what the person notices. The §8.2 budget is verified
// again end to end over the real command path in internal/cli.
func TestSearchPerformanceOnReferenceIndex(t *testing.T) {
	db := openTestDB(t)
	buildReferenceIndex(t, db, 250, 20)

	queries := []string{"inhabil", "tasa devenga", "ordenanza"}
	const runs = 10
	worst := time.Duration(0)
	for i := 0; i < runs; i++ {
		for _, query := range queries {
			start := time.Now()
			hits, err := db.SearchArticles(query, 50)
			elapsed := time.Since(start)
			if err != nil {
				t.Fatalf("SearchArticles(%q): %v", query, err)
			}
			if len(hits) == 0 {
				t.Fatalf("SearchArticles(%q) over the reference index returned no hits", query)
			}
			if elapsed > worst {
				worst = elapsed
			}
		}
	}
	if worst > 100*time.Millisecond {
		t.Errorf("worst search time = %s per query, want < 100ms over the reference index", worst)
	}
	t.Logf("worst search time over %d articles: %s per query (worst of %d queries)", 250*20, worst, runs*len(queries))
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

	buildReferenceIndex(b, db, 250, 20)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := db.SearchArticles("inhabil tasa", 50); err != nil {
			b.Fatalf("SearchArticles: %v", err)
		}
	}
}

// articleText builds an article-sized body (2-4 KB, ARRANQUE §8.2's real
// shape: full ordinance articles, not one-liners) that repeats the vocabulary
// the benchmark queries look for.
func articleText(article int) string {
	sentence := fmt.Sprintf("La tasa %d se devenga por la ocupación de terreno y los días inhàbils "+
		"no interrumpen el plazo; la ordenanza municipal regula terrazas, veladores, basura y licencias "+
		"del Ayuntamiento de Alicante. ", article)
	repeats := 2048/len(sentence) + 1
	text := strings.Repeat(sentence, repeats)
	if len(text) < 2048 || len(text) > 4096 {
		panic(fmt.Sprintf("articleText: body size %d outside the 2-4 KB reference range", len(text)))
	}
	return text
}

func buildReferenceIndex(tb testing.TB, db *DB, regulations, articlesPer int) {
	tb.Helper()
	for r := 0; r < regulations; r++ {
		id := fmt.Sprintf("reg-%d", r)
		reg := RegulationRow{
			ID:    id,
			Title: fmt.Sprintf("Ordenanza municipal número %d del Ayuntamiento de Alicante", r),
			Kind:  "ordenanza",
		}
		if err := db.UpsertRegulation(reg); err != nil {
			tb.Fatalf("UpsertRegulation: %v", err)
		}
		articles := make([]ArticleRow, 0, articlesPer)
		for a := 1; a <= articlesPer; a++ {
			articles = append(articles, ArticleRow{
				Number:  fmt.Sprintf("%d", a),
				Heading: fmt.Sprintf("Artículo %d", a),
				Text:    articleText(a),
				Path:    "Título I > Capítulo I",
			})
		}
		if err := db.ReplaceArticles(id, articles); err != nil {
			tb.Fatalf("ReplaceArticles: %v", err)
		}
	}
}
