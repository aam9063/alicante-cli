package cli

import (
	"bytes"
	"encoding/json"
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

// boeFixtureBytes loads a committed capture of the BOE SPIKE-05.
func boeFixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "boe", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// boeFixtureServer serves the committed captures over 127.0.0.1: the
// sumario endpoint answers the body the test chooses (the committed capture
// of 2026-10-14, or its derived form without the Ayuntamiento's department),
// whatever day the walk asks — the same path-insensitive convention the e2e
// harness of the other rows uses — and the departamentos endpoint answers
// its capture (ARRANQUE §10: no test touches the network beyond 127.0.0.1).
type boeFixtureServer struct {
	URL     string
	sumario atomic.Int64
	catalog atomic.Int64
}

// newBOEFixtureServer builds the loopback server for one sumario body.
func newBOEFixtureServer(t *testing.T, sumario []byte) *boeFixtureServer {
	t.Helper()
	s := &boeFixtureServer{}
	mux := http.NewServeMux()
	mux.HandleFunc("/datosabiertos/api/datos-auxiliares/departamentos", func(w http.ResponseWriter, _ *http.Request) {
		s.catalog.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(boeFixtureBytes(t, "departamentos.json"))
	})
	mux.HandleFunc("/datosabiertos/api/boe/sumario/", func(w http.ResponseWriter, _ *http.Request) {
		s.sumario.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(sumario)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// withoutBOEAyuntamiento derives, from the committed capture, the same day
// without the ADMINISTRACIÓN LOCAL department: the day the source serves
// when the Ayuntamiento publishes nothing (S5). The rest of the bytes stay
// the capture's.
func withoutBOEAyuntamiento(t *testing.T, body []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parsing the capture: %v", err)
	}
	data := doc["data"].(map[string]any)
	sumario := data["sumario"].(map[string]any)
	diario := sumario["diario"].([]any)
	day := diario[0].(map[string]any)
	for _, s := range day["seccion"].([]any) {
		section := s.(map[string]any)
		dep, ok := section["departamento"]
		if !ok {
			continue
		}
		switch d := dep.(type) {
		case []any:
			kept := make([]any, 0, len(d))
			for _, entry := range d {
				if entry.(map[string]any)["codigo"] != "9525" {
					kept = append(kept, entry)
				}
			}
			section["departamento"] = kept
		case map[string]any:
			if d["codigo"] == "9525" {
				section["departamento"] = []any{}
			}
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("re-marshalling the derived capture: %v", err)
	}
	return out
}

// sampleBulletinResult builds a deterministic BulletinResult with the one
// announcement of the capture (SPIKE-05: BOE-A-2026-21368), so the goldens
// never depend on the clock or the network.
func sampleBulletinResult() app.BulletinResult {
	retrieved := time.Date(2026, 12, 10, 9, 12, 3, 0, time.FixedZone("CET", 3600))
	number := "255"
	issuer := "Ayuntamiento de Alicante/Alacant"
	kind := "II. Autoridades y personal. - B. Oposiciones y concursos · Personal funcionario y laboral"
	pdf := "https://www.boe.es/boe/dias/2026/10/14/pdfs/BOE-A-2026-21368.pdf"
	notice := "Se consultó el sumario del BOE del 2026-10-14. Fuente de los datos: Agencia Estatal Boletín Oficial del Estado. Los anuncios se muestran al vuelo y no se guardan en el equipo."
	entries := []model.BulletinEntry{
		{
			Base: model.Base{
				ID:          "BOE-A-2026-21368",
				Source:      "EXT-BOE",
				SourceURL:   "https://www.boe.es/datosabiertos/api/boe/sumario/20261014",
				RetrievedAt: retrieved,
			},
			Bulletin: model.BulletinBOE,
			Number:   &number,
			Date:     model.NewDate(2026, 10, 14),
			Issuer:   &issuer,
			Title:    "Resolución de 8 de octubre de 2026, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria para proveer varias plazas.",
			Kind:     &kind,
			URL:      "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368",
			PDFURL:   &pdf,
		},
	}
	meta := output.Meta{
		Source:      "EXT-BOE",
		SourceURL:   "https://www.boe.es/datosabiertos/api/boe/sumario",
		RetrievedAt: retrieved.Format(time.RFC3339),
		Attribution: "Agencia Estatal Boletín Oficial del Estado",
		Notice:      &notice,
	}.WithAge(retrieved.Add(time.Minute))
	return app.BulletinResult{Entries: entries, Meta: meta}
}

// TestGoldenBulletinText pins the readable render of the row: header with
// the count, one block per announcement, footer with the source and the
// freshness.
func TestGoldenBulletinText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBulletinText(&buf, sampleBulletinResult()); err != nil {
		t.Fatalf("renderBulletinText: %v", err)
	}
	checkGolden(t, "bulletin.txt", buf.String())
}

// TestGoldenBulletinJSON pins the §6.1 envelope of the same result.
func TestGoldenBulletinJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBulletinEnvelope(&buf, sampleBulletinResult()); err != nil {
		t.Fatalf("renderBulletinEnvelope: %v", err)
	}
	checkGolden(t, "bulletin.json", buf.String())
}

// TestBulletinValidatesAgainstItsSchema: the rendered data item validates
// against schemas/bulletin_entry.json (P-09).
func TestBulletinValidatesAgainstItsSchema(t *testing.T) {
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
	if err := renderBulletinEnvelope(&buf, sampleBulletinResult()); err != nil {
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

// TestBulletinFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table.
func TestBulletinFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "bulletin")
	if cmd == nil {
		t.Fatal("the bulletin command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the bulletin row is still marked not-implemented")
	}
	if findByInvocation(New("0.1.0"), "boletin") == nil {
		t.Error("the boletin alias does not resolve")
	}
}

// TestBulletinPendingSubcommands: `bulletin bop` stays a visible hole until
// its task (PUB-02): usage error, exit 2. The DOGV branch stopped being
// pending when PUB-04 implemented it; its tests live in
// bulletin_dogv_test.go.
func TestBulletinPendingSubcommands(t *testing.T) {
	for _, arg := range []string{"bop"} {
		_, stderr, code := runMain("bulletin", arg)
		if code != 2 {
			t.Errorf("bulletin %s: exit code %d, want 2", arg, code)
		}
		if !strings.Contains(stderr, arg) {
			t.Errorf("bulletin %s: stderr %q does not name the pending boletín", arg, stderr)
		}
	}
	_, stderr, code := runMain("bulletin", "anuncio-raro")
	if code != 2 {
		t.Errorf("bulletin anuncio-raro: exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "boletín") {
		t.Errorf("stderr %q does not name the accepted boletines", stderr)
	}
}

// TestBulletinAliasEqualsRow: `alicante boletin` and `alicante bulletin boe`
// print the same thing, byte for byte (S1: boletin is the top-level alias).
func TestBulletinAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	aliasOut, aliasErr, aliasCode := runMain("boletin")
	rowOut, rowErr, rowCode := runMain("bulletin", "boe")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestBulletinEndToEndJSON: the envelope carries the one announcement of the
// capture, its meta names the AEBOE and the P-07 rule.
func TestBulletinEndToEndJSON(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	stdout, stderr, code := runMain("bulletin", "boe", "--json")
	if code != 0 {
		t.Fatalf("bulletin boe --json: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID       string `json:"id"`
			Bulletin string `json:"bulletin"`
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
	if len(envelope.Data) != 1 || envelope.Data[0].ID != "BOE-A-2026-21368" {
		t.Fatalf("data %+v, want the one announcement of the capture", envelope.Data)
	}
	if envelope.Data[0].Bulletin != "BOE" {
		t.Errorf("bulletin %q, want BOE", envelope.Data[0].Bulletin)
	}
	if envelope.Meta.Source != "EXT-BOE" {
		t.Errorf("meta source %q, want EXT-BOE", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.Notice, "no se guardan") {
		t.Errorf("notice %q misses the P-07 rule", envelope.Meta.Notice)
	}
}

// TestBulletinEmisorCriterionPinned: of everything the capture carries, only
// the Ayuntamiento de Alicante enters. The other municipalities of the
// province (Rafal) and the organisms with «Alicante» in the name (Fiscalía,
// Universidad) must not appear: this test fails if the criterion loosens
// (S5).
func TestBulletinEmisorCriterionPinned(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	stdout, stderr, code := runMain("bulletin", "boe", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].ID != "BOE-A-2026-21368" {
		t.Fatalf("data %+v, want only BOE-A-2026-21368", envelope.Data)
	}
	if strings.Contains(stdout, "Rafal") || strings.Contains(stdout, "Fiscal") || strings.Contains(stdout, "Universidad de Alicante") {
		t.Error("an announcement of another emisor entered the answer")
	}
}

// TestBulletinDayWithoutAnnouncements: a day whose sumario carries no
// ADMINISTRACIÓN LOCAL department answers an empty list with its meta, exit
// 0, never an error (S5, S11). The harness serves the committed capture with
// that department derived away; every remaining byte is the capture's.
func TestBulletinDayWithoutAnnouncements(t *testing.T) {
	withFixedClock(t)
	body := withoutBOEAyuntamiento(t, boeFixtureBytes(t, "sumario20261014.raw.json"))
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, body).URL)
	stdout, stderr, code := runMain("boletin")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "0 anuncios") {
		t.Errorf("the output %q does not announce the empty result", stdout)
	}
	if strings.Contains(stdout, "BOE-A-2026-21368") {
		t.Error("the empty day announced the Ayuntamiento's announcement")
	}
}

// TestBulletinGrepFilter: --grep filters by plain text over the title, and a
// grep without hits is an empty answer with exit 0.
func TestBulletinGrepFilter(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	stdout, _, code := runMain("bulletin", "boe", "--grep", "proveer")
	if code != 0 {
		t.Fatalf("grep: exit code %d", code)
	}
	if !strings.Contains(stdout, "1 anuncio") {
		t.Errorf("the output %q does not show the one hit", stdout)
	}
	stdout, _, code = runMain("bulletin", "boe", "--grep", "ESTO-NO-ESTA-EN-EL-SUMARIO")
	if code != 0 {
		t.Fatalf("grep without hits: exit code %d", code)
	}
	if !strings.Contains(stdout, "0 anuncios") {
		t.Errorf("the output %q does not announce the empty result", stdout)
	}
}

// TestBulletinSinceCapsTheWalk (S8): a --since older than a week walks the
// capped range, one sumario request per day, and says the cap in
// meta.notice.
func TestBulletinSinceCapsTheWalk(t *testing.T) {
	withFixedClock(t)
	srv := newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json"))
	t.Setenv("ALICANTE_BASE_URL_BOE", srv.URL)
	stdout, stderr, code := runMain("bulletin", "boe", "--since", "2026-12-01", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if got := srv.sumario.Load(); got != 7 {
		t.Errorf("sumario requests %d, want the capped 7", got)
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

// TestBulletinSinceUncappedNamesTheRange: a range inside the cap walks its
// days and names them in meta.notice without speaking of a cap.
func TestBulletinSinceUncappedNamesTheRange(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	stdout, stderr, code := runMain("bulletin", "boe", "--since", "2026-12-08", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if strings.Contains(envelope.Meta.Notice, "acota") {
		t.Errorf("notice %q speaks of a cap for an uncapped walk", envelope.Meta.Notice)
	}
	if !strings.Contains(envelope.Meta.Notice, "2026-12-08 al 2026-12-10") {
		t.Errorf("notice %q does not name the consulted range", envelope.Meta.Notice)
	}
}

// TestBulletinSinceInFutureIsUsage: --since after today walks no day, exit 2.
func TestBulletinSinceInFutureIsUsage(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	_, stderr, code := runMain("bulletin", "boe", "--since", "2026-12-11")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--since") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestBulletinUntilIsAUsageError: the row of §5.1 defines --since and
// --grep; --until does not apply to a daily API, so it is a usage error, not
// a silent no-op.
func TestBulletinUntilIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	_, stderr, code := runMain("bulletin", "boe", "--until", "2026-12-09")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--until") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestBulletinOfflineIsAUsageError: the source keeps nothing on disk (S7),
// so --offline in a fresh CLI process can never serve anything.
func TestBulletinOfflineIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	_, stderr, code := runMain("boletin", "--offline")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestBulletinNegativeLimitIsAUsageError.
func TestBulletinNegativeLimitIsAUsageError(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.raw.json")).URL)
	_, stderr, code := runMain("bulletin", "boe", "--limit", "-5")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "--limit") {
		t.Errorf("stderr %q does not name the offending flag", stderr)
	}
}

// TestBulletinSourceDownIsUpstreamUnavailable (S11): a 5xx of the API exits
// 5.
func TestBulletinSourceDownIsUpstreamUnavailable(t *testing.T) {
	withFixedClock(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_BOE", srv.URL)
	_, stderr, code := runMain("bulletin", "boe")
	if code != 5 {
		t.Fatalf("exit code %d, want 5, stderr %q", code, stderr)
	}
}

// TestBulletinUnknownDayIsSourceChanged (S11): a 404 on the documented day
// endpoint exits 7 with the pre-filled issue link.
func TestBulletinUnknownDayIsSourceChanged(t *testing.T) {
	withFixedClock(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_BOE", srv.URL)
	stdout, _, code := runMain("bulletin", "boe", "--json")
	if code != 7 {
		t.Fatalf("exit code %d, want 7", code)
	}
	if !strings.Contains(stdout, "issues/new") {
		t.Errorf("the error envelope %q does not carry the pre-filled issue link", stdout)
	}
}

// TestBulletinUnexpectedShapeIsSourceChanged: the flattened extract of
// SPIKE-05 is not the shape the API serves (sumario20261014.json); parsing
// it stops with source_changed, exit 7, never a guess.
func TestBulletinUnexpectedShapeIsSourceChanged(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_BOE", newBOEFixtureServer(t, boeFixtureBytes(t, "sumario20261014.json")).URL)
	_, _, code := runMain("bulletin", "boe", "--json")
	if code != 7 {
		t.Fatalf("exit code %d, want 7", code)
	}
}
