package promociones

// Tests of the news parser (VIV-03): the captured shape of
// testdata/promociones/ — node-type-noticias, the body in
// field-name-field-noticia-contenido, the dateline inside the text and
// article:published_time in the head — and the source_changed failures
// when a captured part is lost.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// parseCapture reads one committed capture and parses it.
func parseCapture(t *testing.T, slug string) News {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "promociones", slug+".html"))
	if err != nil {
		t.Fatalf("reading testdata/promociones/%s.html: %v", slug, err)
	}
	news, err := ParseNews(body)
	if err != nil {
		t.Fatalf("parsing testdata/promociones/%s.html: %v", slug, err)
	}
	return news
}

// TestParseNewsFiveCaptures: every committed capture parses with its
// title, its two dates and its body lines (the captured shape of
// SPIKE-14).
func TestParseNewsFiveCaptures(t *testing.T) {
	cases := []struct {
		slug        string
		titleStem   string
		publishedAt string
		dateline    string
	}{
		{"porton-fin", "Alicante termina las 15 viviendas", "2025-12-15T08:43:15+01:00", "2025-12-13"},
		{"porton-entrega", "El Patronato de la Vivienda da las 10 primeras llaves", "2026-04-01T09:05:35+02:00", "2026-03-31"},
		{"san-gabriel", "Alicante acelera las obras de 14 viviendas", "2026-01-12T14:21:39+01:00", "2026-01-12"},
		{"ceuta", "Alicante construirá 32 viviendas sociales", "2025-03-13T11:25:09+01:00", "2025-03-13"},
		{"rabasa", "Alicante acoge en Rabasa la promoción", "2025-04-04T14:10:37+02:00", "2025-04-04"},
	}
	for _, tc := range cases {
		news := parseCapture(t, tc.slug)
		if !strings.Contains(news.Title, tc.titleStem) {
			t.Errorf("%s: title %q does not carry the published stem %q", tc.slug, news.Title, tc.titleStem)
		}
		if news.PublishedAt != tc.publishedAt {
			t.Errorf("%s: article:published_time = %q, want %q (the machine date is served as it is published, never corrected)", tc.slug, news.PublishedAt, tc.publishedAt)
		}
		if _, err := time.Parse(time.RFC3339, news.PublishedAt); err != nil {
			t.Errorf("%s: the published stamp is not RFC3339: %v", tc.slug, err)
		}
		if news.Dateline != tc.dateline {
			t.Errorf("%s: the dateline inside the text = %q, want %q", tc.slug, news.Dateline, tc.dateline)
		}
		if len(news.BodyLines) == 0 {
			t.Errorf("%s: the body field carried no lines", tc.slug)
		}
		if len(news.BodyLines) > 0 && strings.Contains(strings.Join(news.BodyLines, "\n"), "<") {
			t.Errorf("%s: a body line still carries markup", tc.slug)
		}
	}
}

// TestParseNewsServesBothDatesUncorrected pins L5 over the two captures
// whose dates disagree: porton-fin writes «Alicante, 13 de diciembre de
// 2025» in the text and stamps 2025-12-15 in the head; the parser
// serves both exactly as they are published.
func TestParseNewsServesBothDatesUncorrected(t *testing.T) {
	news := parseCapture(t, "porton-fin")
	if news.Dateline != "2025-12-13" {
		t.Errorf("the text date = %q, want 2025-12-13 (what the text writes)", news.Dateline)
	}
	if news.PublishedAt != "2025-12-15T08:43:15+01:00" {
		t.Errorf("the machine date = %q, want 2025-12-15T08:43:15+01:00 (what the head stamps)", news.PublishedAt)
	}
	stamp, err := time.Parse(time.RFC3339, news.PublishedAt)
	if err != nil {
		t.Fatalf("the stamp: %v", err)
	}
	if stamp.Format("2006-01-02") == news.Dateline {
		t.Error("the fixture lost the disagreement the test pins: the two captures must carry different days")
	}
}

// TestParseNewsChangedShape: a capture that loses a documented part —
// the content type, the title, the body field or the machine date —
// stops with source_changed, never a shorter answer.
func TestParseNewsChangedShape(t *testing.T) {
	good, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "promociones", "porton-entrega.html"))
	if err != nil {
		t.Fatalf("reading the capture: %v", err)
	}
	body := string(good)
	cases := map[string]string{
		"no es una noticia":        strings.Replace(body, "node-type-noticias", "node-type-tramites", 1),
		"sin título en dc:title":   strings.Replace(body, `<span property="dc:title" content=`, `<span property="dc:subject" content=`, 1),
		"sin cuerpo en el campo":   strings.Replace(body, "field-name-field-noticia-contenido", "field-name-body", 1),
		"sin fecha de publicación": strings.Replace(body, `property="article:published_time"`, `property="article:modified_time"`, 1),
		"fecha ilegible":           strings.Replace(body, `content="2026-04-01T09:05:35+02:00"`, `content="ayer por la mañana"`, 1),
	}
	for name, mutated := range cases {
		_, err := ParseNews([]byte(mutated))
		if err == nil {
			t.Errorf("%s: the parse answered news instead of failing", name)
			continue
		}
		if e, ok := err.(*errs.Error); !ok || e.Type != errs.TypeSourceChanged {
			t.Errorf("%s: the failure is %v, want source_changed", name, err)
		}
	}
}

// TestParseNewsDatelineWithoutTheTextDate: a body whose text carries no
// dateline still parses — the meta date is served and the text date
// stays empty, as the capture documents (P-04: nothing is guessed).
func TestParseNewsDatelineWithoutTheTextDate(t *testing.T) {
	if got := ParseNewsDateline([]string{"El Patronato ha entregado las viviendas."}); got != "" {
		t.Errorf("a body without dateline answered %q, want empty", got)
	}
	if got := ParseNewsDateline([]string{"Alicante, 31 de marzo de 2026. El Patronato ha entregado."}); got != "2026-03-31" {
		t.Errorf("the dateline = %q, want 2026-03-31", got)
	}
}
