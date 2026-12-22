package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/boe"
	"github.com/aam9063/alicante-cli/internal/source/edictos"
	"github.com/aam9063/alicante-cli/internal/source/oposiciones"
	"github.com/aam9063/alicante-cli/internal/store"
)

// stubJobsSource is a fixed answer of the oposiciones listing, with the
// facts of the committed capture, so the use case tests never touch the
// network. Since OPO-02 it also answers the ficha of one call.
type stubJobsSource struct {
	listing  oposiciones.Listing
	err      error
	got      oposiciones.Query
	ficha    oposiciones.Ficha
	fichaErr error
	gotFicha oposiciones.FichaQuery
	// fichaErrOn answers one error per call identity "YEAR/NCONV" (batch).
	fichaErrOn      map[string]error
	gotFichaQueries []oposiciones.FichaQuery
}

func (s *stubJobsSource) Fetch(_ context.Context, q oposiciones.Query) (oposiciones.Listing, error) {
	s.got = q
	if s.err != nil {
		return oposiciones.Listing{}, s.err
	}
	return s.listing, nil
}

func (s *stubJobsSource) FetchFicha(_ context.Context, q oposiciones.FichaQuery) (oposiciones.Ficha, error) {
	s.gotFicha = q
	s.gotFichaQueries = append(s.gotFichaQueries, q)
	if s.fichaErr != nil {
		return oposiciones.Ficha{}, s.fichaErr
	}
	if err, ok := s.fichaErrOn[fmt.Sprintf("%d/%s", q.Year, q.NConv)]; ok {
		return oposiciones.Ficha{}, err
	}
	return s.ficha, nil
}

// madrid builds Madrid times without depending on the machine zone.
func madridTime(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.FixedZone("CET", 3600))
}

// sampleJobs mirrors five facts of the committed capture: two calls of 2025
// that share idconv 11, one call of 2021 that reuses that idconv, the
// Aparejador/a card under a header that lied about its turno, and the one
// card whose plazo de instancias is open.
func sampleJobs() []model.JobCall {
	retrieved := madridTime(2026, 12, 10)
	base := func(id string) model.Base {
		return model.Base{
			ID:          id,
			Source:      oposiciones.SourceID,
			SourceURL:   oposiciones.ListURL,
			RetrievedAt: retrieved,
		}
	}
	shift := func(s model.JobCallShift) *model.JobCallShift { return &s }
	access := func(a model.JobCallAccess) *model.JobCallAccess { return &a }
	group := func(g string) *string { return &g }
	seats := func(n int) *int { return &n }
	return []model.JobCall{
		{
			Base:   base("2025/18/37"),
			Year:   2025,
			NConv:  group("18"),
			IDConv: group("37"),
			Title:  "Intendente",
			Group:  group("A2"),
			Shift:  shift(model.ShiftPromocionInterna),
			Seats:  seats(2),
			Access: access(model.AccessConcursoOposicion),
			Status: model.JobCallStatePublicacionBases,
		},
		{
			Base:   base("2025/29/22"),
			Year:   2025,
			NConv:  group("29"),
			IDConv: group("22"),
			Title:  "Ayudante de Talleres",
			Group:  group("C2"),
			Shift:  shift(model.ShiftLibre),
			Seats:  seats(1),
			Access: access(model.AccessOposicion),
			Status: model.JobCallStatePlazoInstancias,
		},
		{
			Base:   base("2025/5/11"),
			Year:   2025,
			NConv:  group("5"),
			IDConv: group("11"),
			Title:  "Técnico Auxiliar en Sanidad Ambiental",
			Group:  group("C1"),
			Shift:  shift(model.ShiftLibre),
			Seats:  seats(1),
			Access: access(model.AccessOposicion),
			Status: model.JobCallStateFinPlazoInstancias,
		},
		{
			Base:   base("2024/27/25"),
			Year:   2024,
			NConv:  group("27"),
			IDConv: group("25"),
			Title:  "Aparejador/a",
			Group:  group("A2"),
			Shift:  shift(model.ShiftLibre),
			Seats:  seats(1),
			Access: access(model.AccessOposicion),
			Status: model.JobCallStateCalificacionOposicion,
		},
		{
			Base:   base("2021/1/11"),
			Year:   2021,
			NConv:  group("1"),
			IDConv: group("11"),
			Title:  "AUXILIAR ACTIVIDADES DEPORTIVAS Y SOCORR - AUXILIAR DE ACTIVIDADES DEPORTIVAS Y SOCORRISMO",
			Group:  group("C1"),
			Shift:  shift(model.ShiftPromocionInterna),
			Seats:  seats(16),
			Access: access(model.AccessConcursoOposicion),
			Status: model.JobCallStateFechaPrimerExamen,
		},
	}
}

// stubListing builds a Listing whose freshness matches the capture.
func stubListing(calls []model.JobCall, stale bool) oposiciones.Listing {
	return oposiciones.Listing{
		Calls:       calls,
		RetrievedAt: madridTime(2026, 12, 10),
		Stale:       stale,
	}
}

func newStubJobsApp(t *testing.T, s *stubJobsSource, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithJobsSource(s),
	)
}

// TestJobsReturnsAllWithMeta: the use case hands over the calls and the meta
// block with source, freshness and cache state (P-05, P-08).
func TestJobsReturnsAllWithMeta(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10).Add(33*time.Second))

	res, err := a.Jobs(context.Background(), JobsQuery{})
	if err != nil {
		t.Fatalf("Jobs: %v", err)
	}
	if len(res.Jobs) != 5 {
		t.Fatalf("got %d calls, want 5", len(res.Jobs))
	}
	if res.Meta.Source != oposiciones.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, oposiciones.SourceID)
	}
	if res.Meta.SourceURL != oposiciones.ListURL {
		t.Errorf("meta source_url %q, want %q", res.Meta.SourceURL, oposiciones.ListURL)
	}
	if want := madridTime(2026, 12, 10).Format(time.RFC3339); res.Meta.RetrievedAt != want {
		t.Errorf("meta retrieved_at %q, want %q", res.Meta.RetrievedAt, want)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 33 {
		t.Errorf("meta age %v, want 33", res.Meta.AgeSeconds)
	}
	if res.Meta.Stale {
		t.Error("meta stale must follow the listing freshness")
	}
	if res.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("meta attribution %q, want Ayuntamiento de Alicante (P-05)", res.Meta.Attribution)
	}
}

// TestJobsStaleFollowsSource: a listing served past its TTL marks the meta
// stale (P-08): an agent never shows old data as fresh.
func TestJobsStaleFollowsSource(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), true)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{})
	if err != nil {
		t.Fatalf("Jobs: %v", err)
	}
	if !res.Meta.Stale {
		t.Error("meta stale is false but the listing was stale")
	}
}

// TestJobsPolicyFlagsReachTheSource: --refresh and --offline travel to the
// fetch layer (§5.2).
func TestJobsPolicyFlagsReachTheSource(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	if _, err := a.Jobs(context.Background(), JobsQuery{Refresh: true, Offline: true}); err != nil {
		t.Fatalf("Jobs: %v", err)
	}
	if !s.got.Refresh || !s.got.Offline {
		t.Errorf("query %v did not carry --refresh and --offline", s.got)
	}
}

// TestJobsYearFilter: --year keeps the calls of that convocatoria year only
// (the anyo of the card link, never the OEP year of the ficha).
func TestJobsYearFilter(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{Year: 2025})
	if err != nil {
		t.Fatalf("year 2025: %v", err)
	}
	if len(res.Jobs) != 3 {
		t.Fatalf("--year 2025 got %d calls, want 3", len(res.Jobs))
	}
	for _, j := range res.Jobs {
		if j.Year != 2025 {
			t.Errorf("the call %s of year %d leaked through the --year filter", j.Base.ID, j.Year)
		}
	}
}

// TestJobsStatusFilter: --status compares the normalized token of the model.
func TestJobsStatusFilter(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{Status: model.JobCallStatePublicacionBases})
	if err != nil {
		t.Fatalf("status filter: %v", err)
	}
	if len(res.Jobs) != 1 || res.Jobs[0].Base.ID != "2025/18/37" {
		t.Fatalf("--status publicacion_bases got %v, want the Intendente call", res.Jobs)
	}
}

// TestJobsGroupFilter: --group compares the group of the card exactly.
func TestJobsGroupFilter(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{Group: "C1"})
	if err != nil {
		t.Fatalf("group filter: %v", err)
	}
	if len(res.Jobs) != 2 {
		t.Fatalf("--group C1 got %d calls, want 2", len(res.Jobs))
	}
}

// TestJobsShiftFilter: --shift compares the normalized token, compounds
// included.
func TestJobsShiftFilter(t *testing.T) {
	calls := sampleJobs()
	compound := model.ShiftLibreDiversidadFuncional
	calls[3].Shift = &compound // the Aparejador card, with the compound of a real capture card
	s := &stubJobsSource{listing: stubListing(calls, false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))

	res, err := a.Jobs(context.Background(), JobsQuery{Shift: string(model.ShiftPromocionInterna)})
	if err != nil {
		t.Fatalf("shift filter: %v", err)
	}
	if len(res.Jobs) != 2 {
		t.Fatalf("--shift promocion_interna got %d calls, want 2", len(res.Jobs))
	}

	res, err = a.Jobs(context.Background(), JobsQuery{Shift: string(model.ShiftLibreDiversidadFuncional)})
	if err != nil {
		t.Fatalf("compound shift filter: %v", err)
	}
	if len(res.Jobs) != 1 || res.Jobs[0].Base.ID != "2024/27/25" {
		t.Fatalf("--shift libre_diversidad_funcional got %v, want the compound call", res.Jobs)
	}
}

// TestJobsOpenMeansTheInstanceWindowIsOpen: --open keeps the calls whose
// current state is an open plazo de instancias: the only state in which a
// person can still apply.
func TestJobsOpenMeansTheInstanceWindowIsOpen(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{Open: true})
	if err != nil {
		t.Fatalf("open filter: %v", err)
	}
	if len(res.Jobs) != 1 || res.Jobs[0].Base.ID != "2025/29/22" {
		t.Fatalf("--open got %v, want only the Ayudante de Talleres call", res.Jobs)
	}
}

// TestJobsFiltersCompose: several filters of §5.1 apply together.
func TestJobsFiltersCompose(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{Year: 2025, Group: "C1"})
	if err != nil {
		t.Fatalf("composed filters: %v", err)
	}
	if len(res.Jobs) != 1 || res.Jobs[0].Base.ID != "2025/5/11" {
		t.Fatalf("--year 2025 --group C1 got %v, want the Sanidad Ambiental call", res.Jobs)
	}
}

// TestJobsUnknownStatusAndShiftAreUsageErrors: an unknown --status or
// --shift value is not silently ignored; it is a usage error that lists the
// valid values.
func TestJobsUnknownStatusAndShiftAreUsageErrors(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))

	_, err := a.Jobs(context.Background(), JobsQuery{Status: "fase_inventada"})
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("unknown --status: %v is not a typed error", err)
	}
	var e *errs.Error
	_ = errors.As(err, &e)
	if e.Type != errs.TypeUsage {
		t.Errorf("unknown --status type %q, want usage", e.Type)
	}
	if !strings.Contains(e.Message, "publicacion_bases") {
		t.Errorf("the message %q does not name the valid states", e.Message)
	}

	_, err = a.Jobs(context.Background(), JobsQuery{Shift: "turno_inventado"})
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("unknown --shift: %v is not a typed error", err)
	}
}

// TestJobsUnknownGroupIsAUsageError: an unknown --group value is a usage
// error that lists the groups the source publishes (A1, A2, B, C1, C2,
// OAP), never a silently empty answer. The «E» of the old schema note is
// not published by the source, so it is not valid here either.
func TestJobsUnknownGroupIsAUsageError(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	_, err := a.Jobs(context.Background(), JobsQuery{Group: "A9"})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("--group A9: %v is not a typed error", err)
	}
	if e.Type != errs.TypeUsage {
		t.Errorf("unknown --group type %q, want usage", e.Type)
	}
	if !strings.Contains(e.Message, "OAP") {
		t.Errorf("the message %q does not name the valid groups", e.Message)
	}
}

// TestJobsDiversidadFuncionalShiftIsAUsageError: the model keeps the token
// diversidad_funcional for the future pools source (bolsas, OPO-03), but no
// card of the convocatorias listing can ever produce it, so accepting it
// here could only return zero. It is a usage error instead.
func TestJobsDiversidadFuncionalShiftIsAUsageError(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	_, err := a.Jobs(context.Background(), JobsQuery{Shift: string(model.ShiftDiversidadFuncional)})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("--shift diversidad_funcional: %v is not a typed error", err)
	}
	if e.Type != errs.TypeUsage {
		t.Errorf("--shift diversidad_funcional type %q, want usage", e.Type)
	}
}

// TestJobsNegativeLimitIsAUsageError: --limit -5 is a usage error, never a
// silent unlimited answer.
func TestJobsNegativeLimitIsAUsageError(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	_, err := a.Jobs(context.Background(), JobsQuery{Limit: -5})
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("negative limit: %v is not a typed error", err)
	}
}

// TestJobsGrepIsPlainText: --grep is a plain-text contains over the title,
// not a regex (§5.2), insensitive to case; no hits is a success with zero
// results (§6.1).
func TestJobsGrepIsPlainText(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))

	res, err := a.Jobs(context.Background(), JobsQuery{Grep: "APAREJADOR"})
	if err != nil {
		t.Fatalf("grep plain: %v", err)
	}
	if len(res.Jobs) != 1 || res.Jobs[0].Base.ID != "2024/27/25" {
		t.Fatalf("--grep APAREJADOR got %v, want the Aparejador call", res.Jobs)
	}

	res, err = a.Jobs(context.Background(), JobsQuery{Grep: "a.*r"})
	if err != nil {
		t.Fatalf("grep regex-like: %v", err)
	}
	if len(res.Jobs) != 0 {
		t.Errorf("--grep a.*r behaved as a regex: got %d calls, want 0", len(res.Jobs))
	}

	res, err = a.Jobs(context.Background(), JobsQuery{Grep: "ESTO-NO-ESTA-EN-LA-LISTA"})
	if err != nil {
		t.Fatalf("grep without hits must not fail: %v", err)
	}
	if len(res.Jobs) != 0 {
		t.Errorf("got %d calls, want 0", len(res.Jobs))
	}
}

// TestJobsLimit: --limit caps the result after filtering; zero (the default)
// means no cap.
func TestJobsLimit(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{Limit: 2})
	if err != nil {
		t.Fatalf("limit: %v", err)
	}
	if len(res.Jobs) != 2 {
		t.Fatalf("limit 2 got %d calls, want 2", len(res.Jobs))
	}
	res, err = a.Jobs(context.Background(), JobsQuery{})
	if err != nil {
		t.Fatalf("no limit: %v", err)
	}
	if len(res.Jobs) != 5 {
		t.Fatalf("no limit got %d calls, want 5", len(res.Jobs))
	}
}

// TestJobsIdentityAcrossYearsIsStable: two calls of different years that
// reuse the same idconv both survive the use case with distinct ids (T3).
func TestJobsIdentityAcrossYearsIsStable(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{})
	if err != nil {
		t.Fatalf("Jobs: %v", err)
	}
	var sanidad, deportivas *model.JobCall
	for i := range res.Jobs {
		switch res.Jobs[i].Base.ID {
		case "2025/5/11":
			sanidad = &res.Jobs[i]
		case "2021/1/11":
			deportivas = &res.Jobs[i]
		}
	}
	if sanidad == nil || deportivas == nil {
		t.Fatalf("the calls that reuse idconv 11 did not both survive: %v", res.Jobs)
	}
	if sanidad.Base.ID == deportivas.Base.ID {
		t.Error("the two calls that share idconv 11 share their id (T3)")
	}
}

// TestJobsMetaCarriesNoPublishedAt: the listing has no feed header to date,
// so published_at stays null and nothing is invented (P-04).
func TestJobsMetaCarriesNoPublishedAt(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{})
	if err != nil {
		t.Fatalf("Jobs: %v", err)
	}
	if res.Meta.PublishedAt != nil {
		t.Errorf("meta published_at %v, want nil: the listing has no publication date", *res.Meta.PublishedAt)
	}
}

// TestJobsJSONCarriesOnlyModelFields: the JSON output of the use case
// carries exactly the fields the model declares, and nothing of the listing
// HTML leaks into it (P-04, P-07).
func TestJobsJSONCarriesOnlyModelFields(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobsApp(t, s, madridTime(2026, 12, 10))
	res, err := a.Jobs(context.Background(), JobsQuery{})
	if err != nil {
		t.Fatalf("Jobs: %v", err)
	}
	want := []string{"access", "documents", "group", "id", "idconv", "nconv", "retrieved_at", "seats", "shift", "source", "source_url", "status", "status_history", "title", "year"}
	for i, j := range res.Jobs {
		b := marshalTest(t, j, res.Meta)
		keys := jsonKeys(t, b)
		if len(keys) != len(want) {
			t.Errorf("call %d carries keys %v, want exactly %v", i, keys, want)
			continue
		}
		for k, key := range keys {
			if key != want[k] {
				t.Errorf("call %d carries key %q outside the model (P-07)", i, key)
			}
		}
		if strings.Contains(string(b), "<strong>") || strings.Contains(string(b), "convocatoria container") {
			t.Errorf("call %d output carries HTML of the source: %s", i, b)
		}
	}
}

// marshalTest renders one entity inside the real envelope of §6.1.
func marshalTest(t *testing.T, j model.JobCall, meta output.Meta) []byte {
	t.Helper()
	raw, err := json.Marshal(j)
	if err != nil {
		t.Fatalf("marshal job call: %v", err)
	}
	var buf bytes.Buffer
	if err := output.JSON(&buf, output.Envelope{Data: []json.RawMessage{raw}, Meta: meta}); err != nil {
		t.Fatalf("output.JSON: %v", err)
	}
	return buf.Bytes()
}

// jsonKeys returns the sorted keys of the first data item of the envelope.
func jsonKeys(t *testing.T, envelope []byte) []string {
	t.Helper()
	var doc struct {
		Data []map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(envelope, &doc); err != nil {
		t.Fatalf("envelope: %v", err)
	}
	if len(doc.Data) != 1 {
		t.Fatalf("the envelope carries %d items, want 1", len(doc.Data))
	}
	keys := make([]string, 0, len(doc.Data[0]))
	for k := range doc.Data[0] {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ---- `jobs show` (OPO-02) ----

// stubJobStore is the observed-history store of the tests: rows in memory,
// nothing on disk, no clock.
type stubJobStore struct {
	rows      []store.JobStatusRow
	appended  []store.JobStatusRow
	histErr   error
	appendErr error
}

func (s *stubJobStore) AppendJobStatus(r store.JobStatusRow) error {
	if s.appendErr != nil {
		return s.appendErr
	}
	s.appended = append(s.appended, r)
	return nil
}

func (s *stubJobStore) JobStatusHistory(jobYear int, nconv string) ([]store.JobStatusRow, error) {
	if s.histErr != nil {
		return nil, s.histErr
	}
	var out []store.JobStatusRow
	for _, r := range s.rows {
		if r.JobYear == jobYear && r.Nconv == nconv {
			out = append(out, r)
		}
	}
	return out, nil
}

// stubFicha builds the fixed answer of one ficha fetch.
func stubFicha(status string, retrieved time.Time, docs ...model.DocumentRef) oposiciones.Ficha {
	return oposiciones.Ficha{
		Status:      status,
		Documents:   docs,
		RetrievedAt: retrieved,
	}
}

// jobDoc builds a document ref for the tests.
func jobDoc(title, url string) model.DocumentRef {
	return model.DocumentRef{Title: title, URL: &url}
}

// newStubJobApp builds the App for `jobs show` tests: fixed clock, fixed
// sources and an in-memory observed-history store.
func newStubJobApp(t *testing.T, s *stubJobsSource, st *stubJobStore, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithJobsSource(s),
		WithJobStore(st),
	)
}

// TestJobResolvesTheListingAndReadsTheFicha: `jobs show YEAR/NCONV` resolves
// the identifier against the listing, reads the ficha of the resolved triple
// and answers the state and documents of the ficha, with the meta pointing
// at the ficha (T2).
func TestJobResolvesTheListingAndReadsTheFicha(t *testing.T) {
	retrieved := madridTime(2026, 12, 10)
	s := &stubJobsSource{
		listing: stubListing(sampleJobs(), false),
		ficha: stubFicha(model.JobCallStatePublicacionBases, retrieved.Add(5*time.Second),
			jobDoc("BASES GENÉRICAS", "https://w3.alicante.es/rrhh/oposiciones/bases.php?anyo=2025&idconv=37&nconv=18&tipo=g&numero=1&idioma=es"),
		),
	}
	a := newStubJobApp(t, s, &stubJobStore{}, retrieved.Add(time.Minute))

	res, err := a.Job(context.Background(), JobQuery{Identifier: "2025/18"})
	if err != nil {
		t.Fatalf("Job: %v", err)
	}
	if s.gotFicha != (oposiciones.FichaQuery{Year: 2025, NConv: "18", IDConv: "37"}) {
		t.Errorf("the ficha was asked with %+v, want the triple of the card", s.gotFicha)
	}
	if res.Job.Base.ID != "2025/18/37" {
		t.Errorf("job id %q, want the identity of the resolved card", res.Job.Base.ID)
	}
	if res.Job.Status != model.JobCallStatePublicacionBases {
		t.Errorf("job status %q, want the state of the ficha", res.Job.Status)
	}
	if len(res.Job.Documents) != 1 || res.Job.Documents[0].Title != "BASES GENÉRICAS" {
		t.Errorf("job documents %+v, want the documents of the ficha", res.Job.Documents)
	}
	wantURL := oposiciones.FichaURL(2025, "18", "37")
	if res.Job.Base.SourceURL != wantURL {
		t.Errorf("job source_url %q, want the ficha %q", res.Job.Base.SourceURL, wantURL)
	}
	if res.Meta.Source != oposiciones.SourceID || res.Meta.SourceURL != wantURL {
		t.Errorf("meta source/url %q/%q, want the ficha attribution", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Observed {
		t.Error("the first reading of this call cannot carry earlier observations")
	}
	if len(res.History) != 1 {
		t.Fatalf("history %+v, want only the state of the current reading", res.History)
	}
	if res.History[0].Status != model.JobCallStatePublicacionBases {
		t.Errorf("history state %q, want the state of this reading", res.History[0].Status)
	}
	if !res.History[0].ObservedAt.Equal(retrieved.Add(5 * time.Second)) {
		t.Errorf("history observed_at %v, want the moment of the reading %v", res.History[0].ObservedAt, retrieved.Add(5*time.Second))
	}
}

// TestJobUnknownIdentifierIsNotFound: an identifier the listing does not
// carry is a not_found error (§6.3, exit 4) that names what was searched and
// where, and never reads the ficha (S9).
func TestJobUnknownIdentifierIsNotFound(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobApp(t, s, &stubJobStore{}, madridTime(2026, 12, 10))
	_, err := a.Job(context.Background(), JobQuery{Identifier: "2025/99999"})
	assertAppErrs(t, err, errs.TypeNotFound)
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error", err, err)
	}
	if !strings.Contains(e.Message, "2025/99999") || !strings.Contains(e.Message, "w3.alicante.es") {
		t.Errorf("message %q does not name what was searched and where", e.Message)
	}
	if (s.gotFicha != oposiciones.FichaQuery{}) {
		t.Errorf("the ficha was fetched %+v: an unknown identifier must stop at the listing", s.gotFicha)
	}
}

// TestJobMalformedIdentifierIsUsage: an identifier without the slash or with
// non-numeric parts is a usage error (§6.3, exit 2), never a search (S9).
func TestJobMalformedIdentifierIsUsage(t *testing.T) {
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false)}
	a := newStubJobApp(t, s, &stubJobStore{}, madridTime(2026, 12, 10))
	for _, id := range []string{"", "2025", "abc/12", "2025/abc", "2025/12/37", "20/12", "2025/"} {
		_, err := a.Job(context.Background(), JobQuery{Identifier: id})
		assertAppErrs(t, err, errs.TypeUsage)
		var e *errs.Error
		if !errors.As(err, &e) || !strings.Contains(e.Message, "2025/34") {
			t.Errorf("identifier %q: message does not show the expected shape: %v", id, err)
		}
	}
}

// TestJobRecordsTheFirstObservation: with no earlier observations, the
// history carries only the state of the current reading, dated by the
// observation, and the reading is stored for the next one (S5).
func TestJobRecordsTheFirstObservation(t *testing.T) {
	retrieved := madridTime(2026, 12, 10)
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false), ficha: stubFicha(model.JobCallStatePublicacionBases, retrieved)}
	st := &stubJobStore{}
	a := newStubJobApp(t, s, st, retrieved)
	res, err := a.Job(context.Background(), JobQuery{Identifier: "2025/18"})
	if err != nil {
		t.Fatalf("Job: %v", err)
	}
	if res.Observed {
		t.Error("no earlier observations exist")
	}
	if len(res.History) != 1 {
		t.Fatalf("history %+v, want the state of this reading only", res.History)
	}
	if len(st.appended) != 1 {
		t.Fatalf("appended %+v, want the observation of this reading", st.appended)
	}
	row := st.appended[0]
	if row.JobYear != 2025 || row.Nconv != "18" || row.Status != model.JobCallStatePublicacionBases {
		t.Errorf("appended row %+v, want the identity and the state of this reading", row)
	}
	want := retrieved.Format(time.RFC3339)
	if row.ObservedAt != want {
		t.Errorf("observed_at %q, want the reading moment %q", row.ObservedAt, want)
	}
}

// TestJobAppendsWhenTheStateChanges: the history grows with the states this
// CLI has seen change, each entry carrying the date it was observed (S5).
func TestJobAppendsWhenTheStateChanges(t *testing.T) {
	retrieved := madridTime(2026, 12, 10)
	earlier := retrieved.Add(-48 * time.Hour)
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false),
		ficha: stubFicha(model.JobCallStatePlazoInstancias, retrieved)}
	st := &stubJobStore{rows: []store.JobStatusRow{
		{JobYear: 2025, Nconv: "18", Status: model.JobCallStatePublicacionBases, ObservedAt: earlier.Format(time.RFC3339)},
	}}
	a := newStubJobApp(t, s, st, retrieved)
	res, err := a.Job(context.Background(), JobQuery{Identifier: "2025/18"})
	if err != nil {
		t.Fatalf("Job: %v", err)
	}
	if !res.Observed {
		t.Error("earlier observations exist in the store")
	}
	if len(res.History) != 2 {
		t.Fatalf("history %+v, want the earlier state and the state of this reading", res.History)
	}
	if res.History[0].Status != model.JobCallStatePublicacionBases || !res.History[0].ObservedAt.Equal(earlier) {
		t.Errorf("history[0] %+v, want the earlier observation", res.History[0])
	}
	if res.History[1].Status != model.JobCallStatePlazoInstancias || !res.History[1].ObservedAt.Equal(retrieved) {
		t.Errorf("history[1] %+v, want the observation of this reading", res.History[1])
	}
	if len(st.appended) != 1 || st.appended[0].Status != model.JobCallStatePlazoInstancias {
		t.Errorf("appended %+v, want the new state of this reading", st.appended)
	}
}

// TestJobKeepsTheHistoryWhenTheStateIsUnchanged: a reading that sees the
// same state again is not a change: the history does not grow with repeated
// identical observations (S5: what this CLI has seen *change*).
func TestJobKeepsTheHistoryWhenTheStateIsUnchanged(t *testing.T) {
	retrieved := madridTime(2026, 12, 10)
	earlier := retrieved.Add(-24 * time.Hour)
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false),
		ficha: stubFicha(model.JobCallStatePublicacionBases, retrieved)}
	st := &stubJobStore{rows: []store.JobStatusRow{
		{JobYear: 2025, Nconv: "18", Status: model.JobCallStatePublicacionBases, ObservedAt: earlier.Format(time.RFC3339)},
	}}
	a := newStubJobApp(t, s, st, retrieved)
	res, err := a.Job(context.Background(), JobQuery{Identifier: "2025/18"})
	if err != nil {
		t.Fatalf("Job: %v", err)
	}
	if len(res.History) != 1 || !res.History[0].ObservedAt.Equal(earlier) {
		t.Errorf("history %+v, want the unchanged earlier observation", res.History)
	}
	if len(st.appended) != 0 {
		t.Errorf("appended %+v: an unchanged state is not a new observation", st.appended)
	}
}

// TestJobPolicyFlagsReachBothFetches: --refresh and --offline travel to the
// listing and to the ficha (§5.2).
func TestJobPolicyFlagsReachBothFetches(t *testing.T) {
	retrieved := madridTime(2026, 12, 10)
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false), ficha: stubFicha(model.JobCallStatePublicacionBases, retrieved)}
	a := newStubJobApp(t, s, &stubJobStore{}, retrieved)
	if _, err := a.Job(context.Background(), JobQuery{Identifier: "2025/18", Refresh: true, Offline: true}); err != nil {
		t.Fatalf("Job: %v", err)
	}
	if !s.got.Refresh || !s.got.Offline || !s.gotFicha.Refresh || !s.gotFicha.Offline {
		t.Errorf("policy flags lost: listing %+v ficha %+v", s.got, s.gotFicha)
	}
}

// TestJobStoreFailureIsInternal: a local store that cannot answer is an
// internal failure, never a silent empty history.
func TestJobStoreFailureIsInternal(t *testing.T) {
	retrieved := madridTime(2026, 12, 10)
	s := &stubJobsSource{listing: stubListing(sampleJobs(), false), ficha: stubFicha(model.JobCallStatePublicacionBases, retrieved)}
	a := newStubJobApp(t, s, &stubJobStore{histErr: errors.New("disk on fire")}, retrieved)
	_, err := a.Job(context.Background(), JobQuery{Identifier: "2025/18"})
	assertAppErrs(t, err, errs.TypeInternal)
}

// assertAppErrs checks that err is a typed error of internal/errs with that
// type and its stable exit code.
func assertAppErrs(t *testing.T, err error, want errs.Type) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a %s error, got nil", want)
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error of internal/errs", err, err)
	}
	if e.Type != want {
		t.Errorf("error type %q, want %q", e.Type, want)
	}
	if code := errs.ExitCode(e.Type); code != errs.ExitCode(want) {
		t.Errorf("exit code for %q is %d, want %d", e.Type, code, errs.ExitCode(want))
	}
}

// ---- cross of one call with the bulletins and the tablon (OPO-04) ----

// stubCrossBOE is a fixed answer of the BOE day fetch the cross needs; it
// counts the days it was asked for, so the tests observe the consult.
type stubCrossBOE struct {
	day   boe.Day
	dates []string
	err   error
}

func (s *stubCrossBOE) Announcements(_ context.Context, date string, _ boe.Query) (boe.Day, error) {
	s.dates = append(s.dates, date)
	if s.err != nil {
		return boe.Day{}, s.err
	}
	return s.day, nil
}

// crossCard builds one listing card the resolution of the cross needs.
func crossCard(year int, nconv, idconv, title string) model.JobCall {
	n, i := nconv, idconv
	return model.JobCall{
		Base: model.Base{
			ID:          fmt.Sprintf("%d/%s/%s", year, nconv, idconv),
			Source:      oposiciones.SourceID,
			SourceURL:   oposiciones.ListURL,
			RetrievedAt: madridTime(2026, 12, 10),
		},
		Year:   year,
		NConv:  &n,
		IDConv: &i,
		Title:  title,
		Status: model.JobCallStatePlazoInstancias,
	}
}

// crossDocs are the documents of the Intendente-like ficha of the cross
// tests: the three bulletin references the ficha itself publishes plus one
// bases page that is not a bulletin reference.
func crossDocs() []model.DocumentRef {
	bop := "https://www.dip-alicante.es/bop2/pdftotal/2026/05/22_95/bop.pdf"
	boe := "https://www.boe.es/boe/dias/2026/10/14/"
	dogv := "http://www.dogv.gva.es/datos/2026/10/06/pdf/docv_10466.pdf"
	bases := "https://w3.alicante.es/rrhh/oposiciones/bases.php?anyo=2025&idconv=20&nconv=10&tipo=g&numero=1&idioma=es"
	return []model.DocumentRef{
		{Title: "B.O.P. nº 95 (22/05/2026)", URL: &bop},
		{Title: "B.O.E. nº 255 (14/10/2026)", URL: &boe},
		{Title: "D.O.G.V. nº10466 (06/10/2026)", URL: &dogv},
		{Title: "BASES GENÉRICAS", URL: &bases},
	}
}

// crossListing builds a listing with one call in it.
func crossListing(year int, nconv, idconv, title string) oposiciones.Listing {
	return oposiciones.Listing{
		Calls:       []model.JobCall{crossCard(year, nconv, idconv, title)},
		RetrievedAt: madridTime(2026, 12, 10),
	}
}

// boeTestDay is one BOE sumario day the emisor criterion already filtered:
// the Alicante announcement of the committed capture of 2026-10-14, whose
// title does not name any call and carries no identifier of the ficha.
func boeTestDay() boe.Day {
	return boe.Day{
		Date:        "20261014",
		Number:      "255",
		Total:       400,
		RetrievedAt: time.Date(2026, 12, 10, 16, 15, 6, 0, time.UTC),
		Items: []boe.Announcement{
			{
				ID:       "BOE-A-2026-21368",
				Title:    "Resolución de 8 de octubre de 2026, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria para proveer varias plazas.",
				Section:  "III. OTRAS DISPOSICIONES",
				Epigraph: "Administración Local",
				Issuer:   "Ayuntamiento de Alicante/Alacant",
				URL:      "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368",
			},
		},
	}
}

// countingEdictos is an edictos feed stub of this file (notices_test.go owns
// the plain stubSource): it counts the fetches so the batch tests observe
// that the tablon is asked once for the whole batch (S5).
type countingEdictos struct {
	feed    edictos.Feed
	fetches int
}

func (s *countingEdictos) Fetch(_ context.Context, _ edictos.Query) (edictos.Feed, error) {
	s.fetches++
	return s.feed, nil
}

// newStubCrossApp builds the App the cross tests use: fixed clock, the
// oposiciones stub, the edictos stub, the BOE stub, the DOGV stub and an
// in-memory observed-history store.
func newStubCrossApp(t *testing.T, jobs *stubJobsSource, feed NoticesSource, boe *stubCrossBOE, dogv *stubDOGV, st *stubJobStore) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return madridTime(2026, 12, 10) }),
		WithJobsSource(jobs),
		WithEdictosSource(feed),
		WithBOESource(boe),
		WithDOGVSource(dogv),
		WithJobStore(st),
	)
}

// crossEdictosFeed builds the edictos feed of the cross tests: one notice
// per title, all of them municipal edictos of yesterday.
func crossEdictosFeed(titles ...string) *stubSource {
	return &stubSource{feed: stubFeed(edictoTitles(titles...), false)}
}

// edictoTitles builds the notices of the feed from their titles.
func edictoTitles(titles ...string) []model.Notice {
	notes := make([]model.Notice, 0, len(titles))
	for i, title := range titles {
		notes = append(notes, edictoOf(title, i))
	}
	return notes
}

// edictoOf builds one notice of the tablon from its title.
func edictoOf(title string, seq ...int) model.Notice {
	n := 0
	if len(seq) > 0 {
		n = seq[0]
	}
	return model.Notice{
		Base: model.Base{
			ID:          fmt.Sprintf("guid-%d", n),
			Source:      edictos.SourceID,
			SourceURL:   edictos.FeedURL,
			RetrievedAt: madridTime(2026, 12, 10),
		},
		Title:       title,
		Category:    model.CategoryMunicipal,
		PublishedAt: ptrTime(madrid(2026, 12, 9)),
		URL:         fmt.Sprintf("https://sedeelectronica.alicante.es/documento_edicto.php?guid=%d", n),
		RawTitle:    title,
	}
}

// noCrossSources guards T1's silence rule: classification reads the ficha
// alone, and the cross only asks a bulletin for a day the ficha itself
// links.
func TestJobCrossClassifiesTheFichaLinksWithoutAskingTheBOP(t *testing.T) {
	ficha := stubFicha(model.JobCallStateListasProvisionales, madridTime(2026, 12, 10), crossDocs()...)
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial"), ficha: ficha}
	boeStub := &stubCrossBOE{day: boeTestDay()}
	dogvStub := &stubDOGV{}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), boeStub, dogvStub, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10"})
	if err != nil {
		t.Fatalf("JobCross: %v", err)
	}
	if len(res.Items) != 1 {
		t.Fatalf("items %+v, want one", res.Items)
	}
	item := res.Items[0]
	if item.Title != "Ingeniero Industrial" || item.Year != 2025 || item.NConv != "10" {
		t.Errorf("identity %+v, want the resolved call", item)
	}
	if len(item.Links) != 3 {
		t.Fatalf("links %+v, want the three bulletin references of the ficha", item.Links)
	}
	want := []struct {
		bulletin, number, date, url string
	}{
		{"bop", "95", "2026-05-22", "https://www.dip-alicante.es/bop2/pdftotal/2026/05/22_95/bop.pdf"},
		{"boe", "255", "2026-10-14", "https://www.boe.es/boe/dias/2026/10/14/"},
		{"dogv", "10466", "2026-10-06", "http://www.dogv.gva.es/datos/2026/10/06/pdf/docv_10466.pdf"},
	}
	for i, w := range want {
		l := item.Links[i]
		if l.Bulletin != w.bulletin || l.Number == nil || *l.Number != w.number {
			t.Errorf("link %d = %s/%v, want %s/%s", i, l.Bulletin, l.Number, w.bulletin, w.number)
		}
		if l.Date == nil || l.Date.String() != w.date {
			t.Errorf("link %d date %v, want %s", i, l.Date, w.date)
		}
		if l.URL != w.url {
			t.Errorf("link %d url %q, want %q", i, l.URL, w.url)
		}
		if l.Reference == "" {
			t.Errorf("link %d carries no reference the ficha itself prints", i)
		}
	}
	for _, l := range item.Links {
		if l.Bulletin != "bop" {
			continue
		}
		if !strings.Contains(l.Reference, "95") {
			t.Errorf("the BOP reference %q does not carry the reference the ficha prints", l.Reference)
		}
	}
	// The bases page is not a bulletin reference, and nothing was asked of
	// the DOGV for a day its link names (2026-10-06) is served by the stub.
	if len(dogvStub.dates) != 1 || dogvStub.dates[0] != "2026-10-06" {
		t.Errorf("the DOGV was asked %v, want exactly the day the ficha links", dogvStub.dates)
	}
	if len(boeStub.dates) != 1 || boeStub.dates[0] != "20261014" {
		t.Errorf("the BOE was asked %v, want exactly the day the ficha links", boeStub.dates)
	}
}

// TestJobCrossBOEConsultsTheLinkedDayAndStaysSilent pins the weak-title rule
// (S2): the sumario of the day the ficha links was consulted, but its only
// Alicante announcement names no identifier and shares no term with the call
// title, so the cross answers silence, never a maybe.
func TestJobCrossBOEConsultsTheLinkedDayAndStaysSilent(t *testing.T) {
	ficha := stubFicha(model.JobCallStateListasProvisionales, madridTime(2026, 12, 10), crossDocs()...)
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial"), ficha: ficha}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), &stubCrossBOE{day: boeTestDay()}, &stubDOGV{}, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10"})
	if err != nil {
		t.Fatalf("JobCross: %v", err)
	}
	var boeCheck *JobCrossCheck
	for i := range res.Items[0].Checks {
		if res.Items[0].Checks[i].Source == boe.SourceID {
			boeCheck = &res.Items[0].Checks[i]
		}
	}
	if boeCheck == nil {
		t.Fatalf("checks %+v, want the BOE part", res.Items[0].Checks)
	}
	if !boeCheck.Checked {
		t.Error("the BOE part was consulted, checked must be true")
	}
	if len(boeCheck.Matches) != 0 {
		t.Errorf("matches %+v, want silence: the announcement shares no term with the call", boeCheck.Matches)
	}
	if len(boeCheck.Consulted) != 1 || boeCheck.Consulted[0] != "2026-10-14" {
		t.Errorf("consulted %v, want the linked day", boeCheck.Consulted)
	}
	if boeCheck.Note == nil || !strings.Contains(*boeCheck.Note, "2026-10-14") {
		t.Errorf("note %+v must say what was consulted and that nothing matched", boeCheck.Note)
	}
}

// TestJobCrossSaysTheLinkedDayHasNoSumario (PUB-07): a linked day without BOE
// was consulted, and the note says there is no sumario instead of a sumario
// without announcements.
func TestJobCrossSaysTheLinkedDayHasNoSumario(t *testing.T) {
	ficha := stubFicha(model.JobCallStateListasProvisionales, madridTime(2026, 12, 10), crossDocs()...)
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial"), ficha: ficha}
	missing := boe.Day{Date: "20261014", NoPublication: true}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), &stubCrossBOE{day: missing}, &stubDOGV{}, &stubJobStore{})
	res, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10"})
	if err != nil {
		t.Fatalf("JobCross: %v", err)
	}
	for _, check := range res.Items[0].Checks {
		if check.Source != boe.SourceID {
			continue
		}
		if !check.Checked {
			t.Error("the BOE answered, checked must be true")
		}
		if check.Note == nil {
			t.Fatal("the BOE part carries no note")
		}
		if !strings.Contains(*check.Note, "el BOE no tiene sumario del 2026-10-14") || strings.Contains(*check.Note, "no trae ningún anuncio") {
			t.Errorf("note %q must say the day has no sumario", *check.Note)
		}
		return
	}
	t.Fatal("the cross carries no BOE part")
}

// TestJobCrossMatchesTheTablonByIdentifier (S5): an edicto whose title
// carries the AÑO/NCONV reference of the call matches by identifier, and the
// output says how.
func TestJobCrossMatchesTheTablonByIdentifier(t *testing.T) {
	ficha := stubFicha(model.JobCallStatePlazoInstancias, madridTime(2026, 12, 10), crossDocs()...)
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial"), ficha: ficha}
	feed := crossEdictosFeed(
		"Anuncio de resolución de la convocatoria 2025/10 de prueba selectiva",
		"Edicto de notificación de liquidaciones tributarias",
	)
	a := newStubCrossApp(t, jobs, feed, &stubCrossBOE{day: boeTestDay()}, &stubDOGV{}, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10"})
	if err != nil {
		t.Fatalf("JobCross: %v", err)
	}
	var edCheck *JobCrossCheck
	for i := range res.Items[0].Checks {
		if res.Items[0].Checks[i].Source == edictos.SourceID {
			edCheck = &res.Items[0].Checks[i]
		}
	}
	if edCheck == nil {
		t.Fatalf("checks %+v, want the edictos part", res.Items[0].Checks)
	}
	if len(edCheck.Matches) != 1 {
		t.Fatalf("matches %+v, want the identifier match only", edCheck.Matches)
	}
	m := edCheck.Matches[0]
	if m.MatchedBy != "identificador" {
		t.Errorf("matched_by %q, want identificador", m.MatchedBy)
	}
	if !strings.Contains(m.Detail, "2025/10") {
		t.Errorf("detail %q must say how it matched", m.Detail)
	}
	if !strings.Contains(m.Title, "2025/10") {
		t.Errorf("match title %q, want the edicto that carried the reference", m.Title)
	}
	if m.PublishedAt == nil || *m.PublishedAt != "2026-12-09" {
		t.Errorf("published_at %v, want the edicto date", m.PublishedAt)
	}
}

// TestJobCrossMatchesTheTablonByTitle (S2, S5): an edicto whose normalized
// title contains every significant term of the call title matches by title,
// and a feed the tablon already serves stays on the fly (P-07).
func TestJobCrossMatchesTheTablonByTitle(t *testing.T) {
	ficha := stubFicha(model.JobCallStateFechaPrimerExamen, madridTime(2026, 12, 10), crossDocs()...)
	jobs := &stubJobsSource{listing: crossListing(2024, "4", "10", "Diplomado/a en Filosofía y Letras"), ficha: ficha}
	feed := crossEdictosFeed(
		"Anuncio n. 1 de convocatoria de lectura del primer ejercicio de la Convocatoria de Diplomado/a en Filosofía y Letras, turno promoción interna",
	)
	a := newStubCrossApp(t, jobs, feed, &stubCrossBOE{}, &stubDOGV{}, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2024/4"})
	if err != nil {
		t.Fatalf("JobCross: %v", err)
	}
	var edCheck *JobCrossCheck
	for i := range res.Items[0].Checks {
		if res.Items[0].Checks[i].Source == edictos.SourceID {
			edCheck = &res.Items[0].Checks[i]
		}
	}
	if len(edCheck.Matches) != 1 {
		t.Fatalf("matches %+v, want the title match", edCheck.Matches)
	}
	m := edCheck.Matches[0]
	if m.MatchedBy != "titulo" {
		t.Errorf("matched_by %q, want titulo", m.MatchedBy)
	}
	if !strings.Contains(m.Detail, "diplomado") {
		t.Errorf("detail %q must name the terms that matched", m.Detail)
	}
}

// TestJobCrossPartialTitleSimilarityIsSilence pins the threshold of S2: an
// edicto that shares some terms of the call title but not all of them is
// silence, never a maybe.
func TestJobCrossPartialTitleSimilarityIsSilence(t *testing.T) {
	ficha := stubFicha(model.JobCallStatePublicacionBases, madridTime(2026, 12, 10), crossDocs()...)
	jobs := &stubJobsSource{listing: crossListing(2025, "32", "28", "Profesor Superior de la Banda de Música"), ficha: ficha}
	feed := crossEdictosFeed(
		"Edicto de resolución de la convocatoria del concurso de méritos para la provisión de los puestos de profesor/a Solista Banda Municipal para la especialidad de Saxofón",
	)
	a := newStubCrossApp(t, jobs, feed, &stubCrossBOE{}, &stubDOGV{}, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/32"})
	if err != nil {
		t.Fatalf("JobCross: %v", err)
	}
	for _, c := range res.Items[0].Checks {
		if len(c.Matches) != 0 {
			t.Errorf("check %s matched %+v: the edicto misses terms of the call title, the similarity is silence", c.Source, c.Matches)
		}
	}
}

// TestJobCrossDegradedSourceSaysSo (S6): a BOE that does not answer does not
// break the cross: the command answers, the BOE part reports that it could
// not be checked, and meta.notice says which part failed.
func TestJobCrossDegradedSourceSaysSo(t *testing.T) {
	ficha := stubFicha(model.JobCallStateListasProvisionales, madridTime(2026, 12, 10), crossDocs()...)
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial"), ficha: ficha}
	boeStub := &stubCrossBOE{err: errors.New("boom")}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), boeStub, &stubDOGV{}, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10"})
	if err != nil {
		t.Fatalf("a down BOE must not fail the cross: %v", err)
	}
	var boeCheck *JobCrossCheck
	for i := range res.Items[0].Checks {
		if res.Items[0].Checks[i].Source == boe.SourceID {
			boeCheck = &res.Items[0].Checks[i]
		}
	}
	if boeCheck.Checked {
		t.Error("the BOE part did not answer: checked must be false")
	}
	if boeCheck.Note == nil || !strings.Contains(*boeCheck.Note, "no se pudo comprobar") {
		t.Errorf("note %+v must say the part could not be checked", boeCheck.Note)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "BOE") {
		t.Errorf("meta.notice %+v must name the part that could not be checked (S6)", res.Meta.Notice)
	}
}

// TestJobCrossFichaFailureFailsTheCommand (S6, S10): only the ficha failure
// fails the cross, with the typed error the fetch produced.
func TestJobCrossFichaFailureFailsTheCommand(t *testing.T) {
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial"),
		fichaErr: errs.New(errs.TypeUpstreamUnavailable, "el BOE no responde")}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), &stubCrossBOE{}, &stubDOGV{}, &stubJobStore{})

	_, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10"})
	assertAppErrs(t, err, errs.TypeUpstreamUnavailable)
}

// TestJobCrossUnknownCallIsNotFound: the identifier resolution of the cross
// is the one of `jobs show`: an unknown AÑO/NCONV is not_found (exit 4).
func TestJobCrossUnknownCallIsNotFound(t *testing.T) {
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial")}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), &stubCrossBOE{}, &stubDOGV{}, &stubJobStore{})
	_, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/99999"})
	assertAppErrs(t, err, errs.TypeNotFound)
}

// TestJobCrossBatchIsCapped (S7): a batch without --limit is capped at the
// cross's own bound, the cap is said in meta.notice, and the fichas beyond
// the cap are never fetched.
func TestJobCrossBatchIsCapped(t *testing.T) {
	calls := make([]model.JobCall, 0, 7)
	for i := 1; i <= 7; i++ {
		calls = append(calls, crossCard(2025, fmt.Sprintf("%d", i), fmt.Sprintf("%d", i), "Plaza de prueba "+fmt.Sprint(i)))
	}
	jobs := &stubJobsSource{listing: oposiciones.Listing{Calls: calls, RetrievedAt: madridTime(2026, 12, 10)},
		ficha: stubFicha(model.JobCallStatePlazoInstancias, madridTime(2026, 12, 10), crossDocs()...)}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), &stubCrossBOE{}, &stubDOGV{}, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Open: true})
	if err != nil {
		t.Fatalf("JobCross batch: %v", err)
	}
	if len(res.Items) != 5 {
		t.Fatalf("batch produced %d items, want the 5 the cap bounds", len(res.Items))
	}
	if len(jobs.gotFichaQueries) != 5 {
		t.Errorf("the ficha was fetched %d times, want 5: nothing beyond the cap is fetched", len(jobs.gotFichaQueries))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "5") {
		t.Errorf("meta.notice %+v must state the cap (S7)", res.Meta.Notice)
	}
}

// TestJobCrossBatchSharesTheTablon (S4, S5, S7): the batch asks the tablon
// once and reuses the feed for every call of the batch.
func TestJobCrossBatchSharesTheTablon(t *testing.T) {
	calls := []model.JobCall{crossCard(2025, "1", "1", "Plaza uno"), crossCard(2025, "2", "2", "Plaza dos")}
	jobs := &stubJobsSource{listing: oposiciones.Listing{Calls: calls, RetrievedAt: madridTime(2026, 12, 10)},
		ficha: stubFicha(model.JobCallStatePlazoInstancias, madridTime(2026, 12, 10), crossDocs()...)}
	feed := &countingEdictos{feed: stubFeed([]model.Notice{
		edictoOf("Edicto que no casa con ninguna convocatoria del lote"),
	}, false)}
	a := newStubCrossApp(t, jobs, feed, &stubCrossBOE{}, &stubDOGV{}, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Open: true, Limit: 2})
	if err != nil {
		t.Fatalf("JobCross batch: %v", err)
	}
	if len(res.Items) != 2 {
		t.Fatalf("batch produced %d items, want 2", len(res.Items))
	}
	if feed.fetches != 1 {
		t.Errorf("the tablon was fetched %d times, want once for the whole batch (S5)", feed.fetches)
	}
}

// TestJobCrossBatchFichaFailureIsRecorded (S6 in batch): a call of the batch
// whose ficha fails does not break the batch: the item carries the failure,
// the others answer, and meta.notice says how many fichas could not be read.
func TestJobCrossBatchFichaFailureIsRecorded(t *testing.T) {
	calls := []model.JobCall{crossCard(2025, "1", "1", "Plaza uno"), crossCard(2025, "2", "2", "Plaza dos")}
	jobs := &stubJobsSource{listing: oposiciones.Listing{Calls: calls, RetrievedAt: madridTime(2026, 12, 10)},
		ficha:      stubFicha(model.JobCallStatePlazoInstancias, madridTime(2026, 12, 10), crossDocs()...),
		fichaErrOn: map[string]error{"2025/2": errors.New("disk on fire")},
	}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), &stubCrossBOE{}, &stubDOGV{}, &stubJobStore{})

	res, err := a.JobCross(context.Background(), JobCrossQuery{Open: true, Limit: 2})
	if err != nil {
		t.Fatalf("JobCross batch: %v", err)
	}
	if len(res.Items) != 2 {
		t.Fatalf("items %+v, want both calls, the failed one included", res.Items)
	}
	var failed, ok *JobCrossItem
	for i := range res.Items {
		if res.Items[i].NConv == "2" {
			failed = &res.Items[i]
		} else {
			ok = &res.Items[i]
		}
	}
	if ok == nil || ok.Err != nil || len(ok.Checks) == 0 {
		t.Errorf("the readable call must answer its checks: %+v", ok)
	}
	if failed == nil || failed.Err == nil {
		t.Fatalf("the failed call must carry the failure: %+v", failed)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "1") {
		t.Errorf("meta.notice %+v must say one ficha could not be read", res.Meta.Notice)
	}
}

// TestJobCrossQueriesAreValidated: a negative --limit and the mixed scopes
// of §7 are usage errors, never silent answers (S10).
func TestJobCrossQueriesAreValidated(t *testing.T) {
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial")}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), &stubCrossBOE{}, &stubDOGV{}, &stubJobStore{})

	if _, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10", Limit: -1}); err == nil {
		t.Error("a negative --limit went through")
	}
	if _, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10", Open: true}); err == nil {
		t.Error("an identifier together with the batch mode went through")
	}
	if _, err := a.JobCross(context.Background(), JobCrossQuery{}); err == nil {
		t.Error("a cross without identifier and without batch filters went through")
	}
	if len(jobs.gotFichaQueries) != 0 {
		t.Errorf("a rejected query fetched %d fichas", len(jobs.gotFichaQueries))
	}
}

// TestJobCrossDoesNotRecordObservations: the cross is a reading for the
// cross's sake; it does not feed the observed history `jobs show` owns (S5
// of OPO-02).
func TestJobCrossDoesNotRecordObservations(t *testing.T) {
	ficha := stubFicha(model.JobCallStatePlazoInstancias, madridTime(2026, 12, 10), crossDocs()...)
	jobs := &stubJobsSource{listing: crossListing(2025, "10", "20", "Ingeniero Industrial"), ficha: ficha}
	st := &stubJobStore{}
	a := newStubCrossApp(t, jobs, crossEdictosFeed(), &stubCrossBOE{}, &stubDOGV{}, st)

	if _, err := a.JobCross(context.Background(), JobCrossQuery{Identifier: "2025/10"}); err != nil {
		t.Fatalf("JobCross: %v", err)
	}
	if len(st.appended) != 0 {
		t.Errorf("the cross recorded observations %+v: only `jobs show` owns the history", st.appended)
	}
}

// TestCloseReleasesBothStores: Close releases the normativa index and the
// observed history of `jobs show`. Both are opened lazily, so a long-lived
// process —the MCP server— must not depend on a caller remembering the second
// one; a second Close is safe and releases nothing.
func TestCloseReleasesBothStores(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := New("test")
	if _, err := a.localIndex(); err != nil {
		t.Fatalf("opening the normativa index: %v", err)
	}
	if _, err := a.localJobStore(); err != nil {
		t.Fatalf("opening the job store: %v", err)
	}
	if a.indexDB == nil || a.jobStoreDB == nil {
		t.Fatal("the two stores were not opened")
	}
	if err := a.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if a.indexDB != nil {
		t.Error("Close left the normativa index open")
	}
	if a.jobStoreDB != nil {
		t.Error("Close left the observed history open")
	}
	if err := a.Close(); err != nil {
		t.Errorf("a second Close must be safe: %v", err)
	}
}
