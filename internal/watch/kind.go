// Package watch holds the vigilance engine of ARRANQUE §5.3 (WATCH-01): the
// kinds of vigilance with their minimum intervals, the spec a person saves,
// the event a sink receives, the fingerprint that decides «changed», the
// probe each kind runs and every delivery sink (WATCH-02). A vigilance is a
// saved question the CLI runs on demand: the person, their agent or a
// scheduler decides when `watch run` happens; the engine never loops or
// sleeps on its own.
//
// Layering (ARRANQUE §8.2): the engine and the sinks live here,
// internal/app composes them with the real sources, and internal/cli only
// talks to internal/app. The one pinned exception to only-source-imports-
// httpx lets this package import internal/httpx: the HTTP sinks build their
// request as pure data (URL, headers, body) and hand it to httpx.Request,
// which owns the network stack (D1, decided by the owner 2026-12-12).
//
// A notice never carries personal data (P-07): only a trimmed title and a
// URL. Nothing of a vigilance is stored beyond the watch itself (the local
// config) and the watch_state row of the store (id + hash of the last entry
// seen): neither source bodies nor subjects beyond what the person typed.
package watch

import "time"

// Kind is the type of a vigilance (ARRANQUE §5.3): one of the closed
// vocabulary of the table, each with its own minimum interval and probe.
type Kind string

// Minimum interval of one kind, the human form of §5.3.
const (
	// Every15Min is the minimum of `appointment`.
	Every15Min = 15 * time.Minute
	// Every1Hour is the minimum of `job`.
	Every1Hour = time.Hour
	// Every30Min is the minimum of `notice`.
	Every30Min = 30 * time.Minute
	// Every6Hours is the minimum of the 6 h kinds (jobs-new, bulletin,
	// council, contracts, water, track, sports-school).
	Every6Hours = 6 * time.Hour
	// Every1Day is the minimum of the daily kinds (regs, ecopoint, taxes,
	// housing-*, sports-window, sports-course, sports-grant and
	// housing-renewal).
	Every1Day = 24 * time.Hour
	// Every7Days is the minimum of `service-online`.
	Every7Days = 7 * 24 * time.Hour
)

// kindRows is the whole table of §5.3, verbatim, in the order the table
// publishes. The pending flag separates the kinds whose source exists and
// is served today (watch run probes them) from the ones whose source is a
// pending task (watch run answers with a usage error naming it, L3 of the
// task: never an invented consultation).
type kindRow struct {
	// Kind is the token `--type` takes.
	Kind Kind
	// Min is the interval floor of §5.3.
	Min time.Duration
	// Pending names the task that brings the source, empty when the kind
	// probes today.
	Pending string
	// SubjectKind is the shape the subject of the kind takes, shown in
	// `watch add` errors and `watch list` (the pending kinds register it
	// too, L3).
	SubjectKind SubjectKind
}

// subjectKind is the shape of the --subject argument of one kind.
type SubjectKind string

// The subject shapes of the table.
const (
	// SubjectServiceCola is `<área>-<cola>`: appointment. The area is
	// validated against the cita listing when the probe runs (the listing
	// carries the valid áreas, ARRANQUE §5.1).
	SubjectServiceCola SubjectKind = "servicio-cola (por ejemplo S-H)"
	// SubjectJobYearNconv is `AÑO/NCONV`: job.
	SubjectJobYearNconv SubjectKind = "año/nconv (por ejemplo 2025/34)"
	// SubjectGrep is plain text: jobs-new, notice, regs, bulletin, council,
	// contracts, ecopoint, water, service-online, housing-promo,
	// housing-call, sports-window, sports-course, sports-grant, track.
	SubjectGrep SubjectKind = "texto plano (sin expresiones regulares)"
	// SubjectNone takes no subject: taxes (a local reminder of the calendar
	// the `taxes` command serves).
	SubjectNone SubjectKind = "sin asunto"
	// SubjectEnrolmentDate is the enrolment date the person introduces
	// themselves (AAAA-MM-DD): housing-renewal. The date lives in the local
	// config 0600 alone (P-07), and the reminder is local, without network.
	SubjectEnrolmentDate SubjectKind = "fecha de alta AAAA-MM-DD"
	// SubjectSportCategory is a sport and a category of Deporte Escolar:
	// sports-school.
	SubjectSportCategory SubjectKind = "deporte y categoría (por ejemplo baloncesto-junior)"
)

// kinds is the table of §5.3: every kind with its floor and its source
// state. The order is the order of the table (the `watch list` order).
var kinds = []kindRow{
	{Kind: "appointment", Min: Every15Min, SubjectKind: SubjectServiceCola},
	{Kind: "job", Min: Every1Hour, SubjectKind: SubjectJobYearNconv},
	{Kind: "jobs-new", Min: Every6Hours, SubjectKind: SubjectGrep},
	{Kind: "notice", Min: Every30Min, SubjectKind: SubjectGrep},
	{Kind: "regs", Min: Every1Day, SubjectKind: SubjectGrep},
	{Kind: "bulletin", Min: Every6Hours, SubjectKind: SubjectGrep},
	{Kind: "council", Min: Every6Hours, SubjectKind: SubjectGrep},
	{Kind: "contracts", Min: Every6Hours, SubjectKind: SubjectGrep},
	{Kind: "ecopoint", Min: Every1Day, Pending: "DIA-01", SubjectKind: SubjectGrep},
	{Kind: "water", Min: Every6Hours, Pending: "DIA-04", SubjectKind: SubjectGrep},
	{Kind: "taxes", Min: Every1Day, SubjectKind: SubjectNone},
	{Kind: "service-online", Min: Every7Days, Pending: "DIA-06", SubjectKind: SubjectGrep},
	{Kind: "housing-promo", Min: Every1Day, Pending: "ola 5B (VIV-03)", SubjectKind: SubjectGrep},
	{Kind: "housing-call", Min: Every1Day, Pending: "ola 5B (VIV-04)", SubjectKind: SubjectGrep},
	{Kind: "sports-window", Min: Every1Day, Pending: "ola 5C (DEP-01)", SubjectKind: SubjectGrep},
	{Kind: "sports-course", Min: Every1Day, Pending: "ola 5C (DEP-02)", SubjectKind: SubjectGrep},
	{Kind: "sports-grant", Min: Every1Day, Pending: "ola 5C (DEP-06)", SubjectKind: SubjectGrep},
	{Kind: "track", Min: Every6Hours, Pending: "ola 5C (DEP-09)", SubjectKind: SubjectGrep},
	{Kind: "sports-school", Min: Every6Hours, Pending: "ola 5C (DEP-05)", SubjectKind: SubjectSportCategory},
	{Kind: "housing-renewal", Min: Every1Day, Pending: "ola 5B (VIV-02)", SubjectKind: SubjectEnrolmentDate},
}

// rowOf returns the table row of one kind.
func rowOf(kind Kind) (kindRow, bool) {
	for _, r := range kinds {
		if r.Kind == kind {
			return r, true
		}
	}
	return kindRow{}, false
}

// KnownKinds lists every kind of the table in its order, the vocabulary
// `--type` accepts.
func KnownKinds() []Kind {
	out := make([]Kind, 0, len(kinds))
	for _, r := range kinds {
		out = append(out, r.Kind)
	}
	return out
}

// IsKnown reports whether kind is in the table.
func IsKnown(kind Kind) bool {
	_, ok := rowOf(kind)
	return ok
}

// MinInterval returns the interval floor of §5.3 for one kind, and whether
// the kind is known at all.
func MinInterval(kind Kind) (time.Duration, bool) {
	r, ok := rowOf(kind)
	if !ok {
		return 0, false
	}
	return r.Min, true
}

// PendingTask names the task that brings the source of one kind; ok is false
// for a kind that probes today (and for an unknown kind).
func PendingTask(kind Kind) (task string, ok bool) {
	r, found := rowOf(kind)
	if !found {
		return "", false
	}
	if r.Pending == "" {
		return "", false
	}
	return r.Pending, true
}

// SubjectShape is the shape the --subject of one kind takes, for the help
// texts and the validation messages.
func SubjectShape(kind Kind) (SubjectKind, bool) {
	r, ok := rowOf(kind)
	if !ok {
		return "", false
	}
	return r.SubjectKind, true
}
