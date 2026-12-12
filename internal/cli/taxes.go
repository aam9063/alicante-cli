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

// This file holds the body of the `taxes` row (alias `tributos`, TRIB-01):
// the calendar of the contribuyente the Ayuntamiento publishes, with the
// voluntary collection periods and the direct-debit charge dates as the
// source publishes them. The row answers bare (`alicante tributos`) and on
// the §5.1 path (`taxes calendar [--year]`, `tributos calendario`); both run
// the same body. It reads its flags, asks the use-case layer of
// internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable fichas by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl. The command never computes a deadline and
// never shifts a date for a holiday: the transfer rule travels as the
// published note it is (PLZ-01).

// registerTaxesBody attaches the real body of the `taxes` row: the row-level
// flag of §5.1 and the RunE that answers. The `calendar` subcommand is
// hidden: the index presents the row and its answer, not a subcommand tree
// (P-14, S8).
func registerTaxesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = taxesLong
	// Persistent, so the nested `taxes calendar` path inherits it, the way
	// the holidays row shares its flag with `holidays check`.
	cmd.PersistentFlags().Int("year", 0, "el año que llevan los periodos publicados «de cada año»")
	cmd.RunE = b.runTaxes
	calendar := &cobra.Command{
		Use:     "calendar",
		Aliases: []string{"calendario"},
		Short:   "Periodos de pago voluntario",
		Hidden:  true,
		RunE: func(c *cobra.Command, args []string) error {
			return b.runTaxesCalendar(c)
		},
	}
	cmd.AddCommand(calendar)
}

// taxesLong is the help text of the row: what it answers and how.
const taxesLong = `Calendario del contribuyente: periodos de pago voluntario.

  alicante tributos [--json] [--jsonl]
  alicante taxes calendar [--year AAAA] [--limit N] [--grep TEXTO] [--json] [--jsonl]
  alicante tributos calendario [--year AAAA] [--json] [--jsonl]

La página publica el calendario recurrente («de cada año»), sin año: con
--year AAAA las fechas se sirven con el año que pidas, y sin ella, con el
año actual. Las fechas son las que publica la fuente, tal cual; el comando
no computa vencimientos ni traslada fechas por festivos (eso lo hace
` + "`deadline`" + `). La regla de traslado al día hábil posterior que publica la
página viaja en meta.notice. Pagar o pedir recibos es un trámite aparte:
este comando solo muestra el calendario.`

// runTaxes runs the row: with no arguments it is the calendar, the only way
// of the row (S1); the §5.1 path resolves through the hidden subcommand.
func (b *builder) runTaxes(c *cobra.Command, args []string) error {
	return b.runTaxesCalendar(c)
}

// runTaxesCalendar runs the calendar body: query flags in, use case out,
// render to stdout (S8: the pattern of notices and holidays).
func (b *builder) runTaxesCalendar(c *cobra.Command) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := taxesQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.TaxesCalendar(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderTaxesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderTaxesEnvelope(w, res)
	}
	return renderTaxesText(w, res)
}

// taxesQuery reads the flags of the command into the use-case query.
func taxesQuery(c *cobra.Command) (app.TaxesQuery, error) {
	q := app.TaxesQuery{}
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
		// The tributos source has no persistent cache, so in a fresh CLI
		// process --offline can never serve anything: the honest answer is a
		// usage error that says so, not the misleading source_unavailable
		// network failure.
		return q, errs.New(errs.TypeUsage, "El calendario del contribuyente no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// taxPeriodCount is the count phrase of the header with Spanish agreement:
// one period is «1 periodo», zero and more are «N periodos».
func taxPeriodCount(n int) string {
	if n == 1 {
		return "1 periodo de pago voluntario"
	}
	return fmt.Sprintf("%d periodos de pago voluntario", n)
}

// periodWindow renders the voluntary window of one period as its dates say
// it: «del 01/03/2026 al 30/04/2026». A period without a window (the
// instalment rows) prints nothing here.
func periodWindow(p model.TaxPeriod) string {
	if p.From == nil || p.To == nil {
		return ""
	}
	return fmt.Sprintf("del %s al %s", p.From.String(), p.To.String())
}

// chargeDate renders the direct-debit charge date of one period.
func chargeDate(p model.TaxPeriod) string {
	if p.DirectDebitDate == nil {
		return ""
	}
	return "cargo domiciliado: " + p.DirectDebitDate.String()
}

// renderTaxesText writes the readable output of §5.4/UX-04: a one-line
// header with the count, one block per period, and a footer with the source,
// the freshness and the year note the use case carries.
func renderTaxesText(w io.Writer, res app.TaxesResult) error {
	if _, err := fmt.Fprintf(w, "Calendario del contribuyente · %s\n\n", taxPeriodCount(len(res.Periods))); err != nil {
		return err
	}
	if len(res.Periods) == 0 {
		if _, err := fmt.Fprintln(w, "Sin periodos con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, p := range res.Periods {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, p.Tax); err != nil {
			return err
		}
		var parts []string
		if s := periodWindow(p); s != "" {
			parts = append(parts, "Periodo voluntario: "+s)
		}
		if s := chargeDate(p); s != "" {
			parts = append(parts, s)
		}
		if len(parts) > 0 {
			if _, err := fmt.Fprintf(w, "    %s\n", joinNotes(parts, " · ")); err != nil {
				return err
			}
		}
	}
	footer := fmt.Sprintf("\nFuente: %s · %s", res.Meta.Attribution, freshness(res.Meta))
	if res.Meta.Notice != nil {
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// joinNotes joins the note fragments of one block.
func joinNotes(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}

// marshalTaxPeriod encodes one period without HTML escaping, so names with
// «&» stay readable in the JSON contract.
func marshalTaxPeriod(p model.TaxPeriod) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderTaxesEnvelope writes the §6.1 response: one envelope with the
// normalized periods and the meta block.
func renderTaxesEnvelope(w io.Writer, res app.TaxesResult) error {
	items := make([]json.RawMessage, 0, len(res.Periods))
	for _, p := range res.Periods {
		b, err := marshalTaxPeriod(p)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderTaxesJSONL writes one envelope per line (CORE-01): every line
// carries one period and the meta of the batch.
func renderTaxesJSONL(w io.Writer, res app.TaxesResult) error {
	for _, p := range res.Periods {
		b, err := marshalTaxPeriod(p)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
