package app

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/cita"
)

// CitaSource is the fetch interface of the citaprevia API the use cases
// need; the real implementation lives in internal/source/cita.
type CitaSource interface {
	Areas(ctx context.Context, q cita.Query) (cita.AreaList, error)
	Gestiones(ctx context.Context, areaID string, q cita.Query) (cita.GestionList, error)
	Slots(ctx context.Context, areaID, queueID string, date model.Date, q cita.Query) (cita.SlotList, error)
	// The three ways of CITA-03: a booking, the consultation of a booked cita
	// and its cancellation. The two writes send only when their query carries
	// Confirm, and never send twice.
	Booking(ctx context.Context, req cita.BookingRequest, q cita.ConfirmQuery) (cita.BookingResponse, error)
	Show(ctx context.Context, req cita.ConsultRequest, q cita.Query) (cita.BookingResponse, error)
	Cancellation(ctx context.Context, req cita.CancelRequest, q cita.ConfirmQuery) (cita.CancelResponse, error)
}

// citaBaseEnv is the environment variable the fetch harness uses to point
// the cita source at a local fixture server (AGENTS.md §2).
const citaBaseEnv = "ALICANTE_BASE_URL_CITA"

// slotsCooldown is the courtesy window of T5: the availability of the same
// gestión and day is not asked again within two minutes. It is our own
// decision (the server publishes no rate limits, SPIKE-01 §5), tighter than
// the 15-minute vigilance window of P-11, and it rides on the injected
// clock so tests observe it.
const slotsCooldown = 2 * time.Minute

// ServicesQuery is the query of `appointments services` (§5.1, §5.2).
type ServicesQuery struct {
	// Area is --area: only the gestiones of that área (the single letter of
	// /servicio, for example R). Empty means every área with citas.
	Area string
	// Limit is --limit: the maximum number of gestiones, zero for no limit
	// (§5.2). A negative value is a usage error, refused before any fetch.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// ServicesResult holds the gestiones with their response meta (§6.1).
type ServicesResult struct {
	Services []model.AppointmentService
	Meta     output.Meta
}

// SlotsQuery is the query of `appointments slots SERVICE --date` (§5.1,
// §5.2). Area and Queue are the two halves of the SERVICE token
// `<área>-<cola>`, a union of alicante-cli: the source identifies a gestión
// with the pair (idServicio, idCola) and has no compound code (SPIKE-01 §4).
type SlotsQuery struct {
	Area  string
	Queue string
	// Date is --date: the day asked for.
	Date model.Date
	// Limit is --limit: the maximum number of hours, zero for no limit.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// DaysQuery is the query of `appointments days SERVICE [--from]` (§5.1,
// CITA-02). The SERVICE token is the same `<área>-<cola>` union of Slots.
type DaysQuery struct {
	Area  string
	Queue string
	// From is --from, the first day of the walk. Nil means tomorrow with
	// the injected clock.
	From *model.Date
	// Limit is --limit: the maximum number of days, zero for no limit.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// DaysResult holds the days with hueco of the walk with their response meta
// (§6.1). The walk is bounded by the gestión's own horizon; an empty walk
// is a success with a notice, never an error (T5).
type DaysResult struct {
	AreaID  string
	QueueID string
	// From is the first day the walk consulted (the default tomorrow when
	// the query carried no --from).
	From    model.Date
	Horizon *int
	Days    []model.AppointmentDay
	Meta    output.Meta
}

// NextQuery is the query of `appointments next SERVICE [--before]
// [--morning|--afternoon]` (§5.1, CITA-02).
type NextQuery struct {
	Area  string
	Queue string
	// Before is --before: the last day the walk may consult, inclusive.
	Before *model.Date
	// Morning and Afternoon are --morning and --afternoon: hours before
	// 14:00 and from 14:00 on. The pair together is a usage error.
	Morning   bool
	Afternoon bool
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// NextResult holds the first hueco that fits with its response meta (§6.1).
// A walk with no match is an empty success with a notice of the reason.
type NextResult struct {
	AreaID  string
	QueueID string
	Slot    *model.AppointmentSlot
	Meta    output.Meta
}

// SlotsResult holds the free times of the day with their response meta
// (§6.1). An empty day is zero slots, never an error (T5).
type SlotsResult struct {
	AreaID  string
	QueueID string
	Date    model.Date
	Slots   []model.AppointmentSlot
	Meta    output.Meta
}

// citaSlotsAnswer is the answer of one availability consultation: the
// slots, the moment the answer was fetched (or the memo entry was stored),
// whether it is stale, and the courtesy notice when the stored answer was
// served instead of a new request.
type citaSlotsAnswer struct {
	Slots       []model.AppointmentSlot
	RetrievedAt time.Time
	Stale       bool
	Courtesy    *string
}

// citaSlots asks one availability consultation of one gestión and day: a
// new request, or the stored answer of T5 when the same gestión and day was
// asked within the two-minute courtesy window. --refresh is the explicit
// will to reconsult, so it bypasses the memo, and the answer it fetches is
// stored too, so the next courtesy call serves the fresh response and not
// the older one the memo still held.
func (a *App) citaSlots(ctx context.Context, area, queue string, date model.Date, refresh, offline bool) (citaSlotsAnswer, error) {
	now := a.now()
	key := area + "/" + queue + "/" + date.String()
	if !refresh {
		a.slotsMu.Lock()
		memo, ok := a.slotsMemo[key]
		a.slotsMu.Unlock()
		if ok && now.Sub(memo.at) < slotsCooldown {
			notice := fmt.Sprintf("Cortesía: la consulta de esta gestión se hizo hace %s; se sirve esa respuesta y no se repite la petición antes de 2 minutos.", fmtDuration(now.Sub(memo.at)))
			return citaSlotsAnswer{Slots: memo.res.Slots, RetrievedAt: memo.retrievedAt, Stale: memo.stale, Courtesy: &notice}, nil
		}
	}
	list, err := a.cita.Slots(ctx, area, queue, date, cita.Query{Refresh: refresh, Offline: offline})
	if err != nil {
		return citaSlotsAnswer{}, err
	}
	a.slotsMu.Lock()
	a.slotsMemo[key] = slotsEntry{at: now, res: SlotsResult{Slots: list.Slots}, stale: list.Stale, retrievedAt: list.RetrievedAt}
	a.slotsMu.Unlock()
	return citaSlotsAnswer{Slots: list.Slots, RetrievedAt: list.RetrievedAt, Stale: list.Stale}, nil
}

// walkDay is one consulted day of the horizon: the day and the free slots
// the source answered for it (empty answers do not become walk days).
type walkDay struct {
	date  model.Date
	slots []model.AppointmentSlot
}

// slotsEntry is the stored answer of one availability consultation, the
// memory the courtesy of T5 serves from. It keeps the fetch instant and the
// staleness of the original answer, so a courtesy hit reports the same
// freshness the request did instead of a freshly minted one.
type slotsEntry struct {
	at          time.Time
	res         SlotsResult
	retrievedAt time.Time
	stale       bool
}

// citaWalk consults the days of one gestión from `from` to the end of the
// bounded range: the source has no days endpoint (SPIKE-01 §3), so the only
// honest walk is one availability request per day, in order, one at a time
// (P-06; the per-host slot of httpx serializes them), each under the
// courtesy of T5. The pair is validated against the listing before the
// first request, and the walk is bounded by the gestión's own maxCitas
// horizon — no loop can run past it — or by the stop the caller gives.
func (a *App) citaWalk(ctx context.Context, area, queue string, from model.Date, until *model.Date, refresh, offline bool, stop func(walkDay) bool) (horizon int, days []walkDay, retrieved time.Time, stale bool, courtesy *string, err error) {
	areas, err := a.cita.Areas(ctx, cita.Query{Offline: offline})
	if err != nil {
		return 0, nil, retrieved, stale, nil, err
	}
	if !hasArea(areas.Areas, area) {
		return 0, nil, retrieved, stale, nil, unknownAreaError(area, areas.Areas)
	}
	gestiones, err := a.cita.Gestiones(ctx, area, cita.Query{Refresh: refresh, Offline: offline})
	if err != nil {
		return 0, nil, retrieved, stale, nil, err
	}
	g, ok := gestionOf(gestiones, queue)
	if !ok {
		return 0, nil, retrieved, stale, nil, unknownQueueError(area, queue, gestiones.Gestiones)
	}
	if g.DaysAhead == nil {
		e := errs.Newf(errs.TypeSourceChanged,
			"La gestión %s-%s no declara su horizonte de cita previa (maxCitas), así que no se puede recorrer día a día sin inventar un límite. Mira docs/sources.md#cita y abre la issue si la fuente cambió.", area, queue)
		e.Detail = "https://github.com/aam9063/alicante-cli/issues/new?title=La+fuente+de+cita+previa+cambi%C3%B3"
		return 0, nil, retrieved, stale, nil, e
	}
	horizon = *g.DaysAhead
	// The last day a person can book is the gestión's horizon from today,
	// never from --from: a start moved forward cannot widen the window the
	// source publishes (P-04), and it cannot make the walk ask days the
	// source would answer with an empty list.
	lastDay := a.now().In(model.Madrid()).AddDate(0, 0, horizon)
	last := model.NewDate(lastDay.Year(), lastDay.Month(), lastDay.Day())
	if from.Time().After(last.Time()) && from.Time().After(tomorrowOf(a.now()).Time()) {
		// Only a --from starts later than tomorrow.
		return horizon, nil, retrieved, stale, nil, errs.Newf(errs.TypeUsage,
			"La fecha --from %s queda fuera del horizonte de la gestión %s-%s, que abre citas con %d días de antelación: el último día consultable es el %s.",
			from.String(), area, queue, horizon, last.String())
	}
	for i := 0; i < horizon; i++ {
		t := from.Time().AddDate(0, 0, i)
		date := model.NewDate(t.Year(), t.Month(), t.Day())
		if date.Time().After(last.Time()) {
			// --from cannot move the end of the horizon.
			break
		}
		if until != nil && date.Time().After(until.Time()) {
			// --before is inclusive: the walk stops after that day.
			break
		}
		ans, ferr := a.citaSlots(ctx, area, queue, date, refresh, offline)
		if ferr != nil {
			return horizon, days, retrieved, stale, courtesy, ferr
		}
		if ans.RetrievedAt.After(retrieved) {
			retrieved = ans.RetrievedAt
		}
		stale = stale || ans.Stale
		if ans.Courtesy != nil {
			courtesy = ans.Courtesy
		}
		day := walkDay{date: date, slots: ans.Slots}
		if len(day.slots) > 0 {
			days = append(days, day)
		}
		if stop != nil && stop(day) {
			break
		}
	}
	if retrieved.IsZero() {
		// No day was asked: the answer rests on the listing of gestiones.
		retrieved, stale = gestiones.RetrievedAt, gestiones.Stale
	}
	return horizon, days, retrieved, stale, courtesy, nil
}

// WithCitaSource replaces the cita source (tests).
func WithCitaSource(s CitaSource) Option {
	return func(a *App) { a.cita = s }
}

// AppointmentServices lists the gestiones with online booking: the áreas of
// /servicio joined with the gestiones /cola answers for each one. One
// polite fetch at a time (P-06, the per-host slot of httpx serializes them),
// the gestiones of an área without gestiones simply do not appear, and an
// existing área without gestiones is an empty success. An área the listing
// does not name is the honest-range answer, never an empty list that would
// read as "no gestiones".
func (a *App) AppointmentServices(ctx context.Context, q ServicesQuery) (ServicesResult, error) {
	if q.Limit < 0 {
		return ServicesResult{}, limitError()
	}
	areas, err := a.cita.Areas(ctx, cita.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return ServicesResult{}, err
	}
	// The listing order is stable: by area id, then by queue id, so two
	// runs of the same day render the same text.
	sort.Slice(areas.Areas, func(i, j int) bool { return areas.Areas[i].ID < areas.Areas[j].ID })
	if q.Area != "" && !hasArea(areas.Areas, q.Area) {
		return ServicesResult{}, unknownAreaError(q.Area, areas.Areas)
	}
	asked := areas.Areas
	if q.Area != "" {
		asked = areasOf(areas.Areas, q.Area)
	}
	services := make([]model.AppointmentService, 0, len(asked))
	retrieved := areas.RetrievedAt
	stale := areas.Stale
	for _, area := range asked {
		gestiones, err := a.cita.Gestiones(ctx, area.ID, cita.Query{Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			return ServicesResult{}, err
		}
		if gestiones.RetrievedAt.After(retrieved) {
			retrieved = gestiones.RetrievedAt
		}
		stale = stale || gestiones.Stale
		for _, g := range gestiones.Gestiones {
			services = append(services, buildService(area, g, gestiones.RetrievedAt))
		}
	}
	meta := output.Meta{
		Source:      cita.SourceID,
		SourceURL:   cita.APIURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Stale:       stale,
		Attribution: attribution,
	}
	return ServicesResult{Services: cut(services, q.Limit), Meta: meta.WithAge(a.now())}, nil
}

// buildService composes one AppointmentService from its área and its
// gestión: the office, phone and email come from the /servicio record, the
// rest from the /cola record (SPIKE-01 §3).
func buildService(area cita.Area, g cita.Gestion, at time.Time) model.AppointmentService {
	return model.AppointmentService{
		Base: model.Base{
			ID:          "cita-" + area.ID + "-" + g.QueueID,
			Source:      cita.SourceID,
			SourceURL:   cita.APIURL,
			RetrievedAt: at,
		},
		AreaID:      area.ID,
		QueueID:     g.QueueID,
		Area:        area.Name,
		Name:        g.Name,
		Description: g.Description,
		Office:      area.Office,
		Phone:       area.Phone,
		Email:       area.Email,
		PhoneOnly:   g.PhoneOnly,
		DaysAhead:   g.DaysAhead,
		NeedsReason: g.NeedsReason,
	}
}

// limitError is the usage error of a negative --limit, shared by the four
// ways of the row.
func limitError() *errs.Error {
	return errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
}

// cut applies the --limit of the query to a result slice, leaving it
// untouched when the limit is zero (the documented "no limit") and never
// panicking on a limit larger than the slice.
func cut[T any](list []T, limit int) []T {
	if limit <= 0 || len(list) <= limit {
		return list
	}
	return list[:limit]
}

// hasArea reports whether the listing names that área.
func hasArea(areas []cita.Area, id string) bool {
	for _, a := range areas {
		if a.ID == id {
			return true
		}
	}
	return false
}

// areasOf keeps only the asked área.
func areasOf(areas []cita.Area, id string) []cita.Area {
	for _, a := range areas {
		if a.ID == id {
			return []cita.Area{a}
		}
	}
	return nil
}

// unknownAreaError is the honest answer for an área the listing does not
// name: the error names the área asked for and the valid ones, so the
// answer can never read as "área without gestiones".
func unknownAreaError(asked string, areas []cita.Area) *errs.Error {
	names := make([]string, 0, len(areas))
	for _, a := range areas {
		names = append(names, a.ID+" "+a.Name)
	}
	e := errs.Newf(errs.TypeNotFound,
		"El área de cita previa %q no existe. Las áreas con cita previa son: %s.",
		asked, strings.Join(names, ", "))
	e.Detail = fmt.Sprintf("áreas de /servicio: %v", areaIDs(areas))
	return e
}

// areaIDs lists the ids of the áreas, for the error detail.
func areaIDs(areas []cita.Area) []string {
	ids := make([]string, 0, len(areas))
	for _, a := range areas {
		ids = append(ids, a.ID)
	}
	return ids
}

// AppointmentSlots answers the free times of one day of one gestión
// (SPIKE-01 §3.4): an empty day is an empty success, never an error (T5),
// and the availability of the same gestión and day is not asked again
// within two minutes: the stored answer is served with a notice instead
// (T5, the courtesy rides on the injected clock). --refresh is the explicit
// will to reconsult, so it bypasses the memo, and the answer it fetches is
// stored too, so the next courtesy call serves the fresh response and not
// the older one the memo still held.
//
// Before the availability endpoint is asked, the área is validated against
// the listing: an unknown pair gets the same not_found answer
// AppointmentServices gives for an unknown --area, never a lookup miss
// dressed as an empty day. The validation rides the listing's own 24 h
// cache (it costs nothing for a process that already listed the gestiones)
// and does not propagate --refresh: that flag is the will to reconsult the
// availability, not the listing.
func (a *App) AppointmentSlots(ctx context.Context, q SlotsQuery) (SlotsResult, error) {
	if q.Limit < 0 {
		return SlotsResult{}, limitError()
	}
	areas, err := a.cita.Areas(ctx, cita.Query{Offline: q.Offline})
	if err != nil {
		return SlotsResult{}, err
	}
	if !hasArea(areas.Areas, q.Area) {
		return SlotsResult{}, unknownAreaError(q.Area, areas.Areas)
	}
	ans, err := a.citaSlots(ctx, q.Area, q.Queue, q.Date, q.Refresh, q.Offline)
	if err != nil {
		return SlotsResult{}, err
	}
	return SlotsResult{
		AreaID:  q.Area,
		QueueID: q.Queue,
		Date:    q.Date,
		Slots:   cut(ans.Slots, q.Limit),
		Meta: output.Meta{
			Source:      cita.SourceID,
			SourceURL:   cita.APIURL,
			RetrievedAt: ans.RetrievedAt.Format(time.RFC3339),
			Stale:       ans.Stale,
			Attribution: attribution,
			Notice:      ans.Courtesy,
		}.WithAge(a.now()),
	}, nil
}

// gestionOf finds the gestión of one queue id in the listing.
func gestionOf(list cita.GestionList, queueID string) (cita.Gestion, bool) {
	for _, g := range list.Gestiones {
		if g.QueueID == queueID {
			return g, true
		}
	}
	return cita.Gestion{}, false
}

// unknownQueueError is the honest answer for a queue the listing of its
// área does not name: the walk needs the gestión's own horizon, so an
// unknown queue can never read as an empty walk (same rule the --area of
// the listing follows).
func unknownQueueError(area, queue string, gestiones []cita.Gestion) *errs.Error {
	if len(gestiones) == 0 {
		// An área whose own listing is empty cannot phrase «son: .»: the
		// honest answer says the área carries no gestión at all.
		return errs.Newf(errs.TypeNotFound,
			"La gestión %s-%s de cita previa no existe. El área %s no tiene gestiones con cita previa (su listado /cola no devuelve ninguna).",
			area, queue, area)
	}
	names := make([]string, 0, len(gestiones))
	for _, g := range gestiones {
		names = append(names, area+"-"+g.QueueID+" "+g.Name)
	}
	e := errs.Newf(errs.TypeNotFound,
		"La gestión %s-%s de cita previa no existe. Las gestiones del área %s son: %s.",
		area, queue, area, strings.Join(names, ", "))
	return e
}

// tomorrowOf is the default start of the walks: tomorrow with the injected
// clock, the first day a person can still book. The days are those of the
// office, whatever the zone of the machine.
func tomorrowOf(now time.Time) model.Date {
	t := now.In(model.Madrid()).AddDate(0, 0, 1)
	return model.NewDate(t.Year(), t.Month(), t.Day())
}

// AppointmentDays answers the days with hueco of one gestión (CITA-02):
// the walk starts at --from (tomorrow with the injected clock when absent)
// and covers the gestión's own horizon, one availability request per day.
// Only the days with at least one free hour become AppointmentDay entities;
// an empty walk is a success with a notice that names the horizon and the
// start, never an error (T5).
func (a *App) AppointmentDays(ctx context.Context, q DaysQuery) (DaysResult, error) {
	if q.Limit < 0 {
		return DaysResult{}, limitError()
	}
	tomorrow := tomorrowOf(a.now())
	if q.From != nil && q.From.Time().Before(tomorrow.Time()) {
		// Same rule the --before of `cita proxima` follows: a --from earlier
		// than tomorrow contradicts the question and is refused as usage,
		// before the first request, naming the date and the first day the
		// walk could consult.
		return DaysResult{}, errs.Newf(errs.TypeUsage,
			"La fecha --from %s es anterior al primer día consultable (el %s): el recorrido de los días empieza mañana.",
			q.From.String(), tomorrow.String())
	}
	start := q.From
	if start == nil {
		start = &tomorrow
	}
	horizon, walked, retrieved, stale, courtesy, err := a.citaWalk(ctx, q.Area, q.Queue, *start, nil, q.Refresh, q.Offline, nil)
	if err != nil {
		return DaysResult{}, err
	}
	days := make([]model.AppointmentDay, 0, len(walked))
	for _, w := range walked {
		days = append(days, model.AppointmentDay{
			Base: model.Base{
				ID:          fmt.Sprintf("cita-dia-%s-%s-%s", q.Area, q.Queue, w.date.String()),
				Source:      cita.SourceID,
				SourceURL:   cita.APIURL,
				RetrievedAt: retrieved,
			},
			AreaID:    q.Area,
			QueueID:   q.Queue,
			Date:      w.date,
			FreeCount: len(w.slots),
		})
	}
	meta := output.Meta{
		Source:      cita.SourceID,
		SourceURL:   cita.APIURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Stale:       stale,
		Attribution: attribution,
	}
	if len(days) == 0 {
		notice := fmt.Sprintf("Ningún día con hueco desde el %s: la gestión abre citas con %d días de antelación.", start.String(), horizon)
		meta.Notice = &notice
	} else if courtesy != nil {
		meta.Notice = courtesy
	}
	return DaysResult{
		AreaID: q.Area, QueueID: q.Queue, From: *start, Horizon: &horizon,
		Days: cut(days, q.Limit), Meta: meta.WithAge(a.now()),
	}, nil
}

// nextBoundary is 14:00: --morning takes the hours before it and
// --afternoon from it on. It is our own reading of «por la mañana» and
// «por la tarde», documented in the help of `cita proxima`.
const nextBoundary = "14:00"

// firstMatchingSlot returns the first slot that passes the morning and
// afternoon filters, or nil when none does. Clock is a zero-padded HH:MM
// string, so the lexicographic order is the time order.
func firstMatchingSlot(slots []model.AppointmentSlot, morning, afternoon bool) *model.AppointmentSlot {
	for i := range slots {
		s := &slots[i]
		if morning && !(string(s.Time) < nextBoundary) {
			continue
		}
		if afternoon && !(string(s.Time) >= nextBoundary) {
			continue
		}
		return s
	}
	return nil
}

// AppointmentNext answers the first hueco that fits (CITA-02): the walk of
// AppointmentDays with an early stop on the first day with a matching slot.
// --morning takes the hours before 14:00 and --afternoon from 14:00 on;
// both at once is a usage error. --before bounds the walk (inclusive); a
// --before earlier than the start of the walk contradicts the question and
// is refused as usage. A walk with no match is an empty success with a
// notice that names what bounded the search.
func (a *App) AppointmentNext(ctx context.Context, q NextQuery) (NextResult, error) {
	if q.Morning && q.Afternoon {
		return NextResult{}, errs.New(errs.TypeUsage, "Las opciones --morning y --afternoon son excluyentes: elige una de las dos.")
	}
	tomorrow := tomorrowOf(a.now())
	if q.Before != nil && q.Before.Time().Before(tomorrow.Time()) {
		return NextResult{}, errs.Newf(errs.TypeUsage,
			"La fecha --before %s es anterior al inicio de la búsqueda (el %s). El primer día que se consulta es mañana.", q.Before.String(), tomorrow.String())
	}
	// The stop of the walk: the first day whose slots hold a match. The
	// filters are re-checked after the walk, because a day can hold slots
	// and still not carry the asked part of the day.
	stop := func(w walkDay) bool { return firstMatchingSlot(w.slots, q.Morning, q.Afternoon) != nil }
	horizon, walked, retrieved, stale, courtesy, err := a.citaWalk(ctx, q.Area, q.Queue, tomorrow, q.Before, q.Refresh, q.Offline, stop)
	if err != nil {
		return NextResult{}, err
	}
	var slot *model.AppointmentSlot
	for _, w := range walked {
		if s := firstMatchingSlot(w.slots, q.Morning, q.Afternoon); s != nil {
			found := *s
			slot = &found
			break
		}
	}
	meta := output.Meta{
		Source:      cita.SourceID,
		SourceURL:   cita.APIURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Stale:       stale,
		Attribution: attribution,
	}
	if slot == nil {
		what := "hueco"
		if q.Morning {
			what = "mañana con hueco"
		} else if q.Afternoon {
			what = "tarde con hueco"
		}
		var notice string
		if q.Before != nil {
			notice = fmt.Sprintf("No hay %s antes del %s (--before).", what, q.Before.String())
		} else {
			notice = fmt.Sprintf("No hay %s en el horizonte de la gestión (%d días desde el %s).", what, horizon, tomorrow.String())
		}
		meta.Notice = &notice
	} else if courtesy != nil {
		meta.Notice = courtesy
	}
	return NextResult{AreaID: q.Area, QueueID: q.Queue, Slot: slot, Meta: meta.WithAge(a.now())}, nil
}

// fmtDuration phrases a short duration for the courtesy notice.
func fmtDuration(d time.Duration) string {
	seconds := int(d / time.Second)
	if seconds < 60 {
		return fmt.Sprintf("%d segundos", seconds)
	}
	return fmt.Sprintf("%d min %d s", seconds/60, seconds%60)
}
