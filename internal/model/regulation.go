package model

import "encoding/json"

// RegulationKind is the kind of a municipal rule (ARRANQUE §4, SRC-NORMA and
// SRC-URB).
type RegulationKind string

// The kinds of municipal rules.
const (
	KindOrdenanzaFiscal RegulationKind = "ordenanza_fiscal"
	KindOrdenanza       RegulationKind = "ordenanza"
	KindReglamento      RegulationKind = "reglamento"
	KindEstatutos       RegulationKind = "estatutos"
	KindInstruccion     RegulationKind = "instruccion"
	KindCriterioUrb     RegulationKind = "criterio_urbanistico"
	KindDecreto         RegulationKind = "decreto"
	KindOtra            RegulationKind = "otra"
)

// BulletinRef is the publication reference of a regulation (ARRANQUE §4):
// the official text is the one published in the bulletin (P-05, §2.3).
type BulletinRef struct {
	Name   BulletinName `json:"name"`
	Number *string      `json:"number"`
	Date   *Date        `json:"date"`
}

// Regulation is a municipal rule (ARRANQUE §4, SRC-NORMA, SRC-URB). The
// unverified_publication flag is derived: a regulation without a publication
// reference is unverified (P-05), so sources cannot forget it.
type Regulation struct {
	Base
	Title       string         `json:"title"`
	Kind        RegulationKind `json:"kind"`
	Subkind     *string        `json:"subkind"`
	Area        *string        `json:"area"`
	ApprovedBy  *string        `json:"approved_by"`
	ApprovedAt  *Date          `json:"approved_at"`
	Bulletin    *BulletinRef   `json:"bulletin"`
	InForceFrom *Date          `json:"in_force_from"`
	PDFURL      *string        `json:"pdf_url"`
	SHA256      *string        `json:"sha256"`
	Articles    []Article      `json:"articles"`
}

func (Regulation) isEntity() {}

// UnverifiedPublication reports P-05: a regulation without a publication
// reference (the bulletin that officially publishes it) is unverified.
func (r Regulation) UnverifiedPublication() bool {
	return r.Bulletin == nil
}

// MarshalJSON adds the derived unverified_publication flag to the entity
// fields.
func (r Regulation) MarshalJSON() ([]byte, error) {
	type alias Regulation // no methods, avoids recursion
	return json.Marshal(struct {
		alias
		UnverifiedPublication bool `json:"unverified_publication"`
	}{
		alias:                 alias(r),
		UnverifiedPublication: r.UnverifiedPublication(),
	})
}

// Article is one numbered article of a regulation, extracted from its PDF
// (ARRANQUE §4, SRC-NORMA). Path holds the enclosing divisions (título,
// capítulo, sección), outermost first.
type Article struct {
	Base
	RegulationID string   `json:"regulation_id"`
	Number       string   `json:"number"`
	Heading      *string  `json:"heading"`
	Text         string   `json:"text"`
	Path         []string `json:"path"`
}

func (Article) isEntity() {}

// DraftStage is the stage of a regulation in progress (ARRANQUE §4,
// SRC-PROY).
type DraftStage string

// The stages of a draft regulation.
const (
	StageConsultaPrevia       DraftStage = "consulta_previa"
	StageExposicionPublica    DraftStage = "exposicion_publica"
	StageAprobacionInicial    DraftStage = "aprobacion_inicial"
	StageAprobacionDefinitiva DraftStage = "aprobacion_definitiva"
)

// DraftRegulation is a regulation in progress open for public input
// (ARRANQUE §4, SRC-PROY).
type DraftRegulation struct {
	Base
	Title    string     `json:"title"`
	Stage    DraftStage `json:"stage"`
	Deadline *Date      `json:"deadline"`
	URL      string     `json:"url"`
}

func (DraftRegulation) isEntity() {}
