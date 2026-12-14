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

// This file holds the body of the `housing` row (alias `vivienda`,
// VIV-01): the municipal rental programmes (`housing programs`) and the
// cited requirements of one programme (`housing requirements PROGRAMA`).
// The row answers bare with the list of its subcommands and on its two
// hidden subcommands (the index presents the row and the help names the
// forms, P-14, like the ones of `bus` and `places`). It reads its flags,
// asks the use-case layer of internal/app (never the source packages,
// AGENTS §5.1) and renders the result: readable lines by default, the
// §6.1 envelope with --json, one envelope per line with --jsonl. The
// requirements are cited, never summarized, and the row never decides who
// qualifies: that is the Patronato's decision (ARRANQUE §5.1, S2–S4).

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
	cmd.AddCommand(programs, requirements)
}

// housingLong is the help text of the row: what it answers, what it never
// does and where the requirements live.
const housingLong = `Los programas municipales de arrendamiento del Patronato de la Vivienda.

  alicante housing programs [--limit N] [--refresh] [--offline] [--json] [--jsonl]
  alicante housing requirements PROGRAMA [--refresh] [--offline] [--json] [--jsonl]
  alicante vivienda programas            (atajo en español)
  alicante vivienda requisitos PROGRAMA  (atajo en español)

programs lista los programas publicados con sus requisitos verbatim, citados
al apartado de la página que los publica, y cómo apuntarse (handoff).
requirements PROGRAMA responde los requisitos de un programa cláusula
por cláusula: los apartados de la página y las cláusulas de las bases
generales del censo (un PDF de 70 páginas con capa de texto; se lee con
el motor disponible — el propio o pdftotext si está instalado — y, si
esta máquina no puede leerlo, la respuesta sirve los requisitos de la
página y lo dice en el aviso, con el enlace al PDF), cada requisito con
su cita.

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
		return errs.Newf(errs.TypeUsage, "Subcomando desconocido: «housing %s». Los subcomandos de housing son: programs y requirements PROGRAMA.", args[0])
	}
	return errs.New(errs.TypeUsage, "Elige un subcomando: `housing programs` o `housing requirements PROGRAMA`. Ejecuta `alicante housing programs` para ver los programas publicados.")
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
