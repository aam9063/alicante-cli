package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `air` row (alias `aire`, ENV-01): the air
// quality readings of the Alicante stations the open data portal of the
// Generalitat publishes (RVVCCA network). It reads its flags, asks the
// use-case layer of internal/app (never the source packages, AGENTS §5.1)
// and renders the result: readable fichas grouped by station by default,
// the §6.1 envelope with --json, one envelope per line with --jsonl. The
// invent-nothing rule (S5) runs inside the source and the use case; this
// body only renders.

// registerAirBody attaches the real body of the `air` row: the common flags
// of §5.2 plus its own --station.
func registerAirBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = airLong
	cmd.Flags().String("station", "", "una sola estación, por código (03014006) o nombre")
	cmd.RunE = b.runAir
}

// airLong is the help text of the row: what it answers and how.
const airLong = `La calidad del aire en las estaciones de Alicante.

  alicante air [--station CODIGO|NOMBRE] [--json] [--jsonl]
  alicante aire           (atajo en español)

Lee las mediciones por hora de la red de vigilancia y control de la
contaminación atmosférica de la Generalitat (RVVCCA), publicadas en su portal
de datos abiertos con licencia CC-BY: la página municipal de calidad del aire
solo describe el servicio, las lecturas no las publica el Ayuntamiento.
Por defecto se sirven las estaciones de Alicante (03014*): las tres
municipales (El Pla, Florida Babel, Rabassa) y las del Puerto.

  --station  una sola estación, por código (03014006) o nombre

El dato es provisional: lo valida más tarde el Centro de Control de la red.
La hora es la solar que publica la fuente (hh:mm), no la hora local de
verano; fecha y hora van tal cual. Los parámetros llegan tal como la red los
mide (contaminantes y meteorología: NO2, O3, PM10, Temp., H.Rel. ...), con
la unidad y la banda de índice («color») que ella misma da. Una hora sin
dato no entra: la fuente la marca «Sin datos» y la respuesta solo lleva
lecturas con valor.`

// runAir runs the body: query flags in, use case out, render to stdout.
func (b *builder) runAir(c *cobra.Command, _ []string) error {
	q, err := airQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Air(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderAirJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderAirEnvelope(w, res)
	}
	return renderAirText(w, res)
}

// airQuery reads the flags of the command into the use-case query. --offline
// is refused before anything reaches the wire: this source has no persistent
// cache, so --offline can never serve anything (§5.2, as `budget` does).
func airQuery(c *cobra.Command) (app.AirQuery, error) {
	q := app.AirQuery{}
	var err error
	if q.Station, err = c.Flags().GetString("station"); err != nil {
		return q, usageFlag(err)
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	offline, err := c.Flags().GetBool("offline")
	if err != nil {
		return q, usageFlag(err)
	}
	if offline {
		// --offline can never serve anything: the honest answer is a usage
		// error (§5.2), not a misleading network failure.
		return q, errs.New(errs.TypeUsage, "La calidad del aire no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// airStation is one group of the readable render: a station and its
// readings, in the order the source publishes the hours (the file lists
// them from the newest one back).
type airStation struct {
	code     string
	name     string
	readings []app.AirReading
}

// airStations groups the readings by station, sorted by station code; the
// readings keep the order the source publishes within each station.
func airStations(readings []app.AirReading) []airStation {
	index := map[string]int{}
	var groups []airStation
	for _, r := range readings {
		i, ok := index[r.StationCode]
		if !ok {
			i = len(groups)
			index[r.StationCode] = i
			groups = append(groups, airStation{code: r.StationCode, name: r.StationName})
		}
		groups[i].readings = append(groups[i].readings, r)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].code < groups[j].code })
	return groups
}

// renderAirText writes the readable output of §5.4/UX-04: a one-line header
// with the counts, one block per station, and a footer with the attribution
// the reuse conditions demand (S7), the freshness, and the provisional and
// solar-time caveats of the source (S3/S5).
func renderAirText(w io.Writer, res app.AirResult) error {
	groups := airStations(res.Readings)
	if _, err := fmt.Fprintf(w, "Calidad del aire · %s de %s\n\n", airCount(len(res.Readings)), stationCount(len(groups))); err != nil {
		return err
	}
	if len(res.Readings) == 0 {
		if _, err := fmt.Fprintln(w, "Sin lecturas de calidad del aire con los filtros indicados."); err != nil {
			return err
		}
	}
	for _, g := range groups {
		if _, err := fmt.Fprintf(w, "%s (%s)\n", oneLine(g.name), g.code); err != nil {
			return err
		}
		for _, r := range g.readings {
			if _, err := fmt.Fprintf(w, "   %s %s · %s (%s) · %s %s · banda %s\n", r.Date, r.Time, oneLine(r.ParameterID), oneLine(r.ParameterDescription), r.Value, oneLine(r.Unit), oneLine(r.Color)); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w, ""); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "Lecturas provisionales (valida el Centro de Control de la red) · la hora es la solar que publica la fuente")
	return err
}

// airCount is the count phrase of the header with Spanish agreement: one
// lectura, zero and more are N lecturas.
func airCount(n int) string {
	if n == 1 {
		return "1 lectura"
	}
	return strconv.Itoa(n) + " lecturas"
}

// stationCount is the station phrase of the header with Spanish agreement.
func stationCount(n int) string {
	if n == 1 {
		return "1 estación"
	}
	return strconv.Itoa(n) + " estaciones"
}

// marshalAir encodes one reading without HTML escaping, so descriptions
// with «<» (Partículas en Suspensión (< 2,5 µm)) stay readable in the JSON
// contract.
func marshalAir(r app.AirReading) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(r); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderAirEnvelope writes the §6.1 response: one envelope with the
// normalized readings and the meta block.
func renderAirEnvelope(w io.Writer, res app.AirResult) error {
	items := make([]json.RawMessage, 0, len(res.Readings))
	for _, r := range res.Readings {
		raw, err := marshalAir(r)
		if err != nil {
			return err
		}
		items = append(items, raw)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderAirJSONL writes one envelope per line (CORE-01): every line carries
// one reading and the meta of the batch.
func renderAirJSONL(w io.Writer, res app.AirResult) error {
	for _, r := range res.Readings {
		raw, err := marshalAir(r)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
