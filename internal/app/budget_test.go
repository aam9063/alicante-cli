package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/source/transparencia"
)

// stubBudget is the source stub the use-case tests run against.
type stubBudget struct {
	answer transparencia.Budget
	err    error
	query  transparencia.Query
}

func (s *stubBudget) Fetch(_ context.Context, q transparencia.Query) (transparencia.Budget, error) {
	s.query = q
	if s.err != nil {
		return transparencia.Budget{}, s.err
	}
	return s.answer, nil
}

// sampleBudgetAnswer is the answer a 2025 query serves, in the shape the
// source returns: 37 exercise documents plus 10 modification documents,
// with the municipal summaries carrying their published chapters.
func sampleBudgetAnswer() transparencia.Budget {
	total := "347.291.019,24"
	approved := dateOf(2025, 4, 8)
	published := dateOf(2025, 4, 9)
	items := []transparencia.Document{
		{
			ID:   "budget-2025-presupuesto-general-del-ayuntamiento-de-alicante-2025-ingresos-resumen-por-capitulos",
			Kind: transparencia.KindPresupuesto, Year: 2025,
			Organism:   "Presupuesto General del Ayuntamiento de Alicante 2025",
			Title:      "Ingresos resumen por capítulos",
			URL:        "https://www.alicante.es/sites/default/files/documentos/202504/01-ingresos-resumen-capitulos_0.pdf",
			ApprovedOn: approved, PublishedOn: published,
			Currency: "EUR",
			Chapters: []transparencia.Chapter{
				{Side: transparencia.SideIngresos, Number: 1, Name: "IMPUESTOS DIRECTOS.", Amount: "133.176.863,60"},
				{Side: transparencia.SideIngresos, Number: 2, Name: "IMPUESTOS INDIRECTOS.", Amount: "17.098.576,80"},
			},
			Total: &total,
		},
		{
			ID:   "budget-2025-presupuesto-general-del-ayuntamiento-de-alicante-2025-liquidacion-ejercicio-anterior",
			Kind: transparencia.KindLiquidacion, Year: 2025,
			Organism:   "Presupuesto General del Ayuntamiento de Alicante 2025",
			Title:      "Liquidación ejercicio anterior",
			URL:        "https://www.alicante.es/sites/default/files/documentos/202504/06-liquidacion-ejercicio-anterior_0.pdf",
			ApprovedOn: approved, PublishedOn: published,
		},
	}
	for i := 0; i < 45; i++ {
		items = append(items, transparencia.Document{
			ID:    fmt.Sprintf("budget-2025-prueba-%02d", i),
			Kind:  transparencia.KindPresupuesto,
			Year:  2025,
			Title: "Documento de prueba",
			URL:   "https://www.alicante.es/documento.pdf",
		})
	}
	return transparencia.Budget{Year: 2025, Items: items}
}

// dateOf builds the model.Date the sample dates carry.
func dateOf(y, m, d int) *model.Date {
	date := model.NewDate(y, time.Month(m), d)
	return &date
}

// stampOf builds the page stamp the sample meta carries.
func stampOf(y, m, d int) *time.Time {
	stamp := time.Date(y, time.Month(m), d, 0, 0, 0, 0, model.Madrid())
	return &stamp
}

// TestBudgetServesWhatTheSourcePublishes: the items of the use case are the
// documents of the source, with the dates, currency and amounts it read from
// the pages and the PDFs — nothing added, nothing computed (S5, S6).
func TestBudgetServesWhatTheSourcePublishes(t *testing.T) {
	stub := &stubBudget{answer: sampleBudgetAnswer()}
	a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
	res, err := a.Budget(context.Background(), BudgetQuery{Year: 2025})
	if err != nil {
		t.Fatalf("Budget: %v", err)
	}
	if len(res.Items) != 47 {
		t.Fatalf("the answer carries %d items, want the 47 of the source", len(res.Items))
	}
	first := res.Items[0]
	if first.Kind != KindPresupuesto || first.Year != 2025 {
		t.Errorf("first item %+v", first)
	}
	if first.ApprovedOn == nil || *first.ApprovedOn != "2025-04-08" {
		t.Errorf("approved_on %v, want the date the page publishes", first.ApprovedOn)
	}
	if first.PublishedOn == nil || *first.PublishedOn != "2025-04-09" {
		t.Errorf("published_on %v, want the date the page publishes", first.PublishedOn)
	}
	if first.Currency == nil || *first.Currency != "EUR" {
		t.Errorf("currency %v, want EUR as the PDF states", first.Currency)
	}
	if len(first.Chapters) != 2 || first.Chapters[0].Amount != "133.176.863,60" {
		t.Errorf("chapters %+v, want the published amounts verbatim", first.Chapters)
	}
	if first.Total == nil || *first.Total != "347.291.019,24" {
		t.Errorf("total %v, want the published total", first.Total)
	}
	// The liquidation document carries no amounts: the portal publishes none
	// on it (S6).
	second := res.Items[1]
	if second.Kind != KindLiquidacion {
		t.Errorf("second kind %q, want liquidacion", second.Kind)
	}
	if second.Chapters != nil || second.Total != nil || second.Currency != nil {
		t.Errorf("the liquidation document carries amounts the portal does not publish on it: %+v", second)
	}
}

// TestBudgetUnpublishedYearIsEmpty: a year the source does not publish is an
// empty list with its meta, never an error (S5).
func TestBudgetUnpublishedYearIsEmpty(t *testing.T) {
	stub := &stubBudget{answer: transparencia.Budget{Year: 2027}}
	a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
	res, err := a.Budget(context.Background(), BudgetQuery{Year: 2027})
	if err != nil {
		t.Fatalf("Budget of an unpublished year: %v", err)
	}
	if len(res.Items) != 0 {
		t.Errorf("the answer carries %d items, want none", len(res.Items))
	}
	if res.Meta.Source != "SRC-TRANSP" {
		t.Errorf("meta source %q, want SRC-TRANSP", res.Meta.Source)
	}
	if res.Meta.SourceURL != "https://www.alicante.es/es/gobierno-abierto" {
		t.Errorf("meta source_url %q", res.Meta.SourceURL)
	}
	if res.Meta.Attribution != attribution {
		t.Errorf("meta attribution %q", res.Meta.Attribution)
	}
}

// TestBudgetGrepAndLimit: the query filters over the title in plain text and
// caps the answer (§5.2).
func TestBudgetGrepAndLimit(t *testing.T) {
	stub := &stubBudget{answer: sampleBudgetAnswer()}
	a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
	res, err := a.Budget(context.Background(), BudgetQuery{Year: 2025, Grep: "resumen"})
	if err != nil {
		t.Fatalf("Budget: %v", err)
	}
	if len(res.Items) != 1 {
		t.Fatalf("grep %q yields %d items, want the 1 summary of the sample", "resumen", len(res.Items))
	}
	res, err = a.Budget(context.Background(), BudgetQuery{Year: 2025, Limit: 3})
	if err != nil {
		t.Fatalf("Budget: %v", err)
	}
	if len(res.Items) != 3 {
		t.Errorf("limit 3 yields %d items, want 3", len(res.Items))
	}
}

// TestBudgetQueryFlags: the fetch flags of §5.2 reach the source.
func TestBudgetQueryFlags(t *testing.T) {
	stub := &stubBudget{answer: transparencia.Budget{Year: 2025}}
	a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
	if _, err := a.Budget(context.Background(), BudgetQuery{Year: 2025, Refresh: true}); err != nil {
		t.Fatalf("Budget: %v", err)
	}
	if !stub.query.Refresh {
		t.Error("--refresh did not reach the source")
	}
}

// TestBudgetNoticeWhenChaptersAreUnreadable: when the source could not read
// the chapter summaries on this machine, the answer still serves (the
// degradation rule: one part that cannot be read does not sink the answer)
// and the notice names what is missing and why, keeping the no-computation
// rule, the default-year note and the rest of the meta contract untouched.
func TestBudgetNoticeWhenChaptersAreUnreadable(t *testing.T) {
	answer := sampleBudgetAnswer()
	// The degraded answer of the source: the documents of the exercise
	// serve, the summaries stay links without amounts, and the reason rides
	// on ChapterNotes.
	answer.Items[0].Currency = ""
	answer.Items[0].Chapters = nil
	answer.Items[0].Total = nil
	answer.ChapterNotes = []string{
		"el PDF de ingresos del ejercicio 2025 declara su ejercicio y su total, pero el motor de extracción local (go) no separa sus filas de capítulo: no se sirve ningún importe",
	}
	stubs := []*stubBudget{{answer: answer}, {answer: answer}}
	queries := []BudgetQuery{{Year: 2025}, {}}
	for i, stub := range stubs {
		a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
		res, err := a.Budget(context.Background(), queries[i])
		if err != nil {
			t.Fatalf("Budget: %v", err)
		}
		if res.Meta.Notice == nil {
			t.Fatal("the answer carries no notice")
		}
		if !strings.Contains(*res.Meta.Notice, "No se han podido leer todos los importes por capítulo") {
			t.Errorf("the notice does not say the chapter amounts could not be read: %q", *res.Meta.Notice)
		}
		if !strings.Contains(*res.Meta.Notice, "motor de extracción local (go) no separa sus filas de capítulo") {
			t.Errorf("the notice does not carry the reason: %q", *res.Meta.Notice)
		}
		if !strings.Contains(res.Note, "motor de extracción local (go) no separa sus filas de capítulo") {
			t.Errorf("the readable note does not carry the reason: %q", res.Note)
		}
		if !strings.Contains(*res.Meta.Notice, "No se calcula nada") {
			t.Errorf("the degraded notice drops the no-computation rule: %q", *res.Meta.Notice)
		}
	}
	// With the year asked implicitly, the notice keeps the default-year note.
	a := New("0.0-test", WithBudgetSource(stubs[1]), WithClock(fixedClock()))
	res, err := a.Budget(context.Background(), BudgetQuery{})
	if err != nil {
		t.Fatalf("Budget: %v", err)
	}
	if !strings.Contains(*res.Meta.Notice, "más reciente que el portal publica") {
		t.Errorf("the degraded default-year notice drops the exercise note: %q", *res.Meta.Notice)
	}
	// The document the source served without amounts stays without them: no
	// currency, no chapters, no total (nothing invented, S6).
	first := res.Items[0]
	if first.Currency != nil || first.Chapters != nil || first.Total != nil {
		t.Errorf("the degraded answer carries amounts it did not read: %+v", first)
	}
}

// TestBudgetNoticeOfAnExerciseWithoutAmounts: the note of the exercise goes
// into the notice, and an exercise that links no chapter summary never claims
// to serve amounts (TRIB-03).
func TestBudgetNoticeOfAnExerciseWithoutAmounts(t *testing.T) {
	stub := &stubBudget{answer: transparencia.Budget{
		Year:         2023,
		Items:        []transparencia.Document{{ID: "x", Kind: transparencia.KindPresupuesto, Year: 2023, Title: "Decreto", URL: "https://x"}},
		ExerciseNote: "El portal publica el ejercicio 2023 como prórroga.",
	}}
	res, err := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock())).Budget(context.Background(), BudgetQuery{Year: 2023})
	if err != nil {
		t.Fatalf("Budget: %v", err)
	}
	if res.Items[0].ApprovedOn != nil || res.Items[0].PublishedOn != nil || res.Items[0].Organism != "" {
		t.Errorf("the item carries what the portal does not publish: %+v", res.Items[0])
	}
	notice := *res.Meta.Notice
	if !strings.HasPrefix(notice, "El portal publica el ejercicio 2023 como prórroga. ") || !strings.Contains(notice, "la respuesta no lleva importes") {
		t.Errorf("notice = %q", notice)
	}
	if strings.Contains(notice, "son los que publican los PDF") {
		t.Errorf("the notice claims amounts the answer does not carry: %q", notice)
	}
}

// TestBudgetImplausibleYearIsUsage: --year 3000 is a usage error (§6.3,
// exit 2), never a served list.
func TestBudgetImplausibleYearIsUsage(t *testing.T) {
	stub := &stubBudget{}
	a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
	_, err := a.Budget(context.Background(), BudgetQuery{Year: 3000})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error = %v, want usage", err)
	}
}

// TestBudgetSourceErrorsPropagate: the typed failures of the source reach
// the caller unchanged, so §6.3 keeps their exit codes (5 and 7).
func TestBudgetSourceErrorsPropagate(t *testing.T) {
	down := &errs.Error{Type: errs.TypeUpstreamUnavailable, Message: "El Ayuntamiento no responde bien ahora mismo."}
	changed := &errs.Error{Type: errs.TypeSourceChanged, Message: "La web del Ayuntamiento ha cambiado."}
	for _, tc := range []struct {
		name string
		err  error
		want errs.Type
	}{
		{"source down", down, errs.TypeUpstreamUnavailable},
		{"source changed", changed, errs.TypeSourceChanged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &stubBudget{err: tc.err}
			a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
			_, err := a.Budget(context.Background(), BudgetQuery{Year: 2025})
			var e *errs.Error
			if !errors.As(err, &e) || e.Type != tc.want {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestBudgetMeta: the response meta of §6.1 carries the source, the portal
// attribution, the freshness and the no-computation notice (P-05, P-08, S6).
func TestBudgetMeta(t *testing.T) {
	stub := &stubBudget{answer: sampleBudgetAnswer()}
	a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
	res, err := a.Budget(context.Background(), BudgetQuery{})
	if err != nil {
		t.Fatalf("Budget: %v", err)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the answer carries no notice")
	}
	if !strings.Contains(*res.Meta.Notice, "No se calcula nada") {
		t.Errorf("the notice does not carry the no-computation rule: %q", *res.Meta.Notice)
	}
	// Without a year asked, the notice names the exercise served.
	if !strings.Contains(*res.Meta.Notice, "más reciente que el portal publica") {
		t.Errorf("the default-year notice is missing: %q", *res.Meta.Notice)
	}
}

// TestBudgetMetaPublishedAt: the «Última actualización» the exercise page
// publishes for itself travels in meta.published_at.
func TestBudgetMetaPublishedAt(t *testing.T) {
	updated := stampOf(2026, 2, 2)
	stub := &stubBudget{answer: transparencia.Budget{Year: 2025, UpdatedAt: updated}}
	a := New("0.0-test", WithBudgetSource(stub), WithClock(fixedClock()))
	res, err := a.Budget(context.Background(), BudgetQuery{Year: 2025})
	if err != nil {
		t.Fatalf("Budget: %v", err)
	}
	if res.Meta.PublishedAt == nil || !strings.HasPrefix(*res.Meta.PublishedAt, "2026-02-02") {
		t.Errorf("published_at %v, want the page stamp", res.Meta.PublishedAt)
	}
	if res.Meta.License != nil {
		t.Errorf("license %v, want null (the row carries no explicit license)", res.Meta.License)
	}
}
