package eco

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fixtureBody loads the committed capture of the page: the Drupal content
// page of the portal, UTF-8, with the site footer and the personal contact
// data masked the way the other captures are. Tests must never transcode it.
func fixtureBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "eco", "ecoparque-y-ecopuntos.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// TestParseCaptureServesTheTwoEcoparques pins the published shape: one
// schedule sentence, two locations, verbatim (P-04). The page writes
// «Barítono Paco Latorre» where the street's proper name is «Barón Paco
// Latorre»: the parser serves the page's bytes, it does not correct the
// source.
func TestParseCaptureServesTheTwoEcoparques(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(1765400000, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if len(page.Parks) != 2 {
		t.Fatalf("the capture publishes 2 ecoparque locations, got %d", len(page.Parks))
	}
	first := page.Parks[0]
	if first.Location != "Avenida de Elche Nº161" {
		t.Errorf("first location %q, want the published one verbatim", first.Location)
	}
	second := page.Parks[1]
	if second.Location != "calle Barítono Paco Latorre, frente al campo municipal 'Antonio Solana'" {
		t.Errorf("second location %q, want the published one verbatim", second.Location)
	}
	wantHours := "de lunes a viernes, de 09:00 a 20:00 horas, y sábados de 09:00 a 14:00 horas"
	for i, p := range page.Parks {
		if p.Hours != wantHours {
			t.Errorf("park %d hours %q, want the published sentence verbatim", i, p.Hours)
		}
	}
}

// TestParseCaptureWasteLists pins the two lists item by item, each one as
// the page writes it (P-04), including the trailing full stops and the
// published shapes («RAEE´s.»).
func TestParseCaptureWasteLists(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	wantNonHazardous := []string{
		"Cartón.", "Plásticos.", "Madera.", "Colchones.", "Voluminosos.",
		"Envases de plástico, latas y bricks.", "Restos de jardinería.",
		"Metal.", "Residuos construcción y demolición.", "Aceite vegetal.",
		"Textil.", "Envases vidrio.", "Vidrio plano.", "Pilas.",
		"Cartuchos y tóners.", "Neumáticos.", "RAEE´s.",
	}
	wantHazardous := []string{
		"Aceite motor.", "Pilas botón.", "Aerosoles llenos.",
		"Baterías coche.", "Baterías de móvil.", "Fluorescentes.",
		"Envases RP.", "Material absorbente contaminado.",
		"Pinturas y barnices.",
	}
	for i, p := range page.Parks {
		if len(p.NonHazardous) != len(wantNonHazardous) {
			t.Fatalf("park %d non-hazardous list carries %d items, want %d", i, len(p.NonHazardous), len(wantNonHazardous))
		}
		for j, item := range wantNonHazardous {
			if p.NonHazardous[j] != item {
				t.Errorf("park %d non-hazardous item %d = %q, want %q", i, j, p.NonHazardous[j], item)
			}
		}
		if len(p.Hazardous) != len(wantHazardous) {
			t.Fatalf("park %d hazardous list carries %d items, want %d", i, len(p.Hazardous), len(wantHazardous))
		}
		for j, item := range wantHazardous {
			if p.Hazardous[j] != item {
				t.Errorf("park %d hazardous item %d = %q, want %q", i, j, p.Hazardous[j], item)
			}
		}
	}
}

// TestParseCaptureEcopointLinkAndStamp pins the two extra facts the answer
// needs: the ecopunto link the page itself publishes (the notice repeats it,
// S4) and the «Última actualización» stamp the page publishes for itself
// (P-08).
func TestParseCaptureEcopointLinkAndStamp(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(1765400000, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if page.EcopointURL != "https://tuhacesalicante.com/quienes-somos/ecopunto/" {
		t.Errorf("ecopoint link %q, want the one the page publishes", page.EcopointURL)
	}
	if page.UpdatedAt == nil {
		t.Fatal("the page publishes «Última actualización: 10/12/2025» and the parse dropped it")
	}
	if got := page.UpdatedAt.Format("2006-01-02"); got != "2025-12-10" {
		t.Errorf("updated stamp %q, want 2025-12-10", got)
	}
}

// TestParseRejectsPageWithoutEcoparqueSection: a page without the ecoparque
// section means the web changed: the parse stops instead of serving an empty
// answer (P-04).
func TestParseRejectsPageWithoutEcoparqueSection(t *testing.T) {
	const doc = "<html><body><p>Otra página</p></body></html>"
	_, err := parsePage([]byte(doc), time.Unix(0, 0).UTC())
	assertSourceChanged(t, err)
}

// TestParseRejectsPageWithoutScheduleSentence: the schedule and the
// locations live in one sentence; a page that no longer phrases it that way
// stops the parse instead of being guessed into locations (P-04).
func TestParseRejectsPageWithoutScheduleSentence(t *testing.T) {
	body := strings.Replace(string(fixtureBody(t)),
		"El servicio de ecoparque está disponible", "El servicio cambió de redacción", 1)
	_, err := parsePage([]byte(body), time.Unix(0, 0).UTC())
	assertSourceChanged(t, err)
}

// TestParseRejectsPageWithoutWasteList: a list the page stops publishing
// stops the parse; the lists are what the answer serves.
func TestParseRejectsPageWithoutWasteList(t *testing.T) {
	body := strings.Replace(string(fixtureBody(t)), "<p>Residuos peligrosos:</p>", "<p>Lista cambiada:</p>", 1)
	_, err := parsePage([]byte(body), time.Unix(0, 0).UTC())
	assertSourceChanged(t, err)
}

// TestParseRejectsPageWithoutEcopointLink: the notice repeats the link the
// page publishes for the ecopunto calendar; a page without it stops the
// parse instead of the program linking a URL it guessed.
func TestParseRejectsPageWithoutEcopointLink(t *testing.T) {
	body := strings.Replace(string(fixtureBody(t)),
		"https://tuhacesalicante.com/quienes-somos/ecopunto/", "https://ejemplo.invalid/ecopunto/", 1)
	_, err := parsePage([]byte(body), time.Unix(0, 0).UTC())
	assertSourceChanged(t, err)
}

// assertSourceChanged checks that err is the typed source_changed error,
// exit code 7.
func assertSourceChanged(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected a source_changed error, got nil")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error", err, err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
}
