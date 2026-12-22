package app

// The tramitar sessions (TRAMITA-04, Ola 2B): the six use cases behind
// `procedures do start|status|fill|click|shot|close` (§5.1) and the session
// store that keeps them alive across commands.
//
// A session is a directory under the app data dir (`sesiones/`, the same
// criterion as the local index of `places`, with XDG_DATA_HOME honoured):
// 0700 for the tree, and inside it the browser profile (`perfil/`), the
// captures (`capturas/`), the 0600 file with the browser connection URL
// (`conexion`) and the 0600 metadata (`sesion.json`). The connection URL
// never reaches any output (safeguard 7): it only travels in that file,
// which a later command reads to reconnect to the browser a previous command
// started, and which `close` deletes with the profile and the captures.
//
// The catalog is the injectable one of TRAMITA-03: the real registry carries
// the three trámites walked for real (the two of Deportes on 2026-12-18,
// DEP-08, and the certificado de empadronamiento on 2026-12-21, TRAMITA-05),
// and an injected empty catalog keeps the not_found (4) walkthrough notice
// covered. The
// browser is the injectable factory of this file: the real one is
// internal/browser (only used when Chrome exists and the caller asks for
// it); the tests inject a fake driver, so the whole lifecycle and every
// safeguard rejection are provable without Chrome.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/browser"
	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/tramitar"
)

// Layout of a session under the sessions root of the app data dir.
const (
	tramitarSessionsDirName = "sesiones"
	tramitarRecordFile      = "sesion.json"
	tramitarConnectionFile  = "conexion"
	tramitarProfileDirName  = "perfil"
	tramitarShotsDirName    = "capturas"
)

// Bounded retry of the session directory deletion (JD-A-001): Terminate stops
// Chrome, but on Windows the browser still flushes its profile for a moment
// and an immediate RemoveAll fails with "directory not empty".
const (
	tramitarRemoveAttempts = 20
	tramitarRemoveDelay    = 250 * time.Millisecond
)

// tramitarCleanupTimeout bounds the best-effort browser stop of the cleanup
// (JD-A-002): a stored cdp session whose ALICANTE_BROWSER_CDP points to an
// endpoint that does not answer must not hold the clean for the record TTL.
// It bounds both the websocket dial and the allocation of the reconnect.
const tramitarCleanupTimeout = 3 * time.Second

// TramitarDriver is the browser behind a tramitar session, as the use cases
// see it. The real driver is a session of internal/browser, which applies
// every guard of internal/tramitar before it reads, writes, clicks or
// captures; the tests inject a fake that applies the same guards, so the
// rejection codes are the policy's, not the driver's invention.
//
// Two endings: Disconnect detaches without stopping the browser (every
// command except close, which must leave the browser alive for the next
// one); Terminate stops the browser behind the session too (the close
// command, and the cleanup of a start that failed with a browser the CLI
// launched, and the self-cleanup of an expired session, JD-A-001). Whether
// stopping is the CLI's to do — a `local` browser it launched, against an
// attached one that was already running — is the record's provider.
type TramitarDriver interface {
	Navigate(rawURL string) error
	CurrentURL() (string, error)
	Phase() (string, error)
	Fields() ([]TramitarField, error)
	Buttons() ([]TramitarButton, error)
	Fill(ref string, value string) error
	// Click presses the button once and answers whether the page changed:
	// URL and the guarded text signature of the sede page (JD-A-003), never
	// the URL alone.
	Click(label string, confirm bool) (bool, error)
	Shot(path string) error
	LiveURL() (string, bool)
	ConnectionURL() (string, bool)
	// TargetID is the CDP target id of the tab the session drives (JD-A-002):
	// start stores it in the record, every reconnect lands on that tab.
	TargetID() (string, bool)
	Disconnect() error
	Terminate() error
}

// TramitarDriverFactory opens a browser session with the given options. The
// real factory is browser.Open; the tests replace it, so no Chrome is needed
// to prove the lifecycle. The options are app-local (the layer of
// internal/cli never names a browser type): Provider is local or cdp, WSURL
// is the explicit endpoint of a reconnect, WorkDir the browser profile of a
// fresh local session.
type TramitarDriverFactory func(opts TramitarDriverOptions) (TramitarDriver, error)

// TramitarDriverOptions are the app-side options of a driver open.
type TramitarDriverOptions struct {
	Provider       string
	SedeDomains    []string
	SessionMinutes int
	WorkDir        string
	WSURL          string
	// TargetID is the CDP target id of the tab a reconnect must land on
	// (JD-A-002); empty lets the driver pick or create one, as before.
	TargetID string
	// NeedsSignature is whether the trámite of the session ends in a
	// signature the person makes: the browser only probes the observed
	// signature markers of the page on such a session (TRAMITA-05,
	// JD-A-004). It comes from the catalog entry of the record's trámite on
	// start and on every reconnect, so the driver never has to guess it.
	NeedsSignature bool
	// ConnectTimeout bounds how long the open waits for the browser to
	// answer; zero keeps the session TTL. The best-effort cleanup of the
	// stored sessions sets it to tramitarCleanupTimeout (JD-A-002).
	ConnectTimeout time.Duration
}

// browserOptionsOf maps the app-side options to the options of
// internal/browser: the real driver is only ever named here.
func browserOptionsOf(o TramitarDriverOptions) browser.Options {
	return browser.Options{
		Provider:       browser.Provider(strings.ToLower(strings.TrimSpace(o.Provider))),
		SedeDomains:    o.SedeDomains,
		SessionMinutes: o.SessionMinutes,
		WorkDir:        o.WorkDir,
		WSURL:          o.WSURL,
		ConnectTimeout: o.ConnectTimeout,
		TargetID:       o.TargetID,
		NeedsSignature: o.NeedsSignature,
	}
}

// TramitarField is one editable field of the live page, as the driver read
// it (safeguard 8): the shape the commands serve, app-local so the layer of
// internal/cli never has to name a browser type.
type TramitarField struct {
	Ref          string   `json:"ref"`
	Tag          string   `json:"tag"`
	Type         string   `json:"type"`
	Name         string   `json:"name"`
	Label        string   `json:"label"`
	Autocomplete string   `json:"autocomplete"`
	Required     bool     `json:"required"`
	Options      []string `json:"options,omitempty"`
}

// TramitarButton is one visible button of the live page.
type TramitarButton struct {
	Label string `json:"label"`
	Ref   string `json:"ref"`
}

// TramitarFieldShowable reports whether a field of the live read may be
// shown on a screen: the forbidden fields of rule 2 (password, PIN, PUK,
// OTP, verification code, card, CVV, IBAN) and the file inputs of rule 5
// never appear in any output — only in the rejection of a fill — so the
// screens that render fields filter them out with this helper (TRAMITA-07).
// The judgment is the policy's own, re-exported here so no caller has to
// import internal/tramitar.
//
// It is the set of fields a screen may show, which is stricter than the
// CLI status listing: the status renderer of internal/cli/do.go prints
// every field the live read returns and does not filter with this helper —
// a pre-existing gap recorded in the task Log L4 as a follow-up, left
// untouched here (JD-A-004).
func TramitarFieldShowable(f TramitarField) bool {
	return tramitar.CheckField(tramitar.Field{
		Type:         f.Type,
		Name:         f.Name,
		Label:        f.Label,
		Autocomplete: f.Autocomplete,
	}) == nil
}

// tramitarChromeDriver adapts a real browser session to TramitarDriver.
// Whether ending the session stops the browser is the browser session's own
// semantics: a browser this CLI started (`local`) is stopped by Close, and
// one attached over DevTools (the `cdp` provider and every reconnect,
// TRAMITA-04) is asked to close itself by Terminate. An injected driver
// (tests) keeps its own ending semantics.
type tramitarChromeDriver struct {
	s *browser.Session
}

func tramitarAdaptFresh(s *browser.Session) TramitarDriver {
	return tramitarChromeDriver{s: s}
}

func (d tramitarChromeDriver) Navigate(rawURL string) error { return d.s.Navigate(rawURL) }
func (d tramitarChromeDriver) CurrentURL() (string, error)  { return d.s.CurrentURL() }
func (d tramitarChromeDriver) Phase() (string, error) {
	p, err := d.s.Phase()
	return string(p), err
}
func (d tramitarChromeDriver) Fields() ([]TramitarField, error) {
	raw, err := d.s.Fields()
	if err != nil {
		return nil, err
	}
	out := make([]TramitarField, 0, len(raw))
	for _, f := range raw {
		out = append(out, TramitarField{
			Ref: f.Ref, Tag: f.Tag, Type: f.Type, Name: f.Name,
			Label: f.Label, Autocomplete: f.Autocomplete,
			Required: f.Required, Options: f.Options,
		})
	}
	return out, nil
}
func (d tramitarChromeDriver) Buttons() ([]TramitarButton, error) {
	raw, err := d.s.Buttons()
	if err != nil {
		return nil, err
	}
	out := make([]TramitarButton, 0, len(raw))
	for _, b := range raw {
		out = append(out, TramitarButton{Label: b.Label, Ref: b.Ref})
	}
	return out, nil
}
func (d tramitarChromeDriver) Fill(ref string, value string) error {
	return d.s.Fill(ref, value)
}
func (d tramitarChromeDriver) Click(label string, confirm bool) (bool, error) {
	return d.s.Click(label, confirm)
}
func (d tramitarChromeDriver) Shot(path string) error { return d.s.Shot(path) }
func (d tramitarChromeDriver) LiveURL() (string, bool) {
	return d.s.LiveURL()
}
func (d tramitarChromeDriver) ConnectionURL() (string, bool) {
	return d.s.ConnectionURL()
}
func (d tramitarChromeDriver) TargetID() (string, bool) {
	return d.s.TargetID()
}
func (d tramitarChromeDriver) Disconnect() error { return d.s.Close() }
func (d tramitarChromeDriver) Terminate() error  { return d.s.Terminate() }

// tramitarOpenOf returns the driver factory the use cases open browsers with:
// the injected one in the tests, browser.Open otherwise.
func (a *App) tramitarOpenOf() TramitarDriverFactory {
	if a.tramitarOpen != nil {
		return a.tramitarOpen
	}
	return func(opts TramitarDriverOptions) (TramitarDriver, error) {
		s, err := browser.Open(browserOptionsOf(opts))
		if err != nil {
			return nil, err
		}
		return tramitarAdaptFresh(s), nil
	}
}

// tramitarValidateProvider checks a provider name with exactly the resolution
// browser.Open applies, so the arguments of `start` are rejected before any
// file of the session exists: an unknown name is a usage error (2) and
// browserbase is browser_unavailable (6) with the honest no-go (no remote
// browser: local or cdp opens the start URL in the person's browser, or the
// handoff).
func tramitarValidateProvider(name string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		// Empty means local, exactly as the resolution of browser does.
		return nil
	}
	return browser.ValidateProvider(browser.Provider(name))
}

// tramitarSessionsRoot is the directory that holds the sessions: the
// injected one in the tests, `<datos>/sesiones` otherwise, where `<datos>`
// is the base of the local database (the same criterion as the local index
// of `places`). ResolvePaths honours XDG_DATA_HOME, so the tests that do not
// inject a directory point the whole tree at a temporary one.
func (a *App) tramitarSessionsRoot() (string, error) {
	if a.tramitarSessionsDir != "" {
		return a.tramitarSessionsDir, nil
	}
	paths, err := config.ResolvePaths(nil)
	if err != nil {
		return "", errs.Newf(errs.TypeInternal,
			"No se ha podido resolver el directorio de datos de la aplicación: %v.", err)
	}
	return filepath.Join(filepath.Dir(paths.DataPath), tramitarSessionsDirName), nil
}

// tramitarSessionRecord is the metadata of one session, in sesion.json
// (0600): what the next command needs to reconnect and to answer. TargetID
// is the CDP target id of the tab start opened (JD-A-002): the reconnect of
// a later command lands on that exact tab, even when the person opened Cl@ve
// popups or extra tabs in the same browser.
type tramitarSessionRecord struct {
	ID          string         `json:"id"`
	TramiteID   string         `json:"tramite_id"`
	TramiteName string         `json:"tramite_name"`
	Provider    string         `json:"provider"`
	CreatedAt   time.Time      `json:"created_at"`
	ExpiresAt   time.Time      `json:"expires_at"`
	TTLMinutes  int            `json:"ttl_minutes"`
	Phase       tramitar.Phase `json:"phase"`
	SedeDomains []string       `json:"sede_domains"`
	TargetID    string         `json:"target_id,omitempty"`
}

// tramitarSessionIDPattern is the form of a session id: 32 lowercase hex
// characters, the hex of 16 crypto/rand bytes. Everything else (including
// anything with a path separator) cannot be a session, so it is answered
// before any path is joined with it.
var tramitarSessionIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// tramitarNewSessionID mints the id of a session: 16 random bytes in hex.
func tramitarNewSessionID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", errs.Newf(errs.TypeInternal,
			"No se ha podido generar el identificador de la sesión: %v.", err)
	}
	return hex.EncodeToString(buf), nil
}

// tramitarSessionPaths are the paths of one session directory.
type tramitarSessionPaths struct {
	Dir     string
	Record  string
	Conn    string
	Profile string
	Shots   string
}

func tramitarSessionPathsOf(root, id string) tramitarSessionPaths {
	dir := filepath.Join(root, id)
	return tramitarSessionPaths{
		Dir:     dir,
		Record:  filepath.Join(dir, tramitarRecordFile),
		Conn:    filepath.Join(dir, tramitarConnectionFile),
		Profile: filepath.Join(dir, tramitarProfileDirName),
		Shots:   filepath.Join(dir, tramitarShotsDirName),
	}
}

// tramitarRemoveDir deletes a path with a bounded retry (JD-A-001): it tries
// until the removal succeeds or the attempts run out, sleeping a short
// interval between tries. The remover and the retry bounds are injectable in
// the tests, so the retry is deterministic without a real locked profile.
func (a *App) tramitarRemoveDir(dir string) error {
	remove := a.tramitarRemove
	if remove == nil {
		remove = os.RemoveAll
	}
	attempts := a.tramitarRemoveAttempts
	if attempts <= 0 {
		attempts = tramitarRemoveAttempts
	}
	delay := a.tramitarRemoveDelay
	if delay <= 0 {
		delay = tramitarRemoveDelay
	}
	var err error
	for i := 0; i < attempts; i++ {
		if err = remove(dir); err == nil {
			return nil
		}
		if i == attempts-1 {
			break
		}
		time.Sleep(delay)
	}
	return err
}

// tramitarDeleteSessionDir deletes the whole session directory (profile,
// captures and the 0600 connection file) with the bounded retry of
// tramitarRemoveDir. When the directory still cannot be removed, it removes
// at least the 0600 connection file and the record (safeguard 7: the
// connection URL never survives the session) and answers a typed honest
// error naming the leftover path, never a generic internal error (JD-A-001).
func (a *App) tramitarDeleteSessionDir(p tramitarSessionPaths) error {
	if err := a.tramitarRemoveDir(p.Dir); err == nil {
		return nil
	}
	_ = os.Remove(p.Conn)
	_ = os.Remove(p.Record)
	return errs.Newf(errs.TypeBrowserUnavailable,
		"La sesión se ha cerrado, pero no se ha podido borrar del todo su directorio en %s: el fichero de conexión y la ficha ya se han borrado; borra ese directorio a mano.",
		p.Dir)
}

// tramitarCreateSessionDirs creates the session tree with its private
// permissions: 0700 for the directories (MkdirAll applies the perm to every
// directory it creates), so only the person reads the profile and the
// captures (safeguard 7).
func tramitarCreateSessionDirs(p tramitarSessionPaths) error {
	for _, dir := range []string{p.Dir, p.Profile, p.Shots} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return errs.Newf(errs.TypeInternal,
				"No se ha podido crear el directorio de la sesión en %s: %v.", dir, err)
		}
	}
	return nil
}

// tramitarWriteFilePrivate writes a file of the session 0600: the metadata
// and the connection URL are the person's, not every reader's.
func tramitarWriteFilePrivate(path string, content []byte) error {
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return errs.Newf(errs.TypeInternal,
			"No se ha podido escribir %s: %v.", path, err)
	}
	return nil
}

// tramitarSaveRecord writes the metadata of the session (0600).
func tramitarSaveRecord(p tramitarSessionPaths, rec tramitarSessionRecord) error {
	raw, err := json.Marshal(rec)
	if err != nil {
		return errs.Newf(errs.TypeInternal, "No se ha podido escribir la ficha de la sesión: %v.", err)
	}
	return tramitarWriteFilePrivate(p.Record, raw)
}

// tramitarRecordState is what tramitarLoadRecord found in the session dir:
// there is no record, the record is fine, or the record cannot be read
// (unparsable or without an id, JD-A-005).
type tramitarRecordState int

const (
	recordMissing tramitarRecordState = iota
	recordOK
	recordCorrupt
)

// tramitarLoadRecord reads the metadata of one session; the state says
// whether it found a record, none or an unreadable one.
func tramitarLoadRecord(p tramitarSessionPaths) (tramitarSessionRecord, tramitarRecordState, error) {
	raw, err := os.ReadFile(p.Record)
	if err != nil {
		if os.IsNotExist(err) {
			return tramitarSessionRecord{}, recordMissing, nil
		}
		return tramitarSessionRecord{}, recordMissing, errs.Newf(errs.TypeInternal,
			"No se ha podido leer la ficha de la sesión en %s: %v.", p.Record, err)
	}
	var rec tramitarSessionRecord
	if err := json.Unmarshal(raw, &rec); err != nil || strings.TrimSpace(rec.ID) == "" {
		return tramitarSessionRecord{}, recordCorrupt, nil
	}
	return rec, recordOK, nil
}

// tramitarExpiredSessionError is the browser_unavailable (6) of a session
// past its TTL (safeguard 7): the store has cleaned it up, the answer sends
// the caller back to the handoff.
func tramitarExpiredSessionError(id string) error {
	return errs.Newf(errs.TypeBrowserUnavailable,
		"La sesión «%s» ha caducado y se ha borrado: ábrela de nuevo con start o usa el handoff, que siempre funciona.", id)
}

// tramitarUnreadableSessionError is the browser_unavailable (6) of a session
// whose ficha cannot be read (JD-A-005): the store has closed and deleted it,
// the answer sends the caller back to the handoff.
func tramitarUnreadableSessionError(id string) error {
	return errs.Newf(errs.TypeBrowserUnavailable,
		"La ficha de la sesión «%s» no se puede leer: la sesión se ha cerrado y borrado; ábrela de nuevo con start o usa el handoff, que siempre funciona.", id)
}

// tramitarWithHandoff attaches the §6.4 handoff of the session's trámite to
// an error of type person_action_required (3) or browser_unavailable (6),
// which §6.3 promises with a handoff (JD-A-007). A trámite that is no longer
// in the catalog carries none, and so does every other type: the handoff is
// about what the person does herself or about falling back to the link.
func (a *App) tramitarWithHandoff(rec tramitarSessionRecord, err error) error {
	if err == nil {
		return nil
	}
	e, ok := err.(*errs.Error)
	if !ok || e.Handoff != nil ||
		(e.Type != errs.TypePersonActionRequired && e.Type != errs.TypeBrowserUnavailable) {
		return err
	}
	entry, ok := a.tramitarCatalogOf().Lookup(rec.TramiteID)
	if !ok {
		return err
	}
	h := handoffOf(entry)
	e.Handoff = &h
	return err
}

// tramitarUnknownSessionError is the not_found (4) of an id that is not a
// session: malformed, unknown or already closed.
func tramitarUnknownSessionError(id string) error {
	return errs.Newf(errs.TypeNotFound,
		"La sesión «%s» no existe: mira las sesiones que abriste en esta máquina o abre una nueva con start.", id)
}

// tramitarResolveSession loads one session for an operation: it validates the
// id before any path is built with it, answers not_found (4) for anything
// that is not a session, and cleans up what cannot be resumed — a session
// past its TTL (safeguard 7: una caducada se cierra sola, and so does the
// browser behind it, JD-A-001) and one with an unreadable ficha (JD-A-005) —
// answering browser_unavailable (6) after the cleanup.
func (a *App) tramitarResolveSession(id string) (tramitarSessionRecord, tramitarSessionPaths, error) {
	id = strings.TrimSpace(id)
	if !tramitarSessionIDPattern.MatchString(id) {
		return tramitarSessionRecord{}, tramitarSessionPaths{}, tramitarUnknownSessionError(id)
	}
	root, err := a.tramitarSessionsRoot()
	if err != nil {
		return tramitarSessionRecord{}, tramitarSessionPaths{}, err
	}
	p := tramitarSessionPathsOf(root, id)
	rec, state, err := tramitarLoadRecord(p)
	if err != nil {
		return tramitarSessionRecord{}, tramitarSessionPaths{}, err
	}
	switch state {
	case recordMissing:
		return tramitarSessionRecord{}, tramitarSessionPaths{}, tramitarUnknownSessionError(id)
	case recordCorrupt:
		// JD-A-005: a record that cannot be read is not a session the
		// caller can resume; it is cleaned like a caducada and the answer
		// sends the caller back to the handoff. The trámite of the session
		// is unknown, so this error carries no handoff. When the cleanup
		// leaves files behind, its honest error names the leftover path
		// (JD-A-001).
		if cleanupErr := a.tramitarCleanupSessionDir(rec, p); cleanupErr != nil {
			return tramitarSessionRecord{}, tramitarSessionPaths{}, cleanupErr
		}
		return tramitarSessionRecord{}, tramitarSessionPaths{}, tramitarUnreadableSessionError(id)
	}
	if !a.now().Before(rec.ExpiresAt) {
		if cleanupErr := a.tramitarCleanupSessionDir(rec, p); cleanupErr != nil {
			return tramitarSessionRecord{}, tramitarSessionPaths{}, a.tramitarWithHandoff(rec, cleanupErr)
		}
		return tramitarSessionRecord{}, tramitarSessionPaths{}, a.tramitarWithHandoff(rec, tramitarExpiredSessionError(id))
	}
	return rec, p, nil
}

// tramitarCleanupSessionDir is the best-effort ending of a session the store
// deletes on its own (a caducada, JD-A-001, or one with an unreadable ficha,
// JD-A-005): the browser behind it is stopped when it is a local one this
// CLI launched, an attached one is only detached, and the directory is
// deleted either way. Nothing here fails because the browser may already be
// gone; the only error it answers is the honest one of a directory that could
// not be fully deleted, naming the leftover path (JD-A-001).
func (a *App) tramitarCleanupSessionDir(rec tramitarSessionRecord, p tramitarSessionPaths) error {
	provider := rec.Provider
	if provider != string(browser.ProviderLocal) && provider != string(browser.ProviderCDP) {
		provider = tramitarStoredProviderOf(p.Conn)
		if provider == "" {
			// A connection file that does not name a loopback DevTools
			// endpoint of this machine was attached from outside: it was
			// never this CLI's to stop. Delete the session, nothing more.
			return a.tramitarDeleteSessionDir(p)
		}
	}
	// The cleanup only needs the browser, not the tab of the record (the
	// tab may be gone and the browser still running), so the reconnect
	// carries no target id. The reconnect is best effort and bounded by the
	// short cleanup timeout (JD-A-002): an endpoint that does not answer
	// must not hold the clean for the record TTL.
	recon := rec
	recon.Provider = provider
	recon.TargetID = ""
	if driver, err := a.tramitarReconnectTimeout(recon, p, tramitarCleanupTimeout); err == nil {
		if provider == string(browser.ProviderLocal) {
			_ = driver.Terminate()
		} else {
			_ = driver.Disconnect()
		}
	}
	return a.tramitarDeleteSessionDir(p)
}

// TramitarSessionsClean deletes the whole sessions root of the app data dir
// (every sesiones/<id>: ficha, 0600 connection file, profile and captures)
// and answers how many session directories it removed. The browser behind
// each session is stopped best-effort with the existing cleanup
// (tramitarCleanupSessionDir), bounded by tramitarCleanupTimeout; a browser
// that is already gone never fails the clean, and nothing outside the
// sesiones root is touched. A root that does not exist is not an error; a
// root that is a symlink or not a directory is refused, never followed
// (JD-A-003).
func (a *App) TramitarSessionsClean() (int, error) {
	root, err := a.tramitarSessionsRoot()
	if err != nil {
		return 0, err
	}
	// Lstat, never Stat: a symlinked root would make the clean delete the
	// contents of whatever the link points to (JD-A-003).
	info, err := os.Lstat(root)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, errs.Newf(errs.TypeInternal,
			"No se ha podido leer el directorio de sesiones de tramitar en %s: %v.", root, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return 0, errs.Newf(errs.TypeInternal,
			"La ruta de las sesiones de tramitar en %s es un enlace simbólico: no se sigue ni se borra lo que hay en su destino.", root)
	}
	if !info.IsDir() {
		return 0, errs.Newf(errs.TypeInternal,
			"La ruta de las sesiones de tramitar en %s existe pero no es una carpeta.", root)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0, errs.Newf(errs.TypeInternal,
			"No se han podido leer las sesiones de tramitar en %s: %v.", root, err)
	}
	removed := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		p := tramitarSessionPathsOf(root, entry.Name())
		// The metadata may be gone or unreadable: the cleanup still runs and
		// infers the provider from the connection file, and the directory is
		// deleted either way.
		rec, _, _ := tramitarLoadRecord(p)
		_ = a.tramitarCleanupSessionDir(rec, p)
		removed++
	}
	if err := a.tramitarRemoveDir(root); err != nil {
		return removed, errs.Newf(errs.TypeInternal,
			"No se ha podido borrar del todo el directorio de sesiones de tramitar en %s: %v.", root, err)
	}
	return removed, nil
}

// tramitarStoredProviderOf infers the provider of a session whose record
// cannot be read (JD-A-005): the endpoint a local browser publishes in its
// DevToolsActivePort file is a ws/wss URL on the loopback of this machine;
// anything else was attached from outside and is not this CLI's to stop.
//
// The tradeoff, spelled out (RES-01): a loopback endpoint is only proof of
// where a local browser publishes its endpoint, never of who opened it — a
// corrupt record whose connection file names ws://127.0.0.1:… may equally
// be a `cdp` session the person pointed at her own loopback browser (the
// provider was cdp, the ficha is unreadable, and the endpoint looks local).
// The cleanup of such a record terminates that browser too. It is accepted
// on purpose, in favour of safeguard 7: the record is already unreadable
// and the cleanup deletes the 0600 connection file with the directory, so
// after it nothing could stop that browser any more — an orphaned Chrome
// holding the session's page would survive its own record. The tradeoff is
// bounded both ways: only a loopback endpoint (the one shape a local
// browser publishes, never reachable from outside) leads to a Terminate,
// and only a record that cannot be read takes this path — a readable
// record stops exactly the provider it names.
func tramitarStoredProviderOf(connPath string) string {
	raw, err := os.ReadFile(connPath)
	if err != nil {
		return ""
	}
	ws := strings.TrimSpace(string(raw))
	if ws == "" {
		return ""
	}
	u, err := url.Parse(ws)
	if err != nil || u == nil {
		return ""
	}
	if (u.Scheme == "ws" || u.Scheme == "wss") && tramitarIsLoopbackHost(u.Hostname()) {
		return string(browser.ProviderLocal)
	}
	return ""
}

// tramitarIsLoopbackHost reports whether host is the loopback of this
// machine: localhost, ::1 or anything in 127.0.0.0/8.
func tramitarIsLoopbackHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	return host == "localhost" || host == "::1" || strings.HasPrefix(host, "127.")
}

// tramitarReconnect attaches to the browser a previous command started, with
// the endpoint of the 0600 connection file: the browser of a session lives
// across commands, and every command is one process. The provider is the one
// the session was started with, so internal/browser applies the validation
// of a stored endpoint to its own shape (JD-A-006): a local session only
// reattaches to a loopback DevTools URL of this machine, and a cdp one only
// to the endpoint ALICANTE_BROWSER_CDP still names. TargetID (JD-A-002)
// makes the reconnect land on the tab the session was driving. The TTL of
// the record bounds the context of the reconnect; the expiry of the session
// itself is the record's, already checked. A non-zero connectTimeout bounds
// the open instead of the TTL, for the best-effort cleanup (JD-A-002).
func (a *App) tramitarReconnect(rec tramitarSessionRecord, p tramitarSessionPaths) (TramitarDriver, error) {
	return a.tramitarReconnectTimeout(rec, p, 0)
}

// tramitarReconnectTimeout is tramitarReconnect with an explicit bound of
// the open: zero keeps the session TTL, and tramitarCleanupTimeout is what
// the best-effort cleanup of the stored sessions uses (JD-A-002).
func (a *App) tramitarReconnectTimeout(rec tramitarSessionRecord, p tramitarSessionPaths, connectTimeout time.Duration) (TramitarDriver, error) {
	raw, err := os.ReadFile(p.Conn)
	if err != nil {
		return nil, a.tramitarWithHandoff(rec, errs.Newf(errs.TypeBrowserUnavailable,
			"La sesión «%s» no tiene fichero de conexión: no hay navegador al que volver; ábrela de nuevo con start o usa el handoff, que siempre funciona.", rec.ID))
	}
	ws := strings.TrimSpace(string(raw))
	if ws == "" {
		return nil, a.tramitarWithHandoff(rec, errs.Newf(errs.TypeBrowserUnavailable,
			"La sesión «%s» no lleva punto de conexión del navegador: no hay navegador al que volver; ábrela de nuevo con start o usa el handoff, que siempre funciona.", rec.ID))
	}
	// The signature flag travels from the catalog entry of the record's
	// trámite to the driver on every reconnect too (TRAMITA-05, JD-A-004):
	// the browser only probes the observed signature markers on a trámite
	// that declares a signature, and the record keeps no copy of that datum
	// (the catalog is the single owner of the entry).
	entry, _ := a.tramitarCatalogOf().Lookup(rec.TramiteID)
	driver, err := a.tramitarOpenOf()(TramitarDriverOptions{
		Provider:       rec.Provider,
		WSURL:          ws,
		TargetID:       rec.TargetID,
		SedeDomains:    rec.SedeDomains,
		SessionMinutes: rec.TTLMinutes,
		NeedsSignature: entry.NeedsSignature,
		ConnectTimeout: connectTimeout,
	})
	if err != nil {
		return nil, a.tramitarWithHandoff(rec, err)
	}
	return driver, nil
}

// TramitarSession is the JSON shape of a started session (P-09): what the
// caller needs to follow it with status, fill, click, shot and close. The
// connection URL of the browser never appears in any field (safeguard 7);
// live_url is the live view URL the person gave in ALICANTE_BROWSER_LIVE_URL,
// and only for a remote provider.
type TramitarSession struct {
	ID          string         `json:"id"`
	TramiteID   string         `json:"tramite_id"`
	TramiteName string         `json:"tramite_name"`
	Provider    string         `json:"provider"`
	Phase       tramitar.Phase `json:"phase"`
	CreatedAt   string         `json:"created_at"`
	ExpiresAt   string         `json:"expires_at"`
	TTLMinutes  int            `json:"ttl_minutes"`
	SedeDomains []string       `json:"sede_domains"`
	LiveURL     string         `json:"live_url,omitempty"`
}

// TramitarStartQuery is the query of `do start`: the id of the trámite, the
// provider (local or cdp; browserbase is accepted and refused honestly) and
// the optional TTL in minutes.
type TramitarStartQuery struct {
	ID         string
	Provider   string
	TTLMinutes int
}

// TramitarStartResult holds the started session with its response meta (§6.1).
type TramitarStartResult struct {
	Session TramitarSession
	// What touches now, from tramitar.Info of the phase the page is in.
	Next             string
	MessageForPerson string
	Meta             output.Meta
}

// WithTramitarBrowserFactory replaces the driver factory of the tramitar use
// cases (tests): no Chrome is needed to prove the lifecycle.
func WithTramitarBrowserFactory(f TramitarDriverFactory) Option {
	return func(a *App) { a.tramitarOpen = f }
}

// WithTramitarSessionsDir replaces the sessions root (tests): the store then
// lives in the given directory instead of the app data dir.
func WithTramitarSessionsDir(dir string) Option {
	return func(a *App) { a.tramitarSessionsDir = dir }
}

// WithTramitarRemoveRetry replaces the directory removal of the tramitar
// sessions and bounds its retry (JD-A-001, tests): the real one is
// os.RemoveAll with the bounded retry of tramitarRemoveAttempts and
// tramitarRemoveDelay, and the tests inject a deterministic remover.
func WithTramitarRemoveRetry(remove func(string) error, attempts int, delay time.Duration) Option {
	return func(a *App) {
		a.tramitarRemove = remove
		a.tramitarRemoveAttempts = attempts
		a.tramitarRemoveDelay = delay
	}
}

// TramitarStart opens a tramitar session: it resolves the arguments before
// any file exists (an unknown trámite is not_found 4 naming the available
// ids, or the walkthrough notice when the catalog is empty; an unknown
// provider is usage 2; browserbase is browser_unavailable 6 with the honest
// no-go of no remote browser), opens the browser with the sede domains of the trámite and
// the TTL of tramitar.SessionTTL, navigates to the start URL and stores the
// session. The connection URL goes to the 0600 file and never to the output
// (safeguard 7).
func (a *App) TramitarStart(_ context.Context, q TramitarStartQuery) (TramitarStartResult, error) {
	if strings.TrimSpace(q.ID) == "" {
		return TramitarStartResult{}, errs.New(errs.TypeUsage,
			"Falta el identificador del trámite: ejecuta alicante procedures do list para ver los identificadores.")
	}
	if _, err := tramitar.SessionTTL(q.TTLMinutes); err != nil {
		return TramitarStartResult{}, err
	}
	if err := tramitarValidateProvider(q.Provider); err != nil {
		return TramitarStartResult{}, err
	}
	entry, ok := a.tramitarCatalogOf().Lookup(strings.TrimSpace(q.ID))
	if !ok {
		return TramitarStartResult{}, tramitarUnknownID(a.tramitarCatalogOf().All(), strings.TrimSpace(q.ID))
	}
	if err := entry.Validate(); err != nil {
		return TramitarStartResult{}, err
	}
	root, err := a.tramitarSessionsRoot()
	if err != nil {
		return TramitarStartResult{}, err
	}
	id, err := tramitarNewSessionID()
	if err != nil {
		return TramitarStartResult{}, err
	}
	p := tramitarSessionPathsOf(root, id)
	if err := tramitarCreateSessionDirs(p); err != nil {
		return TramitarStartResult{}, err
	}
	driver, err := a.tramitarOpenOf()(TramitarDriverOptions{
		Provider:       q.Provider,
		SedeDomains:    entry.SedeDomains,
		SessionMinutes: q.TTLMinutes,
		WorkDir:        p.Profile,
		NeedsSignature: entry.NeedsSignature,
	})
	if err != nil {
		_ = a.tramitarDeleteSessionDir(p)
		return TramitarStartResult{}, err
	}
	// The CDP target id of the tab the session opened (JD-A-002): every
	// later command reconnects to this exact tab.
	targetID := ""
	if id, ok := driver.TargetID(); ok {
		targetID = id
	}
	cleanFailedStart := func() {
		// A browser the CLI launched (`local`) is stopped, so nothing keeps
		// running after a failed start; an attached one (cdp) is only
		// detached: it was already running and it is not ours to kill.
		if strings.EqualFold(strings.TrimSpace(q.Provider), string(browser.ProviderLocal)) ||
			strings.TrimSpace(q.Provider) == "" {
			_ = driver.Terminate()
		} else {
			_ = driver.Disconnect()
		}
		_ = a.tramitarDeleteSessionDir(p)
	}
	if conn, ok := driver.ConnectionURL(); ok {
		if err := tramitarWriteFilePrivate(p.Conn, []byte(conn+"\n")); err != nil {
			cleanFailedStart()
			return TramitarStartResult{}, err
		}
	} else if err := tramitarWriteFilePrivate(p.Conn, nil); err != nil {
		cleanFailedStart()
		return TramitarStartResult{}, err
	}
	if err := driver.Navigate(entry.StartURL); err != nil {
		cleanFailedStart()
		return TramitarStartResult{}, err
	}
	phaseName, err := driver.Phase()
	if err != nil {
		cleanFailedStart()
		return TramitarStartResult{}, err
	}
	phase := tramitar.Phase(phaseName)
	now := a.now()
	rec := tramitarSessionRecord{
		ID:          id,
		TramiteID:   entry.ID,
		TramiteName: entry.Name,
		Provider:    providerNameOf(q.Provider),
		CreatedAt:   now,
		ExpiresAt:   now.Add(mustSessionTTL(q.TTLMinutes)),
		TTLMinutes:  ttlMinutesOf(q.TTLMinutes),
		Phase:       phase,
		SedeDomains: nonNilStrings(entry.SedeDomains),
		TargetID:    targetID,
	}
	if err := tramitarSaveRecord(p, rec); err != nil {
		cleanFailedStart()
		return TramitarStartResult{}, err
	}
	session := tramitarSessionOf(rec)
	if rec.Provider != string(browser.ProviderLocal) {
		if live, ok := driver.LiveURL(); ok {
			session.LiveURL = live
		}
	}
	// No teardown on success: the browser of the session keeps running
	// across commands (a `local` Chrome survives the CLI process, the next
	// command reconnects over the 0600 connection file; an attached one was
	// already running).
	info := tramitar.Info(phase)
	return TramitarStartResult{
		Session:          session,
		Next:             info.Next,
		MessageForPerson: info.MessageForPerson,
		Meta:             a.newTramitarMeta(),
	}, nil
}

// providerNameOf normalises the provider name of the query: empty means
// local, exactly as the resolution of browser does.
func providerNameOf(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return string(browser.ProviderLocal)
	}
	return name
}

// ttlMinutesOf is the effective TTL in minutes of a query: 0 means the
// default of tramitar.SessionTTL.
func ttlMinutesOf(minutes int) int {
	if minutes == 0 {
		return tramitar.DefaultSessionMinutes
	}
	return minutes
}

// mustSessionTTL is the TTL duration of a query; the value was already
// validated with tramitar.SessionTTL, so the error cannot happen.
func mustSessionTTL(minutes int) time.Duration {
	ttl, err := tramitar.SessionTTL(minutes)
	if err != nil {
		return tramitar.DefaultSessionMinutes * time.Minute
	}
	return ttl
}

// tramitarSessionOf maps a record to its JSON shape.
func tramitarSessionOf(rec tramitarSessionRecord) TramitarSession {
	return TramitarSession{
		ID:          rec.ID,
		TramiteID:   rec.TramiteID,
		TramiteName: rec.TramiteName,
		Provider:    rec.Provider,
		Phase:       rec.Phase,
		CreatedAt:   rec.CreatedAt.Format(time.RFC3339),
		ExpiresAt:   rec.ExpiresAt.Format(time.RFC3339),
		TTLMinutes:  rec.TTLMinutes,
		SedeDomains: nonNilStrings(rec.SedeDomains),
	}
}

// TramitarSessionQuery is the query of every session command that names the
// session: status, fill, click, shot and close.
type TramitarSessionQuery struct {
	Session string
}

// TramitarStatusResult is the state of a session: the phase with its meaning
// for the caller and for the person (tramitar.Info), and — on a sede page —
// the live fields and buttons of the page. Nothing is read on an
// identification page (safeguard 1) and the connection URL never appears.
type TramitarStatusResult struct {
	Session          TramitarSession  `json:"session"`
	PageURL          string           `json:"page_url,omitempty"`
	Next             string           `json:"next"`
	MessageForPerson string           `json:"message_for_person"`
	MayReadDOM       bool             `json:"may_read_dom"`
	MayWrite         bool             `json:"may_write"`
	MayShot          bool             `json:"may_shot"`
	Fields           []TramitarField  `json:"fields"`
	Buttons          []TramitarButton `json:"buttons"`
	Meta             output.Meta      `json:"-"`
}

// TramitarStatus reads a session live: phase from the URL and the page,
// next and message_for_person from tramitar.Info, and fields and buttons
// only in the phases where reading the DOM is allowed (safeguard 1).
func (a *App) TramitarStatus(_ context.Context, q TramitarSessionQuery) (TramitarStatusResult, error) {
	if strings.TrimSpace(q.Session) == "" {
		return TramitarStatusResult{}, errs.New(errs.TypeUsage,
			"Falta la sesión: pasa el identificador que devolvió start.")
	}
	rec, p, err := a.tramitarResolveSession(q.Session)
	if err != nil {
		return TramitarStatusResult{}, err
	}
	driver, err := a.tramitarReconnect(rec, p)
	if err != nil {
		return TramitarStatusResult{}, err
	}
	defer func() { _ = driver.Disconnect() }()
	pageURL, err := driver.CurrentURL()
	if err != nil {
		return TramitarStatusResult{}, a.tramitarWithHandoff(rec, err)
	}
	phaseName, err := driver.Phase()
	if err != nil {
		return TramitarStatusResult{}, a.tramitarWithHandoff(rec, err)
	}
	phase := tramitar.Phase(phaseName)
	rec.Phase = phase
	if err := tramitarSaveRecord(p, rec); err != nil {
		return TramitarStatusResult{}, err
	}
	info := tramitar.Info(phase)
	res := TramitarStatusResult{
		Session:          tramitarSessionOf(rec),
		PageURL:          tramitar.RedactURLs(pageURL),
		Next:             info.Next,
		MessageForPerson: info.MessageForPerson,
		MayReadDOM:       info.MayReadDOM,
		MayWrite:         info.MayWrite,
		MayShot:          info.MayShot,
		Fields:           []TramitarField{},
		Buttons:          []TramitarButton{},
		Meta:             a.newTramitarMeta(),
	}
	if info.MayReadDOM {
		fields, err := driver.Fields()
		if err != nil {
			return TramitarStatusResult{}, a.tramitarWithHandoff(rec, err)
		}
		buttons, err := driver.Buttons()
		if err != nil {
			return TramitarStatusResult{}, a.tramitarWithHandoff(rec, err)
		}
		res.Fields = fields
		res.Buttons = buttons
	}
	return res, nil
}

// TramitarFilledField is one field `fill` wrote: the ref of the live read and
// the label the person sees. Values are never echoed back.
type TramitarFilledField struct {
	Ref   string `json:"ref"`
	Label string `json:"label"`
}

// TramitarActionResult is the shape every session action answers: what was
// done and in which phase the session is now. The connection URL never
// appears (safeguard 7). changed is said explicitly, also false, in the
// actions that do not click (JD-A-008).
type TramitarActionResult struct {
	SessionID string         `json:"session_id"`
	TramiteID string         `json:"tramite_id"`
	Phase     tramitar.Phase `json:"phase"`
	// fill: the fields written, in the order of --data.
	Filled []TramitarFilledField `json:"filled,omitempty"`
	// click: the button pressed and whether the page changed — URL and the
	// guarded text signature of the sede page (JD-A-003), never the URL
	// alone.
	Clicked string `json:"clicked,omitempty"`
	Changed bool   `json:"changed"`
	// shot: the PNG written, inside the session directory.
	Shot string `json:"shot,omitempty"`
	// close: everything of the session was deleted.
	Closed bool `json:"closed,omitempty"`
	// An honest note when the action did not do what its name says.
	Notice string `json:"notice,omitempty"`
	// What touches now in this phase, from tramitar.Info.
	Next string `json:"next"`
}

// TramitarActionResultEnvelope carries the action with its response meta.
type TramitarActionResultEnvelope struct {
	Action TramitarActionResult
	Meta   output.Meta
}

// tramitarDataEntry is one field of --data in the order the caller gave it.
type tramitarDataEntry struct {
	Key   string
	Value string
}

// tramitarParseData parses the --data of `fill`: a JSON object whose keys are
// refs or labels and whose values are the texts to write. The order of the
// object is kept (a JSON decoder walks the tokens), because the fields are
// filled in the order given and the first policy rejection stops the rest.
// Values may be strings, numbers or booleans; they are written as text.
func tramitarParseData(raw string) ([]tramitarDataEntry, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errs.New(errs.TypeUsage,
			"Falta --data: pasa un objeto JSON con los campos y sus valores, por ejemplo --data '{\"Nombre\":\"Ana\"}'.")
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, errs.Newf(errs.TypeUsage,
			"El valor de --data no es JSON válido: %v. Pasa un objeto {\"campo\": \"valor\"}.", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, errs.New(errs.TypeUsage,
			"El valor de --data tiene que ser un objeto JSON {\"campo\": \"valor\"}, con las claves que son refs o etiquetas de los campos.")
	}
	var entries []tramitarDataEntry
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, errs.Newf(errs.TypeUsage,
				"El valor de --data no es JSON válido: %v. Pasa un objeto {\"campo\": \"valor\"}.", err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, errs.New(errs.TypeUsage,
				"Las claves de --data tienen que ser textos: la ref o la etiqueta del campo.")
		}
		valTok, err := dec.Token()
		if err != nil {
			return nil, errs.Newf(errs.TypeUsage,
				"El valor de --data no es JSON válido: %v. Pasa un objeto {\"campo\": \"valor\"}.", err)
		}
		value, err := tramitarDataValue(valTok, key)
		if err != nil {
			return nil, err
		}
		entries = append(entries, tramitarDataEntry{Key: key, Value: value})
	}
	if _, err := dec.Token(); err != nil {
		return nil, errs.Newf(errs.TypeUsage,
			"El valor de --data no es JSON válido: %v. Pasa un objeto {\"campo\": \"valor\"}.", err)
	}
	if dec.More() {
		return nil, errs.New(errs.TypeUsage,
			"El valor de --data tiene que ser un único objeto JSON {\"campo\": \"valor\"}.")
	}
	return entries, nil
}

// tramitarDataValue turns one JSON value of --data into the text to write:
// strings as they are, numbers and booleans as their text; objects and
// arrays are rejected, because a form field takes a text.
func tramitarDataValue(tok json.Token, key string) (string, error) {
	switch v := tok.(type) {
	case string:
		return v, nil
	case json.Number:
		return v.String(), nil
	case bool:
		if v {
			return "true", nil
		}
		return "false", nil
	default:
		return "", errs.Newf(errs.TypeUsage,
			"El valor del campo «%s» tiene que ser un texto, un número o un booleano: un formulario escribe textos.", key)
	}
}

// tramitarResolveFieldData matches one key of --data against the live fields:
// by ref (the opaque handle of the last read) or by label (trimmed and
// case-folded). A key that matches two fields or none is a not_found (4) with
// a Spanish message that names the key.
func tramitarResolveFieldData(key string, fields []TramitarField) (TramitarField, error) {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return TramitarField{}, errs.New(errs.TypeNotFound,
			"Hay una clave vacía en --data: cada clave es la ref o la etiqueta de un campo.")
	}
	var matches []TramitarField
	for _, f := range fields {
		if f.Ref == trimmed {
			matches = []TramitarField{f}
			break
		}
		if strings.EqualFold(strings.TrimSpace(f.Label), trimmed) {
			matches = append(matches, f)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return TramitarField{}, errs.Newf(errs.TypeNotFound,
			"No hay ningún campo «%s» en la página: lee los campos con status y usa su ref o su etiqueta.", trimmed)
	default:
		return TramitarField{}, errs.Newf(errs.TypeNotFound,
			"La clave «%s» coincide con varios campos de la página: usa la ref exacta de cada uno (las refs salen en status).", trimmed)
	}
}

// TramitarFillQuery is the query of `do fill`: the session and the JSON
// object of --data.
type TramitarFillQuery struct {
	Session string
	Data    string
}

// TramitarFill writes the fields of --data, one by one in the order given,
// through the driver (browser.Fill applies GuardWrite: the forbidden fields
// are the person's, safeguard 2). The first rejection stops the rest
// without writing them, and a key that matches two fields or none is
// not_found (4).
func (a *App) TramitarFill(_ context.Context, q TramitarFillQuery) (TramitarActionResultEnvelope, error) {
	entries, err := tramitarParseData(q.Data)
	if err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	rec, p, driver, done, err := a.tramitarSessionAction(q.Session)
	if err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	defer done()
	fields, err := driver.Fields()
	if err != nil {
		return TramitarActionResultEnvelope{}, a.tramitarWithHandoff(rec, err)
	}
	filled := make([]TramitarFilledField, 0, len(entries))
	for _, e := range entries {
		field, err := tramitarResolveFieldData(e.Key, fields)
		if err != nil {
			return TramitarActionResultEnvelope{}, err
		}
		if err := driver.Fill(field.Ref, e.Value); err != nil {
			return TramitarActionResultEnvelope{}, a.tramitarWithHandoff(rec, err)
		}
		label := strings.TrimSpace(field.Label)
		if label == "" {
			label = field.Name
		}
		filled = append(filled, TramitarFilledField{Ref: field.Ref, Label: label})
	}
	return a.tramitarFinishAction(rec, p, driver, TramitarActionResult{
		SessionID: rec.ID,
		TramiteID: rec.TramiteID,
		Filled:    filled,
	})
}

// tramitarSessionAction loads a session and reconnects to its browser, ready
// for one action; done detaches the driver (the browser stays alive for the
// next command) and must always be called.
func (a *App) tramitarSessionAction(id string) (tramitarSessionRecord, tramitarSessionPaths, TramitarDriver, func(), error) {
	rec, p, err := a.tramitarResolveSession(id)
	if err != nil {
		return tramitarSessionRecord{}, tramitarSessionPaths{}, nil, nil, err
	}
	driver, err := a.tramitarReconnect(rec, p)
	if err != nil {
		return tramitarSessionRecord{}, tramitarSessionPaths{}, nil, nil, err
	}
	return rec, p, driver, func() { _ = driver.Disconnect() }, nil
}

// tramitarFinishAction re-reads the phase of the page, saves it in the
// record and builds the answer with its meta.
func (a *App) tramitarFinishAction(rec tramitarSessionRecord, p tramitarSessionPaths, driver TramitarDriver, action TramitarActionResult) (TramitarActionResultEnvelope, error) {
	phaseName, err := driver.Phase()
	if err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	phase := tramitar.Phase(phaseName)
	rec.Phase = phase
	if err := tramitarSaveRecord(p, rec); err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	action.Phase = phase
	action.Next = tramitar.Info(phase).Next
	return TramitarActionResultEnvelope{Action: action, Meta: a.newTramitarMeta()}, nil
}

// TramitarClickQuery is the query of `do click`: the session, the text of
// the button and whether the person confirmed.
type TramitarClickQuery struct {
	Session string
	Text    string
	Confirm bool
}

// TramitarClick presses one button, once (safeguard 9: no loops, no
// retries): the driver applies GuardClick (a signature button is never
// pressed, a presenting one demands --confirm) and the answer says whether
// the page changed; a click that does not change the page is said and the
// command stops. When a presenting button is refused for the lack of
// --confirm, the capture of what would be presented is taken and its path is
// named, so the person can review it before the sí.
func (a *App) TramitarClick(_ context.Context, q TramitarClickQuery) (TramitarActionResultEnvelope, error) {
	if strings.TrimSpace(q.Text) == "" {
		return TramitarActionResultEnvelope{}, errs.New(errs.TypeUsage,
			"Falta el texto del botón que hay que pulsar: lee los botones de la página con status y usa su texto.")
	}
	rec, p, driver, done, err := a.tramitarSessionAction(q.Session)
	if err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	defer done()
	changed, clickErr := driver.Click(strings.TrimSpace(q.Text), q.Confirm)
	if clickErr != nil {
		if e, ok := clickErr.(*errs.Error); ok && e.Type == errs.TypeConfirmationRequired {
			// Safeguard 4: without --confirm, a capture of what would be
			// presented, so the person reviews it before the sí.
			if path, shotErr := a.tramitarShotPath(p); shotErr == nil {
				if err := driver.Shot(path); err == nil {
					e.Message = fmt.Sprintf(
						"%s Puedes revisar lo que se va a presentar en la captura %s.",
						e.Message, path)
				}
			}
		}
		return TramitarActionResultEnvelope{}, a.tramitarWithHandoff(rec, clickErr)
	}
	action := TramitarActionResult{
		SessionID: rec.ID,
		TramiteID: rec.TramiteID,
		Clicked:   strings.TrimSpace(q.Text),
		Changed:   changed,
	}
	if !changed {
		// The verdict is the driver's: URL and the guarded text signature
		// of the sede page (JD-A-003); a same-URL POST that changed the
		// page is a change, a page that stayed identical is not.
		action.Notice = "El clic no ha cambiado la página: se para aquí, sin reintentos."
	}
	return a.tramitarFinishAction(rec, p, driver, action)
}

// TramitarShot takes a capture of the page into the session directory and
// answers its path: the guard of the driver refuses it on an identification
// page (safeguard 1) and outside the sede (safeguard 6).
func (a *App) TramitarShot(_ context.Context, q TramitarSessionQuery) (TramitarActionResultEnvelope, error) {
	rec, p, driver, done, err := a.tramitarSessionAction(q.Session)
	if err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	defer done()
	path, err := a.tramitarShotPath(p)
	if err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	if err := driver.Shot(path); err != nil {
		return TramitarActionResultEnvelope{}, a.tramitarWithHandoff(rec, err)
	}
	return a.tramitarFinishAction(rec, p, driver, TramitarActionResult{
		SessionID: rec.ID,
		TramiteID: rec.TramiteID,
		Shot:      path,
	})
}

// tramitarShotPath is the path of the next capture of a session, inside its
// capturas directory: one PNG per shot, named with the moment it was taken.
func (a *App) tramitarShotPath(p tramitarSessionPaths) (string, error) {
	if err := os.MkdirAll(p.Shots, 0o700); err != nil {
		return "", errs.Newf(errs.TypeInternal,
			"No se ha podido crear el directorio de capturas en %s: %v.", p.Shots, err)
	}
	return filepath.Join(p.Shots, "captura-"+a.now().Format("20060102-150405.000000000")+".png"), nil
}

// TramitarClose ends a session: the browser behind it stops when the CLI
// launched it (`local`; an attached one over cdp is only detached) and the
// whole directory is deleted with a bounded retry (JD-A-001): profile,
// captures and the 0600 connection file (safeguard 7). If the directory
// still cannot be removed, the connection file and the record are deleted
// anyway and the answer names the leftover path; a session that no longer
// exists is not_found (4); a caducada has already cleaned itself up and
// answers browser_unavailable (6).
func (a *App) TramitarClose(_ context.Context, q TramitarSessionQuery) (TramitarActionResultEnvelope, error) {
	rec, p, err := a.tramitarResolveSession(q.Session)
	if err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	if driver, err := a.tramitarReconnect(rec, p); err == nil {
		if rec.Provider == string(browser.ProviderLocal) {
			_ = driver.Terminate()
		} else {
			_ = driver.Disconnect()
		}
	}
	if err := a.tramitarDeleteSessionDir(p); err != nil {
		return TramitarActionResultEnvelope{}, err
	}
	return TramitarActionResultEnvelope{
		Action: TramitarActionResult{
			SessionID: rec.ID,
			TramiteID: rec.TramiteID,
			Closed:    true,
			Phase:     rec.Phase,
			Notice:    "Se ha cerrado la sesión y se ha borrado todo: el perfil del navegador, las capturas y el fichero con la URL de conexión.",
			Next:      "El trámite se hace con la sesión abierta: abre otra con start cuando lo necesites.",
		},
		Meta: a.newTramitarMeta(),
	}, nil
}
