package app

import (
	"context"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/pleno"
)

// This file holds the use case of the `council` row (alias `pleno`,
// PLENO-01): the sessions of the Pleno index, the next session and the
// orden del día read from the session PDF. It talks only to the source
// package through the interface below (AGENTS.md §5.1: `cli` never reaches
// internal/source). The orden del día and the acuerdos are institutional
// public information: the use case serves what the source publishes, it
// never enriches it, it never looks for people and it keeps nothing beyond
// the returned structs (P-07, §13).

// CouncilSource is the fetch interface of the sessions index the use case
// needs; the real implementation lives in internal/source/pleno.
type CouncilSource interface {
	FetchSessions(ctx context.Context, q pleno.Query) (pleno.SessionList, error)
	FetchAgenda(ctx context.Context, s pleno.Session, q pleno.Query) (pleno.Agenda, error)
}

// plenoBaseEnv is the environment variable the fetch harness uses to point
// the pleno source at a local fixture server (AGENTS.md §2).
const plenoBaseEnv = "ALICANTE_BASE_URL_PLENO"

// agendaNotice is the warning the response meta carries in the modes that
// read the session PDF: where the orden del día comes from and what this
// program does not do with it (P-07).
var agendaNotice = "El orden del día se lee del PDF firmado de la sesión: este programa no lo guarda ni lo enriquece."

// agendaNoticePtr is agendaNotice addressed once, for the meta pointer.
var agendaNoticePtr = &agendaNotice

// noNextNotice is the notice of `council next` when the index holds no
// future session: the answer names it instead of staying silent (S6).
var noNextNotice = "No hay sesiones futuras publicadas: esta es la última sesión publicada por la fuente."

// noNextNoticePtr is noNextNotice addressed once, for the meta pointer.
var noNextNoticePtr = &noNextNotice

// CouncilMode selects the way of the `council` row (S6).
type CouncilMode string

// The three ways of the row.
const (
	CouncilSessions CouncilMode = "sessions"
	CouncilShow     CouncilMode = "show"
	CouncilNext     CouncilMode = "next"
)

// CouncilQuery is the query of the `council` row (§5.1, §5.2).
type CouncilQuery struct {
	// Mode is the way the row answers: sessions, show or next.
	Mode CouncilMode
	// ID is the session of `show`, in the form `pleno-AAAA-MM-DD-sN` the
	// source's own `(fecha, sesion)` identity builds (S6).
	ID string
	// Year filters the listing of `sessions` (--year). In `show` it is a
	// usage error: the session ID carries its year. In `next` too: the
	// index answers the current year by default.
	Year int
	// Limit caps the listing of `sessions` (--limit); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// CouncilResult holds the answer of the row with its response meta (§6.1).
// The listing fills Sessions; `show` and `next` fill Session.
type CouncilResult struct {
	Sessions []model.CouncilSession
	Session  *model.CouncilSession
	Meta     output.Meta
}

// WithPlenoSource replaces the pleno source (tests).
func WithPlenoSource(s CouncilSource) Option {
	return func(a *App) { a.pleno = s }
}

// councilSessionsYear asks the index for one year of sessions.
func (a *App) fetchCouncilSessions(ctx context.Context, year int, q CouncilQuery) (pleno.SessionList, error) {
	return a.pleno.FetchSessions(ctx, pleno.Query{
		Year:    year,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
}

// Council answers the `council` row (S6, S10): the listing of a year with
// its dates, classes and identifiers, one session with its orden del día
// read from the session PDF, or the next published session. An empty
// listing is a success, never an error (§6.3).
func (a *App) Council(ctx context.Context, q CouncilQuery) (CouncilResult, error) {
	if a.pleno == nil {
		return CouncilResult{}, errs.New(errs.TypeInternal, "La capa de caso de uso no tiene fuente del Pleno.")
	}
	switch q.Mode {
	case CouncilSessions:
		return a.councilSessions(ctx, q)
	case CouncilShow:
		return a.councilShow(ctx, q)
	case CouncilNext:
		return a.councilNext(ctx, q)
	default:
		return CouncilResult{}, errs.New(errs.TypeUsage, "Uso incorrecto. Ejecuta `alicante help pleno` para ver las formas del comando.")
	}
}

// councilSessions lists the sessions of a year (S6): the cards of the index
// in the order the source publishes them (newest first), optionally capped
// by --limit. The number and the agenda are not in the listing: the index
// does not publish them and the use case never invents them (P-04).
func (a *App) councilSessions(ctx context.Context, q CouncilQuery) (CouncilResult, error) {
	if q.ID != "" {
		return CouncilResult{}, errs.New(errs.TypeUsage, "El listado no lleva identificador: usa `alicante council show ID` para una sesión concreta.")
	}
	list, err := a.fetchCouncilSessions(ctx, q.Year, q)
	if err != nil {
		return CouncilResult{}, err
	}
	sessions := make([]model.CouncilSession, 0, len(list.Sessions))
	for _, s := range list.Sessions {
		m := s.ToModel(pleno.SessionsURL, nil, nil)
		m.Base.RetrievedAt = list.RetrievedAt
		sessions = append(sessions, m)
	}
	if q.Limit > 0 && q.Limit < len(sessions) {
		sessions = sessions[:q.Limit]
	}
	meta := a.councilMeta(pleno.SessionsURL, list.RetrievedAt, list.AgeSeconds, list.Stale, nil)
	return CouncilResult{Sessions: sessions, Meta: meta}, nil
}

// councilShow answers one session with its orden del día (S6): the ID is
// parsed, the year it carries selects the index page, the session is
// matched by its `(fecha, sesion)` identity and the PDF of the orden del
// día is read. A malformed ID is a usage error (2); a well-formed ID the
// index does not publish is not_found (4); a PDF the extraction cannot
// read is source_changed (7), never an empty agenda (S5).
func (a *App) councilShow(ctx context.Context, q CouncilQuery) (CouncilResult, error) {
	if q.ID == "" {
		return CouncilResult{}, errs.New(errs.TypeUsage, "Indica la sesión: `alicante council show pleno-2026-11-26-s1`.")
	}
	if q.Year != 0 {
		return CouncilResult{}, errs.New(errs.TypeUsage, "La opción --year no aplica a una sesión concreta: el identificador ya lleva su año.")
	}
	year, sesion, ok := parseSessionID(q.ID)
	if !ok {
		return CouncilResult{}, errs.Newf(errs.TypeUsage, "El identificador %q no tiene la forma del índice: `pleno-AAAA-MM-DD-sN`, por ejemplo `pleno-2026-11-26-s1`.", q.ID)
	}
	list, err := a.fetchCouncilSessions(ctx, year, q)
	if err != nil {
		return CouncilResult{}, err
	}
	found, ok := findSession(list, year, sesion)
	if !ok {
		return CouncilResult{}, errs.Newf(errs.TypeNotFound, "No se ha encontrado la sesión %s en el índice del año %d.", q.ID, year)
	}
	agenda, err := a.pleno.FetchAgenda(ctx, found, pleno.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return CouncilResult{}, err
	}
	return CouncilResult{Session: a.councilSessionFrom(found, agenda, found.AgendaURL), Meta: a.councilMeta(pleno.SessionsURL, agenda.RetrievedAt, agenda.AgeSeconds, agenda.Stale, agendaNoticePtr)}, nil
}

// councilNext answers the next published session with its orden del día
// (S6): the first session of the current index page that has not passed;
// when every published session has passed, the last one with a notice that
// says so. The index answers the current year by default; the use case
// looks no further than what the source publishes.
func (a *App) councilNext(ctx context.Context, q CouncilQuery) (CouncilResult, error) {
	if q.ID != "" {
		return CouncilResult{}, errs.New(errs.TypeUsage, "El próximo pleno no lleva identificador: usa `alicante council show ID` para una sesión concreta.")
	}
	if q.Year != 0 {
		return CouncilResult{}, errs.New(errs.TypeUsage, "La opción --year no aplica al próximo pleno: el índice por defecto ya muestra el año en curso.")
	}
	list, err := a.fetchCouncilSessions(ctx, 0, q)
	if err != nil {
		return CouncilResult{}, err
	}
	today := a.now()
	// The listing is newest first. The next session is the closest to today
	// among the ones that have not passed: the oldest future session, the
	// last of the future prefix of the listing.
	var chosen pleno.Session
	var isFuture bool
	for _, s := range list.Sessions {
		if s.Date.Time().Before(time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())) {
			continue
		}
		if !isFuture || s.Date.Time().Before(chosen.Date.Time()) {
			chosen = s
			isFuture = true
		}
	}
	var notice *string
	if !isFuture {
		// Every published session has passed: the answer is the last
		// published one, and the meta names it (S6).
		chosen = list.Sessions[0]
		notice = noNextNoticePtr
	}
	agenda, err := a.pleno.FetchAgenda(ctx, chosen, pleno.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return CouncilResult{}, err
	}
	if notice == nil {
		notice = agendaNoticePtr
	}
	return CouncilResult{Session: a.councilSessionFrom(chosen, agenda, chosen.AgendaURL), Meta: a.councilMeta(pleno.SessionsURL, agenda.RetrievedAt, agenda.AgeSeconds, agenda.Stale, notice)}, nil
}

// councilSessionFrom builds the CouncilSession of §4 for a session whose
// agenda was read: the orden del día carries the session number of the
// decreto, the agenda carries the PDF's own numbering, and the source_url
// of the answer is the PDF the agenda rests on (the «enlace al PDF firmado»
// the legal row names). The agenda is served as published, never reordered
// and never enriched (S7).
func (a *App) councilSessionFrom(s pleno.Session, agenda pleno.Agenda, sourceURL string) *model.CouncilSession {
	m := s.ToModel(sourceURL, agenda.Number, agenda.Points)
	m.Base.RetrievedAt = agenda.RetrievedAt
	return &m
}

// councilMeta builds the response meta of the row (P-05, P-08): the source
// identifier, the canonical index as source_url, the freshness stamps of
// internal/httpx and the optional notice.
func (a *App) councilMeta(sourceURL string, retrievedAt time.Time, ageSeconds int, stale bool, notice *string) output.Meta {
	age := int64(ageSeconds)
	meta := output.Meta{
		Source:      pleno.SourceID,
		SourceURL:   sourceURL,
		RetrievedAt: retrievedAt.Format(time.RFC3339),
		AgeSeconds:  &age,
		Stale:       stale,
		Attribution: attribution,
		Notice:      notice,
	}
	return meta
}

// parseSessionID reads the stable identifier of a session back into its
// `(year, sesion)` identity: the exact form sessionID builds in the source
// package, zero-padded and checked, so a malformed identifier is a usage
// error, never a guessed session.
func parseSessionID(id string) (year, sesion int, ok bool) {
	var month, day int
	n, err := fmt.Sscanf(id, "pleno-%d-%d-%d-s%d", &year, &month, &day, &sesion)
	if err != nil || n != 4 {
		return 0, 0, false
	}
	if id != fmt.Sprintf("pleno-%04d-%02d-%02d-s%d", year, month, day, sesion) {
		return 0, 0, false
	}
	if month < 1 || month > 12 || day < 1 || day > 31 || sesion < 1 {
		return 0, 0, false
	}
	return year, sesion, true
}

// findSession matches a session by its `(fecha, sesion)` identity, never by
// position (S6).
func findSession(list pleno.SessionList, year, sesion int) (pleno.Session, bool) {
	for _, s := range list.Sessions {
		if s.Date.Time().Year() == year && s.Sesion == sesion {
			return s, true
		}
	}
	return pleno.Session{}, false
}
