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

// This file holds the body of the `lost-found` row (alias
// `objetos-perdidos`, DIA-06): what the contenidos page of the Policía
// Local publishes in text about the lost-property office — the procedure
// one paragraph per published paragraph, the attention hours and the
// office — and the fact that the page announces an online query portal.
// The announcement is a fact about the page, never the availability of the
// query. The row is a single answer: it reads its flags, asks the
// use-case layer of internal/app (never the source packages, AGENTS
// §5.1) and renders the result: readable lines by default, the §6.1
// envelope with --json, one envelope per line with --jsonl.

// registerLostFoundBody attaches the real body of the `lost-found` row:
// the help text and the RunE. The row takes no argument and no filter of
// its own; the common flags that cannot change a single answer are
// refused inside the body, never silently ignored.
func registerLostFoundBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = lostFoundLong
	cmd.Args = func(c *cobra.Command, args []string) error {
		if len(args) > 0 {
			return errs.New(errs.TypeUsage, "Este comando no lleva argumentos: el procedimiento es uno solo. Ejecuta `alicante lost-found` sin argumentos.")
		}
		return nil
	}
	cmd.RunE = b.runLostFound
}

// lostFoundLong is the help text of the row: what it answers and what the
// page does not publish.
const lostFoundLong = `La oficina de objetos perdidos de la Policía Local: su procedimiento,
su horario y su dirección.

  alicante lost-found [--refresh] [--offline] [--json] [--jsonl]
  alicante objetos-perdidos          (atajo en español)

Todo sale de la página de objetos perdidos del portal, tal como la
escribe: el procedimiento párrafo a párrafo, el horario de atención
presencial y la oficina. La página anuncia que «en breve» dispondrá de un
portal en línea para consultas: ese anuncio se sirve como lo que es, un
hecho sobre la página, y hoy no existe ninguna consulta de objetos
perdidos en línea, así que este comando no la simula.

La página no publica un teléfono propio de la oficina ni tasas:
meta.notice lo dice, nunca se inventa.`

// runLostFound runs the body: query flags in, use case out, render to
// stdout.
func (b *builder) runLostFound(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := lostFoundQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.LostFound(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderLostFoundJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderLostFoundEnvelope(w, res)
	}
	return renderLostFoundText(w, res)
}

// lostFoundQuery reads the flags of the row. The common flags that cannot
// change the answer of a single-item command (--grep, --limit, --since,
// --until) are refused instead of silently ignored.
func lostFoundQuery(c *cobra.Command) (app.LostFoundQuery, error) {
	var q app.LostFoundQuery
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"grep", "limit", "since", "until"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en esta respuesta: el procedimiento es uno solo y se sirve tal como lo publica la página.", name)
		}
	}
	return q, nil
}

// renderLostFoundText writes the readable answer: the procedure paragraph
// by paragraph, the hours, the office, the announcement as the fact it is,
// and the footer with the attribution and the notice (P-05).
func renderLostFoundText(w io.Writer, res app.LostFoundResult) error {
	ans := res.Answer
	if _, err := fmt.Fprintf(w, "Objetos perdidos · %s\n\n", ans.Title); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "Procedimiento (tal como lo publica la página):"); err != nil {
		return err
	}
	for _, p := range ans.Procedure {
		if _, err := fmt.Fprintf(w, "    · %s\n", p); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "\nHorario:"); err != nil {
		return err
	}
	for _, hours := range ans.Hours {
		if _, err := fmt.Fprintf(w, "    · %s\n", hours); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Oficina: %s\n", ans.Office); err != nil {
		return err
	}
	if ans.OnlineQueryAnnounced != nil && *ans.OnlineQueryAnnounced {
		if _, err := fmt.Fprintln(w, "\nLa página anuncia que en breve dispondrá de un portal en línea para realizar consultas: hoy no existe ninguna consulta de objetos perdidos en línea."); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · Objetos perdidos (Policía Local) · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// marshalLostFoundItem encodes one data item without HTML escaping, so
// comillas and «&» stay readable in the JSON contract.
func marshalLostFoundItem(item any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// lostFoundItems builds the raw JSON of the answer's data: the single
// procedure item, so the envelope and its JSONL line never disagree.
func lostFoundItems(res app.LostFoundResult) ([]json.RawMessage, error) {
	raw, err := marshalLostFoundItem(res.Answer)
	if err != nil {
		return nil, err
	}
	return []json.RawMessage{raw}, nil
}

// renderLostFoundEnvelope writes the §6.1 response: one envelope with the
// single item and the meta block.
func renderLostFoundEnvelope(w io.Writer, res app.LostFoundResult) error {
	items, err := lostFoundItems(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderLostFoundJSONL writes one envelope per line (CORE-01): the single
// item of the answer.
func renderLostFoundJSONL(w io.Writer, res app.LostFoundResult) error {
	items, err := lostFoundItems(res)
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
