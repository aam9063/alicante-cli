package app

// The use case of `sports courses` and its `sports swim` shortcut (DEP-02):
// the catalogue of municipal sports activities of the season out of the
// description and price PDFs the activities page links. Every activity
// carries the age phrase its description publishes (and the months it means
// when the phrase is a range), the level when the source names one and the
// description verbatim; the prices are the ones of the price calendar,
// without bonification, as the PDF writes them. When the reading engine of
// a machine cannot decode one of the PDFs, the answer carries what could be
// read and a notice with the link — never a description served to the wrong
// activity (P-04).

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	depweb "github.com/aam9063/alicante-cli/internal/source/dep-web"
)

// SportsCoursesQuery is the query of `sports courses` and `sports swim`.
type SportsCoursesQuery struct {
	// Age is --age: the years of the person the catalogue is for; zero
	// means no age filter.
	Age int
	// Family is --family (acuaticas or fisicas); empty means both.
	Family string
	// Level is --level: plain text over the published level and the title.
	Level string
	// Facility is --facility: accepted, and answered with a notice because
	// the source publishes no facility per activity (the per-facility
	// schedule PDFs are linked from the activities page).
	Facility string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// SportsCourseEntry is one activity of the catalogue.
type SportsCourseEntry struct {
	ID           string  `json:"id"`
	Source       string  `json:"source"`
	SourceURL    string  `json:"source_url"`
	Family       string  `json:"family"`
	Title        string  `json:"title"`
	Level        *string `json:"level"`
	AgesText     *string `json:"ages_text"`
	AgeMinMonths *int    `json:"age_min_months"`
	AgeMaxMonths *int    `json:"age_max_months"`
	Description  string  `json:"description"`
}

// SportsPriceEntry is one row of the price calendar: the kind of activity,
// the day block, the sessions and the price without bonification.
type SportsPriceEntry struct {
	Kind      string  `json:"kind"`
	Days      string  `json:"days"`
	Sessions  int     `json:"sessions"`
	PriceEur  float64 `json:"price_eur"`
	SourceURL string  `json:"source_url"`
	// Period is the cuatrimestre of the calendar the row comes from. The
	// JSON contract tells the calendars apart by source_url and the notice.
	Period string `json:"-"`
}

// SportsCoursesCatalog is the item of the answer: the season, the
// activities that answered the filters and the price table.
type SportsCoursesCatalog struct {
	Season  *string             `json:"season"`
	Courses []SportsCourseEntry `json:"courses"`
	Prices  []SportsPriceEntry  `json:"prices"`
}

// SportsCoursesResult is the answer of the row: the catalogue and the meta.
type SportsCoursesResult struct {
	Catalog SportsCoursesCatalog
	// Incomplete says that a price calendar the page links could not be
	// read. Its footer names one of the activities, so the set served may
	// lack it: a watch must not compare it.
	Incomplete bool
	Meta       output.Meta
}

// The notices of the catalogue.
const (
	sportsCoursesSourcesNotice = "El catálogo sale de los PDF que enlaza la página de actividades deportivas municipales: las descripciones de actividades acuáticas y físicas y los calendarios de precios de gradas. Los precios son los publicados sin bonificar: las bonificaciones solo se aplican a las personas empadronadas."
	sportsCoursesNoFacility    = "La fuente no atribuye instalación a cada actividad: los horarios por instalación están en los PDF de cada instalación que enlaza la página de actividades. --facility no filtra por eso y la respuesta va vacía."
	sportsCoursesPeriods       = "Cada precio lleva en source_url el calendario del que sale:"
	sportsCoursesPricesMissing = "Faltan precios en esta respuesta: no se pudo leer ahora su calendario en la web municipal. Consulta:"
	sportsCoursesDegraded      = "El lector de PDF de este entorno no decodifica con su maqueta estos documentos; se sirve lo que se pudo leer y el enlace al PDF:"
)

// sportsCoursesFamilyKnown answers whether the family is one of the two the
// source names.
func sportsCoursesFamilyKnown(family string) bool {
	return family == depweb.FamilyAquatic || family == depweb.FamilyPhysical
}

// SportsCourses answers `sports courses` (DEP-02).
func (a *App) SportsCourses(ctx context.Context, q SportsCoursesQuery) (SportsCoursesResult, error) {
	if q.Age < 0 {
		return SportsCoursesResult{}, errs.New(errs.TypeUsage, "La opción --age no admite números negativos: usa la edad en años, o cero para no filtrar.")
	}
	if q.Family != "" && !sportsCoursesFamilyKnown(q.Family) {
		return SportsCoursesResult{}, errs.New(errs.TypeUsage, "La opción --family debe ser una de: acuaticas, fisicas.")
	}
	src := a.sportsSource()
	cat, err := src.FetchCoursesCatalog(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SportsCoursesResult{}, err
	}
	notices := []string{sportsCoursesSourcesNotice}
	if len(cat.Degraded) > 0 {
		notices = append(notices, sportsCoursesDegraded+" "+strings.Join(cat.Degraded, ", "))
	}
	if len(cat.PricesMissing) > 0 {
		notices = append(notices, sportsCoursesPricesMissing+" "+strings.Join(cat.PricesMissing, ", "))
	}
	if periods := sportsPricePeriods(cat.Prices); len(periods) > 0 {
		notices = append(notices, sportsCoursesPeriods+" "+strings.Join(periods, ", ")+".")
	}
	entries := make([]SportsCourseEntry, 0, len(cat.Activities))
	if q.Facility != "" {
		notices = append(notices, sportsCoursesNoFacility)
	} else {
		for _, act := range cat.Activities {
			if !sportsCourseMatches(act, q) {
				continue
			}
			entries = append(entries, sportsCourseEntryOf(act))
		}
	}
	prices := make([]SportsPriceEntry, 0, len(cat.Prices))
	for _, p := range cat.Prices {
		prices = append(prices, SportsPriceEntry{
			Kind: p.Kind, Days: p.Days, Sessions: p.Sessions,
			PriceEur: p.PriceEur, SourceURL: p.SourceURL, Period: p.Period,
		})
	}
	meta := output.Meta{
		Source:      depweb.SourceID,
		SourceURL:   depweb.ActivitiesURL,
		RetrievedAt: cat.RetrievedAt.Format(time.RFC3339),
		Stale:       cat.Stale,
		Attribution: sportsAttribution,
	}
	if len(notices) > 0 {
		joined := strings.Join(notices, " ")
		meta.Notice = &joined
	}
	meta = meta.WithAge(a.now())
	return SportsCoursesResult{
		Catalog:    SportsCoursesCatalog{Season: optionalOf(cat.Season), Courses: entries, Prices: prices},
		Meta:       meta,
		Incomplete: slices.ContainsFunc(cat.PricesMissing, func(url string) bool { return url != depweb.ActivitiesURL }),
	}, nil
}

// sportsPricePeriods names the calendars the prices come from, each once and
// in the order of the page: «1º cuatrimestre (URL)».
func sportsPricePeriods(prices []depweb.CoursePrice) []string {
	var out []string
	last := ""
	for _, p := range prices {
		if p.SourceURL == last {
			continue
		}
		last = p.SourceURL
		name := p.Period
		if name == "" {
			name = "calendario"
		}
		out = append(out, name+" ("+p.SourceURL+")")
	}
	return out
}

// SportsSwim answers `sports swim` (DEP-02): the same catalogue with the
// aquatic family fixed (adapted activities and the pre-natal one included).
func (a *App) SportsSwim(ctx context.Context, q SportsCoursesQuery) (SportsCoursesResult, error) {
	q.Family = depweb.FamilyAquatic
	return a.SportsCourses(ctx, q)
}

// sportsCourseEntryOf builds the served entry of one activity.
func sportsCourseEntryOf(act depweb.CourseActivity) SportsCourseEntry {
	return SportsCourseEntry{
		ID:           act.ID,
		Source:       depweb.SourceID,
		SourceURL:    act.SourceURL,
		Family:       act.Family,
		Title:        act.Title,
		Level:        optionalOf(act.Level),
		AgesText:     optionalOf(act.AgesText),
		AgeMinMonths: act.MinMonths,
		AgeMaxMonths: act.MaxMonths,
		Description:  act.Description,
	}
}

// sportsCourseMatches applies --family, --age and --level over one activity.
// The age is the years of --age in months: an activity whose published
// range does not name a bound answers no age filter (the source does not
// publish the age).
func sportsCourseMatches(act depweb.CourseActivity, q SportsCoursesQuery) bool {
	if q.Family != "" && act.Family != q.Family {
		return false
	}
	if q.Age > 0 {
		months := q.Age * 12
		if act.MinMonths == nil {
			return false
		}
		if months < *act.MinMonths {
			return false
		}
		if act.MaxMonths != nil && months > *act.MaxMonths {
			return false
		}
	}
	if q.Level != "" {
		want := foldSportsText(q.Level)
		if !strings.Contains(foldSportsText(act.Level), want) && !strings.Contains(foldSportsText(act.Title), want) {
			return false
		}
	}
	return true
}

// foldSportsText lowercases and drops the accents of a filter text.
func foldSportsText(s string) string {
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	return r.Replace(strings.ToLower(strings.TrimSpace(s)))
}
