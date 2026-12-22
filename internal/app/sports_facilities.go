package app

// This file holds the `sports facilities` use case (DEP-03): the guide of
// sports facilities of the Concejalía de Deportes and its 27 fichas, with
// the address, the published horario and the reservation facts of each
// one, plus the structured entries of the hours news the pools link. It
// talks only to the source package internal/source/dep-web (AGENTS.md
// §5.1) and converts its raw shape into the served item; no package above
// knows the HTML.
//
// The owner's scope fixed the product on 2026-12-15: the calendar of
// opening and closing of the facilities, the address of each one, and the
// reservation as the next step for the person — and never a person's name.
// The source publishes no live open state, so --open-now is never
// calculated: the field answers null and the notice says so with the
// published schedule beside it.

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/dep-web"
)

// SportsSource is the fetch interface of the dep-web source the use cases
// need; the real implementation lives in internal/source/dep-web.
type SportsSource interface {
	FetchGuide(ctx context.Context, q depweb.Query) (depweb.Guide, error)
	FetchFicha(ctx context.Context, q depweb.FichaQuery) (depweb.Ficha, error)
	FetchHoursNews(ctx context.Context, q depweb.Query) (depweb.HoursNews, error)
	FetchAccount(ctx context.Context, q depweb.Query) (depweb.Account, error)
	// The athletics track (DEP-09): its sheet, the contents page and the
	// protocol PDF the sheet links.
	FetchTrackFicha(ctx context.Context, q depweb.Query) (depweb.TrackFicha, error)
	FetchTrackContents(ctx context.Context, q depweb.Query) (depweb.TrackContents, error)
	FetchTrackProtocol(ctx context.Context, q depweb.Query) (depweb.TrackProtocol, error) // The sports calendar (DEP-01): the activities page and the listing of trámites.
	FetchActivitiesCalendar(ctx context.Context, q depweb.Query) (depweb.ActivitiesCalendar, error)
	FetchTramitesCalendar(ctx context.Context, q depweb.Query) (depweb.TramitesCalendar, error)
	// The catalogue of activities (DEP-02): the description and price PDFs.
	FetchCoursesCatalog(ctx context.Context, q depweb.Query) (depweb.CoursesCatalog, error)
	// The norms of the sports facilities (DEP-04): the price ordinance and
	// the use regulation, with its refund rules.
	FetchPricesNorm(ctx context.Context, q depweb.Query) (depweb.PricesNorm, error)
	FetchRefundNorm(ctx context.Context, q depweb.Query) (depweb.RefundNorm, error)
	// The bureaucracy of the entities (DEP-06): the bases of the season
	// reservations and the hub of subsidies.
	FetchBasesReservas(ctx context.Context, q depweb.Query) (depweb.BasesReservas, error)
	FetchSubvencionesHub(ctx context.Context, q depweb.Query) (depweb.SubvencionesHub, error)
	// Every row of the trámites listing, with or without a plazo (DEP-06).
	FetchTramitesRows(ctx context.Context, q depweb.Query) ([]depweb.TramitePlazo, time.Time, bool, error)
}

// sportsBaseURLEnv is the environment variable the fetch harness uses to
// point the dep-web source at a local fixture server (AGENTS.md §2:
// `make e2e`).
const sportsBaseURLEnv = "ALICANTE_BASE_URL_DEP_WEB"

// sportsAttribution is the attribution every response of the Ayuntamiento
// carries (P-05); each file keeps its own const so no use case reaches
// into another's file.
const sportsAttribution = "Ayuntamiento de Alicante"

// sportsSourceMu and sportsSourceMemo keep one source client per
// (version, base URL) inside the process, so the in-memory cache of
// internal/httpx serves repeated answers (the MCP server calls the same
// use case several times a session). The memo is keyed by the base URL, so
// a test that points the source at another fixture server gets its own
// client.
var (
	sportsSourceMu   sync.Mutex
	sportsSourceMemo = map[string]SportsSource{}
)

// newSportsSource builds the dep-web source for the use cases. It is the
// composition point of this file: the tests replace it (the hook style of
// cli.newApp), because the App struct of notices.go cannot grow a field
// inside this task's edit surfaces.
var newSportsSource = func(version string) SportsSource {
	base := os.Getenv(sportsBaseURLEnv)
	key := version + "\x00" + base
	sportsSourceMu.Lock()
	defer sportsSourceMu.Unlock()
	if s, ok := sportsSourceMemo[key]; ok {
		return s
	}
	s := depweb.NewClient(base, version)
	sportsSourceMemo[key] = s
	return s
}

// WithSportsSource replaces the dep-web sports source (tests).
func WithSportsSource(s SportsSource) Option {
	return func(a *App) { a.sports = s }
}

// sportsSource is the dep-web source of the App: the one injected with
// WithSportsSource when there is one, and the source newSportsSource
// builds otherwise, keeping that hook var and its replacement seam
// available to tests.
func (a *App) sportsSource() SportsSource {
	if a.sports != nil {
		return a.sports
	}
	return newSportsSource(a.version)
}

// SportsFacilitiesQuery is the query of the `sports facilities` command
// (§5.1). The kind filter matches the published type of each ficha; the
// plain-text grep runs over the name, the address and the schedule; both
// apply over the read fichas, never at the origin (the guide offers no
// filtering).
type SportsFacilitiesQuery struct {
	// Kind is --kind: the published type, matched without accents or
	// capital letters («piscinas», «polideportivos», «pabellones»).
	Kind string
	// Grep is a plain-text filter over the name, the address and the
	// published schedule, never a regex (§5.2).
	Grep string
	// Limit caps the number of facilities returned (§5.2); zero means no
	// cap.
	Limit int
	// OpenNow is --open-now: accepted, and never calculated, because the
	// source publishes no live open state (owner's scope, 2026-12-15). The
	// answer carries open_now null on every facility and the notice says
	// so.
	OpenNow bool
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// SportsHoursEntry is one structured line of the hours news: the facility
// heading and the pool or space it belongs to, the days and the time
// ranges the line publishes, the state when the line closes a space, the
// raw line itself (verbatim, P-04) and the effective date the source gives
// («a partir del …», resolved with the year the page stamps).
type SportsHoursEntry struct {
	Facility      string    `json:"facility"`
	Space         *string   `json:"space"`
	Days          *string   `json:"days"`
	Ranges        *[]string `json:"ranges"`
	State         *string   `json:"state"`
	Raw           string    `json:"raw"`
	EffectiveDate *string   `json:"effective_date"`
}

// SportsFacility is one facility of the guide in the served shape: the
// identity the attribution needs (P-05), the address parts and the
// composed line, the published horario text and the link the ficha gives
// for it, the structured hours when the ficha links the hours news, and
// the reservation facts the ficha publishes. OpenNow is always nil: the
// source publishes no live open state, and this program does not invent
// one (owner's scope, 2026-12-15).
type SportsFacility struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	Name        string    `json:"name"`
	Kind        *string   `json:"kind"`
	KindPath    *string   `json:"kind_path"`
	StreetType  *string   `json:"street_type"`
	Street      *string   `json:"street"`
	Number      *string   `json:"number"`
	PostalCode  *string   `json:"postal_code"`
	Address     *string   `json:"address"`
	GuideURL    *string   `json:"guide_url"`
	Latitude    *float64  `json:"latitude"`
	Longitude   *float64  `json:"longitude"`

	Schedule    []string           `json:"schedule"`
	ScheduleURL *string            `json:"schedule_url"`
	Hours       []SportsHoursEntry `json:"hours"`

	ReservableOnline *bool   `json:"reservable_online"`
	ReservationText  *string `json:"reservation_text"`
	OpenNow          *bool   `json:"open_now"`
}

// SportsFacilitiesResult holds the facilities with their response meta
// (§6.1).
type SportsFacilitiesResult struct {
	Facilities []SportsFacility
	Meta       output.Meta
}

// sportsOpenNowNotice is the meta.notice of --open-now: the source does
// not publish the live open state of the facilities, so the field is null
// and the answer gives what the source does publish: the schedule of each
// ficha and the hours news of the pools with its effective dates.
const sportsOpenNowNotice = "La fuente no publica el estado de apertura en vivo de las instalaciones: open_now es null en todas y no se calcula. Lo que publica es el horario de cada ficha y, para las piscinas, la noticia de horarios con sus fechas de entrada en vigor (enlazada en cada instalación): https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4"

// sportsFiltersNotice is the meta.notice of a filtered answer: the guide
// offers no filtering at the origin, so --kind and the text filter apply
// over the fichas read.
const sportsFiltersNotice = "La fuente no ofrece filtrado en el origen: --kind y el texto se aplican sobre las 27 fichas leídas de la guía."

// SportsFacilities answers `sports facilities` (DEP-03): one polite fetch
// of the guide (P-06), one polite fetch per ficha, the hours news once when
// a ficha links it, and the meta block with source, freshness and cache
// state (P-05, P-08). An empty result after filtering is a success with
// its meta, never an error (S8).
func (a *App) SportsFacilities(ctx context.Context, q SportsFacilitiesQuery) (SportsFacilitiesResult, error) {
	if q.Limit < 0 {
		return SportsFacilitiesResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	src := a.sportsSource()
	guide, err := src.FetchGuide(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SportsFacilitiesResult{}, err
	}
	facilities := make([]SportsFacility, 0, len(guide.Entries))
	linkNews := false
	for _, entry := range guide.Entries {
		ficha, err := src.FetchFicha(ctx, depweb.FichaQuery{Slug: entry.Slug, Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			return SportsFacilitiesResult{}, err
		}
		if ficha.ScheduleURL != "" {
			linkNews = true
		}
		facilities = append(facilities, sportsFacilityOf(ficha))
	}
	// The hours news is one page the pool fichas link: fetched once, and
	// each ficha keeps the entries of its own facility heading. The match
	// is literal over the published headings (see sportsHoursOf). An offline
	// fetch that cannot serve the news fails with the typed envelope: a
	// shorter answer would hide the calendar of the pools (P-04).
	var news depweb.HoursNews
	if linkNews {
		fetchedNews, err := src.FetchHoursNews(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			return SportsFacilitiesResult{}, err
		}
		news = fetchedNews
	}
	if len(news.Entries) > 0 {
		sportsHoursAssign(facilities, news)
	}
	kept := make([]SportsFacility, 0, len(facilities))
	for _, f := range facilities {
		if !sportsFacilityMatches(f, q) {
			continue
		}
		kept = append(kept, f)
		if q.Limit > 0 && len(kept) >= q.Limit {
			break
		}
	}
	meta := output.Meta{
		Source:      depweb.SourceID,
		SourceURL:   depweb.GuideURL,
		RetrievedAt: guide.RetrievedAt.Format(time.RFC3339),
		Stale:       guide.Stale,
		Attribution: sportsAttribution,
	}
	var notices []string
	if q.OpenNow {
		notices = append(notices, sportsOpenNowNotice)
	}
	if q.Kind != "" || q.Grep != "" {
		notices = append(notices, sportsFiltersNotice)
	}
	if len(notices) > 0 {
		joined := strings.Join(notices, " ")
		meta.Notice = &joined
	}
	meta = meta.WithAge(a.now())
	return SportsFacilitiesResult{Facilities: kept, Meta: meta}, nil
}

// strOf is the *string of one published value: an empty value is the null
// the contract answers (P-04: what the page does not publish stays null).
func strOf(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// sportsFacilityOf maps the raw ficha onto the served item: the identity
// and the freshness come from the fetch (P-05, P-08), the fields are the
// ones the capture publishes, verbatim, and open_now stays nil because the
// source publishes no live state.
func sportsFacilityOf(ficha depweb.Ficha) SportsFacility {
	return SportsFacility{
		ID:               ficha.Slug,
		Source:           depweb.SourceID,
		SourceURL:        ficha.SourceURL,
		RetrievedAt:      ficha.RetrievedAt,
		Name:             ficha.Title,
		Kind:             strOf(ficha.Kind),
		KindPath:         strOf(ficha.KindPath),
		StreetType:       strOf(ficha.StreetType),
		Street:           strOf(ficha.Street),
		Number:           strOf(ficha.Number),
		PostalCode:       strOf(ficha.PostalCode),
		Address:          strOf(ficha.Address),
		GuideURL:         strOf(ficha.GuideURL),
		Latitude:         ficha.Latitude,
		Longitude:        ficha.Longitude,
		Schedule:         ficha.Schedule,
		ScheduleURL:      strOf(ficha.ScheduleURL),
		ReservableOnline: ficha.ReservableOnline,
		ReservationText:  strOf(ficha.ReservationText),
		// OpenNow stays nil on purpose: the source publishes no live open
		// state, and this program does not invent one (owner's scope).
		OpenNow: nil,
	}
}

// sportsHoursAssign attaches the entries of the news to the facility each
// heading names. The headings are the published names, in upper case in
// the news and mixed case in the ficha, and two facilities may share a
// word («Monte Tossal» names both the pool complex and the
// polideportivo), so the match is a selection, not a filter: the heading
// goes to the facility with the most distinctive tokens in common, only
// when that best is unique, scores at least two tokens and — when the
// heading names a piscina — the ficha itself publishes that kind. A tie or
// a lone shared word attaches nothing: the answer carries no hours rather
// than the wrong ones (P-04).
func sportsHoursAssign(facilities []SportsFacility, news depweb.HoursNews) {
	tokens := make([][]string, len(facilities))
	for i := range facilities {
		tokens[i] = distinctiveTokens(facilities[i].Name)
	}
	seen := map[string]bool{}
	for _, e := range news.Entries {
		if seen[e.Facility] {
			continue
		}
		seen[e.Facility] = true
		heading := distinctiveTokens(e.Facility)
		if len(heading) == 0 {
			continue
		}
		// «piscina» es una palabra compartida de los titulares (no
		// distintiva), así que el candado se busca en el titular
		// normalizado, no en sus tokens distintivos.
		namesPool := strings.Contains(normalizeName(e.Facility), "piscina")
		best, bestScore, ties := -1, 0, 0
		for i := range facilities {
			if namesPool && (facilities[i].Kind == nil || !strings.Contains(normalizeName(*facilities[i].Kind), "piscina")) {
				continue
			}
			score := 0
			for _, a := range heading {
				for _, b := range tokens[i] {
					if a == b {
						score++
						break
					}
				}
			}
			if score == 0 {
				continue
			}
			switch {
			case score > bestScore:
				best, bestScore, ties = i, score, 1
			case score == bestScore:
				ties++
			}
		}
		if best < 0 || bestScore < 2 || ties != 1 {
			continue
		}
		f := &facilities[best]
		entries := make([]SportsHoursEntry, 0, 4)
		for _, entry := range news.Entries {
			if entry.Facility != e.Facility {
				continue
			}
			ranges := entry.Ranges
			if ranges == nil {
				ranges = []string{}
			}
			entries = append(entries, SportsHoursEntry{
				Facility:      entry.Facility,
				Space:         strOf(entry.Space),
				Days:          strOf(entry.Days),
				Ranges:        &ranges,
				State:         strOf(entry.State),
				Raw:           entry.Raw,
				EffectiveDate: strOf(entry.EffectiveDate),
			})
		}
		f.Hours = entries
	}
}

// newsStopwords are the words the facility headings share: a bigram over
// them would match every pool, so the match only counts distinctive ones.
var newsStopwords = map[string]bool{
	"piscina": true, "piscinas": true, "municipal": true, "municipales": true,
	"complejo": true, "de": true, "del": true, "la": true, "el": true, "los": true, "las": true,
}

// distinctiveTokens lowercases, drops the accents and the punctuation of a
// facility name and keeps the words that are not shared stopwords.
func distinctiveTokens(name string) []string {
	norm := normalizeName(name)
	words := strings.Fields(norm)
	out := make([]string, 0, len(words))
	for _, w := range words {
		if !newsStopwords[w] {
			out = append(out, w)
		}
	}
	return out
}

// normalizeName lowercases a name, drops its accents and its punctuation,
// so the match of the headings and the kind filter work without either.
func normalizeName(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 'á', 'à', 'ä':
			b.WriteRune('a')
		case 'é', 'è', 'ë':
			b.WriteRune('e')
		case 'í', 'ì', 'ï':
			b.WriteRune('i')
		case 'ó', 'ò', 'ö':
			b.WriteRune('o')
		case 'ú', 'ù', 'ü':
			b.WriteRune('u')
		case 'ñ':
			b.WriteRune('ñ')
		case '-', '_', '"', '“', '”', '«', '»', '\'', ',', '.', ':', ';', '(', ')', '›':
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// sportsFacilityMatches applies the filters of the query: the kind against
// the published type and the plain-text grep over the name, the address
// and the schedule. Both are ficha fields, so they narrow the read fichas
// (S7).
func sportsFacilityMatches(f SportsFacility, q SportsFacilitiesQuery) bool {
	if q.Kind != "" {
		want := normalizeName(q.Kind)
		if (f.Kind == nil || normalizeName(*f.Kind) != want) &&
			(f.KindPath == nil || !strings.Contains(normalizeName(*f.KindPath), want)) {
			return false
		}
	}
	if q.Grep != "" {
		needle := strings.ToLower(q.Grep)
		address := ""
		if f.Address != nil {
			address = *f.Address
		}
		hay := strings.ToLower(f.Name + " " + address + " " + strings.Join(f.Schedule, " "))
		if !strings.Contains(hay, needle) {
			return false
		}
	}
	return true
}
