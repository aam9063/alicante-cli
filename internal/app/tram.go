package app

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/movilidad"
)

// This file answers `tram` (MOV-02): the stops and the next departures of
// the TRAM, out of the static GTFS timetable the operator publishes in the
// open. The operator publishes no GTFS-Realtime: «próximos» means next by
// the published timetable, and the notice says so (MOV-02 S3). The
// presentation layer never talks to the source package (AGENTS.md §5.1),
// and the use case keeps nothing beyond the returned structs.

// TramSource is the fetch interface of the GTFS timetable the use case
// needs; the real implementation lives in internal/source/tram.
type TramSource interface {
	Fetch(ctx context.Context, q movilidad.Query) (movilidad.Feed, error)
}

// tramBaseURLEnv is the environment variable the fetch harness uses to point
// the tram source at a local fixture server (AGENTS.md §2: `make e2e`).
const tramBaseURLEnv = "ALICANTE_BASE_URL_TRAM"

// tramAttribution says who publishes the data (MOV-02 S8): the operator
// publishes the timetable in the open on its own site; the Ayuntamiento
// publishes none of it, and the license of the feed is not published (the
// legal row is the one of SRC-MOV).
const tramAttribution = "Horario del TRAM: lo publica el operador en tramalicante.es (GTFS)"

// TramQuery is the query of the `tram` command (MOV-02 S4).
type TramQuery struct {
	// Route is --route: the code of the line, matched against the route
	// short name and the route id of the timetable.
	Route string
	// Stop is --stop: a plain-text substring over the stop name, never a
	// regex (§5.2). With it the use case serves the next departures of the
	// matched stops.
	Stop string
	// At is --at: the reference time of the «next departures» view (HH:MM).
	// Nil means the time of the app clock (S4).
	At *model.Clock
	// Limit caps the number of stops served, or the departures of the
	// departures view (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// TramResult holds the stops (and, in the departures view, their
// departures) with the response meta (§6.1).
type TramResult struct {
	Stops []TramStop
	Meta  output.Meta
}

// TramRoute is one route of the timetable as routes.txt publishes it, for
// the routes list of a stop.
type TramRoute struct {
	ID        string  `json:"id"`
	ShortName string  `json:"short_name"`
	LongName  string  `json:"long_name"`
	Color     *string `json:"color"`
	TextColor *string `json:"text_color"`
}

// TramStop is one stop of the timetable as stops.txt publishes it, with the
// routes that pass by it. In the departures view it also carries the
// departures of the day of service; the departures are served as their own
// arrival items in the JSON contract, so the stop never nests them (see
// TramArrival).
type TramStop struct {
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
	// Zone is the zone_id the timetable publishes (the fare zone, with the
	// ticket zone of the TRAM next to it); null when the feed leaves it out.
	Zone *string `json:"zone"`
	// Routes are the routes of the timetable that pass by the stop, ordered
	// by short name.
	Routes []TramRoute `json:"routes"`
	// Departures are the next passes of the day of service, from the
	// reference time on; they are only computed when --stop asks for them,
	// and the command serves them as their own arrival items, so they are
	// not part of the stop item in JSON.
	Departures []TramArrival `json:"-"`
	// HasPassesToday says whether the timetable carries any pass of today's
	// service at the stop, whatever its hour; it lets the readable output
	// tell a day without service apart from a day whose passes are all
	// behind the reference time (MOV-02 S5).
	HasPassesToday bool `json:"-"`
	// DeparturesTruncated says the passes of the stop were cut by --limit,
	// so the readable output never presents a cut as the end of the
	// timetable.
	DeparturesTruncated bool `json:"-"`
}

// TramArrival is one passing of a trip by a stop, as stop_times.txt and
// trips.txt publish it: the line, the headsign and the schedule time (S5:
// nothing computed, no delay, no position).
type TramArrival struct {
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
	// Line is the route_short_name of the trip (1, 2, 3, 4, 5, 9).
	Line string `json:"line"`
	// Headsign is the trip_headsign the sign carries.
	Headsign string `json:"headsign"`
	// ArrivalTime and DepartureTime are the schedule times of the passing,
	// in the HH:MM form of the contract; a run that crosses midnight keeps
	// the schedule hour the feed publishes (24, 25...).
	ArrivalTime   string `json:"arrival_time"`
	DepartureTime string `json:"departure_time"`
}

// WithTramSource replaces the tram source (tests).
func WithTramSource(s TramSource) Option {
	return func(a *App) { a.movilidad = s }
}

// Tram answers `tram` (MOV-02 S4): one polite download of the timetable
// (P-06), the filters of the query applied over what was read, and the meta
// block with source, freshness and notice (P-05, P-08). A stop or a route
// that matches nothing is an empty success with its notice, never an error.
func (a *App) Tram(ctx context.Context, q TramQuery) (TramResult, error) {
	if q.Limit < 0 {
		return TramResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	feed, err := a.movilidad.Fetch(ctx, movilidad.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return TramResult{}, err
	}
	now := a.now().In(model.Madrid())
	atMinutes, atFromFlag := tramReferenceTime(now, q.At)
	serviceYMD := now.Format("20060102")
	servicesToday := tramServicesToday(feed, serviceYMD)

	// --route: the routes whose short name or code matches the query. A
	// code that matches nothing keeps no stop: the answer is empty with its
	// notice, never an error (S4).
	routeFilter, routeWarn := tramRouteFilter(feed, q.Route)
	if routeWarn {
		meta := output.Meta{
			Source:      movilidad.SourceID,
			SourceURL:   movilidad.FeedURL,
			RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
			Stale:       feed.Stale,
			Attribution: tramAttribution,
			Notice:      tramNotice(q, feed, nil, serviceYMD, atMinutes, atFromFlag, routeWarn, false),
		}
		meta = meta.WithAge(a.now())
		return TramResult{Stops: []TramStop{}, Meta: meta}, nil
	}

	// The stops the query keeps, ordered by name for the person reading.
	stops := make([]TramStop, 0, len(feed.Stops))
	for _, src := range feed.Stops {
		if !tramStopMatches(src.Name, q.Stop) {
			continue
		}
		if routeFilter != nil && !tramStopServedBy(src.ID, *routeFilter, feed) {
			continue
		}
		stop := mapTramStop(src, feed)
		if q.Stop != "" {
			stop.Departures = tramDepartures(src, feed, servicesToday, routeFilter, atMinutes, feed.RetrievedAt)
			stop.HasPassesToday = tramStopHasPassesToday(src, feed, servicesToday)
		}
		stops = append(stops, stop)
	}
	sort.SliceStable(stops, func(i, j int) bool {
		return strings.ToLower(stops[i].Name) < strings.ToLower(stops[j].Name)
	})

	// --limit: over the stops of the listing, or over the departures of the
	// departures view, served in stop order (§5.2).
	limitReached := false
	if q.Limit > 0 {
		if q.Stop == "" {
			limitReached = len(stops) > q.Limit
			stops = stops[:min(q.Limit, len(stops))]
		} else {
			left := q.Limit
			for i := range stops {
				if left <= 0 {
					stops[i].Departures = nil
					stops[i].DeparturesTruncated = stops[i].HasPassesToday
					if stops[i].HasPassesToday {
						limitReached = true
					}
					continue
				}
				if len(stops[i].Departures) > left {
					stops[i].Departures = stops[i].Departures[:left]
					stops[i].DeparturesTruncated = true
					limitReached = true
				}
				left -= len(stops[i].Departures)
			}
		}
	}

	meta := output.Meta{
		Source:      movilidad.SourceID,
		SourceURL:   movilidad.FeedURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: tramAttribution,
		Notice:      tramNotice(q, feed, stops, serviceYMD, atMinutes, atFromFlag, routeWarn, limitReached),
	}
	meta = meta.WithAge(a.now())
	return TramResult{Stops: stops, Meta: meta}, nil
}

// mapTramStop carries one stop of the timetable onto the entity of the
// answer, with the routes that pass by it (the field-for-field copy of the
// feed, P-04).
func mapTramStop(src movilidad.Stop, feed movilidad.Feed) TramStop {
	stop := TramStop{
		ID:          src.ID,
		Source:      movilidad.SourceID,
		SourceURL:   movilidad.FeedURL,
		RetrievedAt: feed.RetrievedAt,
		Name:        src.Name,
		Lat:         src.Lat,
		Lon:         src.Lon,
		Zone:        src.Zone,
		Routes:      []TramRoute{},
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
			stop.Routes = append(stop.Routes, mapTramRoute(route))
		}
	}
	sort.SliceStable(stop.Routes, func(i, j int) bool {
		return tramLineKey(stop.Routes[i].ShortName) < tramLineKey(stop.Routes[j].ShortName)
	})
	return stop
}

// mapTramRoute carries one route of the timetable onto the entity of the
// answer; the colors stay null when the feed leaves them out (P-04).
func mapTramRoute(src movilidad.Route) TramRoute {
	route := TramRoute{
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

// tramDepartures reads the next passes of one stop out of the timetable: the
// ones of the day of service, from the reference time on, of the routes the
// query keeps (S4, S5). The times are the ones stop_times.txt publishes —
// the minutes of the schedule, floored to HH:MM, with the runs that cross
// midnight keeping their schedule hour (24, 25...).
func tramDepartures(src movilidad.Stop, feed movilidad.Feed, servicesToday map[string]bool, routeFilter *map[string]bool, atMinutes int, retrieved time.Time) []TramArrival {
	times, ok := feed.StopTimes[src.ID]
	if !ok {
		return []TramArrival{}
	}
	deps := make([]TramArrival, 0, len(times))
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
		if routeFilter != nil && !(*routeFilter)[trip.RouteID] {
			continue
		}
		line := ""
		if route, ok := feed.Route(trip.RouteID); ok {
			line = route.ShortName
		}
		deps = append(deps, TramArrival{
			ID:            st.TripID + "@" + src.ID + "@" + strconv.Itoa(st.Sequence),
			Source:        movilidad.SourceID,
			SourceURL:     movilidad.FeedURL,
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

// tramReferenceTime resolves the reference time of the «next departures»
// view: the --at flag when it is given (already validated as HH:MM by the
// command), the app clock otherwise (S4). The second answer says which one
// applied, for the notice.
func tramReferenceTime(now time.Time, at *model.Clock) (int, bool) {
	if at == nil {
		h, m, _ := now.Clock()
		return h*60 + m, false
	}
	minutes, err := parseClockMinutes(string(*at))
	if err != nil {
		return 0, true
	}
	return minutes, true
}

// parseClockMinutes reads an HH:MM clock into minutes from midnight.
func parseClockMinutes(text string) (int, error) {
	t, err := time.Parse("15:04", text)
	if err != nil {
		return 0, errs.New(errs.TypeUsage, "hora ilegible")
	}
	return t.Hour()*60 + t.Minute(), nil
}

// tramServicesToday collects the services of the feed that run on the
// reference day, calendar.txt and calendar_dates.txt combined (S5).
func tramServicesToday(feed movilidad.Feed, ymd string) map[string]bool {
	services := map[string]bool{}
	for id, days := range feed.ServiceDays {
		if days[ymd] {
			services[id] = true
		}
	}
	return services
}

// tramRouteFilter resolves --route into the set of route ids it keeps: the
// routes whose short name or whose code matches, case-insensitively. nil
// means no filter. The second answer says whether the code matched nothing,
// for the notice (S4: a route that does not exist is empty with its notice,
// never an error).
func tramRouteFilter(feed movilidad.Feed, route string) (*map[string]bool, bool) {
	if route == "" {
		return nil, false
	}
	ids := map[string]bool{}
	for _, r := range feed.Routes {
		if strings.EqualFold(r.ShortName, route) || strings.EqualFold(r.ID, route) {
			ids[r.ID] = true
		}
	}
	if len(ids) == 0 {
		return nil, true
	}
	return &ids, false
}

// tramStopMatches is a plain-text contains over the stop name, insensitive
// to case; it is never a regular expression (§5.2).
func tramStopMatches(name, stop string) bool {
	if stop == "" {
		return true
	}
	return strings.Contains(strings.ToLower(name), strings.ToLower(stop))
}

// tramStopServedBy reports whether any trip of the routes in the filter
// passes by the stop, out of the stop times of the timetable.
func tramStopServedBy(stopID string, routeIDs map[string]bool, feed movilidad.Feed) bool {
	for _, st := range feed.StopTimes[stopID] {
		trip, ok := feed.Trips[st.TripID]
		if !ok {
			continue
		}
		if routeIDs[trip.RouteID] {
			return true
		}
	}
	return false
}

// tramLineKey sorts the lines of a stop the way the operator numbers them:
// numerically when the short name is a number, lexicographically otherwise.
func tramLineKey(line string) string {
	n, err := strconv.Atoi(line)
	if err != nil {
		return line
	}
	return fmt.Sprintf("%06d", n)
}

// tramHHMM renders schedule minutes in the HH:MM form of the contract; a
// schedule hour of 24 or more keeps the hour the feed publishes (24:30 is
// the 00:30 of the night, named the way the timetable names it, S5).
func tramHHMM(minutes int) string {
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// tramStopHasPassesToday reports whether the timetable carries any pass of
// today's services at the stop, whatever its hour (MOV-02 S5).
func tramStopHasPassesToday(src movilidad.Stop, feed movilidad.Feed, servicesToday map[string]bool) bool {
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

// tramNotice composes the notice of the response (MOV-02 S3, S5): the
// words of S3 about the absence of real-time positions, the schedule nature
// of the hours with the day of service and the reference time, and the
// filters applied over what was read. The notice is always present.
func tramNotice(q TramQuery, feed movilidad.Feed, served []TramStop, serviceYMD string, atMinutes int, atFromFlag, routeWarn, limitReached bool) *string {
	var parts []string
	parts = append(parts, "Próximos según el horario publicado; el operador no publica posiciones en vivo.")
	if len(feed.ServiceDays) == 0 {
		parts = append(parts, "El calendario del horario no trae ningún día de servicio.")
	} else if !tramAnyServiceToday(feed, serviceYMD) {
		parts = append(parts, "Hoy no hay servicio según el calendario del horario.")
	}
	at := tramHHMM(atMinutes)
	if atFromFlag {
		parts = append(parts, "La hora de referencia es "+at+" (la pedida con --at).")
	} else {
		parts = append(parts, "La hora de referencia es "+at+" (la del reloj).")
	}
	serviceDay := serviceYMD[0:4] + "-" + serviceYMD[4:6] + "-" + serviceYMD[6:8]
	parts = append(parts, "Los tiempos son los del horario (GTFS) del día de servicio "+serviceDay+"; no se calculan retrasos ni posiciones.")
	if q.Route != "" {
		if routeWarn {
			parts = append(parts, "El código --route «"+q.Route+"» no casa con ninguna ruta del horario.")
		} else {
			parts = append(parts, "Filtro aplicado: rutas cuyo código o nombre corto es «"+q.Route+"».")
		}
	}
	if q.Stop != "" {
		if len(served) == 0 {
			parts = append(parts, "Ninguna parada casa con «"+q.Stop+"».")
		} else {
			parts = append(parts, "Filtro aplicado sobre lo leído: texto «"+q.Stop+"» en el nombre de la parada.")
		}
	}
	if limitReached {
		parts = append(parts, "El límite pedido se alcanzó (--limit "+strconv.Itoa(q.Limit)+"): la lectura se paró ahí.")
	}
	notice := strings.Join(parts, " ")
	return &notice
}

// tramAnyServiceToday reports whether any service of the feed runs on the
// reference day.
func tramAnyServiceToday(feed movilidad.Feed, ymd string) bool {
	for _, days := range feed.ServiceDays {
		if days[ymd] {
			return true
		}
	}
	return false
}
