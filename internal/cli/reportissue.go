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

// This file holds the body of the `report-issue` row (alias `aviso`,
// ENV-03): the official presentation channels of a notice of incidencia or
// an information request, exactly as the trámite sheet publishes them. The
// row is a handoff and nothing else: presenting the notice is a write the
// person does on the published form, so the channels are served — with
// their links and their phones as published, the general list and the
// concessionaries' list in the page's own order — and nothing is ever
// sent. The row reads its flags, asks the use-case layer of internal/app
// (never the source package, AGENTS §5.1) and renders the result: readable
// lines by default, the §6.1 envelope with --json, one envelope per line
// with --jsonl.

// registerReportIssueBody attaches the real body of the `report-issue`
// row: the help text and the RunE. The row takes no argument and no filter
// of its own; the common flags that cannot change a single handoff are
// refused inside the body, never silently ignored.
func registerReportIssueBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = reportIssueLong
	cmd.Args = func(c *cobra.Command, args []string) error {
		if len(args) > 0 {
			return errs.New(errs.TypeUsage, "Este comando no lleva argumentos: los canales se sirven tal como la ficha los publica. Ejecuta `alicante report-issue` sin argumentos.")
		}
		return nil
	}
	cmd.RunE = b.runReportIssue
}

// reportIssueLong is the help text of the row: what it answers, what the
// sheet publishes and the one thing this program never does.
const reportIssueLong = `Canales oficiales para avisar de una incidencia o pedir información.

  alicante report-issue [--refresh] [--offline] [--json] [--jsonl]
  alicante aviso             (atajo en español)

Los canales salen de la ficha de trámite de avisos tal como el portal los
escribe: la lista «¿Dónde pueden presentarse?» — el formulario, las redes
sociales del SAIC, el teléfono 010, las OAC con cita previa y la Sede
Electrónica — y, en un párrafo aparte, los canales de las concesionarias
(Aguas de Alicante, «Tú haces Alicante» y la Mancomunidad de l'Alacantí),
cada uno con su enlace y, si la ficha lo publica, su teléfono.

Presentar el aviso es una escritura que la persona hace en el canal que
elija: este programa no envía nada — ni el formulario, ni una llamada, ni
ninguna comunicación con las concesionarias. La ficha publica canales,
no un catálogo de incidencias por calle ni por tipo: lo que no publica
va en meta.notice.`

// runReportIssue runs the body: query flags in, use case out, render to
// stdout.
func (b *builder) runReportIssue(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := reportIssueQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.ReportIssue(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderReportIssueJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderReportIssueEnvelope(w, res)
	}
	return renderReportIssueText(w, res)
}

// reportIssueQuery reads the flags of the row. The common flags that cannot
// change the answer of a single handoff (--grep, --limit, --since, --until)
// are refused instead of silently ignored.
func reportIssueQuery(c *cobra.Command) (app.ReportIssueQuery, error) {
	var q app.ReportIssueQuery
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"grep", "limit", "since", "until"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en esta respuesta: los canales se sirven tal como la ficha los publica y no hay lista que filtrar o recortar.", name)
		}
	}
	return q, nil
}

// renderReportIssueText writes the readable answer: the general list of the
// sheet, the concessionaries' list after it, each channel with its link and
// its phones as published, the handoff instructions, and the footer with
// the attribution the reuse conditions demand and the freshness, followed
// by the notice (P-05).
func renderReportIssueText(w io.Writer, res app.ReportIssueResult) error {
	if _, err := fmt.Fprintf(w, "Canales oficiales para avisar de incidencias · solo handoff\n\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "¿Dónde pueden presentarse? (la lista de la ficha, en su orden):"); err != nil {
		return err
	}
	if err := renderReportChannels(w, res.Channels); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "\nCanales de las concesionarias (el párrafo aparte de la ficha, en su orden):"); err != nil {
		return err
	}
	if err := renderReportChannels(w, res.Concessionaries); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "\n  %s\n\n", res.Handoff.Instructions); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · Ficha de trámite de avisos e incidencias · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderReportChannels writes one block per channel: the published text,
// then the anchors and the phone pieces as published, each labelled as
// what it is (P-04).
func renderReportChannels(w io.Writer, channels []app.ReportChannel) error {
	for _, channel := range channels {
		if _, err := fmt.Fprintf(w, "    - %s\n", channel.Text); err != nil {
			return err
		}
		for _, link := range channel.Links {
			if _, err := fmt.Fprintf(w, "      Enlace: %s · %s\n", link.Label, link.URL); err != nil {
				return err
			}
		}
		for _, phone := range channel.Phones {
			if _, err := fmt.Fprintf(w, "      Teléfono: %s\n", phone); err != nil {
				return err
			}
		}
	}
	return nil
}

// marshalReportIssueItem encodes one item without HTML escaping, so URLs
// with «&» stay readable in the JSON contract.
func marshalReportIssueItem(item any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// reportIssueItems builds the raw JSON of the answer's data: the channels
// of the general list, the concessionaries' list after them, and the
// handoff last, so the envelope and its JSONL lines never disagree about
// the order.
func reportIssueItems(res app.ReportIssueResult) ([]json.RawMessage, error) {
	items := make([]json.RawMessage, 0, len(res.Channels)+len(res.Concessionaries)+1)
	for _, channel := range res.Channels {
		raw, err := marshalReportIssueItem(channel)
		if err != nil {
			return nil, err
		}
		items = append(items, raw)
	}
	for _, channel := range res.Concessionaries {
		raw, err := marshalReportIssueItem(channel)
		if err != nil {
			return nil, err
		}
		items = append(items, raw)
	}
	raw, err := marshalReportIssueItem(app.ReportIssueHandoffItemOf(res))
	if err != nil {
		return nil, err
	}
	return append(items, raw), nil
}

// renderReportIssueEnvelope writes the §6.1 response: one envelope with the
// normalized items and the meta block.
func renderReportIssueEnvelope(w io.Writer, res app.ReportIssueResult) error {
	items, err := reportIssueItems(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderReportIssueJSONL writes one envelope per line (CORE-01): every line
// carries one item and the meta of the batch.
func renderReportIssueJSONL(w io.Writer, res app.ReportIssueResult) error {
	items, err := reportIssueItems(res)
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
