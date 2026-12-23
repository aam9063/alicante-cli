package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
)

// This file holds the read tools of the ciudad rows (§9). The bus tools
// carry MOV-01: the stops, the scheduled times and the routes of the urban
// bus, out of the GTFS of the NAP dataset 1392 — the NAP publishes no
// GTFS-Realtime, so the times are the published timetable and the notice
// says so. `beaches` entered with ENV-02: the daily state of the Alicante
// beaches the concession holder of the municipal water service publishes on
// the idrometeo.es platform. air waits for its task.

// toolBusStops lists the bus stops with the lines that pass by each one.
func toolBusStops(a *app.App) Tool {
	return Tool{
		Name:        "bus_stops",
		Description: "Paradas del bus urbano de Alicante con las líneas que pasan por cada una, desde el GTFS del conjunto 1392 del NAP (Vectalia / UTE MIA). El NAP no publica GTFS-Realtime: los tiempos de la fuente son los del horario publicado, no llegadas en vivo, y meta.notice lo dice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"grep":    stringProp("filtra por texto en el nombre de la parada, sin expresiones regulares"),
			"limit":   intProp("máximo de paradas a devolver"),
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
			q := app.BusStopsQuery{}
			if q.Grep, _, err = av.str("grep"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.BusStops(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Stops))
		},
	}
}

// toolBusArrivals serves the next scheduled times of one bus stop.
func toolBusArrivals(a *app.App) Tool {
	return Tool{
		Name:        "bus_arrivals",
		Description: "Próximos horarios de una parada del bus urbano para el día de servicio, desde la hora de referencia, según el horario publicado (conjunto 1392 del NAP). No hay GTFS-Realtime: no se calculan retrasos ni posiciones, y meta.notice lo dice. El identificador de la parada sale de bus_stops.",
		InputSchema: objectSchema([]string{"stop"}, map[string]prop{
			"stop":  stringProp("la parada: el identificador que lista bus_stops, o un texto que case con un solo nombre"),
			"at":    stringProp("hora de referencia HH:MM (por defecto, la del reloj del servidor)"),
			"limit": intProp("máximo de salidas a devolver"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("stop", "at", "limit"); err != nil {
				return errorResult(err), nil
			}
			q := app.BusArrivalsQuery{}
			if q.Stop, _, err = av.str("stop"); err != nil {
				return errorResult(err), nil
			}
			if at, present, err := av.str("at"); err != nil {
				return errorResult(err), nil
			} else if present && at != "" {
				parsed, err := model.ParseClock(at)
				if err != nil {
					return errorResult(usagef("El argumento «at» %q no es una hora válida: usa el formato HH:MM.", at)), nil
				}
				q.At = &parsed
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.BusArrivals(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Departures))
		},
	}
}

// toolBusRoute serves one bus line with the stops it serves.
func toolBusRoute(a *app.App) Tool {
	return Tool{
		Name:        "bus_route",
		Description: "Una línea del bus urbano con las paradas que sirve, en el orden del horario (conjunto 1392 del NAP). El código es el nombre corto de la línea o el route_id del horario; un nombre corto que case con varias rutas devuelve un error de uso con las candidatas.",
		InputSchema: objectSchema([]string{"route"}, map[string]prop{
			"route": stringProp("el nombre corto de la línea (por ejemplo C6) o el route_id del horario"),
			"limit": intProp("máximo de paradas a devolver"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("route", "limit"); err != nil {
				return errorResult(err), nil
			}
			q := app.BusRouteQuery{}
			if q.Route, err = readRequiredString(av, "route"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.BusRoute(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Stops))
		},
	}
}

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

// toolPlaces lists the municipal facilities from the local index (DIA-02).
func toolPlaces(a *app.App) Tool {
	return Tool{
		Name:        "places",
		Description: "Bibliotecas, centros sociales, mercados, oficinas y polideportivos del Ayuntamiento, con dirección, teléfono y horario, desde el índice local que rellena `places sync`. El portal no publica un listado ni un estado «abierto ahora»: --open_now es aritmética sobre el horario publicado y sale null cuando el texto no se puede interpretar, nunca se adivina.",
		InputSchema: objectSchema(nil, map[string]prop{
			"kind":     stringProp("filtra por el tipo publicado de la ficha (por ejemplo bibliotecas), sin acentos ni mayúsculas"),
			"open_now": boolProp("dice si está abierto ahora; null cuando el horario no se puede interpretar"),
			"grep":     stringProp("filtra por texto plano, sin expresiones regulares"),
			"limit":    intProp("máximo de equipamientos a devolver"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("kind", "open_now", "grep", "limit"); err != nil {
				return errorResult(err), nil
			}
			q := app.PlacesQuery{}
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
			res, err := a.Places(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Places))
		},
	}
}

// toolPlaceShow serves one facility sheet in full from the local index.
func toolPlaceShow(a *app.App) Tool {
	return Tool{
		Name:        "place_show",
		Description: "La ficha completa de un equipamiento: dirección, teléfonos, correo, el horario tal como lo publica la ficha, la descripción, el barrio y el enlace a la Guía Urbana. El identificador sale de `places`.",
		InputSchema: objectSchema([]string{"id"}, map[string]prop{
			"id":       stringProp("el identificador de la ficha (sale de places)"),
			"open_now": boolProp("dice si está abierto ahora; null cuando el horario no se puede interpretar"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("id", "open_now"); err != nil {
				return errorResult(err), nil
			}
			q := app.PlacesShowQuery{}
			if q.ID, err = readRequiredString(av, "id"); err != nil {
				return errorResult(err), nil
			}
			if q.OpenNow, _, err = av.boolean("open_now"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.PlacesShow(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Place})
		},
	}
}

// toolStreet answers the `street` row (DIA-03): one read of the official
// street catalogue of the Guía Urbana, with the candidates and the geometry
// of the chosen one, in the source's own coordinates.
func toolStreet(a *app.App) Tool {
	return Tool{
		Name:        "street",
		Description: "Callejero oficial de la Guía Urbana: busca el texto sobre el catálogo oficial de vías y sirve los candidatos con su nombre oficial (en mayúsculas, tal como lo escribe el callejero) y su código oficial, más la geometría del primer candidato con su caja en UTM huso 30N (EPSG:25830), tal como la publica la fuente, sin convertir. La Guía Urbana no publica barrio ni distrito ni equipamientos cercanos: los cercanos salen del índice local de `places` (radio de 500 m sobre el trazo) solo cuando el índice tiene filas.",
		InputSchema: objectSchema([]string{"text"}, map[string]prop{
			"text":    stringProp("el texto de la vía a buscar en el catálogo oficial del callejero"),
			"limit":   intProp("máximo de candidatos a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("text", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.StreetQuery{}
			if q.Text, err = readRequiredString(av, "text"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Street(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			items := make([]any, 0, len(res.Candidates)+len(res.Nearby)+1)
			for _, cand := range res.Candidates {
				items = append(items, cand)
			}
			if res.Geometry != nil {
				items = append(items, *res.Geometry)
			}
			for _, near := range res.Nearby {
				items = append(items, near)
			}
			return successResult(res.Meta, items)
		},
	}
}

// toolTowing answers the `towing` row (DIA-06): the trámite sheet of the
// depot withdrawal, cited, plus the depot's schedule from the local
// `places` index.
func toolTowing(a *app.App) Tool {
	return Tool{
		Name:        "towing",
		Description: "Depósito municipal de vehículos: la ficha de trámite de la retirada tal como la publica el portal — la frase con la dirección del depósito, las tasas línea a línea con los encabezamientos de la propia ficha y su remisión a la ordenanza fiscal, la documentación y el anexo del PDF — más el horario del depósito desde su ficha de equipamiento (índice local de `places`). Las tasas se citan, no se calculan. No hay consulta por matrícula en línea: el inventario del proyecto registra que el Ayuntamiento anunció una plataforma para esa consulta, pero las fichas capturadas el 2026-12-13 no publican ese anuncio; hoy no existe y la vigilancia service-online vigila cuándo aparezca.",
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
			q := app.TowingQuery{}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Towing(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Answer})
		},
	}
}

// toolLostFound answers the `lost-found` row (DIA-06): the procedure,
// hours and office of the lost-property office as the contenidos page
// publishes them.
func toolLostFound(a *app.App) Tool {
	return Tool{
		Name:        "lost_found",
		Description: "La oficina de objetos perdidos de la Policía Local: el procedimiento párrafo a párrafo, el horario de atención presencial y la oficina, tal como los publica la página. La página anuncia que «en breve» habrá un portal en línea para consultas: se sirve como un hecho sobre la página y hoy no existe ninguna consulta en línea, así que el agente no debe ofrecerla. La página no publica teléfono propio de la oficina ni tasas.",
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
			q := app.LostFoundQuery{}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.LostFound(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Answer})
		},
	}
}

// toolReportIssue answers the `report-issue` row (ENV-03): the
// presentation channels of a notice as the trámite sheet publishes them,
// plus the handoff of the published form. It is read-only like every tool
// of the registry: presenting the notice is a write the person does on the
// published form, and this program sends nothing — not even a test
// request (P-03).
func toolReportIssue(a *app.App) Tool {
	return Tool{
		Name:        "report_issue",
		Description: "Los canales oficiales para avisar de una incidencia o pedir información, tal como la ficha de trámite los publica: la lista «¿Dónde pueden presentarse?» (formulario, redes sociales del SAIC, teléfono 010, OAC con cita previa y Sede Electrónica) y, en un párrafo aparte, los canales de las concesionarias (Aguas de Alicante, «Tú haces Alicante» y la Mancomunidad de l'Alacantí), cada uno con su enlace y, si la ficha lo publica, su teléfono. Presentar el aviso es una escritura de la persona en el canal que elija: este programa no envía nada; la ficha publica canales, no un catálogo de incidencias por calle ni por tipo.",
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
			q := app.ReportIssueQuery{}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.ReportIssue(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			items := make([]any, 0, len(res.Channels)+len(res.Concessionaries)+1)
			for _, channel := range res.Channels {
				items = append(items, channel)
			}
			for _, channel := range res.Concessionaries {
				items = append(items, channel)
			}
			items = append(items, app.ReportIssueHandoffItemOf(res))
			return successResult(res.Meta, items)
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
			"label":    enumProp("filtra los pasajes por etiqueta ambiental: 0 es CERO, none es «sin etiqueta»/«sin distintivo»; incluye siempre los pasajes de la restricción del casco antiguo", "0", "ECO", "C", "B", "none"),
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

// toolWaterOutages answers the `water` row (DIA-04): the honest handoff of
// the official cuts channel of the water concession holder (EXT-AGUA). The
// page publishes no cut, no street, no date and no hour, so there is no
// street argument to take: the tool serves the published dashboard link,
// the emergency phone and the introduction, and the notice says where the
// detail lives. It is read-only like every tool of the registry: this
// program sends nothing to the concession holder.
func toolWaterOutages(a *app.App) Tool {
	return Tool{
		Name:        "water_outages",
		Description: "El canal oficial de los cortes de agua programados de Aguas de Alicante, como handoff: el mapa de cortes que enlaza su página, el teléfono de averías e incidencias (24 h, 365 días) y el texto introductorio, tal como la página los publica. La página no publica ninguna lista de cortes por calle, fecha u hora: no hay nada que filtrar; el detalle vive en el dashboard de ArcGIS de la concesionaria y este programa no lo consulta ni envía nada.",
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
			q := app.WaterQuery{Subcommand: "outages"}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Water(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Outage})
		},
	}
}

// toolHousingPrograms answers the `housing programs` row (VIV-01): the
// municipal rental programmes the Patronato publishes, with their
// requirements verbatim and their citation, and the published channels to
// register as a handoff.
func toolHousingPrograms(a *app.App) Tool {
	return Tool{
		Name:        "housing_programs",
		Description: "Los programas municipales de arrendamiento del Patronato de la Vivienda de Alicante, con sus requisitos publicados verbatim y su cita al apartado de la página que los publica, y cómo apuntarse (handoff a los canales publicados). No decide si alguien cumple o tiene derecho a una vivienda: la elegibilidad la decide el Patronato o la Generalitat, y meta.notice lo dice. No publica viviendas libres ni resultados de adjudicación.",
		InputSchema: objectSchema(nil, map[string]prop{
			"limit":   intProp("máximo de programas a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.HousingProgramsQuery{}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.HousingPrograms(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Programs))
		},
	}
}

// toolHousingCensus answers the `housing census` row (VIV-02): the five
// trámite procedures of the censo de demandantes of the Patronato, what
// each sheet publishes (object, observations, documentation, models),
// the handoff of the presentation — with the direct URL of the tramitador
// each ficha links, as data for the person to identify with certificate
// or Cl@ve and continue on their own; the program never calls it, never
// fills the application and never presents it — and the renewal reminder:
// the published two-year rule and, when an inscription date is passed,
// the date that period ends. The date is used for that arithmetic only
// and is never stored.
func toolHousingCensus(a *app.App) Tool {
	return Tool{
		Name:        "housing_census",
		Description: "Los cinco trámites del censo de demandantes de vivienda pública del Patronato de Alicante — alta, renovación, modificación de datos, baja de la persona y baja de toda la unidad convivencial — con lo que cada ficha publica (objeto, observaciones, documentación, modelos y bases), el handoff de presentación (los canales publicados y el enlace directo del tramitador que publica cada ficha en handoff.url: la persona se identifica con certificado o Cl@ve y sigue por su cuenta; el programa no llama al tramitador, no rellena la solicitud y no presenta nada) y el recordatorio de renovación: la regla publicada de dos años y, si se pasa inscription_date (AAAA-MM-DD, la fecha de alta), la fecha en que ese periodo termina — la fecha solo se usa para esa aritmética y nunca se guarda. No publica el estado del expediente de nadie y no decide si alguien cumple: la elegibilidad la decide el Patronato, y meta.notice lo dice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"inscription_date": stringProp("fecha de alta en el censo (AAAA-MM-DD) para el recordatorio de renovación; opcional, solo se usa para la aritmética de la regla publicada y nunca se guarda"),
			"refresh":          boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":          boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("inscription_date", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.HousingCensusQuery{}
			if date, present, err := av.str("inscription_date"); err != nil {
				return errorResult(err), nil
			} else if present {
				q.InscriptionDate = date
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.HousingCensus(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Steps))
		},
	}
}

// toolHousingRequirements answers the `housing requirements PROGRAMA`
// row (VIV-01): the cited requirements of one programme, clause by
// clause, with the clause number for the bases and the published line for
// the page.
func toolHousingRequirements(a *app.App) Tool {
	return Tool{
		Name:        "housing_requirements",
		Description: "Los requisitos de un programa municipal de arrendamiento, cláusula por cláusula y con su cita: los apartados de la página y las cláusulas de las bases generales del censo del Patronato (8ª, 9ª, 12ª, 13ª, 19ª y 20ª), extraídas del PDF con el motor de extracción disponible (si esta máquina no puede leer el PDF, la respuesta sirve solo los requisitos de la página y meta.notice lo dice). No interpreta ni decide si alguien cumple: la elegibilidad la decide el Patronato o la Generalitat, y meta.notice lo dice. El nombre del programa sale de housing_programs.",
		InputSchema: objectSchema([]string{"programme"}, map[string]prop{
			"programme": stringProp("el programa: su nombre publicado o su identificador (sale de housing_programs)"),
			"refresh":   boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":   boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("programme", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.HousingRequirementsQuery{}
			if q.Programme, err = readRequiredString(av, "programme"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.HousingRequirements(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Answer})
		},
	}
}

// toolHousingCalls answers the `housing calls` row (VIV-04): the crossed
// convocatorias of housing aid — BDNS narrowed by the published title, the
// municipal Bono call from its news piece and its bases, and the DOGV
// announcements of the day narrowed the same way — each with its evidence
// and the arithmetic `open` of the published dates.
func toolHousingCalls(a *app.App) Tool {
	return Tool{
		Name:        "housing_calls",
		Description: "Las convocatorias de vivienda que el Ayuntamiento de Alicante publica, cruzando tres fuentes: BDNS (las convocatorias del Ayuntamiento, acotadas por el título publicado — la acotación se declara en meta.notice), la convocatoria municipal del Bono Alquiler Joven (su noticia, con la cuantía, las condiciones y el plazo; y sus bases PDF con los puntos que cita el motor disponible — si la máquina no puede leerlas, la respuesta lleva lo que la noticia publica y meta.notice lo dice) y el DOGV (los anuncios del Ayuntamiento del número del día, acotados por el mismo título publicado). El estado abierto o cerrado es aritmética sobre las fechas publicadas y la fecha de hoy, no una decisión: una convocatoria sin plazo publicado lleva open null y no se asume abierta. Con open=true te quedas con las que ese cálculo declara abiertas. No hay listado por municipio de EVha ni del Registro de Vivienda, la Generalitat publica su propio Bono por ejercicio y este comando no decide si alguien cumple: la elegibilidad la decide el órgano que convoca, y meta.notice lo dice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"open":    boolProp("solo las convocatorias cuyo plazo publicado cubre hoy (aritmética sobre las fechas publicadas, no una decisión)"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("open", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.HousingCallsQuery{}
			if q.Open, _, err = av.boolean("open"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.HousingCalls(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Calls))
		},
	}
}

// toolHousingPromotions answers the `housing promotions` row (VIV-03):
// the curated, repository-versioned list of promotions, each state with
// its status_date and the captured news piece that states it — the
// owner's decision (S8), because the portal publishes no per-promotion
// page nor status field. The filters are literal over the published
// texts.
func toolHousingPromotions(a *app.App) Tool {
	return Tool{
		Name:        "housing_promotions",
		Description: "Las promociones de vivienda pública y protegida de Alicante con su estado y la evidencia de cada estado (fuente y fecha): la lista es curada y versionada en el repositorio porque el portal no publica una ficha por promoción ni un campo de estado (SPIKE-14), así que cada estado se sostiene en la noticia capturada que lo dice, con su URL y su fecha (status_date). Los filtros status, neighbourhood y regime son literales: encajan, sin acentos ni mayúsculas, sobre lo que la evidencia publica; un estado o régimen que no es uno de los publicados se responde con un error de uso que los nombra. Este comando no decide si alguien cumple requisitos ni pide o guarda ingresos, unidad de convivencia o situación de la persona: la elegibilidad la decide el Patronato o la Generalitat, y meta.notice lo dice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"status":        stringProp("filtra por el estado publicado: entregada, en_obras, licitacion... (encaje literal, sin acentos ni mayúsculas)"),
			"neighbourhood": stringProp("filtra por el barrio publicado (encaje literal, sin acentos ni mayúsculas)"),
			"regime":        stringProp("filtra por el régimen publicado: alquiler_social, alquiler_asequible... (encaje literal, sin acentos ni mayúsculas)"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("status", "neighbourhood", "regime"); err != nil {
				return errorResult(err), nil
			}
			q := app.HousingPromotionsQuery{}
			if q.Status, _, err = av.str("status"); err != nil {
				return errorResult(err), nil
			}
			if q.Neighbourhood, _, err = av.str("neighbourhood"); err != nil {
				return errorResult(err), nil
			}
			if q.Regime, _, err = av.str("regime"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.HousingPromotions(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Promotions))
		},
	}
}
