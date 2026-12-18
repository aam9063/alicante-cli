package normativa

// The kind table of the §4 vocabulary lives here, next to the two sources of
// Tipo rows (the listing and the ficha), so both answers of this package
// (list through internal/app and the PDF fetch) share one closed table
// (SPIKE-03 §2, ARRANQUE §4).

import "github.com/aam9063/alicante-cli/internal/model"

// regsKindKey is one row of the explicit mapping table: the two-level Tipo
// taxonomy of the portal (SPIKE-03 §2).
type regsKindKey struct {
	kind0 string
	kind1 string
}

// regsKindRow is the Regulation vocabulary row a taxonomy maps onto (S6).
type regsKindRow struct {
	kind    model.RegulationKind
	subkind string
}

// regsKindTable maps the two-level Tipo of the portal onto the kind/subkind
// vocabulary of ARRANQUE §4 (S6). The table is closed: a taxonomy row
// outside it is a changed web (the caller stops with source_changed), never
// a guess (P-04).
var regsKindTable = map[regsKindKey]regsKindRow{
	{"Ordenanzas fiscales", "Impuestos"}:                 {model.KindOrdenanzaFiscal, "impuesto"},
	{"Ordenanzas fiscales", "Tasas"}:                     {model.KindOrdenanzaFiscal, "tasa"},
	{"Ordenanzas fiscales", "Precios públicos"}:          {model.KindOrdenanzaFiscal, "precio_publico"},
	{"Ordenanzas fiscales", "Contribuciones especiales"}: {model.KindOrdenanzaFiscal, "contribucion_especial"},
	{"Ordenanzas reguladoras", ""}:                       {model.KindOrdenanza, ""},
	{"Reglamentos", ""}:                                  {model.KindReglamento, ""},
	{"Estatutos", ""}:                                    {model.KindEstatutos, ""},
	{"Decretos y acuerdos", ""}:                          {model.KindDecreto, ""},
	{"Instrucciones", ""}:                                {model.KindInstruccion, ""},
	{"Otra normativa", ""}:                               {model.KindOtra, ""},
}

// RegulationKind maps one two-level Tipo row of the portal onto the
// kind/subkind vocabulary of ARRANQUE §4 (S6). ok=false for a row outside
// the closed table: the caller stops with source_changed, never a guess
// (P-04).
func RegulationKind(kind0, kind1 string) (model.RegulationKind, string, bool) {
	row, ok := regsKindTable[regsKindKey{kind0: kind0, kind1: kind1}]
	if !ok {
		return "", "", false
	}
	return row.kind, row.subkind, true
}
