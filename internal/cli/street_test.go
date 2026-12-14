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
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// streetGoldenTime is the fetch moment the goldens and the sample result
// pin, so they never depend on the clock: the capture instant plus five
// minutes, so the age of the meta is five minutes (P-08).
var streetGoldenTime = time.Date(2026, 12, 13, 12, 5, 0, 0, time.FixedZone("CET", 3600))

// streetStamp is the pointer form the nearby item carries: the field is
// nullable so a row without a readable date cannot break the schema
// (JD-A-002).
func streetStamp(v string) *string { return &v }

// goldenStreetCandidates is the candidate list of the committed capture
// (`testdata/guia/direccion-mayor.json`), in the order the service ranks
// it, with the official name verbatim (the uppercase the callejero writes)
// and the official code (P-04). The chosen one is the first of that order,
// which is the rule of the use case (JD-A-001): a golden that paints another
// candidate as chosen contradicts the binary.
func goldenStreetCandidates() []app.StreetCandidate {
	return []app.StreetCandidate{
		{Kind: "candidate", Name: "PASEO MAYOR", Code: "C3984", Chosen: true},
		{Kind: "candidate", Name: "CALLE MAYOR", Code: "C3985", Chosen: false},
		{Kind: "candidate", Name: "CALLE MAYOR-SANTA FAZ", Code: "C3986", Chosen: false},
		{Kind: "candidate", Name: "CALLE MAYOR-VERDEGAS", Code: "C6008", Chosen: false},
		{Kind: "candidate", Name: "CALLE OSA MAYOR", Code: "C2002", Chosen: false},
	}
}

// goldenStreetGeometry is the geometry of the chosen candidate. The only
// geometry captured is CALLE MAYOR's (`direccion-C3985-geojson.json`), so
// its box is the sample's: what the golden pins is the shape of the render
// (box in the source's own metres, untouched, DIA-03 L4, and the counts),
// not which street the capture belongs to.
func goldenStreetGeometry() *app.StreetGeometry {
	return &app.StreetGeometry{
		Kind:         "geometry",
		Name:         "PASEO MAYOR",
		Code:         "C3984",
		GeometryType: "MultiLineString",
		CRS:          "EPSG:25830",
		CRSName:      "UTM huso 30N",
		Box: app.StreetBox{
			MinEasting:  719939.1434,
			MinNorthing: 4247045.1857,
			MaxEasting:  720205.9981,
			MaxNorthing: 4247213.413,
		},
		Lines:    3,
		Points:   12,
		Segments: 9,
	}
}

// streetSampleMeta is the meta of the golden answers, fixed.
func streetSampleMeta(notice string) output.Meta {
	return output.Meta{
		Source:      "SRC-GUIA",
		SourceURL:   "https://guiaurbana.alicante.es/callejero/servicios/direccion/",
		RetrievedAt: streetGoldenTime.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(streetGoldenTime.Add(5 * time.Minute))
}

// sampleStreetResult builds the deterministic answer of the search the
// goldens pin: the capture candidates, the capture geometry of the chosen
// candidate and an empty nearby cross — the state a fresh index answers,
// with the notice the use case composes for it (the fixture-server test
// below pins the same shape end to end).
func sampleStreetResult() app.StreetResult {
	notice := strings.Join([]string{
		app.StreetCatalogNotice,
		app.StreetUppercaseNotice,
		app.StreetNoBarrioNotice,
		app.StreetCRSNotice,
		app.PlacesEmptyNotice,
	}, " ")
	return app.StreetResult{
		Query:      "MAYOR",
		Candidates: goldenStreetCandidates(),
		Geometry:   goldenStreetGeometry(),
		Nearby:     []app.StreetNearby{},
		Meta:       streetSampleMeta(notice),
	}
}

// sampleStreetEmptyResult is the honest empty of the search: the service
// answered 200 with no hits and the row serves it as a success (L5).
func sampleStreetEmptyResult() app.StreetResult {
	notice := strings.Join([]string{
		app.StreetCatalogNotice,
		app.StreetEmptyNotice,
		app.StreetNoBarrioNotice,
	}, " ")
	return app.StreetResult{
		Query:      "ZZZZQQQ",
		Candidates: []app.StreetCandidate{},
		Nearby:     []app.StreetNearby{},
		Meta:       streetSampleMeta(notice),
	}
}

// TestGoldenStreetText pins the readable answer: the candidates with their
// official code, the chosen one marked, the geometry block with its CRS,
// the nearby cross and the footer with source, freshness and notice (P-05).
func TestGoldenStreetText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderStreetText(&buf, sampleStreetResult()); err != nil {
		t.Fatalf("renderStreetText: %v", err)
	}
	checkGolden(t, "street.txt", buf.String())
}

// TestGoldenStreetJSON pins the §6.1 envelope of the same answer.
func TestGoldenStreetJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderStreetEnvelope(&buf, sampleStreetResult()); err != nil {
		t.Fatalf("renderStreetEnvelope: %v", err)
	}
	checkGolden(t, "street.json", buf.String())
}

// TestGoldenStreetJSONL pins the one-envelope-per-line render (CORE-01).
func TestGoldenStreetJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderStreetJSONL(&buf, sampleStreetResult()); err != nil {
		t.Fatalf("renderStreetJSONL: %v", err)
	}
	checkGolden(t, "street.jsonl", buf.String())
}

// TestGoldenStreetEmptyText pins the empty search: a success whose notice
// says the service found nothing (L5), never an error.
func TestGoldenStreetEmptyText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderStreetText(&buf, sampleStreetEmptyResult()); err != nil {
		t.Fatalf("renderStreetText: %v", err)
	}
	checkGolden(t, "street-empty.txt", buf.String())
}

// TestGoldenStreetEmptyJSON pins the §6.1 envelope of the empty search.
func TestGoldenStreetEmptyJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderStreetEnvelope(&buf, sampleStreetEmptyResult()); err != nil {
		t.Fatalf("renderStreetEnvelope: %v", err)
	}
	checkGolden(t, "street-empty.json", buf.String())
}

// TestStreetRendersNearbyHits pins the nearby cross when the local places
// index does place facilities within the radius: one block line per
// facility, nearest first, with its distance, its kind and its own source.
func TestStreetRendersNearbyHits(t *testing.T) {
	res := sampleStreetResult()
	res.Nearby = []app.StreetNearby{
		{
			Kind:         "nearby",
			ID:           "basilica-de-santa-maria",
			Name:         "Basílica de Santa María",
			FacilityKind: ptrOf("Equipamientos culturales"),
			Address:      ptrOf("Plaza de Santa María, 1"),
			DistanceM:    214,
			Source:       "SRC-EQUIP",
			SourceURL:    "https://www.alicante.es/es/equipamientos/basilica-de-santa-maria",
			IndexedAt:    streetStamp("2026-12-13T12:00:00+01:00"),
		},
		{
			Kind:      "nearby",
			ID:        "museo-de-la-asegurada",
			Name:      "Museo de la Asegurada",
			DistanceM: 438,
			Source:    "SRC-EQUIP",
			SourceURL: "https://www.alicante.es/es/equipamientos/museo-de-la-asegurada",
			IndexedAt: streetStamp("2026-12-13T12:00:00+01:00"),
		},
	}
	var buf bytes.Buffer
	if err := renderStreetText(&buf, res); err != nil {
		t.Fatalf("renderStreetText: %v", err)
	}
	got := buf.String()
	for _, want := range []string{
		"Cerca del trazo",
		"214 m · Basílica de Santa María",
		"438 m · Museo de la Asegurada",
		"SRC-EQUIP",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the nearby block does not carry %q:\n%s", want, got)
		}
	}
	// Nearest first: the 214 m line comes before the 438 m one.
	if strings.Index(got, "214 m") > strings.Index(got, "438 m") {
		t.Errorf("the nearby hits are not nearest first:\n%s", got)
	}
}

func ptrOf(s string) *string { return &s }

// TestStreetValidatesAgainstItsSchema: every data item of the answer
// validates against schemas/street.json, the contract of the row (S5).
func TestStreetValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "street.json"))
	if err != nil {
		t.Fatalf("reading schemas/street.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/street.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/street.json", doc)
	sch, err := compiler.Compile("schemas/street.json")
	if err != nil {
		t.Fatalf("compiling schemas/street.json: %v", err)
	}
	res := sampleStreetResult()
	// The nearby sample of the schema check carries a hit, so the nearby
	// item shape is validated too.
	res.Nearby = []app.StreetNearby{{
		Kind:         "nearby",
		ID:           "basilica-de-santa-maria",
		Name:         "Basílica de Santa María",
		FacilityKind: ptrOf("Equipamientos culturales"),
		DistanceM:    214,
		Source:       "SRC-EQUIP",
		SourceURL:    "https://www.alicante.es/es/equipamientos/basilica-de-santa-maria",
		IndexedAt:    streetStamp("2026-12-13T12:00:00+01:00"),
	}}
	for name, render := range map[string]func(*bytes.Buffer) error{
		"search":     func(buf *bytes.Buffer) error { return renderStreetEnvelope(buf, res) },
		"empty":      func(buf *bytes.Buffer) error { return renderStreetEnvelope(buf, sampleStreetEmptyResult()) },
		"nearbyhits": func(buf *bytes.Buffer) error { return renderStreetEnvelope(buf, res) },
	} {
		var buf bytes.Buffer
		if err := render(&buf); err != nil {
			t.Fatalf("%s render: %v", name, err)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("%s: stdout is not an envelope: %v", name, err)
		}
		if name == "empty" && len(envelope.Data) != 0 {
			t.Errorf("%s: an empty search answered %d items", name, len(envelope.Data))
		}
		for i, raw := range envelope.Data {
			item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("%s: parsing data item %d: %v", name, i, err)
			}
			if err := sch.Validate(item); err != nil {
				t.Errorf("%s: data item %d does not validate against schemas/street.json: %v", name, i, err)
			}
		}
	}
}

// TestStreetHasABody: the row answers instead of the not-implemented hole,
// and the alias reaches the same body.
func TestStreetHasABody(t *testing.T) {
	for _, name := range []string{"street", "calle"} {
		cmd := findByInvocation(New("0.1.0"), name)
		if cmd == nil {
			t.Fatalf("the %s command is not registered", name)
		}
		if cmd.Annotations[annotationNotImplemented] == "true" {
			t.Errorf("the %s row still carries the not-implemented annotation", name)
		}
		if cmd.RunE == nil {
			t.Errorf("the %s row has no body", name)
		}
	}
}

// TestStreetAsksForTheTextAndRefusesWhatItCannotApply: the search needs its
// text, refuses --limit below zero, refuses --json with --jsonl, and
// refuses the filters that cannot change the answer of the service.
func TestStreetAsksForTheTextAndRefusesWhatItCannotApply(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, stderr, code := runMain("street")
	if code != 2 {
		t.Errorf("street without text: exit %d, want 2; stderr %q", code, stderr)
	}
	if stdout != "" {
		t.Errorf("street without text: stdout %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "alicante street <texto>") {
		t.Errorf("the refusal does not name the form: %q", stderr)
	}
	if _, _, code := runMain("street", "mayor", "--limit", "-1"); code != 2 {
		t.Errorf("street --limit -1: exit %d, want 2", code)
	}
	if _, _, code := runMain("street", "mayor", "--grep", "calle"); code != 2 {
		t.Errorf("street --grep: exit %d, want 2 (the text is the argument; the service already answers ranked)", code)
	}
	if _, _, code := runMain("street", "mayor", "--since", "2026-01-01"); code != 2 {
		t.Errorf("street --since: exit %d, want 2", code)
	}
	stdout, _, code = runMain("street", "mayor", "--json", "--jsonl")
	if code != 2 || !strings.Contains(stdout, "excluyentes") {
		t.Errorf("street --json --jsonl: exit %d, stdout %q", code, stdout)
	}
}

// TestStreetWithCaptureServerServesTheSearch: one httptest on 127.0.0.1
// answers the two committed captures, and the binary serves the search the
// way a person or an agent would see it (text and --json), in both
// languages of the invocation.
func TestStreetWithCaptureServerServesTheSearch(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_GUIA", streetCaptureServer(t))
	stdout, stderr, code := runMain("street", "mayor")
	if code != 0 {
		t.Fatalf("street mayor: exit %d, stderr %q", code, stderr)
	}
	if stderr != "" {
		t.Errorf("street mayor: stderr %q, want empty: the result is the only thing stdout carries and diagnostics never leak", stderr)
	}
	for _, want := range []string{
		"Callejero oficial",
		"5 candidatos",
		"PASEO MAYOR",
		"C3985",
		"EPSG:25830",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("street mayor: stdout does not carry %q:\n%s", want, stdout)
		}
	}
	if !strings.Contains(stdout, "El índice local de equipamientos está vacío") {
		t.Errorf("street mayor: with a fresh index the notice must say so:\n%s", stdout)
	}

	var envelope struct {
		Data []struct {
			Kind   string `json:"kind"`
			Name   string `json:"name"`
			Code   string `json:"code"`
			Chosen bool   `json:"chosen"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	stdout, _, code = runMain("street", "mayor", "--json")
	if code != 0 {
		t.Fatalf("street mayor --json: exit %d", code)
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.Meta.Source != "SRC-GUIA" {
		t.Errorf("meta source %q, want SRC-GUIA", envelope.Meta.Source)
	}
	// The chosen candidate is the first of the service's own order, and the
	// geometry item is that one's: the pairing the goldens pin must be what
	// the binary produces (JD-A-001).
	var chosen, geometries []string
	for _, item := range envelope.Data {
		switch item.Kind {
		case "candidate":
			if item.Chosen {
				chosen = append(chosen, item.Code)
			}
		case "geometry":
			geometries = append(geometries, item.Code)
		}
	}
	if len(chosen) != 1 {
		t.Fatalf("%d candidates are marked chosen, want exactly 1", len(chosen))
	}
	if chosen[0] != "C3984" {
		t.Errorf("the chosen candidate is %q, want C3984 (the first of the service's order)", chosen[0])
	}
	if len(geometries) != 1 || geometries[0] != chosen[0] {
		t.Errorf("the geometry served is %v, want the chosen candidate %q", geometries, chosen[0])
	}
	if len(envelope.Data) != 6 {
		t.Fatalf("data items %d, want the 5 candidates plus the geometry", len(envelope.Data))
	}
	if envelope.Data[1].Kind != "candidate" || envelope.Data[1].Name != "CALLE MAYOR" || envelope.Data[1].Code != "C3985" {
		t.Errorf("second candidate %+v, want CALLE MAYOR C3985", envelope.Data[1])
	}
	if envelope.Data[5].Kind != "geometry" {
		t.Errorf("last item kind %q, want geometry", envelope.Data[5].Kind)
	}

	// The empty search: exit 0 and the sentence, never an error (L5).
	stdout, _, code = runMain("street", "zzzzqqq")
	if code != 0 {
		t.Errorf("street zzzzqqq: exit %d, want 0 (an empty search is a success, L5)", code)
	}
	if !strings.Contains(stdout, "no encontró ninguna vía") {
		t.Errorf("street zzzzqqq: the answer does not say the search found nothing:\n%s", stdout)
	}

	// JSONL: one envelope per line, the same data, and the Spanish alias
	// reaches the same body.
	for _, args := range [][]string{{"street", "mayor", "--jsonl"}, {"calle", "mayor", "--jsonl"}} {
		stdout, _, code = runMain(args...)
		if code != 0 {
			t.Fatalf("%v: exit %d", args, code)
		}
		lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
		if len(lines) != 6 {
			t.Errorf("%v: JSONL lines %d, want 6", args, len(lines))
		}
		for _, line := range lines {
			var envelope struct {
				Data []json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal([]byte(line), &envelope); err != nil {
				t.Fatalf("%v: a JSONL line is not an envelope: %v\n%s", args, err, line)
			}
			if len(envelope.Data) != 1 {
				t.Errorf("%v: a JSONL line carries %d items, want one", args, len(envelope.Data))
			}
		}
	}
}

// TestStreetOfflineWithoutCacheRefuses: --offline without anything in cache
// answers the classified source_unavailable envelope with exit 6, never a
// silent success.
func TestStreetOfflineWithoutCacheRefuses(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_GUIA", streetCaptureServer(t))
	stdout, stderr, code := runMain("street", "mayor", "--offline", "--json")
	if code != 6 {
		t.Fatalf("street mayor --offline: exit %d, want 6; stderr %q", code, stderr)
	}
	var envelope struct {
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an error envelope: %v\n%s", err, stdout)
	}
	if envelope.Error.Type != "source_unavailable" {
		t.Errorf("error type %q, want source_unavailable", envelope.Error.Type)
	}
}

// streetCaptureServer serves the committed captures of the address service
// on any request: the suggestions of the capture, the empty search of the
// capture and the GeoJSON of the capture. The host is 127.0.0.1, the only
// one a test may touch (AGENTS.md §5.1), and the test never listens on
// 0.0.0.0 nor touches the network.
func streetCaptureServer(t *testing.T) string {
	t.Helper()
	mayor, err := os.ReadFile(filepath.Join("..", "..", "testdata", "guia", "direccion-mayor.json"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	empty, err := os.ReadFile(filepath.Join("..", "..", "testdata", "guia", "direccion-sin-resultados.json"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	geo, err := os.ReadFile(filepath.Join("..", "..", "testdata", "guia", "direccion-C3985-geojson.json"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		body := mayor
		if strings.Contains(r.URL.RawQuery, "query=zzzzqqq") {
			body = empty
		}
		if strings.Contains(r.URL.Path, "/geojson") {
			body = geo
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}
