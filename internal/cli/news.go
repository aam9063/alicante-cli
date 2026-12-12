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

// This file holds the bodies of the two portal rows (PUB-01): `news` (alias
// `noticias`) and `events` (alias `agenda`). Both read their flags, ask the
// use-case layer of internal/app (never the source packages, AGENTS §5.1)
// and render the result: readable lines by default, the §6.1 envelope with
// --json, one envelope per line with --jsonl.

// registerNewsBody attaches the real body of the `news` row.
func registerNewsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	// §5.1 promises `news [-n]`: -n is the count, and --limit of §5.2 keeps
	// working as its general form.
	cmd.Flags().IntP("n", "n", 0, "cuántas noticias devolver (atajo de --limit)")
	cmd.RunE = b.runNews
}

// registerEventsBody attaches the real body of the `events` row.
func registerEventsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	// §5.1 promises `events [--from] [--to]`: the two flags bound the window
	// with the same meaning as --since/--until of §5.2.
	cmd.Flags().String("from", "", "solo eventos que toquen esta fecha o después (AAAA-MM-DD)")
	cmd.Flags().String("to", "", "solo eventos que toquen esta fecha o antes (AAAA-MM-DD)")
	cmd.RunE = b.runEvents
}

// runNews runs the news body: query flags in, use case out, render to stdout.
func (b *builder) runNews(c *cobra.Command, _ []string) error {
	q, err := newsQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.News(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderNewsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderNewsEnvelope(w, res)
	}
	return renderNewsText(w, res)
}

// runEvents runs the agenda body.
func (b *builder) runEvents(c *cobra.Command, _ []string) error {
	q, err := eventsQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Events(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderEventsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderEventsEnvelope(w, res)
	}
	return renderEventsText(w, res)
}

// newsQuery reads the flags of the command into the use-case query.
func newsQuery(c *cobra.Command) (app.NewsQuery, error) {
	q := app.NewsQuery{}
	var err error
	if q.Grep, err = c.Flags().GetString("grep"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return q, usageFlag(err)
	}
	if n, flagErr := c.Flags().GetInt("n"); flagErr != nil {
		return q, usageFlag(flagErr)
	} else if c.Flags().Changed("n") {
		// -n is the count of §5.1; --limit stays its general form.
		q.Limit = n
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
		// The portal source has no persistent cache (P-06 keeps it in the
		// process), so in a fresh CLI process --offline can never serve
		// anything: the honest answer is a usage error that says so.
		return q, errs.New(errs.TypeUsage, "Las noticias no tienen caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	if q.Since, err = dateFlag(c, "since"); err != nil {
		return q, err
	}
	if q.Until, err = dateFlag(c, "until"); err != nil {
		return q, err
	}
	return q, nil
}

// eventsQuery reads the flags of the agenda command into the use-case query.
func eventsQuery(c *cobra.Command) (app.EventsQuery, error) {
	q := app.EventsQuery{}
	var err error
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
		return q, errs.New(errs.TypeUsage, "La agenda no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	if q.Since, err = dateFlag(c, "since"); err != nil {
		return q, err
	}
	if q.Until, err = dateFlag(c, "until"); err != nil {
		return q, err
	}
	from, err := dateFlag(c, "from")
	if err != nil {
		return q, err
	}
	to, err := dateFlag(c, "to")
	if err != nil {
		return q, err
	}
	// --from/--to of §5.1 and --since/--until of §5.2 ask the same window:
	// naming the same part of it twice is a usage error, never a silent pick.
	if from != nil {
		if q.Since != nil {
			return q, errs.New(errs.TypeUsage, "Las opciones --from y --since son la misma ventana: usa una de las dos.")
		}
		q.Since = from
	}
	if to != nil {
		if q.Until != nil {
			return q, errs.New(errs.TypeUsage, "Las opciones --to y --until son la misma ventana: usa una de las dos.")
		}
		q.Until = to
	}
	return q, nil
}

// newsCount is the count phrase of the header with Spanish agreement.
func newsCount(n int) string {
	if n == 1 {
		return "1 noticia"
	}
	return fmt.Sprintf("%d noticias", n)
}

// eventCount is the count phrase of the agenda header.
func eventCount(n int) string {
	if n == 1 {
		return "1 evento"
	}
	return fmt.Sprintf("%d eventos", n)
}

// renderNewsText writes the readable output: header with the count, one
// block per item (title, publication day, entradilla, link) and a footer
// with the source, the freshness and the depth of the walk (UX-04, T5).
func renderNewsText(w io.Writer, res app.NewsResult) error {
	if _, err := fmt.Fprintf(w, "Noticias del Ayuntamiento · %s\n\n", newsCount(len(res.Items))); err != nil {
		return err
	}
	if len(res.Items) == 0 {
		if _, err := fmt.Fprintln(w, "Sin noticias con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, item := range res.Items {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, item.Title); err != nil {
			return err
		}
		when := "Sin fecha de publicación"
		if item.PublishedAt != nil {
			when = "Publicada el " + spanishDate(*item.PublishedAt)
		}
		if _, err := fmt.Fprintf(w, "    %s\n", when); err != nil {
			return err
		}
		if item.Summary != nil {
			if _, err := fmt.Fprintf(w, "    %s\n", *item.Summary); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", item.URL); err != nil {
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

// renderEventsText writes the readable agenda: header with the count, one
// block per event (title, dates, hours, category, description, link) and a
// footer with source and freshness (UX-04).
func renderEventsText(w io.Writer, res app.EventsResult) error {
	if _, err := fmt.Fprintf(w, "Agenda del Ayuntamiento · %s\n\n", eventCount(len(res.Events))); err != nil {
		return err
	}
	if len(res.Events) == 0 {
		if _, err := fmt.Fprintln(w, "Sin eventos con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, event := range res.Events {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, event.Title); err != nil {
			return err
		}
		if line := eventDateLine(event); line != "" {
			if _, err := fmt.Fprintf(w, "    %s\n", line); err != nil {
				return err
			}
		}
		if event.Category != nil {
			if _, err := fmt.Fprintf(w, "    %s\n", *event.Category); err != nil {
				return err
			}
		}
		if event.Description != nil {
			if _, err := fmt.Fprintf(w, "    %s\n", *event.Description); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", event.URL); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Portal del Ayuntamiento · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// eventDateLine renders the date range of an event as the page publishes it:
// the day, or two days joined by «–», plus the free-text hours when they are
// there. An event the page dates only by its start answers one day.
func eventDateLine(event model.Event) string {
	line := ""
	switch {
	case event.StartsAt != nil && event.EndsAt != nil:
		line = spanishDate(*event.StartsAt)
		if !sameDay(*event.StartsAt, *event.EndsAt) {
			line += " – " + spanishDate(*event.EndsAt)
		}
	case event.StartsAt != nil:
		line = spanishDate(*event.StartsAt)
	case event.EndsAt != nil:
		line = spanishDate(*event.EndsAt)
	}
	hours := ""
	if event.StartTime != nil && event.EndTime != nil {
		hours = *event.StartTime + " " + *event.EndTime
	} else if event.StartTime != nil {
		hours = *event.StartTime
	} else if event.EndTime != nil {
		hours = *event.EndTime
	}
	if hours == "" {
		return line
	}
	if line == "" {
		// The page dates the event by its hours alone: the line is the
		// hours, without the separator the date would have used.
		return hours
	}
	return line + " · " + hours
}

// sameDay reports whether two instants fall on the same calendar day in the
// zone they carry.
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// marshalNews encodes one news item without HTML escaping, so titles and
// URLs with «&» stay readable in the JSON contract.
func marshalNews(item model.NewsItem) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// marshalEvent encodes one agenda event without HTML escaping.
func marshalEvent(event model.Event) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(event); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderNewsEnvelope writes the §6.1 response of the news listing.
func renderNewsEnvelope(w io.Writer, res app.NewsResult) error {
	items := make([]json.RawMessage, 0, len(res.Items))
	for _, item := range res.Items {
		b, err := marshalNews(item)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderNewsJSONL writes one envelope per line (CORE-01).
func renderNewsJSONL(w io.Writer, res app.NewsResult) error {
	for _, item := range res.Items {
		b, err := marshalNews(item)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderEventsEnvelope writes the §6.1 response of the agenda.
func renderEventsEnvelope(w io.Writer, res app.EventsResult) error {
	items := make([]json.RawMessage, 0, len(res.Events))
	for _, event := range res.Events {
		b, err := marshalEvent(event)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderEventsJSONL writes one envelope per line (CORE-01).
func renderEventsJSONL(w io.Writer, res app.EventsResult) error {
	for _, event := range res.Events {
		b, err := marshalEvent(event)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
