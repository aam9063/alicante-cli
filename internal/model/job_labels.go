package model

// The closed vocabularies the cards and fichas of w3.alicante.es/rrhh publish,
// onto the tokens of the model. Oposiciones and bolsas are two listings of the
// same site with the same labels (SPIKE-04 §4 and §6), so the table lives here
// once: a label observed in one listing is known in both (OPO-05). The keys
// are verbatim, the misspelling «exámen» included.

var jobCallStateLabels = map[string]string{
	"Publicación bases":      JobCallStatePublicacionBases,
	"Plazo instancias":       JobCallStatePlazoInstancias,
	"Fin plazo instancias":   JobCallStateFinPlazoInstancias,
	"Listas provisionales":   JobCallStateListasProvisionales,
	"Listas definitivas":     JobCallStateListasDefinitivas,
	"Fecha primer exámen":    JobCallStateFechaPrimerExamen,
	"Calificación oposición": JobCallStateCalificacionOposicion,
	"Calificación global":    JobCallStateCalificacionGlobal,
}

var jobCallPhaseLabels = map[string]string{
	"Publicadas las bases de la convocatoria":           JobCallStatePublicacionBases,
	"Abierto el plazo de presentación de instancias":    JobCallStatePlazoInstancias,
	"Finalizado el plazo de presentación de instancias": JobCallStateFinPlazoInstancias,
	"Listas provisionales de admitidos y excluidos":     JobCallStateListasProvisionales,
	"Listas definitivas de admitidos y excluidos":       JobCallStateListasDefinitivas,
	"Lugar y fecha del primer ejercicio":                JobCallStateFechaPrimerExamen,
	"Lista de aprobados de la oposición":                JobCallStateCalificacionOposicion,
	"Calificación global de la convocatoria":            JobCallStateCalificacionGlobal,
}

var jobCallShiftLabels = map[string]JobCallShift{
	"Libre":                          ShiftLibre,
	"Libre-diversidad funcional":     ShiftLibreDiversidadFuncional,
	"Promoción Interna":              ShiftPromocionInterna,
	"Promoción Interadministrativa":  ShiftPromocionInteradministrativa,
	"Movilidad":                      ShiftMovilidad,
	"Estabilización":                 ShiftEstabilizacion,
	"Estabilización-diver.funcional": ShiftEstabilizacionDiversidadFuncional,
}

var jobCallAccessLabels = map[string]JobCallAccess{
	"Oposición":          AccessOposicion,
	"Concurso":           AccessConcurso,
	"Concurso-Oposición": AccessConcursoOposicion,
}

// JobCallStateOfLabel returns the state token of the «Estado» label of a card.
func JobCallStateOfLabel(label string) (string, bool) {
	token, ok := jobCallStateLabels[label]
	return token, ok
}

// JobCallStateOfPhase returns the state token of the «Fase actual» heading of
// a ficha.
func JobCallStateOfPhase(label string) (string, bool) {
	token, ok := jobCallPhaseLabels[label]
	return token, ok
}

// JobCallShiftOfLabel returns the shift token of the «Turno» label of a card.
func JobCallShiftOfLabel(label string) (JobCallShift, bool) {
	token, ok := jobCallShiftLabels[label]
	return token, ok
}

// JobCallAccessOfLabel returns the access token of the «Acceso» label of a
// card.
func JobCallAccessOfLabel(label string) (JobCallAccess, bool) {
	token, ok := jobCallAccessLabels[label]
	return token, ok
}
