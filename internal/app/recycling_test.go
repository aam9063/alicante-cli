package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/eco"
)

// ecoStub is a fixed answer of the ecoparque page, with the facts of the
// committed capture, so the use case tests never touch the network.
type ecoStub struct {
	page eco.Page
	err  error
	got  eco.Query
}

func (s *ecoStub) Fetch(_ context.Context, q eco.Query) (eco.Page, error) {
	s.got = q
	if s.err != nil {
		return eco.Page{}, s.err
	}
	return s.page, nil
}

// ecoMadrid builds a Madrid time without depending on the machine zone.
func ecoMadrid(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, time.FixedZone("CET", 3600))
}

// sampleEcoPage mirrors the capture: two ecoparque locations, one schedule
// sentence, the two waste lists, the published ecopunto link and the
// updated stamp.
func sampleEcoPage() eco.Page {
	updated := ecoMadrid(2025, time.December, 10)
	hours := "de lunes a viernes, de 09:00 a 20:00 horas, y sábados de 09:00 a 14:00 horas"
	nonHazardous := []string{"Cartón.", "Plásticos.", "Madera.", "Colchones.", "Voluminosos."}
	hazardous := []string{"Aceite motor.", "Pilas botón.", "Pinturas y barnices."}
	return eco.Page{
		Parks: []eco.Park{
			{Location: "Avenida de Elche Nº161", Hours: hours, NonHazardous: nonHazardous, Hazardous: hazardous},
			{Location: "calle Barítono Paco Latorre, frente al campo municipal 'Antonio Solana'", Hours: hours, NonHazardous: nonHazardous, Hazardous: hazardous},
		},
		EcopointURL: "https://tuhacesalicante.com/quienes-somos/ecopunto/",
		UpdatedAt:   &updated,
		RetrievedAt: ecoMadrid(2026, time.December, 13),
	}
}

// newEcoStubApp builds an App whose eco source is the stub, with a fixed
// clock so the freshness age is observable.
func newEcoStubApp(t *testing.T, s *ecoStub, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithEcoSource(s),
	)
}

// TestRecyclingServesParksEnseresAndMeta: the use case hands over the two
// published ecoparque locations verbatim (P-04), the enseres handoff, and
// the meta block with source, freshness and notice (P-05, P-08).
func TestRecyclingServesParksEnseresAndMeta(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	app := newEcoStubApp(t, s, ecoMadrid(2026, time.December, 13).Add(2*time.Minute))

	res, err := app.Recycling(context.Background(), RecyclingQuery{})
	if err != nil {
		t.Fatalf("Recycling: %v", err)
	}
	if len(res.Parks) != 2 {
		t.Fatalf("got %d parks, want 2", len(res.Parks))
	}
	if res.Parks[0].Location != "Avenida de Elche Nº161" {
		t.Errorf("first location %q, want the published one verbatim", res.Parks[0].Location)
	}
	if res.Parks[0].Kind != "ecoparque" {
		t.Errorf("first item kind %q, want ecoparque", res.Parks[0].Kind)
	}
	wantHours := "de lunes a viernes, de 09:00 a 20:00 horas, y sábados de 09:00 a 14:00 horas"
	for i, p := range res.Parks {
		if p.Hours != wantHours {
			t.Errorf("park %d hours %q, want the published sentence verbatim", i, p.Hours)
		}
		if len(p.AcceptedNonHazardous) == 0 || len(p.AcceptedHazardous) == 0 {
			t.Errorf("park %d lost a waste list", i)
		}
		if p.Source != eco.SourceID || p.SourceURL != eco.PageURL {
			t.Errorf("park %d carries source %q / %q, want the page identity", i, p.Source, p.SourceURL)
		}
	}
	if res.Parks[0].ID == res.Parks[1].ID {
		t.Error("the two locations share one identifier")
	}

	// The enseres handoff is served with the official channels, and no
	// request is ever sent (S5).
	if res.Enseres.Kind != "enseres" {
		t.Errorf("enseres kind %q, want enseres", res.Enseres.Kind)
	}
	if !res.Enseres.Handoff.Required {
		t.Error("the enseres handoff must be required: the request is the person's")
	}
	if !strings.Contains(res.Enseres.Handoff.Instructions, enseresPhone) {
		t.Errorf("the handoff instructions do not carry the official service phone: %q", res.Enseres.Handoff.Instructions)
	}

	if res.Meta.Source != eco.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, eco.SourceID)
	}
	if res.Meta.SourceURL != eco.PageURL {
		t.Errorf("meta source_url %q, want %q", res.Meta.SourceURL, eco.PageURL)
	}
	if want := ecoMadrid(2026, time.December, 13).Format(time.RFC3339); res.Meta.RetrievedAt != want {
		t.Errorf("meta retrieved_at %q, want %q", res.Meta.RetrievedAt, want)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 120 {
		t.Errorf("meta age %v, want 120", res.Meta.AgeSeconds)
	}
	if res.Meta.PublishedAt == nil || *res.Meta.PublishedAt != ecoMadrid(2025, time.December, 10).Format(time.RFC3339) {
		t.Errorf("meta published_at %v, want the page's own updated stamp", res.Meta.PublishedAt)
	}
	if res.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("meta attribution %q, want Ayuntamiento de Alicante (P-05)", res.Meta.Attribution)
	}
}

// TestRecyclingNoticeNamesTheEcopointCause: the notice carries the cause
// and the link, and invents no day and no hour (S4).
func TestRecyclingNoticeNamesTheEcopointCause(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	app := newEcoStubApp(t, s, ecoMadrid(2026, time.December, 13))
	res, err := app.Recycling(context.Background(), RecyclingQuery{})
	if err != nil {
		t.Fatalf("Recycling: %v", err)
	}
	notice := ""
	if res.Meta.Notice != nil {
		notice = *res.Meta.Notice
	}
	if notice == "" {
		t.Fatal("the notice is empty: the ecopoint absence must be said, S4")
	}
	for _, want := range []string{"PDF", "imagen", "https://tuhacesalicante.com/quienes-somos/ecopunto/"} {
		if !strings.Contains(notice, want) {
			t.Errorf("notice %q does not name %q", notice, want)
		}
	}
	if strings.Contains(notice, "mañana") || strings.Contains(notice, "09:00") {
		t.Errorf("notice %q serves a schedule for the ecopuntos that nobody published", notice)
	}
}

// TestRecyclingPolicyFlagsReachTheSource: --refresh and --offline travel to
// the fetch layer (§5.2).
func TestRecyclingPolicyFlagsReachTheSource(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	app := newEcoStubApp(t, s, ecoMadrid(2026, time.December, 13))
	if _, err := app.Recycling(context.Background(), RecyclingQuery{Refresh: true, Offline: true}); err != nil {
		t.Fatalf("Recycling: %v", err)
	}
	if !s.got.Refresh || !s.got.Offline {
		t.Errorf("query %v did not carry --refresh and --offline", s.got)
	}
}

// TestRecyclingGrepIsPlainText: --grep is a plain-text contains over the
// location, the hours and the published waste items, never a regex (§5.2).
func TestRecyclingGrepIsPlainText(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	app := newEcoStubApp(t, s, ecoMadrid(2026, time.December, 13))

	res, err := app.Recycling(context.Background(), RecyclingQuery{Grep: "ELCHE"})
	if err != nil {
		t.Fatalf("grep location: %v", err)
	}
	if len(res.Parks) != 1 || res.Parks[0].Location != "Avenida de Elche Nº161" {
		t.Errorf("grep over the location got %v, want the Elche park only", res.Parks)
	}

	res, err = app.Recycling(context.Background(), RecyclingQuery{Grep: "colchones"})
	if err != nil {
		t.Fatalf("grep waste: %v", err)
	}
	if len(res.Parks) != 2 {
		t.Errorf("grep over a waste item got %d parks, want both (the list is shared)", len(res.Parks))
	}

	res, err = app.Recycling(context.Background(), RecyclingQuery{Grep: "e.*e"})
	if err != nil {
		t.Fatalf("grep regex-like: %v", err)
	}
	if len(res.Parks) != 0 {
		t.Errorf("grep behaved as a regex: got %d parks, want 0", len(res.Parks))
	}
}

// TestRecyclingGrepNoHitsIsNotAnError: an empty result after filtering is a
// success with its meta, never an error (§6.1).
func TestRecyclingGrepNoHitsIsNotAnError(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	app := newEcoStubApp(t, s, ecoMadrid(2026, time.December, 13))
	res, err := app.Recycling(context.Background(), RecyclingQuery{Grep: "sin-coincidencia"})
	if err != nil {
		t.Fatalf("a --grep without hits must not fail: %v", err)
	}
	if len(res.Parks) != 0 {
		t.Errorf("got %d parks, want 0", len(res.Parks))
	}
	if res.Enseres.Kind != "enseres" {
		t.Error("the enseres handoff disappeared with the filter")
	}
}

// TestRecyclingLimit: --limit caps the parks after filtering; zero (the
// default) means no cap.
func TestRecyclingLimit(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	app := newEcoStubApp(t, s, ecoMadrid(2026, time.December, 13))
	res, err := app.Recycling(context.Background(), RecyclingQuery{Limit: 1})
	if err != nil {
		t.Fatalf("limit: %v", err)
	}
	if len(res.Parks) != 1 {
		t.Fatalf("limit 1 got %d parks, want 1", len(res.Parks))
	}
	res, err = app.Recycling(context.Background(), RecyclingQuery{})
	if err != nil {
		t.Fatalf("no limit: %v", err)
	}
	if len(res.Parks) != 2 {
		t.Fatalf("no limit got %d parks, want 2", len(res.Parks))
	}
	if _, err := app.Recycling(context.Background(), RecyclingQuery{Limit: -1}); !errors.As(err, new(*errs.Error)) {
		t.Fatalf("a negative --limit is a usage error, got %v", err)
	}
}

// TestRecyclingEnseresIsAHandoffNeverASend: the handoff object carries the
// official channels as data; nothing in the answer is an action (S5, P-03).
func TestRecyclingEnseresIsAHandoffNeverASend(t *testing.T) {
	s := &ecoStub{page: sampleEcoPage()}
	app := newEcoStubApp(t, s, ecoMadrid(2026, time.December, 13))
	res, err := app.Recycling(context.Background(), RecyclingQuery{})
	if err != nil {
		t.Fatalf("Recycling: %v", err)
	}
	b, err := json.Marshal(res.Enseres)
	if err != nil {
		t.Fatalf("marshal enseres: %v", err)
	}
	for _, forbidden := range []string{"post", "submit", "enviado"} {
		if strings.Contains(strings.ToLower(string(b)), "\""+forbidden) {
			t.Errorf("the enseres handoff carries an action field %q (P-03): %s", forbidden, b)
		}
	}
	if res.Enseres.Handoff.ClaveStatus != output.ClaveUnknown && res.Enseres.Handoff.ClaveStatus != "" {
		t.Errorf("clave_status %q: this handoff never consults Cl@ve", res.Enseres.Handoff.ClaveStatus)
	}
}

// TestRecyclingLimitOnlyTruncatesWhenItCuts pins review JD-A-003: the notice
// says the list was cut only when there were more published locations than
// the ones served.
func TestRecyclingLimitOnlyTruncatesWhenItCuts(t *testing.T) {
	src := &ecoStub{page: sampleEcoPage()}
	if len(src.page.Parks) != 2 {
		t.Fatalf("the fixture carries %d parks, want 2", len(src.page.Parks))
	}
	a := New("0.1-test", WithEcoSource(src))

	res, err := a.Recycling(context.Background(), RecyclingQuery{Limit: 2})
	if err != nil {
		t.Fatalf("Recycling with the exact limit: %v", err)
	}
	if res.Meta.Notice != nil && strings.Contains(*res.Meta.Notice, "cortó la lista") {
		t.Errorf("notice %q says it cut the list with nothing left over", *res.Meta.Notice)
	}

	res, err = a.Recycling(context.Background(), RecyclingQuery{Limit: 1})
	if err != nil {
		t.Fatalf("Recycling with a smaller limit: %v", err)
	}
	if len(res.Parks) != 1 {
		t.Errorf("parks = %d, want 1", len(res.Parks))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "cortó la lista") {
		t.Errorf("notice %v does not say the list was cut", res.Meta.Notice)
	}
}
