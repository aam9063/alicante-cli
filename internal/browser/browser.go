// Package browser drives the tramitar session over chromedp (ARRANQUE §5.5,
// §8): it opens a session with the providers `local` (Chrome or Chromium
// installed on this machine) and `cdp` (an already running browser reached
// over the DevTools protocol), reads the page live and acts on it.
//
// The package owns no policy of its own. Every list (forbidden fields,
// signature buttons, presenting buttons, identification domains) lives in
// internal/tramitar, and every read, write, click and screenshot goes through
// tramitar.GuardRead / GuardWrite / GuardClick / GuardShot before it touches
// the DOM. On an identification page those guards return
// errs.TypePersonActionRequired (exit code 3); outside the sede they return
// errs.TypeOutsideSede (exit code 2), and the session does nothing more.
//
// Providers:
//
//   - `local` (default): starts Chrome or Chromium on this machine; the
//     window is visible or headless according to Options.Headless.
//   - `cdp`: connects to ALICANTE_BROWSER_CDP=ws://...; the live view URL is
//     only surfaced through Session.LiveURL when the person gave it in
//     ALICANTE_BROWSER_LIVE_URL.
//   - `browserbase` (and any other name) is not implemented here (it is
//     TRAMITA-06): it is rejected with a clear Spanish error, never faked.
//
// The connection URL never comes out in a message, a log or an error: every
// place a browser URL could reach the output passes through
// tramitar.RedactConnectionURL, which keeps only scheme and host, and every
// diagnostic built from an external error goes through tramitar.RedactURLs,
// which applies the same redaction to every ws/wss/http(s) URL embedded in
// the text.
package browser

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	cdbrowser "github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/tramitar"
)

// Provider is the browser backend of a session.
type Provider string

// The providers of ARRANQUE §5.5 that this package implements. `browserbase`
// is a known name but not implemented (TRAMITA-06): it is rejected, not faked.
const (
	ProviderLocal Provider = "local"
	ProviderCDP   Provider = "cdp"
)

// providerBrowserbase is the name TRAMITA-06 will implement.
const providerBrowserbase = "browserbase"

// Environment variables. ALICANTE_BROWSER chooses the provider when the
// caller gives none; ALICANTE_BROWSER_CDP carries the ws:// endpoint of the
// `cdp` provider; ALICANTE_BROWSER_LIVE_URL is the live view URL that the
// person gives and that is only surfaced when it is set.
const (
	envProvider = "ALICANTE_BROWSER"
	envCDP      = "ALICANTE_BROWSER_CDP"
	envLiveURL  = "ALICANTE_BROWSER_LIVE_URL"
)

// Options opens a session.
type Options struct {
	// Provider is `local`, `cdp` or ""; "" reads ALICANTE_BROWSER and falls
	// back to `local`.
	Provider Provider
	// SedeDomains are the domains of the trámite's sede, passed to the
	// policy unchanged.
	SedeDomains []string
	// SessionMinutes is the session lifetime; 0 means the default 20, and
	// tramitar.SessionTTL accepts only 5..60.
	SessionMinutes int
	// Headless runs the local browser without a window; when Headless is
	// false the window of the local browser is visible.
	Headless bool
	// ChromePath is the Chrome or Chromium executable for `local`; empty
	// means the well-known installation paths and PATH.
	ChromePath string
	// WorkDir is the browser profile directory for `local`; empty means a
	// temporary directory that Close removes.
	WorkDir string
	// WSURL is the DevTools endpoint of the `cdp` provider, given directly
	// by the caller. It is how a later command reconnects to the browser a
	// previous command started (TRAMITA-04): the endpoint travels in the
	// 0600 connection-URL file of the session, never in any output. When it
	// is empty the endpoint comes from ALICANTE_BROWSER_CDP, as before.
	WSURL string
}

// Session is one tramitar browser session. One command runs one action
// (safeguard 9 of ARRANQUE §5.5): the methods here are for sequential use.
type Session struct {
	provider Provider
	sede     []string
	deadline time.Time

	ctx    context.Context
	cancel context.CancelFunc

	parentCancel context.CancelFunc // cancels the TTL parent of the session

	wsURL      string // `cdp` connection URL; never printed, only redacted
	chromePath string // `local` executable; not a secret
	profileDir string // profile directory; the temp one is removed by Close
	tmpProfile bool   // true when Open created the temp profile dir
	liveURL    string // surfaced only when the person set it
	closed     bool
}

// resolvedProvider is the outcome of reading the options and the environment.
type resolvedProvider struct {
	provider Provider
	wsURL    string
}

// resolveProvider applies the golden rule of provider resolution: Options
// first, then ALICANTE_BROWSER, then `local`. `browserbase` is known but not
// implemented (TRAMITA-06): browser_unavailable (exit code 6), so the caller
// falls back to the handoff. Any other name is a usage error.
func resolveProvider(opts Options) (resolvedProvider, error) {
	p := opts.Provider
	if p == "" {
		p = Provider(strings.TrimSpace(os.Getenv(envProvider)))
	}
	if p == "" {
		p = ProviderLocal
	}
	switch p {
	case ProviderLocal:
		return resolvedProvider{provider: ProviderLocal}, nil
	case ProviderCDP:
		// An explicit endpoint (the 0600 connection file of a session
		// record, TRAMITA-04) wins over the environment: the reconnect is
		// not a new configuration read.
		ws := strings.TrimSpace(opts.WSURL)
		if ws == "" {
			ws = strings.TrimSpace(os.Getenv(envCDP))
		}
		if ws == "" {
			return resolvedProvider{}, errs.Newf(errs.TypeUsage,
				"El proveedor cdp necesita el punto de conexión en la variable ALICANTE_BROWSER_CDP (ws://…); sin él no hay sesión.")
		}
		return resolvedProvider{provider: ProviderCDP, wsURL: ws}, nil
	case providerBrowserbase:
		return resolvedProvider{}, errs.Newf(errs.TypeBrowserUnavailable,
			"El proveedor browserbase no está disponible todavía (es la tarea TRAMITA-06): usa local, o cdp con ALICANTE_BROWSER_CDP, o el handoff, que siempre funciona.")
	default:
		return resolvedProvider{}, errs.Newf(errs.TypeUsage,
			"El proveedor %q no existe: los proveedores son local y cdp (browserbase llega con TRAMITA-06).",
			string(p))
	}
}

// ValidateProvider checks a provider name the caller resolves before it
// opens anything: local and cdp exist, browserbase is known but arrives with
// TRAMITA-06 (browser_unavailable, exit code 6), anything else is a usage
// error (2). The names are the same resolution Open applies; whether the
// endpoint of cdp is configured is Open's to answer.
func ValidateProvider(p Provider) error {
	switch p {
	case ProviderLocal, ProviderCDP:
		return nil
	case providerBrowserbase:
		return errs.Newf(errs.TypeBrowserUnavailable,
			"El proveedor browserbase no está disponible todavía (es la tarea TRAMITA-06): usa local, o cdp con ALICANTE_BROWSER_CDP, o el handoff, que siempre funciona.")
	default:
		return errs.Newf(errs.TypeUsage,
			"El proveedor %q no existe: los proveedores son local y cdp (browserbase llega con TRAMITA-06).",
			string(p))
	}
}

// Open starts a browser session. It never returns the connection URL: a cdp
// failure names the endpoint redacted with tramitar.RedactConnectionURL, and
// nothing here logs. Without Chrome or Chromium (`local`) or without a
// reachable `cdp` endpoint the error is errs.TypeBrowserUnavailable (exit
// code 6): the caller falls back to the handoff.
func Open(opts Options) (*Session, error) {
	res, err := resolveProvider(opts)
	if err != nil {
		return nil, err
	}
	ttl, err := tramitar.SessionTTL(opts.SessionMinutes)
	if err != nil {
		return nil, err
	}
	// The parent carries the TTL of the session (safeguard 7): when it
	// expires, the browser stops. Its cancel travels with the Session, and
	// Close calls it together with the browser context cancel.
	parent, pcancel := context.WithTimeout(context.Background(), ttl)
	return openOn(parent, pcancel, res, ttl, opts)
}

// openOn starts the resolved provider on the given TTL parent. Every error
// branch cancels the parent before returning (JD-A-006): a failed Open must
// leave no TTL context ticking behind, on the start failure and on the
// forced-allocation failure alike (there Close cancels it through
// s.parentCancel, set before the browser context is created).
func openOn(parent context.Context, pcancel context.CancelFunc, res resolvedProvider, ttl time.Duration, opts Options) (*Session, error) {
	s := &Session{
		provider:     res.provider,
		sede:         append([]string(nil), opts.SedeDomains...),
		deadline:     time.Now().Add(ttl),
		parentCancel: pcancel,
		wsURL:        res.wsURL,
		liveURL:      os.Getenv(envLiveURL),
	}
	fail := func(err error) (*Session, error) {
		pcancel()
		return nil, err
	}
	switch res.provider {
	case ProviderLocal:
		if err := s.startLocal(parent, opts); err != nil {
			return fail(err)
		}
	case ProviderCDP:
		if err := s.startCDP(parent); err != nil {
			return fail(err)
		}
	default:
		return fail(errs.New(errs.TypeInternal, "Error inesperado: proveedor desconocido tras la resolución."))
	}

	// Force the allocation now, so a browser that cannot start fails here
	// with browser_unavailable instead of failing later, mid-action.
	if _, err := chromedp.Run(s.ctx, chromedp.Location()); err != nil {
		_ = s.Close()
		return nil, unavailable("El navegador no arranca", err, s.wsURL)
	}
	return s, nil
}

// startLocal finds and starts Chrome or Chromium.
func (s *Session) startLocal(parent context.Context, opts Options) error {
	chrome, err := chromeExecutable(opts.ChromePath)
	if err != nil {
		return err
	}
	profile := opts.WorkDir
	if profile == "" {
		profile, err = os.MkdirTemp("", "alicante-browser-")
		if err != nil {
			return errs.Newf(errs.TypeBrowserUnavailable,
				"No se puede crear el perfil temporal del navegador: %v.", err)
		}
		s.tmpProfile = true
	}
	s.chromePath = chrome
	s.profileDir = profile

	// The default exec options already run headless; a visible window is
	// requested with VisibleWindow and the headless flag set back to false
	// (a bool flag set to false is dropped from the command line).
	base := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	base = append(base,
		chromedp.ExecPath(chrome),
		chromedp.UserDataDir(profile),
	)
	if opts.Headless {
		base = append(base, chromedp.Flag("disable-gpu", true))
	} else {
		base = append(base, chromedp.VisibleWindow, chromedp.Flag("headless", false))
	}
	allocCtx, acancel := chromedp.NewExecAllocator(parent, base...)
	_ = acancel // the browser context cancel below stops the process too
	ctx, cancel := chromedp.NewContext(allocCtx)
	s.ctx, s.cancel = ctx, cancel
	return nil
}

// startCDP connects to an already running browser through its DevTools
// websocket endpoint. The endpoint itself never comes out: errors carry it
// only redacted.
func (s *Session) startCDP(parent context.Context) error {
	allocCtx, acancel := remote.NewAllocator(parent, s.wsURL)
	_ = acancel
	ctx, cancel := chromedp.NewContext(allocCtx)
	s.ctx, s.cancel = ctx, cancel
	return nil
}

// unavailable builds the browser_unavailable error of a browser that cannot
// start or is gone. The connection URL, if any, only comes out redacted; the
// detail is for stderr and never carries the endpoint: the cause is a
// chromedp or dial error whose text can embed a ws:// or http(s):// URL, so
// it goes through tramitar.RedactURLs (JD-A-002).
func unavailable(what string, cause error, wsURL string) error {
	message := what + "; sin navegador no hay sesión de tramitar: revisa la instalación o usa el handoff, que siempre funciona."
	if wsURL != "" {
		message = fmt.Sprintf("%s (%s): revisa ALICANTE_BROWSER_CDP o usa el handoff, que siempre funciona.",
			what, tramitar.RedactConnectionURL(wsURL))
	}
	return &errs.Error{
		Type:    errs.TypeBrowserUnavailable,
		Message: message,
		Detail:  strings.TrimSpace(strings.Join([]string{what, detailOf(cause)}, ": ")),
	}
}

// detailOf keeps diagnostics on stderr only; the typed errors already carry a
// safe Spanish message, so those are reused as detail. Any other cause is an
// external error whose text can embed a browser URL: it is redacted before it
// can reach the output.
func detailOf(err error) string {
	if err == nil {
		return ""
	}
	var e *errs.Error
	if errors.As(err, &e) {
		return tramitar.RedactURLs(e.Message)
	}
	return tramitar.RedactURLs(err.Error())
}

// Close ends the session: the browser stops and the temporary profile
// directory (when Open created one) is removed. Close is idempotent.
func (s *Session) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true
	if s.cancel != nil {
		s.cancel()
	}
	if s.parentCancel != nil {
		s.parentCancel()
	}
	if s.tmpProfile && s.profileDir != "" {
		dir := s.profileDir
		s.profileDir = ""
		if err := os.RemoveAll(dir); err != nil {
			return errs.Newf(errs.TypeInternal,
				"No se ha podido borrar el perfil temporal del navegador en %s.", dir)
		}
	}
	return nil
}

// alive fails when the session is closed or past its deadline. The session
// closes itself at the end of its TTL (safeguard 7): an action after the
// deadline is browser_unavailable, and the caller falls back to the handoff.
func (s *Session) alive() error {
	if s == nil || s.closed || s.ctx == nil {
		return errs.New(errs.TypeBrowserUnavailable,
			"La sesión de tramitar ya está cerrada: ábrela de nuevo o usa el handoff.")
	}
	if time.Now().After(s.deadline) || s.ctx.Err() != nil {
		return errs.New(errs.TypeBrowserUnavailable,
			"La sesión de tramitar ha caducado: ábrela de nuevo o usa el handoff.")
	}
	return nil
}

// Navigate takes the session to a URL. Navigation itself is not guarded by
// the policy: the session starts where the caller starts it, and a page
// outside the sede simply turns the session outside (ClassifyURL decides),
// where the guards stop every read, write, click and capture. One navigation
// per call, no retries: the caller reads CurrentURL or Phase afterwards. The
// settle probe runs only when the page is a sede page (JD-A-005): on an
// identification or outside page no script touches the page at all.
func (s *Session) Navigate(rawURL string) error {
	if err := s.alive(); err != nil {
		return err
	}
	if _, err := chromedp.Run(s.ctx, chromedp.Navigate(rawURL)); err != nil {
		return s.browserGone(err)
	}
	current, err := chromedp.Run(s.ctx, chromedp.Location())
	if err != nil {
		return s.browserGone(err)
	}
	if tramitar.ClassifyURL(current, s.sede) != tramitar.URLSede {
		return nil
	}
	waitCtx, waitCancel := context.WithTimeout(s.ctx, clickSettleTimeout)
	defer waitCancel()
	_, _ = runJS[bool](waitCtx, settleJS)
	return nil
}

// CurrentURL returns the URL of the page the session is on. Reading the URL
// itself is not a DOM read: what the policy does with it (Phase, Fields,
// Buttons, Shot, Fill, Click) is what goes through the guards.
func (s *Session) CurrentURL() (string, error) {
	if err := s.alive(); err != nil {
		return "", err
	}
	url, err := chromedp.Run(s.ctx, chromedp.Location())
	if err != nil {
		return "", s.browserGone(err)
	}
	return url, nil
}

// LiveURL surfaces ALICANTE_BROWSER_LIVE_URL, and only when the person set
// it: it is the live view URL, given by the person, not a secret of the
// session.
func (s *Session) LiveURL() (string, bool) {
	if strings.TrimSpace(s.liveURL) == "" {
		return "", false
	}
	return s.liveURL, true
}

// SedeDomains returns the sede domains of the trámite, for the caller's
// reporting; the policy owns their meaning.
func (s *Session) SedeDomains() []string { return append([]string(nil), s.sede...) }

// Provider returns the provider of the session.
func (s *Session) Provider() Provider { return s.provider }

// Deadline returns the time the session closes itself.
func (s *Session) Deadline() time.Time { return s.deadline }

// ConnectionURL returns the DevTools endpoint of the running browser: for
// `cdp` the endpoint the session connected to (the one given in
// ALICANTE_BROWSER_CDP or in Options.WSURL); for `local` the endpoint Chrome
// itself published in the DevToolsActivePort file of its profile, so a later
// command can reconnect to the same browser (TRAMITA-04). The URL never
// reaches any output (safeguard 7): the caller stores it in the 0600
// connection file of the session record, which only `close` reads back and
// deletes. ok is false when the session carries no endpoint (a local browser
// that has not published it yet).
func (s *Session) ConnectionURL() (string, bool) {
	if s.provider == ProviderCDP && s.wsURL != "" {
		return s.wsURL, true
	}
	if s.profileDir == "" {
		return "", false
	}
	raw, err := os.ReadFile(filepath.Join(s.profileDir, "DevToolsActivePort"))
	if err != nil {
		return "", false
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) < 2 {
		return "", false
	}
	port := strings.TrimSpace(lines[0])
	path := strings.TrimSpace(lines[1])
	if port == "" || path == "" {
		return "", false
	}
	return "ws://127.0.0.1:" + port + path, true
}

// Terminate ends the session and stops the browser behind it: for a browser
// this session attached to over DevTools (the `cdp` provider, and every
// reconnect to the browser a previous command started, TRAMITA-04) it asks
// the browser to close itself first, so nothing keeps running after the
// session ends; for a browser it started (`local`) Close already stops the
// child process. The browser-close request is best effort: a browser that is
// already gone does not fail the ending of the session. Terminate is
// idempotent.
func (s *Session) Terminate() error {
	if s == nil || s.closed {
		return nil
	}
	if s.provider == ProviderCDP && s.ctx != nil {
		ctx, cancel := context.WithTimeout(s.ctx, terminateTimeout)
		defer cancel()
		_, _ = chromedp.CallBrowser(ctx, cdbrowser.Close, cdp.Empty{})
	}
	return s.Close()
}

// browserGone maps a chromedp failure after the session was healthy: a
// deadline, a cancelled context or a dead browser process is
// browser_unavailable (exit code 6); anything else is unexpected and stays
// internal.
func (s *Session) browserGone(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) || s.ctx.Err() != nil {
		return errs.New(errs.TypeBrowserUnavailable,
			"La sesión de tramitar ha caducado o el navegador se ha cerrado: ábrela de nuevo o usa el handoff.")
	}
	return errs.Newf(errs.TypeInternal, "Error inesperado del navegador: %v.", tramitar.RedactURLs(err.Error()))
}
