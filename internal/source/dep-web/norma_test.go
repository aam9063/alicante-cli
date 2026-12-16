package depweb

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/pdftext"
)

const (
	ordenanzaCapture  = "../../../testdata/dep-norma/ordenanza-precios.pdf"
	reglamentoCapture = "../../../testdata/dep-norma/reglamento-uso.pdf"
)

func normaText(t *testing.T, file string) string {
	t.Helper()
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("reading %s: %v", file, err)
	}
	ex, err := pdftext.Extract(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("extract %s: %v", file, err)
	}
	return ex.Text
}

// TestParsePricesNormServesTheOrdinance: the identity (BOP and dates as the
// document writes them), the bonifications with their percentage and the
// tariff blocks.
func TestParsePricesNormServesTheOrdinance(t *testing.T) {
	norm, err := parsePricesNorm(normaText(t, ordenanzaCapture))
	if err != nil {
		if err == errNormaLayout {
			t.Skip("the engine on this machine cannot read the ordinance layout (degrades with a link)")
		}
		t.Fatalf("parsePricesNorm: %v", err)
	}
	if !strings.Contains(norm.Identity.Title, "ORDENANZA REGULADORA DEL PRECIO PÚBLICO") {
		t.Errorf("title = %q", norm.Identity.Title)
	}
	if !strings.Contains(norm.Identity.Published, "BOP nº 243") || !strings.Contains(norm.Identity.Published, "21 de diciembre de 2015") {
		t.Errorf("published = %q, want BOP nº 243 de 21 de diciembre de 2015", norm.Identity.Published)
	}
	if norm.Identity.Approved == "" {
		t.Error("approved date is empty")
	}
	pcts := map[int]int{}
	town := 0
	for _, b := range norm.Bonifications {
		if b.Percent != nil {
			pcts[*b.Percent]++
		}
		if b.RequiresTown {
			town++
		}
	}
	if pcts[50] == 0 {
		t.Errorf("bonifications = %+v, want the 50%% ones", norm.Bonifications)
	}
	if town == 0 {
		t.Error("no bonification carries empadronamiento, the ordinance names it")
	}
	if len(norm.Tariff) < 5 {
		t.Errorf("tariff blocks = %d, want the roman-numeral blocks of the table", len(norm.Tariff))
	}
	for _, b := range norm.Tariff {
		if b.Heading == "" || b.Text == "" {
			t.Errorf("empty tariff block: %+v", b)
		}
	}
}

// TestParseRefundNormServesTheRules: the cancellation and refund rules of
// both norms, each with its document and article.
func TestParseRefundNormServesTheRules(t *testing.T) {
	norm, err := parseRefundNorm(normaText(t, ordenanzaCapture), normaText(t, reglamentoCapture))
	if err != nil {
		if err == errNormaLayout {
			t.Skip("the engine on this machine cannot read the norm layout (degrades with a link)")
		}
		t.Fatalf("parseRefundNorm: %v", err)
	}
	if len(norm.Rules) < 3 {
		t.Fatalf("rules = %d, want the refund and cancellation sentences", len(norm.Rules))
	}
	docs := map[string]int{}
	for _, r := range norm.Rules {
		docs[r.Document]++
		if r.Article == "" || r.Text == "" || r.URL == "" {
			t.Errorf("rule without citation: %+v", r)
		}
		if !refundTopic.MatchString(r.Text) {
			t.Errorf("rule does not talk about refund/cancellation: %q", r.Text)
		}
	}
	if docs["reglamento"] == 0 || docs["ordenanza"] == 0 {
		t.Errorf("documents = %v, want rules of both norms", docs)
	}
	if !strings.Contains(norm.Reglamento.Published, "BOP nº 244") {
		t.Errorf("reglamento BOP = %q, want BOP nº 244", norm.Reglamento.Published)
	}
}

// TestParseNormDegradesWithoutLayout: a text with no anchors of the
// capture is the layout sentinel, never half-read data.
func TestParseNormDegradesWithoutLayout(t *testing.T) {
	if _, err := parsePricesNorm("texto cualquiera sin ordenanza"); err != errNormaLayout {
		t.Errorf("parsePricesNorm(foreign text) = %v, want errNormaLayout", err)
	}
	if _, err := parseRefundNorm("texto cualquiera", "otro texto"); err != errNormaLayout {
		t.Errorf("parseRefundNorm(foreign text) = %v, want errNormaLayout", err)
	}
}

// TestParsePricesNormTariffStopsBeforeTheRefundSection: the tariff blocks
// never absorb the C) DEVOLUCIÓN DE PRECIOS PÚBLICOS section of the
// ordinance, which sits between the last block and ARTÍCULO 6º.
func TestParsePricesNormTariffStopsBeforeTheRefundSection(t *testing.T) {
	norm, err := parsePricesNorm(normaText(t, ordenanzaCapture))
	if err != nil {
		if err == errNormaLayout {
			t.Skip("the engine on this machine cannot read the ordinance layout")
		}
		t.Fatalf("parsePricesNorm: %v", err)
	}
	for _, b := range norm.Tariff {
		if strings.Contains(b.Text, "DEVOLUCIÓN DE PRECIOS PÚBLICOS") {
			t.Errorf("tariff block %q swallowed the refund section", b.Heading)
		}
	}
	for _, b := range norm.Bonifications {
		if !b.RequiresTown {
			t.Errorf("bonification of the A.1.1 block without empadronamiento: %q", b.Text)
		}
	}
	if norm.Identity.Approved != "29 de octubre de 2015" {
		t.Errorf("Approved = %q, want the initial Pleno date the document writes first (29 de octubre de 2015)", norm.Identity.Approved)
	}
}

// TestParseRefundNormKeepsTheArticleOfEachRuleAndTheOperativeLow: the
// inline cross-references never re-partition the articles and the «baja»
// of the sentences is the operative low, not «baja velocidad» or «baja
// afluencia».
func TestParseRefundNormKeepsTheArticleOfEachRuleAndTheOperativeLow(t *testing.T) {
	norm, err := parseRefundNorm(normaText(t, ordenanzaCapture), normaText(t, reglamentoCapture))
	if err != nil {
		if err == errNormaLayout {
			t.Skip("the engine on this machine cannot read the norm layout")
		}
		t.Fatalf("parseRefundNorm: %v", err)
	}
	for _, r := range norm.Rules {
		low := strings.ToLower(r.Text)
		if strings.Contains(low, "baja velocidad") || strings.Contains(low, "baja afluencia") {
			t.Errorf("rule %s/%s serves a non-refund «baja»: %q", r.Document, r.Article, r.Text)
		}
		if r.Document == "reglamento" && strings.Contains(low, "segunda residencia") {
			t.Errorf("rule attributed to %s is about residence: %q", r.Article, r.Text)
		}
	}
	found28, found19 := false, false
	for _, r := range norm.Rules {
		if r.Document != "reglamento" {
			continue
		}
		if strings.Contains(r.Text, "faltas de asistencia") {
			found28 = true
			if r.Article != "28" {
				t.Errorf("the rule about «faltas de asistencia» is attributed to article %s, want 28", r.Article)
			}
		}
		if strings.Contains(r.Text, "prescripción médica") {
			found19 = true
			if r.Article != "19" {
				t.Errorf("the rule about «prescripción médica» is attributed to article %s, want 19", r.Article)
			}
		}
	}
	if !found28 || !found19 {
		t.Errorf("rules about the operative low: faltas=%v prescripcion=%v, want both", found28, found19)
	}
}
