package depweb

import (
	"os"
	"testing"
)

// The calendar parse reads the two committed captures of the Concejalía:
// the windows of the activities page and the deadline rows of the trámites
// listing (testdata/dep-web, capture of 2026-12-15).

const (
	activitiesCapture = "../../../testdata/dep-web/actividades-deportivas.html"
	tramitesCapture   = "../../../testdata/dep-web/tramites-deportes.html"
)

func readCalendarCapture(t *testing.T, file string) []byte {
	t.Helper()
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", file, err)
	}
	return body
}

// TestParseActivitiesCalendarServesTheWindows: the season and the four
// windows the page publishes, with the year the page writes (and the one
// the season names for the payment window).
func TestParseActivitiesCalendarServesTheWindows(t *testing.T) {
	cal, err := parseActivitiesCalendar(readCalendarCapture(t, activitiesCapture))
	if err != nil {
		t.Fatalf("parseActivitiesCalendar: %v", err)
	}
	if cal.Season != "2026-2027" {
		t.Errorf("Season = %q, want 2026-2027", cal.Season)
	}
	byKind := map[string][]CalendarWindow{}
	for _, w := range cal.Windows {
		byKind[w.Kind] = append(byKind[w.Kind], w)
	}
	if got := byKind["preinscripcion"]; len(got) != 1 || got[0].From != "2026-08-17" || got[0].To != "2026-09-17" {
		t.Errorf("preinscripcion = %+v, want 2026-08-17 to 2026-09-17", got)
	}
	if got := byKind["sorteo"]; len(got) != 1 || got[0].From != "2026-09-21" || got[0].To != "2026-09-21" {
		t.Errorf("sorteo = %+v, want 2026-09-21", got)
	}
	if got := byKind["pago"]; len(got) != 1 || got[0].From != "2026-09-21" || got[0].To != "2026-09-24" {
		t.Errorf("pago = %+v, want 2026-09-21 to 2026-09-24 (year from the season)", got)
	}
	if got := byKind["vacantes"]; len(got) != 2 {
		t.Errorf("vacantes = %d windows, want the adult and the minors ones", len(got))
	} else {
		if got[0].From != "2026-09-29" || len(got[0].For) != 1 || got[0].For[0] != "personas" {
			t.Errorf("vacantes adulto = %+v", got[0])
		}
		if got[1].From != "2026-10-01" || len(got[1].For) != 1 || got[1].For[0] != "menores" {
			t.Errorf("vacantes menores = %+v", got[1])
		}
	}
}

// TestParseTramitesCalendarServesTheDeadlines: every row that publishes a
// plazo comes with its dates and its link, and the Deporte Escolar row is
// the one the capture publishes.
func TestParseTramitesCalendarServesTheDeadlines(t *testing.T) {
	cal, err := parseTramitesCalendar(readCalendarCapture(t, tramitesCapture))
	if err != nil {
		t.Fatalf("parseTramitesCalendar: %v", err)
	}
	if len(cal.Rows) < 5 {
		t.Fatalf("rows with a plazo = %d, want the rows the capture publishes", len(cal.Rows))
	}
	found := map[string]TramitePlazo{}
	for _, row := range cal.Rows {
		found[row.Title] = row
	}
	escolar, ok := found["Inscripción de equipos o colectivos de deportistas para los campeonatos del Deporte Escolar Municipal de Alicante"]
	if !ok {
		t.Fatal("the Deporte Escolar row is not in the answer")
	}
	if escolar.From != "2026-09-14" || escolar.To != "2026-12-19" {
		t.Errorf("Deporte Escolar plazo = %s..%s, want 2026-09-14..2026-12-19", escolar.From, escolar.To)
	}
	if len(escolar.For) == 0 || escolar.For[0] != "entidades" {
		t.Errorf("Deporte Escolar audience = %v, want entidades", escolar.For)
	}
	if escolar.URL == "" {
		t.Error("the Deporte Escolar row carries no link")
	}
}
