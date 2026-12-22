package cli

// The tests of the tramitar session commands (TRAMITA-04): the readable and
// JSON renders of the six subcommands with their goldens, the aliases, and
// the observed exit codes of the error paths, in process and against a fake
// driver injected through the app options (the lifecycle of internal/app is
// proven there; here the renders and the wiring are). The store lives in a
// temporary directory and no test touches the real data dir of the owner.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
)

// tramitarSessionClock is the moment the session goldens pin.
var tramitarSessionClock = time.Date(2026, 12, 17, 10, 30, 0, 0, time.FixedZone("CET", 3600))

// fakeCLIDriver is the scripted driver of the cli tests: it implements
// app.TramitarDriver with the observable behaviour of a browser session on a
// fake sede, with typed errors the tests build (the policy itself is judged
// in internal/app and internal/tramitar).
type fakeCLIDriver struct {
	url     string
	fields  []app.TramitarField
	buttons []app.TramitarButton
	nextURL string

	// fillErrors and clickError are the prebuilt typed errors the driver
	// answers for the scripted cases.
	fillErrors map[string]error
	clickError error

	closed     bool
	terminated bool
}

func (d *fakeCLIDriver) Navigate(rawURL string) error {
	if d.closed {
		return errs.New(errs.TypeBrowserUnavailable, "La sesión de tramitar ya está cerrada.")
	}
	d.url = rawURL
	return nil
}

func (d *fakeCLIDriver) CurrentURL() (string, error) {
	if d.closed {
		return "", errs.New(errs.TypeBrowserUnavailable, "La sesión de tramitar ya está cerrada.")
	}
	return d.url, nil
}

func (d *fakeCLIDriver) Phase() (string, error) {
	// The fake is always on a sede form page in these tests; the phase
	// logic (URL verdict, act of the path, buttons, fields) is the real
	// browser's and internal/app's tests cover it.
	if strings.Contains(d.url, "justificante") {
		return "receipt", nil
	}
	if len(d.fields) > 0 {
		return "form", nil
	}
	return "page", nil
}

func (d *fakeCLIDriver) Fields() ([]app.TramitarField, error) {
	if d.closed {
		return nil, errs.New(errs.TypeBrowserUnavailable, "La sesión de tramitar ya está cerrada.")
	}
	return append([]app.TramitarField{}, d.fields...), nil
}

func (d *fakeCLIDriver) Buttons() ([]app.TramitarButton, error) {
	if d.closed {
		return nil, errs.New(errs.TypeBrowserUnavailable, "La sesión de tramitar ya está cerrada.")
	}
	return append([]app.TramitarButton{}, d.buttons...), nil
}

func (d *fakeCLIDriver) Fill(ref string, value string) error {
	if d.closed {
		return errs.New(errs.TypeBrowserUnavailable, "La sesión de tramitar ya está cerrada.")
	}
	if err, ok := d.fillErrors[ref]; ok {
		return err
	}
	return nil
}

func (d *fakeCLIDriver) Click(label string, confirm bool) (bool, error) {
	if d.closed {
		return false, errs.New(errs.TypeBrowserUnavailable, "La sesión de tramitar ya está cerrada.")
	}
	if d.clickError != nil {
		return false, d.clickError
	}
	if d.nextURL != "" {
		d.url = d.nextURL
		return true, nil
	}
	return false, nil
}

func (d *fakeCLIDriver) Shot(path string) error {
	if d.closed {
		return errs.New(errs.TypeBrowserUnavailable, "La sesión de tramitar ya está cerrada.")
	}
	return os.WriteFile(path, []byte("png"), 0o600)
}

func (d *fakeCLIDriver) LiveURL() (string, bool)       { return "", false }
func (d *fakeCLIDriver) ConnectionURL() (string, bool) { return "", false }
func (d *fakeCLIDriver) TargetID() (string, bool)      { return "", false }
func (d *fakeCLIDriver) Disconnect() error             { return nil }
func (d *fakeCLIDriver) Terminate() error              { d.terminated = true; d.closed = true; return nil }

// withTramitarSessionApp swaps newApp for one with the injectable driver
// factory, sessions dir and clock of these tests. It answers the sessions
// root and the fake driver, so a test can place a session record in the
// store by hand. The catalog is not injected: only start reads it (and its
// e2e paths are the empty-catalog ones of the real registry); the five other
// commands never consult it.
func withTramitarSessionApp(t *testing.T) (string, *fakeCLIDriver) {
	t.Helper()
	dir := t.TempDir()
	driver := &fakeCLIDriver{
		url: "https://sede.ejemplo.es/tramite/formulario",
		fields: []app.TramitarField{
			{Ref: "f0", Tag: "input", Type: "text", Name: "nombre", Label: "Nombre", Required: true},
			{Ref: "f1", Tag: "input", Type: "text", Name: "apellidos", Label: "Apellidos"},
		},
		buttons: []app.TramitarButton{
			{Label: "Enviar", Ref: "b0"},
			{Label: "Atrás", Ref: "b1"},
		},
		fillErrors: map[string]error{},
	}
	previous := newApp
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts,
			app.WithTramitarCDPEnv(func() string { return "" }),
			app.WithClock(func() time.Time { return tramitarSessionClock }),
			app.WithTramitarSessionsDir(dir),
			app.WithTramitarBrowserFactory(func(app.TramitarDriverOptions) (app.TramitarDriver, error) {
				return driver, nil
			}))...)
	}
	t.Cleanup(func() { newApp = previous })
	return dir, driver
}

// placeSession writes a session record by hand into the store, the way a
// previous command would have left it: 0700 directory, 0600 files.
func placeSession(t *testing.T, dir, id string) string {
	t.Helper()
	sessionDir := filepath.Join(dir, id)
	if err := os.MkdirAll(filepath.Join(sessionDir, "capturas"), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	record := map[string]any{
		"id":           id,
		"tramite_id":   "tramen-de-prueba",
		"tramite_name": "Trámite de prueba",
		"provider":     "local",
		"created_at":   tramitarSessionClock.Format(time.RFC3339),
		"expires_at":   tramitarSessionClock.Add(20 * time.Minute).Format(time.RFC3339),
		"ttl_minutes":  20,
		"phase":        "form",
		"sede_domains": []string{"sede.ejemplo.es"},
	}
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "sesion.json"), raw, 0o600); err != nil {
		t.Fatalf("record file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "conexion"), []byte("ws://127.0.0.1:9222/devtools/browser/fake\n"), 0o600); err != nil {
		t.Fatalf("connection file: %v", err)
	}
	return sessionDir
}

// tramitarSessionID is a fixed id the store tests use: 32 hex characters.
const tramitarSessionID = "0123456789abcdef0123456789abcdef"

// TestTramitarSessionLifecycle: the whole session lifecycle through the
// command tree with the fake driver: status, fill, click with --confirm,
// shot and close, with --json envelopes.
func TestTramitarSessionLifecycle(t *testing.T) {
	dir, driver := withTramitarSessionApp(t)
	placeSession(t, dir, tramitarSessionID)

	// status: the live fields and buttons of the page.
	stdout, stderr, code := runMain("procedures", "do", "status", tramitarSessionID, "--json")
	if code != 0 {
		t.Fatalf("status: exit %d, want 0\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if strings.Contains(stdout, "ws://") {
		t.Errorf("the status answer leaks a connection URL: %s", stdout)
	}
	// fill by label, once per command.
	stdout, stderr, code = runMain("procedures", "do", "fill", tramitarSessionID, "--data", `{"Nombre":"Ana"}`, "--json")
	if code != 0 {
		t.Fatalf("fill: exit %d, want 0\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	var fillBody struct {
		Data []struct {
			Filled []struct {
				Ref string `json:"ref"`
			} `json:"filled"`
			Phase string `json:"phase"`
			Next  string `json:"next"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &fillBody); err != nil {
		t.Fatalf("the fill answer is not an envelope: %v\n%s", err, stdout)
	}
	if len(fillBody.Data) != 1 || len(fillBody.Data[0].Filled) != 1 || fillBody.Data[0].Filled[0].Ref != "f0" {
		t.Errorf("the fill answer does not carry the filled field: %s", stdout)
	}
	// click that presents without --confirm: the scripted driver refuses it.
	driver.clickError = errs.New(errs.TypeConfirmationRequired,
		"El botón «Enviar» presenta el trámite: sin --confirm no se pulsa.")
	_, stderr, code = runMain("procedures", "do", "click", tramitarSessionID, "Enviar")
	if code != 2 {
		t.Fatalf("click without --confirm: exit %d, want 2\nstderr: %s", code, stderr)
	}
	driver.clickError = nil
	driver.nextURL = "https://sede.ejemplo.es/tramite/justificante"
	stdout, stderr, code = runMain("procedures", "do", "click", tramitarSessionID, "Enviar", "--confirm", "--json")
	if code != 0 {
		t.Fatalf("click with --confirm: exit %d, want 0\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	var clickBody struct {
		Data []struct {
			Clicked string `json:"clicked"`
			Changed bool   `json:"changed"`
			Phase   string `json:"phase"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &clickBody); err != nil {
		t.Fatalf("the click answer is not an envelope: %v\n%s", err, stdout)
	}
	if !clickBody.Data[0].Changed || clickBody.Data[0].Phase != "receipt" {
		t.Errorf("the click answer is wrong: %s", stdout)
	}
	// shot: the PNG lands in capturas of the session.
	stdout, _, code = runMain("procedures", "do", "shot", tramitarSessionID, "--json")
	if code != 0 {
		t.Fatalf("shot: exit %d, want 0\nstdout: %s", code, stdout)
	}
	var shotBody struct {
		Data []struct {
			Shot string `json:"shot"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &shotBody); err != nil {
		t.Fatalf("the shot answer is not an envelope: %v\n%s", err, stdout)
	}
	if shotBody.Data[0].Shot == "" {
		t.Errorf("the shot answer carries no path: %s", stdout)
	}
	if _, err := os.Stat(shotBody.Data[0].Shot); err != nil {
		t.Errorf("the capture file is missing: %v", err)
	}
	// close: the directory is deleted and the driver stopped.
	stdout, _, code = runMain("procedures", "do", "close", tramitarSessionID, "--json")
	if code != 0 {
		t.Fatalf("close: exit %d, want 0\nstdout: %s", code, stdout)
	}
	var closeBody struct {
		Data []struct {
			Closed bool `json:"closed"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &closeBody); err != nil {
		t.Fatalf("the close answer is not an envelope: %v\n%s", err, stdout)
	}
	if !closeBody.Data[0].Closed {
		t.Errorf("the close answer does not say closed: %s", stdout)
	}
	if _, err := os.Stat(filepath.Join(dir, tramitarSessionID)); !os.IsNotExist(err) {
		t.Errorf("close left the session directory behind: %v", err)
	}
	if !driver.terminated {
		t.Error("close did not stop the browser of a local session")
	}
}

// TestGoldenTramitarSessionText pins the readable renders of the six session
// commands; no markdown backticks reach the text output.
func TestGoldenTramitarSessionText(t *testing.T) {
	// start.
	var buf bytes.Buffer
	start := sampleTramitarStartResult()
	if err := renderDoStartText(&buf, start); err != nil {
		t.Fatalf("renderDoStartText: %v", err)
	}
	checkGolden(t, "do-session-start.txt", buf.String())

	// status.
	buf.Reset()
	if err := renderDoStatusText(&buf, sampleTramitarStatusResult()); err != nil {
		t.Fatalf("renderDoStatusText: %v", err)
	}
	checkGolden(t, "do-session-status.txt", buf.String())

	// The four actions.
	for name, tc := range map[string]struct {
		what string
		res  app.TramitarActionResultEnvelope
		gold string
	}{
		"fill":  {"Rellenado", sampleTramitarFillResult(), "do-session-fill.txt"},
		"click": {"Pulsado", sampleTramitarClickResult(), "do-session-click.txt"},
		"shot":  {"Captura", sampleTramitarShotResult(), "do-session-shot.txt"},
		"close": {"Cierre", sampleTramitarCloseResult(), "do-session-close.txt"},
	} {
		buf.Reset()
		if err := renderDoActionText(&buf, tc.what, tc.res); err != nil {
			t.Fatalf("renderDoActionText(%s): %v", name, err)
		}
		if strings.Contains(buf.String(), "`") {
			t.Errorf("the %s render carries markdown backticks", name)
		}
		checkGolden(t, tc.gold, buf.String())
	}
	buf.Reset()
	if err := renderDoStartText(&buf, sampleTramitarStartResult()); err != nil {
		t.Fatalf("renderDoStartText: %v", err)
	}
	if strings.Contains(buf.String(), "`") {
		t.Error("the start render carries markdown backticks")
	}
	buf.Reset()
	if err := renderDoStatusText(&buf, sampleTramitarStatusResult()); err != nil {
		t.Fatalf("renderDoStatusText: %v", err)
	}
	if strings.Contains(buf.String(), "`") {
		t.Error("the status render carries markdown backticks")
	}
}

// TestGoldenTramitarSessionJSON pins the §6.1 envelopes of the renders.
func TestGoldenTramitarSessionJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderDoStartEnvelope(&buf, sampleTramitarStartResult()); err != nil {
		t.Fatalf("renderDoStartEnvelope: %v", err)
	}
	checkGolden(t, "do-session-start.json", buf.String())
	buf.Reset()
	if err := renderDoStatusEnvelope(&buf, sampleTramitarStatusResult()); err != nil {
		t.Fatalf("renderDoStatusEnvelope: %v", err)
	}
	checkGolden(t, "do-session-status.json", buf.String())
	buf.Reset()
	if err := renderDoActionEnvelope(&buf, sampleTramitarClickResult()); err != nil {
		t.Fatalf("renderDoActionEnvelope: %v", err)
	}
	checkGolden(t, "do-session-click.json", buf.String())
}

// sampleTramitarStartResult is the start answer the goldens pin: the session
// of the sample entry, phase form, with the live view of a remote provider.
func sampleTramitarStartResult() app.TramitarStartResult {
	session := app.TramitarSession{
		ID:          "0123456789abcdef0123456789abcdef",
		TramiteID:   "tramen-de-prueba",
		TramiteName: "Trámite de prueba",
		Provider:    "cdp",
		Phase:       "form",
		CreatedAt:   tramitarSessionClock.Format(time.RFC3339),
		ExpiresAt:   tramitarSessionClock.Add(20 * time.Minute).Format(time.RFC3339),
		TTLMinutes:  20,
		SedeDomains: []string{"sede.ejemplo.es"},
		LiveURL:     "https://live.ejemplo.es/vista",
	}
	meta := sampleTramitarMeta()
	return app.TramitarStartResult{
		Session:          session,
		Next:             "Rellena los campos del formulario y revisa, con una captura, el botón que presenta antes de pulsarlo con --confirm.",
		MessageForPerson: "Ya estás identificado. Dime qué datos pongo en cada campo o rellénalos tú; los campos se leen de la página y no se guardan.",
		Meta:             meta,
	}
}

// sampleTramitarStatusResult is the status answer the goldens pin.
func sampleTramitarStatusResult() app.TramitarStatusResult {
	return app.TramitarStatusResult{
		Session: app.TramitarSession{
			ID:          "0123456789abcdef0123456789abcdef",
			TramiteID:   "tramen-de-prueba",
			TramiteName: "Trámite de prueba",
			Provider:    "local",
			Phase:       "form",
			CreatedAt:   tramitarSessionClock.Format(time.RFC3339),
			ExpiresAt:   tramitarSessionClock.Add(20 * time.Minute).Format(time.RFC3339),
			TTLMinutes:  20,
			SedeDomains: []string{"sede.ejemplo.es"},
		},
		PageURL:          "https://sede.ejemplo.es/tramite/formulario",
		Next:             "Rellena los campos del formulario y revisa, con una captura, el botón que presenta antes de pulsarlo con --confirm.",
		MessageForPerson: "Ya estás identificado. Dime qué datos pongo en cada campo o rellénalos tú; los campos se leen de la página y no se guardan.",
		MayReadDOM:       true,
		MayWrite:         true,
		MayShot:          true,
		Fields: []app.TramitarField{
			{Ref: "f0", Tag: "input", Type: "text", Name: "nombre", Label: "Nombre", Required: true},
			{Ref: "f1", Tag: "input", Type: "text", Name: "apellidos", Label: "Apellidos"},
			{Ref: "f2", Tag: "select", Name: "distrito", Label: "Distrito", Options: []string{"Alicante", "San Juan"}},
		},
		Buttons: []app.TramitarButton{
			{Label: "Enviar", Ref: "b0"},
			{Label: "Atrás", Ref: "b1"},
		},
		Meta: sampleTramitarMeta(),
	}
}

// sampleTramitarFillResult, click, shot and close are the action answers the
// goldens pin.
func sampleTramitarFillResult() app.TramitarActionResultEnvelope {
	return app.TramitarActionResultEnvelope{
		Action: app.TramitarActionResult{
			SessionID: "0123456789abcdef0123456789abcdef",
			TramiteID: "tramen-de-prueba",
			Phase:     "form",
			Next:      "Rellena los campos del formulario y revisa, con una captura, el botón que presenta antes de pulsarlo con --confirm.",
			Filled: []app.TramitarFilledField{
				{Ref: "f0", Label: "Nombre"},
				{Ref: "f1", Label: "Apellidos"},
			},
		},
		Meta: sampleTramitarMeta(),
	}
}

func sampleTramitarClickResult() app.TramitarActionResultEnvelope {
	return app.TramitarActionResultEnvelope{
		Action: app.TramitarActionResult{
			SessionID: "0123456789abcdef0123456789abcdef",
			TramiteID: "tramen-de-prueba",
			Phase:     "receipt",
			Next:      "El trámite está presentado; guarda el justificante que muestra la ventana.",
			Clicked:   "Enviar",
			Changed:   true,
		},
		Meta: sampleTramitarMeta(),
	}
}

func sampleTramitarShotResult() app.TramitarActionResultEnvelope {
	return app.TramitarActionResultEnvelope{
		Action: app.TramitarActionResult{
			SessionID: "0123456789abcdef0123456789abcdef",
			TramiteID: "tramen-de-prueba",
			Phase:     "form",
			Next:      "Rellena los campos del formulario y revisa, con una captura, el botón que presenta antes de pulsarlo con --confirm.",
			Shot:      "<sesiones>/0123456789abcdef0123456789abcdef/capturas/captura-20261217-103000.000000000.png",
		},
		Meta: sampleTramitarMeta(),
	}
}

func sampleTramitarCloseResult() app.TramitarActionResultEnvelope {
	return app.TramitarActionResultEnvelope{
		Action: app.TramitarActionResult{
			SessionID: "0123456789abcdef0123456789abcdef",
			TramiteID: "tramen-de-prueba",
			Phase:     "form",
			Closed:    true,
			Next:      "El trámite se hace con la sesión abierta: abre otra con start cuando lo necesites.",
			Notice:    "Se ha cerrado la sesión y se ha borrado todo: el perfil del navegador, las capturas y el fichero con la URL de conexión.",
		},
		Meta: sampleTramitarMeta(),
	}
}

// sampleTramitarMeta is the meta block the session goldens pin.
func sampleTramitarMeta() output.Meta {
	return output.Meta{
		Source:      "tramitar",
		SourceURL:   "local://alicante-cli/tramitar",
		RetrievedAt: tramitarSessionClock.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(tramitarSessionClock.Add(30 * time.Second))
}

// TestTramitarStartEmptyCatalogExitCodeFour: with an injected empty catalog,
// start answers not_found (4), in text on stderr and as the §6.3 envelope on
// stdout with --json.
func TestTramitarStartEmptyCatalogExitCodeFour(t *testing.T) {
	withEmptyTramitarCatalogApp(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	stdout, stderr, code := runMain("procedures", "do", "start", "empadronamiento")
	if code != 4 {
		t.Fatalf("start on an empty catalog: exit %d, want 4\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "recorrerlo de verdad") {
		t.Errorf("the message does not say the walkthrough rule: %q", stderr)
	}
	checkGolden(t, "do-session-start-not-found.txt", stderr)
	stdout, _, code = runMain("tramitar", "iniciar", "empadronamiento", "--json")
	if code != 4 {
		t.Fatalf("tramitar iniciar --json on an empty catalog: exit %d, want 4", code)
	}
	checkGolden(t, "do-session-start-not-found.json", stdout)
}

// TestTramitarSessionErrorExitCodes: the observed exit codes of the session
// error paths with the real app: unknown session is 4, bad arguments are 2.
func TestTramitarSessionErrorExitCodes(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	// Unknown session, every command and its Spanish alias.
	for _, args := range [][]string{
		{"procedures", "do", "status", "sesion-que-no-existe"},
		{"tramitar", "estado", "sesion-que-no-existe"},
		{"tramitar", "cerrar", "sesion-que-no-existe"},
		{"tramitar", "captura", "sesion-que-no-existe"},
		{"tramitar", "pulsar", "sesion-que-no-existe", "Enviar"},
		{"tramitar", "rellenar", "sesion-que-no-existe", "--data", "{}"},
	} {
		_, stderr, code := runMain(args...)
		if code != 4 {
			t.Errorf("alicante %v: exit %d, want 4 (stderr %q)", args, code, stderr)
		}
		if !strings.Contains(stderr, "no existe") {
			t.Errorf("alicante %v: the message does not say the session does not exist: %q", args, stderr)
		}
	}
	// The golden of the unknown session, text and JSON.
	_, stderr, _ := runMain("procedures", "do", "status", "sesion-que-no-existe")
	checkGolden(t, "do-session-status-not-found.txt", stderr)
	stdout, _, code := runMain("tramitar", "estado", "sesion-que-no-existe", "--json")
	if code != 4 {
		t.Fatalf("status --json unknown: exit %d, want 4", code)
	}
	checkGolden(t, "do-session-status-not-found.json", stdout)
	// fill without --data: usage (2).
	_, stderr, code = runMain("procedures", "do", "fill", tramitarSessionID)
	if code != 2 {
		t.Fatalf("fill without --data: exit %d, want 2\nstderr: %s", code, stderr)
	}
	if !strings.Contains(stderr, "--data") {
		t.Errorf("the message does not name --data: %q", stderr)
	}
	checkGolden(t, "do-session-fill-usage.txt", stderr)
	// click without the button text: usage (2).
	_, stderr, code = runMain("procedures", "do", "click", tramitarSessionID)
	if code != 2 {
		t.Fatalf("click without text: exit %d, want 2\nstderr: %s", code, stderr)
	}
	checkGolden(t, "do-session-click-usage.txt", stderr)
	// Invalid provider: usage (2), and the message names the valid ones.
	_, stderr, code = runMain("procedures", "do", "start", "tramen-de-prueba", "--provider", "nope")
	if code != 2 {
		t.Fatalf("start with an invalid --provider: exit %d, want 2\nstderr: %s", code, stderr)
	}
	if !strings.Contains(stderr, "local") || !strings.Contains(stderr, "cdp") {
		t.Errorf("the message does not name the providers: %q", stderr)
	}
	checkGolden(t, "do-session-provider-usage.txt", stderr)
	// Invalid TTL: usage (2), with the range in the message.
	_, stderr, code = runMain("procedures", "do", "start", "tramen-de-prueba", "--ttl-minutes", "3")
	if code != 2 {
		t.Fatalf("start with an invalid --ttl-minutes: exit %d, want 2\nstderr: %s", code, stderr)
	}
	if !strings.Contains(stderr, "5") || !strings.Contains(stderr, "60") {
		t.Errorf("the message does not name the TTL range: %q", stderr)
	}
	checkGolden(t, "do-session-ttl-usage.txt", stderr)
	// browserbase: browser_unavailable (6) with the honest no-go (no remote
	// browser; local or cdp opens the start URL in the person's browser, or
	// the handoff), no TRAMITA-06 promise.
	_, stderr, code = runMain("procedures", "do", "start", "tramen-de-prueba", "--provider", "browserbase")
	if code != 6 {
		t.Fatalf("start with --provider browserbase: exit %d, want 6\nstderr: %s", code, stderr)
	}
	lower := strings.ToLower(stderr)
	for _, banned := range []string{"tramita-06", "todavía", "pendiente"} {
		if strings.Contains(lower, banned) {
			t.Errorf("the message still promises a pending task (%q): %q", banned, stderr)
		}
	}
	for _, want := range []string{"no se ofrece", "navegador remoto", "local", "cdp", "handoff"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the message %q does not say %q", stderr, want)
		}
	}
	checkGolden(t, "do-session-browserbase.txt", stderr)
}

// TestTramitarSessionAliasesReachTheLifecycle: the Spanish aliases drive the
// same lifecycle as the English names.
func TestTramitarSessionAliasesReachTheLifecycle(t *testing.T) {
	dir, driver := withTramitarSessionApp(t)
	placeSession(t, dir, tramitarSessionID)
	stdout, _, code := runMain("tramitar", "estado", tramitarSessionID)
	if code != 0 {
		t.Fatalf("tramitar estado: exit %d, want 0\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "Campos:") {
		t.Errorf("tramitar estado does not print the fields: %q", stdout)
	}
	stdout, _, code = runMain("tramitar", "rellenar", tramitarSessionID, "--data", `{"Apellidos":"García"}`)
	if code != 0 {
		t.Fatalf("tramitar rellenar: exit %d, want 0\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "[f1] Apellidos") {
		t.Errorf("tramitar rellenar does not name the filled field: %q", stdout)
	}
	driver.nextURL = "https://sede.ejemplo.es/tramite/justificante"
	stdout, _, code = runMain("tramitar", "pulsar", tramitarSessionID, "Enviar", "--confirm")
	if code != 0 {
		t.Fatalf("tramitar pulsar: exit %d, want 0\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "la página ha cambiado") {
		t.Errorf("tramitar pulsar does not say the page changed: %q", stdout)
	}
	stdout, _, code = runMain("tramitar", "captura", tramitarSessionID)
	if code != 0 {
		t.Fatalf("tramitar captura: exit %d, want 0\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "Captura guardada en") {
		t.Errorf("tramitar captura does not name the capture: %q", stdout)
	}
	stdout, _, code = runMain("tramitar", "cerrar", tramitarSessionID)
	if code != 0 {
		t.Fatalf("tramitar cerrar: exit %d, want 0\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "está cerrada") {
		t.Errorf("tramitar cerrar does not say the session closed: %q", stdout)
	}
}
