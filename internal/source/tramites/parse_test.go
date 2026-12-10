package tramites

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// catalogFixture loads the committed capture of the catalog (SPIKE-02:
// https://sedeelectronica.alicante.es/servicios.php, recortada). Tests must
// never transcode or idealize it.
func catalogFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "servicios.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// sheetFixture loads the committed capture of the empadronamiento sheet
// (SPIKE-02: node/1793 served at its /es/tramites/ alias).
func sheetFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "ficha-tramite-empadronamiento.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// TestParseCatalogGroupsByEpigrafe proves the area comes from the catalog
// grouping (div.epigrafe / its h3 data-epigrafe anchor), never from guessing
// inside the title (SPIKE-02: 35 epigrafes live on the real page; the capture
// keeps five of them, one of them elided down to its h3 alone).
func TestParseCatalogGroupsByEpigrafe(t *testing.T) {
	entries, err := parseCatalog(catalogFixture(t))
	if err != nil {
		t.Fatalf("parseCatalog: %v", err)
	}
	if len(entries) != 17 {
		t.Fatalf("the capture holds 17 procedures across its five elided epigrafes, got %d", len(entries))
	}

	wantAreas := map[string]int{
		"Agencia Local de Desarrollo":       3,
		"Padrón de habitantes":              10,
		"Urbanismo":                         2,
		"Otras solicitudes NO normalizadas": 2,
	}
	gotAreas := map[string]int{}
	for _, e := range entries {
		gotAreas[e.Area]++
	}
	for area, want := range wantAreas {
		if gotAreas[area] != want {
			t.Errorf("area %q holds %d procedures, want %d", area, gotAreas[area], want)
		}
	}
	// The elided epigrafe «Pagos y Recaudación» (the capture keeps its h3 but
	// no procedure under it) invents no rows: the absence of the key pins that
	// (an entry set to 0 would prove nothing, because a missing map key reads
	// as 0).
	if _, ok := gotAreas["Pagos y Recaudación"]; ok {
		t.Errorf("the elided epigrafe «Pagos y Recaudación» holds %d procedures, want none: an epigrafe with no procedures invents no rows", gotAreas["Pagos y Recaudación"])
	}

	// The empadronamiento entry: id from the node path, area from the
	// epigrafe, title as the catalog prints it (trailing space trimmed).
	padron := entries[3]
	if padron.ID != "1793" {
		t.Errorf("first padron entry id %q, want the node id 1793", padron.ID)
	}
	if padron.Area != "Padrón de habitantes" {
		t.Errorf("first padron entry area %q, want the epigrafe name", padron.Area)
	}
	if padron.Title != "Altas y modificaciones en el Padrón Municipal de Habitantes" {
		t.Errorf("first padron entry title %q", padron.Title)
	}
	if padron.URL != "https://www.alicante.es/es/node/1793" {
		t.Errorf("first padron entry url %q", padron.URL)
	}
	if padron.Tramitador {
		t.Error("a Drupal ficha link must not be classified as a tramitador link")
	}

	// A title with a trailing space in the feed is trimmed (the catalog link
	// of node/1748 carries one).
	for _, e := range entries {
		if e.ID == "1748" && strings.HasSuffix(e.Title, " ") {
			t.Errorf("entry 1748 title %q keeps the trailing space of the feed", e.Title)
		}
	}
}

// TestParseCatalogTramitadorEntry pins the direct tramitador link the catalog
// itself carries (Urbanismo): the href is the online link, the id is the whole
// URL (there is no node id to name, and nothing is invented, P-04).
func TestParseCatalogTramitadorEntry(t *testing.T) {
	entries, err := parseCatalog(catalogFixture(t))
	if err != nil {
		t.Fatalf("parseCatalog: %v", err)
	}
	var urb *Entry
	for i := range entries {
		if entries[i].Tramitador {
			if urb != nil {
				t.Fatalf("more than one tramitador entry in the capture")
			}
			urb = &entries[i]
		}
	}
	if urb == nil {
		t.Fatal("the urbanismo tramitador entry was not classified")
	}
	if urb.ID != urb.URL {
		t.Errorf("tramitador entry id %q, want the URL itself (P-04)", urb.ID)
	}
	if urb.URL != "https://bpm.alicante.es/OAC/TramitadorExt.jsp?useClave=true&texpcod=URBA&idioma=es" {
		t.Errorf("tramitador entry url %q is not the observed link", urb.URL)
	}
	if urb.Area != "Urbanismo" {
		t.Errorf("tramitador entry area %q, want the epigrafe name", urb.Area)
	}
}

// TestParseCatalogWithoutEpigrafesIsSourceChanged: a page without the
// epigrafe structure is a shape change, not an empty catalog (§6.3, code 7).
func TestParseCatalogWithoutEpigrafesIsSourceChanged(t *testing.T) {
	_, err := parseCatalog([]byte("<html><body><h2>Catálogo</h2></body></html>"))
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("parseCatalog: %v is not a typed error", err)
	}
	var e *errs.Error
	_ = errors.As(err, &e)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// TestParseSheetEmpadronamiento pins every field of the Drupal sheet against
// the committed capture (SPIKE-02), including the observed texpcod=ES03 of
// the padrón tramitador link (the charter says ES02: the observed value wins,
// task log L5).
func TestParseSheetEmpadronamiento(t *testing.T) {
	sheet, err := parseSheet(sheetFixture(t), "https://www.alicante.es/es/node/1793")
	if err != nil {
		t.Fatalf("parseSheet: %v", err)
	}
	if sheet.Title != "Altas y cambios de domicilio en el Padrón Municipal de Habitantes" {
		t.Errorf("sheet title %q", sheet.Title)
	}
	if sheet.URL != "https://www.alicante.es/es/tramites/altas-y-cambios-domicilio-padron-municipal-habitantes" {
		t.Errorf("sheet url %q is not the canonical address of the ficha", sheet.URL)
	}
	if sheet.Description == nil || !strings.Contains(*sheet.Description, "Inscripción en el Padrón Municipal de Habitantes") {
		t.Errorf("sheet description %v misses the observed text", sheet.Description)
	}
	// The description is the prose of its own field, never the markup or the
	// fields that follow it: the field boundary cuts before the tag that
	// opens the next field, and no tag survives the strip.
	if strings.Contains(*sheet.Description, "field-") || strings.Contains(*sheet.Description, "<div") || strings.Contains(*sheet.Description, "<") {
		t.Errorf("sheet description leaks markup of the sheet: %.80q", *sheet.Description)
	}
	if len(sheet.Documents) != 30 {
		t.Fatalf("sheet documents %d, want the 30 list items of the documentacion field", len(sheet.Documents))
	}
	for _, d := range sheet.Documents {
		if strings.TrimSpace(d.Title) == "" {
			t.Error("a document with an empty title got in: the parse invented nothing and dropped nothing")
		}
	}
	if sheet.Documents[0].URL != nil {
		t.Errorf("first document url %v, want nil: the documentacion field of the capture carries no links", sheet.Documents[0].URL)
	}
	wantPlaces := []string{
		"Oficina de Atención Ciudadana (OAC) 'Séneca'",
		"Oficina de Atención Ciudadana (OAC) 'Labradores'",
	}
	if len(sheet.Places) != len(wantPlaces) {
		t.Fatalf("sheet places %v, want %v", sheet.Places, wantPlaces)
	}
	for i, p := range wantPlaces {
		if sheet.Places[i] != p {
			t.Errorf("place %d %q, want %q", i, sheet.Places[i], p)
		}
	}
	online := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES03&useClave=true"
	if sheet.OnlineURL == nil || *sheet.OnlineURL != online {
		t.Errorf("sheet online url %v, want %q (texpcod ES03 observed, not ES02)", sheet.OnlineURL, online)
	}
	if !sheet.Tramitador {
		t.Error("the observed enlace is a tramitador link and must be classified as one")
	}
	if sheet.CertRequired == nil || !*sheet.CertRequired {
		t.Errorf("sheet cert required %v, want true (field-tramite-con-certificado says Sí)", sheet.CertRequired)
	}
}

// TestParseSheetWithoutFieldsInventsNothing (P-04): a minimal sheet with a
// title and nothing else leaves every optional field null, never invented.
func TestParseSheetWithoutFieldsInventsNothing(t *testing.T) {
	body := []byte(`<html><head><title>x</title></head><body>` +
		`<span property="dc:title" content="Trámite sin ficha completa"></span>` +
		`</body></html>`)
	sheet, err := parseSheet(body, "https://www.alicante.es/es/node/1")
	if err != nil {
		t.Fatalf("parseSheet: %v", err)
	}
	if sheet.Title != "Trámite sin ficha completa" {
		t.Errorf("sheet title %q", sheet.Title)
	}
	if sheet.Description != nil {
		t.Errorf("description %v, want nil (P-04)", sheet.Description)
	}
	if sheet.Documents != nil {
		t.Errorf("documents %v, want nil (P-04)", sheet.Documents)
	}
	if sheet.Places != nil {
		t.Errorf("places %v, want nil (P-04)", sheet.Places)
	}
	if sheet.OnlineURL != nil {
		t.Errorf("online url %v, want nil (P-04): no link means no handoff", sheet.OnlineURL)
	}
	if sheet.CertRequired != nil {
		t.Errorf("cert required %v, want nil (P-04)", sheet.CertRequired)
	}
	if sheet.Tramitador {
		t.Error("no link, no tramitador")
	}
	if sheet.URL != "https://www.alicante.es/es/node/1" {
		t.Errorf("sheet url %q, want the fetched URL when the page carries no canonical", sheet.URL)
	}
}

// TestParseSheetWithoutTitleIsSourceChanged: a page without a title is a
// shape change (§6.3, code 7), never an invented title.
func TestParseSheetWithoutTitleIsSourceChanged(t *testing.T) {
	_, err := parseSheet([]byte("<html><body><p>otra cosa</p></body></html>"), "https://www.alicante.es/es/node/1")
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("parseSheet: %v is not a typed error", err)
	}
	var e *errs.Error
	_ = errors.As(err, &e)
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}

// TestSheetDocumentsCarryModelRefs: the documentacion items travel as
// model.DocumentRef, the shape ARRANQUE §4 gives documents[] (title, url),
// and the first item keeps its full prose.
func TestSheetDocumentsCarryModelRefs(t *testing.T) {
	sheet, err := parseSheet(sheetFixture(t), "https://www.alicante.es/es/node/1793")
	if err != nil {
		t.Fatalf("parseSheet: %v", err)
	}
	var first model.DocumentRef = sheet.Documents[0]
	wantTitle := "Todos los documentos a presentar tienen que estar en vigor y deben ser originales, salvo que se indique lo contrario."
	if first.Title != wantTitle {
		t.Errorf("first document title %q, want the first li of the documentacion field", first.Title)
	}
	if first.URL != nil {
		t.Errorf("first document url %v, want nil", first.URL)
	}
	// A document whose list item carries a link keeps it (title, url).
	var withURL bool
	for _, d := range sheet.Documents {
		if d.URL != nil {
			withURL = true
		}
	}
	if withURL {
		t.Errorf("the capture carries no linked document; a link got invented (P-04)")
	}
}
