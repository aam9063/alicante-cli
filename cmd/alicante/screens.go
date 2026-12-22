// The screens below the index of TUI-01 are built here, in the composition
// root, from the use cases of internal/app. internal/tui may import
// internal/app — the search screen of TUI-03 and the tramitar session
// screen of TRAMITA-07 read it — but never internal/source (AGENTS.md
// §5.1), so the screens reach the use cases through this loader and the
// Sessions seam, and the interface only renders what they return.
//
// The loader built here only reads. The tramitar session screen
// (TRAMITA-07) is the writing exception, over the six session use cases of
// internal/app through the Sessions seam: fill, click, shot and close act
// only inside the session the person opened on the screen itself, a click
// that presents is sent only when the person answers sí on the screen — her
// sí is the --confirm of the CLI, and without it nothing is sent — and a
// signature button is never pressed (AGENTS.md §5.5). Reserving or
// cancelling an appointment stays out of the interface altogether: those
// remain CLI-only behind their --confirm.
package main

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/tui"
)

// listLimit is how many rows a listing screen asks its source for: enough to
// fill a terminal several times over without turning one key press into a
// long walk of the source.
const listLimit = 40

// screenLoader builds the screen of one index row from its key, the Spanish
// name of the command (D-01).
func screenLoader(a *app.App) tui.Loader {
	return func(ctx context.Context, key string) (tui.Node, error) {
		switch key {
		case "cita":
			return appointmentServices(ctx, a)
		case "tramites":
			return procedureCatalog(ctx, a)
		case "acceder":
			return carpetaScreen(ctx, a)
		case "normativa":
			return regulationList(ctx, a)
		case "urbanismo":
			return urbanList(ctx, a)
		case "oposiciones":
			return jobList(ctx, a)
		case "bolsas":
			return poolList(ctx, a)
		case "vivienda":
			return housingMenu(ctx, a)
		case "edictos":
			return noticeList(ctx, a)
		case "boletin":
			return bulletinMenu(ctx, a)
		case "noticias":
			return newsList(ctx, a)
		case "agenda":
			return eventList(ctx, a)
		case "calendario":
			return sportsCalendarScreen(ctx, a)
		case "cursos":
			return sportsCoursesScreen(ctx, a)
		case "natacion":
			return sportsSwimScreen(ctx, a)
		case "pista":
			return trackMenu(ctx, a)
		case "entidades":
			return sportsEntitiesScreen(ctx, a)
		case "instalaciones":
			return sportsFacilitiesScreen(ctx, a)
		case "cuenta":
			return sportsAccountScreen(ctx, a)
		case "precios":
			return sportsPricesScreen(ctx, a)
		case "devoluciones":
			return sportsRefundScreen(ctx, a)
		case "pleno":
			return councilSessionsScreen(ctx, a)
		case "contratos":
			return contractsScreen(ctx, a)
		case "subvenciones":
			return grantsScreen(ctx, a)
		case "presupuesto":
			return budgetScreen(ctx, a)
		case "tributos":
			return taxesScreen(ctx, a)
		case "plazo":
			return deadlineScreen(ctx, a)
		case "inhabiles":
			return holidaysScreen(ctx, a)
		case "bus":
			return busScreen(ctx, a)
		case "tram":
			return tramScreen(ctx, a)
		case "aire":
			return airScreen(ctx, a)
		case "playas":
			return beachesScreen(ctx, a)
		case "farmacias":
			return pharmaciesScreen(ctx, a)
		case "reciclaje":
			return recyclingScreen(ctx, a)
		case "agua":
			return waterScreen(ctx, a)
		case "zbe":
			return zbeScreen(ctx, a)
		case "grua":
			return towingScreen(ctx, a)
		case "equipamientos":
			return placesScreen(ctx, a)
		case "calle":
			return streetScreen(ctx, a)
		case "objetos-perdidos":
			return lostFoundScreen(ctx, a)
		case "aviso":
			return reportIssueScreen(ctx, a)
		}
		return tui.Node{}, fmt.Errorf("«%s» todavía no tiene pantalla: usa `alicante %s --help`", key, key)
	}
}

// appointmentServices lists the services one can ask an appointment for.
// A phone-only service is a leaf: its queue is not bookable from here.
func appointmentServices(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.AppointmentServices(ctx, app.ServicesQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Cita previa"}, err
	}
	n := tui.Node{Title: "Cita previa · servicios", Note: metaNote(res.Meta)}
	for _, service := range res.Services {
		svc := service
		item := tui.Item{Label: strings.TrimSpace(svc.Area + " · " + svc.Name)}
		if svc.PhoneOnly {
			item.Hint = "solo por teléfono"
			if svc.Phone != nil {
				item.Hint = "teléfono " + *svc.Phone
			}
		} else {
			item.Hint = "días con hueco"
			item.Next = func(ctx context.Context) (tui.Node, error) {
				return appointmentDays(ctx, a, svc)
			}
		}
		n.Items = append(n.Items, item)
	}
	if len(n.Items) == 0 {
		n.Lines = append(n.Lines, "la fuente no devolvió servicios")
	}
	return n, nil
}

// appointmentDays lists the days with free slots of one service.
func appointmentDays(ctx context.Context, a *app.App, svc model.AppointmentService) (tui.Node, error) {
	res, err := a.AppointmentDays(ctx, app.DaysQuery{Area: svc.AreaID, Queue: svc.QueueID, Limit: listLimit})
	if err != nil {
		return tui.Node{Title: svc.Name}, err
	}
	n := tui.Node{Title: svc.Name + " · días", Note: metaNote(res.Meta)}
	for _, day := range res.Days {
		d := day
		n.Items = append(n.Items, tui.Item{
			Label: d.Date.String(),
			Hint:  freeSlots(d.FreeCount),
			Next: func(ctx context.Context) (tui.Node, error) {
				return appointmentSlots(ctx, a, svc, d)
			},
		})
	}
	if len(n.Items) == 0 {
		n.Lines = append(n.Lines, "no hay días con hueco en el horizonte de la fuente")
	}
	return n, nil
}

// appointmentSlots lists the free slots of one day of one service.
func appointmentSlots(ctx context.Context, a *app.App, svc model.AppointmentService, day model.AppointmentDay) (tui.Node, error) {
	res, err := a.AppointmentSlots(ctx, app.SlotsQuery{
		Area:  svc.AreaID,
		Queue: svc.QueueID,
		Date:  day.Date,
		Limit: listLimit,
	})
	if err != nil {
		return tui.Node{Title: svc.Name + " · " + day.Date.String()}, err
	}
	n := tui.Node{Title: svc.Name + " · " + day.Date.String(), Note: metaNote(res.Meta)}
	for _, slot := range res.Slots {
		line := string(slot.Time)
		if slot.Office != nil && *slot.Office != "" {
			line += " · " + *slot.Office
		}
		n.Lines = append(n.Lines, line)
	}
	if len(n.Lines) == 0 {
		n.Lines = append(n.Lines, "no quedan huecos libres ese día")
	}
	n.Lines = append(n.Lines, "", "reservar es `alicante cita reservar` con --confirm; aquí solo se mira")
	return n, nil
}

// procedureCatalog lists the catalog of trámites with their ficha one Enter
// away.
func procedureCatalog(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Procedures(ctx, app.ProceduresQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Trámites"}, err
	}
	n := tui.Node{Title: "Trámites · catálogo", Note: metaNote(res.Meta)}
	for _, procedure := range res.Procedures {
		proc := procedure
		n.Items = append(n.Items, tui.Item{
			Label: proc.Title,
			Hint:  procedureHint(proc),
			Next: func(ctx context.Context) (tui.Node, error) {
				return procedureDetail(ctx, a, proc)
			},
		})
	}
	if len(n.Items) == 0 {
		n.Lines = append(n.Lines, "la fuente no devolvió trámites")
	}
	return n, nil
}

// procedureDetail renders the ficha of one trámite: where it is done, what it
// needs and the handoff the person follows with their own identification.
func procedureDetail(ctx context.Context, a *app.App, proc model.Procedure) (tui.Node, error) {
	res, err := a.Procedure(ctx, app.ProcedureQuery{ID: proc.ID})
	if err != nil {
		return tui.Node{Title: proc.Title}, err
	}
	p := res.Procedure
	n := tui.Node{Title: p.Title, Note: metaNote(res.Meta)}
	if p.Area != nil && *p.Area != "" {
		n.Lines = append(n.Lines, "Área: "+*p.Area)
	}
	if p.OnlineURL != nil && *p.OnlineURL != "" {
		n.Lines = append(n.Lines, "En línea: "+*p.OnlineURL)
	}
	if len(p.Places) > 0 {
		n.Lines = append(n.Lines, "Dónde: "+strings.Join(p.Places, " · "))
	}
	if p.Description != nil && *p.Description != "" {
		n.Lines = append(n.Lines, "", *p.Description)
	}
	if p.Handoff != nil {
		n.Lines = append(n.Lines, "", "Cómo se hace: "+p.Handoff.Instructions)
		if p.Handoff.URL != "" {
			n.Lines = append(n.Lines, "Enlace: "+p.Handoff.URL)
		}
		if len(p.Handoff.Methods) > 0 {
			n.Lines = append(n.Lines, "Métodos: "+strings.Join(p.Handoff.Methods, " · "))
		}
	}
	if len(p.Documents) > 0 {
		n.Lines = append(n.Lines, "", "Documentos:")
		for _, doc := range p.Documents {
			n.Lines = append(n.Lines, "  · "+doc.Title)
		}
	}
	n.Lines = append(n.Lines, "", "este trámite lo presenta la persona identificándose ella misma")
	return n, nil
}

// regulationList lists the normas the portal listing carries, each one
// with its detail screen one Enter away. The detail reads the local index
// (RegsShow), not the listing: the text of its articles is the indexed one,
// verbatim (P-04, TUI-02 S4).
func regulationList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Regs(ctx, app.RegsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Normativa"}, err
	}
	n := tui.Node{Title: "Normativa · normas", Note: metaNote(res.Meta)}
	for _, norm := range res.Norms {
		row := norm
		item := tui.Item{Label: row.Title}
		if row.ApprovedAt != nil {
			item.Hint = row.ApprovedAt.String()
		}
		item.Next = func(ctx context.Context) (tui.Node, error) {
			return regulationDetail(ctx, a, row.ID)
		}
		n.Items = append(n.Items, item)
	}
	if len(n.Items) == 0 {
		n.Lines = append(n.Lines, "el listado del portal no devolvió normas; el índice local se llena con `alicante normativa sync`")
	}
	return n, nil
}

// regulationDetail shows one norm of the local index (TUI-02 S4): its
// title, its bulletin reference and its articles, each one anchored so the
// screen walks them article by article with the keys it already has. The
// article text is the indexed text, verbatim: no summary, no rewrite
// (P-04). When the norm is not in the index the use case answers the
// error the screen shows in its note: it says so and names the sync
// command, instead of showing a norm that looks empty.
func regulationDetail(ctx context.Context, a *app.App, id string) (tui.Node, error) {
	res, err := a.RegsShow(ctx, app.RegsShowQuery{ID: id})
	if err != nil {
		return tui.Node{Title: id}, err
	}
	norm := res.Norm
	n := tui.Node{Title: norm.Title, Note: metaNote(res.Meta)}
	n.Lines = append(n.Lines, regsReference(norm))
	if len(norm.Articles) == 0 {
		n.Lines = append(n.Lines, "", "El texto de esta norma no se pudo partir en artículos.")
		return n, nil
	}
	for i, article := range norm.Articles {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Anchors = append(n.Anchors, len(n.Lines))
		n.Lines = append(n.Lines, regsArticleHeader(article), strings.TrimSpace(article.Text))
	}
	if res.Meta.Notice != nil {
		n.Lines = append(n.Lines, "", *res.Meta.Notice)
	}
	return n, nil
}

// regsArticleHeader is the header of one article, the same words the CLI
// renders for it: its number and the heading the source gave.
func regsArticleHeader(article model.Article) string {
	number := "s/n"
	if article.Number != "" {
		number = article.Number
	}
	heading := ""
	if article.Heading != nil && *article.Heading != "" {
		heading = " · " + *article.Heading
	}
	return "Artículo " + number + heading
}

// regsReference is the publication reference the CLI renders for a norm:
// the bulletin it names, or the sentence that says the reference is still
// unverified (P-05).
func regsReference(norm model.Regulation) string {
	if norm.Bulletin == nil {
		return "Referencia de publicación sin verificar: la versión oficial es la del boletín."
	}
	line := string(norm.Bulletin.Name)
	if norm.Bulletin.Number != nil {
		line += " nº " + *norm.Bulletin.Number
	}
	if norm.Bulletin.Date != nil {
		line += ", de " + spanishDay(norm.Bulletin.Date.Time())
	}
	return line
}

// jobList lists the convocatorias of empleo público with their state and
// their seats, each one with its ficha and its observed history one Enter
// away (TUI-02 S5). A card without NCONV cannot be resolved to a ficha,
// so it stays a leaf of the listing.
func jobList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Jobs(ctx, app.JobsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Oposiciones"}, err
	}
	n := tui.Node{Title: "Oposiciones · convocatorias", Note: metaNote(res.Meta)}
	for _, call := range res.Jobs {
		row := call
		item := tui.Item{
			Label: fmt.Sprintf("%d  %s", row.Year, row.Title),
			Hint:  jobState(row.Status),
		}
		if row.Seats != nil {
			item.Hint += fmt.Sprintf(" · %d plazas", *row.Seats)
		}
		if row.NConv != nil && *row.NConv != "" {
			ident := fmt.Sprintf("%d/%s", row.Year, *row.NConv)
			item.Next = func(ctx context.Context) (tui.Node, error) {
				return jobDetail(ctx, a, ident)
			}
		}
		n.Items = append(n.Items, item)
	}
	if len(n.Items) == 0 {
		n.Lines = append(n.Lines, "la fuente no devolvió convocatorias")
	}
	return n, nil
}

// jobDetail shows one convocatoria (TUI-02 S5): its state and the history
// of states THIS program has observed, each entry with the date of its
// observation, in the same sentences the CLI prints (OPO-02). The history
// is what this program saw, never an official record of the source; a
// first reading says it is the first.
func jobDetail(ctx context.Context, a *app.App, ident string) (tui.Node, error) {
	res, err := a.Job(ctx, app.JobQuery{Identifier: ident})
	if err != nil {
		return tui.Node{Title: ident}, err
	}
	j := res.Job
	n := tui.Node{
		Title: fmt.Sprintf("Convocatoria %s · %s", j.Base.ID, j.Title),
		Note:  metaNote(res.Meta),
	}
	n.Lines = append(n.Lines, "Estado: "+jobState(j.Status), "")
	n.Lines = append(n.Lines, "Historial de estados observado por este programa · el más antiguo primero:")
	for _, o := range res.History {
		n.Lines = append(n.Lines, fmt.Sprintf("- %s · observado el %s", jobState(o.Status), spanishDay(o.ObservedAt)))
	}
	if !res.Observed {
		n.Lines = append(n.Lines, "Sin observaciones anteriores: esta lectura es la primera que este programa guarda.")
	}
	return n, nil
}

// jobState is the Spanish phrase of each normalized publication state of a
// convocatoria, the same words the CLI renders (the helpers of internal/cli
// are unexported, so the composition root keeps its own mirror).
func jobState(status string) string {
	switch status {
	case model.JobCallStatePublicacionBases:
		return "publicación de bases"
	case model.JobCallStatePlazoInstancias:
		return "plazo de instancias abierto"
	case model.JobCallStateFinPlazoInstancias:
		return "plazo de instancias cerrado"
	case model.JobCallStateListasProvisionales:
		return "listas provisionales"
	case model.JobCallStateListasDefinitivas:
		return "listas definitivas"
	case model.JobCallStateFechaPrimerExamen:
		return "fecha del primer examen publicada"
	case model.JobCallStateCalificacionOposicion:
		return "calificación de la oposición publicada"
	case model.JobCallStateCalificacionGlobal:
		return "calificación global publicada"
	default:
		return status
	}
}

// jobMonths are the Spanish month names the readable dates use (UX-04),
// the same list the CLI renders dates with.
var jobMonths = []string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// spanishDay renders an instant as its calendar day in Spanish (UX-04),
// the same words the CLI prints for the dates of a history entry.
func spanishDay(t time.Time) string {
	return fmt.Sprintf("%d de %s de %d", t.Day(), jobMonths[t.Month()-1], t.Year())
}

// poolList lists the bolsas de empleo temporal (OPO-03): the same facts the
// CLI readable output renders — the count of the header, and each bolsa
// with its identity, group, shift, access, the state its ficha publishes,
// the ficha link and its documents — plus the meta note and the notice when
// the use case sets one. A bolsa is a list of people: the screen renders
// convocatorias, states and documents, never the people of the pool (S4).
// Each bolsa is already the card merged with its ficha, so a row is the
// whole answer and stays a leaf.
func poolList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.JobPools(ctx, app.JobPoolsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Bolsas"}, err
	}
	n := tui.Node{
		Title: "Bolsas de empleo temporal · " + poolCount(len(res.Pools)),
		Note:  metaNote(res.Meta),
	}
	for i, pool := range res.Pools {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines,
			fmt.Sprintf("%d  %s", i+1, pool.Title),
			fmt.Sprintf("Convocatoria %s · Grupo %s · Turno %s", pool.Base.ID, jobGroup(pool.Group), jobShift(pool.Shift)),
			fmt.Sprintf("%s · Estado: %s", jobAccess(pool.Access), jobState(pool.Status)),
			"Ficha: "+pool.Base.SourceURL,
		)
		if len(pool.Documents) > 0 {
			n.Lines = append(n.Lines, "Documentos · "+jobCountDocuments(len(pool.Documents)))
			for _, doc := range pool.Documents {
				url := ""
				if doc.URL != nil {
					url = *doc.URL
				}
				n.Lines = append(n.Lines, fmt.Sprintf("  - %s · %s", doc.Title, url))
			}
		}
	}
	if len(res.Pools) == 0 {
		n.Lines = append(n.Lines, "Sin bolsas con los filtros indicados.")
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n, nil
}

// poolCount is the count phrase of the header with Spanish agreement: one
// bolsa is «1 bolsa», zero and more are «N bolsas», the same words the CLI
// renders.
func poolCount(n int) string {
	if n == 1 {
		return "1 bolsa"
	}
	return fmt.Sprintf("%d bolsas", n)
}

// jobCountDocuments is the count phrase of the documents block with Spanish
// agreement: one document is «1 documento», zero and more are «N
// documentos», the same words the CLI renders.
func jobCountDocuments(n int) string {
	if n == 1 {
		return "1 documento"
	}
	return fmt.Sprintf("%d documentos", n)
}

// jobGroup renders the group of the card, or a dash when the source gave
// none (P-04), as the CLI renders it.
func jobGroup(group *string) string {
	if group == nil {
		return "-"
	}
	return *group
}

// jobShift renders the shift of the card, or a dash when the source gave
// none (P-04), with the same Spanish phrases the CLI renders.
func jobShift(shift *model.JobCallShift) string {
	if shift == nil {
		return "-"
	}
	switch *shift {
	case model.ShiftLibre:
		return "libre"
	case model.ShiftPromocionInterna:
		return "promoción interna"
	case model.ShiftPromocionInteradministrativa:
		return "promoción interadministrativa"
	case model.ShiftMovilidad:
		return "movilidad"
	case model.ShiftEstabilizacion:
		return "estabilización"
	case model.ShiftLibreDiversidadFuncional:
		return "libre (diversidad funcional)"
	case model.ShiftEstabilizacionDiversidadFuncional:
		return "estabilización (diversidad funcional)"
	case model.ShiftDiversidadFuncional:
		return "diversidad funcional"
	default:
		return string(*shift)
	}
}

// jobAccess renders the access type of the card, or a dash when the source
// gave none (P-04), with the same Spanish phrases the CLI renders.
func jobAccess(access *model.JobCallAccess) string {
	if access == nil {
		return "-"
	}
	switch *access {
	case model.AccessConcursoOposicion:
		return "concurso-oposición"
	case model.AccessConcurso:
		return "concurso"
	default:
		return "oposición"
	}
}

// noticeList lists the edictos of the electronic seat. It renders the title
// the source publishes and never copies the body of a third party (P-07).
func noticeList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Notices(ctx, app.NoticesQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Edictos"}, err
	}
	n := tui.Node{Title: "Edictos · tablón", Note: metaNote(res.Meta)}
	for _, notice := range res.Notices {
		line := notice.Title
		if notice.PublishedAt != nil {
			line += "  ·  " + notice.PublishedAt.Format("2006-01-02")
		}
		n.Lines = append(n.Lines, line)
	}
	if len(n.Lines) == 0 {
		n.Lines = append(n.Lines, "la fuente no devolvió edictos")
	}
	return n, nil
}

// urbanSlugPrefix is the prefix internal/app gives the id of an urban norm
// (urban-<slug>): the slug is the ficha the contents page names, the one
// `alicante urbanismo show SLUG` asks for. The composition root keeps its own
// mirror because the use case does not export the constant.
const urbanSlugPrefix = "urban-"

// urbanGroupLabels are the names of the contents page sections, the group of
// each row, keyed by the kind the section maps onto in ARRANQUE §4: the same
// words the CLI prints for the group of a row.
var urbanGroupLabels = map[model.RegulationKind]string{
	model.KindOrdenanza:   "Ordenanzas",
	model.KindInstruccion: "Instrucciones",
	model.KindCriterioUrb: "Criterios interpretativos",
}

// regsKindLabels are the readable Spanish names of the kinds of a norm, the
// same words the CLI prints for it.
var regsKindLabels = map[model.RegulationKind]string{
	model.KindOrdenanzaFiscal: "ordenanza fiscal",
	model.KindOrdenanza:       "ordenanza",
	model.KindReglamento:      "reglamento",
	model.KindEstatutos:       "estatutos",
	model.KindInstruccion:     "instrucción",
	model.KindCriterioUrb:     "criterio urbanístico",
	model.KindDecreto:         "decreto",
	model.KindOtra:            "otra norma",
}

// regsSubkindLabels are the readable Spanish words of the subkinds the
// sources answer, the same list the CLI renders.
var regsSubkindLabels = map[string]string{
	"impuesto":              "impuesto",
	"tasa":                  "tasa",
	"precio_publico":        "precio público",
	"contribucion_especial": "contribución especial",
}

// urbanList lists the norms of the municipal urban planning contents page
// (URB-01), each with its group and type as the CLI prints them and its
// ficha one Enter away. The annotation the contents page writes after each
// row travels to the ficha, and the P-05 notice says the BOP reference is
// still unverified.
func urbanList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Urban(ctx, app.UrbanQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Urbanismo"}, err
	}
	n := tui.Node{Title: "Urbanismo · normas", Note: metaNote(res.Meta)}
	for _, norm := range res.Norms {
		row := norm
		item := tui.Item{
			Label: row.Title,
			Hint:  fmt.Sprintf("grupo %s · tipo %s", urbanGroupLine(row.Kind), regsKindLabels[row.Kind]),
		}
		if slug := urbanSlug(row); slug != "" {
			note := res.Notes[row.ID]
			item.Next = func(ctx context.Context) (tui.Node, error) {
				return urbanDetail(ctx, a, slug, note)
			}
		}
		n.Items = append(n.Items, item)
	}
	if len(n.Items) == 0 {
		n.Lines = append(n.Lines, "la fuente no devolvió normas urbanísticas")
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n, nil
}

// urbanSlug is the ficha slug an id of the urban listing carries; empty when
// the id does not carry the prefix, so the row stays a leaf instead of
// inventing a ficha.
func urbanSlug(norm model.Regulation) string {
	if !strings.HasPrefix(norm.ID, urbanSlugPrefix) {
		return ""
	}
	return strings.TrimPrefix(norm.ID, urbanSlugPrefix)
}

// urbanGroupLine is the group of a row: the section of the contents page the
// kind came from. A kind outside the mapping is not answerable and names
// itself, as in the CLI.
func urbanGroupLine(kind model.RegulationKind) string {
	if group, ok := urbanGroupLabels[kind]; ok {
		return group
	}
	return string(kind)
}

// urbanDetail shows the ficha of one urban norm (URB-01): the type and area,
// the publication reminder (P-05), the Clasificación, the responsable
// service, the description, the last-update day and the official PDF — the
// same facts the CLI show renders, plus the annotation the contents page
// wrote after the row.
func urbanDetail(ctx context.Context, a *app.App, slug, listingNote string) (tui.Node, error) {
	res, err := a.UrbanShow(ctx, app.UrbanShowQuery{Slug: slug})
	if err != nil {
		return tui.Node{Title: slug}, err
	}
	norm := res.Norm
	n := tui.Node{Title: norm.Title, Note: metaNote(res.Meta)}
	if listingNote != "" {
		n.Lines = append(n.Lines, listingNote)
	}
	n.Lines = append(n.Lines, regsTypeLine(norm), regsReference(norm))
	if len(res.Areas) > 0 {
		n.Lines = append(n.Lines, "Clasificación: "+spanishJoin(res.Areas))
	}
	if len(res.Services) > 0 {
		n.Lines = append(n.Lines, "Servicio: "+spanishJoin(res.Services))
	}
	if res.Description != "" {
		n.Lines = append(n.Lines, "Descripción: "+res.Description)
	}
	if res.LastUpdate != nil {
		n.Lines = append(n.Lines, "Última actualización: "+spanishDay(res.LastUpdate.Time()))
	}
	if norm.PDFURL != nil {
		n.Lines = append(n.Lines, *norm.PDFURL)
	}
	if res.Meta.Notice != nil {
		n.Lines = append(n.Lines, "", *res.Meta.Notice)
	}
	return n, nil
}

// regsTypeLine renders the type of a norm as the CLI does: the kind, the
// subtype when the taxonomy gives it and the area when the ficha carries one.
func regsTypeLine(norm model.Regulation) string {
	line := regsKindLabels[norm.Kind]
	if norm.Subkind != nil {
		if label, ok := regsSubkindLabels[*norm.Subkind]; ok {
			line += " · " + label
		} else {
			line += " · " + *norm.Subkind
		}
	}
	if norm.Area != nil {
		line += " · área " + *norm.Area
	}
	return line
}

// spanishJoin writes a list of names the readable way: «a» for one, «a y b»
// for two, «a, b y c» for more, the same words the CLI renders.
func spanishJoin(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " y " + names[1]
	default:
		return strings.Join(names[:len(names)-1], ", ") + " y " + names[len(names)-1]
	}
}

// bulletinMenu offers the three bulletins the use cases and the CLI drive:
// the BOE and the DOGV of the day the use case defaults to, and the BOP
// references the Ayuntamiento publishes in its own normativa.
func bulletinMenu(_ context.Context, a *app.App) (tui.Node, error) {
	n := tui.Node{Title: "Boletín · anuncios del Ayuntamiento"}
	for _, boletin := range []string{"boe", "dogv", "bop"} {
		name := boletin
		item := tui.Item{Label: bulletinLabel(name), Hint: bulletinAPILabel(name)}
		item.Next = func(ctx context.Context) (tui.Node, error) {
			return bulletinEntries(ctx, a, name)
		}
		n.Items = append(n.Items, item)
	}
	return n, nil
}

// bulletinCount is the count phrase of the header with Spanish agreement:
// one announcement is «1 anuncio», zero and more are «N anuncios».
func bulletinCount(n int) string {
	if n == 1 {
		return "1 anuncio"
	}
	return fmt.Sprintf("%d anuncios", n)
}

// bulletinLabel is the name of each bulletin branch, the same header word
// the CLI renders.
func bulletinLabel(boletin string) string {
	switch boletin {
	case "dogv":
		return "DOGV"
	case "bop":
		return "BOP"
	}
	return "BOE"
}

// bulletinAPILabel is the footer label of the API each branch reads.
func bulletinAPILabel(boletin string) string {
	switch boletin {
	case "dogv":
		return "API del DOGV (dogv.gva.es)"
	case "bop":
		return "referencias al BOP publicadas por el Ayuntamiento"
	}
	return "API de datos abiertos del BOE"
}

// bulletinEmptyWord is the noun of the empty-day sentence: the BOE serves
// daily sumarios, the DOGV daily numbers.
func bulletinEmptyWord(boletin string) string {
	switch boletin {
	case "dogv":
		return "números consultados"
	case "bop":
		return "referencias publicadas por el Ayuntamiento"
	}
	return "sumarios consultados"
}

// bulletinEntries loads one bulletin branch and renders the facts the CLI
// textual output renders: each announcement with its bulletin day, number,
// kind and URL, the honest empty sentence, the meta note and the notice.
func bulletinEntries(ctx context.Context, a *app.App, boletin string) (tui.Node, error) {
	label := bulletinLabel(boletin)
	q := app.BulletinQuery{Limit: listLimit}
	var (
		res app.BulletinResult
		err error
	)
	switch boletin {
	case "dogv":
		res, err = a.BulletinDOGV(ctx, q)
	case "bop":
		res, err = a.BulletinBOP(ctx, q)
	default:
		res, err = a.BulletinBOE(ctx, q)
	}
	if err != nil {
		return tui.Node{Title: label}, err
	}
	n := tui.Node{
		Title: label + " · " + bulletinCount(len(res.Entries)) + " del Ayuntamiento",
		Note:  metaNote(res.Meta),
	}
	for i, e := range res.Entries {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		boletinLine := "Boletín del " + e.Date.String()
		if e.Number != nil {
			boletinLine += " (nº " + *e.Number + ")"
		}
		n.Lines = append(n.Lines,
			fmt.Sprintf("%d  %s", i+1, e.Title),
			boletinLine+" · "+kindOrEmpty(e.Kind),
			e.URL,
		)
	}
	if len(res.Entries) == 0 {
		n.Lines = append(n.Lines, "Sin anuncios del Ayuntamiento en los "+bulletinEmptyWord(boletin)+".")
	}
	if res.Meta.Notice != nil {
		n.Lines = append(n.Lines, "", *res.Meta.Notice)
	}
	return n, nil
}

// kindOrEmpty renders the kind line: the section and epigraph the item
// carries, or the neutral dash when the source gave none.
func kindOrEmpty(kind *string) string {
	if kind == nil || *kind == "" {
		return "—"
	}
	return *kind
}

// newsList lists the news of the portal (PUB-01): each item with its title,
// its publication day or the honest «Sin fecha de publicación», its
// entradilla and its link, the meta note and the depth notice of the walk.
func newsList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.News(ctx, app.NewsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Noticias"}, err
	}
	n := tui.Node{Title: "Noticias del Ayuntamiento", Note: metaNote(res.Meta)}
	for i, item := range res.Items {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		when := "Sin fecha de publicación"
		if item.PublishedAt != nil {
			when = "Publicada el " + spanishDay(*item.PublishedAt)
		}
		n.Lines = append(n.Lines, item.Title, when)
		if item.Summary != nil {
			n.Lines = append(n.Lines, *item.Summary)
		}
		n.Lines = append(n.Lines, item.URL)
	}
	if len(res.Items) == 0 {
		n.Lines = append(n.Lines, "la fuente no devolvió noticias")
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n, nil
}

// eventList lists the municipal agenda (PUB-01): each event with its title,
// its dates and hours as the page publishes them, its category, its
// description and its link, with the meta note.
func eventList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Events(ctx, app.EventsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Agenda"}, err
	}
	n := tui.Node{Title: "Agenda del Ayuntamiento", Note: metaNote(res.Meta)}
	for i, event := range res.Events {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, event.Title)
		if line := eventDateLine(event); line != "" {
			n.Lines = append(n.Lines, line)
		}
		if event.Category != nil {
			n.Lines = append(n.Lines, *event.Category)
		}
		if event.Description != nil {
			n.Lines = append(n.Lines, *event.Description)
		}
		n.Lines = append(n.Lines, event.URL)
	}
	if len(res.Events) == 0 {
		n.Lines = append(n.Lines, "la fuente no devolvió eventos")
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n, nil
}

// eventDateLine renders the date range of an event as the page publishes it,
// the same words the CLI prints: the day, or two days joined by «–», plus
// the free-text hours when they are there.
func eventDateLine(event model.Event) string {
	line := ""
	switch {
	case event.StartsAt != nil && event.EndsAt != nil:
		line = spanishDay(*event.StartsAt)
		if !sameCalendarDay(*event.StartsAt, *event.EndsAt) {
			line += " – " + spanishDay(*event.EndsAt)
		}
	case event.StartsAt != nil:
		line = spanishDay(*event.StartsAt)
	case event.EndsAt != nil:
		line = spanishDay(*event.EndsAt)
	}
	hours := ""
	switch {
	case event.StartTime != nil && event.EndTime != nil:
		hours = *event.StartTime + " " + *event.EndTime
	case event.StartTime != nil:
		hours = *event.StartTime
	case event.EndTime != nil:
		hours = *event.EndTime
	}
	if hours == "" {
		return line
	}
	if line == "" {
		return hours
	}
	return line + " · " + hours
}

// sameCalendarDay reports whether two instants fall on the same calendar day
// in the zone they carry.
func sameCalendarDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// procedureHint is the one-line hint of a row of the catalog: where the
// trámite is done and whether it can start online.
func procedureHint(proc model.Procedure) string {
	if proc.Handoff != nil && proc.Handoff.URL != "" {
		return "en línea"
	}
	if proc.OnlineURL != nil && *proc.OnlineURL != "" {
		return "en línea"
	}
	if len(proc.Places) > 0 {
		return "presencial"
	}
	return ""
}

// freeSlots names the free slots of one day.
func freeSlots(n int) string {
	if n == 1 {
		return "1 hueco"
	}
	return fmt.Sprintf("%d huecos", n)
}

// housingMenu offers the four read-only sub-views of the housing row the
// use cases support without free-form input: the programmes with their
// cited requirements, the census handoff, the crossed calls and the curated
// promotions. Every branch passes no personal data and stores nothing
// (AGENTS.md §5.1).
func housingMenu(_ context.Context, a *app.App) (tui.Node, error) {
	n := tui.Node{Title: "Vivienda · programas, censo, convocatorias y promociones"}
	branches := []struct {
		key   string
		label string
		hint  string
	}{
		{"programas", "Programas", "programas municipales de arrendamiento con requisitos citados y handoff"},
		{"censo", "Censo", "los cinco trámites del censo de demandantes y su handoff"},
		{"convocatorias", "Convocatorias", "convocatorias de vivienda publicadas, cruzadas con BDNS y el DOGV"},
		{"promociones", "Promociones", "promociones públicas y protegidas, cada estado con fecha y evidencia"},
	}
	for _, branch := range branches {
		name := branch.key
		item := tui.Item{Label: branch.label, Hint: branch.hint}
		item.Next = func(ctx context.Context) (tui.Node, error) {
			switch name {
			case "programas":
				return housingProgramsScreen(ctx, a)
			case "censo":
				return housingCensusScreen(ctx, a)
			case "convocatorias":
				return housingCallsScreen(ctx, a)
			default:
				return housingPromotionsScreen(ctx, a)
			}
		}
		n.Items = append(n.Items, item)
	}
	return n, nil
}

// housingProgramsCount is the count phrase of the programmes header with
// Spanish agreement, the same words the CLI renders.
func housingProgramsCount(n int) string {
	if n == 1 {
		return "1 programa"
	}
	return fmt.Sprintf("%d programas", n)
}

// housingProgramsScreen renders the programmes listing with the same facts
// the CLI readable output renders — the cited page requirements verbatim and
// the published handoff channels — with the meta note and notice. Each
// programme is also a selectable row that opens its clause-by-clause cited
// requirements (HousingRequirements).
func housingProgramsScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.HousingPrograms(ctx, app.HousingProgramsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Programas municipales de arrendamiento"}, err
	}
	n := tui.Node{
		Title: "Programas municipales de arrendamiento · " + housingProgramsCount(len(res.Programs)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Programs) == 0 {
		n.Lines = append(n.Lines, "Sin programas que servir.")
	}
	for i, program := range res.Programs {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s", i+1, program.Name))
		n.Lines = append(n.Lines, housingRequirementLines(program.Requirements, "  ")...)
		n.Lines = append(n.Lines, "Cómo apuntarse: "+program.HowToRegister.Notice)
		if len(program.HowToRegister.Electronic) > 0 {
			n.Lines = append(n.Lines, "En línea:")
			for _, link := range program.HowToRegister.Electronic {
				n.Lines = append(n.Lines, "  - "+link.Label+": "+link.URL)
			}
		}
		if len(program.HowToRegister.InPerson) > 0 {
			n.Lines = append(n.Lines, "Presencial:")
			for _, line := range program.HowToRegister.InPerson {
				n.Lines = append(n.Lines, "  - "+line)
			}
		}
		row := program
		n.Items = append(n.Items, tui.Item{
			Label: row.Name,
			Hint:  "requisitos citados, cláusula por cláusula",
			Next: func(ctx context.Context) (tui.Node, error) {
				return housingRequirementsScreen(ctx, a, row.ID)
			},
		})
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n, nil
}

// housingRequirementsScreen renders the cited requirements of one programme:
// every group with its citation and its verbatim lines, the meta note and
// the notice. The text is never summarized and nothing concludes eligibility.
func housingRequirementsScreen(ctx context.Context, a *app.App, programme string) (tui.Node, error) {
	res, err := a.HousingRequirements(ctx, app.HousingRequirementsQuery{Programme: programme})
	if err != nil {
		return tui.Node{Title: programme}, err
	}
	n := tui.Node{Title: "Requisitos · " + res.Answer.Programme, Note: metaNote(res.Meta)}
	n.Lines = append(n.Lines, housingRequirementLines(res.Answer.Requirements, "")...)
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n, nil
}

// housingRequirementLines renders each cited group as the CLI does: the
// citation as its heading and the published lines verbatim under it.
func housingRequirementLines(groups []app.HousingRequirementGroup, indent string) []string {
	lines := make([]string, 0, len(groups)*2)
	for _, group := range groups {
		lines = append(lines, indent+"— "+group.Citation.Citation)
		for _, line := range group.Lines {
			lines = append(lines, indent+"    "+line)
		}
	}
	return lines
}

// housingCensusCount is the count phrase of the census header with Spanish
// agreement, the same words the CLI renders.
func housingCensusCount(n int) string {
	if n == 1 {
		return "1 trámite"
	}
	return fmt.Sprintf("%d trámites", n)
}

// housingCensusScreen renders the five census procedures as a handoff
// screen: what each sheet publishes, the presentation handoff with the
// direct URL of the tramitador the sheet links (data for the person to
// identify with certificate or Cl@ve and continue on their own — the
// screen never calls it) and the renewal reminder, with the meta note and
// notice. The screen never passes an inscription date, so the reminder
// states the published rule without computing a date for anyone.
func housingCensusScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.HousingCensus(ctx, app.HousingCensusQuery{})
	if err != nil {
		return tui.Node{Title: "Censo de demandantes"}, err
	}
	n := tui.Node{
		Title: "Censo de demandantes de vivienda pública en arrendamiento · " + housingCensusCount(len(res.Steps)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Steps) == 0 {
		n.Lines = append(n.Lines, "Sin trámites que servir.")
	}
	for i, step := range res.Steps {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  [%s] %s", i+1, step.Kind, step.Title))
		n.Lines = append(n.Lines, housingCensusLines("Objeto:", step.Object)...)
		n.Lines = append(n.Lines, housingCensusLines("Observaciones:", step.Observations)...)
		if len(step.Documentation) > 0 {
			n.Lines = append(n.Lines, housingCensusLines("Documentación:", step.Documentation)...)
		}
		if len(step.Models) > 0 {
			n.Lines = append(n.Lines, "Modelos:")
			for _, model := range step.Models {
				n.Lines = append(n.Lines, "  - "+model.Label+": "+model.URL)
			}
		}
		if step.Bases != nil {
			n.Lines = append(n.Lines, "Bases: "+step.Bases.Label+" — "+step.Bases.URL)
		}
		if step.RenewalReminder != nil {
			n.Lines = append(n.Lines, housingCensusReminderLines(step.RenewalReminder)...)
		}
		n.Lines = append(n.Lines, "Cómo se presenta: "+step.Handoff.Notice)
		if step.Handoff.URL != "" {
			n.Lines = append(n.Lines, "Enlace al tramitador: "+step.Handoff.URL)
			n.Lines = append(n.Lines, "  "+app.HousingCensusLinkInstruction)
		}
		if len(step.Handoff.Place) > 0 {
			n.Lines = append(n.Lines, "Lugar de presentación:")
			for _, line := range step.Handoff.Place {
				n.Lines = append(n.Lines, "  - "+line)
			}
		}
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n, nil
}

// housingCensusLines renders one published block of a census step, verbatim.
func housingCensusLines(heading string, lines []string) []string {
	if len(lines) == 0 {
		return nil
	}
	out := []string{heading}
	for _, line := range lines {
		out = append(out, "  - "+line)
	}
	return out
}

// housingCensusReminderLines renders the renewal reminder: the published
// rule cited, and — only when the reminder carries dates — the two-year
// arithmetic, with the honest adjustment and future clauses the CLI prints.
func housingCensusReminderLines(remind *app.HousingCensusReminder) []string {
	lines := []string{
		"Recordatorio de renovación:",
		"  Regla publicada: «" + remind.Rule + "»",
		"  — " + remind.Citation + " (" + remind.URL + ")",
	}
	if remind.InscriptionDate != "" && remind.ValidityUntil != "" {
		lines = append(lines, fmt.Sprintf("  Si la inscripción es del %s, la vigencia de dos años llega hasta el %s y la renovación debe pedirse dentro de ese periodo. La fecha no se guarda: solo se usó para esta aritmética.", remind.InscriptionDate, remind.ValidityUntil))
		if remind.Adjusted {
			lines = append(lines, "  El aniversario de la alta no existe en el año en que los dos años terminan: la vigencia acaba el último día de ese mes.")
		}
		if remind.Future {
			lines = append(lines, "  La fecha de alta que pasaste es posterior a hoy: la aritmética se sirve igual (va sobre la regla publicada), pero comprueba la fecha.")
		}
		return lines
	}
	lines = append(lines, "  La vigencia dura dos años desde la fecha de alta. Con --inscription-date AAAA-MM-DD el comando calcula hasta cuándo llega la tuya; la fecha no se guarda.")
	return lines
}

// housingCallsCount is the count phrase of the calls header with Spanish
// agreement, the same words the CLI renders.
func housingCallsCount(n int) string {
	if n == 1 {
		return "1 convocatoria"
	}
	return fmt.Sprintf("%d convocatorias", n)
}

// housingCallsScreen renders the crossed calls listing with the same facts
// the CLI readable output renders: the computed state as arithmetic over the
// published dates, the window, amount, conditions, channels, bases, evidence
// and provenance, with the meta note and notice.
func housingCallsScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.HousingCalls(ctx, app.HousingCallsQuery{})
	if err != nil {
		return tui.Node{Title: "Convocatorias de vivienda"}, err
	}
	return housingCallsNode(res), nil
}

// housingCallsNode renders one calls answer: factored out so the honest
// empty state stays testable even though the crossing always carries the
// municipal Bono call when its source answers.
func housingCallsNode(res app.HousingCallsResult) tui.Node {
	n := tui.Node{
		Title: "Convocatorias de vivienda · " + housingCallsCount(len(res.Calls)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Calls) == 0 {
		n.Lines = append(n.Lines, "Sin convocatorias de vivienda que servir.")
	}
	for i, call := range res.Calls {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  [%s] %s", i+1, call.Kind, oneLine(call.Title)))
		n.Lines = append(n.Lines, fmt.Sprintf("Órgano: %s · Estado: %s", oneLine(call.Organ), housingCallState(call)))
		n.Lines = append(n.Lines, "Plazo publicado: "+housingCallWindow(call))
		if amount := housingCallAmount(call); amount != "" {
			n.Lines = append(n.Lines, "Cuantía: "+oneLine(amount))
		}
		if len(call.Conditions) > 0 {
			n.Lines = append(n.Lines, housingCensusLines("Condiciones:", call.Conditions)...)
		}
		if len(call.Channels) > 0 {
			n.Lines = append(n.Lines, "Canales:")
			for _, channel := range call.Channels {
				n.Lines = append(n.Lines, "  - "+channel.Label+": "+channel.URL)
			}
		}
		if call.Bases != nil {
			n.Lines = append(n.Lines, fmt.Sprintf("Bases: %s — motor %s, %d páginas, %s citados", call.Bases.URL, call.Bases.Engine, call.Bases.Pages, housingCallSectionList(call.Bases.Sections)))
		}
		evidenceURL := ""
		if len(call.Evidence) > 0 {
			evidenceURL = call.Evidence[0].URL
		}
		n.Lines = append(n.Lines, fmt.Sprintf("Evidencia: %s — %s", housingCallStatusDate(call), evidenceURL))
		n.Lines = append(n.Lines, fmt.Sprintf("Fuente: %s · %s", call.Source, call.SourceURL))
	}
	n.Lines = append(n.Lines, "Fuentes: "+housingCallSources(res.Calls))
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// oneLine folds the interior line breaks a feed publishes (BDNS and DOGV
// wrap titles and organs) into one legible line: the JSON contract keeps the
// bytes of the source (P-04), the screen folds the breaks the way the CLI
// readable render does; the render only folds the line breaks it carries.
func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.ReplaceAll(s, "\n", " ")
}

// housingCallState renders the computed state of one call as arithmetic over
// the published dates, never a decision; a call without a published deadline
// says so.
func housingCallState(call app.HousingCall) string {
	if call.Open == nil {
		return "sin plazo publicado — no calcula estado y no se asume abierta"
	}
	if *call.Open {
		return "abierta (aritmética sobre las fechas publicadas, no una decisión)"
	}
	return "cerrada (aritmética sobre las fechas publicadas, no una decisión)"
}

// housingCallWindow renders the published window of one call, the Bono's
// deadline sentence or exactly that the source publishes none.
func housingCallWindow(call app.HousingCall) string {
	if call.Kind == "bono" && call.Deadline != nil {
		return *call.Deadline
	}
	if call.OpenFrom == nil && call.OpenTo == nil {
		return "la fuente no publica plazo"
	}
	window := "—"
	if call.OpenFrom != nil {
		window = *call.OpenFrom
	}
	if call.OpenTo != nil {
		window += " → " + *call.OpenTo
	}
	return window
}

// housingCallAmount renders the published amount of one call: the verbatim
// line of the Bono, the published presupuesto of BDNS, or nothing.
func housingCallAmount(call app.HousingCall) string {
	if call.Amount != nil {
		return *call.Amount
	}
	if call.Budget != nil {
		return strconv.FormatFloat(*call.Budget, 'f', -1, 64)
	}
	return ""
}

// housingCallStatusDate renders the status date of one call and the kind of
// evidence that carries it.
func housingCallStatusDate(call app.HousingCall) string {
	date := call.StatusDate
	if date == "" {
		date = "sin fecha"
	}
	if len(call.Evidence) == 0 {
		return date
	}
	if call.Evidence[0].Date != nil {
		date = *call.Evidence[0].Date
	}
	return date + " (" + call.Evidence[0].Kind + ")"
}

// housingCallSectionList renders the numbers and headings of the cited bases
// points.
func housingCallSectionList(sections []app.HousingCallSection) string {
	names := make([]string, 0, len(sections))
	for _, s := range sections {
		names = append(names, s.Number+". "+s.Heading)
	}
	return strings.Join(names, " · ")
}

// housingCallSources renders the sources the crossing read, in kind order.
func housingCallSources(calls []app.HousingCall) string {
	seen := map[string]bool{}
	var out []string
	for _, kind := range []string{"bono", "bdns", "dogv"} {
		for _, call := range calls {
			if call.Kind == kind && !seen[call.Source] {
				seen[call.Source] = true
				out = append(out, call.Source)
			}
		}
	}
	if len(out) == 0 {
		return "sin fuentes"
	}
	return strings.Join(out, " · ")
}

// housingPromotionsCount is the count phrase of the promotions header with
// Spanish agreement, the same words the CLI renders.
func housingPromotionsCount(n int) string {
	if n == 1 {
		return "1 promoción"
	}
	return fmt.Sprintf("%d promociones", n)
}

// housingPromotionsScreen renders the curated promotions listing with the
// same facts the CLI readable output renders: each state with its
// status_date, its regime and neighbourhood, and every evidence with its
// published dates, URL and verbatim sentence; plus the meta note and notice.
func housingPromotionsScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.HousingPromotions(ctx, app.HousingPromotionsQuery{})
	if err != nil {
		return tui.Node{Title: "Promociones de vivienda pública y protegida"}, err
	}
	return housingPromotionsNode(res), nil
}

// housingPromotionsNode renders one promotions answer: factored out so the
// honest empty state stays testable even though the curated list serves its
// entries for the empty filter query.
func housingPromotionsNode(res app.HousingPromotionsResult) tui.Node {
	n := tui.Node{
		Title: "Promociones de vivienda pública y protegida · " + housingPromotionsCount(len(res.Promotions)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Promotions) == 0 {
		n.Lines = append(n.Lines, "Sin promociones que servir con esos filtros: la lista curada no lleva ninguna que encaje.")
	}
	for i, p := range res.Promotions {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s — %s", i+1, p.Name, p.Neighbourhood))
		n.Lines = append(n.Lines, fmt.Sprintf("Régimen: %s · Estado: %s · Fecha del estado: %s", p.Regime, p.Status, p.StatusDate))
		for j, ev := range p.Evidence {
			n.Lines = append(n.Lines, fmt.Sprintf("Evidencia (%s, %s): %s", ev.Kind, housingPromotionDates(ev), ev.URL))
			n.Lines = append(n.Lines, "  «"+ev.Sentence+"»")
			if j < len(p.Evidence)-1 {
				n.Lines = append(n.Lines, "  — evidencia anterior: el estado servido es el de la última evidencia")
			}
		}
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// housingPromotionDates renders the two published dates of one evidence:
// both, said which is which, when they differ, and one when they coincide.
func housingPromotionDates(ev app.HousingPromotionEvidence) string {
	if ev.Dateline == "" || ev.Dateline == ev.Date {
		return ev.Date
	}
	return "meta " + ev.Date + ", texto " + ev.Dateline
}

// metaNote is the freshness line of a screen: the source, when it was read
// and whether the data is old (P-05, P-08).
func metaNote(meta output.Meta) string {
	var parts []string
	if meta.Source != "" {
		parts = append(parts, "fuente: "+meta.Source)
	}
	if meta.RetrievedAt != "" {
		parts = append(parts, "leído: "+meta.RetrievedAt)
	}
	if meta.Stale {
		parts = append(parts, "dato antiguo")
	}
	return strings.Join(parts, " · ")
}

// sportsCalendarScreen lists the season timeline of the Concejalía de
// Deportes (DEP-01): the windows of the activities page and the deadlines
// of the listing, each with its date span, its kind and audience, its
// literal text and its link, the meta note and the notice. The screen only
// shows dates: it preinscribes, enrols and books nothing (S3).
func sportsCalendarScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.SportsCalendar(ctx, app.SportsCalendarQuery{})
	if err != nil {
		return tui.Node{Title: "Calendario"}, err
	}
	return sportsCalendarNode(res), nil
}

// sportsCalendarNode renders one calendar answer the way the CLI readable
// output does: the header with the count, each entry with its date span,
// its title, its kind and audience, its literal text and its link, the
// honest empty sentence, the meta note and the notice. It is factored out
// so the honest empty state and the date spans stay testable.
func sportsCalendarNode(res app.SportsCalendarResult) tui.Node {
	n := tui.Node{
		Title: fmt.Sprintf("Calendario de la temporada · %d ventanas", len(res.Entries)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Entries) == 0 {
		n.Lines = append(n.Lines, "Sin fechas con los filtros indicados.")
	}
	for i, e := range res.Entries {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s  %s", i+1, sportsCalendarSpan(e), oneLine(e.Title)))
		who := strings.Join(e.For, ", ")
		if who == "" {
			who = "todos"
		}
		n.Lines = append(n.Lines, e.Kind+" · "+who)
		if e.Text != "" {
			n.Lines = append(n.Lines, oneLine(e.Text))
		}
		n.Lines = append(n.Lines, e.URL)
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// sportsCalendarSpan is the date column of one entry, the same words the
// CLI renders: both dates, the one the source names, or the words that say
// it names none.
func sportsCalendarSpan(e app.SportsCalendarEntry) string {
	switch {
	case e.From != nil && e.To != nil && *e.From != *e.To:
		return *e.From + " → " + *e.To
	case e.From != nil:
		return *e.From
	case e.To != nil:
		return "hasta " + *e.To
	default:
		return "sin fecha"
	}
}

// sportsCoursesScreen lists the season catalogue of municipal sports
// activities (DEP-02): each activity with its family, published level, age
// phrase and description, the published price table without bonification,
// the meta note and the notice.
func sportsCoursesScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.SportsCourses(ctx, app.SportsCoursesQuery{})
	if err != nil {
		return tui.Node{Title: "Cursos"}, err
	}
	return sportsCatalogNode(res), nil
}

// sportsSwimScreen lists the aquatic activities (DEP-02): the same
// catalogue of SportsCourses with the aquatic family fixed.
func sportsSwimScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.SportsSwim(ctx, app.SportsCoursesQuery{})
	if err != nil {
		return tui.Node{Title: "Natación"}, err
	}
	return sportsCatalogNode(res), nil
}

// sportsCatalogNode renders one catalogue answer the way the CLI readable
// output does: the season header with the count, each activity with its
// family, level, age phrase, description and PDF link, the price table
// without bonification, the honest empty sentence, the meta note and the
// notice.
func sportsCatalogNode(res app.SportsCoursesResult) tui.Node {
	cat := res.Catalog
	header := "Actividades deportivas municipales"
	if cat.Season != nil {
		header += " · temporada " + *cat.Season
	}
	n := tui.Node{
		Title: header + " · " + sportsCoursesCount(len(cat.Courses)),
		Note:  metaNote(res.Meta),
	}
	if len(cat.Courses) == 0 {
		n.Lines = append(n.Lines, "Sin actividades con los filtros indicados.")
	}
	for i, e := range cat.Courses {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s", i+1, oneLine(e.Title)))
		line := e.Family
		if e.Level != nil {
			line += " · nivel " + *e.Level
		}
		if e.AgesText != nil {
			line += " · " + oneLine(*e.AgesText)
		}
		n.Lines = append(n.Lines, line)
		if e.Description != "" {
			n.Lines = append(n.Lines, oneLine(e.Description))
		}
		n.Lines = append(n.Lines, e.SourceURL)
	}
	if len(cat.Prices) > 0 {
		n.Lines = append(n.Lines, "", "Precios sin bonificar (calendario de gradas):")
		for _, p := range cat.Prices {
			n.Lines = append(n.Lines, fmt.Sprintf("  %s · %s · %d sesiones: %.2f €", p.Kind, oneLine(p.Days), p.Sessions, p.PriceEur))
		}
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// sportsCoursesCount is the count phrase of the catalogue header with
// Spanish agreement, the same words the CLI renders.
func sportsCoursesCount(n int) string {
	if n == 1 {
		return "1 actividad"
	}
	return fmt.Sprintf("%d actividades", n)
}

// trackMenu offers the five read-only sections of the athletics track of
// the Estadio Joaquín Villar (DEP-09): the five modes the use case answers.
// The screen never calculates open_now: the status section says the source
// publishes no live state.
func trackMenu(_ context.Context, a *app.App) (tui.Node, error) {
	n := tui.Node{Title: "Pista de atletismo · secciones"}
	branches := []struct {
		mode string
		hint string
	}{
		{"status", "estado de apertura: la fuente no publica el estado en vivo"},
		{"hours", "horario de la ficha con su periodo y el aviso vigente"},
		{"rules", "protocolo de uso: usos, acceso, normas y puntos de tramitación"},
		{"tickets", "tarifa del protocolo: entrada, abonos y bonificaciones citadas"},
		{"closures", "cierres que publica la fuente"},
	}
	for _, branch := range branches {
		mode := branch.mode
		item := tui.Item{Label: mode, Hint: branch.hint}
		item.Next = func(ctx context.Context) (tui.Node, error) {
			return trackSectionScreen(ctx, a, mode)
		}
		n.Items = append(n.Items, item)
	}
	return n, nil
}

// trackSectionScreen renders one section of the track (DEP-09) through the
// use case with the mode of the section.
func trackSectionScreen(ctx context.Context, a *app.App, mode string) (tui.Node, error) {
	res, err := a.SportsTrack(ctx, app.SportsTrackQuery{Mode: mode})
	if err != nil {
		return tui.Node{Title: mode}, err
	}
	return sportsTrackNode(res), nil
}

// sportsTrackNode renders one track answer the way the CLI readable output
// does: the sheet name, address and period, the block of the section asked,
// the protocol day, the meta note and the notice. Nothing here calculates
// open_now: the status section carries the honest notice of the use case.
func sportsTrackNode(res app.SportsTrackResult) tui.Node {
	it := res.Track
	n := tui.Node{Title: oneLine(it.Name) + " · " + it.View, Note: metaNote(res.Meta)}
	if it.Address != nil {
		n.Lines = append(n.Lines, "Dirección: "+oneLine(*it.Address))
	}
	if it.Period != nil {
		n.Lines = append(n.Lines, fmt.Sprintf("Periodo del horario: %s (%s → %s)", it.Period.Kind, it.Period.From, it.Period.To))
	}
	switch it.View {
	case "status", "hours":
		if len(it.Schedule) > 0 {
			n.Lines = append(n.Lines, "", "Horario publicado:")
			for _, line := range it.Schedule {
				n.Lines = append(n.Lines, "  "+oneLine(line))
			}
		}
		if it.Notice != nil {
			n.Lines = append(n.Lines, "", "Aviso de la fuente:")
			if it.Notice.Date != nil {
				n.Lines = append(n.Lines, "  (a partir del "+*it.Notice.Date+")")
			}
			for _, line := range it.Notice.Lines {
				n.Lines = append(n.Lines, "  "+oneLine(line))
			}
		}
		if it.ProtocolURL != nil {
			n.Lines = append(n.Lines, "", "Protocolo de uso: "+*it.ProtocolURL)
		}
	case "rules":
		n.Lines = append(n.Lines, sportsTrackSectionLines("Usos", it.Uses)...)
		n.Lines = append(n.Lines, sportsTrackSectionLines("Personas usuarias", it.Users)...)
		n.Lines = append(n.Lines, sportsTrackSectionLines("Acceso", it.Access)...)
		n.Lines = append(n.Lines, sportsTrackSectionLines("Puntos de tramitación (el alta es presencial)", it.SignupPoints)...)
		n.Lines = append(n.Lines, sportsTrackSectionLines("Normas de la pista", it.TrackRules)...)
		n.Lines = append(n.Lines, sportsTrackSectionLines("Gimnasio: personas usuarias", it.GymUsers)...)
		n.Lines = append(n.Lines, sportsTrackSectionLines("Gimnasio: normas", it.GymRules)...)
		n.Lines = append(n.Lines, sportsTrackSectionLines("Gimnasio: notas", it.GymNotes)...)
	case "tickets":
		if tk := it.Tickets; tk != nil {
			if tk.Entry != nil {
				n.Lines = append(n.Lines, "", fmt.Sprintf("Entrada de un uso: %.2f €", *tk.Entry))
			}
			if len(tk.Abonos) > 0 {
				n.Lines = append(n.Lines, "", "Abonos:")
				for _, ab := range tk.Abonos {
					n.Lines = append(n.Lines, fmt.Sprintf("  %d usos: %.2f €", ab.Uses, ab.Price))
				}
				if tk.ExpiryMonths != nil {
					n.Lines = append(n.Lines, fmt.Sprintf("  Caducidad: %d meses", *tk.ExpiryMonths))
				}
			}
			for _, b := range tk.Bonuses {
				n.Lines = append(n.Lines, "", fmt.Sprintf("Bonificación del %d %%: %s", b.Percent, oneLine(b.Who)))
				for _, c := range b.Conditions {
					n.Lines = append(n.Lines, "  "+oneLine(c))
				}
			}
			if tk.EntitiesNote != nil {
				n.Lines = append(n.Lines, "", oneLine(*tk.EntitiesNote))
			}
		}
		if it.SignupURL != nil {
			n.Lines = append(n.Lines, "", "Alta de persona usuaria: "+*it.SignupURL)
		}
		if it.PurchaseURL != nil {
			n.Lines = append(n.Lines, "Compra de entradas y abonos (la entrada es tuya): "+*it.PurchaseURL)
		}
	case "closures":
		if len(it.Closures) == 0 {
			n.Lines = append(n.Lines, "", "La fuente no publica cierres de la pista.")
		}
		for _, c := range it.Closures {
			n.Lines = append(n.Lines, "  Cierre: "+oneLine(c))
		}
	}
	if it.ProtocolDate != nil {
		n.Lines = append(n.Lines, "", "Protocolo de uso vigente a partir del "+*it.ProtocolDate)
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// sportsTrackSectionLines renders one titled block of the rules section
// when the protocol publishes it, the same block the CLI renders; an empty
// block renders nothing instead of inventing lines.
func sportsTrackSectionLines(title string, lines []string) []string {
	if len(lines) == 0 {
		return nil
	}
	out := []string{"", title + ":"}
	for _, line := range lines {
		out = append(out, "  "+oneLine(line))
	}
	return out
}

// sportsEntitiesScreen lists the bureaucracy of the clubs, centres and
// associations (DEP-06): the season reservations with the bases cover and
// its index, the events, the campus and the hub of subsidies, each entry
// with its plazo text and its link, plus the meta note and the notice. Each
// trámite is a handoff: the screen presents nothing.
func sportsEntitiesScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.SportsEntities(ctx, app.SportsEntitiesQuery{})
	if err != nil {
		return tui.Node{Title: "Entidades"}, err
	}
	return sportsEntitiesNode(res), nil
}

// sportsEntitiesNode renders one entities answer the way the CLI readable
// table does: the header with the count, the four sections grouped, the
// bases cover and the hub of grants, the honest empty sentence when the
// answer carries nothing, the meta note and the notice.
func sportsEntitiesNode(res app.SportsEntitiesResult) tui.Node {
	it := res.Item
	n := tui.Node{
		Title: fmt.Sprintf("Entidades deportivas · %d trámites", len(it.Entries)),
		Note:  metaNote(res.Meta),
	}
	for _, sec := range []string{"reservations", "events", "campus", "grants"} {
		count := 0
		for _, e := range it.Entries {
			if e.Section == sec {
				count++
			}
		}
		if count == 0 && sec != "reservations" && sec != "grants" {
			continue
		}
		if count > 0 {
			n.Lines = append(n.Lines, sportsEntitiesTitle(sec)+":")
			for _, e := range it.Entries {
				if e.Section != sec {
					continue
				}
				n.Lines = append(n.Lines, "  · "+oneLine(e.Title))
				if e.Plazo != nil {
					n.Lines = append(n.Lines, "    Plazo: "+oneLine(*e.Plazo))
				}
				n.Lines = append(n.Lines, "    "+e.URL)
			}
		}
		if sec == "reservations" && it.Bases != nil {
			season := ""
			if it.Bases.Season != nil {
				season = *it.Bases.Season
			}
			n.Lines = append(n.Lines, fmt.Sprintf("  Bases de la temporada %s: %s", season, oneLine(it.Bases.Title)))
			for _, s := range it.Bases.Sections {
				n.Lines = append(n.Lines, "    "+oneLine(s))
			}
			n.Lines = append(n.Lines, "    "+it.Bases.PDFURL)
		}
		if sec == "grants" && it.Hub != nil {
			n.Lines = append(n.Lines, "  Hub de subvenciones: "+oneLine(it.Hub.Title))
			for _, g := range it.Hub.Grants {
				n.Lines = append(n.Lines, "    · "+oneLine(g.Label))
				n.Lines = append(n.Lines, "      "+g.URL)
			}
		}
	}
	if len(it.Entries) == 0 && it.Bases == nil && it.Hub == nil {
		n.Lines = append(n.Lines, "La fuente no devolvió trámites de entidades.")
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// sportsEntitiesTitle is the readable name of a section, the same words the
// CLI renders.
func sportsEntitiesTitle(section string) string {
	switch section {
	case "reservations":
		return "Reservas de temporada"
	case "events":
		return "Eventos"
	case "campus":
		return "Campus"
	case "grants":
		return "Subvenciones y ayudas"
	}
	return section
}

// sportsFacilitiesScreen lists the guide of municipal sports facilities
// (DEP-03) with the shared limit: each facility with its published type,
// address, schedule (the lines of the ficha and the structured hours of the
// news) and the reservation facts, plus the meta note and the notice. The
// source publishes no live open state, so the screen shows none: it renders
// only what the use case returns (S4).
func sportsFacilitiesScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.SportsFacilities(ctx, app.SportsFacilitiesQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Instalaciones"}, err
	}
	return sportsFacilitiesNode(res), nil
}

// sportsFacilitiesCount is the count phrase of the guide header with Spanish
// agreement, the same words the CLI renders.
func sportsFacilitiesCount(n int) string {
	if n == 1 {
		return "1 instalación"
	}
	return fmt.Sprintf("%d instalaciones", n)
}

// sportsFacilitiesNode renders one facilities answer the way the CLI
// readable output does: the header with the count, each facility with its
// type, address, schedule and reservation facts, the honest empty sentence,
// the meta note and the notice. It is factored out so the empty state and
// the notice stay testable.
func sportsFacilitiesNode(res app.SportsFacilitiesResult) tui.Node {
	n := tui.Node{
		Title: "Instalaciones deportivas · " + sportsFacilitiesCount(len(res.Facilities)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Facilities) == 0 {
		n.Lines = append(n.Lines, "Sin instalaciones con los filtros indicados.")
	}
	for i, f := range res.Facilities {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s", i+1, oneLine(f.Name)))
		n.Lines = append(n.Lines, "Tipo: "+oneLine(sportsTextOf(f.KindPath)))
		n.Lines = append(n.Lines, "Dirección: "+oneLine(sportsTextOf(f.Address)))
		n.Lines = append(n.Lines, sportsFacilitySchedule(f)...)
		n.Lines = append(n.Lines, sportsFacilityReservation(f)...)
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// sportsFacilitySchedule renders the published schedule of one facility the
// way the CLI does: the lines of the ficha, the structured entries of the
// hours news with their effective date and space, and the link to the news.
// A ficha that publishes none says so instead of inventing one (P-04).
func sportsFacilitySchedule(f app.SportsFacility) []string {
	if len(f.Schedule) == 0 && f.ScheduleURL == nil && len(f.Hours) == 0 {
		return []string{"Horario: la ficha no publica horario"}
	}
	var lines []string
	for _, line := range f.Schedule {
		lines = append(lines, "Horario: "+oneLine(line))
	}
	for _, e := range f.Hours {
		line := oneLine(e.Raw)
		if e.EffectiveDate != nil {
			line += " (desde el " + *e.EffectiveDate + ")"
		}
		if e.Space != nil {
			line += " — " + oneLine(*e.Space)
		}
		lines = append(lines, "Horario: "+line)
	}
	if f.ScheduleURL != nil {
		lines = append(lines, "Horario publicado en: "+*f.ScheduleURL)
	}
	return lines
}

// sportsFacilityReservation renders the reservation facts of one facility
// the way the CLI does: the online answer and the sentence of the ficha. A
// ficha that says nothing about reservations renders nothing.
func sportsFacilityReservation(f app.SportsFacility) []string {
	if f.ReservableOnline == nil && f.ReservationText == nil {
		return nil
	}
	answer := "La ficha no dice si se reserva en línea"
	switch {
	case f.ReservableOnline != nil && *f.ReservableOnline:
		answer = "La ficha habla de reserva en línea"
	case f.ReservableOnline != nil:
		answer = "La ficha no ofrece reserva en línea: la reserva va por las oficinas"
	}
	lines := []string{"Reserva: " + answer}
	if f.ReservationText != nil {
		lines = append(lines, "Reserva: "+oneLine(*f.ReservationText))
	}
	return lines
}

// sportsAccountScreen renders the sign-up trámite of the registered user
// of the Concejalía de Deportes (DEP-03) as the CLI does: the platform
// handoff, what it allows, the entities exclusion, the in-person points,
// the documentation and the clubs rule. The platform is a handoff: the
// screen never opens, reads or writes it (AGENTS.md §5.1).
func sportsAccountScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.SportsAccount(ctx, app.SportsAccountQuery{})
	if err != nil {
		return tui.Node{Title: "Cuenta"}, err
	}
	return sportsAccountNode(res), nil
}

// sportsAccountNode renders one account answer the way the CLI readable
// output does, with the meta note and the notice when the use case sets
// one. An answer with no published facts says so honestly instead of
// showing an empty platform line.
func sportsAccountNode(res app.SportsAccountResult) tui.Node {
	acc := res.Account
	n := tui.Node{
		Title: "Alta como persona usuaria de la Concejalía de Deportes",
		Note:  metaNote(res.Meta),
	}
	if acc.PlatformURL == "" && len(acc.Allows) == 0 && acc.EntitiesExcluded == nil &&
		len(acc.Points) == 0 && len(acc.Documentation) == 0 && acc.ClubsNote == nil {
		n.Lines = append(n.Lines, "La ficha del trámite no publica los datos del alta.")
	} else {
		n.Lines = append(n.Lines, "Plataforma de gestiones (la entrada es tuya): "+acc.PlatformURL)
		if len(acc.Allows) > 0 {
			n.Lines = append(n.Lines, "", "La plataforma permite:")
			for _, allows := range acc.Allows {
				n.Lines = append(n.Lines, "  "+oneLine(allows))
			}
		}
		if acc.EntitiesExcluded != nil {
			n.Lines = append(n.Lines, "", oneLine(*acc.EntitiesExcluded))
		}
		if len(acc.Points) > 0 {
			n.Lines = append(n.Lines, "", fmt.Sprintf("Puntos de tramitación (el alta se hace en persona): %d", len(acc.Points)))
			for _, point := range acc.Points {
				n.Lines = append(n.Lines, "  "+oneLine(point))
			}
		}
		if len(acc.Documentation) > 0 {
			n.Lines = append(n.Lines, "", "Documentación a presentar:")
			for _, doc := range acc.Documentation {
				n.Lines = append(n.Lines, "  "+oneLine(doc))
			}
		}
		if acc.ClubsNote != nil {
			n.Lines = append(n.Lines, "", "Clubes y entidades: "+oneLine(*acc.ClubsNote))
		}
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// sportsPricesScreen cites the price ordinance of the sports facilities
// (DEP-04) article by article, as the CLI does: the identity and its
// references, the bonifications with their percentage and empadronamiento
// and the tariff blocks verbatim. Nothing is summarised and no eligibility
// is concluded (S4).
func sportsPricesScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.SportsPrices(ctx, app.SportsPricesQuery{})
	if err != nil {
		return tui.Node{Title: "Precios"}, err
	}
	return sportsPricesNode(res), nil
}

// sportsPricesNode renders one prices answer the way the CLI readable
// output does, with the honest empty sentence when the ordinance publishes
// no bonifications nor tariff blocks, the meta note and the notice.
func sportsPricesNode(res app.SportsPricesResult) tui.Node {
	it := res.Item
	title := oneLine(it.Norm.Title)
	if title == "" {
		title = "Precios"
	}
	n := tui.Node{Title: title, Note: metaNote(res.Meta)}
	if it.Norm.Published != nil {
		n.Lines = append(n.Lines, "Referencia: "+*it.Norm.Published)
	}
	if it.Norm.Approved != nil {
		n.Lines = append(n.Lines, "Aprobación: "+*it.Norm.Approved)
	}
	if it.Norm.PageURL != "" {
		n.Lines = append(n.Lines, it.Norm.PageURL)
	}
	if len(it.Bonifications) > 0 {
		n.Lines = append(n.Lines, "", "Bonificaciones:")
		for _, b := range it.Bonifications {
			pct := ""
			if b.Percent != nil {
				pct = fmt.Sprintf("%d %% · ", *b.Percent)
			}
			tag := ""
			if b.RequiresTown {
				tag = " (exige empadronamiento)"
			}
			n.Lines = append(n.Lines, "  "+pct+oneLine(b.Text)+tag)
		}
	}
	if len(it.Tariff) > 0 {
		n.Lines = append(n.Lines, "", "Tarifas:")
		for _, b := range it.Tariff {
			n.Lines = append(n.Lines, "  "+oneLine(b.Heading), "    "+oneLine(b.Text))
		}
	}
	if len(it.Bonifications) == 0 && len(it.Tariff) == 0 {
		n.Lines = append(n.Lines, "", "Sin bonificaciones ni tarifas que servir.")
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// sportsRefundScreen cites the rules of low, refund and cancellation of the
// use regulation and the ordinance (DEP-04), each with its document, its
// article, its literal text and its link, and the refund trámite as a
// handoff: the person files it, the screen presents nothing.
func sportsRefundScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.SportsRefund(ctx, app.SportsRefundQuery{})
	if err != nil {
		return tui.Node{Title: "Devoluciones"}, err
	}
	return sportsRefundNode(res), nil
}

// sportsRefundNode renders one refund answer the way the CLI readable
// output does: the identity of both norms, each rule cited verbatim with
// its link, the honest empty sentence when no rule is served, the trámite
// handoff, the meta note and the notice.
func sportsRefundNode(res app.SportsRefundResult) tui.Node {
	it := res.Item
	n := tui.Node{
		Title: "Devoluciones, bajas y anulación de reservas",
		Note:  metaNote(res.Meta),
	}
	if it.Reglamento.Title != "" {
		n.Lines = append(n.Lines, fmt.Sprintf("Reglamento: %s (%s)", oneLine(it.Reglamento.Title), sportsTextOf(it.Reglamento.Published)))
	}
	if it.Ordenanza.Title != "" {
		n.Lines = append(n.Lines, fmt.Sprintf("Ordenanza: %s (%s)", oneLine(it.Ordenanza.Title), sportsTextOf(it.Ordenanza.Published)))
	}
	if len(it.Rules) == 0 {
		n.Lines = append(n.Lines, "", "Sin reglas de baja, devolución o anulación que servir.")
	}
	for _, r := range it.Rules {
		n.Lines = append(n.Lines,
			"",
			fmt.Sprintf("%s · artículo %s", r.Document, r.Article),
			"  "+oneLine(r.Text),
			"  "+r.URL,
		)
	}
	if it.Tramite != "" {
		n.Lines = append(n.Lines, "", "Trámite de devolución (handoff, lo presenta la persona): "+it.Tramite)
	}
	if res.Meta.Notice != nil {
		if len(n.Lines) > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, *res.Meta.Notice)
	}
	return n
}

// sportsTextOf is the readable text of an optional field: a nil stays
// empty, so the screen never prints «null» or «<nil>» where the source
// publishes nothing (the same words the CLI renders).
func sportsTextOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ciudadCount is the count phrase of a header with Spanish agreement, the
// same words the CLI renders: one of the singular noun, zero and more of the
// plural.
func ciudadCount(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// busStopCount, busDepartureCount, tramStopCount, airReadingCount,
// airStationCount and beachCount are the count phrases of the four CIUDAD
// screens, the same words the CLI renders.
func busStopCount(n int) string      { return ciudadCount(n, "parada", "paradas") }
func busDepartureCount(n int) string { return ciudadCount(n, "salida", "salidas") }
func tramStopCount(n int) string     { return ciudadCount(n, "parada", "paradas") }
func airReadingCount(n int) string   { return ciudadCount(n, "lectura", "lecturas") }
func airStationCount(n int) string   { return ciudadCount(n, "estación", "estaciones") }
func beachCount(n int) string        { return ciudadCount(n, "playa", "playas") }

// appendAttribution appends the attribution line the CLI footer names when
// the use case carries one, separated from the body.
func appendAttribution(lines []string, attribution string) []string {
	if attribution == "" {
		return lines
	}
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	return append(lines, "Fuente: "+attribution)
}

// appendNotice appends the meta notice after a blank line, the same way the
// CLI renders it, when the use case carries one.
func appendNotice(lines []string, notice *string) []string {
	if notice == nil {
		return lines
	}
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	return append(lines, *notice)
}

// councilSessionCount is the count phrase of the sessions header with
// Spanish agreement, the same words the CLI renders.
func councilSessionCount(n int) string {
	if n == 1 {
		return "1 sesión"
	}
	return fmt.Sprintf("%d sesiones", n)
}

// councilKindLabel renders the class of a session, or the honest sentence
// when the source publishes none, the same words the CLI renders.
func councilKindLabel(kind *model.CouncilKind) string {
	if kind == nil {
		return "clase no publicada"
	}
	switch *kind {
	case model.KindOrdinaria:
		return "ordinaria"
	case model.KindExtraordinaria:
		return "extraordinaria"
	case model.KindUrgente:
		return "extraordinaria y urgente"
	default:
		return string(*kind)
	}
}

// councilSessionBlockLines renders one session with the same facts and
// wording the CLI readable block renders: identity and class, date, session
// number when the PDF states it, the link the source_url rests on (labelled
// for what it is: the index in a listing, the orden del día PDF with the
// agenda read), the acta when published and the orden del día as the PDF
// numbers it.
func councilSessionBlockLines(s model.CouncilSession) []string {
	lines := []string{fmt.Sprintf("%s · %s", s.Base.ID, councilKindLabel(s.Kind))}
	lines = append(lines, "Fecha: "+spanishDay(s.Date.Time()))
	if s.Number != nil {
		lines = append(lines, fmt.Sprintf("Sesión nº %d del año", *s.Number))
	}
	label := "Índice de sesiones"
	if len(s.Agenda) > 0 {
		label = "Orden del día (PDF)"
	}
	lines = append(lines, label+": "+s.Base.SourceURL)
	if s.MinutesURL != nil {
		lines = append(lines, "Acta (PDF): "+*s.MinutesURL)
	}
	if len(s.Agenda) > 0 {
		lines = append(lines, "Orden del día:")
		for _, point := range s.Agenda {
			lines = append(lines, "  - "+point)
		}
	}
	return lines
}

// councilSessionsScreen lists the sessions of the Pleno index (PLENO-01):
// the same facts the CLI readable listing renders for each session (class,
// date, index link and acta when published), each session one Enter away
// from its detail with the orden del día read from the session PDF. Nothing
// is invented: the number and the agenda only come from the show detail.
func councilSessionsScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Council(ctx, app.CouncilQuery{Mode: app.CouncilSessions, Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Pleno"}, err
	}
	n := tui.Node{
		Title: "Sesiones del Pleno Municipal · " + councilSessionCount(len(res.Sessions)),
		Note:  metaNote(res.Meta),
	}
	for i, session := range res.Sessions {
		s := session
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, councilSessionBlockLines(s)...)
		item := tui.Item{Label: s.Base.ID, Hint: "orden del día (PDF)"}
		if s.Base.ID != "" {
			item.Next = func(ctx context.Context) (tui.Node, error) {
				return councilSessionScreen(ctx, a, s.Base.ID)
			}
		}
		n.Items = append(n.Items, item)
	}
	if len(res.Sessions) == 0 {
		n.Lines = append(n.Lines, "sin sesiones publicadas")
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// councilSessionScreen shows one session with its orden del día read from
// the session PDF (PLENO-01 `show`): the same facts the CLI readable answer
// renders, with the notice of the use case that says where the agenda comes
// from and what this program does not do with it.
func councilSessionScreen(ctx context.Context, a *app.App, id string) (tui.Node, error) {
	res, err := a.Council(ctx, app.CouncilQuery{Mode: app.CouncilShow, ID: id})
	if err != nil {
		return tui.Node{Title: id}, err
	}
	n := tui.Node{Title: "Sesión del Pleno Municipal · " + id, Note: metaNote(res.Meta)}
	if res.Session != nil {
		n.Lines = append(n.Lines, councilSessionBlockLines(*res.Session)...)
	} else {
		n.Lines = append(n.Lines, "la fuente no devolvió la sesión")
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// contractsCount is the count phrase of the licitaciones header with Spanish
// agreement, the same words the CLI renders.
func contractsCount(n int) string {
	if n == 1 {
		return "1 licitación"
	}
	return fmt.Sprintf("%d licitaciones", n)
}

// publishedDay renders the instant the entry publishes as its calendar day,
// the same words the CLI readable output renders (UX-04).
func publishedDay(published string) string {
	if i := strings.IndexByte(published, 'T'); i > 0 {
		return published[:i]
	}
	return published
}

// contractsScreen lists the licitaciones of the Ayuntamiento in PLACSP
// (CONT-01): the same facts and wording the CLI readable output renders —
// expediente, title, órgano and DIR3, state, type, budget with its currency,
// publication day, deadline and URL — with the meta note, the attribution
// and the notice of the use case.
func contractsScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Contracts(ctx, app.ContractsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Contratos"}, err
	}
	n := tui.Node{
		Title: "Licitaciones del Ayuntamiento · " + contractsCount(len(res.Tenders)),
		Note:  metaNote(res.Meta),
	}
	for i, td := range res.Tenders {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s · %s", i+1, td.Expediente, oneLine(td.Title)))
		n.Lines = append(n.Lines, fmt.Sprintf("Órgano: %s · DIR3 %s", oneLine(td.Organ), td.DIR3))
		state := td.Status
		kind, budget := "—", "—"
		if td.TypeCode != nil {
			kind = *td.TypeCode
		}
		if td.BudgetAmount != nil && td.Currency != nil {
			budget = *td.BudgetAmount + " " + *td.Currency
		}
		n.Lines = append(n.Lines, fmt.Sprintf("Estado: %s · Tipo: %s · Presupuesto: %s", state, kind, budget))
		deadline := "—"
		if td.DeadlineDate != nil {
			deadline = *td.DeadlineDate
			if td.DeadlineTime != nil {
				deadline += " " + *td.DeadlineTime
			}
		}
		n.Lines = append(n.Lines, fmt.Sprintf("Publicado: %s · Plazo: %s", publishedDay(td.PublishedAt), deadline))
		n.Lines = append(n.Lines, td.URL)
	}
	if len(res.Tenders) == 0 {
		n.Lines = append(n.Lines, "Sin licitaciones del Ayuntamiento con los filtros indicados.")
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// grantsCount is the count phrase of the convocatorias header with Spanish
// agreement, the same words the CLI renders.
func grantsCount(n int) string {
	if n == 1 {
		return "1 convocatoria"
	}
	return fmt.Sprintf("%d convocatorias", n)
}

// grantBudget renders the presupuesto as the source publishes it: a plain
// number, without a currency the source does not publish, or the neutral
// dash when it publishes none (P-04).
func grantBudget(g app.Grant) string {
	if g.Budget == nil {
		return "—"
	}
	return strconv.FormatFloat(*g.Budget, 'f', -1, 64)
}

// grantWindow renders the plazo de solicitud as published; a convocatoria
// whose window the source does not publish shows exactly that (S6), the
// same words the CLI renders.
func grantWindow(g app.Grant) string {
	if g.OpenFrom == nil && g.OpenTo == nil {
		return "la fuente no publica el plazo de solicitud"
	}
	window := "—"
	if g.OpenFrom != nil {
		window = *g.OpenFrom
	}
	if g.OpenTo != nil {
		window += " → " + *g.OpenTo
	}
	return window
}

// grantsScreen lists the convocatorias of the Ayuntamiento in the BDNS
// (SUBV-01): the same facts and wording the CLI readable output renders —
// title and BDNS code, órgano and municipio, reception day, budget,
// application window, beneficiaries and URL — with the meta note, the
// attribution and the notice of the use case. It never invents an opening
// date a source does not publish.
func grantsScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Grants(ctx, app.GrantsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Subvenciones"}, err
	}
	n := tui.Node{
		Title: "Convocatorias del Ayuntamiento · " + grantsCount(len(res.Grants)),
		Note:  metaNote(res.Meta),
	}
	for i, g := range res.Grants {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s · BDNS %s", i+1, oneLine(g.Title), g.BDNSCode))
		n.Lines = append(n.Lines, fmt.Sprintf("Órgano: %s · %s", oneLine(g.Organ), oneLine(g.Municipality)))
		n.Lines = append(n.Lines, fmt.Sprintf("Recibida: %s · Presupuesto: %s", g.ReceivedAt, grantBudget(g)))
		n.Lines = append(n.Lines, "Plazo de solicitud: "+grantWindow(g))
		if len(g.Beneficiaries) > 0 {
			n.Lines = append(n.Lines, "Beneficiarios: "+strings.Join(g.Beneficiaries, ", "))
		}
		n.Lines = append(n.Lines, g.URL)
	}
	if len(res.Grants) == 0 {
		n.Lines = append(n.Lines, "Sin convocatorias del Ayuntamiento con los filtros indicados.")
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// budgetCount is the count phrase of the presupuesto header with Spanish
// agreement, the same words the CLI renders.
func budgetCount(n int) string {
	if n == 1 {
		return "1 documento"
	}
	return fmt.Sprintf("%d documentos", n)
}

// budgetKindLabel is the Spanish label of each kind of document, the same
// words the CLI renders: the portal publishes budgets, credit modifications
// and liquidations.
func budgetKindLabel(kind string) string {
	switch kind {
	case app.KindModificacion:
		return "modificación"
	case app.KindLiquidacion:
		return "liquidación"
	default:
		return "presupuesto"
	}
}

// budgetItemDates renders the dates of one document, only the ones the
// portal publishes: the approval and the BOP publication, the same words the
// CLI renders.
func budgetItemDates(i app.BudgetItem) string {
	var parts []string
	if i.ApprovedOn != nil {
		parts = append(parts, "Aprobado el "+*i.ApprovedOn)
	}
	if i.PublishedOn != nil {
		parts = append(parts, "Publicado en el BOP el "+*i.PublishedOn)
	}
	return strings.Join(parts, " · ")
}

// budgetScreen lists the documents the portal of open government publishes
// for one exercise (TRIB-02): the same facts and wording the CLI readable
// output renders — kind, title, organismo, approval and BOP dates, the
// chapter amounts and the published total, and the link — with the meta
// note, the attribution and the notice of the use case. It serves what the
// portal publishes and cites it: no total beyond the published one, no
// deviations, no execution percentages (S6), and no year is asked, so the
// use case serves the newest exercise and says so in its notice.
func budgetScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Budget(ctx, app.BudgetQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Presupuesto"}, err
	}
	n := tui.Node{
		Title: fmt.Sprintf("Presupuesto municipal · ejercicio %d · %s", res.Year, budgetCount(len(res.Items))),
		Note:  metaNote(res.Meta),
	}
	if len(res.Items) == 0 {
		n.Lines = append(n.Lines, "El portal no publica documentación de este ejercicio.")
	}
	for i, d := range res.Items {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  [%s] %s", i+1, budgetKindLabel(d.Kind), oneLine(d.Title)))
		if d.Organism != "" {
			n.Lines = append(n.Lines, oneLine(d.Organism))
		}
		if dates := budgetItemDates(d); dates != "" {
			n.Lines = append(n.Lines, dates)
		}
		for _, c := range d.Chapters {
			n.Lines = append(n.Lines, fmt.Sprintf("Capítulo %d %s — %s EUR", c.Chapter, c.Name, c.Amount))
		}
		if d.Total != nil {
			n.Lines = append(n.Lines, "Total publicado por la fuente: "+*d.Total+" EUR")
		}
		n.Lines = append(n.Lines, d.URL)
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// taxPeriodCount is the count phrase of the calendario header with Spanish
// agreement, the same words the CLI renders.
func taxPeriodCount(n int) string {
	if n == 1 {
		return "1 periodo de pago voluntario"
	}
	return fmt.Sprintf("%d periodos de pago voluntario", n)
}

// periodWindow renders the voluntary window of one period as its published
// dates say it («del 2026-03-01 al 2026-04-30»); a row without a window
// (the instalment rows) renders nothing here, the same words the CLI renders.
func periodWindow(p model.TaxPeriod) string {
	if p.From == nil || p.To == nil {
		return ""
	}
	return fmt.Sprintf("del %s al %s", p.From.String(), p.To.String())
}

// chargeDate renders the direct-debit charge date of one period, the same
// words the CLI renders.
func chargeDate(p model.TaxPeriod) string {
	if p.DirectDebitDate == nil {
		return ""
	}
	return "cargo domiciliado: " + p.DirectDebitDate.String()
}

// taxesScreen lists the voluntary collection periods of the calendar of the
// contribuyente (TRIB-01): the same facts and wording the CLI readable
// output renders — tax name, voluntary window and direct-debit charge date
// — with the meta note, the attribution and the notice of the use case,
// which names the year the recurring dates carry and quotes the published
// transfer rule as a note. It never computes a deadline and never shifts a
// date for a holiday: that belongs to internal/deadline.
func taxesScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.TaxesCalendar(ctx, app.TaxesQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Tributos"}, err
	}
	n := tui.Node{
		Title: "Calendario del contribuyente · " + taxPeriodCount(len(res.Periods)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Periods) == 0 {
		n.Lines = append(n.Lines, "Sin periodos con los filtros indicados.")
	}
	for i, p := range res.Periods {
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s", i+1, oneLine(p.Tax)))
		var parts []string
		if s := periodWindow(p); s != "" {
			parts = append(parts, "Periodo voluntario: "+s)
		}
		if s := chargeDate(p); s != "" {
			parts = append(parts, s)
		}
		if len(parts) > 0 {
			n.Lines = append(n.Lines, strings.Join(parts, " · "))
		}
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// deadlineScreen is the informative screen of the deadline calculator
// (PLZ-01): the use case needs a notification day and one amount the
// interface cannot take, so the screen computes nothing and invents no date;
// it shows the command's usage and the rules the CLI applies, and the
// computation stays in the CLI.
func deadlineScreen(_ context.Context, _ *app.App) (tui.Node, error) {
	return tui.Node{
		Title: "Cómputo de plazos · Ley 39/2015",
		Lines: []string{
			"Cómputo de plazos de la Ley 39/2015 con el calendario de días inhábiles que publica la Sede.",
			"",
			"Esta pantalla no pide fecha ni cantidad: el cómputo se hace en el CLI, que cita cada paso con su artículo:",
			"",
			"  alicante plazo --from AAAA-MM-DD --days N [--business|--natural]",
			"  alicante plazo --from AAAA-MM-DD --months N",
			"  alicante plazo --from AAAA-MM-DD --years N",
			"",
			"El plazo empieza a contar el día siguiente al de la notificación o publicación (art. 30.3); los días son hábiles por defecto (art. 30.1), naturales solo con --natural (art. 30.2) y el último día inhábil se traslada al hábil posterior (art. 30.4).",
			"Agosto se cuenta como hábil; el cómputo lo dice cuando lo toca.",
			"Una fecha fuera de los años que publica la Sede no se computa: el error dice qué años cubre el calendario (mira también «inhabiles»).",
		},
	}, nil
}

// holidayCount is the count phrase of the inhabiles header with Spanish
// agreement, the same words the CLI renders.
func holidayCount(n int) string {
	if n == 1 {
		return "1 día inhábil"
	}
	return fmt.Sprintf("%d días inhábiles", n)
}

// spanishScope is the Spanish word of each scope the page may mark, or an
// empty string when the page does not say (P-04), the same words the CLI
// renders.
func spanishScope(s *model.HolidayScope) string {
	if s == nil {
		return ""
	}
	switch *s {
	case model.ScopeNacional:
		return "ámbito nacional"
	case model.ScopeAutonomico:
		return "ámbito autonómico"
	case model.ScopeLocal:
		return "ámbito local"
	default:
		return string(*s)
	}
}

// holidaysScreen lists the non-working days the Sede publishes (SEDE-02):
// the same facts and wording the CLI readable output renders — date, name
// and the scope only when the page marks it — with the meta note, the
// attribution and the notice of the use case, which always names the years
// the calendar covers as an explicit list.
func holidaysScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Holidays(ctx, app.HolidaysQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Inhábiles"}, err
	}
	n := tui.Node{
		Title: "Calendario de días inhábiles · " + holidayCount(len(res.Holidays)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Holidays) == 0 {
		n.Lines = append(n.Lines, "Sin días inhábiles con los filtros indicados.")
	}
	for i, h := range res.Holidays {
		line := fmt.Sprintf("%d  %s · %s", i+1, h.Date.String(), oneLine(h.Name))
		if scope := spanishScope(h.Scope); scope != "" {
			line += " · " + scope
		}
		n.Lines = append(n.Lines, line)
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// busZoneLabel renders the zone of one stop; a nil zone is the absence the
// feed publishes, said as the CLI says it (P-04).
func busZoneLabel(zone *string) string {
	if zone == nil {
		return "sin zona"
	}
	return "zona " + *zone
}

// busLinesLabel renders the lines that pass by one stop, deduplicated in the
// order the use case returns them, the same words the CLI renders.
func busLinesLabel(routes []app.BusRoute) string {
	var lines []string
	seen := map[string]bool{}
	for _, r := range routes {
		if seen[r.ShortName] {
			continue
		}
		seen[r.ShortName] = true
		lines = append(lines, r.ShortName)
	}
	if len(lines) == 0 {
		return "ninguna línea del horario pasa por aquí"
	}
	return "líneas " + strings.Join(lines, ", ")
}

// busScreen lists the stops of the urban bus timetable (MOV-01): the same
// facts and wording the CLI readable listing renders — name, stop id, zone
// and lines — with the meta note, the attribution and the notice of the use
// case, which says the times are the published timetable, not real time.
// Each stop is one Enter away from its next scheduled passes, resolved from
// the stop id the listing carries (never an invented one).
func busScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.BusStops(ctx, app.BusStopsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Bus urbano"}, err
	}
	n := tui.Node{
		Title: "Paradas del bus urbano · " + busStopCount(len(res.Stops)),
		Note:  metaNote(res.Meta),
	}
	for i, s := range res.Stops {
		stop := s
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s · id %s · %s · %s",
			i+1, oneLine(stop.Name), stop.ID, busZoneLabel(stop.Zone), busLinesLabel(stop.Routes)))
		item := tui.Item{Label: oneLine(stop.Name), Hint: "próximos del horario publicado"}
		if stop.ID != "" {
			item.Next = func(ctx context.Context) (tui.Node, error) {
				return busArrivalsScreen(ctx, a, stop.ID)
			}
		}
		n.Items = append(n.Items, item)
	}
	if len(res.Stops) == 0 {
		n.Lines = append(n.Lines, "Sin paradas con los filtros indicados.")
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// busArrivalsScreen shows the next scheduled passes of one stop (MOV-01):
// the same facts and wording the CLI readable answer renders — schedule
// time, line and headsign — with the honest reason of an empty answer (no
// service today, or every pass behind the reference hour), the cut sentence
// when the shared limit was reached, the meta note, the attribution and the
// notice. Nothing here computes a delay, a position or an ETA.
func busArrivalsScreen(ctx context.Context, a *app.App, stop string) (tui.Node, error) {
	res, err := a.BusArrivals(ctx, app.BusArrivalsQuery{Stop: stop, Limit: listLimit})
	if err != nil {
		return tui.Node{Title: stop}, err
	}
	n := tui.Node{
		Title: fmt.Sprintf("Próximos del bus según el horario publicado · %s · %s",
			oneLine(res.Stop.Name), busDepartureCount(len(res.Departures))),
		Note: metaNote(res.Meta),
	}
	for _, d := range res.Departures {
		n.Lines = append(n.Lines, fmt.Sprintf("    %s  línea %s → %s", d.DepartureTime, d.Line, d.Headsign))
	}
	switch {
	case len(res.Departures) > 0:
		if res.Truncated {
			n.Lines = append(n.Lines, "    … lista cortada por --limit: hay más salidas en el horario.")
		}
	case res.NoServiceToday:
		n.Lines = append(n.Lines, "Hoy no hay servicio en esta parada según el calendario del horario.")
	default:
		n.Lines = append(n.Lines, "No quedan más salidas en el horario de hoy.")
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// tramZoneLabel renders the zone of one TRAM stop; a nil zone is the absence
// the feed publishes, said as the CLI says it (MOV-02 S5, P-04).
func tramZoneLabel(zone *string) string {
	if zone == nil {
		return "sin zona"
	}
	return "zona " + *zone
}

// tramLinesLabel renders the lines that pass by one TRAM stop, deduplicated
// in the order the use case returns them, the same words the CLI renders.
func tramLinesLabel(routes []app.TramRoute) string {
	var lines []string
	seen := map[string]bool{}
	for _, r := range routes {
		if seen[r.ShortName] {
			continue
		}
		seen[r.ShortName] = true
		lines = append(lines, r.ShortName)
	}
	if len(lines) == 0 {
		return "ninguna línea del horario pasa por aquí"
	}
	return "líneas " + strings.Join(lines, ", ")
}

// tramScreen lists the stops of the TRAM (MOV-02) the way the CLI does with
// no filter: each stop with its id, zone and lines, the meta note, the
// attribution and the notice of the use case, which says there are no live
// positions. No departures are computed without a stop filter, so the screen
// invents none.
func tramScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Tram(ctx, app.TramQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "TRAM"}, err
	}
	n := tui.Node{
		Title: "Paradas del TRAM · " + tramStopCount(len(res.Stops)),
		Note:  metaNote(res.Meta),
	}
	for i, s := range res.Stops {
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s · id %s · %s · %s",
			i+1, oneLine(s.Name), s.ID, tramZoneLabel(s.Zone), tramLinesLabel(s.Routes)))
	}
	if len(res.Stops) == 0 {
		n.Lines = append(n.Lines, "Sin paradas con los filtros indicados.")
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// airStationGroup is one station of the air quality answer with the
// readings it publishes, in the order the source lists the hours.
type airStationGroup struct {
	code     string
	name     string
	readings []app.AirReading
}

// airStationsGrouped groups the readings by station, sorted by station code;
// the readings keep the order the source publishes within each station (the
// same grouping the CLI readable render does).
func airStationsGrouped(readings []app.AirReading) []airStationGroup {
	index := map[string]int{}
	var groups []airStationGroup
	for _, r := range readings {
		i, ok := index[r.StationCode]
		if !ok {
			i = len(groups)
			index[r.StationCode] = i
			groups = append(groups, airStationGroup{code: r.StationCode, name: r.StationName})
		}
		groups[i].readings = append(groups[i].readings, r)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].code < groups[j].code })
	return groups
}

// airScreen renders the air quality readings of the Alicante stations
// (ENV-01): the same facts and wording the CLI readable output renders — the
// header with the counts, one block per station sorted by code, each reading
// with its published hour, parameter, value, unit and band — with the meta
// note, the attribution and the notice. The readings are served as the
// source publishes them: nothing is averaged, converted or rounded (P-04).
func airScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Air(ctx, app.AirQuery{})
	if err != nil {
		return tui.Node{Title: "Calidad del aire"}, err
	}
	groups := airStationsGrouped(res.Readings)
	n := tui.Node{
		Title: fmt.Sprintf("Calidad del aire · %s de %s",
			airReadingCount(len(res.Readings)), airStationCount(len(groups))),
		Note: metaNote(res.Meta),
	}
	if len(res.Readings) == 0 {
		n.Lines = append(n.Lines, "Sin lecturas de calidad del aire con los filtros indicados.")
	}
	for i, g := range groups {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%s (%s)", oneLine(g.name), g.code))
		for _, r := range g.readings {
			n.Lines = append(n.Lines, fmt.Sprintf("   %s %s · %s (%s) · %s %s · banda %s",
				r.Date, r.Time, oneLine(r.ParameterID), oneLine(r.ParameterDescription),
				r.Value, oneLine(r.Unit), oneLine(r.Color)))
		}
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// beachFlagLabel renders the bathing flag as the platform publishes it; when
// the platform does not publish it, that is what the screen says (S5).
func beachFlagLabel(b app.Beach) string {
	if b.Flag == nil {
		return "la plataforma no publica bandera ahora mismo"
	}
	return *b.Flag
}

// beachOptionalLabel renders one optional field; nil is the absence the
// source publishes, not a guess (S5, P-04).
func beachOptionalLabel(v *string) string {
	if v == nil {
		return "—"
	}
	return oneLine(*v)
}

// beachNumberLabel renders one optional number as the source publishes it: a
// plain number, without a unit the source does not state (P-04).
func beachNumberLabel(v *float64) string {
	if v == nil {
		return "—"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

// beachDateLabel renders the day of the last water analysis the way the CLI
// renders it; a value in a shape this program cannot read is kept as it came
// (P-04).
func beachDateLabel(v *string) string {
	if v == nil {
		return "—"
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, *v); err == nil {
			return spanishDay(t)
		}
	}
	return oneLine(*v)
}

// beachPublishedLabel renders the publication stamp of the state the way the
// CLI renders it; null keeps its absence.
func beachPublishedLabel(b app.Beach) string {
	if b.PublishedAt == nil {
		return "—"
	}
	if at, err := time.Parse(time.RFC3339, *b.PublishedAt); err == nil {
		return at.Format("2006-01-02 15:04")
	}
	return *b.PublishedAt
}

// beachRecommendationLines renders the note of the platform keeping its line
// breaks, indented under its label, as the CLI does.
func beachRecommendationLines(recommendation *string) []string {
	if recommendation == nil {
		return nil
	}
	lines := []string{"    Nota de la plataforma:"}
	for _, line := range strings.Split(strings.ReplaceAll(*recommendation, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		lines = append(lines, "      "+line)
	}
	return lines
}

// beachesScreen renders the daily state of the Alicante beaches (ENV-02): the
// same facts and wording the CLI readable output renders — blue flag, bathing
// flag, water quality, temperatures, weather, UV, jellyfish, pH, analysis
// day, the recommendation of the platform and its publication stamp — with
// the meta note, the attribution and the notice of the use case, which says
// what the platform does not publish. Nothing is filled in, computed or
// guessed (S5, P-04).
func beachesScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Beaches(ctx, app.BeachesQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Playas"}, err
	}
	n := tui.Node{
		Title: "Estado de las playas · " + beachCount(len(res.Beaches)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Beaches) == 0 {
		n.Lines = append(n.Lines, "Sin playas con los filtros indicados.")
	}
	for i, b := range res.Beaches {
		if i > 0 {
			n.Lines = append(n.Lines, "")
		}
		distintivo := "sin bandera azul"
		if b.BlueFlag {
			distintivo = "bandera azul"
		}
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s · %s", i+1, oneLine(b.Name), distintivo))
		n.Lines = append(n.Lines, "    Bandera de baño: "+beachFlagLabel(b))
		n.Lines = append(n.Lines, "    Calidad del agua: "+beachOptionalLabel(b.WaterQuality))
		n.Lines = append(n.Lines, fmt.Sprintf("    Agua: %s °C · Aire: %s/%s °C",
			beachNumberLabel(b.WaterTemp), beachNumberLabel(b.TempMax), beachNumberLabel(b.TempMin)))
		n.Lines = append(n.Lines, fmt.Sprintf("    Tiempo: %s · Viento: %s (fuerza %s) · Humedad: %s %%",
			beachOptionalLabel(b.Weather), beachOptionalLabel(b.WindDirection),
			beachNumberLabel(b.WindForce), beachNumberLabel(b.Humidity)))
		n.Lines = append(n.Lines, fmt.Sprintf("    Radiación UV: %s · Medusas: %s",
			beachOptionalLabel(b.UVIndex), beachOptionalLabel(b.Jellyfish)))
		n.Lines = append(n.Lines, fmt.Sprintf("    pH: %s · Análisis del agua: %s",
			beachNumberLabel(b.PH), beachDateLabel(b.AnalysisDate)))
		n.Lines = append(n.Lines, beachRecommendationLines(b.Recommendation)...)
		n.Lines = append(n.Lines, "    Publicado: "+beachPublishedLabel(b))
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n, nil
}

// pharmaciesScreen renders the handoff of the duty pharmacies (FARMA-01):
// the Colegio publishes the roster under conditions this program does not
// accept, so the screen serves the official searcher, the instructions and
// the telephone the use case returns, plus the meta note, the attribution
// and the notice. It never invents a duty pharmacy and never copies a roster
// (S4).
func pharmaciesScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Pharmacies(ctx, app.PharmaciesQuery{})
	if err != nil {
		return tui.Node{Title: "Farmacias"}, err
	}
	return pharmaciesNode(res), nil
}

// pharmaciesNode renders one pharmacies answer with the same facts and
// wording the CLI readable output renders — the official searcher, the
// instructions and the Colegio attribution — with the meta note, the
// attribution and the notice. The absence sentence is the honest empty of a
// handoff without searcher nor instructions; it is factored out so it stays
// testable.
func pharmaciesNode(res app.PharmaciesResult) tui.Node {
	n := tui.Node{
		Title: "Farmacias de guardia · Colegio Oficial de Farmacéuticos de Alicante",
		Note:  metaNote(res.Meta),
	}
	if res.Handoff.URL == "" && res.Handoff.Instructions == "" {
		n.Lines = append(n.Lines, "El Colegio no publica el buscador ni las instrucciones en esta respuesta.")
	} else {
		if res.Handoff.URL != "" {
			n.Lines = append(n.Lines, "Buscador oficial: "+res.Handoff.URL)
		}
		if res.Handoff.Instructions != "" {
			if len(n.Lines) > 0 {
				n.Lines = append(n.Lines, "")
			}
			n.Lines = append(n.Lines, res.Handoff.Instructions)
		}
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}

// recyclingCount is the count phrase of the ecoparques header with Spanish
// agreement, the same words the CLI renders.
func recyclingCount(n int) string {
	if n == 1 {
		return "1 ecoparque"
	}
	return fmt.Sprintf("%d ecoparques", n)
}

// recyclingScreen lists the ecoparque locations the page publishes in text
// (DIA-01) and the enseres handoff: the same facts and wording the CLI
// readable output renders, with the meta note, the attribution and the
// notice that names the cause the ecopoint calendar is not served. Nothing
// here sends a request to the concession holder (S4).
func recyclingScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Recycling(ctx, app.RecyclingQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Reciclaje"}, err
	}
	return recyclingNode(res), nil
}

// recyclingNode renders one recycling answer the way the CLI readable output
// does: the header with the count, each location with its published hours
// and the two waste lists verbatim, the enseres handoff, the honest empty
// sentence, the attribution, the meta note and the notice.
func recyclingNode(res app.RecyclingResult) tui.Node {
	n := tui.Node{
		Title: "Ecoparques y ecopuntos · " + recyclingCount(len(res.Parks)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Parks) == 0 {
		n.Lines = append(n.Lines, "Sin ecoparques con los filtros indicados.")
	}
	for i, p := range res.Parks {
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s", i+1, oneLine(p.Location)))
		n.Lines = append(n.Lines, "    Horario: "+oneLine(p.Hours))
		n.Lines = append(n.Lines, "    Residuos no peligrosos:")
		for _, item := range p.AcceptedNonHazardous {
			n.Lines = append(n.Lines, "      "+item)
		}
		n.Lines = append(n.Lines, "    Residuos peligrosos:")
		for _, item := range p.AcceptedHazardous {
			n.Lines = append(n.Lines, "      "+item)
		}
	}
	n.Lines = append(n.Lines, "", "Enseres (recogida de muebles y voluminosos) · solo handoff")
	if res.Enseres.Handoff.URL != "" {
		n.Lines = append(n.Lines, "  Canal oficial: "+res.Enseres.Handoff.URL)
	}
	if res.Enseres.Handoff.Instructions != "" {
		n.Lines = append(n.Lines, "", "  "+res.Enseres.Handoff.Instructions)
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}

// waterScreen renders the handoff of the programmed water cuts (DIA-04) for
// the `outages` subcommand of the row: the page publishes no list of cuts, so
// the screen serves the published intro, the dashboard the page links, the
// emergency phone and the handoff instructions, plus the meta note, the
// attribution and the notice. It never sends anything to the concession
// holder (S4).
func waterScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Water(ctx, app.WaterQuery{Subcommand: "outages"})
	if err != nil {
		return tui.Node{Title: "Agua"}, err
	}
	return waterScreenNode(res), nil
}

// waterScreenNode renders one water answer the way the CLI readable output
// does: the intro as the page writes it, the official channel, the emergency
// phone, the handoff instructions, the honest absence sentence when the page
// publishes neither the channel nor the phone, the attribution, the meta
// note and the notice.
func waterScreenNode(res app.WaterResult) tui.Node {
	out := res.Outage
	n := tui.Node{
		Title: "Cortes de agua programados · solo handoff",
		Note:  metaNote(res.Meta),
	}
	if out.Intro == "" && out.MapURL == "" && out.Phone == "" {
		n.Lines = append(n.Lines, "La página no publica el canal oficial ni el teléfono de averías.")
	} else {
		if out.Intro != "" {
			n.Lines = append(n.Lines, oneLine(out.Intro), "")
		}
		if out.MapURL != "" {
			n.Lines = append(n.Lines, "Canal oficial: "+out.MapURL)
		}
		if out.Phone != "" {
			n.Lines = append(n.Lines, "Teléfono de averías e incidencias (24 h, 365 días): "+out.Phone)
		}
		if out.Handoff.Instructions != "" {
			n.Lines = append(n.Lines, "", out.Handoff.Instructions)
		}
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}

// zbeCount is the count phrase of the ZBE header with Spanish agreement, the
// same words the CLI renders.
func zbeCount(n int) string {
	if n == 1 {
		return "1 pasaje citado"
	}
	return fmt.Sprintf("%d pasajes citados", n)
}

// zbeScreen renders the cited passages of the ZBE ordenanza and the FAQ
// page (DIA-05) with the alta handoff: the same facts and wording the CLI
// readable output renders, with the meta note, the attribution and the notice
// of the use case. The passages are served as their sources write them and
// the screen never decides the access (S4).
func zbeScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Zbe(ctx, app.ZbeQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "ZBE"}, err
	}
	return zbeNode(res), nil
}

// zbeNode renders one zbe answer the way the CLI readable output does: the
// header with the count, each passage with its reference and its published
// text between guillemets, its heading and its links, the closing line that
// this program does not decide the access, the alta handoff, the honest empty
// sentence, the attribution, the meta note and the notice.
func zbeNode(res app.ZbeResult) tui.Node {
	n := tui.Node{
		Title: "Zona de Bajas Emisiones (ZBE) · " + zbeCount(len(res.Passages)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Passages) == 0 {
		n.Lines = append(n.Lines, "Sin pasajes con los filtros indicados.")
	}
	for i, p := range res.Passages {
		if p.Kind == "article" {
			n.Lines = append(n.Lines, fmt.Sprintf("%d  %s", i+1, p.Reference))
			if p.Heading != "" {
				n.Lines = append(n.Lines, "    "+oneLine(p.Heading))
			}
		} else {
			n.Lines = append(n.Lines, fmt.Sprintf("%d  %s — %s", i+1, p.Reference, oneLine(p.Heading)))
		}
		n.Lines = append(n.Lines, zbePassageTextLines(p.Text)...)
		if len(p.Links) > 0 {
			n.Lines = append(n.Lines, "    Enlaces: "+strings.Join(p.Links, " · "))
		}
	}
	n.Lines = append(n.Lines,
		"",
		"Este programa no decide sobre el acceso: cita la ordenanza (BOP) y la página de preguntas frecuentes; el alta y la solicitud los hace la persona.",
		"",
		"Alta en la plataforma · solo handoff",
	)
	if res.Handoff.URL != "" {
		n.Lines = append(n.Lines, "  Canal oficial: "+res.Handoff.URL)
	}
	if res.Handoff.Instructions != "" {
		n.Lines = append(n.Lines, "", "  "+res.Handoff.Instructions)
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}

// zbePassageTextLines renders the published text of one passage between
// guillemets, one paragraph per indented line, the same way the CLI does: the
// reader sees at a glance that the sentence is the source's and not this
// program's.
func zbePassageTextLines(text string) []string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for i, line := range lines {
		open, shut := "    ", ""
		if i == 0 {
			open = "    «"
		}
		if i == len(lines)-1 {
			shut = "»"
		}
		out = append(out, open+line+shut)
	}
	return out
}

// towingScreen renders the sheet of the depot withdrawal (DIA-06) with its
// published fees, documentation, annexes and the depot hours read from the
// local `places` index: the same facts and wording the CLI readable output
// renders, with the meta note, the attribution and the notice. The fees are
// cited line by line, never computed (S4).
func towingScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Towing(ctx, app.TowingQuery{})
	if err != nil {
		return tui.Node{Title: "Grúa"}, err
	}
	return towingNode(res), nil
}

// towingAnswerEmpty reports whether the answer carries no published fact at
// all: the honest empty of a sheet that publishes nothing.
func towingAnswerEmpty(ans app.TowingAnswer) bool {
	return ans.Title == "" && ans.Where == "" && ans.FeesIntro == "" && len(ans.Fees) == 0 &&
		ans.Ordinance == "" && len(ans.Documentation) == 0 && len(ans.Annexes) == 0 && ans.Depot == nil
}

// towingNode renders one towing answer the way the CLI readable output does:
// the where sentence, the fee groups with the sheet's own headings and its
// remission to the fiscal ordinance, the documentation, the annexes, the
// depot block with its source and date (or the honest sentence that the index
// has no depot sheet), the attribution, the meta note and the notice.
func towingNode(res app.TowingResult) tui.Node {
	ans := res.Answer
	title := "Depósito municipal de vehículos"
	if ans.Title != "" {
		title += " · " + oneLine(ans.Title)
	}
	n := tui.Node{Title: title, Note: metaNote(res.Meta)}
	if towingAnswerEmpty(ans) {
		n.Lines = append(n.Lines, "La ficha del trámite no publica los datos de la retirada.")
	} else {
		if ans.Where != "" {
			n.Lines = append(n.Lines, "Dónde (tal como lo publica la ficha):", "    "+oneLine(ans.Where))
		}
		if ans.FeesIntro != "" {
			n.Lines = append(n.Lines, oneLine(ans.FeesIntro))
		}
		for _, group := range ans.Fees {
			n.Lines = append(n.Lines, "· "+oneLine(group.Heading))
			for _, line := range group.Lines {
				n.Lines = append(n.Lines, "    - "+oneLine(line))
			}
		}
		if ans.Ordinance != "" {
			n.Lines = append(n.Lines, "", oneLine(ans.Ordinance))
		}
		if len(ans.Documentation) > 0 {
			n.Lines = append(n.Lines, "", "Documentación a presentar:")
			for _, doc := range ans.Documentation {
				n.Lines = append(n.Lines, "    - "+oneLine(doc))
			}
		}
		if len(ans.Annexes) > 0 {
			n.Lines = append(n.Lines, "", "Anexos:")
			for _, annex := range ans.Annexes {
				n.Lines = append(n.Lines, "    - "+oneLine(annex.Label)+": "+annex.URL)
			}
		}
		n.Lines = append(n.Lines, "", "Horario del depósito (ficha de equipamiento, índice local de `places`):")
		if ans.Depot == nil {
			n.Lines = append(n.Lines, "    El índice local no tiene todavía la ficha del depósito: no se sirve ningún horario porque no se inventa (ejecuta `places sync`).")
		} else {
			depot := ans.Depot
			line := "    " + oneLine(depot.Name)
			if depot.Address != nil {
				line += " · " + oneLine(*depot.Address)
			}
			n.Lines = append(n.Lines, line)
			for _, hours := range depot.Schedule {
				n.Lines = append(n.Lines, "    Horario: "+oneLine(hours))
			}
			n.Lines = append(n.Lines, "    Fuente: "+depot.Source+" · "+depot.SourceURL)
			if depot.IndexedAt != nil {
				n.Lines = append(n.Lines, "    Leído del índice el "+*depot.IndexedAt)
			}
		}
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}

// placesCount is the count phrase of the equipamientos header with Spanish
// agreement, the same words the CLI renders.
func placesCount(n int) string {
	if n == 1 {
		return "1 equipamiento"
	}
	return fmt.Sprintf("%d equipamientos", n)
}

// placesTypeLabel renders the kind the sheet publishes and the barrio it
// names; what the sheet does not publish leaves no line behind (P-04), the
// same wording the CLI renders.
func placesTypeLabel(place app.Place) string {
	parts := make([]string, 0, 2)
	if place.Kind != nil {
		parts = append(parts, *place.Kind)
	}
	if place.District != nil {
		parts = append(parts, "barrio "+*place.District)
	}
	if len(parts) == 0 {
		return "sin tipo publicado"
	}
	return strings.Join(parts, " · ")
}

// openNowLabel is the readable word of the open_now field, the same one the
// CLI renders when the use case returns it.
func openNowLabel(open bool) string {
	if open {
		return "abierto"
	}
	return "cerrado"
}

// placesScreen lists the facilities of the local index (DIA-02): the same
// facts and wording the CLI readable listing renders — the header with the
// count, each place with its published type and barrio and its address —
// with the meta note, the attribution and the notice; open_now is never
// computed here because the screen does not ask for it. Each place is one
// Enter away from its full sheet (`places show`).
func placesScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Places(ctx, app.PlacesQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Equipamientos"}, err
	}
	n := placesListingNode(res)
	for _, place := range res.Places {
		place := place
		item := tui.Item{Label: oneLine(place.Name), Hint: "ficha del equipamiento"}
		item.Next = func(ctx context.Context) (tui.Node, error) {
			return placeSheetScreen(ctx, a, place.ID)
		}
		n.Items = append(n.Items, item)
	}
	return n, nil
}

// placesListingNode renders one places listing the way the CLI readable
// output does: the header with the count, each facility with its published
// type and barrio, its address and the open_now only when the use case
// returned it, the honest empty sentence, the attribution, the meta note and
// the notice. It is factored out so the defensive open_now branch stays
// testable.
func placesListingNode(res app.PlacesResult) tui.Node {
	n := tui.Node{
		Title: "Equipamientos municipales · " + placesCount(len(res.Places)),
		Note:  metaNote(res.Meta),
	}
	if len(res.Places) == 0 {
		n.Lines = append(n.Lines, "Sin equipamientos que servir.")
	}
	for i, place := range res.Places {
		n.Lines = append(n.Lines, fmt.Sprintf("%d  %s", i+1, oneLine(place.Name)))
		n.Lines = append(n.Lines, "    "+placesTypeLabel(place))
		if place.Address != nil {
			n.Lines = append(n.Lines, "    "+oneLine(*place.Address))
		}
		if place.OpenNow != nil {
			n.Lines = append(n.Lines, "    Ahora: "+openNowLabel(*place.OpenNow))
		}
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}

// placeSheetScreen opens one facility sheet of the local index
// (`places show ID`): the same facts and wording the CLI readable sheet
// renders, with the meta note, the attribution and the notice. The index
// answers from disk and the sheet never touches the network.
func placeSheetScreen(ctx context.Context, a *app.App, id string) (tui.Node, error) {
	res, err := a.PlacesShow(ctx, app.PlacesShowQuery{ID: id})
	if err != nil {
		return tui.Node{Title: "Equipamiento"}, err
	}
	return placesSheetNode(res), nil
}

// placesSheetNode renders one facility sheet the way the CLI readable show
// does: the published type and barrio, the address, the phones, the email,
// the schedule verbatim, the open_now only when the use case returned it,
// the description, the Guía Urbana link, the last-update stamp, the
// attribution, the meta note and the notice. What the sheet does not
// publish leaves no line behind (P-04).
func placesSheetNode(res app.PlacesShowResult) tui.Node {
	place := res.Place
	n := tui.Node{Title: oneLine(place.Name), Note: metaNote(res.Meta)}
	n.Lines = append(n.Lines, "    "+placesTypeLabel(place))
	if place.Address != nil {
		n.Lines = append(n.Lines, "    Dirección: "+oneLine(*place.Address))
	}
	for _, phone := range place.Phones {
		n.Lines = append(n.Lines, "    Teléfono: "+phone)
	}
	if place.Email != nil {
		n.Lines = append(n.Lines, "    Correo: "+*place.Email)
	}
	if len(place.Schedule) > 0 {
		n.Lines = append(n.Lines, "", "  Horario (tal como lo publica la ficha):")
		for _, line := range place.Schedule {
			n.Lines = append(n.Lines, "    "+oneLine(line))
		}
	}
	if place.OpenNow != nil {
		n.Lines = append(n.Lines, "", "  Ahora: "+openNowLabel(*place.OpenNow))
	}
	if place.Description != nil {
		n.Lines = append(n.Lines, "", "  "+oneLine(*place.Description))
	}
	if place.MapURL != nil {
		n.Lines = append(n.Lines, "", "  Guía Urbana: "+*place.MapURL)
	}
	if place.ChangedAt != nil {
		n.Lines = append(n.Lines, "  Última actualización de la ficha: "+*place.ChangedAt)
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}

// streetScreen is the informative screen of the street catalogue (DIA-03):
// the use case needs the text to search — the positional argument of the
// CLI — and the interface cannot take it, so the screen searches nothing,
// invents no street and queries no source; it shows the command's usage and
// what the search serves, and the search stays in the CLI.
func streetScreen(_ context.Context, _ *app.App) (tui.Node, error) {
	return tui.Node{
		Title: "Callejero oficial · Guía Urbana",
		Lines: []string{
			"Callejero oficial de la Guía Urbana: busca el texto sobre el catálogo oficial de vías y sirve los candidatos con su nombre oficial y su código oficial.",
			"",
			"Esta pantalla no pide texto: la búsqueda se hace en el CLI, que cita el nombre oficial y el código de cada candidato:",
			"",
			"  alicante street TEXTO [--limit N] [--refresh] [--offline]",
			"  alicante calle TEXTO --json",
			"",
			"El nombre oficial se sirve tal como lo escribe el callejero: en mayúsculas.",
			"Del primer candidato se sirve su geometría: la caja en UTM huso 30N (EPSG:25830), tal como la publica la fuente y sin convertir.",
			"La Guía Urbana no publica el barrio ni el distrito de la vía ni una relación de equipamientos cercanos: la notice lo dice y los cercanos salen solo del índice local de `places` (radio de 500 m sobre el trazo).",
			"Una consulta sin resultados no es un error: el servicio responde con la lista vacía y el comando sale 0 diciéndolo.",
		},
	}, nil
}

// carpetaScreen is the informative screen of the carpeta ciudadana entry
// link (SEDE-04): the use case needs the section — the positional argument
// of the CLI, validated against the contents the page publishes — and the
// interface cannot take it, so the screen picks no section, queries nothing
// and serves no identification link (P-10); it shows the command's usage, the
// four contents the landing publishes, the handoff facts the answer carries
// and the P-10 reminder, and the query stays in the CLI.
func carpetaScreen(_ context.Context, _ *app.App) (tui.Node, error) {
	return tui.Node{
		Title: "Carpeta Ciudadana · Sede electrónica",
		Lines: []string{
			"Enlace de la carpeta ciudadana para identificarte tú: la página pública agrupa tus datos detrás de tu identificación y ofrece un solo enlace de entrada.",
			"",
			"Esta pantalla no pide sección: la consulta se hace en el CLI, que valida la palabra contra los contenidos que publica la página:",
			"",
			"  alicante access SECCIÓN [--refresh]",
			"  alicante acceder padron --json",
			"",
			"La página enumera cuatro contenidos:",
			"  1. Tributos municipales",
			"  2. Datos de empadronamiento",
			"  3. Multas de tráfico",
			"  4. Expedientes municipales y registro municipal de entrada y salida",
			"",
			"SECCIÓN se escribe con una palabra que identifique un solo contenido — por ejemplo padron, padrón, empadronamiento, tributos, multas o expedientes; mayúsculas y tildes no importan.",
			"La página no publica un apartado de notificaciones, y ese input se rechaza con un aviso en lugar de inventar un enlace.",
			"Un token que encaja con varios contenidos nombra los candidatos; uno que no encaja con ninguno lista los cuatro publicados.",
			"La respuesta es el handoff de §6.4: el enlace de la carpeta y las instrucciones para que te identifiques tú (métodos: Cl@ve o certificado digital; estado de Cl@ve: desconocido, este programa no lo consulta).",
			"La carpeta ciudadana no tiene caché persistente, así que --offline es error de uso.",
			"",
			"La identificación en la carpeta ciudadana es de la persona: este programa nunca la sigue (P-10).",
			"",
			"Fuente: Ayuntamiento de Alicante · Sede electrónica",
		},
	}, nil
}

// lostFoundScreen renders the lost-property office page (DIA-06): the
// procedure paragraph by paragraph, the hours, the office and the
// announcement of the online portal as the CLI readable output renders them,
// with the meta note, the attribution and the notice. The announcement is a
// fact about the page, never the availability of a query.
func lostFoundScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.LostFound(ctx, app.LostFoundQuery{})
	if err != nil {
		return tui.Node{Title: "Objetos perdidos"}, err
	}
	return lostFoundNode(res), nil
}

// lostFoundAnswerEmpty reports whether the page published no fact at all: the
// honest empty of a page that publishes nothing.
func lostFoundAnswerEmpty(ans app.LostFoundAnswer) bool {
	return ans.Title == "" && len(ans.Procedure) == 0 && len(ans.Hours) == 0 && ans.Office == ""
}

// lostFoundNode renders one lost-found answer the way the CLI readable
// output does: the procedure, the hours, the office, the announcement of the
// online portal when the page publishes it, the honest absence sentence, the
// attribution, the meta note and the notice.
func lostFoundNode(res app.LostFoundResult) tui.Node {
	ans := res.Answer
	title := "Objetos perdidos"
	if ans.Title != "" {
		title += " · " + oneLine(ans.Title)
	}
	n := tui.Node{Title: title, Note: metaNote(res.Meta)}
	if lostFoundAnswerEmpty(ans) {
		n.Lines = append(n.Lines, "La página no publica el procedimiento, el horario ni la oficina.")
	} else {
		n.Lines = append(n.Lines, "Procedimiento (tal como lo publica la página):")
		for _, p := range ans.Procedure {
			n.Lines = append(n.Lines, "    · "+oneLine(p))
		}
		n.Lines = append(n.Lines, "Horario:")
		for _, h := range ans.Hours {
			n.Lines = append(n.Lines, "    · "+oneLine(h))
		}
		n.Lines = append(n.Lines, "Oficina: "+oneLine(ans.Office))
		if ans.OnlineQueryAnnounced != nil && *ans.OnlineQueryAnnounced {
			n.Lines = append(n.Lines, "", "La página anuncia que en breve dispondrá de un portal en línea para realizar consultas: hoy no existe ninguna consulta de objetos perdidos en línea.")
		}
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}

// reportIssueScreen renders the published channels of a notice or an
// information request (ENV-03) as the CLI readable output does: the general
// list and the concessionaries' list in the page's own order, each channel
// with its text, its links and its phones as published, the handoff
// instructions, the meta note, the attribution and the notice. Presenting is
// the person's write on a published channel: the screen sends nothing and
// chooses no channel (P-03).
func reportIssueScreen(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.ReportIssue(ctx, app.ReportIssueQuery{})
	if err != nil {
		return tui.Node{Title: "Avisos e incidencias"}, err
	}
	return reportIssueNode(res), nil
}

// appendReportIssueChannels appends one channel block as the CLI renders it:
// the published text and, labelled as what they are, each anchor and each
// phone piece the sheet publishes (P-04).
func appendReportIssueChannels(lines []string, channels []app.ReportChannel) []string {
	for _, channel := range channels {
		lines = append(lines, "    - "+oneLine(channel.Text))
		for _, link := range channel.Links {
			lines = append(lines, "      Enlace: "+link.Label+" · "+link.URL)
		}
		for _, phone := range channel.Phones {
			lines = append(lines, "      Teléfono: "+phone)
		}
	}
	return lines
}

// reportIssueNode renders one report-issue answer the way the CLI readable
// output does: the two published lists in the page's own order, the handoff
// instructions, the honest empty sentence when the sheet publishes no
// channel, the attribution, the meta note and the notice.
func reportIssueNode(res app.ReportIssueResult) tui.Node {
	n := tui.Node{
		Title: "Canales oficiales para avisar de incidencias · solo handoff",
		Note:  metaNote(res.Meta),
	}
	if len(res.Channels) == 0 && len(res.Concessionaries) == 0 {
		n.Lines = append(n.Lines, "La ficha no publica ningún canal de presentación.")
	} else {
		n.Lines = append(n.Lines, "¿Dónde pueden presentarse? (la lista de la ficha, en su orden):")
		n.Lines = appendReportIssueChannels(n.Lines, res.Channels)
		n.Lines = append(n.Lines, "Canales de las concesionarias (el párrafo aparte de la ficha, en su orden):")
		n.Lines = appendReportIssueChannels(n.Lines, res.Concessionaries)
	}
	if res.Handoff.Instructions != "" {
		n.Lines = append(n.Lines, "", "  "+res.Handoff.Instructions)
	}
	n.Lines = appendAttribution(n.Lines, res.Meta.Attribution)
	n.Lines = appendNotice(n.Lines, res.Meta.Notice)
	return n
}
