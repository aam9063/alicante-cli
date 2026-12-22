package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// dogvFixtureBytes loads a committed capture of the DOGV SPIKE-05.
func dogvFixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "dogv", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// newDOGVFixtureServer serves the committed captures over 127.0.0.1: the day
// endpoint answers the body the test chooses, whatever day the walk asks —
// the same path-insensitive convention the BOE harness uses — and refuses
// any request whose query misses the documented parameters (ARRANQUE §10:
// no test touches the network beyond 127.0.0.1).
type dogvFixtureServer struct {
	URL string
	day atomic.Int64
}

// newDOGVFixtureServer builds the loopback server for one day body.
func newDOGVFixtureServer(t *testing.T, day []byte) *dogvFixtureServer {
	t.Helper()
	s := &dogvFixtureServer{}
	mux := http.NewServeMux()
	mux.HandleFunc("/dogv-portal/dogv", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("lang") != "es" || r.URL.Query().Get("date") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		s.day.Add(1)
		w.Header().Set("Content-Type", "application/json;charset=UTF-8")
		_, _ = w.Write(day)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// withDOGVEmisor derives, from the committed capture, the same day with one
// disposition carrying the emisor the catalogue serves (api_organismos.json:
// «Ayuntamiento de Alicante», id 8720). The capture of 2026-12-10 carries no
// Ayuntamiento announcement, so the positive case of the criterion exists
// only as this derived fixture: only the organismo field of the Patronato
// Municipal entry changes, every other byte stays the capture's.
func withDOGVEmisor(t *testing.T) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(dogvFixtureBytes(t, "api_dogv_date.json"), &doc); err != nil {
		t.Fatalf("parsing the capture: %v", err)
	}
	disposiciones, ok := doc["disposiciones"].([]any)
	if !ok {
		t.Fatal("the capture carries no disposiciones array")
	}
	found := false
	for _, e := range disposiciones {
		d, ok := e.(map[string]any)
		if !ok {
			continue
		}
		if d["codigoInsercion"] == "2026/36524" {
			d["organismo"] = "Ayuntamiento de Alicante"
			found = true
		}
	}
	if !found {
		t.Fatal("codigoInsercion 2026/36524 not found in the capture")
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("re-marshalling the derived capture: %v", err)
	}
	return out
}

// sampleBulletinDogvResult builds a deterministic BulletinResult with the
// one announcement of the derived fixture (SPIKE-05 day 2026-12-10, nº
// 10511, codigoInsercion 2026/36524), so the goldens never depend on the
// clock or the network.
func sampleBulletinDogvResult() app.BulletinResult {
	retrieved := time.Date(2026, 12, 10, 16, 15, 6, 0, time.FixedZone("CET", 3600))
	number := "10511"
	issuer := "Ayuntamiento de Alicante"
	kind := "A) OFERTAS DE EMPLEO PÚBLICO, OPOSICIONES Y CONCURSOS"
	notice := "Se consultó el DOGV del 2026-12-10. Se sirve la edición en castellano (lang=es): el DOGV publica cada anuncio también en valenciano y aquí no se traduce ni se fusiona. Los anuncios se muestran al vuelo y no se guardan en el equipo."
	entries := []model.BulletinEntry{
		{
			Base: model.Base{
				ID:          "2026/36524",
				Source:      "EXT-DOGV",
				SourceURL:   "https://dogv.gva.es/dogv-portal/dogv?date=2026-12-10&lang=es",
				RetrievedAt: retrieved,
			},
			Bulletin: model.BulletinDOGV,
			Number:   &number,
			Date:     model.NewDate(2026, 12, 10),
			Issuer:   &issuer,
			Title:    "ANUNCIO de la convocatoria del proceso selectivo para la provisión en propiedad de una plaza de cocinero o cocinera, del turno de promoción interna, y sistema concurso-oposición, de la oferta pública de empleo del año 2025.",
			Kind:     &kind,
			URL:      "https://dogv.gva.es/es/resultat-dogv?signatura=2026/36524",
		},
	}
	meta := output.Meta{
		Source:      "EXT-DOGV",
		SourceURL:   "https://dogv.gva.es/dogv-portal/dogv",
		RetrievedAt: retrieved.Format(time.RFC3339),
		Attribution: "Diari Oficial de la Generalitat Valenciana",
		Notice:      &notice,
	}.WithAge(retrieved.Add(time.Minute))
	return app.BulletinResult{Entries: entries, Meta: meta}
}

// TestGoldenBulletinDogvText pins the readable render of the DOGV branch.
func TestGoldenBulletinDogvText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBulletinTextOf(&buf, "DOGV", "API del DOGV (dogv.gva.es)", "los números consultados", sampleBulletinDogvResult()); err != nil {
		t.Fatalf("renderBulletinTextOf: %v", err)
	}
	checkGolden(t, "bulletin-dogv.txt", buf.String())
}

// TestGoldenBulletinDogvJSON pins the §6.1 envelope of the same result.
func TestGoldenBulletinDogvJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBulletinEnvelope(&buf, sampleBulletinDogvResult()); err != nil {
		t.Fatalf("renderBulletinEnvelope: %v", err)
	}
	checkGolden(t, "bulletin-dogv.json", buf.String())
}

// TestBulletinDogvValidatesAgainstItsSchema: the rendered data item validates
// against schemas/bulletin_entry.json, which already carries the DOGV value
// of bulletin (P-09).
func TestBulletinDogvValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "bulletin_entry.json"))
	if err != nil {
		t.Fatalf("reading schemas/bulletin_entry.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/bulletin_entry.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/bulletin_entry.json", doc)
	sch, err := compiler.Compile("schemas/bulletin_entry.json")
	if err != nil {
		t.Fatalf("compiling schemas/bulletin_entry.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderBulletinEnvelope(&buf, sampleBulletinDogvResult()); err != nil {
		t.Fatalf("renderBulletinEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	item, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
	if err != nil {
		t.Fatalf("parsing the data item: %v", err)
	}
	if err := sch.Validate(item); err != nil {
		t.Errorf("the answer does not validate against schemas/bulletin_entry.json: %v", err)
	}
}

// TestBulletinDogvEndToEndJSON: the envelope carries the one announcement of
// the derived fixture, its meta names the DOGV and the served language (S6).
func TestBulletinDogvEndToEndJSON(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, withDOGVEmisor(t)).URL)
	stdout, stderr, code := runMain("bulletin", "dogv", "--json")
	if code != 0 {
		t.Fatalf("bulletin dogv --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID       string `json:"id"`
			Bulletin string `json:"bulletin"`
			Title    string `json:"title"`
		} `json:"data"`
		Meta struct {
			Source      string `json:"source"`
			Attribution string `json:"attribution"`
			Notice      string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].ID != "2026/36524" {
		t.Fatalf("data %+v, want the one announcement of the derived fixture", envelope.Data)
	}
	if envelope.Data[0].Bulletin != "DOGV" {
		t.Errorf("bulletin %q, want DOGV", envelope.Data[0].Bulletin)
	}
	if !strings.Contains(envelope.Data[0].Title, "plaza de cocinero o cocinera") {
		t.Errorf("title %q is not the served title byte for byte (S6)", envelope.Data[0].Title)
	}
	if envelope.Meta.Source != "EXT-DOGV" {
		t.Errorf("meta source %q, want EXT-DOGV", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.Notice, "edición en castellano") {
		t.Errorf("notice %q misses the served language (S6)", envelope.Meta.Notice)
	}
	if !strings.Contains(envelope.Meta.Notice, "no se guardan") {
		t.Errorf("notice %q misses the P-07 rule", envelope.Meta.Notice)
	}
}

// TestBulletinDogvEmisorCriterionPinned (S5): of everything the capture
// carries, only the catalogue's Ayuntamiento de Alicante enters. The other
// municipalities (Catarroja, Xirivella), the municipal organisms with their
// own catalogue entry (Patronato Municipal) and the bodies with «Alicante»
// in the name (Universidad) must not appear: this test fails if the
// criterion loosens.
func TestBulletinDogvEmisorCriterionPinned(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, withDOGVEmisor(t)).URL)
	stdout, stderr, code := runMain("bulletin", "dogv", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID     string `json:"id"`
			Issuer string `json:"issuer"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].ID != "2026/36524" {
		t.Fatalf("data %+v, want only 2026/36524", envelope.Data)
	}
	if envelope.Data[0].Issuer != "Ayuntamiento de Alicante" {
		t.Errorf("issuer %q, want the catalogue name", envelope.Data[0].Issuer)
	}
	for _, absent := range []string{"Catarroja", "Xirivella", "Patronato", "Universidad", "Conselleria"} {
		if strings.Contains(stdout, absent) {
			t.Errorf("an announcement of another organism (%s) entered the answer", absent)
		}
	}
}

// TestBulletinDogvDayWithoutAyuntamiento (S5): the committed capture day
// carries 62 dispositions and none of the Ayuntamiento: an empty list with
// its meta, exit 0, never an error.
func TestBulletinDogvDayWithoutAyuntamiento(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, dogvFixtureBytes(t, "api_dogv_date.json")).URL)
	stdout, stderr, code := runMain("bulletin", "dogv")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "DOGV · 0 anuncios") {
		t.Errorf("the output %q does not announce the empty DOGV result", stdout)
	}
	if strings.Contains(stdout, "2026/36524") {
		t.Error("the empty day announced a non-Ayuntamiento disposition")
	}
}

// TestBulletinDogvGrepFilter: --grep filters by plain text over the title,
// and a grep without hits is an empty answer with exit 0.
func TestBulletinDogvGrepFilter(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, withDOGVEmisor(t)).URL)
	stdout, _, code := runMain("bulletin", "dogv", "--grep", "cocinero")
	if code != 0 {
		t.Fatalf("grep: exit code %d", code)
	}
	if !strings.Contains(stdout, "1 anuncio") {
		t.Errorf("the output %q does not show the one hit", stdout)
	}
	stdout, _, code = runMain("bulletin", "dogv", "--grep", "ESTO-NO-ESTA-EN-EL-DOGV")
	if code != 0 {
		t.Fatalf("grep without hits: exit code %d", code)
	}
	if !strings.Contains(stdout, "0 anuncios") {
		t.Errorf("the output %q does not announce the empty result", stdout)
	}
}

// TestBulletinDogvLimitFilter: --limit caps the entries of the answer.
func TestBulletinDogvLimitFilter(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, withDOGVEmisor(t)).URL)
	stdout, _, code := runMain("bulletin", "dogv", "--limit", "1")
	if code != 0 {
		t.Fatalf("limit: exit code %d", code)
	}
	if !strings.Contains(stdout, "1 anuncio") {
		t.Errorf("the output %q does not respect --limit 1", stdout)
	}
}

// TestBulletinDogvSinceCapsTheWalk (S8): a --since older than a week walks
// the capped range, one request per day, and says the cap in meta.notice.
func TestBulletinDogvSinceCapsTheWalk(t *testing.T) {
	withFixedClock(t)
	srv := newDOGVFixtureServer(t, dogvFixtureBytes(t, "api_dogv_date.json"))
	t.Setenv("ALICANTE_BASE_URL_DOGV", srv.URL)
	stdout, stderr, code := runMain("bulletin", "dogv", "--since", "2026-12-01", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if got := srv.day.Load(); got != 7 {
		t.Errorf("day requests %d, want the capped 7", got)
	}
	var envelope struct {
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if !strings.Contains(envelope.Meta.Notice, "acota") {
		t.Errorf("notice %q does not say the range was capped", envelope.Meta.Notice)
	}
	if !strings.Contains(envelope.Meta.Notice, "2026-12-04 al 2026-12-10") {
		t.Errorf("notice %q does not name the consulted range", envelope.Meta.Notice)
	}
}

// TestBulletinDogvSinceInFutureIsUsage: --since after today walks no day,
// exit 2.
func TestBulletinDogvSinceInFutureIsUsage(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, dogvFixtureBytes(t, "api_dogv_date.json")).URL)
	_, stderr, code := runMain("bulletin", "dogv", "--since", "2026-12-11")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--since") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestBulletinDogvUntilIsAUsageError: the row of §5.1 defines --since and
// --grep; --until does not apply to a daily API.
func TestBulletinDogvUntilIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, dogvFixtureBytes(t, "api_dogv_date.json")).URL)
	_, stderr, code := runMain("bulletin", "dogv", "--until", "2026-12-09")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--until") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestBulletinDogvOfflineIsAUsageError: the source keeps nothing on disk
// (S7), so --offline in a fresh CLI process can never serve anything.
func TestBulletinDogvOfflineIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, dogvFixtureBytes(t, "api_dogv_date.json")).URL)
	_, stderr, code := runMain("bulletin", "dogv", "--offline")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "El DOGV no tiene caché persistente") {
		t.Errorf("stderr %q does not say the DOGV has no persistent cache", stderr)
	}
}

// TestBulletinDogvSourceDownIsUpstreamUnavailable (S11): a 5xx of the API
// exits 5.
func TestBulletinDogvSourceDownIsUpstreamUnavailable(t *testing.T) {
	withFixedClock(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_DOGV", srv.URL)
	_, stderr, code := runMain("bulletin", "dogv")
	if code != 5 {
		t.Fatalf("exit code %d, want 5, stderr %q", code, stderr)
	}
}

// TestBulletinDogvUnknownDayIsSourceChanged (S11): a non-2xx on the
// documented day endpoint exits 7 with the pre-filled issue link.
func TestBulletinDogvUnknownDayIsSourceChanged(t *testing.T) {
	withFixedClock(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_DOGV", srv.URL)
	stdout, _, code := runMain("bulletin", "dogv", "--json")
	if code != 7 {
		t.Fatalf("exit code %d, want 7", code)
	}
	if !strings.Contains(stdout, "issues/new") {
		t.Errorf("the error envelope %q does not carry the pre-filled issue link", stdout)
	}
}

// TestBulletinDogvUnexpectedShapeIsSourceChanged: a body that is not the
// JSON of the day listing stops with source_changed, exit 7, never a guess.
func TestBulletinDogvUnexpectedShapeIsSourceChanged(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_DOGV", newDOGVFixtureServer(t, []byte(`<html>no json</html>`)).URL)
	_, _, code := runMain("bulletin", "dogv", "--json")
	if code != 7 {
		t.Fatalf("exit code %d, want 7", code)
	}
}

// TestBulletinDogvHelpNamesTheBranches: the long help of the row shows the
// DOGV branch as implemented and keeps BOP as the only pending one.
func TestBulletinDogvHelpNamesTheBranches(t *testing.T) {
	stdout, stderr, code := runMain("help", "boletin")
	if code != 0 {
		t.Fatalf("help boletin: exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "bulletin dogv") || strings.Contains(stdout, "bop|dogv") {
		t.Errorf("help %q does not name the DOGV branch as implemented", stdout)
	}
	if !strings.Contains(stdout, "bop") {
		t.Errorf("help %q does not keep the BOP hole visible", stdout)
	}
	if !errors.Is(nil, nil) {
		t.Skip("unreachable")
	}
}
