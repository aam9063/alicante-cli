package cli

// Tests of the `sports prices` and `sports refund` rows (DEP-04): the
// ordinance cited article by article and the refund rules of the two norms,
// served from the committed captures on loopback, with the goldens, the
// JSON contract against its schemas and the typed failures. The assertions
// hold with either pdftext engine (the norms degrade together with one).

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
)

// normaFixtureServer serves the two norm PDFs the way the portal serves them.
func normaFixtureServer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-norma", file))
			if err != nil {
				t.Fatalf("reading the committed capture %s: %v", file, err)
			}
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/sites/default/files/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf", serve("ordenanza-precios.pdf"))
	mux.HandleFunc("/sites/default/files/documentos/202201/reglamento-instal-deport-municip.pdf", serve("reglamento-uso.pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// withNormaFixtures points the source at the PDFs and fixes the clock.
func withNormaFixtures(t *testing.T) {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", normaFixtureServer(t))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := newApp
	fixed := time.Date(2026, 12, 16, 12, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestSportsPricesEndToEndServesTheOrdinance: the answer carries the norm
// with its BOP reference, its bonifications and its tariff blocks.
func TestSportsPricesEndToEndServesTheOrdinance(t *testing.T) {
	withNormaFixtures(t)
	stdout, stderr, code := runMain("sports", "prices", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var env struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			Norm struct {
				Title     string  `json:"title"`
				Published *string `json:"published"`
			} `json:"norm"`
			Bonifications []struct {
				Text         string `json:"text"`
				Percent      *int   `json:"percent"`
				RequiresTown bool   `json:"requires_empadronamiento"`
			} `json:"bonifications"`
			Tariff []struct {
				Heading string `json:"heading"`
				Text    string `json:"text"`
			} `json:"tariff"`
		} `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if env.SchemaVersion != "1" || len(env.Data) != 1 {
		t.Fatalf("envelope shape: version %q, items %d", env.SchemaVersion, len(env.Data))
	}
	it := env.Data[0]
	if !strings.Contains(it.Norm.Title, "ORDENANZA REGULADORA DEL PRECIO PÚBLICO") {
		t.Errorf("norm.title = %q", it.Norm.Title)
	}
	if it.Norm.Published == nil || !strings.Contains(*it.Norm.Published, "BOP nº 243") {
		t.Errorf("norm.published = %v, want the BOP reference the document writes", it.Norm.Published)
	}
	if len(it.Bonifications) < 3 || len(it.Tariff) < 5 {
		t.Errorf("bonifications %d, tariff %d: want the published ones", len(it.Bonifications), len(it.Tariff))
	}
	if env.Meta.Notice == nil || !strings.Contains(*env.Meta.Notice, "no se resume") {
		t.Errorf("meta.notice = %v, want the citation note", env.Meta.Notice)
	}
}

// TestSportsPricesResidentFiltersTheTownBonifications: --resident keeps only
// the bonifications that require empadronamiento.
func TestSportsPricesResidentFiltersTheTownBonifications(t *testing.T) {
	withNormaFixtures(t)
	stdout, stderr, code := runMain("sports", "prices", "--resident", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var env struct {
		Data []struct {
			Bonifications []struct {
				RequiresTown bool `json:"requires_empadronamiento"`
			} `json:"bonifications"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(env.Data[0].Bonifications) == 0 {
		t.Fatal("--resident answered no bonification")
	}
	for _, b := range env.Data[0].Bonifications {
		if !b.RequiresTown {
			t.Errorf("--resident answered a bonification without empadronamiento: %+v", b)
		}
	}
}

// TestSportsRefundEndToEndServesTheRules: the rules with their document,
// article and link, and the trámite of the refund as a handoff.
func TestSportsRefundEndToEndServesTheRules(t *testing.T) {
	withNormaFixtures(t)
	stdout, stderr, code := runMain("sports", "refund", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var env struct {
		Data []struct {
			Rules []struct {
				Document string `json:"document"`
				Article  string `json:"article"`
				Text     string `json:"text"`
				URL      string `json:"url"`
			} `json:"rules"`
			Tramite string `json:"tramite"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("stdout is not an envelope: %v", err)
	}
	if len(env.Data) != 1 {
		t.Fatalf("items = %d, want 1", len(env.Data))
	}
	it := env.Data[0]
	if len(it.Rules) < 3 {
		t.Errorf("rules = %d, want the refund and cancellation rules", len(it.Rules))
	}
	docs := map[string]bool{}
	for _, r := range it.Rules {
		docs[r.Document] = true
		if r.Article == "" || r.Text == "" || r.URL == "" {
			t.Errorf("rule without citation: %+v", r)
		}
	}
	if !docs["reglamento"] || !docs["ordenanza"] {
		t.Errorf("documents = %v, want both norms", docs)
	}
	if !strings.Contains(it.Tramite, "solicitud-devolucion-precios-publicos") {
		t.Errorf("tramite = %q, want the refund trámite as handoff", it.Tramite)
	}
}

// TestSportsPricesAndRefundOfflineFailWithExit6: --offline without cache is
// the typed source_unavailable answer.
func TestSportsPricesAndRefundOfflineFailWithExit6(t *testing.T) {
	withNormaFixtures(t)
	for _, args := range [][]string{{"sports", "prices", "--offline"}, {"sports", "refund", "--offline"}} {
		stdout, stderr, code := runMain(args...)
		if code != 6 {
			t.Errorf("%v: exit code %d, want 6 (source_unavailable), stderr %q", args, code, stderr)
		}
		if stdout != "" {
			t.Errorf("%v: a text-mode error left %q on stdout", args, stdout)
		}
	}
}

// TestSportsPricesAndRefundAliasesEqualRows: the Spanish routes print the
// same as the English rows.
func TestSportsPricesAndRefundAliasesEqualRows(t *testing.T) {
	withNormaFixtures(t)
	for _, tc := range []struct{ row, alias []string }{
		{[]string{"sports", "prices"}, []string{"deportes", "precios"}},
		{[]string{"sports", "refund"}, []string{"deportes", "devoluciones"}},
	} {
		rowOut, rowErr, rowCode := runMain(tc.row...)
		aliasOut, aliasErr, aliasCode := runMain(tc.alias...)
		if rowCode != 0 || aliasCode != 0 {
			t.Fatalf("%v: codes %d/%d, stderr %q / %q", tc.row, rowCode, aliasCode, rowErr, aliasErr)
		}
		if rowOut != aliasOut {
			t.Errorf("%v: the alias prints something else", tc.row)
		}
	}
}

// TestSportsPricesTextIsReadable pins the readable render against its golden.
func TestSportsPricesTextIsReadable(t *testing.T) {
	withNormaFixtures(t)
	stdout, stderr, code := runMain("sports", "prices")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"ORDENANZA REGULADORA DEL PRECIO PÚBLICO", "Bonificaciones:", "Tarifas:"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("text output misses %q:\n%.400s", want, stdout)
		}
	}
}

// sampleSportsPrices builds a deterministic ordinance item for the goldens.
func sampleSportsPrices() app.SportsPricesResult {
	approved := "29 de octubre de 2015"
	published := "BOP nº 243, de 21 de diciembre de 2015"
	sha := "abc123"
	pct := 50
	it := app.SportsPricesItem{
		ID:     "ordenanza-precio-publico-instalaciones-deportivas",
		Source: "SRC-DEP-WEB",
		Norm: app.SportsPricesNorm{
			Title:     "ORDENANZA REGULADORA DEL PRECIO PÚBLICO POR UTILIZACIÓN DE INSTALACIONES DEPORTIVAS MUNICIPALES",
			Approved:  &approved,
			Published: &published,
			PageURL:   "https://www.alicante.es/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales",
			PDFURL:    "https://www.alicante.es/sites/default/files/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf",
			SHA256:    &sha,
		},
		Bonifications: []app.SportsBonification{
			{Text: "Tendrán una bonificación del 50 por 100 los usuarios, a título individual, de las instalaciones deportivas municipales en general, que estando empadronados en la ciudad de Alicante, acrediten alguna de las circunstancias siguientes: - Los menores de 26 años de edad.", Percent: &pct, RequiresTown: true},
		},
		Tariff: []app.SportsTariffBlock{
			{Heading: "I.- Piscinas Municipales cubiertas y descubiertas", Text: "Entrada libre Abono 10 usos 3,70 28,10"},
		},
	}
	notice := "Los precios y las bonificaciones se citan de la ordenanza del precio público vigente, artículo por artículo, tal como el documento los publica: no se resume ni se concluye elegibilidad. Las bonificaciones del 50 % de la ordenanza exigen estar empadronado en Alicante (o licencia federativa por club de la ciudad, donde el texto lo dice)."
	meta := outputMeta("SRC-DEP-WEB", "https://www.alicante.es/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales", sportsGoldenTime, notice)
	return app.SportsPricesResult{Item: it, Meta: meta}
}

// sampleSportsRefund builds a deterministic refund item for the goldens.
func sampleSportsRefund() app.SportsRefundResult {
	it := app.SportsRefundItem{
		ID:     "devolucion-precios-publicos-deportes",
		Source: "SRC-DEP-WEB",
		Ordenanza: app.SportsPricesNorm{
			Title:   "ORDENANZA REGULADORA DEL PRECIO PÚBLICO POR UTILIZACIÓN DE INSTALACIONES DEPORTIVAS MUNICIPALES",
			PageURL: "https://www.alicante.es/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales",
			PDFURL:  "https://www.alicante.es/sites/default/files/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf",
		},
		Reglamento: app.SportsPricesNorm{
			Title:   "REGLAMENTO DE USO DE LAS INSTALACIONES DEPORTIVAS MUNICIPALES",
			PageURL: "https://www.alicante.es/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante",
			PDFURL:  "https://www.alicante.es/sites/default/files/documentos/202201/reglamento-instal-deport-municip.pdf",
		},
		Rules: []app.SportsRefundRule{
			{Document: "reglamento", Article: "27", Text: "Cuando la anulación de la reserva se efectúe con una antelación inferior a la prevista, no procederá la devolución del importe abonado.", URL: "https://www.alicante.es/sites/default/files/documentos/202201/reglamento-instal-deport-municip.pdf"},
		},
		Tramite: "https://www.alicante.es/es/tramites/solicitud-devolucion-precios-publicos-baja-cursillos-o-actividades-concejalia-deportes",
	}
	notice := "Las reglas de baja, devolución y anulación se citan del reglamento de uso y de la ordenanza, con su artículo y su texto literal. El trámite de devolución lo presenta la persona en la sede (handoff): este programa no lo presenta ni la identifica."
	meta := outputMeta("SRC-DEP-WEB", "https://www.alicante.es/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante", sportsGoldenTime, notice)
	return app.SportsRefundResult{Item: it, Meta: meta}
}

func TestGoldenSportsPricesText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsPricesText(&buf, sampleSportsPrices()); err != nil {
		t.Fatalf("renderSportsPricesText: %v", err)
	}
	checkGolden(t, "sports-prices.txt", buf.String())
}

func TestGoldenSportsPricesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsPricesEnvelope(&buf, sampleSportsPrices()); err != nil {
		t.Fatalf("renderSportsPricesEnvelope: %v", err)
	}
	checkGolden(t, "sports-prices.json", buf.String())
}

func TestGoldenSportsPricesJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsPricesJSONL(&buf, sampleSportsPrices()); err != nil {
		t.Fatalf("renderSportsPricesJSONL: %v", err)
	}
	checkGolden(t, "sports-prices.jsonl", buf.String())
}

func TestGoldenSportsRefundText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsRefundText(&buf, sampleSportsRefund()); err != nil {
		t.Fatalf("renderSportsRefundText: %v", err)
	}
	checkGolden(t, "sports-refund.txt", buf.String())
}

func TestGoldenSportsRefundJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsRefundEnvelope(&buf, sampleSportsRefund()); err != nil {
		t.Fatalf("renderSportsRefundEnvelope: %v", err)
	}
	checkGolden(t, "sports-refund.json", buf.String())
}

func TestGoldenSportsRefundJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsRefundJSONL(&buf, sampleSportsRefund()); err != nil {
		t.Fatalf("renderSportsRefundJSONL: %v", err)
	}
	checkGolden(t, "sports-refund.jsonl", buf.String())
}

func TestSportsPricesValidatesAgainstItsSchema(t *testing.T) {
	validateItemsAgainstSchema(t, "sports-prices", func() ([]json.RawMessage, error) {
		var buf bytes.Buffer
		if err := renderSportsPricesEnvelope(&buf, sampleSportsPrices()); err != nil {
			return nil, err
		}
		return envelopeItems(buf.Bytes())
	})
}

func TestSportsRefundValidatesAgainstItsSchema(t *testing.T) {
	validateItemsAgainstSchema(t, "sports-refund", func() ([]json.RawMessage, error) {
		var buf bytes.Buffer
		if err := renderSportsRefundEnvelope(&buf, sampleSportsRefund()); err != nil {
			return nil, err
		}
		return envelopeItems(buf.Bytes())
	})
}
