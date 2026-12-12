package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `beaches` row (alias `playas`, ENV-02):
// the daily state of the Alicante beaches the concession holder of the
// municipal water service publishes on the idrometeo.es platform. It reads
// its flags, asks the use-case layer of internal/app (never the source
// packages, AGENTS §5.1) and renders the result: readable fichas by default,
// the §6.1 envelope with --json, one envelope per line with --jsonl. The
// invent-nothing rule (S5) runs inside the source and the use case; this
// body only renders.

// registerBeachesBody attaches the real body of the `beaches` row: the
// common flags of §5.2 are its whole surface, so only the RunE changes.
func registerBeachesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = beachesLong
	cmd.RunE = b.runBeaches
}

// beachesLong is the help text of the row: what it answers and how.
const beachesLong = `El estado de las playas de Alicante.

  alicante beaches [--limit N] [--grep TEXTO] [--json] [--jsonl]
  alicante playas           (atajo en español)

Lee el estado diario que publica la plataforma de la concesionaria del
servicio de agua de Alicante (idrometeo.es): no lo publica el Ayuntamiento,
y la respuesta lo dice. Cada playa lleva su bandera de baño, su calidad del
agua, el tiempo y el sello de publicación de la propia plataforma.

  --grep     filtra por texto en el nombre, sin expresiones regulares

Lo que la plataforma no publica no se inventa: la bandera de baño, la ocupación
y el aforo llegan solo cuando la plataforma los publica, y el pH tampoco se
publica hoy; meta.notice lo dice con la fecha de publicación que sí trae la
fuente, sin inventar la causa de lo que falta.`

// runBeaches runs the body: query flags in, use case out, render to stdout.
func (b *builder) runBeaches(c *cobra.Command, _ []string) error {
	q, err := beachesQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Beaches(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderBeachesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderBeachesEnvelope(w, res)
	}
	return renderBeachesText(w, res)
}

// beachesQuery reads the flags of the command into the use-case query.
func beachesQuery(c *cobra.Command) (app.BeachesQuery, error) {
	q := app.BeachesQuery{}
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

// beachesCount is the count phrase of the header with Spanish agreement: one
// playa, zero and more are N playas.
func beachesCount(n int) string {
	if n == 1 {
		return "1 playa"
	}
	return fmt.Sprintf("%d playas", n)
}

// beachFlag renders the bathing flag as the platform publishes it; when the
// platform does not publish it, that is exactly what the ficha says (S5).
func beachFlag(b app.Beach) string {
	if b.Flag == nil {
		return "la plataforma no publica bandera ahora mismo"
	}
	return *b.Flag
}

// beachOptional renders one optional field; null is the absence the source
// publishes, not a guess (S5, P-04).
func beachOptional(v *string) string {
	if v == nil {
		return "—"
	}
	return oneLine(*v)
}

// beachDate renders the day of the last analysis in the Spanish form the rest
// of the readable output uses (UX-04). A value the source publishes in a shape
// this program cannot read is kept as it came: the parser already rejected the
// shapes it knows, and formatting is not a place to hide what was published.
func beachDate(v *string) string {
	if v == nil {
		return "—"
	}
	// The platform publishes this day without a zone («2026-09-06T00:00:00»);
	// the command reads it as the Madrid wall clock the platform uses.
	// The platform publishes this day without a zone («2026-09-06T00:00:00»),
	// and the calendar day is what the notice carries.
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, *v); err == nil {
			return spanishDate(t)
		}
	}
	return oneLine(*v)
}

// beachNumber renders one optional number as the source publishes it: a
// plain number, without a unit the source does not state (P-04).
func beachNumber(v *float64) string {
	if v == nil {
		return "—"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

// beachPublished renders the FechaRegistro stamp of the state in the hour of
// Madrid it was published with; null keeps its absence.
func beachPublished(b app.Beach) string {
	if b.PublishedAt == nil {
		return "—"
	}
	if at, err := time.Parse(time.RFC3339, *b.PublishedAt); err == nil {
		return at.Format("2006-01-02 15:04")
	}
	return *b.PublishedAt
}

// beachRecommendation renders the published note keeping its line breaks
// (P-04), indented under its label.
func beachRecommendation(w io.Writer, b app.Beach) error {
	if b.Recommendation == nil {
		return nil
	}
	if _, err := fmt.Fprintln(w, "    Nota de la plataforma:"); err != nil {
		return err
	}
	for _, line := range strings.Split(strings.ReplaceAll(*b.Recommendation, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if _, err := fmt.Fprintf(w, "      %s\n", line); err != nil {
			return err
		}
	}
	return nil
}

// renderBeachesText writes the readable output of §5.4/UX-04: a one-line
// header with what it is and how many there are, one block per beach, and a
// footer with the attribution the reuse conditions demand and the freshness.
func renderBeachesText(w io.Writer, res app.BeachesResult) error {
	if _, err := fmt.Fprintf(w, "Estado de las playas · %s\n\n", beachesCount(len(res.Beaches))); err != nil {
		return err
	}
	if len(res.Beaches) == 0 {
		if _, err := fmt.Fprintln(w, "Sin playas con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, b := range res.Beaches {
		distintivo := "sin bandera azul"
		if b.BlueFlag {
			distintivo = "bandera azul"
		}
		if _, err := fmt.Fprintf(w, "%2d  %s · %s\n", i+1, oneLine(b.Name), distintivo); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Bandera de baño: %s\n", beachFlag(b)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Calidad del agua: %s\n", beachOptional(b.WaterQuality)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Agua: %s °C · Aire: %s/%s °C\n", beachNumber(b.WaterTemp), beachNumber(b.TempMax), beachNumber(b.TempMin)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Tiempo: %s · Viento: %s (fuerza %s) · Humedad: %s %%\n", beachOptional(b.Weather), beachOptional(b.WindDirection), beachNumber(b.WindForce), beachNumber(b.Humidity)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Radiación UV: %s · Medusas: %s\n", beachOptional(b.UVIndex), beachOptional(b.Jellyfish)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    pH: %s · Análisis del agua: %s\n", beachNumber(b.PH), beachDate(b.AnalysisDate)); err != nil {
			return err
		}
		if err := beachRecommendation(w, b); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Publicado: %s\n\n", beachPublished(b)); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// marshalBeach encodes one beach without HTML escaping, so names and URLs
// with «&» stay readable in the JSON contract.
func marshalBeach(b app.Beach) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(b); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderBeachesEnvelope writes the §6.1 response: one envelope with the
// normalized beaches and the meta block.
func renderBeachesEnvelope(w io.Writer, res app.BeachesResult) error {
	items := make([]json.RawMessage, 0, len(res.Beaches))
	for _, b := range res.Beaches {
		raw, err := marshalBeach(b)
		if err != nil {
			return err
		}
		items = append(items, raw)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderBeachesJSONL writes one envelope per line (CORE-01): every line
// carries one beach and the meta of the batch.
func renderBeachesJSONL(w io.Writer, res app.BeachesResult) error {
	for _, b := range res.Beaches {
		raw, err := marshalBeach(b)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
