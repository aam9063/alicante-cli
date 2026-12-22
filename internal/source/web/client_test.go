package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// noWait silences the crawl delay of a multi-page walk, so a test that is not
// about the delay never waits it.
func noWait(c *Client) { c.sleep = func(time.Duration) {} }

// portalServer serves the committed captures over 127.0.0.1: the tests never
// touch the network beyond the loopback (ARRANQUE §10).
func portalServer(t *testing.T) *httptest.Server {
	t.Helper()
	listing, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "noticias.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	agenda, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "agenda.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch {
		case r.URL.Path == "/es/noticias":
			_, _ = w.Write(listing)
		case r.URL.Path == "/es/agenda":
			_, _ = w.Write(agenda)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestFetchNewsWalksTheRequestedPages: two pages asked, two pages read, one
// request each, and the walk reports the depth it reached (T5, P-06).
func TestFetchNewsWalksTheRequestedPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		slug := "primera-pagina"
		if r.URL.Query().Get("page") == "1" {
			slug = "segunda-pagina"
		}
		_, _ = w.Write(newsListing(newsRow(slug, slug), newsPager("117")))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	noWait(c)
	feed, err := c.FetchNews(context.Background(), Query{Pages: 2})
	if err != nil {
		t.Fatalf("FetchNews: %v", err)
	}
	if feed.PagesRead != 2 {
		t.Errorf("pages read = %d, want 2", feed.PagesRead)
	}
	if feed.PagesTotal != 118 {
		t.Errorf("pages total = %d, want 118", feed.PagesTotal)
	}
	if len(feed.Items) != 2 || feed.Items[0].ID != "primera-pagina" || feed.Items[1].ID != "segunda-pagina" {
		t.Errorf("items = %+v, want one per page", feed.Items)
	}
	if feed.RetrievedAt.IsZero() {
		t.Error("the feed carries no retrieved_at (P-08)")
	}
	if c.NewsSourceURL() != NewsURL {
		t.Errorf("source URL %q, want %q", c.NewsSourceURL(), NewsURL)
	}
}

// TestFetchNewsNeverRepeatsTheSinglePage (SEDE-05): the portal answers the
// same listing for every ?page=N, so a deep query reads it once.
func TestFetchNewsNeverRepeatsTheSinglePage(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "noticias.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	noWait(c)
	feed, err := c.FetchNews(context.Background(), Query{Pages: 4})
	if err != nil {
		t.Fatalf("FetchNews: %v", err)
	}
	if hits != 1 || feed.PagesRead != 1 || len(feed.Items) != 91 {
		t.Errorf("hits = %d, pages read = %d, items = %d; want 1, 1 and 91", hits, feed.PagesRead, len(feed.Items))
	}
}

// TestFetchNewsDefaultsToOnePage: no depth asked, one page read.
func TestFetchNewsDefaultsToOnePage(t *testing.T) {
	c := NewClient(portalServer(t).URL, "0.1.0")
	feed, err := c.FetchNews(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchNews: %v", err)
	}
	if feed.PagesRead != 1 || len(feed.Items) != 91 {
		t.Errorf("pages read = %d, items = %d; want 1 and 91", feed.PagesRead, len(feed.Items))
	}
}

// TestFetchNewsNeverWalksPastTheCap: asking for more pages than MaxPages
// reads MaxPages, never a crawl (P-06, T5).
func TestFetchNewsNeverWalksPastTheCap(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(newsListing(newsRow("una", "Una"), ""))
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	noWait(c)
	feed, err := c.FetchNews(context.Background(), Query{Pages: 50})
	if err != nil {
		t.Fatalf("FetchNews: %v", err)
	}
	if hits > MaxPages {
		t.Errorf("the walk hit the server %d times, past the cap of %d", hits, MaxPages)
	}
	if feed.PagesRead != 1 {
		t.Errorf("pages read = %d; a body without pager announces one page", feed.PagesRead)
	}
}

// TestFetchNewsServesTheSecondCallFromItsCache: within the TTL the same page
// is served from the in-process cache (P-06).
func TestFetchNewsServesTheSecondCallFromItsCache(t *testing.T) {
	hits := 0
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "sede", "noticias.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	for i := 0; i < 2; i++ {
		if _, err := c.FetchNews(context.Background(), Query{}); err != nil {
			t.Fatalf("FetchNews %d: %v", i, err)
		}
	}
	if hits != 1 {
		t.Errorf("the server was hit %d times; want 1 (cache)", hits)
	}
}

// TestFetchAgendaParsesTheCapture: one polite fetch of the agenda returns
// its events with their ISO dates (SPIKE-02 §7).
func TestFetchAgendaParsesTheCapture(t *testing.T) {
	c := NewClient(portalServer(t).URL, "0.1.0")
	feed, err := c.FetchAgenda(context.Background(), Query{})
	if err != nil {
		t.Fatalf("FetchAgenda: %v", err)
	}
	if len(feed.Events) == 0 {
		t.Fatal("the agenda capture holds events; the client answered none")
	}
	if feed.RetrievedAt.IsZero() {
		t.Error("the agenda carries no retrieved_at (P-08)")
	}
	if c.AgendaSourceURL() != AgendaURL {
		t.Errorf("source URL %q, want %q", c.AgendaSourceURL(), AgendaURL)
	}
}

// TestFetchNewsReportsATruncatedWalk: a page after the first that cannot be
// read keeps what is already in hand (no data is thrown away), but the feed
// says the walk stopped early instead of pretending the listing ended there.
func TestFetchNewsReportsATruncatedWalk(t *testing.T) {
	body := newsListing(newsRow("una", "Una"), newsPager("117"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "1" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	noWait(c)
	feed, err := c.FetchNews(context.Background(), Query{Pages: 2})
	if err != nil {
		t.Fatalf("FetchNews: %v", err)
	}
	if feed.PagesRead != 1 {
		t.Errorf("pages read = %d, want 1", feed.PagesRead)
	}
	if !feed.Truncated {
		t.Error("a walk that could not read a page must say it was truncated")
	}
	if len(feed.Items) != 1 {
		t.Errorf("got %d items, want the one of the page that could be read", len(feed.Items))
	}
}

// TestFetchNewsWaitsTheCrawlDelayBetweenPages: the signed legal row of
// SRC-NEWS carries the portal's `Crawl-delay: 10`, so a paginated walk waits
// between requests (P-06: one request at a time).
func TestFetchNewsWaitsTheCrawlDelayBetweenPages(t *testing.T) {
	body := newsListing(newsRow("una", "Una"), newsPager("117"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	c := NewClient(srv.URL, "0.1.0")
	var waits []time.Duration
	c.sleep = func(d time.Duration) { waits = append(waits, d) }
	if _, err := c.FetchNews(context.Background(), Query{Pages: 3}); err != nil {
		t.Fatalf("FetchNews: %v", err)
	}
	if len(waits) != 2 {
		t.Fatalf("waits = %v, want one between each pair of the three pages", waits)
	}
	for _, d := range waits {
		if d != PageDelay {
			t.Errorf("wait = %v, want the crawl delay %v", d, PageDelay)
		}
	}
	if PageDelay != 10*time.Second {
		t.Errorf("PageDelay = %v, want the 10 s of the portal's Crawl-delay", PageDelay)
	}
}
