package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file holds the two cita writes of MCP-05 (owner decision
// 2026-12-18, superseding D-05): appointments_book and appointments_cancel.
// They are always registered (the CLI always has them), marked mutating
// (destructiveHint), and they NEVER read a confirm argument from the agent:
// the person's yes comes only through MCP elicitation, exactly like
// tramitar_click. After her yes the handler runs the same internal/app use
// case as the CLI — exactly one request, no retries — and without
// elicitation support it answers confirmation_required (2) naming the
// exact CLI command. The pending elicitation is one-shot and bound to the
// elicited operation (the same RES-01 pattern of tramitar_click): the
// server mints the state token, snapshots the operation arguments, and a
// forged or mismatched retry neither acts nor consumes the valid entry.

// appointmentsConfirmSchema is the form the person answers: one boolean she
// marks only after her sí.
var appointmentsConfirmSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "confirm": {
      "type": "boolean",
      "description": "Márcalo solo si la persona revisó el resumen de la cita y dijo sí."
    }
  },
  "required": ["confirm"],
  "additionalProperties": false
}`)

// appointmentsElicitationID is the id of the elicitation inside the
// input-required answer (SEP-2322).
const appointmentsElicitationID = "confirmar"

// appointmentBookArgs validates and reads the arguments of appointments_book:
// the same reader runs on the first pass, on the retry and in the server's
// pre-validation. A confirm of the agent is refused here as unknown,
// whatever its value.
func appointmentBookArgs(raw json.RawMessage) (app.BookQuery, error) {
	av, err := decodeArgs(raw)
	if err != nil {
		return app.BookQuery{}, err
	}
	if err := av.check("service", "date", "time", "profile", "from_file", "document_type"); err != nil {
		return app.BookQuery{}, err
	}
	service, err := readRequiredString(av, "service")
	if err != nil {
		return app.BookQuery{}, err
	}
	area, queue, err := serviceToken(service)
	if err != nil {
		return app.BookQuery{}, err
	}
	q := app.BookQuery{Area: area, Queue: queue}
	date, present, derr := av.date("date")
	if derr != nil {
		return app.BookQuery{}, derr
	}
	if !present || date == nil {
		return app.BookQuery{}, usagef("Falta el argumento «date»: el día del hueco, AAAA-MM-DD.")
	}
	q.Date = *date
	timeText, err := readRequiredString(av, "time")
	if err != nil {
		return app.BookQuery{}, err
	}
	clock, cerr := model.ParseClock(timeText)
	if cerr != nil {
		return app.BookQuery{}, usagef("La hora «time» %q no es válida: usa el formato HH:MM.", timeText)
	}
	q.Time = clock
	if q.Profile, _, err = av.str("profile"); err != nil {
		return app.BookQuery{}, err
	}
	if q.FromFile, _, err = av.str("from_file"); err != nil {
		return app.BookQuery{}, err
	}
	if q.Type, _, err = av.str("document_type"); err != nil {
		return app.BookQuery{}, err
	}
	return q, nil
}

// appointmentCancelArgs validates and reads the arguments of
// appointments_cancel; a confirm of the agent is refused as unknown.
func appointmentCancelArgs(raw json.RawMessage) (app.CancelQuery, error) {
	av, err := decodeArgs(raw)
	if err != nil {
		return app.CancelQuery{}, err
	}
	if err := av.check("code", "document", "document_type"); err != nil {
		return app.CancelQuery{}, err
	}
	q := app.CancelQuery{}
	if q.Code, err = readRequiredString(av, "code"); err != nil {
		return app.CancelQuery{}, err
	}
	if q.Document, err = readRequiredString(av, "document"); err != nil {
		return app.CancelQuery{}, err
	}
	if q.Type, _, err = av.str("document_type"); err != nil {
		return app.CancelQuery{}, err
	}
	return q, nil
}

// appointmentBookOp snapshots the booking the person is shown: the server
// requires an exact match on the retry so a token issued for one booking
// can never execute another the person did not see. The snapshot carries the
// arguments AND the resolved person fields of the summary preview (JD-A-002):
// the profiles file is re-read on the write, so if its person data changed
// between the preview and the retry the snapshot differs and the retry is a
// fresh first pass that sends nothing. Everything travels hashed so no
// personal datum sits in the pending registry.
func appointmentBookOp(q app.BookQuery, preview app.BookResult) elicitedOp {
	p := preview.Person
	payload := strings.Join([]string{
		"appointments_book", q.Area, q.Queue, q.Date.String(), string(q.Time), q.Profile, q.FromFile, q.Type,
		preview.ServiceName, preview.Office,
		p.Document, string(p.DocumentType), p.GivenName, p.FamilyName, p.SecondFamily, p.Phone, p.Email, p.Reason,
	}, "\x00")
	sum := sha256.Sum256([]byte(payload))
	return elicitedOp{Session: "appointments_book", Text: hex.EncodeToString(sum[:])}
}

// appointmentCancelOp snapshots the cancellation the person is shown.
func appointmentCancelOp(q app.CancelQuery) elicitedOp {
	payload := strings.Join([]string{
		"appointments_cancel", q.Code, q.Document, q.Type,
	}, "\x00")
	sum := sha256.Sum256([]byte(payload))
	return elicitedOp{Session: "appointments_cancel", Text: hex.EncodeToString(sum[:])}
}

// cliBookCommand renders the exact CLI command the person runs herself when
// the client has no elicitation.
func cliBookCommand(q app.BookQuery) string {
	parts := []string{
		"alicante", "cita", "reservar", q.Area + "-" + q.Queue,
		"--date", q.Date.String(), "--time", string(q.Time),
	}
	if q.Profile != "" {
		parts = append(parts, "--profile", cliQuote(q.Profile))
	} else if q.FromFile != "" {
		parts = append(parts, "--from-file", cliQuote(q.FromFile))
	}
	if q.Type != "" {
		parts = append(parts, "--document-type", cliQuote(q.Type))
	}
	parts = append(parts, "--confirm")
	return strings.Join(parts, " ")
}

// cliCancelCommand renders the exact CLI command the person runs herself.
func cliCancelCommand(q app.CancelQuery) string {
	parts := []string{
		"alicante", "cita", "anular", "--code", cliQuote(q.Code),
		"--document", cliQuote(q.Document),
	}
	if q.Type != "" {
		parts = append(parts, "--document-type", cliQuote(q.Type))
	}
	parts = append(parts, "--confirm")
	return strings.Join(parts, " ")
}

// appointmentBookMessage is the summary the person sees before her sí: the
// gestión and its office, the date and time, and the document masked the
// way the CLI masks it. Never the clear document.
func appointmentBookMessage(res app.BookResult, q app.BookQuery) string {
	service := res.ServiceName
	if service == "" {
		service = "gestión"
	}
	service += " (" + res.AreaID + "-" + res.QueueID + ")"
	office := res.Office
	if office == "" {
		office = "-"
	}
	return fmt.Sprintf(
		"Reserva de cita: %s, el %s a las %s, oficina %s, documento %s. Marca confirm solo tras el sí de la persona; si lo prefiere, ella lo hace desde la CLI: %s.",
		service, res.Date.String(), string(res.Time), office, res.Person.Document, cliBookCommand(q))
}

// appointmentCancelMessage is the summary the person sees before her sí:
// the code and the document masked the way the CLI masks it.
func appointmentCancelMessage(res app.CancelResult) string {
	return fmt.Sprintf(
		"Anulación de cita: código %s, documento %s. Marca confirm solo tras el sí de la persona; si lo prefiere, ella lo hace desde la CLI: alicante cita anular --code %s --document <DOCUMENTO> --confirm.",
		res.Code, res.DocumentMasked, cliQuote(res.Code))
}

// toolAppointmentsBook registers appointments_book: always present, mutating,
// with the elicitation safeguard and no confirm argument.
func toolAppointmentsBook(a *app.App) Tool {
	return Tool{
		Name:        "appointments_book",
		Description: "Reserva una cita previa para una gestión y un hueco con el perfil de la persona. Exige el sí de la persona por elicitation de MCP con el resumen (gestión, fecha, hora, oficina y el documento enmascarado): nunca acepta un argumento confirm del agente. Si tu cliente no soporta elicitation responde confirmation_required y el agente le pide a la persona que ejecute el `cita reservar … --confirm` en la CLI. Tras el sí se envía exactamente una petición, sin reintentos. El perfil es un perfil guardado (`profile`) o un fichero de perfil (`from_file`), excluyentes.",
		InputSchema: objectSchema([]string{"service", "date", "time"}, map[string]prop{
			"service":       stringProp("la gestión en la forma ÁREA-COLA (por ejemplo R-A)"),
			"date":          dateProp("el día del hueco, AAAA-MM-DD"),
			"time":          stringProp("la hora del hueco, HH:MM"),
			"profile":       stringProp("el nombre del perfil guardado con los datos de la persona"),
			"from_file":     stringProp("ruta de un fichero de perfil TOML con un único perfil"),
			"document_type": enumProp("el tipo de documento del perfil", "NIF", "NIE", "PASAPORTE", "CIF"),
		}),
		Mutating:       true,
		SessionHandler: appointmentsBookHandler(a),
		sessionArgs: func(raw json.RawMessage) error {
			_, err := appointmentBookArgs(raw)
			return err
		},
		sessionOp: func(ctx context.Context, raw json.RawMessage) (elicitedOp, error) {
			q, err := appointmentBookArgs(raw)
			if err != nil {
				return elicitedOp{}, err
			}
			preview, err := a.AppointmentBook(ctx, q)
			if err != nil {
				return elicitedOp{}, err
			}
			return appointmentBookOp(q, preview), nil
		},
	}
}

// toolAppointmentsCancel registers appointments_cancel: always present,
// mutating, with the elicitation safeguard and no confirm argument.
func toolAppointmentsCancel(a *app.App) Tool {
	return Tool{
		Name:        "appointments_cancel",
		Description: "Anula una cita previa ya reservada con su código y el documento con el que se reservó. Exige el sí de la persona por elicitation de MCP con el resumen (código y documento enmascarado): nunca acepta un argumento confirm del agente. Si tu cliente no soporta elicitation responde confirmation_required y el agente le pide a la persona que ejecute el `cita anular … --confirm` en la CLI. Tras el sí se envía exactamente una petición, sin reintentos.",
		InputSchema: objectSchema([]string{"code", "document"}, map[string]prop{
			"code":          stringProp("el código de la cita (lo dio la reserva)"),
			"document":      stringProp("el documento con el que se reservó la cita (DNI, NIE, pasaporte o CIF)"),
			"document_type": enumProp("el tipo de documento", "NIF", "NIE", "PASAPORTE", "CIF"),
		}),
		Mutating:       true,
		SessionHandler: appointmentsCancelHandler(a),
		sessionArgs: func(raw json.RawMessage) error {
			_, err := appointmentCancelArgs(raw)
			return err
		},
		sessionOp: func(_ context.Context, raw json.RawMessage) (elicitedOp, error) {
			q, err := appointmentCancelArgs(raw)
			if err != nil {
				return elicitedOp{}, err
			}
			return appointmentCancelOp(q), nil
		},
	}
}

// appointmentsBookHandler asks the person for her yes by elicitation and,
// only after it, runs the same AppointmentBook use case as the CLI with
// Confirm true.
func appointmentsBookHandler(a *app.App) SessionHandler {
	return func(ctx context.Context, raw json.RawMessage, call CallSession) (ToolResult, error) {
		q, err := appointmentBookArgs(raw)
		if err != nil {
			return errorResult(err), nil
		}
		if len(call.InputResponses) > 0 {
			return appointmentsBookAfterElicitation(ctx, a, call, q)
		}
		if call.Session == nil || !call.Session.SupportsElicitation() {
			return errorResult(errs.Newf(errs.TypeConfirmationRequired,
				"Reservar una cita exige el sí de la persona, pero tu cliente MCP no soporta la elicitation. Pídele que ejecute en la CLI: %s (tras revisar el resumen).",
				cliBookCommand(q))), nil
		}
		// The simulation validates everything (gestión, perfil, motivo) and
		// builds the masked summary the person reviews; it sends nothing.
		preview, err := a.AppointmentBook(ctx, q)
		if err != nil {
			return errorResult(err), nil
		}
		message := appointmentBookMessage(preview, q)
		op := appointmentBookOp(q, preview)
		return ToolResult{
			InputRequests: mcp.InputRequestMap{
				appointmentsElicitationID: &mcp.ElicitParams{
					Message:         message,
					RequestedSchema: appointmentsConfirmSchema,
				},
			},
			RequestState: message,
			elicitedOp:   &op,
		}, nil
	}
}

// appointmentsBookAfterElicitation is the honored retry of the booking: the
// answer of the person arrives in InputResponses. Accept with the boolean
// marked sends exactly one request; anything else sends nothing.
func appointmentsBookAfterElicitation(ctx context.Context, a *app.App, call CallSession, q app.BookQuery) (ToolResult, error) {
	el, ok := call.InputResponses[appointmentsElicitationID].(*mcp.ElicitResult)
	if !ok {
		return errorResult(errs.Newf(errs.TypeConfirmationRequired,
			"La reserva necesita el sí de la persona, pero la respuesta de la elicitation no llegó con la llamada repetida. Pídele que ejecute en la CLI: %s.",
			cliBookCommand(q))), nil
	}
	if el.Action == "accept" {
		if confirm, ok := el.Content["confirm"].(bool); ok && confirm {
			q.Confirm = true
			res, err := a.AppointmentBook(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			items := []any{}
			if res.Cita != nil {
				items = append(items, *res.Cita)
			}
			return successResult(res.Meta, items)
		}
	}
	return errorResult(errs.Newf(errs.TypeConfirmationRequired,
		"La persona no ha confirmado la reserva: no se ha enviado nada. Pídele que ejecute en la CLI: %s.",
		cliBookCommand(q))), nil
}

// appointmentsCancelHandler asks the person for her yes by elicitation and,
// only after it, runs the same AppointmentCancel use case as the CLI with
// Confirm true.
func appointmentsCancelHandler(a *app.App) SessionHandler {
	return func(ctx context.Context, raw json.RawMessage, call CallSession) (ToolResult, error) {
		q, err := appointmentCancelArgs(raw)
		if err != nil {
			return errorResult(err), nil
		}
		if len(call.InputResponses) > 0 {
			return appointmentsCancelAfterElicitation(ctx, a, call, q)
		}
		if call.Session == nil || !call.Session.SupportsElicitation() {
			return errorResult(errs.Newf(errs.TypeConfirmationRequired,
				"Anular una cita exige el sí de la persona, pero tu cliente MCP no soporta la elicitation. Pídele que ejecute en la CLI: %s (tras revisar el resumen).",
				cliCancelCommand(q))), nil
		}
		// The simulation validates code, document and type without sending.
		preview, err := a.AppointmentCancel(ctx, q)
		if err != nil {
			return errorResult(err), nil
		}
		message := appointmentCancelMessage(preview)
		op := appointmentCancelOp(q)
		return ToolResult{
			InputRequests: mcp.InputRequestMap{
				appointmentsElicitationID: &mcp.ElicitParams{
					Message:         message,
					RequestedSchema: appointmentsConfirmSchema,
				},
			},
			RequestState: message,
			elicitedOp:   &op,
		}, nil
	}
}

// appointmentsCancelAfterElicitation is the honored retry of the
// cancellation.
func appointmentsCancelAfterElicitation(ctx context.Context, a *app.App, call CallSession, q app.CancelQuery) (ToolResult, error) {
	el, ok := call.InputResponses[appointmentsElicitationID].(*mcp.ElicitResult)
	if !ok {
		return errorResult(errs.Newf(errs.TypeConfirmationRequired,
			"La anulación necesita el sí de la persona, pero la respuesta de la elicitation no llegó con la llamada repetida. Pídele que ejecute en la CLI: %s.",
			cliCancelCommand(q))), nil
	}
	if el.Action == "accept" {
		if confirm, ok := el.Content["confirm"].(bool); ok && confirm {
			q.Confirm = true
			res, err := a.AppointmentCancel(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			items := []any{}
			if res.Cita != nil {
				items = append(items, *res.Cita)
			}
			return successResult(res.Meta, items)
		}
	}
	return errorResult(errs.Newf(errs.TypeConfirmationRequired,
		"La persona no ha confirmado la anulación: no se ha anulado nada. Pídele que ejecute en la CLI: %s.",
		cliCancelCommand(q))), nil
}

// appointmentWriteTools lists the two cita writes in registration order;
// the registry registers them always, with or without --allow-tramitar.
func appointmentWriteTools() []func(*app.App) Tool {
	return []func(*app.App) Tool{
		toolAppointmentsBook,
		toolAppointmentsCancel,
	}
}
