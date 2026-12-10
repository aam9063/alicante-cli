package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/cita"
)

// fakeCitaSource is the stub of the cita source the use-case tests run
// against: it records every call, so the courtesy of T5 is observable.
type fakeCitaSource struct {
	areas     []cita.Area
	gestiones map[string][]cita.Gestion
	slots     []model.AppointmentSlot

	gestionesCalls []string
	slotsCalls     []string
}

func (f *fakeCitaSource) Areas(ctx context.Context, q cita.Query) (cita.AreaList, error) {
	return cita.AreaList{Areas: f.areas, RetrievedAt: fixedNow}, nil
}

func (f *fakeCitaSource) Gestiones(ctx context.Context, areaID string, q cita.Query) (cita.GestionList, error) {
	f.gestionesCalls = append(f.gestionesCalls, areaID)
	return cita.GestionList{Gestiones: f.gestiones[areaID], RetrievedAt: fixedNow}, nil
}

func (f *fakeCitaSource) Slots(ctx context.Context, areaID, queueID string, date model.Date, q cita.Query) (cita.SlotList, error) {
	f.slotsCalls = append(f.slotsCalls, areaID+"-"+queueID+"@"+date.String())
	return cita.SlotList{Slots: f.slots, RetrievedAt: fixedNow}, nil
}

// fixedNow is the retrieved_at of every stubbed fetch.
var fixedNow = time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)

// newFakeSource builds the stub with the two áreas and the gestión of the
// captures: R (Tráfico) with gestión A SANCIONES, and D (Deportes) empty.
func newFakeSource() *fakeCitaSource {
	return &fakeCitaSource{
		areas: []cita.Area{
			{ID: "R", Name: "Tráfico", Office: strPtr("C/ Capitán Dema 2, 03012"), Phone: strPtr("965149300")},
			{ID: "D", Name: "Deportes"},
		},
		gestiones: map[string][]cita.Gestion{
			"R": {{AreaID: "R", QueueID: "A", Name: "SANCIONES", Description: strPtr("SANCIONES"), DaysAhead: intPtr(15)}},
		},
	}
}

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// newCitaApp builds an app whose cita source is the stub and whose clock the
// test controls (T5: the courtesy runs on the injected clock).
func newCitaApp(src CitaSource, now *time.Time) *App {
	a := New("test", WithCitaSource(src))
	a.now = func() time.Time { return *now }
	return a
}

// TestAppointmentServicesComposesThePair: the use case joins the área and
// its gestiones into the corrected contract of SPIKE-01: the (area_id,
// queue_id) pair, the área name, the office of the área, and the gestión
// flags under their model names.
func TestAppointmentServicesComposesThePair(t *testing.T) {
	src := newFakeSource()
	a := newCitaApp(src, &fixedNow)
	res, err := a.AppointmentServices(context.Background(), ServicesQuery{})
	if err != nil {
		t.Fatalf("AppointmentServices: %v", err)
	}
	if len(res.Services) != 1 {
		t.Fatalf("got %d services, want the single gestión of R", len(res.Services))
	}
	s := res.Services[0]
	if s.AreaID != "R" || s.QueueID != "A" {
		t.Errorf("service identity (%s, %s), want (R, A): the pair is the real key (SPIKE-01)", s.AreaID, s.QueueID)
	}
	if s.Area != "Tráfico" || s.Name != "SANCIONES" {
		t.Errorf("service area/name %q/%q", s.Area, s.Name)
	}
	if s.Office == nil || *s.Office != "C/ Capitán Dema 2, 03012" {
		t.Errorf("service office %v", s.Office)
	}
	if s.DaysAhead == nil || *s.DaysAhead != 15 {
		t.Errorf("service days ahead %v, want maxCitas 15", s.DaysAhead)
	}
	if s.Base.ID != "cita-R-A" || s.Base.Source != "SRC-CITA" {
		t.Errorf("service base %+v", s.Base)
	}
	if res.Meta.Source != "SRC-CITA" || res.Meta.SourceURL != cita.APIURL {
		t.Errorf("meta source %+v", res.Meta)
	}
}

// TestAppointmentServicesAllAreasAsksEachOne: without --area the listing
// walks every área with citas; with --area it asks only that one.
func TestAppointmentServicesAllAreasAsksEachOne(t *testing.T) {
	src := newFakeSource()
	a := newCitaApp(src, &fixedNow)
	if _, err := a.AppointmentServices(context.Background(), ServicesQuery{}); err != nil {
		t.Fatalf("AppointmentServices: %v", err)
	}
	if len(src.gestionesCalls) != 2 {
		t.Fatalf("gestiones asked %d times, want one per área (2): %v", len(src.gestionesCalls), src.gestionesCalls)
	}
	src2 := newFakeSource()
	a2 := newCitaApp(src2, &fixedNow)
	res, err := a2.AppointmentServices(context.Background(), ServicesQuery{Area: "R"})
	if err != nil {
		t.Fatalf("AppointmentServices(--area R): %v", err)
	}
	if len(src2.gestionesCalls) != 1 || src2.gestionesCalls[0] != "R" {
		t.Fatalf("gestiones asked %v, want only R", src2.gestionesCalls)
	}
	if len(res.Services) != 1 {
		t.Fatalf("--area R gave %d services, want 1", len(res.Services))
	}
}

// TestAppointmentServicesAreaWithoutGestionesIsEmpty: Deportes has no
// gestiones online today (SPIKE-01 §3.2); an existing área with none is an
// empty success, never an error.
func TestAppointmentServicesAreaWithoutGestionesIsEmpty(t *testing.T) {
	src := newFakeSource()
	a := newCitaApp(src, &fixedNow)
	res, err := a.AppointmentServices(context.Background(), ServicesQuery{Area: "D"})
	if err != nil {
		t.Fatalf("AppointmentServices(--area D): %v", err)
	}
	if len(res.Services) != 0 {
		t.Fatalf("got %d services, want none", len(res.Services))
	}
}

// TestAppointmentServicesUnknownAreaIsNotFound: an área the /servicio
// listing does not name is the honest-range answer, never an empty list
// that would read as "no gestiones" (the same rule T4 pinned for years).
func TestAppointmentServicesUnknownAreaIsNotFound(t *testing.T) {
	src := newFakeSource()
	a := newCitaApp(src, &fixedNow)
	_, err := a.AppointmentServices(context.Background(), ServicesQuery{Area: "Z"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("unknown área: %v, want not_found", err)
	}
	if !strings.Contains(e.Message, "Z") || !strings.Contains(e.Message, "Tráfico") {
		t.Errorf("the error must name the área asked for and the valid ones: %q", e.Message)
	}
}

// TestAppointmentSlotsEmptyDayIsNotAnError is the T5 rule at the use case:
// a day the API answers with [] is an empty success, exit 0.
func TestAppointmentSlotsEmptyDayIsNotAnError(t *testing.T) {
	src := newFakeSource()
	src.slots = nil
	a := newCitaApp(src, &fixedNow)
	res, err := a.AppointmentSlots(context.Background(), SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-13")})
	if err != nil {
		t.Fatalf("AppointmentSlots of an empty day: %v", err)
	}
	if len(res.Slots) != 0 {
		t.Fatalf("got %d slots, want none", len(res.Slots))
	}
	if res.Meta.Source != "SRC-CITA" {
		t.Errorf("meta source %q", res.Meta.Source)
	}
}

// TestAppointmentSlotsNoRepeatWithinTwoMinutes is the courtesy of T5
// observed at the use case: the availability of the same gestión and day is
// not asked again within two minutes; the stored answer is served with a
// notice instead, and only past the window the source is asked again.
func TestAppointmentSlotsNoRepeatWithinTwoMinutes(t *testing.T) {
	src := newFakeSource()
	src.slots = []model.AppointmentSlot{{Base: model.Base{ID: "cita-hueco-R-A-20261211-0900", Source: "SRC-CITA", SourceURL: cita.APIURL, RetrievedAt: fixedNow}, AreaID: "R", QueueID: "A", Date: mustAppDate(t, "2026-12-11"), Time: "09:00"}}
	now := fixedNow
	a := newCitaApp(src, &now)
	q := SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-11")}
	first, err := a.AppointmentSlots(context.Background(), q)
	if err != nil {
		t.Fatalf("first Slots: %v", err)
	}
	if len(first.Slots) != 1 || first.Meta.Notice != nil {
		t.Fatalf("first answer must come from the source with no notice: %+v", first.Meta)
	}
	now = fixedNow.Add(90 * time.Second)
	second, err := a.AppointmentSlots(context.Background(), q)
	if err != nil {
		t.Fatalf("second Slots: %v", err)
	}
	if len(src.slotsCalls) != 1 {
		t.Fatalf("the source was asked %d times, want 1 within the two-minute window: %v", len(src.slotsCalls), src.slotsCalls)
	}
	if len(second.Slots) != 1 || second.Slots[0].Base.ID != first.Slots[0].Base.ID {
		t.Errorf("the served answer is not the stored one: %+v", second.Slots)
	}
	if second.Meta.Notice == nil || !strings.Contains(*second.Meta.Notice, "Cortesía") {
		t.Errorf("the served answer must say it is the stored one: %v", second.Meta.Notice)
	}
	// Past the window the consultation happens again.
	now = fixedNow.Add(3 * time.Minute)
	if _, err := a.AppointmentSlots(context.Background(), q); err != nil {
		t.Fatalf("third Slots: %v", err)
	}
	if len(src.slotsCalls) != 2 {
		t.Fatalf("the source was asked %d times after the window, want 2: %v", len(src.slotsCalls), src.slotsCalls)
	}
}

// TestAppointmentSlotsOtherDayIsANewConsultation: the courtesy window is
// per (gestión, day): the same gestión on another day is a different
// availability query, so it does reach the source.
func TestAppointmentSlotsOtherDayIsANewConsultation(t *testing.T) {
	src := newFakeSource()
	now := fixedNow
	a := newCitaApp(src, &now)
	if _, err := a.AppointmentSlots(context.Background(), SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-11")}); err != nil {
		t.Fatalf("first Slots: %v", err)
	}
	if _, err := a.AppointmentSlots(context.Background(), SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-12")}); err != nil {
		t.Fatalf("second Slots: %v", err)
	}
	if len(src.slotsCalls) != 2 {
		t.Fatalf("the source was asked %d times, want 2 (different days): %v", len(src.slotsCalls), src.slotsCalls)
	}
}

// TestAppointmentSlotsRefreshBypassesTheCourtesyMemo: --refresh is the
// explicit will to reconsult, so it never serves the stored answer.
func TestAppointmentSlotsRefreshBypassesTheCourtesyMemo(t *testing.T) {
	src := newFakeSource()
	now := fixedNow
	a := newCitaApp(src, &now)
	q := SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-11")}
	if _, err := a.AppointmentSlots(context.Background(), q); err != nil {
		t.Fatalf("first Slots: %v", err)
	}
	if _, err := a.AppointmentSlots(context.Background(), SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-11"), Refresh: true}); err != nil {
		t.Fatalf("second Slots: %v", err)
	}
	if len(src.slotsCalls) != 2 {
		t.Fatalf("the source was asked %d times with --refresh, want 2: %v", len(src.slotsCalls), src.slotsCalls)
	}
}

// TestAppointmentSlotsUnknownAreaIsNotFound: the availability endpoint is
// never asked blindly — the área is validated against the listing first, so
// an unknown pair cannot dress a lookup miss as an empty day (the same rule
// the unknown área of `services --area` gets).
func TestAppointmentSlotsUnknownAreaIsNotFound(t *testing.T) {
	src := newFakeSource()
	a := newCitaApp(src, &fixedNow)
	_, err := a.AppointmentSlots(context.Background(), SlotsQuery{Area: "Z", Queue: "A", Date: mustAppDate(t, "2026-12-11")})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("unknown área in slots: %v, want not_found", err)
	}
	if !strings.Contains(e.Message, "Z") || !strings.Contains(e.Message, "Tráfico") {
		t.Errorf("the error must name the área asked for and the valid ones: %q", e.Message)
	}
	if len(src.slotsCalls) != 0 {
		t.Errorf("the availability endpoint was asked for an unknown área: %v", src.slotsCalls)
	}
}

// TestAppointmentSlotsRefreshStoresTheFreshAnswer: --refresh bypasses the
// courtesy memo, and the answer it fetches is stored too, so a normal call
// thirty seconds later serves the fresh response instead of the older t=0
// entry the memo still held (review CITA-01).
func TestAppointmentSlotsRefreshStoresTheFreshAnswer(t *testing.T) {
	src := newFakeSource()
	src.slots = []model.AppointmentSlot{{Base: model.Base{ID: "cita-hueco-R-A-20261211-0900", Source: "SRC-CITA", SourceURL: cita.APIURL, RetrievedAt: fixedNow}, AreaID: "R", QueueID: "A", Date: mustAppDate(t, "2026-12-11"), Time: "09:00"}}
	now := fixedNow
	a := newCitaApp(src, &now)
	q := SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-11")}
	if _, err := a.AppointmentSlots(context.Background(), q); err != nil {
		t.Fatalf("first Slots: %v", err)
	}
	// The source now answers a different availability, and --refresh asks
	// for it explicitly.
	src.slots = []model.AppointmentSlot{{Base: model.Base{ID: "cita-hueco-R-A-20261211-0930", Source: "SRC-CITA", SourceURL: cita.APIURL, RetrievedAt: fixedNow}, AreaID: "R", QueueID: "A", Date: mustAppDate(t, "2026-12-11"), Time: "09:30"}}
	now = fixedNow.Add(30 * time.Second)
	if _, err := a.AppointmentSlots(context.Background(), SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-11"), Refresh: true}); err != nil {
		t.Fatalf("--refresh Slots: %v", err)
	}
	if len(src.slotsCalls) != 2 {
		t.Fatalf("the source was asked %d times, want 2 (first + --refresh): %v", len(src.slotsCalls), src.slotsCalls)
	}
	now = fixedNow.Add(60 * time.Second)
	second, err := a.AppointmentSlots(context.Background(), q)
	if err != nil {
		t.Fatalf("second normal Slots: %v", err)
	}
	if len(src.slotsCalls) != 2 {
		t.Fatalf("the fresh answer was not stored: the source was asked %d times, want 2: %v", len(src.slotsCalls), src.slotsCalls)
	}
	if len(second.Slots) != 1 || second.Slots[0].Base.ID != "cita-hueco-R-A-20261211-0930" {
		t.Errorf("a normal call 30 s after --refresh must serve the fresh answer, got %+v", second.Slots)
	}
	if second.Meta.Notice == nil || !strings.Contains(*second.Meta.Notice, "Cortesía") {
		t.Errorf("the served fresh answer must carry the courtesy notice: %v", second.Meta.Notice)
	}
}

// mustAppDate parses an ISO day for the app tests.
func mustAppDate(t *testing.T, s string) model.Date {
	t.Helper()
	d, err := model.ParseDate(s)
	if err != nil {
		t.Fatalf("ParseDate(%s): %v", s, err)
	}
	return d
}
