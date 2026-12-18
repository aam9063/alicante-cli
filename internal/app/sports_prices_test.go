package app

// Tests of the `sports prices` and `sports refund` use cases (DEP-04) over
// the committed norms of testdata/dep-norma served on loopback.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// normaTestApp serves the two norm PDFs the way the portal serves them.
func normaTestApp(t *testing.T) *App {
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
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return New("test")
}

// TestSportsPricesCitesTheOrdinance: the ordinance with its BOP reference,
// the 50% bonifications and the tariff blocks; --resident keeps the ones
// that require empadronamiento; --activity narrows the tariff by text.
func TestSportsPricesCitesTheOrdinance(t *testing.T) {
	a := normaTestApp(t)
	res, err := a.SportsPrices(context.Background(), SportsPricesQuery{})
	if err != nil {
		t.Fatalf("SportsPrices: %v", err)
	}
	if !strings.Contains(res.Item.Norm.Title, "ORDENANZA REGULADORA DEL PRECIO PÚBLICO") {
		t.Errorf("title = %q", res.Item.Norm.Title)
	}
	if res.Item.Norm.Published == nil || !strings.Contains(*res.Item.Norm.Published, "BOP nº 243") {
		t.Errorf("published = %v, want BOP nº 243", res.Item.Norm.Published)
	}
	fifty, town := 0, 0
	for _, b := range res.Item.Bonifications {
		if b.Percent != nil && *b.Percent == 50 {
			fifty++
		}
		if b.RequiresTown {
			town++
		}
	}
	if fifty == 0 || town == 0 {
		t.Errorf("bonifications: 50%%=%d town=%d, want both", fifty, town)
	}
	if len(res.Item.Tariff) < 5 {
		t.Errorf("tariff blocks = %d", len(res.Item.Tariff))
	}
	resident, err := a.SportsPrices(context.Background(), SportsPricesQuery{Resident: true})
	if err != nil {
		t.Fatalf("SportsPrices(resident): %v", err)
	}
	if len(resident.Item.Bonifications) == 0 {
		t.Fatal("--resident answered nothing")
	}
	for _, b := range resident.Item.Bonifications {
		if !b.RequiresTown {
			t.Errorf("--resident answered %+v", b)
		}
	}
	piscina, err := a.SportsPrices(context.Background(), SportsPricesQuery{Activity: "piscina"})
	if err != nil {
		t.Fatalf("SportsPrices(piscina): %v", err)
	}
	if len(piscina.Item.Tariff) == 0 || len(piscina.Item.Tariff) >= len(res.Item.Tariff) && len(res.Item.Tariff) > 1 {
		t.Errorf("--activity piscina answered %d blocks of %d", len(piscina.Item.Tariff), len(res.Item.Tariff))
	}
}

// TestSportsRefundCitesBothNorms: the refund rules with their document and
// article, and the trámite as a handoff.
func TestSportsRefundCitesBothNorms(t *testing.T) {
	a := normaTestApp(t)
	res, err := a.SportsRefund(context.Background(), SportsRefundQuery{})
	if err != nil {
		t.Fatalf("SportsRefund: %v", err)
	}
	if len(res.Item.Rules) < 3 {
		t.Fatalf("rules = %d, want the refund and cancellation rules", len(res.Item.Rules))
	}
	docs := map[string]int{}
	for _, r := range res.Item.Rules {
		docs[r.Document]++
		if r.Article == "" || r.Text == "" || r.URL == "" {
			t.Errorf("rule without citation: %+v", r)
		}
	}
	if docs["reglamento"] == 0 || docs["ordenanza"] == 0 {
		t.Errorf("documents = %v, want both norms", docs)
	}
	if !strings.Contains(res.Item.Tramite, "solicitud-devolucion-precios-publicos") {
		t.Errorf("tramite = %q", res.Item.Tramite)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "handoff") {
		t.Errorf("meta.notice = %v, want the handoff note", res.Meta.Notice)
	}
}

// TestSportsPricesDegradesWithALink: a PDF that is not the ordinance (the
// engine reads text but not the layout) degrades with the notice and the
// link and serves no price, never a half-read answer.
func TestSportsPricesDegradesWithALink(t *testing.T) {
	mux := http.NewServeMux()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-norma", "reglamento-uso.pdf"))
	if err != nil {
		t.Fatalf("reading the capture: %v", err)
	}
	mux.HandleFunc("/sites/default/files/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", srv.URL)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := New("test")
	res, err := a.SportsPrices(context.Background(), SportsPricesQuery{})
	if err != nil {
		t.Fatalf("SportsPrices(degraded): %v", err)
	}
	if len(res.Item.Bonifications) != 0 || len(res.Item.Tariff) != 0 {
		t.Errorf("degraded answer served %d bonifications and %d blocks, want none", len(res.Item.Bonifications), len(res.Item.Tariff))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no decodifica") || !strings.Contains(*res.Meta.Notice, "ppinstadep.pdf") {
		t.Errorf("meta.notice = %v, want the degrade notice with the PDF link", res.Meta.Notice)
	}
}
