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
	norm, err := parsePricesNorm(normaText(t, ordenanzaCapture), "")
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
	norm, err := parseRefundNorm(normaText(t, ordenanzaCapture), normaText(t, reglamentoCapture), "", "")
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
