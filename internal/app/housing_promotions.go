package app

// This file holds the use case of the promotions row of the housing
// family (`housing promotions`, VIV-03): the curated, repository-versioned
// list of public and protected housing developments of Alicante, each
// with its published state, the date the evidence publishes (status_date)
// and the captured news piece that states it — the owner's decision (S8),
// because the portal publishes no per-promotion page nor status field
// (SPIKE-14). The filters of §5.1 (--status, --neighbourhood, --regime)
// are literal: folded substring matching over the published texts, applied
// over the curated list. Nothing here infers a state from prose, nothing
// concludes eligibility, and no field asks for or stores income, household
// unit or the person's situation (AGENTS §5.1, S3–S4).

import (
	"context"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/filter"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/promociones"
)

// HousingPromotionsNotice is the notice of the answer (P-05): the list is
// curated and versioned in the repository because the portal publishes no
// per-promotion page nor status field; each state rests on the news piece
// it names; and the filters are literal, over the published texts.
var HousingPromotionsNotice = "La lista de promociones es curada y versionada en el repositorio: el portal no publica una ficha por promoción ni un campo de estado (SPIKE-14), así que cada estado se sostiene en la noticia capturada que lo dice, con su URL y su fecha (decisión del dueño, VIV-03). La lista solo sirve lo que una captura respalda: si el inventario del dueño registra un estado posterior del que no hay noticia capturada, no se sirve. Los filtros --status, --neighbourhood y --regime son literales: encajan, sin acentos ni mayúsculas, sobre lo que la evidencia publica, nunca sobre una interpretación. Este comando no decide si alguien cumple requisitos ni pide o guarda ingresos, unidad de convivencia o situación de la persona: la elegibilidad la decide el Patronato o la Generalitat (AGENTS §5.1)."

// HousingPromotionsQuery is the query of `housing promotions` (§5.1).
// It carries no personal data and never will (S3): the filters match
// published texts, never a person's situation.
type HousingPromotionsQuery struct {
	// Status is --status: only the promotions whose published state
	// matches it (folded, substring).
	Status string
	// Neighbourhood is --neighbourhood: only the promotions whose
	// published neighbourhood matches it (folded, substring).
	Neighbourhood string
	// Regime is --regime: only the promotions whose published regime
	// matches it (folded, substring).
	Regime string
}

// HousingPromotionEvidence is one evidence an item carries: the captured
// news piece that states the promotion's state, with the day it
// publishes, its kind and the published sentence the state rests on,
// verbatim (P-04).
type HousingPromotionEvidence struct {
	// URL is the canonical URL of the captured news piece.
	URL string `json:"url"`
	// Date is the day the news piece publishes (article:published_time),
	// AAAA-MM-DD.
	Date string `json:"date"`
	// Dateline is the date the news piece writes inside its text (its
	// first paragraph), AAAA-MM-DD; empty when the text carries none.
	// Both dates travel as they are published, never one corrected by
	// the other (L5, JD-A-002).
	Dateline string `json:"dateline"`
	// Kind is the kind of evidence: noticia.
	Kind string `json:"kind"`
	// Sentence is the published sentence the state rests on, verbatim.
	Sentence string `json:"sentence"`
}

// HousingPromotion is one curated promotion the answer serves: what the
// portal publishes about it through the captured news piece that states
// its state. Nothing is inferred: every field is published data with its
// evidence, and what the portal does not publish per promotion (units,
// rents, a status field) stays out of the item (P-04).
type HousingPromotion struct {
	// ID is the stable identifier of the entry: the slug of the evidence
	// that carries its current state.
	ID string `json:"id"`
	// Source, SourceURL and RetrievedAt are the provenance of the item
	// (P-05, P-08): the list is versioned repository data reviewed at
	// origin, so retrieved_at is the review stamp, not a fetch.
	Source      string `json:"source"`
	SourceURL   string `json:"source_url"`
	RetrievedAt string `json:"retrieved_at"`
	// Name is the published name of the promotion.
	Name string `json:"name"`
	// Neighbourhood is the neighbourhood the evidence places it in.
	Neighbourhood string `json:"neighbourhood"`
	// Regime is the tenure the evidence publishes.
	Regime string `json:"regime"`
	// Status is the published state the evidence states.
	Status string `json:"status"`
	// StatusDate is the date the evidence publishes (S3, the hard rule:
	// every state carries it, pinned by the tests).
	StatusDate string `json:"status_date"`
	// Evidence carries the captured news piece that states the state
	// (S3, the hard rule: at least one with URL, pinned by the tests).
	Evidence []HousingPromotionEvidence `json:"evidence"`
}

// HousingPromotionsResult holds the promotions with their response meta
// (§6.1).
type HousingPromotionsResult struct {
	Promotions []HousingPromotion
	Meta       output.Meta
}

// HousingPromotions answers the curated list of promotions (S1): the
// repository list, filtered literally by --status, --neighbourhood and
// --regime (folded substring over the published texts), each item with
// its status_date and its evidence, and the meta block that says the
// list is curated and what the filters are (P-05). No network, no cache,
// no store: the list is repository data, so the row answers whatever the
// flags of the shape say.
func (a *App) HousingPromotions(_ context.Context, q HousingPromotionsQuery) (HousingPromotionsResult, error) {
	if err := housingPromotionsVocabulary(q); err != nil {
		return HousingPromotionsResult{}, err
	}
	items := make([]HousingPromotion, 0, len(promociones.Curated))
	for _, entry := range promociones.Curated {
		if !housingPromotionMatches(entry, q) {
			continue
		}
		items = append(items, housingPromotionOf(entry))
	}
	meta := output.Meta{
		Source:      promociones.SourceID,
		SourceURL:   promociones.NewsURL,
		RetrievedAt: promociones.ListReviewedAt,
		Attribution: attribution,
		Notice:      &HousingPromotionsNotice,
	}
	meta = meta.WithAge(a.now())
	return HousingPromotionsResult{Promotions: items, Meta: meta}, nil
}

// housingPromotionsVocabulary refuses the literal tokens the list does
// not carry, naming the published ones: a filter the list can never
// satisfy is a typo the person sees, never an empty answer that looks
// like data (P-04).
func housingPromotionsVocabulary(q HousingPromotionsQuery) error {
	if q.Status != "" && !housingPromotionAnyFolded(promociones.StatusVocabulary(), q.Status) {
		return errs.Newf(errs.TypeUsage, "El estado --status %q no es uno de los publicados: usa uno de %s. Los filtros son literales sobre lo que la evidencia publica.", q.Status, strings.Join(promociones.StatusVocabulary(), ", "))
	}
	if q.Regime != "" && !housingPromotionAnyFolded(promociones.RegimeVocabulary(), q.Regime) {
		return errs.Newf(errs.TypeUsage, "El régimen --regime %q no es uno de los publicados: usa uno de %s. Los filtros son literales sobre lo que la evidencia publica.", q.Regime, strings.Join(promociones.RegimeVocabulary(), ", "))
	}
	return nil
}

// housingPromotionAnyFolded answers whether any vocabulary token matches
// the query, folded with the same separator rule the filters apply —
// and in the SAME direction the item matcher matches (JD-A-003): the
// published token must carry the query, never the query the token. A
// gate looser than the matcher would let through a status the matcher
// answers with zero items and exit 0, looking like data.
func housingPromotionAnyFolded(vocabulary []string, query string) bool {
	folded := housingPromotionFoldKey(query)
	for _, token := range vocabulary {
		if strings.Contains(housingPromotionFoldKey(token), folded) {
			return true
		}
	}
	return false
}

// housingPromotionMatches applies the three literal filters of S1 over
// one curated entry: folded substring matching over the published texts.
// An empty filter matches everything.
func housingPromotionMatches(entry promociones.Promotion, q HousingPromotionsQuery) bool {
	return housingPromotionFoldContains(q.Status, string(entry.Status)) &&
		housingPromotionFoldContains(q.Neighbourhood, entry.Neighbourhood) &&
		housingPromotionFoldContains(q.Regime, string(entry.Regime))
}

// housingPromotionFoldContains answers whether the published value
// carries the query, folded with the separators (the underscore the
// vocabulary tokens publish and the space a person types) matched as
// the same separator; an empty query matches everything.
func housingPromotionFoldContains(query, published string) bool {
	query = strings.TrimSpace(query)
	if query == "" {
		return true
	}
	return strings.Contains(housingPromotionFoldKey(published), housingPromotionFoldKey(query))
}

// housingPromotionFoldKey folds a published or queried text for the
// literal matching of the filters: lower-case, without accents, with
// the underscore and the space folded into one separator, so the token
// the vocabulary publishes and the words a person types encajan igual.
func housingPromotionFoldKey(s string) string {
	return strings.ReplaceAll(filter.Fold(s), "_", " ")
}

// housingPromotionOf maps one curated entry onto the answer item: what
// the capture publishes, with its evidence.
func housingPromotionOf(entry promociones.Promotion) HousingPromotion {
	evidence := make([]HousingPromotionEvidence, 0, len(entry.Evidence))
	for _, ev := range entry.Evidence {
		evidence = append(evidence, HousingPromotionEvidence{
			URL:      ev.URL,
			Date:     ev.Date,
			Dateline: ev.Dateline,
			Kind:     string(ev.Kind),
			Sentence: ev.Sentence,
		})
	}
	return HousingPromotion{
		ID:            entry.Slug,
		Source:        promociones.SourceID,
		SourceURL:     promociones.NewsURL,
		RetrievedAt:   promociones.ListReviewedAt,
		Name:          entry.Name,
		Neighbourhood: entry.Neighbourhood,
		Regime:        string(entry.Regime),
		Status:        string(entry.Status),
		StatusDate:    entry.StatusDate,
		Evidence:      evidence,
	}
}
