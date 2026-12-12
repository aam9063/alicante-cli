package pleno

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// SourceID is the source identifier of the sessions index in
// docs/ARRANQUE.md §2.1.
const SourceID = "SRC-PLENO"

// SessionsURL is the canonical URL of the sessions index: the identity the
// cache, the attribution and the legal row name (SPIKE-05 §5).
const SessionsURL = "https://w3.alicante.es/ayuntamiento/plenos/"

// TTL is the cache freshness window of the source (docs/feature-map.md:
// caché 6 h, docs/ARRANQUE.md §7.2: «boletines, pleno, contratos,
// subvenciones»). The same window covers the index page and each orden del
// día PDF: both are published once and stay.
const TTL = 6 * time.Hour

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "pleno"

// changedMessage is the one-sentence Spanish message of every
// source_changed failure, with the pre-filled issue link of §6.3.
const changedMessage = "La web del Ayuntamiento ha cambiado: el índice de sesiones del Pleno ya no responde como antes. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+web+del+Pleno+ha+cambiado"

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Year is the year of the historical index to read (?anyo=); zero
	// means the current page the index answers by default.
	Year int
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Session is one session of the index: the card of the listing with its
// `(fecha, sesion)` identity (SPIKE-05 §5.2).
type Session struct {
	// ID is the stable identifier the use case serves: `pleno-AAAA-MM-DD-sN`
	// from the fecha and the sesion number the index publishes in its href.
	ID string
	// Date is the calendar day of the session.
	Date model.Date
	// Kind is the class the index publishes, mapped onto the §4 vocabulary:
	// Ordinario → ordinaria, Extraordinario → extraordinaria,
	// Extraordinario y Urgente → urgente.
	Kind model.CouncilKind
	// Sesion is the session number of the day, copied from the href.
	Sesion int
	// ExtractoURL, AgendaURL and MinutesURL are the canonical URLs the card
	// publishes; empty when the card carries none (the acta only appears
	// once published, SPIKE-05 §5.2).
	ExtractoURL string
	AgendaURL   string
	MinutesURL  string
}

// ToModel builds the CouncilSession of ARRANQUE §4 for this session. The
// number and the agenda come from the session PDF, which only `show` and
// `next` read: a listing answers them nil, never invented (P-04).
// sourceURL is the URL this reading rests on: the year index for a listing,
// the orden del día PDF for a session with its agenda.
func (s Session) ToModel(sourceURL string, number *int, agenda []string) model.CouncilSession {
	c := model.CouncilSession{
		Base: model.Base{
			ID:          s.ID,
			Source:      SourceID,
			SourceURL:   sourceURL,
			RetrievedAt: time.Time{},
		},
		Body:       model.BodyPleno,
		Number:     number,
		Kind:       &s.Kind,
		Date:       s.Date,
		Agenda:     agenda,
		MinutesURL: minutesURLPtr(s.MinutesURL),
	}
	return c
}

// minutesURLPtr maps the acta URL onto the model pointer; an empty URL is
// null in the contract, never an empty string (P-04).
func minutesURLPtr(u string) *string {
	if u == "" {
		return nil
	}
	return &u
}

// SessionList is the parsed outcome of one index page, with the freshness
// data the response envelope needs (P-08).
type SessionList struct {
	// Year is the year the index page named in its heading.
	Year int
	// Sessions are the cards of the page, in the order the index publishes
	// them (newest first).
	Sessions []Session
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Agenda is the parsed orden del día of one session: the points as the PDF
// numbers them, and the session number the PDF states.
type Agenda struct {
	// Points are the numbered points of the orden del día, each one carrying
	// the PDF's own numbering ("I-1.1. ..."), in document order.
	Points []string
	// Number is the session number the PDF states ("Sesión ORDINARIA Nº
	// 16/2026"), nil when the PDF carries none (P-04).
	Number *int
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches the sessions index and the orden del día PDFs. It is the
// only place that knows how to reach w3.alicante.es: every other package
// goes through it via internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the index at base ("" means SessionsURL)
// with its own polite HTTP client and in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = SessionsURL
	}
	return &Client{
		base: base,
		hc: httpx.New(httpx.Options{
			Version: version,
			Cache:   httpx.NewCache(nil),
		}),
	}
}

// NewWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewWithClient(base string, hc *httpx.Client) *Client {
	if base == "" {
		base = SessionsURL
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the index for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return SessionsURL }

// sessionsFetchURL builds the URL of the index page for a year: the base
// with ?anyo=AAAA when a year is asked, the base alone for the page the
// index answers by default (the form of the historical selector, SPIKE-05
// §5.2).
func (c *Client) sessionsFetchURL(year int) string {
	if year <= 0 {
		return c.base
	}
	sep := "?"
	if strings.Contains(c.base, "?") {
		sep = "&"
	}
	return c.base + sep + "anyo=" + url.QueryEscape(fmt.Sprintf("%d", year))
}

// documentFetchURL rewrites a canonical document URL against the base the
// client was built with, so a fetch harness (ALICANTE_BASE_URL_PLENO)
// serves the PDF too. The documents of the index live in the index's own
// directory (the captured hrefs are relative filenames: SPIKE-05 §5.2), so
// the last path segment and the query are the identity of the document and
// ride on the base. In production the base is the canonical host itself, so
// the URL is unchanged.
func (c *Client) documentFetchURL(canonical string) string {
	u, err := url.Parse(canonical)
	if err != nil || u.Path == "" {
		return canonical
	}
	segments := strings.Split(u.Path, "/")
	name := segments[len(segments)-1]
	if name == "" {
		return canonical
	}
	base := strings.TrimSuffix(c.base, "/")
	fetch := base + "/" + name
	if u.RawQuery != "" {
		fetch += "?" + u.RawQuery
	}
	return fetch
}

// FetchSessions reads one page of the sessions index and parses it: one
// request per cache window at most (P-06).
func (c *Client) FetchSessions(ctx context.Context, q Query) (SessionList, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.sessionsFetchURL(q.Year),
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return SessionList{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return SessionList{}, changed(fmt.Sprintf("HTTP %d en el índice de sesiones %s", res.StatusCode, SessionsURL))
	}
	retrievedAt := res.RetrievedAt.Truncate(time.Second)
	year, sessions, err := parseSessionsPage(res.Body, SessionsURL)
	if err != nil {
		return SessionList{}, err
	}
	return SessionList{
		Year:        year,
		Sessions:    sessions,
		RetrievedAt: retrievedAt,
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// FetchAgenda downloads the orden del día PDF of one session and extracts
// its points (S5: the agenda lives in the PDF, never invented). A PDF the
// extraction cannot read — a broken file, one without a text layer, pages
// the engine lost, or a text without the numbered points the orden del día
// always carries — is source_changed (7) with the pre-filled issue link,
// never an empty agenda.
func (c *Client) FetchAgenda(ctx context.Context, s Session, q Query) (Agenda, error) {
	if s.AgendaURL == "" {
		return Agenda{}, changed(fmt.Sprintf("la sesión %s no tiene enlace al orden del día", s.ID))
	}
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.documentFetchURL(s.AgendaURL),
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return Agenda{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Agenda{}, changed(fmt.Sprintf("HTTP %d en el PDF del orden del día de %s", res.StatusCode, s.AgendaURL))
	}
	retrievedAt := res.RetrievedAt.Truncate(time.Second)
	ex, err := pdftext.Extract(bytesReader(res.Body), int64(len(res.Body)))
	if err != nil && !errors.Is(err, pdftext.ErrNoTextLayer) {
		return Agenda{}, changed(fmt.Sprintf("el PDF del orden del día de %s ya no se puede leer: %v", s.AgendaURL, err))
	}
	if err != nil || ex == nil {
		return Agenda{}, changed(fmt.Sprintf("el PDF del orden del día de %s no lleva capa de texto", s.AgendaURL))
	}
	if len(ex.FailedPages) > 0 {
		return Agenda{}, changed(fmt.Sprintf("el PDF del orden del día de %s perdió la página %s: los puntos podrían estar incompletos", s.AgendaURL, ex.LowReason))
	}
	points, number, err := parseAgenda(ex.Text)
	if err != nil {
		return Agenda{}, err
	}
	return Agenda{
		Points:      points,
		Number:      number,
		RetrievedAt: retrievedAt,
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Ayuntamiento bloqueó la consulta del índice de sesiones del Pleno.",
	httpx.ErrTypeRateLimited:         "El Ayuntamiento pide esperar: el índice de sesiones del Pleno recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del Pleno en caché.",
	httpx.ErrTypeCanceled:            "La consulta del Pleno se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish sentence
// the person reads and the Detail carries the technical cause for stderr, so
// text mode never prints the same raw error twice.
func mapFetchError(err error) error {
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		var e *errs.Error
		if errors.As(err, &e) {
			return e
		}
		internal := errs.New(errs.TypeInternal, "")
		internal.Detail = err.Error()
		return internal
	}
	var t errs.Type
	switch hxErr.Type {
	case httpx.ErrTypeBlocked:
		t = errs.TypeBlocked
	case httpx.ErrTypeRateLimited:
		t = errs.TypeRateLimited
	case httpx.ErrTypeUpstreamUnavailable:
		t = errs.TypeUpstreamUnavailable
	case httpx.ErrTypeNetwork, httpx.ErrTypeTestRefused:
		t = errs.TypeNetwork
	case httpx.ErrTypeSourceUnavailable:
		t = errs.TypeSourceUnavailable
	case httpx.ErrTypeCanceled:
		t = errs.TypeCancelled
	default:
		t = errs.TypeNetwork
	}
	message, ok := fetchMessages[hxErr.Type]
	if !ok {
		message = fetchMessages[httpx.ErrTypeNetwork]
	}
	e := errs.New(t, message)
	e.Detail = hxErr.Error()
	return e
}

// changed builds the typed error of a source that no longer answers with the
// shape the captures document: the source_changed type, exit code 7, with
// the pre-filled issue link in the message (§6.3).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}
