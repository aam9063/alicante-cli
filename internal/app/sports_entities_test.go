package app

// Tests of the `sports entities` use case (DEP-06) against the committed
// captures served on loopback.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// entitiesTestApp serves the listing, the bases PDF and the hub.
func entitiesTestApp(t *testing.T) *App {
	t.Helper()
	mux := http.NewServeMux()
	file := func(dir, name, ct string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", dir, name))
			if err != nil {
				t.Fatalf("reading %s/%s: %v", dir, name, err)
			}
			w.Header().Set("Content-Type", ct)
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/tramites/deportes", file("dep-web", "tramites-deportes.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/es/contenidos/subvenciones-ambito-del-deporte", file("dep-ent", "subvenciones-hub.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/sites/default/files/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf", file("dep-ent", "bases-reservas-2026-2027.pdf", "application/pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return New("test")
}

// TestSportsEntitiesClassifiesTheRows: the four sections come from the
// titles, the campus row is not a reservation, the bases and the hub come
// with their documents, and the 2025-2026 rows keep their links.
func TestSportsEntitiesClassifiesTheRows(t *testing.T) {
	a := entitiesTestApp(t)
	res, err := a.SportsEntities(context.Background(), SportsEntitiesQuery{})
	if err != nil {
		t.Fatalf("SportsEntities: %v", err)
	}
	bySection := map[string][]SportsEntityEntry{}
	for _, e := range res.Item.Entries {
		bySection[e.Section] = append(bySection[e.Section], e)
		if e.URL == "" {
			t.Errorf("entry %q without link", e.Title)
		}
	}
	if len(bySection["campus"]) != 1 {
		t.Errorf("campus entries = %d, want the campus row (not a reservation)", len(bySection["campus"]))
	}
	if len(bySection["events"]) != 1 {
		t.Errorf("events entries = %d, want the event row (it publishes no plazo)", len(bySection["events"]))
	}
	if len(bySection["grants"]) != 9 {
		t.Errorf("grants entries = %d, want the nine subsidy rows", len(bySection["grants"]))
	}
	if len(bySection["reservations"]) < 4 {
		t.Errorf("reservations entries = %d, want the season reservation rows", len(bySection["reservations"]))
	}
	if res.Item.Bases == nil || res.Item.Bases.Season == nil || *res.Item.Bases.Season != "2026/2027" {
		t.Errorf("bases = %+v, want the 2026/2027 cover", res.Item.Bases)
	}
	if res.Item.Hub == nil || len(res.Item.Hub.Grants) != 9 {
		t.Errorf("hub = %+v, want the nine lines", res.Item.Hub)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "handoff") {
		t.Errorf("meta.notice = %v, want the handoff note", res.Meta.Notice)
	}
}

// TestSportsEntitiesSectionKeepsItsDocument: a section carries its entries
// and only the document that belongs to it; an unknown section is a usage
// error naming the four.
func TestSportsEntitiesSectionKeepsItsDocument(t *testing.T) {
	a := entitiesTestApp(t)
	res, err := a.SportsEntities(context.Background(), SportsEntitiesQuery{Section: "reservations"})
	if err != nil {
		t.Fatalf("SportsEntities(reservations): %v", err)
	}
	if res.Item.Bases == nil {
		t.Error("reservations served no bases")
	}
	if res.Item.Hub != nil {
		t.Error("reservations served the hub of subsidies")
	}
	for _, e := range res.Item.Entries {
		if e.Section != "reservations" {
			t.Errorf("a %q entry answered the reservations section", e.Section)
		}
	}
	if _, err := a.SportsEntities(context.Background(), SportsEntitiesQuery{Section: "otra"}); err == nil {
		t.Fatal("an unknown section answered success")
	} else {
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeUsage {
			t.Fatalf("error %v, want a usage error", err)
		}
	}
}
