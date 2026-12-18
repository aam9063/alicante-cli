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
		case "normativa":
			return regulationList(ctx, a)
		case "urbanismo":
			return urbanList(ctx, a)
		case "oposiciones":
			return jobList(ctx, a)
		case "bolsas":
			return poolList(ctx, a)
		case "edictos":
			return noticeList(ctx, a)
		case "boletin":
			return bulletinMenu(ctx, a)
		case "noticias":
			return newsList(ctx, a)
		case "agenda":
			return eventList(ctx, a)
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
