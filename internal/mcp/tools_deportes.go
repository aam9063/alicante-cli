package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
)

// This file holds the read tools of the deportes rows (DEP-03):
// sports_facilities serves the guide of sports facilities of the
// Concejalía de Deportes with the address, the published horario and the
// reservation facts of each ficha plus the structured entries of the hours
// news, and sports_account serves the sign-up facts as a handoff. Both are
// read-only like every tool of the registry: the reservation and the
// platform entry are the person's steps, never writes of this program
// (P-03), and the identification domain of the platform is never opened
// from here.

// toolSportsFacilities answers `sports facilities` (DEP-03). The source
// publishes no live open state: open_now is always null, never calculated,
// and the notice says so with the published schedule beside it.
func toolSportsFacilities(a *app.App) Tool {
	return Tool{
		Name:        "sports_facilities",
		Description: "Las instalaciones deportivas municipales de la Concejalía de Alicante, desde la Guía de Instalaciones Deportivas: dirección, el horario tal como está publicado y, para las piscinas, las líneas de la noticia de horarios con sus fechas de entrada en vigor y sus estados («CERRADA al baño libre»). La fuente no publica el estado de apertura en vivo: open_now es null en todas y no se calcula. La reserva es el paso de la persona: las fichas que lo dicen envían la reserva a las oficinas de la Concejalía, no hay reserva en línea de instalaciones.",
		InputSchema: objectSchema(nil, map[string]prop{
			"kind":     stringProp("filtra por el tipo publicado de la ficha (piscinas, polideportivos, pabellones...): sin acentos ni mayúsculas"),
			"open_now": boolProp("aceptado y sin efecto de cálculo: la fuente no publica el estado en vivo, open_now sale null en todas y la respuesta lo dice"),
			"grep":     stringProp("filtra por texto plano, sin expresiones regulares"),
			"limit":    intProp("máximo de instalaciones a devolver"),
			"refresh":  boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":  boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("kind", "open_now", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.SportsFacilitiesQuery{}
			if q.Kind, _, err = av.str("kind"); err != nil {
				return errorResult(err), nil
			}
			if q.OpenNow, _, err = av.boolean("open_now"); err != nil {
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
			res, err := a.SportsFacilities(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Facilities))
		},
	}
}

// toolSportsAccount answers `sports account` (DEP-03): the sign-up facts
// as a handoff. The platform URL is published for the person; the
// identification domain is never opened, read or written from here.
func toolSportsAccount(a *app.App) Tool {
	return Tool{
		Name:        "sports_account",
		Description: "Cómo darse de alta como persona usuaria de la Concejalía de Deportes: la plataforma de gestiones con lo que permite, los diez puntos de tramitación donde el alta se hace en persona, la documentación que hay que llevar y la regla para clubes y entidades. La entrada en la plataforma la hace la persona: este programa no se identifica en nombre de nadie, no lee ni guarda credenciales, y el dominio de identificación nunca se consulta desde aquí.",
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
			q := app.SportsAccountQuery{}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.SportsAccount(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Account})
		},
	}
}
