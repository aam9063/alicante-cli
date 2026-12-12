package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/bolsas"
)

// stubPoolsSource is a fixed answer of the bolsas source, with the facts of
// the committed capture, so the use case tests never touch the network.
type stubPoolsSource struct {
	listing  bolsas.Listing
	err      error
	got      bolsas.Query
	ficha    bolsas.Ficha
	fichaErr error
	gotFicha []bolsas.FichaQuery
}

func (s *stubPoolsSource) Fetch(_ context.Context, q bolsas.Query) (bolsas.Listing, error) {
	s.got = q
	if s.err != nil {
		return bolsas.Listing{}, s.err
	}
	return s.listing, nil
}

func (s *stubPoolsSource) FetchFicha(_ context.Context, q bolsas.FichaQuery) (bolsas.Ficha, error) {
	s.gotFicha = append(s.gotFicha, q)
	if s.fichaErr != nil {
		return bolsas.Ficha{}, s.fichaErr
	}
	return s.ficha, nil
}

// sampleListing mirrors the one bolsa of the committed capture: the
// Técnico de Gestión Cultural card, anyo 2026, nconv 501, idconv 1.
func sampleListing() bolsas.Listing {
	retrieved := madridTime(2026, 12, 10)
	group := "A2"
	shift := model.JobCallShift(model.ShiftLibre)
	access := model.JobCallAccess(model.AccessOposicion)
	nconv := "501"
	idconv := "1"
	return bolsas.Listing{
		Cards: []model.JobCall{
			{
				Base: model.Base{
					ID:          "2026/501/1",
					Source:      bolsas.SourceID,
					SourceURL:   bolsas.ListURL,
					RetrievedAt: retrieved,
				},
				Year:   2026,
				NConv:  &nconv,
				IDConv: &idconv,
				Title:  "Técnico de Gestión Cultural",
				Group:  &group,
				Shift:  &shift,
				Access: &access,
				Status: model.JobCallStateFinPlazoInstancias,
			},
		},
		RetrievedAt: retrieved,
	}
}

// sampleFicha mirrors the ficha of the same capture: the same state and its
// five bases links.
func sampleFicha() bolsas.Ficha {
	retrieved := madridTime(2026, 12, 10)
	u := "https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=g&numero=5&idioma=es"
	return bolsas.Ficha{
		Status: model.JobCallStateFinPlazoInstancias,
		Documents: []model.DocumentRef{
			{Title: "BASES GENÉRICAS", URL: &u},
		},
		RetrievedAt: retrieved,
	}
}

// TestJobPoolsMergesTheFicha: the answer of every convocatoria carries the
// identity and the card fields of the listing and the state and documents
// of its ficha, with the ficha URL as its own source_url (the page the item
// describes).
func TestJobPoolsMergesTheFicha(t *testing.T) {
	src := &stubPoolsSource{listing: sampleListing(), ficha: sampleFicha()}
	a := poolsTestApp(WithPoolsSource(src))
	res, err := a.JobPools(context.Background(), JobPoolsQuery{})
	if err != nil {
		t.Fatalf("JobPools: %v", err)
	}
	if len(res.Pools) != 1 {
		t.Fatalf("got %d pools, want 1", len(res.Pools))
	}
	p := res.Pools[0]
	if p.Base.ID != "2026/501/1" || p.Title != "Técnico de Gestión Cultural" {
		t.Errorf("identity %+v, want the capture bolsa", p.Base)
	}
	if p.Status != model.JobCallStateFinPlazoInstancias {
		t.Errorf("status %q, want the ficha state", p.Status)
	}
	if len(p.Documents) != 1 || p.Documents[0].Title != "BASES GENÉRICAS" {
		t.Errorf("documents %+v, want the ficha bases", p.Documents)
	}
	if p.Base.SourceURL != "https://w3.alicante.es/rrhh/bolsas/bolsa.php?anyo=2026&nconv=501&idconv=1" {
		t.Errorf("source_url %q, want the ficha URL", p.Base.SourceURL)
	}
	if len(src.gotFicha) != 1 || src.gotFicha[0].NConv != "501" || src.gotFicha[0].IDConv != "1" || src.gotFicha[0].Year != 2026 {
		t.Errorf("ficha queries %+v, want one fetch of the 2026/501/1 ficha", src.gotFicha)
	}
	if res.Meta.Source != bolsas.SourceID || res.Meta.SourceURL != bolsas.ListURL {
		t.Errorf("meta %+v, want the SRC-BOLSAS attribution", res.Meta)
	}
	if res.Meta.Notice != nil {
		t.Errorf("notice %+v, want nil without filters", *res.Meta.Notice)
	}
}

// TestJobPoolsFiltersBeforeTheFichaFetch: the year and the text filters are
// card fields, so they narrow the listing before any ficha is fetched: a
// filter with no hits requests nothing else and answers an empty list with
// exit 0 (S7, S8).
func TestJobPoolsFiltersBeforeTheFichaFetch(t *testing.T) {
	src := &stubPoolsSource{listing: sampleListing(), ficha: sampleFicha()}
	a := poolsTestApp(WithPoolsSource(src))
	res, err := a.JobPools(context.Background(), JobPoolsQuery{Grep: "ESTO-NO-ESTA"})
	if err != nil {
		t.Fatalf("JobPools: %v", err)
	}
	if len(res.Pools) != 0 {
		t.Fatalf("got %d pools, want an empty list", len(res.Pools))
	}
	if len(src.gotFicha) != 0 {
		t.Errorf("the ficha was fetched %d times with no survivor (S7)", len(src.gotFicha))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "origen") {
		t.Errorf("notice %v, want the notice that says the filter is applied over the read (S7)", res.Meta.Notice)
	}
}

// TestJobPoolsYearAndLimitFilter: --year filters on the anyo of the card
// link and --limit caps the answer.
func TestJobPoolsYearAndLimitFilter(t *testing.T) {
	src := &stubPoolsSource{listing: sampleListing(), ficha: sampleFicha()}
	a := poolsTestApp(WithPoolsSource(src))
	res, err := a.JobPools(context.Background(), JobPoolsQuery{Year: 2025})
	if err != nil {
		t.Fatalf("JobPools: %v", err)
	}
	if len(res.Pools) != 0 {
		t.Fatalf("year 2025 returned %d pools, want 0", len(res.Pools))
	}

	src = &stubPoolsSource{listing: sampleListing(), ficha: sampleFicha()}
	a = poolsTestApp(WithPoolsSource(src))
	res, err = a.JobPools(context.Background(), JobPoolsQuery{Year: 2026, Limit: 1})
	if err != nil {
		t.Fatalf("JobPools: %v", err)
	}
	if len(res.Pools) != 1 {
		t.Fatalf("got %d pools, want 1", len(res.Pools))
	}
}

// TestJobPoolsEmptyListingIsValid: a listing with no cards is a valid empty
// answer, not an error (S8).
func TestJobPoolsEmptyListingIsValid(t *testing.T) {
	src := &stubPoolsSource{listing: bolsas.Listing{RetrievedAt: madridTime(2026, 12, 10)}}
	a := poolsTestApp(WithPoolsSource(src))
	res, err := a.JobPools(context.Background(), JobPoolsQuery{})
	if err != nil {
		t.Fatalf("JobPools of an empty listing: %v", err)
	}
	if len(res.Pools) != 0 {
		t.Fatalf("got %d pools, want an empty list", len(res.Pools))
	}
	if res.Meta.Source != bolsas.SourceID {
		t.Errorf("meta %+v, want the source and its freshness even when empty", res.Meta)
	}
}

// TestJobPoolsNegativeLimitIsUsage: --limit -5 is a usage error (§6.3).
func TestJobPoolsNegativeLimitIsUsage(t *testing.T) {
	a := poolsTestApp(WithPoolsSource(&stubPoolsSource{}))
	_, err := a.JobPools(context.Background(), JobPoolsQuery{Limit: -5})
	assertErrType(t, err, errs.TypeUsage)
}

// TestJobPoolsPassesTheSourceError: a source failure keeps its typed message
// and type, never an invented empty list (S8).
func TestJobPoolsPassesTheSourceError(t *testing.T) {
	e := errs.New(errs.TypeUpstreamUnavailable, "El servidor de empleo no responde bien ahora mismo.")
	a := poolsTestApp(WithPoolsSource(&stubPoolsSource{err: e}))
	_, err := a.JobPools(context.Background(), JobPoolsQuery{})
	assertErrType(t, err, errs.TypeUpstreamUnavailable)
}

// TestJobPoolsFichaErrorStops: a ficha the source cannot serve stops the
// answer with the typed error of the source: the command never serves a
// convocatoria without its state.
func TestJobPoolsFichaErrorStops(t *testing.T) {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado.")
	a := poolsTestApp(WithPoolsSource(&stubPoolsSource{listing: sampleListing(), fichaErr: e}))
	_, err := a.JobPools(context.Background(), JobPoolsQuery{})
	assertErrType(t, err, errs.TypeSourceChanged)
}

// poolsTestApp builds an App with a fixed clock and no local state, the way
// the other use case tests do.
func poolsTestApp(opts ...Option) *App {
	return New("0.0-test", append([]Option{WithClock(func() time.Time {
		return madridTime(2026, 12, 10)
	})}, opts...)...)
}

// assertErrType checks that err is a typed error of that type.
func assertErrType(t *testing.T, err error, want errs.Type) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a %s error, got nil", want)
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error", err, err)
	}
	if e.Type != want {
		t.Errorf("error type %q, want %q", e.Type, want)
	}
}
