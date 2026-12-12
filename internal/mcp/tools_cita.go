package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
)

// This file holds the four read tools of the cita previa row (§9): the
// gestiones with online booking, the free hours of a day, the first slot
// that fits, and the consultation of a booked cita. Every handler builds
// the same use-case query the CLI way of the row builds, so a tool call and
// the command answer the same question from the same source (§9, CITA-01).
// The two writes (`cita reservar`, `cita anular`) have no MCP tool ever
// (D-05): the agent hands the person the CLI command.

// readRequiredString reads a required string argument.
func readRequiredString(a args, name string) (string, error) {
	v, present, err := a.str(name)
	if err != nil {
		return "", err
	}
	if !present || v == "" {
		return "", usagef("Falta el argumento «%s».", name)
	}
	return v, nil
}

// toolAppointmentsServices lists the gestiones with online booking.
func toolAppointmentsServices(a *app.App) Tool {
	return Tool{
		Name:        "appointments_services",
		Description: "Gestiones del Ayuntamiento con cita previa online: listado con su servicio, oficina, teléfono y horizonte de reserva.",
		InputSchema: objectSchema(nil, map[string]prop{
			"area":    stringProp("solo las gestiones de esta área (la letra de la cita previa, por ejemplo R)"),
			"limit":   intProp("máximo de gestiones a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("area", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.ServicesQuery{}
			q.Area, _, err = av.str("area")
			if err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.AppointmentServices(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Services))
		},
	}
}

// entitiesOf wraps a slice for successResult without copying its values:
// the item list of the envelope is the slice's own values.
func entitiesOf[T any](items []T) []any {
	out := make([]any, 0, len(items))
	for _, item := range items {
		out = append(out, item)
	}
	return out
}

// toolAppointmentsSlots answers the free hours of one day for one gestión.
func toolAppointmentsSlots(a *app.App) Tool {
	return Tool{
		Name:        "appointments_slots",
		Description: "Horas libres de un día para una gestión con cita previa. El servicio se escribe ÁREA-COLA (por ejemplo R-A).",
		InputSchema: objectSchema([]string{"service", "date"}, map[string]prop{
			"service": stringProp("la gestión, en la forma ÁREA-COLA (por ejemplo R-A)"),
			"date":    dateProp("el día de las horas libres, AAAA-MM-DD"),
			"limit":   intProp("máximo de horas a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("service", "date", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			service, err := readRequiredString(av, "service")
			if err != nil {
				return errorResult(err), nil
			}
			area, queue, err := serviceToken(service)
			if err != nil {
				return errorResult(err), nil
			}
			q := app.SlotsQuery{Area: area, Queue: queue}
			value, err := readRequiredString(av, "date")
			if err != nil {
				return errorResult(err), nil
			}
			d, perr := model.ParseDate(value)
			if perr != nil {
				return errorResult(usagef("El argumento «date» %q no es una fecha: usa el formato AAAA-MM-DD.", value)), nil
			}
			q.Date = d
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.AppointmentSlots(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Slots))
		},
	}
}

// toolAppointmentsNext answers the first free slot that fits the filters.
func toolAppointmentsNext(a *app.App) Tool {
	return Tool{
		Name:        "appointments_next",
		Description: "Primer hueco libre que encaja para una gestión con cita previa: el servicio se escribe ÁREA-COLA, y mañana son las horas anteriores a las 14:00.",
		InputSchema: objectSchema([]string{"service"}, map[string]prop{
			"service":   stringProp("la gestión, en la forma ÁREA-COLA (por ejemplo R-A)"),
			"before":    dateProp("no buscar más allá de este día, AAAA-MM-DD"),
			"morning":   boolProp("solo horas de mañana (antes de las 14:00)"),
			"afternoon": boolProp("solo horas de tarde (desde las 14:00)"),
			"refresh":   boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":   boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("service", "before", "morning", "afternoon", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			service, err := readRequiredString(av, "service")
			if err != nil {
				return errorResult(err), nil
			}
			area, queue, err := serviceToken(service)
			if err != nil {
				return errorResult(err), nil
			}
			q := app.NextQuery{Area: area, Queue: queue}
			if q.Before, _, err = av.date("before"); err != nil {
				return errorResult(err), nil
			}
			if q.Morning, _, err = av.boolean("morning"); err != nil {
				return errorResult(err), nil
			}
			if q.Afternoon, _, err = av.boolean("afternoon"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.AppointmentNext(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			var items []any
			if res.Slot != nil {
				items = []any{*res.Slot}
			} else {
				items = []any{}
			}
			return successResult(res.Meta, items)
		},
	}
}

// toolAppointmentShow consults a booked cita: pure read, it never sends
// anything (CITA-03).
func toolAppointmentShow(a *app.App) Tool {
	return Tool{
		Name:        "appointment_show",
		Description: "Consulta una cita ya reservada con su código y el documento con el que se reservó. Solo consulta: no envía nada.",
		InputSchema: objectSchema([]string{"code", "document"}, map[string]prop{
			"code":          stringProp("el código de la cita (lo dio la reserva)"),
			"document":      stringProp("el documento con el que se reservó la cita (DNI, NIE, pasaporte o CIF)"),
			"document_type": enumProp("el tipo de documento", "NIF", "NIE", "PASAPORTE", "CIF"),
			"offline":       boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("code", "document", "document_type", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.ShowQuery{}
			if q.Code, err = readRequiredString(av, "code"); err != nil {
				return errorResult(err), nil
			}
			if q.Document, err = readRequiredString(av, "document"); err != nil {
				return errorResult(err), nil
			}
			if q.Type, _, err = av.str("document_type"); err != nil {
				return errorResult(err), nil
			}
			if q.Offline, _, err = av.boolean("offline"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.AppointmentShow(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Cita})
		},
	}
}
