package cli

import (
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

// This file holds the body of the `urban` row (alias `urbanismo`, URB-01):
// the listing of the municipal urban planning regulations (T3) and the ficha
// of one norm (T2). The row answers bare (`alicante urbanismo`), on the
// nested path (`urban list`) and per ficha (`urban show SLUG`); the body
// reads its flags, asks the use-case layer of internal/app (never the source
// packages, AGENTS §5.1) and renders the result: readable lines by default,
// the §6.1 envelope with --json, one envelope per line with --jsonl.

// registerUrbanBody attaches the real body of the `urban` row: the row-level
// flag of §5.1 (persistent, so the nested `urban list` path inherits it) and
// the RunE that answers. The `list` and `show` subcommands are hidden: the
// index presents the row `urbanismo` and this file's help, not a subcommand
// tree.
func registerUrbanBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = urbanLong
	fs := cmd.PersistentFlags()
	fs.String("kind", "", "filtra por tipo: ordenanza, instruccion, criterio_urbanistico")
	// The filters the row cannot apply are registered to be refused, not
	// ignored (T3): the contents page is one page, with no area pages and no
	// dates, so the flags only exist to answer a typed usage error.
	fs.String("area", "", "no aplica: el listado urbanístico es una sola página, sin áreas")
	fs.Int("year", 0, "no aplica: el listado urbanístico no publica fechas")
	cmd.RunE = b.runUrbanList
	list := &cobra.Command{
		Use:    "list",
		Short:  "Listado de normativa urbanística y criterios",
		Hidden: true,
		RunE:   b.runUrbanList,
	}
	show := &cobra.Command{
		Use:    "show SLUG",
		Short:  "La ficha de una norma urbanística: tipo, área, servicio y PDF",
		Hidden: true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.New(errs.TypeUsage, "Indica la ficha: `alicante urbanismo show impuesto-construcciones-instalaciones-y-obras`. Ejecuta `alicante urbanismo` para ver las 33 fichas del listado.")
			}
			return nil
		},
		RunE: b.runUrbanShow,
	}
	cmd.AddCommand(list, show)
}

// urbanLong is the help text of the row.
const urbanLong = `Normativa urbanística y criterios de interpretación.

  alicante urbanismo [--kind TIPO]
  alicante urbanismo show SLUG

El listado sale de la página de contenidos del portal, con las 33 fichas de
la sección (12 ordenanzas, 14 instrucciones y 7 criterios interpretativos)
en el orden de la página, cada una con su grupo, su tipo y el enlace a su
ficha. El tipo del listado es el de la propia página (los criterios
interpretativos son la familia criterio_urbanistico); el tipo fino de dos
niveles y el PDF oficial salen en la ficha.

La referencia del BOP no sale del listado ni de la ficha: cada fila va
marcada «unverified_publication: true», porque la versión oficial de cada
norma es la publicada en el boletín. El expediente URCI de los criterios va
en el texto del listado y en la ficha.`

// runUrbanList runs the body of the listing: query flags in, use case out,
// render to stdout.
func (b *builder) runUrbanList(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := urbanQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.Urban(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderUrbanListJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderUrbanListEnvelope(w, res)
	}
	return renderUrbanListText(w, res)
}

// urbanQuery reads the flags of the listing into the use-case query. The
// common filters that cannot apply are refused, not ignored (T3): the
// contents page has no area pages and publishes no dates, so --area,
// --year, --since and --until would be silent no-ops, and the cache of the
// listing lives inside the process, so --offline cannot serve anything.
func urbanQuery(c *cobra.Command) (app.UrbanQuery, error) {
	q := app.UrbanQuery{}
	var err error
	if q.Kind, err = c.Flags().GetString("kind"); err != nil {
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
	if offline, err := c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	} else if offline {
		return q, errs.New(errs.TypeUsage, "El listado de normativa urbanística no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	for _, name := range []string{"area", "year", "since", "until"} {
		flag := c.Flags().Lookup(name)
		if flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no filtra el listado urbanístico: la página de contenidos es una sola, sin páginas de área ni fechas. Usa --kind o --grep.", name)
		}
	}
	return q, nil
}

// runUrbanShow runs the body of the ficha: one polite fetch of the ficha the
// slug asks for (T2).
func (b *builder) runUrbanShow(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	if offline, err := c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	} else if offline {
		return errs.New(errs.TypeUsage, "La ficha urbanística no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	refresh, err := c.Flags().GetBool("refresh")
	if err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	res, err := a.UrbanShow(context.Background(), app.UrbanShowQuery{Slug: args[0], Refresh: refresh})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderUrbanShowJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderUrbanShowEnvelope(w, res)
	}
	return renderUrbanShowText(w, res)
}

// urbanCount is the count phrase of the header with Spanish agreement.
func urbanCount(n int) string {
	if n == 1 {
		return "1 norma"
	}
	return fmt.Sprintf("%d normas", n)
}

// urbanGroupLabels are the names of the contents page sections, the group of
// each row, keyed by the kind the section maps onto in ARRANQUE §4.
var urbanGroupLabels = map[model.RegulationKind]string{
	model.KindOrdenanza:   "Ordenanzas",
	model.KindInstruccion: "Instrucciones",
	model.KindCriterioUrb: "Criterios interpretativos",
}

// renderUrbanListText writes the readable output: header with the count, one
// block per norm (title, group and type of the section, ficha URL) and a
// footer with the source, the freshness and the P-05 notice.
func renderUrbanListText(w io.Writer, res app.UrbanResult) error {
	if _, err := fmt.Fprintf(w, "Normativa urbanística · %s\n\n", urbanCount(len(res.Norms))); err != nil {
		return err
	}
	if len(res.Norms) == 0 {
		if _, err := fmt.Fprintln(w, "Sin normas con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, norm := range res.Norms {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, norm.Title); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    grupo %s · tipo %s\n", urbanGroupLine(norm.Kind), regsKindLabels[norm.Kind]); err != nil {
			return err
		}
		// The contents page writes one plain-text annotation per row (the BOP
		// reference, the entry into force sentence, the URCI expediente): it is
		// the only official reference the listing gives, so the readable output
		// shows it. The §4 contract has no field for it, so the JSON does not.
		if note := res.Notes[norm.ID]; note != "" {
			if _, err := fmt.Fprintf(w, "    %s\n", note); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", norm.Base.SourceURL); err != nil {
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

// urbanGroupLine renders the group of a row: the section of the contents
// page the kind came from. A kind outside the mapping is not answerable and
// names itself.
func urbanGroupLine(kind model.RegulationKind) string {
	if group, ok := urbanGroupLabels[kind]; ok {
		return group
	}
	return string(kind)
}

// renderUrbanListEnvelope writes the §6.1 response of the listing.
func renderUrbanListEnvelope(w io.Writer, res app.UrbanResult) error {
	norms := make([]json.RawMessage, 0, len(res.Norms))
	for _, norm := range res.Norms {
		b, err := marshalRegulation(norm)
		if err != nil {
			return err
		}
		norms = append(norms, b)
	}
	return output.JSON(w, output.Envelope{Data: norms, Meta: res.Meta})
}

// renderUrbanListJSONL writes one envelope per line (CORE-01).
func renderUrbanListJSONL(w io.Writer, res app.UrbanResult) error {
	for _, norm := range res.Norms {
		b, err := marshalRegulation(norm)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderUrbanShowText writes the readable answer of the ficha: the type and
// subtype, the publication reminder (P-05), the Clasificación, the service
// and the last-update day — the data the §4 model has no column for — and
// the official PDF.
func renderUrbanShowText(w io.Writer, res app.UrbanShowResult) error {
	norm := res.Norm
	if _, err := fmt.Fprintf(w, "%s\n", norm.Title); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "    %s\n", regsTypeLine(norm)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "    %s\n", regsReferenceLine(norm)); err != nil {
		return err
	}
	if len(res.Areas) > 0 {
		if _, err := fmt.Fprintf(w, "    Clasificación: %s\n", spanishJoin(res.Areas)); err != nil {
			return err
		}
	}
	if len(res.Services) > 0 {
		if _, err := fmt.Fprintf(w, "    Servicio: %s\n", spanishJoin(res.Services)); err != nil {
			return err
		}
	}
	if res.Description != "" {
		if _, err := fmt.Fprintf(w, "    Descripción: %s\n", res.Description); err != nil {
			return err
		}
	}
	if res.LastUpdate != nil {
		if _, err := fmt.Fprintf(w, "    Última actualización: %s\n", spanishDate(res.LastUpdate.Time())); err != nil {
			return err
		}
	}
	if norm.PDFURL != nil {
		if _, err := fmt.Fprintf(w, "    %s\n\n", *norm.PDFURL); err != nil {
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

// spanishJoin writes a list of names the readable way: «a» for one, «a y b»
// for two, «a, b y c» for more.
func spanishJoin(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " y " + names[1]
	default:
		return strings.Join(names[:len(names)-1], ", ") + " y " + names[len(names)-1]
	}
}

// renderUrbanShowEnvelope writes the §6.1 envelope of the ficha answer: the
// Regulation of §4, whose schema validates the row.
func renderUrbanShowEnvelope(w io.Writer, res app.UrbanShowResult) error {
	body, err := marshalRegulation(res.Norm)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderUrbanShowJSONL writes one envelope per line: the Regulation of §4.
func renderUrbanShowJSONL(w io.Writer, res app.UrbanShowResult) error {
	body, err := marshalRegulation(res.Norm)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}
