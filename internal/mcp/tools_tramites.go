package mcp

import (
	"context"
	"encoding/json"

	"github.com/aam9063/alicante-cli/internal/app"
)

// This file holds the read tools of the trámites catalog, the oposiciones
// row, the carpeta ciudadana link and the universal search (§9). Every
// handler mirrors the flags of its CLI row into the same use-case query;
// the handoff of `procedure_show` and `access_link` is data for the person:
// the identification it points at is never followed (P-10).

// toolProceduresSearch searches the catalog of trámites.
func toolProceduresSearch(a *app.App) Tool {
	return Tool{
		Name:        "procedures_search",
		Description: "Catálogo de trámites del Ayuntamiento: busca por texto y área, y cada fila trae su ficha o su trámite online. Un trámite se hace con `procedures do` desde la CLI: la persona se identifica y firma.",
		InputSchema: objectSchema(nil, map[string]prop{
			"text":    stringProp("texto de búsqueda sobre el título, sin expresiones regulares"),
			"area":    stringProp("filtra por el epígrafe del catálogo"),
			"grep":    stringProp("filtra por texto, sin expresiones regulares"),
			"limit":   intProp("máximo de trámites a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("text", "area", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.ProceduresQuery{}
			if q.Text, _, err = av.str("text"); err != nil {
				return errorResult(err), nil
			}
			if q.Area, _, err = av.str("area"); err != nil {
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
			res, err := a.Procedures(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Procedures))
		},
	}
}

// toolProcedureShow serves one ficha of the catalog.
func toolProcedureShow(a *app.App) Tool {
	return Tool{
		Name:        "procedure_show",
		Description: "La ficha completa de un trámite: descripción, documentos, lugares y el enlace del trámite online con su handoff (la identificación la hace la persona). El identificador sale de `procedures_search`.",
		InputSchema: objectSchema([]string{"id"}, map[string]prop{
			"id":      stringProp("el identificador de la ficha (sale de procedures_search)"),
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
			q := app.ProcedureQuery{}
			if q.ID, err = readRequiredString(av, "id"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Procedure(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Procedure})
		},
	}
}

// toolAccessLink answers the carpeta ciudadana entry link of one section.
func toolAccessLink(a *app.App) Tool {
	return Tool{
		Name:        "access_link",
		Description: "Enlace de entrada a la carpeta ciudadana de la Sede Electrónica para una sección (tributos, empadronamiento, multas, expedientes): devuelve el handoff de §6.4. La identificación la hace la persona; este enlace nunca se sigue.",
		InputSchema: objectSchema([]string{"section"}, map[string]prop{
			"section": stringProp("una palabra que identifique la sección (por ejemplo padron, tributos, multas o expedientes)"),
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
			q := app.AccessQuery{}
			if q.Section, err = readRequiredString(av, "section"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, q.Offline, err = av.cacheFlags(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Access(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Link})
		},
	}
}

// toolJobsList lists the oposiciones and labour calls.
func toolJobsList(a *app.App) Tool {
	return Tool{
		Name:        "jobs_list",
		Description: "Convocatorias de empleo público del Ayuntamiento: oposiciones y concursos, con su año, grupo, turno, estado y plazo de instancias.",
		InputSchema: objectSchema(nil, map[string]prop{
			"year":    intProp("solo las convocatorias de este año"),
			"status":  stringProp("estado normalizado de la convocatoria (por ejemplo plazo_instancias)"),
			"group":   stringProp("grupo de la convocatoria, A1 a OAP"),
			"shift":   stringProp("turno: libre o promocion_interna"),
			"open":    boolProp("solo las convocatorias con plazo de instancias abierto"),
			"grep":    stringProp("filtra por texto en el título, sin expresiones regulares"),
			"limit":   intProp("máximo de convocatorias a devolver"),
			"refresh": boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline": boolProp("usa solo la caché del proceso, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("year", "status", "group", "shift", "open", "grep", "limit", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.JobsQuery{}
			if q.Year, _, err = av.integer("year"); err != nil {
				return errorResult(err), nil
			}
			if q.Status, _, err = av.str("status"); err != nil {
				return errorResult(err), nil
			}
			if q.Group, _, err = av.str("group"); err != nil {
				return errorResult(err), nil
			}
			if q.Shift, _, err = av.str("shift"); err != nil {
				return errorResult(err), nil
			}
			if q.Open, _, err = av.boolean("open"); err != nil {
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
			res, err := a.Jobs(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Jobs))
		},
	}
}

// toolJobShow serves one convocatoria card.
func toolJobShow(a *app.App) Tool {
	return Tool{
		Name:        "job_show",
		Description: "Una convocatoria de empleo público completa, con su ficha y el historial de estados que este programa ha observado. El identificador es AÑO/NCONV (por ejemplo 2025/18).",
		InputSchema: objectSchema([]string{"identifier"}, map[string]prop{
			"identifier": stringProp("el identificador AÑO/NCONV de la convocatoria (por ejemplo 2025/18)"),
			"refresh":    boolProp("ignora la caché del proceso y vuelve a consultar la fuente"),
			"offline":    boolProp("usa solo la caché del proceso y el historial local, sin red"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("identifier", "refresh", "offline"); err != nil {
				return errorResult(err), nil
			}
			q := app.JobQuery{}
			if q.Identifier, err = readRequiredString(av, "identifier"); err != nil {
				return errorResult(err), nil
			}
			if q.Refresh, _, err = av.boolean("refresh"); err != nil {
				return errorResult(err), nil
			}
			if q.Offline, _, err = av.boolean("offline"); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Job(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, []any{res.Job})
		},
	}
}

// toolSearch runs the universal search over the indexes that exist today:
// the command index (handed in by the composition root) and the article FTS
// of the regulations (S4: `search` is one more read tool).
func toolSearch(a *app.App) Tool {
	return Tool{
		Name:        "search",
		Description: "Buscador universal: una sola lista con los comandos de la CLI y los artículos de la normativa indexada. Los bloques sin índice local se aceptan y el aviso lo dice, en vez de fingir que se buscaron.",
		InputSchema: objectSchema([]string{"text"}, map[string]prop{
			"text":  stringProp("el texto a buscar"),
			"in":    strListProp("acota la búsqueda a algunos bloques", "commands", "regs", "procedures", "jobs", "notices", "council"),
			"limit": intProp("máximo de aciertos a devolver"),
		}),
		Handler: func(ctx context.Context, raw json.RawMessage) (ToolResult, error) {
			av, err := decodeArgs(raw)
			if err != nil {
				return errorResult(err), nil
			}
			if err := av.check("text", "in", "limit"); err != nil {
				return errorResult(err), nil
			}
			q := app.SearchQuery{}
			if q.Text, err = readRequiredString(av, "text"); err != nil {
				return errorResult(err), nil
			}
			if q.In, _, err = av.strList("in"); err != nil {
				return errorResult(err), nil
			}
			if q.Limit, err = av.limit(); err != nil {
				return errorResult(err), nil
			}
			res, err := a.Search(ctx, q)
			if err != nil {
				return errorResult(err), nil
			}
			return successResult(res.Meta, entitiesOf(res.Hits))
		},
	}
}
