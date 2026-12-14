package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `housing` row (alias `vivienda`):
// the municipal rental programmes (`housing programs`), the cited
// requirements of one programme (`housing requirements PROGRAMA`) and
// the five trámite procedures of the censo de demandantes (`housing
// census`, VIV-02, with the renewal reminder). The row answers bare with
// the list of its subcommands and on its hidden subcommands (the index
// presents the row and the help names the forms, P-14, like the ones of
// `bus` and `places`). It reads its flags, asks the use-case layer of
// internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable lines by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl. The requirements are cited, never
// summarized, and the row never decides who qualifies: that is the
// Patronato's decision (ARRANQUE §5.1, S2–S4). The date the person
// passes for the renewal reminder (--inscription-date) is used for the
// arithmetic of that one answer and never stored.

// registerHousingBody attaches the real body of the `housing` row: the
// family root refuses to answer without a subcommand, and the two
// subcommands carry the bodies.
func registerHousingBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = housingLong
	cmd.RunE = b.runHousingRoot
	programs := &cobra.Command{
		Use:     "programs",
		Aliases: []string{"programas"},
		Short:   "Programas municipales de arrendamiento con requisitos citados y cómo apuntarse",
		Hidden:  true,
		RunE:    b.runHousingPrograms,
	}
	requirements := &cobra.Command{
		Use:     "requirements PROGRAMA",
		Aliases: []string{"requisitos"},
		Short:   "Requisitos de un programa, cláusula por cláusula de sus bases",
		Hidden:  true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.New(errs.TypeUsage, "Indica el programa: `alicante housing requirements <PROGRAMA>`. Los programas publicados salen en `alicante housing programs`.")
			}
			return nil
		},
		RunE: b.runHousingRequirements,
	}
	census := &cobra.Command{
		Use:     "census",
		Aliases: []string{"censo"},
		Short:   "Los cinco trámites del censo de demandantes, con el recordatorio de renovación",
		Hidden:  true,
		RunE:    b.runHousingCensus,
	}
	census.Flags().String("inscription-date", "", "fecha de alta en el censo (AAAA-MM-DD) para el recordatorio de renovación; solo se usa para la aritmética de la regla publicada y nunca se guarda")
	cmd.AddCommand(programs, requirements, census)
}

// housingLong is the help text of the row: what it answers, what it never
// does and where the requirements live.
const housingLong = `Los programas municipales de arrendamiento del Patronato de la Vivienda.

  alicante housing programs [--limit N] [--refresh] [--offline] [--json] [--jsonl]
  alicante housing requirements PROGRAMA [--refresh] [--offline] [--json] [--jsonl]
  alicante housing census [--inscription-date AAAA-MM-DD] [--refresh] [--offline] [--json] [--jsonl]
  alicante vivienda programas            (atajo en español)
  alicante vivienda requisitos PROGRAMA  (atajo en español)
  alicante vivienda censo                (atajo en español)

programs lista los programas publicados con sus requisitos verbatim, citados
al apartado de la página que los publica, y cómo apuntarse (handoff).
requirements PROGRAMA responde los requisitos de un programa cláusula
por cláusula: los apartados de la página y las cláusulas de las bases
generales del censo (un PDF de 70 páginas con capa de texto; se lee con
el motor disponible — el propio o pdftotext si está instalado — y, si
esta máquina no puede leerlo, la respuesta sirve los requisitos de la
página y lo dice en el aviso, con el enlace al PDF), cada requisito con
su cita.

census responde los cinco trámites del censo de demandantes — alta,
renovación, modificación de datos, baja de la persona y baja de toda la
unidad convivencial — con lo que cada ficha publica (objeto,
observaciones, documentación y modelos), cómo se presenta (handoff a los
canales publicados: la identificación y la firma son de la persona y el
tramitador con identificación no se llama ni se enlaza) y el
recordatorio de renovación: la regla publicada de dos años y, si pasas
--inscription-date AAAA-MM-DD, la fecha en que ese periodo termina. La
fecha solo se usa para esa aritmética y nunca se guarda.

Este comando nunca decide si alguien cumple o tiene derecho a una
vivienda: la elegibilidad la decide el Patronato o la Generalitat, y el
aviso de la respuesta lo dice. Tampoco pide ni guarda ingresos, unidad de
convivencia ni situación de la persona. Lo que la fuente no publica
(viviendas libres, resultados de adjudicación, estado del expediente)
va al aviso, nunca se inventa.`

// runHousingRoot answers the bare `housing` row: without a subcommand the
// body refuses with the list; an unknown one names itself (§5.2, exit 2).
func (b *builder) runHousingRoot(c *cobra.Command, args []string) error {
	if len(args) > 0 {
		return errs.Newf(errs.TypeUsage, "Subcomando desconocido: «housing %s». Los subcomandos de housing son: programs, requirements PROGRAMA y census.", args[0])
	}
	return errs.New(errs.TypeUsage, "Elige un subcomando: `housing programs`, `housing requirements PROGRAMA` o `housing census`. Ejecuta `alicante housing programs` para ver los programas publicados.")
}

// runHousingPrograms runs the listing: query flags in, use case out,
// render to stdout.
func (b *builder) runHousingPrograms(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := housingProgramsQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.HousingPrograms(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderHousingProgramsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderHousingProgramsEnvelope(w, res)
	}
	return renderHousingProgramsText(w, res)
}

// housingProgramsQuery reads the flags of the listing. The common flags
// that cannot change a listing of published programmes (--grep, --since,
// --until) are refused instead of silently ignored.
func housingProgramsQuery(c *cobra.Command) (app.HousingProgramsQuery, error) {
	var q app.HousingProgramsQuery
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit < 0 {
		return q, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	for _, name := range []string{"grep", "since", "until"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en el listado de programas: la fuente publica los programas completos, no un filtro sobre ellos.", name)
		}
	}
	return q, nil
}

// runHousingRequirements runs the cited answer of one programme: query
// flags in, use case out, render to stdout.
func (b *builder) runHousingRequirements(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := housingRequirementsQuery(c)
	if err != nil {
		return err
	}
	q.Programme = args[0]
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.HousingRequirements(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderHousingRequirementsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderHousingRequirementsEnvelope(w, res)
	}
	return renderHousingRequirementsText(w, res)
}

// housingRequirementsQuery reads the flags of the cited answer. The
// common flags that cannot change a single-programme answer (--grep,
// --since, --until, --limit) are refused instead of silently ignored.
func housingRequirementsQuery(c *cobra.Command) (app.HousingRequirementsQuery, error) {
	var q app.HousingRequirementsQuery
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"grep", "since", "until", "limit"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en los requisitos de un programa: la respuesta es la de ese programa, con sus citas completas.", name)
		}
	}
	return q, nil
}

// runHousingCensus runs the five census procedures: query flags in, use
// case out, render to stdout.
func (b *builder) runHousingCensus(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := housingCensusQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.HousingCensus(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderHousingCensusJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderHousingCensusEnvelope(w, res)
	}
	return renderHousingCensusText(w, res)
}

// housingCensusQuery reads the flags of the census answer. The common
// flags that cannot change a published-procedures answer (--grep,
// --since, --until, --limit) are refused instead of silently ignored.
func housingCensusQuery(c *cobra.Command) (app.HousingCensusQuery, error) {
	var q app.HousingCensusQuery
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.InscriptionDate, err = c.Flags().GetString("inscription-date"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"grep", "since", "until", "limit"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en el censo: la respuesta lleva los cinco trámites completos, no un filtro sobre ellos.", name)
		}
	}
	return q, nil
}

// renderHousingProgramsText writes the readable listing: header with the
// count, one block per programme with its cited requirements and its
// published handoff, and the footer with the source, the freshness and
// the notice (P-05).
func renderHousingProgramsText(w io.Writer, res app.HousingProgramsResult) error {
	if _, err := fmt.Fprintf(w, "Programas municipales de arrendamiento · %s\n\n", housingCount(len(res.Programs))); err != nil {
		return err
	}
	if len(res.Programs) == 0 {
		if _, err := fmt.Fprintln(w, "Sin programas que servir."); err != nil {
			return err
		}
	}
	for i, program := range res.Programs {
		if _, err := fmt.Fprintf(w, "%2d  %s\n\n", i+1, program.Name); err != nil {
			return err
		}
		if err := renderHousingGroups(w, program.Requirements, "   "); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "\n   Cómo apuntarse: %s\n", program.HowToRegister.Notice); err != nil {
			return err
		}
		if len(program.HowToRegister.Electronic) > 0 {
			if _, err := fmt.Fprintln(w, "     En línea:"); err != nil {
				return err
			}
			for _, link := range program.HowToRegister.Electronic {
				if _, err := fmt.Fprintf(w, "       - %s: %s\n", link.Label, link.URL); err != nil {
					return err
				}
			}
		}
		if len(program.HowToRegister.InPerson) > 0 {
			if _, err := fmt.Fprintln(w, "     Presencial:"); err != nil {
				return err
			}
			for _, line := range program.HowToRegister.InPerson {
				if _, err := fmt.Fprintf(w, "       - %s\n", line); err != nil {
					return err
				}
			}
		}
		if _, err := fmt.Fprint(w, "\n"); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · Patronato Municipal de la Vivienda · %s\n", res.Meta.Source, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderHousingRequirementsText writes the readable cited answer: the
// programme, every group with its citation and its verbatim lines, and
// the footer with the source, the freshness and the notice (P-05).
func renderHousingRequirementsText(w io.Writer, res app.HousingRequirementsResult) error {
	if _, err := fmt.Fprintf(w, "Requisitos · %s\n\n", res.Answer.Programme); err != nil {
		return err
	}
	if err := renderHousingGroups(w, res.Answer.Requirements, "  "); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · Patronato Municipal de la Vivienda · %s\n", res.Meta.Source, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderHousingGroups writes the cited groups the two renders share: one
// heading line with the citation and the verbatim lines under it.
func renderHousingGroups(w io.Writer, groups []app.HousingRequirementGroup, indent string) error {
	for _, group := range groups {
		if _, err := fmt.Fprintf(w, "%s— %s\n", indent, group.Citation.Citation); err != nil {
			return err
		}
		for _, line := range group.Lines {
			if _, err := fmt.Fprintf(w, "%s    %s\n", indent, line); err != nil {
				return err
			}
		}
	}
	return nil
}

// housingCount is the count phrase of the header with Spanish agreement.
func housingCount(n int) string {
	if n == 1 {
		return "1 programa"
	}
	return fmt.Sprintf("%d programas", n)
}

// marshalHousingProgram encodes one programme without HTML escaping, so
// names, channels and URLs with «&» stay readable in the JSON contract.
func marshalHousingProgram(program app.HousingProgram) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(program); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// marshalHousingRequirements encodes the cited answer without HTML
// escaping.
func marshalHousingRequirements(answer app.HousingRequirementsAnswer) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(answer); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderHousingProgramsEnvelope writes the §6.1 response of the listing.
func renderHousingProgramsEnvelope(w io.Writer, res app.HousingProgramsResult) error {
	programs := make([]json.RawMessage, 0, len(res.Programs))
	for _, program := range res.Programs {
		body, err := marshalHousingProgram(program)
		if err != nil {
			return err
		}
		programs = append(programs, body)
	}
	return output.JSON(w, output.Envelope{Data: programs, Meta: res.Meta})
}

// renderHousingProgramsJSONL writes one envelope per line (CORE-01).
func renderHousingProgramsJSONL(w io.Writer, res app.HousingProgramsResult) error {
	for _, program := range res.Programs {
		body, err := marshalHousingProgram(program)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderHousingRequirementsEnvelope writes the §6.1 envelope of the cited
// answer.
func renderHousingRequirementsEnvelope(w io.Writer, res app.HousingRequirementsResult) error {
	body, err := marshalHousingRequirements(res.Answer)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderHousingRequirementsJSONL writes the cited answer as one line.
func renderHousingRequirementsJSONL(w io.Writer, res app.HousingRequirementsResult) error {
	body, err := marshalHousingRequirements(res.Answer)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderHousingCensusText writes the readable census answer: header with
// the count, one block per procedure with its published lines, its
// models and its handoff, the renewal reminder on the renovación block,
// and the footer with the source, the freshness and the notice (P-05).
func renderHousingCensusText(w io.Writer, res app.HousingCensusResult) error {
	if _, err := fmt.Fprintf(w, "Censo de demandantes de vivienda pública en arrendamiento · %s\n\n", housingCensusCount(len(res.Steps))); err != nil {
		return err
	}
	if len(res.Steps) == 0 {
		if _, err := fmt.Fprintln(w, "Sin trámites que servir."); err != nil {
			return err
		}
	}
	for i, step := range res.Steps {
		if _, err := fmt.Fprintf(w, "%2d  [%s] %s\n\n", i+1, step.Kind, step.Title); err != nil {
			return err
		}
		if err := renderHousingCensusLines(w, "     Objeto:", step.Object); err != nil {
			return err
		}
		if err := renderHousingCensusLines(w, "     Observaciones:", step.Observations); err != nil {
			return err
		}
		if len(step.Documentation) > 0 {
			if err := renderHousingCensusLines(w, "     Documentación:", step.Documentation); err != nil {
				return err
			}
		}
		if len(step.Models) > 0 {
			if _, err := fmt.Fprintln(w, "     Modelos:"); err != nil {
				return err
			}
			for _, model := range step.Models {
				if _, err := fmt.Fprintf(w, "       - %s: %s\n", model.Label, model.URL); err != nil {
					return err
				}
			}
		}
		if step.Bases != nil {
			if _, err := fmt.Fprintf(w, "     Bases: %s — %s\n", step.Bases.Label, step.Bases.URL); err != nil {
				return err
			}
		}
		if step.RenewalReminder != nil {
			if err := renderHousingCensusReminder(w, step.RenewalReminder); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "\n     Cómo se presenta: %s\n", step.Handoff.Notice); err != nil {
			return err
		}
		if len(step.Handoff.Place) > 0 {
			if _, err := fmt.Fprintln(w, "     Lugar de presentación:"); err != nil {
				return err
			}
			for _, line := range step.Handoff.Place {
				if _, err := fmt.Fprintf(w, "       - %s\n", line); err != nil {
					return err
				}
			}
		}
		if _, err := fmt.Fprint(w, "\n"); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · Patronato Municipal de la Vivienda · %s\n", res.Meta.Source, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderHousingCensusLines writes one heading of the step block and its
// published lines, verbatim.
func renderHousingCensusLines(w io.Writer, heading string, lines []string) error {
	if len(lines) == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(w, "%s\n", heading); err != nil {
		return err
	}
	for _, line := range lines {
		if _, err := fmt.Fprintf(w, "       — %s\n", line); err != nil {
			return err
		}
	}
	return nil
}

// renderHousingCensusReminder writes the renewal reminder block: the
// published rule, cited, and the two-year arithmetic when the person
// passed the date they registered.
func renderHousingCensusReminder(w io.Writer, remind *app.HousingCensusReminder) error {
	if _, err := fmt.Fprintf(w, "     Recordatorio de renovación:\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "       Regla publicada: «%s»\n", remind.Rule); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "       — %s (%s)\n", remind.Citation, remind.URL); err != nil {
		return err
	}
	if remind.InscriptionDate != "" && remind.ValidityUntil != "" {
		_, err := fmt.Fprintf(w, "       Si la inscripción es del %s, la vigencia de dos años llega hasta el %s y la renovación debe pedirse dentro de ese periodo. La fecha no se guarda: solo se usó para esta aritmética.\n", remind.InscriptionDate, remind.ValidityUntil)
		if err != nil {
			return err
		}
		// The honest clause when the end had to be adjusted: the
		// anniversary of the alta does not exist in the end year (an alta
		// on 29 February), so the period ends on the last day of that
		// month (JD-A-001).
		if remind.Adjusted {
			if _, err := fmt.Fprintln(w, "       El aniversario de la alta no existe en el año en que los dos años terminan: la vigencia acaba el último día de ese mes."); err != nil {
				return err
			}
		}
		// The honest clause when the date the person passed is after
		// today: the arithmetic is still served — it goes over the
		// published rule — and the person is asked to check the date
		// (JD-A-003).
		if remind.Future {
			_, err := fmt.Fprintln(w, "       La fecha de alta que pasaste es posterior a hoy: la aritmética se sirve igual (va sobre la regla publicada), pero comprueba la fecha.")
			return err
		}
		return nil
	}
	_, err := fmt.Fprintln(w, "       La vigencia dura dos años desde la fecha de alta. Con --inscription-date AAAA-MM-DD el comando calcula hasta cuándo llega la tuya; la fecha no se guarda.")
	return err
}

// housingCensusCount is the count phrase of the header with Spanish
// agreement.
func housingCensusCount(n int) string {
	if n == 1 {
		return "1 trámite"
	}
	return fmt.Sprintf("%d trámites", n)
}

// marshalHousingCensusStep encodes one census step without HTML
// escaping, so labels and URLs with «&» stay readable in the JSON
// contract.
func marshalHousingCensusStep(step app.HousingCensusStep) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(step); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderHousingCensusEnvelope writes the §6.1 response of the census
// answer: one data item per procedure.
func renderHousingCensusEnvelope(w io.Writer, res app.HousingCensusResult) error {
	steps := make([]json.RawMessage, 0, len(res.Steps))
	for _, step := range res.Steps {
		body, err := marshalHousingCensusStep(step)
		if err != nil {
			return err
		}
		steps = append(steps, body)
	}
	return output.JSON(w, output.Envelope{Data: steps, Meta: res.Meta})
}

// renderHousingCensusJSONL writes one envelope per procedure (CORE-01).
func renderHousingCensusJSONL(w io.Writer, res app.HousingCensusResult) error {
	for _, step := range res.Steps {
		body, err := marshalHousingCensusStep(step)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
