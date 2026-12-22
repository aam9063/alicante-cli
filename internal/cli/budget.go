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

// This file holds the body of the `budget` row (alias `presupuesto`,
// TRIB-02): the budget documentation, the credit modifications and the
// liquidation the portal of open government publishes for one exercise,
// with the chapter amounts the summary PDFs state. The row answers bare
// (`alicante presupuesto`) and on the §5.1 path (`budget [--year]`); both
// run the same body. It reads its flags, asks the use-case layer of
// internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable fichas by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl. The command serves the portal and cites
// it: no totals beyond the published one, no deviations, no execution
// percentages (S6).

// registerBudgetBody attaches the real body of the `budget` row: the
// row-level flags of §5.1 and the RunE that answers.
func registerBudgetBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = budgetLong
	cmd.Flags().Int("year", 0, "el ejercicio que sirves; sin --year, el más reciente que el portal publica")
	cmd.Flags().String("grep", "", "solo documentos cuyo título lleve este texto")
	cmd.RunE = b.runBudget
}

// budgetLong is the help text of the row: what it answers and how.
const budgetLong = `Presupuesto, modificaciones de crédito y liquidación del ejercicio.

  alicante presupuesto [--year AAAA] [--grep TEXTO] [--json] [--jsonl]
  alicante budget --year 2025 --json

El portal de gobierno abierto publica el presupuesto de cada ejercicio como
una página de documentos y las modificaciones de crédito como expedientes
enlazados; este comando los sirve tal como están publicados, cada uno con su
fecha y su enlace. Los importes por capítulo son los de los PDF «resumen por
capítulos» del presupuesto municipal, con el total que la fuente publica.
Nada se calcula: ni desviaciones, ni porcentajes de ejecución. Un ejercicio
que el portal no publica es una lista vacía, no un error.`

// runBudget runs the body: query flags in, use case out, render to stdout.
func (b *builder) runBudget(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := budgetQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.Budget(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderBudgetJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderBudgetEnvelope(w, res)
	}
	return renderBudgetText(w, res)
}

// budgetQuery reads the flags of the command into the use-case query.
func budgetQuery(c *cobra.Command) (app.BudgetQuery, error) {
	q := app.BudgetQuery{}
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
		// The transparencia source has no persistent cache, so in a fresh CLI
		// process --offline can never serve anything: the honest answer is a
		// usage error that says so, not the misleading source_unavailable
		// network failure.
		return q, errs.New(errs.TypeUsage, "El presupuesto no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// budgetKindLabel is the Spanish label of each kind of document, for the
// readable render.
func budgetKindLabel(kind string) string {
	switch kind {
	case app.KindModificacion:
		return "modificación"
	case app.KindLiquidacion:
		return "liquidación"
	default:
		return "presupuesto"
	}
}

// budgetCount is the count phrase of the header with Spanish agreement: one
// document is «1 documento», zero and more are «N documentos».
func budgetCount(n int) string {
	if n == 1 {
		return "1 documento"
	}
	return fmt.Sprintf("%d documentos", n)
}

// budgetItemDate renders the dates of one item, only the ones the portal
// publishes: the approval and the BOP publication.
func budgetItemDates(i app.BudgetItem) string {
	var parts []string
	if i.ApprovedOn != nil {
		parts = append(parts, "Aprobado el "+*i.ApprovedOn)
	}
	if i.PublishedOn != nil {
		parts = append(parts, "Publicado en el BOP el "+*i.PublishedOn)
	}
	return joinNotes(parts, " · ")
}

// renderBudgetText writes the readable output of §5.4/UX-04: a one-line
// header with the exercise and the count, one block per document, and a
// footer with the source and the freshness.
func renderBudgetText(w io.Writer, res app.BudgetResult) error {
	if _, err := fmt.Fprintf(w, "Presupuesto municipal · ejercicio %d · %s\n\n", res.Year, budgetCount(len(res.Items))); err != nil {
		return err
	}
	if res.Note != "" {
		if _, err := fmt.Fprintf(w, "%s\n\n", res.Note); err != nil {
			return err
		}
	}
	if len(res.Items) == 0 {
		if _, err := fmt.Fprintln(w, "El portal no publica documentación de este ejercicio."); err != nil {
			return err
		}
	}
	for i, d := range res.Items {
		if _, err := fmt.Fprintf(w, "%2d  [%s] %s\n", i+1, budgetKindLabel(d.Kind), d.Title); err != nil {
			return err
		}
		if d.Organism != "" {
			if _, err := fmt.Fprintf(w, "    %s\n", d.Organism); err != nil {
				return err
			}
		}
		if dates := budgetItemDates(d); dates != "" {
			if _, err := fmt.Fprintf(w, "    %s\n", dates); err != nil {
				return err
			}
		}
		for _, c := range d.Chapters {
			if _, err := fmt.Fprintf(w, "    Capítulo %d %s — %s EUR\n", c.Chapter, c.Name, c.Amount); err != nil {
				return err
			}
		}
		if d.Total != nil {
			if _, err := fmt.Fprintf(w, "    Total publicado por la fuente: %s EUR\n", *d.Total); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", d.URL); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Portal de gobierno abierto · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// marshalBudgetItem encodes one document without HTML escaping, so titles
// and URLs with «&» stay readable in the JSON contract.
func marshalBudgetItem(i app.BudgetItem) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(i); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderBudgetEnvelope writes the §6.1 response: one envelope with the
// normalized documents and the meta block.
func renderBudgetEnvelope(w io.Writer, res app.BudgetResult) error {
	items := make([]json.RawMessage, 0, len(res.Items))
	for _, d := range res.Items {
		b, err := marshalBudgetItem(d)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderBudgetJSONL writes one envelope per line (CORE-01): every line
// carries one document and the meta of the batch.
func renderBudgetJSONL(w io.Writer, res app.BudgetResult) error {
	for _, d := range res.Items {
		b, err := marshalBudgetItem(d)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
