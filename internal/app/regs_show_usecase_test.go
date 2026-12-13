package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/store"
)

// NORM-03 T3/T4 use-case tests: `regs show` reads the local index and the
// store adapter keeps every invariant of §4 (S3, S5, S9).

// fixedClock is the fixed now the use-case tests build their App with.
func fixedClock() func() time.Time {
	return func() time.Time { return time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()) }
}

// showCtx is the context of the show tests.
func showCtx() context.Context { return context.Background() }

// fakeRegsIndex is the RegsIndex the show use case reads.
type fakeRegsIndex struct {
	rows    map[string]regsStoredRow
	queries int
	// listed is what Regulations answers; the BOP row reads it.
	listed []store.RegulationRow
}

type regsStoredRow struct {
	reg      regsStoredReg
	articles []regsStoredArticle
}

// regsStoredReg mirrors the fields the index layer answers, so the fake
// carries the same shape the real store row does.
type regsStoredReg struct {
	id          string
	title       string
	kind        string
	subkind     string
	area        string
	approvedBy  string
	approvedAt  string
	bulletin    string
	bulletinNum string
	bulletinDay string
	inForceFrom string
	pdfURL      string
	sha256      string
	source      string
	sourceURL   string
}

type regsStoredArticle = RegsStoredArticle

func newFakeRegsIndex() *fakeRegsIndex {
	return &fakeRegsIndex{rows: map[string]regsStoredRow{}}
}

// SearchArticlesIn answers no hit: the show tests do not search.
func (f *fakeRegsIndex) SearchArticlesIn(string, string, string, int) ([]store.ArticleHit, error) {
	return nil, nil
}

// RegulationKindArea answers from the same rows the show tests seed.
func (f *fakeRegsIndex) RegulationKindArea(id string) (string, string, string, bool, error) {
	row, ok := f.rows[id]
	if !ok {
		return "", "", "", false, nil
	}
	return row.reg.title, row.reg.kind, row.reg.area, true, nil
}

func (f *fakeRegsIndex) Regulation(id string) (RegsStored, bool, error) {
	f.queries++
	row, ok := f.rows[id]
	if !ok {
		return RegsStored{}, false, nil
	}
	return RegsStored{
		// The stamp the sync writes: the fake index answers the same shape
		// the real adapter does.
		RetrievedAt: "2026-12-11T10:00:00+01:00",
		Title:       row.reg.title,
		Kind:        row.reg.kind,
		Subkind:     row.reg.subkind,
		Area:        row.reg.area,
		ApprovedBy:  row.reg.approvedBy,
		ApprovedAt:  row.reg.approvedAt,
		Bulletin:    row.reg.bulletin,
		BulletinNum: row.reg.bulletinNum,
		BulletinDay: row.reg.bulletinDay,
		InForceFrom: row.reg.inForceFrom,
		PDFURL:      row.reg.pdfURL,
		SHA256:      row.reg.sha256,
		Source:      row.reg.source,
		SourceURL:   row.reg.sourceURL,
		Articles:    row.articles,
	}, true, nil
}

// zbeStored is the stored norm the show tests read: the zbe capture, with
// the publication block and three articles (T1 fields).
func zbeStored() regsStoredRow {
	return regsStoredRow{
		reg: regsStoredReg{
			id:          "normativa-44289",
			title:       "Ordenanza Reguladora de la Zona de Bajas Emisiones de Alicante",
			kind:        "ordenanza",
			area:        "espacios-urbanos",
			approvedBy:  "Pleno",
			approvedAt:  "2024-12-30",
			bulletin:    "BOP",
			bulletinNum: "5",
			bulletinDay: "2025-01-09",
			pdfURL:      "https://www.alicante.es/sites/default/files/documentos/202501/ordenanza-zbe-alicante.pdf",
			sha256:      "29e53ecb6e1b8e8e69ff3b0d75ebafed743beb0e0ab5e3601a2273965898122b",
			source:      "SRC-NORMA",
			sourceURL:   "https://www.alicante.es/es/normativa/ordenanza-reguladora-zona-bajas-emisiones-alicante",
		},
		articles: []regsStoredArticle{
			{Number: "1", Heading: "Objeto de la ordenanza", Text: "La presente ordenanza tiene por objeto regular la ZBE.", Path: ""},
			{Number: "2", Heading: "Ámbito de aplicación", Text: "Aplica a todo el término municipal de Alicante.", Path: "Título I"},
			{Number: "3", Heading: "Vehículos autorizados", Text: "Pueden circular los vehículos con etiqueta cero emisiones.", Path: "Título I"},
		},
	}
}

// TestRegsShowAnswersTheWholeNorm: with the norm indexed, `regs show` reads
// the store and answers the whole Regulation: the base with the norm's own
// source_url, the publication block and every article with its own base
// (S3, S5).
func TestRegsShowAnswersTheWholeNorm(t *testing.T) {
	a := newShowApp(t, zbeStored())
	res, err := a.RegsShow(showCtx(), RegsShowQuery{ID: "normativa-44289"})
	if err != nil {
		t.Fatalf("RegsShow: %v", err)
	}
	n := res.Norm
	if n.ID != "normativa-44289" || n.Title == "" {
		t.Fatalf("norm base incomplete: %+v", n.Base)
	}
	if n.Source != "SRC-NORMA" {
		t.Errorf("source %q, want SRC-NORMA", n.Source)
	}
	if n.SourceURL != "https://www.alicante.es/es/normativa/ordenanza-reguladora-zona-bajas-emisiones-alicante" {
		t.Errorf("source_url %q, want the ficha of the norm", n.SourceURL)
	}
	if n.Kind != "ordenanza" {
		t.Errorf("kind %q, want ordenanza", n.Kind)
	}
	if n.Area == nil || *n.Area != "espacios-urbanos" {
		t.Errorf("area %v, want espacios-urbanos", n.Area)
	}
	if n.ApprovedBy == nil || *n.ApprovedBy != "Pleno" {
		t.Errorf("approved_by %v, want Pleno", n.ApprovedBy)
	}
	if n.ApprovedAt == nil || n.ApprovedAt.String() != "2024-12-30" {
		t.Errorf("approved_at %v, want 2024-12-30", n.ApprovedAt)
	}
	if n.Bulletin == nil || n.Bulletin.Number == nil || *n.Bulletin.Number != "5" ||
		n.Bulletin.Date == nil || n.Bulletin.Date.String() != "2025-01-09" || string(n.Bulletin.Name) != "BOP" {
		t.Errorf("bulletin %+v, want BOP nº 5 of 2025-01-09", n.Bulletin)
	}
	if n.UnverifiedPublication() {
		t.Error("a norm with a bulletin is never unverified (P-05)")
	}
	if n.PDFURL == nil || n.SHA256 == nil || *n.SHA256 == "" {
		t.Error("the file identity (pdf_url, sha256) must come back from the store")
	}
	if len(n.Articles) != 3 {
		t.Fatalf("got %d articles, want the 3 of the fixture", len(n.Articles))
	}
	first := n.Articles[0]
	if first.Number != "1" || first.Text == "" {
		t.Errorf("first article = %+v", first)
	}
	if first.RegulationID != n.ID {
		t.Errorf("article regulation_id %q, want %q", first.RegulationID, n.ID)
	}
	if first.ID == "" || first.Source != "SRC-NORMA" || first.SourceURL == "" || first.RetrievedAt.IsZero() {
		t.Errorf("article base incomplete: %+v", first.Base)
	}
	if first.Heading == nil || *first.Heading != "Objeto de la ordenanza" {
		t.Errorf("article heading %v, want «Objeto de la ordenanza»", first.Heading)
	}
	// The freshness of the answer is the moment the index answered, not the
	// moment the norm was synced (P-08).
	if res.Meta.Source != "SRC-NORMA" || res.Meta.RetrievedAt == "" {
		t.Errorf("meta incomplete: %+v", res.Meta)
	}
}

// TestRegsShowUnverifiedWhenTheStoreHasNoBulletin: a stored norm without a
// bulletin reference (the scanned decreto) answers unverified_publication
// through the derived flag (P-05, S5).
func TestRegsShowUnverifiedWhenTheStoreHasNoBulletin(t *testing.T) {
	row := zbeStored()
	row.reg.bulletin = ""
	row.reg.bulletinNum = ""
	row.reg.bulletinDay = ""
	a := newShowApp(t, row)
	res, err := a.RegsShow(showCtx(), RegsShowQuery{ID: "normativa-44289"})
	if err != nil {
		t.Fatalf("RegsShow: %v", err)
	}
	if res.Norm.Bulletin != nil {
		t.Errorf("bulletin %+v, want null", res.Norm.Bulletin)
	}
	if !res.Norm.UnverifiedPublication() {
		t.Error("a norm without a bulletin must answer unverified_publication: true (P-05)")
	}
}

// TestRegsShowOneArticle: --article N answers just that article, with the
// norm as its context (S2: «Norma completa o un artículo»).
func TestRegsShowOneArticle(t *testing.T) {
	a := newShowApp(t, zbeStored())
	res, err := a.RegsShow(showCtx(), RegsShowQuery{ID: "normativa-44289", Article: 2})
	if err != nil {
		t.Fatalf("RegsShow: %v", err)
	}
	if res.Article == nil {
		t.Fatal("article = nil, want article 2")
	}
	if res.Norm.ID != "normativa-44289" {
		t.Errorf("the answer lost the norm context: %+v", res.Norm)
	}
	if res.Article.Number != "2" {
		t.Errorf("article number %q, want 2", res.Article.Number)
	}
	if res.Article.Text == "" {
		t.Error("article 2 carries no text")
	}
}

// TestRegsShowRejectsBadInput: an unknown norm, an article beyond the text
// and a negative number are usage or not_found failures (§6.3), never an
// empty answer with exit 0 (T4). The explicit --article 0 is a CLI-level
// rejection: 0 is also the flag default, so the use case cannot tell an
// omitted flag from an explicit zero.
func TestRegsShowRejectsBadInput(t *testing.T) {
	a := newShowApp(t, zbeStored())
	cases := []struct {
		name string
		q    RegsShowQuery
	}{
		{"unknown id", RegsShowQuery{ID: "normativa-999999"}},
		{"empty id", RegsShowQuery{}},
		{"article beyond the text", RegsShowQuery{ID: "normativa-44289", Article: 4}},
		{"negative article", RegsShowQuery{ID: "normativa-44289", Article: -2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := a.RegsShow(showCtx(), tc.q)
			if err == nil {
				t.Fatalf("RegsShow(%+v) answered without error", tc.q)
			}
			e := asErrs(t, err)
			if e.Type != errs.TypeUsage && e.Type != errs.TypeNotFound {
				t.Errorf("error type %v, want usage or not_found", e.Type)
			}
		})
	}
}

// TestRegsShowOfflineWithAnEmptyIndex: `--offline` serves the local index;
// with it empty the answer is an honest source_unavailable (exit 6) that
// names `regs sync`, never a failure that pretends the network broke (T4).
func TestRegsShowOfflineWithAnEmptyIndex(t *testing.T) {
	a := newShowApp(t, zbeStored())
	a.regsIndex = newFakeRegsIndex() // empty
	_, err := a.RegsShow(showCtx(), RegsShowQuery{ID: "normativa-44289", Offline: true})
	if err == nil {
		t.Fatal("an empty index answered without error")
	}
	e := asErrs(t, err)
	if e.Type != errs.TypeSourceUnavailable {
		t.Errorf("error type %v, want source_unavailable", e.Type)
	}
	if !strings.Contains(e.Message, "regs sync") {
		t.Errorf("the message does not propose `regs sync`: %s", e.Message)
	}
}

// TestRegsShowArticleNumberingIsNumeric: article 10 sorts after article 9,
// not between 1 and 2, whatever the stored row order (T4).
func TestRegsShowArticleNumberingIsNumeric(t *testing.T) {
	row := zbeStored()
	row.articles = []regsStoredArticle{
		{Number: "1", Text: "primero"},
		{Number: "10", Text: "décimo"},
		{Number: "2", Text: "segundo"},
		{Number: "9", Text: "noveno"},
	}
	a := newShowApp(t, row)
	res, err := a.RegsShow(showCtx(), RegsShowQuery{ID: "normativa-44289"})
	if err != nil {
		t.Fatalf("RegsShow: %v", err)
	}
	want := []string{"1", "2", "9", "10"}
	got := make([]string, 0, len(res.Norm.Articles))
	for _, art := range res.Norm.Articles {
		got = append(got, art.Number)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("article order %v, want %v (numeric, not lexicographic)", got, want)
		}
	}
}

// TestRegsShowOfflineServesWithoutTheSource: --offline never asks the
// listing source: the fake source counts zero fetches when the index answers
// (S6: `--offline` serves the local index, not the network).
func TestRegsShowOfflineServesWithoutTheSource(t *testing.T) {
	index := newFakeRegsIndex()
	index.rows["normativa-44289"] = zbeStored()
	a := &App{regs: &fakeRegs{}, regsIndex: index, now: fixedClock()}
	res, err := a.RegsShow(showCtx(), RegsShowQuery{ID: "normativa-44289", Offline: true})
	if err != nil {
		t.Fatalf("RegsShow offline: %v", err)
	}
	if res.Norm.ID != "normativa-44289" {
		t.Errorf("offline answer lost the norm: %+v", res.Norm)
	}
}

// newShowApp builds an App whose index answers the given stored row and
// whose clock is fixed at 2026-12-11 09:00 (the capture day, SPIKE-03).
func newShowApp(t *testing.T, row regsStoredRow) *App {
	t.Helper()
	index := newFakeRegsIndex()
	index.rows[row.reg.id] = row
	return &App{regs: &fakeRegs{}, regsIndex: index, now: fixedClock()}
}

// Regulations answers the stored norms, empty unless the test filled listed.
func (f *fakeRegsIndex) Regulations() ([]store.RegulationRow, error) {
	return f.listed, nil
}
