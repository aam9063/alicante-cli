package app

// Tests of the `sports calendar` use case (DEP-01) against the committed
// captures of testdata/dep-web served on loopback.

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

// calendarTestApp points the dep-web source at the two calendar captures.
func calendarTestApp(t *testing.T) *App {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-web", file))
			if err != nil {
				t.Fatalf("reading the committed capture %s: %v", file, err)
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas", serve("actividades-deportivas.html"))
	mux.HandleFunc("/es/tramites/deportes", serve("tramites-deportes.html"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return New("test")
}

// TestSportsCalendarMergesTheTwoPages: the timeline carries the season
// windows and the trámite deadlines, sorted by date, each with its link.
func TestSportsCalendarMergesTheTwoPages(t *testing.T) {
	a := calendarTestApp(t)
	res, err := a.SportsCalendar(context.Background(), SportsCalendarQuery{Season: "2026-2027"})
	if err != nil {
		t.Fatalf("SportsCalendar: %v", err)
	}
	if len(res.Entries) < 6 {
		t.Fatalf("entries = %d, want the windows and the trámites", len(res.Entries))
	}
	kinds := map[string]bool{}
	for i, e := range res.Entries {
		kinds[e.Kind] = true
		if e.URL == "" {
			t.Errorf("entry %d carries no link", i)
		}
		if i > 0 && res.Entries[i-1].From != nil && e.From != nil && *e.From < *res.Entries[i-1].From {
			t.Errorf("entries out of order at %d: %s after %s", i, *e.From, *res.Entries[i-1].From)
		}
	}
	for _, want := range []string{"preinscripcion", "sorteo", "pago", "vacantes", "tramite"} {
		if !kinds[want] {
			t.Errorf("the timeline misses %q", want)
		}
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "tramites/deportes") {
		t.Errorf("meta.notice = %v, want the two source pages", res.Meta.Notice)
	}
}

// TestSportsCalendarAudienceAndSeasonFilters: --for and --season narrow the
// timeline the way the pages name the audience and the years.
func TestSportsCalendarAudienceAndSeasonFilters(t *testing.T) {
	a := calendarTestApp(t)
	res, err := a.SportsCalendar(context.Background(), SportsCalendarQuery{For: "menores"})
	if err != nil {
		t.Fatalf("SportsCalendar(for menores): %v", err)
	}
	if len(res.Entries) == 0 {
		t.Fatal("--for menores answered nothing")
	}
	for _, e := range res.Entries {
		if len(e.For) == 0 {
			continue // the source names no audience: the entry is for everyone
		}
		found := false
		for _, who := range e.For {
			if who == "menores" {
				found = true
			}
		}
		if !found {
			t.Errorf("entry %q is not for minors: %v", e.Title, e.For)
		}
	}
	if _, err := a.SportsCalendar(context.Background(), SportsCalendarQuery{For: "mayores"}); err == nil {
		t.Fatal("an unknown audience answered success")
	} else {
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeUsage {
			t.Fatalf("error %v, want a usage error", err)
		}
	}
}

// TestSportsCalendarUnclassifiedEntriesAreForEveryone: an entry whose
// source names no audience passes every --for and is not labelled
// «personas»; a malformed --season is a usage error, not an empty answer.
func TestSportsCalendarUnclassifiedEntriesAreForEveryone(t *testing.T) {
	a := calendarTestApp(t)
	res, err := a.SportsCalendar(context.Background(), SportsCalendarQuery{For: "entidades"})
	if err != nil {
		t.Fatalf("SportsCalendar(for entidades): %v", err)
	}
	foundCampus, foundNothing := false, false
	for _, e := range res.Entries {
		if len(e.For) == 0 {
			foundNothing = true
		}
		if strings.Contains(e.Title, "campus deportivos") {
			foundCampus = true
		}
	}
	if !foundNothing || !foundCampus {
		t.Errorf("--for entidades (%d entries): unclassified=%v campus=%v, want the entries the source does not classify to pass", len(res.Entries), foundNothing, foundCampus)
	}
	if _, err := a.SportsCalendar(context.Background(), SportsCalendarQuery{Season: "2027"}); err == nil {
		t.Fatal("a malformed --season answered success")
	} else {
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeUsage {
			t.Fatalf("error %v, want a usage error", err)
		}
	}
}

// TestSportsCalendarUndatedEntriesGoLast: the sort key puts the entries the
// source leaves without a date at the end.
func TestSportsCalendarUndatedEntriesGoLast(t *testing.T) {
	day := "2026-09-21"
	entries := []SportsCalendarEntry{
		{Title: "sin fecha", From: nil, To: nil},
		{Title: "con fecha", From: &day, To: &day},
	}
	sportsCalendarOrder(entries)
	if entries[0].Title != "con fecha" || entries[1].Title != "sin fecha" {
		t.Errorf("order = %s, %s; want the dated one first", entries[0].Title, entries[1].Title)
	}
}
