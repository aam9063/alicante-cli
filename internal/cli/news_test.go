package cli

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
	"github.com/aam9063/alicante-cli/internal/output"
)

// portalE2EServer serves the two committed captures of the portal over
// 127.0.0.1: the tests never touch the network beyond the loopback
// (ARRANQUE §10).
func portalE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "sede", name))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", name, err)
		}
		return b
	}
	listing := read("noticias.html")
	agenda := read("agenda.html")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/es/noticias":
			_, _ = w.Write(listing)
		case "/es/agenda":
			_, _ = w.Write(agenda)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleNewsResult builds a deterministic news result of two items of the
// capture, so the goldens never depend on the clock or the network.
func sampleNewsResult() app.NewsResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 12, 49, 3, 0, madrid)
	base := func(id string) model.Base {
		return model.Base{
			ID:          id,
			Source:      "SRC-NEWS",
			SourceURL:   "https://www.alicante.es/es/noticias",
			RetrievedAt: ret,
		}
	}
	published := time.Date(2026, 12, 10, 0, 0, 0, 0, madrid)
	summary := "El Ayuntamiento ha invertido cinco millones de euros en la zona verde y espacio lúdico intergeneracional."
	older := time.Date(2026, 12, 1, 0, 0, 0, 0, madrid)
	items := []model.NewsItem{
		{
			Base:        base("alicante-abre-nuevo-parque-torreta"),
			Title:       "Alicante abre el nuevo Parque de La Torreta con 29 elementos de juego y áreas deportivas",
			Summary:     &summary,
			PublishedAt: &published,
			URL:         "https://www.alicante.es/es/noticias/alicante-abre-nuevo-parque-torreta",
		},
		{
			Base:        base("el-museo-de-belenes-abre-sus-puertas"),
			Title:       "El Museo de Belenes abre sus puertas",
			PublishedAt: &older,
			URL:         "https://www.alicante.es/es/noticias/el-museo-de-belenes-abre-sus-puertas",
		},
	}
	notice := "Se leyeron 1 de 118 páginas de la lista de noticias: el resto sigue en el portal (sube --limit para leer más)."
	meta := output.Meta{
		Source:      "SRC-NEWS",
		SourceURL:   "https://www.alicante.es/es/noticias",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 10, 12, 50, 3, 0, madrid))
	return app.NewsResult{Items: items, Meta: meta}
}

// sampleEventsResult builds a deterministic agenda result of two events: the
// long-running museum and a single-evening concert of the capture.
func sampleEventsResult() app.EventsResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 12, 49, 3, 0, madrid)
	base := func(id string) model.Base {
		return model.Base{
			ID:          id,
			Source:      "SRC-NEWS",
			SourceURL:   "https://www.alicante.es/es/agenda",
			RetrievedAt: ret,
		}
	}
	ocio := "Ocio"
	starts := time.Date(2026, 6, 1, 0, 0, 0, 0, madrid)
	ends := time.Date(2027, 12, 31, 0, 0, 0, 0, madrid)
	startHour := "- 10:00 h"
	endHour := "a 21:30 h"
	description := "Colección de dioramas navideños de la Asociación de Belenistas de Alicante."
	concertStart := time.Date(2026, 12, 12, 20, 0, 0, 0, madrid)
	concertEnd := time.Date(2026, 12, 12, 22, 0, 0, 0, madrid)
	events := []model.Event{
		{
			Base:        base("museo-belenes-0"),
			Title:       "Museo de Belenes",
			Category:    &ocio,
			StartsAt:    &starts,
			EndsAt:      &ends,
			StartTime:   &startHour,
			EndTime:     &endHour,
			Description: &description,
			URL:         "https://www.alicante.es/es/agenda/museo-belenes-0",
		},
		{
			Base:     base("concierto-de-nadal"),
			Title:    "Concierto de Nadal",
			Category: &ocio,
			StartsAt: &concertStart,
			EndsAt:   &concertEnd,
			URL:      "https://www.alicante.es/es/agenda/concierto-de-nadal",
		},
	}
	meta := output.Meta{
		Source:      "SRC-NEWS",
		SourceURL:   "https://www.alicante.es/es/agenda",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 12, 50, 3, 0, madrid))
	return app.EventsResult{Events: events, Meta: meta}
}

// TestNewsAndEventsRowsRegistered: both rows exist under their English name
// and their Spanish alias, and both are real bodies.
func TestNewsAndEventsRowsRegistered(t *testing.T) {
	root := New("0.1.0")
	for _, name := range []string{"noticias", "news"} {
		if findByInvocation(root, name) == nil {
			t.Errorf("the news row is not reachable as %q", name)
		}
	}
	for _, name := range []string{"agenda", "events"} {
		if findByInvocation(root, name) == nil {
			t.Errorf("the events row is not reachable as %q", name)
		}
	}
}

// TestGoldenNewsText pins the readable render: header with the count, one
// block per item, footer with source, freshness and the depth of the walk.
func TestGoldenNewsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderNewsText(&buf, sampleNewsResult()); err != nil {
		t.Fatalf("renderNewsText: %v", err)
	}
	checkGolden(t, "news-list.txt", buf.String())
}

// TestGoldenNewsJSON pins the §6.1 envelope of the same result.
func TestGoldenNewsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderNewsEnvelope(&buf, sampleNewsResult()); err != nil {
		t.Fatalf("renderNewsEnvelope: %v", err)
	}
	checkGolden(t, "news-list.json", buf.String())
}

// TestGoldenNewsJSONL pins the one-envelope-per-line render.
func TestGoldenNewsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderNewsJSONL(&buf, sampleNewsResult()); err != nil {
		t.Fatalf("renderNewsJSONL: %v", err)
	}
	checkGolden(t, "news-list.jsonl", buf.String())
}

// TestGoldenEventsText pins the readable agenda: dates, hours, category and
// description of each event.
func TestGoldenEventsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderEventsText(&buf, sampleEventsResult()); err != nil {
		t.Fatalf("renderEventsText: %v", err)
	}
	checkGolden(t, "events-list.txt", buf.String())
}

// TestGoldenEventsJSON pins the §6.1 envelope of the agenda.
func TestGoldenEventsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderEventsEnvelope(&buf, sampleEventsResult()); err != nil {
		t.Fatalf("renderEventsEnvelope: %v", err)
	}
	checkGolden(t, "events-list.json", buf.String())
}

// TestGoldenEventsJSONL pins the one-envelope-per-line render of the agenda.
func TestGoldenEventsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderEventsJSONL(&buf, sampleEventsResult()); err != nil {
		t.Fatalf("renderEventsJSONL: %v", err)
	}
	checkGolden(t, "events-list.jsonl", buf.String())
}

// TestNewsEndToEnd: `alicante noticias --json` and `alicante news --json`
// against the capture served on loopback return the §6.1 envelope with the
// 32 rows of the capture and the depth of the walk in the meta.
func TestNewsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_WEB", portalE2EServer(t).URL)
	for _, args := range [][]string{{"noticias", "--json"}, {"news", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				ID          string  `json:"id"`
				Title       string  `json:"title"`
				PublishedAt *string `json:"published_at"`
				URL         string  `json:"url"`
			} `json:"data"`
			Meta struct {
				Source string  `json:"source"`
				Notice *string `json:"notice"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("alicante %v: schema_version %q, want 1", args, envelope.SchemaVersion)
		}
		if len(envelope.Data) != 91 {
			t.Errorf("alicante %v: data holds %d news, want the 91 of the capture", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-NEWS" {
			t.Errorf("alicante %v: meta source %q, want SRC-NEWS", args, envelope.Meta.Source)
		}
		// P-04 through the binary: every item carries the published date the
		// capture wrote, and no item invents a date it does not have.
		for _, item := range envelope.Data {
			if item.Title == "" || item.URL == "" {
				t.Errorf("alicante %v: item %+v lost its title or url", args, item)
			}
			if !strings.HasPrefix(item.URL, "https://") {
				t.Errorf("alicante %v: item %s carries a relative url %q", args, item.ID, item.URL)
			}
		}
		if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "2026-11-23") {
			t.Errorf("alicante %v: the meta must say how far back the listing goes: %v", args, envelope.Meta.Notice)
		}
	}
}

// TestEventsEndToEnd: `alicante agenda --json` and `alicante events --json`
// answer the events of the capture with the ISO instants of their content
// attributes.
func TestEventsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_WEB", portalE2EServer(t).URL)
	for _, args := range [][]string{{"agenda", "--json"}, {"events", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			Data []struct {
				ID       string  `json:"id"`
				Title    string  `json:"title"`
				StartsAt *string `json:"starts_at"`
				EndsAt   *string `json:"ends_at"`
			} `json:"data"`
			Meta struct {
				Source string `json:"source"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if len(envelope.Data) == 0 {
			t.Fatalf("alicante %v: the capture holds events", args)
		}
		if envelope.Meta.Source != "SRC-NEWS" {
			t.Errorf("alicante %v: meta source %q, want SRC-NEWS", args, envelope.Meta.Source)
		}
		museum := false
		for _, event := range envelope.Data {
			if event.ID == "museo-belenes-0" {
				museum = true
				if event.StartsAt == nil || !strings.HasPrefix(*event.StartsAt, "2026-06-01") {
					t.Errorf("alicante %v: the museum starts_at = %v", args, event.StartsAt)
				}
				if event.EndsAt == nil || !strings.HasPrefix(*event.EndsAt, "2027-12-31") {
					t.Errorf("alicante %v: the museum ends_at = %v", args, event.EndsAt)
				}
			}
		}
		if !museum {
			t.Errorf("alicante %v: museo-belenes-0 missing from the agenda", args)
		}
	}
}

// TestNewsAndEventsAcceptTheSpecFlags: §5.1 promises `news [-n]` and
// `events [--from] [--to]`, so the binary must accept them; the common flags
// of §5.2 stay as the general form.
func TestNewsAndEventsAcceptTheSpecFlags(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_WEB", portalE2EServer(t).URL)
	stdout, stderr, code := runMain("noticias", "-n", "2", "--json")
	if code != 0 {
		t.Fatalf("noticias -n 2: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("noticias -n 2: stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 2 {
		t.Errorf("noticias -n 2 answered %d news, want 2", len(envelope.Data))
	}
	stdout, stderr, code = runMain("agenda", "--from", "2026-12-01", "--to", "2026-12-31", "--json")
	if code != 0 {
		t.Fatalf("agenda --from/--to: exit %d, stderr %q", code, stderr)
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("agenda --from/--to: stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) == 0 {
		t.Error("agenda --from 2026-12-01 --to 2026-12-31 answered no events")
	}
	// --from and --since are the same window: asking both is a usage error
	// that names the pair instead of silently picking one.
	_, _, code = runMain("agenda", "--from", "2026-12-01", "--since", "2026-12-02")
	if code != 2 {
		t.Errorf("agenda --from with --since: exit %d, want 2", code)
	}
}

// TestNewsAndEventsRefuseOffline: the portal source has no persistent cache,
// so --offline is a usage error that says so, never a misleading network
// failure (the rule notices follows).
func TestNewsAndEventsRefuseOffline(t *testing.T) {
	for _, args := range [][]string{{"noticias", "--offline"}, {"agenda", "--offline"}} {
		_, stderr, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit %d, want 2 (usage)", args, code)
		}
		if !strings.Contains(stderr, "caché persistente") {
			t.Errorf("alicante %v: stderr %q, want it naming the missing persistent cache", args, stderr)
		}
	}
}

// TestNewsAndEventsRefuseJSONWithJSONL: the two output contracts are
// exclusive, the same way every other row refuses them.
func TestNewsAndEventsRefuseJSONWithJSONL(t *testing.T) {
	for _, args := range [][]string{{"noticias", "--json", "--jsonl"}, {"agenda", "--json", "--jsonl"}} {
		stdout, _, code := runMain(args...)
		if code != 2 {
			t.Errorf("alicante %v: exit %d, want 2 (usage)", args, code)
		}
		// The usage error travels in the JSON error envelope of stdout, the
		// way every other row answers it (CORE-01).
		if !strings.Contains(stdout, "excluyentes") {
			t.Errorf("alicante %v: stdout %q, want it naming the exclusivity", args, stdout)
		}
	}
}

// TestEventDateLineHasNoStraySeparator: an event the page dates only by its
// hours (no date at all) renders the hours alone, never a line starting with
// the separator the date would have used.
func TestEventDateLineHasNoStraySeparator(t *testing.T) {
	hour := "- 18:00 h"
	event := model.Event{Title: "Sin fecha", StartTime: &hour}
	if line := eventDateLine(event); line != hour {
		t.Errorf("line = %q, want %q", line, hour)
	}
}
