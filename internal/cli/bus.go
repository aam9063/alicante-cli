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

// This file holds the body of the `bus` row (MOV-01): the stops, the
// scheduled times and the routes of the urban bus, out of the GTFS of the
// NAP dataset 1392. The row answers bare with the list of its subcommands
// and on `bus stops`, `bus arrivals --stop PARADA` and `bus route CODIGO`
// (hidden, like the ones of `places`: the index presents the row and the
// help names the forms, P-14). It reads its flags, asks the use-case layer
// of internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable fichas by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl. The invent-nothing rule runs inside the
// source and the use case; this body only renders.

// registerBusBody attaches the real body of the `bus` row: the family root
// refuses to answer without a subcommand, and the three subcommands carry
// the bodies (MOV-01).
func registerBusBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = busLong
	cmd.RunE = b.runBusRoot
	stops := &cobra.Command{
		Use:    "stops",
		Short:  "Paradas del bus urbano con las líneas que pasan por cada una",
		Hidden: true,
		RunE:   b.runBusStops,
	}
	arrivals := &cobra.Command{
		Use:    "arrivals",
		Short:  "Próximos horarios de una parada, según el horario publicado",
		Hidden: true,
		RunE:   b.runBusArrivals,
	}
	arrivals.Flags().String("stop", "", "la parada: el identificador que lista `bus stops`, o un texto que case con un solo nombre")
	arrivals.Flags().String("at", "", "hora de referencia HH:MM para los próximos (por defecto, la del reloj)")
	route := &cobra.Command{
		Use:    "route CODIGO",
		Short:  "Una línea del bus con las paradas que sirve",
		Hidden: true,
		RunE:   b.runBusRoute,
	}
	cmd.AddCommand(stops, arrivals, route)
}

// busLong is the help text of the row: what it answers and how.
const busLong = `El bus urbano: paradas, horarios programados y rutas.

  alicante bus stops [--grep TEXTO] [--limit N] [--json] [--jsonl]
  alicante bus arrivals --stop PARADA [--at HH:MM] [--limit N] [--json] [--jsonl]
  alicante bus route CODIGO [--limit N] [--json] [--jsonl]

El horario lo publica Vectalia / UTE MIA en el NAP (conjunto 1392
«Autobuses urbanos de Alicante») bajo la regla de atribución «Powered by
MITRAMS»: la credencial viaja por la variable de entorno ALICANTE_NAP_TOKEN,
nunca en la línea de comandos.

  stops      lista las paradas con las líneas que pasan por cada una
  arrivals   los próximos de una parada para el día de servicio, desde la
             hora de referencia; --stop es el identificador de la parada
             (o un texto que case con un solo nombre) y --at HH:MM fija la
             hora de referencia (por defecto, la del reloj)
  route      una línea con las paradas que sirve, en el orden del horario

El NAP no publica GTFS-Realtime: los horarios son los publicados, no
llegadas en tiempo real, y el aviso de la respuesta lo dice. No se calculan
retrasos ni posiciones, y lo que el horario no publica no se inventa.`

// runBusRoot answers the bare `bus` row: without a subcommand the body
// refuses with the list; an unknown one names itself (§5.2, exit 2).
func (b *builder) runBusRoot(c *cobra.Command, args []string) error {
	if len(args) > 0 {
		return errs.Newf(errs.TypeUsage, "Subcomando desconocido: «bus %s». Los subcomandos de bus son: stops, arrivals y route.", args[0])
	}
	return errs.New(errs.TypeUsage, "Elige un subcomando: `bus stops`, `bus arrivals --stop PARADA` o `bus route CODIGO`. Ejecuta `alicante help bus` para el detalle.")
}

// runBusStops runs the body of `bus stops`: query flags in, use case out,
// render to stdout.
func (b *builder) runBusStops(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := busStopsQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.BusStops(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderBusStopsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderBusStopsEnvelope(w, res)
	}
	return renderBusStopsText(w, res)
}

// runBusArrivals runs the body of `bus arrivals`.
func (b *builder) runBusArrivals(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := busArrivalsQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.BusArrivals(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderBusArrivalsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderBusArrivalsEnvelope(w, res)
	}
	return renderBusArrivalsText(w, res)
}

// runBusRoute runs the body of `bus route`.
func (b *builder) runBusRoute(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	if len(args) != 1 {
		return errs.New(errs.TypeUsage, "Indica la línea: `bus route CODIGO` (el nombre corto de la línea, o el código de ruta del horario). Los códigos salen en `bus stops`.")
	}
	q, err := busRouteQuery(c)
	if err != nil {
		return err
	}
	q.Route = args[0]
	a := newApp(b.version)
	res, err := a.BusRoute(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderBusRouteJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderBusRouteEnvelope(w, res)
	}
	return renderBusRouteText(w, res)
}

// busStopsQuery reads the flags of `bus stops`. The view serves a listing of
// the timetable, so the date-window flags cannot change anything and the
// cache flags beyond --refresh cannot either: refusing them is the house
// answer to a silent no-op.
func busStopsQuery(c *cobra.Command) (app.BusStopsQuery, error) {
	q := app.BusStopsQuery{}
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
	if err := busRefuseFlags(c, "since", "until", "stop", "at", "route"); err != nil {
		return q, err
	}
	if err := busRefuseOffline(c); err != nil {
		return q, err
	}
	return q, nil
}

// busArrivalsQuery reads the flags of `bus arrivals`.
func busArrivalsQuery(c *cobra.Command) (app.BusArrivalsQuery, error) {
	q := app.BusArrivalsQuery{}
	var err error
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
	if q.Stop == "" {
		return q, errs.New(errs.TypeUsage, "Indica la parada: `bus arrivals --stop PARADA` (el identificador que lista `bus stops`).")
	}
	if err := busRefuseFlags(c, "since", "until", "grep", "route"); err != nil {
		return q, err
	}
	if err := busRefuseOffline(c); err != nil {
		return q, err
	}
	return q, nil
}

// busRouteQuery reads the flags of `bus route`.
func busRouteQuery(c *cobra.Command) (app.BusRouteQuery, error) {
	q := app.BusRouteQuery{}
	var err error
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit < 0 {
		return q, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if err := busRefuseFlags(c, "since", "until", "grep", "stop", "at", "route"); err != nil {
		return q, err
	}
	if err := busRefuseOffline(c); err != nil {
		return q, err
	}
	return q, nil
}

// busRefuseFlags refuses the flags of the row that cannot apply to the
// subcommand the caller chose: a silent no-op is not a house answer (§5.2).
// The tram-specific names (stop, at, route) belong to no subcommand here,
// so they are refused the same way.
func busRefuseFlags(c *cobra.Command, names ...string) error {
	for _, name := range names {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return errs.Newf(errs.TypeUsage, "La opción --%s no se aplica a esta vista de bus: mira qué lee cada subcomando en `alicante help bus`.", name)
		}
	}
	return nil
}

// busRefuseOffline refuses --offline: the timetable has no persistent cache
// (one two-step flow per window, kept in the process memory only), so in a
// fresh CLI process --offline can never serve anything (same answer the
// `tram` row gives).
func busRefuseOffline(c *cobra.Command) error {
	if flag := c.Flags().Lookup("offline"); flag != nil && flag.Changed {
		return errs.New(errs.TypeUsage, "El horario del bus no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return nil
}

// busCount is the count phrase of the header with Spanish agreement.
func busCount(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %s", n, what)
}

// busZone renders the zone of one stop; null is the absence the feed
// publishes, not a guess (P-04).
func busZone(zone *string) string {
	if zone == nil {
		return "sin zona"
	}
	return "zona " + *zone
}

// busLines renders the lines of one stop for the readable output.
func busLines(routes []app.BusRoute) string {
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

// renderBusStopsText writes the readable listing of `bus stops`: header with
// the count, one block per stop with its lines and zone, footer with the
// attribution and the freshness.
func renderBusStopsText(w io.Writer, res app.BusStopsResult) error {
	if _, err := fmt.Fprintf(w, "Paradas del bus urbano · %s\n\n", busCount(len(res.Stops), "paradas")); err != nil {
		return err
	}
	if len(res.Stops) == 0 {
		if _, err := fmt.Fprintln(w, "Sin paradas con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, s := range res.Stops {
		if _, err := fmt.Fprintf(w, "%2d  %s · id %s · %s · %s\n", i+1, oneLine(s.Name), s.ID, busZone(s.Zone), busLines(s.Routes)); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// renderBusArrivalsText writes the readable answer of `bus arrivals`: the
// stop asked for and its next scheduled times, each with the schedule time,
// the line and the headsign. An empty answer names its reason: a day
// without service, or departures that are all behind the reference hour.
func renderBusArrivalsText(w io.Writer, res app.BusArrivalsResult) error {
	if _, err := fmt.Fprintf(w, "Próximos del bus según el horario publicado · %s · %s\n\n", oneLine(res.Stop.Name), busCount(len(res.Departures), "salidas")); err != nil {
		return err
	}
	if len(res.Departures) > 0 {
		for _, d := range res.Departures {
			if _, err := fmt.Fprintf(w, "    %s  línea %s → %s\n", d.DepartureTime, d.Line, d.Headsign); err != nil {
				return err
			}
		}
		if res.Truncated {
			if _, err := fmt.Fprintln(w, "    … lista cortada por --limit: hay más salidas en el horario."); err != nil {
				return err
			}
		}
	} else if res.NoServiceToday {
		if _, err := fmt.Fprintln(w, "Hoy no hay servicio en esta parada según el calendario del horario."); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintln(w, "No quedan más salidas en el horario de hoy."); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// renderBusRouteText writes the readable answer of `bus route`: the line,
// its stops in the order the timetable traverses them, and the footer.
func renderBusRouteText(w io.Writer, res app.BusRouteResult) error {
	name := res.Route.ShortName
	if res.Route.LongName != "" {
		name += " · " + res.Route.LongName
	}
	if _, err := fmt.Fprintf(w, "Ruta del bus urbano · %s · %s\n\n", name, busCount(len(res.Stops), "paradas")); err != nil {
		return err
	}
	if len(res.Stops) == 0 {
		if _, err := fmt.Fprintln(w, "El horario no trae paradas para esta ruta."); err != nil {
			return err
		}
	}
	for i, s := range res.Stops {
		if _, err := fmt.Fprintf(w, "%2d  %s · id %s · %s\n", i+1, oneLine(s.Name), s.ID, busZone(s.Zone)); err != nil {
			return err
		}
	}
	if res.Truncated {
		if _, err := fmt.Fprintln(w, "… lista cortada por --limit: hay más paradas en el horario."); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// marshalBusStop encodes one stop without HTML escaping, so names with «&»
// stay readable in the JSON contract.
func marshalBusStop(s app.BusStop) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// marshalBusArrival encodes one passing without HTML escaping.
func marshalBusArrival(d app.BusArrival) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(d); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderBusStopsEnvelope writes the §6.1 response of the listing.
func renderBusStopsEnvelope(w io.Writer, res app.BusStopsResult) error {
	items := make([]json.RawMessage, 0, len(res.Stops))
	for _, s := range res.Stops {
		raw, err := marshalBusStop(s)
		if err != nil {
			return err
		}
		items = append(items, raw)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderBusStopsJSONL writes one envelope per line (CORE-01).
func renderBusStopsJSONL(w io.Writer, res app.BusStopsResult) error {
	for _, s := range res.Stops {
		raw, err := marshalBusStop(s)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderBusArrivalsEnvelope writes the §6.1 response of the arrivals view:
// one arrival item per scheduled passing, each naming its stop.
func renderBusArrivalsEnvelope(w io.Writer, res app.BusArrivalsResult) error {
	items := make([]json.RawMessage, 0, len(res.Departures))
	for _, d := range res.Departures {
		raw, err := marshalBusArrival(d)
		if err != nil {
			return err
		}
		items = append(items, raw)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderBusArrivalsJSONL writes one envelope per passing (CORE-01).
func renderBusArrivalsJSONL(w io.Writer, res app.BusArrivalsResult) error {
	for _, d := range res.Departures {
		raw, err := marshalBusArrival(d)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderBusRouteEnvelope writes the §6.1 response of the route view: the
// data items are the stops of the line (each carrying the line in its
// routes), and the notice names the line served.
func renderBusRouteEnvelope(w io.Writer, res app.BusRouteResult) error {
	items := make([]json.RawMessage, 0, len(res.Stops))
	for _, s := range res.Stops {
		raw, err := marshalBusStop(s)
		if err != nil {
			return err
		}
		items = append(items, raw)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderBusRouteJSONL writes one envelope per stop of the line (CORE-01).
func renderBusRouteJSONL(w io.Writer, res app.BusRouteResult) error {
	for _, s := range res.Stops {
		raw, err := marshalBusStop(s)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
