package sede

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// yearSection matches the header of one published year of the page
// (SPIKE-02 §5): <h3>Año 2026</h3>. The page publishes one section per year;
// a body without any section is a page that changed shape.
var yearSection = regexp.MustCompile(`(?is)<h[23][^>]*>\s*a[ñn]o\s+(20\d{2})\s*</h[23]>`)

// holidayEntry matches one row of the list, the stable pair the page
// publishes (SPIKE-02 §5): <li><strong>1 de enero de 2026</strong>:
// AÑO NUEVO</li>.
var holidayEntry = regexp.MustCompile(`(?is)<li[^>]*>\s*<strong[^>]*>([^<]+)</strong>\s*:\s*(.*?)\s*</li>`)

// entryStart matches the start of one listed row: `<li …><strong …>`. The
// section may hold rows the entry regex does not read (a missing colon, a
// nested tag inside the strong), and every one of them is a day the page
// publishes that this parser would otherwise skip in silence; the parse
// counts the starts and refuses to return fewer days than the page lists.
var entryStart = regexp.MustCompile(`(?is)<li[^>]*>\s*<strong[^>]*>`)

// dateText matches the Spanish prose date of an entry: «1 de enero de 2026».
// The page carries no ISO dates and no data attributes (SPIKE-02 §5), so
// this pattern plus the month map below is the only way from text to a
// calendar day.
var dateText = regexp.MustCompile(`(?i)^\s*(\d{1,2}) de ([a-záéíóúüñ]+) de (20\d{2})\s*$`)

// months are the Spanish month names the page writes in prose, lowercased.
var months = map[string]time.Month{
	"enero": time.January, "febrero": time.February, "marzo": time.March,
	"abril": time.April, "mayo": time.May, "junio": time.June,
	"julio": time.July, "agosto": time.August, "septiembre": time.September,
	"octubre": time.October, "noviembre": time.November, "diciembre": time.December,
}

// scopeMarkers are the literal markers the page writes inside the name of a
// day to say how far it reaches (SPIKE-02 §5: «(Fiesta Comunidad)»,
// «(Fiesta Local)»), mapped onto the closed vocabulary of the model. A day
// whose name carries no marker stays null: the scope is never inferred from
// the name or the date (P-04, T2).
var scopeMarkers = map[string]model.HolidayScope{
	"fiesta comunidad": model.ScopeAutonomico,
	"fiesta local":     model.ScopeLocal,
}

// parseInhabiles parses one body of /inhabiles.php into the years the page
// publishes (ascending) and the holidays it lists of each one (sorted by
// date). retrievedAt stamps every holiday and sourceURL is the canonical URL
// for the attribution (P-05). A body without a year header, a section
// without entries, an entry outside its own year or a repeated date stops
// the parse with source_changed: the page no longer answers with the shape
// the source documents (SPIKE-02 §5, L4).
func parseInhabiles(body []byte, retrievedAt time.Time, sourceURL string) ([]int, []model.Holiday, error) {
	sections := yearSection.FindAllSubmatchIndex(body, -1)
	if len(sections) == 0 {
		return nil, nil, changed("la página no declara ningún año de calendario")
	}
	years := make([]int, 0, len(sections))
	holidays := make([]model.Holiday, 0, 16)
	published := map[int]bool{}
	for i, loc := range sections {
		year, err := strconv.Atoi(string(body[loc[2]:loc[3]]))
		if err != nil {
			return nil, nil, changed(fmt.Sprintf("el año de la sección no se pudo leer: %v", err))
		}
		if published[year] {
			return nil, nil, changed(fmt.Sprintf("el año %d aparece dos veces en la página", year))
		}
		published[year] = true
		end := len(body)
		if i+1 < len(sections) {
			end = sections[i+1][0]
		}
		entries, err := parseSection(year, body[loc[1]:end], retrievedAt, sourceURL)
		if err != nil {
			return nil, nil, err
		}
		if len(entries) == 0 {
			return nil, nil, changed(fmt.Sprintf("la sección del año %d no lista ningún día: un año sin calendario no puede salir como un año sin festivos", year))
		}
		years = append(years, year)
		holidays = append(holidays, entries...)
	}
	sort.Ints(years)
	sort.Slice(holidays, func(i, j int) bool {
		return holidays[i].Date.Time().Before(holidays[j].Date.Time())
	})
	return years, holidays, nil
}

// parseSection parses the listed days of one year section. Every entry must
// belong to the year of its own header: a date that does not means the page
// changed shape and nothing may be guessed from it.
func parseSection(year int, section []byte, retrievedAt time.Time, sourceURL string) ([]model.Holiday, error) {
	out := make([]model.Holiday, 0, 16)
	seen := map[string]bool{}
	starts := len(entryStart.FindAllIndex(section, -1))
	for _, m := range holidayEntry.FindAllSubmatch(section, -1) {
		rawDate := html.UnescapeString(string(m[1]))
		rawName := html.UnescapeString(string(m[2]))
		day, err := parseSpanishDate(rawDate)
		if err != nil {
			return nil, changed(fmt.Sprintf("la fecha de un día listado no se pudo leer: %v", err))
		}
		if day.Time().Year() != year {
			return nil, changed(fmt.Sprintf("la fecha %s no pertenece a la sección del año %d", day, year))
		}
		if seen[day.String()] {
			return nil, changed(fmt.Sprintf("la fecha %s aparece dos veces en el año %d", day, year))
		}
		seen[day.String()] = true
		name := strings.Join(strings.Fields(rawName), " ")
		if name == "" {
			return nil, changed(fmt.Sprintf("el día %s no tiene nombre", day))
		}
		out = append(out, model.Holiday{
			Base: model.Base{
				ID:          "inhabil-" + day.String(),
				Source:      SourceID,
				SourceURL:   sourceURL,
				RetrievedAt: retrievedAt,
			},
			Date:  day,
			Scope: scopeOf(name),
			Name:  name,
		})
	}
	// The worst failure direction this parser exists to prevent is a listed
	// day skipped in silence: `holidays check` would answer «hábil» for a
	// day the page publishes as non-working. Every `<li …><strong` start of
	// the section must have yielded one parsed entry.
	if starts > len(out) {
		return nil, changed(fmt.Sprintf("la sección del año %d lista %d entradas y solo %d se pudieron leer: hay días publicados que este parser no entiende, y nunca se devuelven menos de los que la página lista", year, starts, len(out)))
	}
	return out, nil
}

// parseSpanishDate reads the prose date of an entry («1 de enero de 2026»)
// through the month map. An unreadable date stops the parse instead of being
// guessed (P-04). The built day must round-trip to the day, month and year
// the text names: the Go clock overflows impossible dates («30 de febrero de
// 2026», «29 de febrero de 2027») into a real day, and a normalised day that
// the page never published may never leave the parser.
func parseSpanishDate(text string) (model.Date, error) {
	m := dateText.FindStringSubmatch(text)
	if m == nil {
		return model.Date{}, fmt.Errorf("no es una fecha en prosa castellana: %q", text)
	}
	day, err := strconv.Atoi(m[1])
	if err != nil {
		return model.Date{}, err
	}
	month, ok := months[strings.ToLower(m[2])]
	if !ok {
		return model.Date{}, fmt.Errorf("mes desconocido: %q", m[2])
	}
	year, err := strconv.Atoi(m[3])
	if err != nil {
		return model.Date{}, err
	}
	built := model.NewDate(year, month, day)
	if want := fmt.Sprintf("%04d-%02d-%02d", year, int(month), day); built.String() != want {
		return model.Date{}, fmt.Errorf("la fecha del texto %q no existe en el calendario: el día que el reloj construyó es %s", text, built)
	}
	return built, nil
}

// scopeOf maps the literal markers the page writes into the name onto the
// model vocabulary; a name without marker means the page does not say how
// far the day reaches, so the scope stays null (P-04, T2).
func scopeOf(name string) *model.HolidayScope {
	lower := strings.ToLower(name)
	for marker, scope := range scopeMarkers {
		if strings.Contains(lower, marker) {
			s := scope
			return &s
		}
	}
	return nil
}

// changed builds the typed error of a page that no longer answers with the
// shape the source documents: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: el calendario de días inhábiles ya no responde como antes.")
	e.Detail = detail
	return e
}
