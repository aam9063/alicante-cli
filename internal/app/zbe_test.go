package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/zbe"
	"github.com/aam9063/alicante-cli/internal/store"
)

// DIA-05 T3: el caso de uso `Zbe` sirve los pasajes de la FAQ (SRC-ZBE) y
// los artículos de la ordenanza desde el índice local de normativa
// (SRC-NORMA), con selección literal por --label y --resident, el handoff
// del alta y meta.notice. Nunca interpreta: cita (S2, S3).

// zbeStub is a fixed answer of the FAQ page, with the questions and texts
// of the committed capture, so the use case tests never touch the network.
type zbeStub struct {
	page zbe.Page
	err  error
	got  zbe.Query
}

func (s *zbeStub) Fetch(_ context.Context, q zbe.Query) (zbe.Page, error) {
	s.got = q
	if s.err != nil {
		return zbe.Page{}, s.err
	}
	return s.page, nil
}

// zbeCET builds a CET time without depending on the machine zone.
func zbeCET(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, time.FixedZone("CET", 3600))
}

// sampleZbePage mirrors the capture: five of the thirteen numbered questions
// the page publishes, verbatim, with its own update stamp (P-04).
func sampleZbePage() zbe.Page {
	updated := zbeCET(2026, time.July, 27)
	return zbe.Page{
		Title: "Preguntas Frecuentes (FAQ) sobre la Zona de Bajas Emisiones (ZBE) de Alicante",
		FAQs: []zbe.FAQ{
			{
				Number:   1,
				Question: "¿Qué es la Zona de Bajas Emisiones (ZBE) de Alicante?",
				Answer:   "La ZBE de Alicante #AlicanTeCuida es una iniciativa para mejorar la calidad del aire reduciendo la contaminación.",
			},
			{
				Number:   3,
				Question: "¿Qué vehículos se verán afectados por la ZBE de Alicante?",
				Answer:   "Inicialmente, salvo las restricciones de acceso vigentes en el casco antiguo, no habrá restricciones de acceso para ningún vehículo en base a la etiqueta ambiental. Todos los vehículos podrán circular libremente sin enfrentarse a restricciones o sanciones en esta fase de la ZBE.",
			},
			{
				Number:   5,
				Question: "¿Qué debo hacer si soy residente en la ZBE y mi vehículo no tiene etiqueta ambiental?",
				Answer:   "Cuando existan restricciones de acceso a algun anillo de la ZBE, como residente en el interior de la ZBE, no necesitará realizar ningún trámite adicional para su vehículo, ya que no habrá restricciones de acceso para vehículos de personas residentes empadronados en el ámbito de la ZBE.",
			},
			{
				Number:   12,
				Question: "¿Como puedo conocer el distintivo ambiental de mi vehículo?",
				Answer:   "Consultando las Webs de la Dirección General de Tráfico y del Ayuntamiento de Alicante se puede conocer el distintivo ambiental de un vehículo.",
				Links:    []string{"https://www.dgt.es/mi-vehiculo/distintivo-ambiental/"},
			},
			{
				Number:   13,
				Question: "¿Podré acceder con mi vehículo al centro?",
				Answer:   "Todos los vehículos con distintivo ambiental B, C, ECO y CERO de la DGT tendrán libertad de circulación en la ZBE como por todo el término municipal de Alicante.",
			},
		},
		UpdatedAt:   &updated,
		RetrievedAt: zbeCET(2026, time.December, 13),
	}
}

// newZbeStubApp builds an App whose zbe source is the stub and whose norm
// index is the fake one, with a fixed clock so the freshness age is
// observable. The fake index is the one the `regs show` tests seed
// (regs_show_usecase_test.go): same shape, same invariants. A nil index
// injects an empty fake one: Zbe would otherwise resolve the data path of
// the machine and open the real local database of the owner (DEUDA-01 T1:
// observed moving the mtime of alicante.db-shm), so the tests never leave
// the composition decide the store.
func newZbeStubApp(t *testing.T, s *zbeStub, index *fakeRegsIndex) *App {
	t.Helper()
	a := &App{zbe: s, now: fixedClock()}
	if index == nil {
		index = newFakeRegsIndex()
	}
	a.regsIndex = index
	return a
}

// zbeOrdinanceListed is the store row the fake index lists: the ZBE
// ordenanza with the publication block of the capture.
func zbeOrdinanceListed() []store.RegulationRow {
	return []store.RegulationRow{
		{
			ID:             "normativa-44289",
			Title:          "Ordenanza Reguladora de la Zona de Bajas Emisiones de Alicante",
			Kind:           "ordenanza",
			Area:           "espacios-urbanos",
			ApprovedBy:     "Pleno",
			ApprovedAt:     "2024-12-30",
			BulletinName:   "BOP",
			BulletinNumber: "5",
			BulletinDate:   "2025-01-09",
			Source:         "SRC-NORMA",
			SourceURL:      "https://www.alicante.es/es/normativa/ordenanza-reguladora-zona-bajas-emisiones-alicante",
		},
	}
}

// TestZbeServesFAQPassagesHandoffAndMeta: the use case hands over the
// published questions verbatim with their reference (P-04), the alta
// handoff, and the meta block with source, freshness and notice (P-05,
// P-08).
func TestZbeServesFAQPassagesHandoffAndMeta(t *testing.T) {
	s := &zbeStub{page: sampleZbePage()}
	a := newZbeStubApp(t, s, nil)

	res, err := a.Zbe(context.Background(), ZbeQuery{})
	if err != nil {
		t.Fatalf("Zbe: %v", err)
	}
	if len(res.Passages) != 5 {
		t.Fatalf("got %d passages, want the 5 questions of the stub page", len(res.Passages))
	}
	first := res.Passages[0]
	if first.Kind != "faq" {
		t.Errorf("first passage kind %q, want faq", first.Kind)
	}
	if first.Reference != "Pregunta 1" {
		t.Errorf("first reference %q, want the number the page writes", first.Reference)
	}
	if first.Heading != "¿Qué es la Zona de Bajas Emisiones (ZBE) de Alicante?" {
		t.Errorf("first heading %q, want the published question verbatim", first.Heading)
	}
	if !strings.Contains(first.Text, "iniciativa para mejorar la calidad del aire") {
		t.Errorf("first text %q is not the published answer verbatim", first.Text)
	}
	if first.Source != zbe.SourceID || first.SourceURL != zbe.PageURL {
		t.Errorf("passage carries source %q / %q, want the page identity", first.Source, first.SourceURL)
	}
	if !first.RetrievedAt.Equal(zbeCET(2026, time.December, 13)) {
		t.Errorf("passage retrieved_at %v, want the fetch moment", first.RetrievedAt)
	}
	fourth := res.Passages[3]
	if len(fourth.Links) != 1 || fourth.Links[0] != "https://www.dgt.es/mi-vehiculo/distintivo-ambiental/" {
		t.Errorf("question 12 links %v, want the published one", fourth.Links)
	}

	// The handoff is served with the channels the page publishes, and no
	// request is ever sent (S5, P-03).
	if !res.Handoff.Required {
		t.Error("the alta handoff must be required: the request is the person's")
	}
	if res.Handoff.Level != output.LevelHigh {
		t.Errorf("handoff level %q, want high", res.Handoff.Level)
	}
	if len(res.Handoff.Methods) != 2 || res.Handoff.Methods[0] != "web" || res.Handoff.Methods[1] != "in-person" {
		t.Errorf("handoff methods %v, want web and in-person", res.Handoff.Methods)
	}
	if res.Handoff.URL != zbe.PageURL {
		t.Errorf("handoff url %q, want the FAQ page (no platform URL is invented, P-04)", res.Handoff.URL)
	}
	if !strings.Contains(res.Handoff.Instructions, "Plaza del Ayuntamiento, nº 5, 1º piso") {
		t.Errorf("handoff instructions %q do not name the OAC the page publishes", res.Handoff.Instructions)
	}
	if !strings.Contains(res.Handoff.Instructions, "este programa no envía nada") {
		t.Errorf("handoff instructions %q do not say the program sends nothing (P-03)", res.Handoff.Instructions)
	}

	// The meta names the page, the freshness and the standing notice (P-05,
	// P-08).
	if res.Meta.Source != "SRC-ZBE" || res.Meta.SourceURL != zbe.PageURL {
		t.Errorf("meta source %q / %q, want the page identity", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.RetrievedAt != zbeCET(2026, time.December, 13).Format(time.RFC3339) {
		t.Errorf("meta retrieved_at %q, want the fetch moment", res.Meta.RetrievedAt)
	}
	if res.Meta.PublishedAt == nil || *res.Meta.PublishedAt != zbeCET(2026, time.July, 27).Format(time.RFC3339) {
		t.Errorf("meta published_at %v, want the stamp the page publishes for itself", res.Meta.PublishedAt)
	}
	if res.Meta.Attribution != attribution {
		t.Errorf("meta attribution %q, want %q", res.Meta.Attribution, attribution)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the notice is part of the answer")
	}
	if !strings.Contains(*res.Meta.Notice, "no decide el acceso") {
		t.Errorf("notice %q does not say this program does not decide (S2, S3)", *res.Meta.Notice)
	}
	if !strings.Contains(*res.Meta.Notice, "plataforma de control") {
		t.Errorf("notice %q does not say what the page does not publish", *res.Meta.Notice)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 0 {
		t.Errorf("age %v, want the clamped age of the fixed clock (the capture is later than the clock)", res.Meta.AgeSeconds)
	}
	// The fetch carried the cache policy of the query (§5.2).
	if s.got.Refresh || s.got.Offline {
		t.Errorf("the fetch got refresh=%v offline=%v, want the query flags", s.got.Refresh, s.got.Offline)
	}
}

// TestZbeRejectsUnknownLabel: anything outside the six accepted values is a
// usage error (§5.2), with the message that names them.
func TestZbeRejectsUnknownLabel(t *testing.T) {
	s := &zbeStub{page: sampleZbePage()}
	a := newZbeStubApp(t, s, nil)

	_, err := a.Zbe(context.Background(), ZbeQuery{Label: "A"})
	if err == nil {
		t.Fatal("label A is not one of the accepted values and must fail")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("the failure is not typed: %v", err)
	}
	if e.Type != errs.TypeUsage {
		t.Errorf("error type %q, want usage", e.Type)
	}
	if got := errs.ExitCode(e.Type); got != 2 {
		t.Errorf("exit code %d, want 2", got)
	}
	for _, value := range []string{"0", "ECO", "C", "B", "none"} {
		if !strings.Contains(e.Message, value) {
			t.Errorf("message %q does not name the accepted value %q", e.Message, value)
		}
	}
}

// TestZbeLabelSelectsLiteralPassages: --label keeps the passages whose
// published text mentions the asked label, literally (DIA-05 S1), plus the
// one that publishes the access restriction of the Casco Antiguo, which names
// no label and applies to all of them; with no flag every passage passes.
func TestZbeLabelSelectsLiteralPassages(t *testing.T) {
	cases := []struct {
		name  string
		label string
		want  []string
	}{
		{name: "sin filtro", label: "", want: []string{"Pregunta 1", "Pregunta 3", "Pregunta 5", "Pregunta 12", "Pregunta 13"}},
		{name: "cero", label: "0", want: []string{"Pregunta 3", "Pregunta 13"}},
		{name: "eco", label: "eco", want: []string{"Pregunta 3", "Pregunta 13"}},
		{name: "C", label: "C", want: []string{"Pregunta 3", "Pregunta 13"}},
		{name: "B", label: "B", want: []string{"Pregunta 3", "Pregunta 13"}},
		{name: "sin etiqueta", label: "NONE", want: []string{"Pregunta 3", "Pregunta 5"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &zbeStub{page: sampleZbePage()}
			a := newZbeStubApp(t, s, nil)
			res, err := a.Zbe(context.Background(), ZbeQuery{Label: tc.label})
			if err != nil {
				t.Fatalf("Zbe: %v", err)
			}
			got := make([]string, 0, len(res.Passages))
			for _, p := range res.Passages {
				got = append(got, p.Reference)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("label %q served %v, want %v", tc.label, got, tc.want)
			}
			for i, want := range tc.want {
				if got[i] != want {
					t.Fatalf("label %q served %v, want %v", tc.label, got, tc.want)
				}
			}
		})
	}
}

// TestZbeLabelNoticeNamesTheAddedRestriction: the notice says that the Casco
// Antiguo passage was added, only when it was, and the other filters still
// apply over it.
func TestZbeLabelNoticeNamesTheAddedRestriction(t *testing.T) {
	const added = "restricción de acceso al casco antiguo"
	for _, tc := range []struct {
		name  string
		query ZbeQuery
		want  bool
	}{
		{"label", ZbeQuery{Label: "B"}, true},
		{"no label", ZbeQuery{}, false},
		{"grep drops it", ZbeQuery{Label: "B", Grep: "libertad de circulación"}, false},
		{"limit cuts it", ZbeQuery{Label: "B", Limit: 1}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newZbeStubApp(t, &zbeStub{page: sampleZbePage()}, nil)
			res, err := a.Zbe(context.Background(), tc.query)
			if err != nil {
				t.Fatalf("Zbe: %v", err)
			}
			if got := strings.Contains(*res.Meta.Notice, added); got != tc.want {
				t.Errorf("notice names the added passage = %v, want %v: %s", got, tc.want, *res.Meta.Notice)
			}
		})
	}
}

// TestZbeResidentSelectsResidentPassages: --resident keeps the passages the
// published text of which mentions the resident condition, literally.
func TestZbeResidentSelectsResidentPassages(t *testing.T) {
	s := &zbeStub{page: sampleZbePage()}
	a := newZbeStubApp(t, s, nil)

	res, err := a.Zbe(context.Background(), ZbeQuery{Resident: true})
	if err != nil {
		t.Fatalf("Zbe: %v", err)
	}
	if len(res.Passages) != 1 {
		t.Fatalf("--resident served %d passages, want the resident question only", len(res.Passages))
	}
	if res.Passages[0].Reference != "Pregunta 5" {
		t.Errorf("--resident served %q, want Pregunta 5", res.Passages[0].Reference)
	}
}

// TestZbeServesArticlesFromTheLocalIndex: the articles come from the norm
// index `regs show` reads, with the reference that carries the stored
// publication data (BOP nº 5, 9-1-2025), never a hardcoded date (P-04).
func TestZbeServesArticlesFromTheLocalIndex(t *testing.T) {
	s := &zbeStub{page: sampleZbePage()}
	index := newFakeRegsIndex()
	index.rows["normativa-44289"] = zbeStored()
	index.listed = zbeOrdinanceListed()
	a := newZbeStubApp(t, s, index)

	res, err := a.Zbe(context.Background(), ZbeQuery{})
	if err != nil {
		t.Fatalf("Zbe: %v", err)
	}
	var articles []ZbePassage
	for _, p := range res.Passages {
		if p.Kind == "article" {
			articles = append(articles, p)
		}
	}
	if len(articles) != 3 {
		t.Fatalf("got %d article passages, want the 3 stored articles", len(articles))
	}
	first := articles[0]
	if first.Reference != "Artículo 1 · Ordenanza Reguladora de la Zona de Bajas Emisiones de Alicante, BOP nº 5 de 9-1-2025" {
		t.Errorf("article reference %q, want the stored title and BOP data", first.Reference)
	}
	if first.Heading != "Objeto de la ordenanza" {
		t.Errorf("article heading %q, want the stored rubric", first.Heading)
	}
	if !strings.Contains(first.Text, "regular la ZBE") {
		t.Errorf("article text %q is not the stored text verbatim", first.Text)
	}
	if first.Source != "SRC-NORMA" {
		t.Errorf("article source %q, want SRC-NORMA", first.Source)
	}
	if first.SourceURL != "https://www.alicante.es/es/normativa/ordenanza-reguladora-zona-bajas-emisiones-alicante" {
		t.Errorf("article source_url %q, want the ficha of the norm", first.SourceURL)
	}
	if !first.RetrievedAt.Equal(time.Date(2026, 12, 11, 10, 0, 0, 0, time.FixedZone("CET", 3600))) {
		t.Errorf("article retrieved_at %v, want the stamp the sync wrote", first.RetrievedAt)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "Ordenanza: Ordenanza Reguladora de la Zona de Bajas Emisiones de Alicante (Pleno de 30-12-2024, BOP nº 5 de 9-1-2025)") {
		t.Errorf("notice %v does not carry the stored identity of the ordenanza", res.Meta.Notice)
	}
}

// TestZbeServesFAQWhenOrdinanceMissing: when the index is empty the FAQ is
// served anyway and the notice says the `regs sync` cause; no article is
// ever invented (P-04).
func TestZbeServesFAQWhenOrdinanceMissing(t *testing.T) {
	s := &zbeStub{page: sampleZbePage()}
	index := newFakeRegsIndex()
	a := newZbeStubApp(t, s, index)

	res, err := a.Zbe(context.Background(), ZbeQuery{})
	if err != nil {
		t.Fatalf("Zbe with an empty index must not fail: %v", err)
	}
	for _, p := range res.Passages {
		if p.Kind == "article" {
			t.Fatalf("an empty index served an article passage %q", p.Reference)
		}
	}
	if len(res.Passages) != 5 {
		t.Fatalf("got %d passages, want the 5 FAQ questions", len(res.Passages))
	}
	if res.Meta.Notice == nil {
		t.Fatal("the notice must carry the cause")
	}
	if !strings.Contains(*res.Meta.Notice, "regs sync") {
		t.Errorf("notice %q does not say how to fill the index", *res.Meta.Notice)
	}
	if !strings.Contains(*res.Meta.Notice, "No se inventa ningún artículo") {
		t.Errorf("notice %q does not say no article is invented (P-04)", *res.Meta.Notice)
	}
}

// TestZbeGrepAndLimit: --grep filters by plain text over the reference, the
// heading and the text; --limit caps the passages and the notice says the
// cut (§5.2).
func TestZbeGrepAndLimit(t *testing.T) {
	s := &zbeStub{page: sampleZbePage()}
	a := newZbeStubApp(t, s, nil)

	res, err := a.Zbe(context.Background(), ZbeQuery{Grep: "distintivo"})
	if err != nil {
		t.Fatalf("Zbe: %v", err)
	}
	if len(res.Passages) != 2 || res.Passages[0].Reference != "Pregunta 12" || res.Passages[1].Reference != "Pregunta 13" {
		t.Fatalf("--grep distintivo served %v, want the two questions that publish the word", references(res.Passages))
	}

	res, err = a.Zbe(context.Background(), ZbeQuery{Limit: 1})
	if err != nil {
		t.Fatalf("Zbe: %v", err)
	}
	if len(res.Passages) != 1 {
		t.Fatalf("--limit 1 served %d passages, want 1", len(res.Passages))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "--limit 1") {
		t.Errorf("notice %v does not say the limit cut the list", res.Meta.Notice)
	}
}

// references lists the references of the served passages, for the failure
// messages.
func references(passages []ZbePassage) []string {
	out := make([]string, 0, len(passages))
	for _, p := range passages {
		out = append(out, p.Reference)
	}
	return out
}

// TestZbeLabelDoesNotMatchEnumeratorMarkers: the real ordenanza numbers its
// points «2.b)», «2.c)», and those markers are not DGT labels. --label C and
// --label B must not serve an article that mentions no label, because the
// notice would then claim a filter the text does not meet (JD-A-001).
func TestZbeLabelDoesNotMatchEnumeratorMarkers(t *testing.T) {
	stored := zbeStored()
	stored.articles = []regsStoredArticle{
		{Number: "3", Heading: "Competencia municipal", Text: "2.b) El texto refundido de la Ley sobre Tráfico, Circulación y Seguridad Vial. 2.c) Real Decreto 1052/2022, por el que se regulan las zonas de bajas emisiones."},
		{Number: "9", Heading: "Medidas de intervención", Text: "Los turismos autorizados con etiqueta B, C, ECO y CERO y las motocicletas con distintivo ambiental B, C, ECO y CERO."},
	}
	index := newFakeRegsIndex()
	index.rows["normativa-44289"] = stored
	index.listed = zbeOrdinanceListed()
	a := newZbeStubApp(t, &zbeStub{page: sampleZbePage()}, index)

	for _, label := range []string{"C", "B"} {
		res, err := a.Zbe(context.Background(), ZbeQuery{Label: label})
		if err != nil {
			t.Fatalf("Zbe --label %s: %v", label, err)
		}
		var articles []string
		for _, p := range res.Passages {
			if p.Kind == "article" {
				articles = append(articles, p.Reference)
			}
		}
		if len(articles) != 1 || !strings.HasPrefix(articles[0], "Artículo 9") {
			t.Errorf("--label %s served the article passages %v, want only Artículo 9 (the one that lists the labels)", label, articles)
		}
	}
}

// TestZbeStoredNormWithoutArticlesSaysSo: a stored norm whose PDF produced
// no numbered articles serves the FAQ and says in meta.notice that no
// article was served, instead of looking complete (JD-A-002, S8).
func TestZbeStoredNormWithoutArticlesSaysSo(t *testing.T) {
	stored := zbeStored()
	stored.articles = nil
	index := newFakeRegsIndex()
	index.rows["normativa-44289"] = stored
	index.listed = zbeOrdinanceListed()
	a := newZbeStubApp(t, &zbeStub{page: sampleZbePage()}, index)

	res, err := a.Zbe(context.Background(), ZbeQuery{})
	if err != nil {
		t.Fatalf("Zbe: %v", err)
	}
	for _, p := range res.Passages {
		if p.Kind == "article" {
			t.Fatalf("an article was served from a norm with no stored articles: %q", p.Reference)
		}
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no tiene ningún artículo indexado") {
		got := ""
		if res.Meta.Notice != nil {
			got = *res.Meta.Notice
		}
		t.Errorf("the notice does not say that no article was served: %q", got)
	}
}
