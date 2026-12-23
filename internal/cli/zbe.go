package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `zbe` row (DIA-05): what the ordenanza of
// the Zona de Bajas Emisiones and the FAQ page say, cited, plus the handoff
// of the alta. It never interprets: it cites the article and the question,
// and the closing line says this program does not decide the access (S2,
// S3). It reads its flags, asks the use-case layer of internal/app (never
// the source packages, AGENTS §5.1) and renders the result.

// registerZbeBody attaches the real body of the `zbe` row: the common flags
// of §5.2 plus its own --label and --resident.
func registerZbeBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = zbeLong
	cmd.Flags().String("label", "", "filtra los pasajes por etiqueta ambiental: 0, ECO, C, B o none")
	cmd.Flags().Bool("resident", false, "pasajes que afectan a residentes («residente», «empadronado», «propietario», «garaje»)")
	cmd.RunE = b.runZbe
}

// zbeLong is the help text of the row: what it answers and how.
const zbeLong = `Qué dice la ordenanza de la Zona de Bajas Emisiones para tu caso, citada.

  alicante zbe [--label 0|ECO|C|B|none] [--resident] [--json] [--jsonl]

Sirve los artículos de la ordenanza (Pleno de 30-12-2024, BOP nº 5 de
9-1-2025) desde el índice local de normativa y las preguntas frecuentes que
publica el portal del Ayuntamiento, tal como las escriben las dos fuentes.
Los pasajes se citan con su referencia («Pregunta 4», «Artículo 9 · ...,
BOP nº 5, 9-1-2025»): esta cita no es un permiso ni una prohibición, y el
programa no decide si tu vehículo puede entrar.

  --label     filtra los pasajes que mencionan esa etiqueta ambiental
             (0 es CERO; none es «sin etiqueta»/«sin distintivo») y los
             del casco antiguo, cuya restricción no depende de la etiqueta
  --resident  pasajes que mencionan la condición de residente

La selección es literal sobre el texto publicado, nunca un veredicto. Si la
ordenanza no está en el índice local, meta.notice lo dice con la causa
(ejecuta ` + "`regs sync`" + `); no se inventa ningún artículo. El alta en la plataforma
es un handoff: los canales oficiales del Ayuntamiento, nunca una solicitud
que este programa envíe.`

// runZbe runs the body: query flags in, use case out, render to stdout.
func (b *builder) runZbe(c *cobra.Command, _ []string) error {
	q, err := zbeQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.Zbe(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderZbeJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderZbeEnvelope(w, res)
	}
	return renderZbeText(w, res)
}

// zbeQuery reads the flags of the command into the use-case query.
func zbeQuery(c *cobra.Command) (app.ZbeQuery, error) {
	q := app.ZbeQuery{}
	var err error
	if q.Label, err = c.Flags().GetString("label"); err != nil {
		return q, usageFlag(err)
	}
	if q.Resident, err = c.Flags().GetBool("resident"); err != nil {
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
	return q, nil
}

// zbeCount is the count phrase of the header with Spanish agreement: one
// passage, zero and more are N pasajes.
func zbeCount(n int) string {
	if n == 1 {
		return "1 pasaje citado"
	}
	return fmt.Sprintf("%d pasajes citados", n)
}

// renderZbeText writes the readable output of §5.4/UX-04: a one-line header
// with the count, one block per passage with its reference and its published
// text, the closing line that says this program does not decide the access
// (S2, S3), the alta handoff, and the footer with the attribution the reuse
// conditions demand and the freshness, followed by the notice.
func renderZbeText(w io.Writer, res app.ZbeResult) error {
	if _, err := fmt.Fprintf(w, "Zona de Bajas Emisiones (ZBE) · %s\n\n", zbeCount(len(res.Passages))); err != nil {
		return err
	}
	if len(res.Passages) == 0 {
		if _, err := fmt.Fprintln(w, "Sin pasajes con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, p := range res.Passages {
		if p.Kind == "article" {
			if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, p.Reference); err != nil {
				return err
			}
			if p.Heading != "" {
				if _, err := fmt.Fprintf(w, "    %s\n", p.Heading); err != nil {
					return err
				}
			}
		} else {
			if _, err := fmt.Fprintf(w, "%2d  %s — %s\n", i+1, p.Reference, p.Heading); err != nil {
				return err
			}
		}
		if err := renderZbePassageText(w, p.Text); err != nil {
			return err
		}
		if len(p.Links) > 0 {
			if _, err := fmt.Fprintf(w, "    Enlaces: %s\n", strings.Join(p.Links, " · ")); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintln(w, "\nEste programa no decide sobre el acceso: cita la ordenanza (BOP) y la página de preguntas frecuentes; el alta y la solicitud los hace la persona."); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "\nAlta en la plataforma · solo handoff"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  Canal oficial: %s\n", res.Handoff.URL); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\n  %s\n\n", res.Handoff.Instructions); err != nil {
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

// renderZbePassageText writes the published text of one passage, one
// paragraph per indented line, as the source writes it (P-04).
func renderZbePassageText(w io.Writer, text string) error {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		// The published text goes between guillemets: the reader must see at
		// a glance that the sentence is the source's and not this program's
		// (DIA-05 S2, S3), so a passage that reads like a permission is never
		// mistaken for one.
		open, shut := "    ", ""
		if i == 0 {
			open = "    «"
		}
		if i == len(lines)-1 {
			shut = "»"
		}
		if _, err := fmt.Fprintf(w, "%s%s%s\n", open, line, shut); err != nil {
			return err
		}
	}
	return nil
}

// marshalZbeItem encodes one item without HTML escaping, so names and URLs
// with «&» stay readable in the JSON contract.
func marshalZbeItem(item any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// zbeItems builds the raw JSON of the answer's data: the cited passages
// first, the alta handoff last, so the envelope and its JSONL lines never
// disagree about the order.
func zbeItems(res app.ZbeResult) ([]json.RawMessage, error) {
	items := make([]json.RawMessage, 0, len(res.Passages)+1)
	for _, p := range res.Passages {
		raw, err := marshalZbeItem(p)
		if err != nil {
			return nil, err
		}
		items = append(items, raw)
	}
	raw, err := marshalZbeItem(app.ZbeHandoffItemOf(res))
	if err != nil {
		return nil, err
	}
	return append(items, raw), nil
}

// renderZbeEnvelope writes the §6.1 response: one envelope with the
// normalized items and the meta block.
func renderZbeEnvelope(w io.Writer, res app.ZbeResult) error {
	items, err := zbeItems(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderZbeJSONL writes one envelope per line (CORE-01): every line carries
// one item and the meta of the batch.
func renderZbeJSONL(w io.Writer, res app.ZbeResult) error {
	items, err := zbeItems(res)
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
