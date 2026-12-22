package app

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/web"
)

// This file holds the two use cases of the portal (PUB-01): the news listing
// and the agenda. Both read one source (SRC-NEWS), filter what the query
// asks and answer with the meta block of §6.1; the presentation layer never
// talks to internal/source/web (AGENTS.md §5.1).

// NewsSource is the fetch interface of the portal news listing the use case
// needs; the real implementation lives in internal/source/web.
type NewsSource interface {
	FetchNews(ctx context.Context, q web.Query) (web.NewsFeed, error)
}

// AgendaSource is the fetch interface of the portal agenda the use case
// needs.
type AgendaSource interface {
	FetchAgenda(ctx context.Context, q web.Query) (web.AgendaFeed, error)
}

// webBaseEnv is the environment variable the fetch harness uses to point the
// portal source at a local fixture server (AGENTS.md §2: `make e2e`).
const webBaseEnv = "ALICANTE_BASE_URL_WEB"

// NewsQuery is the query of the `news` command (§5.1, §5.2): `-n` is the
// common --limit flag, plus --grep and the cache policy flags.
type NewsQuery struct {
	// Since and Until bound the publication day window (§5.2).
	Since *model.Date
	Until *model.Date
	// Grep is a plain-text filter over the title and the entradilla, never
	// a regex (§5.2).
	Grep string
	// Limit caps the number of items returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// NewsResult holds the news items with their response meta (§6.1). Notice
// carries the honest depth of the walk: how many pages were read and how
// many the listing announces (T5).
type NewsResult struct {
	Items []model.NewsItem
	Meta  output.Meta
}

// EventsQuery is the query of the `events` command (§5.1, §5.2).
type EventsQuery struct {
	// Since and Until bound the window the event must overlap, not the day
	// it started: an event that lasts three months and began earlier still
	// belongs to the window (T2).
	Since *model.Date
	Until *model.Date
	// Grep is a plain-text filter over the title and the description.
	Grep string
	// Limit caps the number of events returned; zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// EventsResult holds the agenda events with their response meta (§6.1).
type EventsResult struct {
	Events []model.Event
	Meta   output.Meta
}

// WithNewsSource replaces the portal news source (tests).
func WithNewsSource(s NewsSource) Option {
	return func(a *App) { a.news = s }
}

// WithAgendaSource replaces the portal agenda source (tests).
func WithAgendaSource(s AgendaSource) Option {
	return func(a *App) { a.agenda = s }
}

// News lists the municipal news: the pages the query asks for (one by
// default, MaxPages at most), filtered by date window and plain-text grep,
// with the meta block of source, freshness and the depth of the walk (P-05,
// P-08, T5).
func (a *App) News(ctx context.Context, q NewsQuery) (NewsResult, error) {
	if a.news == nil {
		return NewsResult{}, errNoPortalSource()
	}
	feed, err := a.news.FetchNews(ctx, web.Query{
		Pages:   pagesFor(q.Limit),
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return NewsResult{}, err
	}
	notice := newsNotice(feed)
	meta := output.Meta{
		Source:      web.SourceID,
		SourceURL:   web.NewsURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: attribution,
		Notice:      &notice,
	}
	meta = meta.WithAge(a.now())
	return NewsResult{Items: filterNews(feed.Items, q), Meta: meta}, nil
}

// Events lists the municipal agenda: one polite fetch, the events that
// overlap the requested window, filtered by plain-text grep, with the meta
// block (P-05, P-08).
func (a *App) Events(ctx context.Context, q EventsQuery) (EventsResult, error) {
	if a.agenda == nil {
		return EventsResult{}, errNoPortalSource()
	}
	feed, err := a.agenda.FetchAgenda(ctx, web.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return EventsResult{}, err
	}
	meta := output.Meta{
		Source:      web.SourceID,
		SourceURL:   web.AgendaURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: attribution,
	}
	meta = meta.WithAge(a.now())
	return EventsResult{Events: filterEvents(feed.Events, q), Meta: meta}, nil
}

// pagesFor derives the depth of the news walk from the requested limit: the
// listing publishes rows in pages, so a bigger limit asks for more pages,
// never past MaxPages (T5). No limit reads one page: the default answer is
// the page the person asked for, not a crawl.
func pagesFor(limit int) int {
	if limit <= 0 {
		return 1
	}
	// 32 rows per page is a cautious guess for a listing that paginates; the
	// source stops at the last page it announces, today the first.
	pages := (limit + 31) / 32
	if pages > web.MaxPages {
		pages = web.MaxPages
	}
	return pages
}

// newsNotice is the honest sentence the meta carries about the depth of the
// walk (T5): how many pages were read, how many the listing announces and
// that the rest stays on the portal. A listing read whole says how far back it
// goes, because the portal keeps older news out of it (SEDE-05).
func newsNotice(feed web.NewsFeed) string {
	read, total := feed.PagesRead, feed.PagesTotal
	if feed.Truncated {
		// The walk stopped because a page could not be read: raising the
		// limit is not the cure, so the notice never advises it.
		return "Se leyeron " + strconv.Itoa(read) + " de " + strconv.Itoa(total) + " páginas de la lista de noticias: una página posterior no se pudo leer. Vuelve a intentarlo más tarde."
	}
	if total <= read {
		notice := "La lista de noticias no anuncia más páginas que las leídas"
		if oldest := oldestNews(feed.Items); oldest != nil {
			notice += ": la noticia más antigua que publica es del " + oldest.In(model.Madrid()).Format("2006-01-02")
		}
		return notice + "."
	}
	return "Se leyeron " + strconv.Itoa(read) + " de " + strconv.Itoa(total) + " páginas de la lista de noticias: el resto sigue en el portal (sube --limit para leer más)."
}

// oldestNews returns the earliest publication day of the items, nil when none
// carries one.
func oldestNews(items []model.NewsItem) *time.Time {
	var oldest *time.Time
	for _, item := range items {
		if item.PublishedAt != nil && (oldest == nil || item.PublishedAt.Before(*oldest)) {
			oldest = item.PublishedAt
		}
	}
	return oldest
}

// filterNews applies the query to the page order: date window, plain-text
// grep and then the limit.
func filterNews(items []model.NewsItem, q NewsQuery) []model.NewsItem {
	out := make([]model.NewsItem, 0, len(items))
	for _, item := range items {
		if (q.Since != nil || q.Until != nil) && !inWindow(item.PublishedAt, q.Since, q.Until) {
			continue
		}
		if !newsMatches(item, q.Grep) {
			continue
		}
		out = append(out, item)
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out
}

// newsMatches is a plain-text contains over the title and the entradilla,
// insensitive to case; it is never a regular expression (§5.2).
func newsMatches(item model.NewsItem, grep string) bool {
	if grep == "" {
		return true
	}
	needle := strings.ToLower(grep)
	if strings.Contains(strings.ToLower(item.Title), needle) {
		return true
	}
	return item.Summary != nil && strings.Contains(strings.ToLower(*item.Summary), needle)
}

// filterEvents applies the query to the agenda: window overlap, plain-text
// grep and then the limit, ordered by the day the event starts (P-04: an
// event without a start date cannot be ordered, so it keeps the page order
// at the end).
func filterEvents(events []model.Event, q EventsQuery) []model.Event {
	out := make([]model.Event, 0, len(events))
	for _, event := range events {
		if (q.Since != nil || q.Until != nil) && !overlaps(event, q.Since, q.Until) {
			continue
		}
		if !eventMatches(event, q.Grep) {
			continue
		}
		out = append(out, event)
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	// A dated event comes before an undated one (an event the page gives no
	// date cannot be ordered, so it waits at the end), and the dated ones
	// keep ascending order.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].StartsAt == nil {
			return false
		}
		if out[j].StartsAt == nil {
			return true
		}
		return out[i].StartsAt.Before(*out[j].StartsAt)
	})
	return out
}

// overlaps decides whether an event touches the requested window. The event
// occupies [starts_at, ends_at] and the window is a pair of calendar days
// inclusive; a long-running event that began before the window and ends
// after it still belongs to it (T2). An event without any date cannot be
// placed in a window and only passes when none is asked (P-04).
func overlaps(event model.Event, since, until *model.Date) bool {
	if event.StartsAt == nil && event.EndsAt == nil {
		return since == nil && until == nil
	}
	start := event.StartsAt
	if start == nil {
		start = event.EndsAt
	}
	end := event.EndsAt
	if end == nil {
		end = event.StartsAt
	}
	if until != nil {
		windowEnd := until.Time().UTC()
		if dayOf(*start).After(windowEnd) {
			return false
		}
	}
	if since != nil {
		windowStart := since.Time().UTC()
		if dayOf(*end).Before(windowStart) {
			return false
		}
	}
	return true
}

// dayOf truncates an instant to its calendar day in the zone it carries, so
// an event that ends at 00:00 of a day still touches that day (P-04).
func dayOf(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// eventMatches is a plain-text contains over the title and the description,
// insensitive to case (§5.2).
func eventMatches(event model.Event, grep string) bool {
	if grep == "" {
		return true
	}
	needle := strings.ToLower(grep)
	if strings.Contains(strings.ToLower(event.Title), needle) {
		return true
	}
	return event.Description != nil && strings.Contains(strings.ToLower(*event.Description), needle)
}

// errNoPortalSource is the internal failure of a composition root that did
// not wire the portal source: the use case answers it instead of panicking.
func errNoPortalSource() error {
	return errs.New(errs.TypeInternal, "Falta la fuente del portal: no se puede consultar noticias ni agenda.")
}
