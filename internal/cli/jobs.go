package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `jobs` row (alias `oposiciones`, OPO-01):
// the convocatorias of the listing of SRC-OPO. The row answers bare
// (`alicante oposiciones`) and on the nested path of §5.1
// (`alicante jobs list`); both run the same body. It reads its flags, asks
// the use-case layer of internal/app (never the source packages, AGENTS
// §5.1) and renders the result: readable fichas by default, the §6.1
// envelope with --json, one envelope per line with --jsonl. `jobs show
// YEAR/NCONV` and the fichas arrive with OPO-02.

// registerJobsBody attaches the real body of the `jobs` row: the row-level
// flags of §5.1 (persistent, so the nested `jobs list` path inherits them)
// and the RunE that answers. The `list` subcommand is hidden: the index
// presents the row `oposiciones` and this file's help, not a subcommand
// tree.
func registerJobsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = jobsLong
	fs := cmd.PersistentFlags()
	fs.Int("year", 0, "solo convocatorias de este año")
	fs.String("status", "", "filtra por estado: publicacion_bases, plazo_instancias, fin_plazo_instancias, listas_provisionales, listas_definitivas, fecha_primer_examen, calificacion_oposicion, calificacion_global")
	fs.String("group", "", "filtra por grupo: A1, A2, B, C1, C2, OAP")
	fs.String("shift", "", "filtra por turno: libre, promocion_interna, promocion_interadministrativa, movilidad, estabilizacion, libre_diversidad_funcional, estabilizacion_diversidad_funcional")
	fs.Bool("open", false, "solo convocatorias con el plazo de instancias abierto")
	cmd.RunE = b.runJobsList
	list := &cobra.Command{
		Use:    "list",
		Short:  "Listado de convocatorias de oposición",
		Hidden: true,
		RunE:   b.runJobsList,
	}
	show := &cobra.Command{
		Use:   "show YEAR/NCONV",
		Short: "Ficha, documentos e historial observado de una convocatoria",
		// Hidden like `list`: the index presents the row `oposiciones` and
		// its help names the forms, so a subcommand tree never competes
		// with the grouped index (P-14).
		Hidden: true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.New(errs.TypeUsage, "Indica la convocatoria: `alicante jobs show 2025/34`.")
			}
			return nil
		},
		RunE: b.runJobsShow,
	}
	cross := &cobra.Command{
		Use:   "cross [AÑO/NCONV]",
		Short: "Cruce de la convocatoria con edictos, BOE y DOGV",
		// Hidden like `list` and `show`: the row help names the two forms,
		// one convocatoria or the bounded batch of OPO-04.
		Hidden: true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) > 1 {
				return errs.New(errs.TypeUsage, "Uso: `alicante jobs cross 2025/34`, o el lote acotado `alicante jobs cross --open --year 2025`.")
			}
			return nil
		},
		RunE: b.runJobsCross,
	}
	cmd.AddCommand(list, show, cross)
}

// jobsLong is the help text of the row: what it answers today and how.
const jobsLong = `Convocatorias de oposición del Ayuntamiento.

  alicante oposiciones [--year AAAA] [--status ESTADO] [--group GRUPO] [--shift TURNO] [--open]
  alicante jobs show AÑO/NCONV [--json] [--jsonl]
  alicante jobs cross AÑO/NCONV [--json] [--jsonl]
  alicante jobs cross [--open] [--year AAAA] [--limit N]   (lote acotado)

El historial de estados de jobs show es lo que este programa ha observado
en sus lecturas, con la fecha de cada observación: no es el historial
oficial de la fuente. El cruce de jobs cross comprueba los edictos del
tablón, el BOE y el DOGV por lo que la ficha ya publica; el BOP no se
consulta, solo se muestran sus enlaces, y cada coincidencia dice cómo casó.`

// runJobsShow answers `jobs show YEAR/NCONV` (OPO-02): identifier in, use
// case out, render to stdout.
func (b *builder) runJobsShow(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.JobQuery{Identifier: args[0]}
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	if q.Offline {
		// The oposiciones source has no persistent cache, so in a fresh CLI
		// process --offline can never serve anything: the honest answer is a
		// usage error that says so, not the misleading source_unavailable
		// network failure.
		return errs.New(errs.TypeUsage, "La lista de convocatorias de oposición no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	defer func() { _ = a.CloseJobStore() }()
	res, err := a.Job(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderJobsShowJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderJobsShowEnvelope(w, res)
	}
	return renderJobsShowText(w, res)
}

// runJobsList runs the body: query flags in, use case out, render to
// stdout.
func (b *builder) runJobsList(c *cobra.Command, _ []string) error {
	q, err := jobsQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Jobs(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderJobsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderJobsEnvelope(w, res)
	}
	return renderJobsText(w, res)
}

// jobsQuery reads the flags of the command into the use-case query.
func jobsQuery(c *cobra.Command) (app.JobsQuery, error) {
	q := app.JobsQuery{}
	var err error
	if q.Year, err = c.Flags().GetInt("year"); err != nil {
		return q, usageFlag(err)
	}
	if q.Status, err = c.Flags().GetString("status"); err != nil {
		return q, usageFlag(err)
	}
	if q.Group, err = c.Flags().GetString("group"); err != nil {
		return q, usageFlag(err)
	}
	if q.Shift, err = c.Flags().GetString("shift"); err != nil {
		return q, usageFlag(err)
	}
	if q.Open, err = c.Flags().GetBool("open"); err != nil {
		return q, usageFlag(err)
	}
	if q.Grep, err = c.Flags().GetString("grep"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return q, usageFlag(err)
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		// The oposiciones source has no persistent cache, so in a fresh CLI
		// process --offline can never serve anything: the honest answer is a
		// usage error that says so, not the misleading source_unavailable
		// network failure.
		return q, errs.New(errs.TypeUsage, "La lista de convocatorias de oposición no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// spanishJobState is the Spanish phrase of each normalized publication
// state, for the readable output.
func spanishJobState(status string) string {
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

// spanishJobShift is the Spanish phrase of each normalized shift, for the
// readable output. The compound shifts keep both parts, as the source
// publishes them.
func spanishJobShift(shift model.JobCallShift) string {
	switch shift {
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
		return string(shift)
	}
}

// spanishJobAccess is the Spanish phrase of each access type, for the
// readable output.
func spanishJobAccess(access model.JobCallAccess) string {
	switch access {
	case model.AccessConcursoOposicion:
		return "concurso-oposición"
	case model.AccessConcurso:
		return "concurso"
	default:
		return "oposición"
	}
}

// jobFichaURL builds the URL of the ficha of a call from its identity
// triple, the link every card of the listing already carries (SPIKE-04 §2).
func jobFichaURL(j model.JobCall) string {
	if j.NConv == nil || j.IDConv == nil {
		return ""
	}
	return fmt.Sprintf("https://w3.alicante.es/rrhh/oposiciones/oposicion.php?anyo=%d&nconv=%s&idconv=%s", j.Year, *j.NConv, *j.IDConv)
}

// jobCount is the count phrase of the header with Spanish agreement: one
// call is «1 convocatoria», zero and more are «N convocatorias».
func jobCount(n int) string {
	if n == 1 {
		return "1 convocatoria"
	}
	return fmt.Sprintf("%d convocatorias", n)
}

// renderJobsText writes the readable output of §5.4/UX-04: a one-line
// header with what it is and how many there are, one block per call, and a
// footer with the source and the freshness.
func renderJobsText(w io.Writer, res app.JobsResult) error {
	if _, err := fmt.Fprintf(w, "Convocatorias de oposición · %s\n\n", jobCount(len(res.Jobs))); err != nil {
		return err
	}
	if len(res.Jobs) == 0 {
		if _, err := fmt.Fprintln(w, "Sin convocatorias con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, j := range res.Jobs {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, j.Title); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Convocatoria %s · Grupo %s · Turno %s\n", j.Base.ID, spanishGroup(j.Group), spanishShift(j.Shift)); err != nil {
			return err
		}
		line := fmt.Sprintf("    %s · %s", spanishSeats(j.Seats), spanishAccess(j.Access))
		if _, err := fmt.Fprintf(w, "%s · Estado: %s\n", line, spanishJobState(j.Status)); err != nil {
			return err
		}
		if url := jobFichaURL(j); url != "" {
			if _, err := fmt.Fprintf(w, "    Ficha: %s\n\n", url); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · w3.alicante.es · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// spanishGroup renders the group of the card, or a dash when the source
// gave none (P-04).
func spanishGroup(group *string) string {
	if group == nil {
		return "-"
	}
	return *group
}

// spanishShift renders the shift of the card, or a dash when the source gave
// none (P-04).
func spanishShift(shift *model.JobCallShift) string {
	if shift == nil {
		return "-"
	}
	return spanishJobShift(*shift)
}

// spanishAccess renders the access of the card, or a dash when the source
// gave none (P-04).
func spanishAccess(access *model.JobCallAccess) string {
	if access == nil {
		return "-"
	}
	return spanishJobAccess(*access)
}

// spanishSeats renders the seats of the card: one plaza in singular, N
// plazas in plural; a dash when the source gave none (P-04).
func spanishSeats(seats *int) string {
	if seats == nil {
		return "plazas: -"
	}
	if *seats == 1 {
		return "1 plaza"
	}
	return fmt.Sprintf("%d plazas", *seats)
}

// marshalJobCall encodes one call without HTML escaping, so URLs and titles
// with «&» stay readable in the JSON contract.
func marshalJobCall(j model.JobCall) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(j); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderJobsEnvelope writes the §6.1 response: one envelope with the
// normalized calls and the meta block.
func renderJobsEnvelope(w io.Writer, res app.JobsResult) error {
	items := make([]json.RawMessage, 0, len(res.Jobs))
	for _, j := range res.Jobs {
		b, err := marshalJobCall(j)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderJobsJSONL writes one envelope per line (CORE-01): every line
// carries one call and the meta of the batch.
func renderJobsJSONL(w io.Writer, res app.JobsResult) error {
	for _, j := range res.Jobs {
		b, err := marshalJobCall(j)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// ---- `jobs show` (OPO-02) ----

// jobShowPayload is the data item of the `jobs show` answer: the ficha of
// the convocatoria with its documents, and the history of states this
// program observed. history_observed says whether earlier observations
// exist; when it is false the history carries only the state of the current
// reading, and neither the JSON nor the text presents the history as a
// record published by the Ayuntamiento (S5).
type jobShowPayload struct {
	Job             model.JobCall        `json:"job"`
	History         []app.JobObservation `json:"history"`
	HistoryObserved bool                 `json:"history_observed"`
}

// jobCountDocuments is the count phrase of the documents header with Spanish
// agreement.
func jobCountDocuments(n int) string {
	if n == 1 {
		return "1 documento"
	}
	return fmt.Sprintf("%d documentos", n)
}

// renderJobsShowText writes the readable answer: the identity and state of
// the ficha, its documents, and the observed history with the date of each
// observation, always labelled as what this program saw, never as a
// published record (S5).
func renderJobsShowText(w io.Writer, res app.JobResult) error {
	j := res.Job
	if _, err := fmt.Fprintf(w, "Convocatoria %s · %s\n\n", j.Base.ID, j.Title); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "    Convocatoria %s · Grupo %s · Turno %s\n", j.Base.ID, spanishGroup(j.Group), spanishShift(j.Shift)); err != nil {
		return err
	}
	line := fmt.Sprintf("    %s · %s", spanishSeats(j.Seats), spanishAccess(j.Access))
	if _, err := fmt.Fprintf(w, "%s · Estado: %s\n", line, spanishJobState(j.Status)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "    Ficha: %s\n\n", j.Base.SourceURL); err != nil {
		return err
	}
	if len(j.Documents) == 0 {
		if _, err := fmt.Fprintln(w, "Documentos: la ficha no enlaza ninguno."); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(w, "Documentos de la ficha · %s\n", jobCountDocuments(len(j.Documents))); err != nil {
			return err
		}
		for i, doc := range j.Documents {
			if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, doc.Title); err != nil {
				return err
			}
			url := ""
			if doc.URL != nil {
				url = *doc.URL
			}
			if _, err := fmt.Fprintf(w, "    %s\n", url); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintln(w, ""); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "Historial de estados observado por este programa · el más antiguo primero:"); err != nil {
		return err
	}
	for _, o := range res.History {
		if _, err := fmt.Fprintf(w, "  - %s · observado el %s\n", spanishJobState(o.Status), spanishDate(o.ObservedAt)); err != nil {
			return err
		}
	}
	if !res.Observed {
		if _, err := fmt.Fprintln(w, "  Sin observaciones anteriores: esta lectura es la primera que este programa guarda."); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "  El historial es lo que este programa ha visto en sus lecturas, con la fecha de cada observación; no es un dato publicado por el Ayuntamiento."); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · w3.alicante.es · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	return nil
}

// marshalJobShow encodes the answer without HTML escaping, so URLs and
// titles with «&» stay readable in the JSON contract.
func marshalJobShow(res app.JobResult) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(jobShowPayload{
		Job:             res.Job,
		History:         res.History,
		HistoryObserved: res.Observed,
	}); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderJobsShowEnvelope writes the §6.1 response: one envelope with the
// ficha answer and the meta block.
func renderJobsShowEnvelope(w io.Writer, res app.JobResult) error {
	body, err := marshalJobShow(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderJobsShowJSONL writes one envelope per line (CORE-01): the single
// answer is one line with its meta.
func renderJobsShowJSONL(w io.Writer, res app.JobResult) error {
	body, err := marshalJobShow(res)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// ---- `jobs cross` (OPO-04) ----

// runJobsCross answers `jobs cross YEAR/NCONV` and the bounded batch of S7
// (`jobs cross --open --year AAAA [--limit N]`): identifier in, use case
// out, render to stdout. The batch mode has no identifier, and an
// identifier together with the batch filters is a usage error (S10).
func (b *builder) runJobsCross(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.JobCrossQuery{}
	if len(args) == 1 {
		q.Identifier = args[0]
	}
	var err error
	if q.Year, err = c.Flags().GetInt("year"); err != nil {
		return usageFlag(err)
	}
	if q.Open, err = c.Flags().GetBool("open"); err != nil {
		return usageFlag(err)
	}
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return usageFlag(err)
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	if q.Offline {
		// The oposiciones source has no persistent cache, so in a fresh CLI
		// process --offline can never serve anything: the honest answer is
		// a usage error that says so, the same rule `jobs show` applies.
		return errs.New(errs.TypeUsage, "La lista de convocatorias de oposición no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	a := newApp(b.version)
	res, err := a.JobCross(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderJobsCrossJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderJobsCrossEnvelope(w, res)
	}
	return renderJobsCrossText(w, res)
}

// crossCount is the count phrase of the batch header with Spanish
// agreement.
func crossCount(n int) string {
	if n == 1 {
		return "1 convocatoria"
	}
	return fmt.Sprintf("%d convocatorias", n)
}

// crossMatchCount is the count phrase of a checked source with Spanish
// agreement.
func crossMatchCount(n int) string {
	if n == 1 {
		return "1 coincidencia"
	}
	return fmt.Sprintf("%d coincidencias", n)
}

// crossSourceLabel is the readable label of each source of the cross.
func crossSourceLabel(source string) string {
	switch source {
	case "EXT-BOE":
		return "BOE"
	case "EXT-DOGV":
		return "DOGV"
	}
	return "Edictos"
}

// crossLinkLabel is the readable label of each bulletin reference.
func crossLinkLabel(bulletin string) string {
	switch bulletin {
	case "bop":
		return "BOP"
	case "boe":
		return "BOE"
	}
	return "DOGV"
}

// crossMatchedBy is the Spanish phrase of each match kind (S2).
func crossMatchedBy(matchedBy string) string {
	if matchedBy == "identificador" {
		return "identificador"
	}
	return "título"
}

// renderJobsCrossItem writes the cross of one call: its identity, the
// bulletin references its ficha publishes with their URL, and one line per
// checked source, with the how of every match (S2) and the honest note of
// every part that could not be checked (S6).
func renderJobsCrossItem(w io.Writer, item app.JobCrossItem, index int) error {
	if index == 0 {
		if _, err := fmt.Fprintf(w, "    Convocatoria %d/%s · Estado: %s\n", item.Year, item.NConv, spanishJobState(item.Status)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Ficha: %s\n\n", item.FichaURL); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(w, "%2d  %d/%s · %s · %s\n", index, item.Year, item.NConv, item.Title, spanishJobState(item.Status)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Ficha: %s\n", item.FichaURL); err != nil {
			return err
		}
	}
	if item.Err != nil {
		if _, err := fmt.Fprintf(w, "    Sin ficha: %s\n\n", *item.Err); err != nil {
			return err
		}
		return nil
	}
	if len(item.Links) == 0 {
		if _, err := fmt.Fprint(w, "    Enlaces a boletines: la ficha no publica ninguno (el BOP no se consulta)\n\n"); err != nil {
			return err
		}
	} else {
		// One link per line: a ficha can publish four bulletins and their
		// references, and a single line runs past any terminal (UX-04).
		if _, err := fmt.Fprint(w, "    Enlaces a boletines que la ficha ya publica (el BOP no se consulta):\n"); err != nil {
			return err
		}
		for _, l := range item.Links {
			line := crossLinkLabel(l.Bulletin) + " · " + l.Reference
			if l.Date != nil {
				line += " · " + spanishDate(l.Date.Time())
			}
			if _, err := fmt.Fprintf(w, "      - %s\n", line); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprint(w, "\n"); err != nil {
			return err
		}
	}
	for _, c := range item.Checks {
		if !c.Checked {
			if _, err := fmt.Fprintf(w, "  %s · %s\n", crossSourceLabel(c.Source), *c.Note); err != nil {
				return err
			}
			continue
		}
		if len(c.Matches) == 0 {
			if _, err := fmt.Fprintf(w, "  %s · sin coincidencia\n", crossSourceLabel(c.Source)); err != nil {
				return err
			}
			if c.Note != nil {
				if _, err := fmt.Fprintf(w, "     %s\n", *c.Note); err != nil {
					return err
				}
			}
			continue
		}
		if _, err := fmt.Fprintf(w, "  %s · %s\n", crossSourceLabel(c.Source), crossMatchCount(len(c.Matches))); err != nil {
			return err
		}
		for _, m := range c.Matches {
			if _, err := fmt.Fprintf(w, "     %s\n", m.Title); err != nil {
				return err
			}
			if m.PublishedAt != nil {
				if _, err := fmt.Fprintf(w, "     %s · %s\n", *m.PublishedAt, m.ID); err != nil {
					return err
				}
			} else {
				if _, err := fmt.Fprintf(w, "     %s\n", m.ID); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(w, "     casó por %s: %s\n", crossMatchedBy(m.MatchedBy), m.Detail); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "     %s\n\n", m.URL); err != nil {
				return err
			}
		}
	}
	return nil
}

// renderJobsCrossText writes the readable answer of §5.4/UX-04: a header
// with the call or the batch, one block per call, and a footer with the
// source and the freshness.
func renderJobsCrossText(w io.Writer, res app.JobCrossResult) error {
	if len(res.Items) == 1 {
		item := res.Items[0]
		if _, err := fmt.Fprintf(w, "Cruce de la convocatoria %d/%s · %s\n\n", item.Year, item.NConv, item.Title); err != nil {
			return err
		}
		if err := renderJobsCrossItem(w, item, 0); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(w, "Cruce de convocatorias · %s\n\n", crossCount(len(res.Items))); err != nil {
			return err
		}
		if len(res.Items) == 0 {
			if _, err := fmt.Fprintln(w, "Sin convocatorias con los filtros indicados."); err != nil {
				return err
			}
		}
		for i, item := range res.Items {
			if err := renderJobsCrossItem(w, item, i+1); err != nil {
				return err
			}
		}
	}
	if res.Meta.Notice != nil {
		if _, err := fmt.Fprintf(w, "Nota: %s\n", *res.Meta.Notice); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · w3.alicante.es · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// marshalJobsCrossItem encodes one item of the cross without HTML escaping,
// so URLs and titles with «&» stay readable in the JSON contract.
func marshalJobsCrossItem(item app.JobCrossItem) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderJobsCrossEnvelope writes the §6.1 response: one envelope with the
// cross of every call and the meta block.
func renderJobsCrossEnvelope(w io.Writer, res app.JobCrossResult) error {
	items := make([]json.RawMessage, 0, len(res.Items))
	for _, item := range res.Items {
		b, err := marshalJobsCrossItem(item)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderJobsCrossJSONL writes one envelope per line (CORE-01): every line
// carries the cross of one call and the meta of the batch.
func renderJobsCrossJSONL(w io.Writer, res app.JobCrossResult) error {
	for _, item := range res.Items {
		b, err := marshalJobsCrossItem(item)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
