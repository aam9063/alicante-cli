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

// This file holds the body of the `grants` row (alias `subvenciones`,
// SUBV-01): the convocatorias of the Ayuntamiento de Alicante in the BDNS
// API. It reads its flags, asks the use-case layer of internal/app (never
// the source packages, AGENTS §5.1) and renders the result: readable
// fichas by default, the §6.1 envelope with --json, one envelope per line
// with --jsonl. The emisor criterion (the nivel2/nivel3 the source
// publishes, S5) and the invent-nothing rule (S6) run inside the source and
// the use case; this body only renders.

// registerGrantsBody attaches the real body of the `grants` row: the
// row-level flags of §5.1 and the RunE that answers.
func registerGrantsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = grantsLong
	cmd.Flags().Bool("open", false, "solo las convocatorias cuyo plazo de solicitud publicado cubre hoy")
	cmd.RunE = b.runGrants
}

// grantsLong is the help text of the row: what it answers and how.
const grantsLong = `Las convocatorias del Ayuntamiento de Alicante en la BDNS.

  alicante grants [--open] [--limit N] [--json] [--jsonl]
  alicante subvenciones      (atajo en español)

Lee las dos primeras páginas de la búsqueda de convocatorias del API de la
Base de Datos Nacional de Subvenciones (las más recientes) y se queda solo
con lo publicado por el Ayuntamiento de Alicante y sus organismos, por el
municipio y el órgano que la propia fuente publica — nunca por parecido del
título.

  --open     solo las convocatorias cuyo plazo de solicitud publicado cubre
             hoy; si la fuente no publica el plazo de una convocatoria, se
             dice en meta.notice y no se inventa ninguna apertura

Cada convocatoria lleva el código BDNS, el título, el órgano y la fecha de
recepción que publica la búsqueda, y el presupuesto, el plazo de solicitud y
los tipos de beneficiario que publica la ficha. Nada se calcula: un campo
que la fuente no publica no aparece. La URL lleva a la ficha de la
convocatoria en el portal del SNPSAP.`

// runGrants runs the body: query flags in, use case out, render to stdout.
func (b *builder) runGrants(c *cobra.Command, _ []string) error {
	q, err := grantsQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Grants(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderGrantsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderGrantsEnvelope(w, res)
	}
	return renderGrantsText(w, res)
}

// grantsQuery reads the flags of the command into the use-case query. The
// --offline answer is a usage error (not the misleading
// source_unavailable): the source keeps nothing on disk, so in a fresh CLI
// process --offline can never serve anything.
func grantsQuery(c *cobra.Command) (app.GrantsQuery, error) {
	q := app.GrantsQuery{}
	var err error
	if q.Open, err = c.Flags().GetBool("open"); err != nil {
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
		return q, errs.New(errs.TypeUsage, "BDNS no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// grantsCount is the count phrase of the header with Spanish agreement: one
// convocatoria, zero and more are N convocatorias.
func grantsCount(n int) string {
	if n == 1 {
		return "1 convocatoria"
	}
	return fmt.Sprintf("%d convocatorias", n)
}

// grantBudget renders the presupuesto as the source publishes it: a plain
// number, without a currency the source does not publish (P-04).
func grantBudget(g app.Grant) string {
	if g.Budget == nil {
		return "—"
	}
	return strconv.FormatFloat(*g.Budget, 'f', -1, 64)
}

// grantWindow renders the plazo de solicitud as published; a convocatoria
// whose window the source does not publish shows exactly that (S6).
func grantWindow(g app.Grant) string {
	if g.OpenFrom == nil && g.OpenTo == nil {
		return "la fuente no publica el plazo de solicitud"
	}
	window := "—"
	if g.OpenFrom != nil {
		window = *g.OpenFrom
	}
	if g.OpenTo != nil {
		window += " → " + *g.OpenTo
	}
	return window
}

// renderGrantsText writes the readable output of §5.4/UX-04: a one-line
// header with what it is and how many there are, one block per
// convocatoria, and a footer with the source and the freshness.
func renderGrantsText(w io.Writer, res app.GrantsResult) error {
	if _, err := fmt.Fprintf(w, "Convocatorias del Ayuntamiento · %s\n\n", grantsCount(len(res.Grants))); err != nil {
		return err
	}
	if len(res.Grants) == 0 {
		if _, err := fmt.Fprintln(w, "Sin convocatorias del Ayuntamiento con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, g := range res.Grants {
		if _, err := fmt.Fprintf(w, "%2d  %s · BDNS %s\n", i+1, oneLine(g.Title), g.BDNSCode); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Órgano: %s · %s\n", oneLine(g.Organ), oneLine(g.Municipality)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Recibida: %s · Presupuesto: %s\n", g.ReceivedAt, grantBudget(g)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Plazo de solicitud: %s\n", grantWindow(g)); err != nil {
			return err
		}
		if len(g.Beneficiaries) > 0 {
			if _, err := fmt.Fprintf(w, "    Beneficiarios: %s\n", strings.Join(g.Beneficiaries, ", ")); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", g.URL); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · API de la BDNS (SNPSAP) · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// marshalGrant encodes one convocatoria without HTML escaping, so titles
// and URLs with «&» stay readable in the JSON contract.
func marshalGrant(g app.Grant) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(g); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderGrantsEnvelope writes the §6.1 response: one envelope with the
// normalized convocatorias and the meta block.
func renderGrantsEnvelope(w io.Writer, res app.GrantsResult) error {
	items := make([]json.RawMessage, 0, len(res.Grants))
	for _, g := range res.Grants {
		b, err := marshalGrant(g)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderGrantsJSONL writes one envelope per line (CORE-01): every line
// carries one convocatoria and the meta of the batch.
func renderGrantsJSONL(w io.Writer, res app.GrantsResult) error {
	for _, g := range res.Grants {
		b, err := marshalGrant(g)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
