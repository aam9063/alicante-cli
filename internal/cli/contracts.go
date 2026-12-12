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

// This file holds the body of the `contracts` row (alias `contratos`,
// CONT-01): the licitaciones of the Ayuntamiento de Alicante in the ATOM
// syndication of PLACSP. It reads its flags, asks the use-case layer of
// internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable fichas by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl. The emisor criterion (the DIR3 of
// ARRANQUE §2) and the no-bodies rule (S6: se enlaza, no se descarga) run
// inside the source and the use case; this body only renders.

// registerContractsBody attaches the real body of the `contracts` row: the
// row-level flags of §5.1 and the RunE that answers.
func registerContractsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = contractsLong
	cmd.Flags().Bool("open", false, "solo las licitaciones en plazo (estado PUB de la fuente)")
	cmd.Flags().String("min-budget", "", "presupuesto de licitación mínimo")
	cmd.Flags().String("type", "", "tipo de contrato tal como lo publica la fuente (ContractCode de CODICE: 1, 2, 3, 50…)")
	cmd.RunE = b.runContracts
}

// contractsLong is the help text of the row: what it answers and how.
const contractsLong = `Las licitaciones del Ayuntamiento de Alicante en PLACSP.

  alicante contracts [--open] [--min-budget IMPORTE] [--type CODIGO] [--json] [--jsonl]
  alicante contratos         (atajo en español)

Lee la primera página del canal de sindicación de la Plataforma de
Contratación del Sector Público (la más reciente: ficheros de 500 entradas)
y se queda solo con lo publicado por el Ayuntamiento de Alicante y sus
organismos autónomos, por código DIR3 — nunca por parecido del nombre.

  --open              solo las licitaciones en plazo (estado PUB de la fuente)
  --min-budget 100000 presupuesto de licitación de 100000 o más
  --type 2            el tipo de contrato tal como lo publica la fuente
                      (ContractCode de CODICE: 1 suministros, 2 servicios,
                      3 obras, 50 patrimonial…; el vocabulario real, no uno
                      inventado)

Los filtros se aplican sobre lo leído y meta.notice lo dice. Los pliegos y
los cuerpos no se descargan: la URL de cada licitación lleva al anuncio en
el portal.`

// runContracts runs the body: query flags in, use case out, render to
// stdout.
func (b *builder) runContracts(c *cobra.Command, _ []string) error {
	q, err := contractsQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Contracts(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderContractsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderContractsEnvelope(w, res)
	}
	return renderContractsText(w, res)
}

// contractsQuery reads the flags of the command into the use-case query.
// --open and --type are direct; --min-budget must be a positive import
// before anything reaches the wire. The --offline answer is a usage error
// (not the misleading source_unavailable): the source keeps nothing on disk
// (S8), so in a fresh CLI process --offline can never serve anything.
func contractsQuery(c *cobra.Command) (app.ContractsQuery, error) {
	q := app.ContractsQuery{}
	var err error
	if q.Open, err = c.Flags().GetBool("open"); err != nil {
		return q, usageFlag(err)
	}
	if q.Type, err = c.Flags().GetString("type"); err != nil {
		return q, usageFlag(err)
	}
	if raw, err := c.Flags().GetString("min-budget"); err != nil {
		return q, usageFlag(err)
	} else if strings.TrimSpace(raw) != "" {
		amount, parseErr := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		if parseErr != nil {
			return q, errs.Newf(errs.TypeUsage, "La opción --min-budget %q no es un importe: usa un número, por ejemplo --min-budget 100000.", raw)
		}
		q.MinBudget = &amount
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
		return q, errs.New(errs.TypeUsage, "PLACSP no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// contractsCount is the count phrase of the header with Spanish agreement:
// one licitación, zero and more are N licitaciones.
func contractsCount(n int) string {
	if n == 1 {
		return "1 licitación"
	}
	return fmt.Sprintf("%d licitaciones", n)
}

// renderContractsText writes the readable output of §5.4/UX-04: a one-line
// header with what it is and how many there are, one block per licitación,
// and a footer with the source and the freshness.
func renderContractsText(w io.Writer, res app.ContractsResult) error {
	if _, err := fmt.Fprintf(w, "Licitaciones del Ayuntamiento · %s\n\n", contractsCount(len(res.Tenders))); err != nil {
		return err
	}
	if len(res.Tenders) == 0 {
		if _, err := fmt.Fprintln(w, "Sin licitaciones del Ayuntamiento con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, td := range res.Tenders {
		if _, err := fmt.Fprintf(w, "%2d  %s · %s\n", i+1, td.Expediente, oneLine(td.Title)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Órgano: %s · DIR3 %s\n", oneLine(td.Organ), td.DIR3); err != nil {
			return err
		}
		state := td.Status
		kind, budget := "—", "—"
		if td.TypeCode != nil {
			kind = *td.TypeCode
		}
		if td.BudgetAmount != nil && td.Currency != nil {
			budget = *td.BudgetAmount + " " + *td.Currency
		}
		if _, err := fmt.Fprintf(w, "    Estado: %s · Tipo: %s · Presupuesto: %s\n", state, kind, budget); err != nil {
			return err
		}
		deadline := "—"
		if td.DeadlineDate != nil {
			deadline = *td.DeadlineDate
			if td.DeadlineTime != nil {
				deadline += " " + *td.DeadlineTime
			}
		}
		if _, err := fmt.Fprintf(w, "    Publicado: %s · Plazo: %s\n", publishedDay(td.PublishedAt), deadline); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", td.URL); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Sindicación ATOM (sindicacion_643) · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// oneLine renders a value the feed published with interior line breaks (the
// capture carries titles the channel wraps) as one legible line: the JSON
// contract keeps the bytes of the source (P-04), the readable render only
// folds the line breaks it carries.
func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.ReplaceAll(s, "\n", " ")
}

// publishedDay renders the instant the entry publishes as its calendar day
// (the readable output is in days, UX-04).
func publishedDay(published string) string {
	if i := strings.IndexByte(published, 'T'); i > 0 {
		return published[:i]
	}
	return published
}

// marshalContract encodes one licitación without HTML escaping, so URLs and
// titles with «&» stay readable in the JSON contract.
func marshalContract(td app.Tender) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(td); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderContractsEnvelope writes the §6.1 response: one envelope with the
// normalized licitaciones and the meta block.
func renderContractsEnvelope(w io.Writer, res app.ContractsResult) error {
	items := make([]json.RawMessage, 0, len(res.Tenders))
	for _, td := range res.Tenders {
		b, err := marshalContract(td)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderContractsJSONL writes one envelope per line (CORE-01): every line
// carries one licitación and the meta of the batch.
func renderContractsJSONL(w io.Writer, res app.ContractsResult) error {
	for _, td := range res.Tenders {
		b, err := marshalContract(td)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
