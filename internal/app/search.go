package app

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/filter"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/normativa"
)

// This file holds the use case of the universal search (UX-03): one ordered
// answer over the two indexes that exist today — the command index the
// composition root wires and the article FTS `regs sync` fills — plus the
// honest notice of the scopes that have no index yet. It never touches the
// network: both blocks are local (S4, S6).

// The types here are the app's own view of the answer (no model or schema
// change): a hit needs fields the model does not carry — the index row, the
// shortcut number, the block — so the view keeps them.

// SearchCommand is one entry of the command index the search matches over:
// the display name the index shows, the command behind it with its Spanish
// aliases and its description, and the group, the shortcut and the row of
// the index the entry comes from.
type SearchCommand struct {
	// Key is the display name of the index row this entry comes from (the
	// word a person types from the index).
	Key string
	// Name is the English name of the command (§5.1).
	Name string
	// Aliases are the Spanish aliases of the command (D-01).
	Aliases []string
	// Short is the one-line description of the command.
	Short string
	// Group is the title of the index group the row belongs to.
	Group string
	// Number is the TUI shortcut of the row; zero means the row has none.
	Number int
	// Row is the index row the entry belongs to: its keys joined in the
	// order the index shows them.
	Row string
}

// The two blocks of the answer, in the order the list carries them.
const (
	SearchHitCommand = "command"
	SearchHitArticle = "article"
)

// SearchHit is one line of the ordered answer. A hit is either a command
// (Type command, the command fields filled) or an article (Type article,
// the article fields filled); the fields of the other block stay empty.
type SearchHit struct {
	Type string `json:"type"`
	// Command hit: the display name of the index row, the English name of
	// the command, the row, the group, the shortcut number and the
	// description.
	Key     string   `json:"key"`
	Name    string   `json:"name"`
	Row     string   `json:"row"`
	Group   string   `json:"group"`
	Number  int      `json:"shortcut"`
	Aliases []string `json:"aliases"`
	Short   string   `json:"description"`
	// Article hit: the norm and the article it points at, with the
	// fragment around the match.
	RegulationID string `json:"regulation_id"`
	Title        string `json:"title"`
	Kind         string `json:"kind"`
	Area         string `json:"area"`
	Article      string `json:"article"`
	Heading      string `json:"heading"`
	Path         string `json:"path"`
	Fragment     string `json:"fragment"`
}

// SearchResult holds the ordered hits and the meta of the answer (§6.1).
// Text is the text the query carried, trimmed: the header of the readable
// answer shows it.
type SearchResult struct {
	Text string
	Hits []SearchHit
	Meta output.Meta
}

// SearchQuery is the query of `search TEXT [--in BLOQUES]` (§5.1, UX-03).
type SearchQuery struct {
	// Text is what the person types; an empty text is a usage error.
	Text string
	// In narrows the answer to some blocks of the closed vocabulary of
	// §5.1; empty means every block with an index (commands and regs).
	In []string
	// Limit caps the number of hits; zero means no cap.
	Limit int
}

// searchScopes is the closed vocabulary of `--in` in §5.1 order. The first
// two are the blocks that have an index today; the rest are accepted and
// answered with the honest notice, because promising them would be a no-op
// or a false promise (S4).
var searchScopes = []string{"commands", "regs", "procedures", "jobs", "notices", "council"}

// searchIndexedScopes are the blocks the search really runs.
var searchIndexedScopes = []string{"commands", "regs"}

// searchMissingLabels name the scopes without an index in the honest notice,
// in the same order as the vocabulary.
var searchMissingLabels = map[string]string{
	"procedures": "los trámites",
	"jobs":       "las oposiciones",
	"notices":    "los edictos",
	"council":    "los plenos",
}

// Search answers the universal search (UX-03): the command index matched
// with the pliegue of internal/filter, then the local article FTS, in one
// ordered list. The `--in` values outside the closed vocabulary are usage
// errors; the scopes without an index are named in the notice, never
// pretended searched.
func (a *App) Search(_ context.Context, q SearchQuery) (SearchResult, error) {
	if strings.TrimSpace(q.Text) == "" {
		return SearchResult{}, errs.New(errs.TypeUsage, "Falta el texto a buscar: `alicante search \"terrazas ruido\"`.")
	}
	if q.Limit < 0 {
		return SearchResult{}, limitError()
	}
	scopes, err := searchScopesOf(q.In)
	if err != nil {
		return SearchResult{}, err
	}
	var missing []string
	var missingLabels []string
	articleSearched := false
	articleHits := 0
	for _, scope := range scopes {
		if label, ok := searchMissingLabels[scope]; ok {
			missing = append(missing, scope)
			missingLabels = append(missingLabels, label)
		}
	}

	hits := make([]SearchHit, 0, 8)

	for _, scope := range scopes {
		switch scope {
		case "commands":
			hits = append(hits, a.matchCommands(q.Text)...)
		case "regs":
			articleSearched = true
			articles, err := a.searchArticles(q.Text, q.Limit)
			if err != nil {
				return SearchResult{}, err
			}
			articleHits += len(articles)
			hits = append(hits, articles...)
		}
	}
	if q.Limit > 0 && len(hits) > q.Limit {
		hits = hits[:q.Limit]
	}

	meta := output.Meta{
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
	}
	if articleSearched {
		// The normativa block was searched: the answer names the source of
		// its index and, when the index had nothing, proposes the sync
		// that fills it (the honest empty of P-04).
		meta.Source = normativa.SourceID
		meta.SourceURL = normativa.IndexURL
	}
	var notices []string
	regsCovered := false
	for _, scope := range scopes {
		if scope == "regs" {
			regsCovered = true
		}
	}
	if len(missing) > 0 {
		notices = append(notices, searchMissingNotice(missingLabels, regsCovered))
	}
	if articleSearched && articleHits == 0 {
		notices = append(notices, regsSearchEmptyNotice)
	}
	if len(notices) > 0 {
		joined := strings.Join(notices, " ")
		meta.Notice = &joined
	}
	meta = meta.WithAge(a.now())
	return SearchResult{Text: strings.TrimSpace(q.Text), Hits: hits, Meta: meta}, nil
}

// searchScopesOf resolves --in into the ordered block list: the default is
// every block with an index; a value outside the closed vocabulary is a
// usage error that names the valid values.
func searchScopesOf(in []string) ([]string, error) {
	if len(in) == 0 {
		return append([]string{}, searchIndexedScopes...), nil
	}
	seen := map[string]bool{}
	scopes := make([]string, 0, len(in))
	for _, value := range in {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		valid := false
		for _, scope := range searchScopes {
			if value == scope {
				valid = true
				break
			}
		}
		if !valid {
			return nil, errs.Newf(errs.TypeUsage,
				"El valor %q de --in no es parte del vocabulario cerrado: los valores válidos son %s.",
				value, strings.Join(searchScopes, ", "))
		}
		if !seen[value] {
			seen[value] = true
			scopes = append(scopes, value)
		}
	}
	if len(scopes) == 0 {
		return append([]string{}, searchIndexedScopes...), nil
	}
	return scopes, nil
}

// matchCommands runs the fuzzy match of the command block (T1): the
// pliegue of mayúsculas, tildes y valenciano (internal/filter) over the
// Spanish alias, the English name and the description of every entry, in
// index order.
func (a *App) matchCommands(text string) []SearchHit {
	hits := make([]SearchHit, 0, 4)
	for _, entry := range a.searchCommands {
		texts := append([]string{entry.Key, entry.Name}, entry.Aliases...)
		texts = append(texts, entry.Short)
		if !filter.Match(text, texts...) {
			continue
		}
		hits = append(hits, SearchHit{
			Type:    SearchHitCommand,
			Key:     entry.Key,
			Name:    entry.Name,
			Row:     entry.Row,
			Group:   entry.Group,
			Number:  entry.Number,
			Aliases: append([]string{}, entry.Aliases...),
			Short:   entry.Short,
		})
	}
	return hits
}

// searchArticles runs the article block (T2): the local FTS the sync
// filled, through the same index adapter `regs search` reads.
func (a *App) searchArticles(text string, limit int) ([]SearchHit, error) {
	index, err := a.localIndex()
	if err != nil {
		return nil, err
	}
	raw, err := index.SearchArticlesIn(text, "", "", limit)
	if err != nil {
		return nil, err
	}
	hits := make([]SearchHit, 0, len(raw))
	for _, hit := range raw {
		title, kind, area, found, err := index.RegulationKindArea(hit.RegulationID)
		if err != nil {
			return nil, err
		}
		if !found {
			// A hit whose norm row is gone belongs to no answer: the index
			// is written in one transaction, so this cannot happen without
			// something having removed the row underneath.
			continue
		}
		hits = append(hits, SearchHit{
			Type:         SearchHitArticle,
			RegulationID: hit.RegulationID,
			Title:        title,
			Kind:         kind,
			Area:         area,
			Article:      hit.ArticleNumber,
			Heading:      hit.Heading,
			Path:         hit.Path,
			Fragment:     hit.Fragment,
		})
	}
	return hits, nil
}

// searchMissingNotice builds the honest notice of the scopes without an
// index yet (S4): it names what was asked and what the search does cover,
// so the answer never reads as "the plenos said nothing". The fill hint for
// the normativa index is only named when that block was searched.
func searchMissingNotice(labels []string, regsCovered bool) string {
	coverage := "los comandos y la normativa"
	if regsCovered {
		coverage += ", esta última con `alicante regs sync`"
	}
	return "Sin índice todavía: " + joinSpanish(labels) +
		" no se buscan en esta versión; el buscador solo cubre lo que tiene índice local (" + coverage + ")."
}

// joinSpanish joins the labels with Spanish agreement: "y" before the last
// one, commas between the rest.
func joinSpanish(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " y " + items[1]
	default:
		return strings.Join(items[:len(items)-1], ", ") + " y " + items[len(items)-1]
	}
}

// WithCommandIndex wires the command entries the universal search matches
// over (composition root and tests): the app's own view of the grouped
// index, derived from the real command tree.
func WithCommandIndex(entries []SearchCommand) Option {
	return func(a *App) { a.searchCommands = entries }
}
