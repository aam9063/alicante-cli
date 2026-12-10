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
