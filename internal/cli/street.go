package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `street` row (alias `calle`, DIA-03):
// the official street catalogue of the Guía Urbana. The row answers bare
// with its text argument; it reads its flags, asks the use-case layer of
// internal/app (never the source package, AGENTS §5.1) and renders the
// result: readable lines by default, the §6.1 envelope with --json, one
// envelope per line with --jsonl. An empty search is a success that says
// it found nothing (L5), never an error.

// registerStreetBody attaches the real body of the `street` row: the help
// text and the RunE that answers. The text to search is the row's only
// argument; several words join with spaces, the way the SPA's search box
// would send them.
func registerStreetBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = streetLong
	cmd.Args = func(c *cobra.Command, args []string) error {
		if len(args) == 0 {
			return errs.New(errs.TypeUsage, "Indica el texto de la vía a buscar: `alicante street <texto>`. Por ejemplo: `alicante calle mayor`.")
		}
		return nil
	}
	cmd.RunE = b.runStreet
}

// streetLong is the help text of the row: what it answers, what the
// service does not publish and where the nearby facilities come from.
const streetLong = `El callejero oficial de la Guía Urbana: busca el texto sobre el catálogo
oficial de vías de guiaurbana.alicante.es y sirve los candidatos con su
nombre oficial (en mayúsculas, tal como lo escribe el callejero) y su
código oficial, más la geometría del primer candidato: su caja en UTM
huso 30N (EPSG:25830), tal como la publica la fuente y sin convertir.

  alicante street TEXTO [--limit N] [--refresh] [--offline]
  alicante calle TEXTO --json

La Guía Urbana no publica el barrio ni el distrito de la vía, y tampoco
una relación de equipamientos cercanos: lo que la fuente no publica se
dice en la notice y no se inventa. Los equipamientos cercanos salen solo
del índice local de equipamientos que rellena ` + "`places sync`" + `, por
distancia en UTM y con un radio de 500 m sobre el trazo de la vía; con el
índice vacío lo dice y no sirve ninguno.

Una consulta sin resultados no es un error: el servicio responde con la
lista vacía y el comando sale 0 diciéndolo.`

// runStreet runs the body of `street`: query flags in, use case out,
// render to stdout.
func (b *builder) runStreet(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := streetQuery(c, args)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.Street(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderStreetJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderStreetEnvelope(w, res)
	}
	return renderStreetText(w, res)
}

// streetQuery reads the flags of the search. The text is the argument; the
// filters that cannot change the answer of the service (--grep, --since,
// --until) are refused instead of silently ignored: the search is the
// indicated text and the service already answers ranked.
func streetQuery(c *cobra.Command, args []string) (app.StreetQuery, error) {
	q := app.StreetQuery{Text: strings.Join(args, " ")}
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
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	for _, name := range []string{"grep", "since", "until"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en la búsqueda del callejero: `street` pregunta al servicio por el texto indicado y sirve lo que el servicio responde.", name)
		}
	}
	return q, nil
}

// streetCount is the count phrase of the header with Spanish agreement.
func streetCount(n int) string {
	if n == 1 {
		return "1 candidato"
	}
	return fmt.Sprintf("%d candidatos", n)
}

// streetCoord is the readable coordinate: the metres the source publishes,
// without padding and without conversion (DIA-03 L4).
func streetCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// renderStreetText writes the readable answer: header with the count, one
// line per candidate with its official code and the chosen one marked, the
// geometry block with its CRS, the nearby cross and the footer with the
// source, the freshness and the notice (P-05).
func renderStreetText(w io.Writer, res app.StreetResult) error {
	if _, err := fmt.Fprintf(w, "Callejero oficial · «%s» · %s\n\n", res.Query, streetCount(len(res.Candidates))); err != nil {
		return err
	}
	if len(res.Candidates) == 0 {
		if _, err := fmt.Fprintln(w, "El servicio no encontró ninguna vía para esa consulta."); err != nil {
			return err
		}
	}
	for i, cand := range res.Candidates {
		line := fmt.Sprintf("%2d  %s · código %s", i+1, cand.Name, cand.Code)
		if cand.Chosen {
			line += " ← geometría servida"
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	if res.Geometry != nil {
		g := res.Geometry
		if _, err := fmt.Fprintf(w, "\nGeometría de %s (%s):\n", g.Name, g.Code); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Tipo: %s · CRS: %s (%s)\n", g.GeometryType, g.CRS, g.CRSName); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Caja: E %s, N %s → E %s, N %s\n",
			streetCoord(g.Box.MinEasting), streetCoord(g.Box.MinNorthing),
			streetCoord(g.Box.MaxEasting), streetCoord(g.Box.MaxNorthing)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    %d %s · %d %s · %d %s\n",
			g.Lines, streetNoun(g.Lines, "línea", "líneas"),
			g.Points, streetNoun(g.Points, "vértice", "vértices"),
			g.Segments, streetNoun(g.Segments, "segmento", "segmentos")); err != nil {
			return err
		}
	}
	if res.Geometry != nil {
		if _, err := fmt.Fprintf(w, "\nCerca del trazo (radio 500 m, índice local de `places`):\n"); err != nil {
			return err
		}
		if len(res.Nearby) == 0 {
			if _, err := fmt.Fprintln(w, "    Sin equipamientos cercanos en el índice local."); err != nil {
				return err
			}
		}
		for _, near := range res.Nearby {
			line := fmt.Sprintf("    · %d m · %s", near.DistanceM, near.Name)
			if near.FacilityKind != nil {
				line += " (" + *near.FacilityKind + ")"
			}
			line += " · " + near.Source
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · Callejero de la Guía Urbana · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// streetNoun picks the singular or plural of a count noun, Spanish
// agreement.
func streetNoun(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

// marshalStreetItem encodes one data item without HTML escaping, so names
// with «&» or comillas stay readable in the JSON contract.
func marshalStreetItem(item any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// streetItems flattens the answer into the data items of the §6.1
// envelope: the candidates in the service's ranking, then the geometry of
// the chosen one, then the nearby facilities nearest first.
func streetItems(res app.StreetResult) ([]json.RawMessage, error) {
	items := make([]json.RawMessage, 0, len(res.Candidates)+len(res.Nearby)+1)
	for _, cand := range res.Candidates {
		body, err := marshalStreetItem(cand)
		if err != nil {
			return nil, err
		}
		items = append(items, body)
	}
	if res.Geometry != nil {
		body, err := marshalStreetItem(*res.Geometry)
		if err != nil {
			return nil, err
		}
		items = append(items, body)
	}
	for _, near := range res.Nearby {
		body, err := marshalStreetItem(near)
		if err != nil {
			return nil, err
		}
		items = append(items, body)
	}
	return items, nil
}

// renderStreetEnvelope writes the §6.1 response of the search.
func renderStreetEnvelope(w io.Writer, res app.StreetResult) error {
	items, err := streetItems(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderStreetJSONL writes one envelope per item (CORE-01).
func renderStreetJSONL(w io.Writer, res app.StreetResult) error {
	items, err := streetItems(res)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: items, Meta: res.Meta})
}
