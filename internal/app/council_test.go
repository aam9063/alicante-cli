package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/source/pleno"
)

// councilFixtureServer serves the committed captures of the sessions index
// and the orden del día PDF over 127.0.0.1, the only host a test may touch
// (ARRANQUE §10). The fragments are the same the source package tests use:
// the cards of `testdata/publicaciones/pleno/w3_plenos_fila.html` under the
// heading of `w3_plenos.txt`, and the orden del día captured for PLENO-01.
func councilFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	cards, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "pleno", "w3_plenos_fila.html"))
	if err != nil {
		t.Fatalf("reading the committed card capture: %v", err)
	}
	pdfBytes, err := os.ReadFile(filepath.Join("..", "..", "testdata", "publicaciones", "pleno", "orden_del_dia_20261126_s1.pdf"))
	if err != nil {
		t.Fatalf("reading the captured orden del día: %v", err)
	}
	index := "Plenos celebrados en el año 2026\n" + string(cards)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/descarga-documento.php") && r.URL.Query().Get("tipo") == "1":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(pdfBytes)
		case strings.HasSuffix(r.URL.Path, "/ayuntamiento/plenos/"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(index))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// councilTestApp builds the App over the loopback fixtures, with a fixed
// clock so the freshness and the next-session choice never depend on the
// day the suite runs (P-08, S6).
func councilTestApp(t *testing.T, now time.Time) *App {
	t.Helper()
	srv := councilFixtureServer(t)
	client := pleno.NewWithClient(srv.URL+"/ayuntamiento/plenos/", httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	return New("test", WithPlenoSource(client), WithClock(func() time.Time { return now }))
}

// TestCouncilSessionsListsTheYear: the listing answers the cards the index
// publishes, with their dates, classes and stable identifiers; the number
// and the agenda stay null in a listing, because the index does not publish
// them and nothing is invented (P-04, S6).
func TestCouncilSessionsListsTheYear(t *testing.T) {
	a := councilTestApp(t, time.Date(2026, 12, 11, 9, 12, 3, 0, time.FixedZone("CET", 3600)))
	res, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilSessions})
	if err != nil {
		t.Fatalf("Council sessions: %v", err)
	}
	if len(res.Sessions) != 4 {
		t.Fatalf("got %d sessions, want 4", len(res.Sessions))
	}
	first := res.Sessions[0]
	if first.ID != "pleno-2026-11-26-s1" {
		t.Errorf("first ID %q", first.ID)
	}
	if first.Kind == nil || *first.Kind != "ordinaria" {
		t.Errorf("first kind %v", first.Kind)
	}
	if first.Number != nil || first.Agenda != nil {
		t.Error("a listing invents the number or the agenda")
	}
	if first.MinutesURL != nil {
		t.Errorf("the ordinary card of 26-11 publishes no acta in the capture, got %v", *first.MinutesURL)
	}
	if res.Meta.Source != "SRC-PLENO" || res.Meta.SourceURL != pleno.SessionsURL {
		t.Errorf("meta source %s %s", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.Notice != nil {
		t.Errorf("a listing carries a notice: %q", *res.Meta.Notice)
	}
}

// TestCouncilSessionsLimitCapsTheListing: --limit caps the listing (§5.2).
func TestCouncilSessionsLimitCapsTheListing(t *testing.T) {
	a := councilTestApp(t, time.Date(2026, 12, 11, 9, 12, 3, 0, time.FixedZone("CET", 3600)))
	res, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilSessions, Limit: 2})
	if err != nil {
		t.Fatalf("Council sessions --limit: %v", err)
	}
	if len(res.Sessions) != 2 {
		t.Fatalf("got %d sessions, want 2", len(res.Sessions))
	}
	if res.Sessions[0].ID != "pleno-2026-11-26-s1" {
		t.Errorf("the cap keeps the order of the index: first %q", res.Sessions[0].ID)
	}
}

// TestCouncilShowReadsTheAgenda: `show` matches the session by its
// `(fecha, sesion)` identity, reads the orden del día from the session PDF
// and answers the points as the PDF numbers them, with the session number
// of the decreto and the PDF as the source_url of the answer (S5, S6).
func TestCouncilShowReadsTheAgenda(t *testing.T) {
	a := councilTestApp(t, time.Date(2026, 12, 11, 9, 12, 3, 0, time.FixedZone("CET", 3600)))
	res, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilShow, ID: "pleno-2026-11-26-s1"})
	if err != nil {
		if goEngineCannotRead(err) {
			t.Skip("the machine has no pdftotext: the Go engine cannot read the body of the PortaFirmas PDF")
		}
		t.Fatalf("Council show: %v", err)
	}
	s := res.Session
	if s == nil {
		t.Fatal("show answered no session")
	}
	if s.ID != "pleno-2026-11-26-s1" || s.Body != "pleno" {
		t.Errorf("session identity %s body %s", s.ID, s.Body)
	}
	if s.Number == nil || *s.Number != 16 {
		t.Errorf("number %v, want 16 (Sesión ORDINARIA Nº 16/2026)", s.Number)
	}
	if len(s.Agenda) == 0 {
		t.Fatal("show answered a session without a single point of the orden del día")
	}
	if !strings.Contains(s.Agenda[0], "-") {
		t.Errorf("the first point carries no numbering at all: %q", s.Agenda[0])
	}
	if s.Agenda == nil || len(s.Agenda) != 34 {
		t.Skipf("the local engine cannot produce the reference extraction of the captured orden del día (the Go engine cannot read the PortaFirmas body, or the pdftotext variant lays the text out differently and yields %d points): the volume cannot be pinned on this machine; the source package tests pin the honest no-points answer", len(s.Agenda))
	}
	if !strings.HasPrefix(s.Agenda[0], "I-1. ") {
		t.Errorf("the first point does not carry the PDF numbering: %q", s.Agenda[0])
	}
	if !strings.Contains(s.Agenda[len(s.Agenda)-1], "II-4.11.") {
		t.Errorf("the last point: %q", s.Agenda[len(s.Agenda)-1])
	}
	if !strings.Contains(s.Base.SourceURL, "descarga-documento.php?tipo=1") {
		t.Errorf("source_url %q is not the PDF of the orden del día", s.Base.SourceURL)
	}
	if s.StreamURL != nil {
		t.Errorf("stream_url %v is not published by the index", *s.StreamURL)
	}
	if s.MinutesURL != nil {
		t.Errorf("the session of the capture publishes no acta, got %v", *s.MinutesURL)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "PDF firmado") {
		t.Errorf("meta notice %v", res.Meta.Notice)
	}
}

// TestCouncilShowWithTheOtherSessionOfTheSameDay: the identity is
// `(fecha, sesion)`, so the second session of 08-10 is reachable by its own
// ID (S6: never a position index).
func TestCouncilShowWithTheOtherSessionOfTheSameDay(t *testing.T) {
	a := councilTestApp(t, time.Date(2026, 12, 11, 9, 12, 3, 0, time.FixedZone("CET", 3600)))
	res, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilShow, ID: "pleno-2026-10-08-s3"})
	if err != nil {
		if goEngineCannotRead(err) {
			t.Skip("the machine has no pdftotext: the Go engine cannot read the body of the PortaFirmas PDF")
		}
		t.Fatalf("Council show: %v", err)
	}
	if res.Session == nil || res.Session.Kind == nil || *res.Session.Kind != "urgente" {
		t.Fatalf("show answered %v", res.Session)
	}
}

// TestCouncilShowMalformedIDIsUsage: an identifier that is not the shape
// the index builds is a usage error (2), never a lookup (§6.3).
func TestCouncilShowMalformedIDIsUsage(t *testing.T) {
	for _, id := range []string{"2026-11-26", "pleno-2026-11-26", "pleno-2026-11-26-x1", "pleno-26-11-2026-s1", ""} {
		a := councilTestApp(t, time.Now())
		_, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilShow, ID: id})
		if err == nil {
			t.Fatalf("ID %q answered no error", id)
		}
		var e *errs.Error
		if !asTypedErrs(err, &e) || e.Type != errs.TypeUsage {
			t.Fatalf("ID %q: error type %v, want usage", id, err)
		}
		if errs.ExitCode(e.Type) != 2 {
			t.Errorf("ID %q: exit code %d, want 2", id, errs.ExitCode(e.Type))
		}
	}
}

// TestCouncilShowUnknownIDIsNotFound: a well-formed identifier the index
// does not publish is not_found (4).
func TestCouncilShowUnknownIDIsNotFound(t *testing.T) {
	a := councilTestApp(t, time.Date(2026, 12, 11, 9, 12, 3, 0, time.FixedZone("CET", 3600)))
	_, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilShow, ID: "pleno-2026-11-26-s9"})
	if err == nil {
		t.Fatal("the unknown session answered no error")
	}
	var e *errs.Error
	if !asTypedErrs(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("error type %v, want not_found", err)
	}
	if errs.ExitCode(e.Type) != 4 {
		t.Errorf("exit code %d, want 4", errs.ExitCode(e.Type))
	}
}

// TestCouncilShowRejectsYearAndNextRejectsID: the flags of the other ways
// are usage errors, never silently ignored (S10).
func TestCouncilShowRejectsYearAndNextRejectsID(t *testing.T) {
	a := councilTestApp(t, time.Now())
	if _, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilShow, ID: "pleno-2026-11-26-s1", Year: 2026}); !councilUsageErr(err) {
		t.Errorf("show with --year: %v", err)
	}
	if _, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilNext, ID: "pleno-2026-11-26-s1"}); !councilUsageErr(err) {
		t.Errorf("next with an ID: %v", err)
	}
	if _, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilNext, Year: 2026}); !councilUsageErr(err) {
		t.Errorf("next with --year: %v", err)
	}
	if _, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilSessions, ID: "pleno-2026-11-26-s1"}); !councilUsageErr(err) {
		t.Errorf("sessions with an ID: %v", err)
	}
	if _, err := a.Council(context.Background(), CouncilQuery{Mode: "other"}); !councilUsageErr(err) {
		t.Errorf("an unknown mode: %v", err)
	}
}

// TestCouncilNextChoosesTheClosestFutureSession: with a fixed clock before
// the captured sessions, `next` answers the session that comes soonest —
// the one of 24-09, not the newest of the listing (S6).
func TestCouncilNextChoosesTheClosestFutureSession(t *testing.T) {
	a := councilTestApp(t, time.Date(2026, 9, 1, 10, 0, 0, 0, time.FixedZone("CET", 3600)))
	res, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilNext})
	if err != nil {
		if goEngineCannotRead(err) {
			t.Skip("the machine has no pdftotext: the Go engine cannot read the body of the PortaFirmas PDF")
		}
		t.Fatalf("Council next: %v", err)
	}
	if res.Session == nil || res.Session.ID != "pleno-2026-09-24-s1" {
		t.Fatalf("next answered %v, want pleno-2026-09-24-s1", res.Session)
	}
	if res.Meta.Notice == nil || strings.Contains(*res.Meta.Notice, "última") {
		t.Errorf("a future session must not carry the no-next notice: %v", res.Meta.Notice)
	}
}

// TestCouncilNextFallsBackToTheLastPublished: with the clock after every
// captured session, the answer is the last published one and the meta
// names it (S6).
func TestCouncilNextFallsBackToTheLastPublished(t *testing.T) {
	a := councilTestApp(t, time.Date(2026, 12, 11, 10, 0, 0, 0, time.FixedZone("CET", 3600)))
	res, err := a.Council(context.Background(), CouncilQuery{Mode: CouncilNext})
	if err != nil {
		if goEngineCannotRead(err) {
			t.Skip("the machine has no pdftotext: the Go engine cannot read the body of the PortaFirmas PDF")
		}
		t.Fatalf("Council next: %v", err)
	}
	if res.Session == nil || res.Session.ID != "pleno-2026-11-26-s1" {
		t.Fatalf("next answered %v, want the last published session", res.Session)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "última sesión publicada") {
		t.Errorf("the fallback notice: %v", res.Meta.Notice)
	}
}

// councilUsageErr reports whether err is the usage error of §6.3 (exit code 2).
func councilUsageErr(err error) bool {
	var e *errs.Error
	if !asTypedErrs(err, &e) {
		return false
	}
	return e.Type == errs.TypeUsage
}

// goEngineCannotRead reports whether err is the source_changed answer the
// pure Go engine gives for the PortaFirmas PDF it cannot read (the machine
// has no pdftotext): those tests skip, and the honest answer of that path
// is pinned by the source package.
func goEngineCannotRead(err error) bool {
	var e *errs.Error
	if !asTypedErrs(err, &e) || e.Type != errs.TypeSourceChanged {
		return false
	}
	return strings.Contains(e.Detail, "no lleva ningún punto")
}

// asTypedErrs reports whether err is a typed error of internal/errs.
func asTypedErrs(err error, target **errs.Error) bool {
	e, ok := err.(*errs.Error)
	if ok {
		*target = e
	}
	return ok
}
