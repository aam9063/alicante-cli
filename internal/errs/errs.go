// Package errs defines the typed errors of alicante-cli, their stable exit
// codes (ARRANQUE §6.3) and the JSON error envelope. Errors are data: the
// caller decides what goes to stdout (the envelope) and what goes to stderr
// (the Detail field), and nothing here touches a stream it was not given.
//
// The package depends only on internal/output, for the handoff object of §6.4.
// Exit code 130 (CodeInterrupted) carries no envelope: the process was
// interrupted by a signal and nothing but the signal goes out.
package errs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aam9063/alicante-cli/internal/output"
)

// Type is the stable error type name used in the JSON envelope and in the
// exit-code table of ARRANQUE §6.3.
type Type string

// Error types, one per row of the §6.3 table.
const (
	TypeInternal             Type = "internal"
	TypeUsage                Type = "usage"
	TypeCancelled            Type = "cancelled"
	TypeConfirmationRequired Type = "confirmation_required"
	TypePhoneOnly            Type = "phone_only"
	TypeForbiddenField       Type = "forbidden_field"
	TypeSignatureButton      Type = "signature_button"
	TypeOutsideSede          Type = "outside_sede"
	TypeAuthRequired         Type = "auth_required"
	TypePersonActionRequired Type = "person_action_required"
	TypeNotFound             Type = "not_found"
	TypeRateLimited          Type = "rate_limited"
	TypeBlocked              Type = "blocked"
	TypeUpstreamUnavailable  Type = "upstream_unavailable"
	TypeNetwork              Type = "network"
	TypeSourceUnavailable    Type = "source_unavailable"
	TypeBrowserUnavailable   Type = "browser_unavailable"
	TypeSourceChanged        Type = "source_changed"
)

// Exit codes without an error type of their own.
const (
	// CodeInterrupted is the exit code for a process interrupted by a signal
	// (128 + SIGINT); it has no error type and it carries no JSON envelope.
	CodeInterrupted = 130
)

// internalMessage is the only message an internal error shows in JSON: the
// real cause goes to stderr, not to agents or logs of third parties.
const internalMessage = "Error inesperado."

// ExitCode maps an error type to its stable exit code per §6.3. An unknown
// type is treated as internal.
func ExitCode(t Type) int {
	switch t {
	case TypeInternal:
		return 1
	case TypeUsage, TypeCancelled, TypeConfirmationRequired, TypePhoneOnly,
		TypeForbiddenField, TypeSignatureButton, TypeOutsideSede:
		return 2
	case TypeAuthRequired, TypePersonActionRequired:
		return 3
	case TypeNotFound:
		return 4
	case TypeRateLimited, TypeBlocked, TypeUpstreamUnavailable:
		return 5
	case TypeNetwork, TypeSourceUnavailable, TypeBrowserUnavailable:
		return 6
	case TypeSourceChanged:
		return 7
	default:
		return 1
	}
}

// knownType reports whether t is one of the types catalogued in the §6.3
// table. Anything else is treated like internal: generic message, no handoff,
// exit code 1.
func knownType(t Type) bool {
	switch t {
	case TypeInternal, TypeUsage, TypeCancelled, TypeConfirmationRequired,
		TypePhoneOnly, TypeForbiddenField, TypeSignatureButton, TypeOutsideSede,
		TypeAuthRequired, TypePersonActionRequired, TypeNotFound,
		TypeRateLimited, TypeBlocked, TypeUpstreamUnavailable,
		TypeNetwork, TypeSourceUnavailable, TypeBrowserUnavailable,
		TypeSourceChanged:
		return true
	default:
		return false
	}
}

// Error is a typed, user-facing error. Message is in Spanish and can be shown
// to a person; Detail is for stderr diagnostics only and never reaches the
// JSON envelope.
type Error struct {
	Type    Type
	Message string
	Detail  string
	Handoff *output.Handoff
}

// New builds a typed error with a Spanish message.
func New(t Type, message string) *Error {
	return &Error{Type: t, Message: message}
}

// Newf builds a typed error with a formatted Spanish message.
func Newf(t Type, format string, args ...any) *Error {
	return &Error{Type: t, Message: fmt.Sprintf(format, args...)}
}

// Error implements the error interface with the message, so text-mode
// diagnostics read like a sentence and not like a debug dump.
func (e *Error) Error() string {
	if e.Message == "" {
		return string(e.Type)
	}
	return e.Message
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Type     string          `json:"type"`
	Message  string          `json:"message"`
	ExitCode int             `json:"exit_code"`
	Handoff  *output.Handoff `json:"handoff,omitempty"`
}

// JSON renders the §6.3 envelope, compact on one line with a trailing
// newline. For internal and for any type outside the §6.3 table the message
// is always the generic one and no handoff, URL or instruction is ever
// serialized; the Detail field is never serialized either. A nil error
// renders the internal envelope instead of panicking.
func JSON(w io.Writer, e *Error) error {
	if e == nil {
		e = New(TypeInternal, "")
	}
	message := e.Message
	handoff := e.Handoff
	if e.Type == TypeInternal || !knownType(e.Type) {
		message = internalMessage
		handoff = nil
	}
	body := errorEnvelope{Error: errorBody{
		Type:     string(e.Type),
		Message:  message,
		ExitCode: ExitCode(e.Type),
		Handoff:  handoff,
	}}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(body); err != nil {
		return fmt.Errorf("errs: encoding error envelope: %w", err)
	}
	_, err := w.Write(buf.Bytes())
	return err
}
