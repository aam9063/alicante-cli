package cli

// Tests of the `sports entities` row (DEP-06): the trámite rows of the
// listing classified by section, the cover of the bases of the season
// reservations and the hub of subsidies, served from the committed captures
// on loopback, with the goldens, the JSON contract against its schema and
// the typed failures.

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

// entitiesFixtureServer serves the listing, the bases PDF and the hub.
func entitiesFixtureServer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	html := func(dir, file string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", dir, file))
			if err != nil {
				t.Fatalf("reading the committed capture %s/%s: %v", dir, file, err)
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		}
	}
	pdf := func(w http.ResponseWriter, _ *http.Request) {
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-ent", "bases-reservas-2026-2027.pdf"))
		if err != nil {
			t.Fatalf("reading the bases capture: %v", err)
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(body)
	}
	mux.HandleFunc("/es/tramites/deportes", html("dep-web", "tramites-deportes.html"))
	mux.HandleFunc("/es/contenidos/subvenciones-ambito-del-deporte", html("dep-ent", "subvenciones-hub.html"))
	mux.HandleFunc("/sites/default/files/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf", pdf)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// withEntitiesFixtures points the source at the captures and fixes the clock.
func withEntitiesFixtures(t *testing.T) {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", entitiesFixtureServer(t))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := newApp
	fixed := time.Date(2026, 12, 16, 12, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestSportsEntitiesEndToEndServesTheSections: the four sections, the bases
// of the reservations and the hub of subsidies.
func TestSportsEntitiesEndToEndServesTheSections(t *testing.T) {
	withEntitiesFixtures(t)
	stdout, stderr, code := runMain("sports", "entities", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var env struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Entries []struct {
				Section string `json:"section"`
				Title   string `json:"title"`
				URL     string `json:"url"`
			} `json:"entries"`
			Bases *struct {
				Season   *string  `json:"season"`
				Sections []string `json:"sections"`
			} `json:"bases"`
			Hub *struct {
				Grants []struct {
					Label string `json:"label"`
				} `json:"grants"`
			} `json:"hub"`
		} `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if env.SchemaVersion != "1" || len(env.Data) != 1 {
		t.Fatalf("envelope shape: version %q, items %d", env.SchemaVersion, len(env.Data))
	}
	it := env.Data[0]
	bySection := map[string]int{}
	for _, e := range it.Entries {
		bySection[e.Section]++
		if e.URL == "" {
			t.Errorf("entry %q carries no link", e.Title)
		}
	}
	for _, sec := range []string{"reservations", "events", "campus", "grants"} {
		if bySection[sec] == 0 {
			t.Errorf("section %q has no entries: %v", sec, bySection)
		}
	}
	if it.Bases == nil || it.Bases.Season == nil || *it.Bases.Season != "2026/2027" || len(it.Bases.Sections) < 8 {
		t.Errorf("bases = %+v, want the cover of the 2026/2027 bases", it.Bases)
	}
	if it.Hub == nil || len(it.Hub.Grants) != 9 {
		t.Errorf("hub = %+v, want the nine lines of the hub", it.Hub)
	}
	if env.Meta.Notice == nil || !strings.Contains(*env.Meta.Notice, "no publica el estado") {
		t.Errorf("meta.notice = %v, want the what-is-not-published note", env.Meta.Notice)
	}
}

// TestSportsEntitiesSectionFilter: a section keeps its entries and its own
// document.
func TestSportsEntitiesSectionFilter(t *testing.T) {
	withEntitiesFixtures(t)
	stdout, stderr, code := runMain("sports", "entities", "grants", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var env struct {
		Data []struct {
			Entries []struct {
				Section string `json:"section"`
			} `json:"entries"`
			Bases *json.RawMessage `json:"bases"`
			Hub   *json.RawMessage `json:"hub"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	it := env.Data[0]
	if len(it.Entries) == 0 {
		t.Fatal("grants answered no entries")
	}
	for _, e := range it.Entries {
		if e.Section != "grants" {
			t.Errorf("a %q entry answered the grants section", e.Section)
		}
	}
	if it.Bases != nil {
		t.Error("grants served the bases of the reservations")
	}
	if it.Hub == nil {
		t.Error("grants served no hub")
	}
}

// TestSportsEntitiesRejectsAnUnknownSection: usage error naming the four.
func TestSportsEntitiesRejectsAnUnknownSection(t *testing.T) {
	withEntitiesFixtures(t)
	stdout, stderr, code := runMain("sports", "entities", "otra")
	if code != 2 {
		t.Fatalf("exit code %d, want 2 (usage), stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("a usage error left %q on stdout", stdout)
	}
	for _, want := range []string{"reservations", "events", "campus", "grants"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not name %q", stderr, want)
		}
	}
}

// TestSportsEntitiesOfflineFailsWithExit6: --offline without cache is the
// typed source_unavailable answer.
func TestSportsEntitiesOfflineFailsWithExit6(t *testing.T) {
	withEntitiesFixtures(t)
	stdout, stderr, code := runMain("sports", "entities", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}
}

// TestSportsEntitiesAliasEqualsRow: the Spanish route prints the same.
func TestSportsEntitiesAliasEqualsRow(t *testing.T) {
	withEntitiesFixtures(t)
	rowOut, rowErr, rowCode := runMain("sports", "entities")
	aliasOut, aliasErr, aliasCode := runMain("deportes", "entidades")
	if rowCode != 0 || aliasCode != 0 {
		t.Fatalf("codes %d/%d, stderr %q / %q", rowCode, aliasCode, rowErr, aliasErr)
	}
	if rowOut != aliasOut {
		t.Errorf("the alias prints something else")
	}
}

// sampleSportsEntities builds a deterministic item for the goldens.
func sampleSportsEntities() app.SportsEntitiesResult {
	season := "2026/2027"
	plazo := "De 1 Abr 2026 hasta 20 Abr 2026"
	from, to := "2026-04-01", "2026-04-20"
	it := app.SportsEntitiesItem{
		ID:     "entidades-deportes",
		Source: "SRC-DEP-WEB",
		Entries: []app.SportsEntityEntry{
			{
				ID: "tramite-solicitud-de-reservas-de-temporada-2026-2027", Section: "reservations",
				Kind: "tramite", Title: "Solicitud de reservas de temporada 2026-2027 en Instalaciones Deportivas Municipales",
				URL:   "https://www.alicante.es/es/tramites/solicitud-reservas-temporada-2026-2027-instalaciones-deportivas-municipales-pabellones",
				Plazo: &plazo, From: &from, To: &to, For: []string{"entidades"},
			},
			{
				ID: "tramite-subvenciones-alto-nivel-2026-resolucion", Section: "grants",
				Kind: "tramite", Title: "Subvenciones Alto Nivel 2026 - Resolución",
				URL:   "https://www.alicante.es/es/tramites/subvenciones-alto-nivel-2026-resolucion",
				Plazo: nil, From: nil, To: nil, For: []string{},
			},
		},
		Bases: &app.SportsEntityBases{
			Title:    "BASES PARA EL REGISTRO DEL TRÁMITE DE SOLICITUD DE RESERVAS DE TEMPORADA, PARA DE ENTIDADES EN INSTALACIONES DEPORTIVAS MUNICIPALES DE ALICANTE TEMPORADA 2026/2027",
			Season:   &season,
			Sections: []string{"1. OBJETIVO DEL TRÁMITE", "5. PLAZO DE SOLICITUD", "7. REQUISITOS"},
			PDFURL:   "https://www.alicante.es/sites/default/files/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf",
		},
		Hub: &app.SportsEntityHub{
			Title:  "Ayudas y subvenciones en el ámbito del deporte.",
			URL:    "https://www.alicante.es/es/contenidos/subvenciones-ambito-del-deporte",
			Grants: []app.SportsEntityGrant{{Label: "Subvenciones Alto Nivel 2026", URL: "https://www.alicante.es/es/tramites/subvenciones-alto-nivel-2026-resolucion"}},
		},
	}
	notice := "Los plazos y los enlaces salen del listado de trámites de la Concejalía de Deportes, del hub de subvenciones y de las bases de reservas de la temporada (2026/2027). La fuente no publica el estado de una solicitud, las adjudicaciones ni un listado de resoluciones. La presentación de cada trámite es un handoff: la hace la entidad en la sede, este programa no presenta nada."
	meta := outputMeta("SRC-DEP-WEB", "https://www.alicante.es/es/tramites/deportes", sportsGoldenTime, notice)
	return app.SportsEntitiesResult{Item: it, Meta: meta}
}

func TestGoldenSportsEntitiesText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsEntitiesText(&buf, sampleSportsEntities()); err != nil {
		t.Fatalf("renderSportsEntitiesText: %v", err)
	}
	checkGolden(t, "sports-entities.txt", buf.String())
}

func TestGoldenSportsEntitiesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsEntitiesEnvelope(&buf, sampleSportsEntities()); err != nil {
		t.Fatalf("renderSportsEntitiesEnvelope: %v", err)
	}
	checkGolden(t, "sports-entities.json", buf.String())
}

func TestGoldenSportsEntitiesJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsEntitiesJSONL(&buf, sampleSportsEntities()); err != nil {
		t.Fatalf("renderSportsEntitiesJSONL: %v", err)
	}
	checkGolden(t, "sports-entities.jsonl", buf.String())
}

func TestSportsEntitiesValidatesAgainstItsSchema(t *testing.T) {
	validateItemsAgainstSchema(t, "sports-entities", func() ([]json.RawMessage, error) {
		var buf bytes.Buffer
		if err := renderSportsEntitiesEnvelope(&buf, sampleSportsEntities()); err != nil {
			return nil, err
		}
		return envelopeItems(buf.Bytes())
	})
}
