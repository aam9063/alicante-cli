// The screens below the index of TUI-01 are built here, in the composition
// root, from the use cases of internal/app. internal/tui cannot import
// internal/app or internal/source (AGENTS.md §5.1), so it receives this
// loader and only renders what it returns.
//
// Every use case named here reads. The interface never reserves, cancels or
// presents: those stay in the CLI behind their --confirm, and a person at a
// terminal must not be able to send a request that writes by pressing a key
// (AGENTS.md §2, "Nunca").
package main

import (
	"context"
	"fmt"
	"strings"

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
		case "oposiciones":
			return jobList(ctx, a)
		case "edictos":
			return noticeList(ctx, a)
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

// regulationList lists the normas the local index knows.
func regulationList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Regs(ctx, app.RegsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Normativa"}, err
	}
	n := tui.Node{Title: "Normativa · normas", Note: metaNote(res.Meta)}
	for _, norm := range res.Norms {
		line := norm.Title
		if norm.ApprovedAt != nil {
			line += "  ·  " + norm.ApprovedAt.String()
		}
		n.Lines = append(n.Lines, line)
	}
	if len(n.Lines) == 0 {
		n.Lines = append(n.Lines, "el índice local está vacío: `alicante normativa sincronizar`")
	}
	return n, nil
}

// jobList lists the convocatorias of empleo público with their state.
func jobList(ctx context.Context, a *app.App) (tui.Node, error) {
	res, err := a.Jobs(ctx, app.JobsQuery{Limit: listLimit})
	if err != nil {
		return tui.Node{Title: "Oposiciones"}, err
	}
	n := tui.Node{Title: "Oposiciones · convocatorias", Note: metaNote(res.Meta)}
	for _, call := range res.Jobs {
		line := fmt.Sprintf("%d  %s  ·  %s", call.Year, call.Title, call.Status)
		if call.Seats != nil {
			line += fmt.Sprintf("  ·  %d plazas", *call.Seats)
		}
		n.Lines = append(n.Lines, line)
	}
	if len(n.Lines) == 0 {
		n.Lines = append(n.Lines, "la fuente no devolvió convocatorias")
	}
	return n, nil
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
