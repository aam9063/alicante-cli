package depweb

// The calendar of the sports season (DEP-01): the two pages of the
// Concejalía de Deportes that publish dates in text — the season windows of
// the activities page (preinscripción, sorteo, pago, vacantes by audience)
// and the deadline of every trámite of the listing of the Concejalía (one
// Views row per trámite, with its título and its plazo in the same row).
// Everything served here is what the pages write, verbatim (P-04); the only
// year a window takes without writing it is the one the season names.

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The identity of the two calendar pages (P-05).
const (
	ActivitiesPath = "/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas"
	ActivitiesURL  = "https://www.alicante.es" + ActivitiesPath
	TramitesPath   = "/es/tramites/deportes"
	TramitesURL    = "https://www.alicante.es" + TramitesPath
)

// CalendarWindow is one window the activities page publishes: the label the
// page gives it, the audience when the page names one, the dates the page
// writes (AAAA-MM-DD, or empty when the page names no date) and the literal
// text of the window.
type CalendarWindow struct {
	// Kind is the window: preinscripcion, sorteo, pago, vacantes.
	Kind string
	// Title is the label as the page heads it.
	Title string
	// For is the audience the page names: personas, menores or entidades.
	// An empty list means the page names no audience for the window.
	For  []string
	From string
	To   string
	// Season is the season the page names for the block (AAAA-AAAA), empty
	// when it names none.
	Season string
	// Text is the literal sentence of the window, as the page writes it.
	Text string
}

// ActivitiesCalendar is the parsed activities page: the season and the
// windows it publishes.
type ActivitiesCalendar struct {
	Season      string
	Windows     []CalendarWindow
	SourceURL   string
	UpdatedAt   string
	SHA256      string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// TramitePlazo is one trámite of the Concejalía with the deadline its row
// publishes: the title, the plazo text the listing writes, the dates it
// means and the link to the trámite sheet.
type TramitePlazo struct {
	Title string
	URL   string
	// Plazo is the literal plazo text of the row («De 14 Sep 2026 hasta 19
	// Dic 2026»), empty when the row publishes none.
	Plazo string
	From  string
	To    string
	// For is the audience the title names (personas, menores, entidades).
	For []string
}

// TramitesCalendar is the parsed listing of trámites: every row that
// publishes a plazo.
type TramitesCalendar struct {
	Rows        []TramitePlazo
	SourceURL   string
	SHA256      string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// season in the activities page: «Nueva Temporada de invierno 2026-2027».
var activitiesSeason = regexp.MustCompile(`(?i)Temporada de invierno\s+(\d{4}-\d{4})`)

// The weekday words the page writes before a date.
const weekdays = `(?:(?:lunes|martes|miércoles|miercoles|jueves|viernes|sábado|sabado|domingo)\s+)?`

// The windows of the activities page, anchored on the labels the page
// heads them with. The year of «pago» comes from the season the same page
// names: the page does not write it.
var (
	preinscripcionSpan = regexp.MustCompile(`(?i)Preinscripción online\s*:\s*del\s+` + weekdays + `(\d{1,2})\s+de\s+([a-záéíóú]+)\s+al\s+` + weekdays + `(\d{1,2})\s+de\s+([a-záéíóú]+)\s+(\d{4})`)
	sorteoDay          = regexp.MustCompile(`(?i)Sorteo\s*:\s*` + weekdays + `(\d{1,2})\s+de\s+([a-záéíóú]+)\s+(\d{4})`)
	pagoSpan           = regexp.MustCompile(`(?i)Pago\s*:\s*del\s+` + weekdays + `(\d{1,2})\s+de\s+([a-záéíóú]+)\s+al\s+` + weekdays + `(\d{1,2})\s+de\s+([a-záéíóú]+)`)
	vacantesAdulto     = regexp.MustCompile(`(?i)Adulto\s*:\s*a partir del\s+` + weekdays + `(\d{1,2})\s+de\s+([a-záéíóú]+)\s+(\d{4})`)
	vacantesMenores    = regexp.MustCompile(`(?i)Menores\s*:\s*a partir del\s+` + weekdays + `(\d{1,2})\s+de\s+([a-záéíóú]+)\s+(\d{4})`)
	veranoYearHeading  = regexp.MustCompile(`(?i)CALENDARIO DE VERANO\s+(\d{4})`)
	veranoMatricula    = regexp.MustCompile(`(?i)Matriculación online\s*:\s*desde el\s+` + weekdays + `(\d{1,2})\s+de\s+([a-záéíóú]+)`)
)

// monthsES are the Spanish month names the pages write, whole or short.
var monthsES = map[string]int{
	"enero": 1, "ene": 1,
	"febrero": 2, "feb": 2,
	"marzo": 3, "mar": 3,
	"abril": 4, "abr": 4,
	"mayo": 5, "may": 5,
	"junio": 6, "jun": 6,
	"julio": 7, "jul": 7,
	"agosto": 8, "ago": 8,
	"septiembre": 9, "setiembre": 9, "sept": 9, "sep": 9,
	"octubre": 10, "oct": 10,
	"noviembre": 11, "nov": 11,
	"diciembre": 12, "dic": 12,
}

// dayOf renders the day, month word and year the page writes as
// AAAA-MM-DD. An unknown month or an impossible day answers empty: a date
// the parser cannot read is no date, never one invented (P-04).
func dayOf(day, monthWord, year string) string {
	d, err := strconv.Atoi(day)
	if err != nil || d < 1 || d > 31 {
		return ""
	}
	month, ok := monthsES[strings.ToLower(strings.TrimSpace(monthWord))]
	if !ok {
		return ""
	}
	y, err := strconv.Atoi(year)
	if err != nil || y < 2000 || y > 2100 {
		return ""
	}
	t := time.Date(y, time.Month(month), d, 0, 0, 0, 0, time.UTC)
	if t.Day() != d || int(t.Month()) != month {
		return ""
	}
	return t.Format("2006-01-02")
}

// parseActivitiesCalendar reads the season and the windows the activities
// page publishes. A page that loses the season or the four windows it
// publishes today stops the parse (P-04).
func parseActivitiesCalendar(body []byte) (ActivitiesCalendar, error) {
	if !nodeTypeContenidos.Match(body) {
		return ActivitiesCalendar{}, changed("la página de actividades ya no es un contenido (node-type-contenidos)")
	}
	cal := ActivitiesCalendar{}
	if m := newsPublished.FindSubmatch(body); m != nil {
		cal.UpdatedAt = stampDay(string(m[1]))
	}
	content := contentsBody.FindSubmatch(body)
	if content == nil {
		return ActivitiesCalendar{}, changed("la página de actividades ya no lleva su cuerpo (field-name-body)")
	}
	text := collapse([]byte(strings.Join(richLines(content[1]), " ")))
	if m := activitiesSeason.FindStringSubmatch(text); m != nil {
		cal.Season = m[1]
	}
	if cal.Season == "" {
		return ActivitiesCalendar{}, changed("la página de actividades ya no nombra la temporada (Temporada de invierno AAAA-AAAA)")
	}
	seasonYear := cal.Season[:4]
	add := func(kind, title string, forAudience []string, from, to, literal string) {
		cal.Windows = append(cal.Windows, CalendarWindow{
			Kind: kind, Title: title, For: forAudience,
			From: from, To: to, Season: cal.Season, Text: literal,
		})
	}
	if m := preinscripcionSpan.FindStringSubmatch(text); m != nil {
		add("preinscripcion", "Preinscripción online", nil,
			dayOf(m[1], m[2], m[5]), dayOf(m[3], m[4], m[5]), collapse([]byte(m[0])))
	}
	if m := sorteoDay.FindStringSubmatch(text); m != nil {
		day := dayOf(m[1], m[2], m[3])
		add("sorteo", "Sorteo", nil, day, day, collapse([]byte(m[0])))
	}
	if m := pagoSpan.FindStringSubmatch(text); m != nil {
		year := seasonYear
		add("pago", "Pago", nil,
			dayOf(m[1], m[2], year), dayOf(m[3], m[4], year), collapse([]byte(m[0])))
	}
	if m := vacantesAdulto.FindStringSubmatch(text); m != nil {
		add("vacantes", "Vacantes online: adulto", []string{"personas"},
			dayOf(m[1], m[2], m[3]), "", collapse([]byte(m[0])))
	}
	if m := vacantesMenores.FindStringSubmatch(text); m != nil {
		add("vacantes", "Vacantes online: menores", []string{"menores"},
			dayOf(m[1], m[2], m[3]), "", collapse([]byte(m[0])))
	}
	if m := veranoYearHeading.FindStringSubmatch(text); m != nil {
		if mv := veranoMatricula.FindStringSubmatch(text); mv != nil {
			cal.Windows = append(cal.Windows, CalendarWindow{
				Kind: "matriculacion", Title: "Matriculación online (verano " + m[1] + ")",
				For: nil, From: dayOf(mv[1], mv[2], m[1]), To: "",
				Season: m[1], Text: collapse([]byte(mv[0])),
			})
		}
	}
	if len(cal.Windows) == 0 {
		return ActivitiesCalendar{}, changed("la página de actividades ya no lleva ninguna ventana de la temporada en la forma de la captura")
	}
	return cal, nil
}

// plazoRange reads «De 14 Sep 2026 hasta 19 Dic 2026»: the day, month word
// and year of the start and of the end.
var plazoRange = regexp.MustCompile(`(?i)De\s+(\d{1,2})\s+([a-záéíóú]+)\s+(\d{4})\s+hasta\s+(\d{1,2})\s+([a-záéíóú]+)\s+(\d{4})`)

// rowTitle is the link and text of the title field of a row.
var rowTitle = regexp.MustCompile(`(?s)views-field-title.*?<a href="([^"]+)"[^>]*>([^<]+)</a>`)

// rowPlazo is the plazo field of a row.
var rowPlazo = regexp.MustCompile(`(?s)views-field-field-tramite-plazo.*?<div class="field-content">(.*?)</div>`)

// audienceOf classifies by the words the title writes: «entidades»,
// «menores» (or «escolar»), and an empty list when it names nobody — which
// means every audience (a title that names no public is not labelled
// «personas»: that would assert what the source never wrote). It never
// guesses from the trámite's topic.
func audienceOf(title string) []string {
	folded := strings.ToLower(title)
	out := make([]string, 0, 2)
	if strings.Contains(folded, "entidad") || strings.Contains(folded, "equipo") || strings.Contains(folded, "club") {
		out = append(out, "entidades")
	}
	if strings.Contains(folded, "menor") || strings.Contains(folded, "escolar") {
		out = append(out, "menores")
	}
	return out
}

// parseTramitesCalendar reads the rows of the listing of the Concejalía
// that publish a plazo, with their título and the dates the plazo means.
func parseTramitesCalendar(body []byte) (TramitesCalendar, error) {
	rows, err := parseTramitesList(body)
	if err != nil {
		return TramitesCalendar{}, err
	}
	cal := TramitesCalendar{}
	for _, rowData := range rows {
		if rowData.Plazo == "" {
			continue
		}
		cal.Rows = append(cal.Rows, rowData)
	}
	if len(cal.Rows) == 0 {
		return TramitesCalendar{}, changed("el listado de trámites de deportes ya no publica ningún plazo en la forma de la captura")
	}
	sort.SliceStable(cal.Rows, func(i, j int) bool {
		if cal.Rows[i].From != cal.Rows[j].From {
			return cal.Rows[i].From < cal.Rows[j].From
		}
		return cal.Rows[i].Title < cal.Rows[j].Title
	})
	return cal, nil
}

// parseTramitesList reads every row of the listing of the Concejalía —
// with or without a plazo — the shape the entities hub needs (DEP-06).
func parseTramitesList(body []byte) ([]TramitePlazo, error) {
	parts := strings.Split(string(body), "views-row-inner")
	if len(parts) < 2 {
		return nil, changed("el listado de trámites de deportes ya no es una vista con filas (views-row-inner)")
	}
	out := make([]TramitePlazo, 0, len(parts)-1)
	for _, seg := range parts[1:] {
		row := []byte(seg)
		tm := rowTitle.FindSubmatch(row)
		if tm == nil {
			continue
		}
		rowData := TramitePlazo{
			Title: collapse(tm[2]),
			URL:   absoluteURL(string(tm[1])),
		}
		rowData.For = audienceOf(rowData.Title)
		if pm := rowPlazo.FindSubmatch(row); pm != nil {
			rowData.Plazo = collapse(pm[1])
			if dm := plazoRange.FindStringSubmatch(rowData.Plazo); dm != nil {
				rowData.From = dayOf(dm[1], dm[2], dm[3])
				rowData.To = dayOf(dm[4], dm[5], dm[6])
			}
		}
		out = append(out, rowData)
	}
	if len(out) == 0 {
		return nil, changed("el listado de trámites de deportes ya no lleva filas con título")
	}
	return out, nil
}

// FetchTramitesRows performs the polite fetch of the listing and returns
// every row, with or without a plazo (DEP-06).
func (c *Client) FetchTramitesRows(ctx context.Context, q Query) ([]TramitePlazo, time.Time, bool, error) {
	var rows []TramitePlazo
	f, err := c.fetch(ctx, TramitesPath, q, "el listado de trámites de deportes", func(body []byte) error {
		parsed, perr := parseTramitesList(body)
		if perr != nil {
			return perr
		}
		rows = parsed
		return nil
	})
	if err != nil {
		return nil, time.Time{}, false, err
	}
	return rows, f.RetrievedAt.Truncate(time.Second), f.Stale, nil
}

// FetchActivitiesCalendar performs one polite fetch of the activities page
// and parses the season and its windows.
func (c *Client) FetchActivitiesCalendar(ctx context.Context, q Query) (ActivitiesCalendar, error) {
	cal := ActivitiesCalendar{}
	f, err := c.fetch(ctx, ActivitiesPath, q, "la página de actividades deportivas municipales", func(body []byte) error {
		parsed, err := parseActivitiesCalendar(body)
		if err != nil {
			return err
		}
		cal = parsed
		return nil
	})
	if err != nil {
		return ActivitiesCalendar{}, err
	}
	cal.SourceURL = ActivitiesURL
	cal.SHA256 = f.SHA256
	cal.RetrievedAt = f.RetrievedAt
	cal.Stale = f.Stale
	cal.FromCache = f.FromCache
	return cal, nil
}

// FetchTramitesCalendar performs one polite fetch of the listing of
// trámites of the Concejalía and parses the rows that publish a plazo.
func (c *Client) FetchTramitesCalendar(ctx context.Context, q Query) (TramitesCalendar, error) {
	cal := TramitesCalendar{}
	f, err := c.fetch(ctx, TramitesPath, q, "el listado de trámites de deportes", func(body []byte) error {
		parsed, err := parseTramitesCalendar(body)
		if err != nil {
			return err
		}
		cal = parsed
		return nil
	})
	if err != nil {
		return TramitesCalendar{}, err
	}
	cal.SourceURL = TramitesURL
	cal.SHA256 = f.SHA256
	cal.RetrievedAt = f.RetrievedAt
	cal.Stale = f.Stale
	cal.FromCache = f.FromCache
	return cal, nil
}
