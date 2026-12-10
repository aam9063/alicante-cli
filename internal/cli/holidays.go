package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `holidays` row (alias `inhabiles`,
// SEDE-02): the calendar of non-working days of the Sede and the check of
// one date. It reads its flags, asks the use-case layer of internal/app
// (never the source packages, AGENTS §5.1) and renders the result: readable
// lines by default, the §6.1 envelope with --json, one envelope per line
// with --jsonl. A year the calendar does not cover never answers as a
// working day: the honest-range error of the use case says which years the
// calendar covers (T4).

// registerHolidaysBody attaches the real body of the `holidays` row: the
// row-level flag of §5.1 and the RunE that answers. The `check FECHA`
// subcommand is hidden: the index presents the row and its answer, not a
// subcommand tree.
func registerHolidaysBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	// Persistent, so the nested `holidays check` path inherits it, the way
	// the jobs row shares its flags with `jobs list`.
	cmd.PersistentFlags().Int("year", 0, "solo los días inhábiles de este año")
	cmd.RunE = b.runHolidays
	check := &cobra.Command{
		Use:   "check FECHA",
		Short: "Comprueba si una fecha es hábil o inhábil",
		Args: func(c *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.New(errs.TypeUsage, "Indica la fecha a comprobar: `alicante inhabiles check AAAA-MM-DD`.")
			}
			return nil
		},
		Hidden: true,
		RunE:   b.runHolidayCheck,
	}
	cmd.AddCommand(check)
}

// runHolidays runs the list body: query flags in, use case out, render to
// stdout.
func (b *builder) runHolidays(c *cobra.Command, _ []string) error {
	q, err := holidaysQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := app.New(b.version)
	res, err := a.Holidays(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderHolidaysJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderHolidaysEnvelope(w, res)
	}
	return renderHolidaysText(w, res)
}

// runHolidayCheck runs the check body: the date argument in, the verdict
// out.
func (b *builder) runHolidayCheck(c *cobra.Command, args []string) error {
	d, err := model.ParseDate(args[0])
	if err != nil {
		return errs.Newf(errs.TypeUsage, "La fecha %q no es válida: usa el formato AAAA-MM-DD.", args[0])
	}
	q, err := holidaysQuery(c)
	if err != nil {
		return err
	}
	// --year, --grep and --limit are inherited from the list body, but the
	// check honours none of them: a silent ignore would answer a different
	// question than the one asked (§5.2).
	if q.Year != 0 || q.Grep != "" || q.Limit != 0 {
		return errs.New(errs.TypeUsage, "Las opciones --year, --grep y --limit son del listado: `holidays check FECHA` comprueba una fecha y no las admite.")
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := app.New(b.version)
	res, err := a.HolidayCheck(context.Background(), app.HolidayCheckQuery{
		Date:    d,
		Refresh: q.Refresh,
		Offline: q.Offline,
	})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderHolidayCheckJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderHolidayCheckEnvelope(w, res)
	}
	return renderHolidayCheckText(w, res)
}

// holidaysQuery reads the common flags of the command into the use-case
// query; the check reuses it for the policy flags.
func holidaysQuery(c *cobra.Command) (app.HolidaysQuery, error) {
	q := app.HolidaysQuery{}
	var err error
	if q.Year, err = c.Flags().GetInt("year"); err != nil {
		return q, usageFlag(err)
	}
	if q.Grep, err = c.Flags().GetString("grep"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit < 0 {
		return q, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		// The sede source has no persistent cache, so in a fresh CLI process
		// --offline can never serve anything: the honest answer is a usage
		// error that says so, not the misleading source_unavailable network
		// failure.
		return q, errs.New(errs.TypeUsage, "El calendario de días inhábiles no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// spanishWeekday is the Spanish word of each weekday, for the readable
// output.
func spanishWeekday(wd time.Weekday) string {
	switch wd {
	case time.Monday:
		return "lunes"
	case time.Tuesday:
		return "martes"
	case time.Wednesday:
		return "miércoles"
	case time.Thursday:
		return "jueves"
	case time.Friday:
		return "viernes"
	case time.Saturday:
		return "sábado"
	default:
		return "domingo"
	}
}

// spanishScope is the Spanish word of each scope the page may mark, or an
// empty string when the page does not say (P-04): nothing is printed for a
// null scope.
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

// holidayCount is the count phrase of the header with Spanish agreement:
// one day is «1 día inhábil», zero and more are «N días inhábiles».
func holidayCount(n int) string {
	if n == 1 {
		return "1 día inhábil"
	}
	return fmt.Sprintf("%d días inhábiles", n)
}

// renderHolidaysText writes the readable output of §5.4/UX-04: a one-line
// header with the count, one line per day, and a footer with the source, the
// freshness and the years the calendar covers.
func renderHolidaysText(w io.Writer, res app.HolidaysResult) error {
	if _, err := fmt.Fprintf(w, "Calendario de días inhábiles · %s\n\n", holidayCount(len(res.Holidays))); err != nil {
		return err
	}
	if len(res.Holidays) == 0 {
		if _, err := fmt.Fprintln(w, "Sin días inhábiles con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, h := range res.Holidays {
		if _, err := fmt.Fprintf(w, "%2d  %s · %s", i+1, h.Date.String(), h.Name); err != nil {
			return err
		}
		if scope := spanishScope(h.Scope); scope != "" {
			if _, err := fmt.Fprintf(w, " · %s", scope); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	footer := fmt.Sprintf("\nFuente: %s · Sede electrónica · %s", res.Meta.Attribution, freshness(res.Meta))
	if res.Meta.Notice != nil {
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// The JSON shape of one check is model.HolidayCheckView, the type the
// schema schemas/holiday-check.json documents.

// viewOf flattens one check result into its JSON shape.
func viewOf(res app.HolidayCheckResult) model.HolidayCheckView {
	return model.HolidayCheckView{
		Date:    res.Date.String(),
		Verdict: string(res.Verdict),
		Weekend: res.Weekend,
		Holiday: res.Holiday,
	}
}

// renderHolidayCheckText writes the readable answer of the check: the date,
// its weekday, the verdict and the reason the page gives.
func renderHolidayCheckText(w io.Writer, res app.HolidayCheckResult) error {
	verdict := "hábil"
	reason := ""
	if res.Verdict == app.VerdictInhabil {
		verdict = "inhábil"
		switch {
		case res.Holiday != nil:
			reason = res.Holiday.Name
		case res.Weekend:
			reason = "sábado o domingo: la Sede los considera inhábiles"
		}
	}
	if _, err := fmt.Fprintf(w, "Consulta de día inhábil\n\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "   %s · %s · %s", res.Date.String(), spanishWeekday(res.Date.Time().Weekday()), verdict); err != nil {
		return err
	}
	if reason != "" {
		if _, err := fmt.Fprintf(w, " · %s", reason); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	footer := fmt.Sprintf("\nFuente: %s · Sede electrónica · %s", res.Meta.Attribution, freshness(res.Meta))
	if res.Meta.Notice != nil {
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// marshalHoliday encodes one holiday without HTML escaping, so names with
// «&» stay readable in the JSON contract.
func marshalHoliday(h model.Holiday) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(h); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderHolidaysEnvelope writes the §6.1 response: one envelope with the
// normalized days and the meta block.
func renderHolidaysEnvelope(w io.Writer, res app.HolidaysResult) error {
	items := make([]json.RawMessage, 0, len(res.Holidays))
	for _, h := range res.Holidays {
		b, err := marshalHoliday(h)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderHolidaysJSONL writes one envelope per line (CORE-01): every line
// carries one day and the meta of the batch.
func renderHolidaysJSONL(w io.Writer, res app.HolidaysResult) error {
	for _, h := range res.Holidays {
		b, err := marshalHoliday(h)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderHolidayCheckEnvelope writes the §6.1 response of the check: one
// envelope with the verdict and the meta block.
func renderHolidayCheckEnvelope(w io.Writer, res app.HolidayCheckResult) error {
	b, err := marshalHolidayCheck(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderHolidayCheckJSONL writes one envelope per line for the check.
func renderHolidayCheckJSONL(w io.Writer, res app.HolidayCheckResult) error {
	b, err := marshalHolidayCheck(res)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// marshalHolidayCheck encodes the check view without HTML escaping, so names
// with «&» stay readable in the JSON contract.
func marshalHolidayCheck(res app.HolidayCheckResult) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(viewOf(res)); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
