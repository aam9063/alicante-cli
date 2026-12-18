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

// This file holds the body of the `water` row (alias `agua`, DIA-04): the
// official channel of the programmed water cuts the concession holder
// publishes. The page publishes no cut per street, so the answer is an
// honest handoff: the map the page links, the emergency phone the page
// publishes, and the notice that says what the page does not publish. The
// row reads its flags, asks the use-case layer of internal/app (never the
// source package, AGENTS §5.1) and renders the result: readable lines by
// default, the §6.1 envelope with --json, one envelope per line with
// --jsonl. It never sends anything to the concession holder.

// registerWaterBody attaches the real body of the `water` row: the help
// text, the --street flag of §5.1 (refused, never ignored) and the RunE.
// The `outages` subcommand is hidden: the index presents the row and its
// answer, not a subcommand tree (P-14, S8).
func registerWaterBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = waterLong
	// Persistent, so the `water outages` path inherits it; the use case
	// refuses it with its explanation (L4).
	cmd.PersistentFlags().String("street", "", "no soportada: la fuente no publica cortes por calle")
	cmd.Args = waterRowArgs
	cmd.RunE = b.runWater
	outages := &cobra.Command{
		Use:     "outages",
		Aliases: []string{"cortes"},
		Short:   "Cortes de agua programados",
		Hidden:  true,
		RunE: func(c *cobra.Command, args []string) error {
			return b.runWaterOutages(c)
		},
	}
	cmd.AddCommand(outages)
}

// waterLong is the help text of the row: what it answers, what the page
// does not publish and why --street is refused.
const waterLong = `El canal oficial de los cortes de agua programados de la concesionaria
del ciclo integral del agua.

  alicante water outages [--refresh] [--offline] [--json] [--jsonl]
  alicante agua cortes          (atajo en español)

La página de cortes programados no publica ninguna lista de cortes por
calle, fecha u hora: no hay tabla, ni lista, ni RSS, ni JSON. El detalle
lo publica la concesionaria en un mapa de ArcGIS enlazado desde su
propia página, y este comando no lo consulta. Por eso la respuesta es un
handoff: el canal oficial, el teléfono de averías e incidencias (24 h,
365 días) y el texto introductorio, tal como la página los publica. Este
programa no envía nada a la concesionaria.

  --street    se rechaza (código 2): la fuente no publica cortes por
              calle, así que no hay lista oficial que filtrar; el mensaje
              dice a dónde ir`

// waterRowArgs refuses the row without its subcommand and with an unknown
// one: the row never answers by default (ARRANQUE §5.1 defines
// `water outages`).
func waterRowArgs(_ *cobra.Command, args []string) error {
	if len(args) == 0 {
		return errs.New(errs.TypeUsage, "Falta el subcomando: `alicante water outages` (atajo `agua cortes`).")
	}
	return errs.Newf(errs.TypeUsage, "Subcomando desconocido: «%s». El único subcomando de `water` es `outages`.", args[0])
}

// runWater is the body of the bare row: its Args always refuse, so this
// never runs; it repeats the refusal so the row cannot fall through.
func (b *builder) runWater(_ *cobra.Command, _ []string) error {
	return errs.New(errs.TypeUsage, "Falta el subcomando: `alicante water outages` (atajo `agua cortes`).")
}

// runWaterOutages runs the body of `water outages`: query flags in, use
// case out, render to stdout.
func (b *builder) runWaterOutages(c *cobra.Command) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := waterQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.Water(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderWaterJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderWaterEnvelope(w, res)
	}
	return renderWaterText(w, res)
}

// waterQuery reads the flags of the subcommand into the use-case query.
// The common flags that cannot change the answer of a single-item handoff
// (--grep, --limit, --since, --until) are refused instead of silently
// ignored.
func waterQuery(c *cobra.Command) (app.WaterQuery, error) {
	q := app.WaterQuery{Subcommand: "outages"}
	var err error
	if q.Street, err = c.Flags().GetString("street"); err != nil {
		return q, usageFlag(err)
	}
	if flag := c.Flags().Lookup("street"); flag != nil && flag.Changed && strings.TrimSpace(q.Street) == "" {
		// An explicit --street with nothing in it is still an invocation of
		// the flag the source cannot honour: refusing it keeps a bad call
		// from reaching the network, which L4 asks for (JD-A-001).
		return q, errs.New(errs.TypeUsage, "La opción --street necesita el nombre de una calle, y esta página no publica cortes por calle: quita la opción, o consulta el mapa de cortes y el teléfono de averías que el comando sirve.")
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"grep", "limit", "since", "until"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en esta respuesta: la página no publica una lista de cortes que filtrar o recortar.", name)
		}
	}
	return q, nil
}

// renderWaterText writes the readable output of §5.4/UX-04: the channel,
// the phone, the handoff instructions, and a footer with the attribution
// the reuse conditions demand and the freshness, followed by the notice.
func renderWaterText(w io.Writer, res app.WaterResult) error {
	if _, err := fmt.Fprint(w, "Cortes de agua programados · solo handoff\n\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s\n", oneLine(res.Outage.Intro)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\nCanal oficial: %s\n", res.Outage.MapURL); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Teléfono de averías e incidencias (24 h, 365 días): %s\n", res.Outage.Phone); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\n  %s\n\n", res.Outage.Handoff.Instructions); err != nil {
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

// marshalWaterItem encodes one data item without HTML escaping, so URLs
// with «&» stay readable in the JSON contract.
func marshalWaterItem(item any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// waterItems builds the raw JSON of the answer's data: the single handoff
// item, so the envelope and its JSONL line never disagree.
func waterItems(res app.WaterResult) ([]json.RawMessage, error) {
	raw, err := marshalWaterItem(res.Outage)
	if err != nil {
		return nil, err
	}
	return []json.RawMessage{raw}, nil
}

// renderWaterEnvelope writes the §6.1 response: one envelope with the
// normalized item and the meta block.
func renderWaterEnvelope(w io.Writer, res app.WaterResult) error {
	items, err := waterItems(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderWaterJSONL writes one envelope per line (CORE-01): the single item
// of the answer.
func renderWaterJSONL(w io.Writer, res app.WaterResult) error {
	items, err := waterItems(res)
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
