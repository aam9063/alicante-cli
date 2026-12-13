package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
)

// This file holds the read tools of the normativa and publications rows
// (§9): the tablon of edictos, the municipal regulations (list, search,
// show, drafts), the urban regulations, the news, the agenda and the
// official bulletins. Every handler mirrors the flags of its CLI row into
// the same use-case query, so a tool call answers exactly what the command
// answers (§6.1 envelope out, §6.3 envelope on error).

// toolNoticesList lists the tablon of edictos.
func toolNoticesList(a *app.App) Tool {
	return Tool{
		Name:        "notices_list",
		Description: "Tablón de anuncios y edictos del Ayuntamiento: los edictos municipales y de otros organismos, con filtros de fecha, texto y límite. Los edictos llevan datos de terceros: se muestran al vuelo y no se guardan.",
		InputSchema: objectSchema(nil, map[string]prop{
			"municipal": boolProp("solo edictos municipales"),
			"others":    boolProp("solo edictos de otros organismos"),
			"since":     dateProp("solo edictos publicados desde esta fecha, AAAA-MM-DD"),
			"until":     dateProp("solo edictos publicados hasta esta fecha, AAAA-MM-DD"),
			"grep":      stringProp("filtra por texto en el título, sin expresiones regulares"),
			"limit":     intProp("máximo de edictos a devolver"),
			"refresh":   boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":   boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("municipal", "others", "since", "until", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.NoticesQuery{}
			if q.Municipal, _, err = av.boolean("municipal"); err != nil {
				return errorResult(err), nil
			}
			if q.Others, _, err = av.boolean("others"); err != nil {
				return errorResult(err), nil
			}
			if q.Municipal && q.Others {
				return errorResult(usagef("Los argumentos «municipal» y «others» son excluyentes: elige uno de los dos.")), nil
			}
			if q.Since, _, err = av.date("since"); err != nil {
				return errorResult(err), nil
			}
			if q.Until, _, err = av.date("until"); err != nil {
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
			res, err := a.Notices(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Notices))
		},
	}
}

// toolRegsList lists the municipal regulations of the portal.
func toolRegsList(a *app.App) Tool {
	return Tool{
		Name:        "regs_list",
		Description: "Ordenanzas, reglamentos y ordenanzas fiscales del Ayuntamiento: el listado del portal con su tipo en dos niveles. Las referencias del boletín llegan con `regs sync`, no con el listado.",
		InputSchema: objectSchema(nil, map[string]prop{
			"area":    stringProp("solo las normas de esta área del portal (el slug, por ejemplo hacienda)"),
			"kind":    stringProp("filtra por tipo: ordenanza_fiscal, ordenanza, reglamento, estatutos, instruccion, criterio_urbanistico, decreto, otra"),
			"year":    intProp("solo normas de este año"),
			"grep":    stringProp("filtra por texto en el título, sin expresiones regulares"),
			"limit":   intProp("máximo de normas a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("area", "kind", "year", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.RegsQuery{}
			if q.Area, _, err = av.str("area"); err != nil {
				return errorResult(err), nil
			}
			if q.Kind, _, err = av.str("kind"); err != nil {
				return errorResult(err), nil
			}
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
			res, err := a.Regs(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Norms))
		},
	}
}

// toolRegsSearch searches the text of the indexed regulations.
func toolRegsSearch(a *app.App) Tool {
	return Tool{
		Name:        "regs_search",
		Description: "Busca texto en los artículos de la normativa municipal indexada, sin red: pliega acentos y mayúsculas, y cada acierto trae el fragmento y la norma. Si el índice está vacío, ejecuta antes `alicante regs sync` (la sincronización escribe, y no es una herramienta de lectura).",
		InputSchema: objectSchema([]string{"text"}, map[string]prop{
			"text":  stringProp("el texto a buscar"),
			"kind":  stringProp("acota por tipo de norma"),
			"area":  stringProp("acota por área del portal (el slug)"),
			"limit": intProp("máximo de aciertos a devolver"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("text", "kind", "area", "limit"); err != nil {
				return errorResult(err), nil
			}
			q := app.RegsSearchQuery{}
			if q.Text, err = readRequiredString(av, "text"); err != nil {
				return errorResult(err), nil
			}
			if q.Kind, _, err = av.str("kind"); err != nil {
				return errorResult(err), nil
			}
			if q.Area, _, err = av.str("area"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.RegsSearch(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Hits))
		},
	}
}

// toolRegShow serves one indexed norm, whole or one article.
func toolRegShow(a *app.App) Tool {
	return Tool{
		Name:        "reg_show",
		Description: "Una norma municipal del índice local, completa o un solo artículo por su número. El índice lo rellena `regs sync` (se ejecuta desde la CLI, nunca desde una herramienta de lectura).",
		InputSchema: objectSchema([]string{"id"}, map[string]prop{
			"id":      stringProp("el identificador de la norma (por ejemplo normativa-92)"),
			"article": intProp("muestra solo este artículo (por su número)"),
			"offline": boolProp("usa solo el índice local, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("id", "article", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.RegsShowQuery{}
			if q.ID, err = readRequiredString(av, "id"); err != nil {
				return errorResult(err), nil
			}
			if q.Article, _, err = av.integer("article"); err != nil {
				return errorResult(err), nil
			}
			if q.Offline, _, err = av.boolean("offline"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.RegsShow(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Norm})
		},
	}
}

// toolRegsDrafts lists the regulatory initiatives in progress.
func toolRegsDrafts(a *app.App) Tool {
	return Tool{
		Name:        "regs_drafts",
		Description: "Proyectos de reglamentos del Ayuntamiento y su fase de tramitación (consulta previa, exposición pública, aprobación inicial o definitiva), con el plazo y el enlace de cada fase.",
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
			q := app.RegsDraftsQuery{}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.RegsDrafts(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Drafts))
		},
	}
}

// toolUrbanRegsSearch lists the urban regulations of the portal.
func toolUrbanRegsSearch(a *app.App) Tool {
	return Tool{
		Name:        "urban_regs_search",
		Description: "Normativa urbanística del Ayuntamiento: ordenanzas urbanísticas, instrucciones y criterios interpretativos de la página de contenidos del portal. La referencia del BOP no sale del listado: la versión oficial es la publicada.",
		InputSchema: objectSchema(nil, map[string]prop{
			"kind":    stringProp("filtra por tipo: ordenanza, instruccion, criterio_urbanistico"),
			"grep":    stringProp("filtra por texto en el título, sin expresiones regulares"),
			"limit":   intProp("máximo de normas a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("kind", "grep", "limit", "refresh"); err != nil {
				return errorResult(err), nil
			}
			q := app.UrbanQuery{}
			if q.Kind, _, err = av.str("kind"); err != nil {
				return errorResult(err), nil
			}
			if q.Grep, _, err = av.str("grep"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, _, err = av.boolean("refresh"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Urban(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Norms))
		},
	}
}

// toolNews lists the municipal news.
func toolNews(a *app.App) Tool {
	return Tool{
		Name:        "news",
		Description: "Noticias del Ayuntamiento con su entradilla y su fecha de publicación, con filtros de fecha, texto y límite.",
		InputSchema: objectSchema(nil, map[string]prop{
			"since":   dateProp("solo noticias publicadas desde esta fecha, AAAA-MM-DD"),
			"until":   dateProp("solo noticias publicadas hasta esta fecha, AAAA-MM-DD"),
			"grep":    stringProp("filtra por texto en el título y la entradilla, sin expresiones regulares"),
			"limit":   intProp("máximo de noticias a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("since", "until", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.NewsQuery{}
			if q.Since, _, err = av.date("since"); err != nil {
				return errorResult(err), nil
			}
			if q.Until, _, err = av.date("until"); err != nil {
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
			res, err := a.News(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Items))
		},
	}
}

// toolEvents lists the municipal agenda.
func toolEvents(a *app.App) Tool {
	return Tool{
		Name:        "events",
		Description: "Agenda municipal: qué pasa y cuándo, con filtros de ventana (un evento de varios días entra si se solapa), texto y límite.",
		InputSchema: objectSchema(nil, map[string]prop{
			"since":   dateProp("desde esta fecha, AAAA-MM-DD (un evento entra si su ventana se solapa)"),
			"until":   dateProp("hasta esta fecha, AAAA-MM-DD"),
			"grep":    stringProp("filtra por texto en el título y la descripción, sin expresiones regulares"),
			"limit":   intProp("máximo de eventos a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("since", "until", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.EventsQuery{}
			if q.Since, _, err = av.date("since"); err != nil {
				return errorResult(err), nil
			}
			if q.Until, _, err = av.date("until"); err != nil {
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
			res, err := a.Events(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Events))
		},
	}
}

// toolBulletinList lists the Ayuntamiento's announcements in the BOE or the
// DOGV.
func toolBulletinList(a *app.App) Tool {
	return Tool{
		Name:        "bulletin_list",
		Description: "Anuncios del Ayuntamiento de Alicante en los boletines oficiales: el sumario diario del BOE o el número diario del DOGV, filtrados por fecha y texto. El texto de cada anuncio se lee en el boletín, no aquí.",
		InputSchema: objectSchema(nil, map[string]prop{
			"bulletin": enumProp("el boletín a consultar: el BOP sirve las referencias que el Ayuntamiento publica en su normativa", "boe", "dogv", "bop"),
			"since":    dateProp("primer día del recorrido, AAAA-MM-DD; el recorrido acaba hoy"),
			"grep":     stringProp("filtra por texto en el título, sin expresiones regulares"),
			"limit":    intProp("máximo de anuncios a devolver"),
			"refresh":  boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":  boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("bulletin", "since", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.BulletinQuery{}
			if q.Since, _, err = av.date("since"); err != nil {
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
			bulletin, _, err := av.str("bulletin")
			if err != nil {
				return errorResult(err), nil
			}
			var res app.BulletinResult
			switch bulletin {
			case "dogv":
				res, err = a.BulletinDOGV(ctx, q)
			case "bop":
				res, err = a.BulletinBOP(ctx, q)
			default:
				res, err = a.BulletinBOE(ctx, q)
			}
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Entries))
		},
	}
}
