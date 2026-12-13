package movilidad

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// The CSV files of the GTFS the source reads. The four required ones carry
// what the command serves; the two calendar files name the day of service
// (S5). calendar.txt and calendar_dates.txt are optional in the GTFS shape
// when the other one is present; with neither the day of service cannot be
// known, so the parse stops instead of serving an empty answer as if it were
// the truth.
const (
	fileRoutes        = "routes.txt"
	fileStops         = "stops.txt"
	fileTrips         = "trips.txt"
	fileStopTimes     = "stop_times.txt"
	fileCalendar      = "calendar.txt"
	fileCalendarDates = "calendar_dates.txt"
)

// parseGTFS reads the whole timetable out of one downloaded ZIP: the CSV
// files are opened in memory, their headers name the columns the source
// actually publishes, and any shape that does not match the documented one
// stops the parse with source_changed, exit code 7 (MOV-02: un ZIP o un CSV
// con forma inesperada es código 7). retrievedAt stamps the freshness meta
// (P-08) and sourceURL is the canonical feed URL for attribution (P-05).
func parseGTFS(body []byte, retrievedAt time.Time, sourceURL string) (Feed, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return Feed{}, changed("la descarga del horario no es el ZIP del GTFS que la captura documenta: " + err.Error())
	}
	present := make(map[string]bool, len(zr.File))
	for _, f := range zr.File {
		present[f.Name] = true
	}
	read := func(name string) ([]byte, bool, error) {
		if !present[name] {
			return nil, false, nil
		}
		f, err := zr.Open(name)
		if err != nil {
			return nil, true, changed("el archivo " + name + " del horario no se pudo abrir: " + err.Error())
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			return nil, true, changed("el archivo " + name + " del horario no se pudo leer: " + err.Error())
		}
		return data, true, nil
	}
	routesData, hasRoutes, err := read(fileRoutes)
	if err != nil {
		return Feed{}, err
	}
	stopsData, hasStops, err := read(fileStops)
	if err != nil {
		return Feed{}, err
	}
	tripsData, hasTrips, err := read(fileTrips)
	if err != nil {
		return Feed{}, err
	}
	stopTimesData, hasStopTimes, err := read(fileStopTimes)
	if err != nil {
		return Feed{}, err
	}
	for name, there := range map[string]bool{fileRoutes: hasRoutes, fileStops: hasStops, fileTrips: hasTrips, fileStopTimes: hasStopTimes} {
		if !there {
			return Feed{}, changed("el ZIP del horario no trae " + name + ": el GTFS ya no tiene la forma capturada")
		}
	}
	calendarData, hasCalendar, err := read(fileCalendar)
	if err != nil {
		return Feed{}, err
	}
	calendarDatesData, hasCalendarDates, err := read(fileCalendarDates)
	if err != nil {
		return Feed{}, err
	}
	if !hasCalendar && !hasCalendarDates {
		return Feed{}, changed("el ZIP del horario no trae ni " + fileCalendar + " ni " + fileCalendarDates + ": el día de servicio no se puede saber")
	}

	feed := Feed{
		Trips:       map[string]Trip{},
		StopTimes:   map[string][]StopTime{},
		ServiceDays: map[string]map[string]bool{},
		stopIndex:   map[string]Stop{},
		routeIndex:  map[string]Route{},
	}
	if err := parseRoutes(routesData, &feed); err != nil {
		return Feed{}, err
	}
	if err := parseStops(stopsData, &feed); err != nil {
		return Feed{}, err
	}
	if err := parseTrips(tripsData, &feed); err != nil {
		return Feed{}, err
	}
	if err := parseStopTimes(stopTimesData, &feed); err != nil {
		return Feed{}, err
	}
	// The referential integrity the GTFS shape promises: every pass names a
	// trip of trips.txt. A dangling pass would surface later as a departure
	// without a line, so the parse stops and names it instead (exit 7).
	for stopID, times := range feed.StopTimes {
		for _, st := range times {
			if _, ok := feed.Trips[st.TripID]; !ok {
				return Feed{}, changed("la pasada " + st.TripID + " en la parada " + stopID + " de " + fileStopTimes + " no nombra ningún trip de " + fileTrips)
			}
		}
	}
	if hasCalendar {
		if err := parseCalendar(calendarData, feed.ServiceDays); err != nil {
			return Feed{}, err
		}
	}
	if hasCalendarDates {
		if err := parseCalendarDates(calendarDatesData, feed.ServiceDays); err != nil {
			return Feed{}, err
		}
	}
	return feed, nil
}

// csvTable reads one GTFS CSV and returns its column index and data rows: a
// UTF-8 table with a header row that names the columns. The header decides
// which columns the parser reads and in which position, so a column order
// the feed changes does not break the parse, and a required column that
// disappears does (source_changed, exit code 7). A row with a different
// number of fields than its header is a shape change too.
func csvTable(name string, data []byte, required []string) (map[string]int, [][]string, error) {
	trimmed := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	reader := csv.NewReader(bytes.NewReader(trimmed))
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, nil, changed("el CSV " + name + " del horario no tiene la forma de la captura: " + err.Error())
	}
	if len(rows) == 0 {
		return nil, nil, changed("el CSV " + name + " del horario está vacío")
	}
	header := rows[0]
	index := make(map[string]int, len(header))
	for i, column := range header {
		index[strings.TrimSpace(strings.ToLower(column))] = i
	}
	for _, column := range required {
		if _, ok := index[column]; !ok {
			return nil, nil, changed("el CSV " + name + " del horario ya no trae la columna " + column)
		}
	}
	return index, rows[1:], nil
}

// cell returns the text of one column of a row, or "" when the row is too
// short for it (the caller validates the required ones through the header).
func cell(row []string, index map[string]int, column string) string {
	i, ok := index[column]
	if !ok || i >= len(row) {
		return ""
	}
	return row[i]
}

// parseRoutes reads routes.txt into the feed: one row per route, the fields
// routes.txt publishes (P-04).
func parseRoutes(data []byte, feed *Feed) error {
	index, rows, err := csvTable(fileRoutes, data, []string{"route_id", "route_short_name", "route_long_name", "route_type"})
	if err != nil {
		return err
	}
	for i, row := range rows {
		if len(strings.Join(row, "")) == 0 {
			continue
		}
		id := strings.TrimSpace(cell(row, index, "route_id"))
		if id == "" {
			return changed(rowDetail(fileRoutes, i, "route_id vacío"))
		}
		typeField := strings.TrimSpace(cell(row, index, "route_type"))
		if _, err := strconv.Atoi(typeField); err != nil {
			return changed(rowDetail(fileRoutes, i, "route_type ilegible: "+typeField))
		}
		route := Route{
			ID:        id,
			ShortName: strings.TrimSpace(cell(row, index, "route_short_name")),
			LongName:  strings.TrimSpace(cell(row, index, "route_long_name")),
			Color:     strings.TrimSpace(cell(row, index, "route_color")),
			TextColor: strings.TrimSpace(cell(row, index, "route_text_color")),
		}
		if _, dup := feed.routeIndex[id]; dup {
			return changed(rowDetail(fileRoutes, i, "route_id repetido: "+id))
		}
		feed.routeIndex[id] = route
		feed.Routes = append(feed.Routes, route)
	}
	return nil
}

// parseStops reads stops.txt into the feed: one row per stop. The latitude
// and the longitude are required by the GTFS shape, so an empty or
// illegible pair stops the parse (source_changed); the zone is optional and
// stays null when the feed leaves it out (P-04).
func parseStops(data []byte, feed *Feed) error {
	index, rows, err := csvTable(fileStops, data, []string{"stop_id", "stop_name", "stop_lat", "stop_lon"})
	if err != nil {
		return err
	}
	for i, row := range rows {
		if len(strings.Join(row, "")) == 0 {
			continue
		}
		id := strings.TrimSpace(cell(row, index, "stop_id"))
		if id == "" {
			return changed(rowDetail(fileStops, i, "stop_id vacío"))
		}
		latText := strings.TrimSpace(cell(row, index, "stop_lat"))
		lonText := strings.TrimSpace(cell(row, index, "stop_lon"))
		lat, err := strconv.ParseFloat(latText, 64)
		if err != nil {
			return changed(rowDetail(fileStops, i, "stop_lat ilegible: "+latText))
		}
		lon, err := strconv.ParseFloat(lonText, 64)
		if err != nil {
			return changed(rowDetail(fileStops, i, "stop_lon ilegible: "+lonText))
		}
		stop := Stop{
			ID:   id,
			Name: strings.TrimSpace(cell(row, index, "stop_name")),
			Lat:  &lat,
			Lon:  &lon,
		}
		if zone := strings.TrimSpace(cell(row, index, "zone_id")); zone != "" {
			stop.Zone = &zone
		}
		if _, dup := feed.stopIndex[id]; dup {
			return changed(rowDetail(fileStops, i, "stop_id repetido: "+id))
		}
		feed.stopIndex[id] = stop
		feed.Stops = append(feed.Stops, stop)
	}
	return nil
}

// parseTrips reads trips.txt into the feed: one row per journey, with the
// route it serves, the service day it runs on and the headsign the sign
// carries (P-04).
func parseTrips(data []byte, feed *Feed) error {
	index, rows, err := csvTable(fileTrips, data, []string{"route_id", "service_id", "trip_id", "trip_headsign"})
	if err != nil {
		return err
	}
	for i, row := range rows {
		if len(strings.Join(row, "")) == 0 {
			continue
		}
		id := strings.TrimSpace(cell(row, index, "trip_id"))
		if id == "" {
			return changed(rowDetail(fileTrips, i, "trip_id vacío"))
		}
		if _, dup := feed.Trips[id]; dup {
			return changed(rowDetail(fileTrips, i, "trip_id repetido: "+id))
		}
		feed.Trips[id] = Trip{
			ID:        id,
			RouteID:   strings.TrimSpace(cell(row, index, "route_id")),
			ServiceID: strings.TrimSpace(cell(row, index, "service_id")),
			Headsign:  strings.TrimSpace(cell(row, index, "trip_headsign")),
		}
	}
	return nil
}

// parseStopTimes reads stop_times.txt into the feed, grouped by stop and
// ordered by departure, so the use case reads the next passes of a stop from
// the front. The times are the minutes from midnight of the service day; the
// GTFS publishes hours of 24 or more for the runs that cross midnight, and
// they keep counting here (S5: the hours are the ones the timetable
// publishes, never normalized into the next day).
func parseStopTimes(data []byte, feed *Feed) error {
	index, rows, err := csvTable(fileStopTimes, data, []string{"trip_id", "arrival_time", "departure_time", "stop_id", "stop_sequence"})
	if err != nil {
		return err
	}
	for i, row := range rows {
		if len(strings.Join(row, "")) == 0 {
			continue
		}
		tripID := strings.TrimSpace(cell(row, index, "trip_id"))
		stopID := strings.TrimSpace(cell(row, index, "stop_id"))
		if tripID == "" || stopID == "" {
			return changed(rowDetail(fileStopTimes, i, "trip_id o stop_id vacío"))
		}
		arrival, err := parseGTFSMinutes(cell(row, index, "arrival_time"))
		if err != nil {
			return changed(rowDetail(fileStopTimes, i, err.Error()))
		}
		departure, err := parseGTFSMinutes(cell(row, index, "departure_time"))
		if err != nil {
			return changed(rowDetail(fileStopTimes, i, err.Error()))
		}
		sequence, err := strconv.Atoi(strings.TrimSpace(cell(row, index, "stop_sequence")))
		if err != nil {
			return changed(rowDetail(fileStopTimes, i, "stop_sequence ilegible: "+cell(row, index, "stop_sequence")))
		}
		feed.StopTimes[stopID] = append(feed.StopTimes[stopID], StopTime{
			TripID:           tripID,
			ArrivalMinutes:   arrival,
			DepartureMinutes: departure,
			StopID:           stopID,
			Sequence:         sequence,
		})
	}
	for _, times := range feed.StopTimes {
		sortStopTimes(times)
	}
	return nil
}

// sortStopTimes orders the passes of one stop by departure time, then by
// trip and sequence, so the order is stable across feeds that carry the same
// timetable in a different row order.
func sortStopTimes(times []StopTime) {
	sort.SliceStable(times, func(a, b int) bool {
		if times[a].DepartureMinutes != times[b].DepartureMinutes {
			return times[a].DepartureMinutes < times[b].DepartureMinutes
		}
		if times[a].TripID != times[b].TripID {
			return times[a].TripID < times[b].TripID
		}
		return times[a].Sequence < times[b].Sequence
	})
}

// parseGTFSMinutes reads one GTFS time (HH:MM:SS, hours may reach 27 in the
// capture) into minutes from midnight of the service day. Seconds are
// floored, because the contract serves HH:MM and the departure happens at
// the minute the feed names.
func parseGTFSMinutes(text string) (int, error) {
	parts := strings.Split(strings.TrimSpace(text), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, errs.New(errs.TypeSourceChanged, "hora ilegible")
	}
	hours, err := strconv.Atoi(parts[0])
	if err != nil || hours < 0 {
		return 0, errs.New(errs.TypeSourceChanged, "hora ilegible: "+text)
	}
	minutes, err := strconv.Atoi(parts[1])
	if err != nil || minutes < 0 || minutes > 59 {
		return 0, errs.New(errs.TypeSourceChanged, "minutos ilegibles: "+text)
	}
	seconds := 0
	if len(parts) == 3 {
		seconds, err = strconv.Atoi(parts[2])
		if err != nil || seconds < 0 || seconds > 59 {
			return 0, errs.New(errs.TypeSourceChanged, "segundos ilegibles: "+text)
		}
	}
	return hours*60 + minutes, nil
}

// weekdayColumns are the seven day flags of calendar.txt, Monday first.
var weekdayColumns = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

// parseCalendar reads calendar.txt: each row defines a service between two
// dates, active on the weekdays its flags name. The dates are YYYYMMDD
// (P-04: the day the feed names).
func parseCalendar(data []byte, serviceDays map[string]map[string]bool) error {
	index, rows, err := csvTable(fileCalendar, data, append([]string{"service_id", "start_date", "end_date"}, weekdayColumns...))
	if err != nil {
		return err
	}
	for i, row := range rows {
		if len(strings.Join(row, "")) == 0 {
			continue
		}
		serviceID := strings.TrimSpace(cell(row, index, "service_id"))
		if serviceID == "" {
			return changed(rowDetail(fileCalendar, i, "service_id vacío"))
		}
		start, err := parseGTFSDate(cell(row, index, "start_date"))
		if err != nil {
			return changed(rowDetail(fileCalendar, i, err.Error()))
		}
		end, err := parseGTFSDate(cell(row, index, "end_date"))
		if err != nil {
			return changed(rowDetail(fileCalendar, i, err.Error()))
		}
		if end.Before(start) {
			return changed(rowDetail(fileCalendar, i, "end_date anterior a start_date"))
		}
		var weekdays [7]bool
		for d, column := range weekdayColumns {
			flag := strings.TrimSpace(cell(row, index, column))
			switch flag {
			case "1":
				weekdays[d] = true
			case "0":
				weekdays[d] = false
			default:
				return changed(rowDetail(fileCalendar, i, "bandera de "+column+" ilegible: "+flag))
			}
		}
		// A range longer than a decade of days means the feed changed shape,
		// not that the calendar grew: expanding it blindly could exhaust the
		// machine, so the parse stops and names what it saw.
		if end.Sub(start) > 365*10*24*time.Hour {
			return changed(rowDetail(fileCalendar, i, "rango de fechas demasiado largo"))
		}
		for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
			// time.Weekday counts from Sunday; the GTFS flags count from
			// Monday.
			gtfsDay := (int(day.Weekday()) + 6) % 7
			if weekdays[gtfsDay] {
				addServiceDay(serviceDays, serviceID, day)
			}
		}
	}
	return nil
}

// parseCalendarDates reads calendar_dates.txt: exception 1 adds a service
// day, exception 2 removes one, and anything else is a shape the capture
// does not document (source_changed).
func parseCalendarDates(data []byte, serviceDays map[string]map[string]bool) error {
	index, rows, err := csvTable(fileCalendarDates, data, []string{"service_id", "date", "exception_type"})
	if err != nil {
		return err
	}
	for i, row := range rows {
		if len(strings.Join(row, "")) == 0 {
			continue
		}
		serviceID := strings.TrimSpace(cell(row, index, "service_id"))
		if serviceID == "" {
			return changed(rowDetail(fileCalendarDates, i, "service_id vacío"))
		}
		day, err := parseGTFSDate(cell(row, index, "date"))
		if err != nil {
			return changed(rowDetail(fileCalendarDates, i, err.Error()))
		}
		switch strings.TrimSpace(cell(row, index, "exception_type")) {
		case "1":
			addServiceDay(serviceDays, serviceID, day)
		case "2":
			removeServiceDay(serviceDays, serviceID, day)
		default:
			return changed(rowDetail(fileCalendarDates, i, "exception_type ilegible: "+cell(row, index, "exception_type")))
		}
	}
	return nil
}

// addServiceDay marks one service as running on one day.
func addServiceDay(serviceDays map[string]map[string]bool, serviceID string, day time.Time) {
	ymd := day.Format("20060102")
	days, ok := serviceDays[serviceID]
	if !ok {
		days = map[string]bool{}
		serviceDays[serviceID] = days
	}
	days[ymd] = true
}

// removeServiceDay takes one day away from a service (exception 2).
func removeServiceDay(serviceDays map[string]map[string]bool, serviceID string, day time.Time) {
	delete(serviceDays[serviceID], day.Format("20060102"))
}

// parseGTFSDate reads a YYYYMMDD date of the calendar files into the day it
// names; anything else is a shape the capture does not document.
func parseGTFSDate(text string) (time.Time, error) {
	trimmed := strings.TrimSpace(text)
	t, err := time.Parse("20060102", trimmed)
	if err != nil {
		return time.Time{}, errs.New(errs.TypeSourceChanged, "fecha ilegible del calendario: "+text)
	}
	return t, nil
}

// rowDetail builds the detail of a shape error: the file, the data row the
// parser was reading and what did not fit, so stderr names the place.
func rowDetail(file string, row int, cause string) string {
	return file + " fila " + strconv.Itoa(row+2) + ": " + cause
}

// changed builds the typed error of a feed that no longer answers with the
// shape the source documents: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "El horario del TRAM ya no responde como la captura documenta.")
	e.Detail = detail
	return e
}
