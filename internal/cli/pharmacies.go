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

// This file holds the body of the `pharmacies` row (alias `farmacias`,
// FARMA-01): the guard rosters of the COF of Alicante. It reads its flags,
// asks the use-case layer of internal/app (never the source packages,
// AGENTS §5.1) and renders the result: readable fichas by default, the §6.1
// envelope with --json, one envelope per line with --jsonl. --near is
// refused with a usage error (T4): the callejero is another source and is
// not integrated yet, so a distance answer would be invented.

// registerPharmaciesBody attaches the real body of the `pharmacies` row.
func registerPharmaciesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Flags().Bool("now", false, "las de ahora mismo (es lo que responde por defecto)")
	cmd.Flags().String("date", "", "día concreto del turno (AAAA-MM-DD)")
	cmd.Flags().String("zone", "", "localidad del catálogo del COF o código postal (por defecto, Alicante/Alacant)")
	cmd.Flags().String("near", "", "cerca de esta calle (todavía sin callejero: se rechaza)")
	cmd.RunE = b.runPharmacies
}

// runPharmacies runs the body: query flags in, use case out, render to
// stdout.
func (b *builder) runPharmacies(c *cobra.Command, _ []string) error {
	q, explicitDate, err := pharmaciesQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Pharmacies(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderPharmaciesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderPharmaciesEnvelope(w, res)
	}
	// The verdict of the moment only makes sense for the now answer: an
	// explicit --date asks for the roster of a day, not for "open right
	// now".
	return renderPharmaciesText(w, res, time.Now(), !explicitDate)
}

// pharmaciesQuery reads the flags of the command into the use-case query.
// It returns whether an explicit --date was asked, because that changes the
// readable render (no verdict of the moment).
func pharmaciesQuery(c *cobra.Command) (app.PharmaciesQuery, bool, error) {
	q := app.PharmaciesQuery{}
	var explicitDate bool
	near, err := c.Flags().GetString("near")
	if err != nil {
		return q, false, usageFlag(err)
	}
	if near != "" {
		// T4: the callejero is another source, not integrated yet. A distance
		// answer cannot be given, so the flag is refused instead of ignored.
		return q, false, errs.New(errs.TypeUsage,
			"La opción --near todavía no está disponible: hace falta el callejero oficial, que es otra fuente y aún no está integrada. De momento puedes consultar por zona con --zone (localidad o código postal).")
	}
	now, dateText, zone, err := readPharmaciesFlags(c)
	if err != nil {
		return q, false, err
	}
	if now && dateText != "" {
		return q, false, errs.New(errs.TypeUsage, "Las opciones --now y --date son excluyentes: elige una de las dos.")
	}
	q.Now = now
	q.Zone = zone
	if dateText != "" {
		explicitDate = true
		day, err := model.ParseDate(dateText)
		if err != nil {
			return q, false, errs.Newf(errs.TypeUsage,
				"La fecha --date %q no es válida: usa el formato AAAA-MM-DD. Con una fecha en otro formato, el API del Colegio respondería una lista vacía sin error.", dateText)
		}
		q.Date = &day
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, false, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, false, usageFlag(err)
	}
	return q, explicitDate, nil
}

// readPharmaciesFlags reads the three row flags of §5.1.
func readPharmaciesFlags(c *cobra.Command) (bool, string, string, error) {
	now, err := c.Flags().GetBool("now")
	if err != nil {
		return false, "", "", usageFlag(err)
	}
	dateText, err := c.Flags().GetString("date")
	if err != nil {
		return false, "", "", usageFlag(err)
	}
	zone, err := c.Flags().GetString("zone")
	if err != nil {
		return false, "", "", usageFlag(err)
	}
	return now, dateText, zone, nil
}

// dutyCoverage decides whether a duty is running at now: the shift starts on
// its date at from and ends at to of the same wall-clock day when to is
// later, or of the next day when to is equal or earlier (the 24 h shift the
// COF publishes: from 09:30 to 09:30, SPIKE-12). The parser refuses a clock
// it cannot read (source_changed), so the error branch is unreachable for
// data that reached the renderer.
func dutyCoverage(d model.PharmacyDuty, now time.Time) (time.Time, time.Time, bool) {
	start, startErr := dutyInstant(d.Date, d.From)
	end, endErr := dutyInstant(d.Date, d.To)
	if startErr != nil || endErr != nil {
		return time.Time{}, time.Time{}, false
	}
	if !end.After(start) {
		end = end.AddDate(0, 0, 1)
	}
	return start, end, !now.Before(start) && now.Before(end)
}

// dutyInstant builds the instant of a wall-clock time on a calendar day in
// the zone the rosters publish (Europe/Madrid).
func dutyInstant(day model.Date, clock model.Clock) (time.Time, error) {
	t, err := time.Parse("15:04", string(clock))
	if err != nil {
		return time.Time{}, fmt.Errorf("model: clock %q is not HH:MM", clock)
	}
	y, m, d := day.Time().Date()
	return time.Date(y, m, d, t.Hour(), t.Minute(), 0, 0, model.Madrid()), nil
}

// dutyCount is the count phrase of the header with Spanish agreement.
func dutyCount(n int) string {
	if n == 1 {
		return "1 farmacia en el turno"
	}
	return fmt.Sprintf("%d farmacias en el turno", n)
}

// dutyState renders the verdict of the moment for the now answer.
func dutyState(running bool) string {
	if running {
		return "De guardia ahora"
	}
	return "Fuera de guardia ahora"
}

// renderPharmaciesText writes the readable output of §5.4/UX-04: a header
// with the zone and the count, one block per duty with its guard hours,
// address and telephone, and a footer with the source and the freshness.
// With no fresh data (S4) the block is replaced by the notice, which carries
// the telephone of the Colegio.
func renderPharmaciesText(w io.Writer, res app.PharmaciesResult, now time.Time, showState bool) error {
	if len(res.Duties) == 0 {
		if _, err := fmt.Fprintf(w, "Farmacias de guardia · %s\n\n", res.Zone); err != nil {
			return err
		}
		if res.Meta.Notice == nil {
			// The notice normally explains the empty answer (S4); without it,
			// the honest body line still says there is nothing fresh.
			if _, err := fmt.Fprintln(w, "Sin datos frescos de farmacias de guardia."); err != nil {
				return err
			}
		}
	} else {
		if _, err := fmt.Fprintf(w, "Farmacias de guardia · %s · %s\n\n", res.Zone, dutyCount(len(res.Duties))); err != nil {
			return err
		}
	}
	for i, d := range res.Duties {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, d.Name); err != nil {
			return err
		}
		if showState {
			_, _, running := dutyCoverage(d, now)
			if _, err := fmt.Fprintf(w, "    %s\n", dutyState(running)); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    Guardia: %s · %s\n", dutyShiftPhrase(d), spanishDate(d.Date.Time().UTC())); err != nil {
			return err
		}
		if d.Address != nil {
			if _, err := fmt.Fprintf(w, "    Dirección: %s\n", *d.Address); err != nil {
				return err
			}
		}
		if d.Phone != nil {
			if _, err := fmt.Fprintf(w, "    Teléfono: %s\n", *d.Phone); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	if res.Meta.Notice != nil {
		if _, err := fmt.Fprintf(w, "Aviso: %s\n", *res.Meta.Notice); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// dutyShiftPhrase renders the shift the source publishes: from and until
// with the same wall-clock time means 24 hours ending the next day (T2).
func dutyShiftPhrase(d model.PharmacyDuty) string {
	if d.To > d.From {
		return fmt.Sprintf("de %s a %s", d.From, d.To)
	}
	return fmt.Sprintf("de %s a %s del día siguiente", d.From, d.To)
}

// marshalDuty encodes one duty without HTML escaping, so addresses with «&»
// or «º» stay readable in the JSON contract.
func marshalDuty(d model.PharmacyDuty) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(d); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderPharmaciesEnvelope writes the §6.1 response: one envelope with the
// normalized duties and the meta block.
func renderPharmaciesEnvelope(w io.Writer, res app.PharmaciesResult) error {
	items := make([]json.RawMessage, 0, len(res.Duties))
	for _, d := range res.Duties {
		b, err := marshalDuty(d)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderPharmaciesJSONL writes one envelope per line (CORE-01): every line
// carries one duty and the meta of the batch.
func renderPharmaciesJSONL(w io.Writer, res app.PharmaciesResult) error {
	for _, d := range res.Duties {
		b, err := marshalDuty(d)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
