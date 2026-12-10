package edictos

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fixtureBody loads the committed capture of the feed: 10 items, ISO-8859-1,
// CRLF line endings, anonymised (SPIKE-02). Tests must never transcode it.
func fixtureBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "edictos", "edictos.rss"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// TestParseCaptureHonoursISODeclaration proves the parser reads the ISO-8859-1
// declaration and decodes accordingly: with the committed capture the accents
// come out right, while a parser that had assumed UTF-8 would produce mojibake
// (SPIKE-02: the bytes are Latin-1, the ó of "Electrónica" is 0xF3).
func TestParseCaptureHonoursISODeclaration(t *testing.T) {
	channel, notices, err := parseFeed(fixtureBody(t), time.Unix(0, 0).UTC(), FeedURL)
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}

	// The feed header also carries the accent, decoded from the declaration.
	if channel.Title != "Sede Electrónica del Ayuntamiento de Alicante - Tablón de Anuncios y Edictos" {
		t.Errorf("channel title %q does not decode the ISO-8859-1 declaration", channel.Title)
	}
	if strings.Contains(channel.Title, "Ã³") || strings.Contains(channel.Title, "Ã±") {
		t.Errorf("channel title %q is mojibake: the parser did not honour the declared encoding", channel.Title)
	}

	if len(notices) != 10 {
		t.Fatalf("the capture holds 10 items, got %d", len(notices))
	}
	first := notices[0].Title
	if !strings.Contains(first, "rectificación") || !strings.Contains(first, "provisión") {
		t.Errorf("first title %q does not decode its accents", first)
	}
	if strings.Contains(first, "Ã³") || strings.Contains(first, "\u00c3\u00ad") {
		t.Errorf("first title %q is mojibake: the parser did not honour the declared encoding", first)
	}
}

// TestParseCaptureFields pins the normalized shape of the capture: guid as
// stable id, category mapping, pubDate in its own zone and the original title
// kept in raw_title (P-04).
func TestParseCaptureFields(t *testing.T) {
	_, notices, err := parseFeed(fixtureBody(t), time.Unix(1765400000, 0).UTC(), FeedURL)
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if len(notices) != 10 {
		t.Fatalf("the capture holds 10 items, got %d", len(notices))
	}

	first := notices[0]
	if first.ID != "https://sedeelectronica.alicante.es/documento_edicto.php?guid=1ce7fe74-b342-4b52-a1d9-ee8a6f40cad9&externo=0" {
		t.Errorf("first notice id %q is not the guid of the item", first.ID)
	}
	if first.URL != first.ID {
		t.Errorf("first notice url %q is not the guid/link of the item", first.URL)
	}
	if first.Source != SourceID {
		t.Errorf("first notice source %q, want %q", first.Source, SourceID)
	}
	if first.SourceURL != FeedURL {
		t.Errorf("first notice source_url %q, want %q", first.SourceURL, FeedURL)
	}
	if first.RawTitle != first.Title {
		t.Errorf("raw_title %q must keep the title %q byte for byte (P-04)", first.RawTitle, first.Title)
	}
	if got := first.PublishedAt.Format(time.RFC3339); got != "2026-12-10T00:00:00+01:00" {
		t.Errorf("first pubDate %q, want 2026-12-10T00:00:00+01:00", got)
	}
	if first.Category != "municipal" {
		t.Errorf("first category %q, want municipal", first.Category)
	}
	if first.RetrievedAt.IsZero() {
		t.Error("first notice retrieved_at is zero: the fetch moment was not stamped")
	}

	const others = "Edicto publicado por otros organismos"
	other := notices[7].Title
	if !strings.Contains(other, "herencia testada") {
		t.Fatalf("item 8 %q is not the others-organism item", other)
	}
	if notices[7].Category != "other_body" {
		t.Errorf("category of %q is %q, want other_body", other, others)
	}

	// Municipal items before the others item stay municipal.
	for i, n := range notices[:7] {
		if n.Category != "municipal" {
			t.Errorf("notice %d category %q, want municipal", i, n.Category)
		}
	}
}

// TestParseCaptureExpediente checks the fixed rule: the expediente lives in
// the title, only when it is there (P-04: never invented).
func TestParseCaptureExpediente(t *testing.T) {
	_, notices, err := parseFeed(fixtureBody(t), time.Unix(0, 0).UTC(), FeedURL)
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if len(notices) != 10 {
		t.Fatalf("the capture holds 10 items, got %d", len(notices))
	}
	for i, n := range notices {
		if i == 8 {
			continue
		}
		if n.Expediente != nil {
			t.Errorf("notice %d carries an invented expediente %q (P-04)", i, *n.Expediente)
		}
	}
	got := notices[8].Expediente
	if got == nil || *got != "A01-2026000023" {
		t.Errorf("notice 9 expediente %v, want A01-2026000023", got)
	}
}

// TestExtractExpedienteShapes covers every expediente shape observed in the
// feed (SPIKE-02: OVSA2026000361-189/26, MEJD2026000007, A01-2026000023,
// A01-2026000025, VPRI/2026/03/014/0008/00, OVAA2025000058) plus titles
// without one.
func TestExtractExpedienteShapes(t *testing.T) {
	cases := []struct {
		name  string
		title string
		want  string
	}{
		{
			name:  "con sufijo de notificacion",
			title: "Edicto de notificación OVSA2026000361-189/26 de adjudicación",
			want:  "OVSA2026000361-189/26",
		},
		{
			name:  "prefijo de área",
			title: "Edicto de aprobación definitiva MEJD2026000007 del proyecto",
			want:  "MEJD2026000007",
		},
		{
			name:  "con rótulo Expte",
			title: "Anuncio de solicitud de licencia. Expte. A01-2026000023",
			want:  "A01-2026000023",
		},
		{
			name:  "segundo expediente A01",
			title: "Anuncio de licencia. Expte. A01-2026000025",
			want:  "A01-2026000025",
		},
		{
			name:  "forma con barras",
			title: "Edicto del expediente VPRI/2026/03/014/0008/00 de obras",
			want:  "VPRI/2026/03/014/0008/00",
		},
		{
			name:  "año anterior",
			title: "Edicto de notificación OVAA2025000058 de tasas",
			want:  "OVAA2025000058",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := extractExpediente(tc.title)
			if got == nil || *got != tc.want {
				t.Errorf("extractExpediente(%q) = %v, want %q", tc.title, got, tc.want)
			}
		})
	}
}

// TestExtractExpedienteAbsent proves the pattern never invents: a title
// without an expediente of the observed family keeps expediente null (P-04),
// even when the title carries magazine-style numbers that are not expedientes.
func TestExtractExpedienteAbsent(t *testing.T) {
	for _, title := range []string{
		"Edicto de formalización de inventario de la herencia testada de [[INICIALES_OCULTAS]]",
		"Anuncio n.º 33 de apertura de sobres de identidad de los aspirantes",
		"Ordenanzas 2026/143 y 2026/144 del Ayuntamiento",
		"Convocatoria para la provisión de un puesto (1404) reservado a funcionarios",
	} {
		if got := extractExpediente(title); got != nil {
			t.Errorf("extractExpediente(%q) = %q, want null (P-04)", title, *got)
		}
	}
}

// The other statement of this test (the mojibake guard) lives in
// TestParseCaptureHonoursISODeclaration; this one proves the accents of a
// complete document decode the same way.
func TestParseFullDocument(t *testing.T) {
	const doc = "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\r\n" +
		"<rss version=\"2.0\">\r\n" +
		"<channel>\r\n" +
		// Latin-1 bytes: ó is 0xF3, the shape the live feed publishes.
		"<title>Tabl\xf3n de prueba</title>\r\n" +
		"<item><title>Aprobaci\xf3n del proyecto MEJD2026000007</title>\r\n" +
		// The description carries the accents as Latin-1 bytes too (í 0xED,
		// ó 0xF3, ú 0xFA): a genuine Latin-1 feed encodes the whole document,
		// not just the title. The description is read only to be discarded
		// (P-07), so nothing asserts on it.
		"<description>Edicto del Ayuntamiento de Alicante. En per\xedodo de exposici\xf3n p\xfablica desde el 01/12/2026 hasta el 15/12/2026</description>\r\n" +
		"<link>https://sedeelectronica.alicante.es/documento_edicto.php?guid=abc&amp;externo=0</link>\r\n" +
		"<pubDate>Tue, 01 Dec 2026 00:00:00 +0100</pubDate>\r\n" +
		"<category domain=\"sedeelectronica.alicante.es\">Edictos Municipales</category>\r\n" +
		"<guid isPermaLink=\"true\">https://sedeelectronica.alicante.es/documento_edicto.php?guid=abc&amp;externo=0</guid>\r\n" +
		"</item>\r\n" +
		"</channel>\r\n" +
		"</rss>\r\n"
	channel, notices, err := parseFeed([]byte(doc), time.Unix(0, 0).UTC(), FeedURL)
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if channel.Title != "Tablón de prueba" {
		t.Errorf("channel title %q decodes wrong", channel.Title)
	}
	if len(notices) != 1 {
		t.Fatalf("got %d notices, want 1", len(notices))
	}
	if !strings.Contains(notices[0].Title, "Aprobación") {
		t.Errorf("title %q does not decode its accents", notices[0].Title)
	}
	if notices[0].Expediente == nil || *notices[0].Expediente != "MEJD2026000007" {
		t.Errorf("expediente %v, want MEJD2026000007", notices[0].Expediente)
	}
}

// TestParseRejectsUTF8BytesUnderLatinDeclaration pins the cheap heuristic:
// under a Latin-1 declaration, bytes that look like UTF-8 (0xC2/0xC3 followed
// by a continuation byte) mean the declared encoding no longer matches the
// bytes: the parse stops with source_changed instead of transcoding blindly
// and serving silent mojibake ("AprobaciÃ³n").
func TestParseRejectsUTF8BytesUnderLatinDeclaration(t *testing.T) {
	// "Aprobación" encoded in UTF-8: ó is 0xC3 0xB3.
	const doc = "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\r\n" +
		"<rss version=\"2.0\"><channel>\r\n" +
		"<item><title>Aprobaci\xc3\xb3n del proyecto</title>\r\n" +
		"<link>https://sedeelectronica.alicante.es/documento_edicto.php?guid=abc&amp;externo=0</link>\r\n" +
		"<category>Edictos Municipales</category>\r\n" +
		"<guid isPermaLink=\"true\">https://sedeelectronica.alicante.es/documento_edicto.php?guid=abc&amp;externo=0</guid>\r\n" +
		"</item></channel></rss>\r\n"
	_, _, err := parseFeed([]byte(doc), time.Unix(0, 0).UTC(), FeedURL)
	if err == nil {
		t.Fatal("parseFeed accepted UTF-8 bytes under a Latin-1 declaration")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error", err, err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
	if strings.Contains(fmt.Sprint(err), "Aprobaci\u00c3\u00b3") {
		t.Errorf("the error text carries mojibake: %v", err)
	}
}

// TestParseCollapsesTitleWhitespaceKeepsRawTitle: a <title> split across
// lines keeps its inner whitespace byte for byte in raw_title (P-04), while
// title reads as one line with single spaces.
func TestParseCollapsesTitleWhitespaceKeepsRawTitle(t *testing.T) {
	const doc = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" +
		"<rss version=\"2.0\"><channel>\n" +
		"<item><title>Anuncio de prueba\n\t\t\tcon salto de línea</title>\n" +
		"<link>https://sedeelectronica.alicante.es/documento_edicto.php?guid=abc&amp;externo=0</link>\n" +
		"<category>Edictos Municipales</category>\n" +
		"<guid isPermaLink=\"true\">https://sedeelectronica.alicante.es/documento_edicto.php?guid=abc&amp;externo=0</guid>\n" +
		"</item></channel></rss>\n"
	_, notices, err := parseFeed([]byte(doc), time.Unix(0, 0).UTC(), FeedURL)
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if len(notices) != 1 {
		t.Fatalf("got %d notices, want 1", len(notices))
	}
	n := notices[0]
	if n.Title != "Anuncio de prueba con salto de línea" {
		t.Errorf("title %q keeps the inner whitespace, want it collapsed", n.Title)
	}
	wantRaw := "Anuncio de prueba\n\t\t\tcon salto de línea"
	if n.RawTitle != wantRaw {
		t.Errorf("raw_title %q is not byte-exact, want %q (P-04)", n.RawTitle, wantRaw)
	}
	if n.Title == n.RawTitle {
		t.Error("title and raw_title must differ when the feed splits the title across lines")
	}
}

// TestParseRejectsUnknownDeclaration pins the honest failure: a feed that
// declares an encoding the parser cannot honour stops with an error instead
// of decoding by assumption (P-04).
func TestParseRejectsUnknownDeclaration(t *testing.T) {
	const doc = "<?xml version=\"1.0\" encoding=\"SHIFT_JIS\"?><channel><item><title>t</title></item></channel>"
	if _, _, err := parseFeed([]byte(doc), time.Unix(0, 0).UTC(), FeedURL); err == nil {
		t.Error("parseFeed accepted a declared encoding it cannot honour")
	}
}

// TestParseRejectsWrongUTF8Declaration pins the other honest failure: bytes
// that are not valid UTF-8 under a UTF-8 declaration stop the parse.
func TestParseRejectsWrongUTF8Declaration(t *testing.T) {
	const doc = "<?xml version=\"1.0\" encoding=\"UTF-8\"?><channel><title>Electr\xf3nica</title></channel>"
	if _, _, err := parseFeed([]byte(doc), time.Unix(0, 0).UTC(), FeedURL); err == nil {
		t.Error("parseFeed accepted invalid UTF-8 bytes under a UTF-8 declaration")
	}
}

// TestParseRejectsBadPubDate: a pubDate the parser cannot read stops the
// parse instead of inventing a null date (P-04).
func TestParseRejectsBadPubDate(t *testing.T) {
	const doc = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<channel>\n" +
		"<item><title>t</title><pubDate>ayer por la tarde</pubDate></item>\n</channel>"
	if _, _, err := parseFeed([]byte(doc), time.Unix(0, 0).UTC(), FeedURL); err == nil {
		t.Error("parseFeed accepted a pubDate it cannot parse")
	}
}

// TestParseRejectsUnknownCategory: a category outside the two observed values
// stops the parse (the feed would have changed shape).
func TestParseRejectsUnknownCategory(t *testing.T) {
	const doc = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<channel>\n" +
		"<item><title>t</title><category>nueva categoria</category></item>\n</channel>"
	if _, _, err := parseFeed([]byte(doc), time.Unix(0, 0).UTC(), FeedURL); err == nil {
		t.Error("parseFeed accepted a category outside the observed vocabulary")
	}
}
