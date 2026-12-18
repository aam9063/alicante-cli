package cita

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// fixtureServer serves the committed captures of SPIKE-01 on their own
// paths over 127.0.0.1: no PR test touches the network (AGENTS.md §10). The
// availability endpoint answers the empty-day capture for 2026-12-11 and the
// eight times the spike observed live for 2026-12-10.
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(name string) []byte {
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "cita", name))
		if err != nil {
			t.Fatalf("reading the capture %s: %v", name, err)
		}
		return body
	}
	slotsDay := []byte(`["09:00:00","11:15:00","11:30:00","11:45:00","12:00:00","12:15:00","12:30:00","12:45:00"]`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/servicio":
			_, _ = w.Write(read("servicio.json"))
		case r.URL.Path == "/cola" && r.URL.Query().Get("idServicio") == "R":
			_, _ = w.Write(read("cola.json"))
		case r.URL.Path == "/cola" && r.URL.Query().Get("idServicio") == "Y":
			_, _ = w.Write(read("cola-Y.json"))
		case r.URL.Path == "/cola":
			_, _ = w.Write([]byte(`[]`))
		case r.URL.Path == "/citas-disponibles":
			if r.URL.Query().Get("fecha") == "2026-12-11" {
				_, _ = w.Write(read("citas-disponibles-2026-12-11.json"))
				return
			}
			_, _ = w.Write(slotsDay)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// newTestClient builds the real client against the loopback fixture server
// (T2): the same code path the binary runs, minus the network.
func newTestClient(t *testing.T, base string) *Client {
	t.Helper()
	hc := httpx.New(httpx.Options{Version: "test", Cache: httpx.NewCache(nil)})
	return NewWithClient(base, hc)
}

// TestClientAreasFetchesAndParses: the client reads /servicio over HTTP,
// keeps its canonical source URL for attribution (P-05) and carries the
// freshness data the meta block needs (P-08).
func TestClientAreasFetchesAndParses(t *testing.T) {
	c := newTestClient(t, fixtureServer(t).URL)
	list, err := c.Areas(context.Background(), Query{})
	if err != nil {
		t.Fatalf("Areas: %v", err)
	}
	if len(list.Areas) != 4 {
		t.Fatalf("Areas gave %d áreas, want the 4 of the capture", len(list.Areas))
	}
	if list.RetrievedAt.IsZero() {
		t.Error("Areas left retrieved_at empty (P-08)")
	}
	if c.SourceURL() != apiURL {
		t.Errorf("SourceURL %q, want the canonical API base even under a loopback base (P-05)", c.SourceURL())
	}
}

// TestClientGestionesFetchesAndParses.
func TestClientGestionesFetchesAndParses(t *testing.T) {
	c := newTestClient(t, fixtureServer(t).URL)
	list, err := c.Gestiones(context.Background(), "R", Query{})
	if err != nil {
		t.Fatalf("Gestiones: %v", err)
	}
	if len(list.Gestiones) != 1 || list.Gestiones[0].QueueID != "A" {
		t.Fatalf("Gestiones(R) = %+v, want the single gestión A of the capture", list.Gestiones)
	}
}

// TestClientGestionesOfEmptyAreaIsNotAnError: Deportes answers [] today
// (SPIKE-01 §3.2): an área without gestiones is data, never a failure.
func TestClientGestionesOfEmptyAreaIsNotAnError(t *testing.T) {
	c := newTestClient(t, fixtureServer(t).URL)
	list, err := c.Gestiones(context.Background(), "D", Query{})
	if err != nil {
		t.Fatalf("Gestiones(D): %v", err)
	}
	if len(list.Gestiones) != 0 {
		t.Fatalf("Gestiones(D) gave %d gestiones, want none", len(list.Gestiones))
	}
}

// TestClientSlotsEmptyDayIsNotAnError is the T5 rule through the HTTP path:
// the empty day answers 200 with [] and the client returns zero slots and a
// nil error, never a failure.
func TestClientSlotsEmptyDayIsNotAnError(t *testing.T) {
	c := newTestClient(t, fixtureServer(t).URL)
	date, _ := model.ParseDate("2026-12-11")
	list, err := c.Slots(context.Background(), "R", "A", date, Query{})
	if err != nil {
		t.Fatalf("Slots of an empty day: %v", err)
	}
	if len(list.Slots) != 0 {
		t.Fatalf("Slots gave %d slots, want none", len(list.Slots))
	}
	if list.RetrievedAt.IsZero() {
		t.Error("Slots left retrieved_at empty (P-08)")
	}
}

// TestClientSlotsFetchesAndParses.
func TestClientSlotsFetchesAndParses(t *testing.T) {
	c := newTestClient(t, fixtureServer(t).URL)
	date, _ := model.ParseDate("2026-12-10")
	list, err := c.Slots(context.Background(), "R", "A", date, Query{})
	if err != nil {
		t.Fatalf("Slots: %v", err)
	}
	if len(list.Slots) != 8 {
		t.Fatalf("Slots gave %d slots, want 8", len(list.Slots))
	}
}

// TestClientNon2xxIsSourceChanged: a URL the spike documented that now
// answers 404 means the web changed; the client says source_changed (exit
// 7), never guesses (§0 of AGENTS.md).
func TestClientNon2xxIsSourceChanged(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL)
	_, err := c.Areas(context.Background(), Query{})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("Areas on a 404: %v, want source_changed", err)
	}
}

// TestClientAllowlistRefusesOtherHosts: every request of the source carries
// the allowlist of its own base, so a redirect hop to any other host is
// refused before a socket is opened (L3, the rule the tramites source
// generalized). The refusal needs no real target: the allowlist stops the
// hop before it dials.
func TestClientAllowlistRefusesOtherHosts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://citaprevia.alicante.es/citaprevia/api/servicio", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	// The base is a loopback host the request never leaves: the redirect to
	// citaprevia.alicante.es is the hop the allowlist must refuse.
	c := newTestClient(t, srv.URL)
	_, err := c.Areas(context.Background(), Query{})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeOutsideSede {
		t.Fatalf("Areas with a redirect out of the base: %v, want outside_sede", err)
	}
}

// TestNewClientDefaults: the canonical base and source identity.
func TestNewClientDefaults(t *testing.T) {
	c := NewClient("", "0.1.0")
	if c.base != apiURL {
		t.Errorf("default base %q, want %q", c.base, apiURL)
	}
	if c.SourceURL() != apiURL {
		t.Errorf("SourceURL %q", c.SourceURL())
	}
}
