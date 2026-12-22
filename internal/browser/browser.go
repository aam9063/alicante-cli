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
//   - `browserbase` is out of scope by the owner's decision (2026-12-21):
//     this CLI uses no remote browser and does not tramitar by itself. The
//     name is accepted and answers browser_unavailable (exit code 6) with an
//     honest message that sends the caller to local or cdp (the CLI opens the
//     start URL in the person's browser so she identifies with Cl@ve or
//     certificate and continues herself) or to the handoff. Any other name is
//     a usage error.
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
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	cdbrowser "github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/tramitar"
)

// Provider is the browser backend of a session.
type Provider string

// The providers of ARRANQUE §5.5 that this package implements. `browserbase`
// is an accepted name but out of scope by the owner's decision (2026-12-21):
// no remote browser, no autonomous tramitación; it answers
// browser_unavailable honestly, never faked.
const (
	ProviderLocal Provider = "local"
	ProviderCDP   Provider = "cdp"
)

// providerBrowserbase is the accepted-but-out-of-scope provider name: it
// answers browser_unavailable with the honest no-go of browserbaseNoGo.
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
	// NeedsSignature is whether the trámite of the session ends in a
	// signature the person makes (the catalog entry's NeedsSignature,
	// TRAMITA-05). Only such a session probes the observed signature markers
	// of the page («Firma con sello de órgano», «Firmado N de M»), so a page
	// of a trámite that never signs cannot turn into the signature phase by a
	// false positive of its text (JD-A-004).
	NeedsSignature bool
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
	// WSURL is the DevTools endpoint of a reconnect, read back from the
	// 0600 connection file of a session record (TRAMITA-04): the later
	// command attaches to the browser a previous one started, and the
	// endpoint never reaches any output. A stored endpoint is validated
	// before it is trusted (JD-A-006): for a session that was `local`, it
	// must be a ws/wss URL on the loopback of this machine; for a session
	// that was `cdp`, it must still be the endpoint of
	// ALICANTE_BROWSER_CDP. When it is empty the endpoint comes from
	// ALICANTE_BROWSER_CDP, as before (a fresh attach, not a reconnect).
	WSURL string
	// TargetID is the CDP target id of the tab a reconnect must land on
	// (TRAMITA-04, JD-A-002): start stores the id of the tab it opened in
	// the session record, and every later command reconnects to that exact
	// tab, even when the person opened Cl@ve popups or extra tabs in the
	// same browser. Empty means the allocator picks or creates a target,
	// as before.
	TargetID string
	// ConnectTimeout bounds how long Open waits for the browser to answer:
	// the websocket dial and the first allocation. Zero keeps the defaults
	// (the dial timeout of the transport and the session TTL as the parent
	// of the session). The best-effort cleanup of stored sessions
	// (doctor --clean) sets it to a few seconds, so an endpoint that does
	// not answer does not hold the clean for the record TTL (JD-A-002).
	ConnectTimeout time.Duration
}

// Session is one tramitar browser session. One command runs one action
// (safeguard 9 of ARRANQUE §5.5): the methods here are for sequential use.
type Session struct {
	provider Provider
	sede     []string
	// needsSignature says whether the trámite declares a signature the
	// person makes: the observed signature markers of the page are only
	// consulted on such a session (JD-A-004).
	needsSignature bool
	deadline       time.Time

	ctx    context.Context
	cancel context.CancelFunc

	parentCancel context.CancelFunc // cancels the TTL parent of the session

	wsURL      string // DevTools connection URL; never printed, only redacted
	chromePath string // `local` executable; not a secret
	profileDir string // profile directory; the temp one is removed by Close
	tmpProfile bool   // true when Open created the temp profile dir
	liveURL    string // surfaced only when the person set it
	// attached says the session connected over DevTools to a browser it did
	// not start as a child process (the `cdp` provider, and every reconnect
	// to the browser a previous command started, TRAMITA-04): stopping such
	// a session asks the browser to close itself.
	attached bool
	closed   bool
}

// resolvedProvider is the outcome of reading the options and the environment.
type resolvedProvider struct {
	provider Provider
	wsURL    string
	// reconnect says the endpoint came stored (the 0600 connection file of
	// a session record, TRAMITA-04): the open attaches to the browser a
	// previous command started, it never starts a new one.
	reconnect bool
}

// resolveProvider applies the golden rule of provider resolution: Options
// first, then ALICANTE_BROWSER, then `local`. `browserbase` is accepted but
// out of scope by the owner's decision: no remote browser and no autonomous
// tramitación, so it answers browser_unavailable (exit code 6) with the
// honest message of browserbaseNoGo. Any other name is a usage error. An
// explicit endpoint (Options.WSURL) is always a stored reconnect of
// TRAMITA-04, and it is validated before it is trusted (JD-A-006).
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
		// An explicit endpoint is a reconnect to the browser this CLI
		// launched before (TRAMITA-04): it attaches over DevTools to that
		// browser, it never starts a new one. The stored endpoint is only
		// trusted when it is a ws/wss DevTools URL on the loopback of this
		// machine, the only shape a local browser publishes in its
		// DevToolsActivePort file (JD-A-006).
		if ws := strings.TrimSpace(opts.WSURL); ws != "" {
			if !wsLoopbackEndpoint(ws) {
				return resolvedProvider{}, errs.Newf(errs.TypeBrowserUnavailable,
					"El punto de conexión guardado de la sesión (%s) no es un endpoint DevTools local de este equipo (ws://… en 127.0.0.1): la sesión no se puede recuperar; ábrela de nuevo con start o usa el handoff, que siempre funciona.",
					tramitar.RedactConnectionURL(ws))
			}
			return resolvedProvider{provider: ProviderLocal, wsURL: ws, reconnect: true}, nil
		}
		return resolvedProvider{provider: ProviderLocal}, nil
	case ProviderCDP:
		env := strings.TrimSpace(os.Getenv(envCDP))
		ws := strings.TrimSpace(opts.WSURL)
		if ws != "" {
			// A stored endpoint (the 0600 connection file of a session
			// record, TRAMITA-04) is only trusted when it is still the one
			// the person configured: a cdp browser was already running and
			// is not this CLI's, so the reconnect must land exactly where
			// ALICANTE_BROWSER_CDP points now, or nowhere (JD-A-006).
			if env == "" {
				return resolvedProvider{}, errs.Newf(errs.TypeBrowserUnavailable,
					"La sesión guardó un punto de conexión de cdp, pero ALICANTE_BROWSER_CDP no está configurada ahora: sin ella no hay navegador al que volver; ábrela de nuevo con start o usa el handoff, que siempre funciona.")
			}
			if env != ws {
				return resolvedProvider{}, errs.Newf(errs.TypeBrowserUnavailable,
					"El punto de conexión guardado de la sesión (%s) no coincide con ALICANTE_BROWSER_CDP: la sesión se abrió con otro navegador; ábrela de nuevo con start o usa el handoff, que siempre funciona.",
					tramitar.RedactConnectionURL(ws))
			}
			return resolvedProvider{provider: ProviderCDP, wsURL: ws, reconnect: true}, nil
		}
		if env == "" {
			return resolvedProvider{}, errs.Newf(errs.TypeUsage,
				"El proveedor cdp necesita el punto de conexión en la variable ALICANTE_BROWSER_CDP (ws://…); sin él no hay sesión.")
		}
		return resolvedProvider{provider: ProviderCDP, wsURL: env}, nil
	case providerBrowserbase:
		return resolvedProvider{}, browserbaseNoGo()
	default:
		return resolvedProvider{}, unknownProviderError(string(p))
	}
}

// browserbaseNoGo is the honest answer of the browserbase provider (owner
// decision 2026-12-21): no remote browser and no autonomous tramitación. It
// is browser_unavailable (exit code 6) so the caller opens the start URL in
// the person's browser with local or cdp, or uses the handoff.
func browserbaseNoGo() error {
	return errs.New(errs.TypeBrowserUnavailable,
		"El proveedor browserbase no se ofrece: este CLI no usa un navegador remoto ni tramita por ti. Usa local o cdp para abrir la URL de inicio en tu navegador (tú te identificas con Cl@ve o certificado y sigues tú), o el handoff, que siempre funciona.")
}

// unknownProviderError is the usage error (2) of a provider name that is
// neither local, cdp nor the accepted browserbase.
func unknownProviderError(name string) error {
	return errs.Newf(errs.TypeUsage,
		"El proveedor %q no existe: los proveedores son local y cdp (browserbase no se ofrece: no hay navegador remoto).", name)
}

// wsLoopbackEndpoint reports whether raw is a ws:// or wss:// URL whose host
// is loopback: the only shape of the DevTools endpoint a local browser
// publishes in its DevToolsActivePort file (TRAMITA-04, JD-A-006).
func wsLoopbackEndpoint(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil {
		return false
	}
	if u.Scheme != "ws" && u.Scheme != "wss" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "::1" || strings.HasPrefix(host, "127.")
}

// ValidateProvider checks a provider name the caller resolves before it
// opens anything: local and cdp exist, browserbase is accepted but out of
// scope by the owner's decision (browser_unavailable, exit code 6, with the
// honest message of browserbaseNoGo), anything else is a usage error (2).
// The names are the same resolution Open applies; whether the endpoint of
// cdp is configured is Open's to answer.
func ValidateProvider(p Provider) error {
	switch p {
	case ProviderLocal, ProviderCDP:
		return nil
	case providerBrowserbase:
		return browserbaseNoGo()
	default:
		return unknownProviderError(string(p))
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
	// Close calls it together with the browser context cancel. A caller that
	// only needs a best-effort open (the cleanup of doctor --clean) bounds
	// the wait with ConnectTimeout instead of the session TTL (JD-A-002).
	parentTTL := ttl
	if opts.ConnectTimeout > 0 && opts.ConnectTimeout < parentTTL {
		parentTTL = opts.ConnectTimeout
	}
	parent, pcancel := context.WithTimeout(context.Background(), parentTTL)
	return openOn(parent, pcancel, res, ttl, opts)
}

// openOn starts the resolved provider on the given TTL parent. Every error
// branch cancels the parent before returning (JD-A-006): a failed Open must
// leave no TTL context ticking behind, on the start failure and on the
// forced-allocation failure alike (there Close cancels it through
// s.parentCancel, set before the browser context is created).
func openOn(parent context.Context, pcancel context.CancelFunc, res resolvedProvider, ttl time.Duration, opts Options) (*Session, error) {
	s := &Session{
		provider:       res.provider,
		sede:           append([]string(nil), opts.SedeDomains...),
		needsSignature: opts.NeedsSignature,
		deadline:       time.Now().Add(ttl),
		parentCancel:   pcancel,
		wsURL:          res.wsURL,
		liveURL:        os.Getenv(envLiveURL),
	}
	fail := func(err error) (*Session, error) {
		pcancel()
		return nil, err
	}
	switch res.provider {
	case ProviderLocal:
		if res.reconnect {
			// A reconnect attaches over DevTools to the browser a previous
			// command started: starting a new Chrome here would leave the
			// session's own browser orphaned (TRAMITA-04, JD-A-006).
			if err := s.startCDP(parent, opts); err != nil {
				return fail(err)
			}
		} else if err := s.startLocal(parent, opts); err != nil {
			return fail(err)
		}
	case ProviderCDP:
		if err := s.startCDP(parent, opts); err != nil {
			return fail(err)
		}
	default:
		return fail(errs.New(errs.TypeInternal, "Error inesperado: proveedor desconocido tras la resolución."))
	}

	// Force the allocation now, so a browser that cannot start fails here
	// with browser_unavailable instead of failing later, mid-action.
	if _, err := chromedp.Run(s.ctx, chromedp.Location()); err != nil {
		_ = s.Close()
		what := "El navegador no arranca"
		if res.reconnect {
			what = "El navegador de la sesión ya no responde"
		}
		return nil, unavailable(what, err, s.wsURL)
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
		// The DevTools server on a port makes Chrome publish its endpoint
		// in the DevToolsActivePort file of the profile (ConnectionURL),
		// which is what a later command reconnects to (TRAMITA-04,
		// JD-A-009): with the default CDP-over-pipe transport Chrome
		// publishes nothing and the reconnect has no endpoint to read. The
		// port transport also needs the websocket dialer option.
		chromedp.Flag("remote-debugging-port", "0"),
		remote.WebSocket,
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
// websocket endpoint: a fresh `cdp` attach, or the reconnect to the browser
// a previous command started (TRAMITA-04). With a target id (JD-A-002) the
// context attaches to that exact tab, so a later status, fill or click lands
// on the page the session was driving even when the person opened Cl@ve
// popups or extra tabs in the same browser. The endpoint itself never comes
// out: errors carry it only redacted.
func (s *Session) startCDP(parent context.Context, opts Options) error {
	var allocOpts []remote.Option
	if opts.ConnectTimeout > 0 {
		// The dial of the websocket is bounded by the caller's short
		// ConnectTimeout instead of the dial default (JD-A-002).
		allocOpts = append(allocOpts, remote.WithDialTimeout(opts.ConnectTimeout))
	}
	allocCtx, acancel := remote.NewAllocator(parent, s.wsURL, allocOpts...)
	_ = acancel
	var ctxOpts []chromedp.ContextOption
	if id := strings.TrimSpace(opts.TargetID); id != "" {
		ctxOpts = append(ctxOpts, chromedp.WithTargetID(target.ID(id)))
	}
	ctx, cancel := chromedp.NewContext(allocCtx, ctxOpts...)
	s.ctx, s.cancel = ctx, cancel
	s.attached = true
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
	current, err := locateURL(s.ctx)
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
// Buttons, Shot, Fill, Click) is what goes through the guards. It reads
// through the locateURL seam, like every URL read of this package.
func (s *Session) CurrentURL() (string, error) {
	if err := s.alive(); err != nil {
		return "", err
	}
	url, err := locateURL(s.ctx)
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
	if s.attached && s.ctx != nil {
		ctx, cancel := context.WithTimeout(s.ctx, terminateTimeout)
		defer cancel()
		_, _ = chromedp.CallBrowser(ctx, cdbrowser.Close, cdp.Empty{})
	}
	return s.Close()
}

// TargetID returns the CDP target id of the tab the session drives: start
// stores it in the session record, and every reconnect lands on this exact
// tab (TRAMITA-04, JD-A-002). ok is false before the browser is up.
func (s *Session) TargetID() (string, bool) {
	if s == nil || s.ctx == nil {
		return "", false
	}
	c := chromedp.FromContext(s.ctx)
	if c == nil || c.Target == nil || c.Target.TargetID == "" {
		return "", false
	}
	return string(c.Target.TargetID), true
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
