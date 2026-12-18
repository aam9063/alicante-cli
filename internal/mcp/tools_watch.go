package mcp

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
)

// This file holds the watch tools of MCP-05 (S1, S7): watch_list is a
// read; watch_add, watch_run and watch_remove mirror the CLI subcommands
// add/list/run/rm over the same internal/app use cases. They are marked
// mutating because they change the local watch config or run the engine's
// sinks that the person configured, but — unlike the cita writes and
// tramitar_click — the CLI carries no --confirm for them, so they do not ask
// for an elicitation here either. watch_run never invents a network write:
// the engine's probes read the served sources and only the sinks the person
// saved can deliver; the stdout sink writes to io.Discard on MCP so the
// stdio protocol channel stays clean.

// watchSpecItem is the JSON contract of one saved vigilance, the same shape
// the CLI renders (the interval as its string form, the type token).
type watchSpecItem struct {
	ID      string   `json:"id"`
	Type    string   `json:"type"`
	Subject string   `json:"subject"`
	Every   string   `json:"every"`
	Sinks   []string `json:"sinks"`
}

func watchSpecItemOf(s app.WatchSpec) watchSpecItem {
	return watchSpecItem{
		ID:      s.ID,
		Type:    string(s.Kind),
		Subject: s.Subject,
		Every:   s.Every.String(),
		Sinks:   s.Sinks,
	}
}

// toolWatchList lists the saved vigilances without touching the network.
func toolWatchList(a *app.App) Tool {
	return Tool{
		Name:        "watch_list",
		Description: "Lista las vigilancias guardadas en la configuración local, en su orden, con su tipo, asunto, periodo y sinks. No consulta ninguna fuente ni toca la red.",
		InputSchema: objectSchema(nil, nil),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check(); err != nil {
				return errorResult(err), nil
			}
			specs, err := a.WatchList()
			if err != nil {
				return errorResult(err), nil
			}
			items := make([]any, 0, len(specs))
			for _, s := range specs {
				items = append(items, watchSpecItemOf(s))
			}
			return successResult(a.WatchMeta(), items)
		},
	}
}

// toolWatchAdd saves one vigilance in the local config, mirroring
// `watch add`: same validation (known type, interval floor, subject shape,
// sink vocabulary) and no confirmation because the CLI has none.
func toolWatchAdd(a *app.App) Tool {
	return Tool{
		Name:        "watch_add",
		Description: "Guarda una vigilancia en la configuración local (permisos 0600), con el mismo contrato que `watch add`: tipo de la tabla de la CLI, asunto según su forma, periodo (`every`, por ejemplo 30m/6h/24h) y uno o más sinks (stdout, file, desktop, smtp, telegram, ntfy, webhook). La CLI no pide --confirm para guardar una vigilancia y esta herramienta tampoco pide elicitation; el identificador se deriva del tipo y el asunto si no se pasa `id`.",
		InputSchema: objectSchema([]string{"type", "every", "sink"}, map[string]prop{
			"type":    stringProp("tipo de vigilancia (la tabla de §5.3: notice, appointment, job, regs, ecopoint...)"),
			"subject": stringProp("asunto que la vigilancia mira (según el tipo)"),
			"every":   stringProp("periodo entre consultas como duración (30m, 6h, 24h)"),
			"sink":    strListProp("canales de aviso (uno o más: stdout, file, desktop, smtp, telegram, ntfy, webhook)"),
			"id":      stringProp("identificador de la vigilancia (por defecto se deriva del tipo y el asunto)"),
		}),
		Mutating: true,
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("type", "subject", "every", "sink", "id"); err != nil {
				return errorResult(err), nil
			}
			kind, err := readRequiredString(av, "type")
			if err != nil {
				return errorResult(err), nil
			}
			subject, _, err := av.str("subject")
			if err != nil {
				return errorResult(err), nil
			}
			everyText, err := readRequiredString(av, "every")
			if err != nil {
				return errorResult(err), nil
			}
			every, perr := time.ParseDuration(everyText)
			if perr != nil || every <= 0 {
				return errorResult(usagef("La duración «every» %q no es válida: usa una forma como 30m, 6h o 24h.", everyText)), nil
			}
			sinks, present, serr := av.strList("sink")
			if serr != nil {
				return errorResult(serr), nil
			}
			if !present || len(sinks) == 0 {
				return errorResult(usagef("Falta el argumento «sink»: indica al menos un canal de aviso.")), nil
			}
			id, _, err := av.str("id")
			if err != nil {
				return errorResult(err), nil
			}
			spec, err := a.WatchAdd(ctx, app.WatchAddQuery{
				Kind:    app.WatchKind(kind),
				Subject: subject,
				Every:   every,
				Sinks:   sinks,
				ID:      id,
			})
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(a.WatchMeta(), []any{watchSpecItemOf(spec)})
		},
	}
}

// toolWatchRun executes one saved vigilance or all of them, mirroring
// `watch run [ID]`. The stdout sink is wired to io.Discard so the protocol
// channel of stdio never receives a notice; the engine's own configured
// sinks still deliver as the CLI engine does.
func toolWatchRun(a *app.App) Tool {
	return Tool{
		Name:        "watch_run",
		Description: "Ejecuta una vigilancia guardada (o todas si no se pasa `id`), justo como `watch run`: la sonda de su tipo lee la fuente servida, el motor compara la referencia y solo los sinks configurados por la persona entregan avisos (un sink sin su credencial falla cerrado). No lanza ninguna escritura contra la red que el motor no tenga aprobada como sink. El sink stdout no escribe en el canal del protocolo MCP; el resultado lo lleva su recuento de entregas.",
		InputSchema: objectSchema(nil, map[string]prop{
			"id": stringProp("identificador de la vigilancia a ejecutar; sin él se ejecutan todas las guardadas"),
		}),
		Mutating: true,
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("id"); err != nil {
				return errorResult(err), nil
			}
			id, _, err := av.str("id")
			if err != nil {
				return errorResult(err), nil
			}
			results, err := a.WatchRun(ctx, app.WatchRunQuery{ID: id, Output: io.Discard})
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(a.WatchMeta(), entitiesOf(results))
		},
	}
}

// toolWatchRemove deletes one saved vigilance, mirroring `watch rm ID`; an
// unknown id is not_found and never silence. No elicitation because the CLI
// carries no --confirm for `rm`.
func toolWatchRemove(a *app.App) Tool {
	return Tool{
		Name:        "watch_remove",
		Description: "Borra de la configuración local la vigilancia guardada con ese identificador, justo como `watch rm ID`; un identificador desconocido responde not_found. La CLI no pide --confirm para borrar una vigilancia y esta herramienta tampoco pide elicitation.",
		InputSchema: objectSchema([]string{"id"}, map[string]prop{
			"id": stringProp("identificador de la vigilancia a borrar (sale de watch_list)"),
		}),
		Mutating: true,
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("id"); err != nil {
				return errorResult(err), nil
			}
			id, err := readRequiredString(av, "id")
			if err != nil {
				return errorResult(err), nil
			}
			removed, err := a.WatchRemove(id)
			if err != nil {
				return errorResult(err), nil
			}
			item := struct {
				ID      string `json:"id"`
				Removed bool   `json:"removed"`
			}{ID: id, Removed: removed}
			return successResult(a.WatchMeta(), []any{item})
		},
	}
}

// watchTools lists the four watch tools in registration order.
func watchTools() []func(*app.App) Tool {
	return []func(*app.App) Tool{
		toolWatchList,
		toolWatchAdd,
		toolWatchRun,
		toolWatchRemove,
	}
}
