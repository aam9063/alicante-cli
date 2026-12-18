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

// towingGoldenTime is the fetch moment the goldens and the sample result
// pin, so they never depend on the clock: the capture instant plus one
// minute, so the age of the meta is one minute (P-08).
var towingGoldenTime = time.Date(2026, 12, 13, 12, 1, 0, 0, time.FixedZone("CET", 3600))

// towingNotice is the notice the goldens pin: the absence of the online
// lookup, the citation of the fees with the ordinance that governs, where
// the depot's schedule comes from, and that the depot IS in the index in
// the golden sample.
var towingNotice = strings.Join([]string{
	"No hay consulta por matrícula en línea: el inventario del proyecto registra que el Ayuntamiento anunció una plataforma para esa consulta, pero las fichas capturadas el 2026-12-13 no publican ese anuncio; este comando no consulta ningún vehículo por matrícula, y la vigilancia service-online vigila cuándo aparezca.",
	"Las tasas son las que la propia ficha publica, citadas línea a línea: este comando no calcula importes ni elige «según el caso», y manda la ordenanza fiscal a la que la propia ficha remite.",
	"El horario del depósito no lo publica la ficha de trámite: sale de la ficha de equipamiento del depósito que lleva el índice local de `places`, con su fuente y su fecha.",
}, " ")

// sampleTowingAnswer is the data item the goldens pin: the sheet's own
// lines byte for byte, and the depot block of the local index (L4).
func sampleTowingAnswer() app.TowingAnswer {
	address := "Calle Metalúrgicas, 1, 03008"
	indexedAt := "2026-12-13T12:00:00+01:00"
	return app.TowingAnswer{
		ID:          "towing-deposito-municipal",
		Source:      "SRC-GRUA",
		SourceURL:   "https://www.alicante.es/es/tramites/retirada-del-deposito-municipal-vehiculo-que-ha-sido-retirado-encontrarse-mal-estacionado",
		RetrievedAt: towingGoldenTime,
		Kind:        "tramite",
		Title:       "Retirada del depósito municipal de un vehículo que ha sido retirado por encontrarse mal estacionado",
		Where:       "Diríjase al Depósito Municipal de Vehículos de la calle Metalurgias s/n (tfno. [[TELEFONO_OCULTO]]-[[TELEFONO_OCULTO]]) , donde deberá abonar las tasas correspondientes al remolque y a la estancia del vehículo.",
		FeesIntro:   "La cuota tributaria exigida se corresponderá con las siguientes tarifas:",
		Fees: []app.TowingFeeGroup{
			{
				Heading: "Retiradas de vehículos de la vía pública.",
				Lines: []string{
					"Por retirada de motocicletas o cualquier otro vehículo de dos ruedas 51,81 €",
					"Por retirada de vehículos de hasta 1.500 Kg. de peso 106,09 €",
					"Por retirada de vehículos de más de 1.500 Kg. de peso 159,14 €",
				},
			},
			{
				Heading: "Cuotas por almacenaje de vehículos.",
				Lines: []string{
					"Por almacenaje de motocicletas o cualquier otro vehículo de dos ruedas. 10,61 € / día",
					"Por almacenaje de vehículos de hasta 1.500 Kg. de peso. 21,22 € / día",
					"Por almacenaje de vehículos de más de 1.500 Kg. de peso. 31,83 € / día",
					"Por la inmovilización de vehículos de cualquier clase. 53,05 €",
				},
			},
		},
		Ordinance: "Para más información, consulte la ordenanza fiscal por la cual se regulan las tasas de servicios generales.",
		Documentation: []string{
			"DNI y Permiso de Conducción.",
			"Permiso de Circulación del vehículo.",
			"Tarjeta de Inspección Técnica.",
			"Certificado de Seguro Obligatorio.",
			"Si no es el propietario, autorización escrita del mismo.",
		},
		Annexes: []app.TowingAnnex{
			{
				Label: "Autorización Retirada Vehículo Depósito Municipal",
				URL:   "https://www.alicante.es/sites/default/files/documentos/tramites/retirada-del-deposit-municipal-dun-vehicle-robat-que-ha-sigut-recuperat/autorizacion-retirada-vehiculo-deposito.pdf",
			},
		},
		Depot: &app.TowingDepot{
			ID:        "deposito-municipal-vehiculos-babel",
			Source:    "SRC-EQUIP",
			SourceURL: "https://www.alicante.es/es/equipamientos/deposito-municipal-vehiculos-babel",
			Name:      "Depósito Municipal de Vehículos (Babel)",
			Address:   &address,
			Phones:    []string{"[[TELEFONO_OCULTO]]"},
			Schedule:  []string{"Nunca cierra."},
			IndexedAt: &indexedAt,
		},
	}
}

// sampleTowingResult builds a deterministic TowingResult with the depot in
// the index (the golden answer) and the meta of §6.1.
func sampleTowingResult() app.TowingResult {
	published := "2024-04-05T10:11:38+02:00"
	return app.TowingResult{
		Answer: sampleTowingAnswer(),
		Meta: output.Meta{
			Source:      "SRC-GRUA",
			SourceURL:   "https://www.alicante.es/es/tramites/retirada-del-deposito-municipal-vehiculo-que-ha-sido-retirado-encontrarse-mal-estacionado",
			RetrievedAt: towingGoldenTime.Format(time.RFC3339),
			PublishedAt: &published,
			Attribution: "Ayuntamiento de Alicante",
			Notice:      &towingNotice,
		}.WithAge(towingGoldenTime),
	}
}

// TestGoldenTowingText pins the readable render of the row: the where
// sentence, the fee groups with their own headings, the remission, the
// documentation, the annexes, the depot block with its source and date,
// and the footer with the notice (P-05).
func TestGoldenTowingText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTowingText(&buf, sampleTowingResult()); err != nil {
		t.Fatalf("renderTowingText: %v", err)
	}
	checkGolden(t, "towing.txt", buf.String())
}

// TestGoldenTowingJSON pins the §6.1 envelope of the same result.
func TestGoldenTowingJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTowingEnvelope(&buf, sampleTowingResult()); err != nil {
		t.Fatalf("renderTowingEnvelope: %v", err)
	}
	checkGolden(t, "towing.json", buf.String())
}

// TestGoldenTowingJSONL pins the one-envelope-per-line contract (CORE-01):
// the single data item of the answer.
func TestGoldenTowingJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderTowingJSONL(&buf, sampleTowingResult()); err != nil {
		t.Fatalf("renderTowingJSONL: %v", err)
	}
	checkGolden(t, "towing.jsonl", buf.String())
}

// TestTowingValidatesAgainstItsSchema: the rendered data item validates
// against schemas/towing.json (P-09).
func TestTowingValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "towing.json"))
	if err != nil {
		t.Fatalf("reading schemas/towing.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/towing.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/towing.json", doc)
	sch, err := compiler.Compile("schemas/towing.json")
	if err != nil {
		t.Fatalf("compiling schemas/towing.json: %v", err)
	}
	var buf bytes.Buffer
	if err := renderTowingEnvelope(&buf, sampleTowingResult()); err != nil {
		t.Fatalf("renderTowingEnvelope: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("the envelope carries %d items, want 1 (the trámite item)", len(envelope.Data))
	}
	item, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
	if err != nil {
		t.Fatalf("parsing the data item: %v", err)
	}
	if err := sch.Validate(item); err != nil {
		t.Errorf("the data item does not validate against schemas/towing.json: %v", err)
	}
}

// TestTowingFlagsRegistered: the row is a real body, not the
// not-implemented stub of the registration table, and the alias answers.
func TestTowingFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "towing")
	if cmd == nil {
		t.Fatal("the towing command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the towing row is still marked not-implemented")
	}
	if findByInvocation(New("0.1.0"), "grua") == nil {
		t.Error("the grua alias does not resolve")
	}
}

// towingCaptureServer serves the committed capture the way the portal
// serves it. The host is 127.0.0.1, the only host a test may touch
// (AGENTS.md §5.1).
func towingCaptureServer(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "grua", "retirada-deposito-mal-estacionado.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// isolatedStore points the local base and the config of the process at
// temp dirs, so no test touches the real store of the machine (AGENTS.md
// §2: the tests inject adapters or set XDG to a temp dir).
func isolatedStore(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

// TestTowingEndToEndServesTheCapture: over the real capture, with an empty
// local index, the answer carries the published sheet and the notice that
// says the depot is not in the index (L4), and the meta names the source
// and the sheet (P-05).
func TestTowingEndToEndServesTheCapture(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_GRUA", towingCaptureServer(t))
	stdout, stderr, code := runMain("towing", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Kind      string                     `json:"kind"`
			Where     string                     `json:"where"`
			Fees      []struct{ Heading string } `json:"fees"`
			Depot     json.RawMessage            `json:"depot"`
			Ordinance string                     `json:"ordinance"`
		} `json:"data"`
		Meta struct {
			Source      string `json:"source"`
			SourceURL   string `json:"source_url"`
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
	if len(envelope.Data) != 1 {
		t.Fatalf("data carries %d items, want 1", len(envelope.Data))
	}
	item := envelope.Data[0]
	if item.Kind != "tramite" {
		t.Errorf("item kind %q, want tramite", item.Kind)
	}
	if !strings.Contains(item.Where, "Depósito Municipal de Vehículos de la calle Metalurgias s/n") {
		t.Errorf("where %q, want the published address sentence", item.Where)
	}
	if len(item.Fees) != 2 {
		t.Errorf("fees %d groups, want 2", len(item.Fees))
	}
	if string(item.Depot) != "null" {
		t.Errorf("the index is empty: depot must be null, not an invented schedule (L4), got %s", string(item.Depot))
	}
	if envelope.Meta.Source != "SRC-GRUA" {
		t.Errorf("meta source %q, want SRC-GRUA", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.SourceURL, "tramites/retirada-del-deposito") {
		t.Errorf("meta source_url %q, want the sheet (P-05)", envelope.Meta.SourceURL)
	}
	if !strings.Contains(envelope.Meta.Notice, "no tiene todavía la ficha del depósito municipal") {
		t.Errorf("notice %q does not say the depot is not in the index", envelope.Meta.Notice)
	}
	if !strings.Contains(envelope.Meta.Notice, "ordenanza fiscal") {
		t.Errorf("notice %q does not name the fiscal ordinance", envelope.Meta.Notice)
	}
}

// TestTowingAliasEqualsRow: `alicante grua` and `alicante towing` print
// the same thing, byte for byte (D-01).
func TestTowingAliasEqualsRow(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_GRUA", towingCaptureServer(t))
	aliasOut, aliasErr, aliasCode := runMain("grua")
	rowOut, rowErr, rowCode := runMain("towing")
	if aliasCode != 0 || rowCode != 0 {
		t.Fatalf("exit codes alias=%d row=%d, stderr %q %q", aliasCode, rowCode, aliasErr, rowErr)
	}
	if aliasOut != rowOut {
		t.Errorf("the alias and the row disagree:\n--- alias ---\n%s\n--- row ---\n%s", aliasOut, rowOut)
	}
}

// TestTowingRefusesArgumentsAndFilters: the row is a single answer, so a
// positional argument and the listing flags are refusals with exit 2,
// never silent no-ops (§5.2); nothing reaches stdout.
func TestTowingRefusesArgumentsAndFilters(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_GRUA", towingCaptureServer(t))
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"towing", "matricula"}, "no lleva argumentos"},
		{[]string{"towing", "--grep", "metalurgias"}, "--grep"},
		{[]string{"towing", "--limit", "5"}, "--limit"},
		{[]string{"towing", "--since", "2026-12-01"}, "--since"},
		{[]string{"towing", "--until", "2026-12-31"}, "--until"},
	} {
		stdout, stderr, code := runMain(tc.args...)
		if code != 2 {
			t.Errorf("alicante %v: exit code %d, want 2", tc.args, code)
		}
		if stdout != "" {
			t.Errorf("alicante %v: a refusal left %q on stdout", tc.args, stdout)
		}
		if !strings.Contains(stderr, tc.want) {
			t.Errorf("alicante %v: stderr %q does not say %q", tc.args, stderr, tc.want)
		}
	}
}

// TestTowingJSONAndJSONLAreExclusive: --json and --jsonl together are a
// usage error, exit 2 (§5.2).
func TestTowingJSONAndJSONLAreExclusive(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_GRUA", towingCaptureServer(t))
	stdout, stderr, code := runMain("towing", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("exit code %d, want 2, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not say the options are exclusive", stdout)
	}
}

// TestTowingOfflineWithoutCacheFails: the source has no persistent cache,
// so --offline in a fresh process answers the source_unavailable envelope,
// exit 6, with the message that says what is missing (§5.2).
func TestTowingOfflineWithoutCacheFails(t *testing.T) {
	withFixedClock(t)
	isolatedStore(t)
	t.Setenv("ALICANTE_BASE_URL_GRUA", towingCaptureServer(t))
	stdout, stderr, code := runMain("towing", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "El modo sin red no tiene datos de la ficha de la retirada en caché.") {
		t.Errorf("stderr %q does not say what --offline is missing", stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}

	stdout, _, code = runMain("towing", "--offline", "--json")
	if code != 6 {
		t.Fatalf("json offline: exit code %d, want 6", code)
	}
	var envelope struct {
		Error struct {
			Type     string `json:"type"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout %q is not an error envelope: %v", stdout, err)
	}
	if envelope.Error.Type != "source_unavailable" || envelope.Error.ExitCode != 6 {
		t.Errorf("error envelope %v, want source_unavailable/6", envelope.Error)
	}
}
