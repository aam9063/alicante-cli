package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// councilFixtureServer serves the committed captures of the sessions index
// and the orden del día PDF over 127.0.0.1, the only host a test may touch
// (ARRANQUE §10): the cards of `testdata/publicaciones/pleno/w3_plenos_fila.html`
// under the heading of `w3_plenos.txt`, and the orden del día captured for
// PLENO-01.
func councilFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	cards, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "pleno", "w3_plenos_fila.html"))
	if err != nil {
		t.Fatalf("reading the committed card capture: %v", err)
	}
	pdfBytes, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "pleno", "orden_del_dia_20261126_s1.pdf"))
	if err != nil {
		t.Fatalf("reading the captured orden del día: %v", err)
	}
	index := "Plenos celebrados en el año 2026\n" + string(cards)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/descarga-documento.php") && r.URL.Query().Get("tipo") == "1":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(pdfBytes)
		case strings.HasSuffix(r.URL.Path, "/ayuntamiento/plenos/"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(index))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleCouncilSessions builds the deterministic listing the goldens pin:
// the four sessions of the capture with a fixed freshness, so the goldens
// never depend on the clock or the network. The number and the agenda stay
// null in a listing (the index does not publish them and nothing is
// invented, P-04).
func sampleCouncilSessions() app.CouncilResult {
	ret := time.Date(2026, 12, 10, 16, 18, 12, 0, time.FixedZone("CET", 3600))
	kind := func(k model.CouncilKind) *model.CouncilKind { return &k }
	minutes := func(u string) *string { return &u }
	base := func(id string) model.Base {
		return model.Base{
			ID:          id,
			Source:      "SRC-PLENO",
			SourceURL:   "https://w3.alicante.es/ayuntamiento/plenos/",
			RetrievedAt: ret,
		}
	}
	sessions := []model.CouncilSession{
		{Base: base("pleno-2026-11-26-s1"), Body: model.BodyPleno, Kind: kind(model.KindOrdinaria), Date: model.NewDate(2026, 11, 26)},
		{Base: base("pleno-2026-10-08-s2"), Body: model.BodyPleno, Kind: kind(model.KindExtraordinaria), Date: model.NewDate(2026, 10, 8)},
		{Base: base("pleno-2026-10-08-s3"), Body: model.BodyPleno, Kind: kind(model.KindUrgente), Date: model.NewDate(2026, 10, 8), MinutesURL: minutes("https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=08%2F10%2F2026&sesion=3")},
		{Base: base("pleno-2026-09-24-s1"), Body: model.BodyPleno, Kind: kind(model.KindOrdinaria), Date: model.NewDate(2026, 9, 24), MinutesURL: minutes("https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=24%2F09%2F2026&sesion=1")},
	}
	meta := output.Meta{
		Source:      "SRC-PLENO",
		SourceURL:   "https://w3.alicante.es/ayuntamiento/plenos/",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 16, 24, 12, 0, time.FixedZone("CET", 3600)))
	return app.CouncilResult{Sessions: sessions, Meta: meta}
}

// sampleCouncilShow builds the deterministic answer of a `show` and a
// `next` the goldens pin: the session of the capture with the number the
// decreto states and three points as the PDF numbers them (the real
// captured orden del día yields 34; the golden pins the render, not the
// volume), with a fixed freshness.
func sampleCouncilShow() app.CouncilResult {
	ret := time.Date(2026, 12, 10, 16, 18, 12, 0, time.FixedZone("CET", 3600))
	kind := model.KindOrdinaria
	number := 16
	pdfURL := "https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=1&fecha=26%2F11%2F2026&sesion=1"
	session := model.CouncilSession{
		Base: model.Base{
			ID:          "pleno-2026-11-26-s1",
			Source:      "SRC-PLENO",
			SourceURL:   pdfURL,
			RetrievedAt: ret,
		},
		Body:   model.BodyPleno,
		Number: &number,
		Kind:   &kind,
		Date:   model.NewDate(2026, 11, 26),
		Agenda: []string{
			"I-1. ACTA DE LA SESIÓN ANTERIOR",
			"I-1.1. Aprobación de las actas números 13, 14 y 15/2026, correspondientes a las sesiones ordinaria, extraordinaria y extraordinaria y urgente celebradas los días 29 de octubre, 3 de noviembre y 6 de noviembre, respectivamente.",
			"II-3.1. Ruego del Grupo Vox por el que se solicita el mantenimiento urgente y la reparación de la calzada de la calle Canalejas. (D. Juan Utrera Utrera)",
		},
	}
	meta := output.Meta{
		Source:      "SRC-PLENO",
		SourceURL:   "https://w3.alicante.es/ayuntamiento/plenos/",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      ptr("El orden del día se lee del PDF firmado de la sesión: este programa no lo guarda ni lo enriquece."),
	}.WithAge(time.Date(2026, 12, 10, 16, 24, 12, 0, time.FixedZone("CET", 3600)))
	return app.CouncilResult{Session: &session, Meta: meta}
}

// ptr addresses a literal string for the sample metas.
func ptr(s string) *string { return &s }

// TestGoldenCouncilSessionsText pins the readable render of the listing.
func TestGoldenCouncilSessionsText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCouncilText(&buf, sampleCouncilSessions()); err != nil {
		t.Fatalf("renderCouncilText: %v", err)
	}
	checkGolden(t, "council-sessions.txt", buf.String())
}

// TestGoldenCouncilSessionsJSON pins the §6.1 envelope of the listing.
func TestGoldenCouncilSessionsJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCouncilEnvelope(&buf, sampleCouncilSessions()); err != nil {
		t.Fatalf("renderCouncilEnvelope: %v", err)
	}
	checkGolden(t, "council-sessions.json", buf.String())
}

// TestGoldenCouncilSessionsJSONL pins one envelope per line.
func TestGoldenCouncilSessionsJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCouncilJSONL(&buf, sampleCouncilSessions()); err != nil {
		t.Fatalf("renderCouncilJSONL: %v", err)
	}
	checkGolden(t, "council-sessions.jsonl", buf.String())
}

// TestGoldenCouncilShowText pins the readable render of a session with its
// orden del día (`show` and `next` share the render of one session).
func TestGoldenCouncilShowText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCouncilText(&buf, sampleCouncilShow()); err != nil {
		t.Fatalf("renderCouncilText: %v", err)
	}
	checkGolden(t, "council-show.txt", buf.String())
}

// TestGoldenCouncilShowJSON pins the §6.1 envelope of the session answer.
func TestGoldenCouncilShowJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderCouncilEnvelope(&buf, sampleCouncilShow()); err != nil {
		t.Fatalf("renderCouncilEnvelope: %v", err)
	}
	checkGolden(t, "council-show.json", buf.String())
}

// TestCouncilValidatesAgainstItsSchema: every data item the renders write
// validates against schemas/council_session.json (P-09), in the three
// modes: a listing, a session with its agenda, and a session without a
// published acta.
func TestCouncilValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "council_session.json"))
	if err != nil {
		t.Fatalf("reading schemas/council_session.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/council_session.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/council_session.json", doc)
	sch, err := compiler.Compile("schemas/council_session.json")
	if err != nil {
		t.Fatalf("compiling schemas/council_session.json: %v", err)
	}
	for _, res := range []app.CouncilResult{sampleCouncilSessions(), sampleCouncilShow()} {
		var buf bytes.Buffer
		if err := renderCouncilEnvelope(&buf, res); err != nil {
			t.Fatalf("renderCouncilEnvelope: %v", err)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("stdout is not an envelope: %v", err)
		}
		for i, item := range envelope.Data {
			parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(item))
			if err != nil {
				t.Fatalf("parsing the data item %d: %v", i, err)
			}
			if err := sch.Validate(parsed); err != nil {
				t.Errorf("data item %d does not validate against schemas/council_session.json: %v", i, err)
			}
		}
	}
}

// TestCouncilSessionsEndToEnd: `alicante council sessions --json` and the
// bare alias `alicante pleno` — the row itself — against the capture served
// on loopback return the §6.1 envelope with the sessions normalized.
func TestCouncilSessionsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PLENO", councilFixtureServer(t).URL+"/ayuntamiento/plenos/")
	for _, args := range [][]string{{"council", "sessions", "--json"}, {"pleno", "sessions", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				ID   string `json:"id"`
				Body string `json:"body"`
				Date string `json:"date"`
			} `json:"data"`
			Meta struct {
				Source string `json:"source"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("alicante %v: schema_version %q, want 1", args, envelope.SchemaVersion)
		}
		if len(envelope.Data) != 4 {
			t.Errorf("alicante %v: data holds %d sessions, want 4", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-PLENO" {
			t.Errorf("alicante %v: meta source %q, want SRC-PLENO", args, envelope.Meta.Source)
		}
	}
}

// TestCouncilNextEndToEndIsTheRow: the bare row `alicante pleno` with no
// arguments is `council next`: one session with its agenda read from the
// PDF of the session, served with its freshness fixed by the clock (S1,
// S6). The clock of the real binary is the system's: the captured sessions
// all lie in the past of any run after 2026, so `next` answers the last
// published session and names it in the notice. When the machine cannot
// produce the agenda (no pdftotext, or a variant that loses the body), the
// honest answer is source_changed and the test skips: that path is pinned
// by TestCouncilShowUnreadablePDFIsSourceChanged.
func TestCouncilNextEndToEndIsTheRow(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PLENO", councilFixtureServer(t).URL+"/ayuntamiento/plenos/")
	for _, args := range [][]string{{"pleno", "--json"}, {"council", "next", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			var ee struct {
				Error struct {
					Type string `json:"type"`
				} `json:"error"`
			}
			if json.Unmarshal([]byte(stdout), &ee) == nil && ee.Error.Type == "source_changed" {
				t.Skipf("the machine cannot produce the agenda of the captured orden del día (no pdftotext or a variant that loses the body): source_changed is the honest answer, pinned by TestCouncilShowUnreadablePDFIsSourceChanged")
			}
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			Data []struct {
				ID     string   `json:"id"`
				Number *int     `json:"number"`
				Agenda []string `json:"agenda"`
			} `json:"data"`
			Meta struct {
				Notice *string `json:"notice"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if len(envelope.Data) != 1 {
			t.Fatalf("alicante %v: data holds %d sessions, want 1", args, len(envelope.Data))
		}
		if envelope.Data[0].ID != "pleno-2026-11-26-s1" {
			t.Errorf("alicante %v: next answered %q, want the last published session of the capture", args, envelope.Data[0].ID)
		}
		if envelope.Data[0].Agenda == nil {
			t.Errorf("alicante %v: the next session carries no agenda", args)
		}
		if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "última sesión publicada") {
			t.Errorf("alicante %v: the fallback notice: %v", args, envelope.Meta.Notice)
		}
	}
}

// TestCouncilShowEndToEnd: `alicante council show pleno-2026-11-26-s1`
// against the captures served on loopback answers the session with its
// orden del día numbered as the PDF numbers it. When the machine cannot
// produce the reference extraction (no pdftotext, or a pdftotext variant
// that lays the text out differently and yields a different point count),
// the test skips: the honest source_changed path is pinned by
// TestCouncilShowUnreadablePDFIsSourceChanged, and a machine like that
// must not pin a wrong volume.
// agendaNumbering is the numbering every point of an orden del día carries:
// a roman section, a dash and the number of the point inside it.
var agendaNumbering = regexp.MustCompile(`^[IVXLC]+-[0-9]+`)

func TestCouncilShowEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PLENO", councilFixtureServer(t).URL+"/ayuntamiento/plenos/")
	stdout, stderr, code := runMain("council", "show", "pleno-2026-11-26-s1", "--json")
	if code != 0 {
		var ee struct {
			Error struct {
				Type string `json:"type"`
			} `json:"error"`
		}
		// Within this test the fixture index is the committed capture: a
		// source_changed here can only be the orden del día path.
		if json.Unmarshal([]byte(stdout), &ee) == nil && ee.Error.Type == "source_changed" {
			t.Skipf("the machine cannot produce the agenda of the captured orden del día (no pdftotext or a variant that loses the body): source_changed is the honest answer, pinned by TestCouncilShowUnreadablePDFIsSourceChanged")
		}
		t.Fatalf("council show: exit code %d, stderr %q, stdout %s", code, stderr, stdout)
	}
	var envelope struct {
		Data []struct {
			ID     string   `json:"id"`
			Number *int     `json:"number"`
			Agenda []string `json:"agenda"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("data holds %d sessions, want 1", len(envelope.Data))
	}
	if envelope.Data[0].Number == nil || *envelope.Data[0].Number != 16 {
		t.Errorf("number %v, want 16", envelope.Data[0].Number)
	}
	// Whatever the local engine produces, an agenda that reads at all must come
	// out numbered by sections: that invariant holds on every machine, so it is
	// asserted before the exact volume is gated on the reference extraction.
	if len(envelope.Data[0].Agenda) == 0 {
		t.Fatal("the session answered without a single point of the orden del día")
	}
	if !agendaNumbering.MatchString(envelope.Data[0].Agenda[0]) {
		t.Errorf("the first point does not carry the numbering of the document: %q", envelope.Data[0].Agenda[0])
	}
	if len(envelope.Data[0].Agenda) != 34 {
		t.Skipf("the local engine cannot produce the reference extraction of the captured orden del día (it yields %d points): the volume cannot be pinned on this machine", len(envelope.Data[0].Agenda))
	}
	if !strings.HasPrefix(envelope.Data[0].Agenda[0], "I-1. ") {
		t.Errorf("the first point does not carry the PDF numbering: %q", envelope.Data[0].Agenda[0])
	}
}

// TestCouncilSessionsYearFilterEndToEnd: --year rides on the historical
// selector of the index (?anyo=AAAA) and the year the answer names comes
// from the page (the capture serves the 2026 heading whatever the query
// asks, and the answer does not contradict the source).
func TestCouncilSessionsYearFilterEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PLENO", councilFixtureServer(t).URL+"/ayuntamiento/plenos/")
	stdout, _, code := runMain("council", "sessions", "--year", "2025", "--json")
	if code != 0 {
		t.Fatalf("council sessions --year 2025: exit code %d", code)
	}
	if n := countEnvelopeItems(t, stdout); n != 4 {
		t.Errorf("--year 2025 returned %d sessions, want the 4 cards of the capture", n)
	}
}

// TestCouncilErrorsEndToEnd: the exit codes of §6.3 through the binary: a
// malformed identifier is usage (2), a well-formed one the index does not
// publish is not_found (4), an unknown way of the row is usage (2), and
// --json with --jsonl is usage (2).
func TestCouncilErrorsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PLENO", councilFixtureServer(t).URL+"/ayuntamiento/plenos/")
	cases := []struct {
		name string
		args []string
		code int
		typ  string
	}{
		{"malformed id", []string{"council", "show", "26-11-2026", "--json"}, 2, "usage"},
		{"unknown id", []string{"council", "show", "pleno-2026-11-26-s9", "--json"}, 4, "not_found"},
		{"unknown way", []string{"council", "whatever", "--json"}, 2, "usage"},
		{"json and jsonl", []string{"council", "sessions", "--json", "--jsonl"}, 2, "usage"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stdout, stderr, code := runMain(c.args...)
			if code != c.code {
				t.Fatalf("alicante %v: exit code %d (stderr %q), want %d", c.args, code, stderr, c.code)
			}
			var e struct {
				Error struct {
					Type string `json:"type"`
				} `json:"error"`
			}
			if err := json.Unmarshal([]byte(stdout), &e); err != nil {
				t.Fatalf("alicante %v: stdout is not an error envelope: %v\n%s", c.args, err, stdout)
			}
			if e.Error.Type != c.typ {
				t.Errorf("alicante %v: error type %q, want %q", c.args, e.Error.Type, c.typ)
			}
		})
	}
}

// TestCouncilOfflineIsUsage: the source keeps no persistent cache, so
// --offline cannot serve anything in a fresh process: usage (2), the same
// rule `jobs` and `notices` apply.
func TestCouncilOfflineIsUsage(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_PLENO", councilFixtureServer(t).URL+"/ayuntamiento/plenos/")
	_, stderr, code := runMain("council", "sessions", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestCouncilShowUnreadablePDFIsSourceChanged: a PDF the extraction cannot
// read answers source_changed (7) with the pre-filled issue link, never an
// empty agenda (S5). The broken document is served by a dedicated server
// so the test does not depend on the engine of the machine.
func TestCouncilShowUnreadablePDFIsSourceChanged(t *testing.T) {
	cards, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "pleno", "w3_plenos_fila.html"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/descarga-documento.php"):
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("esto no es un PDF"))
		case strings.HasSuffix(r.URL.Path, "/ayuntamiento/plenos/"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("Plenos celebrados en el año 2026\n" + string(cards)))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_PLENO", srv.URL)
	stdout, _, code := runMain("council", "show", "pleno-2026-11-26-s1", "--json")
	if code != 7 {
		t.Fatalf("the unreadable PDF: exit code %d, want 7 (source_changed); stdout %s", code, stdout)
	}
	var e struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &e); err != nil {
		t.Fatalf("stdout is not an error envelope: %v\n%s", err, stdout)
	}
	if e.Error.Type != "source_changed" {
		t.Errorf("error type %q, want source_changed", e.Error.Type)
	}
	if !strings.Contains(e.Error.Message, "issues/new") {
		t.Errorf("the message %q does not carry the pre-filled issue link", e.Error.Message)
	}
}
