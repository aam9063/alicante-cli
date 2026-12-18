package promociones

// This file holds the curated list of housing promotions (VIV-03, S8):
// the owner's decision is a curated, repository-versioned list, because
// the portal publishes no per-promotion page nor status field (SPIKE-14).
// Every entry carries its published state, the date the evidence
// publishes (status_date) and at least one evidence with a URL — the
// captured news piece that states it — plus the published sentence the
// state rests on, verbatim (P-04). The hard rule of AGENTS.md §5.1 is
// pinned in internal/app/housing_promotions_test.go, in
// internal/app/housing_test.go and in internal/source/promociones/
// list_test.go: a curated entry without a status_date or an evidence
// URL fails the tests instead of being served.

import (
	"github.com/aam9063/alicante-cli/internal/model"
)

// SourceID is the source identifier of the promotions in docs/ARRANQUE.md
// §2 (SRC-PROMO).
const SourceID = "SRC-PROMO"

// BaseURL is the canonical host of the portal the news pieces live on.
const BaseURL = "https://www.alicante.es"

// ListReviewedAt is the moment the curated list and its captures were
// written from origin (2026-12-14, SPIKE-14): the retrieved_at the
// answer serves, because the list is versioned data of the repository,
// not a live fetch (P-08).
const ListReviewedAt = "2026-12-14T12:00:00+01:00"

// NewsURL is the canonical URL of the portal's news section, the parent
// of every evidence URL of the list (meta.source_url names it).
const NewsURL = BaseURL + "/es/noticias"

// NewsPaths maps each captured news slug onto the path the portal
// serves it at, as the capture headers of testdata/promociones/
// document (SPIKE-14, 2026-12-14).
var NewsPaths = map[string]string{
	"porton-fin":     "/es/noticias/alicante-termina-15-viviendas-alquiler-joven-del-porton-casco-antiguo",
	"porton-entrega": "/es/noticias/patronato-vivienda-da-10-primeras-llaves-viviendas-jovenes-porton",
	"san-gabriel":    "/es/noticias/alicante-acelera-obras-14-viviendas-jovenes-san-gabriel-darlas-verano",
	"ceuta":          "/es/noticias/alicante-construira-32-viviendas-sociales-calle-ceuta-35-millones",
	"rabasa":         "/es/noticias/alicante-acoge-rabasa-promocion-viviendas-alquiler-asequible-del-plan-vive",
}

// NewsURLOf answers the canonical URL of one captured news piece: empty
// for a slug the captures do not carry.
func NewsURLOf(slug string) string {
	path, ok := NewsPaths[slug]
	if !ok {
		return ""
	}
	return BaseURL + path
}

// CuratedEvidence is one evidence of a curated entry: the captured news
// piece that states a state of the promotion, with the day it publishes
// (article:published_time), the day its text writes (the dateline), and
// the published sentence the state rests on, verbatim (P-04).
type CuratedEvidence struct {
	// URL is the canonical URL of the captured news piece.
	URL string
	// CaptureFile is the committed capture of the piece inside
	// testdata/promociones/, the file the tests parse to check the
	// entry against the capture.
	CaptureFile string
	// Date is the day the news piece publishes (article:published_time),
	// AAAA-MM-DD.
	Date string
	// Dateline is the date the news piece writes inside its text (its
	// first paragraph), AAAA-MM-DD; empty when the text carries none.
	// Both dates travel as they are published, never one corrected by
	// the other (L5, JD-A-002).
	Dateline string
	// Kind is the kind of evidence: noticia.
	Kind model.HousingEvidenceKind
	// Sentence is the published sentence the state rests on, verbatim.
	Sentence string
}

// Promotion is one curated entry of the list: ONE physical promotion,
// whatever the portal publishes about it through the news pieces that
// state its states. A new state of a known promotion is a new evidence
// on its entry, in publication order — never a new entry; the Status
// and StatusDate the entry serves are the ones its LATEST evidence
// states, and the earlier evidences stay as history. Nothing here is
// inferred: every field is what a capture publishes.
type Promotion struct {
	// Slug is the slug of the evidence that carries the current state,
	// the name of its capture file.
	Slug string
	// Name is the published name of the promotion, as the news pieces
	// and the capture README name it.
	Name string
	// Neighbourhood is the neighbourhood the news pieces place it in.
	Neighbourhood string
	// Regime is the tenure the news piece publishes (alquiler asequible,
	// alquiler social...).
	Regime model.HousingRegime
	// Status is the published state the evidence states.
	Status model.HousingPromotionStatus
	// StatusDate is the date the evidence publishes (status_date, S3): the
	// date of the LATEST evidence of the entry.
	StatusDate string
	// Evidence carries at least one captured news piece per entry (S3),
	// in publication order (oldest first): the last one is the evidence
	// of the state served, the earlier ones are history.
	Evidence []CuratedEvidence
}

// StatusVocabulary lists the state tokens the curated list carries, in
// a stable order: the vocabulary --status refuses anything else against
// (P-04).
func StatusVocabulary() []string {
	seen := map[string]bool{}
	var out []string
	for _, entry := range Curated {
		token := string(entry.Status)
		if !seen[token] {
			seen[token] = true
			out = append(out, token)
		}
	}
	return out
}

// RegimeVocabulary lists the regime tokens the curated list carries, in
// a stable order: the vocabulary --regime refuses anything else against
// (P-04).
func RegimeVocabulary() []string {
	seen := map[string]bool{}
	var out []string
	for _, entry := range Curated {
		token := string(entry.Regime)
		if !seen[token] {
			seen[token] = true
			out = append(out, token)
		}
	}
	return out
}

// Curated is the curated, repository-versioned list of promotions
// (S8): one entry per physical promotion, its state with its
// status_date, and every captured news piece that states a state of it
// as an evidence, in publication order — the state served is the one
// the latest evidence states.
//
// Cómo añadir un estado (la lista la mantiene una persona):
//
//  1. Captura en origen la noticia del portal que dice el nuevo estado
//     (una petición anónima y espaciada, Crawl-delay: 10) y guárdala en
//     testdata/promociones/ con su ficha en el README: URL, bytes y
//     fecha de captura.
//  2. Añade el slug a NewsPaths con la ruta que el portal publica.
//  3. Un estado nuevo de una promoción que ya tiene entrada es una
//     EVIDENCIA nueva al final de su Evidence, nunca una entrada nueva:
//     añade a la entrada su evidencia (URL, fichero de captura, fecha
//     del meta y la que escribe el texto, frase publicada verbatim) y
//     actualiza su Status y su StatusDate a lo que la evidencia nueva
//     publica — las anteriores quedan como historia, en su orden. Solo
//     una promoción que no está en la lista abre entrada: slug, nombre
//     publicado, barrio, régimen y estado que la noticia publica.
//  4. Nunca infieras un estado de la prosa ni cambies uno sin captura
//     nueva: cada entrada lleva status_date y al menos una evidencia
//     con URL, y los tests lo fallan si falta (AGENTS.md §5.1).
//  5. Ejecuta go test ./internal/source/promociones/ : la lista se
//     comprueba contra las capturas con el parser de la noticia.
var Curated = []Promotion{
	// Las cuatro promociones de la captura del 2026-12-14
	// (testdata/promociones/). Cada estado es el que su última noticia
	// publica; la frase es la publicada, verbatim; status_date es la
	// fecha que la evidencia del estado publica, y cada evidencia lleva
	// las dos fechas que su noticia publica: la del meta
	// (article:published_time) y la que escribe el texto (L5).
	{
		// El Portón es UNA promoción con DOS evidencias (JD-A-001):
		// primero la que dice las obras terminadas y el proceso de
		// selección iniciado (historia), después la que dice las llaves
		// entregadas — el estado servido (entregada) es el de la última,
		// y el primero no se sirve como estado ni como entrada aparte.
		Slug:          "porton-entrega",
		Name:          "El Portón (15 viviendas de alquiler joven)",
		Neighbourhood: "Casco Antiguo",
		Regime:        model.RegimeAlquilerAsequible,
		Status:        model.PromoEntregada,
		StatusDate:    "2026-04-01",
		Evidence: []CuratedEvidence{
			{
				URL:         NewsURLOf("porton-fin"),
				CaptureFile: "porton-fin.html",
				Date:        "2025-12-15",
				Dateline:    "2025-12-13",
				Kind:        model.EvidenceNoticia,
				Sentence:    "Alicante termina las 15 viviendas del Portón en el Casco Antiguo e inicia el proceso de selección de inquilinos de hasta 35 años de la bolsa de vivienda con el objetivo de poder entregar las llaves en febrero",
			},
			{
				URL:         NewsURLOf("porton-entrega"),
				CaptureFile: "porton-entrega.html",
				Date:        "2026-04-01",
				Dateline:    "2026-03-31",
				Kind:        model.EvidenceNoticia,
				Sentence:    "El Patronato Municipal de la Vivienda ha entregado este martes las primeras 10 nuevas viviendas de alquiler asequible para jóvenes en la promoción de El Portón",
			},
		},
	},
	{
		Slug:          "san-gabriel",
		Name:          "San Gabriel (14 viviendas de jóvenes)",
		Neighbourhood: "San Gabriel",
		Regime:        model.RegimeAlquilerAsequible,
		Status:        model.PromoEnObras,
		StatusDate:    "2026-01-12",
		Evidence: []CuratedEvidence{{
			URL:         NewsURLOf("san-gabriel"),
			CaptureFile: "san-gabriel.html",
			Date:        "2026-01-12",
			Dateline:    "2026-01-12",
			Kind:        model.EvidenceNoticia,
			Sentence:    "las obras de reforma de 14 viviendas en San Gabriel, que destinará a alquiler asequible",
		}},
	},
	{
		Slug:          "ceuta",
		Name:          "Calle Ceuta, 5 (32 viviendas sociales)",
		Neighbourhood: "San Blas",
		Regime:        model.RegimeAlquilerSocial,
		Status:        model.PromoLicitacion,
		StatusDate:    "2025-03-13",
		Evidence: []CuratedEvidence{{
			URL:         NewsURLOf("ceuta"),
			CaptureFile: "ceuta.html",
			Date:        "2025-03-13",
			Dateline:    "2025-03-13",
			Kind:        model.EvidenceNoticia,
			Sentence:    "El Ayuntamiento de Alicante saca a concurso la construcción de 32 nuevas viviendas en un solar de la calle Ceuta, 5",
		}},
	},
	{
		Slug:          "rabasa",
		Name:          "Plan Vive en Rabasa (34 adosadas)",
		Neighbourhood: "Rabasa",
		Regime:        model.RegimeAlquilerAsequible,
		Status:        model.PromoEnObras,
		StatusDate:    "2025-04-04",
		Evidence: []CuratedEvidence{{
			URL:         NewsURLOf("rabasa"),
			CaptureFile: "rabasa.html",
			Date:        "2025-04-04",
			Dateline:    "2025-04-04",
			Kind:        model.EvidenceNoticia,
			Sentence:    "El barrio alicantino de Rabasa acoge las obras de la primera promoción de viviendas en régimen de alquiler asequible del Plan Vive de la Generalitat Valenciana, en colaboración con el Ayuntamiento de Alicante",
		}},
	},
}
