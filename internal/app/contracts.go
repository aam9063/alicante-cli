package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/placsp"
)

// This file holds the use case of the `contracts` row (CONT-01): the
// licitaciones of the Ayuntamiento de Alicante in the ATOM syndication of
// PLACSP. The presentation layer never talks to the source packages
// (AGENTS.md §5.1), and the use case keeps nothing beyond the returned
// structs: no database, no persistent cache (S8 — the adjudicatario data is
// never stored — and S11: the cache of the source is the in-process one of
// 6 h, docs/ARRANQUE.md §7.2).

// PlacspSource is the fetch interface of the PLACSP syndication the use case
// needs; the real implementation lives in internal/source/placsp.
type PlacspSource interface {
	Tenders(ctx context.Context, q placsp.Query) (placsp.Feed, error)
}

// placspBaseURLEnv is the environment variable the fetch harness uses to
// point the PLACSP source at a local fixture server (AGENTS.md §2: `make
// e2e`).
const placspBaseURLEnv = "ALICANTE_BASE_URL_PLACSP"

// placspAttribution is the attribution the reuse conditions of the portal
// demand: the citation of the origin (docs/legal.md EXT-PLACSP, aviso legal
// leído en origen el 2026-12-12: «se cite expresamente su origen»).
const placspAttribution = "Plataforma de Contratación del Sector Público · Dirección General del Patrimonio del Estado (Ministerio de Hacienda)"

// contractsNoticeBase is the part of meta.notice the reuse conditions and
// P-07 demand on every answer (S8): the citation of the source and the
// on-the-fly rule for the adjudicatarios the licitaciones and adjudicaciones
// name.
const contractsNoticeBase = "Fuente de los datos: Plataforma de Contratación del Sector Público (Ministerio de Hacienda). Las licitaciones y adjudicaciones nombran adjudicatarios: se muestran tal como los publica la fuente, al vuelo, y no se guardan en el equipo."

// contractsReadNotice says what the answer read: the first page of the
// channel, the most recent one. The channel serves files of 500 entries
// chained with rel="next"; the command reads one page and never walks the
// chain in a loop (CONT-01 S4: no crawling, robots.txt Disallow: /).
const contractsReadNotice = "Se leyó la primera página del canal de sindicación (la más reciente: ficheros de 500 entradas encadenadas con rel=\"next\")."

// statusOpen is the state the feed publishes for a licitación en plazo (the
// SyndicationContractFolderStatusCode of CODICE): --open keeps exactly it
// (S7: the real vocabulary of the source, no invented translation).
const statusOpen = "PUB"

// ContractsQuery is the query of the `contracts` command (§5.1, §5.2).
type ContractsQuery struct {
	// Open is --open: only what is en plazo, the PUB state the feed
	// publishes (S7).
	Open bool
	// MinBudget is --min-budget: the minimum over the presupuesto de
	// licitación as published (S7). Nil when the flag was not asked.
	MinBudget *float64
	// Type is --type: the contract type with the real vocabulary of the
	// feed (the TypeCode of CODICE, ContractCode-2.08), compared exactly
	// (S7).
	Type string
	// Limit caps the number of tenders returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// ContractsResult holds the tenders with their response meta (§6.1). The
// entity the presentation layer renders is Tender (below), not the source's
// own struct: cli, mcp and tui only talk to internal/app (AGENTS §5.1), so
// the use case maps the source's normalized output onto the entity of the
// answer.
type ContractsResult struct {
	Tenders []Tender
	Meta    output.Meta
}

// Tender is one licitación of the Ayuntamiento as the `contracts` command
// serves it (CONT-01 S6): the expediente, the title, the órgano (with its
// DIR3, the emisor criterion), the contract type with the real vocabulary of
// the feed, the budget as published (with its currency), the state, the
// dates and the URL of the announcement. The pliegos and the bodies are
// never read: the URL links to them in the portal (S6: se enlaza, no se
// descarga), and the adjudicatario data a TenderResult may carry stays out
// of this struct (S8: served as published, on the fly, never kept — the
// source does not even read it).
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

// mapTender carries one normalized entry of the source onto the entity of
// the answer: a field-for-field copy, because the source already normalizes
// what §6 (S6) needs and nothing here may be enriched or guessed in (P-04).
func mapTender(src placsp.Tender) Tender {
	return Tender{
		ID:           src.ID,
		Source:       src.Source,
		SourceURL:    src.SourceURL,
		RetrievedAt:  src.RetrievedAt,
		Expediente:   src.Expediente,
		Title:        src.Title,
		Organ:        src.Organ,
		DIR3:         src.DIR3,
		TypeCode:     src.TypeCode,
		BudgetAmount: src.BudgetAmount,
		Currency:     src.Currency,
		Status:       src.Status,
		PublishedAt:  src.PublishedAt,
		DeadlineDate: src.DeadlineDate,
		DeadlineTime: src.DeadlineTime,
		URL:          src.URL,
	}
}

// WithPlacspSource replaces the PLACSP source (tests).
func WithPlacspSource(s PlacspSource) Option {
	return func(a *App) { a.placsp = s }
}

// Contracts answers `contracts` (CONT-01): one polite fetch of the first
// page of the channel (P-06), the page already filtered by the emisor
// criterion of the source (S5: DIR3), the query filters applied over what
// was read, and the meta block with source, freshness and notice (P-05,
// P-08, S7). An empty result after filtering is a success with its meta,
// never an error (S11).
func (a *App) Contracts(ctx context.Context, q ContractsQuery) (ContractsResult, error) {
	if q.MinBudget != nil && *q.MinBudget < 0 {
		return ContractsResult{}, errs.New(errs.TypeUsage, "La opción --min-budget no admite importes negativos: usa un importe de licitación positivo.")
	}
	feed, err := a.placsp.Tenders(ctx, placsp.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return ContractsResult{}, err
	}
	meta := output.Meta{
		Source:      placsp.SourceID,
		SourceURL:   placsp.FeedURL,
		RetrievedAt: feed.RetrievedAt.Format(time.RFC3339),
		Stale:       feed.Stale,
		Attribution: placspAttribution,
		Notice:      contractsNotice(q, feed),
	}
	meta = meta.WithAge(a.now())
	tenders := make([]Tender, 0, len(feed.Tenders))
	for _, src := range feed.Tenders {
		tenders = append(tenders, mapTender(src))
	}
	return ContractsResult{Tenders: filterContracts(tenders, q), Meta: meta}, nil
}

// filterContracts applies the query over the order the feed served (P-04):
// state, minimum budget, type and then the limit.
func filterContracts(tenders []Tender, q ContractsQuery) []Tender {
	out := make([]Tender, 0, len(tenders))
	for _, td := range tenders {
		if q.Open && td.Status != statusOpen {
			continue
		}
		if q.MinBudget != nil && !budgetAtLeast(td, *q.MinBudget) {
			continue
		}
		if q.Type != "" && (td.TypeCode == nil || *td.TypeCode != q.Type) {
			continue
		}
		out = append(out, td)
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out
}

// budgetAtLeast reports whether the presupuesto de licitación as published
// reaches the minimum asked. An entry without budget, or one whose amount
// the feed served empty or not numeric, never proves the minimum and stays
// out: nothing is guessed in (P-04).
func budgetAtLeast(td Tender, min float64) bool {
	if td.BudgetAmount == nil {
		return false
	}
	amount, err := strconv.ParseFloat(strings.TrimSpace(*td.BudgetAmount), 64)
	if err != nil {
		return false
	}
	return amount >= min
}

// contractsNotice composes the notice of the response: what was read (the
// first page of the channel), the filters applied over what was read when
// any was asked (S7: «Un filtro que no venga del origen se aplica sobre lo
// leído y meta.notice lo dice»), and the citation plus the on-the-fly rule
// the reuse conditions and P-07 demand (S8).
func contractsNotice(q ContractsQuery, feed placsp.Feed) *string {
	var parts []string
	parts = append(parts, contractsReadNotice)
	var filters []string
	if q.Open {
		filters = append(filters, "solo en plazo (estado PUB)")
	}
	if q.MinBudget != nil {
		filters = append(filters, "presupuesto de licitación de "+formatBudget(*q.MinBudget)+" o más")
	}
	if q.Type != "" {
		filters = append(filters, "tipo de contrato "+q.Type)
	}
	if len(filters) > 0 {
		parts = append(parts, "Filtros aplicados sobre lo leído ("+strconv.Itoa(feed.Total)+" entradas de la página): "+strings.Join(filters, ", ")+".")
	}
	parts = append(parts, contractsNoticeBase)
	notice := strings.Join(parts, " ")
	return &notice
}

// formatBudget renders an import for the notice the way the feed publishes
// its amounts: plain decimal digits, the period as the decimal separator.
func formatBudget(amount float64) string {
	return strconv.FormatFloat(amount, 'f', -1, 64)
}
