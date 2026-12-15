package cli

// Tests of the `sports track` row (DEP-09): the five sections, the
// readable render, the JSON contract against its schema, the goldens and
// the typed failures. The captures of testdata/dep-pista are served from a
// local server on 127.0.0.1: no test touches the real network.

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

// trackFixtureServer serves the committed captures of the track the way
// the portal serves them.
func trackFixtureServer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file, contentType string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-pista", file))
			if err != nil {
				t.Fatalf("reading the committed capture %s: %v", file, err)
			}
			w.Header().Set("Content-Type", contentType)
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/equipamientos/estadio-atletismo-joaquin-villar", serve("ficha-estadio.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/es/contenidos/pista-atletismo", serve("pista-contenidos.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf", serve("protocolo-uso.pdf", "application/pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// withTrackFixtures points the source at the captures and fixes the clock
// at the capture day, so the freshness never depends on the wall.
func withTrackFixtures(t *testing.T) {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", trackFixtureServer(t))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := newApp
	fixed := time.Date(2026, 12, 15, 12, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestSportsTrackStatusEndToEndNeverInventsOpenNow: the row answers the
// status section with open_now null, the published schedule and its period,
// the users notice and the empty closures list (S3).
func TestSportsTrackStatusEndToEndNeverInventsOpenNow(t *testing.T) {
	withTrackFixtures(t)
	stdout, stderr, code := runMain("sports", "track", "status", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			View     string   `json:"view"`
			Name     string   `json:"name"`
			OpenNow  *bool    `json:"open_now"`
			Schedule []string `json:"schedule"`
			Closures []string `json:"closures"`
			Period   *struct {
				Kind string `json:"kind"`
				From string `json:"from"`
				To   string `json:"to"`
			} `json:"period"`
		} `json:"data"`
		Meta struct {
			Source      string  `json:"source"`
			SourceURL   string  `json:"source_url"`
			Attribution string  `json:"attribution"`
			Notice      *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("items %d, want 1", len(envelope.Data))
	}
	it := envelope.Data[0]
	if it.OpenNow != nil {
		t.Errorf("open_now = %v, want null (never calculated)", *it.OpenNow)
	}
	if it.View != "status" {
		t.Errorf("view %q, want status", it.View)
	}
	if it.Period == nil || it.Period.Kind != "general" || it.Period.From != "--10-01" || it.Period.To != "--06-15" {
		t.Errorf("period %+v, want the general period of the sheet", it.Period)
	}
	if len(it.Schedule) < 5 {
		t.Errorf("schedule %d lines, want the published schedule", len(it.Schedule))
	}
	if it.Closures == nil || len(it.Closures) != 0 {
		t.Errorf("closures %v, want an empty list", it.Closures)
	}
	if envelope.Meta.Source != "SRC-DEP-WEB" || envelope.Meta.SourceURL != "https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar" {
		t.Errorf("meta %+v, want the source attribution", envelope.Meta)
	}
	if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "open_now es null") {
		t.Errorf("meta.notice %v, want the open-now notice", envelope.Meta.Notice)
	}
}

// TestSportsTrackTicketsEndToEndCitesTheTariff: the tickets section cites
// the protocol prices and bonifications with its date, and never concludes
// eligibility (S4).
func TestSportsTrackTicketsEndToEndCitesTheTariff(t *testing.T) {
	withTrackFixtures(t)
	stdout, stderr, code := runMain("sports", "track", "tickets", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if strings.Contains(stdout, "elegib") && !strings.Contains(stdout, "no concluye elegibilidad") {
		t.Error("the tickets answer concludes eligibility")
	}
	var envelope struct {
		Data []struct {
			ProtocolDate *string `json:"protocol_date"`
			Tickets      *struct {
				Entry  *float64 `json:"entry_eur"`
				Abonos []struct {
					Uses  int     `json:"uses"`
					Price float64 `json:"price_eur"`
				} `json:"abonos"`
			} `json:"tickets"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	it := envelope.Data[0]
	if it.ProtocolDate == nil || *it.ProtocolDate != "2026-04-01" {
		t.Errorf("protocol_date %v, want 2026-04-01", it.ProtocolDate)
	}
	if it.Tickets == nil || it.Tickets.Entry == nil || *it.Tickets.Entry != 2.35 {
		t.Fatalf("tickets %+v, want the 2.35 entry of the protocol", it.Tickets)
	}
	if len(it.Tickets.Abonos) != 4 {
		t.Errorf("abonos %d, want the four of the tariff", len(it.Tickets.Abonos))
	}
}

// TestSportsTrackTextIsReadable: the text render of the status section
// names the facility, its address and the published schedule.
func TestSportsTrackTextIsReadable(t *testing.T) {
	withTrackFixtures(t)
	stdout, stderr, code := runMain("sports", "track")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	for _, want := range []string{`Estadio de Atletismo "Joaquín Villar"`, "Dirección: Calle Hondón de las Nieves", "Horario publicado:", "Periodo del horario: general"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("text output misses %q:\n%s", want, stdout)
		}
	}
}

// TestSportsTrackRejectsAnUnknownSection: an unknown section is a usage
// error that names the five.
func TestSportsTrackRejectsAnUnknownSection(t *testing.T) {
	withTrackFixtures(t)
	stdout, stderr, code := runMain("sports", "track", "abierta")
	if code != 2 {
		t.Fatalf("exit code %d, want 2 (usage), stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("a usage error left %q on stdout", stdout)
	}
	for _, want := range []string{"status", "hours", "rules", "tickets", "closures"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not name %q", stderr, want)
		}
	}
}

// TestSportsTrackOfflineFailsWithExit6: --offline without cache is the
// typed source_unavailable answer.
func TestSportsTrackOfflineFailsWithExit6(t *testing.T) {
	withTrackFixtures(t)
	stdout, stderr, code := runMain("sports", "track", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}
}

// sampleSportsTrack builds a deterministic result of the status section,
// with the facts the capture publishes, for the goldens and the schema.
func sampleSportsTrack() app.SportsTrackResult {
	period := &app.SportsTrackPeriod{Kind: "general", From: "--10-01", To: "--06-15"}
	date := "2026-07-13"
	address := "Calle Hondón de las Nieves"
	protocolURL := "https://www.alicante.es/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf"
	notice := "La fuente no publica el estado de apertura en vivo de la pista: open_now es null y no se calcula. Lo que publica es el horario de la ficha con su periodo y el protocolo de uso: https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar"
	item := app.SportsTrackItem{
		ID:          "estadio-atletismo-joaquin-villar",
		Source:      "SRC-DEP-WEB",
		SourceURL:   "https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar",
		RetrievedAt: sportsGoldenTime.Format(time.RFC3339),
		View:        "status",
		Name:        `Estadio de Atletismo "Joaquín Villar"`,
		Address:     &address,
		OpenNow:     nil,
		Period:      period,
		Schedule: []string{
			"De lunes a domingo de 8:15h a 14:15h.",
			"De lunes a jueves de 15:30h a 17:15h y de 18:45h a 21:45h.",
			"Viernes de 15:30h a 21:45h.",
		},
		Notice:       &app.SportsTrackNotice{Date: &date, Lines: []string{"El aforo máximo del gimnasio será de 24 personas."}},
		Closures:     []string{},
		ProtocolURL:  &protocolURL,
		Uses:         []string{},
		Users:        []string{},
		Access:       []string{},
		SignupPoints: []string{},
		TrackRules:   []string{},
		GymUsers:     []string{},
		GymRules:     []string{},
		GymNotes:     []string{},
	}
	meta := outputMeta("SRC-DEP-WEB", "https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar", sportsGoldenTime, notice)
	return app.SportsTrackResult{Track: item, Meta: meta}
}

// TestGoldenSportsTrackText pins the readable render of the track row.
func TestGoldenSportsTrackText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsTrackText(&buf, sampleSportsTrack()); err != nil {
		t.Fatalf("renderSportsTrackText: %v", err)
	}
	checkGolden(t, "sports-track.txt", buf.String())
}

// TestGoldenSportsTrackJSON pins the JSON envelope of the track row.
func TestGoldenSportsTrackJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsTrackEnvelope(&buf, sampleSportsTrack()); err != nil {
		t.Fatalf("renderSportsTrackEnvelope: %v", err)
	}
	checkGolden(t, "sports-track.json", buf.String())
}

// TestGoldenSportsTrackJSONL pins the one-envelope-per-line contract.
func TestGoldenSportsTrackJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsTrackJSONL(&buf, sampleSportsTrack()); err != nil {
		t.Fatalf("renderSportsTrackJSONL: %v", err)
	}
	checkGolden(t, "sports-track.jsonl", buf.String())
}

// TestSportsTrackValidatesAgainstItsSchema: the item validates against
// schemas/sports-track.json.
func TestSportsTrackValidatesAgainstItsSchema(t *testing.T) {
	validateItemsAgainstSchema(t, "sports-track", func() ([]json.RawMessage, error) {
		var buf bytes.Buffer
		if err := renderSportsTrackEnvelope(&buf, sampleSportsTrack()); err != nil {
			return nil, err
		}
		return envelopeItems(buf.Bytes())
	})
}

// TestSportsTrackAliasEqualsRow: the Spanish route "deportes pista" runs
// the same row and prints the same readable answer as "sports track".
func TestSportsTrackAliasEqualsRow(t *testing.T) {
	withTrackFixtures(t)
	rowOut, rowErr, rowCode := runMain("sports", "track")
	aliasOut, aliasErr, aliasCode := runMain("deportes", "pista")
	if rowCode != 0 || aliasCode != 0 {
		t.Fatalf("codes %d/%d, stderr %q / %q", rowCode, aliasCode, rowErr, aliasErr)
	}
	if rowOut != aliasOut {
		t.Errorf("the alias prints something else:\n%s\n---\n%s", rowOut, aliasOut)
	}
}
