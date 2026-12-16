package browser

import (
	"os"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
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

// TestResolveProviderBrowserbaseNotFaked pins the TRAMITA-06 boundary:
// `browserbase` is a known name, it is not implemented here, and the
// rejection is browser_unavailable (exit code 6), so the caller falls back to
// the handoff. Never a fake integration.
func TestResolveProviderBrowserbaseNotFaked(t *testing.T) {
	_, err := resolveProvider(Options{Provider: "browserbase"})
	errType(t, err, errs.TypeBrowserUnavailable, 6)
	if !strings.Contains(err.(*errs.Error).Message, "TRAMITA-06") {
		t.Fatalf("the rejection should name the task that will bring it: %v", err)
	}
}

// TestResolveProviderUnknown pins that any other name is a usage error in
// Spanish, naming the valid providers.
func TestResolveProviderUnknown(t *testing.T) {
	_, err := resolveProvider(Options{Provider: "firefox"})
	errType(t, err, errs.TypeUsage, 2)
	if !strings.Contains(err.(*errs.Error).Message, "local y cdp") {
		t.Fatalf("the usage error should name the valid providers: %v", err)
	}
}

// TestCDPDialFailureRedacted pins safeguard 7: when the cdp endpoint cannot
// be reached, the error names the endpoint only redacted (scheme and host,
// never path, query or token).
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
	message := err.(*errs.Error).Message
	if strings.Contains(message, secret) {
		t.Fatalf("the connection URL leaked the token: %q", message)
	}
	if strings.Contains(message, "devtools/browser") {
		t.Fatalf("the connection URL leaked the path: %q", message)
	}
	if !strings.Contains(message, "ws://127.0.0.1:1") {
		t.Fatalf("the message should keep the redacted scheme and host: %q", message)
	}
	if strings.Contains(message, "?") {
		t.Fatalf("the message should carry no query: %q", message)
	}
	if s != nil {
		t.Fatalf("a failed Open must return no session, got %v", s)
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
