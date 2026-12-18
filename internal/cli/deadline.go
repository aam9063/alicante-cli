package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/deadline"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `deadline` row (alias `plazo`, PLZ-01):
// the computation of a period of the Ley 39/2015 with the calendar of
// non-working days of the Sede. It reads its flags, asks the use-case layer
// of internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable lines by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl. A date outside the years the calendar
// publishes never gets computed: the honest-range error says which years
// the calendar covers (S6), and the mode naturales (art. 30.2) is never a
// silent default: it only runs with --natural.

// registerDeadlineBody attaches the real body of the `deadline` row: the
// flags of §5.1 and the RunE that answers.
func registerDeadlineBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	f := cmd.Flags()
	f.String("from", "", "día de la notificación o publicación (AAAA-MM-DD)")
	f.Int("days", 0, "plazo en días: hábiles por defecto (art. 30.1)")
	f.Int("months", 0, "plazo en meses (art. 30.3)")
	f.Int("years", 0, "plazo en años (art. 30.3)")
	f.Bool("business", false, "cuenta solo días hábiles: defecto de los plazos por días (art. 30.1)")
	f.Bool("natural", false, "cuenta días naturales, sábados y festivos incluidos (art. 30.2)")
	cmd.RunE = b.runDeadline
}

// runDeadline runs the body: the flags in, the use case out, render to
// stdout.
func (b *builder) runDeadline(c *cobra.Command, args []string) error {
	if len(args) > 0 {
		return errs.New(errs.TypeUsage, "El cómputo de plazos no admite argumentos posicionales: usa las opciones --from, --days, --months, --years.")
	}
	q, err := deadlineQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Deadline(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderDeadlineJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderDeadlineEnvelope(w, res)
	}
	return renderDeadlineText(w, res)
}

// deadlineQuery reads the flags of the command into the use-case query,
// refusing the combinations that cannot make a period (§5.2, S8).
func deadlineQuery(c *cobra.Command) (app.DeadlineQuery, error) {
	q := app.DeadlineQuery{}
	fromValue, err := c.Flags().GetString("from")
	if err != nil {
		return q, usageFlag(err)
	}
	if fromValue == "" {
		return q, errs.New(errs.TypeUsage, "Indica el día de la notificación o publicación: `alicante plazo --from AAAA-MM-DD --days N`.")
	}
	from, err := model.ParseDate(fromValue)
	if err != nil {
		return q, errs.Newf(errs.TypeUsage, "La fecha --from %q no es válida: usa el formato AAAA-MM-DD.", fromValue)
	}
	q.From = from
	if q.Days, err = c.Flags().GetInt("days"); err != nil {
		return q, usageFlag(err)
	}
	if q.Months, err = c.Flags().GetInt("months"); err != nil {
		return q, usageFlag(err)
	}
	if q.Years, err = c.Flags().GetInt("years"); err != nil {
		return q, usageFlag(err)
	}
	business, natural, err := modeFlags(c)
	if err != nil {
		return q, err
	}
	amounts := 0
	if q.Days != 0 {
		amounts++
	}
	if q.Months != 0 {
		amounts++
	}
	if q.Years != 0 {
		amounts++
	}
	switch {
	case amounts == 0:
		return q, errs.New(errs.TypeUsage, "Indica la cantidad del plazo: --days N (hábiles o naturales), --months N o --years N.")
	case amounts > 1:
		return q, errs.New(errs.TypeUsage, "Las opciones --days, --months y --years son excluyentes: elige una de las tres.")
	case q.Days < 0 || q.Months < 0 || q.Years < 0:
		return q, errs.New(errs.TypeUsage, "La cantidad del plazo no admite números negativos.")
	case (business || natural) && q.Days == 0:
		return q, errs.New(errs.TypeUsage, "Las opciones --business y --natural solo aplican a los plazos por días: un plazo en meses o años no lleva modo.")
	case business && natural:
		return q, errs.New(errs.TypeUsage, "Las opciones --business y --natural son excluyentes: los días son hábiles (art. 30.1) o naturales (art. 30.2).")
	}
	if natural {
		q.Mode = deadline.ModeNatural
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

// modeFlags reads --business and --natural.
func modeFlags(c *cobra.Command) (business, natural bool, err error) {
	if business, err = c.Flags().GetBool("business"); err != nil {
		return false, false, usageFlag(err)
	}
	if natural, err = c.Flags().GetBool("natural"); err != nil {
		return false, false, usageFlag(err)
	}
	return business, natural, nil
}

// renderDeadlineText writes the readable answer (UX-04): the notification
// day, every step with its article and the deadline, then the footer with
// the source, the freshness and the years the calendar covers.
func renderDeadlineText(w io.Writer, res app.DeadlineResult) error {
	if _, err := fmt.Fprintf(w, "Cómputo de plazos · Ley 39/2015\n\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "   Notificación: %s · %s\n", res.From.String(), spanishWeekday(res.From.Time().Weekday())); err != nil {
		return err
	}
	for _, step := range res.Steps {
		if _, err := fmt.Fprintf(w, "   %s\n", step.Text); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "   El plazo vence el %s · %s.\n", res.Deadline.String(), spanishWeekday(res.Deadline.Time().Weekday())); err != nil {
		return err
	}
	footer := fmt.Sprintf("\nFuente: %s · Sede electrónica · %s", res.Meta.Attribution, freshness(res.Meta))
	if res.Meta.Notice != nil {
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// renderDeadlineEnvelope writes the §6.1 response: one envelope with the
// row's own view and the meta block.
func renderDeadlineEnvelope(w io.Writer, res app.DeadlineResult) error {
	b, err := marshalDeadline(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderDeadlineJSONL writes one envelope per line (CORE-01): the line
// carries the answer and the meta of the fetch.
func renderDeadlineJSONL(w io.Writer, res app.DeadlineResult) error {
	b, err := marshalDeadline(res)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// marshalDeadline encodes the row's own view without HTML escaping, so the
// Spanish text of the steps stays readable in the JSON contract.
func marshalDeadline(res app.DeadlineResult) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(res.View()); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
