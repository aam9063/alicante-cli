package watch

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// This file holds the data shape of a vigilance (WATCH-01): the spec a
// person saves, the event a sink receives and the fingerprint that decides
// whether the source changed since the last run (D2). Nothing here touches
// the network or the store: the spec is pure data, the event is built by
// Notice with the P-07 rule, and the fingerprint is a SHA-256 over the
// fields that define a change.

// Spec is one saved vigilance: what the person asked to watch, how often and
// where to announce. It is the record the local config keeps (WATCH-02: the
// config file is 0600) and the input the engine runs.
type Spec struct {
	// ID identifies the vigilance: the slug the config derives from the
	// kind and the subject when the person gives no --id.
	ID string `json:"id" toml:"id"`
	// Kind is the type of vigilance (§5.3): the --type token.
	Kind Kind `json:"type" toml:"type"`
	// Subject is what the vigilance watches: the shape SubjectShape
	// documents per kind (a servicio-cola, an año/nconv, plain text, a
	// date the person introduced). It lives in the local config 0600 and
	// never leaves it in a notice beyond the kind itself (P-07, S4: the
	// streets of water/ecopoint stay in the config).
	Subject string `json:"subject" toml:"subject"`
	// Every is the period the person asked for; it must honor the kind's
	// minimum (D5). The engine never schedules by itself: the value
	// documents the cadence the runner agreed to.
	Every time.Duration `json:"every" toml:"every"`
	// Sinks are the delivery channels: file, stdout, desktop, smtp,
	// telegram, ntfy or webhook (§5.3, S6). At least one.
	Sinks []string `json:"sinks" toml:"sinks"`
}

// SubjectRequired reports whether the kind of this spec demands a subject:
// taxes (the local reminder) carries none by design (§5.3).
func (s Spec) SubjectRequired() bool {
	shape, ok := SubjectShape(s.Kind)
	return ok && shape != SubjectNone
}

// Validate reports the spec problems at once: an unknown kind, a subject
// shape that does not match its kind, an interval under the floor and an
// empty sink list. The messages are the Spanish sentences the add command
// shows.
func (s Spec) Validate() error {
	// The sentences are built as text, not as errors: staticcheck's ST1005
	// forbids an error literal that ends with punctuation, and these messages
	// are the Spanish sentences the add command shows, full stop included.
	var problems []string
	if !IsKnown(s.Kind) {
		problems = append(problems, fmt.Sprintf("el tipo %q no es un tipo de vigilancia: los válidos son %s.", s.Kind, quoteKinds(KnownKinds())))
	} else {
		if s.Subject == "" && s.SubjectRequired() {
			shape, _ := SubjectShape(s.Kind)
			problems = append(problems, fmt.Sprintf("la vigilancia %s necesita un asunto: %s.", s.Kind, shape))
		}
		if min, _ := MinInterval(s.Kind); s.Every < min {
			problems = append(problems, fmt.Sprintf("el intervalo %s es menor que el mínimo del tipo %s (%s).", s.Every, s.Kind, min))
		}
	}
	if len(s.Sinks) == 0 {
		problems = append(problems, fmt.Sprintf("la vigilancia necesita al menos un sink: los válidos son %s.", quoteList(KnownSinks())))
	}
	for _, sink := range s.Sinks {
		if !IsKnownSink(sink) {
			problems = append(problems, fmt.Sprintf("el sink %q no existe: los válidos son %s.", sink, quoteList(KnownSinks())))
		}
	}
	switch len(problems) {
	case 0:
		return nil
	case 1:
		return &Error{Message: problems[0]}
	default:
		return &Error{Message: strings.Join(problems, " ")}
	}
}

// quoteKinds renders a kind list the Spanish error way: «a», «b».
func quoteKinds(list []Kind) string {
	parts := make([]string, 0, len(list))
	for _, k := range list {
		parts = append(parts, fmt.Sprintf("«%s»", k))
	}
	return strings.Join(parts, ", ")
}

// quoteList renders a plain list the Spanish error way: «a», «b».
func quoteList(list []string) string {
	parts := make([]string, 0, len(list))
	for _, v := range list {
		parts = append(parts, fmt.Sprintf("«%s»", v))
	}
	return strings.Join(parts, ", ")
}

// Event is the notification one changed entry produces. It is what every
// sink receives (WATCH-01). It is built by Notice (P-07): a trimmed title,
// the URL of the entry, and never a summary with source body text, so a
// third-party name or a full edict can never reach a channel.
type Event struct {
	// WatchID is the vigilance that produced the event.
	WatchID string `json:"watch_id"`
	// Kind is the type of the vigilance (§5.3).
	Kind Kind `json:"type"`
	// Title is the trimmed title of the entry (≤120 characters, one line).
	Title string `json:"title"`
	// URL links the entry in its official source.
	URL string `json:"url"`
	// ServedAt is the moment the run saw the change.
	ServedAt time.Time `json:"served_at"`
}

// titleMaxRunes is the P-07 cap of a notice title.
const titleMaxRunes = 120

// Notice builds the event a sink sees, with the P-07 rule (D4): the title is
// flattened to one line, cut to 120 runes with an ellipsis, and the URL is
// the entry link. No body text is ever carried: the caller may only hand in
// a title and a URL.
func Notice(watchID string, kind Kind, title, url string, servedAt time.Time) Event {
	return Event{
		WatchID:  watchID,
		Kind:     kind,
		Title:    trimTitle(title),
		URL:      url,
		ServedAt: servedAt,
	}
}

// trimTitle flattens a source title to one line and cuts it to the P-07 cap.
// Whitespace runs collapse to single spaces; a cut ends with «…» so the trim
// is visible. An empty title stays empty (the caller decides what a
// titleless entry means), never a guess.
func trimTitle(title string) string {
	flat := strings.Join(strings.Fields(title), " ")
	if utf8.RuneCountInString(flat) <= titleMaxRunes {
		return flat
	}
	runes := []rune(flat)
	cut := runes[:titleMaxRunes-1]
	return strings.TrimRight(string(cut), " ") + "…"
}

// Entry is one thing a probe saw: the minimum a probe must report for the
// engine to fingerprint and compare it (D2). It carries no body text by
// contract: id, state, day and the P-07 pair (title, URL).
type Entry struct {
	// ID is the stable identifier of the entry in its source (an edict id,
	// a norm id, a slot id...).
	ID string
	// State is the state field the kind watches (a job status, a promotion
	// status, an open/closed window). Empty when the kind has none.
	State string
	// Day is the publication day the kind watches. Zero when none.
	Day time.Time
	// Title and URL are the P-07 pair the event carries.
	Title string
	URL   string
}

// Fingerprint is the SHA-256 over the fields that define a change for one
// entry (D2): id + state + day, and the title — for the kinds whose state
// the source publishes inside the title (an edict re-edited, a tender
// updated), the trimmed title is the state field. A stored fingerprint
// equal to the computed one means «nothing changed since the last run»;
// the store keeps only this hash and the entry id (never a body: the title
// is the short P-07 pair member, not the body).
func Fingerprint(e Entry) string {
	h := sha256.New()
	fmt.Fprintf(h, "id=%s\nstate=%s\nday=%s\ntitle=%s", e.ID, e.State, e.Day.UTC().Format(time.RFC3339), trimTitle(e.Title))
	return hex.EncodeToString(h.Sum(nil))
}
