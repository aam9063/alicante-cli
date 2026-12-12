package placsp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// SourceID is the source identifier of the PLACSP syndication in
// docs/ARRANQUE.md §2 (EXT-PLACSP).
const SourceID = "EXT-PLACSP"

// FeedURL is the canonical URL of the syndication channel the attribution
// and the legal row name (P-05, L4). The channel serves files of 500 entries
// chained with rel="next"; this client fetches the first page, the most
// recent one, one request per cache window at most (P-06, CONT-01 S4: no
// pagination loops, no crawling of the portal).
const FeedURL = "https://contrataciondelestado.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom"

// TTL is the cache freshness window of the channel page (CONT-01 S11 and
// docs/ARRANQUE.md §7.2: 6 h).
const TTL = 6 * time.Hour

// cacheNamespace is the cache namespace of the source inside internal/httpx.
const cacheNamespace = "placsp"

// Query carries the fetch policy flags of §5.2 the client honours.
type Query struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// Tender is one licitación of the Ayuntamiento, normalized to what §6 of the
// task (S6) needs: the expediente, the title, the órgano (with its DIR3, the
// emisor criterion), the contract type with the real vocabulary of the feed,
// the budget as published (with its currency), the state, the dates and the
// URL of the announcement. The pliegos and the bodies are never read: the
// URL links to them in the portal (S6: se enlaza, no se descarga), and the
// adjudicatario data a TenderResult may carry stays out of this struct (S8:
// served as published, on the fly, never kept — here it is not even read).
type Tender struct {
	// ID is the stable identity of the entry: the id the channel itself
	// serves (https://contrataciondelestado.es/sindicacion/...).
	ID string `json:"id"`
	// Source, SourceURL, RetrievedAt are the base fields every normalized
	// object carries (ARRANQUE §4).
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// Expediente is cbc:ContractFolderID, the identifier of the expediente.
	Expediente string `json:"expediente"`
	// Title is the entry title, byte for byte what the channel publishes
	// with its surrounding whitespace trimmed (P-04).
	Title string `json:"title"`
	// Organ is the published name of the contracting órgano
	// (cac:PartyName/Name). It is display data: the emisor criterion never
	// reads it (S5, the DIR3 rule).
	Organ string `json:"organ"`
	// DIR3 is the DIR3 code of the órgano that published the entry: the
	// code the emisor criterion matched (S5).
	DIR3 string `json:"dir3"`
	// TypeCode is the contract type as the feed publishes it
	// (ProcurementProject/TypeCode, ContractCode-2.08: 1 suministros, 2
	// servicios, 3 obras, 50 patrimonial...). The real vocabulary of
	// --type (S7): the codes are what the source shows, no translation is
	// invented.
	TypeCode *string `json:"type_code"`
	// BudgetAmount is the presupuesto de licitación as published
	// (BudgetAmount/TotalAmount, the amount the channel's own summary
	// line names as «Importe»), with its Currency. Null when the entry
	// carries no budget.
	BudgetAmount *string `json:"budget_amount"`
	Currency     *string `json:"currency"`
	// Status is cbc-place-ext:ContractFolderStatusCode as published (PUB,
	// EV, ADJ, RES, and the states the code list names: PRE, ANUL).
	Status string `json:"status"`
	// PublishedAt is the entry's <updated> instant, byte for byte what the
	// channel publishes (P-04).
	PublishedAt string `json:"published_at"`
	// DeadlineDate and DeadlineTime are the cac:TenderSubmissionDeadlinePeriod
	// of the tramitación, when the entry carries one. Only that period is
	// read: the DocumentAvailabilityPeriod and the
	// ParticipationRequestReceptionPeriod of the same entries are other
	// periods the channel publishes alongside it.
	DeadlineDate *string `json:"deadline_date"`
	DeadlineTime *string `json:"deadline_time"`
	// URL is the link of the entry: the announcement in the portal.
	URL string `json:"url"`
}

// Feed is the parsed outcome of one page of the channel, with the freshness
// data the response envelope needs (P-08).
type Feed struct {
	// Tenders are the Ayuntamiento's licitaciones after the emisor
	// criterion, in the order the channel serves them (P-04).
	Tenders []Tender
	// Total is the number of entries the page carried before the emisor
	// filter, so the meta can be honest about what was read.
	Total int
	// ChannelUpdated is the <updated> of the channel header.
	ChannelUpdated string
	// NextURL is the rel="next" link of the channel: the next page of 500
	// entries. The command does not walk it (CONT-01 S4); it is here so the
	// meta can name what was read.
	NextURL string
	// RetrievedAt, AgeSeconds, Stale, FromCache are the freshness fields
	// internal/httpx hands back.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Client fetches and parses the syndication channel. It is the only place
// that knows how to reach it: every other package goes through it via
// internal/app (AGENTS.md §5.1).
type Client struct {
	base string
	hc   *httpx.Client
}

// NewClient builds a client for the channel at base ("" means the documented
// contrataciondelestado.es host) with its own polite HTTP client and
// in-memory cache.
func NewClient(base, version string) *Client {
	if base == "" {
		base = "https://contrataciondelestado.es"
	}
	return &Client{
		base: base,
		hc: httpx.New(httpx.Options{
			Version: version,
			Cache:   httpx.NewCache(nil),
		}),
	}
}

// NewWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewWithClient(base string, hc *httpx.Client) *Client {
	if base == "" {
		base = "https://contrataciondelestado.es"
	}
	return &Client{base: base, hc: hc}
}

// SourceURL returns the canonical URL of the channel for attribution (P-05),
// whatever base the fetch used.
func (c *Client) SourceURL() string { return FeedURL }

// feedPath is the path of the channel under the base, so the fetch harness
// (AGENTS.md §2: ALICANTE_BASE_URL_PLACSP) can point the source at a local
// fixture server.
const feedPath = "/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom"

// Tenders performs one polite fetch of the first page of the channel (one
// request per cache window at most, P-06) and answers it filtered by the
// emisor criterion (S5): only the licitaciones of the Ayuntamiento de
// Alicante and its organismos autónomos enter, by their DIR3. A page where
// the Ayuntamiento publishes nothing answers an empty list, never an error.
func (c *Client) Tenders(ctx context.Context, q Query) (Feed, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  cacheNamespace,
		URL:     c.base + feedPath,
		TTL:     TTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return Feed{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Feed{}, changed(fmtStatusCode(res.StatusCode, c.base+feedPath))
	}
	parsed, err := parseFeed(res.Body)
	if err != nil {
		return Feed{}, err
	}
	feed := Feed{
		Total:          len(parsed.entries),
		ChannelUpdated: parsed.channelUpdated,
		NextURL:        parsed.nextURL,
		RetrievedAt:    res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:     res.AgeSeconds,
		Stale:          res.Stale,
		FromCache:      res.FromCache,
	}
	for _, entry := range parsed.entries {
		if !isEmisor(entry.dir3) {
			continue
		}
		feed.Tenders = append(feed.Tenders, tender(entry, res))
	}
	return feed, nil
}

// tender normalizes one parsed entry into the output struct. The budget and
// the type are served as the source publishes them, null when the entry
// leaves them out (P-04); an empty budget string is not a value, so it stays
// null too.
func tender(entry rawTender, res httpx.Result) Tender {
	t := Tender{
		ID:           entry.id,
		Source:       SourceID,
		SourceURL:    FeedURL,
		RetrievedAt:  res.RetrievedAt.Truncate(time.Second),
		Expediente:   entry.expediente,
		Title:        entry.title,
		Organ:        entry.organ,
		DIR3:         entry.dir3,
		Status:       entry.status,
		PublishedAt:  entry.publishedAt,
		DeadlineDate: entry.deadlineDate,
		DeadlineTime: entry.deadlineTime,
		URL:          entry.url,
	}
	if entry.typeCode != "" {
		code := entry.typeCode
		t.TypeCode = &code
	}
	if entry.budgetAmount != "" {
		amount := entry.budgetAmount
		t.BudgetAmount = &amount
		currency := entry.currency
		t.Currency = &currency
	}
	return t
}

// fmtStatusCode is the Detail of a non-2xx answer on the documented channel.
func fmtStatusCode(status int, url string) string {
	return fmt.Sprintf("HTTP %d en %s", status, url)
}

// fetchMessages is the one-sentence Spanish message of each classified fetch
// failure, for the person reading the terminal. The technical cause stays in
// Detail only.
var fetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "PLACSP bloqueó la consulta del canal de sindicación.",
	httpx.ErrTypeRateLimited:         "PLACSP pide esperar: el canal de sindicación recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "PLACSP no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con PLACSP ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con PLACSP ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del canal de sindicación de PLACSP en caché.",
	httpx.ErrTypeCanceled:            "La consulta del canal de sindicación de PLACSP se canceló.",
}

// mapFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish sentence
// the person reads and the Detail carries the technical cause for stderr.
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

// changed builds the typed error of a channel that no longer answers with
// the shape the source documents: the source_changed type, exit code 7, with
// the pre-filled issue link in the message (§6.3, S11).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged,
		"El canal de sindicación de PLACSP ha cambiado de forma. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=El+canal+de+sindicaci%C3%B3n+de+PLACSP+ha+cambiado")
	e.Detail = detail
	return e
}
