package watch

import (
	"fmt"
	"strings"
)

// Error is the typed failure the engine and the sinks return. The use-case
// layer maps the codes onto the §6.3 table of ARRANQUE: MissingCredential
// is a usage error (code 2) that names the variable, PendingSource is the
// honest «source not served yet» (code 2, naming the task), UnknownWatch is
// a not_found (code 4), and Delivery covers a sink that failed after its
// prerequisites were in place.
type Error struct {
	Code    ErrorCode
	Message string
}

// ErrorCode is the failure class the app layer maps onto §6.3.
type ErrorCode string

// The failure classes of the engine.
const (
	// ErrMissingCredential: a sink needs an environment variable that is not
	// set (D3: fail closed, nothing is sent through any other channel).
	ErrMissingCredential ErrorCode = "missing_credential"
	// ErrPendingSource: the kind is registered but its source is a pending
	// task (L3): watch run answers with the task name, never an invented
	// consultation.
	ErrPendingSource ErrorCode = "pending_source"
	// ErrUnknownWatch: the id does not name a saved vigilance (§6.3: 4).
	ErrUnknownWatch ErrorCode = "not_found"
	// ErrValidation: a spec the person wrote does not validate (§6.3: 2).
	ErrValidation ErrorCode = "usage"
	// ErrDelivery: the sink itself failed after its prerequisites were fine.
	ErrDelivery ErrorCode = "delivery"
)

// The pending kinds and the kinds without a probe share the failure class:
// both are the honest «nothing is consulted» (code 2, usage), with the
// message that says why.

// Error implements the error interface.
func (e *Error) Error() string { return e.Message }

// missingCredential builds the exact D3 sentence: the variable name, the
// sink and the promise that nothing was sent.
func missingCredential(variable, sink string) *Error {
	return &Error{
		Code: ErrMissingCredential,
		Message: fmt.Sprintf(
			"La vigilancia necesita la variable de entorno %s para el sink «%s», y no está definida. No se envía nada.",
			variable, sink),
	}
}

// pendingSource builds the closed answer of L3: the kind is registered, the
// source is not, and the task that brings it is named.
func pendingSource(kind Kind, task string) *Error {
	return &Error{
		Code: ErrPendingSource,
		Message: fmt.Sprintf(
			"La vigilancia «%s» está registrada, pero su fuente todavía no existe: llega con la tarea %s. No se consulta nada.",
			kind, task),
	}
}

// noteSource builds the closed answer of a kind whose task is done but whose
// source publishes nothing to watch (water, DIA-04): no probe is invented,
// the kind stays registered and the note says why nothing runs.
func noteSource(kind Kind, note string) *Error {
	return &Error{
		Code: ErrPendingSource,
		Message: fmt.Sprintf(
			"La vigilancia «%s» está registrada, pero no tiene sonda: %s. No se consulta nada.",
			kind, note),
	}
}

// delivery wraps a sink failure that is not a missing credential.
func delivery(sink, detail string) *Error {
	// The details are sentences, so they already end in a full stop: adding
	// another one showed «…: v %v..» to the person.
	detail = strings.TrimSuffix(detail, ".")
	return &Error{
		Code:    ErrDelivery,
		Message: fmt.Sprintf("El sink «%s» no pudo entregar el aviso: %s.", sink, detail),
	}
}
