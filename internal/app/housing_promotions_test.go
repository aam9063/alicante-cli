package app

// Tests of the promotions use case (VIV-03): the curated list served
// with its hard rule (every state with status_date and an evidence URL),
// the three literal filters, the honest refusals and the no-personal-
// data pins of the row.

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/source/promociones"
)

// TestHousingPromotionsServesTheCuratedList pins the whole curated list:
// the four captured promotions, each with its published state, its
// status_date and at least one evidence with URL — El Portón as ONE
// entry with its two evidences (JD-A-001), the state served from the
// latest one.
func TestHousingPromotionsServesTheCuratedList(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }))
	res, err := a.HousingPromotions(context.Background(), HousingPromotionsQuery{})
	if err != nil {
		t.Fatalf("HousingPromotions: %v", err)
	}
	if len(res.Promotions) != len(promociones.Curated) {
		t.Fatalf("HousingPromotions served %d items, want %d (the curated list)", len(res.Promotions), len(promociones.Curated))
	}
	byID := map[string]HousingPromotion{}
	for _, p := range res.Promotions {
		byID[p.ID] = p
	}
	want := map[string]struct{ status, neighbourhood, regime, statusDate string }{
		"porton-entrega": {"entregada", "Casco Antiguo", "alquiler_asequible", "2026-04-01"},
		"san-gabriel":    {"en_obras", "San Gabriel", "alquiler_asequible", "2026-01-12"},
		"ceuta":          {"licitacion", "San Blas", "alquiler_social", "2025-03-13"},
		"rabasa":         {"en_obras", "Rabasa", "alquiler_asequible", "2025-04-04"},
	}
	if len(byID) != len(want) {
		t.Fatalf("the served items are %v, want the four curated slugs (one per promotion)", keysOfPromotions(byID))
	}
	for id, w := range want {
		p, ok := byID[id]
		if !ok {
			t.Errorf("the served list misses the curated entry %s", id)
			continue
		}
		if p.Status != w.status || p.Neighbourhood != w.neighbourhood || p.Regime != w.regime || p.StatusDate != w.statusDate {
			t.Errorf("the entry %s served (%s, %s, %s, %s), want (%s, %s, %s, %s)", id, p.Status, p.Neighbourhood, p.Regime, p.StatusDate, w.status, w.neighbourhood, w.regime, w.statusDate)
		}
		if p.Source != "SRC-PROMO" || p.SourceURL != promociones.NewsURL {
			t.Errorf("the entry %s carries provenance (%s, %s), want (SRC-PROMO, %s)", id, p.Source, p.SourceURL, promociones.NewsURL)
		}
		if p.RetrievedAt != promociones.ListReviewedAt {
			t.Errorf("the entry %s carries retrieved_at %q, want the review stamp %q (repository data, not a fetch)", id, p.RetrievedAt, promociones.ListReviewedAt)
		}
	}
	porton, ok := byID["porton-entrega"]
	if !ok {
		t.Fatal("the served list carries no El Portón entry")
	}
	if len(porton.Evidence) != 2 {
		t.Errorf("the El Portón entry carries %d evidences, want 2 (works finished 2025-12-15 as history, keys handed over 2026-04-01 as the state served)", len(porton.Evidence))
	}
	if res.Meta.Source != "SRC-PROMO" {
		t.Errorf("meta.source = %q, want SRC-PROMO", res.Meta.Source)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "curada y versionada") {
		t.Errorf("meta.notice does not say the list is curated and versioned: %v", res.Meta.Notice)
	}
}

// TestHousingPromotionsEveryItemCarriesDateAndEvidenceURL is the hard
// rule of AGENTS §5.1 over the served answer: any curated entry without
// its status_date or its evidence URL fails here instead of being
// served (L4). The test walks the served items AND the curated source
// list, so a future entry added without its evidence cannot slip
// through either layer.
func TestHousingPromotionsEveryItemCarriesDateAndEvidenceURL(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }))
	res, err := a.HousingPromotions(context.Background(), HousingPromotionsQuery{})
	if err != nil {
		t.Fatalf("HousingPromotions: %v", err)
	}
	if len(res.Promotions) == 0 {
		t.Fatal("the answer served no promotions: the hard rule cannot be checked over an empty list")
	}
	for _, p := range res.Promotions {
		if p.StatusDate == "" {
			t.Errorf("the promotion %s carries a state (%s) without status_date: the hard rule forbids serving it", p.ID, p.Status)
		}
		if len(p.Evidence) == 0 {
			t.Errorf("the promotion %s carries a state without evidence: the hard rule forbids serving it", p.ID)
		}
		for i, ev := range p.Evidence {
			if ev.URL == "" {
				t.Errorf("the evidence %d of %s carries no URL: the hard rule forbids serving it", i, p.ID)
			}
			if ev.Date == "" {
				t.Errorf("the evidence %d of %s carries no date", i, p.ID)
			}
			if ev.Sentence == "" {
				t.Errorf("the evidence %d of %s carries no published sentence", i, p.ID)
			}
		}
	}
	for _, entry := range promociones.Curated {
		if entry.StatusDate == "" {
			t.Errorf("the curated entry %s carries no status_date", entry.Slug)
		}
		if len(entry.Evidence) == 0 {
			t.Errorf("the curated entry %s carries no evidence", entry.Slug)
		}
	}
}

// TestHousingPromotionsFilters pins the three literal filters of S1:
// folded, substring, over the published texts, combinable.
func TestHousingPromotionsFilters(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }))
	ctx := context.Background()
	cases := []struct {
		name string
		q    HousingPromotionsQuery
		want []string
	}{
		{"status folded", HousingPromotionsQuery{Status: "ENTREGADA"}, []string{"porton-entrega"}},
		{"status substring", HousingPromotionsQuery{Status: "obras"}, []string{"san-gabriel", "rabasa"}},
		{"neighbourhood folded with accent", HousingPromotionsQuery{Neighbourhood: "casco antiguo"}, []string{"porton-entrega"}},
		{"neighbourhood substring", HousingPromotionsQuery{Neighbourhood: "San Bl"}, []string{"ceuta"}},
		{"regime folded", HousingPromotionsQuery{Regime: "Alquiler Social"}, []string{"ceuta"}},
		{"regime substring", HousingPromotionsQuery{Regime: "asequible"}, []string{"porton-entrega", "san-gabriel", "rabasa"}},
		{"combined", HousingPromotionsQuery{Status: "en_obras", Neighbourhood: "rabasa"}, []string{"rabasa"}},
		{"no match is empty, never an error", HousingPromotionsQuery{Neighbourhood: "playa san juan"}, nil},
	}
	for _, tc := range cases {
		res, err := a.HousingPromotions(ctx, tc.q)
		if err != nil {
			t.Errorf("%s: HousingPromotions: %v", tc.name, err)
			continue
		}
		got := make([]string, 0, len(res.Promotions))
		for _, p := range res.Promotions {
			got = append(got, p.ID)
		}
		if len(got) != len(tc.want) {
			t.Errorf("%s: served %v, want %v", tc.name, got, tc.want)
			continue
		}
		for i, id := range tc.want {
			if got[i] != id {
				t.Errorf("%s: served %v, want %v", tc.name, got, tc.want)
				break
			}
		}
	}
}

// TestHousingPromotionsRefusesUnknownTokens pins the vocabulary
// refusals: a --status or --regime token no curated entry carries is a
// usage error naming the published tokens, never an empty answer that
// looks like data (P-04).
func TestHousingPromotionsRefusesUnknownTokens(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }))
	ctx := context.Background()
	for _, tc := range []HousingPromotionsQuery{
		{Status: "derribada"},
		{Status: "entregada hoy"},
		{Regime: "propiedad_horizontal"},
	} {
		_, err := a.HousingPromotions(ctx, tc)
		if err == nil {
			t.Errorf("query %+v answered without refusing the unknown token", tc)
			continue
		}
		e, ok := err.(*errs.Error)
		if !ok || e.Type != errs.TypeUsage {
			t.Errorf("query %+v failed with %v, want usage", tc, err)
		}
	}
}

// TestHousingPromotionsGateMatchesTheMatcher pins the vocabulary gate
// (JD-A-003): it refuses exactly what the item matcher can never match —
// one direction only, the published token carrying the query — so a
// status like «entregada hoy» is answered with exit 2 naming the
// published vocabulary, never with an empty answer that looks like data.
func TestHousingPromotionsGateMatchesTheMatcher(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }))
	for _, tc := range []struct {
		name    string
		query   string
		refused bool
	}{
		{"exact token", "entregada", false},
		{"substring of the token", "obras", false},
		{"token with extra words", "entregada hoy", true},
		{"token with extra words, other spacing", "entregada  hoy", true},
	} {
		_, err := a.HousingPromotions(context.Background(), HousingPromotionsQuery{Status: tc.query})
		if tc.refused && err == nil {
			t.Errorf("%s: the gate accepted %q, but the matcher can never match it: it must be refused, never an empty answer", tc.name, tc.query)
			continue
		}
		if !tc.refused && err != nil {
			t.Errorf("%s: the gate refused %q: %v", tc.name, tc.query, err)
		}
		if tc.refused && err != nil {
			e, ok := err.(*errs.Error)
			if !ok || e.Type != errs.TypeUsage {
				t.Errorf("%s: refusal of %q is not a usage error: %v", tc.name, tc.query, err)
			}
			if !strings.Contains(err.Error(), "entregada") || !strings.Contains(err.Error(), "licitacion") {
				t.Errorf("%s: the refusal of %q does not name the published vocabulary: %v", tc.name, tc.query, err)
			}
		}
	}
}

// TestHousingPromotionsCarriesBothDatesPerEvidence pins JD-A-002: every
// served evidence carries the machine date (article:published_time) AND
// the date the piece writes inside its text (the dateline), as they are
// published — the two El Portón pieces are exactly the ones whose dates
// differ, so both must reach the person.
func TestHousingPromotionsCarriesBothDatesPerEvidence(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }))
	res, err := a.HousingPromotions(context.Background(), HousingPromotionsQuery{})
	if err != nil {
		t.Fatalf("HousingPromotions: %v", err)
	}
	for _, p := range res.Promotions {
		for i, ev := range p.Evidence {
			if ev.Date == "" {
				t.Errorf("the evidence %d of %s carries no meta date", i, p.ID)
			}
			if ev.Dateline == "" {
				t.Errorf("the evidence %d of %s carries no dateline (the date the text writes): both dates must reach the person (JD-A-002)", i, p.ID)
			}
		}
	}
	want := map[string]HousingPromotion{}
	for _, p := range res.Promotions {
		want[p.ID] = p
	}
	porton := want["porton-entrega"]
	if len(porton.Evidence) != 2 {
		t.Fatalf("the El Portón entry carries %d evidences, want 2", len(porton.Evidence))
	}
	if porton.Evidence[0].Date != "2025-12-15" || porton.Evidence[0].Dateline != "2025-12-13" {
		t.Errorf("the first El Portón evidence carries (meta %s, texto %s), want (2025-12-15, 2025-12-13): the two published dates differ and both travel", porton.Evidence[0].Date, porton.Evidence[0].Dateline)
	}
	if porton.Evidence[1].Date != "2026-04-01" || porton.Evidence[1].Dateline != "2026-03-31" {
		t.Errorf("the latest El Portón evidence carries (meta %s, texto %s), want (2026-04-01, 2026-03-31): the two published dates differ and both travel", porton.Evidence[1].Date, porton.Evidence[1].Dateline)
	}
}

// TestHousingPromotionsNeverConcludesEligibility pins the hard rule over
// this row: no served text, no sentence and no notice concludes that
// someone qualifies (AGENTS §5.1).
func TestHousingPromotionsNeverConcludesEligibility(t *testing.T) {
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }))
	res, err := a.HousingPromotions(context.Background(), HousingPromotionsQuery{})
	if err != nil {
		t.Fatalf("HousingPromotions: %v", err)
	}
	for _, banned := range []string{"cumples", "tienes derecho"} {
		for _, p := range res.Promotions {
			if strings.Contains(strings.ToLower(p.Status), banned) {
				t.Errorf("the status of %s says %q", p.ID, banned)
			}
			for _, ev := range p.Evidence {
				if strings.Contains(strings.ToLower(ev.Sentence), banned) {
					t.Errorf("the evidence sentence of %s says %q", p.ID, banned)
				}
			}
		}
		if res.Meta.Notice != nil && strings.Contains(strings.ToLower(*res.Meta.Notice), banned) {
			t.Errorf("the notice says %q", banned)
		}
	}
}

// TestHousingPromotionsAsksAndStoresNoPersonalData pins the hard rule
// (S3) over this row: the query and the item carry no field for income,
// household unit or the person's situation.
func TestHousingPromotionsAsksAndStoresNoPersonalData(t *testing.T) {
	banned := []string{"ingreso", "income", "unidad", "household", "situacion", "situation", "renta", "salario"}
	for _, typ := range []reflect.Type{
		reflect.TypeOf(HousingPromotionsQuery{}),
		reflect.TypeOf(HousingPromotion{}),
		reflect.TypeOf(HousingPromotionEvidence{}),
	} {
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			tag := strings.ToLower(field.Tag.Get("json"))
			for _, phrase := range banned {
				if strings.Contains(strings.ToLower(field.Name), phrase) || strings.Contains(tag, phrase) {
					t.Errorf("%s.%s carries a personal-data field or key (%s)", typ.Name(), field.Name, phrase)
				}
			}
		}
	}
}

// keysOfPromotions lists the IDs of a served map, for an honest failure
// message.
func keysOfPromotions(byID map[string]HousingPromotion) []string {
	out := make([]string, 0, len(byID))
	for id := range byID {
		out = append(out, id)
	}
	return out
}
