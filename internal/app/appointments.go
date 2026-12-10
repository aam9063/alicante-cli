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
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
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

// slotsEntry is the stored answer of one availability consultation, the
// memory the courtesy of T5 serves from.
type slotsEntry struct {
	at  time.Time
	res SlotsResult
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
	return ServicesResult{Services: services, Meta: meta.WithAge(a.now())}, nil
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
	areas, err := a.cita.Areas(ctx, cita.Query{Offline: q.Offline})
	if err != nil {
		return SlotsResult{}, err
	}
	if !hasArea(areas.Areas, q.Area) {
		return SlotsResult{}, unknownAreaError(q.Area, areas.Areas)
	}
	key := q.Area + "/" + q.Queue + "/" + q.Date.String()
	now := a.now()
	if !q.Refresh {
		a.slotsMu.Lock()
		memo, ok := a.slotsMemo[key]
		a.slotsMu.Unlock()
		if ok && now.Sub(memo.at) < slotsCooldown {
			res := memo.res
			notice := fmt.Sprintf("Cortesía: la consulta de esta gestión se hizo hace %s; se sirve esa respuesta y no se repite la petición antes de 2 minutos.", fmtDuration(now.Sub(memo.at)))
			res.Meta.Notice = &notice
			res.Meta = res.Meta.WithAge(now)
			return res, nil
		}
	}
	list, err := a.cita.Slots(ctx, q.Area, q.Queue, q.Date, cita.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SlotsResult{}, err
	}
	res := SlotsResult{
		AreaID:  q.Area,
		QueueID: q.Queue,
		Date:    q.Date,
		Slots:   list.Slots,
		Meta: output.Meta{
			Source:      cita.SourceID,
			SourceURL:   cita.APIURL,
			RetrievedAt: list.RetrievedAt.Format(time.RFC3339),
			Stale:       list.Stale,
			Attribution: attribution,
		}.WithAge(now),
	}
	// The fresh answer is stored whatever the cache policy was: after
	// --refresh the courtesy window must serve the fresh response, not
	// the older entry the memo still held.
	a.slotsMu.Lock()
	a.slotsMemo[key] = slotsEntry{at: now, res: res}
	a.slotsMu.Unlock()
	return res, nil
}

// fmtDuration phrases a short duration for the courtesy notice.
func fmtDuration(d time.Duration) string {
	seconds := int(d / time.Second)
	if seconds < 60 {
		return fmt.Sprintf("%d segundos", seconds)
	}
	return fmt.Sprintf("%d min %d s", seconds/60, seconds%60)
}
