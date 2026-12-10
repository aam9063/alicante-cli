package store

import (
	"fmt"
	"strings"
	"unicode"
)

// foldMap maps accented Latin letters used in Spanish and Valencian to their
// plain form (the standard library has no normalization package). Upper-case
// variants are handled by ToLower first; already decomposed combining marks
// are dropped below.
var foldMap = map[rune]rune{
	'à': 'a', 'á': 'a', 'â': 'a', 'ä': 'a', 'ã': 'a',
	'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e',
	'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i',
	'ò': 'o', 'ó': 'o', 'ô': 'o', 'ö': 'o', 'õ': 'o',
	'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n', 'ý': 'y', 'ÿ': 'y', 'š': 's', 'ž': 'z',
}

// foldText folds a text for indexing and querying: lower-case, without
// accents or diacritics. `inhabil` and `inhàbils` fold to the same token, so
// a plain query finds the Valencian spelling (ARRANQUE §5.4).
func foldText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		r = unicode.ToLower(r)
		if unicode.Is(unicode.Mn, r) {
			continue // combining mark of an already decomposed letter
		}
		if plain, ok := foldMap[r]; ok {
			r = plain
		}
		b.WriteRune(r)
	}
	return b.String()
}

// searchTokens splits a query into folded, FTS-safe tokens. Only letters and
// digits survive, so the tokens cannot inject FTS5 query syntax.
func searchTokens(query string) []string {
	return strings.FieldsFunc(foldText(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// ftsQuery builds an implicit-AND FTS5 prefix query from the tokens: every
// token must match a token that starts with it, so `inhabil` finds
// `inhàbils` (folded to `inhabils`).
func ftsQuery(tokens []string) string {
	parts := make([]string, len(tokens))
	for i, token := range tokens {
		parts[i] = token + "*"
	}
	return strings.Join(parts, " ")
}

// SearchArticles runs an FTS5 query over the article index and returns the
// hits, best first. Every query token must match (implicit AND). A limit of
// zero or less returns all matches.
func (db *DB) SearchArticles(query string, limit int) ([]ArticleHit, error) {
	tokens := searchTokens(query)
	if len(tokens) == 0 {
		return nil, nil
	}

	rows, err := db.sql.Query(`SELECT f.regulation_id, f.article_number, a.heading, a.path, a.text
		FROM articles_fts AS f
		JOIN articles AS a
			ON a.regulation_id = f.regulation_id AND a.number = f.article_number
		WHERE articles_fts MATCH ?
		ORDER BY rank
		LIMIT ?`,
		ftsQuery(tokens), limit)
	if err != nil {
		return nil, fmt.Errorf("store: search articles: %w", err)
	}
	defer rows.Close()

	var hits []ArticleHit
	for rows.Next() {
		var (
			hit  ArticleHit
			text string
		)
		if err := rows.Scan(&hit.RegulationID, &hit.ArticleNumber, &hit.Heading, &hit.Path, &text); err != nil {
			return nil, fmt.Errorf("store: scan search hit: %w", err)
		}
		hit.Fragment = fragment(text, tokens)
		hits = append(hits, hit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate search hits: %w", err)
	}
	return hits, nil
}

// fragment cuts a window of the original (not folded) text around the first
// match, so the result keeps its accents and case. The window is snapped to
// word boundaries and bounded to keep the output stable.
const (
	fragmentBefore = 60
	fragmentAfter  = 120
)

func fragment(text string, tokens []string) string {
	folded := foldText(text)
	best := -1
	bestLen := 0
	for _, token := range tokens {
		if i := strings.Index(folded, token); i >= 0 && (best == -1 || i < best) {
			best = i
			bestLen = len(token)
		}
	}
	if best < 0 {
		return ""
	}

	start := best - fragmentBefore
	if start > 0 {
		if space := strings.LastIndexByte(folded[:start], ' '); space >= 0 {
			start = space + 1
		}
	} else {
		start = 0
	}
	end := best + bestLen + fragmentAfter
	if end >= len(text) {
		end = len(text)
	} else if space := strings.IndexByte(folded[end:], ' '); space >= 0 {
		end += space
	}
	return strings.TrimSpace(text[start:end])
}
