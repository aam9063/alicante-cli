package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `housing` row (alias `vivienda`):
// the municipal rental programmes (`housing programs`), the cited
// requirements of one programme (`housing requirements PROGRAMA`), the
// five trámite procedures of the censo de demandantes (`housing census`,
// VIV-02, with the renewal reminder), the crossed convocatorias of
// housing aid (`housing calls`, VIV-04: BDNS, the municipal Bono call and
// the DOGV) and the curated list of promotions with the evidence of every
// state (`housing promotions`, VIV-03). The row answers bare with the
// list of its subcommands and on
// its hidden subcommands (the index presents the row and the help names
// the forms, P-14, like the ones of `bus` and `places`). It reads its
// flags, asks the use-case layer of internal/app (never the source
// packages, AGENTS §5.1) and renders the result: readable lines by
// default, the §6.1 envelope with --json, one envelope per line with
// --jsonl. The requirements are cited, never summarized, and the row
// never decides who qualifies: that is the órgano's decision (ARRANQUE
// §5.1, S2–S4). The date the person passes for the renewal reminder
// (--inscription-date) is used for the arithmetic of that one answer and
// never stored.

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
	calls := &cobra.Command{
		Use:     "calls",
		Aliases: []string{"convocatorias"},
		Short:   "Convocatorias de vivienda publicadas, cruzadas con BDNS y el DOGV",
		Hidden:  true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) > 0 {
				return errs.New(errs.TypeUsage, "El listado de convocatorias no lleva argumentos: usa --open para quedarte con las abiertas.")
			}
			return nil
		},
		RunE: b.runHousingCalls,
	}
	calls.Flags().Bool("open", false, "solo las convocatorias cuyo plazo publicado cubre hoy (aritmética sobre las fechas publicadas, no una decisión)")
	promotions := &cobra.Command{
		Use:     "promotions",
		Aliases: []string{"promociones"},
		Short:   "Promociones públicas y protegidas, cada estado con su fecha y su evidencia",
		Hidden:  true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) > 0 {
				return errs.New(errs.TypeUsage, "El listado de promociones no lleva argumentos: usa --status, --neighbourhood o --regime para filtrar.")
			}
			return nil
		},
		RunE: b.runHousingPromotions,
	}
	promotions.Flags().String("status", "", "filtra por el estado publicado: entregada, en_obras, licitacion... (encaje literal, sin acentos ni mayúsculas)")
	promotions.Flags().String("neighbourhood", "", "filtra por el barrio publicado (encaje literal, sin acentos ni mayúsculas)")
	promotions.Flags().String("regime", "", "filtra por el régimen publicado: alquiler_social, alquiler_asequible... (encaje literal, sin acentos ni mayúsculas)")
	cmd.AddCommand(programs, requirements, census, calls, promotions)
}

// housingLong is the help text of the row: what it answers, what it never
// does and where the requirements live.
const housingLong = `Los programas municipales de arrendamiento del Patronato de la Vivienda.

  alicante housing programs [--limit N] [--refresh] [--offline] [--json] [--jsonl]
  alicante housing requirements PROGRAMA [--refresh] [--offline] [--json] [--jsonl]
  alicante housing census [--inscription-date AAAA-MM-DD] [--refresh] [--offline] [--json] [--jsonl]
  alicante housing calls [--open] [--refresh] [--offline] [--json] [--jsonl]
  alicante housing promotions [--status ESTADO] [--neighbourhood BARRIO] [--regime REGIMEN] [--json] [--jsonl]
  alicante vivienda programas            (atajo en español)
  alicante vivienda requisitos PROGRAMA  (atajo en español)
  alicante vivienda censo                (atajo en español)
  alicante vivienda convocatorias        (atajo en español)
  alicante vivienda promociones          (atajo en español)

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
observaciones, documentación y modelos), el enlace directo del
tramitador que publica cada ficha (handoff.url: la persona se identifica
con certificado o Cl@ve y sigue por su cuenta; el comando no llama al
tramitador, no rellena la solicitud y no presenta nada) y el
recordatorio de renovación: la regla publicada de dos años y, si pasas
--inscription-date AAAA-MM-DD, la fecha en que ese periodo termina. La
fecha solo se usa para esa aritmética y nunca se guarda.

calls responde las convocatorias de vivienda que el Ayuntamiento publica,
cruzando tres fuentes: BDNS (las convocatorias del Ayuntamiento,
acotadas por el título publicado), la convocatoria municipal del Bono
Alquiler Joven (su noticia, con la cuantía, las condiciones y el plazo;
y sus bases PDF con los puntos que cita el motor disponible — si esta
máquina no puede leerlas, la respuesta lleva lo que la noticia publica y
lo dice en el aviso) y el DOGV (los anuncios del Ayuntamiento del número
del día, acotados por el mismo título publicado). Con --open te quedas
con las convocatorias cuyo plazo publicado cubre hoy: el estado
abierto o cerrado es aritmética sobre las fechas publicadas y la fecha
de hoy, no una decisión, y una convocatoria sin plazo publicado no
calcula estado ni se asume abierta.

promotions responde la lista curada y versionada en el repositorio de
las promociones de vivienda pública y protegida: el portal no publica
una ficha por promoción ni un campo de estado, así que cada estado se
sostiene en la noticia capturada que lo dice, con su URL y su fecha
(status_date). Los filtros --status, --neighbourhood y --regime son
literales: encajan, sin acentos ni mayúsculas, sobre lo que la
evidencia publica; un estado o régimen que no es uno de los publicados
se responde con un error de uso que los nombra.

Este comando nunca decide si alguien cumple o tiene derecho a una
vivienda: la elegibilidad la decide el órgano que convoca — el Patronato
o la Generalitat —, y el aviso de la respuesta lo dice. Tampoco pide ni
guarda ingresos, unidad de convivencia ni situación de la persona. Lo
que la fuente no publica va al aviso, nunca se inventa.`

// runHousingRoot answers the bare `housing` row: without a subcommand the
// body refuses with the list; an unknown one names itself (§5.2, exit 2).
func (b *builder) runHousingRoot(c *cobra.Command, args []string) error {
	if len(args) > 0 {
		return errs.Newf(errs.TypeUsage, "Subcomando desconocido: «housing %s». Los subcomandos de housing son: programs, requirements PROGRAMA, census, calls y promotions.", args[0])
	}
	return errs.New(errs.TypeUsage, "Elige un subcomando: `housing programs`, `housing requirements PROGRAMA`, `housing census`, `housing calls` o `housing promotions`. Ejecuta `alicante housing programs` para ver los programas publicados.")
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
		if step.Handoff.URL != "" {
			if _, err := fmt.Fprintf(w, "     Enlace al tramitador: %s\n", step.Handoff.URL); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "       %s\n", app.HousingCensusLinkInstruction); err != nil {
				return err
			}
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

// runHousingCalls runs the crossed convocatorias listing: query flags in,
// use case out, render to stdout.
func (b *builder) runHousingCalls(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := housingCallsQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.HousingCalls(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderHousingCallsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderHousingCallsEnvelope(w, res)
	}
	return renderHousingCallsText(w, res)
}

// housingCallsQuery reads the flags of the crossed listing. The common
// flags that cannot change a published-listing answer (--grep, --since,
// --until, --limit) are refused instead of silently ignored.
func housingCallsQuery(c *cobra.Command) (app.HousingCallsQuery, error) {
	var q app.HousingCallsQuery
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Open, err = c.Flags().GetBool("open"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"grep", "since", "until", "limit"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en las convocatorias de vivienda: el cruce sirve las convocatorias publicadas completas, no un filtro de texto sobre ellas.", name)
		}
	}
	return q, nil
}

// housingCallState renders the computed state of one call, always as what
// it is: arithmetic over the published dates, not a decision (L4). A call
// whose source publishes no deadline shows exactly that.
func housingCallState(call app.HousingCall) string {
	if call.Open == nil {
		return "sin plazo publicado — no calcula estado y no se asume abierta"
	}
	if *call.Open {
		return "abierta (aritmética sobre las fechas publicadas, no una decisión)"
	}
	return "cerrada (aritmética sobre las fechas publicadas, no una decisión)"
}

// housingCallWindow renders the published window of one call; a call
// whose source publishes no window shows the Bono's deadline sentence or
// exactly that the source publishes none (P-04).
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
// line the news publishes for the Bono, the published presupuesto for
// BDNS, or nothing the source does not publish.
func housingCallAmount(call app.HousingCall) string {
	if call.Amount != nil {
		return *call.Amount
	}
	if call.Budget != nil {
		return strconv.FormatFloat(*call.Budget, 'f', -1, 64)
	}
	return ""
}

// housingCallsCount is the count phrase of the header with Spanish
// agreement: one convocatoria, zero and more are N convocatorias.
func housingCallsCount(n int) string {
	if n == 1 {
		return "1 convocatoria"
	}
	return fmt.Sprintf("%d convocatorias", n)
}

// renderHousingCallsText writes the readable crossing: header with the
// count, one block per call with its published data and its evidence, and
// the footer with the sources it crossed, the freshness and the notice
// (P-05).
func renderHousingCallsText(w io.Writer, res app.HousingCallsResult) error {
	if _, err := fmt.Fprintf(w, "Convocatorias de vivienda · %s\n\n", housingCallsCount(len(res.Calls))); err != nil {
		return err
	}
	if len(res.Calls) == 0 {
		if _, err := fmt.Fprintln(w, "Sin convocatorias de vivienda que servir."); err != nil {
			return err
		}
	}
	for i, call := range res.Calls {
		if _, err := fmt.Fprintf(w, "%2d  [%s] %s\n\n", i+1, call.Kind, oneLine(call.Title)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "     Órgano: %s · Estado: %s\n", oneLine(call.Organ), housingCallState(call)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "     Plazo publicado: %s\n", housingCallWindow(call)); err != nil {
			return err
		}
		if amount := housingCallAmount(call); amount != "" {
			if _, err := fmt.Fprintf(w, "     Cuantía: %s\n", oneLine(amount)); err != nil {
				return err
			}
		}
		if len(call.Conditions) > 0 {
			if err := renderHousingCensusLines(w, "     Condiciones:", call.Conditions); err != nil {
				return err
			}
		}
		if len(call.Channels) > 0 {
			if _, err := fmt.Fprintln(w, "     Canales:"); err != nil {
				return err
			}
			for _, channel := range call.Channels {
				if _, err := fmt.Fprintf(w, "       - %s: %s\n", channel.Label, channel.URL); err != nil {
					return err
				}
			}
		}
		if call.Bases != nil {
			if _, err := fmt.Fprintf(w, "     Bases: %s — motor %s, %d páginas, %s citados\n", call.Bases.URL, call.Bases.Engine, call.Bases.Pages, housingCallSectionList(call.Bases.Sections)); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "     Evidencia: %s — %s\n", housingCallStatusDate(call), call.Evidence[0].URL); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "     Fuente: %s · %s\n\n", call.Source, call.SourceURL); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuentes: %s · %s\n", housingCallSources(res.Calls), freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// housingCallStatusDate renders the status date of one call and the kind
// of evidence that carries it.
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

// housingCallSectionList renders the numbers and headings of the cited
// bases points, for the one-line bases clause of the render.
func housingCallSectionList(sections []app.HousingCallSection) string {
	names := make([]string, 0, len(sections))
	for _, s := range sections {
		names = append(names, s.Number+". "+s.Heading)
	}
	return strings.Join(names, " · ")
}

// housingCallSources renders the sources the crossing read, in kind order,
// for the footer.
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

// marshalHousingCall encodes one call without HTML escaping, so titles and
// URLs with «&» stay readable in the JSON contract.
func marshalHousingCall(call app.HousingCall) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(call); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderHousingCallsEnvelope writes the §6.1 response of the crossing: one
// data item per call.
func renderHousingCallsEnvelope(w io.Writer, res app.HousingCallsResult) error {
	calls := make([]json.RawMessage, 0, len(res.Calls))
	for _, call := range res.Calls {
		body, err := marshalHousingCall(call)
		if err != nil {
			return err
		}
		calls = append(calls, body)
	}
	return output.JSON(w, output.Envelope{Data: calls, Meta: res.Meta})
}

// renderHousingCallsJSONL writes one envelope per call (CORE-01).
func renderHousingCallsJSONL(w io.Writer, res app.HousingCallsResult) error {
	for _, call := range res.Calls {
		body, err := marshalHousingCall(call)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// runHousingPromotions runs the curated promotions listing: query flags
// in, use case out, render to stdout. The list is repository data, so
// the row needs no source: it answers whatever the flags say.
func (b *builder) runHousingPromotions(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := housingPromotionsQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.HousingPromotions(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderHousingPromotionsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderHousingPromotionsEnvelope(w, res)
	}
	return renderHousingPromotionsText(w, res)
}

// housingPromotionsQuery reads the flags of the curated listing. The
// common flags that cannot change a curated-listing answer (--grep,
// --since, --until, --limit) and the no-op transport flags (--refresh,
// --offline: the list is repository data, not a fetch — JD-A-008) are
// refused instead of silently ignored.
func housingPromotionsQuery(c *cobra.Command) (app.HousingPromotionsQuery, error) {
	var q app.HousingPromotionsQuery
	var err error
	if q.Status, err = c.Flags().GetString("status"); err != nil {
		return q, usageFlag(err)
	}
	if q.Neighbourhood, err = c.Flags().GetString("neighbourhood"); err != nil {
		return q, usageFlag(err)
	}
	if q.Regime, err = c.Flags().GetString("regime"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"refresh", "offline"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en el listado de promociones: la lista es curada y versionada en el repositorio — no se vuelve a pedir a la red ni se cachea, se sirve tal cual con sus evidencias capturadas.", name)
		}
	}
	for _, name := range []string{"grep", "since", "until", "limit"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en el listado de promociones: la lista es curada y sus filtros propios son --status, --neighbourhood y --regime.", name)
		}
	}
	return q, nil
}

// renderHousingPromotionsText writes the readable listing: header with
// the count, one block per promotion with its published state, its
// status date and its evidences in publication order — the last one is
// the evidence of the state served, the earlier ones are history and
// the render says so (JD-A-001) — each with its two published dates:
// both, said which is which (meta = article:published_time, texto = the
// dateline inside the text), when they differ, and one when they
// coincide (JD-A-002). The footer carries the source, the freshness and
// the notice (P-05).
func renderHousingPromotionsText(w io.Writer, res app.HousingPromotionsResult) error {
	if _, err := fmt.Fprintf(w, "Promociones de vivienda pública y protegida · %s\n\n", housingPromotionsCount(len(res.Promotions))); err != nil {
		return err
	}
	if len(res.Promotions) == 0 {
		if _, err := fmt.Fprintln(w, "Sin promociones que servir con esos filtros: la lista curada no lleva ninguna que encaje."); err != nil {
			return err
		}
	}
	for i, p := range res.Promotions {
		if _, err := fmt.Fprintf(w, "%2d  %s — %s\n\n", i+1, p.Name, p.Neighbourhood); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "     Régimen: %s · Estado: %s · Fecha del estado: %s\n", p.Regime, p.Status, p.StatusDate); err != nil {
			return err
		}
		for j, ev := range p.Evidence {
			if _, err := fmt.Fprintf(w, "     Evidencia (%s, %s): %s\n", ev.Kind, housingPromotionDates(ev), ev.URL); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "       «%s»\n", ev.Sentence); err != nil {
				return err
			}
			if j < len(p.Evidence)-1 {
				if _, err := fmt.Fprintln(w, "       — evidencia anterior: el estado servido es el de la última evidencia"); err != nil {
					return err
				}
			}
		}
		if _, err := fmt.Fprint(w, "\n"); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Source, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// housingPromotionDates renders the two published dates of one evidence:
// when the machine date (article:published_time) and the dateline the
// text writes differ, both travel and the render says which is which;
// when they coincide, one (JD-A-002).
func housingPromotionDates(ev app.HousingPromotionEvidence) string {
	if ev.Dateline == "" || ev.Dateline == ev.Date {
		return ev.Date
	}
	return "meta " + ev.Date + ", texto " + ev.Dateline
}

// housingPromotionsCount is the count phrase of the header with Spanish
// agreement: una promoción, cero y más son N promociones.
func housingPromotionsCount(n int) string {
	if n == 1 {
		return "1 promoción"
	}
	return fmt.Sprintf("%d promociones", n)
}

// marshalHousingPromotion encodes one promotion without HTML escaping,
// so names and URLs with «&» stay readable in the JSON contract.
func marshalHousingPromotion(p app.HousingPromotion) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderHousingPromotionsEnvelope writes the §6.1 response of the
// listing: one data item per promotion.
func renderHousingPromotionsEnvelope(w io.Writer, res app.HousingPromotionsResult) error {
	items := make([]json.RawMessage, 0, len(res.Promotions))
	for _, p := range res.Promotions {
		body, err := marshalHousingPromotion(p)
		if err != nil {
			return err
		}
		items = append(items, body)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderHousingPromotionsJSONL writes one envelope per promotion
// (CORE-01).
func renderHousingPromotionsJSONL(w io.Writer, res app.HousingPromotionsResult) error {
	for _, p := range res.Promotions {
		body, err := marshalHousingPromotion(p)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
