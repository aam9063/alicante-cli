package depweb

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/pdftext"
)

const (
	basesCapture = "../../../testdata/dep-ent/bases-reservas-2026-2027.pdf"
	hubCapture   = "../../../testdata/dep-ent/subvenciones-hub.html"
)

func basesText(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(basesCapture)
	if err != nil {
		t.Fatalf("reading %s: %v", basesCapture, err)
	}
	ex, err := pdftext.Extract(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	return ex.Text
}

// TestParseBasesReservasServesTheCover: the title, the season and the index
// of sections of the cover, on both engines.
func TestParseBasesReservasServesTheCover(t *testing.T) {
	bases, err := parseBasesReservas(basesText(t), "sha")
	if err != nil {
		t.Fatalf("parseBasesReservas: %v", err)
	}
	if !strings.Contains(bases.Title, "RESERVAS DE TEMPORADA") || !strings.Contains(bases.Title, "2026/2027") {
		t.Errorf("title = %q", bases.Title)
	}
	if bases.Season != "2026/2027" {
		t.Errorf("season = %q, want 2026/2027", bases.Season)
	}
	if len(bases.Sections) < 8 {
		t.Fatalf("sections = %d, want the index of the cover", len(bases.Sections))
	}
	joined := strings.Join(bases.Sections, " | ")
	for _, want := range []string{"OBJETIVO DEL TRÁMITE", "PLAZO DE SOLICITUD", "REQUISITOS", "ANULACIONES"} {
		if !strings.Contains(joined, want) {
			t.Errorf("index misses %q: %v", want, bases.Sections)
		}
	}
}

// TestParseBasesReservasDegradesOnForeignText: text without the anchors is
// the layout sentinel, never half-read data.
func TestParseBasesReservasDegradesOnForeignText(t *testing.T) {
	if _, err := parseBasesReservas("texto sin bases", ""); err != errEntitiesLayout {
		t.Errorf("parseBasesReservas(foreign) = %v, want errEntitiesLayout", err)
	}
	if _, err := parseSubvencionesHub([]byte("<html>sin nada</html>")); err != errEntitiesLayout {
		t.Errorf("parseSubvencionesHub(foreign) = %v, want errEntitiesLayout", err)
	}
}

// TestParseSubvencionesHubServesTheNineLines: the heading and the subsidy
// lines with their trámite links.
func TestParseSubvencionesHubServesTheNineLines(t *testing.T) {
	body, err := os.ReadFile(hubCapture)
	if err != nil {
		t.Fatalf("reading %s: %v", hubCapture, err)
	}
	hub, err := parseSubvencionesHub(body)
	if err != nil {
		t.Fatalf("parseSubvencionesHub: %v", err)
	}
	if !strings.Contains(hub.Title, "subvenciones") {
		t.Errorf("title = %q", hub.Title)
	}
	if len(hub.Grants) != 9 {
		t.Errorf("grants = %d, want the nine lines of the hub: %+v", len(hub.Grants), hub.Grants)
	}
	for _, g := range hub.Grants {
		if !strings.Contains(g.URL, "/es/tramites/") {
			t.Errorf("grant %q without a trámite link: %s", g.Label, g.URL)
		}
	}
}
