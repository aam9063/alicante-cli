package bdns

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// wantSourceChanged asserts that err is the typed source_changed error (§6.3,
// exit 7): the only answer to a shape the API no longer documents.
func wantSourceChanged(t *testing.T, err error) {
	t.Helper()
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error %v, want source_changed", err)
	}
}

// fixtureDir is the directory of the captures the parser is pinned to.
var fixtureDir = filepath.Join("..", "..", "..", "testdata", "bdns")

// fixtureBytes reads one capture of testdata/bdns.
func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(fixtureDir, name))
	if err != nil {
		t.Fatalf("reading the capture %s: %v", name, err)
	}
	return body
}

// TestCapturePresent: the captures SUBV-01 T1 authorized are in the tree,
// so the parser can never drift away from them silently.
func TestCapturePresent(t *testing.T) {
	for _, name := range []string{
		"convocatorias_page0.raw.json",
		"convocatorias_page1.raw.json",
		"convocatoria_948274.raw.json",
		"README.md",
	} {
		if _, err := os.Stat(filepath.Join(fixtureDir, name)); err != nil {
			t.Errorf("the capture %s is missing: %v", name, err)
		}
	}
}

// TestParseSearchReadsTheRealShape: the first page of the capture is the
// real response of 2026-12-12 — ten thin rows, the first one the real
// convocatoria of Almoradí (a town of the province of Alicante the emisor
// criterion must keep out), the whole batch of the same day.
func TestParseSearchReadsTheRealShape(t *testing.T) {
	parsed, err := parseSearch(fixtureBytes(t, "convocatorias_page0.raw.json"))
	if err != nil {
		t.Fatalf("parseSearch: %v", err)
	}
	if len(parsed.rows) != 10 {
		t.Fatalf("rows %d, want the ten of the capture", len(parsed.rows))
	}
	first := parsed.rows[0]
	if first.ID != 1149835 || first.NumeroConvocatoria != "948274" {
		t.Errorf("first row %+v, want the real 948274 of the capture", first)
	}
	if first.Nivel1 != "LOCAL" || first.Nivel2 != "ALMORADÍ" || first.Nivel3 != "AYUNTAMIENTO DE ALMORADÍ" {
		t.Errorf("the órgano fields are not what the capture publishes: %+v", first)
	}
	if first.FechaRecepcion != "2026-12-12" {
		t.Errorf("fechaRecepcion %q, want the capture day", first.FechaRecepcion)
	}
	if !strings.Contains(first.Descripcion, "CERTAMEN FOTOGRAFICO") {
		t.Errorf("title %q is not the bytes of the capture", first.Descripcion)
	}
	if parsed.last {
		t.Error("the first page of the capture carries more pages after it")
	}
}

// TestParseSearchReadsTheSecondPage: the second capture is the page 1 of the
// same search — the pagination the bounded read needs, with real rows of
// other towns of the province (Benissa) and of autonomic and state órganos.
func TestParseSearchReadsTheSecondPage(t *testing.T) {
	parsed, err := parseSearch(fixtureBytes(t, "convocatorias_page1.raw.json"))
	if err != nil {
		t.Fatalf("parseSearch: %v", err)
	}
	if len(parsed.rows) != 10 {
		t.Fatalf("rows %d, want the ten of the capture", len(parsed.rows))
	}
	if parsed.rows[0].NumeroConvocatoria != "948264" {
		t.Errorf("first row %s, want the real 948264 of the capture", parsed.rows[0].NumeroConvocatoria)
	}
	benissa := false
	for _, row := range parsed.rows {
		if row.Nivel2 == "BENISSA" {
			benissa = true
		}
	}
	if !benissa {
		t.Error("the capture of the second page lost the real Benissa row the criterion is pinned to")
	}
}

// TestParseSearchServesTheLastFlag: a page that announces no more pages
// stops the read; a page without the flag keeps it (the walk is capped at
// two pages anyway).
func TestParseSearchServesTheLastFlag(t *testing.T) {
	parsed, err := parseSearch([]byte(`{"content":[],"last":true}`))
	if err != nil {
		t.Fatalf("parseSearch: %v", err)
	}
	if !parsed.last {
		t.Error("last:true did not reach the page")
	}
	parsed, err = parseSearch([]byte(`{"content":[]}`))
	if err != nil {
		t.Fatalf("parseSearch: %v", err)
	}
	if parsed.last {
		t.Error("a page without the last flag claimed to be the last one")
	}
}

// TestParseSearchRejectsAnUnexpectedShape: the WAF rejection page of the
// host is not the API; parsing stops with source_changed, never a guess.
func TestParseSearchRejectsAnUnexpectedShape(t *testing.T) {
	_, err := parseSearch(fixtureBytes(t, "robots.txt"))
	wantSourceChanged(t, err)
}

// TestParseRowRequiresTheFields: a row without id, code, title,
// fechaRecepcion or the two fields of the emisor criterion is a shape the
// API no longer documents (the messages name what is missing).
func TestParseRowRequiresTheFields(t *testing.T) {
	full := rawRow{
		ID:                 1,
		NumeroConvocatoria: "948001",
		Descripcion:        "título",
		FechaRecepcion:     "2026-12-12",
		Nivel2:             "ALICANTE",
		Nivel3:             "AYUNTAMIENTO DE ALICANTE",
	}
	drop := func(field string) rawRow {
		row := full
		switch field {
		case "id":
			row.ID = 0
		case "numeroConvocatoria":
			row.NumeroConvocatoria = ""
		case "descripcion":
			row.Descripcion = ""
		case "fechaRecepcion":
			row.FechaRecepcion = ""
		case "nivel2":
			row.Nivel2 = ""
		case "nivel3":
			row.Nivel3 = ""
		}
		return row
	}
	for _, field := range []string{"id", "numeroConvocatoria", "descripcion", "fechaRecepcion", "nivel2", "nivel3"} {
		if _, err := parseRow(drop(field)); err == nil {
			t.Errorf("a row without %s parsed, want source_changed", field)
		}
	}
	if _, err := parseRow(full); err != nil {
		t.Errorf("parseRow: %v", err)
	}
}

// TestParseDetailReadsTheRealShape: the detail of the capture is the real
// convocatoria 948274 of Almoradí — with a budget of 1000 as published, and
// no window of solicitud at all (the source publishes that one only as
// prose in textInicio/textFin): the nulls are real published shapes (P-04).
func TestParseDetailReadsTheRealShape(t *testing.T) {
	detail, err := parseDetail(fixtureBytes(t, "convocatoria_948274.raw.json"), "948274")
	if err != nil {
		t.Fatalf("parseDetail: %v", err)
	}
	if detail.CodigoBDNS != "948274" {
		t.Errorf("codigoBDNS %q, want 948274", detail.CodigoBDNS)
	}
	if !strings.Contains(detail.Descripcion, "CERTAMEN FOTOGRAFICO") {
		t.Errorf("title %q is not the bytes of the capture", detail.Descripcion)
	}
	if detail.PresupuestoTotal == nil || *detail.PresupuestoTotal != 1000 {
		t.Errorf("presupuestoTotal %+v, want 1000 as published", detail.PresupuestoTotal)
	}
	if detail.FechaInicioSolicitud != nil || detail.FechaFinSolicitud != nil {
		t.Errorf("the capture publishes no window of solicitud: %+v", detail)
	}
	if len(detail.TiposBeneficiarios) != 1 || detail.TiposBeneficiarios[0] != "PERSONAS FÍSICAS QUE NO DESARROLLAN ACTIVIDAD ECONÓMICA" {
		t.Errorf("beneficiaries %+v, want the one tipo the capture publishes", detail.TiposBeneficiarios)
	}
}

// TestParseDetailRejectsAnotherConvocatoria: a detail that names another
// code is not the answer to the row that asked for it.
func TestParseDetailRejectsAnotherConvocatoria(t *testing.T) {
	_, err := parseDetail(fixtureBytes(t, "convocatoria_948274.raw.json"), "948275")
	wantSourceChanged(t, err)
}

// TestParseDetailServesThePublishedWindow: a detail that publishes the
// window of solicitud serves it byte for byte; a malformed date is a shape
// the API no longer documents.
func TestParseDetailServesThePublishedWindow(t *testing.T) {
	body := []byte(`{"codigoBDNS":"948001","descripcion":"título","fechaInicioSolicitud":"2026-12-01","fechaFinSolicitud":"2027-01-15"}`)
	detail, err := parseDetail(body, "948001")
	if err != nil {
		t.Fatalf("parseDetail: %v", err)
	}
	if detail.FechaInicioSolicitud == nil || *detail.FechaInicioSolicitud != "2026-12-01" {
		t.Errorf("open_from %+v, want the published day", detail.FechaInicioSolicitud)
	}
	if detail.FechaFinSolicitud == nil || *detail.FechaFinSolicitud != "2027-01-15" {
		t.Errorf("open_to %+v, want the published day", detail.FechaFinSolicitud)
	}
	malformed := []byte(`{"codigoBDNS":"948001","descripcion":"título","fechaFinSolicitud":"Finalizará el 23 de diciembre de 2026."}`)
	if _, err := parseDetail(malformed, "948001"); err == nil {
		t.Errorf("a prose window in the date field parsed, want source_changed")
	}
}

// TestParseBeneficiariosAcceptsTheSingletonForm: one tipo de beneficiario as
// a single object is the form the API collapses to.
func TestParseBeneficiariosAcceptsTheSingletonForm(t *testing.T) {
	body := []byte(`{"codigoBDNS":"948001","descripcion":"título","tiposBeneficiarios":{"descripcion":"ENTIDADES"}}`)
	detail, err := parseDetail(body, "948001")
	if err != nil {
		t.Fatalf("parseDetail: %v", err)
	}
	if len(detail.TiposBeneficiarios) != 1 || detail.TiposBeneficiarios[0] != "ENTIDADES" {
		t.Errorf("beneficiaries %+v, want the singleton served as one", detail.TiposBeneficiarios)
	}
}
