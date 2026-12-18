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

// This file holds the body of the `towing` row (alias `grua`, DIA-06): what
// the trámite sheet of the depot withdrawal publishes in text, plus the
// depot's schedule read through the local `places` index. The fees are
// cited line by line with the sheet's own headings and its remission to
// the fiscal ordinance: nothing is computed or selected by case. The row
// is a single answer: it reads its flags, asks the use-case layer of
// internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable lines by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl.

// registerTowingBody attaches the real body of the `towing` row: the help
// text and the RunE. The row takes no argument and no filter of its own;
// the common flags that cannot change a single answer are refused inside
// the body, never silently ignored.
func registerTowingBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = towingLong
	cmd.Args = func(c *cobra.Command, args []string) error {
		if len(args) > 0 {
			return errs.New(errs.TypeUsage, "Este comando no lleva argumentos: la ficha es una sola. Ejecuta `alicante towing` sin argumentos.")
		}
		return nil
	}
	cmd.RunE = b.runTowing
}

// towingLong is the help text of the row: what it answers, what the sheet
// does not publish and where the depot's schedule comes from.
const towingLong = `El depósito municipal de vehículos: dónde está, las tasas publicadas
según el caso, la documentación a presentar y el horario del depósito.

  alicante towing [--refresh] [--offline] [--json] [--jsonl]
  alicante grua          (atajo en español)

Todo sale de la ficha de trámite de la retirada, tal como la escribe el
portal: la frase con la dirección del depósito, las tarifas línea a línea
con los encabezamientos de la propia ficha, su remisión a la ordenanza
fiscal (donde mandan las tasas), la documentación y el anexo del PDF. Las
tasas se citan, no se calculan: este comando no suma importes ni elige
«según el caso» por nadie.

El horario del depósito no lo publica la ficha de trámite: sale de la
ficha de equipamiento del depósito que lleva el índice local de
` + "`places sync`" + `, con su fuente y su fecha. Si el índice no la tiene
todavía, no se inventa ningún horario: meta.notice lo dice.

No hay consulta por matrícula en línea y este comando no consulta ningún
vehículo por matrícula. El inventario del proyecto registra que el
Ayuntamiento anunció una plataforma para esa consulta, pero las fichas
capturadas el 2026-12-13 no publican ese anuncio; la vigilancia
` + "`watch --type service-online`" + ` (asunto «matrícula») avisa cuando
aparezca.`

// runTowing runs the body: query flags in, use case out, render to stdout.
func (b *builder) runTowing(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := towingQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.Towing(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderTowingJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderTowingEnvelope(w, res)
	}
	return renderTowingText(w, res)
}

// towingQuery reads the flags of the row. The common flags that cannot
// change the answer of a single-item command (--grep, --limit, --since,
// --until) are refused instead of silently ignored.
func towingQuery(c *cobra.Command) (app.TowingQuery, error) {
	var q app.TowingQuery
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"grep", "limit", "since", "until"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en esta respuesta: la ficha es una sola y las tasas se sirven tal como las publica.", name)
		}
	}
	return q, nil
}

// renderTowingText writes the readable answer: the where sentence, the fee
// groups with their own headings, the remission to the ordinance, the
// documentation, the annexes, the depot block with its source and date,
// and the footer with the attribution and the notice (P-05).
func renderTowingText(w io.Writer, res app.TowingResult) error {
	ans := res.Answer
	if _, err := fmt.Fprintf(w, "Depósito municipal de vehículos · %s\n\n", ans.Title); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Dónde (tal como lo publica la ficha):\n    %s\n\n", ans.Where); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s\n", ans.FeesIntro); err != nil {
		return err
	}
	for _, group := range ans.Fees {
		if _, err := fmt.Fprintf(w, "· %s\n", group.Heading); err != nil {
			return err
		}
		for _, line := range group.Lines {
			if _, err := fmt.Fprintf(w, "    - %s\n", line); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(w, "\n%s\n\n", ans.Ordinance); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "Documentación a presentar:"); err != nil {
		return err
	}
	for _, doc := range ans.Documentation {
		if _, err := fmt.Fprintf(w, "    - %s\n", doc); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "\nAnexos:"); err != nil {
		return err
	}
	for _, annex := range ans.Annexes {
		if _, err := fmt.Fprintf(w, "    - %s: %s\n", annex.Label, annex.URL); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "\nHorario del depósito (ficha de equipamiento, índice local de `places`):"); err != nil {
		return err
	}
	if ans.Depot == nil {
		if _, err := fmt.Fprintln(w, "    El índice local no tiene todavía la ficha del depósito: no se sirve ningún horario porque no se inventa (ejecuta `places sync`)."); err != nil {
			return err
		}
	} else {
		depot := ans.Depot
		line := fmt.Sprintf("    %s", depot.Name)
		if depot.Address != nil {
			line += " · " + *depot.Address
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
		for _, hours := range depot.Schedule {
			if _, err := fmt.Fprintf(w, "    Horario: %s\n", hours); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    Fuente: %s · %s\n", depot.Source, depot.SourceURL); err != nil {
			return err
		}
		if depot.IndexedAt != nil {
			if _, err := fmt.Fprintf(w, "    Leído del índice el %s\n", *depot.IndexedAt); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · Ficha de trámite de la retirada · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// marshalTowingItem encodes one data item without HTML escaping, so the
// URL with «&» of an annex stays readable in the JSON contract.
func marshalTowingItem(item any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// towingItems builds the raw JSON of the answer's data: the single trámite
// item, so the envelope and its JSONL line never disagree.
func towingItems(res app.TowingResult) ([]json.RawMessage, error) {
	raw, err := marshalTowingItem(res.Answer)
	if err != nil {
		return nil, err
	}
	return []json.RawMessage{raw}, nil
}

// renderTowingEnvelope writes the §6.1 response: one envelope with the
// single item and the meta block.
func renderTowingEnvelope(w io.Writer, res app.TowingResult) error {
	items, err := towingItems(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderTowingJSONL writes one envelope per line (CORE-01): the single
// item of the answer.
func renderTowingJSONL(w io.Writer, res app.TowingResult) error {
	items, err := towingItems(res)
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
