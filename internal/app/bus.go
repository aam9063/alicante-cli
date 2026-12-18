package app

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/movilidad"
)

// This file answers `bus` (MOV-01): the stops, the scheduled times and the
// routes of the urban bus, out of the GTFS of the NAP dataset 1392 that the
// two-step client of internal/source/movilidad downloads. The NAP publishes
// no GTFS-Realtime: what the use case serves is the published timetable and
// nothing else, and the notice says so (MOV-01 S9). The presentation layer
// never talks to the source package (AGENTS.md §5.1), and the use case keeps
// nothing beyond the returned structs.

// BusSource is the fetch interface of the two-step NAP feed the use case
// needs; the real implementation lives in internal/source/movilidad.
type BusSource interface {
	Fetch(ctx context.Context, q movilidad.BusQuery) (movilidad.Feed, error)
}

// busBaseURLEnv is the environment variable the fetch harness uses to point
// the bus source at a local fixture server (AGENTS.md §2: `make e2e`).
const busBaseURLEnv = "ALICANTE_BASE_URL_BUS"

// busAttribution says who publishes the data and what the licence asks for
// (MOV-01 S9): the NAP LDA asks the reuse to carry the attribution
// «Powered by MITRAMS» with its link; the licence conditions of the operator
// itself are not published.
const busAttribution = "Horario del bus urbano: conjunto 1392 del NAP, publicado por Vectalia / UTE MIA · atribución «Powered by MITRAMS» · https://nap.transportes.gob.es/ConjuntoDato/Detail/1392"

// busNoticeTimetable and busNoticeLicence are the two sentences every `bus`
// answer carries in its notice (MOV-01 S9): the times are the published
// timetable, not real time, and the attribution the licence asks for is
// named with its link, together with the absence of the operator's own
// conditions.
const (
	busNoticeTimetable = "Los tiempos son los del horario publicado (GTFS), no llegadas en tiempo real: el conjunto 1392 del NAP no publica GTFS-Realtime."
	busNoticeLicence   = "El horario lo publica Vectalia / UTE MIA en el NAP; la reutilización lleva la atribución «Powered by MITRAMS» (https://nap.transportes.gob.es/ConjuntoDato/Detail/1392) y las condiciones propias del operador no están publicadas."
)

// BusStopsQuery is the query of `bus stops` (MOV-01).
type BusStopsQuery struct {
	// Grep is --grep: a plain-text substring over the stop name, never a
	// regex (§5.2).
	Grep string
	// Limit caps the number of stops served (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// BusArrivalsQuery is the query of `bus arrivals --stop PARADA` (MOV-01):
// the next scheduled times of one stop for the day of service, from the
// reference hour on.
type BusArrivalsQuery struct {
	// Stop is --stop: the stop id of the timetable (the one `bus stops`
	// lists), or a text that matches exactly one stop by name.
	Stop string
	// At is --at: the reference hour of the view (HH:MM). Nil means the
	// time of the app clock.
	At *model.Clock
	// Limit caps the number of departures served (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// BusRouteQuery is the query of `bus route CODIGO` (MOV-01): one line of the
// timetable with its stops, matched by its short name or its route id.
type BusRouteQuery struct {
	// Route is the code the person asked for: the route_short_name of the
	// line, or its route_id.
	Route string
	// Limit caps the number of stops served (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// BusStopsResult holds the stops of the listing with the response meta.
type BusStopsResult struct {
	Stops []BusStop
	Meta  output.Meta
}

// BusArrivalsResult holds the stop asked for, its next scheduled times and
// the response meta.
type BusArrivalsResult struct {
	// Stop is the stop the departures belong to, with its routes.
	Stop BusStop
	// Departures are the next passes of the day of service, from the
	// reference time on.
	Departures []BusArrival
	// NoServiceToday says the calendar of the timetable gives the stop no
	// service today, so the readable output names the reason of the empty
	// answer instead of presenting it as the end of the timetable.
	NoServiceToday bool
	// Truncated says the departures were cut by --limit.
	Truncated bool
	Meta      output.Meta
}

// BusRouteResult holds the route asked for, its stops and the response meta.
type BusRouteResult struct {
	// Route is the line the answer serves.
	Route BusRoute
	// Stops are the stops the line serves, in the order the timetable
	// traverses them.
	Stops []BusStop
	// Truncated says the stops were cut by --limit.
	Truncated bool
	Meta      output.Meta
}

// BusRoute is one line of the timetable as routes.txt publishes it.
type BusRoute struct {
	ID        string  `json:"id"`
	ShortName string  `json:"short_name"`
	LongName  string  `json:"long_name"`
	Color     *string `json:"color"`
	TextColor *string `json:"text_color"`
}

// BusStop is one stop of the timetable as stops.txt publishes it, with the
// routes that pass by it.
type BusStop struct {
	// ID is the stop_id of the timetable.
	ID string `json:"id"`
	// Source, SourceURL, RetrievedAt are the base fields every normalized
	// object carries (ARRANQUE §4).
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// Name is the stop_name the timetable publishes, byte for byte (P-04).
	Name string `json:"name"`
	// Lat and Lon are the stop position the timetable publishes.
	Lat *float64 `json:"lat"`
	Lon *float64 `json:"lon"`
	// Zone is the zone_id the timetable publishes; null when the feed
	// leaves it out.
	Zone *string `json:"zone"`
	// Routes are the routes of the timetable that pass by the stop,
	// ordered by short name.
	Routes []BusRoute `json:"routes"`
}

// BusArrival is one passing of a trip by a stop, as stop_times.txt and
// trips.txt publish it: the line, the headsign and the schedule time
// (MOV-01 S9: nothing computed, no delay, no position).
type BusArrival struct {
	// ID is the stable identity of the passing: trip, stop and sequence of
	// the timetable, joined the way the feed names them.
	ID string `json:"id"`
	// Source, SourceURL, RetrievedAt are the base fields every normalized
	// object carries (ARRANQUE §4).
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// StopID and StopName are the stop the passing happens at.
	StopID   string `json:"stop_id"`
	StopName string `json:"stop_name"`
	// TripID is the trip of the timetable the passing belongs to.
	TripID string `json:"trip_id"`
	// Line is the route_short_name of the trip.
	Line string `json:"line"`
	// Headsign is the trip_headsign the sign carries.
	Headsign string `json:"headsign"`
	// ArrivalTime and DepartureTime are the schedule times of the passing,
	// in the HH:MM form of the contract; a run that crosses midnight keeps
	// the schedule hour the feed publishes (24, 25...).
	ArrivalTime   string `json:"arrival_time"`
	DepartureTime string `json:"departure_time"`
}

// WithBusSource replaces the bus source (tests).
func WithBusSource(s BusSource) Option {
	return func(a *App) { a.bus = s }
}

// BusStops answers `bus stops` (MOV-01): one two-step fetch of the feed
// (P-06), the text filter of the query applied over what was read, and the
// meta block with source, freshness and notice (P-05, P-08). A filter that
// matches nothing is an empty success with its notice, never an error.
func (a *App) BusStops(ctx context.Context, q BusStopsQuery) (BusStopsResult, error) {
	if q.Limit < 0 {
		return BusStopsResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	feed, err := a.bus.Fetch(ctx, movilidad.BusQuery{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return BusStopsResult{}, err
	}
	stops := make([]BusStop, 0, len(feed.Stops))
	for _, src := range feed.Stops {
		if !tramStopMatches(src.Name, q.Grep) {
			continue
		}
		stops = append(stops, mapBusStop(src, feed))
	}
	sort.SliceStable(stops, func(i, j int) bool {
		return strings.ToLower(stops[i].Name) < strings.ToLower(stops[j].Name)
	})
	limitReached := false
	if q.Limit > 0 && len(stops) > q.Limit {
		limitReached = true
		stops = stops[:q.Limit]
	}
	meta := output.Meta{
		Source:      movilidad.SourceID,
		SourceURL:   movilidad.BusDatasetURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: busAttribution,
		Notice:      busStopsNotice(q, limitReached, q.Grep != "" && len(stops) == 0),
	}
	meta = meta.WithAge(a.now())
	return BusStopsResult{Stops: stops, Meta: meta}, nil
}

// BusArrivals answers `bus arrivals --stop PARADA` (MOV-01): the next
// scheduled times of one stop for the day of service, from the reference
// hour on (S9: the published timetable, never real time). The stop is
// resolved by id, or by a text that matches exactly one name; a stop that
// matches nothing is not_found (exit 4), and a text that matches several is
// a usage error that asks for the id.
func (a *App) BusArrivals(ctx context.Context, q BusArrivalsQuery) (BusArrivalsResult, error) {
	if q.Limit < 0 {
		return BusArrivalsResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	feed, err := a.bus.Fetch(ctx, movilidad.BusQuery{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return BusArrivalsResult{}, err
	}
	src, err := busResolveStop(feed, q.Stop)
	if err != nil {
		return BusArrivalsResult{}, err
	}
	now := a.now().In(model.Madrid())
	atMinutes, atFromFlag := tramReferenceTime(now, q.At)
	serviceYMD := now.Format("20060102")
	servicesToday := tramServicesToday(feed, serviceYMD)
	deps := busDepartures(src, feed, servicesToday, atMinutes, feed.RetrievedAt)
	truncated := false
	if q.Limit > 0 && len(deps) > q.Limit {
		deps = deps[:q.Limit]
		truncated = true
	}
	meta := output.Meta{
		Source:      movilidad.SourceID,
		SourceURL:   movilidad.BusDatasetURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: busAttribution,
		Notice: busArrivalsNotice(q.Stop, feed, serviceYMD, atMinutes, atFromFlag,
			truncated, len(deps) == 0 && busStopHasPassesToday(src, feed, servicesToday)),
	}
	meta = meta.WithAge(a.now())
	return BusArrivalsResult{
		Stop:           mapBusStop(src, feed),
		Departures:     deps,
		NoServiceToday: len(deps) == 0 && !busStopHasPassesToday(src, feed, servicesToday),
		Truncated:      truncated,
		Meta:           meta,
	}, nil
}

// BusRoute answers `bus route CODIGO` (MOV-01): one line of the timetable
// with the stops it serves, in the order the timetable traverses them. The
// code is matched against the route id and the short name; a code that
// matches nothing is not_found (exit 4), and a short name that matches
// several route ids of the feed is a usage error that names the candidates.
func (a *App) BusRoute(ctx context.Context, q BusRouteQuery) (BusRouteResult, error) {
	if q.Limit < 0 {
		return BusRouteResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	if strings.TrimSpace(q.Route) == "" {
		return BusRouteResult{}, errs.New(errs.TypeUsage, "Indica la línea: `bus route CODIGO` (el nombre corto de la línea, o el código de ruta del horario).")
	}
	feed, err := a.bus.Fetch(ctx, movilidad.BusQuery{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return BusRouteResult{}, err
	}
	routeID, err := busResolveRoute(feed, q.Route)
	if err != nil {
		return BusRouteResult{}, err
	}
	route, _ := feed.Route(routeID)
	stops := busRouteStops(routeID, feed)
	limitReached := false
	if q.Limit > 0 && len(stops) > q.Limit {
		stops = stops[:q.Limit]
		limitReached = true
	}
	meta := output.Meta{
		Source:      movilidad.SourceID,
		SourceURL:   movilidad.BusDatasetURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: busAttribution,
		Notice:      busRouteNotice(route, limitReached),
	}
	meta = meta.WithAge(a.now())
	return BusRouteResult{Route: mapBusRoute(route), Stops: stops, Truncated: limitReached, Meta: meta}, nil
}

// busResolveStop finds the stop the arrivals query asks for: the exact
// stop_id first, then a single name match. A text that matches nothing is
// not_found (exit 4); a text that matches several stops is a usage error
// that names the count and the way out.
func busResolveStop(feed movilidad.Feed, stop string) (movilidad.Stop, error) {
	if strings.TrimSpace(stop) == "" {
		return movilidad.Stop{}, errs.New(errs.TypeUsage, "Indica la parada: `bus arrivals --stop PARADA` (el identificador que lista `bus stops`).")
	}
	if src, ok := feed.Stop(stop); ok {
		return src, nil
	}
	var matches []movilidad.Stop
	for _, src := range feed.Stops {
		if tramStopMatches(src.Name, stop) {
			matches = append(matches, src)
		}
	}
	switch len(matches) {
	case 0:
		return movilidad.Stop{}, errs.Newf(errs.TypeNotFound,
			"Ninguna parada del horario del bus casa con «%s»: mira los identificadores en `bus stops`.", stop)
	case 1:
		return matches[0], nil
	default:
		return movilidad.Stop{}, errs.Newf(errs.TypeUsage,
			"El texto «%s» casa con %d paradas del horario: indica el identificador exacto de `bus stops`.", stop, len(matches))
	}
}

// busResolveRoute finds the route the query asks for: the exact route_id
// first, then the short name. A short name that matches several route ids
// (two variants of the same line in the feed) is a usage error that names
// the candidates instead of picking one silently; a code that matches
// nothing is not_found (exit 4).
func busResolveRoute(feed movilidad.Feed, route string) (string, error) {
	if src, ok := feed.Route(route); ok {
		return src.ID, nil
	}
	var ids []string
	for _, src := range feed.Routes {
		if strings.EqualFold(src.ShortName, route) {
			ids = append(ids, src.ID)
		}
	}
	switch len(ids) {
	case 0:
		return "", errs.Newf(errs.TypeNotFound,
			"El código «%s» no casa con ninguna línea del horario del bus: mira los códigos en `bus stops`.", route)
	case 1:
		return ids[0], nil
	default:
		return "", errs.Newf(errs.TypeUsage,
			"El nombre corto «%s» casa con %d rutas del horario (%s): indica el código de ruta exacto.",
			route, len(ids), strings.Join(ids, ", "))
	}
}

// mapBusStop carries one stop of the timetable onto the entity of the
// answer, with the routes that pass by it (the field-for-field copy of the
// feed, P-04).
func mapBusStop(src movilidad.Stop, feed movilidad.Feed) BusStop {
	stop := BusStop{
		ID:          src.ID,
		Source:      movilidad.SourceID,
		SourceURL:   movilidad.BusDatasetURL,
		RetrievedAt: feed.RetrievedAt,
		Name:        src.Name,
		Lat:         src.Lat,
		Lon:         src.Lon,
		Zone:        src.Zone,
		Routes:      []BusRoute{},
	}
	seen := map[string]bool{}
	for _, st := range feed.StopTimes[src.ID] {
		trip, ok := feed.Trips[st.TripID]
		if !ok {
			continue
		}
		if seen[trip.RouteID] {
			continue
		}
		seen[trip.RouteID] = true
		if route, ok := feed.Route(trip.RouteID); ok {
			stop.Routes = append(stop.Routes, mapBusRoute(route))
		}
	}
	sort.SliceStable(stop.Routes, func(i, j int) bool {
		return tramLineKey(stop.Routes[i].ShortName) < tramLineKey(stop.Routes[j].ShortName)
	})
	return stop
}

// mapBusRoute carries one route of the timetable onto the entity of the
// answer; the colors stay null when the feed leaves them out (P-04).
func mapBusRoute(src movilidad.Route) BusRoute {
	route := BusRoute{
		ID:        src.ID,
		ShortName: src.ShortName,
		LongName:  src.LongName,
	}
	if src.Color != "" {
		color := src.Color
		route.Color = &color
	}
	if src.TextColor != "" {
		text := src.TextColor
		route.TextColor = &text
	}
	return route
}

// busDepartures reads the next scheduled passes of one stop out of the
// timetable: the ones of the day of service, from the reference time on
// (S9). The times are the ones stop_times.txt publishes — the minutes of
// the schedule, floored to HH:MM, with the runs that cross midnight keeping
// their schedule hour (24, 25...).
func busDepartures(src movilidad.Stop, feed movilidad.Feed, servicesToday map[string]bool, atMinutes int, retrieved time.Time) []BusArrival {
	times, ok := feed.StopTimes[src.ID]
	if !ok {
		return []BusArrival{}
	}
	deps := make([]BusArrival, 0, len(times))
	for _, st := range times {
		if st.DepartureMinutes < atMinutes {
			continue
		}
		trip, ok := feed.Trips[st.TripID]
		if !ok {
			continue
		}
		if !servicesToday[trip.ServiceID] {
			continue
		}
		line := ""
		if route, ok := feed.Route(trip.RouteID); ok {
			line = route.ShortName
		}
		deps = append(deps, BusArrival{
			ID:            st.TripID + "@" + src.ID + "@" + strconv.Itoa(st.Sequence),
			Source:        movilidad.SourceID,
			SourceURL:     movilidad.BusDatasetURL,
			RetrievedAt:   retrieved,
			StopID:        src.ID,
			StopName:      src.Name,
			TripID:        st.TripID,
			Line:          line,
			Headsign:      trip.Headsign,
			ArrivalTime:   tramHHMM(st.ArrivalMinutes),
			DepartureTime: tramHHMM(st.DepartureMinutes),
		})
	}
	sort.SliceStable(deps, func(i, j int) bool {
		return deps[i].DepartureTime < deps[j].DepartureTime
	})
	return deps
}

// busStopHasPassesToday reports whether the timetable carries any pass of
// today's services at the stop, whatever its hour.
func busStopHasPassesToday(src movilidad.Stop, feed movilidad.Feed, servicesToday map[string]bool) bool {
	for _, st := range feed.StopTimes[src.ID] {
		trip, ok := feed.Trips[st.TripID]
		if !ok {
			continue
		}
		if servicesToday[trip.ServiceID] {
			return true
		}
	}
	return false
}

// busRouteStops collects the stops a route serves, in the order the
// timetable traverses them: the minimum stop sequence the route's trips
// publish at each stop orders the stops, and the stop id breaks ties. The
// parser groups the passes by stop, so the walk reads them back through the
// trips of the route.
func busRouteStops(routeID string, feed movilidad.Feed) []BusStop {
	firstSequence := map[string]int{}
	for stopID, times := range feed.StopTimes {
		for _, st := range times {
			trip, ok := feed.Trips[st.TripID]
			if !ok || trip.RouteID != routeID {
				continue
			}
			if prev, seen := firstSequence[stopID]; !seen || st.Sequence < prev {
				firstSequence[stopID] = st.Sequence
			}
		}
	}
	ids := make([]string, 0, len(firstSequence))
	for id := range firstSequence {
		ids = append(ids, id)
	}
	sort.SliceStable(ids, func(i, j int) bool {
		if firstSequence[ids[i]] != firstSequence[ids[j]] {
			return firstSequence[ids[i]] < firstSequence[ids[j]]
		}
		return ids[i] < ids[j]
	})
	stops := make([]BusStop, 0, len(ids))
	for _, id := range ids {
		if src, ok := feed.Stop(id); ok {
			stops = append(stops, mapBusStop(src, feed))
		}
	}
	return stops
}

// busStopsNotice composes the notice of the listing view: the two fixed
// sentences of S9 and the filters applied over what was read.
func busStopsNotice(q BusStopsQuery, limitReached, grepEmpty bool) *string {
	var parts []string
	parts = append(parts, busNoticeTimetable)
	parts = append(parts, busNoticeLicence)
	if q.Grep != "" {
		parts = append(parts, "Filtro aplicado sobre lo leído: texto «"+q.Grep+"» en el nombre de la parada.")
		if grepEmpty {
			parts = append(parts, "Ninguna parada del horario casa con «"+q.Grep+"».")
		}
	}
	if limitReached {
		parts = append(parts, "El límite pedido se alcanzó (--limit "+strconv.Itoa(q.Limit)+"): la lectura se paró ahí.")
	}
	notice := strings.Join(parts, " ")
	return &notice
}

// busArrivalsNotice composes the notice of the arrivals view: the two fixed
// sentences of S9, the day of service and the reference hour the times are
// read from, and the reason of an empty answer when there is one.
func busArrivalsNotice(stop string, feed movilidad.Feed, serviceYMD string, atMinutes int, atFromFlag, truncated, allPassed bool) *string {
	var parts []string
	parts = append(parts, busNoticeTimetable)
	parts = append(parts, busNoticeLicence)
	at := tramHHMM(atMinutes)
	if atFromFlag {
		parts = append(parts, "La hora de referencia es "+at+" (la pedida con --at).")
	} else {
		parts = append(parts, "La hora de referencia es "+at+" (la del reloj).")
	}
	serviceDay := serviceYMD[0:4] + "-" + serviceYMD[4:6] + "-" + serviceYMD[6:8]
	parts = append(parts, "El día de servicio es "+serviceDay+", según el calendario del propio horario.")
	if len(feed.ServiceDays) > 0 && !tramAnyServiceToday(feed, serviceYMD) {
		parts = append(parts, "Hoy no hay servicio según el calendario del horario.")
	}
	if allPassed {
		parts = append(parts, "Todas las salidas de hoy en la parada quedan detrás de la hora de referencia.")
	}
	if truncated {
		parts = append(parts, "El límite pedido se alcanzó (--limit): la lectura se paró ahí.")
	}
	notice := strings.Join(parts, " ")
	return &notice
}

// busRouteNotice composes the notice of the route view: the two fixed
// sentences of S9, the line served, and the cut when --limit reached it.
func busRouteNotice(route movilidad.Route, limitReached bool) *string {
	var parts []string
	parts = append(parts, busNoticeTimetable)
	parts = append(parts, busNoticeLicence)
	name := route.ShortName
	if route.LongName != "" {
		name = route.ShortName + " (" + route.LongName + ")"
	}
	parts = append(parts, "Línea servida: "+name+".")
	if limitReached {
		parts = append(parts, "El límite pedido se alcanzó (--limit): la lectura se paró ahí.")
	}
	notice := strings.Join(parts, " ")
	return &notice
}
