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

// This file holds the body of the `pharmacies` row (alias `farmacias`,
// FARMA-01). The Colegio publishes the duty roster through its own API and its
// legal notice forbids extracting and reusing that database without its
// consent, so the command hands over: the official searcher and the Colegio's
// telephone, never a copied roster. It is the fallback ARRANQUE §15 names.

// registerPharmaciesBody attaches the real body of the `pharmacies` row.
func registerPharmaciesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Flags().String("date", "", "el día que te interesa (AAAA-MM-DD)")
	cmd.Flags().String("zone", "", "la localidad o el código postal")
	cmd.Flags().String("near", "", "una calle (necesita el callejero oficial)")
	cmd.RunE = b.runPharmacies
}

// runPharmacies answers where the guard is published, never what it says.
func (b *builder) runPharmacies(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.PharmaciesQuery{}
	var err error
	if q.Date, err = c.Flags().GetString("date"); err != nil {
		return usageFlag(err)
	}
	if q.Zone, err = c.Flags().GetString("zone"); err != nil {
		return usageFlag(err)
	}
	if q.Near, err = c.Flags().GetString("near"); err != nil {
		return usageFlag(err)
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
	return renderPharmaciesText(w, res)
}

// renderPharmaciesText writes the handoff: where the guard is published, what
// to do, and the telephone to call when the searcher does not answer.
func renderPharmaciesText(w io.Writer, res app.PharmaciesResult) error {
	if _, err := fmt.Fprintln(w, "Farmacias de guardia · Colegio Oficial de Farmacéuticos de Alicante"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\n  Buscador oficial: %s\n", res.Handoff.URL); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\n  %s\n\n", res.Handoff.Instructions); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · Colegio Oficial de Farmacéuticos · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderPharmaciesEnvelope writes the §6.1 envelope with the handoff.
func renderPharmaciesEnvelope(w io.Writer, res app.PharmaciesResult) error {
	body, err := marshalPharmaciesHandoff(res.Handoff)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderPharmaciesJSONL writes one envelope per line.
func renderPharmaciesJSONL(w io.Writer, res app.PharmaciesResult) error {
	body, err := marshalPharmaciesHandoff(res.Handoff)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// marshalPharmaciesHandoff encodes the handoff object without HTML escaping.
func marshalPharmaciesHandoff(h output.Handoff) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(h); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
