package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
)

// This file holds the read tools of the ciudad rows (§9). `beaches` entered
// with ENV-02: the daily state of the Alicante beaches the concession holder
// of the municipal water service publishes on the idrometeo.es platform.
// transit_arrivals and air wait for their tasks.

// toolBeaches lists the beach state of the platform.
func toolBeaches(a *app.App) Tool {
	return Tool{
		Name:        "beaches",
		Description: "Estado diario de las playas de Alicante que publica la plataforma de la concesionaria del agua (idrometeo.es): bandera de baño, calidad del agua, tiempo y sello de publicación. Lo que la plataforma no publica (bandera fuera de temporada, ocupación, pH) se dice en meta.notice, nunca se inventa.",
		InputSchema: objectSchema(nil, map[string]prop{
			"grep":    stringProp("filtra por texto en el nombre de la playa, sin expresiones regulares"),
			"limit":   intProp("máximo de playas a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.BeachesQuery{}
			if q.Grep, _, err = av.str("grep"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Beaches(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Beaches))
		},
	}
}

// toolDoctor is the local diagnosis: it reads the installation and never
// touches the network, so it is safe for an agent to call at any time.
func toolDoctor(a *app.App) Tool {
	return Tool{
		Name:        "doctor",
		Description: "Diagnóstico de la instalación local: versión y binario, configuración, perfiles de cita, base local, caché y esquemas del contrato. No consulta las fuentes ni Cl@ve: lo que necesitaría red sale como «unchecked», con la forma de usarlo cuando haga falta.",
		InputSchema: objectSchema(nil, nil),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Doctor()
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res})
		},
	}
}

// toolZbe answers the `zbe` row (DIA-05): what the ordenanza of the ZBE and
// the FAQ page say, cited, plus the alta handoff. It is read-only like every
// tool of the registry: the alta is the person's request, never a write of
// this program (P-03), and the tool never interprets — it cites (S2, S3).
func toolZbe(a *app.App) Tool {
	return Tool{
		Name:        "zbe",
		Description: "Qué dice la ordenanza de la Zona de Bajas Emisiones (ZBE) de Alicante para tu caso, citada: artículos de la ordenanza (Pleno de 30-12-2024, BOP nº 5 de 9-1-2025) desde el índice local de normativa y preguntas frecuentes del portal. No interpreta: cita; nunca dice si tu vehículo puede entrar. El alta en la plataforma es un handoff: los canales oficiales, nunca una solicitud que este programa envíe.",
		InputSchema: objectSchema(nil, map[string]prop{
			"label":    enumProp("filtra los pasajes por etiqueta ambiental: 0 es CERO, none es «sin etiqueta»/«sin distintivo»", "0", "ECO", "C", "B", "none"),
			"resident": boolProp("pasajes que afectan a residentes («residente», «empadronado», «propietario», «garaje»)"),
			"grep":     stringProp("filtra por texto plano, sin expresiones regulares"),
			"limit":    intProp("máximo de pasajes a devolver"),
			"refresh":  boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":  boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("label", "resident", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.ZbeQuery{}
			if q.Label, _, err = av.str("label"); err != nil {
				return errorResult(err), nil
			}
			if q.Resident, _, err = av.boolean("resident"); err != nil {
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
			res, err := a.Zbe(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			items := make([]any, 0, len(res.Passages)+1)
			for _, p := range res.Passages {
				items = append(items, p)
			}
			items = append(items, app.ZbeHandoffItemOf(res))
			return successResult(res.Meta, items)
		},
	}
}
