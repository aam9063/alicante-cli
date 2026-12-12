package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/source/playas"
)

// stubPlayas is a fixed answer of the beach platform, built the way the
// capture proves the source builds them, so the use-case tests never touch
// the network.
type stubPlayas struct {
	feed playas.Feed
	err  error
	got  playas.Query
}

func (s *stubPlayas) Fetch(_ context.Context, q playas.Query) (playas.Feed, error) {
	s.got = q
	if s.err != nil {
		return playas.Feed{}, s.err
	}
	return s.feed, nil
}

// beachesRetrieved is the fetch moment of the stub feed; the clock is fixed
// a minute later, so the age of the meta is one minute (P-08).
var beachesRetrieved = time.Date(2026, 12, 12, 22, 40, 0, 0, time.FixedZone("CET", 3600))

// newBeachesTestApp builds an app with the stub source and a fixed clock.
func newBeachesTestApp(src *stubPlayas) *App {
	return New("0.1-test", WithPlayasSource(src), WithClock(func() time.Time { return beachesRetrieved.Add(time.Minute) }))
}

// beachStateWith builds a state the way the capture shapes it, with the
// fields asked published and the rest null (P-04).
func beachStateWith(published time.Time, flag *string, ph *float64) *playas.State {
	return &playas.State{
		PublishedAt: &published,
		Flag:        flag,
		Quality:     strPtrApp("Agua excelente"),
		TempMax:     floatPtrApp(17),
		PH:          ph,
	}
}

func strPtrApp(s string) *string     { return &s }
func floatPtrApp(v float64) *float64 { return &v }

// samplePlayasFeed builds the feed of the capture shape: two beaches with
// the out-of-season state the 2026-12-12 capture proves (flag null, pH null,
// quality published) and one in-season synthetic state the flag mapping
// documents (ICON_BANYO: 1 verde), so the notice counts only what the
// platform really does not publish.
func samplePlayasFeed() playas.Feed {
	published := beachesRetrieved
	beaches := []playas.Beach{
		{ID: "39", Name: "Playa de San Juan", BlueFlag: true, State: beachStateWith(published, nil, nil)},
		{ID: "35", Name: "Playa del Postiguet", BlueFlag: true, State: beachStateWith(published, strPtrApp("verde"), floatPtrApp(8.1))},
		{ID: "146", Name: "Parque La Marjal", BlueFlag: false, State: beachStateWith(published, nil, nil)},
	}
	// The real client stamps the base fields of every beach (AGENTS §4);
	// the stub stamps them the same way, so the use case sees what it sees
	// in production.
	for i := range beaches {
		beaches[i].Source = playas.SourceID
		beaches[i].SourceURL = playas.ServiceURL
		beaches[i].RetrievedAt = beachesRetrieved
	}
	return playas.Feed{
		Beaches:     beaches,
		Publication: &published,
		RetrievedAt: beachesRetrieved,
	}
}

// TestBeachesMapsTheSourceOntoTheAnswer: the entity the answer serves is a
// field-for-field copy of what the source read (P-04), with the meta naming
// the platform and its concession holder (S7).
func TestBeachesMapsTheSourceOntoTheAnswer(t *testing.T) {
	src := &stubPlayas{feed: samplePlayasFeed()}
	res, err := newBeachesTestApp(src).Beaches(context.Background(), BeachesQuery{})
	if err != nil {
		t.Fatalf("Beaches: %v", err)
	}
	if len(res.Beaches) != 3 {
		t.Fatalf("got %d beaches, want 3", len(res.Beaches))
	}
	sanJuan := res.Beaches[0]
	if sanJuan.ID != "39" || sanJuan.Name != "Playa de San Juan" || !sanJuan.BlueFlag {
		t.Errorf("identity fields are not what the source publishes: %+v", sanJuan)
	}
	if sanJuan.Source != "SRC-PLAYAS" {
		t.Errorf("source %q, want SRC-PLAYAS", sanJuan.Source)
	}
	if sanJuan.SourceURL != "https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES" {
		t.Errorf("source_url %q, want the service URL (S7)", sanJuan.SourceURL)
	}
	if sanJuan.Flag != nil {
		t.Errorf("flag %q, want null: the capture is out of season (S5)", *sanJuan.Flag)
	}
	if sanJuan.PublishedAt == nil || *sanJuan.PublishedAt != "2026-12-12T22:40:00+01:00" {
		t.Errorf("published_at %v, want the FechaRegistro the source stamps (P-08)", sanJuan.PublishedAt)
	}
	postiguet := res.Beaches[1]
	if postiguet.Flag == nil || *postiguet.Flag != "verde" {
		t.Errorf("flag %v, want the mapped ICON_BANYO colour", postiguet.Flag)
	}
	if postiguet.PH == nil || *postiguet.PH != 8.1 {
		t.Errorf("pH %v, want the published value", postiguet.PH)
	}
	if res.Meta.Source != "SRC-PLAYAS" {
		t.Errorf("meta source %q, want SRC-PLAYAS", res.Meta.Source)
	}
	if !strings.Contains(res.Meta.Attribution, "idrometeo.es") || !strings.Contains(res.Meta.Attribution, "concesionaria") {
		t.Errorf("attribution %q does not name the platform and its concession holder (S7)", res.Meta.Attribution)
	}
	if res.Meta.Stale {
		t.Error("a fresh read must not be stale")
	}
}

// TestBeachesNoticeSaysWhatTheSourceDoesNotPublish (S5): when the flag, the
// occupancy or the pH do not come published, the notice says it with the
// publication date the source does bring (FechaRegistro); a beach whose
// fields the platform publishes is not counted.
func TestBeachesNoticeSaysWhatTheSourceDoesNotPublish(t *testing.T) {
	src := &stubPlayas{feed: samplePlayasFeed()}
	res, err := newBeachesTestApp(src).Beaches(context.Background(), BeachesQuery{})
	if err != nil {
		t.Fatalf("Beaches: %v", err)
	}
	notice := res.Meta.Notice
	if notice == nil {
		t.Fatal("the answer carries no notice")
	}
	if !strings.Contains(*notice, "bandera de baño") {
		t.Errorf("notice %q does not say the flag is not published", *notice)
	}
	if !strings.Contains(*notice, "ocupación") {
		t.Errorf("notice %q does not say the occupancy is not published", *notice)
	}
	if !strings.Contains(*notice, "pH") {
		t.Errorf("notice %q does not say the pH is not published", *notice)
	}
	if !strings.Contains(*notice, "2026-12-12") {
		t.Errorf("notice %q does not carry the publication date the source brings (FechaRegistro)", *notice)
	}
	// Two of the three sample beaches miss the flag and the pH; the
	// Postiguet publishes both, so the counts must say two, not three.
	if !strings.Contains(*notice, "2 ") {
		t.Errorf("notice %q does not count only the beaches without data", *notice)
	}
}

// TestBeachesGrepFiltersByPlainName: --grep is a plain-text filter over the
// name, case-insensitive, never a regex (§5.2); a filter with no match is a
// success with its meta, never an error (S7 of the charter rows).
func TestBeachesGrepFiltersByPlainName(t *testing.T) {
	src := &stubPlayas{feed: samplePlayasFeed()}
	res, err := newBeachesTestApp(src).Beaches(context.Background(), BeachesQuery{Grep: "san juan"})
	if err != nil {
		t.Fatalf("Beaches: %v", err)
	}
	if len(res.Beaches) != 1 || res.Beaches[0].Name != "Playa de San Juan" {
		t.Fatalf("grep served %+v, want only San Juan", res.Beaches)
	}
	res, err = newBeachesTestApp(src).Beaches(context.Background(), BeachesQuery{Grep: "no existe"})
	if err != nil {
		t.Fatalf("Beaches with an empty result: %v", err)
	}
	if len(res.Beaches) != 0 {
		t.Errorf("an empty result after filtering must stay empty, got %d", len(res.Beaches))
	}
	if res.Meta.Notice == nil {
		t.Error("the empty answer keeps its meta and its notice")
	}
}

// TestBeachesLimitCapsTheServedBeaches: --limit caps the answer and the
// notice says the cap was reached; a negative --limit is a usage error.
func TestBeachesLimitCapsTheServedBeaches(t *testing.T) {
	src := &stubPlayas{feed: samplePlayasFeed()}
	res, err := newBeachesTestApp(src).Beaches(context.Background(), BeachesQuery{Limit: 1})
	if err != nil {
		t.Fatalf("Beaches: %v", err)
	}
	if len(res.Beaches) != 1 {
		t.Fatalf("--limit 1 served %d beaches", len(res.Beaches))
	}
	if !strings.Contains(*res.Meta.Notice, "--limit 1") {
		t.Errorf("notice %q does not say the limit was reached", *res.Meta.Notice)
	}
	_, err = newBeachesTestApp(src).Beaches(context.Background(), BeachesQuery{Limit: -3})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("negative --limit: %v, want a usage error", err)
	}
}

// TestBeachesPassesTheFetchPolicyThrough: --refresh and --offline reach the
// source, and the errors of the source pass through unchanged.
func TestBeachesPassesTheFetchPolicyThrough(t *testing.T) {
	src := &stubPlayas{feed: samplePlayasFeed()}
	app := newBeachesTestApp(src)
	if _, err := app.Beaches(context.Background(), BeachesQuery{Refresh: true, Offline: true}); err != nil {
		t.Fatalf("Beaches: %v", err)
	}
	if !src.got.Refresh || !src.got.Offline {
		t.Errorf("query %+v did not carry the policy flags through", src.got)
	}
	want := errs.New(errs.TypeSourceChanged, "La plataforma de playas ya no responde como antes.")
	src.err = want
	_, err := newBeachesTestApp(src).Beaches(context.Background(), BeachesQuery{})
	if !errors.Is(err, want) {
		t.Errorf("the source error did not pass through: %v", err)
	}
}
