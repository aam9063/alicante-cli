package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/incidencias"
)

// This file holds the use case of the `report-issue` row (alias `aviso`,
// ENV-03): the official presentation channels of a notice of incidencia or
// an information request, exactly as the trámite sheet publishes them. A
// notice is a write the person does on the published form (P-03), so the
// answer is a handoff and nothing else: the channels of the general list
// («¿Dónde pueden presentarse?»), the channels of the concessionaries in
// their own paragraph after it, and a notice that says what the sheet does
// not publish. Nothing is ever sent — not even a test request — and no
// channel is chosen or re-grouped by incident type for the person: the
// sheet publishes channels, not a catalogue (AGENTS.md §5.1).

// incidenciasBaseURLEnv is the environment variable the fetch harness uses
// to point the incidencias source at a local fixture server (AGENTS.md §2:
// `make e2e`).
const incidenciasBaseURLEnv = "ALICANTE_BASE_URL_INCIDENCIAS"

// ReportIssueSource is the fetch interface of the trámite sheet the use
// case needs; the real implementation lives in internal/source/incidencias.
type ReportIssueSource interface {
	Fetch(ctx context.Context, q incidencias.Query) (incidencias.Page, error)
}

// The notices of the answer (P-05): what the source does not publish — and
// what this program never does — is said, never guessed in (P-04).
var (
	// ReportIssueWriteNotice: presenting the notice is a write the person
	// does on the published form; this program sends nothing and never
	// calls the concessionaries (P-03).
	ReportIssueWriteNotice = "Presentar un aviso es una escritura que la persona hace en los canales publicados: este programa no envía nada, ni el formulario, ni una llamada, ni ninguna comunicación con las concesionarias."
	// ReportIssueNoCatalogueNotice: the sheet publishes channels of
	// presentation, not a per-street or per-type catalogue.
	ReportIssueNoCatalogueNotice = "La ficha publica canales de presentación, no un catálogo de incidencias por calle ni por tipo: no hay catálogo que consultar y ningún canal se elige por nadie."
	// ReportIssueConcessionariesNotice: the concessionaries' channels are
	// theirs and covered by their own conditions.
	ReportIssueConcessionariesNotice = "Los canales de las concesionarias (Aguas de Alicante para alcantarillado e imbornales, «Tú haces Alicante» para limpieza y la Mancomunidad de l'Alacantí para plagas) son de ellas y se rigen por sus propias condiciones."
	// ReportIssueRedirectNotice: the project inventory named this page as
	// /es/node/8136, and that node now redirects to the sheet served here.
	ReportIssueRedirectNotice = "El inventario del proyecto nombraba esta página como https://www.alicante.es/es/node/8136: hoy ese nodo responde 301 a la ficha de trámite que este comando sirve."
)

// ReportIssueHandoffInstructions is the instruction of the handoff: the
// channels the sheet itself publishes and the one thing this program never
// does — the notice is the person's (P-03).
const ReportIssueHandoffInstructions = "El aviso lo presenta la persona en uno de los canales publicados: el formulario enlazado, las redes sociales del SAIC, el teléfono 010, las OAC con cita previa o la Sede Electrónica. Este aviso es tuyo y este programa no envía nada: ni el formulario, ni una llamada, ni ninguna comunicación con las concesionarias."

// reportIssueHandoffMethods are the ways of presenting the sheet itself
// publishes, in the order of its own list: the form and the Sede
// Electrónica (web), the SAIC social networks, the telephone 010 and the
// OAC in person.
var reportIssueHandoffMethods = []string{"web", "social", "phone", "in-person"}

// ReportIssueQuery is the query of the `report-issue` command (§5.1, §5.2).
// The answer is a single handoff: the common flags that filter or cap a
// listing cannot change it, and the CLI refuses them instead of silently
// ignoring them.
type ReportIssueQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// ReportLink is one published anchor of a channel: its label and its
// target, exactly as the sheet writes them (P-04).
type ReportLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// ReportChannel is one published way to present the notice, as one §6.1
// data item: the text of the sheet, every anchor the sheet publishes in it
// and every phone piece it writes, all as published (P-04). The group is
// the page's own grouping — the general list, then the concessionaries —
// and nothing else: the sheet publishes no per-type catalogue.
type ReportChannel struct {
	ID          string       `json:"id"`
	Source      string       `json:"source"`
	SourceURL   string       `json:"source_url"`
	RetrievedAt time.Time    `json:"retrieved_at"`
	Kind        string       `json:"kind"`
	Group       string       `json:"group"`
	Text        string       `json:"text"`
	Links       []ReportLink `json:"links"`
	Phones      []string     `json:"phones"`
}

// The two groups of the answer are the page's own grouping, in the page's
// own order: the general list first, the concessionaries' list after it.
const (
	ReportGroupGeneral         = "general"
	ReportGroupConcessionaries = "concesionarias"
)

// ReportIssueHandoffItem is the handoff as one §6.1 data item, the shape
// the CLI, its JSONL lines and the MCP tool all serve: the published form
// as data, never an action the program takes (P-03).
type ReportIssueHandoffItem struct {
	ID          string         `json:"id"`
	Source      string         `json:"source"`
	SourceURL   string         `json:"source_url"`
	RetrievedAt time.Time      `json:"retrieved_at"`
	Kind        string         `json:"kind"`
	Handoff     output.Handoff `json:"handoff"`
}

// ReportIssueHandoffItemOf renders the handoff of one answer as its data
// item. The stamp is the one the meta already carries: the item invents no
// date of its own (P-04).
func ReportIssueHandoffItemOf(res ReportIssueResult) ReportIssueHandoffItem {
	stamp, err := time.Parse(time.RFC3339, res.Meta.RetrievedAt)
	if err != nil {
		stamp = time.Time{}
	}
	return ReportIssueHandoffItem{
		ID:          "handoff-aviso-incidencia",
		Source:      incidencias.SourceID,
		SourceURL:   incidencias.PageURL,
		RetrievedAt: stamp,
		Kind:        "handoff",
		Handoff:     res.Handoff,
	}
}

// ReportIssueResult holds the answer with its response meta (§6.1).
type ReportIssueResult struct {
	// Channels is the general list «¿Dónde pueden presentarse?», in the
	// page's own order.
	Channels []ReportChannel
	// Concessionaries is the concessionaries' list, in the page's own
	// order.
	Concessionaries []ReportChannel
	Handoff         output.Handoff
	Meta            output.Meta
}

// WithReportIssueSource replaces the trámite sheet source (tests).
func WithReportIssueSource(s ReportIssueSource) Option {
	return func(a *App) { a.incidencias = s }
}

// ReportIssue answers `report-issue` (ENV-03): one polite fetch of the
// trámite sheet (P-06), the published channels in the page's own order and
// grouped only as the page groups them, the handoff of the published form,
// and the meta block with source, freshness and notice (P-05, P-08). The
// use case never writes anywhere: presenting the notice is the person's
// action on the published form (P-03).
func (a *App) ReportIssue(ctx context.Context, q ReportIssueQuery) (ReportIssueResult, error) {
	if a.incidencias == nil {
		return ReportIssueResult{}, errs.New(errs.TypeInternal, "Falta la fuente de la ficha de trámite de los avisos de incidencias: no se puede responder.")
	}
	page, err := a.incidencias.Fetch(ctx, incidencias.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return ReportIssueResult{}, err
	}
	handoff := output.NewHandoff(page.FormURL, ReportIssueHandoffInstructions,
		reportIssueHandoffMethods, output.LevelLow, output.ClaveUnknown)
	notice := strings.Join([]string{
		ReportIssueWriteNotice,
		ReportIssueNoCatalogueNotice,
		ReportIssueConcessionariesNotice,
		ReportIssueRedirectNotice,
	}, " ")
	meta := output.Meta{
		Source:      incidencias.SourceID,
		SourceURL:   incidencias.PageURL,
		RetrievedAt: page.RetrievedAt.Format(time.RFC3339),
		Stale:       page.Stale,
		Attribution: attribution,
		Notice:      &notice,
	}
	meta = meta.WithAge(a.now())
	return ReportIssueResult{
		Channels:        reportChannels(page.General, ReportGroupGeneral, page),
		Concessionaries: reportChannels(page.Concessionaries, ReportGroupConcessionaries, page),
		Handoff:         handoff,
		Meta:            meta,
	}, nil
}

// reportChannels maps one parsed list onto the items of the answer, in the
// page's own order: each channel carries what the page writes for it and
// nothing more (P-04).
func reportChannels(list []incidencias.Channel, group string, page incidencias.Page) []ReportChannel {
	out := make([]ReportChannel, 0, len(list))
	for i, channel := range list {
		item := ReportChannel{
			ID:          "canal-" + group + "-" + strconv.Itoa(i+1),
			Source:      incidencias.SourceID,
			SourceURL:   incidencias.PageURL,
			RetrievedAt: page.RetrievedAt,
			Kind:        "channel",
			Group:       group,
			Text:        channel.Text,
			Links:       []ReportLink{},
			Phones:      []string{},
		}
		for _, link := range channel.Links {
			item.Links = append(item.Links, ReportLink{Label: link.Label, URL: link.URL})
		}
		item.Phones = append(item.Phones, channel.Phones...)
		out = append(out, item)
	}
	return out
}
