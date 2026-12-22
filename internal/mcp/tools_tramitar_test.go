package mcp

// The tests of the tramitar tools (MCP-04): the six tools exist only with
// --allow-tramitar, they answer with the JSON contract of the CLI row
// (§6.1 on success, §6.3 on a typed error) and tramitar_click elicits the
// person's confirmation through the multi-round-trip elicitation of the
// protocol (SEP-2322) — never a confirm argument of the agent.
//
// Two levels, because internal/mcp cannot import internal/tramitar or its
// catalog (archtest): with the real catalog the stdio calls prove the plan
// and the honest start of a real entry, and an injected empty catalog keeps
// the not_found (4) answers of the empty case covered.
// The session flows use a handcrafted record in a temporary sessions dir
// (the store format the use cases read; if it moves, these tests say so
// loudly) and a test-double driver that answers the typed rejections of
// §6.3 by its own labels — the real policy that decides them is pinned in
// internal/tramitar, and the driver+policy integration in internal/app
// (TRAMITA-04). Here the point is what the MCP layer does around the use
// cases: delegate, render the envelope, and carry the elicitation. No
// Chrome, no network, nothing of the owner's data dir.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeTramitarDriver is the test-double driver of these tests: one page of
// a fake sede, whose rejections are the typed errors of §6.3 decided by its
// own labels (see the file comment for where the real policy is pinned).
type fakeTramitarDriver struct {
	url     string
	fields  []app.TramitarField
	buttons []app.TramitarButton

	// nextURL is where the next click navigates; empty means the click does
	// not change the page.
	nextURL string

	filled map[string]string
	clicks []string

	closed bool
}

// signatureLabels and presentingLabels are the labels the double judges
// like the policy does; the policy itself is pinned in internal/tramitar
// and its integration with the driver in internal/app (TRAMITA-04).
var signatureLabels = map[string]bool{
	"Firmar": true, "AutoFirma": true, "Cl@ve Firma": true, "Sign": true,
	"Firmar y presentar": true,
}

var presentingLabels = map[string]bool{
	"Presentar solicitud": true, "Enviar": true,
	// A label with an apostrophe (JD-A-002): presenting like its plain form.
	"Presentar d'acte final": true,
}

func (d *fakeTramitarDriver) alive() error {
	if d.closed {
		return errs.New(errs.TypeBrowserUnavailable,
			"La sesión de tramitar ya está cerrada: ábrela de nuevo o usa el handoff.")
	}
	return nil
}

func (d *fakeTramitarDriver) Navigate(rawURL string) error {
	if err := d.alive(); err != nil {
		return err
	}
	d.url = rawURL
	return nil
}

func (d *fakeTramitarDriver) CurrentURL() (string, error) {
	if err := d.alive(); err != nil {
		return "", err
	}
	return d.url, nil
}

// Phase answers a sede phase without the policy: form when there are
// fields, page otherwise. The identification and outside verdicts belong to
// the policy, and the app tests pin them.
func (d *fakeTramitarDriver) Phase() (string, error) {
	if err := d.alive(); err != nil {
		return "", err
	}
	if len(d.fields) > 0 {
		return "form", nil
	}
	return "page", nil
}

func (d *fakeTramitarDriver) Fields() ([]app.TramitarField, error) {
	if err := d.alive(); err != nil {
		return nil, err
	}
	return append([]app.TramitarField{}, d.fields...), nil
}

func (d *fakeTramitarDriver) Buttons() ([]app.TramitarButton, error) {
	if err := d.alive(); err != nil {
		return nil, err
	}
	return append([]app.TramitarButton{}, d.buttons...), nil
}

func (d *fakeTramitarDriver) Fill(ref string, value string) error {
	if err := d.alive(); err != nil {
		return err
	}
	var live *app.TramitarField
	for i := range d.fields {
		if d.fields[i].Ref == ref {
			live = &d.fields[i]
			break
		}
	}
	if live == nil {
		return errs.New(errs.TypeNotFound,
			"No hay ningún campo con ese ref en la página: lee los campos de nuevo con la sesión y usa su ref.")
	}
	if strings.EqualFold(live.Type, "password") {
		return errs.Newf(errs.TypeForbiddenField,
			"El campo «%s» no se puede rellenar: los campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN los escribe la persona en la ventana.", live.Label)
	}
	if d.filled == nil {
		d.filled = map[string]string{}
	}
	d.filled[ref] = value
	return nil
}

func (d *fakeTramitarDriver) Click(label string, confirm bool) (bool, error) {
	if err := d.alive(); err != nil {
		return false, err
	}
	if signatureLabels[strings.TrimSpace(label)] {
		return false, errs.Newf(errs.TypeSignatureButton,
			"El botón «%s» es de firma: no lo pulsa el CLI nunca; firma tú en la ventana.", strings.TrimSpace(label))
	}
	if presentingLabels[strings.TrimSpace(label)] && !confirm {
		return false, errs.Newf(errs.TypeConfirmationRequired,
			"El botón «%s» presenta el trámite: sin --confirm no se pulsa. Revisa la captura de lo que se va a presentar y repite con --confirm.", strings.TrimSpace(label))
	}
	found := false
	for _, b := range d.buttons {
		if strings.EqualFold(strings.TrimSpace(b.Label), strings.TrimSpace(label)) {
			found = true
			break
		}
	}
	if !found {
		return false, errs.Newf(errs.TypeNotFound,
			"No hay ningún botón «%s» visible en la página: lee los botones de nuevo con la sesión.", strings.TrimSpace(label))
	}
	d.clicks = append(d.clicks, label)
	if d.nextURL != "" {
		d.url = d.nextURL
		return true, nil
	}
	return false, nil
}

func (d *fakeTramitarDriver) Shot(path string) error {
	if err := d.alive(); err != nil {
		return err
	}
	return os.WriteFile(path, []byte("png-de-prueba"), 0o600)
}

func (d *fakeTramitarDriver) LiveURL() (string, bool)       { return "", false }
func (d *fakeTramitarDriver) ConnectionURL() (string, bool) { return "", false }
func (d *fakeTramitarDriver) TargetID() (string, bool)      { return "", false }
func (d *fakeTramitarDriver) Disconnect() error             { return nil }
func (d *fakeTramitarDriver) Terminate() error {
	d.closed = true
	return nil
}

// tramitarTestEnv points the data dir of the process at a temporary one
// for the duration of one test: no test of this file may resolve the real
// data dir of the owner, which the use cases read when no sessions dir is
// injected (XDG_DATA_HOME honoured by config.ResolvePaths). Every test of
// this file calls it first, before any use case runs.
func tramitarTestEnv(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
}

// tramitarFixture is one test world: temporary sessions dir, fake driver
// and a fixed clock. Most session tests handcraft the session with
// makeSession; the catalog is the real one (the two Deportes entries walked
// on 2026-12-18 and the certificado de empadronamiento walked on 2026-12-21),
// and a fake catalog would need internal/tramitar/catalog, off limits here.
type tramitarFixture struct {
	dir    string
	clock  time.Time
	driver *fakeTramitarDriver
	app    *app.App
}

func newTramitarFixture(t *testing.T) *tramitarFixture {
	t.Helper()
	f := &tramitarFixture{
		dir:    t.TempDir(),
		clock:  time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
		driver: &fakeTramitarDriver{url: "https://sede.ejemplo.es/tramite"},
	}
	f.app = app.New("0.1.0-test",
		app.WithTramitarCDPEnv(func() string { return "" }),
		app.WithClock(func() time.Time { return f.clock }),
		app.WithTramitarSessionsDir(f.dir),
		app.WithTramitarBrowserFactory(func(_ app.TramitarDriverOptions) (app.TramitarDriver, error) {
			return f.driver, nil
		}))
	return f
}

// makeSession handcrafts one session the store can load: the record and the
// connection file, with the shapes the use cases read.
func (f *tramitarFixture) makeSession(t *testing.T, id string) {
	t.Helper()
	dir := filepath.Join(f.dir, id)
	if err := os.MkdirAll(filepath.Join(dir, "capturas"), 0o700); err != nil {
		t.Fatalf("creating the session dir: %v", err)
	}
	record := fmt.Sprintf(`{"id":%q,"tramite_id":"tramen-de-prueba","tramite_name":"Trámite de prueba","provider":"local","created_at":%q,"expires_at":%q,"ttl_minutes":20,"phase":"form","sede_domains":["sede.ejemplo.es"]}`,
		id, f.clock.Format(time.RFC3339), f.clock.Add(20*time.Minute).Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(dir, "sesion.json"), []byte(record), 0o600); err != nil {
		t.Fatalf("writing the record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "conexion"), []byte("ws://127.0.0.1:9222/devtools/browser/fake-id-12345\n"), 0o600); err != nil {
		t.Fatalf("writing the connection file: %v", err)
	}
}

// tramitarServerOverPipes serves the registry over pipes the way the CLI
// runs it, with the client options the test needs (an elicitation handler
// when the client supports elicitation), and answers the client session.
func tramitarServerOverPipes(t *testing.T, a *app.App, clientOpts *mcp.ClientOptions, opts ...Option) *mcp.ClientSession {
	t.Helper()
	r, err := NewRegistry(a, opts...)
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		_ = inW.Close()
		_ = inR.Close()
		_ = outW.Close()
		_ = outR.Close()
	})
	go func() { _ = Run(ctx, r, "test", inR, outW, io.Discard) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "probe", Version: "0"}, clientOpts)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: outR, Writer: inW}, nil)
	if err != nil {
		t.Fatalf("connecting the client: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// tramitarCall calls one tool and answers its text content.
func tramitarCall(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any) string {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatalf("tools/call %s: %v", name, err)
	}
	var texts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			texts = append(texts, tc.Text)
		}
	}
	if len(texts) != 1 {
		t.Fatalf("the result of %s carries %d text contents, want exactly one", name, len(texts))
	}
	return strings.TrimSpace(texts[0])
}

// tramitarErrorEnvelope decodes the §6.3 envelope of a tool error.
func tramitarErrorEnvelope(t *testing.T, text string) (string, int, string) {
	t.Helper()
	var body struct {
		Error struct {
			Type     string `json:"type"`
			ExitCode int    `json:"exit_code"`
			Message  string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(text), &body); err != nil {
		t.Fatalf("the tool answer is not the §6.3 envelope: %v\n%s", err, text)
	}
	return body.Error.Type, body.Error.ExitCode, body.Error.Message
}

// tramitarOKEnvelope asserts the answer is a §6.1 envelope and answers it.
func tramitarOKEnvelope(t *testing.T, name, text string) map[string]any {
	t.Helper()
	var body struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &body); err != nil {
		t.Fatalf("the answer of %s is not the §6.1 envelope: %v\n%s", name, err, text)
	}
	if len(body.Data) != 1 {
		t.Fatalf("%s carries %d data items, want one\nTEXT:\n%s", name, len(body.Data), text)
	}
	return body.Data[0]
}

// tramitarAssertNoConnectionURL proves the connection URL of the browser
// never appears in any answer (safeguard 7): not the endpoint itself and
// not the port, in any shape.
func tramitarAssertNoConnectionURL(t *testing.T, text string) {
	t.Helper()
	if strings.Contains(text, "ws://") || strings.Contains(text, "9222") || strings.Contains(text, "devtools") {
		t.Errorf("the answer leaks the connection URL of the browser:\n%s", text)
	}
}

// unknownSession is a well-formed id that names no session.
const unknownSession = "00000000000000000000000000000000"

// fixtureSession is the id of the handcrafted session of the fixture.
const fixtureSession = "abcdef0123456789abcdef0123456789"

// TestTramitarPlanOfARealIDAnswersThePlan: with the real catalog, the plan
// tool answers the §6.4 handoff of one of the two walked Deportes entries.
func TestTramitarPlanOfARealIDAnswersThePlan(t *testing.T) {
	tramitarTestEnv(t)
	session := tramitarServerOverPipes(t, app.New("test"), nil, WithAllowTramitar(true))
	text := tramitarCall(t, session, "tramitar_plan", map[string]any{"id": "deportes-reserva-instalaciones", "browser": "none"})
	plan := tramitarOKEnvelope(t, "tramitar_plan", text)
	if plan["id"] != "deportes-reserva-instalaciones" {
		t.Errorf("plan id = %v, want the real entry", plan["id"])
	}
	handoff, _ := plan["handoff"].(map[string]any)
	if handoff == nil || handoff["url"] != "https://w2.alicante.es/ciudadano/deportes/reservas/instalaciones/" {
		t.Errorf("plan handoff = %v, want the StartURL", plan["handoff"])
	}
	rules, _ := plan["rules"].([]any)
	if len(rules) != 10 {
		t.Errorf("plan carries %d rules, want the ten safeguards", len(rules))
	}
}

// TestTramitarStartOfARealIDStartsWithTheCatalogEntry: with the real catalog
// and an injected driver, start opens the session of the real entry on its
// deep link.
func TestTramitarStartOfARealIDStartsWithTheCatalogEntry(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))
	text := tramitarCall(t, session, "tramitar_start", map[string]any{"id": "deportes-reserva-instalaciones"})
	started := tramitarOKEnvelope(t, "tramitar_start", text)
	if started["tramite_id"] != "deportes-reserva-instalaciones" {
		t.Errorf("started trámite = %v, want the real entry", started["tramite_id"])
	}
	if started["tramite_name"] != "Reserva de instalaciones deportivas municipales" {
		t.Errorf("started name = %v, want the catalog name", started["tramite_name"])
	}
	if f.driver.url != "https://w2.alicante.es/ciudadano/deportes/reservas/instalaciones/" {
		t.Errorf("driver navigated to %q, want the StartURL", f.driver.url)
	}
}

// TestTramitarStartBrowserbaseIsAnHonestNoGo: the enum still accepts
// browserbase, and the answer is browser_unavailable (6) with the honest
// message of the owner's decision — no remote browser, no TRAMITA-06
// promise — and no session created.
func TestTramitarStartBrowserbaseIsAnHonestNoGo(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))
	text := tramitarCall(t, session, "tramitar_start", map[string]any{"id": "empadronamiento", "provider": "browserbase"})
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "browser_unavailable" || eCode != 6 {
		t.Errorf("error = %s/%d, want browser_unavailable/6\nTEXT:\n%s", eType, eCode, text)
	}
	lower := strings.ToLower(message)
	for _, banned := range []string{"tramita-06", "todavía", "pendiente"} {
		if strings.Contains(lower, banned) {
			t.Errorf("the MCP message still promises a pending task (%q): %q", banned, message)
		}
	}
	for _, want := range []string{"no se ofrece", "navegador remoto", "handoff"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the MCP message %q does not say %q", message, want)
		}
	}
	if entries, _ := os.ReadDir(f.dir); len(entries) != 0 {
		t.Errorf("a rejected provider left %d entries behind", len(entries))
	}
}

// TestTramitarPlanAnswersTheEmptyCatalogHonestly: with an injected empty
// catalog, the plan tool answers not_found (4) with the honest notice of the
// walkthrough rule, as the §6.3 envelope of the CLI row (MCP-04).
func TestTramitarPlanAnswersTheEmptyCatalogHonestly(t *testing.T) {
	tramitarTestEnv(t)
	session := tramitarServerOverPipes(t, app.New("test", app.WithEmptyTramitarCatalog()), nil, WithAllowTramitar(true))
	text := tramitarCall(t, session, "tramitar_plan", map[string]any{"id": "empadronamiento"})
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "not_found" || eCode != 4 {
		t.Errorf("error = %s/%d, want not_found/4\nTEXT:\n%s", eType, eCode, text)
	}
	if !strings.Contains(message, "catálogo") {
		t.Errorf("the not_found does not say the honest notice of the empty catalog: %q", message)
	}
}

// TestTramitarStartAnswersTheEmptyCatalogHonestly: with an injected empty
// catalog, start cannot invent a session for a trámite the catalog does not
// carry (DEP-08): not_found (4).
func TestTramitarStartAnswersTheEmptyCatalogHonestly(t *testing.T) {
	tramitarTestEnv(t)
	a := app.New("test",
		app.WithEmptyTramitarCatalog(),
		app.WithTramitarCDPEnv(func() string { return "" }))
	session := tramitarServerOverPipes(t, a, nil, WithAllowTramitar(true))
	text := tramitarCall(t, session, "tramitar_start", map[string]any{"id": "tramen-de-prueba"})
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "not_found" || eCode != 4 {
		t.Errorf("error = %s/%d, want not_found/4\nTEXT:\n%s", eType, eCode, text)
	}
	if !strings.Contains(message, "catálogo") {
		t.Errorf("the not_found does not say the honest notice of the empty catalog: %q", message)
	}
}

// TestTramitarStatusOfAnUnknownSessionIsNotFound: a session id that names
// no session answers not_found (4), never an invention (MCP-04).
func TestTramitarStatusOfAnUnknownSessionIsNotFound(t *testing.T) {
	tramitarTestEnv(t)
	session := tramitarServerOverPipes(t, app.New("test"), nil, WithAllowTramitar(true))
	for _, name := range []string{"tramitar_status", "tramitar_shot"} {
		text := tramitarCall(t, session, name, map[string]any{"session": unknownSession})
		eType, eCode, message := tramitarErrorEnvelope(t, text)
		if eType != "not_found" || eCode != 4 {
			t.Errorf("%s error = %s/%d, want not_found/4\nTEXT:\n%s", name, eType, eCode, text)
		}
		if message == "" {
			t.Errorf("%s: the not_found carries no Spanish message", name)
		}
	}
	text := tramitarCall(t, session, "tramitar_click", map[string]any{"session": unknownSession, "text": "Enviar"})
	eType, eCode, _ := tramitarErrorEnvelope(t, text)
	if eType != "not_found" || eCode != 4 {
		t.Errorf("tramitar_click error = %s/%d, want not_found/4\nTEXT:\n%s", eType, eCode, text)
	}
}

// TestTramitarToolsDeclareTheirAnnotations: with the flag, tools/list
// answers the six tramitar tools — the three read ones with readOnlyHint
// and the three writes with destructiveHint — while the cita writes of
// MCP-05 stay registered with their own annotations.
func TestTramitarToolsDeclareTheirAnnotations(t *testing.T) {
	tramitarTestEnv(t)
	session := tramitarServerOverPipes(t, app.New("test"), nil, WithAllowTramitar(true))
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	got := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		got[tool.Name] = tool
	}
	want := map[string]bool{
		"tramitar_plan":   true,
		"tramitar_status": true,
		"tramitar_shot":   true,
		"tramitar_start":  false,
		"tramitar_fill":   false,
		"tramitar_click":  false,
	}
	for name, readOnly := range want {
		tool, ok := got[name]
		if !ok {
			t.Errorf("tool %s is not in tools/list with --allow-tramitar", name)
			continue
		}
		delete(got, name)
		if tool.Annotations == nil {
			t.Errorf("tool %s carries no annotations", name)
			continue
		}
		if readOnly && (!tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint != nil && *tool.Annotations.DestructiveHint) {
			t.Errorf("read tool %s does not declare readOnlyHint true and not destructive", name)
		}
		if !readOnly && (tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint) {
			t.Errorf("mutating tool %s does not declare destructiveHint true (readOnlyHint %v)", name, tool.Annotations.ReadOnlyHint)
		}
	}
	for _, name := range []string{"appointments_book", "appointments_cancel"} {
		tool, ok := got[name]
		if !ok {
			t.Errorf("%s is not registered with --allow-tramitar", name)
			continue
		}
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint {
			t.Errorf("%s annotations = %+v, want destructiveHint true and readOnlyHint false", name, tool.Annotations)
		}
	}
}

// TestTramitarStatusReadsTheSessionLive: status of a handcrafted session
// answers the phase and the meaning for the person and the agent; no answer
// ever carries the connection URL of the browser (safeguard 7).
func TestTramitarStatusReadsTheSessionLive(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.fields = []app.TramitarField{{Ref: "f1", Tag: "input", Type: "text", Label: "Nombre"}}
	f.driver.buttons = []app.TramitarButton{{Label: "Continuar", Ref: "b1"}}
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_status", map[string]any{"session": fixtureSession})
	tramitarAssertNoConnectionURL(t, text)
	status := tramitarOKEnvelope(t, "tramitar_status", text)
	sess, _ := status["session"].(map[string]any)
	if sess["id"] != fixtureSession {
		t.Errorf("tramitar_status answered the session %v, want %s", sess["id"], fixtureSession)
	}
	if sess["phase"] != "form" {
		t.Errorf("phase = %v, want form (the fake page carries fields)", sess["phase"])
	}
	if status["next"] == "" || status["message_for_person"] == "" {
		t.Errorf("the status answer lost next or message_for_person:\n%s", text)
	}
	fields, _ := status["fields"].([]any)
	buttons, _ := status["buttons"].([]any)
	if len(fields) != 1 || len(buttons) != 1 {
		t.Errorf("the status answer lost the live fields (%d) or buttons (%d) of the form phase", len(fields), len(buttons))
	}
}

// TestTramitarFillWritesTheConfirmedData: fill writes the fields of data in
// the order given, matching keys by ref or label, and the values are never
// echoed back.
func TestTramitarFillWritesTheConfirmedData(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.fields = []app.TramitarField{{Ref: "f1", Tag: "input", Type: "text", Label: "Nombre"}}
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_fill", map[string]any{
		"session": fixtureSession,
		"data":    map[string]any{"Nombre": "Ana"},
	})
	action := tramitarOKEnvelope(t, "tramitar_fill", text)
	filled, _ := action["filled"].([]any)
	if len(filled) != 1 {
		t.Fatalf("tramitar_fill answered %d filled fields, want 1\nTEXT:\n%s", len(filled), text)
	}
	first, _ := filled[0].(map[string]any)
	if first["ref"] != "f1" {
		t.Errorf("the filled field answers ref %v, want f1", first["ref"])
	}
	if got := f.driver.filled["f1"]; got != "Ana" {
		t.Errorf("the driver got %q in the field, want Ana", got)
	}
	if strings.Contains(text, "Ana") {
		t.Errorf("the answer echoes the value the person gave, and it must not:\n%s", text)
	}
}

// TestTramitarFillRejectsAForbiddenField: a password field belongs to the
// person; fill answers forbidden_field (2) and writes nothing.
func TestTramitarFillRejectsAForbiddenField(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.fields = []app.TramitarField{{Ref: "f1", Tag: "input", Type: "password", Label: "Clave"}}
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_fill", map[string]any{
		"session": fixtureSession,
		"data":    map[string]any{"f1": "1234"},
	})
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "forbidden_field" || eCode != 2 {
		t.Errorf("error = %s/%d, want forbidden_field/2\nTEXT:\n%s", eType, eCode, text)
	}
	if len(f.driver.filled) != 0 {
		t.Errorf("the forbidden field was written anyway: %v", f.driver.filled)
	}
	if strings.Contains(text, "1234") {
		t.Errorf("the refusal echoes the value the agent tried to write:\n%s", text)
	}
	if message == "" {
		t.Error("the refusal carries no Spanish message")
	}
}

// TestTramitarShotSavesTheCapture: shot takes the capture into the session
// directory and answers its path.
func TestTramitarShotSavesTheCapture(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_shot", map[string]any{"session": fixtureSession})
	action := tramitarOKEnvelope(t, "tramitar_shot", text)
	shot, _ := action["shot"].(string)
	if shot == "" {
		t.Fatalf("tramitar_shot answered no capture path\nTEXT:\n%s", text)
	}
	if !strings.Contains(shot, f.dir) {
		t.Errorf("the capture %q is not inside the sessions dir of the fixture", shot)
	}
	raw, err := os.ReadFile(shot)
	if err != nil {
		t.Fatalf("reading the capture: %v", err)
	}
	if string(raw) != "png-de-prueba" {
		t.Errorf("the capture is not the one the driver wrote: %q", raw)
	}
}

// TestTramitarClickSignatureButtonIsNeverPressed: a signature button
// answers signature_button (2) and nothing is pressed — in MCP exactly as
// in the CLI (safeguard 3).
func TestTramitarClickSignatureButtonIsNeverPressed(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Firmar y presentar", Ref: "b1"}}
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_click", map[string]any{"session": fixtureSession, "text": "Firmar y presentar"})
	eType, eCode, _ := tramitarErrorEnvelope(t, text)
	if eType != "signature_button" || eCode != 2 {
		t.Errorf("error = %s/%d, want signature_button/2\nTEXT:\n%s", eType, eCode, text)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the signature button was pressed: %v", f.driver.clicks)
	}
}

// TestTramitarClickNeverAcceptsAConfirmArgument: the schema carries no
// confirm and the handler refuses it as unknown: the sí of the person is
// never an argument of the agent (S2, S7).
func TestTramitarClickNeverAcceptsAConfirmArgument(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_click", map[string]any{"session": fixtureSession, "text": "Presentar solicitud", "confirm": true})
	eType, eCode, _ := tramitarErrorEnvelope(t, text)
	if eType != "usage" || eCode != 2 {
		t.Errorf("error = %s/%d, want usage/2\nTEXT:\n%s", eType, eCode, text)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the button was pressed anyway: %v", f.driver.clicks)
	}
}

// elicitationRecord is what the in-memory client captured of one
// elicitation request.
type elicitationRecord struct {
	message string
	schema  map[string]any
}

// errElicitParams is the impossible shape of an elicitation request whose
// params are not ElicitParams: the client answers it instead of guessing.
var errElicitParams = errors.New("elicitación con parámetros inesperados")

// tramitarElicitingClient builds the client options of a client that
// supports elicitation: the handler records every request and answers with
// the action and content the test fixes.
func tramitarElicitingClient(t *testing.T, action string, content map[string]any, records *[]elicitationRecord) *mcp.ClientOptions {
	t.Helper()
	return &mcp.ClientOptions{
		ElicitationHandler: func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			params, ok := req.GetParams().(*mcp.ElicitParams)
			if !ok {
				return nil, errElicitParams
			}
			schema, _ := params.RequestedSchema.(map[string]any)
			*records = append(*records, elicitationRecord{message: params.Message, schema: schema})
			return &mcp.ElicitResult{Action: action, Content: content}, nil
		},
	}
}

// TestTramitarClickPresentingWithElicitationAccepts: a presenting button
// asks the person by elicitation with the capture of what would be
// presented; when she accepts, the button is pressed exactly once.
func TestTramitarClickPresentingWithElicitationAccepts(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	f.driver.nextURL = "https://sede.ejemplo.es/justificante"
	var records []elicitationRecord
	session := tramitarServerOverPipes(t, f.app, tramitarElicitingClient(t, "accept", map[string]any{"confirm": true}, &records), WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_click", map[string]any{"session": fixtureSession, "text": "Presentar solicitud"})
	tramitarAssertNoConnectionURL(t, text)
	action := tramitarOKEnvelope(t, "tramitar_click", text)
	if action["clicked"] != "Presentar solicitud" {
		t.Errorf("clicked = %v, want the presenting button", action["clicked"])
	}
	if action["changed"] != true {
		t.Errorf("changed = %v, want true (the fake navigated)", action["changed"])
	}
	if len(f.driver.clicks) != 1 || f.driver.clicks[0] != "Presentar solicitud" {
		t.Errorf("the driver recorded the clicks %v, want exactly one press", f.driver.clicks)
	}
	if len(records) != 1 {
		t.Fatalf("the client got %d elicitations, want exactly one", len(records))
	}
	rec := records[0]
	if !strings.Contains(rec.message, "Presentar solicitud") {
		t.Errorf("the elicitation message does not name the button: %q", rec.message)
	}
	if !strings.Contains(rec.message, "captura") {
		t.Errorf("the elicitation message does not point at the capture of what would be presented: %q", rec.message)
	}
	// The message is written by this layer, not inherited from the refusal
	// of the use case: its CLI-only clause (repeat with --confirm) is an
	// instruction this connection refuses, and an agent reading it could
	// try to pass a confirm argument. The CLI command of the person is
	// named, as the way out when she prefers the CLI, with the button text
	// quoted when it carries spaces (JD-A-R2-003): the command has to be
	// pasteable as it is.
	if strings.Contains(rec.message, "repite con --confirm") || strings.Contains(rec.message, "sin --confirm") {
		t.Errorf("the elicitation message carries the CLI-only clause of the refusal: %q", rec.message)
	}
	if !strings.Contains(rec.message, "procedures do click") || !strings.Contains(rec.message, "--confirm") {
		t.Errorf("the elicitation message does not name the CLI click --confirm the person may run instead: %q", rec.message)
	}
	if !strings.Contains(rec.message, "procedures do click "+fixtureSession+" 'Presentar solicitud' --confirm") {
		t.Errorf("the elicitation message does not name the pasteable CLI command with the spaced button text quoted: %q", rec.message)
	}
	props, _ := rec.schema["properties"].(map[string]any)
	if props == nil {
		t.Fatalf("the elicitation schema carries no properties: %v", rec.schema)
	}
	if _, ok := props["confirm"]; !ok {
		t.Errorf("the elicitation schema asks no confirm of the person: %v", rec.schema)
	}
}

// TestTramitarClickPresentingWithElicitationDeclines: when the person does
// not confirm, nothing is pressed and the answer is confirmation_required
// (2) that says so.
func TestTramitarClickPresentingWithElicitationDeclines(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	var records []elicitationRecord
	session := tramitarServerOverPipes(t, f.app, tramitarElicitingClient(t, "decline", nil, &records), WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_click", map[string]any{"session": fixtureSession, "text": "Presentar solicitud"})
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "confirmation_required" || eCode != 2 {
		t.Errorf("error = %s/%d, want confirmation_required/2\nTEXT:\n%s", eType, eCode, text)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the button was pressed without the sí: %v", f.driver.clicks)
	}
	if !strings.Contains(message, "no se ha pulsado nada") {
		t.Errorf("the refusal does not say that nothing was pressed: %q", message)
	}
}

// tramitarManualElicitingClient builds the client options of a client that
// declares the elicitation capability but does not fulfil it by itself:
// with the multi round-trip middleware disabled the test sees every
// input-required answer raw, with the state the server handed, and drives
// the retry by hand — which is how the pending-elicitation registry of the
// server is observed.
func tramitarManualElicitingClient(t *testing.T) *mcp.ClientOptions {
	t.Helper()
	return &mcp.ClientOptions{
		MultiRoundTrip: &mcp.MultiRoundTripOptions{Disabled: true},
		ElicitationHandler: func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			return nil, errors.New("el cliente manual no responde ninguna elicitation: la respuesta la construye el test")
		},
	}
}

// TestTramitarClickFirstCallWithInputResponsesIsAFirstPass: a client that
// sends input responses on a first call — before this server ever asked —
// cannot press anything: no pending elicitation matches them, the call is
// served as a fresh first pass, and the presenting button is refused with
// the input-required answer of the protocol, carrying a state token the
// server generated itself.
func TestTramitarClickFirstCallWithInputResponsesIsAFirstPass(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	session := tramitarServerOverPipes(t, f.app, tramitarManualElicitingClient(t), WithAllowTramitar(true))

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: "estado-que-el-cliente-se-inventa",
	})
	if err != nil {
		t.Fatalf("tools/call: %v", err)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the input responses of a first call pressed the button: %v", f.driver.clicks)
	}
	if !res.NeedsInput() || len(res.InputRequests) != 1 {
		t.Fatalf("the first call with input responses did not answer the input-required elicitation: %+v", res)
	}
	if _, ok := res.InputRequests[tramitarElicitationID].(*mcp.ElicitParams); !ok {
		t.Errorf("the input request is not the confirm elicitation: %+v", res.InputRequests)
	}
	if res.RequestState == "" || res.RequestState == "estado-que-el-cliente-se-inventa" {
		t.Errorf("the server did not hand a state token of its own: %q", res.RequestState)
	}
}

// TestTramitarClickAcceptedRetryPlaysOnce: the honest flow with a client
// that drives the retry by hand. The first pass asks; the retry with the
// real state the server handed presses exactly once; and replaying the
// same retry matches no pending elicitation any more — it is a fresh first
// pass again, and nothing is pressed a second time.
func TestTramitarClickAcceptedRetryPlaysOnce(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	f.driver.nextURL = "https://sede.ejemplo.es/justificante"
	session := tramitarServerOverPipes(t, f.app, tramitarManualElicitingClient(t), WithAllowTramitar(true))
	args := map[string]any{"session": fixtureSession, "text": "Presentar solicitud"}

	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "tramitar_click", Arguments: args})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	if !first.NeedsInput() || len(first.InputRequests) != 1 {
		t.Fatalf("the first pass did not ask the elicitation: %+v", first)
	}
	token := first.RequestState
	if token == "" {
		t.Fatal("the input-required answer carries no state for the retry")
	}
	if len(f.driver.clicks) != 0 {
		t.Fatalf("the first pass pressed the button: %v", f.driver.clicks)
	}

	second, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (retry): %v", err)
	}
	action := tramitarOKEnvelope(t, "tramitar_click", tramitarTextOf(t, second))
	if action["clicked"] != "Presentar solicitud" {
		t.Errorf("the retry answered clicked %v, want the presenting button\nTEXT:\n%s", action["clicked"], tramitarTextOf(t, second))
	}
	if len(f.driver.clicks) != 1 {
		t.Fatalf("the honored retry pressed %d times, want exactly one: %v", len(f.driver.clicks), f.driver.clicks)
	}

	third, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (replay): %v", err)
	}
	if !third.NeedsInput() {
		t.Errorf("the replay was not served as a fresh first pass: %+v", third)
	}
	if len(f.driver.clicks) != 1 {
		t.Errorf("the replay pressed the button again: %v", f.driver.clicks)
	}
}

// tramitarTextOf joins the text contents of a tool result.
func tramitarTextOf(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	var texts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			texts = append(texts, tc.Text)
		}
	}
	if len(texts) != 1 {
		t.Fatalf("the result carries %d text contents, want exactly one", len(texts))
	}
	return strings.TrimSpace(texts[0])
}

// TestTramitarClickPresentingWithoutElicitationSupport: a client that
// declared no elicitation capability gets confirmation_required (2) that
// tells the agent to ask the person for the CLI `click --confirm`, and
// nothing is pressed.
func TestTramitarClickPresentingWithoutElicitationSupport(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_click", map[string]any{"session": fixtureSession, "text": "Presentar solicitud"})
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "confirmation_required" || eCode != 2 {
		t.Errorf("error = %s/%d, want confirmation_required/2\nTEXT:\n%s", eType, eCode, text)
	}
	if !strings.Contains(message, "procedures do click") || !strings.Contains(message, "--confirm") {
		t.Errorf("the refusal does not tell the agent the CLI command of the person: %q", message)
	}
	if !strings.Contains(message, "procedures do click "+fixtureSession+" 'Presentar solicitud' --confirm") {
		t.Errorf("the refusal does not carry the pasteable CLI command with the spaced button text quoted: %q", message)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the button was pressed: %v", f.driver.clicks)
	}
}

// TestTramitarClickNonPresentingNeedsNoElicitation: a navigation button
// goes through without asking anyone, even when the client cannot elicit
// (S2: elicitation is only for the buttons that present).
func TestTramitarClickNonPresentingNeedsNoElicitation(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Continuar", Ref: "b1"}}
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_click", map[string]any{"session": fixtureSession, "text": "Continuar"})
	action := tramitarOKEnvelope(t, "tramitar_click", text)
	if action["clicked"] != "Continuar" {
		t.Errorf("clicked = %v, want Continuar\nTEXT:\n%s", action["clicked"], text)
	}
	if len(f.driver.clicks) != 1 || f.driver.clicks[0] != "Continuar" {
		t.Errorf("the driver recorded the clicks %v, want exactly one", f.driver.clicks)
	}
}

// TestTramitarClickInvalidRetryDoesNotBurnTheConfirmation pins JD-A-R2-002
// (RES-01): the arguments are validated before the server consumes the
// pending elicitation, so a retry with invalid arguments answers usage (2)
// without pressing anything — and the confirmation the person already gave
// survives: the valid retry with the same state token presses exactly once,
// and the replay after it is a fresh first pass again.
func TestTramitarClickInvalidRetryDoesNotBurnTheConfirmation(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	f.driver.nextURL = "https://sede.ejemplo.es/justificante"
	session := tramitarServerOverPipes(t, f.app, tramitarManualElicitingClient(t), WithAllowTramitar(true))
	args := map[string]any{"session": fixtureSession, "text": "Presentar solicitud"}

	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "tramitar_click", Arguments: args})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	if !first.NeedsInput() {
		t.Fatalf("the first pass did not ask the elicitation: %+v", first)
	}
	token := first.RequestState
	if token == "" {
		t.Fatal("the input-required answer carries no state for the retry")
	}

	// The invalid retry: a confirm argument of the agent, refused as
	// unknown. Nothing may be pressed and the pending elicitation must
	// survive untouched.
	badRetry, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "tramitar_click",
		Arguments: map[string]any{
			"session": fixtureSession,
			"text":    "Presentar solicitud",
			"confirm": true,
		},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (invalid retry): %v", err)
	}
	eType, eCode, _ := tramitarErrorEnvelope(t, tramitarTextOf(t, badRetry))
	if eType != "usage" || eCode != 2 {
		t.Errorf("the invalid retry answered %s/%d, want usage/2\nTEXT:\n%s", eType, eCode, tramitarTextOf(t, badRetry))
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the invalid retry pressed the button: %v", f.driver.clicks)
	}

	// The valid retry with the same state token: the confirmation was not
	// burned, and the button is pressed exactly once.
	goodRetry, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (valid retry): %v", err)
	}
	action := tramitarOKEnvelope(t, "tramitar_click", tramitarTextOf(t, goodRetry))
	if action["clicked"] != "Presentar solicitud" {
		t.Errorf("the valid retry answered clicked %v, want the presenting button\nTEXT:\n%s", action["clicked"], tramitarTextOf(t, goodRetry))
	}
	if len(f.driver.clicks) != 1 {
		t.Errorf("the valid retry pressed %d times, want exactly one: %v", len(f.driver.clicks), f.driver.clicks)
	}

	// The replay of the honored retry: a fresh first pass again, nothing
	// pressed a second time.
	replay, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (replay): %v", err)
	}
	if !replay.NeedsInput() {
		t.Errorf("the replay was not served as a fresh first pass: %+v", replay)
	}
	if len(f.driver.clicks) != 1 {
		t.Errorf("the replay pressed the button again: %v", f.driver.clicks)
	}
}

// TestTramitarClickRetryWithoutTheAnswerNamesTheQuotedCommand: a retry that
// carries answers but not the one of the elicitation is not a sí: nothing
// is pressed and the refusal names the CLI command of the person, with the
// spaced button text quoted so it can be pasted as it is (JD-A-R2-003).
func TestTramitarClickRetryWithoutTheAnswerNamesTheQuotedCommand(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	session := tramitarServerOverPipes(t, f.app, tramitarManualElicitingClient(t), WithAllowTramitar(true))

	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
	})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	token := first.RequestState
	if token == "" {
		t.Fatal("the input-required answer carries no state for the retry")
	}
	retry, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:           "tramitar_click",
		Arguments:      map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
		InputResponses: mcp.InputResponseMap{"otra": &mcp.ElicitResult{Action: "accept"}},
		RequestState:   token,
	})
	if err != nil {
		t.Fatalf("tools/call (retry without the answer): %v", err)
	}
	eType, _, message := tramitarErrorEnvelope(t, tramitarTextOf(t, retry))
	if eType != "confirmation_required" {
		t.Errorf("error = %s, want confirmation_required\nTEXT:\n%s", eType, tramitarTextOf(t, retry))
	}
	if !strings.Contains(message, "procedures do click "+fixtureSession+" 'Presentar solicitud' --confirm") {
		t.Errorf("the refusal does not carry the pasteable CLI command with the spaced button text quoted: %q", message)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the retry without the answer pressed the button: %v", f.driver.clicks)
	}
}

// httpManualSession connects a real SDK client over the stateless HTTP
// transport of the transport tests, with the multi round-trip middleware
// disabled: every tools/call is one POST, and the input-required answer and
// the retry cross as raw results the test drives by hand — which is how the
// stateless behavior of the pending-elicitation registry is observed
// (JD-A-R2-001): every POST is a new server-side session, and the retry
// carries no session identity, only the RequestState the server handed.
func httpManualSession(t *testing.T, endpoint, token string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	// The same manual client the stdio tests drive: it declares the
	// elicitation capability (so the server may ask) but fulfils nothing by
	// itself — the retry is the test's to build.
	client := mcp.NewClient(&mcp.Implementation{Name: "probe", Version: "0"}, tramitarManualElicitingClient(t))
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             endpoint,
		HTTPClient:           httpClient(token),
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("initialize over HTTP: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// TestTramitarClickStatelessHTTPRetryPressesOnce pins JD-A-R2-001 over the
// real stateless HTTP transport (RES-01): the pending elicitation is keyed
// by the state token the server issues, not by the identity of the session
// object, so the retry — which arrives on another POST, in another
// ephemeral session, carrying only the issued RequestState — is honored
// exactly once. The replay of the same accepted retry matches nothing any
// more: it is a fresh first pass, and nothing is pressed a second time.
func TestTramitarClickStatelessHTTPRetryPressesOnce(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	f.driver.nextURL = "https://sede.ejemplo.es/justificante"
	r, err := NewRegistry(f.app, WithAllowTramitar(true))
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	endpoint := serverOverHTTPRegistry(t, &strings.Builder{}, testToken, r)
	session := httpManualSession(t, endpoint, testToken)
	args := map[string]any{"session": fixtureSession, "text": "Presentar solicitud"}

	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "tramitar_click", Arguments: args})
	if err != nil {
		t.Fatalf("tools/call (first pass over HTTP): %v", err)
	}
	if !first.NeedsInput() || len(first.InputRequests) != 1 {
		t.Fatalf("the first pass over HTTP did not ask the elicitation: %+v", first)
	}
	token := first.RequestState
	if token == "" {
		t.Fatal("the input-required answer carries no state for the retry")
	}
	if len(f.driver.clicks) != 0 {
		t.Fatalf("the first pass over HTTP pressed the button: %v", f.driver.clicks)
	}

	// The retry: another POST, another ephemeral session, the same token.
	second, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (retry over HTTP): %v", err)
	}
	action := tramitarOKEnvelope(t, "tramitar_click", tramitarTextOf(t, second))
	if action["clicked"] != "Presentar solicitud" {
		t.Errorf("the retry over HTTP answered clicked %v, want the presenting button\nTEXT:\n%s", action["clicked"], tramitarTextOf(t, second))
	}
	if len(f.driver.clicks) != 1 {
		t.Fatalf("the honored retry over HTTP pressed %d times, want exactly one: %v", len(f.driver.clicks), f.driver.clicks)
	}

	// The replay of the accepted retry: nothing pending any more, so it is
	// a fresh first pass and nothing is pressed a second time.
	third, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (replay over HTTP): %v", err)
	}
	if !third.NeedsInput() {
		t.Errorf("the replay over HTTP was not served as a fresh first pass: %+v", third)
	}
	if len(f.driver.clicks) != 1 {
		t.Errorf("the replay over HTTP pressed the button again: %v", f.driver.clicks)
	}
}

// TestTramitarClickStatelessHTTPForgedInputResponsesIsAFirstPass: over the
// stateless HTTP transport too, a first call that arrives with input
// responses of its own — and a RequestState nobody issued — is a fresh
// first pass: nothing is pressed, and the state it gets back is a token
// this server minted, never the forged one.
func TestTramitarClickStatelessHTTPForgedInputResponsesIsAFirstPass(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	r, err := NewRegistry(f.app, WithAllowTramitar(true))
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	endpoint := serverOverHTTPRegistry(t, &strings.Builder{}, testToken, r)
	session := httpManualSession(t, endpoint, testToken)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: "estado-que-el-cliente-se-inventa",
	})
	if err != nil {
		t.Fatalf("tools/call over HTTP: %v", err)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the forged input responses over HTTP pressed the button: %v", f.driver.clicks)
	}
	if !res.NeedsInput() || len(res.InputRequests) != 1 {
		t.Fatalf("the forged first call over HTTP did not answer the input-required elicitation: %+v", res)
	}
	if res.RequestState == "" || res.RequestState == "estado-que-el-cliente-se-inventa" {
		t.Errorf("the server over HTTP did not hand a state token of its own: %q", res.RequestState)
	}
}

// otherFixtureSession is a second well-formed session id, different from
// fixtureSession, for the cross-session retry tests (JD-A-001).
const otherFixtureSession = "0123456789abcdef0123456789abcdef"

// TestTramitarClickRetryForAnotherSessionIsAFirstPass pins JD-A-001 (RES-01,
// ronda de corrección): the pending elicitation carries the snapshot of the
// operation the person was shown — the session id and the button text — and
// a retry that names another session is not the operation she confirmed. It
// is served as a fresh first pass, which never presses a presenting button,
// and it does not consume the pending elicitation: the legitimate retry —
// the one with the elicited session and text — is still honored exactly
// once.
func TestTramitarClickRetryForAnotherSessionIsAFirstPass(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	f.driver.nextURL = "https://sede.ejemplo.es/justificante"
	session := tramitarServerOverPipes(t, f.app, tramitarManualElicitingClient(t), WithAllowTramitar(true))

	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
	})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	if !first.NeedsInput() {
		t.Fatalf("the first pass did not ask the elicitation: %+v", first)
	}
	token := first.RequestState
	if token == "" {
		t.Fatal("the input-required answer carries no state for the retry")
	}

	// The retry that names another session: nothing may be pressed, and the
	// pending elicitation must survive untouched.
	mismatch, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": unknownSession, "text": "Presentar solicitud"},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (retry for another session): %v", err)
	}
	eType, _, _ := tramitarErrorEnvelope(t, tramitarTextOf(t, mismatch))
	if eType != "not_found" {
		t.Errorf("the retry for another session answered %s, want not_found (a fresh first pass on a session that does not exist)\nTEXT:\n%s", eType, tramitarTextOf(t, mismatch))
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the retry for another session pressed the button: %v", f.driver.clicks)
	}

	// The elicitation survived the mismatched retry: the legitimate retry
	// with the elicited session and text presses exactly once.
	legit, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (legitimate retry): %v", err)
	}
	action := tramitarOKEnvelope(t, "tramitar_click", tramitarTextOf(t, legit))
	if action["clicked"] != "Presentar solicitud" {
		t.Errorf("the legitimate retry answered clicked %v, want the presenting button\nTEXT:\n%s", action["clicked"], tramitarTextOf(t, legit))
	}
	if len(f.driver.clicks) != 1 {
		t.Errorf("the legitimate retry pressed %d times, want exactly one: %v", len(f.driver.clicks), f.driver.clicks)
	}
}

// TestTramitarClickRetryForAnotherButtonIsAFirstPass pins the other half of
// JD-A-001 (RES-01, ronda de corrección): a retry that keeps the session but
// names a button the person was not shown is a fresh first pass too — the
// session and the text are judged together — and the pending elicitation
// stays answerable for the legitimate retry.
func TestTramitarClickRetryForAnotherButtonIsAFirstPass(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	f.driver.nextURL = "https://sede.ejemplo.es/justificante"
	session := tramitarServerOverPipes(t, f.app, tramitarManualElicitingClient(t), WithAllowTramitar(true))

	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
	})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	token := first.RequestState
	if token == "" {
		t.Fatal("the input-required answer carries no state for the retry")
	}

	mismatch, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Otro botón"},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (retry for another button): %v", err)
	}
	eType, _, _ := tramitarErrorEnvelope(t, tramitarTextOf(t, mismatch))
	if eType != "not_found" {
		t.Errorf("the retry for another button answered %s, want not_found\nTEXT:\n%s", eType, tramitarTextOf(t, mismatch))
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the retry for another button pressed the button: %v", f.driver.clicks)
	}

	legit, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (legitimate retry): %v", err)
	}
	action := tramitarOKEnvelope(t, "tramitar_click", tramitarTextOf(t, legit))
	if action["clicked"] != "Presentar solicitud" {
		t.Errorf("the legitimate retry answered clicked %v, want the presenting button\nTEXT:\n%s", action["clicked"], tramitarTextOf(t, legit))
	}
	if len(f.driver.clicks) != 1 {
		t.Errorf("the legitimate retry pressed %d times, want exactly one: %v", len(f.driver.clicks), f.driver.clicks)
	}
}

// TestTramitarClickStatelessHTTPRetryForAnotherSessionIsAFirstPass pins
// JD-A-001 over the real stateless HTTP transport (RES-01, ronda de
// corrección): the shared stateless process serves several clients, so a
// token issued for a presenting click on one session must never press the
// presenting button of another session that the person never saw. The
// mismatched retry is a fresh first pass on the session it names — which
// asks her own elicitation for that button — and the legitimate retry with
// the elicited session presses exactly once.
func TestTramitarClickStatelessHTTPRetryForAnotherSessionIsAFirstPass(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.makeSession(t, otherFixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar solicitud", Ref: "b1"}}
	f.driver.nextURL = "https://sede.ejemplo.es/justificante"
	r, err := NewRegistry(f.app, WithAllowTramitar(true))
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	endpoint := serverOverHTTPRegistry(t, &strings.Builder{}, testToken, r)
	session := httpManualSession(t, endpoint, testToken)

	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
	})
	if err != nil {
		t.Fatalf("tools/call (first pass over HTTP): %v", err)
	}
	if !first.NeedsInput() {
		t.Fatalf("the first pass over HTTP did not ask the elicitation: %+v", first)
	}
	token := first.RequestState
	if token == "" {
		t.Fatal("the input-required answer carries no state for the retry")
	}

	// The retry that names another session, over another POST: the button
	// of that session is never pressed with the answer of the first one.
	mismatch, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": otherFixtureSession, "text": "Presentar solicitud"},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (retry for another session over HTTP): %v", err)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the retry for another session pressed the button over HTTP: %v", f.driver.clicks)
	}
	if !mismatch.NeedsInput() {
		t.Errorf("the retry for another session was not served as a fresh first pass: %+v", mismatch)
	}
	if mismatch.RequestState == "" || mismatch.RequestState == token {
		t.Errorf("the fresh first pass did not hand a state token of its own: %q", mismatch.RequestState)
	}

	// The elicitation of the first session survived: the legitimate retry
	// presses exactly once.
	legit, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "tramitar_click",
		Arguments: map[string]any{"session": fixtureSession, "text": "Presentar solicitud"},
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (legitimate retry over HTTP): %v", err)
	}
	action := tramitarOKEnvelope(t, "tramitar_click", tramitarTextOf(t, legit))
	if action["clicked"] != "Presentar solicitud" {
		t.Errorf("the legitimate retry answered clicked %v, want the presenting button\nTEXT:\n%s", action["clicked"], tramitarTextOf(t, legit))
	}
	if len(f.driver.clicks) != 1 {
		t.Errorf("the legitimate retry pressed %d times, want exactly one: %v", len(f.driver.clicks), f.driver.clicks)
	}
}

// TestCliQuoteEscapesShellMetacharacters pins JD-A-002 (RES-01, ronda de
// corrección): the CLI command the messages suggest has to be pasteable as
// it is for any button label, so every character a POSIX shell would split
// or expand — an apostrophe among them — travels inside single quotes, with
// an embedded one written the POSIX way (close, escaped, reopen); a label
// with none of them travels as it is, the session id included.
func TestCliQuoteEscapesShellMetacharacters(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
	}{
		{"plain label stays as it is", "Presentar", "Presentar"},
		{"session id never needs quoting", "abcdef0123456789abcdef0123456789", "abcdef0123456789abcdef0123456789"},
		{"spaces", "Presentar solicitud", "'Presentar solicitud'"},
		{"apostrophe", "Presentar d'acte final", "'Presentar d'\\''acte final'"},
		{"semicolon", "Presentar; rm -rf /", "'Presentar; rm -rf /'"},
		{"double quotes", "Presentar \"solicitud\"", "'Presentar \"solicitud\"'"},
		{"dollar", "Presentar $HOME", "'Presentar $HOME'"},
		{"backtick", "Presentar `id`", "'Presentar `id`'"},
		{"empty", "", "''"},
	} {
		if got := cliQuote(tc.in); got != tc.want {
			t.Errorf("%s: cliQuote(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

// TestTramitarClickNoSupportNamesAnApostropheLabelSafely pins JD-A-002 at
// the message level (RES-01, ronda de corrección): the CLI command the
// no-support refusal names stays pasteable when the label carries an
// apostrophe, and nothing is pressed.
func TestTramitarClickNoSupportNamesAnApostropheLabelSafely(t *testing.T) {
	tramitarTestEnv(t)
	f := newTramitarFixture(t)
	f.makeSession(t, fixtureSession)
	f.driver.buttons = []app.TramitarButton{{Label: "Presentar d'acte final", Ref: "b1"}}
	session := tramitarServerOverPipes(t, f.app, nil, WithAllowTramitar(true))

	text := tramitarCall(t, session, "tramitar_click", map[string]any{"session": fixtureSession, "text": "Presentar d'acte final"})
	eType, _, message := tramitarErrorEnvelope(t, text)
	if eType != "confirmation_required" {
		t.Errorf("error = %s, want confirmation_required\nTEXT:\n%s", eType, text)
	}
	want := "procedures do click " + fixtureSession + " 'Presentar d'\\''acte final' --confirm"
	if !strings.Contains(message, want) {
		t.Errorf("the refusal does not carry the pasteable CLI command with the apostrophe escaped:\nwant %q\ngot  %q", want, message)
	}
	if len(f.driver.clicks) != 0 {
		t.Errorf("the button was pressed: %v", f.driver.clicks)
	}
}
