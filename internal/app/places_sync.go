package app

// This file holds the sync half of the `places` row (DIA-02, T3): the
// walk `places sync` runs against the portal through the equip source,
// filling the same local database the normativa index opens (one store,
// one file: AGENTS.md §7.3). The sink here is the only writer; the
// listing and the show never touch it.

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/equip"
	"github.com/aam9063/alicante-cli/internal/store"
)

// equipBaseEnv is the environment variable the fetch harness uses to point
// the equip source at a local fixture server (AGENTS.md §2: `make e2e`).
const equipBaseEnv = "ALICANTE_BASE_URL_EQUIP"

// PlacesSyncNotice is the courtesy notice of the sync answer: the walk is
// bounded by the portal's crawl delay, so a first pass takes time on
// purpose (P-06, S9).
var PlacesSyncNotice = "La sincronización respeta el Crawl-delay: 10 del portal entre peticiones, así que una primera pasada tarda varios minutos; las siguientes son incrementales y saltan lo que ya lleva el mismo sha256."

// PlacesSyncQuery is the query of `places sync` (S9).
type PlacesSyncQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: the walk serves the caches only.
	Offline bool
	// Progress, when set, is told about every sheet the walk is about to
	// read; the CLI writes it to stderr, never to stdout (S9).
	Progress func(slug string)
}

// PlacesSyncResult is what `places sync` reports, plus the meta of the
// answer envelope (§6.1).
type PlacesSyncResult struct {
	// Seen, Downloaded, Skipped and Failed are the counts the walk reports.
	Seen       int
	Downloaded int
	Skipped    int
	Failed     int
	Meta       output.Meta
}

// PlacesSyncFunc is the walk the composition root wires (the real one
// lives in the source package); the use case carries it as a function so
// the tests inject a recorder without the source client.
type PlacesSyncFunc func(ctx context.Context, q equip.SyncQuery, sink equip.PlaceIndexSink) (equip.SyncSummary, error)

// PlacesIndex is the local-index interface the `places` use cases read;
// the real implementation is the adapter over internal/store below.
type PlacesIndex interface {
	// Facility answers one stored facility, found=false when the index has
	// none.
	Facility(slug string) (store.FacilityRow, bool, error)
	// Facilities lists every stored facility in title order.
	Facilities() ([]store.FacilityRow, error)
	// SearchFacilities answers the FTS query of --grep.
	SearchFacilities(query string, limit int) ([]store.FacilityRow, error)
}

// PlacesIndexWriter is the writable half of the index: what the walk asks
// the store (the shape of the normativa sink).
type PlacesIndexWriter interface {
	// Put stores one parsed sheet and reports whether the index already
	// held the same sha256 (the incremental answer of S9).
	Put(ficha equip.Ficha) (already bool, err error)
}

// PlacesSync runs the walk (S9): it discovers the inventory through the
// equip source, fills the local index and reports the counts. Progress
// goes to the callback the CLI hands in — stderr there, never stdout —
// and the walk itself reports per-sheet progress the same way.
func (a *App) PlacesSync(ctx context.Context, q PlacesSyncQuery) (PlacesSyncResult, error) {
	if a.equipSync == nil {
		return PlacesSyncResult{}, errs.New(errs.TypeInternal, "Falta la fuente de equipamientos: no se puede sincronizar.")
	}
	_, writer, err := a.placesIndex()
	if err != nil {
		return PlacesSyncResult{}, err
	}
	summary, err := a.equipSync(ctx, equip.SyncQuery{Refresh: q.Refresh, Offline: q.Offline, Progress: q.Progress}, writer)
	if err != nil {
		return PlacesSyncResult{}, err
	}
	meta := output.Meta{
		Source:      equip.SourceID,
		SourceURL:   equip.FichasURL,
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
		Notice:      &PlacesSyncNotice,
	}
	meta = meta.WithAge(a.now())
	return PlacesSyncResult{
		Seen:       summary.Seen,
		Downloaded: summary.Downloaded,
		Skipped:    summary.Skipped,
		Failed:     summary.Failed,
		Meta:       meta,
	}, nil
}

// WithPlacesSync wires the walk the sync use case runs (composition root
// and tests).
func WithPlacesSync(sync PlacesSyncFunc) Option {
	return func(a *App) { a.equipSync = sync }
}

// WithPlacesIndex wires the local facility index into the App (composition
// root and tests).
func WithPlacesIndex(index PlacesIndex, writer PlacesIndexWriter) Option {
	return func(a *App) { a.equipIndex = index; a.equipIndexWriter = writer }
}

// placesIndex returns the local facility index. When the composition root
// injected one, it is the answer; otherwise the adapter is built over the
// database handle the normativa index opens at the configured data path —
// the same file, one store (AGENTS.md §7.3) — the first time a command
// needs it. The handle is opened once per process (the normativa index holds
// it behind a sync.Once), so after App.Close a self-built adapter is NOT
// rebuilt: this method answers the internal failure instead of pretending
// the store came back. Each CLI command builds its own App, and the MCP
// server does not close it, so the path is not reached today (JD-A-004).
func (a *App) placesIndex() (PlacesIndex, PlacesIndexWriter, error) {
	if a.equipIndex != nil && (a.indexDB != nil || !a.equipIndexOwnDB) {
		return a.equipIndex, a.equipIndexWriter, nil
	}
	if a.indexDB == nil {
		if _, err := a.localIndex(); err != nil {
			return nil, nil, err
		}
	}
	if a.indexDB == nil {
		return nil, nil, errs.New(errs.TypeInternal, "No se pudo abrir la base local del índice de equipamientos.")
	}
	adapter := &storePlacesIndex{db: a.indexDB}
	a.equipIndex, a.equipIndexWriter = adapter, adapter
	a.equipIndexOwnDB = true
	return adapter, adapter, nil
}

// storePlacesIndex is the adapter of *store.DB to both halves: reading for
// `places` and `places show`, writing for `places sync`. One type because
// both halves are the same file (AGENTS.md §7.3).
type storePlacesIndex struct {
	db *store.DB
}

func (s *storePlacesIndex) Facility(slug string) (store.FacilityRow, bool, error) {
	return s.db.Facility(slug)
}

func (s *storePlacesIndex) Facilities() ([]store.FacilityRow, error) {
	return s.db.Facilities()
}

func (s *storePlacesIndex) SearchFacilities(query string, limit int) ([]store.FacilityRow, error) {
	return s.db.SearchFacilities(query, limit)
}

// Put stores one parsed sheet (T3) and reports whether the index already
// held the same sha256 (the incremental answer of S9).
func (s *storePlacesIndex) Put(ficha equip.Ficha) (bool, error) {
	previous, found, err := s.db.FacilitySHA256(ficha.Slug)
	if err != nil {
		return false, err
	}
	already := found && previous != "" && previous == ficha.SHA256
	if err := s.db.SaveFacility(facilityRowOf(ficha)); err != nil {
		return false, err
	}
	return already, nil
}

// facilityRowOf maps the raw shape of the source onto the stored row: the
// multiline fields join their lines with a newline, the multiline address
// keeps the pieces the sheet divides, and what the sheet does not publish
// stays empty (P-04).
func facilityRowOf(ficha equip.Ficha) store.FacilityRow {
	row := store.FacilityRow{
		Slug:        ficha.Slug,
		Title:       ficha.Title,
		Kind:        lineageLeaf(ficha.Lineage),
		Lineage:     strings.Join(ficha.Lineage, " › "),
		Phones:      strings.Join(ficha.Phones, "\n"),
		Email:       ficha.Email,
		Schedule:    strings.Join(ficha.Schedule, "\n"),
		Description: ficha.Description,
		District:    ficha.Barrio,
		GuideURL:    ficha.GuideURL,
		Latitude:    ficha.Latitude,
		Longitude:   ficha.Longitude,
		PublishedAt: ficha.PublishedAt,
		ChangedAt:   ficha.ChangedAt,
		SourceURL:   ficha.SourceURL,
		RetrievedAt: ficha.RetrievedAt.Format(time.RFC3339),
		SHA256:      ficha.SHA256,
	}
	row.Address = addressOf(ficha)
	return row
}

// lineageLeaf is the innermost level of the published taxonomy, the word
// the --kind filter matches («Bibliotecas»).
func lineageLeaf(lineage []string) string {
	if len(lineage) == 0 {
		return ""
	}
	return lineage[len(lineage)-1]
}

// addressOf renders the address with the pieces the sheet publishes,
// keeping them in the order the page divides them (tipo de vía, calle,
// número, piso, CP). A missing piece leaves no empty commas behind (P-04).
func addressOf(ficha equip.Ficha) string {
	parts := make([]string, 0, 5)
	if ficha.StreetType != "" || ficha.Street != "" {
		street := strings.TrimSpace(ficha.StreetType + " " + ficha.Street)
		if ficha.Number != "" {
			street += ", " + ficha.Number
		}
		parts = append(parts, street)
	}
	if ficha.Floor != "" {
		parts = append(parts, ficha.Floor)
	}
	if ficha.PostalCode != "" {
		parts = append(parts, ficha.PostalCode)
	}
	return strings.Join(parts, ", ")
}
