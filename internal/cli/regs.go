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
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `regs` row (alias `normativa`, NORM-01):
// the listing of municipal regulations (`regs list`). The row answers bare
// (`alicante normativa`) and on the nested path of §5.1
// (`alicante regs list`); both run the same body. It reads its flags, asks
// the use-case layer of internal/app (never the source packages, AGENTS
// §5.1) and renders the result: readable lines by default, the §6.1
// envelope with --json, one envelope per line with --jsonl. `regs show`,
// `regs search`, `regs drafts` and `regs sync` arrive with NORM-02/NORM-03.

// registerRegsBody attaches the real body of the `regs` row: the row-level
// flags of §5.1 (persistent, so the nested `regs list` path inherits them)
// and the RunE that answers. The `list` subcommand is hidden: the index
// presents the row `normativa` and this file's help, not a subcommand tree.
func registerRegsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = regsLong
	fs := cmd.PersistentFlags()
	fs.String("area", "", "solo las normas de esta área del portal (el slug, por ejemplo hacienda)")
	fs.String("kind", "", "filtra por tipo: ordenanza_fiscal, ordenanza, reglamento, estatutos, instruccion, criterio_urbanistico, decreto, otra")
	fs.Int("year", 0, "solo normas de este año (el listado todavía no lleva fechas de publicación)")
	cmd.RunE = b.runRegsList
	list := &cobra.Command{
		Use:    "list",
		Short:  "Listado de ordenanzas, reglamentos y ordenanzas fiscales",
		Hidden: true,
		RunE:   b.runRegsList,
	}
	cmd.AddCommand(list)
}

// regsLong is the help text of the row: what it answers today and what the
// next tasks of the wave add.
const regsLong = `Ordenanzas, reglamentos y ordenanzas fiscales del Ayuntamiento.

Hoy el cuerpo real es el listado del portal (NORM-01):

  alicante regs list [--area SLUG] [--kind TIPO] [--year AAAA]

El tipo de cada norma sale en dos niveles (tipo y subtipo, la taxonomía del
portal), la referencia de publicación (BOP) todavía no se verifica porque
solo vive dentro del PDF y cada norma sale marcada
«unverified_publication: true». La ficha (` + "`regs show`" + `), la búsqueda local
(` + "`regs search`" + `) y la sincronización (` + "`regs sync`" + `) llegan con NORM-02 y NORM-03.`

// runRegsList runs the body: query flags in, use case out, render to stdout.
func (b *builder) runRegsList(c *cobra.Command, _ []string) error {
	q, err := regsQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Regs(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderRegsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderRegsEnvelope(w, res)
	}
	return renderRegsText(w, res)
}

// regsQuery reads the flags of the command into the use-case query. The
// source keeps its cache inside the process (P-06), so in a fresh CLI
// process --offline can never serve anything: the honest answer is a usage
// error that says so.
func regsQuery(c *cobra.Command) (app.RegsQuery, error) {
	q := app.RegsQuery{}
	var err error
	if q.Area, err = c.Flags().GetString("area"); err != nil {
		return q, usageFlag(err)
	}
	if q.Kind, err = c.Flags().GetString("kind"); err != nil {
		return q, usageFlag(err)
	}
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
		return q, errs.New(errs.TypeUsage, "El listado de normativa no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	// The listing publishes no dates (SPIKE-03 §3), so a date window cannot
	// filter anything: answering it with the whole corpus and exit 0 would be
	// a silent no-op, which is exactly what this command refuses elsewhere.
	for _, name := range []string{"since", "until"} {
		value, flagErr := c.Flags().GetString(name)
		if flagErr != nil {
			return q, usageFlag(flagErr)
		}
		if strings.TrimSpace(value) != "" {
			return q, errs.Newf(errs.TypeUsage,
				"La opción --%s no puede filtrar nada: el listado de normativa no publica fechas. Usa --year cuando la norma lleve año, o espera a que la referencia y la fecha salgan del PDF (NORM-03).", name)
		}
	}
	return q, nil
}

// regsCount is the count phrase of the header with Spanish agreement.
func regsCount(n int) string {
	if n == 1 {
		return "1 norma"
	}
	return fmt.Sprintf("%d normas", n)
}

// regsKindLabels are the readable Spanish words of the Regulation kinds of
// ARRANQUE §4.
var regsKindLabels = map[model.RegulationKind]string{
	model.KindOrdenanzaFiscal: "ordenanza fiscal",
	model.KindOrdenanza:       "ordenanza",
	model.KindReglamento:      "reglamento",
	model.KindEstatutos:       "estatutos",
	model.KindInstruccion:     "instrucción",
	model.KindCriterioUrb:     "criterio urbanístico",
	model.KindDecreto:         "decreto",
	model.KindOtra:            "otra norma",
}

// regsSubkindLabels are the readable Spanish words of the subkinds this
// source answers.
var regsSubkindLabels = map[string]string{
	"impuesto":              "impuesto",
	"tasa":                  "tasa",
	"precio_publico":        "precio público",
	"contribucion_especial": "contribución especial",
}

// regsTypeLine renders the type of a norm: the kind, the subtype when the
// taxonomy gives it and the area when the listing came from one area page.
func regsTypeLine(norm model.Regulation) string {
	line := regsKindLabels[norm.Kind]
	if norm.Subkind != nil {
		if label, ok := regsSubkindLabels[*norm.Subkind]; ok {
			line += " · " + label
		} else {
			line += " · " + *norm.Subkind
		}
	}
	if norm.Area != nil {
		line += " · área " + *norm.Area
	}
	return line
}

// renderRegsText writes the readable output: header with the count, one
// block per norm (title, type line and the PDF of the ficha when the source
// gives it) and a footer with the source, the freshness and the P-05 notice.
// The model carries no per-norm URL (ARRANQUE §4), so the block never prints
// the listing address as if it were the norm's own page.
func renderRegsText(w io.Writer, res app.RegsResult) error {
	if _, err := fmt.Fprintf(w, "Normativa municipal · %s\n\n", regsCount(len(res.Norms))); err != nil {
		return err
	}
	if len(res.Norms) == 0 {
		if _, err := fmt.Fprintln(w, "Sin normas con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, norm := range res.Norms {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, norm.Title); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    %s\n", regsTypeLine(norm)); err != nil {
			return err
		}
		if norm.PDFURL != nil {
			if _, err := fmt.Fprintf(w, "    %s\n\n", *norm.PDFURL); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · Portal del Ayuntamiento · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// marshalReg encodes one regulation without HTML escaping, so titles and
// URLs with «&» or comillas stay readable in the JSON contract.
func marshalReg(norm model.Regulation) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(norm); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderRegsEnvelope writes the §6.1 response of the listing.
func renderRegsEnvelope(w io.Writer, res app.RegsResult) error {
	norms := make([]json.RawMessage, 0, len(res.Norms))
	for _, norm := range res.Norms {
		b, err := marshalReg(norm)
		if err != nil {
			return err
		}
		norms = append(norms, b)
	}
	return output.JSON(w, output.Envelope{Data: norms, Meta: res.Meta})
}

// renderRegsJSONL writes one envelope per line (CORE-01).
func renderRegsJSONL(w io.Writer, res app.RegsResult) error {
	for _, norm := range res.Norms {
		b, err := marshalReg(norm)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
