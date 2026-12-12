package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/source/bdns"
)

// stubGrants is a fixed answer of the BDNS API, built the way the captures
// prove the source builds them, so the use case tests never touch the
// network.
type stubGrants struct {
	feed bdns.Feed
	err  error
	got  bdns.Query
}

func (s *stubGrants) Grants(_ context.Context, q bdns.Query) (bdns.Feed, error) {
	s.got = q
	if s.err != nil {
		return bdns.Feed{}, s.err
	}
	return s.feed, nil
}

// grantsRetrieved is the fetch moment of the stub feed; the clock is fixed
// a minute later, so the age of the meta is one minute (P-08) and the day
// of the --open window is always 2026-12-10 in Madrid.
var grantsRetrieved = time.Date(2026, 12, 10, 9, 0, 0, 0, time.FixedZone("CET", 3600))

// newGrantsTestApp builds an app with the stub source and a fixed clock.
func newGrantsTestApp(src *stubGrants) *App {
	return New("0.1-test", WithGrantsSource(src), WithClock(func() time.Time { return grantsRetrieved.Add(time.Minute) }))
}

// sampleGrant builds a grant with the shape the captures prove: the fields
// the search row publishes, merged with the fields the detail publishes
// (the budget, the window of solicitud and the beneficiarios). Fields the
// caller leaves empty stay unset, the way a detail that publishes nothing
// is served (P-04).
func sampleGrant(bdnsCode, title, organ, nivel2 string, budget float64, openFrom, openTo string) bdns.Grant {
	g := bdns.Grant{
		ID:           "999001",
		Source:       bdns.SourceID,
		SourceURL:    bdns.SourceURL,
		RetrievedAt:  grantsRetrieved,
		BDNSCode:     bdnsCode,
		Title:        title,
		Organ:        organ,
		Municipality: nivel2,
		ReceivedAt:   "2026-12-10",
		URL:          bdns.PortalURL(bdnsCode),
	}
	if budget > 0 {
		g.Budget = &budget
	}
	if openFrom != "" {
		g.OpenFrom = &openFrom
	}
	if openTo != "" {
		g.OpenTo = &openTo
	}
	return g
}

// alicanteGrant is the grant of the emisor the use case tests use.
func alicanteGrant() bdns.Grant {
	return sampleGrant("948001", "Convocatoria de subvenciones del Ayuntamiento de Alicante", "AYUNTAMIENTO DE ALICANTE", "ALICANTE", 25000.5, "2026-12-01", "2027-01-31")
}

// grantsFeed builds a feed around the grants given, the way the source
// answers the bounded read.
func grantsFeed(grants []bdns.Grant, total, pages int) bdns.Feed {
	return bdns.Feed{
		Grants:      grants,
		Total:       total,
		PagesRead:   pages,
		Last:        false,
		RetrievedAt: grantsRetrieved,
		AgeSeconds:  0,
	}
}

// TestGrantsReadsTheSourceAndStampsTheMeta: the meta names the source and
// the citation the reuse conditions prescribe verbatim, carries the
// dynamic-data warning the API stamps in every answer, and says what was
// read.
func TestGrantsReadsTheSourceAndStampsTheMeta(t *testing.T) {
	src := &stubGrants{feed: grantsFeed([]bdns.Grant{alicanteGrant()}, 20, 2)}
	a := newGrantsTestApp(src)
	res, err := a.Grants(context.Background(), GrantsQuery{})
	if err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if len(res.Grants) != 1 || res.Grants[0].BDNSCode != "948001" {
		t.Fatalf("grants %+v", res.Grants)
	}
	if res.Meta.Source != "EXT-BDNS" || res.Meta.SourceURL != bdns.SourceURL {
		t.Errorf("meta source %+v", res.Meta)
	}
	if res.Meta.RetrievedAt != grantsRetrieved.Format(time.RFC3339) {
		t.Errorf("retrieved_at %q", res.Meta.RetrievedAt)
	}
	if res.Meta.Attribution != "Origen de los datos: Intervención General de la Administración del Estado" {
		t.Errorf("attribution %q, want the citation the aviso legal prescribes", res.Meta.Attribution)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "dinámica") {
		t.Errorf("notice %+v, want the dynamic-data warning the reuse conditions demand", res.Meta.Notice)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 60 {
		t.Errorf("age %+v, want one minute against the fixed clock", res.Meta.AgeSeconds)
	}
}

// TestGrantsQueryFlagsReachTheSource: --refresh, --offline and --limit are
// the fetch policy the source honours.
func TestGrantsQueryFlagsReachTheSource(t *testing.T) {
	src := &stubGrants{feed: grantsFeed(nil, 0, 1)}
	a := newGrantsTestApp(src)
	if _, err := a.Grants(context.Background(), GrantsQuery{Refresh: true, Offline: true, Limit: 3}); err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if !src.got.Refresh || !src.got.Offline || src.got.Limit != 3 {
		t.Errorf("the query the source received %+v", src.got)
	}
}

// TestGrantsOpenKeepsOnlyWhatTheSourceProves (S6): --open keeps a
// convocatoria only when the window the source publishes covers today —
// the published end still to come and the published start not in the
// future. The window is the published plazo, never a computed one.
func TestGrantsOpenKeepsOnlyWhatTheSourceProves(t *testing.T) {
	for _, tc := range []struct {
		name     string
		openFrom string
		openTo   string
		wantKept bool
	}{
		{"started and not ended", "2026-12-01", "2027-01-31", true},
		{"opens today", "2026-12-10", "2027-01-31", true},
		{"closes today", "2026-12-01", "2026-12-10", true},
		{"not started yet", "2026-12-15", "2027-01-31", false},
		{"already closed", "2026-12-01", "2026-12-01", false},
		{"no start published", "", "2027-01-31", true},
	} {
		g := sampleGrant("948001", "título", "AYUNTAMIENTO DE ALICANTE", "ALICANTE", 0, tc.openFrom, tc.openTo)
		src := &stubGrants{feed: grantsFeed([]bdns.Grant{g}, 10, 1)}
		a := newGrantsTestApp(src)
		res, err := a.Grants(context.Background(), GrantsQuery{Open: true})
		if err != nil {
			t.Fatalf("%s: Grants: %v", tc.name, err)
		}
		if got := len(res.Grants) == 1; got != tc.wantKept {
			t.Errorf("%s: kept %v, want %v", tc.name, got, tc.wantKept)
		}
	}
}

// TestGrantsOpenWithoutAPublishedDeadlineLeavesItOutAndSaysSo (S6): the
// capture proves a convocatoria whose window the source publishes only as
// prose — with fechaFinSolicitud null. --open leaves it out and meta.notice
// counts it, instead of inventing an opening date (P-04).
func TestGrantsOpenWithoutAPublishedDeadlineLeavesItOutAndSaysSo(t *testing.T) {
	g := sampleGrant("948001", "título", "AYUNTAMIENTO DE ALICANTE", "ALICANTE", 0, "", "")
	src := &stubGrants{feed: grantsFeed([]bdns.Grant{g}, 10, 1)}
	a := newGrantsTestApp(src)
	res, err := a.Grants(context.Background(), GrantsQuery{Open: true})
	if err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if len(res.Grants) != 0 {
		t.Fatalf("the convocatoria without a published deadline entered --open: %+v", res.Grants)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no publica el plazo de solicitud de 1 convocatorias") {
		t.Errorf("notice %+v, want the count of the convocatorias without a published deadline", res.Meta.Notice)
	}
}

// TestGrantsEmptyIsSuccessWithMeta (S7): a read where the emisor published
// nothing is exit 0 with its meta, never an error.
func TestGrantsEmptyIsSuccessWithMeta(t *testing.T) {
	src := &stubGrants{feed: grantsFeed(nil, 20, 2)}
	a := newGrantsTestApp(src)
	res, err := a.Grants(context.Background(), GrantsQuery{})
	if err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if len(res.Grants) != 0 {
		t.Fatalf("grants %+v", res.Grants)
	}
	if res.Meta.Source != "EXT-BDNS" {
		t.Errorf("meta %+v", res.Meta)
	}
}

// TestGrantsNegativeLimitIsUsage (S7): a negative --limit is usage, exit 2,
// before anything reaches the wire.
func TestGrantsNegativeLimitIsUsage(t *testing.T) {
	src := &stubGrants{feed: grantsFeed(nil, 0, 0)}
	a := newGrantsTestApp(src)
	_, err := a.Grants(context.Background(), GrantsQuery{Limit: -1})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if src.got.Limit != 0 {
		t.Errorf("the negative limit reached the source: %+v", src.got)
	}
}

// TestGrantsSourceErrorPropagates (S7): the typed failure of the source is
// the answer of the use case.
func TestGrantsSourceErrorPropagates(t *testing.T) {
	src := &stubGrants{err: errs.New(errs.TypeUpstreamUnavailable, "El API de BDNS no responde bien ahora mismo.")}
	a := newGrantsTestApp(src)
	_, err := a.Grants(context.Background(), GrantsQuery{})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUpstreamUnavailable {
		t.Fatalf("error %v, want upstream_unavailable", err)
	}
}
