package grua

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// capturedBody is the committed capture of the trámite sheet, the only
// fixture the parser tests need: the parser is pinned to the shape the
// portal served on 2026-12-13.
func capturedBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "grua", "retirada-deposito-mal-estacionado.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// capturedTime is the fetch moment the tests stamp, fixed so nothing
// depends on the clock.
var capturedTime = time.Date(2026, 12, 13, 12, 0, 0, 0, time.FixedZone("CET", 3600))

// TestParseSheetServesTheCapture: the parser answers the five parts the
// row serves (where, fees grouped, remission, documentation, annexes),
// every line verbatim as the sheet publishes it (P-04, L3).
func TestParseSheetServesTheCapture(t *testing.T) {
	sheet, err := parseSheet(capturedBody(t), capturedTime)
	if err != nil {
		t.Fatalf("parseSheet: %v", err)
	}
	if sheet.Title != "Retirada del depósito municipal de un vehículo que ha sido retirado por encontrarse mal estacionado" {
		t.Errorf("title %q", sheet.Title)
	}
	wantWhere := "Diríjase al Depósito Municipal de Vehículos de la calle Metalurgias s/n (tfno. [[TELEFONO_OCULTO]]-[[TELEFONO_OCULTO]]) , donde deberá abonar las tasas correspondientes al remolque y a la estancia del vehículo."
	if sheet.Where != wantWhere {
		t.Errorf("where %q, want %q", sheet.Where, wantWhere)
	}
	wantIntro := "La cuota tributaria exigida se corresponderá con las siguientes tarifas:"
	if sheet.FeesIntro != wantIntro {
		t.Errorf("fees intro %q, want %q", sheet.FeesIntro, wantIntro)
	}
	if len(sheet.Fees) != 2 {
		t.Fatalf("the sheet carries %d fee groups, want 2", len(sheet.Fees))
	}
	if sheet.Fees[0].Heading != "Retiradas de vehículos de la vía pública." {
		t.Errorf("group 1 heading %q", sheet.Fees[0].Heading)
	}
	wantRemoval := []string{
		"Por retirada de motocicletas o cualquier otro vehículo de dos ruedas 51,81 €",
		"Por retirada de vehículos de hasta 1.500 Kg. de peso 106,09 €",
		"Por retirada de vehículos de más de 1.500 Kg. de peso 159,14 €",
	}
	if len(sheet.Fees[0].Lines) != len(wantRemoval) {
		t.Fatalf("group 1 carries %d lines, want %d", len(sheet.Fees[0].Lines), len(wantRemoval))
	}
	for i, line := range wantRemoval {
		if sheet.Fees[0].Lines[i] != line {
			t.Errorf("group 1 line %d %q, want %q", i, sheet.Fees[0].Lines[i], line)
		}
	}
	if sheet.Fees[1].Heading != "Cuotas por almacenaje de vehículos." {
		t.Errorf("group 2 heading %q", sheet.Fees[1].Heading)
	}
	wantStorage := []string{
		"Por almacenaje de motocicletas o cualquier otro vehículo de dos ruedas. 10,61 € / día",
		"Por almacenaje de vehículos de hasta 1.500 Kg. de peso. 21,22 € / día",
		"Por almacenaje de vehículos de más de 1.500 Kg. de peso. 31,83 € / día",
		"Por la inmovilización de vehículos de cualquier clase. 53,05 €",
	}
	if len(sheet.Fees[1].Lines) != len(wantStorage) {
		t.Fatalf("group 2 carries %d lines, want %d", len(sheet.Fees[1].Lines), len(wantStorage))
	}
	for i, line := range wantStorage {
		if sheet.Fees[1].Lines[i] != line {
			t.Errorf("group 2 line %d %q, want %q", i, sheet.Fees[1].Lines[i], line)
		}
	}
	wantOrdinance := "Para más información, consulte la ordenanza fiscal por la cual se regulan las tasas de servicios generales."
	if sheet.Ordinance != wantOrdinance {
		t.Errorf("ordinance remission %q, want %q", sheet.Ordinance, wantOrdinance)
	}
	wantDocs := []string{
		"DNI y Permiso de Conducción.",
		"Permiso de Circulación del vehículo.",
		"Tarjeta de Inspección Técnica.",
		"Certificado de Seguro Obligatorio.",
		"Si no es el propietario, autorización escrita del mismo.",
	}
	if len(sheet.Documentation) != len(wantDocs) {
		t.Fatalf("documentation carries %d items, want %d", len(sheet.Documentation), len(wantDocs))
	}
	for i, doc := range wantDocs {
		if sheet.Documentation[i] != doc {
			t.Errorf("documentation %d %q, want %q", i, sheet.Documentation[i], doc)
		}
	}
	if len(sheet.Annexes) != 1 {
		t.Fatalf("the sheet carries %d annexes, want 1", len(sheet.Annexes))
	}
	if sheet.Annexes[0].Label != "Autorización Retirada Vehículo Depósito Municipal" {
		t.Errorf("annex label %q", sheet.Annexes[0].Label)
	}
	if !strings.HasSuffix(sheet.Annexes[0].URL, "autorizacion-retirada-vehiculo-deposito.pdf") {
		t.Errorf("annex url %q, want the published PDF", sheet.Annexes[0].URL)
	}
	if sheet.PublishedAt != "2024-04-05T10:11:38+02:00" {
		t.Errorf("published_at %q", sheet.PublishedAt)
	}
	if sheet.ChangedAt != "2024-04-05" {
		t.Errorf("changed_at %q", sheet.ChangedAt)
	}
	if !sheet.RetrievedAt.Equal(capturedTime) {
		t.Errorf("retrieved_at %v, want %v", sheet.RetrievedAt, capturedTime)
	}
}

// TestParseSheetRejectsAForeignShape: a body that lost any of the parts
// the row serves is a source_changed, never a shorter sheet (P-04).
func TestParseSheetRejectsAForeignShape(t *testing.T) {
	body := string(capturedBody(t))
	cuts := []struct {
		name string
		mark string
	}{
		{"the depot sentence", "Diríjase al Depósito Municipal de Vehículos"},
		{"the tariffs sentence", "La cuota tributaria exigida"},
		{"the removal group", "Retiradas de vehículos de la vía pública"},
		{"the storage group", "Cuotas por almacenaje de vehículos"},
		{"the ordinance remission", "Para más información, consulte la ordenanza fiscal"},
		{"the documentation field", "field-tramite-documentacion"},
		{"the annexes field", "field-tramite-anexos"},
	}
	// A textual cut has to remove every copy of the phrase: the portal
	// repeats the description in its meta tags, and the parser only reads
	// the field.
	for _, cut := range cuts {
		cutBody := strings.ReplaceAll(body, cut.mark, "eliminado")
		if _, err := parseSheet([]byte(cutBody), capturedTime); err == nil {
			t.Errorf("a sheet without %s was parsed instead of refused", cut.name)
		} else if !strings.Contains(err.Error(), "ha cambiado") {
			t.Errorf("a sheet without %s answered %v, want the source_changed message", cut.name, err)
		}
	}
	if _, err := parseSheet([]byte("<html>otra cosa</html>"), capturedTime); err == nil {
		t.Error("a foreign content type was parsed instead of refused")
	}
}
