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

// This file holds the body of the `tram` row (MOV-02): the stops and the
// next departures of the TRAM, out of the static GTFS timetable the operator
// publishes in the open. It reads its flags, asks the use-case layer of
// internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable fichas by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl. The invent-nothing rule (MOV-02 S5) runs
// inside the source and the use case; this body only renders.

// registerTramBody attaches the real body of the `tram` row: the row-level
// flags of MOV-02 S4 and the RunE that answers.
func registerTramBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = tramLong
	cmd.Flags().String("route", "", "código de la línea: 1, 2, 3, 4, 5, 9 (o el código de ruta del horario)")
	cmd.Flags().String("stop", "", "texto del nombre de la parada, sin expresiones regulares; con él se sirven los próximos")
	cmd.Flags().String("at", "", "hora de referencia HH:MM para los próximos (por defecto, la del reloj)")
	cmd.RunE = b.runTram
}

// tramLong is the help text of the row: what it answers and how.
const tramLong = `El TRAM: paradas y próximos tranvías.

  alicante tram [--route CODIGO] [--stop TEXTO] [--at HH:MM] [--json] [--jsonl]

El horario del TRAM lo publica el operador en abierto (GTFS, una descarga
por temporada): ` + "`tram`" + ` lista sus paradas con las líneas que pasan por
cada una, y ` + "`tram --stop TEXTO`" + ` se queda con las paradas cuyo nombre
lleva ese texto y enseña, para cada una, los próximos del día de servicio
según el horario publicado.

  --route    filtra por código de línea (1, 2, 3, 4, 5, 9) o de ruta
  --stop     filtra por texto en el nombre de la parada, sin regex
  --at       hora de referencia de los próximos (por defecto, la del reloj)

El operador no publica GTFS-Realtime: los próximos son los del horario
publicado, la hora de referencia es la del reloj o la pedida con --at, y el
día de servicio sale del calendario del propio horario. Una parada sin
servicio hoy lo dice. No se calculan retrasos ni posiciones, y lo que el
horario no publica no se inventa.`

// runTram runs the body: query flags in, use case out, render to stdout.
func (b *builder) runTram(c *cobra.Command, _ []string) error {
	q, err := tramQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Tram(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderTramJSONL(w, res, q.Stop != "")
	}
	if jsonRequested(c.Root()) {
		return renderTramEnvelope(w, res, q.Stop != "")
	}
	return renderTramText(w, res, q.Stop != "")
}

// tramQuery reads the flags of the command into the use-case query.
func tramQuery(c *cobra.Command) (app.TramQuery, error) {
	q := app.TramQuery{}
	var err error
	if q.Route, err = c.Flags().GetString("route"); err != nil {
		return q, usageFlag(err)
	}
	if q.Stop, err = c.Flags().GetString("stop"); err != nil {
		return q, usageFlag(err)
	}
	atText, err := c.Flags().GetString("at")
	if err != nil {
		return q, usageFlag(err)
	}
	if atText != "" {
		at, err := model.ParseClock(atText)
		if err != nil {
			return q, errs.New(errs.TypeUsage, "La opción --at "+atText+" no es una hora válida: usa el formato HH:MM.")
		}
		q.At = &at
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
		// The timetable has no persistent cache (one ZIP download per
		// season, kept in the process memory only), so in a fresh CLI
		// process --offline can never serve anything: the honest answer is
		// a usage error that says so, not the misleading source_unavailable
		// network failure.
		return q, errs.New(errs.TypeUsage, "El horario del TRAM no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// tramCount is the count phrase of the header with Spanish agreement: one
// parada, zero and more are N paradas.
func tramCount(n int) string {
	if n == 1 {
		return "1 parada"
	}
	return fmt.Sprintf("%d paradas", n)
}

// tramLines renders the lines of one stop for the readable output: the short
// names of its routes, deduplicated, in the order they arrive.
func tramLines(routes []app.TramRoute) string {
	var lines []string
	seen := map[string]bool{}
	for _, r := range routes {
		if seen[r.ShortName] {
			continue
		}
		seen[r.ShortName] = true
		lines = append(lines, r.ShortName)
	}
	if len(lines) == 0 {
		return "ninguna línea del horario pasa por aquí"
	}
	return "líneas " + strings.Join(lines, ", ")
}

// tramZone renders the zone of one stop; null is the absence the feed
// publishes, not a guess (MOV-02 S5, P-04).
func tramZone(zone *string) string {
	if zone == nil {
		return "sin zona"
	}
	return "zona " + *zone
}

// renderTramText writes the readable output of §5.4/UX-04: a one-line header
// with what it is and how many there are, one block per stop (with the next
// departures in the departures view), and a footer with the attribution and
// the freshness.
func renderTramText(w io.Writer, res app.TramResult, departures bool) error {
	if departures {
		if _, err := fmt.Fprintf(w, "Próximos tranvías según el horario publicado · %s\n\n", tramCount(len(res.Stops))); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(w, "Paradas del TRAM · %s\n\n", tramCount(len(res.Stops))); err != nil {
			return err
		}
	}
	if len(res.Stops) == 0 {
		if _, err := fmt.Fprintln(w, "Sin paradas con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, s := range res.Stops {
		if _, err := fmt.Fprintf(w, "%2d  %s · id %s · %s · %s\n", i+1, oneLine(s.Name), s.ID, tramZone(s.Zone), tramLines(s.Routes)); err != nil {
			return err
		}
		if departures {
			if err := renderTramDepartures(w, s); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// renderTramDepartures writes the next departures of one stop, each with the
// schedule time, the line and the headsign (MOV-02 S5: the hours are the
// ones of the timetable). A stop with no departures says why the answer is
// empty: no service today, or no departures left from the reference time on.
func renderTramDepartures(w io.Writer, s app.TramStop) error {
	if len(s.Departures) > 0 {
		for _, d := range s.Departures {
			if _, err := fmt.Fprintf(w, "    %s  línea %s → %s\n", d.DepartureTime, d.Line, d.Headsign); err != nil {
				return err
			}
		}
		if s.DeparturesTruncated {
			// A list cut by --limit is not the whole timetable: saying it is
			// the difference between «esto es lo que hay» y «esto es lo que
			// pediste ver» (review JD-A-001).
			if _, err := fmt.Fprintln(w, "    … lista cortada por --limit: hay más salidas en el horario."); err != nil {
				return err
			}
		}
		return nil
	}
	if !s.HasPassesToday {
		if _, err := fmt.Fprintln(w, "    Hoy no hay servicio en esta parada según el calendario del horario."); err != nil {
			return err
		}
		return nil
	}
	if _, err := fmt.Fprintln(w, "    No quedan más salidas en el horario de hoy."); err != nil {
		return err
	}
	return nil
}

// marshalTramStop encodes one stop without HTML escaping, so names with «&»
// stay readable in the JSON contract.
func marshalTramStop(s app.TramStop) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// marshalTramArrival encodes one passing without HTML escaping.
func marshalTramArrival(d app.TramArrival) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(d); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderTramEnvelope writes the §6.1 response: one envelope whose data items
// are the stops of the listing, or the next departures of the matched stops
// in the departures view (one item per passing, each naming its stop).
func renderTramEnvelope(w io.Writer, res app.TramResult, departures bool) error {
	items := make([]json.RawMessage, 0)
	if departures {
		for _, s := range res.Stops {
			for _, d := range s.Departures {
				raw, err := marshalTramArrival(d)
				if err != nil {
					return err
				}
				items = append(items, raw)
			}
		}
	} else {
		for _, s := range res.Stops {
			raw, err := marshalTramStop(s)
			if err != nil {
				return err
			}
			items = append(items, raw)
		}
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderTramJSONL writes one envelope per line (CORE-01): one per stop of
// the listing, or one per passing in the departures view, each with the meta
// of the batch.
func renderTramJSONL(w io.Writer, res app.TramResult, departures bool) error {
	if departures {
		for _, s := range res.Stops {
			for _, d := range s.Departures {
				raw, err := marshalTramArrival(d)
				if err != nil {
					return err
				}
				if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, s := range res.Stops {
		raw, err := marshalTramStop(s)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
