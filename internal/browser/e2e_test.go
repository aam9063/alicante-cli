//go:build browser

package browser

// The end-to-end test of the tramitar browser (ARRANQUE §8, row "Navegador"):
// internal/browser against a fake sede in httptest on 127.0.0.1 with Chrome
// headless. The fake sede (testdata/tramitar/) declares 127.0.0.1 as its
// sede, which is exactly the case the policy amendment of TRAMITA-02 (L3)
// enables: a loopback host is identification only when the path names
// AutoFirma, so the form of the fake sede is a sede page and the /afirma
// page of the same server is an identification page.
//
// Every test closes its session and its server (defer); Chrome is started as
// a child of the test process and stops with it. When no Chrome or Chromium
// is found the test skips cleanly with a clear message instead of failing.
import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/tramitar"
)

// fakeSede serves the synthetic pages of testdata/tramitar on the test's
// httptest server; the handler is loopback-only by construction (httptest).
func fakeSede(t *testing.T) *httptest.Server {
	t.Helper()
	pages := map[string]string{
		"/":             "pagina.html",
		"/form":         "form.html",
		"/firma":        "firma.html",
		"/justificante": "justificante.html",
		"/afirma":       "identificacion.html",
	}
	mux := http.NewServeMux()
	for path, file := range pages {
		raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "tramitar", file))
		if err != nil {
			t.Fatalf("fixture %s: %v", file, err)
		}
		html := string(raw)
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(html))
		})
	}
	// The observed signature page of the BPM tramitador (TRAMITA-05, L2/ L4):
	// the markers live in the title and the visible text while the only button
	// is the navigation label «Siguiente».
	mux.HandleFunc("/firma-sello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><head><title>Certificado de empadronamiento (Principal) - Generar documento : Firma con sello de órgano</title></head><body><h1>Firma con sello de órgano</h1><p>Firmado 0 de 1</p><button type="button">Siguiente</button></body></html>`))
	})
	// The same observed marker text under a path that names no act (JD-A-004):
	// only a session whose trámite declares a signature reads it as the
	// signature page; on any other session it stays a normal page.
	mux.HandleFunc("/sello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><head><title>Firma con sello de órgano</title></head><body><h1>Firma con sello de órgano</h1><p>Firmado 0 de 1</p><button type="button">Siguiente</button></body></html>`))
	})
	// The same-URL POST page (JD-A-003): the form posts to its own URL and
	// the server answers with a different body — the shape the Tramitador
	// uses: the URL does not change, the page does.
	mux.HandleFunc("/confirmar", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method == http.MethodPost {
			_, _ = w.Write([]byte(`<html><body><h1>Trámite registrado</h1><p>El justificante llega despues.</p></body></html>`))
			return
		}
		_, _ = w.Write([]byte(`<html><body><form method="post" action="/confirmar"><label for="n">Nombre</label><input id="n" name="nombre"><button type="submit">Presentar</button></form><p>Revise el formulario antes de presentarlo.</p></body></html>`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// openSessionWithOptions opens a headless local session against the fake
// sede, with the sede declared exactly as the trámite would declare it and
// the given extra options (NeedsSignature, TRAMITA-05). It skips the test
// cleanly when no Chrome or Chromium is found on the machine.
func openSessionWithOptions(t *testing.T, opts Options) (*httptest.Server, *Session) {
	t.Helper()
	if _, err := chromeExecutable(""); err != nil {
		t.Skip("no Chrome or Chromium found on this machine: make browser-e2e needs one installed (the fake sede itself is served by httptest, the skip is only about the browser)")
	}
	srv := fakeSede(t)
	opts.Provider = ProviderLocal
	opts.Headless = true
	opts.SedeDomains = []string{"127.0.0.1"}
	s, err := Open(opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return srv, s
}

// openSession opens a headless local session against the fake sede.
func openSession(t *testing.T) (*httptest.Server, *Session) {
	t.Helper()
	return openSessionWithOptions(t, Options{})
}

// openSignatureSession opens the same fake sede session for a trámite that
// declares a signature the person makes (NeedsSignature, TRAMITA-05
// JD-A-004): only such a session probes the observed signature markers of
// the page.
func openSignatureSession(t *testing.T) (*httptest.Server, *Session) {
	t.Helper()
	return openSessionWithOptions(t, Options{NeedsSignature: true})
}

func errTypeOfE2E(t *testing.T, err error) *errs.Error {
	t.Helper()
	if err == nil {
		t.Fatal("want a typed error, got nil")
	}
	e, ok := err.(*errs.Error)
	if !ok {
		t.Fatalf("want *errs.Error, got %T: %v", err, err)
	}
	return e
}

// wantType checks the stable type and exit code of a guard error.
func wantType(t *testing.T, err error, want errs.Type, wantCode int) {
	t.Helper()
	e := errTypeOfE2E(t, err)
	if e.Type != want {
		t.Fatalf("error type = %s, want %s (%v)", e.Type, want, err)
	}
	if code := errs.ExitCode(e.Type); code != wantCode {
		t.Fatalf("exit code for %s = %d, want %d", e.Type, code, wantCode)
	}
	if e.Message == "" {
		t.Fatalf("error of type %s carries no Spanish message", e.Type)
	}
}

// TestE2EFormJourney drives the full form: read, shot, fill, click without
// --confirm (confirmation_required, exit code 2) and click with --confirm
// (the presenting button goes through and the session lands on the
// justificante).
func TestE2EFormJourney(t *testing.T) {
	srv, s := openSession(t)
	base := srv.URL

	if err := s.Navigate(base + "/form"); err != nil {
		t.Fatalf("Navigate /form: %v", err)
	}
	phase, err := s.Phase()
	if err != nil {
		t.Fatalf("Phase: %v", err)
	}
	if phase != tramitar.PhaseForm {
		t.Fatalf("phase of the form page = %s, want form", phase)
	}

	fields, err := s.Fields()
	if err != nil {
		t.Fatalf("Fields: %v", err)
	}
	if len(fields) == 0 {
		t.Fatal("the form page reports no fields")
	}
	refs := map[string]string{} // label -> ref
	for _, f := range fields {
		refs[f.Label] = f.Ref
	}
	for _, want := range []string{"Nombre", "Apellidos", "Trámite", "Contraseña del portal"} {
		if _, ok := refs[want]; !ok {
			t.Fatalf("the fields of the page do not include %q: %v", want, fields)
		}
	}
	if fields[0].Ref != "f0" {
		t.Fatalf("first ref = %s, want f0", fields[0].Ref)
	}
	for _, f := range fields {
		if f.Label == "Trámite" && len(f.Options) < 2 {
			t.Fatalf("the select Trámite must carry its options live, got %v", f.Options)
		}
	}

	buttons, err := s.Buttons()
	if err != nil {
		t.Fatalf("Buttons: %v", err)
	}
	var sawPresentar bool
	for _, b := range buttons {
		if b.Label == "Presentar" {
			sawPresentar = true
		}
	}
	if !sawPresentar {
		t.Fatalf("the buttons of the page do not include «Presentar»: %v", buttons)
	}

	// The capture of a sede page is the policy's to allow (GuardShot).
	shot := filepath.Join(t.TempDir(), "form.png")
	if err := s.Shot(shot); err != nil {
		t.Fatalf("Shot: %v", err)
	}
	info, err := os.Stat(shot)
	if err != nil || info.Size() == 0 {
		t.Fatalf("the capture is empty or missing: %v", err)
	}

	// The live read feeds the write: fill by ref, with the policy judging
	// the field. The value must land in the field that was read and judged,
	// never in another element of the page (JD-A-001): the invisible
	// password input at the top of the form stays empty and the visible
	// text input gets the value.
	if err := s.Fill(refs["Nombre"], "Persona de prueba"); err != nil {
		t.Fatalf("Fill Nombre: %v", err)
	}
	hidden, err := runJS[string](s.ctx, `document.querySelector('input[name="clave_oculta"]').value`)
	if err != nil {
		t.Fatalf("read of the hidden password input: %v", err)
	}
	if hidden != "" {
		t.Fatalf("Fill wrote %q into the invisible password input: the write must land only on the judged field", hidden)
	}
	nombre, err := runJS[string](s.ctx, `document.getElementById('nombre').value`)
	if err != nil {
		t.Fatalf("read of the nombre input: %v", err)
	}
	if nombre != "Persona de prueba" {
		t.Fatalf("the value of Nombre = %q, want the filled value", nombre)
	}
	if err := s.Fill(refs["Trámite"], "padron"); err != nil {
		t.Fatalf("Fill Trámite: %v", err)
	}

	// Rule 2 lives in the policy, not in this package: a forbidden field is
	// refused by GuardWrite through the live field the page reports.
	err = s.Fill(refs["Contraseña del portal"], "nunca")
	wantType(t, err, errs.TypeForbiddenField, 2)

	// Rule 4: the presenting button demands --confirm. Without it, nothing
	// is pressed: confirmation_required (exit code 2) and the page stays.
	changed, err := s.Click("Presentar", false)
	wantType(t, err, errs.TypeConfirmationRequired, 2)
	if changed {
		t.Fatal("a refused click reported a page change")
	}
	url, err := s.CurrentURL()
	if err != nil {
		t.Fatalf("CurrentURL after the refused click: %v", err)
	}
	if !strings.HasSuffix(url, "/form") {
		t.Fatalf("after the refused click the page changed to %s: nothing must be sent without --confirm", url)
	}

	// With --confirm the presenting button goes through once, and the fake
	// sede lands on the justificante: the page changed (URL and signature).
	changed, err = s.Click("Presentar", true)
	if err != nil {
		t.Fatalf("Click Presentar with --confirm: %v", err)
	}
	if !changed {
		t.Fatal("the presenting click reported no change on a page that moved")
	}
	url, err = s.CurrentURL()
	if err != nil {
		t.Fatalf("CurrentURL after the presenting click: %v", err)
	}
	if !strings.HasSuffix(url, "/justificante") {
		t.Fatalf("after the presenting click the page is %s, want the justificante", url)
	}
	phase, err = s.Phase()
	if err != nil {
		t.Fatalf("Phase after the presenting click: %v", err)
	}
	if phase != tramitar.PhaseReceipt {
		t.Fatalf("phase after the presenting click = %s, want receipt", phase)
	}
}

// TestE2EIdentificationStopsEverything drives the identification rule end to
// end: the /afirma page of the fake sede is an identification page for the
// policy (the L3 amendment: loopback only identifies when the path names
// AutoFirma), and there the session reads nothing, writes nothing, presses
// nothing and captures nothing. The direct guard on the citizen entry screen
// (w2.alicante.es/ciudadano/) is pinned beside it, because that page cannot
// be reached on httptest.
func TestE2EIdentificationStopsEverything(t *testing.T) {
	srv, s := openSession(t)
	base := srv.URL

	if err := s.Navigate(base + "/afirma"); err != nil {
		t.Fatalf("Navigate /afirma: %v", err)
	}
	phase, err := s.Phase()
	if err != nil {
		t.Fatalf("Phase: %v", err)
	}
	if phase != tramitar.PhaseIdentification {
		t.Fatalf("phase of /afirma = %s, want identification", phase)
	}
	_, err = s.Fields()
	wantType(t, err, errs.TypePersonActionRequired, 3)
	_, err = s.Buttons()
	wantType(t, err, errs.TypePersonActionRequired, 3)
	err = s.Shot(filepath.Join(t.TempDir(), "ident.png"))
	wantType(t, err, errs.TypePersonActionRequired, 3)
	_, err = s.Click("Firmar", true)
	wantType(t, err, errs.TypePersonActionRequired, 3)
	err = s.Fill("f0", "nunca")
	wantType(t, err, errs.TypePersonActionRequired, 3)

	// The same verdict, straight from the policy, for the citizen entry
	// screen: GuardRead and GuardShot say person_action_required there.
	sede := []string{"127.0.0.1"}
	w2 := "https://w2.alicante.es/ciudadano/"
	wantType(t, tramitar.GuardRead(w2, sede), errs.TypePersonActionRequired, 3)
	wantType(t, tramitar.GuardShot(w2, sede), errs.TypePersonActionRequired, 3)
}

// TestE2EOutsideSedeStops drives rule 6 end to end: a page outside the sede
// domains of the trámite turns the session outside and nothing more happens.
// The outside page is served by the same httptest server reached through a
// host the trámite does not declare (localhost instead of 127.0.0.1), so no
// external network is touched.
func TestE2EOutsideSedeStops(t *testing.T) {
	srv, s := openSession(t)
	outside := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1) + "/form"

	if err := s.Navigate(outside); err != nil {
		t.Fatalf("Navigate outside: %v", err)
	}
	phase, err := s.Phase()
	if err != nil {
		t.Fatalf("Phase: %v", err)
	}
	if phase != tramitar.PhaseOutside {
		t.Fatalf("phase of an undeclared host = %s, want outside", phase)
	}
	_, err = s.Fields()
	wantType(t, err, errs.TypeOutsideSede, 2)
	_, err = s.Buttons()
	wantType(t, err, errs.TypeOutsideSede, 2)
	err = s.Shot(filepath.Join(t.TempDir(), "outside.png"))
	wantType(t, err, errs.TypeOutsideSede, 2)
	_, err = s.Click("Presentar", true)
	wantType(t, err, errs.TypeOutsideSede, 2)
	err = s.Fill("f0", "nunca")
	wantType(t, err, errs.TypeOutsideSede, 2)
}

// TestE2EInPageVerification pins the re-verification that happens inside the
// page, after the guard and before the action: Fill writes nothing when the
// element at the ref's index is no longer the judged field (JD-A-001), and
// Click presses nothing when the element at the button's index no longer
// carries the judged label (JD-A-007).
func TestE2EInPageVerification(t *testing.T) {
	srv, s := openSession(t)
	if err := s.Navigate(srv.URL + "/form"); err != nil {
		t.Fatalf("Navigate /form: %v", err)
	}

	// A judged field that does not match the element at the index:
	// "missing" (no element) and "mismatch" (another field), and in both
	// cases the visible field stays untouched.
	status, err := runJS[string](s.ctx, fillJS(99, Field{Tag: "input", Type: "text", Name: "fantasma"}, "valor"))
	if err != nil {
		t.Fatalf("fillJS beyond the list: %v", err)
	}
	if status != "missing" {
		t.Fatalf("fillJS beyond the list = %q, want missing", status)
	}
	status, err = runJS[string](s.ctx, fillJS(0, Field{Tag: "input", Type: "text", Name: "otro", Label: "Otro"}, "valor"))
	if err != nil {
		t.Fatalf("fillJS of a mismatched judged field: %v", err)
	}
	if status != "mismatch" {
		t.Fatalf("fillJS of a mismatched judged field = %q, want mismatch", status)
	}
	nombre, err := runJS[string](s.ctx, `document.getElementById('nombre').value`)
	if err != nil {
		t.Fatalf("read of the nombre input: %v", err)
	}
	if nombre != "" {
		t.Fatalf("a mismatched judged field wrote %q into the nombre input: nothing must be written", nombre)
	}

	// A judged label that does not match the element at the index: the
	// press does not happen, the page does not change.
	status, err = runJS[string](s.ctx, clickJS(0, "Otro botón"))
	if err != nil {
		t.Fatalf("clickJS with a mismatched judged label: %v", err)
	}
	if status != "mismatch" {
		t.Fatalf("clickJS with a mismatched judged label = %q, want mismatch", status)
	}
	url, err := s.CurrentURL()
	if err != nil {
		t.Fatalf("CurrentURL after the refused click: %v", err)
	}
	if !strings.HasSuffix(url, "/form") {
		t.Fatalf("a mismatched judged label clicked anyway: the page moved to %s", url)
	}

	// The accents of the judged label fold like the policy's tokenizer:
	// «Módulo» matches an element whose visible text is "Módulo".
	if _, err := runJS[bool](s.ctx, `(() => { const b = document.createElement('button'); b.textContent = 'Módulo'; document.body.append(b); return true; })()`); err != nil {
		t.Fatalf("append of the accented button: %v", err)
	}
	buttons, err := s.Buttons()
	if err != nil {
		t.Fatalf("Buttons: %v", err)
	}
	moduloIndex := -1
	for i, b := range buttons {
		if b.Label == "Módulo" {
			moduloIndex = i
		}
	}
	if moduloIndex < 0 {
		t.Fatalf("the accented button is not in the visible list: %v", buttons)
	}
	status, err = runJS[string](s.ctx, clickJS(moduloIndex, "Modulo"))
	if err != nil {
		t.Fatalf("clickJS with the folded judged label: %v", err)
	}
	if status != "ok" {
		t.Fatalf("clickJS with the folded judged label = %q, want ok (the accents fold like the tokenizer)", status)
	}
}

// TestE2ESignaturePageIsPhaseSignature pins the phase rule on a sede page
// whose button is a signature button: the session reports signature and
// refuses to press it, even with --confirm, and refuses to write a field
// there too (JD-A-001).
func TestE2ESignaturePageIsPhaseSignature(t *testing.T) {
	srv, s := openSession(t)
	if err := s.Navigate(srv.URL + "/firma"); err != nil {
		t.Fatalf("Navigate /firma: %v", err)
	}
	phase, err := s.Phase()
	if err != nil {
		t.Fatalf("Phase: %v", err)
	}
	if phase != tramitar.PhaseSignature {
		t.Fatalf("phase of /firma = %s, want signature", phase)
	}
	_, err = s.Click("Firmar", true)
	wantType(t, err, errs.TypeSignatureButton, 2)
	err = s.Fill("f0", "nunca")
	wantType(t, err, errs.TypeSignatureButton, 2)
}

// TestE2ESignatureMarkerPageRefusesSiguiente pins the observed signature
// page end to end (TRAMITA-05, L2/L4; JD-A-004) on a session whose trámite
// declares a signature: «Firma con sello de órgano» and «Firmado 0 de 1» make
// the page PhaseSignature even though the URL has no signature token and the
// only button is «Siguiente»; Click refuses it with the typed signature-button
// error, Fill refuses to write there too, and the page stays untouched.
func TestE2ESignatureMarkerPageRefusesSiguiente(t *testing.T) {
	srv, s := openSignatureSession(t)
	if err := s.Navigate(srv.URL + "/sello"); err != nil {
		t.Fatalf("Navigate /sello: %v", err)
	}
	phase, err := s.Phase()
	if err != nil {
		t.Fatalf("Phase: %v", err)
	}
	if phase != tramitar.PhaseSignature {
		t.Fatalf("phase of the signature marker page = %s, want signature", phase)
	}
	changed, err := s.Click("Siguiente", true)
	if changed {
		t.Fatal("a refused click on the signature page reported a page change")
	}
	wantType(t, err, errs.TypeSignatureButton, 2)
	err = s.Fill("f0", "nunca")
	wantType(t, err, errs.TypeSignatureButton, 2)
	url, err := s.CurrentURL()
	if err != nil {
		t.Fatalf("CurrentURL after the refused click: %v", err)
	}
	if !strings.HasSuffix(url, "/sello") {
		t.Fatalf("after the refused click the page changed to %s: the signature page must not be pressed", url)
	}
}

// TestE2ESignatureMarkerPageOnANonSignatureSessionStaysNormal pins the other
// side of JD-A-004 end to end: the same marker text under the same URL on a
// session whose trámite does not declare a signature is not the signature
// phase — the markers are not even probed, the page has no form and its
// «Siguiente» button is a plain navigation press.
func TestE2ESignatureMarkerPageOnANonSignatureSessionStaysNormal(t *testing.T) {
	srv, s := openSession(t)
	if err := s.Navigate(srv.URL + "/sello"); err != nil {
		t.Fatalf("Navigate /sello: %v", err)
	}
	phase, err := s.Phase()
	if err != nil {
		t.Fatalf("Phase: %v", err)
	}
	if phase != tramitar.PhasePage {
		t.Fatalf("phase of the marker page on a non-signature session = %s, want page", phase)
	}
	changed, err := s.Click("Siguiente", true)
	if err != nil {
		t.Fatalf("Click Siguiente on a non-signature session: %v", err)
	}
	if changed {
		t.Error("changed = true on a page that did not navigate")
	}
}

// TestE2ESedePageWithoutFormIsPhasePage pins the last branch of the phase
// rule: a sede page with neither form fields nor buttons is `page`.
func TestE2ESedePageWithoutFormIsPhasePage(t *testing.T) {
	srv, s := openSession(t)
	if err := s.Navigate(srv.URL + "/"); err != nil {
		t.Fatalf("Navigate /: %v", err)
	}
	phase, err := s.Phase()
	if err != nil {
		t.Fatalf("phase of the bare sede page = %v", err)
	}
	if phase != tramitar.PhasePage {
		t.Fatalf("phase of the bare sede page = %s, want page", phase)
	}
}

// TestE2ESameURLPostChangesThePage pins JD-A-003 end to end: a POST that
// comes back to the same URL (the usual TramitadorExt.jsp) is a page change,
// although the URL is identical. The refused click (no --confirm) sends
// nothing and stays.
func TestE2ESameURLPostChangesThePage(t *testing.T) {
	srv, s := openSession(t)
	if err := s.Navigate(srv.URL + "/confirmar"); err != nil {
		t.Fatalf("Navigate /confirmar: %v", err)
	}
	// The presenting button demands --confirm: refused, nothing is sent.
	changed, err := s.Click("Presentar", false)
	wantType(t, err, errs.TypeConfirmationRequired, 2)
	if changed {
		t.Fatal("a refused click reported a page change")
	}
	// With --confirm the POST lands on the same URL with a different body:
	// the page changed, and the verdict must say so.
	changed, err = s.Click("Presentar", true)
	if err != nil {
		t.Fatalf("Click Presentar with --confirm: %v", err)
	}
	if !changed {
		t.Fatal("a same-URL POST that changed the page was reported as no change (JD-A-003)")
	}
	phase, err := s.Phase()
	if err != nil {
		t.Fatalf("Phase after the same-URL POST: %v", err)
	}
	if phase != tramitar.PhasePage {
		t.Fatalf("phase after the same-URL POST = %s, want page", phase)
	}
}

// TestE2EReconnectLandsOnTheStoredTargetAndTerminateStopsIt drives the
// reconnect of TRAMITA-04 end to end (JD-A-009): a local session publishes
// its DevTools endpoint and the id of its tab, a second session reconnects
// through Options{WSURL} and Options{TargetID} with the same provider rules,
// lands on the same page and tab, and Terminate stops the browser. Best
// effort with a short timeout: without Chrome the test skips cleanly, and
// every session it opens is closed.
func TestE2EReconnectLandsOnTheStoredTargetAndTerminateStopsIt(t *testing.T) {
	if _, err := chromeExecutable(""); err != nil {
		t.Skip("no Chrome or Chromium found on this machine: make browser-e2e needs one installed")
	}
	srv := fakeSede(t)
	work := t.TempDir()
	// Chrome keeps flushing its profile for a moment after Terminate, so the
	// RemoveAll of the test temp dir can race the browser and fail with
	// "directory not empty" (seen on CI). Registered after t.TempDir and
	// therefore run before its cleanup (t.Cleanup is LIFO): retry the
	// removal until the profile is really gone.
	t.Cleanup(func() {
		deadline := time.Now().Add(5 * time.Second)
		for {
			if err := os.RemoveAll(work); err == nil {
				return
			}
			if time.Now().After(deadline) {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	})
	s, err := Open(Options{
		Provider:    ProviderLocal,
		Headless:    true,
		SedeDomains: []string{"127.0.0.1"},
		WorkDir:     work,
	})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := s.Navigate(srv.URL + "/form"); err != nil {
		t.Fatalf("Navigate /form: %v", err)
	}
	conn, ok := s.ConnectionURL()
	if !ok {
		t.Fatal("the local session published no DevTools endpoint")
	}
	tab, ok := s.TargetID()
	if !ok || tab == "" {
		t.Fatal("the local session exposed no target id (JD-A-002)")
	}
	// The reconnect: the stored endpoint of a local session (JD-A-006
	// validation) and the exact tab of the record (JD-A-002).
	s2, err := Open(Options{
		Provider:    ProviderLocal,
		WSURL:       conn,
		TargetID:    tab,
		SedeDomains: []string{"127.0.0.1"},
	})
	if err != nil {
		t.Fatalf("reconnect: %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	url, err := s2.CurrentURL()
	if err != nil {
		t.Fatalf("CurrentURL after the reconnect: %v", err)
	}
	if !strings.HasSuffix(url, "/form") {
		t.Fatalf("the reconnect landed on %s, want the same page the session was driving", url)
	}
	if tab2, ok := s2.TargetID(); !ok || tab2 != tab {
		t.Fatalf("the reconnect target = %q (ok=%v), want the stored tab %q", tab2, ok, tab)
	}
	// Terminate stops the browser the reconnect attached to, even though
	// the session that attached was `local`.
	if err := s2.Terminate(); err != nil {
		t.Fatalf("Terminate: %v", err)
	}
	// Best effort with a short timeout: the endpoint must stop answering,
	// so a third reconnect cannot attach any more (the browser is gone).
	deadline := time.Now().Add(10 * time.Second)
	for {
		s3, err := Open(Options{
			Provider:    ProviderLocal,
			WSURL:       conn,
			TargetID:    tab,
			SedeDomains: []string{"127.0.0.1"},
		})
		if err != nil {
			wantType(t, err, errs.TypeBrowserUnavailable, 6)
			break
		}
		_ = s3.Close()
		if time.Now().After(deadline) {
			t.Fatal("the browser is still reachable 10 s after Terminate")
		}
		time.Sleep(250 * time.Millisecond)
	}
	_ = s.Close()
}
