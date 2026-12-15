package app

// The use case of `sports calendar` (DEP-01): the dates of the sports
// season in one timeline, out of the two pages of the Concejalía that
// publish dates in text — the windows of the activities page (preinscripción,
// sorteo, pago, vacantes by audience) and the deadline of every trámite of
// the listing of the Concejalía. Every entry carries its source, its
// literal text and the link to the page; nothing is preinscribed,
// enrolled or booked (S3).

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	depweb "github.com/aam9063/alicante-cli/internal/source/dep-web"
)

// SportsCalendarQuery is the query of the `sports calendar` row (§5.1):
// the season and the audience filters and the cache policy flags.
type SportsCalendarQuery struct {
	// Season is --season: a season like «2026-2027», matched against the
	// season the page names and the years of the dates.
	Season string
	// For is --for: personas, menores or entidades.
	For string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// SportsCalendarEntry is one date of the season: what it is, for whom, from
// and to (null when the source names no date) and the literal text and link
// it was read from.
type SportsCalendarEntry struct {
	ID        string   `json:"id"`
	Source    string   `json:"source"`
	SourceURL string   `json:"source_url"`
	Kind      string   `json:"kind"`
	Title     string   `json:"title"`
	For       []string `json:"for"`
	Season    *string  `json:"season"`
	From      *string  `json:"from"`
	To        *string  `json:"to"`
	Text      string   `json:"text"`
	URL       string   `json:"url"`
}

// SportsCalendarResult is the answer of `sports calendar`: the timeline and
// the meta block.
type SportsCalendarResult struct {
	Entries []SportsCalendarEntry
	Meta    output.Meta
}

// sportsCalendarAudiences are the audiences the row names for --for.
var sportsCalendarAudiences = []string{"personas", "menores", "entidades"}

// sportsSeasonShape is the shape of --season: two four-digit years.
var sportsSeasonShape = regexp.MustCompile(`^[0-9]{4}-[0-9]{4}$`)

// sportsCalendarSourcesNotice says where the dates come from: the two pages
// of the Concejalía, each one linked.
const sportsCalendarSourcesNotice = "Las ventanas de la temporada salen de la página de actividades deportivas municipales (" + depweb.ActivitiesURL + ") y los plazos de cada trámite del listado de la Concejalía (" + depweb.TramitesURL + "). Cada entrada lleva su página."

// sportsCalendarFilterNotice says the filters are applied over the entries
// read: the source offers no filtering at the origin.
const sportsCalendarFilterNotice = "La fuente no ofrece filtrado en el origen: --season y --for se aplican sobre las entradas leídas."

// SportsCalendar answers `sports calendar` (DEP-01): one polite fetch of the
// activities page and one of the listing of trámites, and the two merged in
// one timeline sorted by the dates the pages publish.
func (a *App) SportsCalendar(ctx context.Context, q SportsCalendarQuery) (SportsCalendarResult, error) {
	if q.For != "" && !sportsCalendarAudienceKnown(q.For) {
		return SportsCalendarResult{}, errs.New(errs.TypeUsage, "La opción --for debe ser una de: "+strings.Join(sportsCalendarAudiences, ", ")+".")
	}
	if q.Season != "" && !sportsSeasonShape.MatchString(q.Season) {
		return SportsCalendarResult{}, errs.New(errs.TypeUsage, "La opción --season debe tener la forma AAAA-AAAA, como 2026-2027.")
	}
	src := newSportsSource(a.version)
	activities, err := src.FetchActivitiesCalendar(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SportsCalendarResult{}, err
	}
	tramites, err := src.FetchTramitesCalendar(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SportsCalendarResult{}, err
	}
	entries := make([]SportsCalendarEntry, 0, len(activities.Windows)+len(tramites.Rows))
	for _, w := range activities.Windows {
		entries = append(entries, calendarEntryOfWindow(w, activities.SourceURL))
	}
	for _, row := range tramites.Rows {
		entries = append(entries, calendarEntryOfTramite(row, tramites.SourceURL))
	}
	kept := make([]SportsCalendarEntry, 0, len(entries))
	for _, e := range entries {
		if !sportsCalendarMatches(e, q) {
			continue
		}
		kept = append(kept, e)
	}
	sportsCalendarOrder(kept)
	// The freshness of the answer is the freshness of its two pages: the
	// older read stamps the answer and either stale page marks it stale.
	retrieved := activities.RetrievedAt
	if !tramites.RetrievedAt.IsZero() && tramites.RetrievedAt.Before(retrieved) {
		retrieved = tramites.RetrievedAt
	}
	meta := output.Meta{
		Source:      depweb.SourceID,
		SourceURL:   depweb.ActivitiesURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Stale:       activities.Stale || tramites.Stale,
		Attribution: sportsAttribution,
	}
	notices := []string{sportsCalendarSourcesNotice}
	if q.Season != "" || q.For != "" {
		notices = append(notices, sportsCalendarFilterNotice)
	}
	joined := strings.Join(notices, " ")
	meta.Notice = &joined
	meta = meta.WithAge(a.now())
	return SportsCalendarResult{Entries: kept, Meta: meta}, nil
}

// sportsCalendarAudienceKnown answers whether the audience is one of the
// three the row names.
func sportsCalendarAudienceKnown(forWhom string) bool {
	for _, a := range sportsCalendarAudiences {
		if a == forWhom {
			return true
		}
	}
	return false
}

// calendarEntryOfWindow builds the entry of one window of the activities
// page.
func calendarEntryOfWindow(w depweb.CalendarWindow, sourceURL string) SportsCalendarEntry {
	forWhom := w.For
	if forWhom == nil {
		// The page names no audience for the window: it is for everyone,
		// and it is not labelled an audience the source never wrote.
		forWhom = []string{}
	}
	return SportsCalendarEntry{
		ID:        "ventana-" + w.Kind + "-" + calendarSlug(w.Title),
		Source:    depweb.SourceID,
		SourceURL: sourceURL,
		Kind:      w.Kind,
		Title:     w.Title,
		For:       forWhom,
		Season:    optionalOf(w.Season),
		From:      optionalOf(w.From),
		To:        optionalOf(w.To),
		Text:      w.Text,
		URL:       sourceURL,
	}
}

// calendarEntryOfTramite builds the entry of one trámite row of the listing.
func calendarEntryOfTramite(row depweb.TramitePlazo, sourceURL string) SportsCalendarEntry {
	return SportsCalendarEntry{
		ID:        "tramite-" + calendarSlug(row.Title),
		Source:    depweb.SourceID,
		SourceURL: row.URL,
		Kind:      "tramite",
		Title:     row.Title,
		For:       nonNilAudience(row.For),
		Season:    nil,
		From:      optionalOf(row.From),
		To:        optionalOf(row.To),
		Text:      row.Plazo,
		URL:       row.URL,
	}
}

// sportsCalendarMatches applies --for and --season over one entry: the
// audience is one of the entry's audiences, and the season is either the
// one the page names or the one whose years the dates fall in.
func sportsCalendarMatches(e SportsCalendarEntry, q SportsCalendarQuery) bool {
	if q.For != "" && len(e.For) > 0 {
		found := false
		for _, who := range e.For {
			if who == q.For {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if q.Season != "" {
		if e.Season != nil && *e.Season == q.Season {
			return true
		}
		parts := strings.Split(q.Season, "-")
		if len(parts) != 2 {
			return false
		}
		for _, day := range []*string{e.From, e.To} {
			if day == nil || len(*day) < 4 {
				continue
			}
			year := (*day)[:4]
			if year == parts[0] || year == parts[1] {
				return true
			}
		}
		return false
	}
	return true
}

// sportsCalendarOrder sorts the timeline: dated entries first, oldest
// first; entries the source leaves without a date go at the end, by title.
func sportsCalendarOrder(entries []SportsCalendarEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		ka, kb := calendarSortKey(a), calendarSortKey(b)
		if ka != kb {
			return ka < kb
		}
		return a.Title < b.Title
	})
}

// calendarSortKey is the date that sorts an entry: its start, its end when
// it names no start, and a late sentinel when the source names no date.
func calendarSortKey(e SportsCalendarEntry) string {
	switch {
	case e.From != nil:
		return "0" + *e.From
	case e.To != nil:
		return "0" + *e.To
	default:
		return "1"
	}
}

// calendarSlug folds a title into an identifier suffix: lower case, ASCII
// letters and digits, the rest a dash.
func calendarSlug(title string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == 'á' || r == 'à' || r == 'ä':
			b.WriteRune('a')
			lastDash = false
		case r == 'é' || r == 'è' || r == 'ë':
			b.WriteRune('e')
			lastDash = false
		case r == 'í' || r == 'ì' || r == 'ï':
			b.WriteRune('i')
			lastDash = false
		case r == 'ó' || r == 'ò' || r == 'ö':
			b.WriteRune('o')
			lastDash = false
		case r == 'ú' || r == 'ù' || r == 'ü':
			b.WriteRune('u')
			lastDash = false
		case r == 'ñ':
			b.WriteRune('n')
			lastDash = false
		default:
			if !lastDash {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// nonNilAudience keeps the audience list of an entry as a list: an empty
// audience (the source names nobody) marshals as [] and not as null.
func nonNilAudience(who []string) []string {
	if who == nil {
		return []string{}
	}
	return who
}
