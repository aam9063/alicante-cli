package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/tramitar"
)

// errType asserts that err is the typed error the caller expects and that it
// maps to the stable exit code of ARRANQUE §6.3.
func errType(t *testing.T, err error, want errs.Type, wantCode int) {
	t.Helper()
	if err == nil {
		t.Fatalf("want error of type %s, got nil", want)
	}
	var e *errs.Error
	if !asTyped(err, &e) {
		t.Fatalf("want *errs.Error, got %T: %v", err, err)
	}
	if e.Type != want {
		t.Fatalf("error type = %s, want %s (%v)", e.Type, want, err)
	}
	if e.Message == "" {
		t.Fatalf("error of type %s carries no Spanish message", e.Type)
	}
	if code := errs.ExitCode(e.Type); code != wantCode {
		t.Fatalf("exit code for %s = %d, want %d", e.Type, code, wantCode)
	}
}

func asTyped(err error, target **errs.Error) bool {
	e, ok := err.(*errs.Error)
	if ok {
		*target = e
	}
	return ok
}

// TestResolveProviderExplicitAndEnv pins the provider resolution: the options
// win over the environment, the environment over the `local` default, and the
// known names are exactly local and cdp.
func TestResolveProviderExplicitAndEnv(t *testing.T) {
	t.Setenv(envProvider, "")
	res, err := resolveProvider(Options{})
	if err != nil {
		t.Fatalf("empty options and empty env: %v", err)
	}
	if res.provider != ProviderLocal {
		t.Fatalf("provider = %s, want local", res.provider)
	}

	t.Setenv(envProvider, "cdp")
	t.Setenv(envCDP, "ws://127.0.0.1:1/devtools/browser/xyz")
	res, err = resolveProvider(Options{})
	if err != nil {
		t.Fatalf("provider from env: %v", err)
	}
	if res.provider != ProviderCDP {
		t.Fatalf("provider = %s, want cdp", res.provider)
	}

	res, err = resolveProvider(Options{Provider: ProviderLocal})
	if err != nil {
		t.Fatalf("explicit provider: %v", err)
	}
	if res.provider != ProviderLocal {
		t.Fatalf("explicit provider lost against the env: got %s, want local", res.provider)
	}
}

// TestResolveProviderCDPNeedsEndpoint pins that `cdp` without
// ALICANTE_BROWSER_CDP is a usage error: without the endpoint there is no
// session.
func TestResolveProviderCDPNeedsEndpoint(t *testing.T) {
	t.Setenv(envProvider, "cdp")
	t.Setenv(envCDP, "")
	_, err := resolveProvider(Options{})
	errType(t, err, errs.TypeUsage, 2)
}

// TestResolveProviderReconnectLocalValidatesLoopback pins JD-A-006 for a
// local session: an explicit endpoint is a reconnect to the browser this CLI
// launched before (TRAMITA-04), and it is only accepted when it is a ws/wss
// DevTools URL on the loopback of this machine — the only shape a local
// browser publishes in its DevToolsActivePort file. Anything else is
// browser_unavailable (6), never a blind attach.
func TestResolveProviderReconnectLocalValidatesLoopback(t *testing.T) {
	t.Setenv(envProvider, "")
	for _, ws := range []string{
		"ws://127.0.0.1:9222/devtools/browser/x",
		"wss://127.0.0.1:9223/devtools/browser/x",
		"ws://localhost:9222/devtools/browser/x",
		"ws://127.9.0.1:9222/devtools/browser/x",
	} {
		res, err := resolveProvider(Options{Provider: ProviderLocal, WSURL: ws})
		if err != nil {
			t.Fatalf("reconnect endpoint %s: %v", ws, err)
		}
		if res.provider != ProviderLocal || res.wsURL != ws {
			t.Errorf("reconnect endpoint %s: provider = %s, endpoint = %s", ws, res.provider, res.wsURL)
		}
	}
	for _, bad := range []string{
		"http://127.0.0.1:9222/devtools/browser/x",
		"ws://example.com:9222/devtools/browser/x",
		"not a url",
	} {
		_, err := resolveProvider(Options{Provider: ProviderLocal, WSURL: bad})
		errType(t, err, errs.TypeBrowserUnavailable, 6)
		if !strings.Contains(err.(*errs.Error).Message, "handoff") {
			t.Errorf("the rejection of %q does not offer the handoff: %q", bad, err.(*errs.Error).Message)
		}
	}
}

// TestResolveProviderReconnectCDPNeedsEnv pins JD-A-006 for a cdp session:
// the endpoint stored in the 0600 connection file is only trusted when
// ALICANTE_BROWSER_CDP still names exactly that endpoint — a cdp browser is
// not this CLI's, so the reconnect must land where the person configured it,
// or nowhere. Missing or different: browser_unavailable (6).
func TestResolveProviderReconnectCDPNeedsEnv(t *testing.T) {
	t.Setenv(envProvider, "")
	stored := "ws://127.0.0.1:9222/devtools/browser/stored"
	t.Setenv(envCDP, "")
	_, err := resolveProvider(Options{Provider: ProviderCDP, WSURL: stored})
	errType(t, err, errs.TypeBrowserUnavailable, 6)
	if !strings.Contains(err.(*errs.Error).Message, "ALICANTE_BROWSER_CDP") {
		t.Errorf("the message does not name the variable: %q", err.(*errs.Error).Message)
	}
	t.Setenv(envCDP, "ws://127.0.0.1:9999/devtools/browser/other")
	_, err = resolveProvider(Options{Provider: ProviderCDP, WSURL: stored})
	errType(t, err, errs.TypeBrowserUnavailable, 6)
	t.Setenv(envCDP, stored)
	res, err := resolveProvider(Options{Provider: ProviderCDP, WSURL: stored})
	if err != nil {
		t.Fatalf("stored endpoint equals the configured one: %v", err)
	}
	if res.provider != ProviderCDP || res.wsURL != stored {
		t.Errorf("reconnect endpoint: provider = %s, endpoint = %s", res.provider, res.wsURL)
	}
	// The fresh `cdp` session from the environment alone keeps working.
	res, err = resolveProvider(Options{Provider: ProviderCDP})
	if err != nil {
		t.Fatalf("fresh cdp from the environment: %v", err)
	}
	if res.provider != ProviderCDP || res.wsURL != stored {
		t.Errorf("fresh cdp: provider = %s, endpoint = %s", res.provider, res.wsURL)
	}
}

// TestResolveProviderBrowserbaseNotFaked pins the owner's decision (2026-12-21):
// `browserbase` is accepted as a name but this CLI offers no remote browser
// and does not tramitar by itself; the answer is browser_unavailable (exit
// code 6) with an honest message that sends the person to local or cdp (the
// CLI opens the start URL in their browser) or to the handoff. Never a fake
// integration and never a pending-task promise.
func TestResolveProviderBrowserbaseNotFaked(t *testing.T) {
	_, resolveErr := resolveProvider(Options{Provider: "browserbase"})
	for _, err := range []error{resolveErr, ValidateProvider("browserbase")} {
		errType(t, err, errs.TypeBrowserUnavailable, 6)
		msg := err.(*errs.Error).Message
		lower := strings.ToLower(msg)
		for _, banned := range []string{"tramita-06", "todavía", "pendiente"} {
			if strings.Contains(lower, banned) {
				t.Errorf("the browserbase message still promises a pending task (%q): %q", banned, msg)
			}
		}
		for _, want := range []string{"no se ofrece", "navegador remoto", "local", "cdp", "cl@ve", "certificado", "handoff"} {
			if !strings.Contains(lower, want) {
				t.Errorf("the browserbase message does not say %q: %q", want, msg)
			}
		}
	}
}

// TestResolveProviderUnknown pins that any other name is a usage error in
// Spanish, naming the valid providers and without the old TRAMITA-06 promise.
func TestResolveProviderUnknown(t *testing.T) {
	_, err := resolveProvider(Options{Provider: "firefox"})
	errType(t, err, errs.TypeUsage, 2)
	msg := err.(*errs.Error).Message
	if !strings.Contains(msg, "local y cdp") {
		t.Fatalf("the usage error should name the valid providers: %v", err)
	}
	if strings.Contains(strings.ToLower(msg), "tramita-06") {
		t.Errorf("the usage error still promises TRAMITA-06: %q", msg)
	}
}

// TestCDPDialFailureRedacted pins safeguard 7: when the cdp endpoint cannot
// be reached, the error names the endpoint only redacted (scheme and host,
// never path, query or token), in the Message and also in the Detail that
// goes to stderr (JD-A-002).
func TestCDPDialFailureRedacted(t *testing.T) {
	t.Setenv(envProvider, "cdp")
	secret := "clave-secreta-1234"
	t.Setenv(envCDP, "ws://127.0.0.1:1/devtools/browser/xyz?token="+secret)
	s, err := Open(Options{SessionMinutes: 5})
	if err == nil {
		s.Close()
		t.Fatal("an unreachable cdp endpoint must fail, got a session")
	}
	errType(t, err, errs.TypeBrowserUnavailable, 6)
	e := err.(*errs.Error)
	for _, label := range []string{"Message", "Detail"} {
		out := e.Message
		if label == "Detail" {
			out = e.Detail
		}
		if strings.Contains(out, secret) {
			t.Fatalf("the %s leaked the token: %q", label, out)
		}
		if strings.Contains(out, "devtools/browser") {
			t.Fatalf("the %s leaked the path: %q", label, out)
		}
		if strings.Contains(out, "127.0.0.1:1/") {
			t.Fatalf("the %s leaked the path after the host: %q", label, out)
		}
		if strings.Contains(out, "?") {
			t.Fatalf("the %s should carry no query: %q", label, out)
		}
	}
	if !strings.Contains(e.Message, "ws://127.0.0.1:1") {
		t.Fatalf("the message should keep the redacted scheme and host: %q", e.Message)
	}
	if s != nil {
		t.Fatalf("a failed Open must return no session, got %v", s)
	}
}

// TestOpenFailureCancelsTTLParent pins JD-A-006 at the code level, without
// a browser: every error branch of openOn (the provider start failure and the
// unknown-provider branch) cancels the TTL parent before returning, so a
// failed Open leaves no context ticking behind. The parent is created by the
// test, so its cancellation is observable and deterministic.
func TestOpenFailureCancelsTTLParent(t *testing.T) {
	parent, pcancel := context.WithCancel(context.Background())
	defer pcancel()
	_, err := openOn(parent, pcancel, resolvedProvider{provider: ProviderLocal}, 5*time.Minute,
		Options{ChromePath: `C:\definitely\not\here\chrome.exe`})
	errType(t, err, errs.TypeBrowserUnavailable, 6)
	if e := parent.Err(); e != context.Canceled {
		t.Fatalf("after a failed Open the TTL parent must be cancelled, got %v", e)
	}

	parent2, pcancel2 := context.WithCancel(context.Background())
	defer pcancel2()
	_, err = openOn(parent2, pcancel2, resolvedProvider{provider: Provider("no-existe")}, 5*time.Minute, Options{})
	errType(t, err, errs.TypeInternal, 1)
	if e := parent2.Err(); e != context.Canceled {
		t.Fatalf("after a failed Open the TTL parent must be cancelled, got %v", e)
	}
}

// TestSessionTTLRespectedByOptions pins that the session lifetime is the
// policy's (tramitar.SessionTTL): an out-of-range value is a usage error, not
// a silent default.
func TestSessionTTLRespectedByOptions(t *testing.T) {
	t.Setenv(envProvider, "cdp")
	t.Setenv(envCDP, "ws://127.0.0.1:1/devtools/browser/xyz")
	_, err := Open(Options{SessionMinutes: 3})
	if err == nil {
		t.Fatal("an out-of-range TTL must fail before anything else")
	}
	errType(t, err, errs.TypeUsage, 2)
}

// TestPhaseFromPathTokens pins the whole-token phase rule of the URL path
// (JD-A-004): the markers match whole words of the lowercased path with the
// policy's tokenizer, never substrings ("/confirmacion" is not a signature
// page because it contains "firma"), and the query and the fragment of the
// URL are stripped before matching ("/formulario#firma" is not signature).
func TestPhaseFromPathTokens(t *testing.T) {
	cases := []struct {
		raw    string
		want   tramitar.Phase
		wantOK bool
	}{
		{"https://sede.example/firma", tramitar.PhaseSignature, true},
		{"https://sede.example/FIRMA", tramitar.PhaseSignature, true},
		{"https://sede.example/firmar?page=2", tramitar.PhaseSignature, true},
		{"https://sede.example/signar", tramitar.PhaseSignature, true},
		{"https://sede.example/signatura", tramitar.PhaseSignature, true},
		{"https://sede.example/sign", tramitar.PhaseSignature, true},
		{"https://sede.example/confirmacion", "", false},
		{"https://sede.example/asignacion-cita", "", false},
		{"https://sede.example/designacion", "", false},
		{"https://sede.example/formulario#firma", "", false},
		{"https://sede.example/justificante", tramitar.PhaseReceipt, true},
		{"https://sede.example/justificant", tramitar.PhaseReceipt, true},
		{"https://sede.example/resguardo", tramitar.PhaseReceipt, true},
		{"https://sede.example/receipt", tramitar.PhaseReceipt, true},
		{"https://sede.example/tramites?info=firma", "", false},
	}
	for _, tc := range cases {
		phase, ok := phaseFromPath(tc.raw)
		if ok != tc.wantOK || (ok && phase != tc.want) {
			t.Fatalf("phaseFromPath(%q) = (%q, %v), want (%q, %v)", tc.raw, phase, ok, tc.want, tc.wantOK)
		}
	}
}

// TestChromeDetectionExplicitPathMissing pins the browser_unavailable of a
// Chrome path that does not exist: no silent fallback to another browser.
func TestChromeDetectionExplicitPathMissing(t *testing.T) {
	_, err := chromeExecutable(`C:\definitely\not\here\chrome.exe`)
	errType(t, err, errs.TypeBrowserUnavailable, 6)
}

// TestLiveURLOnlyWhenSet pins that ALICANTE_BROWSER_LIVE_URL is surfaced only
// when the person gave it.
func TestLiveURLOnlyWhenSet(t *testing.T) {
	s := &Session{}
	if _, ok := s.LiveURL(); ok {
		t.Fatal("no live URL should be surfaced when the variable is unset")
	}
	s.liveURL = "https://live.example/view/1"
	if got, ok := s.LiveURL(); !ok || got != s.liveURL {
		t.Fatalf("LiveURL = %q, %v; want the given value and true", got, ok)
	}
}

// TestClosedSessionFailsActions pins the self-closing behaviour of the
// session: after Close, every action is browser_unavailable (exit code 6)
// instead of touching a dead browser.
func TestClosedSessionFailsActions(t *testing.T) {
	s := &Session{closed: true}
	if err := s.alive(); errTypeOf(t, err) != errs.TypeBrowserUnavailable {
		t.Fatalf("a closed session must be browser_unavailable, got %v", err)
	}
}

// errTypeOf extracts the type of a typed error without a t.Fatal: for the
// comparison tests above.
func errTypeOf(t *testing.T, err error) errs.Type {
	t.Helper()
	var e *errs.Error
	if !asTyped(err, &e) {
		t.Fatalf("want *errs.Error, got %T: %v", err, err)
	}
	return e.Type
}

// TestTempProfileRemovedOnClose pins that Open's temporary profile directory
// is removed by Close: the session leaves no profile behind. A caller-given
// WorkDir is never touched.
func TestTempProfileRemovedOnClose(t *testing.T) {
	dir, err := os.MkdirTemp("", "alicante-browser-test-")
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{tmpProfile: true, profileDir: dir}
	if err := s.Close(); err != nil {
		t.Fatalf("Close of a session with a temp profile: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the temporary profile directory was not removed: %s", dir)
	}
	if s.profileDir != "" {
		t.Fatalf("Close must forget the removed directory, kept %q", s.profileDir)
	}

	// A caller-given WorkDir is never removed by Close.
	given := t.TempDir()
	s = &Session{tmpProfile: false, profileDir: given}
	if err := s.Close(); err != nil {
		t.Fatalf("Close of a session with a caller profile: %v", err)
	}
	if _, err := os.Stat(given); err != nil {
		t.Fatalf("Close must not remove a caller-given WorkDir: %v", err)
	}
}

// TestGuardSedeReadDecidesAtTheMomentOfTheRead pins the read-time
// re-classification of TRAMITA-04 JD-A-R2-001 (RES-01): the helper that
// guards every DOM read — the signature probes before and after a click —
// decides with the URL of the moment, not with the verdict of an instant
// ago: a sede page may be read, a Cl@ve identification screen is
// person_action_required (3) and anything outside the sede is outside_sede
// (2). The Session is built bare: the decision needs no browser.
func TestGuardSedeReadDecidesAtTheMomentOfTheRead(t *testing.T) {
	s := &Session{sede: []string{"sede.ejemplo.es"}}
	if err := s.guardSedeRead("https://sede.ejemplo.es/form"); err != nil {
		t.Errorf("a sede page must stay readable, got %v", err)
	}
	err := s.guardSedeRead("https://clave.gob.es/entrada")
	errType(t, err, errs.TypePersonActionRequired, 3)
	err = s.guardSedeRead("https://otro.ejemplo.es/form")
	errType(t, err, errs.TypeOutsideSede, 2)
	err = s.guardSedeRead("https://sede.ejemplo.es/autofirma")
	errType(t, err, errs.TypePersonActionRequired, 3)
}

// seamURLs and the script kinds the seam tests recognize: the fake answers
// each script by its own recognizable fragment, and every script the
// session evaluates is recorded, so the test can pin exactly which scripts
// ran — and that none ran on a page the policy does not allow (JD-A-005).
const (
	sedeTestURL           = "https://sede.ejemplo.es/tramitacion"
	identificationTestURL = "https://clave.gob.es/entrada"
	outsideTestURL        = "https://otro.ejemplo.es/form"
)

// scriptKind names the script of the package a source text belongs to, by
// the fragment that only that script carries.
func scriptKind(script string) string {
	switch {
	case strings.Contains(script, "editable.map"):
		return "fields"
	case strings.Contains(script, "els.map"):
		return "buttons"
	case strings.Contains(script, "el.click()"):
		return "click"
	case strings.Contains(script, "el.value = "):
		return "fill"
	case strings.Contains(script, "innerText"):
		return "signature"
	case strings.Contains(script, "document.body !== null"):
		return "settle"
	default:
		return "unknown"
	}
}

// seamFake drives a bare Session through the two seams of the package
// (JD-A-005): locateURL answers each url in order — the last one repeats —
// and evaluateJS records every script it is asked to evaluate and answers
// what the page would return for the known scripts. install restores both
// seams when the test ends.
type seamFake struct {
	urls    []string
	scripts []string
	// buttons, fields and the two observed signature markers configure the
	// page the seams answer; nil buttons keeps the original «Continuar» page.
	buttons     []string
	fields      []domField
	organSeal   bool
	signedCount bool
}

func (f *seamFake) install(t *testing.T) {
	t.Helper()
	origLocate, origEval := locateURL, evaluateJS
	at := 0
	locateURL = func(ctx context.Context) (string, error) {
		if at >= len(f.urls) {
			at = len(f.urls) - 1
		}
		url := f.urls[at]
		at++
		return url, nil
	}
	evaluateJS = func(ctx context.Context, script string) (json.RawMessage, error) {
		f.scripts = append(f.scripts, script)
		switch {
		case strings.Contains(script, "return {organSeal: organSeal, signedCount: signedCount}"):
			return json.RawMessage(fmt.Sprintf(`{"organSeal":%t,"signedCount":%t}`, f.organSeal, f.signedCount)), nil
		case strings.Contains(script, "editable.map"):
			if len(f.fields) == 0 {
				return json.RawMessage("[]"), nil
			}
			raw, _ := json.Marshal(f.fields)
			return raw, nil
		case strings.Contains(script, "els.map"):
			labels := f.buttons
			if labels == nil {
				labels = []string{"Continuar"}
			}
			raw, _ := json.Marshal(labels)
			return raw, nil
		case strings.Contains(script, "el.click()"):
			return json.RawMessage(`"ok"`), nil
		case strings.Contains(script, "el.value = "):
			return json.RawMessage(`"ok"`), nil
		case strings.Contains(script, "innerText"):
			return json.RawMessage(fmt.Sprintf(`{"length":3,"hash":1,"organSeal":%t,"signedCount":%t}`, f.organSeal, f.signedCount)), nil
		case strings.Contains(script, "document.body !== null"):
			return json.RawMessage("true"), nil
		default:
			return json.RawMessage("null"), nil
		}
	}
	t.Cleanup(func() { locateURL, evaluateJS = origLocate, origEval })
}

// bareSeamSession builds a Session without a browser: the seams stand in
// for the DevTools connection, so the policy decisions of the session run
// without Chrome.
func bareSeamSession() *Session {
	return &Session{
		sede:     []string{"sede.ejemplo.es"},
		ctx:      context.Background(),
		deadline: time.Now().Add(24 * time.Hour),
	}
}

// bareSeamSignatureSession is bareSeamSession for a trámite that declares a
// signature the person makes (NeedsSignature, JD-A-004): only such a session
// probes the observed signature markers of the page.
func bareSeamSignatureSession() *Session {
	s := bareSeamSession()
	s.needsSignature = true
	return s
}

// kindsOf answers the kinds, in order, of the scripts the seam recorded.
func kindsOf(scripts []string) []string {
	out := make([]string, 0, len(scripts))
	for _, script := range scripts {
		out = append(out, scriptKind(script))
	}
	return out
}

// sameKinds compares two kinds lists without an order dependency on the
// rest of the test.
func sameKinds(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestClickNeverEvaluatesAScriptOnAnIdentificationOrOutsidePage pins
// JD-A-005 and JD-A-003 (RES-01, ronda de corrección) through the seams of
// the package: every script evaluation of Click goes through evaluateJS and
// every URL read through locateURL, so the test sees exactly which scripts
// ran. When the page is no longer a sede page — before the pre-click
// signature read, after the click, or between the settle probe and the
// post-click signature read — no further script is evaluated at all: the
// typed error comes back with nothing pressed before the click, and the
// verdict stays "a click that leaves the sede is a change" after it,
// because the press already happened. The sub-second window between the
// classification and the evaluation itself cannot be closed (the comment of
// Click states it honestly); what these tests pin is that every
// classification runs at the moment of the read, immediately before and
// immediately after the settle probe.
func TestClickNeverEvaluatesAScriptOnAnIdentificationOrOutsidePage(t *testing.T) {
	const wantChange = true
	t.Run("identification between the guard and the pre-click signature read", func(t *testing.T) {
		f := &seamFake{urls: []string{sedeTestURL, sedeTestURL, identificationTestURL}}
		f.install(t)
		changed, err := bareSeamSession().Click("Continuar", false)
		if changed {
			t.Errorf("a refused click answered changed %v, want false", changed)
		}
		errType(t, err, errs.TypePersonActionRequired, 3)
		if got, want := kindsOf(f.scripts), []string{"buttons"}; !sameKinds(got, want) {
			t.Errorf("the scripts evaluated were %v, want only %v: the signature probe of an identification page must never run", got, want)
		}
	})
	t.Run("outside between the guard and the pre-click signature read", func(t *testing.T) {
		f := &seamFake{urls: []string{sedeTestURL, sedeTestURL, outsideTestURL}}
		f.install(t)
		changed, err := bareSeamSession().Click("Continuar", false)
		if changed {
			t.Errorf("a refused click answered changed %v, want false", changed)
		}
		errType(t, err, errs.TypeOutsideSede, 2)
		if got, want := kindsOf(f.scripts), []string{"buttons"}; !sameKinds(got, want) {
			t.Errorf("the scripts evaluated were %v, want only %v: no script of an outside page may run", got, want)
		}
	})
	t.Run("identification after the click, before the settle probe", func(t *testing.T) {
		f := &seamFake{urls: []string{sedeTestURL, sedeTestURL, sedeTestURL, identificationTestURL}}
		f.install(t)
		changed, err := bareSeamSession().Click("Continuar", false)
		if err != nil {
			t.Fatalf("Click after leaving the sede: %v", err)
		}
		if changed != wantChange {
			t.Errorf("changed = %v, want true (a click that leaves the sede is a change)", changed)
		}
		if got, want := kindsOf(f.scripts), []string{"buttons", "signature", "click"}; !sameKinds(got, want) {
			t.Errorf("the scripts evaluated were %v, want %v: neither the settle probe nor the post-click signature may run on an identification page", got, want)
		}
	})
	t.Run("outside after the settle probe, before the post-click signature read", func(t *testing.T) {
		f := &seamFake{urls: []string{sedeTestURL, sedeTestURL, sedeTestURL, sedeTestURL, outsideTestURL}}
		f.install(t)
		changed, err := bareSeamSession().Click("Continuar", false)
		if err != nil {
			t.Fatalf("Click after the page left the sede during the settle wait: %v", err)
		}
		if changed != wantChange {
			t.Errorf("changed = %v, want true (the press already happened)", changed)
		}
		if got, want := kindsOf(f.scripts), []string{"buttons", "signature", "click", "settle"}; !sameKinds(got, want) {
			t.Errorf("the scripts evaluated were %v, want %v: the post-click signature of an outside page must never run", got, want)
		}
	})
}

// TestPhaseDetectsSignatureMarkers pins the marker rule of the signature
// phase (TRAMITA-05, L2/L4) on a session whose trámite declares a signature
// (NeedsSignature, JD-A-004): the observed page «Firma con sello de órgano»
// («Firmado N de M») is PhaseSignature by its markers even when its button is
// a navigation label such as «Siguiente»; a form page without the markers
// stays PhaseForm. On a session whose trámite does not declare a signature
// the markers are not probed at all: the same text stays a normal form.
func TestPhaseDetectsSignatureMarkers(t *testing.T) {
	cases := []struct {
		name        string
		organSeal   bool
		signedCount bool
		want        tramitar.Phase
	}{
		{"organ seal marker only", true, false, tramitar.PhaseSignature},
		{"signed counter marker only", false, true, tramitar.PhaseSignature},
		{"both observed markers", true, true, tramitar.PhaseSignature},
		{"form page without markers", false, false, tramitar.PhaseForm},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &seamFake{
				urls:        []string{sedeTestURL},
				buttons:     []string{"Siguiente"},
				fields:      []domField{{Tag: "input", Type: "text", Name: "nombre", Label: "Nombre"}},
				organSeal:   tc.organSeal,
				signedCount: tc.signedCount,
			}
			f.install(t)
			phase, err := bareSeamSignatureSession().Phase()
			if err != nil {
				t.Fatalf("Phase: %v", err)
			}
			if phase != tc.want {
				t.Fatalf("Phase() = %s, want %s", phase, tc.want)
			}
		})
	}
}

// TestSignatureMarkersAreNotProbedOnANonSignatureSession pins JD-A-004: the
// observed marker text («Firma con sello de órgano», «Firmado 0 de 1») only
// means the signature phase on a session whose trámite declares a signature.
// On any other session the marker probe does not even run, so a page whose
// text happens to carry those words stays a normal form and its button is
// still pressed.
func TestSignatureMarkersAreNotProbedOnANonSignatureSession(t *testing.T) {
	f := &seamFake{
		urls:        []string{sedeTestURL},
		buttons:     []string{"Siguiente"},
		fields:      []domField{{Tag: "input", Type: "text", Name: "nombre", Label: "Nombre"}},
		organSeal:   true,
		signedCount: true,
	}
	f.install(t)
	phase, err := bareSeamSession().Phase()
	if err != nil {
		t.Fatalf("Phase: %v", err)
	}
	if phase != tramitar.PhaseForm {
		t.Fatalf("Phase() on a non-signature session = %s, want form", phase)
	}
	for _, kind := range kindsOf(f.scripts) {
		if kind == "signature" {
			t.Fatalf("the marker probe ran on a non-signature session: %v", kindsOf(f.scripts))
		}
	}

	f2 := &seamFake{
		urls:        []string{sedeTestURL},
		buttons:     []string{"Siguiente"},
		fields:      []domField{{Tag: "input", Type: "text", Name: "nombre", Label: "Nombre"}},
		organSeal:   true,
		signedCount: true,
	}
	f2.install(t)
	changed, err := bareSeamSession().Click("Siguiente", true)
	if err != nil {
		t.Fatalf("Click Siguiente on a marker page of a non-signature session: %v", err)
	}
	if changed {
		t.Errorf("changed = %v, want false on an unchanged page", changed)
	}
	got, want := kindsOf(f2.scripts), []string{"buttons", "signature", "click", "settle", "signature"}
	if !sameKinds(got, want) {
		t.Errorf("the scripts evaluated were %v, want %v: the button of a non-signature session is still clicked once", got, want)
	}
}

// TestFillRefusesWriteOnSignaturePage pins JD-A-001: Fill refuses to write on
// a page in signature phase with the same three signatures Click uses — the
// act named by the URL path, any signature button on the page and, on a
// session whose trámite declares a signature, the observed markers — with
// the typed signature-button error, and the fill script never runs.
func TestFillRefusesWriteOnSignaturePage(t *testing.T) {
	field := []domField{{Tag: "input", Type: "text", Name: "nombre", Label: "Nombre"}}
	cases := []struct {
		name      string
		url       string
		buttons   []string
		markers   bool
		signature bool
		wantKinds []string
	}{
		{"signature act in the URL path", "https://sede.ejemplo.es/firma", []string{"Siguiente"}, false, false, nil},
		{"signature button on the page", sedeTestURL, []string{"Firmar"}, false, false, []string{"buttons"}},
		{"observed markers on a signature session", sedeTestURL, []string{"Siguiente"}, true, true, []string{"buttons", "signature"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &seamFake{
				urls:        []string{tc.url},
				buttons:     tc.buttons,
				fields:      field,
				organSeal:   tc.markers,
				signedCount: tc.markers,
			}
			f.install(t)
			session := bareSeamSession()
			if tc.signature {
				session = bareSeamSignatureSession()
			}
			err := session.Fill("f0", "Persona de prueba")
			errType(t, err, errs.TypeSignatureButton, 2)
			lower := strings.ToLower(err.(*errs.Error).Message)
			for _, want := range []string{"ventana", "cli"} {
				if !strings.Contains(lower, want) {
					t.Errorf("the refusal message %q does not mention %q", err.(*errs.Error).Message, want)
				}
			}
			got := kindsOf(f.scripts)
			if !sameKinds(got, tc.wantKinds) {
				t.Errorf("the scripts evaluated were %v, want %v: the signature refusal comes before the fill script", got, tc.wantKinds)
			}
			for _, kind := range got {
				if kind == "fill" {
					t.Fatal("a fill script ran on a signature page")
				}
			}
		})
	}
}

// TestFillWritesOnNormalFormPage pins that the signature safeguard does not
// touch the normal form: the judged field is written once and the fill script
// runs.
func TestFillWritesOnNormalFormPage(t *testing.T) {
	f := &seamFake{
		urls:    []string{sedeTestURL},
		buttons: []string{"Siguiente"},
		fields:  []domField{{Tag: "input", Type: "text", Name: "nombre", Label: "Nombre"}},
	}
	f.install(t)
	if err := bareSeamSession().Fill("f0", "Persona de prueba"); err != nil {
		t.Fatalf("Fill on a normal form page: %v", err)
	}
	got, want := kindsOf(f.scripts), []string{"buttons", "fields", "fill"}
	if !sameKinds(got, want) {
		t.Errorf("the scripts evaluated were %v, want %v", got, want)
	}
}

// TestClickRefusesEveryButtonOnSignatureMarkerPage pins the safeguard of the
// signature page (TRAMITA-05, S3 and L4; JD-A-004) on a session whose trámite
// declares a signature: on the page whose title/visible text carries the
// observed markers, Click refuses ANY button — even «Siguiente» with
// --confirm — with the typed signature-button error, and no click script is
// ever evaluated.
func TestClickRefusesEveryButtonOnSignatureMarkerPage(t *testing.T) {
	for _, confirm := range []bool{false, true} {
		t.Run(fmt.Sprintf("confirm=%t", confirm), func(t *testing.T) {
			f := &seamFake{
				urls:        []string{sedeTestURL},
				buttons:     []string{"Siguiente"},
				organSeal:   true,
				signedCount: true,
			}
			f.install(t)
			changed, err := bareSeamSignatureSession().Click("Siguiente", confirm)
			if changed {
				t.Errorf("a refused click answered changed %v, want false", changed)
			}
			errType(t, err, errs.TypeSignatureButton, 2)
			lower := strings.ToLower(err.(*errs.Error).Message)
			for _, want := range []string{"ventana", "cli"} {
				if !strings.Contains(lower, want) {
					t.Errorf("the refusal message %q does not mention %q", err.(*errs.Error).Message, want)
				}
			}
			got, want := kindsOf(f.scripts), []string{"buttons", "signature"}
			if !sameKinds(got, want) {
				t.Errorf("the scripts evaluated were %v, want %v: the click script must never run on a signature page", got, want)
			}
			for _, kind := range got {
				if kind == "click" {
					t.Fatal("a click script ran on a signature page")
				}
			}
		})
	}
}

// TestClickRefusesButtonOnSignaturePath pins that the refusal covers any page
// already in PhaseSignature by its URL act, not only the marker page.
func TestClickRefusesButtonOnSignaturePath(t *testing.T) {
	f := &seamFake{
		urls:    []string{"https://sede.ejemplo.es/firma"},
		buttons: []string{"Siguiente"},
	}
	f.install(t)
	changed, err := bareSeamSession().Click("Siguiente", true)
	if changed {
		t.Errorf("a refused click answered changed %v, want false", changed)
	}
	errType(t, err, errs.TypeSignatureButton, 2)
	if len(f.scripts) != 0 {
		t.Errorf("the scripts evaluated were %v, want none before refusing a signature page", kindsOf(f.scripts))
	}
}

// TestClickAllowsNavigationButtonOnNormalFormPage pins that the signature
// safeguard does not touch normal pages: «Siguiente» on a page without the
// markers and without a signature act is still clicked once.
func TestClickAllowsNavigationButtonOnNormalFormPage(t *testing.T) {
	f := &seamFake{
		urls:    []string{sedeTestURL},
		buttons: []string{"Siguiente"},
	}
	f.install(t)
	changed, err := bareSeamSession().Click("Siguiente", true)
	if err != nil {
		t.Fatalf("Click Siguiente on a normal page: %v", err)
	}
	if changed {
		t.Errorf("changed = %v, want false on an unchanged page", changed)
	}
	got, want := kindsOf(f.scripts), []string{"buttons", "signature", "click", "settle", "signature"}
	if !sameKinds(got, want) {
		t.Errorf("the scripts evaluated were %v, want %v: a normal page still clicks once", got, want)
	}
}

// TestOpenConnectTimeoutBoundsTheDial pins JD-A-002: a ConnectTimeout bounds
// how long Open waits for an endpoint that accepts the connection and never
// answers the DevTools handshake, so the best-effort cleanup of
// doctor --clean cannot wait for the session TTL of the record. The endpoint
// is a loopback listener: nothing leaves the machine.
func TestOpenConnectTimeoutBoundsTheDial(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening on the loopback: %v", err)
	}
	var mu sync.Mutex
	var conns []net.Conn
	defer func() {
		_ = ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, conn := range conns {
			_ = conn.Close()
		}
	}()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			// Held without an answer: the handshake never completes.
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
		}
	}()
	ws := "ws://" + ln.Addr().String() + "/devtools/browser/hang"
	t.Setenv(envCDP, ws)
	start := time.Now()
	s, err := Open(Options{
		Provider:       ProviderCDP,
		WSURL:          ws,
		SessionMinutes: 5,
		ConnectTimeout: 400 * time.Millisecond,
	})
	elapsed := time.Since(start)
	if s != nil {
		_ = s.Close()
	}
	errType(t, err, errs.TypeBrowserUnavailable, 6)
	if elapsed > 5*time.Second {
		t.Fatalf("Open waited %v for an endpoint that does not answer: ConnectTimeout must bound it, not the dial default or the session TTL", elapsed)
	}
}
