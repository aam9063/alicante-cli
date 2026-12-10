package model

import "time"

// JobCallShift is the shift of a job call (ARRANQUE §4, SRC-OPO). The set is
// open: libre, promocion_interna, movilidad, estabilizacion,
// diversidad_funcional...
type JobCallShift string

// The shifts named by ARRANQUE §4.
const (
	ShiftLibre               JobCallShift = "libre"
	ShiftPromocionInterna    JobCallShift = "promocion_interna"
	ShiftMovilidad           JobCallShift = "movilidad"
	ShiftEstabilizacion      JobCallShift = "estabilizacion"
	ShiftDiversidadFuncional JobCallShift = "diversidad_funcional"
)

// The extra shifts the source of SRC-OPO actually publishes (SPIKE-04 §7):
// «Promoción Interadministrativa» is its own shift, not promotion internal,
// and «Libre-diversidad funcional» / «Estabilización-diver.funcional» are a
// shift compounded with the disability quota. The single shift field keeps
// the compound as one token, so the source value is never rewritten into a
// different turn.
const (
	ShiftPromocionInteradministrativa      JobCallShift = "promocion_interadministrativa"
	ShiftLibreDiversidadFuncional          JobCallShift = "libre_diversidad_funcional"
	ShiftEstabilizacionDiversidadFuncional JobCallShift = "estabilizacion_diversidad_funcional"
)

// The publication states of a job call as the source publishes them
// (SPIKE-04 §4), as normalized tokens. The source prints Spanish labels,
// misspelling included («Fecha primer exámen»); the tokens drop the accent
// of the misspelling and the mapping of every observed label lives in
// internal/source/oposiciones.
const (
	JobCallStatePublicacionBases      = "publicacion_bases"
	JobCallStatePlazoInstancias       = "plazo_instancias"
	JobCallStateFinPlazoInstancias    = "fin_plazo_instancias"
	JobCallStateListasProvisionales   = "listas_provisionales"
	JobCallStateListasDefinitivas     = "listas_definitivas"
	JobCallStateFechaPrimerExamen     = "fecha_primer_examen"
	JobCallStateCalificacionOposicion = "calificacion_oposicion"
	JobCallStateCalificacionGlobal    = "calificacion_global"
)

// JobCallStates lists every publication state, in the order the process
// follows, for the filter messages that name the valid values.
func JobCallStates() []string {
	return []string{
		JobCallStatePublicacionBases,
		JobCallStatePlazoInstancias,
		JobCallStateFinPlazoInstancias,
		JobCallStateListasProvisionales,
		JobCallStateListasDefinitivas,
		JobCallStateFechaPrimerExamen,
		JobCallStateCalificacionOposicion,
		JobCallStateCalificacionGlobal,
	}
}

// JobCallAccess is how candidates enter the selection process (ARRANQUE §4).
type JobCallAccess string

// The access types of a job call.
const (
	AccessOposicion         JobCallAccess = "oposicion"
	AccessConcurso          JobCallAccess = "concurso"
	AccessConcursoOposicion JobCallAccess = "concurso_oposicion"
)

// JobCallStatus is one status change of a job call, as the source publishes
// it (publicación de bases, plazo de instancias, listas provisionales...).
type JobCallStatus struct {
	Status string     `json:"status"`
	Date   *time.Time `json:"date"`
}

// JobCall is a call for public employment (ARRANQUE §4, SRC-OPO). Group
// follows the source vocabulary (A1...OAP); Status follows the source
// publication states.
type JobCall struct {
	Base
	Year          int             `json:"year"`
	NConv         *string         `json:"nconv"`
	IDConv        *string         `json:"idconv"`
	Title         string          `json:"title"`
	Group         *string         `json:"group"`
	Shift         *JobCallShift   `json:"shift"`
	Seats         *int            `json:"seats"`
	Access        *JobCallAccess  `json:"access"`
	Status        string          `json:"status"`
	StatusHistory []JobCallStatus `json:"status_history"`
	Documents     []DocumentRef   `json:"documents"`
}

func (JobCall) isEntity() {}
