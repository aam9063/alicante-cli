package promociones

// Tests of the curated list of promotions (VIV-03): every entry checked
// against the captured news pieces that back its evidences, through the
// parser of the package — the list is never trusted without evidence.
// One entry per physical promotion: a new state of a known promotion is
// a new evidence on its entry, in publication order, never a new entry.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
)

// TestCuratedCarriesOneEntryPerPromotion pins the shape of the list:
// one entry per physical promotion (four), each naming the slug of the
// evidence that carries its current state, with its capture in
// testdata/promociones/.
func TestCuratedCarriesOneEntryPerPromotion(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Curated {
		if seen[p.Slug] {
			t.Errorf("the curated list carries the slug %s twice", p.Slug)
		}
		seen[p.Slug] = true
		if NewsURLOf(p.Slug) == "" {
			t.Errorf("the curated entry %s names a slug with no capture path (testdata/promociones/README.md)", p.Slug)
		}
		if _, err := os.Stat(filepath.Join("..", "..", "..", "testdata", "promociones", p.Slug+".html")); err != nil {
			t.Errorf("the curated entry %s has no captured news piece in testdata/promociones/%s.html", p.Slug, p.Slug)
		}
	}
	if got := len(Curated); got != 4 {
		t.Errorf("the curated list carries %d entries, want 4 (one per physical promotion: El Portón is one entry with its two evidences)", got)
	}
}

// TestCuratedCapturesBackTheList: every captured news piece of
// testdata/promociones/ backs exactly one evidence of the list — a
// capture that no entry carries is a finding, never a silent drop.
func TestCuratedCapturesBackTheList(t *testing.T) {
	backed := map[string]bool{}
	for _, p := range Curated {
		for _, ev := range p.Evidence {
			slug := strings.TrimSuffix(ev.CaptureFile, ".html")
			if backed[slug] {
				t.Errorf("the capture %s backs two evidences: every capture backs exactly one evidence", slug)
			}
			backed[slug] = true
		}
	}
	for slug := range NewsPaths {
		if !backed[slug] {
			t.Errorf("the capture %s.html backs no evidence: a captured state must be served (as history or as the current state) or its capture removed with the owner's decision", slug)
		}
	}
}

// TestCuratedCarriesNameNeighbourhoodRegime: the identifying fields of
// every entry are the published ones, never empty.
func TestCuratedCarriesNameNeighbourhoodRegime(t *testing.T) {
	for _, p := range Curated {
		if p.Name == "" {
			t.Errorf("the curated entry %s carries no name", p.Slug)
		}
		if p.Neighbourhood == "" {
			t.Errorf("the curated entry %s carries no neighbourhood", p.Slug)
		}
		switch p.Regime {
		case model.RegimeAlquilerSocial, model.RegimeAlquilerAsequible, model.RegimeVentaVPP, model.RegimeAlquilerOpcionCompra, model.RegimeAyudaAlquiler:
		default:
			t.Errorf("the curated entry %s carries the regime %q, which is not one of the published tenures", p.Slug, p.Regime)
		}
	}
}

// TestCuratedEveryStateCarriesDateAndEvidenceURL is the hard rule of
// AGENTS.md §5.1 over the list itself: a curated entry without a
// status_date or at least one evidence with URL fails instead of being
// served (L4).
func TestCuratedEveryStateCarriesDateAndEvidenceURL(t *testing.T) {
	for _, p := range Curated {
		if p.StatusDate == "" {
			t.Errorf("the curated entry %s carries a state (%s) without its status_date: the hard rule of AGENTS §5.1 forbids serving it", p.Slug, p.Status)
		}
		if _, err := time.Parse("2006-01-02", p.StatusDate); err != nil {
			t.Errorf("the status_date of %s is not AAAA-MM-DD: %q", p.Slug, p.StatusDate)
		}
		if len(p.Evidence) == 0 {
			t.Errorf("the curated entry %s carries a state without evidence: the hard rule of AGENTS §5.1 forbids serving it", p.Slug)
		}
		for i, ev := range p.Evidence {
			if !strings.HasPrefix(ev.URL, "https://www.alicante.es/") {
				t.Errorf("the evidence %d of %s carries no portal URL: %q", i, p.Slug, ev.URL)
			}
			slug := strings.TrimSuffix(ev.CaptureFile, ".html")
			if NewsURLOf(slug) != "" && ev.URL != NewsURLOf(slug) {
				t.Errorf("the evidence %d of %s does not name the captured news piece of its capture %s (%s)", i, p.Slug, ev.CaptureFile, NewsURLOf(slug))
			}
			if _, err := os.Stat(filepath.Join("..", "..", "..", "testdata", "promociones", ev.CaptureFile)); err != nil {
				t.Errorf("the evidence %d of %s names the capture %s, which does not exist", i, p.Slug, ev.CaptureFile)
			}
			if ev.Sentence == "" {
				t.Errorf("the evidence %d of %s carries no published sentence: every state rests on the sentence the news publishes, verbatim", i, p.Slug)
			}
			if ev.Kind != model.EvidenceNoticia {
				t.Errorf("the evidence %d of %s is not a captured news piece (kind %s)", i, p.Slug, ev.Kind)
			}
			if _, err := time.Parse("2006-01-02", ev.Date); err != nil {
				t.Errorf("the date of the evidence %d of %s is not AAAA-MM-DD: %q", i, p.Slug, ev.Date)
			}
			if ev.Dateline != "" {
				if _, err := time.Parse("2006-01-02", ev.Dateline); err != nil {
					t.Errorf("the dateline of the evidence %d of %s is not AAAA-MM-DD: %q", i, p.Slug, ev.Dateline)
				}
			}
		}
	}
}

// TestCuratedEvidencesAreInPublicationOrderAndStateFromTheLatest: the
// evidences of an entry are ordered as they were published (oldest
// first), and the state the entry serves — its Status and its
// status_date — is the one the latest evidence states; the earlier ones
// are history (JD-A-001).
func TestCuratedEvidencesAreInPublicationOrderAndStateFromTheLatest(t *testing.T) {
	for _, p := range Curated {
		for i := 1; i < len(p.Evidence); i++ {
			if p.Evidence[i].Date < p.Evidence[i-1].Date {
				t.Errorf("the evidences of %s are out of publication order: %s (%s) comes after %s (%s)", p.Slug, p.Evidence[i].CaptureFile, p.Evidence[i].Date, p.Evidence[i-1].CaptureFile, p.Evidence[i-1].Date)
			}
		}
		latest := p.Evidence[len(p.Evidence)-1]
		if p.StatusDate != latest.Date {
			t.Errorf("the status_date of %s is %s, but its latest evidence publishes %s: the state served is the one the latest evidence states", p.Slug, p.StatusDate, latest.Date)
		}
	}
}

// TestCuratedElPortonIsOnePromotionWithTwoEvidences pins the unification
// of the review round (JD-A-001, JD-A-004): El Portón is ONE entry whose
// earlier evidence says the works finished and the selection began, and
// whose latest evidence says the first keys were handed over — the state
// served (entregada) rests on the later piece, the earlier one is
// history.
func TestCuratedElPortonIsOnePromotionWithTwoEvidences(t *testing.T) {
	var porton *Promotion
	for i := range Curated {
		if Curated[i].Slug == "porton-entrega" {
			porton = &Curated[i]
		}
	}
	if porton == nil {
		t.Fatal("the curated list carries no El Portón entry with the slug porton-entrega")
	}
	if porton.Name != "El Portón (15 viviendas de alquiler joven)" || porton.Neighbourhood != "Casco Antiguo" {
		t.Errorf("the El Portón entry carries (%q, %q), want (El Portón (15 viviendas de alquiler joven), Casco Antiguo)", porton.Name, porton.Neighbourhood)
	}
	if porton.Status != model.PromoEntregada || porton.StatusDate != "2026-04-01" {
		t.Errorf("the El Portón entry serves (%s, %s), want (entregada, 2026-04-01): the state comes from the latest evidence", porton.Status, porton.StatusDate)
	}
	if len(porton.Evidence) != 2 {
		t.Fatalf("the El Portón entry carries %d evidences, want 2 (the finished-works piece first, the handed-keys piece last)", len(porton.Evidence))
	}
	if porton.Evidence[0].CaptureFile != "porton-fin.html" || porton.Evidence[0].Date != "2025-12-15" {
		t.Errorf("the first evidence of El Portón is (%s, %s), want (porton-fin.html, 2025-12-15)", porton.Evidence[0].CaptureFile, porton.Evidence[0].Date)
	}
	if porton.Evidence[1].CaptureFile != "porton-entrega.html" || porton.Evidence[1].Date != "2026-04-01" {
		t.Errorf("the latest evidence of El Portón is (%s, %s), want (porton-entrega.html, 2026-04-01)", porton.Evidence[1].CaptureFile, porton.Evidence[1].Date)
	}
}

// TestCuratedStatusMatchesTheCapture: the published dates and the
// sentence of EVERY evidence of every entry are checked against its
// captured news piece, through the parser of the package — the machine
// date of the capture must be the date the evidence carries and the
// dateline the text writes must be the one the evidence carries (L5:
// the two dates are served as they are published, never one corrected
// by the other). Every evidence, not only the first (JD-A-009).
func TestCuratedStatusMatchesTheCapture(t *testing.T) {
	for _, p := range Curated {
		for i, ev := range p.Evidence {
			body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "promociones", ev.CaptureFile))
			if err != nil {
				t.Fatalf("reading the capture %s of %s: %v", ev.CaptureFile, p.Slug, err)
			}
			news, err := ParseNews(body)
			if err != nil {
				t.Fatalf("parsing the capture %s of %s: %v", ev.CaptureFile, p.Slug, err)
			}
			stamp, err := time.Parse(time.RFC3339, news.PublishedAt)
			if err != nil {
				t.Fatalf("the capture %s of %s carries an unreadable stamp: %v", ev.CaptureFile, p.Slug, err)
			}
			if day := stamp.Format("2006-01-02"); day != ev.Date {
				t.Errorf("the evidence %d of %s carries %s, but its captured news publishes %s (article:published_time): the list serves the dates the evidence publishes (L5), never one corrected by the other", i, p.Slug, ev.Date, day)
			}
			if news.Dateline != ev.Dateline {
				t.Errorf("the evidence %d of %s carries the dateline %q, but its captured news writes %q in its text: both dates are served as published (L5)", i, p.Slug, ev.Dateline, news.Dateline)
			}
			found := false
			for _, line := range news.BodyLines {
				if strings.Contains(line, ev.Sentence) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("the published sentence of the evidence %d of %s is not in the captured body, verbatim: «%s»", i, p.Slug, ev.Sentence)
			}
		}
	}
}

// TestCuratedCarriesTheCapturedStates pins the states the captures
// document: the four entries serve the state their latest captured news
// states, and the earlier El Portón piece stays as history — its date
// (2025-12-15) is no status_date served, the current one is the handed
// keys (2026-04-01).
func TestCuratedCarriesTheCapturedStates(t *testing.T) {
	want := map[string]model.HousingPromotionStatus{
		"porton-entrega": model.PromoEntregada,
		"san-gabriel":    model.PromoEnObras,
		"ceuta":          model.PromoLicitacion,
		"rabasa":         model.PromoEnObras,
	}
	got := map[string]model.HousingPromotionStatus{}
	for _, p := range Curated {
		got[p.Slug] = p.Status
	}
	if len(got) != len(want) {
		t.Fatalf("the curated list carries %d entries, want the four promotions of the captures (%d)", len(got), len(want))
	}
	for slug, status := range want {
		if got[slug] != status {
			t.Errorf("the entry %s carries the state %s, want %s (the state its latest captured news publishes)", slug, got[slug], status)
		}
	}
	for _, p := range Curated {
		if p.Slug == "porton-entrega" {
			if p.StatusDate == "2025-12-15" {
				t.Errorf("the El Portón entry serves the date of its earlier (history) evidence 2025-12-15 as status_date: the state served is the latest one, 2026-04-01")
			}
			continue
		}
		if len(p.Evidence) > 1 {
			t.Errorf("the entry %s carries %d evidences: only El Portón has two captured states today", p.Slug, len(p.Evidence))
		}
	}
}
