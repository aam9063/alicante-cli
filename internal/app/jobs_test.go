package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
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
	if s.fichaErr != nil {
		return oposiciones.Ficha{}, s.fichaErr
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
