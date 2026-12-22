package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/web"
)

// fakeNews answers a fixed feed and remembers the query it was asked, so the
// use case tests pin the depth of the walk the app requests (T5).
type fakeNews struct {
	feed web.NewsFeed
	last web.Query
}

func (f *fakeNews) FetchNews(_ context.Context, q web.Query) (web.NewsFeed, error) {
	f.last = q
	return f.feed, nil
}

// fakeAgenda answers a fixed agenda.
type fakeAgenda struct {
	feed web.AgendaFeed
	last web.Query
}

func (f *fakeAgenda) FetchAgenda(_ context.Context, q web.Query) (web.AgendaFeed, error) {
	f.last = q
	return f.feed, nil
}

func fixedInstant(t *testing.T, iso string) *time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		t.Fatalf("parsing %q: %v", iso, err)
	}
	return &parsed
}

func newsFixture(t *testing.T) web.NewsFeed {
	t.Helper()
	title := "Alicante abre el nuevo Parque de La Torreta"
	summary := "Cinco millones de euros en zona verde y espacio lúdico."
	return web.NewsFeed{
		PagesRead:   1,
		PagesTotal:  118,
		RetrievedAt: time.Date(2026, 12, 11, 8, 0, 0, 0, model.Madrid()),
		Items: []model.NewsItem{
			{
				Base:        model.Base{ID: "parque-torreta", Source: web.SourceID, SourceURL: web.NewsURL, RetrievedAt: time.Date(2026, 12, 10, 0, 0, 0, 0, model.Madrid())},
				Title:       title,
				Summary:     &summary,
				PublishedAt: fixedInstant(t, "2026-12-10T00:00:00+01:00"),
				URL:         "https://www.alicante.es/es/noticias/parque-torreta",
			},
			{
				Base:        model.Base{ID: "belenes", Source: web.SourceID, SourceURL: web.NewsURL, RetrievedAt: time.Date(2026, 12, 9, 0, 0, 0, 0, model.Madrid())},
				Title:       "El Museo de Belenes abre sus puertas",
				PublishedAt: fixedInstant(t, "2026-12-01T00:00:00+01:00"),
				URL:         "https://www.alicante.es/es/noticias/belenes",
			},
		},
	}
}

func agendaFixture(t *testing.T) web.AgendaFeed {
	t.Helper()
	category := "Ocio"
	museum := "Colección de dioramas navideños."
	return web.AgendaFeed{
		RetrievedAt: time.Date(2026, 12, 11, 8, 0, 0, 0, model.Madrid()),
		Events: []model.Event{
			{
				Base:        model.Base{ID: "museo-belenes-0", Source: web.SourceID, SourceURL: web.AgendaURL, RetrievedAt: time.Date(2026, 12, 11, 0, 0, 0, 0, model.Madrid())},
				Title:       "Museo de Belenes",
				Category:    &category,
				StartsAt:    fixedInstant(t, "2026-06-01T00:00:00+02:00"),
				EndsAt:      fixedInstant(t, "2027-12-31T00:00:00+01:00"),
				Description: &museum,
				URL:         "https://www.alicante.es/es/agenda/museo-belenes-0",
			},
			{
				Base:     model.Base{ID: "concierto-ayer", Source: web.SourceID, SourceURL: web.AgendaURL, RetrievedAt: time.Date(2026, 12, 11, 0, 0, 0, 0, model.Madrid())},
				Title:    "Concierto de ayer",
				StartsAt: fixedInstant(t, "2026-12-05T20:00:00+01:00"),
				URL:      "https://www.alicante.es/es/agenda/concierto-ayer",
			},
		},
	}
}

func newTestApp(t *testing.T) (*App, *fakeNews, *fakeAgenda) {
	t.Helper()
	news := &fakeNews{feed: newsFixture(t)}
	agenda := &fakeAgenda{feed: agendaFixture(t)}
	a := &App{
		news:   news,
		agenda: agenda,
		now:    func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()) },
	}
	return a, news, agenda
}

func TestNewsAnswersTheFeedWithItsMeta(t *testing.T) {
	a, _, _ := newTestApp(t)
	res, err := a.News(context.Background(), NewsQuery{})
	if err != nil {
		t.Fatalf("News: %v", err)
	}
	if len(res.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(res.Items))
	}
	if res.Meta.Source != web.SourceID || res.Meta.SourceURL != web.NewsURL {
		t.Errorf("meta source = %s / %s", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "118") {
		t.Errorf("the meta notice must state the announced depth (T5): %v", res.Meta.Notice)
	}
	if res.Meta.AgeSeconds == nil {
		t.Error("the meta carries no age (P-08)")
	}
}

func TestNewsFiltersByPublicationWindow(t *testing.T) {
	a, _, _ := newTestApp(t)
	since, err := model.ParseDate("2026-12-05")
	if err != nil {
		t.Fatal(err)
	}
	res, err := a.News(context.Background(), NewsQuery{Since: &since})
	if err != nil {
		t.Fatalf("News: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "parque-torreta" {
		t.Fatalf("window kept %d items: %+v", len(res.Items), res.Items)
	}
}

func TestNewsGrepLooksAtTitleAndSummary(t *testing.T) {
	a, _, _ := newTestApp(t)
	res, err := a.News(context.Background(), NewsQuery{Grep: "DIORAMAS"})
	if err != nil {
		t.Fatalf("News: %v", err)
	}
	if len(res.Items) != 0 {
		t.Errorf("grep over a word of no item kept %d", len(res.Items))
	}
	res, err = a.News(context.Background(), NewsQuery{Grep: "lúdico"})
	if err != nil {
		t.Fatalf("News: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "parque-torreta" {
		t.Errorf("grep over the summary kept %d items", len(res.Items))
	}
}

func TestNewsLimitCapsTheResult(t *testing.T) {
	a, _, _ := newTestApp(t)
	res, err := a.News(context.Background(), NewsQuery{Limit: 1})
	if err != nil {
		t.Fatalf("News: %v", err)
	}
	if len(res.Items) != 1 {
		t.Errorf("limit 1 kept %d items", len(res.Items))
	}
}

func TestNewsAsksForThePagesTheLimitNeeds(t *testing.T) {
	a, news, _ := newTestApp(t)
	if _, err := a.News(context.Background(), NewsQuery{}); err != nil {
		t.Fatalf("News: %v", err)
	}
	if news.last.Pages != 1 {
		t.Errorf("no limit asked %d pages, want 1", news.last.Pages)
	}
	if _, err := a.News(context.Background(), NewsQuery{Limit: 40}); err != nil {
		t.Fatalf("News: %v", err)
	}
	if news.last.Pages != 2 {
		t.Errorf("limit 40 asked %d pages, want 2 (32 rows per page)", news.last.Pages)
	}
	if _, err := a.News(context.Background(), NewsQuery{Limit: 5000}); err != nil {
		t.Fatalf("News: %v", err)
	}
	if news.last.Pages != web.MaxPages {
		t.Errorf("a huge limit asked %d pages, want the cap %d", news.last.Pages, web.MaxPages)
	}
}

func TestEventsOverlapWindowKeepsLongRunningEvents(t *testing.T) {
	a, _, _ := newTestApp(t)
	since, err := model.ParseDate("2026-12-10")
	if err != nil {
		t.Fatal(err)
	}
	until, err := model.ParseDate("2026-12-20")
	if err != nil {
		t.Fatal(err)
	}
	res, err := a.Events(context.Background(), EventsQuery{Since: &since, Until: &until})
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	// The museum runs from June 2026 to December 2027, so it overlaps the
	// window even though it did not start inside it; the concert of
	// December 5 does not (T2).
	if len(res.Events) != 1 || res.Events[0].ID != "museo-belenes-0" {
		t.Fatalf("window kept %d events: %+v", len(res.Events), res.Events)
	}
	if res.Meta.Source != web.SourceID || res.Meta.SourceURL != web.AgendaURL {
		t.Errorf("meta source = %s / %s", res.Meta.Source, res.Meta.SourceURL)
	}
}

func TestEventsGrepLooksAtTitleAndDescription(t *testing.T) {
	a, _, _ := newTestApp(t)
	res, err := a.Events(context.Background(), EventsQuery{Grep: "dioramas"})
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(res.Events) != 1 || res.Events[0].ID != "museo-belenes-0" {
		t.Errorf("grep over the description kept %d events", len(res.Events))
	}
}

func TestEventsAreOrderedByStart(t *testing.T) {
	a, _, _ := newTestApp(t)
	res, err := a.Events(context.Background(), EventsQuery{})
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if len(res.Events) != 2 {
		t.Fatalf("got %d events, want 2", len(res.Events))
	}
	if res.Events[0].ID != "museo-belenes-0" {
		t.Errorf("the museum (June) must come before the concert (December): %s first", res.Events[0].ID)
	}
}

// TestEventsWithoutDatesKeepTheDatedOnesSorted: an event the page gives no
// date cannot be ordered, so it goes after the dated ones; the dated ones
// stay ordered among themselves whatever order the page mixed them in.
func TestEventsWithoutDatesKeepTheDatedOnesSorted(t *testing.T) {
	a, _, agenda := newTestApp(t)
	base := model.Base{Source: web.SourceID, SourceURL: web.AgendaURL, RetrievedAt: time.Date(2026, 12, 11, 0, 0, 0, 0, model.Madrid())}
	withID := func(id string) model.Base { b := base; b.ID = id; return b }
	agenda.feed.Events = []model.Event{
		{Base: withID("sin-fecha-1"), Title: "Sin fecha 1", URL: "https://www.alicante.es/es/agenda/sin-fecha-1"},
		{Base: withID("cinco"), Title: "Cinco", StartsAt: fixedInstant(t, "2026-12-05T20:00:00+01:00"), URL: "https://www.alicante.es/es/agenda/cinco"},
		{Base: withID("sin-fecha-2"), Title: "Sin fecha 2", URL: "https://www.alicante.es/es/agenda/sin-fecha-2"},
		{Base: withID("uno"), Title: "Uno", StartsAt: fixedInstant(t, "2026-12-01T20:00:00+01:00"), URL: "https://www.alicante.es/es/agenda/uno"},
	}
	res, err := a.Events(context.Background(), EventsQuery{})
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	want := []string{"uno", "cinco", "sin-fecha-1", "sin-fecha-2"}
	if len(res.Events) != len(want) {
		t.Fatalf("got %d events, want %d", len(res.Events), len(want))
	}
	for i, id := range want {
		if res.Events[i].ID != id {
			t.Fatalf("order = %v, want %v", ids(res.Events), want)
		}
	}
}

// ids lists the ids of the events, for a readable failure.
func ids(events []model.Event) []string {
	out := make([]string, 0, len(events))
	for _, e := range events {
		out = append(out, e.ID)
	}
	return out
}

// TestNewsNoticeNamesTheOldestNewsOfASinglePage (SEDE-05): the portal lists
// its news in one page, so the notice says how far back it goes and never
// advises a bigger --limit.
func TestNewsNoticeNamesTheOldestNewsOfASinglePage(t *testing.T) {
	a, news, _ := newTestApp(t)
	news.feed.PagesTotal = 1
	res, err := a.News(context.Background(), NewsQuery{Grep: "parque"})
	if err != nil {
		t.Fatalf("News: %v", err)
	}
	want := "La lista de noticias no anuncia más páginas que las leídas: la noticia más antigua que publica es del 2026-12-01."
	if res.Meta.Notice == nil || *res.Meta.Notice != want {
		t.Errorf("notice = %v, want %q", res.Meta.Notice, want)
	}
	news.feed.Items = nil
	res, err = a.News(context.Background(), NewsQuery{})
	if err != nil {
		t.Fatalf("News: %v", err)
	}
	if *res.Meta.Notice != "La lista de noticias no anuncia más páginas que las leídas." {
		t.Errorf("notice without dates = %q", *res.Meta.Notice)
	}
}

// TestNewsNoticeSaysWhenTheWalkStoppedEarly: a walk cut short by a page that
// could not be read must not advise raising --limit (that is not the cure):
// the notice says the reading stopped and what the person can do.
func TestNewsNoticeSaysWhenTheWalkStoppedEarly(t *testing.T) {
	a, news, _ := newTestApp(t)
	news.feed.Truncated = true
	news.feed.PagesRead = 2
	news.feed.PagesTotal = 118
	res, err := a.News(context.Background(), NewsQuery{})
	if err != nil {
		t.Fatalf("News: %v", err)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the meta carries no notice")
	}
	notice := *res.Meta.Notice
	if strings.Contains(notice, "sube --limit") {
		t.Errorf("notice %q advises raising the limit after a failed page", notice)
	}
	if !strings.Contains(notice, "2") || !strings.Contains(notice, "118") {
		t.Errorf("notice %q must state how many pages were read of the announced ones", notice)
	}
}
