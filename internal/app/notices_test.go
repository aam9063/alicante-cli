package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/edictos"
)

// stubSource is a fixed answer of the edictos feed, with the facts of the
// committed capture, so the use case tests never touch the network.
type stubSource struct {
	feed edictos.Feed
	err  error
	got  edictos.Query
}

func (s *stubSource) Fetch(_ context.Context, q edictos.Query) (edictos.Feed, error) {
	s.got = q
	if s.err != nil {
		return edictos.Feed{}, s.err
	}
	return s.feed, nil
}

// madrid builds Madrid times without depending on the machine zone: it blends
// the calendar parts with the +0100 offset the feed publishes.
func madrid(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.FixedZone("CET", 3600))
}

// sampleNotices mirrors four facts of the committed capture.
func sampleNotices() []model.Notice {
	expediente := "A01-2026000023"
	base := func(id string) model.Base {
		return model.Base{
			ID:          id,
			Source:      edictos.SourceID,
			SourceURL:   edictos.FeedURL,
			RetrievedAt: madrid(2026, 12, 10),
		}
	}
	return []model.Notice{
		{
			Base:        base("guid-rectificacion"),
			Title:       "Anuncio de rectificación de error en el anuncio relativo a la convocatoria",
			Category:    model.CategoryMunicipal,
			PublishedAt: ptrTime(madrid(2026, 12, 10)),
			URL:         "https://sedeelectronica.alicante.es/documento_edicto.php?guid=rectificacion&externo=0",
			RawTitle:    "Anuncio de rectificación de error en el anuncio relativo a la convocatoria",
		},
		{
			Base:        base("guid-liquidaciones"),
			Title:       "Edicto de notificación colectiva de las liquidaciones tributarias periódicas",
			Category:    model.CategoryMunicipal,
			PublishedAt: ptrTime(madrid(2026, 12, 9)),
			URL:         "https://sedeelectronica.alicante.es/documento_edicto.php?guid=liquidaciones&externo=0",
			RawTitle:    "Edicto de notificación colectiva de las liquidaciones tributarias periódicas",
		},
		{
			Base:        base("guid-herencia"),
			Title:       "Edicto de formalización de inventario de la herencia testada",
			Category:    model.CategoryOtherBody,
			PublishedAt: ptrTime(madrid(2026, 12, 7)),
			URL:         "https://sedeelectronica.alicante.es/documento_edicto.php?guid=herencia&externo=1",
			RawTitle:    "Edicto de formalización de inventario de la herencia testada",
		},
		{
			Base:        base("guid-lavadero"),
			Title:       "Anuncio de solicitud de autorización para ejercer la actividad de lavadero de vehículos. Expte. A01-2026000023",
			Category:    model.CategoryMunicipal,
			PublishedAt: ptrTime(madrid(2026, 12, 7)),
			URL:         "https://sedeelectronica.alicante.es/documento_edicto.php?guid=lavadero&externo=0",
			Expediente:  &expediente,
			RawTitle:    "Anuncio de solicitud de autorización para ejercer la actividad de lavadero de vehículos. Expte. A01-2026000023",
		},
	}
}

func ptrTime(t time.Time) *time.Time { return &t }

// TestNoticesInProcessCacheServesSecondCallWithoutRefetch proves the cache
// TTL of the edictos feed is real inside one process: an App built the way
// MCP and the TUI build it (long lived) serves the second call from its
// in-process cache and does not touch the source again (P-06). The CLI
// process is fresh every invocation, so there the cache can never exist:
// that honesty lives in the CLI layer, not here.
func TestNoticesInProcessCacheServesSecondCallWithoutRefetch(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "edictos", "edictos.rss"))
		if err != nil {
			t.Errorf("reading the committed capture: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml; charset=iso-8859-1")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_EDICTOS", srv.URL)

	a := New("0.1.0", WithClock(func() time.Time { return time.Now() }))
	first, err := a.Notices(context.Background(), NoticesQuery{})
	if err != nil {
		t.Fatalf("first Notices: %v", err)
	}
	second, err := a.Notices(context.Background(), NoticesQuery{})
	if err != nil {
		t.Fatalf("second Notices: %v", err)
	}
	if hits != 1 {
		t.Errorf("the source was hit %d times, want 1: the second call within the TTL refetched", hits)
	}
	if len(second.Notices) != len(first.Notices) {
		t.Errorf("the cached answer carries %d notices, want %d", len(second.Notices), len(first.Notices))
	}
	if second.Meta.Stale {
		t.Error("a cached answer within the TTL must not be marked stale")
	}
}

// stubFeed builds a Feed whose channel header matches the capture.
func stubFeed(notes []model.Notice, stale bool) edictos.Feed {
	pub := madrid(2026, 12, 10)
	return edictos.Feed{
		Channel: edictos.Channel{
			Title:   "Sede Electrónica del Ayuntamiento de Alicante - Tablón de Anuncios y Edictos",
			PubDate: &pub,
		},
		Notices:     notes,
		RetrievedAt: madrid(2026, 12, 10),
		Stale:       stale,
	}
}

func newStubApp(t *testing.T, s *stubSource, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithEdictosSource(s),
	)
}

// TestNoticesReturnsAllWithMeta: the use case hands over the notices and the
// meta block with source, freshness and cache state (P-05, P-08).
func TestNoticesReturnsAllWithMeta(t *testing.T) {
	s := &stubSource{feed: stubFeed(sampleNotices(), false)}
	app := newStubApp(t, s, madrid(2026, 12, 10).Add(33*time.Second))

	res, err := app.Notices(context.Background(), NoticesQuery{})
	if err != nil {
		t.Fatalf("Notices: %v", err)
	}
	if len(res.Notices) != 4 {
		t.Fatalf("got %d notices, want 4", len(res.Notices))
	}
	if res.Meta.Source != edictos.SourceID {
		t.Errorf("meta source %q, want %q", res.Meta.Source, edictos.SourceID)
	}
	if res.Meta.SourceURL != edictos.FeedURL {
		t.Errorf("meta source_url %q, want %q", res.Meta.SourceURL, edictos.FeedURL)
	}
	if want := madrid(2026, 12, 10).Format(time.RFC3339); res.Meta.RetrievedAt != want {
		t.Errorf("meta retrieved_at %q, want %q", res.Meta.RetrievedAt, want)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 33 {
		t.Errorf("meta age %v, want 33", res.Meta.AgeSeconds)
	}
	if res.Meta.Stale {
		t.Error("meta stale must follow the feed freshness")
	}
	if res.Meta.PublishedAt == nil || *res.Meta.PublishedAt != madrid(2026, 12, 10).Format(time.RFC3339) {
		t.Errorf("meta published_at %v, want the channel pubDate", res.Meta.PublishedAt)
	}
	if res.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("meta attribution %q, want Ayuntamiento de Alicante (P-05)", res.Meta.Attribution)
	}
}

// TestNoticesStaleFollowsFeed: a feed served past its TTL marks the meta
// stale (P-08): an agent never shows old data as fresh.
func TestNoticesStaleFollowsFeed(t *testing.T) {
	s := &stubSource{feed: stubFeed(sampleNotices(), true)}
	app := newStubApp(t, s, madrid(2026, 12, 10))
	res, err := app.Notices(context.Background(), NoticesQuery{})
	if err != nil {
		t.Fatalf("Notices: %v", err)
	}
	if !res.Meta.Stale {
		t.Error("meta stale is false but the feed was stale")
	}
}

// TestNoticesPolicyFlagsReachTheSource: --refresh and --offline travel to the
// fetch layer (§5.2).
func TestNoticesPolicyFlagsReachTheSource(t *testing.T) {
	s := &stubSource{feed: stubFeed(sampleNotices(), false)}
	app := newStubApp(t, s, madrid(2026, 12, 10))
	if _, err := app.Notices(context.Background(), NoticesQuery{Refresh: true, Offline: true}); err != nil {
		t.Fatalf("Notices: %v", err)
	}
	if !s.got.Refresh || !s.got.Offline {
		t.Errorf("query %v did not carry --refresh and --offline", s.got)
	}
}

// TestNoticesCategoryFilters: --municipal and --others filter by category;
// asking for both is a usage error, exit code 2.
func TestNoticesCategoryFilters(t *testing.T) {
	s := &stubSource{feed: stubFeed(sampleNotices(), false)}
	app := newStubApp(t, s, madrid(2026, 12, 10))

	mun, err := app.Notices(context.Background(), NoticesQuery{Municipal: true})
	if err != nil {
		t.Fatalf("municipal: %v", err)
	}
	if len(mun.Notices) != 3 {
		t.Errorf("municipal filter got %d notices, want 3", len(mun.Notices))
	}
	oth, err := app.Notices(context.Background(), NoticesQuery{Others: true})
	if err != nil {
		t.Fatalf("others: %v", err)
	}
	if len(oth.Notices) != 1 || oth.Notices[0].Category != model.CategoryOtherBody {
		t.Errorf("others filter got %d notices, want the others-organism one", len(oth.Notices))
	}
	_, err = app.Notices(context.Background(), NoticesQuery{Municipal: true, Others: true})
	if !errors.As(err, new(*errs.Error)) {
		t.Fatalf("both filter flags: %v is not a typed error", err)
	}
	var e *errs.Error
	_ = errors.As(err, &e)
	if e.Type != errs.TypeUsage {
		t.Errorf("both filter flags type %q, want usage", e.Type)
	}
}

// TestNoticesDateWindow: --since and --until compare calendar days against the
// published date in its own zone; the boundary days are included. A notice
// with published_at null cannot be placed in any window, so it only appears
// when no window is asked (P-04: nothing is guessed in).
func TestNoticesDateWindow(t *testing.T) {
	notes := sampleNotices()
	undated := notes[0]
	undated.PublishedAt = nil
	s := &stubSource{feed: stubFeed(append(notes, undated), false)}
	app := newStubApp(t, s, madrid(2026, 12, 10))

	since, _ := model.ParseDate("2026-12-09")
	res, err := app.Notices(context.Background(), NoticesQuery{Since: &since})
	if err != nil {
		t.Fatalf("since: %v", err)
	}
	if len(res.Notices) != 2 {
		t.Fatalf("--since 2026-12-09 got %d notices, want 2 (the 9th and the 10th, the undated out)", len(res.Notices))
	}

	until, _ := model.ParseDate("2026-12-07")
	res, err = app.Notices(context.Background(), NoticesQuery{Until: &until})
	if err != nil {
		t.Fatalf("until: %v", err)
	}
	if len(res.Notices) != 2 {
		t.Fatalf("--until 2026-12-07 got %d notices, want 2 (the two of the 7th, the undated out)", len(res.Notices))
	}

	res, err = app.Notices(context.Background(), NoticesQuery{})
	if err != nil {
		t.Fatalf("no window: %v", err)
	}
	if len(res.Notices) != 5 {
		t.Fatalf("without a window got %d notices, want 5 (the undated included)", len(res.Notices))
	}
}

// TestNoticesGrepIsPlainText: --grep is a plain-text contains, not a regex
// (§5.2), insensitive to case.
func TestNoticesGrepIsPlainText(t *testing.T) {
	s := &stubSource{feed: stubFeed(sampleNotices(), false)}
	app := newStubApp(t, s, madrid(2026, 12, 10))

	res, err := app.Notices(context.Background(), NoticesQuery{Grep: "LIQUIDACIONES"})
	if err != nil {
		t.Fatalf("grep plain: %v", err)
	}
	if len(res.Notices) != 1 {
		t.Fatalf("grep %q got %d notices, want 1", "LIQUIDACIONES", len(res.Notices))
	}

	res, err = app.Notices(context.Background(), NoticesQuery{Grep: "l.*s"})
	if err != nil {
		t.Fatalf("grep regex-like: %v", err)
	}
	if len(res.Notices) != 0 {
		t.Errorf("grep %q behaved as a regex: got %d notices, want 0", "l.*s", len(res.Notices))
	}
}

// TestNoticesGrepNoHitsIsNotAnError: an empty result after filtering is a
// success with zero notices, never an error (§6.1).
func TestNoticesGrepNoHitsIsNotAnError(t *testing.T) {
	s := &stubSource{feed: stubFeed(sampleNotices(), false)}
	app := newStubApp(t, s, madrid(2026, 12, 10))
	res, err := app.Notices(context.Background(), NoticesQuery{Grep: "cero-coincidencias"})
	if err != nil {
		t.Fatalf("a --grep without hits must not fail: %v", err)
	}
	if len(res.Notices) != 0 {
		t.Errorf("got %d notices, want 0", len(res.Notices))
	}
}

// TestNoticesLimit: --limit caps the result after filtering; zero (the
// default) means no cap.
func TestNoticesLimit(t *testing.T) {
	s := &stubSource{feed: stubFeed(sampleNotices(), false)}
	app := newStubApp(t, s, madrid(2026, 12, 10))
	res, err := app.Notices(context.Background(), NoticesQuery{Limit: 2})
	if err != nil {
		t.Fatalf("limit: %v", err)
	}
	if len(res.Notices) != 2 {
		t.Fatalf("limit 2 got %d notices, want 2", len(res.Notices))
	}
	res, err = app.Notices(context.Background(), NoticesQuery{})
	if err != nil {
		t.Fatalf("no limit: %v", err)
	}
	if len(res.Notices) != 4 {
		t.Fatalf("no limit got %d notices, want 4", len(res.Notices))
	}
}

// TestEdictoOutputHoldsOnlyModelFieldsAndStoresNothing is the P-07 rule of
// ARRANQUE §3 as a test (T7): the JSON output of the use case carries exactly
// the fields the model declares (no bodies, no extracted text, nothing
// indexes the edicto), the model itself has no body field, and running the
// use case leaves the working directory with exactly the tree it found:
// nothing is persisted, byte for byte.
func TestEdictoOutputHoldsOnlyModelFieldsAndStoresNothing(t *testing.T) {
	s := &stubSource{feed: stubFeed(sampleNotices(), false)}
	a := newStubApp(t, s, madrid(2026, 12, 10))

	// The model has no field that could carry a body of the edicto, checked
	// by reflection over the whole struct including embedded fields.
	for _, name := range modelFieldNames(reflect.TypeOf(model.Notice{})) {
		lower := strings.ToLower(name)
		for _, forbidden := range []string{"body", "texto", "description", "content"} {
			if strings.Contains(lower, forbidden) {
				t.Errorf("model.Notice has a field %q that could carry the edicto body (P-07)", name)
			}
		}
	}

	// The run happens in a fresh empty directory, so anything the use case
	// wrote would show up in the tree.
	tmp := t.TempDir()
	t.Chdir(tmp)
	before := dirTree(t, ".")

	res, err := a.Notices(context.Background(), NoticesQuery{})
	if err != nil {
		t.Fatalf("Notices: %v", err)
	}

	// The rendering goes through the real envelope of §6.1, one envelope
	// per notice.
	want := []string{"category", "expediente", "id", "published_at", "raw_title", "retrieved_at", "source", "source_url", "title", "url"}
	for i, n := range res.Notices {
		b, err := json.Marshal(n)
		if err != nil {
			t.Fatalf("marshal notice: %v", err)
		}
		var buf bytes.Buffer
		if err := output.JSON(&buf, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			t.Fatalf("output.JSON: %v", err)
		}
		var envelope struct {
			Data []map[string]json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("envelope: %v", err)
		}
		if len(envelope.Data) != 1 {
			t.Fatalf("notice %d: the envelope carries %d items, want 1", i, len(envelope.Data))
		}
		item := envelope.Data[0]
		keys := make([]string, 0, len(item))
		for k := range item {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) != len(want) {
			t.Errorf("notice %d carries keys %v, want exactly %v (P-07)", i, keys, want)
			continue
		}
		for j, k := range keys {
			if k != want[j] {
				t.Errorf("notice %d carries key %q outside the model (P-07)", i, k)
			}
		}
		for _, forbidden := range []string{"description", "body", "texto"} {
			if bytes.Contains(buf.Bytes(), []byte("\""+forbidden)) {
				t.Errorf("notice %d output mentions %q: the edicto body leaked into the output (P-07)", i, forbidden)
			}
		}
	}

	// Nothing is persisted: a second run leaves the working directory with
	// exactly the same files it found, names, sizes and contents.
	if _, err := a.Notices(context.Background(), NoticesQuery{}); err != nil {
		t.Fatalf("second Notices: %v", err)
	}
	after := dirTree(t, ".")
	if fmt.Sprint(before) != fmt.Sprint(after) {
		t.Errorf("the use case wrote files: before %v, after %v (P-07)", before, after)
	}
	for path := range after {
		if _, existed := before[path]; !existed {
			t.Errorf("the use case created %s (P-07)", path)
		}
	}
}

// modelFieldNames walks a struct type collecting the name of every field,
// descending into embedded structs, so the P-07 check sees the whole shape.
func modelFieldNames(t reflect.Type) []string {
	var names []string
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.Anonymous && f.Type.Kind() == reflect.Struct {
				walk(f.Type)
				continue
			}
			names = append(names, f.Name)
		}
	}
	walk(t)
	return names
}

// dirTree snapshots a directory tree recursively: one entry per file with its
// size and the SHA-256 of its contents, so a persisted byte shows up.
func dirTree(t *testing.T, root string) map[string]string {
	t.Helper()
	tree := map[string]string{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		tree[filepath.ToSlash(path)] = fmt.Sprintf("%d:%x", info.Size(), sha256.Sum256(body))
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", root, err)
	}
	return tree
}
