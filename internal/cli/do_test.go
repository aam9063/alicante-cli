package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// tramitarGoldenTime is the fetch moment the do goldens pin, so the envelope
// never depends on the clock (the way the access goldens fix theirs).
var tramitarGoldenTime = time.Date(2026, 12, 16, 9, 0, 0, 0, time.FixedZone("CET", 3600))

// tramitarSampleRules are the ten safeguards of ARRANQUE §5.5, copied only
// for the schema-validation test (the layer rule forbids internal/cli from
// importing internal/tramitar, AGENTS §5.1). The verbatim pin against the
// runtime values lives in internal/app/tramitar_test.go
// (TestTramitarPlanRulesAreTheSafeguardsVerbatim); any drift shows up there,
// not here.
var tramitarSampleRules = []string{
	"1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.",
	"2. Nunca se escribe en campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN, aunque el agente lo pida (se detectan por tipo, nombre, etiqueta y autocomplete).",
	"3. Nunca se pulsan botones de firma (Firmar, AutoFirma, Cl@ve Firma, Sign).",
	"4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen --confirm. Sin él: código 2 confirmation_required y una captura de lo que se va a presentar para enseñarla.",
	"5. Adjuntar archivos lo hace la persona en la ventana.",
	"6. Fuera de los dominios de la sede del trámite, la sesión pasa a outside y no hace nada más.",
	"7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero 0600 que close borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.",
	"8. Los campos del formulario no están escritos a mano: se leen en vivo (etiqueta, tipo, opciones, obligatorio), porque detrás de Cl@ve no se puede mirar sin identificarse y las sedes cambian.",
	"9. Una acción por comando, sin bucles ni reintentos de clic. Si un clic no cambia la página, se dice y se para.",
	"10. Sin navegador disponible: código 6 browser_unavailable y el handoff, que siempre funciona.",
}

// sampleDoListResult builds the real-catalog answer the goldens pin: the
// three trámites walked for real (the two of Deportes on 2026-12-18 and the
// certificado de empadronamiento on 2026-12-21), in deterministic order by
// id and without the empty-catalogue notice.
func sampleDoListResult() app.TramitarListResult {
	meta := output.Meta{
		Source:      "tramitar",
		SourceURL:   "local://alicante-cli/tramitar",
		RetrievedAt: tramitarGoldenTime.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(tramitarGoldenTime.Add(30 * time.Second))
	return app.TramitarListResult{Entries: sampleRealDoEntries(), Meta: meta}
}

// sampleRealDoEntries are the three entries the real catalog serves.
func sampleRealDoEntries() []app.TramitarEntry {
	summaryActividades := "Inscripción en una actividad o curso de la Concejalía de Deportes con plazas libres desde la plataforma, con identificación de la persona; el trámite no queda registrado hasta pagar."
	summaryReserva := "Reserva de una pista o instalación deportiva municipal (pádel, vóley playa y demás) desde la plataforma de Deportes, con identificación de la persona; el trámite no queda registrado hasta pagar."
	summaryEmpadronamiento := "Certificado de empadronamiento (individual, individual histórico o colectivo por nombre o por número) en el tramitador del Ayuntamiento, con identificación de la persona y firma con sello de órgano; el justificante se descarga en PDF."
	return []app.TramitarEntry{
		{
			ID:                    "deportes-inscripcion-actividades",
			Name:                  "Inscripción en actividades deportivas municipales",
			Summary:               &summaryActividades,
			StartURL:              "https://w2.alicante.es/ciudadano/deportes/reservas/actividades/",
			SedeDomains:           []string{"w2.alicante.es"},
			IdentificationDomains: []string{},
			NeedsSignature:        false,
			DataToPrepare: []string{
				"identificarse (certificado o usuario y clave)",
				"elegir una actividad con plazas libres",
				"revisar periodo, horario y tarifa",
				"tener a mano el importe",
			},
			ExpectedButtons: []string{"Iniciar la inscripción", "Pagar"},
		},
		{
			ID:                    "deportes-reserva-instalaciones",
			Name:                  "Reserva de instalaciones deportivas municipales",
			Summary:               &summaryReserva,
			StartURL:              "https://w2.alicante.es/ciudadano/deportes/reservas/instalaciones/",
			SedeDomains:           []string{"w2.alicante.es"},
			IdentificationDomains: []string{},
			NeedsSignature:        false,
			DataToPrepare: []string{
				"identificarse (certificado o usuario y clave)",
				"elegir fecha, instalación y horario disponibles",
				"tener a mano el importe a pagar",
			},
			ExpectedButtons: []string{"Continuar >>", "Reservar >>", "Pagar"},
		},
		{
			ID:                    "empadronamiento",
			Name:                  "Certificado de empadronamiento",
			Summary:               &summaryEmpadronamiento,
			StartURL:              "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true",
			SedeDomains:           []string{"bpm.alicante.es"},
			IdentificationDomains: []string{},
			NeedsSignature:        true,
			DataToPrepare: []string{
				"identificarse (certificado digital o Cl@ve)",
				"elegir el tipo de certificado: INDIVIDUAL, INDIVIDUAL HISTÓRICO, COLECTIVO NOMBRE o COLECTIVO NÚMERO",
				"los datos que pida el formulario del trámite, que se leen en vivo: el recorrido observado solo eligió INDIVIDUAL",
			},
			ExpectedButtons: []string{"Retroceder", "Cerrar", "Guardar", "Siguiente"},
		},
	}
}

// sampleDoPlanResult builds the plan of the mode asked, for the goldens of
// the three ways of §5.5 (none, agent, cli).
func sampleDoPlanResult(mode string) app.TramitarPlanResult {
	plan := app.TramitarPlan{
		ID:       "tramen-de-prueba",
		Name:     "Trámite de prueba",
		Mode:     mode,
		StartURL: "https://sede.ejemplo.es/tramite",
		IdentificationDomains: []string{
			"clave.gob.es", "fnmt.gob.es", "fnmt.es",
			"*eidas*", "*autofirma*",
			"w2.alicante.es (todo camino salvo el subárbol /ciudadano/deportes/, que solo es sede si el trámite declara w2.alicante.es)",
			"loopback (localhost, 127.0.0.1, ::1) solo con una ruta que nombra AutoFirma (afirma)",
			"id.ejemplo.es",
		},
		SedeDomains:   []string{"sede.ejemplo.es"},
		DataToPrepare: []string{"el DNI de la persona", "el recibo de domicilio"},
		Rules:         append([]string{}, tramitarSampleRules...),
	}
	switch mode {
	case "none":
		plan.Handoff = &sampleHandoff
		plan.Steps = []string{}
	case "agent":
		plan.Steps = []string{
			"1. Abre tu propio navegador en la URL de inicio del trámite.",
			"2. Identifícate tú con Cl@ve o certificado: en los dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.",
		}
	case "cli":
		plan.Steps = []string{
			"1. start: el CLI abre la sesión del navegador y carga la URL de inicio del trámite.",
			"2. status: el CLI consulta la fase de la sesión cada 20-30 s hasta form.",
		}
	}
	meta := output.Meta{
		Source:      "tramitar",
		SourceURL:   "local://alicante-cli/tramitar",
		RetrievedAt: tramitarGoldenTime.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(tramitarGoldenTime.Add(30 * time.Second))
	return app.TramitarPlanResult{Plan: plan, Meta: meta}
}

// sampleHandoff is the handoff of §6.4 the none golden pins.
var sampleHandoff = output.NewHandoff(
	"https://sede.ejemplo.es/tramite",
	"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
	[]string{output.MethodClave, output.MethodCertificate},
	output.LevelHigh,
	output.ClaveUnknown,
)

// TestGoldenDoListText pins the readable render of the empty catalog: the
// header with the count, the honest notice and the footer.
func TestGoldenDoListText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDoListText(&buf, sampleDoListResult()); err != nil {
		t.Fatalf("renderDoListText: %v", err)
	}
	checkGolden(t, "do-list.txt", buf.String())
}

// TestGoldenDoListJSON pins the §6.1 envelope of the empty list: data [] with
// the notice in meta.
func TestGoldenDoListJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDoListEnvelope(&buf, sampleDoListResult()); err != nil {
		t.Fatalf("renderDoListEnvelope: %v", err)
	}
	checkGolden(t, "do-list.json", buf.String())
}

// TestGoldenDoListJSONL pins the --jsonl line of the same answer.
func TestGoldenDoListJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDoListJSONL(&buf, sampleDoListResult()); err != nil {
		t.Fatalf("renderDoListJSONL: %v", err)
	}
	checkGolden(t, "do-list.jsonl", buf.String())
}

// TestSampleRealDoEntriesMatchTheRealCatalog: the hand-written sample the
// do-list goldens are generated from is exactly what the real catalog serves
// (three walked trámites), so the goldens cannot drift from the registry.
func TestSampleRealDoEntriesMatchTheRealCatalog(t *testing.T) {
	a := app.New("0.1.0-test", app.WithClock(func() time.Time { return tramitarGoldenTime }))
	res, err := a.TramitarList(context.Background())
	if err != nil {
		t.Fatalf("TramitarList: %v", err)
	}
	if !reflect.DeepEqual(res.Entries, sampleRealDoEntries()) {
		t.Errorf("the golden sample drifted from the real catalog. catalog: %+v · sample: %+v",
			res.Entries, sampleRealDoEntries())
	}
}

// TestGoldenDoPlanText pins the readable render of the three modes of §5.5.
func TestGoldenDoPlanText(t *testing.T) {
	for _, mode := range []string{"none", "agent", "cli"} {
		var buf bytes.Buffer
		if err := renderDoPlanText(&buf, sampleDoPlanResult(mode)); err != nil {
			t.Fatalf("renderDoPlanText(%s): %v", mode, err)
		}
		if strings.Contains(buf.String(), "`") {
			t.Errorf("the text render of %s carries markdown backticks", mode)
		}
		checkGolden(t, "do-plan-"+mode+".txt", buf.String())
	}
}

// TestGoldenDoPlanJSON pins the §6.1 envelope of the agent plan.
func TestGoldenDoPlanJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDoPlanEnvelope(&buf, sampleDoPlanResult("agent")); err != nil {
		t.Fatalf("renderDoPlanEnvelope: %v", err)
	}
	checkGolden(t, "do-plan.json", buf.String())
}

// TestGoldenDoPlanJSONL pins the --jsonl line of the same plan.
func TestGoldenDoPlanJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDoPlanJSONL(&buf, sampleDoPlanResult("agent")); err != nil {
		t.Fatalf("renderDoPlanJSONL: %v", err)
	}
	checkGolden(t, "do-plan.jsonl", buf.String())
}

// TestDoHasABody: the do row answers instead of the not-implemented hole and
// its Spanish alias reaches the same body.
func TestDoHasABody(t *testing.T) {
	for _, name := range []string{"do", "tramitar"} {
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

// withEmptyTramitarCatalogApp swaps newApp for one with an injected empty
// catalog, so the CLI tests of the empty-catalogue case do not depend on the
// real registry.
func withEmptyTramitarCatalogApp(t *testing.T) {
	t.Helper()
	previous := newApp
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithEmptyTramitarCatalog())...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestDoListEndToEndEmptyCatalog: procedures do list and tramitar lista with
// an injected empty catalog answer the honest empty list, text and JSON, and
// exit 0.
func TestDoListEndToEndEmptyCatalog(t *testing.T) {
	withEmptyTramitarCatalogApp(t)
	stdout, _, code := runMain("procedures", "do", "list", "--json")
	if code != 0 {
		t.Fatalf("procedures do list --json: exit code %d, want 0", code)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 0 {
		t.Errorf("the empty catalog answered %d entries", len(envelope.Data))
	}
	if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "recorrerlo de verdad") {
		t.Errorf("the empty list carries no honest notice: %v", envelope.Meta.Notice)
	}
	// The Spanish alias reaches the same body.
	stdout, _, code = runMain("tramitar", "lista")
	if code != 0 {
		t.Fatalf("tramitar lista: exit code %d, want 0", code)
	}
	if !strings.Contains(stdout, "Ningún trámite está en el catálogo todavía") {
		t.Errorf("the alias does not print the honest notice: %q", stdout)
	}
}

// TestDoListEndToEndRealCatalog: the real catalog serves the three trámites
// walked for real (the two of Deportes on 2026-12-18 and the certificado de
// empadronamiento on 2026-12-21), text and JSON, with no empty notice.
func TestDoListEndToEndRealCatalog(t *testing.T) {
	stdout, stderr, code := runMain("procedures", "do", "list", "--json")
	if code != 0 {
		t.Fatalf("procedures do list --json: exit code %d, want 0\nstderr: %s", code, stderr)
	}
	var envelope struct {
		Data []struct {
			ID       string `json:"id"`
			StartURL string `json:"start_url"`
		} `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	want := []string{"deportes-inscripcion-actividades", "deportes-reserva-instalaciones", "empadronamiento"}
	if len(envelope.Data) != len(want) {
		t.Fatalf("the real catalog answered %d entries, want %d", len(envelope.Data), len(want))
	}
	wantStart := map[string]string{
		"deportes-inscripcion-actividades": "https://w2.alicante.es/ciudadano/deportes/reservas/",
		"deportes-reserva-instalaciones":   "https://w2.alicante.es/ciudadano/deportes/reservas/",
		"empadronamiento":                  "https://bpm.alicante.es/OAC/TramitadorExt.jsp",
	}
	for i, id := range want {
		if envelope.Data[i].ID != id {
			t.Errorf("entry %d = %q, want %q", i, envelope.Data[i].ID, id)
		}
		if !strings.HasPrefix(envelope.Data[i].StartURL, wantStart[id]) {
			t.Errorf("entry %s start URL = %q, want the prefix %q", id, envelope.Data[i].StartURL, wantStart[id])
		}
	}
	if envelope.Meta.Notice != nil {
		t.Errorf("the real catalog carries the empty notice: %q", *envelope.Meta.Notice)
	}
	stdout, _, code = runMain("tramitar", "lista")
	if code != 0 {
		t.Fatalf("tramitar lista: exit code %d, want 0", code)
	}
	for _, want := range []string{"deportes-reserva-instalaciones", "deportes-inscripcion-actividades", "empadronamiento"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("tramitar lista does not name %q: %q", want, stdout)
		}
	}
}

// TestDoPlanOfRealCatalogEndToEnd: plan of a real id in mode none answers the
// §6.4 handoff with the StartURL and the two methods.
func TestDoPlanOfRealCatalogEndToEnd(t *testing.T) {
	stdout, stderr, code := runMain("procedures", "do", "plan", "deportes-reserva-instalaciones", "--browser", "none", "--json")
	if code != 0 {
		t.Fatalf("plan of a real id: exit code %d, want 0\nstderr: %s", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Handoff *struct {
				URL     string   `json:"url"`
				Methods []string `json:"methods"`
			} `json:"handoff"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].Handoff == nil {
		t.Fatalf("the plan carries no handoff: %s", stdout)
	}
	h := envelope.Data[0].Handoff
	if h.URL != "https://w2.alicante.es/ciudadano/deportes/reservas/instalaciones/" {
		t.Errorf("handoff url = %q", h.URL)
	}
	if len(h.Methods) != 2 || h.Methods[0] != "clave" || h.Methods[1] != "certificate" {
		t.Errorf("handoff methods = %v, want [clave certificate]", h.Methods)
	}
}

// TestDoPlanUnknownIDExitCodeFour: an id of an injected empty catalog answers
// not_found, exit 4, in JSON with the honest message.
func TestDoPlanUnknownIDExitCodeFour(t *testing.T) {
	withEmptyTramitarCatalogApp(t)
	stdout, stderr, code := runMain("procedures", "do", "plan", "empadronamiento", "--browser", "cli", "--json")
	if code != 4 {
		t.Fatalf("plan of an unknown id: exit code %d, want 4\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	var body struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &body); err != nil {
		t.Fatalf("stdout is not an error envelope: %v\n%s", err, stdout)
	}
	if body.Error.Type != "not_found" {
		t.Errorf("error type = %q, want not_found", body.Error.Type)
	}
	if !strings.Contains(body.Error.Message, "recorrerlo de verdad") {
		t.Errorf("the message does not say the walkthrough rule: %q", body.Error.Message)
	}
}

// TestDoPlanInvalidBrowserExitCodeTwo: an invalid --browser is a usage error,
// exit 2, and the message names the four valid values.
func TestDoPlanInvalidBrowserExitCodeTwo(t *testing.T) {
	stdout, stderr, code := runMain("procedures", "do", "plan", "tramen-de-prueba", "--browser", "nope")
	if code != 2 {
		t.Fatalf("plan with an invalid --browser: exit code %d, want 2\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "none") {
		t.Errorf("the message does not name the valid values: %q", stderr)
	}
	// In JSON the same answer is the §6.3 envelope on stdout.
	stdout, _, code = runMain("tramitar", "plan", "x", "--browser", "nope", "--json")
	if code != 2 {
		t.Fatalf("tramitar plan --json with an invalid --browser: exit code %d, want 2", code)
	}
	var body struct {
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &body); err != nil {
		t.Fatalf("stdout is not an error envelope: %v\n%s", err, stdout)
	}
	if body.Error.Type != string(errs.TypeUsage) {
		t.Errorf("error type = %q, want usage", body.Error.Type)
	}
}

// TestDoListValidatesAgainstItsSchema: a rendered list entry validates
// against schemas/tramitar_list.json (P-09).
func TestDoListValidatesAgainstItsSchema(t *testing.T) {
	if !doSchemaValidates(t, "tramitar_list", func() ([]byte, error) {
		var buf bytes.Buffer
		res := sampleDoListResult()
		res.Entries = []app.TramitarEntry{sampleDoEntry()}
		res.Meta = output.Meta{
			Source:      "tramitar",
			SourceURL:   "local://alicante-cli/tramitar",
			RetrievedAt: tramitarGoldenTime.Format(time.RFC3339),
			Attribution: "Ayuntamiento de Alicante",
		}.WithAge(tramitarGoldenTime.Add(30 * time.Second))
		if err := renderDoListEnvelope(&buf, res); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}) {
		return
	}
}

// sampleDoEntry is the list entry the schema test validates.
func sampleDoEntry() app.TramitarEntry {
	summary := "Un trámite ficticio para los tests, nunca registrado."
	return app.TramitarEntry{
		ID:                    "tramen-de-prueba",
		Name:                  "Trámite de prueba",
		Summary:               &summary,
		StartURL:              "https://sede.ejemplo.es/tramite",
		SedeDomains:           []string{"sede.ejemplo.es"},
		IdentificationDomains: []string{"id.ejemplo.es"},
		NeedsSignature:        true,
		DataToPrepare:         []string{"el DNI de la persona"},
		ExpectedButtons:       []string{"Enviar"},
	}
}

// TestDoPlanValidatesAgainstItsSchema: a rendered plan validates against
// schemas/tramitar_plan.json (P-09), for the three modes.
func TestDoPlanValidatesAgainstItsSchema(t *testing.T) {
	for _, mode := range []string{"none", "agent", "cli"} {
		mode := mode
		if !doSchemaValidates(t, "tramitar_plan", func() ([]byte, error) {
			var buf bytes.Buffer
			if err := renderDoPlanEnvelope(&buf, sampleDoPlanResult(mode)); err != nil {
				return nil, err
			}
			return buf.Bytes(), nil
		}) {
			t.Fatalf("the %s plan does not validate", mode)
		}
	}
}

// doSchemaValidates compiles schemas/<name>.json and validates the first data
// item of the rendered envelope; it reports the failure itself.
func doSchemaValidates(t *testing.T, name string, render func() ([]byte, error)) bool {
	t.Helper()
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", name+".json"))
	if err != nil {
		t.Fatalf("reading schemas/%s.json: %v", name, err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/%s.json: %v", name, err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/"+name+".json", doc)
	sch, err := compiler.Compile("schemas/" + name + ".json")
	if err != nil {
		t.Fatalf("compiling schemas/%s.json: %v", name, err)
	}
	out, err := render()
	if err != nil {
		t.Fatalf("rendering: %v", err)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(out, &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	item, err := jsonschema.UnmarshalJSON(bytes.NewReader(envelope.Data[0]))
	if err != nil {
		t.Fatalf("parsing the data item: %v", err)
	}
	if err := sch.Validate(item); err != nil {
		t.Errorf("the answer does not validate against schemas/%s.json: %v", name, err)
		return false
	}
	return true
}
