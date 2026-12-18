package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
)

// This file holds the read tools that close the CLI ↔ MCP parity gaps of
// MCP-05 (S1, S7): grants_list, air, tram_stops, tram_arrivals, pools_list,
// recycling_ecoparks, recycling_bulky and pharmacies. Every handler mirrors
// the flags of its CLI row into the same use-case query of internal/app and
// renders the same §6.1 contract.

// toolGrantsList serves the BDNS convocatorias (the `grants` row).
func toolGrantsList(a *app.App) Tool {
	return Tool{
		Name:        "grants_list",
		Description: "Convocatorias de subvenciones del Ayuntamiento de Alicante y sus organismos en la BDNS, con su código, título, órgano, presupuesto, plazo de solicitud y tipos de beneficiario según lo que publica la fuente. `open` deja solo las que el plazo publicado cubre hoy y no inventa apertura cuando la fuente no publica plazo (meta.notice lo dice).",
		InputSchema: objectSchema(nil, map[string]prop{
			"open":    boolProp("solo las convocatorias cuyo plazo de solicitud publicado cubre hoy"),
			"limit":   intProp("máximo de convocatorias a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("open", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.GrantsQuery{}
			if q.Open, _, err = av.boolean("open"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Grants(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Grants))
		},
	}
}

// toolAir serves the air quality readings of the Alicante stations.
func toolAir(a *app.App) Tool {
	return Tool{
		Name:        "air",
		Description: "Lecturas horarias de calidad del aire de las estaciones de Alicante de la red RVVCCA, tal como las publica el portal de datos abiertos de la Generalitat (CC-BY): estación, parámetro, valor y unidad publicados, fecha, hora solar y banda de índice. El dato es provisional y la hora es la solar de la fuente; meta.notice lo dice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"station": stringProp("una sola estación, por código (por ejemplo 03014006) o por el nombre que publica la red"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("station", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.AirQuery{}
			if q.Station, _, err = av.str("station"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Air(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Readings))
		},
	}
}

// tramStopsQuery reads the arguments shared by the two TRAM tools.
func tramStopsQuery(raw json.RawMessage, withStop bool) (app.TramQuery, error) {
	known := []string{"route", "limit", "refresh", "offline"}
	if withStop {
		known = append(known, "stop", "at")
	}
	av, err := decodeArgs(raw)
	if err != nil {
		return app.TramQuery{}, err
	}
	if err := av.check(known...); err != nil {
		return app.TramQuery{}, err
	}
	q := app.TramQuery{}
	if q.Route, _, err = av.str("route"); err != nil {
		return app.TramQuery{}, err
	}
	if withStop {
		if q.Stop, err = readRequiredString(av, "stop"); err != nil {
			return app.TramQuery{}, err
		}
		if atText, present, aerr := av.str("at"); aerr != nil {
			return app.TramQuery{}, aerr
		} else if present && atText != "" {
			at, perr := model.ParseClock(atText)
			if perr != nil {
				return app.TramQuery{}, usagef("El argumento «at» %q no es una hora válida: usa el formato HH:MM.", atText)
			}
			q.At = &at
		}
	}
	if q.Limit, err = av.limit(); err != nil {
		return app.TramQuery{}, err
	}
	if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
		return app.TramQuery{}, err
	}
	return q, nil
}

// toolTramStops lists the TRAM stops with the lines that serve them (the
// listing view of the `tram` CLI row).
func toolTramStops(a *app.App) Tool {
	return Tool{
		Name:        "tram_stops",
		Description: "Paradas del TRAM con las líneas que pasan por cada una, desde el horario GTFS que publica el operador. El operador no publica posiciones en vivo: los datos son los del horario publicado y meta.notice lo dice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"route":   stringProp("filtra por código de línea (1, 2, 3, 4, 5, 9) o por route_id del horario"),
			"limit":   intProp("máximo de paradas a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			q, err := tramStopsQuery(raw, false)
			if err != nil {
				return errorResult(err), nil
			}
			res, err := a.Tram(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Stops))
		},
	}
}

// toolTramArrivals serves the next departures of the stops whose name
// matches, according to the published GTFS timetable (the `tram --stop`
// view of the CLI row).
func toolTramArrivals(a *app.App) Tool {
	return Tool{
		Name:        "tram_arrivals",
		Description: "Próximos tranvías de las paradas cuyo nombre lleva el texto dado, según el horario GTFS publicado (no hay GTFS-Realtime: no se calculan retrasos ni posiciones y meta.notice lo dice). El texto de la parada es una subcadena, sin expresiones regulares.",
		InputSchema: objectSchema([]string{"stop"}, map[string]prop{
			"stop":    stringProp("texto del nombre de la parada, sin expresiones regulares"),
			"route":   stringProp("filtra por código de línea (1, 2, 3, 4, 5, 9) o por route_id del horario"),
			"at":      stringProp("hora de referencia HH:MM (por defecto, la del reloj)"),
			"limit":   intProp("máximo de salidas a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			q, err := tramStopsQuery(raw, true)
			if err != nil {
				return errorResult(err), nil
			}
			res, err := a.Tram(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			items := make([]any, 0)
			for _, s := range res.Stops {
				for _, d := range s.Departures {
					items = append(items, d)
				}
			}
			return successResult(res.Meta, items)
		},
	}
}

// toolPoolsList serves the temporary employment pools (the `pools` CLI row):
// convocatorias, their states and their documents, never the people of the
// pool.
func toolPoolsList(a *app.App) Tool {
	return Tool{
		Name:        "pools_list",
		Description: "Bolsas de empleo temporal del Ayuntamiento: las convocatorias, su estado y sus documentos, nunca los integrantes de la bolsa. La fuente no ofrece filtrado en el origen: `year` y `grep` se aplican sobre el listado leído y meta.notice lo dice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"year":    intProp("solo bolsas de este año de convocatoria"),
			"grep":    stringProp("filtra por texto en el título, sin expresiones regulares"),
			"limit":   intProp("máximo de bolsas a devolver"),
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
			q := app.JobPoolsQuery{}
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
			res, err := a.JobPools(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Pools))
		},
	}
}

// recyclingQuery reads the flags shared by the two recycling tools, which
// both run the same `recycling` use case as the CLI.
func recyclingQuery(raw json.RawMessage) (app.RecyclingQuery, error) {
	av, err := decodeArgs(raw)
	if err != nil {
		return app.RecyclingQuery{}, err
	}
	if err := av.check("grep", "limit", "refresh", "offline"); err != nil {
		return app.RecyclingQuery{}, err
	}
	q := app.RecyclingQuery{}
	if q.Grep, _, err = av.str("grep"); err != nil {
		return app.RecyclingQuery{}, err
	}
	if q.Limit, err = av.limit(); err != nil {
		return app.RecyclingQuery{}, err
	}
	if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
		return app.RecyclingQuery{}, err
	}
	return q, nil
}

// toolRecyclingEcoparks serves the ecoparque locations and their waste lists
// (the `recycling` CLI row). The weekly ecopoint calendar is not served:
// the concession holder publishes it as an image PDF and meta.notice says so.
func toolRecyclingEcoparks(a *app.App) Tool {
	return Tool{
		Name:        "recycling_ecoparks",
		Description: "Los ecoparques de Alicante que publica la página municipal en texto: localizaciones, horario y las dos listas de residuos admitidos (no peligrosos y peligrosos). El calendario semanal de ecopuntos no se sirve (la concesionaria lo publica como PDF imagen) y meta.notice lo dice con la causa y el enlace; no se inventa ningún día ni horario.",
		InputSchema: objectSchema(nil, map[string]prop{
			"grep":    stringProp("filtra por texto en la localización, el horario o los residuos, sin expresiones regulares"),
			"limit":   intProp("máximo de localizaciones a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			q, err := recyclingQuery(raw)
			if err != nil {
				return errorResult(err), nil
			}
			res, err := a.Recycling(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Parks))
		},
	}
}

// toolRecyclingBulky serves the bulky waste (enseres) handoff of the
// `recycling` row: the official channels, never a request this program sends.
func toolRecyclingBulky(a *app.App) Tool {
	return Tool{
		Name:        "recycling_bulky",
		Description: "La recogida de enseres (muebles y voluminosos) como handoff: los canales oficiales de la concesionaria que publica el Ayuntamiento. Este programa no envía ninguna solicitud: la petición es de la persona.",
		InputSchema: objectSchema(nil, map[string]prop{
			"grep":    stringProp("filtro de texto del comando recycling (no altera el handoff de enseres)"),
			"limit":   intProp("límite del comando recycling (no altera el handoff de enseres)"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			q, err := recyclingQuery(raw)
			if err != nil {
				return errorResult(err), nil
			}
			res, err := a.Recycling(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Enseres})
		},
	}
}

// toolPharmacies serves the duty pharmacies handoff: the Colegio's official
// searcher and its telephone, never a copied roster.
func toolPharmacies(a *app.App) Tool {
	return Tool{
		Name:        "pharmacies",
		Description: "Dónde consultar las farmacias de guardia de Alicante: el buscador oficial del Colegio Oficial de Farmacéuticos y su teléfono, como handoff. Las condiciones del Colegio no permiten reutilizar su base de datos, así que este programa no copia el turno; `date`, `zone` y `near` solo se usan para redactar la instrucción.",
		InputSchema: objectSchema(nil, map[string]prop{
			"date": stringProp("el día que interesa (AAAA-MM-DD)"),
			"zone": stringProp("la localidad o el código postal"),
			"near": stringProp("una calle (necesita el callejero oficial)"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("date", "zone", "near"); err != nil {
				return errorResult(err), nil
			}
			q := app.PharmaciesQuery{}
			if q.Date, _, err = av.str("date"); err != nil {
				return errorResult(err), nil
			}
			if q.Zone, _, err = av.str("zone"); err != nil {
				return errorResult(err), nil
			}
			if q.Near, _, err = av.str("near"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Pharmacies(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Handoff})
		},
	}
}
