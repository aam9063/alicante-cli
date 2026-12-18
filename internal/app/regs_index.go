package app

// The index-backed use cases of the normativa row (NORM-03, tasks T3/T4):
// `regs sync` walks the source through the source package and fills the
// local store; `regs show` serves the norm from that store. The store
// adapter here is the only place internal/app touches internal/store
// (AGENTS.md §5.1: the app layer owns persistence mapping).

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/normativa"
	"github.com/aam9063/alicante-cli/internal/store"
)

// RegsStored is the row shape the index layer answers: the stored form of
// ARRANQUE §4 `Regulation` (the bulletin flattened into three fields) plus
// the stored articles, already ordered as the norm publishes them.
type RegsStored struct {
	Title       string
	Kind        string
	Subkind     string
	Area        string
	ApprovedBy  string
	ApprovedAt  string
	Bulletin    string
	BulletinNum string
	BulletinDay string
	InForceFrom string
	PDFURL      string
	SHA256      string
	Source      string
	SourceURL   string
	// RetrievedAt is the RFC3339 stamp the sync wrote: the §4 base of the
	// show answer carries it back, so no command invents a date (P-04).
	RetrievedAt string
	Articles    []RegsStoredArticle
}

// RegsStoredArticle is the stored form of one §4 `Article`.
type RegsStoredArticle struct {
	Number  string
	Heading string
	Text    string
	Path    string
}

// RegsIndex is the local-index interface the show use case reads; the real
// implementation is the adapter over internal/store below.
type RegsIndex interface {
	// Regulation answers one stored norm, found=false when the index has
	// none (the honest empty of `regs show --offline`).
	Regulation(id string) (RegsStored, bool, error)
	// SearchArticlesIn answers the full-text search of `regs search`,
	// narrowed by the kind and the area of the norm (NORM-04).
	SearchArticlesIn(query, kind, area string, limit int) ([]store.ArticleHit, error)
	// RegulationKindArea names the kind and the area of a stored norm, so a
	// hit can carry the norm it belongs to.
	RegulationKindArea(id string) (title, kind, area string, found bool, err error)
	// Regulations lists every stored norm; `bulletin bop` reads the BOP
	// references the sync parsed from the Ayuntamiento's PDFs (PUB-02).
	Regulations() ([]store.RegulationRow, error)
}

// RegsIndexWriter is the writable half of the index: what the sync walk
// needs from the store, shaped for the source package (T3).
type RegsIndexWriter interface {
	// Indexed reports whether the norm is already stored with the same PDF
	// file identity.
	Indexed(id, pdfURL string) (bool, error)
	// Put stores one norm with its articles and reports whether the store
	// already held the same sha256.
	Put(norm model.Regulation) (already bool, err error)
}

// RegsShowQuery is the query of `regs show ID [--article N]` (S2).
type RegsShowQuery struct {
	// ID is the stable id of the norm (normativa-<n>).
	ID string
	// Article is the 1-based article number the caller asked for; zero
	// means the whole norm.
	Article int
	// Offline is --offline: serve the local index, never the network.
	Offline bool
}

// RegsShowResult carries the norm, the optional single article and the meta
// block of the answer (§6.1).
type RegsShowResult struct {
	Norm    model.Regulation
	Article *model.Article
	Meta    output.Meta
}

// RegsShowNotice is the P-05 notice of every show answer: the official
// version of the norm is the one the bulletin published.
var RegsShowNotice = "La versión oficial de la norma es la publicada en el boletín correspondiente; el texto que sirve este comando proviene del PDF publicado en la web municipal."

// RegsShow answers one norm from the local index: the whole norm or, with
// --article N, that one article. The index is the only source of the body:
// the command never downloads the PDF on the fly, so the answer is the
// synced version the person indexed (T4).
func (a *App) RegsShow(_ context.Context, q RegsShowQuery) (RegsShowResult, error) {
	index, err := a.localIndex()
	if err != nil {
		return RegsShowResult{}, err
	}
	if strings.TrimSpace(q.ID) == "" {
		return RegsShowResult{}, errs.New(errs.TypeUsage, "Falta el identificador de la norma: ejecuta `regs sync` y después `regs show normativa-<n>`.")
	}
	if q.Article < 0 {
		return RegsShowResult{}, errs.Newf(errs.TypeUsage, "La opción --article no admite números negativos: pide un artículo concreto (por ejemplo --article 3) o no lo pases para ver la norma completa.")
	}
	stored, found, err := index.Regulation(q.ID)
	if err != nil {
		return RegsShowResult{}, err
	}
	if !found {
		if q.Offline {
			return RegsShowResult{}, errs.New(errs.TypeSourceUnavailable, "El modo sin red no tiene esa norma en el índice local: ejecuta `regs sync` para llenarlo.")
		}
		return RegsShowResult{}, errs.Newf(errs.TypeNotFound, "No hay ninguna norma %q en el índice local: ejecuta `regs sync` para llenarlo y prueba de nuevo.", q.ID)
	}
	norm, err := storedRegulation(q.ID, stored)
	if err != nil {
		return RegsShowResult{}, err
	}
	res := RegsShowResult{Norm: norm}
	if q.Article > 0 {
		var chosen *model.Article
		for i := range norm.Articles {
			if norm.Articles[i].Number == strconv.Itoa(q.Article) {
				chosen = &norm.Articles[i]
				break
			}
		}
		if chosen == nil {
			return RegsShowResult{}, errs.Newf(errs.TypeUsage, "La norma %s no lleva ningún artículo %d: su texto tiene %d artículos numerados. Pide uno de ellos o no pases --article para ver la norma completa.", q.ID, q.Article, len(norm.Articles))
		}
		article := *chosen
		res.Article = &article
	}
	meta := output.Meta{
		Source:      norm.Source,
		SourceURL:   norm.SourceURL,
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
		Notice:      &RegsShowNotice,
	}
	meta = meta.WithAge(a.now())
	res.Meta = meta
	return res, nil
}

// storedRegulation maps the stored row onto the §4 Regulation: the bulletin
// back together from its three columns, the dates parsed as ISO calendar
// days (empty stays null, a broken date stops instead of being invented,
// P-04) and every article with its own base.
func storedRegulation(id string, stored RegsStored) (model.Regulation, error) {
	retrievedAt, err := time.Parse(time.RFC3339, stored.RetrievedAt)
	if err != nil {
		e := errs.Newf(errs.TypeInternal, "El índice local guarda una norma con una fecha de consulta ilegible (%q).", stored.RetrievedAt)
		e.Detail = err.Error()
		return model.Regulation{}, e
	}
	norm := model.Regulation{
		Base: model.Base{
			ID:        id,
			Source:    stored.Source,
			SourceURL: stored.SourceURL,
			// The stored articles and the norm share the moment the sync
			// stamped: the show answer reports its own freshness in Meta,
			// and the §4 base keeps the one the source gave (P-04).
			RetrievedAt: retrievedAt,
		},
		Title: stored.Title,
		Kind:  model.RegulationKind(stored.Kind),
	}
	if stored.Subkind != "" {
		subkind := stored.Subkind
		norm.Subkind = &subkind
	}
	if stored.Area != "" {
		area := stored.Area
		norm.Area = &area
	}
	if stored.ApprovedBy != "" {
		approvedBy := stored.ApprovedBy
		norm.ApprovedBy = &approvedBy
	}
	approvedAt, err := storedDate(stored.ApprovedAt)
	if err != nil {
		return model.Regulation{}, err
	}
	norm.ApprovedAt = approvedAt
	if stored.Bulletin != "" {
		var number *string
		if stored.BulletinNum != "" {
			n := stored.BulletinNum
			number = &n
		}
		var date *model.Date
		if stored.BulletinDay != "" {
			d, err := storedDate(stored.BulletinDay)
			if err != nil {
				return model.Regulation{}, err
			}
			date = d
		}
		norm.Bulletin = &model.BulletinRef{
			Name:   model.BulletinName(stored.Bulletin),
			Number: number,
			Date:   date,
		}
	}
	inForce, err := storedDate(stored.InForceFrom)
	if err != nil {
		return model.Regulation{}, err
	}
	norm.InForceFrom = inForce
	if stored.PDFURL != "" {
		pdfURL := stored.PDFURL
		norm.PDFURL = &pdfURL
	}
	if stored.SHA256 != "" {
		sha := stored.SHA256
		norm.SHA256 = &sha
	}
	retrieved := norm.RetrievedAt
	ordered := make([]RegsStoredArticle, len(stored.Articles))
	copy(ordered, stored.Articles)
	sortStoredArticles(ordered)
	articles := make([]model.Article, 0, len(ordered))
	for _, sa := range ordered {
		article := model.Article{
			Base: model.Base{
				ID:          id + "#" + sa.Number,
				Source:      stored.Source,
				SourceURL:   stored.SourceURL,
				RetrievedAt: retrieved,
			},
			RegulationID: id,
			Number:       sa.Number,
			Text:         sa.Text,
		}
		if sa.Heading != "" {
			heading := sa.Heading
			article.Heading = &heading
		}
		if sa.Path != "" {
			article.Path = strings.Split(sa.Path, " > ")
		}
		articles = append(articles, article)
	}
	norm.Articles = articles
	return norm, nil
}

// sortStoredArticles orders the articles by their numeric number when every
// number is one (1, 2, ..., 96), keeping the stored order otherwise: article
// 10 never lands between 1 and 2, whatever the store answered (T4).
func sortStoredArticles(articles []RegsStoredArticle) {
	numeric := true
	for _, a := range articles {
		if !isDigitString(a.Number) {
			numeric = false
			break
		}
	}
	if !numeric {
		return
	}
	for i := 1; i < len(articles); i++ {
		for j := i; j > 0 && digitLess(articles[j].Number, articles[j-1].Number); j-- {
			articles[j], articles[j-1] = articles[j-1], articles[j]
		}
	}
}

func isDigitString(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func digitLess(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return strings.Compare(a, b) < 0
}

// storedDate parses an ISO calendar day of the stored row; empty answers
// null and anything that does not parse stops instead of being invented
// (P-04).
func storedDate(s string) (*model.Date, error) {
	if s == "" {
		return nil, nil
	}
	d, err := model.ParseDate(s)
	if err != nil {
		return nil, errs.Newf(errs.TypeSourceChanged, "El índice local lleva una fecha que no es un día: %q (%v).", s, err)
	}
	return &d, nil
}

// RegsSyncQuery is the query of `regs sync` (T3).
type RegsSyncQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: the walk serves the caches only.
	Offline bool
}

// RegsSyncResult is what `regs sync` reports (T3), plus the meta of the
// answer envelope.
type RegsSyncResult struct {
	// Downloaded, Skipped and Failed are the counts the walk reports.
	Downloaded int
	Skipped    int
	Failed     int
	// Total is the number of unique norms the walk saw.
	Total int
	Meta  output.Meta
}

// RegsSyncNotice is the courtesy notice of the sync answer: the walk is
// bounded by the portal's crawl delay, so a first pass takes time on
// purpose (P-06).
var RegsSyncNotice = "La sincronización respeta el Crawl-delay: 10 del portal entre peticiones, así que una primera pasada tarda varios minutos; las siguientes son incrementales y casi instantáneas."

// RegsSync walks the listing and fills the local index (T3): download one
// norm at a time, skip what is already indexed with the same sha256 and
// report the counts. The index writer of the App is the sink the source
// walk asks; the concrete client the walk needs travels through the
// composition root.
func (a *App) RegsSync(ctx context.Context, q RegsSyncQuery) (RegsSyncResult, error) {
	if a.regs == nil {
		return RegsSyncResult{}, errNoRegsSource()
	}
	if _, err := a.localIndex(); err != nil {
		return RegsSyncResult{}, err
	}
	if a.regsSync == nil {
		return RegsSyncResult{}, errs.New(errs.TypeInternal, "Falta el índice local de normativa: no se puede sincronizar.")
	}
	summary, err := a.regsSync(ctx, normativa.SyncQuery{Refresh: q.Refresh, Offline: q.Offline}, a.regsIndexWriter)
	if err != nil {
		return RegsSyncResult{}, err
	}
	meta := output.Meta{
		Source:      normativa.SourceID,
		SourceURL:   normativa.IndexURL,
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
		Notice:      &RegsSyncNotice,
	}
	meta = meta.WithAge(a.now())
	return RegsSyncResult{
		Downloaded: summary.Downloaded,
		Skipped:    summary.Skipped,
		Failed:     summary.Failed,
		Total:      summary.Total,
		Meta:       meta,
	}, nil
}

// RegsSyncFunc is the walk the composition root wires (the real one lives
// in the source package); the use case carries it as a function so the
// tests inject a recorder without the source client.
type RegsSyncFunc func(ctx context.Context, q normativa.SyncQuery, sink normativa.RegsIndexSink) (normativa.SyncSummary, error)

// WithRegsIndex wires the local index into the App (composition root and
// tests): the same adapter serves both halves.
func WithRegsIndex(index RegsIndex, writer RegsIndexWriter) Option {
	return func(a *App) { a.regsIndex = index; a.regsIndexWriter = writer }
}

// WithRegsSync wires the walk the sync use case runs (composition root and
// tests).
func WithRegsSync(sync RegsSyncFunc) Option {
	return func(a *App) { a.regsSync = sync }
}

// Close releases the local database when this App opened it, so a process
// that finishes its command never leaves the file locked (Windows keeps the
// handle until close). An App wired with an outside index closes nothing.
// Close releases every store handle the App opened: the normativa index and
// the observed history of `jobs show`. Both are opened lazily, so a long-lived
// process (the MCP server) must not depend on a caller remembering the second
// one; a second Close is safe and releases nothing.
func (a *App) Close() error {
	var first error
	if a.indexDB != nil {
		first = a.indexDB.Close()
		a.indexDB = nil
		a.regsIndex = nil
		a.regsIndexWriter = nil
	}
	if a.watchStoreDB != nil {
		if err := a.watchStoreDB.Close(); err != nil && first == nil {
			first = err
		}
		a.watchStoreDB = nil
		a.watchStateField = nil
	}
	if err := a.CloseJobStore(); err != nil && first == nil {
		first = err
	}
	return first
}

// localIndex returns the local index, opening the database at the configured
// data path the first time a command needs it: `regs list` never touches the
// store, so the file only appears when someone asks for a norm or syncs.
func (a *App) localIndex() (RegsIndex, error) {
	if a.regsIndex != nil {
		return a.regsIndex, nil
	}
	a.indexOnce.Do(func() {
		paths, err := config.ResolvePaths(nil)
		if err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo resolver la ruta de la base local: el índice de normativa no está disponible.")
			e.Detail = err.Error()
			a.indexErr = e
			return
		}
		// The debug log of the resolution (AGENTS.md §2, DEUDA-01 S1): where
		// the local index comes from, so a person can see which file the
		// answer read. The path is a machine path, never personal data.
		output.Debugf("app: índice local de normativa en %s", paths.DataPath)
		// The data directory is created 0700 on first use, the same rule
		// CORE-02 applies to the config and the profiles (P-07).
		if err := paths.EnsureDirs(); err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo crear la carpeta de la base local del índice de normativa.")
			e.Detail = err.Error()
			a.indexErr = e
			return
		}
		db, err := store.Open(paths.DataPath)
		if err != nil {
			e := errs.New(errs.TypeInternal, "No se pudo abrir la base local del índice de normativa.")
			e.Detail = err.Error()
			a.indexErr = e
			return
		}
		a.indexDB = db
		a.regsIndex, a.regsIndexWriter = NewRegsIndex(db)
	})
	if a.indexErr != nil {
		return nil, a.indexErr
	}
	return a.regsIndex, nil
}

// storeRegsIndex is the adapter of *store.DB to both halves: reading for
// `regs show`, writing for `regs sync`. One type because both halves are
// the same file (AGENTS.md §7.3).
type storeRegsIndex struct {
	db *store.DB
}

// NewRegsIndex builds the local-index adapter over an open store: the App
// keeps it as both halves (T3 writes, T4 reads).
func NewRegsIndex(db *store.DB) (RegsIndex, RegsIndexWriter) {
	adapter := &storeRegsIndex{db: db}
	return adapter, adapter
}

// Regulations lists every stored norm (PUB-02: the BOP row).
func (s *storeRegsIndex) Regulations() ([]store.RegulationRow, error) {
	return s.db.ListRegulations()
}

// Regulation answers one stored norm (T4).
func (s *storeRegsIndex) SearchArticlesIn(query, kind, area string, limit int) ([]store.ArticleHit, error) {
	return s.db.SearchArticlesIn(query, kind, area, limit)
}

// RegulationKindArea reads the three fields a search hit shows about its norm.
func (s *storeRegsIndex) RegulationKindArea(id string) (string, string, string, bool, error) {
	row, found, err := s.db.Regulation(id)
	if err != nil || !found {
		return "", "", "", found, err
	}
	return row.Title, row.Kind, row.Area, true, nil
}

func (s *storeRegsIndex) Regulation(id string) (RegsStored, bool, error) {
	row, found, err := s.db.Regulation(id)
	if err != nil || !found {
		return RegsStored{}, found, err
	}
	articles, err := s.db.Articles(id)
	if err != nil {
		return RegsStored{}, false, err
	}
	return RegsStored{
		Title:       row.Title,
		Kind:        row.Kind,
		Subkind:     row.Subkind,
		Area:        row.Area,
		ApprovedBy:  row.ApprovedBy,
		ApprovedAt:  row.ApprovedAt,
		Bulletin:    row.BulletinName,
		BulletinNum: row.BulletinNumber,
		BulletinDay: row.BulletinDate,
		InForceFrom: row.InForceFrom,
		PDFURL:      row.PDFURL,
		SHA256:      row.SHA256,
		RetrievedAt: row.RetrievedAt,
		Source:      row.Source,
		SourceURL:   row.SourceURL,
		Articles:    storedArticles(articles),
	}, true, nil
}

// Indexed reports whether the norm is stored with the same PDF identity
// (T3). A norm without a PDF URL is never «the same»: the ficha lost its
// document and the walk re-reads it.
func (s *storeRegsIndex) Indexed(id, pdfURL string) (bool, error) {
	sha, found, err := s.db.RegulationSHA256(id)
	if err != nil || !found {
		return false, err
	}
	row, found, err := s.db.Regulation(id)
	if err != nil || !found {
		return false, err
	}
	return pdfURL != "" && row.PDFURL == pdfURL && sha != "", nil
}

// Put stores one norm with its articles (T3) and reports whether the store
// already held the same sha256 (the incremental answer of S2).
func (s *storeRegsIndex) Put(norm model.Regulation) (bool, error) {
	previous, found, err := s.db.RegulationSHA256(norm.ID)
	if err != nil {
		return false, err
	}
	newSHA := ""
	if norm.SHA256 != nil {
		newSHA = *norm.SHA256
	}
	already := found && previous != "" && previous == newSHA
	row := store.RegulationRow{
		ID:             norm.ID,
		Title:          norm.Title,
		Kind:           string(norm.Kind),
		Subkind:        deref(norm.Subkind),
		Area:           deref(norm.Area),
		ApprovedBy:     deref(norm.ApprovedBy),
		ApprovedAt:     dateField(norm.ApprovedAt),
		BulletinName:   bulletinName(norm),
		BulletinNumber: bulletinNumber(norm),
		BulletinDate:   bulletinDate(norm),
		InForceFrom:    dateField(norm.InForceFrom),
		PDFURL:         deref(norm.PDFURL),
		SHA256:         newSHA,
		Source:         norm.Source,
		SourceURL:      norm.SourceURL,
		RetrievedAt:    norm.RetrievedAt.Format(time.RFC3339),
	}
	articles := make([]store.ArticleRow, 0, len(norm.Articles))
	for _, art := range norm.Articles {
		articles = append(articles, store.ArticleRow{
			Number:  art.Number,
			Heading: deref(art.Heading),
			Text:    art.Text,
			Path:    strings.Join(art.Path, " > "),
		})
	}
	// One transaction for the norm and its articles: a crash can never leave
	// a fresh sha256 next to the previous text, which the incremental sync
	// would then trust for ever.
	if err := s.db.SaveRegulation(row, articles); err != nil {
		return false, err
	}
	return already, nil
}

func storedArticles(rows []store.ArticleRow) []RegsStoredArticle {
	out := make([]RegsStoredArticle, 0, len(rows))
	for _, r := range rows {
		out = append(out, RegsStoredArticle{
			Number:  r.Number,
			Heading: r.Heading,
			Text:    r.Text,
			Path:    r.Path,
		})
	}
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func dateField(d *model.Date) string {
	if d == nil {
		return ""
	}
	return d.String()
}

func bulletinName(n model.Regulation) string {
	if n.Bulletin == nil {
		return ""
	}
	return string(n.Bulletin.Name)
}

func bulletinNumber(n model.Regulation) string {
	if n.Bulletin == nil || n.Bulletin.Number == nil {
		return ""
	}
	return *n.Bulletin.Number
}

func bulletinDate(n model.Regulation) string {
	if n.Bulletin == nil || n.Bulletin.Date == nil {
		return ""
	}
	return n.Bulletin.Date.String()
}
