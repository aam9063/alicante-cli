package app

import (
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/agua"
	"github.com/aam9063/alicante-cli/internal/source/aire"
	"github.com/aam9063/alicante-cli/internal/source/bdns"
	"github.com/aam9063/alicante-cli/internal/source/boe"
	"github.com/aam9063/alicante-cli/internal/source/cita"
	"github.com/aam9063/alicante-cli/internal/source/dogv"
	"github.com/aam9063/alicante-cli/internal/source/eco"
	"github.com/aam9063/alicante-cli/internal/source/edictos"
	"github.com/aam9063/alicante-cli/internal/source/equip"
	"github.com/aam9063/alicante-cli/internal/source/grua"
	"github.com/aam9063/alicante-cli/internal/source/guia"
	"github.com/aam9063/alicante-cli/internal/source/incidencias"
	"github.com/aam9063/alicante-cli/internal/source/movilidad"
	"github.com/aam9063/alicante-cli/internal/source/normativa"
	"github.com/aam9063/alicante-cli/internal/source/perdidos"
	"github.com/aam9063/alicante-cli/internal/source/placsp"
	"github.com/aam9063/alicante-cli/internal/source/playas"
	"github.com/aam9063/alicante-cli/internal/source/pleno"
	"github.com/aam9063/alicante-cli/internal/source/pmva"
	"github.com/aam9063/alicante-cli/internal/source/sede"
	"github.com/aam9063/alicante-cli/internal/source/tramites"
	"github.com/aam9063/alicante-cli/internal/source/transparencia"
	"github.com/aam9063/alicante-cli/internal/source/tributos"
	"github.com/aam9063/alicante-cli/internal/source/web"
	"github.com/aam9063/alicante-cli/internal/source/zbe"
	"github.com/aam9063/alicante-cli/internal/store"
	"github.com/aam9063/alicante-cli/internal/watch"
)

// NoticesSource is the fetch interface of the edictos feed the use case
// needs; the real implementation lives in internal/source/edictos.
type NoticesSource interface {
	Fetch(ctx context.Context, q edictos.Query) (edictos.Feed, error)
}

// baseURLEnv is the environment variable the fetch harness uses to point the
// edictos source at a local fixture server (AGENTS.md §2: `make e2e`).
const baseURLEnv = "ALICANTE_BASE_URL_EDICTOS"

// attribution is the attribution every response of the Ayuntamiento carries
// (P-05).
const attribution = "Ayuntamiento de Alicante"

// edictoNotice is the warning the response meta carries: edictos may contain
// names and documents of third parties. They are shown on the fly and the
// use case keeps nothing beyond the returned structs (P-07).
var edictoNotice = "Los edictos pueden contener nombres y documentos de terceros: se muestran al vuelo y no se guardan."

// edictoNoticePtr is edictoNotice addressed once, for the meta pointer.
var edictoNoticePtr = &edictoNotice

// NoticesQuery is the query of the `notices` command (§5.1, §5.2).
type NoticesQuery struct {
	// Municipal keeps only edictos municipales; Others only the ones of
	// otros organismos. Both set is a usage error.
	Municipal bool
	Others    bool
	// Since and Until bound the pubDate window (§5.2).
	Since *model.Date
	Until *model.Date
	// Grep is a plain-text filter over the title, never a regex (§5.2).
	Grep string
	// Limit caps the number of notices returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// NoticesResult holds the notices with their response meta (§6.1).
type NoticesResult struct {
	Notices []model.Notice
	Meta    output.Meta
}

// defaultProfilesPath is the profiles file of the citaprevia bookings
// (CORE-02): the optional 0600 file that lives next to the config. A path
// that cannot be resolved leaves it empty, which the booking reports as a
// missing profile instead of guessing a location (P-04).
func defaultProfilesPath() string {
	paths, err := config.ResolvePaths(nil)
	if err != nil {
		return ""
	}
	return paths.ProfilesPath
}

// App is the use-case layer every presentation package talks to.
type App struct {
	edictos     NoticesSource
	boe         BOESource
	dogv        DOGVSource
	regs        RegsSource
	urban       UrbanSource
	news        NewsSource
	agenda      AgendaSource
	jobs        JobsSource
	pools       PoolsSource
	pleno       CouncilSource
	placsp      PlacspSource
	grants      GrantsSource
	playas      PlayasSource
	eco         EcoSource
	zbe         ZbeSource
	air         AirSource
	movilidad   TramSource
	bus         BusSource
	taxes       TaxesSource
	budget      BudgetSource
	tramites    ProceduresSource
	sede        HolidaysSource
	carpeta     CarpetaSource
	cita        CitaSource
	street      StreetSource
	agua        WaterSource
	towing      TowingSource
	perdidos    LostFoundSource
	incidencias ReportIssueSource
	housing     HousingSource
	sports      SportsSource
	now         func() time.Time
	version     string

	// regsIndex is the local norm index `regs show` reads (NORM-03 T4);
	// regsIndexWriter is its writable half, the sink `regs sync` fills
	// (T3); regsSync is the walk the sync use case runs. The composition
	// root wires all three; a nil regsIndex makes `regs show` answer an
	// internal failure instead of panicking.
	regsIndex       RegsIndex
	regsIndexWriter RegsIndexWriter
	regsSync        RegsSyncFunc
	// equipIndex is the local facility index `places` reads (DIA-02, S9);
	// equipIndexWriter is its writable half, the sink `places sync` fills;
	// equipSync is the walk the sync use case runs. Both halves live in the
	// same database the normativa index opens (AGENTS.md §7.3).
	equipIndex       PlacesIndex
	equipIndexWriter PlacesIndexWriter
	equipSync        PlacesSyncFunc
	// equipIndexOwnDB marks an adapter placesIndex built itself over the
	// store handle: after a Close the handle is released, so the adapter
	// must be rebuilt, while an injected one stays the answer.
	equipIndexOwnDB bool
	// searchCommands is the command index the universal search matches over
	// (UX-03): the app's own view of the grouped index, wired by the
	// composition root. A nil index answers zero command hits, never an
	// error.
	searchCommands []SearchCommand
	// indexOnce opens the local database once per process; indexErr keeps the
	// failure so every later call answers the same instead of retrying.
	indexOnce sync.Once
	indexErr  error
	// indexDB is the handle this App opened, so Close can release it.
	indexDB *store.DB

	// jobsStore holds the observed-history state of `jobs show` (OPO-02,
	// S5): the real store is the job_status_history table of the local
	// database, opened lazily at the data path once per process. Tests
	// replace it with WithJobStore.
	jobStore     JobStatusStore
	jobStoreOnce sync.Once
	jobStoreErr  error
	// jobStoreDB is the handle `jobs show` opened for the observed history,
	// so a later Close could release it.
	jobStoreDB *store.DB

	// slotsMu guards the courtesy memory of T5: the stored availability
	// answers of the AppointmentSlots use case, keyed by
	// "<área>/<cola>/<fecha>". One process serves several calls (tests, MCP,
	// a future vigilance), so the map needs its lock.
	slotsMu   sync.Mutex
	slotsMemo map[string]slotsEntry

	// profilesPath is the optional profiles file of the citaprevia bookings
	// (0600, CORE-02): where --profile NAME reads the person from. A profile
	// is only ever read, never written here.
	profilesPath string

	// watchComposition is the wiring of the `watch` row (WATCH-01/02): the
	// engine runner (nil in production, where watchRunnerFor arms a fresh one
	// per run so the credentials are read at run time; the tests inject a
	// runner with their own probes and sinks), the lazy watch_state store and
	// its handle.
	watchRunner     *watch.Runner
	watchStateField watch.StateStore
	watchStateOnce  sync.Once
	watchStateErr   error
	watchStoreDB    *store.DB
	// watchConfigPathOverride resolves the config the vigilances live in;
	// the tests set it (the hook style of the profiles path).
	watchConfigPathOverride func() (string, error)
	// watchStdout is the stream the stdout sink writes to; nil means the
	// process stdout (WithWatchOutput sets it).
	watchStdout io.Writer

	// tramitarCatalog is the catalog the `do` use cases read (TRAMITA-03);
	// nil means the real registry of internal/tramitar/catalog. Tests
	// replace it with WithTramitarCatalog, so the plan modes are provable
	// without registering an invented trámite.
	tramitarCatalog TramitarCatalog
	// tramitarCDPEnv is the read of the CDP environment variable the auto
	// mode consults; the tests replace it with WithTramitarCDPEnv.
	tramitarCDPEnv func() string
	// tramitarOpen is the browser factory of the tramitar sessions
	// (TRAMITA-04); nil means browser.Open of internal/browser. The tests
	// replace it with WithTramitarBrowserFactory, so the lifecycle is
	// provable without Chrome.
	tramitarOpen TramitarDriverFactory
	// tramitarSessionsDir is the sessions root (TRAMITA-04); empty means
	// `<datos>/sesiones` under the app data dir (XDG_DATA_HOME honoured).
	// The tests inject a temporary one with WithTramitarSessionsDir, so no
	// test ever writes the real data dir of the owner.
	tramitarSessionsDir string
	// tramitarRemove is the deletion of a session directory (JD-A-001);
	// nil means os.RemoveAll. The tests inject a deterministic remover with
	// WithTramitarRemoveRetry, so the bounded retry and the recovery after a
	// failure are provable without a real locked profile.
	tramitarRemove func(string) error
	// tramitarRemoveAttempts and tramitarRemoveDelay bound the retry of the
	// session directory deletion (JD-A-001): Chrome on Windows keeps
	// flushing its profile for a moment after Terminate.
	tramitarRemoveAttempts int
	tramitarRemoveDelay    time.Duration
}

// Option configures the app in tests and composition roots.
type Option func(*App)

// WithClock installs an explicit clock for the freshness computation (P-08).
func WithClock(f func() time.Time) Option {
	return func(a *App) { a.now = f }
}

// WithEdictosSource replaces the edictos source (tests).
func WithEdictosSource(s NoticesSource) Option {
	return func(a *App) { a.edictos = s }
}

// WithDOGVSource replaces the DOGV source (tests).
func WithDOGVSource(s DOGVSource) Option {
	return func(a *App) { a.dogv = s }
}

// New builds the app with its real sources: the edictos feed, the
// oposiciones listing and the sede calendar, each over the base URL of the
// environment when the fetch harness sets one.
func New(version string, opts ...Option) *App {
	// One sede client serves both pages of the source: the calendar of
	// non-working days and the carpeta ciudadana landing (SEDE-04), each
	// with its own cache namespace.
	sedeClient := sede.NewClient(os.Getenv(sedeBaseEnv), version)
	// One portal client serves both pages of the source: the news listing
	// and the agenda (PUB-01), each with its own cache namespace.
	webClient := web.NewClient(os.Getenv(webBaseEnv), version)
	// The normativa client serves the listing and the sync walk of NORM-03.
	normativaClient := normativa.NewClient(os.Getenv(regsBaseEnv), version).
		WithDraftsBase(os.Getenv(proyectosBaseEnv))
	// The equip client serves the facility sheets and the sync walk of
	// DIA-02 (SRC-EQUIP): the listing and the show read the local index,
	// never the portal (S9).
	equipClient := equip.NewClient(os.Getenv(equipBaseEnv), version)
	a := &App{
		news:           webClient,
		agenda:         webClient,
		edictos:        edictos.NewClient(os.Getenv(baseURLEnv), version),
		boe:            boe.NewClient(os.Getenv(boeBaseURLEnv), version),
		dogv:           dogv.NewClient(os.Getenv(dogvBaseURLEnv), version),
		regs:           normativaClient,
		urban:          normativaClient,
		jobs:           jobsClient(version),
		pools:          poolsClient(version),
		pleno:          pleno.NewClient(os.Getenv(plenoBaseEnv), version),
		placsp:         placsp.NewClient(os.Getenv(placspBaseURLEnv), version),
		grants:         bdns.NewClient(os.Getenv(bdnsBaseURLEnv), version),
		playas:         playas.NewClient(os.Getenv(playasBaseURLEnv), version),
		eco:            eco.NewClient(os.Getenv(ecoBaseURLEnv), version),
		zbe:            zbe.NewClient(os.Getenv(zbeBaseURLEnv), version),
		air:            aire.NewClient(os.Getenv(airBaseURLEnv), version),
		movilidad:      movilidad.NewClient(os.Getenv(tramBaseURLEnv), version),
		bus:            movilidad.NewBusClient(os.Getenv(busBaseURLEnv), version),
		taxes:          tributos.NewClient(os.Getenv(tributosBaseEnv), version),
		budget:         transparencia.NewClient(os.Getenv(transparenciaBaseEnv), version),
		sede:           sedeClient,
		carpeta:        sedeClient,
		cita:           cita.NewClient(os.Getenv(citaBaseEnv), version),
		street:         guia.NewClient(os.Getenv(streetBaseEnv), version),
		agua:           agua.NewClient(os.Getenv(aguaBaseURLEnv), version),
		towing:         grua.NewClient(os.Getenv(gruaBaseURLEnv), version),
		perdidos:       perdidos.NewClient(os.Getenv(perdidosBaseURLEnv), version),
		housing:        pmva.NewClient(os.Getenv(housingBaseURLEnv), version),
		incidencias:    incidencias.NewClient(os.Getenv(incidenciasBaseURLEnv), version),
		now:            time.Now,
		version:        version,
		slotsMemo:      map[string]slotsEntry{},
		profilesPath:   defaultProfilesPath(),
		tramitarCDPEnv: func() string { return os.Getenv(tramitarCDPEnvVar) },
	}
	a.regsSync = normativaClient.SyncList
	a.equipSync = equipClient.Sync
	for _, o := range opts {
		o(a)
	}
	if a.tramites == nil {
		a.tramites = tramites.NewClient(os.Getenv(catalogBaseEnv), os.Getenv(portalBaseEnv), version)
	}
	return a
}

// Notices lists the edictos of the tablon: one polite fetch (P-06), the
// notices filtered by the query, and the meta block with source, freshness
// and cache state (P-05, P-08). An empty result after filtering is a
// success, never an error.
func (a *App) Notices(ctx context.Context, q NoticesQuery) (NoticesResult, error) {
	if q.Municipal && q.Others {
		return NoticesResult{}, errs.New(errs.TypeUsage, "Las opciones --municipal y --others son excluyentes: elige una de las dos.")
	}
	feed, err := a.edictos.Fetch(ctx, edictos.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return NoticesResult{}, err
	}
	meta := output.Meta{
		Source:      edictos.SourceID,
		SourceURL:   edictos.FeedURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: attribution,
		Notice:      edictoNoticePtr,
	}
	if feed.Channel.PubDate != nil {
		published := feed.Channel.PubDate.Format(time.RFC3339)
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return NoticesResult{Notices: filterNotices(feed.Notices, q), Meta: meta}, nil
}

// filterNotices applies the query to the feed order: category, date window,
// plain-text grep and then the limit.
func filterNotices(notices []model.Notice, q NoticesQuery) []model.Notice {
	out := make([]model.Notice, 0, len(notices))
	for _, n := range notices {
		if !categoryMatches(n.Category, q) {
			continue
		}
		if (q.Since != nil || q.Until != nil) && !inWindow(n.PublishedAt, q.Since, q.Until) {
			continue
		}
		if !grepMatches(n, q.Grep) {
			continue
		}
		out = append(out, n)
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out
}

// categoryMatches applies --municipal and --others; with neither flag set
// every category passes.
func categoryMatches(c model.NoticeCategory, q NoticesQuery) bool {
	switch {
	case q.Municipal:
		return c == model.CategoryMunicipal
	case q.Others:
		return c == model.CategoryOtherBody
	default:
		return true
	}
}

// inWindow decides whether a notice belongs to the --since/--until window.
// The published date is read in its own zone (the zone the feed publishes)
// and compared as calendar days; boundary days are included. A notice with
// published_at null cannot be placed in any window, so it only passes when
// no window is asked (P-04: nothing is guessed in).
func inWindow(published *time.Time, since, until *model.Date) bool {
	if published == nil {
		return since == nil && until == nil
	}
	y, m, d := published.Date()
	if since != nil {
		sy, sm, sd := since.Time().UTC().Date()
		before := y < sy || (y == sy && (m < sm || (m == sm && d < sd)))
		if before {
			return false
		}
	}
	if until != nil {
		uy, um, ud := until.Time().UTC().Date()
		after := y > uy || (y == uy && (m > um || (m == um && d > ud)))
		if after {
			return false
		}
	}
	return true
}

// grepMatches is a plain-text contains over the title, insensitive to case;
// it is never a regular expression (§5.2).
func grepMatches(n model.Notice, grep string) bool {
	if grep == "" {
		return true
	}
	return strings.Contains(strings.ToLower(n.Title), strings.ToLower(grep))
}
