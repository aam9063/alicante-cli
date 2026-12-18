package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `pools` row (alias `bolsas`, OPO-03): the
// bolsas de empleo temporal of SRC-BOLSAS. The row answers bare
// (`alicante bolsas`) and on the nested path of §5.1 (`alicante jobs pools`):
// both reach this body, the nested path through the family route of §5.1
// that re-dispatches to the row (S1). It reads its flags, asks the use-case
// layer of internal/app (never the source packages, AGENTS §5.1) and renders
// the result: readable convocatorias by default, the §6.1 envelope with
// --json, one envelope per line with --jsonl. A bolsa is a list of people:
// the answer serves convocatorias, their states and their documents, never
// the people of the pool (S4).

// registerPoolsBody attaches the real body of the `pools` row: the row-level
// flags of §5.1 and the RunE that answers.
func registerPoolsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = poolsLong
	fs := cmd.Flags()
	fs.Int("year", 0, "solo bolsas de este año de convocatoria")
	cmd.RunE = b.runPools
}

// poolsLong is the help text of the row: what it answers and how.
const poolsLong = `Bolsas de empleo temporal del Ayuntamiento.

  alicante bolsas [--year AAAA] [--grep TEXTO] [--limit N] [--json] [--jsonl]
  alicante jobs pools

Una bolsa es una lista de personas: este comando sirve las convocatorias,
sus estados y sus documentos, nunca los integrantes de la bolsa.`

// runPools runs the body: query flags in, use case out, render to stdout.
func (b *builder) runPools(c *cobra.Command, _ []string) error {
	q, err := poolsQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.JobPools(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderPoolsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderPoolsEnvelope(w, res)
	}
	return renderPoolsText(w, res)
}

// poolsQuery reads the flags of the command into the use-case query. The
// --grep and --limit flags of §5.2 are common flags of the root; --year is
// the row-level flag this body registers.
func poolsQuery(c *cobra.Command) (app.JobPoolsQuery, error) {
	q := app.JobPoolsQuery{}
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
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		// The bolsas source has no persistent cache, so in a fresh CLI
		// process --offline can never serve anything: the honest answer is a
		// usage error that says so, not the misleading source_unavailable
		// network failure.
		return q, errs.New(errs.TypeUsage, "La lista de bolsas no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// poolCount is the count phrase of the header with Spanish agreement: one
// bolsa is «1 bolsa», zero and more are «N bolsas».
func poolCount(n int) string {
	if n == 1 {
		return "1 bolsa"
	}
	return fmt.Sprintf("%d bolsas", n)
}

// renderPoolsText writes the readable output of §5.4/UX-04: a one-line
// header with what it is and how many there are, one block per convocatoria
// with its documents, and a footer with the source and the freshness.
func renderPoolsText(w io.Writer, res app.JobPoolsResult) error {
	if _, err := fmt.Fprintf(w, "Bolsas de empleo temporal · %s\n\n", poolCount(len(res.Pools))); err != nil {
		return err
	}
	if len(res.Pools) == 0 {
		if _, err := fmt.Fprintln(w, "Sin bolsas con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, p := range res.Pools {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, p.Title); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Convocatoria %s · Grupo %s · Turno %s\n", p.Base.ID, spanishGroup(p.Group), spanishShift(p.Shift)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    %s · Estado: %s\n", spanishAccess(p.Access), spanishJobState(p.Status)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Ficha: %s\n", p.Base.SourceURL); err != nil {
			return err
		}
		if len(p.Documents) > 0 {
			if _, err := fmt.Fprintf(w, "    Documentos · %s\n", jobCountDocuments(len(p.Documents))); err != nil {
				return err
			}
			for _, doc := range p.Documents {
				url := ""
				if doc.URL != nil {
					url = *doc.URL
				}
				if _, err := fmt.Fprintf(w, "      - %s · %s\n", doc.Title, url); err != nil {
					return err
				}
			}
		}
		if _, err := fmt.Fprintln(w, ""); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · w3.alicante.es · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// renderPoolsEnvelope writes the §6.1 response: one envelope with the
// normalized convocatorias and the meta block.
func renderPoolsEnvelope(w io.Writer, res app.JobPoolsResult) error {
	items := make([]json.RawMessage, 0, len(res.Pools))
	for _, p := range res.Pools {
		b, err := marshalJobCall(p)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderPoolsJSONL writes one envelope per line (CORE-01): every line
// carries one convocatoria and the meta of the batch.
func renderPoolsJSONL(w io.Writer, res app.JobPoolsResult) error {
	for _, p := range res.Pools {
		b, err := marshalJobCall(p)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
