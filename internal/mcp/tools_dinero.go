package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/deadline"
)

// This file holds the read tools of the ayuntamiento y dinero público rows
// (§9): the Pleno, the tenders, the budget, the taxpayer calendar, the
// non-working days and the deadline engine. Every handler mirrors the flags
// of its CLI row into the same use-case query.

// toolCouncilNext answers the next published session with its agenda.
func toolCouncilNext(a *app.App) Tool {
	return Tool{
		Name:        "council_next",
		Description: "Próxima sesión del Pleno Municipal publicada, con su orden del día leído del PDF firmado. Sin sesión futura publicada responde la última y lo dice en meta.notice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.CouncilQuery{Mode: app.CouncilNext}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Council(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return councilItems(res)
		},
	}
}

// toolCouncilShow serves one session by its identity.
func toolCouncilShow(a *app.App) Tool {
	return Tool{
		Name:        "council_show",
		Description: "Una sesión del Pleno Municipal con su orden del día, leído del PDF firmado. El identificador sale del índice de sesiones (la fecha y el número de sesión del enlace).",
		InputSchema: objectSchema([]string{"id"}, map[string]prop{
			"id":      stringProp("el identificador de la sesión (por ejemplo pleno-2026-11-26-s1)"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("id", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			id, err := readRequiredString(av, "id")
			if err != nil {
				return errorResult(err), nil
			}
			q := app.CouncilQuery{Mode: app.CouncilShow, ID: id}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Council(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return councilItems(res)
		},
	}
}

// councilItems flattens a CouncilResult the way its CLI envelope does: the
// single session of a show/next, or the list of sessions.
func councilItems(res app.CouncilResult) (ToolResult, error) {
	if res.Session != nil {
		return successResult(res.Meta, []any{*res.Session})
	}
	return successResult(res.Meta, entitiesOf(res.Sessions))
}

// toolContractsList lists the tenders of PLACSP.
func toolContractsList(a *app.App) Tool {
	return Tool{
		Name:        "contracts_list",
		Description: "Licitaciones del Ayuntamiento en PLACSP, con su expediente, presupuesto y estado; `open` queda solo con las que están en plazo. Solicitud a la concesionaria nunca desde aquí: es un handoff.",
		InputSchema: objectSchema(nil, map[string]prop{
			"open":       boolProp("solo lo que está en plazo"),
			"min_budget": numberProp("presupuesto mínimo de licitación (importe en euros)"),
			"type":       stringProp("tipo de contrato con el vocabulario real de la plataforma (ContractCode-2.08)"),
			"limit":      intProp("máximo de licitaciones a devolver"),
			"refresh":    boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":    boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("open", "min_budget", "type", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.ContractsQuery{}
			if q.Open, _, err = av.boolean("open"); err != nil {
				return errorResult(err), nil
			}
			if budget, present, berr := av.number("min_budget"); berr != nil {
				return errorResult(berr), nil
			} else if present {
				if budget <= 0 {
					return errorResult(usagef("El argumento «min_budget» debe ser un importe positivo.")), nil
				}
				q.MinBudget = &budget
			}
			if q.Type, _, err = av.str("type"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Contracts(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Tenders))
		},
	}
}

// toolBudgetShow serves the budget and its modifications.
func toolBudgetShow(a *app.App) Tool {
	return Tool{
		Name:        "budget_show",
		Description: "Presupuesto municipal y sus modificaciones, del portal de transparencia, con el PDF oficial de cada documento.",
		InputSchema: objectSchema(nil, map[string]prop{
			"year":    intProp("el ejercicio a servir; sin año, el más nuevo que publica el portal"),
			"grep":    stringProp("filtra por texto en el título, sin expresiones regulares"),
			"limit":   intProp("máximo de documentos a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("year", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.BudgetQuery{}
			if q.Year, _, err = av.integer("year"); err != nil {
				return errorResult(err), nil
			}
			if q.Grep, _, err = av.str("grep"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Budget(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Items))
		},
	}
}

// toolTaxesCalendar serves the taxpayer calendar.
func toolTaxesCalendar(a *app.App) Tool {
	return Tool{
		Name:        "taxes_calendar",
		Description: "Calendario del contribuyente: los periodos voluntarios de cobro de cada tributo municipal, con su fecha de inicio y de fin.",
		InputSchema: objectSchema(nil, map[string]prop{
			"year":    intProp("el año del calendario; sin año, el año de la consulta"),
			"grep":    stringProp("filtra por texto en el nombre del tributo, sin expresiones regulares"),
			"limit":   intProp("máximo de periodos a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("year", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.TaxesQuery{}
			if q.Year, _, err = av.integer("year"); err != nil {
				return errorResult(err), nil
			}
			if q.Grep, _, err = av.str("grep"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.TaxesCalendar(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Periods))
		},
	}
}

// toolHolidays lists the non-working days of the sede calendar.
func toolHolidays(a *app.App) Tool {
	return Tool{
		Name:        "holidays",
		Description: "Días inhábiles de la Sede Electrónica de Alicante: los días que el calendario declara no hábiles, por año o por texto.",
		InputSchema: objectSchema(nil, map[string]prop{
			"year":    intProp("solo los días de ese año"),
			"grep":    stringProp("filtra por texto en el nombre del día, sin expresiones regulares"),
			"limit":   intProp("máximo de días a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("year", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.HolidaysQuery{}
			if q.Year, _, err = av.integer("year"); err != nil {
				return errorResult(err), nil
			}
			if q.Grep, _, err = av.str("grep"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Holidays(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Holidays))
		},
	}
}

// toolDeadlineCompute computes a deadline over the sede calendar.
func toolDeadlineCompute(a *app.App) Tool {
	return Tool{
		Name:        "deadline_compute",
		Description: "Cómputo de plazos administrativos (art. 30 LPAC): desde el día de la notificación, en días hábiles o naturales, en meses o en años, sobre el calendario de días inhábiles de la sede.",
		InputSchema: objectSchema([]string{"from"}, map[string]prop{
			"from":   dateProp("el día de la notificación o publicación, AAAA-MM-DD"),
			"days":   intProp("cantidad de días (hábiles por defecto, naturales con mode=natural)"),
			"months": intProp("cantidad de meses"),
			"years":  intProp("cantidad de años"),
			"mode":   enumProp("cómo cuentan los días: business (hábiles, art. 30.1) o natural (naturales, art. 30.2)", "business", "natural"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("from", "days", "months", "years", "mode"); err != nil {
				return errorResult(err), nil
			}
			q := app.DeadlineQuery{}
			from, present, derr := av.date("from")
			if derr != nil {
				return errorResult(derr), nil
			}
			if !present || from == nil {
				return errorResult(usagef("Falta el argumento «from»: el día de la notificación o publicación, AAAA-MM-DD.")), nil
			}
			q.From = *from
			if q.Days, _, err = av.integer("days"); err != nil {
				return errorResult(err), nil
			}
			if q.Months, _, err = av.integer("months"); err != nil {
				return errorResult(err), nil
			}
			if q.Years, _, err = av.integer("years"); err != nil {
				return errorResult(err), nil
			}
			mode, _, err := av.str("mode")
			if err != nil {
				return errorResult(err), nil
			}
			business := mode == "business"
			natural := mode == "natural"
			amounts := 0
			if q.Days != 0 {
				amounts++
			}
			if q.Months != 0 {
				amounts++
			}
			if q.Years != 0 {
				amounts++
			}
			switch {
			case amounts == 0:
				return errorResult(usagef("Falta la cantidad del plazo: days, months o years.")), nil
			case amounts > 1:
				return errorResult(usagef("Los argumentos days, months y years son excluyentes: elige uno de los tres.")), nil
			case q.Days < 0 || q.Months < 0 || q.Years < 0:
				return errorResult(usagef("La cantidad del plazo no admite números negativos.")), nil
			case (business || natural) && q.Days == 0:
				return errorResult(usagef("Los modos business y natural solo aplican a los plazos por días: un plazo en meses o años no lleva modo.")), nil
			case business && natural:
				return errorResult(usagef("Los modos business y natural son excluyentes: los días son hábiles (art. 30.1) o naturales (art. 30.2).")), nil
			}
			if natural {
				q.Mode = deadline.ModeNatural
			}
			res, err := a.Deadline(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.View()})
		},
	}
}
