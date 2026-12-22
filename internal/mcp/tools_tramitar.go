package mcp

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file holds the six tramitar tools of MCP-04 (§9, D-16): they exist
// only with --allow-tramitar (the registry refuses to register them
// without it) and every one of them is a thin adapter over internal/app —
// the use cases own the catalog, the session store and the safeguards, and
// this file decides nothing of the policy. tramitar_plan, tramitar_status
// and tramitar_shot are read tools; tramitar_start, tramitar_fill and
// tramitar_click are the mutating ones (destructiveHint), and
// tramitar_click asks the person for its confirmation by elicitation, not
// by an argument of the agent. No answer ever carries the connection URL
// of the browser (safeguard 7): the use cases never put it in one.

// tramitarConfirmSchema is the form the person answers: one boolean that
// she marks only after her sí. Only top-level properties, as the
// elicitation of the protocol asks.
var tramitarConfirmSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "confirm": {
      "type": "boolean",
      "description": "Márcalo solo si la persona revisó la captura de lo que se va a presentar y dijo sí."
    }
  },
  "required": ["confirm"],
  "additionalProperties": false
}`)

// tramitarElicitationID is the id of the elicitation inside the
// input-required answer of a presenting click (SEP-2322).
const tramitarElicitationID = "confirmar"

// toolTramitarPlan plans one trámite for the browser of the caller (§5.5).
func toolTramitarPlan(a *app.App) Tool {
	return Tool{
		Name:        "tramitar_plan",
		Description: "El plan de un trámite del modo tramitar para el navegador de quien llama (none, agent, cli o auto): los pasos, los dominios de identificación y de la sede, lo que la persona debe tener a mano y las diez salvaguardas. El identificador sale de procedures_search o de `procedures do list` de la CLI; un identificador desconocido responde not_found (4) con los identificadores disponibles.",
		InputSchema: objectSchema([]string{"id"}, map[string]prop{
			"id":      stringProp("el identificador del trámite (por ejemplo empadronamiento-certificado)"),
			"browser": enumProp("el navegador de quien llama: none (handoff para la persona), agent (el agente mueve su propio navegador), cli (el CLI conduce la sesión con tramitar_start/status/fill/shot/click) o auto (por defecto)", "none", "agent", "cli", "auto"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("id", "browser"); err != nil {
				return errorResult(err), nil
			}
			q := app.TramitarPlanQuery{}
			if q.ID, err = readRequiredString(av, "id"); err != nil {
				return errorResult(err), nil
			}
			if q.Browser, _, err = av.str("browser"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.TramitarPlan(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Plan})
		},
	}
}

// toolTramitarStatus reads a session live (safeguard 1: nothing is read on
// an identification page; the use case decides, not this file).
func toolTramitarStatus(a *app.App) Tool {
	return Tool{
		Name:        "tramitar_status",
		Description: "El estado en vivo de una sesión de tramitar abierta con tramitar_start: la fase (identification, form, signature, receipt, page u outside) con lo que toca ahora y lo que le toca a la persona, y en fase de formulario los campos y los botones de la página. La URL de conexión del navegador nunca sale.",
		InputSchema: objectSchema([]string{"session"}, map[string]prop{
			"session": stringProp("el identificador de la sesión (el que devolvió tramitar_start)"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("session"); err != nil {
				return errorResult(err), nil
			}
			q := app.TramitarSessionQuery{}
			if q.Session, err = readRequiredString(av, "session"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.TramitarStatus(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res})
		},
	}
}

// toolTramitarShot takes a capture of the page (safeguard 1 and 6 belong to
// the guard of the driver the use case drives).
func toolTramitarShot(a *app.App) Tool {
	return Tool{
		Name:        "tramitar_shot",
		Description: "Una captura de la página de una sesión de tramitar, para que la persona revise lo que se va a presentar antes de su sí. En un dominio de identificación o fuera de la sede el guard la rechaza; la captura se guarda dentro del directorio de la sesión.",
		InputSchema: objectSchema([]string{"session"}, map[string]prop{
			"session": stringProp("el identificador de la sesión (el que devolvió tramitar_start)"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("session"); err != nil {
				return errorResult(err), nil
			}
			q := app.TramitarSessionQuery{}
			if q.Session, err = readRequiredString(av, "session"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.TramitarShot(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Action})
		},
	}
}

// toolTramitarStart opens a session (a write: destructiveHint).
func toolTramitarStart(a *app.App) Tool {
	return Tool{
		Name:        "tramitar_start",
		Description: "Abre una sesión de tramitar en el navegador del CLI para un trámite del catálogo y responde el identificador con el que siguen tramitar_status, tramitar_fill, tramitar_shot y tramitar_click. La persona se identifica y firma en la ventana, no el agente; la URL de conexión del navegador nunca sale en la respuesta.",
		InputSchema: objectSchema([]string{"id"}, map[string]prop{
			"id":          stringProp("el identificador del trámite (sale de procedures_search o de `procedures do list` de la CLI)"),
			"provider":    enumProp("el proveedor del navegador: local (un Chrome que abre el CLI), cdp (un navegador ya abierto, con su endpoint en ALICANTE_BROWSER_CDP) o browserbase (se acepta pero no se ofrece navegador remoto ni se tramita por ti: responde browser_unavailable (6) y remite a local, cdp o el handoff)", "local", "cdp", "browserbase"),
			"ttl_minutes": intProp("la caducidad de la sesión en minutos, de 5 a 60 (20 por defecto)"),
		}),
		Mutating: true,
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("id", "provider", "ttl_minutes"); err != nil {
				return errorResult(err), nil
			}
			q := app.TramitarStartQuery{}
			if q.ID, err = readRequiredString(av, "id"); err != nil {
				return errorResult(err), nil
			}
			if q.Provider, _, err = av.str("provider"); err != nil {
				return errorResult(err), nil
			}
			if q.TTLMinutes, _, err = av.integer("ttl_minutes"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.TramitarStart(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Session})
		},
	}
}

// toolTramitarFill writes the confirmed data of --data into the fields of
// the page (a write: destructiveHint; the forbidden fields are the
// person's, and the guard of the use case refuses them).
func toolTramitarFill(a *app.App) Tool {
	return Tool{
		Name:        "tramitar_fill",
		Description: "Escribe en los campos del formulario de una sesión de tramitar los datos que la persona confirmó, en el orden dado: cada clave de data es la ref o la etiqueta de un campo que salió en tramitar_status. Nunca escribe en campos de contraseña, PIN, OTP, tarjeta o IBAN (forbidden_field): esos los pone la persona en la ventana, y adjuntar archivos también. Los valores no se devuelven nunca.",
		InputSchema: objectSchema([]string{"session", "data"}, map[string]prop{
			"session": stringProp("el identificador de la sesión (el que devolvió tramitar_start)"),
			"data":    prop{typ: "object", desc: "objeto JSON con los campos y sus valores: las claves son las refs o las etiquetas de los campos que salieron en tramitar_status, y los valores son los textos a escribir"},
		}),
		Mutating: true,
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("session", "data"); err != nil {
				return errorResult(err), nil
			}
			q := app.TramitarFillQuery{}
			if q.Session, err = readRequiredString(av, "session"); err != nil {
				return errorResult(err), nil
			}
			// The object of data crosses as raw JSON, in the order the
			// client wrote its keys: the fields are filled in that order
			// and the first policy rejection stops the rest.
			if q.Data, err = orderedObjectArg(raw, "data"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.TramitarFill(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Action})
		},
	}
}

// orderedObjectArg reads one object argument keeping the order of its keys,
// as the JSON text the use case parses. A missing argument or a JSON null
// is a usage error; a value that is not an object reaches the use case,
// which answers its own usage error for it.
func orderedObjectArg(raw json.RawMessage, name string) (string, error) {
	var ordered map[string]json.RawMessage
	if err := json.Unmarshal(raw, &ordered); err != nil {
		// decodeArgs already rejected an invalid object; this decode only
		// fails the same way, so it keeps being a usage answer.
		return "", usagef("Los argumentos de la herramienta no son un objeto JSON válido.")
	}
	dataRaw, present := ordered[name]
	if !present || len(dataRaw) == 0 || string(dataRaw) == "null" {
		return "", usagef("Falta el argumento «%s»: pasa un objeto JSON {\"campo\": \"valor\"}.", name)
	}
	return string(dataRaw), nil
}

// toolTramitarClick presses one button of a session (a write:
// destructiveHint), asking the person for the confirmation of a presenting
// button by elicitation — never by an argument of the agent.
func toolTramitarClick(a *app.App) Tool {
	return Tool{
		Name:        "tramitar_click",
		Description: "Pulsa una vez el botón de una sesión de tramitar cuyo texto salió en tramitar_status. Un botón que presenta el trámite exige el sí de la persona: se le pregunta por elicitation de MCP con la captura de lo que se va a presentar, nunca con un argumento confirm del agente; si tu cliente no soporta elicitation, la herramienta responde confirmation_required y el agente le pide a la persona que ejecute el `click --confirm` en la CLI. Un botón de firma (Firmar, AutoFirma, Cl@ve Firma, Sign) no se pulsa nunca: signature_button. Sin reintentos: un clic que no cambia la página se para.",
		InputSchema: objectSchema([]string{"session", "text"}, map[string]prop{
			"session": stringProp("el identificador de la sesión (el que devolvió tramitar_start)"),
			"text":    stringProp("el texto del botón, tal como salió en tramitar_status"),
		}),
		Mutating:       true,
		SessionHandler: tramitarClickHandler(a),
		sessionArgs: func(raw json.RawMessage) error {
			_, err := tramitarClickArgs(raw)
			return err
		},
		// The operation this call names, the same reader the handler runs:
		// the server snapshots it when it issues the elicitation and
		// requires the exact match on the retry (JD-A-001), so a token
		// issued for one click can never press a button of another session,
		// or another button, that the person was not shown.
		sessionOp: func(_ context.Context, raw json.RawMessage) (elicitedOp, error) {
			q, err := tramitarClickArgs(raw)
			if err != nil {
				return elicitedOp{}, err
			}
			return elicitedOp{Session: q.Session, Text: q.Text}, nil
		},
	}
}

// tramitarClickArgs validates and reads the arguments of the click: the
// same reader on the first pass and on a retry. The server runs it on a
// retry before consuming the pending elicitation (JD-A-R2-002), so an
// invalid-argument retry answers its usage error without burning the
// confirmation the person already gave; the valid retry with the same
// state token still presses once. A confirm of the agent is refused here
// as unknown, whatever its value (S2, S7).
func tramitarClickArgs(raw json.RawMessage) (app.TramitarClickQuery, error) {
	av, err := decodeArgs(raw)
	if err != nil {
		return app.TramitarClickQuery{}, err
	}
	if err := av.check("session", "text"); err != nil {
		return app.TramitarClickQuery{}, err
	}
	q := app.TramitarClickQuery{}
	if q.Session, err = readRequiredString(av, "session"); err != nil {
		return app.TramitarClickQuery{}, err
	}
	if q.Text, err = readRequiredString(av, "text"); err != nil {
		return app.TramitarClickQuery{}, err
	}
	return q, nil
}

// tramitarClickHandler is the session handler of the click: the sí of the
// person crosses the elicitation of the MCP connection, never an argument
// (S2, S7). At protocol 2026-07-28 the server cannot start a request while
// serving one (SEP-2322), so the flow is:
//
//  1. A first pass without confirm: a navigation button goes through; a
//     presenting one is refused with the capture of what would be
//     presented, and nothing is pressed.
//  2. A client that declared no elicitation capability gets
//     confirmation_required (2) with the CLI command the person runs.
//  3. Otherwise an input-required answer asks the elicitation (SEP-2322);
//     the client fulfils it — its elicitation handler asks the person —
//     and retries the call with the answer and the state token the server
//     handed. The server honors the answers of a retry only against the
//     pending one-shot elicitation it left behind, and only when the retry
//     names the operation the person was shown — the same session id and
//     the same button text, exact match (JD-A-001): a retry for another
//     session or another button is a fresh first pass, it is never pressed
//     with an answer given to a click the person did not see, and it does
//     not consume the pending elicitation. A call that arrives with
//     answers but no matching pending one is a fresh first pass too, and
//     the elicitation is asked again instead of anything pressed.
//  4. The honored retry reads the answer: accept with the boolean marked
//     presses the button once, anything else refuses with nothing
//     pressed.
//
// The classification of the button is the guard of the use case: this file
// decides nothing of the policy.
func tramitarClickHandler(a *app.App) SessionHandler {
	return func(ctx context.Context, raw json.RawMessage, call CallSession) (ToolResult, error) {
		q, err := tramitarClickArgs(raw)
		if err != nil {
			return errorResult(err), nil
		}
		// A retry after an input-required answer: the elicitation is already
		// answered, so the click goes straight to its verdict — no new pass
		// and no new elicitation.
		if len(call.InputResponses) > 0 {
			return tramitarClickAfterElicitation(ctx, a, call, q)
		}
		// First pass without confirm: a navigation button goes through; a
		// presenting one is refused (nothing pressed) and the use case
		// attaches the capture of what would be presented to its error.
		res, err := a.TramitarClick(ctx, app.TramitarClickQuery{
			Session: q.Session,
			Text:    q.Text,
			Confirm: false,
		})
		if err == nil {
			return successResult(res.Meta, []any{res.Action})
		}
		e, ok := err.(*errs.Error)
		if !ok {
			return errorResult(err), nil
		}
		switch e.Type {
		case errs.TypeSignatureButton:
			// Safeguard 3: a signature button is never pressed, here or
			// anywhere; the refusal is the answer, no elicitation.
			return errorResult(e), nil
		case errs.TypeConfirmationRequired:
			// Safeguard 4: the button presents; the person decides, through
			// elicitation when the client supports it, through the CLI
			// command otherwise.
			if call.Session == nil || !call.Session.SupportsElicitation() {
				return errorResult(errs.Newf(errs.TypeConfirmationRequired,
					"El botón «%s» presenta el trámite y hace falta el sí de la persona, pero tu cliente MCP no soporta la elicitation. Pídele que ejecute en la CLI: alicante procedures do click %s %s --confirm (tras revisar lo que se va a presentar). %s",
					q.Text, q.Session, cliQuote(q.Text), e.Message)), nil
			}
			// The input-required answer of SEP-2322: the elicitation travels
			// as an input request and the retry brings the answer; the
			// refused message — which names the capture — crosses in the
			// state, informational only.
			return ToolResult{
				InputRequests: mcp.InputRequestMap{
					tramitarElicitationID: &mcp.ElicitParams{
						Message:         tramitarElicitationMessage(q.Session, q.Text, e.Message),
						RequestedSchema: tramitarConfirmSchema,
					},
				},
				RequestState: e.Message,
			}, nil
		default:
			return errorResult(e), nil
		}
	}
}

// tramitarClickAfterElicitation is the retry of a presenting click: the
// answer of the person arrives in InputResponses. Accept with the boolean
// marked presses the button once; anything else refuses with nothing
// pressed, saying where the capture is.
func tramitarClickAfterElicitation(ctx context.Context, a *app.App, call CallSession, q app.TramitarClickQuery) (ToolResult, error) {
	el, ok := call.InputResponses[tramitarElicitationID].(*mcp.ElicitResult)
	if !ok {
		// A retry without the answer of the elicitation is not a sí: nothing
		// is pressed, and the answer asks for the CLI command of the person.
		return errorResult(errs.Newf(errs.TypeConfirmationRequired,
			"El botón «%s» presenta el trámite, pero la respuesta de la elicitation no llegó con la llamada repetida. Pídele a la persona que ejecute en la CLI: alicante procedures do click %s %s --confirm.",
			q.Text, q.Session, cliQuote(q.Text))), nil
	}
	if el.Action == "accept" {
		if confirm, ok := el.Content["confirm"].(bool); ok && confirm {
			res, err := a.TramitarClick(ctx, app.TramitarClickQuery{
				Session: q.Session,
				Text:    q.Text,
				Confirm: true,
			})
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Action})
		}
	}
	// Declined, cancelled, or accepted without the boolean marked: nothing
	// was pressed, and the refusal says so with the capture at hand (the
	// state of the input-required answer named it).
	return errorResult(errs.Newf(errs.TypeConfirmationRequired,
		"La persona no ha confirmado el clic sobre el botón «%s»: no se ha pulsado nada. Puedes volver a preguntar, enseñando de nuevo la captura, o pedirle que ejecute el `click --confirm` en la CLI. %s",
		q.Text, call.RequestState)), nil
}

// tramitarElicitationMessage is the message the person sees, written by
// this layer and not inherited from the refusal of the use case: the
// button, the capture of what would be presented that the use case took
// and named, and the two ways of the sí — mark confirm here only after
// her sí, or the CLI click --confirm that she runs herself. The CLI-only
// clause of the refusal (repeat with --confirm) never crosses into MCP:
// in this connection there is no --confirm flag to repeat with, and an
// agent reading it could try to pass one.
func tramitarElicitationMessage(session, text, refusedMessage string) string {
	message := "El botón «" + text + "» presenta el trámite. Antes de responder, la persona revisa la captura de lo que se va a presentar"
	if path := capturePathOf(refusedMessage); path != "" {
		message += " (" + path + ")"
	}
	return message + ". Marca confirm solo tras el sí de la persona; si lo prefiere, ella lo hace desde la CLI: alicante procedures do click " + session + " " + cliQuote(text) + " --confirm."
}

// cliQuote renders one argument of the CLI command the messages suggest, so
// the command can be pasted as it is (JD-A-R2-003, JD-A-002): a label that
// carries any character a POSIX shell would split or expand — spaces, an
// apostrophe, quotes, ;, $, backticks — travels inside single quotes, with
// an embedded apostrophe written the POSIX way: close the quotes, write the
// apostrophe escaped with a backslash, and reopen them, so `Presentar
// d'acte final` becomes pasteable and inert. (The literal escape cannot be
// spelled out in this comment: gofmt rewrites a pair of ASCII apostrophes
// in prose.) A label with none of those characters travels as it is; the
// session id never needs quoting (it is 32 hex characters).
func cliQuote(text string) string {
	if text != "" && strings.IndexFunc(text, func(r rune) bool {
		return !strings.ContainsRune(cliQuoteSafe, r)
	}) < 0 {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// cliQuoteSafe holds the characters a POSIX shell reads as themselves when
// an argument is left unquoted — the alphabetics, the digits and the small
// set of punctuation a shell never splits or expands. Any other character in
// a label forces the single-quoted form of cliQuote.
const cliQuoteSafe = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_@%+=:,./-"

// capturePathOf extracts the path of the capture the refusal named
// («... en la captura <ruta>.»), which the use case appends after taking
// it. Empty when there is none, so the message asks for the review without
// inventing a path.
func capturePathOf(refusedMessage string) string {
	const marker = " en la captura "
	at := strings.LastIndex(refusedMessage, marker)
	if at < 0 {
		return ""
	}
	path := strings.TrimSuffix(refusedMessage[at+len(marker):], ".")
	return strings.TrimSpace(path)
}

// The tramitar tools in §9 order: the three read ones and the three
// mutating ones. Only the registry with --allow-tramitar walks through
// this list (D-16).
func tramitarTools() []func(*app.App) Tool {
	return []func(*app.App) Tool{
		toolTramitarPlan,
		toolTramitarStatus,
		toolTramitarShot,
		toolTramitarStart,
		toolTramitarFill,
		toolTramitarClick,
	}
}
