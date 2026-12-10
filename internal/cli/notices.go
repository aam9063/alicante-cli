package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `notices` row (alias `edictos`, SEDE-01):
// the first real command of the project. It reads its flags, asks the
// use-case layer of internal/app (never the source packages, AGENTS §5.1)
// and renders the result: readable fichas by default, the §6.1 envelope with
// --json, one envelope per line with --jsonl.

// registerNoticesBody attaches the real body of the `notices` row: the
// row-level flags of §5.1 and the RunE that answers.
func registerNoticesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Flags().Bool("municipal", false, "solo edictos municipales")
	cmd.Flags().Bool("others", false, "solo edictos de otros organismos")
	cmd.RunE = b.runNotices
}

// runNotices runs the body: query flags in, use case out, render to stdout.
func (b *builder) runNotices(c *cobra.Command, _ []string) error {
	q, err := noticesQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := app.New(b.version)
	res, err := a.Notices(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderNoticesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderNoticesEnvelope(w, res)
	}
	return renderNoticesText(w, res)
}

// noticesQuery reads the flags of the command into the use-case query.
func noticesQuery(c *cobra.Command) (app.NoticesQuery, error) {
	q := app.NoticesQuery{}
	var err error
	if q.Municipal, err = c.Flags().GetBool("municipal"); err != nil {
		return q, usageFlag(err)
	}
	if q.Others, err = c.Flags().GetBool("others"); err != nil {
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
		// The edictos source has no persistent cache (P-07 forbids storing
		// edict bodies), so in a fresh CLI process --offline can never serve
		// anything: the honest answer is a usage error that says so, not the
		// misleading source_unavailable network failure.
		return q, errs.New(errs.TypeUsage, "El tablón de edictos no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	if q.Since, err = dateFlag(c, "since"); err != nil {
		return q, err
	}
	if q.Until, err = dateFlag(c, "until"); err != nil {
		return q, err
	}
	return q, nil
}

// dateFlag reads an AAAA-MM-DD flag into a model.Date; anything else is a
// usage error with exit code 2.
func dateFlag(c *cobra.Command, name string) (*model.Date, error) {
	value, err := c.Flags().GetString(name)
	if err != nil {
		return nil, usageFlag(err)
	}
	if value == "" {
		return nil, nil
	}
	d, err := model.ParseDate(value)
	if err != nil {
		return nil, errs.Newf(errs.TypeUsage, "La fecha --%s %q no es válida: usa el formato AAAA-MM-DD.", name, value)
	}
	return &d, nil
}

// usageFlag wraps an internal flag error as a usage error.
func usageFlag(err error) error {
	e := errs.New(errs.TypeUsage, "Uso incorrecto. Ejecuta `alicante help edictos` para ver el uso.")
	e.Detail = err.Error()
	return e
}

// jsonlRequested reports whether --jsonl was asked on the root flags.
func jsonlRequested(root *cobra.Command) bool {
	f := root.PersistentFlags().Lookup("jsonl")
	if f == nil {
		return false
	}
	value, err := root.PersistentFlags().GetBool("jsonl")
	return err == nil && value
}

// monthNames are the Spanish month names the readable dates use (UX-04).
var monthNames = []string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// spanishCategory is the Spanish word of each category of the tablon.
func spanishCategory(c model.NoticeCategory) string {
	if c == model.CategoryOtherBody {
		return "otro organismo"
	}
	return "municipal"
}

// spanishDate renders an instant as its calendar day in Spanish, in the zone
// the instant carries (the feed publishes Madrid times, UX-04).
func spanishDate(t time.Time) string {
	return fmt.Sprintf("%d de %s de %d", t.Day(), monthNames[t.Month()-1], t.Year())
}

// freshness renders the freshness phrase of the footer (UX-04): what was
// consulted and how long ago, plus the stale marker when the data is past
// its cache window (P-08).
func freshness(meta output.Meta) string {
	var phrase string
	if meta.AgeSeconds == nil {
		phrase = "sin fecha de consulta"
	} else {
		age := *meta.AgeSeconds
		switch {
		case age < 60:
			phrase = "consultado hace menos de un minuto"
		case age < 3600:
			phrase = fmt.Sprintf("consultado hace %d min", age/60)
		default:
			phrase = fmt.Sprintf("consultado hace %d h", age/3600)
		}
	}
	if meta.Stale {
		phrase += " · dato en caché caducado"
	}
	return phrase
}

// noticeCount is the count phrase of the header with Spanish agreement:
// one notice is «1 edicto», zero and more are «N edictos».
func noticeCount(n int) string {
	if n == 1 {
		return "1 edicto"
	}
	return fmt.Sprintf("%d edictos", n)
}

// renderNoticesText writes the readable output of §5.4/UX-04: a one-line
// header with what it is and how many there are, one block per notice, and a
// footer with the source and the freshness.
func renderNoticesText(w io.Writer, res app.NoticesResult) error {
	if _, err := fmt.Fprintf(w, "Tablón de anuncios y edictos · %s\n\n", noticeCount(len(res.Notices))); err != nil {
		return err
	}
	if len(res.Notices) == 0 {
		if _, err := fmt.Fprintln(w, "Sin edictos con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, n := range res.Notices {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, n.Title); err != nil {
			return err
		}
		when := "Sin fecha de publicación"
		if n.PublishedAt != nil {
			when = "Publicado el " + spanishDate(*n.PublishedAt)
		}
		if _, err := fmt.Fprintf(w, "    %s · %s\n", when, spanishCategory(n.Category)); err != nil {
			return err
		}
		if n.Expediente != nil {
			if _, err := fmt.Fprintf(w, "    Expediente: %s\n", *n.Expediente); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", n.URL); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Sede electrónica · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// marshalNotice encodes one notice without HTML escaping, so URLs and
// titles with «&» stay readable in the JSON contract.
func marshalNotice(n model.Notice) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderNoticesEnvelope writes the §6.1 response: one envelope with the
// normalized notices and the meta block.
func renderNoticesEnvelope(w io.Writer, res app.NoticesResult) error {
	items := make([]json.RawMessage, 0, len(res.Notices))
	for _, n := range res.Notices {
		b, err := marshalNotice(n)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderNoticesJSONL writes one envelope per line (CORE-01): every line
// carries one notice and the meta of the batch.
func renderNoticesJSONL(w io.Writer, res app.NoticesResult) error {
	for _, n := range res.Notices {
		b, err := marshalNotice(n)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
