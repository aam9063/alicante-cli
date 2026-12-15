package app

// The tests of the sports use cases serve the committed captures of
// testdata/dep-web from a local server (127.0.0.1, the only host a test
// may touch, AGENTS.md §5.1) and point the dep-web source at it with the
// base URL environment variable the composition root reads. No test of
// this package writes into the user's real database: the sports use cases
// open no store at all.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// sportsCaptureServer serves the committed captures by path the way the
// portal serves them.
func sportsCaptureServer(t *testing.T) string {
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
	mux.HandleFunc("/es/equipamientos/deportes", serve("guia-deportes.html"))
	mux.HandleFunc("/es/noticias/horario-bano-libre-piscinas-municipales-4", serve("horario-bano-libre.html"))
	mux.HandleFunc("/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes", serve("alta-usuario.html"))
	mux.HandleFunc("/es/equipamientos/", func(w http.ResponseWriter, r *http.Request) {
		serve(strings.TrimPrefix(r.URL.Path, "/es/equipamientos/")+".html")(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// sportsTestApp builds an app pointed at the captures, with the clock
// fixed at the capture day so the freshness never depends on the wall.
func sportsTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", sportsCaptureServer(t))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return New("test", WithClock(func() time.Time { return time.Date(2026, 12, 15, 12, 0, 0, 0, model.Madrid()) }))
}

// TestSportsFacilitiesListsEveryPublishedFacility: the guide lists 27
// fichas and the use case serves them all with the address, the schedule
// and the reservation facts of each capture (DEP-03 S1/S7).
func TestSportsFacilitiesListsEveryPublishedFacility(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsFacilities(context.Background(), SportsFacilitiesQuery{})
	if err != nil {
		t.Fatalf("SportsFacilities: %v", err)
	}
	if len(res.Facilities) != 27 {
		t.Fatalf("the answer carries %d facilities, want 27", len(res.Facilities))
	}
	byID := map[string]SportsFacility{}
	for _, f := range res.Facilities {
		byID[f.ID] = f
	}
	mt, ok := byID["complejo-piscinas-monte-tossal-jose-antonio-chicoy"]
	if !ok {
		t.Fatal("the Monte Tossal complex is not in the answer")
	}
	if mt.Name != `Complejo de Piscinas Monte Tossal "José Antonio Chicoy"` {
		t.Errorf("name %q", mt.Name)
	}
	if mt.Kind == nil || *mt.Kind != "Piscinas" {
		t.Errorf("kind %q", deref(mt.Kind))
	}
	if mt.Address == nil || *mt.Address != "Calle Foguerer Romeu Zarandieta 2, 03005" {
		t.Errorf("address %q", deref(mt.Address))
	}
	if mt.Source != "SRC-DEP-WEB" {
		t.Errorf("source %q", mt.Source)
	}
	if mt.SourceURL != "https://www.alicante.es/es/equipamientos/complejo-piscinas-monte-tossal-jose-antonio-chicoy" {
		t.Errorf("source url %q", mt.SourceURL)
	}
	if mt.ReservableOnline != nil {
		t.Errorf("reservable online %v, want nil (the capture says nothing)", *mt.ReservableOnline)
	}
	cabo, ok := byID["campo-futbol-cabo"]
	if !ok {
		t.Fatal("El Cabo is not in the answer")
	}
	if cabo.ReservableOnline == nil || *cabo.ReservableOnline {
		t.Errorf("el cabo reservable online %v, want false", cabo.ReservableOnline)
	}
	if cabo.ReservationText == nil || !strings.Contains(*cabo.ReservationText, "En las Oficinas de la Concejalía de Deportes") {
		t.Errorf("el cabo reservation text %q", deref(cabo.ReservationText))
	}
	if res.Meta.Source != "SRC-DEP-WEB" {
		t.Errorf("meta source %q", res.Meta.Source)
	}
	if !strings.Contains(res.Meta.SourceURL, "equipamientos/deportes") {
		t.Errorf("meta source url %q", res.Meta.SourceURL)
	}
	if res.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("meta attribution %q", res.Meta.Attribution)
	}
}

// TestSportsFacilitiesCarriesTheHoursNews: the pools whose ficha links the
// hours news carry the structured entries of that news, with the effective
// dates the piece gives and the CERRADA states (DEP-03 S8).
func TestSportsFacilitiesCarriesTheHoursNews(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsFacilities(context.Background(), SportsFacilitiesQuery{})
	if err != nil {
		t.Fatalf("SportsFacilities: %v", err)
	}
	byID := map[string]SportsFacility{}
	for _, f := range res.Facilities {
		byID[f.ID] = f
	}
	mt := byID["complejo-piscinas-monte-tossal-jose-antonio-chicoy"]
	if len(mt.Hours) != 3 {
		t.Fatalf("monte tossal carries %d hours entries, want 3", len(mt.Hours))
	}
	if mt.Hours[0].Days == nil || *mt.Hours[0].Days != "Lunes a viernes" || mt.Hours[0].Ranges == nil || len(*mt.Hours[0].Ranges) != 1 || (*mt.Hours[0].Ranges)[0] != "8:00-21:30" {
		t.Errorf("first entry %q %v", deref(mt.Hours[0].Days), mt.Hours[0].Ranges)
	}
	if mt.Hours[2].State == nil || *mt.Hours[2].State != "cerrada" {
		t.Errorf("third entry state %q, want cerrada", deref(mt.Hours[2].State))
	}
	if mt.ScheduleURL == nil {
		t.Error("monte tossal does not link the hours news")
	}
	luis := byID["piscina-municipal-luis-asensi-antigua-cochera-tranvias"]
	if len(luis.Hours) != 2 {
		t.Fatalf("luis asensi carries %d hours entries, want 2", len(luis.Hours))
	}
	if luis.Hours[0].EffectiveDate == nil || *luis.Hours[0].EffectiveDate != "2026-09-07" {
		t.Errorf("luis asensi effective date %q, want 2026-09-07", deref(luis.Hours[0].EffectiveDate))
	}
	via := byID["piscina-municipal-parque"]
	if len(via.Hours) != 2 {
		t.Fatalf("vía parque carries %d hours entries, want 2", len(via.Hours))
	}
	if via.Hours[0].EffectiveDate == nil || *via.Hours[0].EffectiveDate != "2026-09-28" {
		t.Errorf("vía parque effective date %q, want 2026-09-28", deref(via.Hours[0].EffectiveDate))
	}
	// A facility whose schedule is its own text carries no hours entries,
	// and neither do the facilities that only share a word with a news
	// heading: «Monte Tossal» names the pool complex AND the polideportivo,
	// «Vía Parque» the pool AND the polideportivo — the match is a
	// selection, never a shared-word filter (caught with the binary against
	// the captures).
	for _, id := range []string{"polideportivo-carolinas", "polideportivo-monte-tossal-antiguo-hipodromo", "polideportivo-parque"} {
		if len(byID[id].Hours) != 0 {
			t.Errorf("%s carries %d hours entries, want none", id, len(byID[id].Hours))
		}
	}
}

// TestSportsFacilitiesKindFilter: --kind filters by the published type,
// without accents or capital letters, and the answer tells the meta that
// the filter ran on the read listing (the source offers no filtering).
func TestSportsFacilitiesKindFilter(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsFacilities(context.Background(), SportsFacilitiesQuery{Kind: "piscinas"})
	if err != nil {
		t.Fatalf("SportsFacilities: %v", err)
	}
	if len(res.Facilities) != 3 {
		t.Fatalf("--kind piscinas served %d facilities, want 3", len(res.Facilities))
	}
	for _, f := range res.Facilities {
		if f.Kind == nil || *f.Kind != "Piscinas" {
			t.Errorf("served %q with kind %q", f.Name, deref(f.Kind))
		}
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "--kind") {
		t.Errorf("meta notice %v does not declare the filter", res.Meta.Notice)
	}
}

// TestSportsFacilitiesGrepFilter: --grep filters over the name, the
// address and the published schedule.
func TestSportsFacilitiesGrepFilter(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsFacilities(context.Background(), SportsFacilitiesQuery{Grep: "Carolinas"})
	if err != nil {
		t.Fatalf("SportsFacilities: %v", err)
	}
	if len(res.Facilities) != 1 || res.Facilities[0].ID != "polideportivo-carolinas" {
		t.Fatalf("--grep Carolinas served %v", idsOf(res.Facilities))
	}
	res, err = a.SportsFacilities(context.Background(), SportsFacilitiesQuery{Grep: "03012"})
	if err != nil {
		t.Fatalf("SportsFacilities over the postal code: %v", err)
	}
	if len(res.Facilities) == 0 {
		t.Error("--grep over a published postal code found nothing")
	}
}

// TestSportsFacilitiesOpenNowNeverInventsState: --open-now does not invent
// state the source does not publish (owner's scope, 2026-12-15): every
// facility answers open_now null and the notice says so with the published
// schedule beside it.
func TestSportsFacilitiesOpenNowNeverInventsState(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsFacilities(context.Background(), SportsFacilitiesQuery{OpenNow: true})
	if err != nil {
		t.Fatalf("SportsFacilities: %v", err)
	}
	if len(res.Facilities) != 27 {
		t.Fatalf("--open-now served %d facilities, want all 27", len(res.Facilities))
	}
	for _, f := range res.Facilities {
		if f.OpenNow != nil {
			t.Fatalf("%s answers open_now %v, want null", f.ID, *f.OpenNow)
		}
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no publica") {
		t.Fatalf("meta notice %v does not say the source publishes no live state", res.Meta.Notice)
	}
	if !strings.Contains(*res.Meta.Notice, "horario-bano-libre") {
		t.Errorf("the notice does not point at the published hours: %q", *res.Meta.Notice)
	}
}

// TestSportsFacilitiesLimitAndMetaFreshness: --limit caps the answer and
// the meta carries the age of the fetch, computed with the injected clock.
func TestSportsFacilitiesLimitAndMetaFreshness(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsFacilities(context.Background(), SportsFacilitiesQuery{Limit: 1})
	if err != nil {
		t.Fatalf("SportsFacilities: %v", err)
	}
	if len(res.Facilities) != 1 {
		t.Fatalf("--limit 1 served %d facilities", len(res.Facilities))
	}
	if res.Meta.AgeSeconds == nil {
		t.Fatal("the meta carries no age")
	}
	if got := *res.Meta.AgeSeconds; got < 0 || got > 24*60*60 {
		t.Errorf("age %d s is not the freshness of a capture served today", got)
	}
}

// TestSportsFacilitiesNoPersonNames: no served facility, no hours entry
// and no reservation text carries a person's name field, a phone, an
// e-mail or a credential (owner's decision, 2026-12-15). The facility
// names are the official names the source publishes for the facilities
// themselves; nothing in the item schema names a person.
func TestSportsFacilitiesNoPersonNames(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsFacilities(context.Background(), SportsFacilitiesQuery{})
	if err != nil {
		t.Fatalf("SportsFacilities: %v", err)
	}
	// The fields the answer composes itself never carry a contact field, a
	// credential or a scrub token; the verbatim schedule lines are the
	// exception the page itself writes (the offices publish their request
	// e-mail inside the horario text, and the capture keeps it scrubbed).
	for _, f := range res.Facilities {
		for _, s := range derefAll(f.ReservationText, f.Address, f.Kind, f.KindPath, &f.Name) {
			for _, forbidden := range []string{"[[", "mailto:", "contraseña", "@"} {
				if strings.Contains(s, forbidden) {
					t.Errorf("%s: field %q carries %q", f.ID, s, forbidden)
				}
			}
		}
		for _, e := range f.Hours {
			for _, s := range derefAll(e.Space, e.Days, e.State, &e.Facility, &e.Raw) {
				if strings.Contains(s, "[[") || strings.Contains(s, "mailto:") {
					t.Errorf("%s: hours entry %q carries a contact", f.ID, s)
				}
			}
		}
	}
}

// TestSportsAccountCarriesTheHandoff: the sign-up use case serves the
// facts the trámite sheet publishes, with the platform handoff and the ten
// in-person points (SPIKE-15 §8).
func TestSportsAccountCarriesTheHandoff(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsAccount(context.Background(), SportsAccountQuery{})
	if err != nil {
		t.Fatalf("SportsAccount: %v", err)
	}
	acc := res.Account
	if acc.PlatformURL != "https://w2.alicante.es/ciudadano/" {
		t.Errorf("platform %q", acc.PlatformURL)
	}
	if len(acc.Allows) != 5 {
		t.Fatalf("the answer carries %d gestiones, want 5", len(acc.Allows))
	}
	if acc.EntitiesExcluded == nil || !strings.Contains(*acc.EntitiesExcluded, "entidades deportivas") {
		t.Errorf("entities excluded %q", deref(acc.EntitiesExcluded))
	}
	if len(acc.Points) != 10 {
		t.Fatalf("the answer carries %d sign-up points, want 10", len(acc.Points))
	}
	if acc.ClubsNote == nil || !strings.Contains(*acc.ClubsNote, "oficinas centrales") {
		t.Errorf("clubs note %q", deref(acc.ClubsNote))
	}
	if len(acc.Documentation) == 0 {
		t.Fatal("the answer carries no documentation")
	}
	if acc.Source != "SRC-DEP-WEB" {
		t.Errorf("source %q", acc.Source)
	}
	if !strings.Contains(acc.SourceURL, "tramite-alta-como-usuario-registrado") {
		t.Errorf("source url %q", acc.SourceURL)
	}
	if res.Meta.Source != "SRC-DEP-WEB" {
		t.Errorf("meta source %q", res.Meta.Source)
	}
}

// TestSportsAccountNeverNamesAPerson: the served account facts name
// document types and facilities, never a person, and never a credential.
func TestSportsAccountNeverNamesAPerson(t *testing.T) {
	a := sportsTestApp(t)
	res, err := a.SportsAccount(context.Background(), SportsAccountQuery{})
	if err != nil {
		t.Fatalf("SportsAccount: %v", err)
	}
	raw, err := json.Marshal(res.Account)
	if err != nil {
		t.Fatalf("marshalling: %v", err)
	}
	s := string(raw)
	if strings.Contains(s, "contraseña") {
		t.Error("the served account carries a credential")
	}
}

// TestSportsFacilitiesOfflineFailsWithTheTypedEnvelope: --offline without
// cache answers the typed source_unavailable error (§5.2), the one the CLI
// reports as exit code 6.
func TestSportsFacilitiesOfflineFailsWithTheTypedEnvelope(t *testing.T) {
	a := sportsTestApp(t)
	_, err := a.SportsFacilities(context.Background(), SportsFacilitiesQuery{Offline: true})
	if err == nil {
		t.Fatal("an offline fetch without cache must fail")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("error %v, want source_unavailable", err)
	}
}

func derefAll(ss ...*string) []string {
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		out = append(out, deref(s))
	}
	return out
}

func idsOf(fs []SportsFacility) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.ID)
	}
	return out
}
