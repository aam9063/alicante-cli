package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
)

// This file holds the read tools of the deportes rows (DEP-01, DEP-02,
// DEP-03, DEP-04 and DEP-09): sports_facilities, sports_account,
// sports_track, sports_calendar, sports_courses, sports_swim,
// sports_prices, sports_refund and sports_entities. All are read-only like every tool of
// the registry: the reservation, the enrolment, the purchase and the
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

// toolSportsTrack answers `sports track` (DEP-09): the athletics track of
// the Estadio Joaquín Villar, section by section. Read-only like every
// tool of the registry: the entry and the abonos are bought by the person
// on the platform or at the offices, never from here, and open_now is
// null because the portal publishes no live open state.
func toolSportsTrack(a *app.App) Tool {
	return Tool{
		Name:        "sports_track",
		Description: "La pista de atletismo del Estadio Joaquín Villar, desde la ficha del estadio y el protocolo de uso que la ficha enlaza: horario con su periodo, aviso vigente, quién puede entrar y cómo (federados, entidades, entrada, abono), los diez puntos de tramitación presenciales, la tarifa del protocolo (entrada, abonos y su caducidad, bonificaciones citadas sin concluir elegibilidad) y las normas de pista y gimnasio. open_now es null: la fuente no publica el estado de apertura en vivo. La entrada en la plataforma y la compra son el paso de la persona.",
		InputSchema: objectSchema(nil, map[string]prop{
			"section": enumProp("la sección a responder: status (por defecto), hours, rules, tickets o closures", "status", "hours", "rules", "tickets", "closures"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("section", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.SportsTrackQuery{Mode: "status"}
			if q.Mode, _, err = av.str("section"); err != nil {
				return errorResult(err), nil
			}
			if q.Mode == "" {
				q.Mode = "status"
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.SportsTrack(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Track})
		},
	}
}

// toolSportsCalendar answers `sports calendar` (DEP-01): the dates of the
// sports season in one timeline, with their source, their literal text and
// their link. Read-only: nothing is preinscribed, enrolled or booked.
func toolSportsCalendar(a *app.App) Tool {
	return Tool{
		Name:        "sports_calendar",
		Description: "El calendario de la temporada deportiva municipal de Alicante: la línea de tiempo con las fechas que la Concejalía de Deportes publica en texto — ventanas de la página de actividades (preinscripción online, sorteo, pago, vacantes por público) y plazos de cada trámite del listado (Deporte Escolar, reservas de temporada de entidades, campus, subvenciones) — cada una con su fuente, su texto literal y su enlace. El año que una ventana no escribe se toma de la temporada que la página nombra. Este programa no preinscribe, matricula ni reserva nada.",
		InputSchema: objectSchema(nil, map[string]prop{
			"season":  stringProp("la temporada que se pide, como 2026-2027: casa con la que nombra la página y con los años de las fechas"),
			"for":     enumProp("para quién: la audiencia se toma de lo que dice el título o la etiqueta de la fuente", "personas", "menores", "entidades"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("season", "for", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.SportsCalendarQuery{}
			if q.Season, _, err = av.str("season"); err != nil {
				return errorResult(err), nil
			}
			if q.For, _, err = av.str("for"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.SportsCalendar(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Entries))
		},
	}
}

// toolSportsCourses answers `sports courses` (DEP-02): the catalogue of
// municipal sports activities of the season with the age range each one
// publishes and the price table of the calendar. Read-only: nothing is
// preinscribed, enrolled or booked.
func toolSportsCourses(a *app.App) Tool {
	return Tool{
		Name:        "sports_courses",
		Description: "El catálogo de actividades y cursos de la temporada de la Concejalía de Deportes de Alicante: cada actividad (acuáticas y físicas) con el tramo de edad que su descripción publica, el nivel cuando la fuente lo nombra y la descripción literal, más la tabla de precios sin bonificar del calendario de gradas. La fuente no atribuye instalación a cada actividad. Este programa no preinscribe, matricula ni reserva nada.",
		InputSchema: objectSchema(nil, map[string]prop{
			"age":      intProp("la edad en años de la persona a la que buscas actividad; cero no filtra"),
			"family":   enumProp("la familia publicada", "acuaticas", "fisicas"),
			"level":    stringProp("texto sobre el nivel publicado y el título"),
			"facility": stringProp("aceptado: la fuente no atribuye instalación a cada actividad y la respuesta lo dice"),
			"refresh":  boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":  boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("age", "family", "level", "facility", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.SportsCoursesQuery{}
			if q.Age, _, err = av.integer("age"); err != nil {
				return errorResult(err), nil
			}
			if q.Family, _, err = av.str("family"); err != nil {
				return errorResult(err), nil
			}
			if q.Level, _, err = av.str("level"); err != nil {
				return errorResult(err), nil
			}
			if q.Facility, _, err = av.str("facility"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.SportsCourses(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Catalog})
		},
	}
}

// toolSportsSwim answers `sports swim` (DEP-02): the same catalogue with the
// aquatic family fixed (the adapted activity and the pre-natal one included).
func toolSportsSwim(a *app.App) Tool {
	return Tool{
		Name:        "sports_swim",
		Description: "La natación y las actividades acuáticas municipales de Alicante: la natación por niveles (preescolar, infantil, cadete, juvenil, adultos, mayores), el aquagym, la natación para embarazadas y la actividad acuática adaptada, con su tramo de edad publicado y el precio del calendario de gradas sin bonificar. Atajo de sports_courses con la familia acuática fijada.",
		InputSchema: objectSchema(nil, map[string]prop{
			"age":     intProp("la edad en años de la persona a la que buscas actividad; cero no filtra"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("age", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.SportsCoursesQuery{}
			if q.Age, _, err = av.integer("age"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.SportsSwim(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Catalog})
		},
	}
}

// toolSportsPrices answers `sports prices` (DEP-04): the price ordinance of
// the municipal sports facilities, cited article by article (bonifications
// with their percentage and the empadronamiento requirement, tariff blocks
// verbatim). Nothing is summarised and no eligibility is concluded.
func toolSportsPrices(a *app.App) Tool {
	return Tool{
		Name:        "sports_prices",
		Description: "El precio público de las instalaciones deportivas municipales de Alicante, citado de la ordenanza artículo por artículo: las bonificaciones (con su porcentaje y si exigen estar empadronado en Alicante) y los bloques de la tabla de tarifas (piscinas, pistas, tenis y pádel, campos…), verbatim, con la referencia de BOP de la ordenanza. No resume ni concluye elegibilidad; las bonificaciones exigen empadronamiento en la ciudad como el texto dice.",
		InputSchema: objectSchema(nil, map[string]prop{
			"activity": stringProp("texto sobre el título del bloque de tarifa y su texto (piscina, pádel, pista, tenis…)"),
			"resident": boolProp("solo las bonificaciones que exigen empadronamiento en Alicante"),
			"refresh":  boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":  boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("activity", "resident", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.SportsPricesQuery{}
			if q.Activity, _, err = av.str("activity"); err != nil {
				return errorResult(err), nil
			}
			if q.Resident, _, err = av.boolean("resident"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.SportsPrices(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Item})
		},
	}
}

// toolSportsRefund answers `sports refund` (DEP-04): the rules of the
// regulation and the ordinance about refund, cancellation and low, each
// with its article, verbatim, and the refund trámite as a handoff.
func toolSportsRefund(a *app.App) Tool {
	return Tool{
		Name:        "sports_refund",
		Description: "Las reglas de baja, devolución de precios públicos y anulación de reservas de las instalaciones deportivas municipales de Alicante, citadas artículo por artículo del reglamento de uso y de la ordenanza del precio público, con su texto literal y su enlace, y el trámite de devolución de la sede como handoff: lo presenta la persona, este programa no lo presenta ni la identifica.",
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
			q := app.SportsRefundQuery{}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.SportsRefund(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Item})
		},
	}
}

// toolSportsEntities answers `sports entities` (DEP-06): the bureaucracy of
// the clubs, centres and associations — the season reservations (with the
// bases 2026/2027), the events, the campus and the subsidies — each with its
// plazo, its dates and the link to its trámite. Read-only: presenting a
// trámite is the entity's step in the sede, never this program's.
func toolSportsEntities(a *app.App) Tool {
	return Tool{
		Name:        "sports_entities",
		Description: "La parte burocrática de los clubes, centros y asociaciones deportivas de Alicante: las reservas de temporada de las entidades (con las bases 2026/2027 y su índice de secciones), la organización de eventos, los campus y las subvenciones (las nueve líneas del hub de subvenciones), cada cosa con su plazo, sus fechas y el enlace a su trámite. La fuente no publica el estado de una solicitud, las adjudicaciones ni resoluciones. La presentación de cada trámite es un handoff: la hace la entidad en la sede.",
		InputSchema: objectSchema(nil, map[string]prop{
			"section": enumProp("la sección a responder: reservations, events, campus o grants; sin ella salen las cuatro", "reservations", "events", "campus", "grants"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("section", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.SportsEntitiesQuery{}
			if q.Section, _, err = av.str("section"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.SportsEntities(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Item})
		},
	}
}
