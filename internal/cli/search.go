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
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `search` row (alias `buscar`, UX-03): the
// universal search over the two indexes that exist today — the command index
// of §5.4 and the article FTS `regs sync` fills. It reads its flags, asks
// the use-case layer of internal/app (never the store, AGENTS §5.1) and
// renders the answer: readable blocks by default, the §6.1 envelope with
// --json, one envelope per line with --jsonl. The scopes without an index
// are accepted in --in and named in the notice, never pretended searched.

// registerSearchBody attaches the real body of the `search` row.
func registerSearchBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = searchLong
	cmd.Args = func(c *cobra.Command, args []string) error {
		if len(args) != 1 {
			if len(args) > 1 {
				return errs.Newf(errs.TypeUsage, "Sobra texto: el buscador toma una sola consulta y recibió %d. Escríbela entre comillas si lleva espacios: `alicante buscar \"terrazas ruido\"`.", len(args))
			}
			return errs.New(errs.TypeUsage, "Falta el texto a buscar: `alicante search \"terrazas ruido\"`.")
		}
		return nil
	}
	cmd.Flags().String("in", "", "limita la búsqueda a algunos bloques, separados por comas: commands, regs, procedures, jobs, notices, council")
	cmd.RunE = b.runSearch
}

// searchLong is the help text of the row.
const searchLong = `Buscador universal: una sola lista con los comandos y la normativa.

  alicante search TEXTO [--in commands,regs,procedures,jobs,notices,council] [--limit N]

Los comandos se buscan por su alias en español, su nombre en inglés y su
descripción, con pliegue de mayúsculas, tildes y valenciano: ` + "`inhabil`" + `
encuentra ` + "`inhabiles`" + ` y ` + "`inhàbils`" + `. La normativa se busca en el texto de los
artículos que ` + "`regs sync`" + ` indexó, sin red, y cada acierto trae el fragmento
y el comando que abre el artículo.

Los trámites, las oposiciones, los edictos y los plenos todavía no tienen
índice local: se aceptan en ` + "`--in`" + ` y el aviso lo dice, en vez de fingir
que se buscaron. Si el índice de normativa está vacío, el aviso propone
` + "`alicante regs sync`" + `.`

// runSearch runs the body: query flags in, use case out, render to stdout.
func (b *builder) runSearch(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.SearchQuery{Text: args[0]}
	var err error
	in, err := c.Flags().GetString("in")
	if err != nil {
		return usageFlag(err)
	}
	q.In = searchScopes(in)
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return usageFlag(err)
	}
	// The common flags that cannot narrow a search whose argument is already
	// the text are refused, not ignored: a silent no-op would answer as if
	// the filter had been applied.
	for _, name := range []string{"grep", "since", "until"} {
		if value, flagErr := c.Flags().GetString(name); flagErr == nil && strings.TrimSpace(value) != "" {
			return errs.Newf(errs.TypeUsage, "La opción --%s no filtra la búsqueda: el texto a buscar es el argumento. Usa `search TEXTO --in BLOQUES` para acotar los bloques.", name)
		}
	}
	a := newApp(b.version, app.WithCommandIndex(commandIndex(b)))
	defer func() { _ = a.Close() }()
	res, err := a.Search(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSearchJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSearchEnvelope(w, res)
	}
	return renderSearchText(w, res)
}

// searchScopes splits the --in value into the blocks of the query: the
// vocabulary validation and the default live in the use case, so every
// surface that asks for the same search gets the same closed vocabulary.
func searchScopes(in string) []string {
	if strings.TrimSpace(in) == "" {
		return nil
	}
	values := strings.Split(in, ",")
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// commandIndex builds the entries the universal search matches over: one per
// display key of the grouped index of §5.4, with the group, the shortcut
// number and the row the key belongs to. The index data stays in index.go;
// this is only the projection the composition root hands to internal/app.
func commandIndex(b *builder) []app.SearchCommand {
	out := make([]app.SearchCommand, 0, 64)
	for _, g := range indexGroups {
		for _, r := range g.rows {
			row := strings.Join(r.keys, " · ")
			for _, key := range r.keys {
				c, ok := b.byDisplay[key]
				if !ok {
					// The index render already fails on a key that resolves
					// to no command; the search skips it instead of
					// failing behind a body.
					continue
				}
				out = append(out, app.SearchCommand{
					Key:     key,
					Name:    c.Name(),
					Aliases: append([]string{}, c.Aliases...),
					Short:   c.Short,
					Group:   g.title,
					Number:  r.number,
					Row:     row,
				})
			}
		}
	}
	return out
}

// searchResultsCount is the count phrase of the header with Spanish
// agreement.
func searchResultsCount(n int) string {
	if n == 1 {
		return "1 resultado"
	}
	if n == 0 {
		return "sin resultados"
	}
	return fmt.Sprintf("%d resultados", n)
}

// renderSearchText writes the readable answer: the header with the count,
// the Comandos block and the Normativa block in order, and the footer with
// the source, the freshness and the notices.
func renderSearchText(w io.Writer, res app.SearchResult) error {
	if _, err := fmt.Fprintf(w, "Búsqueda universal · «%s» · %s\n\n", res.Text, searchResultsCount(len(res.Hits))); err != nil {
		return err
	}
	if len(res.Hits) == 0 {
		if _, err := fmt.Fprintln(w, "Sin resultados."); err != nil {
			return err
		}
	}
	commands := 0
	articles := 0
	for _, hit := range res.Hits {
		switch hit.Type {
		case app.SearchHitCommand:
			commands++
			if commands == 1 {
				if _, err := fmt.Fprintln(w, "Comandos"); err != nil {
					return err
				}
			}
			if err := writeSearchCommand(w, hit, commands); err != nil {
				return err
			}
		case app.SearchHitArticle:
			articles++
			if articles == 1 {
				if _, err := fmt.Fprintln(w, "Normativa"); err != nil {
					return err
				}
			}
			if err := writeSearchArticle(w, hit, articles); err != nil {
				return err
			}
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

// writeSearchCommand writes one command hit: its display name, its group,
// its shortcut when the row has one, the row when it names more commands,
// and the description.
func writeSearchCommand(w io.Writer, hit app.SearchHit, n int) error {
	line := fmt.Sprintf("  %2d  %s · %s", n, hit.Key, hit.Group)
	if hit.Number > 0 {
		line += fmt.Sprintf(" · atajo %d", hit.Number)
	}
	if _, err := fmt.Fprintln(w, line); err != nil {
		return err
	}
	if hit.Row != hit.Key && strings.Contains(hit.Row, " · ") {
		if _, err := fmt.Fprintf(w, "    fila: %s\n", hit.Row); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "    %s\n\n", hit.Short)
	return err
}

// writeSearchArticle writes one article hit: the norm, the article, the
// fragment around the match and the command that opens it.
func writeSearchArticle(w io.Writer, hit app.SearchHit, n int) error {
	if _, err := fmt.Fprintf(w, "  %2d  %s · artículo %s\n", n, hit.Title, hit.Article); err != nil {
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
	_, err := fmt.Fprintf(w, "    alicante normativa show %s --article %s\n\n", hit.RegulationID, hit.Article)
	return err
}

// searchHitJSON is the JSON shape of one hit: the block it belongs to plus
// the fields of that block — the fields of the other block are omitted, so a
// consumer never reads empty noise across a union. It is the CLI's own shape
// of the app's own view (no model or schema change).
type searchHitJSON struct {
	Type         string   `json:"type"`
	Key          string   `json:"key,omitempty"`
	Name         string   `json:"name,omitempty"`
	Row          string   `json:"row,omitempty"`
	Group        string   `json:"group,omitempty"`
	Shortcut     int      `json:"shortcut,omitempty"`
	Aliases      []string `json:"aliases,omitempty"`
	Description  string   `json:"description,omitempty"`
	RegulationID string   `json:"regulation_id,omitempty"`
	Title        string   `json:"title,omitempty"`
	Kind         string   `json:"kind,omitempty"`
	Area         string   `json:"area,omitempty"`
	Article      string   `json:"article,omitempty"`
	Heading      string   `json:"heading,omitempty"`
	Path         string   `json:"path,omitempty"`
	Fragment     string   `json:"fragment,omitempty"`
	Open         string   `json:"open,omitempty"`
}

// marshalSearchHit encodes one hit without HTML escaping, so titles with
// «&» or comillas stay readable in the JSON contract.
func marshalSearchHit(hit app.SearchHit) (json.RawMessage, error) {
	open := ""
	if hit.Type == app.SearchHitArticle {
		open = fmt.Sprintf(openArticleCommand(), hit.RegulationID, hit.Article)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(searchHitJSON{
		Type:         hit.Type,
		Key:          hit.Key,
		Name:         hit.Name,
		Row:          hit.Row,
		Group:        hit.Group,
		Shortcut:     hit.Number,
		Aliases:      hit.Aliases,
		Description:  hit.Short,
		RegulationID: hit.RegulationID,
		Title:        hit.Title,
		Kind:         hit.Kind,
		Area:         hit.Area,
		Article:      hit.Article,
		Heading:      hit.Heading,
		Path:         hit.Path,
		Fragment:     hit.Fragment,
		Open:         open,
	}); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderSearchEnvelope writes the §6.1 envelope of the ordered hits.
func renderSearchEnvelope(w io.Writer, res app.SearchResult) error {
	items := make([]json.RawMessage, 0, len(res.Hits))
	for _, hit := range res.Hits {
		body, err := marshalSearchHit(hit)
		if err != nil {
			return err
		}
		items = append(items, body)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderSearchJSONL writes one hit per line.
func renderSearchJSONL(w io.Writer, res app.SearchResult) error {
	for _, hit := range res.Hits {
		body, err := marshalSearchHit(hit)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// openArticleCommand is the literal that opens one article of a norm, shared
// by every place that tells a person how to read the hit.
func openArticleCommand() string { return "alicante normativa show %s --article %s" }
