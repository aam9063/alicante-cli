package transparencia

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// SourceID is the source identifier of the portal in docs/ARRANQUE.md §2.1
// and docs/legal.md (row SRC-TRANSP).
const SourceID = "SRC-TRANSP"

// PortalURL is the canonical URL of the portal of open government: the
// identity of the attribution and the legal row (docs/legal.md, SRC-TRANSP).
const PortalURL = "https://www.alicante.es/es/gobierno-abierto"

// BudgetListURL is the canonical URL of the listing that names one budget
// entry per exercise, with its link.
const BudgetListURL = "https://www.alicante.es/es/gobierno-abierto/transparencia/presupuestos-y-rendici%C3%B3n-de-cuentas/presupuestos-con-descripci%C3%B3n-de-las-principales-partidas-presupuestarias"

// ModificationsURL is the canonical URL of the credit-modifications listing.
const ModificationsURL = "https://www.alicante.es/es/gobierno-abierto/transparencia/presupuestos-y-rendici%C3%B3n-de-cuentas/modificaciones-presupuestarias"

// TTL is the cache freshness window of the source (docs/feature-map.md:
// caché 6 h, docs/ARRANQUE.md §7.2: the public-money cadence of «boletines,
// pleno, contratos, subvenciones»; the same portal publishes them all).
const TTL = 6 * time.Hour

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "transparencia"

// changedMessage is the one-sentence Spanish message of every
// source_changed failure, with the pre-filled issue link of §6.3.
const changedMessage = "La web del Ayuntamiento ha cambiado: el portal de gobierno abierto ya no responde como antes. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=El+portal+de+gobierno+abierto+ha+cambiado"

// Kind values of a served document: what the portal publishes it as.
const (
	KindPresupuesto  = "presupuesto"
	KindModificacion = "modificacion"
	KindLiquidacion  = "liquidacion"
)

// Side values of a chapter summary, as the PDF names it.
const (
	SideIngresos = "ingresos"
	SideGastos   = "gastos"
)

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Year is --year: the exercise to serve. Zero means the newest exercise
	// the listing publishes.
	Year int
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Chapter is one chapter row of a chapter-summary PDF, exactly as the PDF
// publishes it: the chapter number and name, and the amount as a verbatim
// string (nothing is converted or computed).
type Chapter struct {
	// Side is the budget side the document names: ingresos or gastos.
	Side string
	// Number is the chapter number the PDF publishes.
	Number int
	// Name is the chapter name the PDF publishes, verbatim.
	Name string
	// Amount is the amount the PDF publishes, verbatim with its Spanish
	// decimal notation («133.176.863,60»).
	Amount string
}

// Document is one document the portal publishes for an exercise: a document
// of the exercise page (budget or liquidation) or one credit-modification
// expediente. Every field is what the page publishes; a date the page does
// not publish stays null (P-04).
type Document struct {
	// ID is the stable identifier of the document, derived from the year,
	// the section heading and the title the portal publishes, never from a
	// row position.
	ID string
	// Kind is presupuesto, modificacion or liquidacion, read from what the
	// page publishes the document as.
	Kind string
	// Year is the exercise the document belongs to, as the page publishes it
	// (the exercise of the documentation page, or the year the modification
	// title names).
	Year int
	// Organism is the section heading the documentation page publishes
	// («Presupuesto General del Ayuntamiento de Alicante 2025», «Patronato
	// Municipal de Turismo 2025»); empty on modification expedientes, which
	// the listing publishes without a section of their own.
	Organism string
	// Title is the link text the page publishes, verbatim.
	Title string
	// URL is the link the page publishes, canonical.
	URL string
	// ApprovedOn is the approval date the documentation page publishes in
	// its introduction for the municipal exercise («aprobado definitivamente
	// en la Junta de Gobierno Local de fecha 8 de abril de 2025»); nil when
	// the page publishes none.
	ApprovedOn *model.Date
	// PublishedOn is the BOP publication date the page publishes for the
	// exercise («publicado en el Boletín Oficial de la Provincia de Alicante
	// el 9 de abril de 2025»), or the date a modification title carries
	// («Publicación BOP 20/11/2025»); nil when none is published.
	PublishedOn *model.Date
	// Currency is the currency the PDF names for the amounts («Euros»),
	// served as EUR; empty when the document publishes no amounts.
	Currency string
	// Chapters are the chapter rows of a chapter-summary PDF of the
	// municipal budget; nil on every other document.
	Chapters []Chapter
	// Total is the total the PDF publishes («TOTAL PRESUPUESTO DE
	// INGRESOS: 347.291.019,24»), verbatim; nil on every other document.
	Total *string
}

// Budget is the parsed outcome of one query, with the freshness data the
// response envelope needs (P-08).
type Budget struct {
	// Year is the exercise served: the query year, or the newest exercise
	// the listing publishes when none was asked.
	Year int
	// Items are the documents of the exercise: the documentation of the
	// exercise page in page order, then the credit-modification expedientes
	// of the year in listing order.
	Items []Document
	// UpdatedAt is the «Última actualización» stamp the exercise page
	// publishes for itself; nil when it carries none (P-04).
	UpdatedAt *time.Time
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx, from the most recent of the fetches that
	// contributed to the answer.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
	// ChapterNotes are the reasons the chapter amounts of the municipal
	// summaries could not be read on this machine, one per unreadable
	// chapter-summary PDF (the engine's layout, never a changed source);
	// empty when every summary read. The documents of the exercise serve
	// anyway: one part that cannot be read does not sink the answer.
	ChapterNotes []string
	// ExerciseNote says what the approval dates of the exercise cannot: that
	// the portal publishes a prórroga, only the initial approval, or no
	// definitive approval date the parser reads. Empty when the date is
	// served.
	ExerciseNote string
}

// Client fetches and parses the portal pages and the chapter-summary PDFs.
// It is the only place that knows how to reach www.alicante.es: every other
// package goes through it via internal/app (AGENTS.md §5.1).
type Client struct {
	host string
	hc   *httpx.Client
}

// NewClient builds a client for the portal at host ("" means the canonical
// www.alicante.es) with its own polite HTTP client and in-memory cache.
// host carries only scheme and authority: every page keeps its canonical
// path, so one fixture server can serve all of them (AGENTS.md §2:
// ALICANTE_BASE_URL_TRANSPARENCIA).
func NewClient(host, version string) *Client {
	if host == "" {
		host = "https://www.alicante.es"
	}
	return &Client{
		host: strings.TrimSuffix(host, "/"),
		hc: httpx.New(httpx.Options{
			Version: version,
			Cache:   httpx.NewCache(nil),
		}),
	}
}

// NewWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewWithClient(host string, hc *httpx.Client) *Client {
	if host == "" {
		host = "https://www.alicante.es"
	}
	return &Client{host: strings.TrimSuffix(host, "/"), hc: hc}
}

// SourceURL returns the canonical URL of the portal for attribution (P-05),
// whatever host the fetch used.
func (c *Client) SourceURL() string { return PortalURL }

// fetchURL rewrites a canonical portal URL against the host the client was
// built with, so a fetch harness serves every page of the source. The path
// and the query are the identity of the page and ride unchanged.
func (c *Client) fetchURL(canonical string) string {
	u, err := url.Parse(canonical)
	if err != nil {
		return canonical
	}
	fetch := c.host + u.EscapedPath()
	if u.RawQuery != "" {
		fetch += "?" + u.RawQuery
	}
	return fetch
}

// Fetch serves one exercise of the portal: the budget listing to find the
// exercise, its documentation page, the two chapter-summary PDFs of the
// municipal section, and the modification listing for the expedientes of
// the year. One request per page at most (P-06). A year the listing does
// not publish is an empty answer with its freshness, never an error (S5).
func (c *Client) Fetch(ctx context.Context, q Query) (Budget, error) {
	listing, err := c.fetchListing(ctx, q)
	if err != nil {
		return Budget{}, err
	}
	year := q.Year
	if year <= 0 {
		year = listing.NewestYear
	}
	out := Budget{Year: year, RetrievedAt: listing.RetrievedAt, AgeSeconds: listing.AgeSeconds, Stale: listing.Stale, FromCache: listing.FromCache}
	if q.Year > 0 && !listing.hasYear(year) {
		return out, nil
	}
	row := listing.exerciseRow(year)
	exercise, err := c.fetchExercise(ctx, row.URL, year, q)
	if err != nil {
		return Budget{}, err
	}
	mods, err := c.fetchModifications(ctx, year, q)
	if err != nil {
		return Budget{}, err
	}
	out.Items = append(exercise.Items, mods.Items...)
	out.UpdatedAt = exercise.UpdatedAt
	out.ChapterNotes = exercise.ChapterNotes
	out.ExerciseNote = exerciseNote(row, exercise.Items)
	// The freshness of the answer is the most recent of the fetches that
	// contributed: the documents come from the exercise page and the
	// modifications listing, not from the listing that named the exercise.
	if listing.RetrievedAt.Before(exercise.RetrievedAt) {
		out.RetrievedAt = exercise.RetrievedAt
		out.AgeSeconds = exercise.AgeSeconds
		out.Stale = exercise.Stale
		out.FromCache = exercise.FromCache
	}
	if listing.RetrievedAt.Before(mods.RetrievedAt) {
		out.RetrievedAt = mods.RetrievedAt
		out.AgeSeconds = mods.AgeSeconds
		out.Stale = mods.Stale
		out.FromCache = mods.FromCache
	}
	return out, nil
}

// listingEntry is one row of the budget listing: the link the page
// publishes for one exercise.
type listingEntry struct {
	Title string
	URL   string
	// ExerciseYear is the year the row names for the exercise: «para
	// ejercicio 2023» on the prorrogated rows, otherwise the first year of
	// the title.
	ExerciseYear int
}

// listing is the parsed budget listing.
type listing struct {
	// Entries are the rows of the page, in page order.
	Entries []listingEntry
	// NewestYear is the newest exercise year the page publishes.
	NewestYear  int
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// hasYear reports whether the listing names the exercise year.
func (l listing) hasYear(year int) bool {
	for _, e := range l.Entries {
		if e.ExerciseYear == year {
			return true
		}
	}
	return false
}

// exerciseNote phrases what the answer has to say about the approval of the
// exercise, from the title of its row in the listing and the dates its page
// gave.
func exerciseNote(row listingEntry, docs []Document) string {
	folded := slug(row.Title)
	switch {
	case strings.Contains(folded, "prorroga"):
		return fmt.Sprintf("El portal publica el ejercicio %d como prórroga del presupuesto anterior («%s»), sin fecha de aprobación propia.", row.ExerciseYear, row.Title)
	case strings.Contains(folded, "aprobacion-inicial"):
		return fmt.Sprintf("El portal solo publica la aprobación inicial del ejercicio %d: todavía no es el presupuesto definitivo.", row.ExerciseYear)
	}
	for _, d := range docs {
		if d.ApprovedOn != nil {
			return ""
		}
	}
	return fmt.Sprintf("La página del ejercicio %d no da una fecha de aprobación definitiva que se pueda leer, así que no se sirve ninguna: consúltala en %s.", row.ExerciseYear, row.URL)
}

// exerciseRow picks the documentation page of one exercise among the rows
// that name it: the reusable-format rows lose against a document row, and
// among the remaining ones the definitive approval wins over the initial
// one, because it is the budget that stands. Everything the rule reads is
// text the page publishes.
func (l listing) exerciseRow(year int) listingEntry {
	var candidates []listingEntry
	for _, e := range l.Entries {
		if e.ExerciseYear == year {
			candidates = append(candidates, e)
		}
	}
	if len(candidates) == 0 {
		return listingEntry{}
	}
	var docs []listingEntry
	for _, e := range candidates {
		if !strings.Contains(strings.ToLower(e.Title), "formato reutilizable") {
			docs = append(docs, e)
		}
	}
	if len(docs) == 0 {
		docs = candidates
	}
	for _, e := range docs {
		if strings.Contains(e.Title, "(Aprobación Definitiva)") {
			return e
		}
	}
	for _, e := range docs {
		if !strings.Contains(e.Title, "(Aprobación Inicial)") {
			return e
		}
	}
	return docs[0]
}

// fetchListing reads the budget listing and parses it: one request per
// cache window at most (P-06).
func (c *Client) fetchListing(ctx context.Context, q Query) (listing, error) {
	res, err := c.fetch(ctx, BudgetListURL, q)
	if err != nil {
		return listing{}, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return listing{}, changed(fmt.Sprintf("HTTP %d en la página de presupuestos %s", res.StatusCode, BudgetListURL))
	}
	entries, err := parseBudgetListing(res.Body)
	if err != nil {
		return listing{}, err
	}
	l := listing{Entries: entries, RetrievedAt: res.RetrievedAt.Truncate(time.Second), AgeSeconds: res.AgeSeconds, Stale: res.Stale, FromCache: res.FromCache}
	for _, e := range entries {
		if e.ExerciseYear > l.NewestYear {
			l.NewestYear = e.ExerciseYear
		}
	}
	if l.NewestYear == 0 {
		return listing{}, changed("la página de presupuestos ya no publica ningún ejercicio con año legible")
	}
	return l, nil
}

// fetchExercise reads one exercise documentation page, downloads the two
// chapter-summary PDFs of the municipal section and parses everything into
// documents (S5: the amounts are the ones the PDFs publish).
func (c *Client) fetchExercise(ctx context.Context, pageURL string, year int, q Query) (Budget, error) {
	res, err := c.fetch(ctx, pageURL, q)
	if err != nil {
		return Budget{}, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Budget{}, changed(fmt.Sprintf("HTTP %d en la página del ejercicio %s", res.StatusCode, pageURL))
	}
	var b Budget
	b.Year = year
	docs, updated, err := parseExercisePage(res.Body, pageURL, year)
	if err != nil {
		return Budget{}, err
	}
	b.UpdatedAt = updated
	// The chapter amounts live in the chapter-summary PDFs of the municipal
	// section: two downloads, the only PDFs this source reads (the shape of
	// the budget needs them, S4).
	for i := range docs {
		d := &docs[i]
		if !isChapterSummary(d) {
			continue
		}
		note, err := c.fillChapters(ctx, d, year, q)
		if err != nil {
			return Budget{}, err
		}
		if note != "" {
			b.ChapterNotes = append(b.ChapterNotes, note)
		}
	}
	b.Items = docs
	b.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	b.AgeSeconds = res.AgeSeconds
	b.Stale = res.Stale
	b.FromCache = res.FromCache
	return b, nil
}

// isChapterSummary reports whether a document of the municipal section is
// one of the two chapter-summary PDFs the amounts live in.
func isChapterSummary(d *Document) bool {
	if !strings.Contains(strings.ToLower(d.Organism), "ayuntamiento") {
		return false
	}
	return chapterSide(d.Title) != ""
}

// chapterSummaryRe matches the titles of a chapter summary, folded: «resumen
// por capítulos», with or without accent, and the «resumen capítulos» of 2024.
var chapterSummaryRe = regexp.MustCompile(`resumen-(?:por-)?capitulos?\b`)

// chapterSide names the budget side a document title publishes: ingresos or
// gastos. Empty means the title names no side.
func chapterSide(title string) string {
	folded := slug(title)
	if !chapterSummaryRe.MatchString(folded) {
		return ""
	}
	if strings.Contains(folded, "ingresos") {
		return SideIngresos
	}
	if strings.Contains(folded, "gastos") {
		return SideGastos
	}
	return ""
}

// fillChapters downloads one chapter-summary PDF and fills the document
// with the chapters and the total the PDF publishes. A file that is not a
// PDF, or one whose identity contradicts the exercise page, stops with
// source_changed, never with invented amounts. A scanned PDF, an illegible
// exercise header or rows the local engine cannot separate are not a changed
// shape: the document stays a link without amounts and the returned note
// carries the reason (one part that cannot be read does not sink the
// answer).
func (c *Client) fillChapters(ctx context.Context, d *Document, year int, q Query) (string, error) {
	res, err := c.fetch(ctx, d.URL, q)
	if err != nil {
		return "", err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", changed(fmt.Sprintf("HTTP %d en el PDF de resumen por capítulos %s", res.StatusCode, d.URL))
	}
	chapters, total, err := parseChapterPDF(res.Body, chapterSide(d.Title), year)
	if err != nil {
		var u *chapterUnreadable
		if errors.As(err, &u) {
			return u.detail, nil
		}
		return "", err
	}
	d.Currency = "EUR"
	d.Chapters = chapters
	d.Total = total
	return "", nil
}

// fetchModifications reads the credit-modifications listing and returns the
// expedientes of the requested year, in page order. The listing carries
// expedientes of several exercises; the ones of other years stay out of the
// answer.
func (c *Client) fetchModifications(ctx context.Context, year int, q Query) (Budget, error) {
	res, err := c.fetch(ctx, ModificationsURL, q)
	if err != nil {
		return Budget{}, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Budget{}, changed(fmt.Sprintf("HTTP %d en la página de modificaciones %s", res.StatusCode, ModificationsURL))
	}
	mods, err := parseModifications(res.Body, year)
	if err != nil {
		return Budget{}, err
	}
	mods.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	mods.AgeSeconds = res.AgeSeconds
	mods.Stale = res.Stale
	mods.FromCache = res.FromCache
	return mods, nil
}

// fetch is the one polite read of a page or document: one request per cache
// window at most (P-06).
func (c *Client) fetch(ctx context.Context, canonical string, q Query) (httpx.Result, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.fetchURL(canonical),
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return httpx.Result{}, mapFetchError(err)
	}
	return res, nil
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only, so text mode never repeats itself and never shows English.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El Ayuntamiento bloqueó la consulta del portal de gobierno abierto.",
	httpx.ErrTypeRateLimited:         "El Ayuntamiento pide esperar: el portal de gobierno abierto recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El Ayuntamiento no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el Ayuntamiento ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del presupuesto en caché.",
	httpx.ErrTypeCanceled:            "La consulta del presupuesto se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish sentence
// the person reads and the Detail carries the technical cause for stderr, so
// text mode never prints the same raw error twice.
func mapFetchError(err error) error {
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		var e *errs.Error
		if errors.As(err, &e) {
			return e
		}
		internal := errs.New(errs.TypeInternal, "")
		internal.Detail = err.Error()
		return internal
	}
	var t errs.Type
	switch hxErr.Type {
	case httpx.ErrTypeBlocked:
		t = errs.TypeBlocked
	case httpx.ErrTypeRateLimited:
		t = errs.TypeRateLimited
	case httpx.ErrTypeUpstreamUnavailable:
		t = errs.TypeUpstreamUnavailable
	case httpx.ErrTypeNetwork, httpx.ErrTypeTestRefused:
		t = errs.TypeNetwork
	case httpx.ErrTypeSourceUnavailable:
		t = errs.TypeSourceUnavailable
	case httpx.ErrTypeCanceled:
		t = errs.TypeCancelled
	default:
		t = errs.TypeNetwork
	}
	message, ok := fetchMessages[hxErr.Type]
	if !ok {
		message = fetchMessages[httpx.ErrTypeNetwork]
	}
	e := errs.New(t, message)
	e.Detail = hxErr.Error()
	return e
}

// changed builds the typed error of a source that no longer answers with the
// shape the captures document: the source_changed type, exit code 7, with
// the pre-filled issue link in the message (§6.3).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, changedMessage)
	e.Detail = detail
	return e
}

// documentID builds the stable identifier of a document from what the source
// publishes: `budget-<AAAA>-<slug de la sección>-<slug del título>` on the
// documentation page, `budget-<AAAA>-modificacion-<slug del título>` on the
// modification listing. Derived from the content, never from a row position.
func documentID(kind string, year int, organism, title string) string {
	parts := []string{"budget", strconv.Itoa(year)}
	if organism != "" {
		parts = append(parts, slug(organism))
	}
	if kind == KindModificacion {
		parts = append(parts, "modificacion")
	}
	parts = append(parts, slug(title))
	return strings.Join(parts, "-")
}
