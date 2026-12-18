package model

import (
	"github.com/aam9063/alicante-cli/internal/output"
)

// HousingOwner is who runs a housing program (ARRANQUE §4, SRC-PMVA).
type HousingOwner string

// The owners of housing programs.
const (
	OwnerPMVA         HousingOwner = "PMVA"
	OwnerEVha         HousingOwner = "EVha"
	OwnerAyuntamiento HousingOwner = "Ayuntamiento"
)

// HousingRegime is the tenure of a program or promotion (ARRANQUE §4).
type HousingRegime string

// The regimes of housing programs and promotions.
const (
	RegimeAlquilerSocial       HousingRegime = "alquiler_social"
	RegimeAlquilerAsequible    HousingRegime = "alquiler_asequible"
	RegimeVentaVPP             HousingRegime = "venta_vpp"
	RegimeAlquilerOpcionCompra HousingRegime = "alquiler_opcion_compra"
	RegimeAyudaAlquiler        HousingRegime = "ayuda_alquiler"
)

// HousingRequirement is one requirement of a program, always with its
// official source (ARRANQUE §4). The models never store income, household
// composition or personal situation, and never say "cumple" (AGENTS §5.1).
type HousingRequirement struct {
	Text      string `json:"text"`
	SourceURL string `json:"source_url"`
}

// HousingProgram is a housing program (ARRANQUE §4, SRC-PMVA, SRC-BONO).
type HousingProgram struct {
	Base
	Name         string               `json:"name"`
	Owner        HousingOwner         `json:"owner"`
	Target       *string              `json:"target"`
	Regime       *HousingRegime       `json:"regime"`
	Requirements []HousingRequirement `json:"requirements"`
	HowToApply   *output.Handoff      `json:"how_to_apply"`
	Open         *bool                `json:"open"`
}

func (HousingProgram) isEntity() {}

// HousingPromotionStatus is the works state of a promotion (ARRANQUE §4,
// SRC-PROMO). Every state carries its status_date (AGENTS §5.1).
type HousingPromotionStatus string

// The states of a housing promotion.
const (
	PromoPlanificada        HousingPromotionStatus = "planificada"
	PromoLicitacion         HousingPromotionStatus = "licitacion"
	PromoAdjudicadaObra     HousingPromotionStatus = "adjudicada_obra"
	PromoEnObras            HousingPromotionStatus = "en_obras"
	PromoAdjudicacionDemand HousingPromotionStatus = "adjudicacion_a_demandantes"
	PromoEntregada          HousingPromotionStatus = "entregada"
)

// HousingEvidenceKind is the type of evidence of a promotion state (ARRANQUE
// §4).
type HousingEvidenceKind string

// The kinds of evidence of a promotion state.
const (
	EvidenceNoticia  HousingEvidenceKind = "noticia"
	EvidenceAcuerdo  HousingEvidenceKind = "acuerdo"
	EvidenceContrato HousingEvidenceKind = "contrato"
	EvidenceBoletin  HousingEvidenceKind = "boletin"
)

// HousingEvidence is the official trail of a promotion state: at least one
// with URL per state (AGENTS §5.1).
type HousingEvidence struct {
	URL  string               `json:"url"`
	Date *Date                `json:"date"`
	Kind *HousingEvidenceKind `json:"kind"`
}

// HousingPromotion is a public or protected housing development (ARRANQUE
// §4, SRC-PROMO). There is no single official listing, so every state carries
// its own evidence.
type HousingPromotion struct {
	Base
	Name          string                  `json:"name"`
	Neighbourhood *string                 `json:"neighbourhood"`
	Promoter      *string                 `json:"promoter"`
	UnitsTotal    *int                    `json:"units_total"`
	UnitsPublic   *int                    `json:"units_public"`
	Regime        *HousingRegime          `json:"regime"`
	Target        *string                 `json:"target"`
	RentFrom      *float64                `json:"rent_from"`
	Status        *HousingPromotionStatus `json:"status"`
	StatusDate    *Date                   `json:"status_date"`
	Evidence      []HousingEvidence       `json:"evidence"`
}

func (HousingPromotion) isEntity() {}
