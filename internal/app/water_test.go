package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/source/agua"
)

// aguaMadrid builds a Madrid time without depending on the machine zone.
func aguaMadrid(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, time.FixedZone("CET", 3600))
}

// aguaStub is the in-memory stand-in of the agua source the water use-case
// tests use; it records how many times it was asked to fetch.
type aguaStub struct {
	page  agua.Page
	err   error
	fetch int
}

func (s *aguaStub) Fetch(_ context.Context, _ agua.Query) (agua.Page, error) {
	s.fetch++
	if s.err != nil {
		return agua.Page{}, s.err
	}
	return s.page, nil
}

// sampleAguaPage mirrors the capture: the introductory text, the dashboard
// link and the emergency phone, each as the page publishes it (the capture
// masks the phone with [[TELEFONO_OCULTO]]).
func sampleAguaPage() agua.Page {
	return agua.Page{
		Intro:        "Agradecemos tu comprensión por las molestias que los cortes de suministro pueden ocasionarte A continuación, encontrarás información de todas esas interrupciones en el servicio necesarias para realizar mantenimiento o reparaciones imprescindibles en la red de distribución.",
		DashboardURL: "https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a",
		Phone:        "[[TELEFONO_OCULTO]]",
		RetrievedAt:  aguaMadrid(2026, time.December, 13),
	}
}

// newAguaStubApp builds an App whose agua source is the stub, with a fixed
// clock so the freshness age is observable.
func newAguaStubApp(t *testing.T, s *aguaStub, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithAguaSource(s),
	)
}

// TestWaterServesTheHandoffOfThePublishedChannel: the answer is one honest
// handoff item (S7): the dashboard link as the page publishes it, the phone
// verbatim, the level high (a cut that affects the supply is urgent), the
// methods web and phone, and the instructions that name the phone and say
// this program sends nothing.
func TestWaterServesTheHandoffOfThePublishedChannel(t *testing.T) {
	s := &aguaStub{page: sampleAguaPage()}
	app := newAguaStubApp(t, s, aguaMadrid(2026, time.December, 13).Add(2*time.Minute))

	res, err := app.Water(context.Background(), WaterQuery{Subcommand: "outages"})
	if err != nil {
		t.Fatalf("Water: %v", err)
	}
	if s.fetch != 1 {
		t.Errorf("the source was fetched %d times, want one polite read (P-06)", s.fetch)
	}
	if res.Outage.Kind != "handoff" {
		t.Errorf("item kind %q, want handoff", res.Outage.Kind)
	}
	if res.Outage.MapURL != "https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a" {
		t.Errorf("map_url %q, want the link the button publishes", res.Outage.MapURL)
	}
	if res.Outage.Phone != "[[TELEFONO_OCULTO]]" {
		t.Errorf("phone %q, want whatever the emergency paragraph publishes, verbatim", res.Outage.Phone)
	}
	if res.Outage.Intro == "" {
		t.Error("the introductory text of the page was dropped")
	}
	h := res.Outage.Handoff
	if !h.Required {
		t.Error("the handoff must be required: the detail is the person's to read")
	}
	if h.Level != "high" {
		t.Errorf("handoff level %q, want high: a cut that affects the supply is urgent", h.Level)
	}
	if len(h.Methods) != 2 || h.Methods[0] != "web" || h.Methods[1] != "phone" {
		t.Errorf("handoff methods %v, want web and phone", h.Methods)
	}
	if h.URL != res.Outage.MapURL {
		t.Errorf("handoff url %q, want the published map", h.URL)
	}
	if !strings.Contains(h.Instructions, res.Outage.Phone) {
		t.Errorf("the instructions %q do not name the published phone", h.Instructions)
	}
	if !strings.Contains(h.Instructions, "no envía nada") {
		t.Errorf("the instructions %q do not say this program sends nothing", h.Instructions)
	}
}

// TestWaterMetaNamesTheSourceAndTheAbsences: the meta carries the inventory
// identifier, the page, the attribution and the notice that says what the
// page does not publish (S3, P-05).
func TestWaterMetaNamesTheSourceAndTheAbsences(t *testing.T) {
	s := &aguaStub{page: sampleAguaPage()}
	app := newAguaStubApp(t, s, aguaMadrid(2026, time.December, 13).Add(2*time.Minute))

	res, err := app.Water(context.Background(), WaterQuery{Subcommand: "outages"})
	if err != nil {
		t.Fatalf("Water: %v", err)
	}
	if res.Meta.Source != agua.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, agua.SourceID)
	}
	if res.Meta.SourceURL != agua.PageURL {
		t.Errorf("meta source_url %q, want the page (P-05)", res.Meta.SourceURL)
	}
	if res.Meta.Attribution != "Aguas de Alicante" {
		t.Errorf("meta attribution %q, want the concession holder", res.Meta.Attribution)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the notice is part of the answer: the absences of this source are said, never guessed in (P-04)")
	}
	notice := *res.Meta.Notice
	for _, want := range []string{
		"no publica ninguna lista de cortes por calle, fecha u hora",
		"dashboard de ArcGIS",
		"averías e incidencias",
		"24 h",
		"compromisos de servicio",
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("the notice does not carry %q: %q", want, notice)
		}
	}
	if res.Meta.Stale {
		t.Error("a fresh read must not be marked stale")
	}
}

// TestWaterRefusesMissingSubcommand: the row has one subcommand and the use
// case refuses a query without it (exit 2), never answering by default.
func TestWaterRefusesMissingSubcommand(t *testing.T) {
	s := &aguaStub{page: sampleAguaPage()}
	app := newAguaStubApp(t, s, aguaMadrid(2026, time.December, 13))
	_, err := app.Water(context.Background(), WaterQuery{})
	assertUsageError(t, err, "subcomando")
	if s.fetch != 0 {
		t.Errorf("a refused query fetched the source %d times, want 0", s.fetch)
	}
}

// TestWaterRefusesUnknownSubcommand: an unknown subcommand is a usage error
// that names the only one the row has.
func TestWaterRefusesUnknownSubcommand(t *testing.T) {
	s := &aguaStub{page: sampleAguaPage()}
	app := newAguaStubApp(t, s, aguaMadrid(2026, time.December, 13))
	_, err := app.Water(context.Background(), WaterQuery{Subcommand: "bomberos"})
	assertUsageError(t, err, "outages")
	if s.fetch != 0 {
		t.Errorf("a refused query fetched the source %d times, want 0", s.fetch)
	}
}

// TestWaterRefusesStreetWithoutPretendingToFilter: the page publishes no
// cut per street, so --street is refused with an explanation that points at
// the map and the emergency phone (L4); the source is never fetched, so the
// refusal never looks like a served filter.
func TestWaterRefusesStreetWithoutPretendingToFilter(t *testing.T) {
	s := &aguaStub{page: sampleAguaPage()}
	app := newAguaStubApp(t, s, aguaMadrid(2026, time.December, 13))
	_, err := app.Water(context.Background(), WaterQuery{Subcommand: "outages", Street: "mayor"})
	assertUsageError(t, err, "")
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatal("unreachable")
	}
	for _, want := range []string{"no publica", "calle", "cortes-programados", "teléfono de averías"} {
		if !strings.Contains(e.Message, want) {
			t.Errorf("the refusal does not point at %q: %q", want, e.Message)
		}
	}
	if s.fetch != 0 {
		t.Errorf("the refused query fetched the source %d times, want 0", s.fetch)
	}
}

// assertUsageError checks that err is a usage error (exit 2) whose message
// mentions the fragment when it is not empty.
func assertUsageError(t *testing.T, err error, fragment string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected a usage error, got nil")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error of internal/errs", err, err)
	}
	if e.Type != errs.TypeUsage {
		t.Errorf("error type %q, want usage", e.Type)
	}
	if fragment != "" && !strings.Contains(e.Message, fragment) {
		t.Errorf("message %q does not mention %q", e.Message, fragment)
	}
}
