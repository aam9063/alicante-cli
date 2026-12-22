package app

// The tests of the tramitar sessions (TRAMITA-04): the session store (0700
// tree, 0600 files, TTL, cleanup) and the whole lifecycle of the six
// commands against a fake driver that applies the real guards of
// internal/tramitar, so every rejection code is the policy's, not an
// invention of the test. The real browser is exercised by internal/browser
// against the fake sede (build tag browser, ARRANQUE §10); nothing here
// opens Chrome.

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/tramitar"
	"github.com/aam9063/alicante-cli/internal/tramitar/catalog"
)

// fakeTramitarBrowser is the injectable driver of the session tests: the
// state of one page of a fake sede, with the same observable behaviour as a
// real browser session — the guards of internal/tramitar decide every read,
// write, click and capture, a dead session answers browser_unavailable, and
// the disconnect of one command never stops the browser of the next.
type fakeTramitarBrowser struct {
	sede    []string
	url     string
	fields  []TramitarField
	buttons []TramitarButton

	connURL string
	liveURL string
	// targetID is the CDP target id the fake exposes (JD-A-002).
	targetID string
	// nextURL is where the next click navigates; empty means the click does
	// not change the page (safeguard 9). mutateSameURL models a POST that
	// comes back to the same URL with a different page (the usual
	// TramitadorExt.jsp, JD-A-003): the URL stays, the page does not.
	nextURL       string
	mutateSameURL bool

	closed       bool
	disconnected bool
	terminated   bool
	closes       int

	filled map[string]string
}

func (d *fakeTramitarBrowser) alive() error {
	if d.closed {
		return errs.New(errs.TypeBrowserUnavailable,
			"La sesión de tramitar ya está cerrada: ábrela de nuevo o usa el handoff.")
	}
	return nil
}

func (d *fakeTramitarBrowser) tramitarFieldOf(f TramitarField) tramitar.Field {
	return tramitar.Field{Ref: f.Ref, Type: f.Type, Name: f.Name, Label: f.Label, Autocomplete: f.Autocomplete}
}

func (d *fakeTramitarBrowser) Navigate(rawURL string) error {
	if err := d.alive(); err != nil {
		return err
	}
	d.url = rawURL
	return nil
}

func (d *fakeTramitarBrowser) CurrentURL() (string, error) {
	if err := d.alive(); err != nil {
		return "", err
	}
	return d.url, nil
}

// Phase follows the same rule as internal/browser: the URL verdict decides
// first, then the act named by the path, then the buttons, then the fields.
// The driver interface carries the phase as its string so the layer of
// internal/cli can implement a fake without naming a tramitar type.
func (d *fakeTramitarBrowser) Phase() (string, error) {
	phase, err := d.phaseOf()
	return string(phase), err
}

func (d *fakeTramitarBrowser) phaseOf() (tramitar.Phase, error) {
	if err := d.alive(); err != nil {
		return "", err
	}
	switch tramitar.ClassifyURL(d.url, d.sede) {
	case tramitar.URLIdentification:
		return tramitar.PhaseIdentification, nil
	case tramitar.URLOutside:
		return tramitar.PhaseOutside, nil
	}
	if err := tramitar.GuardRead(d.url, d.sede); err != nil {
		return "", err
	}
	for _, token := range tramitar.Tokenize(urlPathOf(d.url)) {
		switch token {
		case "firma", "firmar", "signar", "signatura", "sign":
			return tramitar.PhaseSignature, nil
		case "justificante", "justificant", "resguardo", "receipt":
			return tramitar.PhaseReceipt, nil
		}
	}
	for _, b := range d.buttons {
		if tramitar.ClassifyButton(b.Label) == tramitar.ButtonSignature {
			return tramitar.PhaseSignature, nil
		}
	}
	if len(d.fields) > 0 {
		return tramitar.PhaseForm, nil
	}
	return tramitar.PhasePage, nil
}

func (d *fakeTramitarBrowser) Fields() ([]TramitarField, error) {
	if err := d.alive(); err != nil {
		return nil, err
	}
	if err := tramitar.GuardRead(d.url, d.sede); err != nil {
		return nil, err
	}
	return append([]TramitarField{}, d.fields...), nil
}

func (d *fakeTramitarBrowser) Buttons() ([]TramitarButton, error) {
	if err := d.alive(); err != nil {
		return nil, err
	}
	if err := tramitar.GuardRead(d.url, d.sede); err != nil {
		return nil, err
	}
	return append([]TramitarButton{}, d.buttons...), nil
}

func (d *fakeTramitarBrowser) Fill(ref string, value string) error {
	if err := d.alive(); err != nil {
		return err
	}
	var live *TramitarField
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
	if err := tramitar.GuardWrite(d.url, d.sede, d.tramitarFieldOf(*live)); err != nil {
		return err
	}
	if d.filled == nil {
		d.filled = map[string]string{}
	}
	d.filled[ref] = value
	return nil
}

func (d *fakeTramitarBrowser) Click(label string, confirm bool) (bool, error) {
	if err := d.alive(); err != nil {
		return false, err
	}
	if err := tramitar.GuardClick(d.url, d.sede, label, confirm); err != nil {
		return false, err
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
	if d.nextURL != "" {
		d.url = d.nextURL
		return true, nil
	}
	// The change verdict of the fake: a navigation is a change; a POST that
	// comes back to the same URL with a different page is also a change
	// (JD-A-003); an identical page is not.
	return d.mutateSameURL, nil
}

func (d *fakeTramitarBrowser) Shot(path string) error {
	if err := d.alive(); err != nil {
		return err
	}
	if err := tramitar.GuardShot(d.url, d.sede); err != nil {
		return err
	}
	return os.WriteFile(path, []byte("png-de-prueba"), 0o600)
}

func (d *fakeTramitarBrowser) LiveURL() (string, bool) {
	if strings.TrimSpace(d.liveURL) == "" {
		return "", false
	}
	return d.liveURL, true
}

func (d *fakeTramitarBrowser) ConnectionURL() (string, bool) {
	if d.connURL == "" {
		return "", false
	}
	return d.connURL, true
}

// TargetID answers the fake tab id the record stores at start; the empty
// fake behaves like a driver with no target yet.
func (d *fakeTramitarBrowser) TargetID() (string, bool) {
	if d.targetID == "" {
		return "", false
	}
	return d.targetID, true
}

func (d *fakeTramitarBrowser) Disconnect() error {
	d.disconnected = true
	d.closes++
	return nil
}

func (d *fakeTramitarBrowser) Terminate() error {
	d.terminated = true
	d.closed = true
	d.closes++
	return nil
}

// urlPathOf is the lowercased path of a URL, as the phase rule reads it.
func urlPathOf(raw string) string {
	i := strings.Index(raw, "://")
	if i < 0 {
		return ""
	}
	rest := raw[i+3:]
	if j := strings.Index(rest, "/"); j >= 0 {
		return strings.ToLower(rest[j:])
	}
	return ""
}

// tramitarSessionsFixture is one test world: an injectable catalog with one
// entry, an injectable driver factory that always answers the same fake
// browser, a temporary sessions dir and a controllable clock.
type tramitarSessionsFixture struct {
	dir    string
	clock  time.Time
	driver *fakeTramitarBrowser
	app    *App
	opens  int
	// lastOpts is the options of the last driver open, so a test can pin
	// what the reconnect asked for (the stored endpoint and target, JD-A-002
	// and JD-A-006).
	lastOpts TramitarDriverOptions
}

// tramitarSessionEntry is the openly fictional entry the session tests use:
// never registered in the real catalog.
func tramitarSessionEntry(startURL string) catalog.Entry {
	return catalog.Entry{
		ID:             "tramen-de-prueba",
		Name:           "Trámite de prueba",
		Summary:        "Un trámite ficticio para los tests, nunca registrado.",
		StartURL:       startURL,
		SedeDomains:    []string{"sede.ejemplo.es"},
		NeedsSignature: true,
	}
}

func newTramitarSessionsFixture(t *testing.T, startURL string) *tramitarSessionsFixture {
	t.Helper()
	f := &tramitarSessionsFixture{
		dir:   t.TempDir(),
		clock: tramitarFixedClock,
		driver: &fakeTramitarBrowser{
			sede:     []string{"sede.ejemplo.es"},
			connURL:  "ws://127.0.0.1:9222/devtools/browser/fake-id-12345",
			targetID: tramitarFakeTargetID,
		},
	}
	a := New("0.1.0-test",
		WithTramitarCatalog(fakeTramitarCatalog{entries: []catalog.Entry{tramitarSessionEntry(startURL)}}),
		WithTramitarCDPEnv(func() string { return "" }),
		WithClock(func() time.Time { return f.clock }),
		WithTramitarSessionsDir(f.dir),
		WithTramitarBrowserFactory(func(opts TramitarDriverOptions) (TramitarDriver, error) {
			f.opens++
			f.lastOpts = opts
			return f.driver, nil
		}))
	f.app = a
	return f
}

// advance moves the fixture clock forward.
func (f *tramitarSessionsFixture) advance(d time.Duration) { f.clock = f.clock.Add(d) }

// tramitarFakeTargetID is the CDP target id the fake driver exposes.
const tramitarFakeTargetID = "tar-0123456789abcdef"

// sessionDirOf is the directory of one session inside the fixture: the
// injected sessions dir is the root itself, so a session is a child of it.
func (f *tramitarSessionsFixture) sessionDirOf(id string) string {
	return filepath.Join(f.dir, id)
}

// start opens a session in the fixture and answers the result.
func (f *tramitarSessionsFixture) start(t *testing.T) TramitarStartResult {
	t.Helper()
	res, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba"})
	if err != nil {
		t.Fatalf("TramitarStart: %v", err)
	}
	return res
}

// typedOf asserts that err is the typed error the caller expects.
func typedOf(t *testing.T, err error, want errs.Type, wantCode int) *errs.Error {
	t.Helper()
	if err == nil {
		t.Fatalf("want a typed error %s, got nil", want)
	}
	e, ok := err.(*errs.Error)
	if !ok {
		t.Fatalf("want *errs.Error, got %T: %v", err, err)
	}
	if e.Type != want {
		t.Fatalf("error type = %s, want %s (%v)", e.Type, want, err)
	}
	if code := errs.ExitCode(e.Type); code != wantCode {
		t.Fatalf("exit code for %s = %d, want %d", e.Type, code, wantCode)
	}
	if e.Message == "" {
		t.Fatal("the typed error carries no Spanish message")
	}
	return e
}

// TestTramitarStartCreatesThePrivateTree: the session lives in 0700
// directories with 0600 files, the connection URL only in its file, and the
// answer never carries it.
func TestTramitarStartCreatesThePrivateTree(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	f.driver.url = "https://sede.ejemplo.es/tramite"
	res := f.start(t)
	if res.Session.ID == "" {
		t.Fatal("the answer carries no session id")
	}
	if res.Session.Provider != "local" {
		t.Errorf("provider = %q, want local", res.Session.Provider)
	}
	if res.Session.LiveURL != "" {
		t.Errorf("a local session carries no live view URL, got %q", res.Session.LiveURL)
	}
	sessionDir := f.sessionDirOf(res.Session.ID)
	// The connection URL never reaches the answer, in any form.
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "ws://") || strings.Contains(string(raw), "9222") {
		t.Errorf("the answer leaks the connection URL: %s", raw)
	}
	// The 0600 connection file holds it, and nothing else does.
	connRaw, err := os.ReadFile(filepath.Join(sessionDir, "conexion"))
	if err != nil {
		t.Fatalf("reading the connection file: %v", err)
	}
	if !strings.Contains(string(connRaw), "ws://127.0.0.1:9222") {
		t.Errorf("the connection file does not hold the endpoint: %q", connRaw)
	}
	wantPrivateFile(t, filepath.Join(sessionDir, "conexion"), "the connection file")
	wantPrivateFile(t, filepath.Join(sessionDir, "sesion.json"), "the record file")
	wantPrivateDir(t, sessionDir, "the session dir")
	wantPrivateDir(t, filepath.Join(sessionDir, "perfil"), "the profile dir")
	wantPrivateDir(t, filepath.Join(sessionDir, "capturas"), "the shots dir")
	// The record carries what the next command needs.
	rec, err := os.ReadFile(filepath.Join(sessionDir, "sesion.json"))
	if err != nil {
		t.Fatalf("reading the record: %v", err)
	}
	var stored tramitarSessionRecord
	if err := json.Unmarshal(rec, &stored); err != nil {
		t.Fatalf("the record does not parse: %v\n%s", err, rec)
	}
	if stored.TramiteID != "tramen-de-prueba" || stored.Provider != "local" {
		t.Errorf("the record names the wrong trámite or provider: %+v", stored)
	}
	if stored.TTLMinutes != tramitar.DefaultSessionMinutes {
		t.Errorf("ttl = %d, want the default %d", stored.TTLMinutes, tramitar.DefaultSessionMinutes)
	}
	if want := tramitarFixedClock.Add(20 * time.Minute); !stored.ExpiresAt.Equal(want) {
		t.Errorf("expires_at = %v, want %v", stored.ExpiresAt, want)
	}
	// The id is 32 hex characters, crypto/rand.
	if !tramitarSessionIDPattern.MatchString(res.Session.ID) {
		t.Errorf("the session id %q is not 32 hex characters", res.Session.ID)
	}
	// The ids never repeat.
	other := f.start(t)
	if other.Session.ID == res.Session.ID {
		t.Error("two starts answered the same id")
	}
}

// TestTramitarStartEmptyCatalogIsNotFound: with an injected empty catalog,
// start answers not_found (4) with the honest walkthrough notice, and no
// session directory is created.
func TestTramitarStartEmptyCatalogIsNotFound(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	f.app.tramitarCatalog = fakeTramitarCatalog{}
	_, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "empadronamiento"})
	e := typedOf(t, err, errs.TypeNotFound, 4)
	if !strings.Contains(e.Message, "recorrerlo de verdad") {
		t.Errorf("the message does not say the walkthrough rule: %q", e.Message)
	}
	if entries, _ := os.ReadDir(f.dir); len(entries) != 0 {
		t.Errorf("the empty catalog left %d entries behind", len(entries))
	}
}

// TestTramitarStartUnknownTramiteListsNothing: an unknown id with a served
// catalog names the available ids.
func TestTramitarStartUnknownTramiteListsNothing(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	_, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "otro-tramite"})
	e := typedOf(t, err, errs.TypeNotFound, 4)
	if !strings.Contains(e.Message, "tramen-de-prueba") {
		t.Errorf("the message does not name the available id: %q", e.Message)
	}
}

// TestTramitarStartRejectsBrowserbase: browserbase is accepted as a name but
// no remote browser or autonomous trámite is offered: browser_unavailable
// (6) with a message that says the truth (local or cdp opens the start URL
// in the person's browser, or the handoff), with no TRAMITA-06 promise and
// no session created.
func TestTramitarStartRejectsBrowserbase(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	_, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba", Provider: "browserbase"})
	e := typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	lower := strings.ToLower(e.Message)
	for _, banned := range []string{"tramita-06", "todavía", "pendiente"} {
		if strings.Contains(lower, banned) {
			t.Errorf("the message still promises a pending task (%q): %q", banned, e.Message)
		}
	}
	for _, want := range []string{"no se ofrece", "navegador remoto", "local", "cdp", "handoff"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the message %q does not say %q", e.Message, want)
		}
	}
	if entries, _ := os.ReadDir(f.dir); len(entries) != 0 {
		t.Errorf("a rejected provider left %d entries behind", len(entries))
	}
}

// TestTramitarSessionsCleanRemovesTheWholeRoot: the clean deletes the whole
// sessions root (ficha, conexión, perfil and capturas) and answers how many
// session directories it removed, stopping the local browser best-effort.
func TestTramitarSessionsCleanRemovesTheWholeRoot(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	f.driver.url = "https://sede.ejemplo.es/tramite"
	f.start(t)
	f.start(t)
	removed, err := f.app.TramitarSessionsClean()
	if err != nil {
		t.Fatalf("TramitarSessionsClean: %v", err)
	}
	if removed != 2 {
		t.Errorf("removed = %d, want 2", removed)
	}
	if _, err := os.Stat(f.dir); !os.IsNotExist(err) {
		t.Errorf("the sessions root still exists after clean: %v", err)
	}
	if !f.driver.terminated {
		t.Error("the local browser of the sessions was not stopped")
	}
}

// TestTramitarSessionsCleanWithAnAbsentRootIsFine: no sesiones root is not
// an error: there is nothing to remove.
func TestTramitarSessionsCleanWithAnAbsentRootIsFine(t *testing.T) {
	a := New("0.1.0-test", WithTramitarSessionsDir(filepath.Join(t.TempDir(), "no-existe")))
	removed, err := a.TramitarSessionsClean()
	if err != nil {
		t.Fatalf("TramitarSessionsClean: %v", err)
	}
	if removed != 0 {
		t.Errorf("removed = %d, want 0", removed)
	}
}

// TestTramitarSessionsCleanIgnoresAGoneBrowser: a browser that no longer
// answers never fails the clean; the session directory is deleted anyway.
func TestTramitarSessionsCleanIgnoresAGoneBrowser(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	f.driver.url = "https://sede.ejemplo.es/tramite"
	f.start(t)
	f.app.tramitarOpen = func(TramitarDriverOptions) (TramitarDriver, error) {
		return nil, errs.New(errs.TypeBrowserUnavailable, "el navegador ya no está")
	}
	removed, err := f.app.TramitarSessionsClean()
	if err != nil {
		t.Fatalf("TramitarSessionsClean: %v", err)
	}
	if removed != 1 {
		t.Errorf("removed = %d, want 1", removed)
	}
	if _, err := os.Stat(f.dir); !os.IsNotExist(err) {
		t.Errorf("the sessions root still exists after clean: %v", err)
	}
}

// stallTCPListener opens a loopback port that accepts connections and never
// answers them: a DevTools endpoint that is up but does not speak, without
// any network beyond this machine (JD-A-002).
func stallTCPListener(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening on the loopback: %v", err)
	}
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, conn := range conns {
			_ = conn.Close()
		}
	})
	return ln.Addr().String()
}

// placeStalledCDPSession lays out one session whose record and 0600
// connection file name the given cdp endpoint: the real browser.Open path is
// taken, never the injected fake.
func placeStalledCDPSession(t *testing.T, root, ws string) string {
	t.Helper()
	id := strings.Repeat("a", 32)
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(filepath.Join(dir, "perfil"), 0o700); err != nil {
		t.Fatalf("creating the profile dir: %v", err)
	}
	record := `{"id":"` + id + `","tramite_id":"empadronamiento","tramite_name":"Certificado de empadronamiento","provider":"cdp","created_at":"2026-12-21T10:00:00Z","expires_at":"2026-12-21T10:20:00Z","ttl_minutes":5,"phase":"form","sede_domains":["sede.ejemplo.es"]}`
	if err := os.WriteFile(filepath.Join(dir, "sesion.json"), []byte(record), 0o600); err != nil {
		t.Fatalf("writing the record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "conexion"), []byte(ws+"\n"), 0o600); err != nil {
		t.Fatalf("writing the connection file: %v", err)
	}
	return dir
}

// TestTramitarSessionsCleanDoesNotWaitForTheSessionTTL pins JD-A-002: the
// best-effort browser stop of the clean is bounded by the short cleanup
// timeout, so a stored cdp session whose ALICANTE_BROWSER_CDP points to an
// endpoint that does not answer does not hold the clean for the record TTL
// (5 minutes here). Loopback only: nothing leaves the machine.
func TestTramitarSessionsCleanDoesNotWaitForTheSessionTTL(t *testing.T) {
	ws := "ws://" + stallTCPListener(t) + "/devtools/browser/hang"
	t.Setenv("ALICANTE_BROWSER_CDP", ws)
	root := t.TempDir()
	dir := placeStalledCDPSession(t, root, ws)
	a := New("0.1.0-test", WithTramitarSessionsDir(root))
	start := time.Now()
	removed, err := a.TramitarSessionsClean()
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("TramitarSessionsClean: %v", err)
	}
	if removed != 1 {
		t.Errorf("removed = %d, want 1", removed)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the session directory survived the clean: %v", err)
	}
	if elapsed > 6*time.Second {
		t.Fatalf("the clean waited %v for an endpoint that does not answer: the browser stop must be bounded by the short cleanup timeout, not by the record TTL", elapsed)
	}
}

// TestTramitarSessionsCleanRefusesASymlinkedRoot pins JD-A-003: a sesiones
// root that is a symlink is refused by the clean, never followed, so the
// contents of its target are not touched.
func TestTramitarSessionsCleanRefusesASymlinkedRoot(t *testing.T) {
	target := t.TempDir()
	targetSession := filepath.Join(target, strings.Repeat("b", 32))
	if err := os.MkdirAll(filepath.Join(targetSession, "perfil"), 0o700); err != nil {
		t.Fatalf("creating the target session: %v", err)
	}
	if err := os.WriteFile(filepath.Join(targetSession, "sesion.json"), []byte(`{"id":"`+strings.Repeat("b", 32)+`"}`), 0o600); err != nil {
		t.Fatalf("writing the target record: %v", err)
	}
	root := filepath.Join(t.TempDir(), "sesiones")
	if err := os.Symlink(target, root); err != nil {
		t.Skipf("symlinks are not available here: %v", err)
	}
	a := New("0.1.0-test", WithTramitarSessionsDir(root))
	removed, err := a.TramitarSessionsClean()
	if err == nil {
		t.Fatal("TramitarSessionsClean followed a symlinked sessions root")
	}
	e := typedOf(t, err, errs.TypeInternal, 1)
	if !strings.Contains(strings.ToLower(e.Message), "enlace simbólico") {
		t.Errorf("the refusal does not name the symlink: %q", e.Message)
	}
	if removed != 0 {
		t.Errorf("removed = %d, want 0", removed)
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 1 {
		t.Errorf("the clean touched the target of the symlink: %d entries, err %v", len(entries), err)
	}
	if _, err := os.Stat(targetSession); err != nil {
		t.Errorf("the target session was deleted through the symlink: %v", err)
	}
}

// TestTramitarStartRejectsUnknownProvider: an unknown provider is a usage
// error (2) before any file exists.
func TestTramitarStartRejectsUnknownProvider(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	_, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba", Provider: "nope"})
	typedOf(t, err, errs.TypeUsage, 2)
	if entries, _ := os.ReadDir(f.dir); len(entries) != 0 {
		t.Errorf("an invalid provider left %d entries behind", len(entries))
	}
}

// TestTramitarStartRejectsOutOfRangeTTL: the TTL is tramitar.SessionTTL's
// to validate: 0 means the default, and anything outside 5..60 is usage (2).
func TestTramitarStartRejectsOutOfRangeTTL(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	for _, ttl := range []int{3, 61, -5} {
		_, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba", TTLMinutes: ttl})
		typedOf(t, err, errs.TypeUsage, 2)
	}
	// Inside the range, the record carries it.
	res, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba", TTLMinutes: 45})
	if err != nil {
		t.Fatalf("start with a valid ttl: %v", err)
	}
	if res.Session.TTLMinutes != 45 {
		t.Errorf("ttl = %d, want 45", res.Session.TTLMinutes)
	}
}

// TestTramitarStartSurfacesLiveURLOnlyForRemote: the live view URL the
// person gave in ALICANTE_BROWSER_LIVE_URL only comes out for a remote
// provider; local opens the window on this machine and carries none.
func TestTramitarStartSurfacesLiveURLOnlyForRemote(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	f.driver.liveURL = "https://live.ejemplo.es/vista"
	// Remote: cdp.
	res, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba", Provider: "cdp"})
	if err != nil {
		t.Fatalf("cdp start: %v", err)
	}
	if res.Session.Provider != "cdp" {
		t.Errorf("provider = %q, want cdp", res.Session.Provider)
	}
	if res.Session.LiveURL != f.driver.liveURL {
		t.Errorf("live_url = %q, want %q", res.Session.LiveURL, f.driver.liveURL)
	}
	// Local: the window is here, no live view is served.
	res, err = f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba"})
	if err != nil {
		t.Fatalf("local start: %v", err)
	}
	if res.Session.LiveURL != "" {
		t.Errorf("a local session surfaced a live URL: %q", res.Session.LiveURL)
	}
}

// TestTramitarStartFailureLeavesNothing: a browser that does not open leaves
// no session directory behind.
func TestTramitarStartFailureLeavesNothing(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	f.app.tramitarOpen = func(TramitarDriverOptions) (TramitarDriver, error) {
		return nil, errs.New(errs.TypeBrowserUnavailable,
			"El navegador no arranca; sin navegador no hay sesión de tramitar: revisa la instalación o usa el handoff, que siempre funciona.")
	}
	_, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba"})
	typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if entries, _ := os.ReadDir(f.dir); len(entries) != 0 {
		t.Errorf("a failed start left %d entries behind", len(entries))
	}
}

// TestTramitarSessionsRootHonoursXDG: without an injected directory the
// sessions live in sesiones/ under the app data dir, and XDG_DATA_HOME moves
// the whole tree, so a test never writes the real data dir of the owner.
func TestTramitarSessionsRootHonoursXDG(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	a := New("0.1.0-test")
	root, err := a.tramitarSessionsRoot()
	if err != nil {
		t.Fatalf("tramitarSessionsRoot: %v", err)
	}
	if filepath.Base(root) != "sesiones" {
		t.Errorf("the sessions root is %q, want a sesiones directory", root)
	}
	if !strings.HasPrefix(root, tmp) {
		t.Errorf("the sessions root %q ignores XDG_DATA_HOME %q", root, tmp)
	}
	// Nothing was created anywhere: resolving a path touches no filesystem.
	if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
		t.Errorf("resolving the root created %d entries in the data dir", len(entries))
	}
}

// wantPrivateDir asserts 0700; on Windows the Go permission bits do not carry
// the 0700 distinction, so the check only runs off Windows (the CI runners
// are Linux and they enforce it).
func wantPrivateDir(t *testing.T, path, what string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skipf("on Windows the 0700 permission bits of %s are not observable; the runners enforce it", what)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if info.IsDir() && info.Mode().Perm() != 0o700 {
		t.Errorf("%s (%s) has perm %o, want 700", what, path, info.Mode().Perm())
	}
}

// wantPrivateFile asserts 0600; same Windows note as wantPrivateDir.
func wantPrivateFile(t *testing.T, path, what string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skipf("on Windows the 0600 permission bits of %s are not observable; the runners enforce it", what)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if info.IsDir() || info.Mode().Perm() != 0o600 {
		t.Errorf("%s (%s) has perm %o, want 600", what, path, info.Mode().Perm())
	}
}

// TestTramitarUnknownSessionIsNotFound: every session command answers
// not_found (4) for an id that is not a session, and touches nothing.
func TestTramitarUnknownSessionIsNotFound(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	ids := []string{"sesion-que-no-existe", "con/sep", "..", strings.Repeat("a", 32)}
	for _, id := range ids {
		if _, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: id}); errs.ExitCode(errTypeOf(err)) != 4 {
			t.Errorf("status %q: exit %v, want 4", id, err)
		}
		if _, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: id, Data: "{}"}); err == nil || errs.ExitCode(errTypeOf(err)) != 4 {
			t.Errorf("fill %q: exit %v, want 4", id, err)
		}
		if _, err := f.app.TramitarClick(context.Background(), TramitarClickQuery{Session: id, Text: "Enviar"}); err == nil || errs.ExitCode(errTypeOf(err)) != 4 {
			t.Errorf("click %q: exit %v, want 4", id, err)
		}
		if _, err := f.app.TramitarShot(context.Background(), TramitarSessionQuery{Session: id}); err == nil || errs.ExitCode(errTypeOf(err)) != 4 {
			t.Errorf("shot %q: exit %v, want 4", id, err)
		}
		if _, err := f.app.TramitarClose(context.Background(), TramitarSessionQuery{Session: id}); err == nil || errs.ExitCode(errTypeOf(err)) != 4 {
			t.Errorf("close %q: exit %v, want 4", id, err)
		}
	}
	// An empty session id is a usage error (2): the caller gave no session.
	if _, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: ""}); errs.ExitCode(errTypeOf(err)) != 2 {
		t.Errorf("status with an empty id: exit %v, want 2", err)
	}
	if f.opens != 0 {
		t.Errorf("an unknown session opened the browser factory %d times", f.opens)
	}
	if entries, _ := os.ReadDir(f.dir); len(entries) != 0 {
		t.Errorf("unknown sessions left %d entries behind", len(entries))
	}
}

// errTypeOf is the type of a typed error, internal for anything else.
func errTypeOf(err error) errs.Type {
	if e, ok := err.(*errs.Error); ok {
		return e.Type
	}
	return errs.TypeInternal
}

// TestTramitarExpiredSessionCleansItselfUp: an operation on a session past
// its TTL answers browser_unavailable (6) and deletes the session directory.
func TestTramitarExpiredSessionCleansItselfUp(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	res := f.start(t)
	sessionDir := f.sessionDirOf(res.Session.ID)
	if _, err := os.Stat(sessionDir); err != nil {
		t.Fatalf("the session dir is missing: %v", err)
	}
	f.advance(20*time.Minute + time.Second)
	_, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if _, err := os.Stat(sessionDir); !os.IsNotExist(err) {
		t.Errorf("the expired session dir is still there: %v", err)
	}
	// Safeguard 7 covers the browser too (JD-A-001): the local Chrome the
	// CLI launched must be stopped in the same cleanup, because its 0600
	// connection file goes away with the directory and nothing could stop
	// it afterwards.
	if !f.driver.terminated {
		t.Error("the expiry cleanup did not stop the local browser the session left running (JD-A-001)")
	}
	// The cleanup only needs the browser, not the tab of the record: it
	// reconnects without a target id, so the tab being gone cannot stop it.
	if f.lastOpts.TargetID != "" {
		t.Errorf("the expiry cleanup asked for target %q, want none", f.lastOpts.TargetID)
	}
	if f.lastOpts.Provider != "local" {
		t.Errorf("the expiry cleanup reconnect provider = %q, want the one of the session", f.lastOpts.Provider)
	}
	// Inside the TTL the session is alive.
	f2 := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	res2 := f2.start(t)
	f2.advance(19 * time.Minute)
	if _, err := f2.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res2.Session.ID}); err != nil {
		t.Fatalf("status inside the TTL: %v", err)
	}
}

// TestTramitarCorruptRecordCleansItselfUp: a ficha that cannot be parsed is
// not a session the caller can resume (JD-A-005): it answers
// browser_unavailable (6) with the Spanish message, and it is cleaned like a
// caducada, stopping the browser a readable connection file still names.
func TestTramitarCorruptRecordCleansItselfUp(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	id := strings.Repeat("b", 32)
	sessionDir := f.sessionDirOf(id)
	if err := os.MkdirAll(filepath.Join(sessionDir, "perfil"), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, tramitarRecordFile), []byte("{no soy json"), 0o600); err != nil {
		t.Fatalf("record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, tramitarConnectionFile), []byte(f.driver.connURL+"\n"), 0o600); err != nil {
		t.Fatalf("conexion: %v", err)
	}
	_, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: id})
	e := typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if !strings.Contains(e.Message, "no se puede leer") {
		t.Errorf("the message does not say the record is unreadable: %q", e.Message)
	}
	if !strings.Contains(e.Message, "se ha cerrado") {
		t.Errorf("the message does not say the session was closed: %q", e.Message)
	}
	if _, err := os.Stat(sessionDir); !os.IsNotExist(err) {
		t.Errorf("the unreadable session dir is still there: %v", err)
	}
	if !f.driver.terminated {
		t.Error("the cleanup of an unreadable record did not stop the local browser (JD-A-005)")
	}
	if f.opens != 1 {
		t.Errorf("the cleanup opened the browser factory %d times, want 1", f.opens)
	}
}

// TestTramitarCorruptRecordRemoteConnectionDetachesOnly: a connection URL
// that is not a loopback DevTools endpoint of this machine was attached from
// outside; the cleanup of an unreadable record only detaches it, it never
// stops a browser that was not this CLI's to stop.
func TestTramitarCorruptRecordRemoteConnectionDetachesOnly(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	id := strings.Repeat("c", 32)
	sessionDir := f.sessionDirOf(id)
	if err := os.MkdirAll(filepath.Join(sessionDir, "perfil"), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, tramitarRecordFile), []byte("no soy json"), 0o600); err != nil {
		t.Fatalf("record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, tramitarConnectionFile), []byte("ws://sede-remota.ejemplo.es:9222/devtools/browser/x\n"), 0o600); err != nil {
		t.Fatalf("conexion: %v", err)
	}
	_, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: id})
	typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if _, err := os.Stat(sessionDir); !os.IsNotExist(err) {
		t.Errorf("the unreadable session dir is still there: %v", err)
	}
	if f.driver.terminated {
		t.Error("the cleanup stopped a browser that was not launched by the CLI")
	}
}

// TestTramitarCorruptRecordWithoutConnectionCleansUp: with no readable
// connection file there is no browser to stop; the unreadable session is
// still cleaned up and answered with browser_unavailable (6), without ever
// opening the browser factory.
func TestTramitarCorruptRecordWithoutConnectionCleansUp(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	id := strings.Repeat("d", 32)
	sessionDir := f.sessionDirOf(id)
	if err := os.MkdirAll(filepath.Join(sessionDir, "perfil"), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, tramitarRecordFile), []byte("{no soy json"), 0o600); err != nil {
		t.Fatalf("record: %v", err)
	}
	_, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: id})
	typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if _, err := os.Stat(sessionDir); !os.IsNotExist(err) {
		t.Errorf("the unreadable session dir is still there: %v", err)
	}
	if f.opens != 0 {
		t.Errorf("the cleanup opened the browser factory %d times, want 0", f.opens)
	}
}

// TestTramitarReconnectLandsOnTheStoredTarget: start stores the CDP target
// id of the tab it opened (JD-A-002), and every later command reconnects to
// that exact tab, with the endpoint of the 0600 file and the provider of the
// original session (JD-A-006).
func TestTramitarReconnectLandsOnTheStoredTarget(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	rec, state, err := tramitarLoadRecord(tramitarSessionPathsOf(f.dir, res.Session.ID))
	if err != nil || state != recordOK {
		t.Fatalf("reading the record: %v (state=%v)", err, state)
	}
	if rec.TargetID != tramitarFakeTargetID {
		t.Errorf("the record stores target id %q, want %q", rec.TargetID, tramitarFakeTargetID)
	}
	if _, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res.Session.ID}); err != nil {
		t.Fatalf("status: %v", err)
	}
	if f.lastOpts.WSURL != f.driver.connURL {
		t.Errorf("the reconnect used endpoint %q, want the stored one", f.lastOpts.WSURL)
	}
	if f.lastOpts.TargetID != rec.TargetID {
		t.Errorf("the reconnect asked for target %q, want the stored one", f.lastOpts.TargetID)
	}
	if f.lastOpts.Provider != "local" {
		t.Errorf("the reconnect provider = %q, want the one of the session", f.lastOpts.Provider)
	}
}

// TestTramitarCloseDeletesEverything: close stops the browser of a local
// session and deletes the whole directory; a second close is not_found.
func TestTramitarCloseDeletesEverything(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	res := f.start(t)
	sessionDir := f.sessionDirOf(res.Session.ID)
	res2, err := f.app.TramitarClose(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	if err != nil {
		t.Fatalf("TramitarClose: %v", err)
	}
	if !res2.Action.Closed {
		t.Error("the close answer does not say closed")
	}
	if _, err := os.Stat(sessionDir); !os.IsNotExist(err) {
		t.Errorf("close left the session dir behind: %v", err)
	}
	if !f.driver.terminated {
		t.Error("close did not stop the browser of a local session")
	}
	// A second close is not_found (4), not an error of another kind.
	_, err = f.app.TramitarClose(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	typedOf(t, err, errs.TypeNotFound, 4)
}

// TestTramitarCloseRetriesRemovalUntilProfileIsGone: Chrome on Windows keeps
// flushing its profile for a moment after Terminate, so close retries the
// deletion with a short sleep until the directory is gone (JD-A-001).
func TestTramitarCloseRetriesRemovalUntilProfileIsGone(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	res := f.start(t)
	sessionDir := f.sessionDirOf(res.Session.ID)
	calls := 0
	f.app.tramitarRemove = func(dir string) error {
		calls++
		if calls < 3 {
			return &os.PathError{Op: "removeall", Path: dir, Err: os.ErrExist}
		}
		return os.RemoveAll(dir)
	}
	f.app.tramitarRemoveAttempts = 5
	f.app.tramitarRemoveDelay = time.Millisecond
	res2, err := f.app.TramitarClose(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	if err != nil {
		t.Fatalf("TramitarClose: %v", err)
	}
	if !res2.Action.Closed {
		t.Error("the close answer does not say closed")
	}
	if calls != 3 {
		t.Errorf("close called the remover %d times, want 3 (two failures and one success)", calls)
	}
	if _, err := os.Stat(sessionDir); !os.IsNotExist(err) {
		t.Errorf("close left the session dir behind after the retries: %v", err)
	}
	if !strings.Contains(res2.Action.Notice, "Se ha cerrado la sesión y se ha borrado todo") {
		t.Errorf("the success notice changed: %q", res2.Action.Notice)
	}
}

// TestTramitarCloseLeftoverDeletesConnectionAndNamesPath: when the directory
// still cannot be removed after the bounded retry, close removes at least the
// 0600 connection file and the record and answers an honest typed error that
// names the leftover path, never a generic internal error (JD-A-001).
func TestTramitarCloseLeftoverDeletesConnectionAndNamesPath(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	res := f.start(t)
	sessionDir := f.sessionDirOf(res.Session.ID)
	calls := 0
	f.app.tramitarRemove = func(dir string) error {
		calls++
		return &os.PathError{Op: "removeall", Path: dir, Err: os.ErrPermission}
	}
	f.app.tramitarRemoveAttempts = 3
	f.app.tramitarRemoveDelay = time.Millisecond
	_, err := f.app.TramitarClose(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	e := typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if !strings.Contains(e.Message, sessionDir) {
		t.Errorf("the error does not name the leftover path %q: %q", sessionDir, e.Message)
	}
	if calls != 3 {
		t.Errorf("close called the remover %d times, want the bounded 3", calls)
	}
	if _, err := os.Stat(filepath.Join(sessionDir, tramitarConnectionFile)); !os.IsNotExist(err) {
		t.Errorf("the 0600 connection file survived the failed cleanup (safeguard 7): %v", err)
	}
	if _, err := os.Stat(filepath.Join(sessionDir, tramitarRecordFile)); !os.IsNotExist(err) {
		t.Errorf("the record survived the failed cleanup: %v", err)
	}
}

// TestTramitarExpiredSessionRetriesRemoval: the self-cleanup of an expired
// session uses the same bounded retry as close (JD-A-001).
func TestTramitarExpiredSessionRetriesRemoval(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	res := f.start(t)
	sessionDir := f.sessionDirOf(res.Session.ID)
	calls := 0
	f.app.tramitarRemove = func(dir string) error {
		calls++
		if calls < 2 {
			return &os.PathError{Op: "removeall", Path: dir, Err: os.ErrExist}
		}
		return os.RemoveAll(dir)
	}
	f.app.tramitarRemoveAttempts = 4
	f.app.tramitarRemoveDelay = time.Millisecond
	f.advance(20*time.Minute + time.Second)
	_, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if calls != 2 {
		t.Errorf("the expiry cleanup called the remover %d times, want 2", calls)
	}
	if _, err := os.Stat(sessionDir); !os.IsNotExist(err) {
		t.Errorf("the expired session dir is still there after the retries: %v", err)
	}
}

// TestTramitarCorruptRecordLeftoverDeletesConnection: when the cleanup of an
// unreadable record cannot delete the whole directory, the 0600 connection
// file and the record are still gone (JD-A-001, safeguard 7).
func TestTramitarCorruptRecordLeftoverDeletesConnection(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	id := strings.Repeat("e", 32)
	sessionDir := f.sessionDirOf(id)
	if err := os.MkdirAll(filepath.Join(sessionDir, "perfil"), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, tramitarRecordFile), []byte("{no soy json"), 0o600); err != nil {
		t.Fatalf("record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, tramitarConnectionFile), []byte(f.driver.connURL+"\n"), 0o600); err != nil {
		t.Fatalf("conexion: %v", err)
	}
	f.app.tramitarRemove = func(dir string) error {
		return &os.PathError{Op: "removeall", Path: dir, Err: os.ErrPermission}
	}
	f.app.tramitarRemoveAttempts = 2
	f.app.tramitarRemoveDelay = time.Millisecond
	_, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: id})
	e := typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if !strings.Contains(e.Message, sessionDir) {
		t.Errorf("the cleanup error does not name the leftover path %q: %q", sessionDir, e.Message)
	}
	if _, err := os.Stat(filepath.Join(sessionDir, tramitarConnectionFile)); !os.IsNotExist(err) {
		t.Errorf("the 0600 connection file survived the failed cleanup (safeguard 7): %v", err)
	}
	if _, err := os.Stat(filepath.Join(sessionDir, tramitarRecordFile)); !os.IsNotExist(err) {
		t.Errorf("the record survived the failed cleanup: %v", err)
	}
}

// TestTramitarCloseOfAnAttachedBrowserDetachesOnly: the browser of a cdp
// session was already running and is not ours to kill; close detaches it and
// deletes the session directory.
func TestTramitarCloseOfAnAttachedBrowserDetachesOnly(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	if _, err := f.app.TramitarStart(context.Background(), TramitarStartQuery{ID: "tramen-de-prueba", Provider: "cdp"}); err != nil {
		t.Fatalf("cdp start: %v", err)
	}
	// Take the id of the record in the store (the fake driver has no per
	// session state; the record is what carries the provider).
	entries, err := os.ReadDir(f.dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("reading the sessions: %v (%d entries)", err, len(entries))
	}
	id := entries[0].Name()
	if _, err := f.app.TramitarClose(context.Background(), TramitarSessionQuery{Session: id}); err != nil {
		t.Fatalf("close: %v", err)
	}
	if f.driver.terminated {
		t.Error("close stopped a browser that was not launched by the CLI")
	}
}

// TestTramitarStatusIdentificationPage: on an identification page nothing is
// read: the phase is identification, the permissions are all false, and no
// field or button comes out.
func TestTramitarStatusIdentificationPage(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://w2.alicante.es/ciudadano/")
	f.driver.fields = []TramitarField{{Ref: "f0", Tag: "input", Type: "text", Label: "Nombre"}}
	f.driver.buttons = []TramitarButton{{Label: "Enviar", Ref: "b0"}}
	res := f.start(t)
	if res.Session.Phase != tramitar.PhaseIdentification {
		t.Fatalf("start phase = %s, want identification", res.Session.Phase)
	}
	status, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	if err != nil {
		t.Fatalf("TramitarStatus: %v", err)
	}
	if status.Session.Phase != tramitar.PhaseIdentification {
		t.Errorf("status phase = %s, want identification", status.Session.Phase)
	}
	if status.MayReadDOM || status.MayWrite || status.MayShot {
		t.Error("identification grants permissions it must not")
	}
	if len(status.Fields) != 0 || len(status.Buttons) != 0 {
		t.Errorf("identification read the DOM: %d fields, %d buttons", len(status.Fields), len(status.Buttons))
	}
	if !strings.Contains(status.MessageForPerson, "Identifícate") {
		t.Errorf("the message for the person is not the identification one: %q", status.MessageForPerson)
	}
	// And the writes stay out: fill is refused with code 3.
	_, err = f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: res.Session.ID, Data: `{"Nombre":"Ana"}`})
	typedOf(t, err, errs.TypePersonActionRequired, 3)
}

// TestTramitarStatusOutside: outside the sede the session is outside and the
// guards stop every action with code 2.
func TestTramitarStatusOutside(t *testing.T) {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite")
	res := f.start(t)
	f.driver.url = "https://otra-web.ejemplo.es/pagina"
	status, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	if err != nil {
		t.Fatalf("TramitarStatus: %v", err)
	}
	if status.Session.Phase != tramitar.PhaseOutside {
		t.Errorf("phase = %s, want outside", status.Session.Phase)
	}
	_, err = f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: res.Session.ID, Data: `{"Nombre":"Ana"}`})
	typedOf(t, err, errs.TypeOutsideSede, 2)
	_, err = f.app.TramitarClick(context.Background(), TramitarClickQuery{Session: res.Session.ID, Text: "Enviar"})
	typedOf(t, err, errs.TypeOutsideSede, 2)
	_, err = f.app.TramitarShot(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	typedOf(t, err, errs.TypeOutsideSede, 2)
}

// newFormFixture opens a session that lands directly on the form page of the
// fake sede.
func newFormFixture(t *testing.T) *tramitarSessionsFixture {
	f := newTramitarSessionsFixture(t, "https://sede.ejemplo.es/tramite/formulario")
	f.driver.fields = []TramitarField{
		{Ref: "f0", Tag: "input", Type: "text", Name: "nombre", Label: "Nombre", Required: true},
		{Ref: "f1", Tag: "input", Type: "password", Name: "clave", Label: "Contraseña"},
		{Ref: "f2", Tag: "input", Type: "text", Name: "nif", Label: "DNI"},
	}
	f.driver.buttons = []TramitarButton{
		{Label: "Enviar", Ref: "b0"},
		{Label: "Atrás", Ref: "b2"},
	}
	return f
}

// TestTramitarStatusOnAFormPage: the live fields and buttons come out with
// their refs, and the record keeps the phase.
func TestTramitarStatusOnAFormPage(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	if res.Session.Phase != tramitar.PhaseForm {
		t.Fatalf("start phase = %s, want form", res.Session.Phase)
	}
	status, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	if err != nil {
		t.Fatalf("TramitarStatus: %v", err)
	}
	if len(status.Fields) != 3 {
		t.Fatalf("fields = %d, want 3", len(status.Fields))
	}
	if status.Fields[0].Ref != "f0" || status.Fields[0].Label != "Nombre" || !status.Fields[0].Required {
		t.Errorf("the first field is not the live one: %+v", status.Fields[0])
	}
	if len(status.Buttons) != 2 || status.Buttons[0].Label != "Enviar" {
		t.Errorf("the buttons are not the live ones: %+v", status.Buttons)
	}
	// The phase lives in the record for the next command.
	rec, state, err := tramitarLoadRecord(tramitarSessionPathsOf(f.dir, res.Session.ID))
	if err != nil || state != recordOK {
		t.Fatalf("reading the record: %v (state=%v)", err, state)
	}
	if rec.Phase != tramitar.PhaseForm {
		t.Errorf("the record keeps phase %s, want form", rec.Phase)
	}
}

// TestTramitarFillByLabelAndRef: the data is resolved by ref or by label and
// written in the order given; the values are never echoed back.
func TestTramitarFillByLabelAndRef(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	out, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{
		Session: res.Session.ID,
		Data:    `{"Nombre":"Ana","f2":"12345678Z"}`,
	})
	if err != nil {
		t.Fatalf("TramitarFill: %v", err)
	}
	if len(out.Action.Filled) != 2 {
		t.Fatalf("filled = %d, want 2", len(out.Action.Filled))
	}
	if out.Action.Filled[0].Ref != "f0" || out.Action.Filled[0].Label != "Nombre" {
		t.Errorf("the first filled field is wrong: %+v", out.Action.Filled[0])
	}
	if out.Action.Filled[1].Ref != "f2" {
		t.Errorf("the second filled field is wrong: %+v", out.Action.Filled[1])
	}
	if f.driver.filled["f0"] != "Ana" || f.driver.filled["f2"] != "12345678Z" {
		t.Errorf("the fake browser did not take the values: %v", f.driver.filled)
	}
	raw, _ := json.Marshal(out.Action)
	if strings.Contains(string(raw), "Ana") || strings.Contains(string(raw), "12345678Z") {
		t.Errorf("the answer echoes a value back: %s", raw)
	}
}

// TestTramitarFillStopsAtTheFirstRejection: the first policy rejection stops
// the rest without writing them.
func TestTramitarFillStopsAtTheFirstRejection(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	_, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{
		Session: res.Session.ID,
		Data:    `{"Nombre":"Ana","Contraseña":"secreta","DNI":"12345678Z"}`,
	})
	e := typedOf(t, err, errs.TypeForbiddenField, 2)
	if !strings.Contains(e.Message, "Contraseña") {
		t.Errorf("the message does not name the forbidden field: %q", e.Message)
	}
	if f.driver.filled["f0"] != "Ana" {
		t.Errorf("the valid field before the rejection was not written: %v", f.driver.filled)
	}
	if _, done := f.driver.filled["f2"]; done {
		t.Error("the fields after the rejection were written anyway")
	}
	// The answer of a good fill after the fix still works.
	_, err = f.app.TramitarFill(context.Background(), TramitarFillQuery{
		Session: res.Session.ID,
		Data:    `{"DNI":"12345678Z"}`,
	})
	if err != nil {
		t.Fatalf("fill after the rejection: %v", err)
	}
}

// TestTramitarFillFieldNotFoundOrTwice: a key that matches nothing or two
// fields is not_found (4) with a message that names the key.
func TestTramitarFillFieldNotFoundOrTwice(t *testing.T) {
	f := newFormFixture(t)
	f.driver.fields = append(f.driver.fields, TramitarField{Ref: "f3", Tag: "input", Type: "text", Name: "nombre2", Label: "Nombre"})
	res := f.start(t)
	_, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: res.Session.ID, Data: `{"Nada":"x"}`})
	e := typedOf(t, err, errs.TypeNotFound, 4)
	if !strings.Contains(e.Message, "Nada") {
		t.Errorf("the message does not name the key: %q", e.Message)
	}
	_, err = f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: res.Session.ID, Data: `{"Nombre":"x"}`})
	e = typedOf(t, err, errs.TypeNotFound, 4)
	if !strings.Contains(e.Message, "varios campos") {
		t.Errorf("the double match is not said: %q", e.Message)
	}
}

// TestTramitarFillDataValidation: --data must be a JSON object of scalars.
func TestTramitarFillDataValidation(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	for _, bad := range []string{"", "   ", "[1,2]", `"texto"`, `{"a":{"b":1}}`, "{no json"} {
		_, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: res.Session.ID, Data: bad})
		if errs.ExitCode(errTypeOf(err)) != 2 {
			t.Errorf("--data %q: exit %v, want 2 (usage)", bad, err)
		}
	}
	// Numbers and booleans are written as text.
	if _, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: res.Session.ID, Data: `{"Nombre":5}`}); err != nil {
		t.Errorf("a number value is refused: %v", err)
	}
	if f.driver.filled["f0"] != "5" {
		t.Errorf("the number was not written as text: %v", f.driver.filled)
	}
}

// TestTramitarClickSafeguards: the presenting button demands --confirm (2),
// the signature button is never pressed (2), an unknown button is not_found
// (4), and the confirmation refusal carries the capture to review.
func TestTramitarClickSafeguards(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	session := res.Session.ID
	shotsDir := filepath.Join(f.sessionDirOf(session), "capturas")

	// The form fixture carries no signature button: add it here, so the
	// phase of the page stays form and the guards are the ones judged.
	f.driver.buttons = append(f.driver.buttons, TramitarButton{Label: "Firmar", Ref: "b3"})

	// Signature button: never, not even with --confirm.
	_, err := f.app.TramitarClick(context.Background(), TramitarClickQuery{Session: session, Text: "Firmar", Confirm: true})
	typedOf(t, err, errs.TypeSignatureButton, 2)
	// Presenting button without --confirm: code 2 and a capture to review.
	_, err = f.app.TramitarClick(context.Background(), TramitarClickQuery{Session: session, Text: "Enviar"})
	e := typedOf(t, err, errs.TypeConfirmationRequired, 2)
	if !strings.Contains(e.Message, "captura") {
		t.Errorf("the refusal does not name the capture to review: %q", e.Message)
	}
	shots, _ := os.ReadDir(shotsDir)
	if len(shots) != 1 {
		t.Fatalf("the confirmation refusal took %d captures, want 1", len(shots))
	}
	if !strings.Contains(e.Message, shots[0].Name()) {
		t.Errorf("the message does not name the capture: %q", e.Message)
	}
	// Unknown button: not_found.
	_, err = f.app.TramitarClick(context.Background(), TramitarClickQuery{Session: session, Text: "No existe"})
	typedOf(t, err, errs.TypeNotFound, 4)
	// Missing text: usage.
	_, err = f.app.TramitarClick(context.Background(), TramitarClickQuery{Session: session})
	typedOf(t, err, errs.TypeUsage, 2)
	// The page is still the form: nothing was pressed.
	if url, _ := f.driver.CurrentURL(); !strings.HasSuffix(url, "/formulario") {
		t.Errorf("a refused click moved the page: %s", url)
	}
}

// TestTramitarClickWithConfirm: with --confirm the button is pressed once,
// the page changes, the phase follows, and one click is exactly one action.
func TestTramitarClickWithConfirm(t *testing.T) {
	f := newFormFixture(t)
	f.driver.nextURL = "https://sede.ejemplo.es/tramite/justificante"
	res := f.start(t)
	out, err := f.app.TramitarClick(context.Background(), TramitarClickQuery{
		Session: res.Session.ID, Text: "Enviar", Confirm: true,
	})
	if err != nil {
		t.Fatalf("TramitarClick: %v", err)
	}
	if out.Action.Clicked != "Enviar" || !out.Action.Changed {
		t.Errorf("the click answer is wrong: %+v", out.Action)
	}
	if out.Action.Phase != tramitar.PhaseReceipt {
		t.Errorf("phase after the click = %s, want receipt", out.Action.Phase)
	}
	if out.Action.Next == "" {
		t.Error("the answer carries no next")
	}
}

// TestTramitarClickThatDoesNotChangeThePage: a click without navigation is
// said and the command stops, without retries (safeguard 9).
func TestTramitarClickThatDoesNotChangeThePage(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	out, err := f.app.TramitarClick(context.Background(), TramitarClickQuery{
		Session: res.Session.ID, Text: "Atrás", Confirm: true,
	})
	if err != nil {
		t.Fatalf("TramitarClick: %v", err)
	}
	if out.Action.Changed {
		t.Error("the answer says the page changed when it did not")
	}
	if !strings.Contains(out.Action.Notice, "no ha cambiado la página") {
		t.Errorf("the notice does not say the click was sterile: %q", out.Action.Notice)
	}
}

// TestTramitarClickSameURLStillCountsAsChange: a click that comes back to
// the same URL with a different page is a change (JD-A-003): the verdict is
// the URL and the guarded text signature of the page, never the URL alone,
// because a POST to the same URL (the usual TramitadorExt.jsp) may have
// presented the trámite.
func TestTramitarClickSameURLStillCountsAsChange(t *testing.T) {
	f := newFormFixture(t)
	f.driver.mutateSameURL = true
	res := f.start(t)
	out, err := f.app.TramitarClick(context.Background(), TramitarClickQuery{
		Session: res.Session.ID, Text: "Atrás", Confirm: true,
	})
	if err != nil {
		t.Fatalf("TramitarClick: %v", err)
	}
	if !out.Action.Changed {
		t.Error("a same-URL click that changed the page was reported as no change (JD-A-003)")
	}
	if out.Action.Notice != "" {
		t.Errorf("the answer says the click was sterile anyway: %q", out.Action.Notice)
	}
}

// TestTramitarActionChangedIsAlwaysSaid: changed is said explicitly, also
// false, in the actions that do not click (JD-A-008).
func TestTramitarActionChangedIsAlwaysSaid(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	out, err := f.app.TramitarShot(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	if err != nil {
		t.Fatalf("TramitarShot: %v", err)
	}
	raw, err := json.Marshal(out.Action)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"changed":false`) {
		t.Errorf("the action answer does not say changed explicitly: %s", raw)
	}
}

// TestTramitarSessionErrorsCarryTheHandoff: the errors of type
// person_action_required (3) and browser_unavailable (6) of a session
// command carry the §6.4 handoff of the session's trámite (§6.3, JD-A-007);
// a trámite that is no longer in the catalog carries none.
func TestTramitarSessionErrorsCarryTheHandoff(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	// person_action_required (3): the identification screen of the sede.
	f.driver.url = "https://w2.alicante.es/ciudadano/"
	_, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: res.Session.ID, Data: `{"Nombre":"Ana"}`})
	e := typedOf(t, err, errs.TypePersonActionRequired, 3)
	if e.Handoff == nil {
		t.Fatal("the person_action_required error carries no handoff (JD-A-007)")
	}
	if e.Handoff.URL != "https://sede.ejemplo.es/tramite/formulario" {
		t.Errorf("the handoff URL = %q, want the start URL of the trámite", e.Handoff.URL)
	}
	// browser_unavailable (6): a session past its TTL, trámite known.
	f2 := newFormFixture(t)
	res2 := f2.start(t)
	f2.advance(20*time.Minute + time.Second)
	_, err = f2.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res2.Session.ID})
	e = typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if e.Handoff == nil {
		t.Fatal("the expired-session error carries no handoff (JD-A-007)")
	}
	// With the real (empty) catalog the trámite is not known: no handoff.
	f3 := newFormFixture(t)
	res3 := f3.start(t)
	f3.app.tramitarCatalog = fakeTramitarCatalog{}
	f3.advance(20*time.Minute + time.Second)
	_, err = f3.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res3.Session.ID})
	e = typedOf(t, err, errs.TypeBrowserUnavailable, 6)
	if e.Handoff != nil {
		t.Errorf("an unknown trámite got a handoff anyway: %+v", e.Handoff)
	}
}

// TestTramitarShot: the capture lands in capturas of the session dir and its
// path comes out; on an identification page the guard refuses it with code 3.
func TestTramitarShot(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	out, err := f.app.TramitarShot(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	if err != nil {
		t.Fatalf("TramitarShot: %v", err)
	}
	if out.Action.Shot == "" {
		t.Fatal("the shot answer carries no path")
	}
	if !strings.Contains(out.Action.Shot, filepath.Join("capturas", "captura-")) {
		t.Errorf("the capture is not in capturas of the session: %q", out.Action.Shot)
	}
	raw, err := os.ReadFile(out.Action.Shot)
	if err != nil || len(raw) == 0 {
		t.Fatalf("the capture file is missing or empty: %v", err)
	}
	// And on an identification page nothing is captured (safeguard 1).
	f.driver.url = "https://w2.alicante.es/ciudadano/"
	_, err = f.app.TramitarShot(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	typedOf(t, err, errs.TypePersonActionRequired, 3)
}

// TestTramitarStatusSignaturePhase: a page whose act is signing is signature,
// and the CLI never writes there (safeguard 3).
func TestTramitarStatusSignaturePhase(t *testing.T) {
	f := newFormFixture(t)
	res := f.start(t)
	f.driver.url = "https://sede.ejemplo.es/tramite/firma"
	status, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res.Session.ID})
	if err != nil {
		t.Fatalf("TramitarStatus: %v", err)
	}
	if status.Session.Phase != tramitar.PhaseSignature {
		t.Errorf("phase = %s, want signature", status.Session.Phase)
	}
	if status.MayWrite {
		t.Error("the signature phase grants write")
	}
	// The guards of the policy do not forbid a write on a signature page of
	// the sede (the signature act is the button, never pressed, not the
	// fields): what is out of reach is the signature button itself.
	if _, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: res.Session.ID, Data: `{"Nombre":"Ana"}`}); err != nil {
		t.Errorf("fill on a signature page of the sede: %v", err)
	}
}

// TestTramitarSessionValidateAgainstSchemas: the data items of start, status
// and the actions validate against their JSON Schemas (P-09). The schema
// files are the contract; the items here are the real answers of the fake
// lifecycle.
func TestTramitarSessionValidateAgainstSchemas(t *testing.T) {
	f := newFormFixture(t)
	f.driver.nextURL = "https://sede.ejemplo.es/tramite/justificante"
	start := f.start(t)
	status, err := f.app.TramitarStatus(context.Background(), TramitarSessionQuery{Session: start.Session.ID})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	fill, err := f.app.TramitarFill(context.Background(), TramitarFillQuery{Session: start.Session.ID, Data: `{"Nombre":"Ana"}`})
	if err != nil {
		t.Fatalf("fill: %v", err)
	}
	click, err := f.app.TramitarClick(context.Background(), TramitarClickQuery{Session: start.Session.ID, Text: "Enviar", Confirm: true})
	if err != nil {
		t.Fatalf("click: %v", err)
	}
	closeRes, err := f.app.TramitarClose(context.Background(), TramitarSessionQuery{Session: start.Session.ID})
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	schemaValidateItem(t, "tramitar_session", start.Session)
	schemaValidateItem(t, "tramitar_session_status", status)
	schemaValidateItem(t, "tramitar_session_action", fill.Action)
	schemaValidateItem(t, "tramitar_session_action", click.Action)
	schemaValidateItem(t, "tramitar_session_action", closeRes.Action)
}

// schemaValidateItem compiles schemas/<name>.json and validates the JSON of
// item against it; it reports the failure itself.
func schemaValidateItem(t *testing.T, name string, item any) {
	t.Helper()
	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("marshal %s item: %v", name, err)
	}
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", name+".json"))
	if err != nil {
		t.Fatalf("reading schemas/%s.json: %v", name, err)
	}
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(string(schemaFile)))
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
	value, err := jsonschema.UnmarshalJSON(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("parsing the %s item: %v", name, err)
	}
	if err := sch.Validate(value); err != nil {
		t.Errorf("the %s answer does not validate against schemas/%s.json: %v\n%s", name, name, err, raw)
	}
}
