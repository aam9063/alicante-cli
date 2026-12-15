package cli

// Tests of the `sports calendar` row (DEP-01): the timeline of the two
// pages of the Concejalía, the filters, the readable render, the JSON
// contract against its schema, the goldens and the typed failures. The
// captures of testdata/dep-web are served from a local server on 127.0.0.1.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
)

// calendarFixtureServer serves the two calendar captures the way the portal
// serves them.
func calendarFixtureServer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-web", file))
			if err != nil {
				t.Fatalf("reading the committed capture %s: %v", file, err)
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas", serve("actividades-deportivas.html"))
	mux.HandleFunc("/es/tramites/deportes", serve("tramites-deportes.html"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// withCalendarFixtures points the source at the captures and fixes the
// clock at the capture day.
func withCalendarFixtures(t *testing.T) {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", calendarFixtureServer(t))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := newApp
	fixed := time.Date(2026, 12, 15, 12, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestSportsCalendarEndToEndServesTheTimeline: the row answers one timeline
// with the windows of the activities page and the deadlines of the trámites.
func TestSportsCalendarEndToEndServesTheTimeline(t *testing.T) {
	withCalendarFixtures(t)
	stdout, stderr, code := runMain("sports", "calendar", "--season", "2026-2027", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Kind string   `json:"kind"`
			For  []string `json:"for"`
			From *string  `json:"from"`
			To   *string  `json:"to"`
			URL  string   `json:"url"`
		} `json:"data"`
		Meta struct {
			Source      string  `json:"source"`
			Attribution string  `json:"attribution"`
			Notice      *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	kinds := map[string]bool{}
	for _, e := range envelope.Data {
		kinds[e.Kind] = true
		if e.URL == "" {
			t.Errorf("entry %+v carries no link", e)
		}
	}
	for _, want := range []string{"preinscripcion", "sorteo", "pago", "vacantes", "tramite"} {
		if !kinds[want] {
			t.Errorf("the timeline misses the kind %q", want)
		}
	}
	if envelope.Meta.Source != "SRC-DEP-WEB" || envelope.Meta.Notice == nil {
		t.Errorf("meta %+v, want the source attribution and its notice", envelope.Meta)
	}
}

// TestSportsCalendarForMinorsFiltersTheAudience: --for menores keeps only
// the entries the source names for minors.
func TestSportsCalendarForMinorsFiltersTheAudience(t *testing.T) {
	withCalendarFixtures(t)
	stdout, stderr, code := runMain("sports", "calendar", "--for", "menores", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Title string   `json:"title"`
			For   []string `json:"for"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) == 0 {
		t.Fatal("--for menores answered nothing")
	}
	for _, e := range envelope.Data {
		if len(e.For) == 0 {
			continue // the source names no audience: the entry is for everyone
		}
		ok := false
		for _, who := range e.For {
			if who == "menores" {
				ok = true
			}
		}
		if !ok {
			t.Errorf("entry %q is not for minors: %v", e.Title, e.For)
		}
	}
}

// TestSportsCalendarRejectsAnUnknownAudience: an unknown --for is a usage
// error naming the three audiences.
func TestSportsCalendarRejectsAnUnknownAudience(t *testing.T) {
	withCalendarFixtures(t)
	stdout, stderr, code := runMain("sports", "calendar", "--for", "mayores")
	if code != 2 {
		t.Fatalf("exit code %d, want 2 (usage), stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("a usage error left %q on stdout", stdout)
	}
	for _, want := range []string{"personas", "menores", "entidades"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not name %q", stderr, want)
		}
	}
}

// TestSportsCalendarOfflineFailsWithExit6: --offline without cache is the
// typed source_unavailable answer.
func TestSportsCalendarOfflineFailsWithExit6(t *testing.T) {
	withCalendarFixtures(t)
	stdout, stderr, code := runMain("sports", "calendar", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}
}

// TestSportsCalendarTextIsReadable: the text render is a timeline with the
// dates, the title and the link.
func TestSportsCalendarTextIsReadable(t *testing.T) {
	withCalendarFixtures(t)
	stdout, stderr, code := runMain("sports", "calendar")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Calendario de la temporada", "Preinscripción online", "2026-08-17 → 2026-09-17", "Sorteo"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("text output misses %q:\n%s", want, stdout)
		}
	}
}

// sampleSportsCalendar builds a deterministic timeline of the capture for
// the goldens and the schema.
func sampleSportsCalendar() app.SportsCalendarResult {
	from, to, season := "2026-08-17", "2026-09-17", "2026-2027"
	day := "2026-09-21"
	entries := []app.SportsCalendarEntry{
		{
			ID:        "ventana-preinscripcion-preinscripcion-online",
			Source:    "SRC-DEP-WEB",
			SourceURL: "https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas",
			Kind:      "preinscripcion",
			Title:     "Preinscripción online",
			For:       []string{"personas"},
			Season:    &season,
			From:      &from,
			To:        &to,
			Text:      "Preinscripción online : del lunes 17 de agosto al jueves 17 de septiembre 2026.",
			URL:       "https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas",
		},
		{
			ID:        "ventana-sorteo-sorteo",
			Source:    "SRC-DEP-WEB",
			SourceURL: "https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas",
			Kind:      "sorteo",
			Title:     "Sorteo",
			For:       []string{"personas"},
			Season:    &season,
			From:      &day,
			To:        &day,
			Text:      "Sorteo: lunes 21 de septiembre 2026.",
			URL:       "https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas",
		},
	}
	notice := "Las ventanas de la temporada salen de la página de actividades deportivas municipales (https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas) y los plazos de cada trámite del listado de la Concejalía (https://www.alicante.es/es/tramites/deportes). Cada entrada lleva su página."
	meta := outputMeta("SRC-DEP-WEB", "https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas", sportsGoldenTime, notice)
	return app.SportsCalendarResult{Entries: entries, Meta: meta}
}

// TestGoldenSportsCalendarText pins the readable render of the timeline.
func TestGoldenSportsCalendarText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsCalendarText(&buf, sampleSportsCalendar()); err != nil {
		t.Fatalf("renderSportsCalendarText: %v", err)
	}
	checkGolden(t, "sports-calendar.txt", buf.String())
}

// TestGoldenSportsCalendarJSON pins the JSON envelope of the timeline.
func TestGoldenSportsCalendarJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsCalendarEnvelope(&buf, sampleSportsCalendar()); err != nil {
		t.Fatalf("renderSportsCalendarEnvelope: %v", err)
	}
	checkGolden(t, "sports-calendar.json", buf.String())
}

// TestGoldenSportsCalendarJSONL pins the one-envelope-per-line contract.
func TestGoldenSportsCalendarJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsCalendarJSONL(&buf, sampleSportsCalendar()); err != nil {
		t.Fatalf("renderSportsCalendarJSONL: %v", err)
	}
	checkGolden(t, "sports-calendar.jsonl", buf.String())
}

// TestSportsCalendarValidatesAgainstItsSchema: the items validate against
// schemas/sports-calendar.json.
func TestSportsCalendarValidatesAgainstItsSchema(t *testing.T) {
	validateItemsAgainstSchema(t, "sports-calendar", func() ([]json.RawMessage, error) {
		var buf bytes.Buffer
		if err := renderSportsCalendarEnvelope(&buf, sampleSportsCalendar()); err != nil {
			return nil, err
		}
		return envelopeItems(buf.Bytes())
	})
}

// TestSportsCalendarAliasEqualsRow: the Spanish route `deportes calendario`
// runs the same row and prints the same timeline as `sports calendar`.
func TestSportsCalendarAliasEqualsRow(t *testing.T) {
	withCalendarFixtures(t)
	rowOut, rowErr, rowCode := runMain("sports", "calendar")
	aliasOut, aliasErr, aliasCode := runMain("deportes", "calendario")
	if rowCode != 0 || aliasCode != 0 {
		t.Fatalf("codes %d/%d, stderr %q / %q", rowCode, aliasCode, rowErr, aliasErr)
	}
	if rowOut != aliasOut {
		t.Errorf("the alias prints something else:\n%s\n---\n%s", rowOut, aliasOut)
	}
}
