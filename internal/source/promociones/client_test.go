package promociones

// Tests of the news client (VIV-05): one polite fetch per piece through
// internal/httpx against loopback servers that serve the committed
// captures, the 404 that means «the portal publishes nothing there», and
// the typed failures of a piece that lost its shape or a fetch the portal
// refuses. No test touches the network beyond 127.0.0.1 (ARRANQUE §10).

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// newsClient builds the client under test over the loopback server: the
// base of the server replaces the canonical origin, exactly what
// ALICANTE_BASE_URL_SRC_PROMO does for the fetch harness.
func newsClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	return NewWithClient(srv.URL, httpx.New(httpx.Options{Version: "test", TestMode: true}))
}

// captureServer serves the committed captures at the paths the portal
// serves them (NewsPaths); the handler decides per request what to answer.
func captureServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

// captureBody reads one committed capture of testdata/promociones/.
func captureBody(t *testing.T, slug string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "promociones", slug+".html"))
	if err != nil {
		t.Fatalf("reading testdata/promociones/%s.html: %v", slug, err)
	}
	return body
}

// TestFetchNewsParsesTheCapture pins the happy path: the piece fetched at
// its canonical URL (with the canonical base) parses with its title and
// its machine date.
func TestFetchNewsParsesTheCapture(t *testing.T) {
	srv := captureServer(t, func(w http.ResponseWriter, r *http.Request) {
		slug := ""
		for s, p := range NewsPaths {
			if p == r.URL.Path {
				slug = s
			}
		}
		if slug == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(captureBody(t, slug))
	})
	c := newsClient(t, srv)
	news, found, err := c.FetchNews(context.Background(), NewsURLOf("porton-entrega"))
	if err != nil || !found {
		t.Fatalf("FetchNews: %v (found %v)", err, found)
	}
	if !strings.Contains(news.Title, "El Patronato de la Vivienda da las 10 primeras llaves") {
		t.Errorf("title = %q, want the published one", news.Title)
	}
	if news.PublishedAt != "2026-04-01T09:05:35+02:00" {
		t.Errorf("published_at = %q, want the stamp the head publishes", news.PublishedAt)
	}
}

// TestFetchNewsRewritesTheCanonicalOriginWithTheBase pins the base rule:
// a client built at a local base fetches the piece at the local path, so
// the fetch harness points the source at the fixture server.
func TestFetchNewsRewritesTheCanonicalOriginWithTheBase(t *testing.T) {
	var gotPath string
	srv := captureServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(captureBody(t, "ceuta"))
	})
	c := newsClient(t, srv)
	if _, _, err := c.FetchNews(context.Background(), NewsURLOf("ceuta")); err != nil {
		t.Fatalf("FetchNews: %v", err)
	}
	if want := NewsPaths["ceuta"]; gotPath != want {
		t.Errorf("the fetch went to %q, want the published path %q", gotPath, want)
	}
}

// TestFetchNewsAnswersNotFoundWhenThePortalDropsThePiece pins the 404
// branch: found=false and no error — the source publishes nothing there,
// which is data for the vigilance and never a failure.
func TestFetchNewsAnswersNotFoundWhenThePortalDropsThePiece(t *testing.T) {
	srv := captureServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	c := newsClient(t, srv)
	_, found, err := c.FetchNews(context.Background(), NewsURLOf("ceuta"))
	if err != nil {
		t.Fatalf("FetchNews on a dropped piece: %v, want found=false and no error", err)
	}
	if found {
		t.Error("found = true, want false: the portal publishes nothing there")
	}
}

// TestFetchNewsChangedWhenThePieceLosesItsShape pins the changed branch:
// a body that lost a part its capture documents travels as the source's
// own source_changed failure, never as a shorter answer.
func TestFetchNewsChangedWhenThePieceLosesItsShape(t *testing.T) {
	srv := captureServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(strings.Replace(string(captureBody(t, "ceuta")), "node-type-noticias", "node-type-tramites", 1)))
	})
	c := newsClient(t, srv)
	_, _, err := c.FetchNews(context.Background(), NewsURLOf("ceuta"))
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error = %v, want source_changed", err)
	}
}

// TestFetchNewsClassifiesTheRefusedFetch pins the refused branch: a fetch
// the portal blocks (HTTP 403) travels as the typed blocked failure with
// its Spanish sentence, never as silence.
func TestFetchNewsClassifiesTheRefusedFetch(t *testing.T) {
	srv := captureServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	})
	c := newsClient(t, srv)
	_, _, err := c.FetchNews(context.Background(), NewsURLOf("ceuta"))
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeBlocked {
		t.Fatalf("error = %v, want blocked", err)
	}
	if !strings.Contains(e.Message, "bloqueó") {
		t.Errorf("message = %q, want the Spanish sentence of the block", e.Message)
	}
}

// TestNewsURLBareBase pins the URL mapping: with the canonical base the
// evidence URL travels unchanged, and a URL outside the canonical origin
// is never rewritten.
func TestNewsURLBareBase(t *testing.T) {
	c := NewClient("", "test")
	if got := c.newsURLOf(NewsURLOf("ceuta")); got != NewsURLOf("ceuta") {
		t.Errorf("canonical base rewrote %q", got)
	}
	other := "https://example.invalid/es/noticias/x"
	if got := c.newsURLOf(other); got != other {
		t.Errorf("a foreign URL was rewritten to %q", got)
	}
}

// TestNewsTTLIsTheDailyWindow pins the cache window: one day, the cadence
// the `housing-promo` vigilance runs at.
func TestNewsTTLIsTheDailyWindow(t *testing.T) {
	if NewsTTL != 24*time.Hour {
		t.Errorf("NewsTTL = %s, want 24h", NewsTTL)
	}
}
