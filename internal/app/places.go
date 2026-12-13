package app

// This file holds the use cases of the `places` row (DIA-02): the listing
// (`places`), the full sheet (`places show ID`) and the honest arithmetic
// of «abierto ahora» over the schedule text the portal publishes. The
// listing and the show read the local index only — they never touch the
// network (S9): the inventory is built by `places sync`
// (internal/app/places_sync.go). The presentation layer never talks to
// internal/source/equip or internal/store (AGENTS.md §5.1).

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/filter"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/equip"
	"github.com/aam9063/alicante-cli/internal/store"
)

// Place is the answer entity of the row: what a facility sheet publishes,
// mapped to the §4 vocabulary. What the sheet does not publish stays null
// (P-04), and open_now is a pointer so JSON carries null when the schedule
// text could not be interpreted (L4).
type Place struct {
	ID          string   `json:"id"`
	Source      string   `json:"source"`
	SourceURL   string   `json:"source_url"`
	RetrievedAt string   `json:"retrieved_at"`
	Name        string   `json:"name"`
	Kind        *string  `json:"kind"`
	Lineage     []string `json:"lineage"`
	Address     *string  `json:"address"`
	Phones      []string `json:"phones"`
	Email       *string  `json:"email"`
	Schedule    []string `json:"schedule"`
	Description *string  `json:"description"`
	District    *string  `json:"district"`
	MapURL      *string  `json:"map_url"`
	Latitude    *float64 `json:"latitude"`
	Longitude   *float64 `json:"longitude"`
	PublishedAt *string  `json:"published_at"`
	ChangedAt   *string  `json:"changed_at"`
	OpenNow     *bool    `json:"open_now"`
}

// PlacesNotice is the warning every answer carries (P-05): what the portal
// does not publish, and where the index comes from (S9, L4, L5).
const PlacesNotice = "El portal no publica un listado de equipamientos: este índice lo rellena `places sync` desde las fichas y sus enlaces hermanos. El horario es texto libre y el portal no da ningún estado «abierto ahora»: cuando se pide, open_now es aritmética sobre el texto publicado y no detecta festivos."

// PlacesEmptyNotice is the notice of a listing over an empty index: a
// success that sends the person to the sync, never an error (S9).
const PlacesEmptyNotice = "El índice local de equipamientos está vacío: ejecuta `places sync` para llenarlo desde las fichas del portal."

// PlacesQuery is the query of `places` (§5.1).
type PlacesQuery struct {
	// Kind filters by the published taxonomy (the leaf, «Bibliotecas»),
	// case- and accent-insensitive (S1).
	Kind string
	// OpenNow asks for the open_now computation; without it the field is
	// not computed at all (S1).
	OpenNow bool
	// Grep filters by plain text over the indexed sheet, never a regex
	// (§5.2).
	Grep string
	// Limit caps the number of facilities; zero means no cap.
	Limit int
}

// PlacesResult holds the facilities with their response meta (§6.1).
type PlacesResult struct {
	Places []Place
	Meta   output.Meta
}

// PlacesShowQuery is the query of `places show ID` (§5.1).
type PlacesShowQuery struct {
	// ID is the slug of the facility (/es/equipamientos/<slug>).
	ID string
	// OpenNow asks for the open_now computation, the same flag the listing
	// accepts.
	OpenNow bool
}

// PlacesShowResult carries one facility in full with its meta (§6.1).
type PlacesShowResult struct {
	Place Place
	Meta  output.Meta
}

// Places answers the listing from the local index (S1, S9): the rows the
// sync stored, filtered by kind, grep and limit, with open_now computed
// only when asked and only for schedules the arithmetic can interpret.
// An empty index is a success with its notice, never an error.
func (a *App) Places(_ context.Context, q PlacesQuery) (PlacesResult, error) {
	index, _, err := a.placesIndex()
	if err != nil {
		return PlacesResult{}, err
	}
	rows, err := selectPlaces(index, q)
	if err != nil {
		return PlacesResult{}, err
	}
	places := make([]Place, 0, len(rows))
	unreadable := 0
	for _, row := range rows {
		place := placeOf(row)
		if q.OpenNow {
			place.OpenNow = scheduleOpenNow(place.Schedule, a.now())
			if place.OpenNow == nil {
				unreadable++
			}
		}
		places = append(places, place)
	}
	notice := PlacesNotice
	if len(places) == 0 {
		// An empty index and an exhausted filter are different empties:
		// the first sends the person to the sync, the second to the
		// filters (S9: never an invented facility, never an error).
		if q.Kind != "" || strings.TrimSpace(q.Grep) != "" {
			notice = "Ningún equipamiento del índice local pasa los filtros indicados: consulta `places` sin filtros o amplía el índice con `places sync`." + " " + PlacesNotice
		} else {
			notice = PlacesEmptyNotice + " " + PlacesNotice
		}
	}
	if unreadable > 0 {
		notice += " " + unreadableNotice(unreadable)
	}
	meta := output.Meta{
		Source:      equip.SourceID,
		SourceURL:   equip.FichasURL,
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
		Notice:      &notice,
	}
	meta = meta.WithAge(a.now())
	return PlacesResult{Places: places, Meta: meta}, nil
}

// selectPlaces answers the rows of the query: grep goes to the FTS index,
// the rest to the full listing; the kind filter folds case and accents
// against the published taxonomy, never against an invented vocabulary.
func selectPlaces(index PlacesIndex, q PlacesQuery) ([]store.FacilityRow, error) {
	rows, err := listingRows(index, q.Grep)
	if err != nil {
		return nil, err
	}
	if q.Kind != "" {
		filtered := make([]store.FacilityRow, 0, len(rows))
		for _, row := range rows {
			if filter.Match(q.Kind, row.Kind, row.Lineage) {
				filtered = append(filtered, row)
			}
		}
		rows = filtered
	}
	if q.Limit > 0 && len(rows) > q.Limit {
		rows = rows[:q.Limit]
	}
	return rows, nil
}

// listingRows answers the full index or the grep hits; the rows already
// arrive in title order.
func listingRows(index PlacesIndex, grep string) ([]store.FacilityRow, error) {
	if strings.TrimSpace(grep) == "" {
		return index.Facilities()
	}
	return index.SearchFacilities(grep, 0)
}

// unreadableNotice names the schedules the arithmetic could not interpret,
// so a null open_now always explains itself (L4).
func unreadableNotice(n int) string {
	if n == 1 {
		return "El horario de 1 equipamiento no se ha podido interpretar: su open_now sale null, no se adivina."
	}
	return fmt.Sprintf("El horario de %d equipamientos no se ha podido interpretar: su open_now sale null, no se adivina.", n)
}

// PlacesShow answers one facility in full from the local index (S1): the
// address, the contact details, the schedule verbatim, the description,
// the district, the update stamps and the Guía Urbana link.
func (a *App) PlacesShow(_ context.Context, q PlacesShowQuery) (PlacesShowResult, error) {
	index, _, err := a.placesIndex()
	if err != nil {
		return PlacesShowResult{}, err
	}
	if strings.TrimSpace(q.ID) == "" {
		return PlacesShowResult{}, errs.New(errs.TypeUsage, "Falta el identificador del equipamiento: ejecuta `places sync` y después `places show <id>`.")
	}
	row, found, err := index.Facility(q.ID)
	if err != nil {
		return PlacesShowResult{}, err
	}
	if !found {
		return PlacesShowResult{}, errs.Newf(errs.TypeNotFound, "No hay ningún equipamiento %q en el índice local: ejecuta `places sync` para llenarlo y prueba de nuevo.", q.ID)
	}
	place := placeOf(row)
	if q.OpenNow {
		place.OpenNow = scheduleOpenNow(place.Schedule, a.now())
	}
	notice := PlacesNotice
	if q.OpenNow && place.OpenNow == nil {
		notice += " " + unreadableNotice(1)
	}
	meta := output.Meta{
		Source:      equip.SourceID,
		SourceURL:   row.SourceURL,
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
		Notice:      &notice,
	}
	if row.PublishedAt != "" {
		published := row.PublishedAt
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return PlacesShowResult{Place: place, Meta: meta}, nil
}

// placeOf maps the stored row onto the answer entity: the fields the sheet
// did not publish stay null (P-04).
func placeOf(row store.FacilityRow) Place {
	place := Place{
		ID:          row.Slug,
		Source:      equip.SourceID,
		SourceURL:   row.SourceURL,
		RetrievedAt: row.RetrievedAt,
		Name:        row.Title,
		Lineage:     splitLineage(row.Lineage),
		Phones:      splitLines(row.Phones),
		Schedule:    splitLines(row.Schedule),
		Latitude:    row.Latitude,
		Longitude:   row.Longitude,
	}
	if row.Kind != "" {
		kind := row.Kind
		place.Kind = &kind
	}
	if row.Address != "" {
		address := row.Address
		place.Address = &address
	}
	if row.Email != "" {
		email := row.Email
		place.Email = &email
	}
	if row.Description != "" {
		description := row.Description
		place.Description = &description
	}
	if row.District != "" {
		district := row.District
		place.District = &district
	}
	if row.GuideURL != "" {
		guide := row.GuideURL
		place.MapURL = &guide
	}
	if row.PublishedAt != "" {
		published := row.PublishedAt
		place.PublishedAt = &published
	}
	if row.ChangedAt != "" {
		changed := row.ChangedAt
		place.ChangedAt = &changed
	}
	return place
}

// splitLineage splits the stored taxonomy chain («Equipamientos culturales
// › Bibliotecas») into its levels.
func splitLineage(lineage string) []string {
	if lineage == "" {
		return []string{}
	}
	levels := strings.Split(lineage, " › ")
	out := make([]string, 0, len(levels))
	for _, level := range levels {
		if level != "" {
			out = append(out, level)
		}
	}
	return out
}

// splitLines splits a stored multiline field into its lines; an empty
// field answers an empty list, never a list with one empty line.
func splitLines(s string) []string {
	if s == "" {
		return []string{}
	}
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// ---------------------------------------------------------------------
// «abierto ahora»: aritmética honesta sobre el texto publicado (L4). Se
// calcula solo cuando el horario encaja con una forma reconocible: el
// marcador de temporada («Invierno», «Verano (desde 15 de junio…)»), un
// bloque por sala («Sala adultos:»), un rango de días con su horario
// («De lunes a viernes, de 9:30 h a 20:00 h») o un cierre («Sábados,
// domingos y festivos, cerrado»). Cualquier otra línea hace la respuesta
// null: nunca se adivina ni se redondea. Los festivos no se detectan: la
// notice lo dice.
// ---------------------------------------------------------------------

// weekdays is the closed vocabulary of the published day words, folded.
var weekdays = map[string]time.Weekday{
	"lunes":     time.Monday,
	"martes":    time.Tuesday,
	"miercoles": time.Wednesday,
	"jueves":    time.Thursday,
	"viernes":   time.Friday,
	"sabado":    time.Saturday,
	"sabados":   time.Saturday,
	"domingo":   time.Sunday,
	"domingos":  time.Sunday,
}

// dayRanges are the published day ranges the capture uses, with the days
// they grant. «todos los dias» is the only phrase that is not «<día> a
// <día>».
var dayRanges = []struct {
	phrase string
	from   time.Weekday
	to     time.Weekday
}{
	{"lunes a domingo", time.Monday, time.Sunday},
	{"todos los dias", time.Monday, time.Sunday},
}

// dayRangeRe matches any other published range of two weekday words
// («viernes a lunes», «sabado a domingo»), so a range the capture does not
// carry is still read instead of half-read: a range that does not start on
// Monday must not grant only its two ends (JD-A-001).
var dayRangeRe = regexp.MustCompile(`(lunes|martes|miercoles|jueves|viernes|sabados?|domingos?) a (lunes|martes|miercoles|jueves|viernes|sabados?|domingos?)`)

// timeRange matches one published window: «de 9:30 h a 20:00 h», with the
// minutes optional («de 8 h a 15 h»).
var timeRange = regexp.MustCompile(`de (\d{1,2})(?::(\d{2}))? h a (\d{1,2})(?::(\d{2}))? h`)

// Summer window the capture publishes: «desde 15 de junio … hasta 15 de
// septiembre», both ends included.
const (
	summerFromMonth, summerFromDay = time.June, 15
	summerToMonth, summerToDay     = time.September, 15
)

// openWindow is one published opening window: the days it grants and the
// hours it spans.
type openWindow struct {
	days  map[time.Weekday]bool
	start time.Duration
	end   time.Duration
}

// roomSchedule is the schedule of one room («» is the whole facility when
// the sheet divides no rooms).
type roomSchedule struct {
	windows    []openWindow
	closedDays map[time.Weekday]bool
}

// scheduleOpenNow answers whether the facility is open at now. Several
// rooms are the union: the facility is open when any of its rooms is. A
// schedule the arithmetic cannot interpret answers nil (L4).
func scheduleOpenNow(schedule []string, now time.Time) *bool {
	active, ok := seasonLines(schedule, now)
	if !ok {
		return nil
	}
	rooms, ok := parseScheduleLines(active)
	if !ok {
		return nil
	}
	today := now.Weekday()
	minutes := time.Duration(now.Hour())*time.Hour + time.Duration(now.Minute())*time.Minute
	for _, room := range rooms {
		if room.closedDays[today] {
			continue
		}
		for _, w := range room.windows {
			if w.days[today] && w.start <= minutes && minutes < w.end {
				open := true
				return &open
			}
		}
	}
	closed := false
	return &closed
}

// inSummerWindow reports whether the day of now falls inside the published
// summer window (15 June – 15 September, both ends included).
func inSummerWindow(now time.Time) bool {
	_, month, day := now.Date()
	if month == summerFromMonth {
		return day >= summerFromDay
	}
	if month == summerToMonth {
		return day <= summerToDay
	}
	return month > summerFromMonth && month < summerToMonth
}

// seasonLines answers the lines of the season now falls in. A «Verano»
// marker without the recognizable published days («15 de junio», «15 de
// septiembre») is not interpretable; a season whose block the sheet did
// not publish leaves nothing the arithmetic can answer (ok=false).
func seasonLines(schedule []string, now time.Time) ([]string, bool) {
	var winter, summer []string
	inSummer := false
	sawMarker := false
	for _, line := range schedule {
		folded := filter.Fold(line)
		switch {
		case strings.Contains(folded, "verano"):
			if !strings.Contains(folded, "15 de junio") || !strings.Contains(folded, "15 de septiembre") {
				return nil, false
			}
			inSummer = true
			sawMarker = true
			continue
		case strings.Contains(folded, "invierno"):
			inSummer = false
			sawMarker = true
			continue
		}
		if inSummer {
			summer = append(summer, line)
		} else {
			winter = append(winter, line)
		}
	}
	if !sawMarker {
		// A sheet that publishes no seasons is one season: the summer
		// window does not apply to it.
		if len(winter) == 0 {
			return nil, false
		}
		return winter, true
	}
	if inSummerWindow(now) {
		if len(summer) > 0 {
			return summer, true
		}
		return nil, false
	}
	if len(winter) > 0 {
		return winter, true
	}
	return nil, false
}

// parseScheduleLines reads one season's lines into the schedules of its
// rooms. A line that matches none of the recognized forms stops the parse
// (ok=false): the schedule cannot be interpreted.
func parseScheduleLines(lines []string) ([]roomSchedule, bool) {
	rooms := map[string]*roomSchedule{}
	order := make([]string, 0, 4)
	room := func(name string) *roomSchedule {
		if rooms[name] == nil {
			rooms[name] = &roomSchedule{closedDays: map[time.Weekday]bool{}}
			order = append(order, name)
		}
		return rooms[name]
	}
	current := room("")
	for _, line := range lines {
		folded := filter.Fold(line)
		switch {
		case strings.Contains(folded, "cerrado"):
			days := dayWords(folded)
			if len(days) == 0 {
				// A closed line that names no day («Agosto, cerrado»,
				// «Festivos, cerrado») does not say which days it closes:
				// reading it as a permanent closure would answer closed
				// every day of the year, and that is a guess (JD-A-002, L4).
				return nil, false
			}
			for d := range days {
				current.closedDays[d] = true
			}
		case timeRange.MatchString(folded):
			days := dayWords(folded)
			if len(days) == 0 {
				// An opening window without day words cannot answer: which
				// days it grants is exactly what it publishes.
				return nil, false
			}
			windows, ok := windowsOf(folded, days)
			if !ok {
				return nil, false
			}
			current.windows = append(current.windows, windows...)
		case strings.HasSuffix(line, ":") && !strings.ContainsAny(folded, "0123456789"):
			// A room block («Sala adultos:») scopes the lines that follow
			// to that room; the rooms are the union.
			current = room(folded)
		default:
			return nil, false
		}
	}
	schedules := make([]roomSchedule, 0, len(order))
	for _, name := range order {
		schedules = append(schedules, *rooms[name])
	}
	return schedules, true
}

// dayWords collects the published day words of a folded line, expanding
// the ranges («lunes a viernes») into the days they grant. festivos and
// mañanas are not day words: the notice carries what the arithmetic
// cannot see.
func dayWords(folded string) map[time.Weekday]bool {
	days := map[time.Weekday]bool{}
	scan := folded
	for _, r := range dayRanges {
		if !strings.Contains(scan, r.phrase) {
			continue
		}
		for d := r.from; ; d = nextDay(d) {
			days[d] = true
			if d == r.to {
				break
			}
		}
		scan = strings.ReplaceAll(scan, r.phrase, " ")
	}
	for _, m := range dayRangeRe.FindAllStringSubmatch(scan, -1) {
		from, to := weekdays[m[1]], weekdays[m[2]]
		for d := from; ; d = nextDay(d) {
			days[d] = true
			if d == to {
				break
			}
		}
		scan = strings.Replace(scan, m[0], " ", 1)
	}
	for word, weekday := range weekdays {
		if strings.Contains(scan, word) {
			days[weekday] = true
		}
	}
	return days
}

// nextDay is the day after d.
func nextDay(d time.Weekday) time.Weekday {
	if d == time.Saturday {
		return time.Sunday
	}
	return d + 1
}

// windowsOf reads every published window of one line: a line may carry two
// («Todos los días, de 9 h a 14 h y de 17 h a 21 h»), and reading only the
// first would answer closed in the hours the second one opens (JD-A-001). A
// window whose end is not after its start makes the line uninterpretable.
func windowsOf(folded string, days map[time.Weekday]bool) ([]openWindow, bool) {
	matches := timeRange.FindAllStringSubmatch(folded, -1)
	if len(matches) == 0 {
		return nil, false
	}
	windows := make([]openWindow, 0, len(matches))
	for _, m := range matches {
		start := clockDuration(m[1], m[2])
		end := clockDuration(m[3], m[4])
		if start < 0 || end < 0 || end <= start {
			return nil, false
		}
		windows = append(windows, openWindow{days: days, start: start, end: end})
	}
	return windows, true
}

// clockDuration renders «HH[:MM]» into a duration of the day; a value the
// clock cannot carry (25 h, 99 minutes) answers -1.
func clockDuration(h, m string) time.Duration {
	hours, ok := atoiSmall(h)
	if !ok || hours > 24 {
		return -1
	}
	minutes := 0
	if m != "" {
		minutes, ok = atoiSmall(m)
		if !ok || minutes > 59 {
			return -1
		}
	}
	return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute
}

// atoiSmall parses a one-or-two-digit number; anything else is not one.
func atoiSmall(s string) (int, bool) {
	if s == "" || len(s) > 2 {
		return 0, false
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}
