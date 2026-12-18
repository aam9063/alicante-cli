package app

// Tests of the sports source seam (TUI-07): WithSportsSource replaces the
// dep-web source of every sports use case and of the watch sports probes;
// an App without it keeps asking newSportsSource, so the hook stays a
// replacement seam available to tests.

import (
	"context"
	"testing"
	"time"

	depweb "github.com/aam9063/alicante-cli/internal/source/dep-web"
	"github.com/aam9063/alicante-cli/internal/watch"
)

// fakeSportsSource implements SportsSource: it records the calls the use
// cases and the watch probes make and serves the fixtures the test sets,
// without touching the network.
type fakeSportsSource struct {
	activities    depweb.ActivitiesCalendar
	tramites      depweb.TramitesCalendar
	courses       depweb.CoursesCatalog
	guide         depweb.Guide
	fichas        map[string]depweb.Ficha
	hoursNews     depweb.HoursNews
	account       depweb.Account
	trackFicha    depweb.TrackFicha
	trackContents depweb.TrackContents
	trackProtocol depweb.TrackProtocol
	prices        depweb.PricesNorm
	refund        depweb.RefundNorm
	rows          []depweb.TramitePlazo
	rowsAt        time.Time
	bases         depweb.BasesReservas
	hub           depweb.SubvencionesHub

	activitiesCalls    int
	tramitesCalls      int
	coursesCalls       int
	guideCalls         int
	fichaCalls         int
	hoursNewsCalls     int
	accountCalls       int
	trackFichaCalls    int
	trackContentsCalls int
	trackProtocolCalls int
	pricesCalls        int
	refundCalls        int
	rowsCalls          int
	basesCalls         int
	hubCalls           int
}

func (f *fakeSportsSource) FetchGuide(context.Context, depweb.Query) (depweb.Guide, error) {
	f.guideCalls++
	return f.guide, nil
}

func (f *fakeSportsSource) FetchFicha(_ context.Context, q depweb.FichaQuery) (depweb.Ficha, error) {
	f.fichaCalls++
	return f.fichas[q.Slug], nil
}

func (f *fakeSportsSource) FetchHoursNews(context.Context, depweb.Query) (depweb.HoursNews, error) {
	f.hoursNewsCalls++
	return f.hoursNews, nil
}

func (f *fakeSportsSource) FetchAccount(context.Context, depweb.Query) (depweb.Account, error) {
	f.accountCalls++
	return f.account, nil
}

func (f *fakeSportsSource) FetchTrackFicha(context.Context, depweb.Query) (depweb.TrackFicha, error) {
	f.trackFichaCalls++
	return f.trackFicha, nil
}

func (f *fakeSportsSource) FetchTrackContents(context.Context, depweb.Query) (depweb.TrackContents, error) {
	f.trackContentsCalls++
	return f.trackContents, nil
}

func (f *fakeSportsSource) FetchTrackProtocol(context.Context, depweb.Query) (depweb.TrackProtocol, error) {
	f.trackProtocolCalls++
	return f.trackProtocol, nil
}

func (f *fakeSportsSource) FetchActivitiesCalendar(context.Context, depweb.Query) (depweb.ActivitiesCalendar, error) {
	f.activitiesCalls++
	return f.activities, nil
}

func (f *fakeSportsSource) FetchTramitesCalendar(context.Context, depweb.Query) (depweb.TramitesCalendar, error) {
	f.tramitesCalls++
	return f.tramites, nil
}

func (f *fakeSportsSource) FetchCoursesCatalog(context.Context, depweb.Query) (depweb.CoursesCatalog, error) {
	f.coursesCalls++
	return f.courses, nil
}

func (f *fakeSportsSource) FetchPricesNorm(context.Context, depweb.Query) (depweb.PricesNorm, error) {
	f.pricesCalls++
	return f.prices, nil
}

func (f *fakeSportsSource) FetchRefundNorm(context.Context, depweb.Query) (depweb.RefundNorm, error) {
	f.refundCalls++
	return f.refund, nil
}

func (f *fakeSportsSource) FetchBasesReservas(context.Context, depweb.Query) (depweb.BasesReservas, error) {
	f.basesCalls++
	return f.bases, nil
}

func (f *fakeSportsSource) FetchSubvencionesHub(context.Context, depweb.Query) (depweb.SubvencionesHub, error) {
	f.hubCalls++
	return f.hub, nil
}

func (f *fakeSportsSource) FetchTramitesRows(context.Context, depweb.Query) ([]depweb.TramitePlazo, time.Time, bool, error) {
	f.rowsCalls++
	return f.rows, f.rowsAt, false, nil
}

// sportsSourceRetrieved is the fixed retrieval instant of the fakes.
func sportsSourceRetrieved() time.Time {
	return time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
}

// fakeSportsSourceFixture is one answer per fetch of the interface, enough
// for every use case and every watch sports probe to answer.
func fakeSportsSourceFixture() *fakeSportsSource {
	ret := sportsSourceRetrieved()
	return &fakeSportsSource{
		activities: depweb.ActivitiesCalendar{
			Season:      "2026-2027",
			Windows:     []depweb.CalendarWindow{{Kind: "preinscripcion", Title: "Preinscripción online", From: "2026-09-14", To: "2026-09-19"}},
			RetrievedAt: ret,
		},
		tramites: depweb.TramitesCalendar{RetrievedAt: ret},
		courses: depweb.CoursesCatalog{
			Season:      "2026-2027",
			Activities:  []depweb.CourseActivity{{ID: "acuaticas-natacion-infantil", Family: depweb.FamilyAquatic, Title: "Natación infantil"}},
			RetrievedAt: ret,
		},
		guide: depweb.Guide{
			Entries:     []depweb.GuideEntry{{Slug: "piscina-monte-tossal", Title: "Piscina Monte Tossal"}},
			RetrievedAt: ret,
		},
		fichas: map[string]depweb.Ficha{
			"piscina-monte-tossal": {Slug: "piscina-monte-tossal", Title: "Piscina Monte Tossal", Kind: "Piscinas", RetrievedAt: ret},
		},
		hoursNews: depweb.HoursNews{RetrievedAt: ret},
		account: depweb.Account{
			SourceURL:   depweb.AccountURL,
			PlatformURL: "https://w2.alicante.es/ciudadano/",
			RetrievedAt: ret,
		},
		prices: depweb.PricesNorm{
			Identity:    depweb.NormaIdentity{Title: "Ordenanza reguladora del precio público"},
			RetrievedAt: ret,
		},
		refund: depweb.RefundNorm{
			Ordenanza:   depweb.NormaIdentity{Title: "Ordenanza reguladora del precio público"},
			Reglamento:  depweb.NormaIdentity{Title: "Reglamento de uso de las instalaciones deportivas"},
			RetrievedAt: ret,
		},
		trackFicha: depweb.TrackFicha{
			Ficha:     depweb.Ficha{Title: "Pista de atletismo", SourceURL: depweb.TrackFichaURL, RetrievedAt: ret},
			Period:    &depweb.TrackPeriod{Kind: "general", From: "10-01", To: "06-15"},
			UpdatedAt: "2026-12-01",
		},
		trackContents: depweb.TrackContents{Title: "Contenidos de la pista", UpdatedAt: "2026-12-02"},
		rows: []depweb.TramitePlazo{{
			Title: "Subvenciones a clubes deportivos",
			URL:   "https://www.alicante.es/es/tramites/subvenciones",
			Plazo: "De 1 Mar 2026 hasta 31 Mar 2026",
			From:  "2026-03-01",
			To:    "2026-03-31",
			For:   []string{"entidades"},
		}},
		rowsAt: ret,
		bases: depweb.BasesReservas{
			Title:       "Bases para el registro del trámite de solicitud de reservas de temporada",
			Season:      "2026/2027",
			Sections:    []string{"Objeto", "Destinatarios"},
			PDFURL:      depweb.BasesReservasURL,
			RetrievedAt: ret,
		},
		hub: depweb.SubvencionesHub{
			Title:       "Subvenciones en el ámbito del deporte",
			PageURL:     depweb.SubvencionesHubURL,
			Grants:      []depweb.HubGrant{{Label: "Subvenciones Élite", URL: "https://www.alicante.es/es/contenidos/subvenciones-elite"}},
			RetrievedAt: ret,
		},
	}
}

// TestWithSportsSourceReplacesTheDepWebSource: an App built with
// WithSportsSource asks the injected source at every sports use case and
// at every watch sports probe, and never falls to newSportsSource.
func TestWithSportsSourceReplacesTheDepWebSource(t *testing.T) {
	ret := sportsSourceRetrieved()
	old := newSportsSource
	t.Cleanup(func() { newSportsSource = old })
	newSportsSource = func(version string) SportsSource {
		t.Errorf("newSportsSource(%q) called though the source was injected", version)
		return &fakeSportsSource{}
	}
	newApp := func(f *fakeSportsSource) *App {
		return New("test", WithClock(func() time.Time { return ret }), WithSportsSource(f))
	}

	t.Run("SportsCalendar", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		res, err := newApp(fake).SportsCalendar(context.Background(), SportsCalendarQuery{})
		if err != nil {
			t.Fatalf("SportsCalendar: %v", err)
		}
		if fake.activitiesCalls != 1 || fake.tramitesCalls != 1 {
			t.Errorf("calendar fetches = %d activities, %d trámites, want one of each on the injected source", fake.activitiesCalls, fake.tramitesCalls)
		}
		if len(res.Entries) != 1 || res.Entries[0].Title != "Preinscripción online" {
			t.Errorf("calendar entries = %+v, want the window of the injected source", res.Entries)
		}
	})

	t.Run("SportsSwim", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		cat, err := newApp(fake).SportsSwim(context.Background(), SportsCoursesQuery{})
		if err != nil {
			t.Fatalf("SportsSwim: %v", err)
		}
		if fake.coursesCalls != 1 {
			t.Errorf("catalogue fetches = %d, want one on the injected source", fake.coursesCalls)
		}
		if len(cat.Catalog.Courses) != 1 || cat.Catalog.Courses[0].Title != "Natación infantil" {
			t.Errorf("catalogue = %+v, want the activity of the injected source", cat.Catalog.Courses)
		}
	})

	t.Run("SportsAccount", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		res, err := newApp(fake).SportsAccount(context.Background(), SportsAccountQuery{})
		if err != nil {
			t.Fatalf("SportsAccount: %v", err)
		}
		if fake.accountCalls != 1 {
			t.Errorf("account fetches = %d, want one on the injected source", fake.accountCalls)
		}
		if res.Account.PlatformURL != "https://w2.alicante.es/ciudadano/" {
			t.Errorf("platform URL = %q, want the handoff URL of the injected source", res.Account.PlatformURL)
		}
	})

	t.Run("SportsFacilities", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		res, err := newApp(fake).SportsFacilities(context.Background(), SportsFacilitiesQuery{})
		if err != nil {
			t.Fatalf("SportsFacilities: %v", err)
		}
		if fake.guideCalls != 1 || fake.fichaCalls != 1 {
			t.Errorf("facilities fetches = %d guide, %d fichas, want one of each on the injected source", fake.guideCalls, fake.fichaCalls)
		}
		if len(res.Facilities) != 1 || res.Facilities[0].Name != "Piscina Monte Tossal" {
			t.Errorf("facilities = %+v, want the ficha of the injected source", res.Facilities)
		}
	})

	t.Run("SportsPrices", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		res, err := newApp(fake).SportsPrices(context.Background(), SportsPricesQuery{})
		if err != nil {
			t.Fatalf("SportsPrices: %v", err)
		}
		if fake.pricesCalls != 1 {
			t.Errorf("prices fetches = %d, want one on the injected source", fake.pricesCalls)
		}
		if res.Item.Norm.Title != "Ordenanza reguladora del precio público" {
			t.Errorf("norm title = %q, want the norm of the injected source", res.Item.Norm.Title)
		}
	})

	t.Run("SportsRefund", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		res, err := newApp(fake).SportsRefund(context.Background(), SportsRefundQuery{})
		if err != nil {
			t.Fatalf("SportsRefund: %v", err)
		}
		if fake.refundCalls != 1 {
			t.Errorf("refund fetches = %d, want one on the injected source", fake.refundCalls)
		}
		if res.Item.Reglamento.Title != "Reglamento de uso de las instalaciones deportivas" {
			t.Errorf("reglamento title = %q, want the norm of the injected source", res.Item.Reglamento.Title)
		}
	})

	t.Run("SportsTrack", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		res, err := newApp(fake).SportsTrack(context.Background(), SportsTrackQuery{Mode: "status"})
		if err != nil {
			t.Fatalf("SportsTrack: %v", err)
		}
		if fake.trackFichaCalls != 1 {
			t.Errorf("track fetches = %d, want one on the injected source", fake.trackFichaCalls)
		}
		if res.Track.Name != "Pista de atletismo" {
			t.Errorf("track name = %q, want the sheet of the injected source", res.Track.Name)
		}
	})

	t.Run("SportsEntities", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		res, err := newApp(fake).SportsEntities(context.Background(), SportsEntitiesQuery{})
		if err != nil {
			t.Fatalf("SportsEntities: %v", err)
		}
		if fake.rowsCalls != 1 || fake.basesCalls != 1 || fake.hubCalls != 1 {
			t.Errorf("entities fetches = %d rows, %d bases, %d hub, want one of each on the injected source", fake.rowsCalls, fake.basesCalls, fake.hubCalls)
		}
		if res.Item.Bases == nil || res.Item.Hub == nil || len(res.Item.Hub.Grants) != 1 {
			t.Errorf("entities item = %+v, want the bases and the hub of the injected source", res.Item)
		}
	})

	t.Run("watch sports probes", func(t *testing.T) {
		fake := fakeSportsSourceFixture()
		a := newApp(fake)
		probes := a.watchProbes()

		if _, err := probes["sports-window"](context.Background(), watch.Spec{}); err != nil {
			t.Fatalf("sports-window probe: %v", err)
		}
		if fake.activitiesCalls != 1 {
			t.Errorf("sports-window activities fetches = %d, want one on the injected source", fake.activitiesCalls)
		}
		if _, err := probes["sports-course"](context.Background(), watch.Spec{}); err != nil {
			t.Fatalf("sports-course probe: %v", err)
		}
		if fake.coursesCalls != 1 {
			t.Errorf("sports-course catalogue fetches = %d, want one on the injected source", fake.coursesCalls)
		}
		if _, err := probes["sports-grant"](context.Background(), watch.Spec{}); err != nil {
			t.Fatalf("sports-grant probe: %v", err)
		}
		if fake.rowsCalls != 1 || fake.hubCalls != 1 {
			t.Errorf("sports-grant fetches = %d rows, %d hub, want one of each on the injected source", fake.rowsCalls, fake.hubCalls)
		}
		if _, err := probes["track"](context.Background(), watch.Spec{}); err != nil {
			t.Fatalf("track probe: %v", err)
		}
		if fake.trackFichaCalls != 1 || fake.trackContentsCalls != 1 {
			t.Errorf("track probe fetches = %d sheet, %d contents, want one of each on the injected source", fake.trackFichaCalls, fake.trackContentsCalls)
		}
	})
}

// TestSportsSourceFallsBackToNewSportsSource: an App without an injected
// source keeps asking newSportsSource with the version of the App, so the
// hook stays a replacement seam for tests.
func TestSportsSourceFallsBackToNewSportsSource(t *testing.T) {
	ret := sportsSourceRetrieved()
	fallback := &fakeSportsSource{courses: depweb.CoursesCatalog{Season: "2026-2027", RetrievedAt: ret}}

	old := newSportsSource
	t.Cleanup(func() { newSportsSource = old })
	var versions []string
	newSportsSource = func(version string) SportsSource {
		versions = append(versions, version)
		return fallback
	}

	a := New("fallback-version", WithClock(func() time.Time { return ret }))
	if _, err := a.SportsCourses(context.Background(), SportsCoursesQuery{}); err != nil {
		t.Fatalf("SportsCourses: %v", err)
	}
	if len(versions) != 1 || versions[0] != "fallback-version" {
		t.Errorf("newSportsSource versions = %v, want the version of the App", versions)
	}
	if fallback.coursesCalls != 1 {
		t.Errorf("fallback catalogue fetches = %d, want one", fallback.coursesCalls)
	}

	injected := &fakeSportsSource{courses: depweb.CoursesCatalog{Season: "2026-2027", RetrievedAt: ret}}
	withInjected := New("fallback-version", WithClock(func() time.Time { return ret }), WithSportsSource(injected))
	if _, err := withInjected.SportsCourses(context.Background(), SportsCoursesQuery{}); err != nil {
		t.Fatalf("SportsCourses with injected source: %v", err)
	}
	if injected.coursesCalls != 1 {
		t.Errorf("injected catalogue fetches = %d, want one", injected.coursesCalls)
	}
	if len(versions) != 1 {
		t.Errorf("newSportsSource calls = %v, want none when the source is injected", versions)
	}
}
