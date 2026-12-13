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

// This file holds the body of the `recycling` row (alias `reciclaje`,
// DIA-01): what the Ayuntamiento publishes in text about the ecoparque —
// two locations, the schedule and the two waste lists — plus the handoff of
// the bulky waste collection. The weekly ecopoint calendar is not served
// (the concession holder publishes it as a PDF image, DIA-01 S4); the row
// only renders what the use case hands over. It reads its flags, asks the
// use-case layer of internal/app (never the source packages, AGENTS §5.1).

// registerRecyclingBody attaches the real body of the `recycling` row: the
// common flags of §5.2 are its whole surface, so only the RunE changes.
func registerRecyclingBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = recyclingLong
	cmd.RunE = b.runRecycling
}

// recyclingLong is the help text of the row: what it answers and how.
const recyclingLong = `Los ecoparques y ecopuntos de Alicante.

  alicante recycling [--limit N] [--grep TEXTO] [--json] [--jsonl]
  alicante reciclaje          (atajo en español)

Sirve lo que la página del Ayuntamiento publica en texto: las dos
localizaciones del ecoparque, su horario y las dos listas de residuos
admitidos (no peligrosos y peligrosos), tal como los escribe la página.
La recogida de enseres (muebles y voluminosos) es un handoff: los canales
oficiales de la concesionaria, nunca una solicitud que este programa envíe.

  --grep     filtra por texto en la localización, el horario o los residuos,
             sin expresiones regulares

El calendario semanal de los ecopuntos no se sirve: la concesionaria lo
publica como un PDF que es una imagen, sin capa de texto que parsear, y un
OCR que se equivoque en un día o una hora es peor que no dar el dato.
meta.notice lo dice con la causa y el enlace que publica la propia página,
sin inventar ningún día ni horario.`

// runRecycling runs the body: query flags in, use case out, render to
// stdout.
func (b *builder) runRecycling(c *cobra.Command, _ []string) error {
	q, err := recyclingQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Recycling(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderRecyclingJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderRecyclingEnvelope(w, res)
	}
	return renderRecyclingText(w, res)
}

// recyclingQuery reads the flags of the command into the use-case query.
func recyclingQuery(c *cobra.Command) (app.RecyclingQuery, error) {
	q := app.RecyclingQuery{}
	var err error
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
	return q, nil
}

// recyclingCount is the count phrase of the header with Spanish agreement:
// one ecoparque, zero and more are N ecoparques.
func recyclingCount(n int) string {
	if n == 1 {
		return "1 ecoparque"
	}
	return fmt.Sprintf("%d ecoparques", n)
}

// renderRecyclingText writes the readable output of §5.4/UX-04: a one-line
// header with what it is and how many locations the page publishes, one
// block per location with the schedule and the two waste lists, the enseres
// handoff, and a footer with the attribution the reuse conditions demand
// and the freshness, followed by the notice.
func renderRecyclingText(w io.Writer, res app.RecyclingResult) error {
	if _, err := fmt.Fprintf(w, "Ecoparques y ecopuntos · %s\n\n", recyclingCount(len(res.Parks))); err != nil {
		return err
	}
	if len(res.Parks) == 0 {
		if _, err := fmt.Fprintln(w, "Sin ecoparques con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, p := range res.Parks {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, oneLine(p.Location)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Horario: %s\n", oneLine(p.Hours)); err != nil {
			return err
		}
		if err := renderRecyclingWasteList(w, "Residuos no peligrosos", p.AcceptedNonHazardous); err != nil {
			return err
		}
		if err := renderRecyclingWasteList(w, "Residuos peligrosos", p.AcceptedHazardous); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "\nEnseres (recogida de muebles y voluminosos) · solo handoff"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  Canal oficial: %s\n", res.Enseres.Handoff.URL); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\n  %s\n\n", res.Enseres.Handoff.Instructions); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderRecyclingWasteList writes one published waste list, one item per
// line, as the page writes them (P-04).
func renderRecyclingWasteList(w io.Writer, label string, items []string) error {
	if _, err := fmt.Fprintf(w, "    %s:\n", label); err != nil {
		return err
	}
	for _, item := range items {
		if _, err := fmt.Fprintf(w, "      %s\n", item); err != nil {
			return err
		}
	}
	return nil
}

// marshalRecyclingItem encodes one item without HTML escaping, so names and
// URLs with «&» stay readable in the JSON contract.
func marshalRecyclingItem(item any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// recyclingItems builds the raw JSON of the answer's data: the served
// ecoparque locations first, the enseres handoff last, so the envelope and
// its JSONL lines never disagree about the order.
func recyclingItems(res app.RecyclingResult) ([]json.RawMessage, error) {
	items := make([]json.RawMessage, 0, len(res.Parks)+1)
	for _, p := range res.Parks {
		raw, err := marshalRecyclingItem(p)
		if err != nil {
			return nil, err
		}
		items = append(items, raw)
	}
	raw, err := marshalRecyclingItem(res.Enseres)
	if err != nil {
		return nil, err
	}
	return append(items, raw), nil
}

// renderRecyclingEnvelope writes the §6.1 response: one envelope with the
// normalized items and the meta block.
func renderRecyclingEnvelope(w io.Writer, res app.RecyclingResult) error {
	items, err := recyclingItems(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderRecyclingJSONL writes one envelope per line (CORE-01): every line
// carries one item and the meta of the batch.
func renderRecyclingJSONL(w io.Writer, res app.RecyclingResult) error {
	items, err := recyclingItems(res)
	if err != nil {
		return err
	}
	for _, raw := range items {
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
