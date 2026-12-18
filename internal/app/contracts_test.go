package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/source/placsp"
)

// stubPlacsp is a fixed answer of the PLACSP syndication, with the facts of
// the derived capture, so the use case tests never touch the network.
type stubPlacsp struct {
	feed placsp.Feed
	err  error
	got  placsp.Query
}

func (s *stubPlacsp) Tenders(_ context.Context, q placsp.Query) (placsp.Feed, error) {
	s.got = q
	if s.err != nil {
		return placsp.Feed{}, s.err
	}
	return s.feed, nil
}

// contractsRetrieved is the fetch moment of the stub feed; the clock is
// fixed a minute later, so the age of the meta is one minute (P-08).
var contractsRetrieved = time.Date(2026, 12, 11, 20, 25, 53, 0, time.FixedZone("CET", 3600))

// newContractsTestApp builds an app with the stub source and a fixed clock.
func newContractsTestApp(src *stubPlacsp) *App {
	return New("0.1-test", WithPlacspSource(src), WithClock(func() time.Time { return contractsRetrieved.Add(time.Minute) }))
}

// sampleContract builds a tender with the real facts of the capture (the
// real Alicante entry of the Ayuntamiento: 69/26, RES, type 2, 42510.69 EUR
// of TotalAmount, submission deadline 2026-08-31 13:00:00). The variety
// entries of sampleContracts reuse this shape with the expedientes, states,
// types and budgets of the four other real entries of the capture: the use
// case receives the tenders the source already filtered (S5), so every
// sample carries the emisor's DIR3.
func sampleContract(expediente, status, typeCode, budget string) placsp.Tender {
	t := placsp.Tender{
		ID:          "https://contrataciondelestado.es/sindicacion/licitacionesPerfilContratante/20067846",
		Source:      placsp.SourceID,
		SourceURL:   placsp.FeedURL,
		RetrievedAt: contractsRetrieved,
		Expediente:  expediente,
		Title:       "Servicio transporte discrecional de autobús con conductor para salidas culturales de los socios/as de los centros municipales de mayores",
		Organ:       "Junta de Gobierno Local del Ayuntamiento de Alicante",
		DIR3:        "L01030149",
		Status:      status,
		PublishedAt: "2026-12-11T14:10:14.290+01:00",
		URL:         "https://contrataciondelestado.es/wps/poc?uri=deeplink:detalle_licitacion&idEvl=Ylxvkifs5wQ4NavIWzMcHA%3D%3D",
	}
	if typeCode != "" {
		code := typeCode
		t.TypeCode = &code
	}
	if budget != "" {
		amount := budget
		t.BudgetAmount = &amount
		currency := "EUR"
		t.Currency = &currency
	}
	// The real entry carries a submission deadline even in RES: its
	// TenderSubmissionDeadlinePeriod ended 2026-08-31 (past), as published.
	date, hour := "2026-08-31", "13:00:00"
	t.DeadlineDate, t.DeadlineTime = &date, &hour
	return t
}

// sampleContracts mirrors the capture: the real Alicante entry first (69/26,
// RES, type 2), then the variety entries shaped like the four other real
// entries of the capture (PUB/EV/RES/ADJ, types 1/2/3), every one with the
// DIR3 of the emisor because the criterion runs inside the source (S5): what
// reaches the use case has already been filtered.
func sampleContracts() []placsp.Tender {
	return []placsp.Tender{
		sampleContract("69/26", "RES", "2", "42510.69"),
		sampleContract("2026/ETSAE0921/00001111E", "EV", "2", "3655285.38"),
		sampleContract("13831/2026", "PUB", "1", "39960"),
		sampleContract("2026/000662-PeN", "RES", "2", "186340.50"),
		sampleContract("681/2026", "ADJ", "3", "399180.85"),
	}
}

// stubFeed assembles a feed of the sample tenders with a fixed fetch moment.
func stubContractsFeed(tenders []placsp.Tender) placsp.Feed {
	return placsp.Feed{
		Tenders:        tenders,
		Total:          len(tenders),
		ChannelUpdated: "2026-12-11T20:25:53.571+01:00",
		RetrievedAt:    contractsRetrieved,
	}
}

// TestContractsReadsTheSourceAndStampsTheMeta: one polite fetch, the meta
// names the source, the channel and the freshness (P-05, P-08).
func TestContractsReadsTheSourceAndStampsTheMeta(t *testing.T) {
	src := &stubPlacsp{feed: stubContractsFeed(sampleContracts())}
	a := newContractsTestApp(src)
	res, err := a.Contracts(context.Background(), ContractsQuery{})
	if err != nil {
		t.Fatalf("Contracts: %v", err)
	}
	if len(res.Tenders) != len(sampleContracts()) {
		t.Fatalf("tenders %d, want %d", len(res.Tenders), len(sampleContracts()))
	}
	if res.Meta.Source != placsp.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, placsp.SourceID)
	}
	if res.Meta.SourceURL != placsp.FeedURL {
		t.Errorf("meta source_url %q, want the canonical channel", res.Meta.SourceURL)
	}
	if res.Meta.Attribution == "" {
		t.Error("the meta carries no attribution: the reuse conditions demand the citation of the origin")
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no se guardan") {
		t.Errorf("notice %v misses the P-07 rule (S8)", res.Meta.Notice)
	}
	if src.got.Refresh || src.got.Offline {
		t.Errorf("the query flags reached the source wrong: %+v", src.got)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 60 {
		t.Fatalf("age_seconds %v, want the minute between the fetch and the clock", res.Meta.AgeSeconds)
	}
	if res.Meta.RetrievedAt != "2026-12-11T20:25:53+01:00" {
		t.Errorf("retrieved_at %q, want the fetch moment in RFC3339", res.Meta.RetrievedAt)
	}
}

// TestContractsQueryFlagsReachTheSource: --refresh and --offline go to the
// source fetch (§5.2).
func TestContractsQueryFlagsReachTheSource(t *testing.T) {
	src := &stubPlacsp{feed: stubContractsFeed(sampleContracts())}
	a := newContractsTestApp(src)
	if _, err := a.Contracts(context.Background(), ContractsQuery{Refresh: true}); err != nil {
		t.Fatalf("Contracts: %v", err)
	}
	if !src.got.Refresh {
		t.Error("--refresh did not reach the source")
	}
	if _, err := a.Contracts(context.Background(), ContractsQuery{Offline: true}); err != nil {
		t.Fatalf("Contracts offline: %v", err)
	}
	if !src.got.Offline {
		t.Error("--offline did not reach the source")
	}
}

// TestContractsOpenFilter: --open keeps only the licitaciones en plazo, the
// PUB state the feed publishes (S7).
func TestContractsOpenFilter(t *testing.T) {
	src := &stubPlacsp{feed: stubContractsFeed(sampleContracts())}
	a := newContractsTestApp(src)
	res, err := a.Contracts(context.Background(), ContractsQuery{Open: true})
	if err != nil {
		t.Fatalf("Contracts: %v", err)
	}
	for _, td := range res.Tenders {
		if td.Status != "PUB" {
			t.Errorf("an entry with state %s answered --open", td.Status)
		}
	}
	if len(res.Tenders) != 1 {
		t.Fatalf("tenders %d, want the one PUB entry (the real Alicante entry is RES)", len(res.Tenders))
	}
}

// TestContractsMinBudgetFilter: --min-budget compares over the presupuesto
// de licitación as published; an entry without budget or with an amount the
// source served empty never proves the minimum and stays out (S7).
func TestContractsMinBudgetFilter(t *testing.T) {
	feed := stubContractsFeed(append(sampleContracts(),
		sampleContract("2092/2026- LOTE 3", "PUB", "1", ""), // sin presupuesto
	))
	src := &stubPlacsp{feed: feed}
	a := newContractsTestApp(src)
	min := 50000.0
	res, err := a.Contracts(context.Background(), ContractsQuery{MinBudget: &min})
	if err != nil {
		t.Fatalf("Contracts: %v", err)
	}
	if len(res.Tenders) != 3 {
		t.Fatalf("tenders %d, want the three entries over 50000", len(res.Tenders))
	}
	for _, td := range res.Tenders {
		if td.BudgetAmount == nil {
			t.Fatalf("an entry without budget answered --min-budget")
		}
	}
}

// TestContractsNegativeMinBudgetIsUsage (S11).
func TestContractsNegativeMinBudgetIsUsage(t *testing.T) {
	a := newContractsTestApp(&stubPlacsp{})
	min := -1.0
	_, err := a.Contracts(context.Background(), ContractsQuery{MinBudget: &min})
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error type %v, want usage", err)
	}
}

// TestContractsTypeFilterUsesTheRealVocabulary: --type compares the code as
// the feed publishes it (ContractCode-2.08: 1 suministros, 2 servicios, 3
// obras, 50 patrimonial); a type the feed does not carry answers empty, not
// an invented translation (S7).
func TestContractsTypeFilterUsesTheRealVocabulary(t *testing.T) {
	src := &stubPlacsp{feed: stubContractsFeed(sampleContracts())}
	a := newContractsTestApp(src)
	res, err := a.Contracts(context.Background(), ContractsQuery{Type: "2"})
	if err != nil {
		t.Fatalf("Contracts: %v", err)
	}
	if len(res.Tenders) != 3 {
		t.Fatalf("tenders %d, want the three type-2 entries (the real entry, EV and RES)", len(res.Tenders))
	}
	res, err = a.Contracts(context.Background(), ContractsQuery{Type: "99"})
	if err != nil {
		t.Fatalf("Contracts with a type the feed does not carry: %v", err)
	}
	if len(res.Tenders) != 0 {
		t.Fatalf("an invented type filtered nothing: %d tenders", len(res.Tenders))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "sobre lo leído") {
		t.Errorf("notice %v does not say the filter was applied over what was read (S7)", res.Meta.Notice)
	}
}

// TestContractsLimitCapsTheAnswer (§5.2).
func TestContractsLimitCapsTheAnswer(t *testing.T) {
	src := &stubPlacsp{feed: stubContractsFeed(sampleContracts())}
	a := newContractsTestApp(src)
	res, err := a.Contracts(context.Background(), ContractsQuery{Limit: 2})
	if err != nil {
		t.Fatalf("Contracts: %v", err)
	}
	if len(res.Tenders) != 2 {
		t.Fatalf("tenders %d, want the capped 2", len(res.Tenders))
	}
}

// TestContractsEmptyIsSuccessWithMeta (S11): a feed where the Ayuntamiento
// publishes nothing answers an empty list with its meta, never an error.
func TestContractsEmptyIsSuccessWithMeta(t *testing.T) {
	src := &stubPlacsp{feed: stubContractsFeed(nil)}
	a := newContractsTestApp(src)
	res, err := a.Contracts(context.Background(), ContractsQuery{})
	if err != nil {
		t.Fatalf("Contracts with an empty feed: %v", err)
	}
	if len(res.Tenders) != 0 {
		t.Fatalf("tenders %d, want 0", len(res.Tenders))
	}
	if res.Meta.Source != placsp.SourceID {
		t.Error("the empty answer lost its meta")
	}
}

// TestContractsSourceErrorPropagates (S11): the typed failure of the source
// reaches the presentation layer as it is (upstream → 5, changed → 7).
func TestContractsSourceErrorPropagates(t *testing.T) {
	want := errs.New(errs.TypeUpstreamUnavailable, "PLACSP no responde bien ahora mismo.")
	src := &stubPlacsp{err: want}
	a := newContractsTestApp(src)
	_, err := a.Contracts(context.Background(), ContractsQuery{})
	if !errors.Is(err, want) {
		t.Fatalf("error %v, want the source error as it is", err)
	}
}
