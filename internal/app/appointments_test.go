package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/config"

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

	// slotsByDate lets a test answer a different day differently; when nil
	// or without the asked date, the fake answers f.slots for every day.
	slotsByDate map[string][]model.AppointmentSlot
	// stale marks the availability answers stale, for the tests of the
	// freshness a courtesy hit must keep.
	stale bool

	// The three ways of CITA-03: every call is recorded, so a test can prove
	// that a simulation never reaches the source and that a confirmed write
	// reaches it exactly once.
	// bookAsked and cancelAsked record every ask the app makes (a simulation
	// asks too); bookSent and cancelSent record only the ones whose query
	// carried Confirm, the ones the real client would put on the wire. The
	// split is the safety property of §5.1 in a single place: a simulation
	// asks and nothing is sent.
	bookAsked   []cita.BookingRequest
	bookSent    []cita.BookingRequest
	showCalls   []cita.ConsultRequest
	cancelAsked []cita.CancelRequest
	cancelSent  []cita.CancelRequest
	// writeErr, when set, is the failure the stub answers to a write.
	writeErr error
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
	if f.slotsByDate != nil {
		if slots, ok := f.slotsByDate[date.String()]; ok {
			return cita.SlotList{Slots: slots, RetrievedAt: fixedNow, Stale: f.stale}, nil
		}
	}
	return cita.SlotList{Slots: f.slots, RetrievedAt: fixedNow, Stale: f.stale}, nil
}

// Booking records a booking attempt and answers a cita when it was sent.
func (f *fakeCitaSource) Booking(ctx context.Context, req cita.BookingRequest, q cita.ConfirmQuery) (cita.BookingResponse, error) {
	f.bookAsked = append(f.bookAsked, req)
	if q.Confirm {
		f.bookSent = append(f.bookSent, req)
	}
	if f.writeErr != nil {
		return cita.BookingResponse{}, f.writeErr
	}
	return cita.BookingResponse{Sent: q.Confirm, RetrievedAt: fixedNow}, nil
}

// Show records a consultation and answers the cita of the stub.
func (f *fakeCitaSource) Show(ctx context.Context, req cita.ConsultRequest, q cita.Query) (cita.BookingResponse, error) {
	f.showCalls = append(f.showCalls, req)
	return cita.BookingResponse{RetrievedAt: fixedNow}, nil
}

// Cancellation records a cancellation attempt.
func (f *fakeCitaSource) Cancellation(ctx context.Context, req cita.CancelRequest, q cita.ConfirmQuery) (cita.CancelResponse, error) {
	f.cancelAsked = append(f.cancelAsked, req)
	if q.Confirm {
		f.cancelSent = append(f.cancelSent, req)
	}
	if f.writeErr != nil {
		return cita.CancelResponse{}, f.writeErr
	}
	return cita.CancelResponse{Sent: q.Confirm, RetrievedAt: fixedNow}, nil
}

// fixedNow is the retrieved_at of every stubbed fetch.
var fixedNow = time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)

// newFakeSource builds the stub with the two áreas and the gestión of the
// captures: R (Tráfico) with gestión A SANCIONES, and D (Deportes) empty.
func newFakeSource() *fakeCitaSource {
	return &fakeCitaSource{
		areas: []cita.Area{
			{ID: "R", Name: "Tráfico", Office: appStrPtr("C/ Capitán Dema 2, 03012"), Phone: appStrPtr("965149300")},
			{ID: "D", Name: "Deportes"},
		},
		gestiones: map[string][]cita.Gestion{
			"R": {{AreaID: "R", QueueID: "A", Name: "SANCIONES", Description: appStrPtr("SANCIONES"), DaysAhead: intPtr(15)}},
		},
	}
}

func appStrPtr(s string) *string { return &s }
func intPtr(i int) *int          { return &i }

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

// TestAppointmentSlotsMemoKeepsStale: the stored answer keeps the
// staleness and the fetch instant of the original response, so a courtesy
// hit reports the same freshness the request did instead of a freshly
// minted one (review CITA-02).
func TestAppointmentSlotsMemoKeepsStale(t *testing.T) {
	src := newFakeSource()
	src.stale = true
	now := fixedNow
	a := newCitaApp(src, &now)
	q := SlotsQuery{Area: "R", Queue: "A", Date: mustAppDate(t, "2026-12-11")}
	first, err := a.AppointmentSlots(context.Background(), q)
	if err != nil {
		t.Fatalf("first Slots: %v", err)
	}
	if !first.Meta.Stale {
		t.Fatalf("the first answer did not report itself stale: %+v", first.Meta)
	}
	now = fixedNow.Add(30 * time.Second)
	second, err := a.AppointmentSlots(context.Background(), q)
	if err != nil {
		t.Fatalf("memo Slots: %v", err)
	}
	if len(src.slotsCalls) != 1 {
		t.Fatalf("the source was asked %d times, want 1: the second answer must come from the memo", len(src.slotsCalls))
	}
	if !second.Meta.Stale {
		t.Errorf("the courtesy hit dropped the staleness of the stored answer: %+v", second.Meta)
	}
	if second.Meta.Notice == nil || !strings.Contains(*second.Meta.Notice, "Cortesía") {
		t.Errorf("the courtesy hit lost its notice: %v", second.Meta.Notice)
	}
	if second.Meta.RetrievedAt != first.Meta.RetrievedAt {
		t.Errorf("the courtesy hit minted a new retrieved_at (%q), want the stored %q", second.Meta.RetrievedAt, first.Meta.RetrievedAt)
	}
}

// mustAppDate parses an ISO day for the app tests.
func mustAppDate(t *testing.T, s string) model.Date {
	if t != nil {
		t.Helper()
	}
	d, err := model.ParseDate(s)
	if err != nil {
		if t == nil {
			panic(err)
		}
		t.Fatalf("ParseDate(%s): %v", s, err)
	}
	return d
}

// The tests of CITA-02: `cita dias` (AppointmentDays) and `cita proxima`
// (AppointmentNext). The source has no days endpoint (SPIKE-01 §3), so both
// use cases walk the gestión's own horizon one polite day at a time.

// newCita02Source builds the stub with a gestión of horizon 3 and the
// days the walk tests ask for: 2026-12-11 and 2026-12-13 empty (the two
// empty observations of SPIKE-01), the rest of the walk with two hours.
func newCita02Source() *fakeCitaSource {
	src := newFakeSource()
	src.gestiones["R"][0].DaysAhead = intPtr(3)
	src.slotsByDate = map[string][]model.AppointmentSlot{
		"2026-12-11": nil,
		"2026-12-13": nil,
	}
	return src
}

// slotAt builds one free slot of R-A at the given day and time.
func slotAt(t *testing.T, date model.Date, time string) model.AppointmentSlot {
	t.Helper()
	return model.AppointmentSlot{
		Base: model.Base{
			ID:          "cita-hueco-R-A-" + date.String() + "-" + strings.Replace(time, ":", "", 1),
			Source:      "SRC-CITA",
			SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
			RetrievedAt: fixedNow,
		},
		AreaID:  "R",
		QueueID: "A",
		Date:    date,
		Time:    model.Clock(time),
	}
}

// twoHours is the two free hours a walk day answers.
func twoHours(t *testing.T, date model.Date) []model.AppointmentSlot {
	return []model.AppointmentSlot{slotAt(t, date, "09:00"), slotAt(t, date, "16:30")}
}

// TestAppointmentDaysWalksTheHorizonAndSkipsEmptyDays: with no --from the
// walk starts tomorrow (the injected clock), asks one day at a time until
// the gestión's own horizon, and answers only the days that have at least
// one free hour.
func TestAppointmentDaysWalksTheHorizonAndSkipsEmptyDays(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	src.slotsByDate["2026-12-12"] = twoHours(t, mustAppDate(t, "2026-12-12"))
	a := newCitaApp(src, &now)
	res, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A"})
	if err != nil {
		t.Fatalf("AppointmentDays: %v", err)
	}
	// Tomorrow of the fixed clock (2026-12-10 12:08) is 2026-12-11; the
	// horizon of 3 covers 12-11, 12-12 and 12-13, one request each.
	if len(src.slotsCalls) != 3 {
		t.Fatalf("the walk asked %d days (%v), want the 3 of the horizon", len(src.slotsCalls), src.slotsCalls)
	}
	if src.slotsCalls[0] != "R-A@2026-12-11" {
		t.Errorf("first walk day %q, want tomorrow 2026-12-11 (the injected clock)", src.slotsCalls[0])
	}
	if len(res.Days) != 1 {
		t.Fatalf("got %d days with hueco (%v), want only 2026-12-12", len(res.Days), res.Days)
	}
	d := res.Days[0]
	if d.Date.String() != "2026-12-12" || d.FreeCount != 2 {
		t.Errorf("day %+v, want 2026-12-12 with the two free hours", d)
	}
	if d.AreaID != "R" || d.QueueID != "A" {
		t.Errorf("day identity (%s, %s), want the asked pair", d.AreaID, d.QueueID)
	}
	if d.Base.ID != "cita-dia-R-A-2026-12-12" {
		t.Errorf("day id %q", d.Base.ID)
	}
	if res.Horizon == nil || *res.Horizon != 3 {
		t.Errorf("horizon %v, want the gestión's 3", res.Horizon)
	}
	if res.From.String() != "2026-12-11" {
		t.Errorf("from %v, want the default tomorrow", res.From)
	}
}

// TestAppointmentDaysFromDoesNotMoveTheHorizonEnd: --from moves the start
// of the walk, never its end: the last day a person can book is hoy +
// maxCitas, so a --from close to the horizon only shortens the walk (review
// CITA-02).
func TestAppointmentDaysFromDoesNotMoveTheHorizonEnd(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	a := newCitaApp(src, &now)
	from := mustAppDate(t, "2026-12-12")
	res, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A", From: &from})
	if err != nil {
		t.Fatalf("AppointmentDays(--from): %v", err)
	}
	// hoy 2026-12-10 + horizonte 3 → the last consultable day is 2026-12-13:
	// from --from 2026-12-12 the walk is two days, not three.
	if len(src.slotsCalls) != 2 || src.slotsCalls[0] != "R-A@2026-12-12" || src.slotsCalls[1] != "R-A@2026-12-13" {
		t.Fatalf("the walk asked %v, want 2026-12-12 and 2026-12-13 only: --from cannot move the end of the horizon", src.slotsCalls)
	}
	if res.From.String() != "2026-12-12" {
		t.Errorf("from %v, want the --from given", res.From)
	}
}

// TestAppointmentDaysFromInThePastIsUsage: a --from earlier than tomorrow
// contradicts the question; the app refuses it as usage before the first
// request, naming the date and the first consultable day.
func TestAppointmentDaysFromInThePastIsUsage(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	a := newCitaApp(src, &now)
	from := mustAppDate(t, "2026-12-10")
	_, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A", From: &from})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if !strings.Contains(e.Message, "2026-12-10") || !strings.Contains(e.Message, "2026-12-11") {
		t.Errorf("message %q must name the date and the first consultable day", e.Message)
	}
	if len(src.slotsCalls) != 0 {
		t.Errorf("the walk made %d requests for an impossible range", len(src.slotsCalls))
	}
}

// TestAppointmentDaysFromBeyondTheHorizonIsUsage: a --from after the last day
// the gestión opens is refused naming that day, without asking for any slot
// (CITA-04).
func TestAppointmentDaysFromBeyondTheHorizonIsUsage(t *testing.T) {
	now := fixedNow
	for _, day := range []string{"2026-12-14", "2027-06-01"} {
		src := newCita02Source()
		from := mustAppDate(t, day)
		_, err := newCitaApp(src, &now).AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A", From: &from})
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeUsage {
			t.Fatalf("--from %s: error %v, want usage", day, err)
		}
		if !strings.Contains(e.Message, day) || !strings.Contains(e.Message, "último día consultable es el 2026-12-13") {
			t.Errorf("message %q must name the date and the last consultable day", e.Message)
		}
		if len(src.slotsCalls) != 0 {
			t.Errorf("the walk made %d requests for an impossible range", len(src.slotsCalls))
		}
	}
	// The last day itself is still consultable.
	src := newCita02Source()
	from := mustAppDate(t, "2026-12-13")
	res, err := newCitaApp(src, &now).AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A", From: &from})
	if err != nil {
		t.Fatalf("--from on the last day: %v", err)
	}
	if len(src.slotsCalls) != 1 {
		t.Errorf("the walk asked %v, want only the last day", src.slotsCalls)
	}
	if notice := res.Meta.Notice; notice == nil || !strings.Contains(*notice, "desde el 2026-12-13") || !strings.Contains(*notice, "3 días de antelación") {
		t.Errorf("notice %v, want the start and the horizon counted from today", notice)
	}
}

// TestAppointmentDaysCountsTheDaysOfMadrid: on a machine in UTC, at 23:30 of
// the 9th it is already the 10th in Alicante, and the window starts there.
func TestAppointmentDaysCountsTheDaysOfMadrid(t *testing.T) {
	now := time.Date(2026, 12, 9, 23, 30, 0, 0, time.UTC)
	src := newCita02Source()
	from := mustAppDate(t, "2026-12-13")
	if _, err := newCitaApp(src, &now).AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A", From: &from}); err != nil {
		t.Errorf("--from on the last day of Madrid: %v", err)
	}
	src = newCita02Source()
	if _, err := newCitaApp(src, &now).AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A"}); err != nil {
		t.Fatalf("AppointmentDays: %v", err)
	}
	if len(src.slotsCalls) != 3 || src.slotsCalls[0] != "R-A@2026-12-11" {
		t.Errorf("the walk asked %v, want the three days from 2026-12-11", src.slotsCalls)
	}
}

// TestAppointmentWalksWithoutDaysKeepTheRetrievalTime: a gestión with horizon
// 0 has no day to ask, and both answers carry the time its listing was read.
func TestAppointmentWalksWithoutDaysKeepTheRetrievalTime(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	src.gestiones["R"][0].DaysAhead = intPtr(0)
	a := newCitaApp(src, &now)
	days, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A"})
	if err != nil {
		t.Fatalf("AppointmentDays: %v", err)
	}
	from := mustAppDate(t, "2026-12-20")
	var e *errs.Error
	if _, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A", From: &from}); !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Errorf("--from beyond a horizon of 0: error %v, want usage", err)
	}
	next, err := a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A"})
	if err != nil {
		t.Fatalf("AppointmentNext: %v", err)
	}
	for name, got := range map[string]string{"days": days.Meta.RetrievedAt, "next": next.Meta.RetrievedAt} {
		if got != fixedNow.Format(time.RFC3339) {
			t.Errorf("%s: retrieved_at %q, want the time of the listing", name, got)
		}
	}
}

// TestAppointmentDaysAreaWithoutGestionesIsNotFound: an área whose listing
// carries no gestión cannot read as «son: .»: the error says the área has
// none (review CITA-02).
func TestAppointmentDaysAreaWithoutGestionesIsNotFound(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	src.gestiones["R"] = nil
	a := newCitaApp(src, &now)
	_, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("error %v, want not_found", err)
	}
	if !strings.Contains(e.Message, "no tiene gestiones") {
		t.Errorf("message %q must say the área has no gestiones", e.Message)
	}
	if strings.Contains(e.Message, "son: .") {
		t.Errorf("message %q kept the empty-list phrasing", e.Message)
	}
}

// TestAppointmentDaysEmptyHorizonIsNoticeNotError: when no day of the
// horizon has a free hour the answer is an empty success with a notice
// that names the horizon and the start (T5: an empty day is not an error).
func TestAppointmentDaysEmptyHorizonIsNoticeNotError(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	for date := range src.slotsByDate {
		src.slotsByDate[date] = nil
	}
	src.slotsByDate["2026-12-12"] = nil
	a := newCitaApp(src, &now)
	res, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A"})
	if err != nil {
		t.Fatalf("AppointmentDays on an empty horizon: %v", err)
	}
	if len(res.Days) != 0 {
		t.Fatalf("got %d days, want none", len(res.Days))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "2026-12-11") {
		t.Errorf("notice %v, want it naming the start of the walk", res.Meta.Notice)
	}
}

// TestAppointmentDaysUnknownQueueIsNotFound: the walk needs the gestión's
// horizon, so an unknown queue gets the not_found answer naming the valid
// queues of the área, never a silent empty walk.
func TestAppointmentDaysUnknownQueueIsNotFound(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	src.gestiones["Y"] = []cita.Gestion{{AreaID: "Y", QueueID: "K", DaysAhead: intPtr(15)}}
	a := newCitaApp(src, &now)
	_, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "Z"})
	if err == nil {
		t.Fatal("AppointmentDays with an unknown queue succeeded, want not_found")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("error %v, want a typed not_found", err)
	}
	if !strings.Contains(e.Message, "Z") {
		t.Errorf("message %q does not name the queue asked for", e.Message)
	}
	if !strings.Contains(e.Message, "A") {
		t.Errorf("message %q does not name the valid queues", e.Message)
	}
	if len(src.slotsCalls) != 0 {
		t.Errorf("the walk made %d availability requests, want none before the validation", len(src.slotsCalls))
	}
}

// TestAppointmentDaysNilHorizonIsSourceChanged: the walk is bounded by the
// gestión's own maxCitas; a gestión that gives no horizon cannot be walked
// without inventing a limit (P-04), so the use case stops with
// source_changed, the code a changed source shape deserves.
func TestAppointmentDaysNilHorizonIsSourceChanged(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	src.gestiones["R"][0].DaysAhead = nil
	a := newCitaApp(src, &now)
	_, err := a.AppointmentDays(context.Background(), DaysQuery{Area: "R", Queue: "A"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error %v, want source_changed", err)
	}
	if len(src.slotsCalls) != 0 {
		t.Errorf("the walk made %d requests with no horizon to stop at", len(src.slotsCalls))
	}
}

// TestAppointmentNextStopsAtTheFirstMatch: the first day with hours and
// the first hour that passes the filters wins; the walk does not continue.
func TestAppointmentNextStopsAtTheFirstMatch(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	src.slotsByDate["2026-12-12"] = twoHours(t, mustAppDate(t, "2026-12-12"))
	a := newCitaApp(src, &now)
	res, err := a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A"})
	if err != nil {
		t.Fatalf("AppointmentNext: %v", err)
	}
	if len(src.slotsCalls) != 2 {
		t.Fatalf("the walk asked %v, want 2026-12-11 (empty) and 2026-12-12 (match, stop)", src.slotsCalls)
	}
	if res.Slot == nil {
		t.Fatal("got no slot, want the first free hour of 2026-12-12")
	}
	if res.Slot.Date.String() != "2026-12-12" || res.Slot.Time != model.Clock("09:00") {
		t.Errorf("slot %s %s, want 2026-12-12 09:00", res.Slot.Date, res.Slot.Time)
	}
	if res.Slot.AreaID != "R" || res.Slot.QueueID != "A" {
		t.Errorf("slot identity (%s, %s)", res.Slot.AreaID, res.Slot.QueueID)
	}
}

// TestAppointmentNextMorningAndAfternoonFilters: --morning takes hours
// before 14:00 and --afternoon from 14:00 on; the app rejects both at once.
func TestAppointmentNextMorningAndAfternoonFilters(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	src.slotsByDate["2026-12-12"] = twoHours(t, mustAppDate(t, "2026-12-12"))
	a := newCitaApp(src, &now)
	res, err := a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A", Morning: true})
	if err != nil {
		t.Fatalf("AppointmentNext(--morning): %v", err)
	}
	if res.Slot == nil || res.Slot.Time != model.Clock("09:00") {
		t.Errorf("morning slot %v, want 09:00", res.Slot)
	}
	res, err = a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A", Afternoon: true})
	if err != nil {
		t.Fatalf("AppointmentNext(--afternoon): %v", err)
	}
	if res.Slot == nil || res.Slot.Time != model.Clock("16:30") {
		t.Errorf("afternoon slot %v, want 16:30", res.Slot)
	}
	if _, err := a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A", Morning: true, Afternoon: true}); err == nil {
		t.Fatal("the app accepted --morning and --afternoon together")
	}
}

// TestAppointmentNextBeforeLimitsTheWalk: --before stops the walk and the
// empty answer names the limit it died at.
func TestAppointmentNextBeforeLimitsTheWalk(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	a := newCitaApp(src, &now)
	before := mustAppDate(t, "2026-12-12")
	res, err := a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A", Before: &before})
	if err != nil {
		t.Fatalf("AppointmentNext(--before): %v", err)
	}
	// The walk covers 12-11 and 12-12 only: --before stops it before the
	// horizon's last day.
	if len(src.slotsCalls) != 2 {
		t.Fatalf("the walk asked %v, want the two days --before allows", src.slotsCalls)
	}
	if res.Slot != nil {
		t.Fatalf("got a slot on an empty walk: %+v", res.Slot)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "2026-12-12") {
		t.Errorf("notice %v, want it naming the --before limit", res.Meta.Notice)
	}
}

// TestAppointmentNextBeforeInThePastIsUsage: a --before earlier than the
// start of the walk contradicts the question; the app refuses it as usage.
func TestAppointmentNextBeforeInThePastIsUsage(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	a := newCitaApp(src, &now)
	before := mustAppDate(t, "2026-12-10")
	_, err := a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A", Before: &before})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if len(src.slotsCalls) != 0 {
		t.Errorf("the walk made %d requests for an impossible range", len(src.slotsCalls))
	}
}

// TestAppointmentNextReusesTheCourtesyMemo: a second walk of the same days
// within the courtesy window serves the stored answers and asks nothing.
func TestAppointmentNextReusesTheCourtesyMemo(t *testing.T) {
	now := fixedNow
	src := newCita02Source()
	a := newCitaApp(src, &now)
	before := mustAppDate(t, "2026-12-12")
	if _, err := a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A", Before: &before}); err != nil {
		t.Fatalf("first walk: %v", err)
	}
	first := len(src.slotsCalls)
	if _, err := a.AppointmentNext(context.Background(), NextQuery{Area: "R", Queue: "A", Before: &before}); err != nil {
		t.Fatalf("second walk: %v", err)
	}
	if len(src.slotsCalls) != first {
		t.Errorf("the second walk made %d new requests, want the courtesy answers of T5", len(src.slotsCalls)-first)
	}
}

// The tests of CITA-03: booking, consulting and cancelling. The safety rule
// of §5.1 is the one to pin: without --confirm nothing leaves the process,
// with it exactly one request, and no personal datum reaches an output in
// clear.

// bookProfile is the profile the booking tests use: complete enough for a
// cita, with a document whose shape says NIF without an explicit kind.
func bookProfile() config.Profile {
	return config.Profile{
		Name:       "ana",
		Document:   "12345678Z",
		GivenName:  "Ana",
		FamilyName: "Pérez",
		Phone:      "965123123",
		Email:      "ana@ejemplo.es",
		Reason:     "empadronamiento",
	}
}

// newBookApp builds an app whose profiles file holds the test profile, in a
// temporary file of the test (never the real one).
func newBookApp(t *testing.T, src CitaSource, now *time.Time) (*App, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profiles.toml")
	if err := config.SaveProfiles(path, []config.Profile{bookProfile()}); err != nil {
		t.Fatalf("saving the profiles file: %v", err)
	}
	a := New("test", WithCitaSource(src), WithProfilesPath(path))
	a.now = func() time.Time { return *now }
	return a, path
}

// bookQueryFor is the query of a booking of the test profile in R-A.
func bookQueryFor() BookQuery {
	return BookQuery{Area: "R", Queue: "A", Date: mustAppDate(nil, "2026-12-12"), Time: model.Clock("09:00"), Profile: "ana"}
}

// mustAppDate as used by the CITA-03 tests: no *testing.T needed to build a
// fixed day, so the query helpers stay simple.
func mustClock(t *testing.T, s string) model.Clock {
	t.Helper()
	c, err := model.ParseClock(s)
	if err != nil {
		t.Fatalf("ParseClock(%s): %v", s, err)
	}
	return c
}

// TestAppointmentBookSimulationSendsNothing: without --confirm the booking
// never reaches the source, answers the cita it would book, and the document
// it shows is masked (S2, T5).
func TestAppointmentBookSimulationSendsNothing(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	a, _ := newBookApp(t, src, &now)
	q := bookQueryFor()
	q.Time = mustClock(t, "09:00")
	res, err := a.AppointmentBook(context.Background(), q)
	if err != nil {
		t.Fatalf("AppointmentBook (simulation): %v", err)
	}
	if len(src.bookSent) != 0 {
		t.Fatalf("the simulation sent %d bookings, want zero", len(src.bookSent))
	}
	if len(src.bookAsked) != 1 {
		t.Fatalf("the simulation asked %d times, want the one ask the app makes", len(src.bookAsked))
	}
	if res.Sent {
		t.Error("the simulation reported a sent booking")
	}
	if res.Cita == nil {
		t.Fatal("the simulation answered no cita, want the one it would book")
	}
	if res.Cita.DocumentMasked == nil || *res.Cita.DocumentMasked != "***678Z*" {
		t.Errorf("document %v, want the mask of the model", res.Cita.DocumentMasked)
	}
	if res.Person.Document != "***678Z*" {
		t.Errorf("the masked person carries %q, want the masked document", res.Person.Document)
	}
	if res.Person.Phone != "***123" {
		t.Errorf("phone %q, want only its last three digits", res.Person.Phone)
	}
	if res.Person.Email != "***@ejemplo.es" {
		t.Errorf("email %q, want only its domain", res.Person.Email)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "Simulación") {
		t.Errorf("notice %v, want the simulation notice", res.Meta.Notice)
	}
}

// TestAppointmentBookConfirmSendsOnce: with --confirm the booking reaches the
// source exactly once and the answer carries the cita.
func TestAppointmentBookConfirmSendsOnce(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	a, _ := newBookApp(t, src, &now)
	q := bookQueryFor()
	q.Time = mustClock(t, "09:00")
	q.Confirm = true
	res, err := a.AppointmentBook(context.Background(), q)
	if err != nil {
		t.Fatalf("AppointmentBook (confirm): %v", err)
	}
	if len(src.bookSent) != 1 {
		t.Fatalf("the confirmed booking sent %d times, want exactly one", len(src.bookSent))
	}
	if !res.Sent {
		t.Error("the confirmed booking did not report being sent")
	}
	if res.Meta.Notice != nil {
		t.Errorf("notice %v, want none for a real booking", res.Meta.Notice)
	}
	sent := src.bookSent[0]
	if sent.AreaID != "R" || sent.QueueID != "A" || sent.Time != model.Clock("09:00") {
		t.Errorf("the booking carried %+v, want the asked pair and hour", sent)
	}
	if sent.Person.Document != "12345678Z" {
		t.Errorf("the booking sent document %q: the real one must travel to the source", sent.Person.Document)
	}
	if sent.Person.DocumentType != cita.DocumentNIF {
		t.Errorf("document kind %q, want the NIF its shape implies", sent.Person.DocumentType)
	}
}

// TestAppointmentBookPhoneOnlyIsRefused: a gestión that only answers by phone
// is never booked online (P-11): the answer is phone_only and nothing is sent.
func TestAppointmentBookPhoneOnlyIsRefused(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	src.gestiones["R"][0].PhoneOnly = true
	a, _ := newBookApp(t, src, &now)
	q := bookQueryFor()
	q.Confirm = true
	_, err := a.AppointmentBook(context.Background(), q)
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypePhoneOnly {
		t.Fatalf("error %v, want phone_only", err)
	}
	if len(src.bookSent) != 0 || len(src.bookAsked) != 0 {
		t.Errorf("a phone-only gestión was asked %d times and sent %d", len(src.bookAsked), len(src.bookSent))
	}
}

// TestAppointmentBookUnknownProfileIsUsage: a profile that does not exist
// names the ones that do and books nothing.
func TestAppointmentBookUnknownProfileIsUsage(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	a, _ := newBookApp(t, src, &now)
	q := bookQueryFor()
	q.Profile = "nadie"
	_, err := a.AppointmentBook(context.Background(), q)
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if !strings.Contains(e.Message, "ana") {
		t.Errorf("message %q does not name the profile that does exist", e.Message)
	}
	if len(src.bookAsked) != 0 {
		t.Errorf("an unknown profile asked the source %d times", len(src.bookAsked))
	}
}

// TestAppointmentBookIncompleteProfileIsUsage: a profile without the fields
// the source needs is a usage error that names them, never a request with a
// hole in it.
func TestAppointmentBookIncompleteProfileIsUsage(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	path := filepath.Join(t.TempDir(), "profiles.toml")
	partial := config.Profile{Name: "a medias", Document: "12345678Z"}
	if err := config.SaveProfiles(path, []config.Profile{partial}); err != nil {
		t.Fatalf("saving the profiles file: %v", err)
	}
	a := New("test", WithCitaSource(src), WithProfilesPath(path))
	a.now = func() time.Time { return now }
	q := bookQueryFor()
	q.Profile = "a medias"
	_, err := a.AppointmentBook(context.Background(), q)
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if !strings.Contains(e.Message, "given_name") || !strings.Contains(e.Message, "family_name") {
		t.Errorf("message %q does not name the missing fields", e.Message)
	}
}

// TestAppointmentCancelSimulationAndConfirm: the cancellation follows the
// same rule, and the code it sends is the one given.
func TestAppointmentCancelSimulationAndConfirm(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	a, _ := newBookApp(t, src, &now)
	res, err := a.AppointmentCancel(context.Background(), CancelQuery{Code: "202612120900R1", Document: "12345678Z"})
	if err != nil {
		t.Fatalf("AppointmentCancel (simulation): %v", err)
	}
	if len(src.cancelSent) != 0 || res.Sent {
		t.Fatalf("the simulation sent a cancellation (%d sent, sent %v)", len(src.cancelSent), res.Sent)
	}
	if res.DocumentMasked != "***678Z*" {
		t.Errorf("document %q, want the mask", res.DocumentMasked)
	}
	res, err = a.AppointmentCancel(context.Background(), CancelQuery{Code: "202612120900R1", Document: "12345678Z", Confirm: true})
	if err != nil {
		t.Fatalf("AppointmentCancel (confirm): %v", err)
	}
	if len(src.cancelSent) != 1 || !res.Sent {
		t.Fatalf("the confirmed cancellation: %d sent, sent %v; want exactly one and sent", len(src.cancelSent), res.Sent)
	}
	if src.cancelSent[0].Code != "202612120900R1" {
		t.Errorf("the cancellation carried code %q", src.cancelSent[0].Code)
	}
}

// TestAppointmentShowMasksTheDocument: the consultation asks for the document
// and the answer never echoes it in clear.
func TestAppointmentShowMasksTheDocument(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	a, _ := newBookApp(t, src, &now)
	res, err := a.AppointmentShow(context.Background(), ShowQuery{Code: "202612120900R1", Document: "12345678Z"})
	if err != nil {
		t.Fatalf("AppointmentShow: %v", err)
	}
	if len(src.showCalls) != 1 {
		t.Fatalf("the consultation asked %d times, want one", len(src.showCalls))
	}
	if src.showCalls[0].Document != "12345678Z" {
		t.Errorf("the consultation sent %q: the document must travel to the source", src.showCalls[0].Document)
	}
	if res.Cita.DocumentMasked == nil || *res.Cita.DocumentMasked != "***678Z*" {
		t.Errorf("the answer carries %v, want the mask", res.Cita.DocumentMasked)
	}
}

// The tests of the adversarial review of CITA-03: every one pins a rule the
// reviewer saw broken, before the fix (RED).

// TestAppointmentBookDocumentTypeFlagWins (JD-B-002): --document-type given
// to `cita reservar` wins over the kind the document's shape implies.
func TestAppointmentBookDocumentTypeFlagWins(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	a, _ := newBookApp(t, src, &now)
	q := bookQueryFor()
	q.Time = mustClock(t, "09:00")
	q.Type = "PASAPORTE"
	q.Confirm = true
	if _, err := a.AppointmentBook(context.Background(), q); err != nil {
		t.Fatalf("AppointmentBook with --document-type: %v", err)
	}
	if len(src.bookSent) != 1 {
		t.Fatalf("the confirmed booking sent %d times, want one", len(src.bookSent))
	}
	if got := src.bookSent[0].Person.DocumentType; got != cita.DocumentPassport {
		t.Errorf("document kind %q, want PASAPORTE: the flag wins over the inference", got)
	}
}

// TestAppointmentBookNeedsReasonIsUsageBeforeSending (JD-B-009): a gestión
// with NeedsReason and a profile without reason is a usage error that names
// it, refused before anything is sent.
func TestAppointmentBookNeedsReasonIsUsageBeforeSending(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	src.gestiones["R"][0].NeedsReason = true
	path := filepath.Join(t.TempDir(), "profiles.toml")
	noReason := config.Profile{Name: "sin motivo", Document: "12345678Z", GivenName: "Ana", FamilyName: "Pérez"}
	if err := config.SaveProfiles(path, []config.Profile{noReason}); err != nil {
		t.Fatalf("saving the profiles file: %v", err)
	}
	a := New("test", WithCitaSource(src), WithProfilesPath(path))
	a.now = func() time.Time { return now }
	q := bookQueryFor()
	q.Profile = "sin motivo"
	_, err := a.AppointmentBook(context.Background(), q)
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if !strings.Contains(e.Message, "motivo") {
		t.Errorf("message %q does not name the missing motive", e.Message)
	}
	if len(src.bookAsked) != 0 {
		t.Errorf("the booking was asked %d times before the profile was validated", len(src.bookAsked))
	}
}

// TestAppointmentBookFromFileWithTwoProfilesIsUsage (JD-B-014): --from-file
// is for a file holding exactly one profile; more than one is a usage error,
// never a silent booking with the first.
func TestAppointmentBookFromFileWithTwoProfilesIsUsage(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	path := filepath.Join(t.TempDir(), "profiles.toml")
	two := []config.Profile{bookProfile(), {Name: "otra", Document: "87654321X", GivenName: "Otra", FamilyName: "Persona"}}
	if err := config.SaveProfiles(path, two); err != nil {
		t.Fatalf("saving the profiles file: %v", err)
	}
	a := New("test", WithCitaSource(src), WithProfilesPath(path))
	a.now = func() time.Time { return now }
	q := bookQueryFor()
	q.Profile = ""
	q.FromFile = path
	_, err := a.AppointmentBook(context.Background(), q)
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if len(src.bookAsked) != 0 {
		t.Errorf("a two-profile file booked with the first one silently")
	}
}

// TestAppointmentBookProfileFileErrorHidesContents (JD-B-016): the detail of
// a profiles-file failure never carries the contents of the file (it holds
// personal data): at most the position the decoder reported.
func TestAppointmentBookProfileFileErrorHidesContents(t *testing.T) {
	now := fixedNow
	src := newFakeSource()
	path := filepath.Join(t.TempDir(), "profiles.toml")
	// A profile whose name alone is personal data, with no document, phone or
	// email: LoadProfiles refuses it and today names the name in the detail.
	broken := "[[profiles]]\nname = \"Juan Pérez 12345678Z\"\n"
	if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
		t.Fatalf("writing the broken profiles file: %v", err)
	}
	a := New("test", WithCitaSource(src), WithProfilesPath(path))
	a.now = func() time.Time { return now }
	q := bookQueryFor()
	q.Profile = "Juan Pérez 12345678Z"
	_, err := a.AppointmentBook(context.Background(), q)
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v, want usage", err)
	}
	if strings.Contains(e.Detail, "12345678Z") || strings.Contains(e.Detail, "Juan") {
		t.Errorf("the detail leaks the contents of the profiles file: %q", e.Detail)
	}
}
