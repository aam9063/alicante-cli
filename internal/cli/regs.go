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

// This file holds the body of the `regs` row (alias `normativa`, NORM-01):
// the listing of municipal regulations (`regs list`). The row answers bare
// (`alicante normativa`) and on the nested path of §5.1
// (`alicante regs list`); both run the same body. It reads its flags, asks
// the use-case layer of internal/app (never the source packages, AGENTS
// §5.1) and renders the result: readable lines by default, the §6.1
// envelope with --json, one envelope per line with --jsonl. `regs show`,
// `regs search`, `regs drafts` and `regs sync` arrive with NORM-02/NORM-03.

// registerRegsBody attaches the real body of the `regs` row: the row-level
// flags of §5.1 (persistent, so the nested `regs list` path inherits them)
// and the RunE that answers. The `list` subcommand is hidden: the index
// presents the row `normativa` and this file's help, not a subcommand tree.
func registerRegsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = regsLong
	// The subcommands of the row live under the row's own group, so the help
	// of `regs` lists them and P-14 stays satisfied (a visible command always
	// belongs to a group).

	fs := cmd.PersistentFlags()
	fs.String("area", "", "solo las normas de esta área del portal (el slug, por ejemplo hacienda)")
	fs.String("kind", "", "filtra por tipo: ordenanza_fiscal, ordenanza, reglamento, estatutos, instruccion, criterio_urbanistico, decreto, otra")
	fs.Int("year", 0, "solo normas de este año (el listado todavía no lleva fechas de publicación)")
	cmd.RunE = b.runRegsList
	list := &cobra.Command{
		Use:    "list",
		Short:  "Listado de ordenanzas, reglamentos y ordenanzas fiscales",
		Hidden: true,
		RunE:   b.runRegsList,
	}
	// The three subcommands are hidden like `list`: the index presents the row
	// `normativa` and its help names the forms, so a subcommand tree never
	// competes with the grouped index (P-14).
	show := &cobra.Command{
		Use:    "show ID",
		Short:  "Una norma del índice local, completa o un artículo",
		Hidden: true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.New(errs.TypeUsage, "Indica la norma: `alicante normativa show normativa-92`. Ejecuta `alicante normativa sync` si el índice está vacío.")
			}
			return nil
		},
		RunE: b.runRegsShow,
	}
	show.Flags().Int("article", 0, "muestra solo este artículo (por su número)")
	sync := &cobra.Command{
		Use:    "sync",
		Short:  "Descarga e indexa la normativa (incremental por sha256)",
		Hidden: true,
		RunE:   b.runRegsSync,
	}
	search := &cobra.Command{
		Use:    "search TEXTO",
		Short:  "Busca en el texto de las normas indexadas",
		Hidden: true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.New(errs.TypeUsage, "Indica el texto a buscar: `alicante normativa search \"terrazas ruido\"`.")
			}
			return nil
		},
		RunE: b.runRegsSearch,
	}
	drafts := &cobra.Command{
		Use:    "drafts",
		Short:  "Proyectos de reglamentos y su fase de tramitación",
		Hidden: true,
		RunE:   b.runRegsDrafts,
	}
	cmd.AddCommand(list, show, sync, search, drafts)
}

// regsLong is the help text of the row: what it answers today and what the
// next tasks of the wave add.
const regsLong = `Ordenanzas, reglamentos y ordenanzas fiscales del Ayuntamiento.

  alicante regs list [--area SLUG] [--kind TIPO] [--year AAAA]
  alicante regs show ID [--article N] [--offline]
  alicante regs sync [--refresh]
  alicante regs search TEXTO [--kind TIPO] [--area SLUG] [--limit N]
  alicante regs drafts [--refresh]

El listado sale del portal con su tipo en dos niveles (tipo y subtipo, la
taxonomía del portal). La ficha completa —el texto de cada artículo, el
órgano y la fecha de aprobación y la referencia del BOP— se lee del PDF: la
rellena ` + "`regs sync`" + `, que descarga e indexa de forma incremental (salta lo
que ya tiene el mismo sha256) y respeta el Crawl-delay de 10 segundos del
portal. Mientras una norma no tenga la referencia del boletín sale marcada
«unverified_publication: true», porque la versión oficial es la publicada.

La búsqueda va sobre ese índice, sin red: pliega acentos y mayúsculas, filtra
por tipo y por área, y cada acierto trae el fragmento y el comando que abre el
artículo. Si el índice está vacío lo dice y propone ` + "`regs sync`" + `.

` + "`regs drafts`" + ` lista los proyectos de reglamentos y su fase de tramitación
(consulta previa, exposición pública, aprobación inicial o definitiva) desde
la página de iniciativas normativas, con el plazo que la exposición pública
lleva y el enlace de cada fase; se entrega entero, sin filtros."`

// runRegsList runs the body: query flags in, use case out, render to stdout.
func (b *builder) runRegsList(c *cobra.Command, _ []string) error {
	q, err := regsQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.Regs(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderRegsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderRegsEnvelope(w, res)
	}
	return renderRegsText(w, res)
}

// regsQuery reads the flags of the command into the use-case query. The
// source keeps its cache inside the process (P-06), so in a fresh CLI
// process --offline can never serve anything: the honest answer is a usage
// error that says so.
func regsQuery(c *cobra.Command) (app.RegsQuery, error) {
	q := app.RegsQuery{}
	var err error
	if q.Area, err = c.Flags().GetString("area"); err != nil {
		return q, usageFlag(err)
	}
	if q.Kind, err = c.Flags().GetString("kind"); err != nil {
		return q, usageFlag(err)
	}
	if q.Year, err = c.Flags().GetInt("year"); err != nil {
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
		return q, errs.New(errs.TypeUsage, "El listado de normativa no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	// The listing publishes no dates (SPIKE-03 §3), so a date window cannot
	// filter anything: answering it with the whole corpus and exit 0 would be
	// a silent no-op, which is exactly what this command refuses elsewhere.
	for _, name := range []string{"since", "until"} {
		value, flagErr := c.Flags().GetString(name)
		if flagErr != nil {
			return q, usageFlag(flagErr)
		}
		if strings.TrimSpace(value) != "" {
			return q, errs.Newf(errs.TypeUsage,
				"La opción --%s no puede filtrar nada: el listado de normativa no publica fechas. Usa --year cuando la norma lleve año, o espera a que la referencia y la fecha salgan del PDF (NORM-03).", name)
		}
	}
	return q, nil
}

// regsCount is the count phrase of the header with Spanish agreement.
func regsCount(n int) string {
	if n == 1 {
		return "1 norma"
	}
	return fmt.Sprintf("%d normas", n)
}

// regsKindLabels are the readable Spanish words of the Regulation kinds of
// ARRANQUE §4.
var regsKindLabels = map[model.RegulationKind]string{
	model.KindOrdenanzaFiscal: "ordenanza fiscal",
	model.KindOrdenanza:       "ordenanza",
	model.KindReglamento:      "reglamento",
	model.KindEstatutos:       "estatutos",
	model.KindInstruccion:     "instrucción",
	model.KindCriterioUrb:     "criterio urbanístico",
	model.KindDecreto:         "decreto",
	model.KindOtra:            "otra norma",
}

// regsSubkindLabels are the readable Spanish words of the subkinds this
// source answers.
var regsSubkindLabels = map[string]string{
	"impuesto":              "impuesto",
	"tasa":                  "tasa",
	"precio_publico":        "precio público",
	"contribucion_especial": "contribución especial",
}

// regsTypeLine renders the type of a norm: the kind, the subtype when the
// taxonomy gives it and the area when the listing came from one area page.
func regsTypeLine(norm model.Regulation) string {
	line := regsKindLabels[norm.Kind]
	if norm.Subkind != nil {
		if label, ok := regsSubkindLabels[*norm.Subkind]; ok {
			line += " · " + label
		} else {
			line += " · " + *norm.Subkind
		}
	}
	if norm.Area != nil {
		line += " · área " + *norm.Area
	}
	return line
}

// renderRegsText writes the readable output: header with the count, one
// block per norm (title, type line and the PDF of the ficha when the source
// gives it) and a footer with the source, the freshness and the P-05 notice.
// The model carries no per-norm URL (ARRANQUE §4), so the block never prints
// the listing address as if it were the norm's own page.
func renderRegsText(w io.Writer, res app.RegsResult) error {
	if _, err := fmt.Fprintf(w, "Normativa municipal · %s\n\n", regsCount(len(res.Norms))); err != nil {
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
		if _, err := fmt.Fprintf(w, "    %s\n", regsTypeLine(norm)); err != nil {
			return err
		}
		if norm.PDFURL != nil {
			if _, err := fmt.Fprintf(w, "    %s\n\n", *norm.PDFURL); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintln(w); err != nil {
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

// marshalReg encodes one regulation without HTML escaping, so titles and
// URLs with «&» or comillas stay readable in the JSON contract.
func marshalReg(norm model.Regulation) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(norm); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderRegsEnvelope writes the §6.1 response of the listing.
func renderRegsEnvelope(w io.Writer, res app.RegsResult) error {
	norms := make([]json.RawMessage, 0, len(res.Norms))
	for _, norm := range res.Norms {
		b, err := marshalReg(norm)
		if err != nil {
			return err
		}
		norms = append(norms, b)
	}
	return output.JSON(w, output.Envelope{Data: norms, Meta: res.Meta})
}

// renderRegsJSONL writes one envelope per line (CORE-01).
func renderRegsJSONL(w io.Writer, res app.RegsResult) error {
	for _, norm := range res.Norms {
		b, err := marshalReg(norm)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// runRegsShow answers `regs show ID [--article N]` (T4): the norm the local
// index holds, whole or one of its articles.
func (b *builder) runRegsShow(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	article, err := c.Flags().GetInt("article")
	if err != nil {
		return usageFlag(err)
	}
	offline, err := c.Flags().GetBool("offline")
	if err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.RegsShow(context.Background(), app.RegsShowQuery{ID: args[0], Article: article, Offline: offline})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderRegsShowJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderRegsShowEnvelope(w, res)
	}
	return renderRegsShowText(w, res)
}

// runRegsSync answers `regs sync` (T3): the walk that fills the local index.
func (b *builder) runRegsSync(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.RegsSyncQuery{}
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.RegsSync(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderRegsSyncJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderRegsSyncEnvelope(w, res)
	}
	return renderRegsSyncText(w, res)
}

// renderRegsShowText writes the readable answer: the norm with its reference,
// the whole text or the article asked, and the reminder that the bulletin is
// the official version (P-05).
func renderRegsShowText(w io.Writer, res app.RegsShowResult) error {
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
	if res.Article != nil {
		if err := writeArticle(w, *res.Article); err != nil {
			return err
		}
	} else {
		if len(norm.Articles) == 0 {
			if _, err := fmt.Fprintln(w, "    El texto de esta norma no se pudo partir en artículos."); err != nil {
				return err
			}
		}
		for _, article := range norm.Articles {
			if err := writeArticle(w, article); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · Portal del Ayuntamiento · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// writeArticle writes one article of a norm: its number, its path when the
// source gave one, and its text.
func writeArticle(w io.Writer, article model.Article) error {
	number := "s/n"
	if article.Number != "" {
		number = article.Number
	}
	heading := ""
	if article.Heading != nil {
		heading = " " + *article.Heading
	}
	if _, err := fmt.Fprintf(w, "\n  Artículo %s%s\n", number, heading); err != nil {
		return err
	}
	if len(article.Path) > 0 {
		if _, err := fmt.Fprintf(w, "    (%s)\n", strings.Join(article.Path, " › ")); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "    %s\n", strings.TrimSpace(article.Text))
	return err
}

// regsReferenceLine names the publication the source verified, or says it is
// still unverified (P-05).
func regsReferenceLine(norm model.Regulation) string {
	if norm.Bulletin != nil {
		line := string(norm.Bulletin.Name)
		if norm.Bulletin.Number != nil {
			line += " nº " + *norm.Bulletin.Number
		}
		if norm.Bulletin.Date != nil {
			line += ", de " + spanishDate(norm.Bulletin.Date.Time())
		}
		return line
	}
	return "Referencia de publicación sin verificar: la versión oficial es la del boletín."
}

// renderRegsShowEnvelope writes the §6.1 envelope of the norm.
func renderRegsShowEnvelope(w io.Writer, res app.RegsShowResult) error {
	body, err := marshalRegulation(res.Norm)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderRegsShowJSONL writes one envelope per line: the norm when the answer
// is the whole norm, the article when one was asked.
func renderRegsShowJSONL(w io.Writer, res app.RegsShowResult) error {
	var body json.RawMessage
	var err error
	if res.Article != nil {
		body, err = marshalArticle(*res.Article)
	} else {
		body, err = marshalRegulation(res.Norm)
	}
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderRegsSyncText writes what the walk did: the counts and the courtesy
// notice of the crawl delay.
func renderRegsSyncText(w io.Writer, res app.RegsSyncResult) error {
	if _, err := fmt.Fprintf(w, "Índice de normativa · %d normas vistas\n\n", res.Total); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  Descargadas: %d\n  Saltadas (ya estaban): %d\n  Fallidas: %d\n\n", res.Downloaded, res.Skipped, res.Failed); err != nil {
		return err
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

// marshalRegulation encodes one norm without HTML escaping.
func marshalRegulation(norm model.Regulation) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(norm); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// marshalArticle encodes one article without HTML escaping.
func marshalArticle(article model.Article) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(article); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderRegsSyncEnvelope writes the §6.1 envelope of the sync counts.
func renderRegsSyncEnvelope(w io.Writer, res app.RegsSyncResult) error {
	body, err := json.Marshal(regsSyncPayload{Total: res.Total, Downloaded: res.Downloaded, Skipped: res.Skipped, Failed: res.Failed})
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderRegsSyncJSONL writes the sync counts as one line.
func renderRegsSyncJSONL(w io.Writer, res app.RegsSyncResult) error {
	body, err := json.Marshal(regsSyncPayload{Total: res.Total, Downloaded: res.Downloaded, Skipped: res.Skipped, Failed: res.Failed})
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// regsSyncPayload is the JSON body of a sync answer.
type regsSyncPayload struct {
	Total      int `json:"total"`
	Downloaded int `json:"downloaded"`
	Skipped    int `json:"skipped"`
	Failed     int `json:"failed"`
}

// runRegsSearch answers `regs search TEXTO [--kind] [--area]` (NORM-04): the
// local full-text search over the articles the sync indexed.
func (b *builder) runRegsSearch(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.RegsSearchQuery{Text: args[0]}
	var err error
	if q.Kind, err = c.Flags().GetString("kind"); err != nil {
		return usageFlag(err)
	}
	if q.Area, err = c.Flags().GetString("area"); err != nil {
		return usageFlag(err)
	}
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	// The common flags that cannot narrow a full-text search are refused, not
	// ignored: a silent no-op would answer as if the filter had been applied.
	for _, name := range []string{"grep", "since", "until"} {
		if value, flagErr := c.Flags().GetString(name); flagErr == nil && strings.TrimSpace(value) != "" {
			return errs.Newf(errs.TypeUsage, "La opción --%s no filtra la búsqueda local: el índice no guarda fechas ni hace falta un segundo filtro de texto, porque el texto a buscar es el argumento. Usa `regs search TEXTO --kind` o `--area`.", name)
		}
	}
	if year, flagErr := c.Flags().GetInt("year"); flagErr == nil && year != 0 {
		return errs.New(errs.TypeUsage, "La opción --year no filtra la búsqueda local: el índice de artículos no guarda el año de la norma. Usa `--kind` o `--area`.")
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.RegsSearch(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderRegsSearchJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderRegsSearchEnvelope(w, res)
	}
	return renderRegsSearchText(w, res)
}

// renderRegsSearchText writes one block per hit: the norm, the article and
// the fragment around the match, so the person sees where it says it.
func renderRegsSearchText(w io.Writer, res app.RegsSearchResult) error {
	if _, err := fmt.Fprintf(w, "Búsqueda en normativa · %s\n\n", regsHitsCount(len(res.Hits))); err != nil {
		return err
	}
	if len(res.Hits) == 0 {
		if _, err := fmt.Fprintln(w, "Sin artículos que digan eso en el índice local."); err != nil {
			return err
		}
	}
	for i, hit := range res.Hits {
		if _, err := fmt.Fprintf(w, "%2d  %s · artículo %s\n", i+1, hit.Title, hit.Number); err != nil {
			return err
		}
		if hit.Heading != "" {
			if _, err := fmt.Fprintf(w, "    %s\n", hit.Heading); err != nil {
				return err
			}
		}
		if hit.Path != "" {
			if _, err := fmt.Fprintf(w, "    (%s)\n", hit.Path); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    %s\n", hit.Fragment); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    alicante normativa show %s --article %s\n\n", hit.RegulationID, hit.Number); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · índice local · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// regsHitsCount is the count phrase with Spanish agreement.
func regsHitsCount(n int) string {
	if n == 1 {
		return "1 artículo"
	}
	return fmt.Sprintf("%d artículos", n)
}

// renderRegsSearchEnvelope writes the §6.1 envelope of the hits.
func renderRegsSearchEnvelope(w io.Writer, res app.RegsSearchResult) error {
	items, err := marshalRegsHits(res.Hits)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderRegsSearchJSONL writes one hit per line.
func renderRegsSearchJSONL(w io.Writer, res app.RegsSearchResult) error {
	for _, hit := range res.Hits {
		body, err := marshalRegsHit(hit)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// regsHitJSON is the JSON shape of one hit: the norm and article it points
// at, plus the fragment.
type regsHitJSON struct {
	RegulationID string `json:"regulation_id"`
	Title        string `json:"title"`
	Kind         string `json:"kind"`
	Area         string `json:"area"`
	Article      string `json:"article"`
	Heading      string `json:"heading"`
	Path         string `json:"path"`
	Fragment     string `json:"fragment"`
}

// marshalRegsHit encodes one hit without HTML escaping.
func marshalRegsHit(hit app.RegsHit) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(regsHitJSON{
		RegulationID: hit.RegulationID,
		Title:        hit.Title,
		Kind:         hit.Kind,
		Area:         hit.Area,
		Article:      hit.Number,
		Heading:      hit.Heading,
		Path:         hit.Path,
		Fragment:     hit.Fragment,
	}); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// marshalRegsHits encodes every hit of an answer.
func marshalRegsHits(hits []app.RegsHit) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, 0, len(hits))
	for _, hit := range hits {
		body, err := marshalRegsHit(hit)
		if err != nil {
			return nil, err
		}
		out = append(out, body)
	}
	return out, nil
}

// regsDraftStageLabels are the readable Spanish words of the DraftStage
// vocabulary of ARRANQUE §4.
var regsDraftStageLabels = map[model.DraftStage]string{
	model.StageConsultaPrevia:       "consulta previa",
	model.StageExposicionPublica:    "exposición pública",
	model.StageAprobacionInicial:    "aprobación inicial",
	model.StageAprobacionDefinitiva: "aprobación definitiva",
}

// regsDraftsCount is the count phrase of the header with Spanish agreement.
func regsDraftsCount(n int) string {
	if n == 1 {
		return "1 iniciativa"
	}
	return fmt.Sprintf("%d iniciativas", n)
}

// runRegsDrafts runs the body of `regs drafts` (NORM-05): the listing of
// iniciativas normativas, delivered whole in page order, with its cache
// flags. The filters the other commands accept cannot narrow this one: the
// listing carries no data they could match, so they are refused instead of
// silently ignored.
func (b *builder) runRegsDrafts(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	for _, name := range []string{"area", "kind", "year", "grep", "limit", "since", "until"} {
		flag := c.Flags().Lookup(name)
		if flag != nil && flag.Changed {
			return errs.Newf(errs.TypeUsage, "La opción --%s no filtra los proyectos de reglamentos: el listado de iniciativas se entrega completo, en el orden de la página.", name)
		}
	}
	offline, err := c.Flags().GetBool("offline")
	if err != nil {
		return usageFlag(err)
	}
	if offline {
		return errs.New(errs.TypeUsage, "El listado de iniciativas no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	refresh, err := c.Flags().GetBool("refresh")
	if err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	res, err := a.RegsDrafts(context.Background(), app.RegsDraftsQuery{Refresh: refresh})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderRegsDraftsJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderRegsDraftsEnvelope(w, res)
	}
	return renderRegsDraftsText(w, res)
}

// renderRegsDraftsText writes the readable answer (T3): one block per
// iniciativa with its title, its current stage, the deadline when the source
// gives it and the link of the phase, plus the footer with the source, the
// freshness and the P-05 notice.
func renderRegsDraftsText(w io.Writer, res app.RegsDraftsResult) error {
	if _, err := fmt.Fprintf(w, "Proyectos de reglamentos · %s\n\n", regsDraftsCount(len(res.Drafts))); err != nil {
		return err
	}
	if len(res.Drafts) == 0 {
		if _, err := fmt.Fprintln(w, "Sin proyectos de reglamentos en el listado."); err != nil {
			return err
		}
	}
	for i, draft := range res.Drafts {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, draft.Title); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    fase %s · %s\n", regsDraftStageLine(draft.Stage), regsDraftDeadlineLine(draft.Deadline)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", draft.URL); err != nil {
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

// regsDraftStageLine renders the stage of a draft with the label of the §4
// vocabulary; a stage outside the table is not answerable and names itself.
func regsDraftStageLine(stage model.DraftStage) string {
	if label, ok := regsDraftStageLabels[stage]; ok {
		return label
	}
	return string(stage)
}

// regsDraftDeadlineLine renders the day the source gives for the exposición
// pública phase —the BOP that announces it—, never as if it were the end of
// the allegatio period the listing does not publish (P-04).
func regsDraftDeadlineLine(deadline *model.Date) string {
	if deadline == nil {
		return "sin fecha de exposición pública en el listado"
	}
	return "convocatoria de exposición pública: BOP del " + spanishDate(deadline.Time()) + " (el fin del plazo no lo publica el listado)"
}

// marshalDraft encodes one draft without HTML escaping, so titles and URLs
// with «&» or comillas stay readable in the JSON contract.
func marshalDraft(draft model.DraftRegulation) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(draft); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderRegsDraftsEnvelope writes the §6.1 response of the listing.
func renderRegsDraftsEnvelope(w io.Writer, res app.RegsDraftsResult) error {
	drafts := make([]json.RawMessage, 0, len(res.Drafts))
	for _, draft := range res.Drafts {
		b, err := marshalDraft(draft)
		if err != nil {
			return err
		}
		drafts = append(drafts, b)
	}
	return output.JSON(w, output.Envelope{Data: drafts, Meta: res.Meta})
}

// renderRegsDraftsJSONL writes one envelope per line (CORE-01).
func renderRegsDraftsJSONL(w io.Writer, res app.RegsDraftsResult) error {
	for _, draft := range res.Drafts {
		b, err := marshalDraft(draft)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
