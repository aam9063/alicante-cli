package store

import (
	"fmt"
	"strings"
	"unicode"
)

// foldMap maps accented Latin letters used in Spanish and Valencian to their
// plain form (the standard library has no normalization package). Upper-case
// variants are handled by ToLower first; already decomposed combining marks
// are dropped below. The trade-off — search folds, display keeps the original
// text — is pinned by TestSearchFoldingTradeOffAno: S7 asks for the pliegue de
// mayúsculas, tildes y valenciano (`inhabil` encuentra `inhàbils`), so `año`
// and `ano` fold to the same token and a query finds both spellings.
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
	return db.SearchArticlesIn(query, "", "", limit)
}

// SearchArticlesIn is SearchArticles narrowed by the kind and the area of the
// norm (the filters of `regs search`): an empty filter keeps every norm. The
// narrowing runs on the stored regulation rows, so a hit never comes from a
// norm the caller did not ask for.
func (db *DB) SearchArticlesIn(query, kind, area string, limit int) ([]ArticleHit, error) {
	tokens := searchTokens(query)
	if len(tokens) == 0 {
		return nil, nil
	}
	if limit <= 0 {
		// SQLite reads LIMIT 0 as "no rows"; the documented contract of this
		// method is that zero or less means every match.
		limit = -1
	}

	rows, err := db.sql.Query(`SELECT f.regulation_id, f.article_number, a.heading, a.path, a.text
		FROM articles_fts AS f
		JOIN articles AS a
			ON a.regulation_id = f.regulation_id AND a.number = f.article_number
		WHERE articles_fts MATCH ?
			AND (? = '' OR f.regulation_id IN (SELECT id FROM regulations WHERE kind = ?))
			AND (? = '' OR f.regulation_id IN (SELECT id FROM regulations WHERE area = ?))
		ORDER BY rank
		LIMIT ?`,
		ftsQuery(tokens), kind, kind, area, area, limit)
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
		if hit.Fragment == "" {
			// The match may live only in the heading: fall back to it so a
			// hit is never reported with an empty snippet.
			hit.Fragment = fragment(hit.Heading, tokens)
		}
		hits = append(hits, hit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate search hits: %w", err)
	}
	return hits, nil
}

// fragment cuts a window of the original (not folded) text around the first
// match, so the result keeps its accents and case. The match and the window
// boundaries are located on the folded rune slice and mapped back to the
// original through src, the folded-rune → original-rune index map, so the two
// offset systems can never diverge: folding shortens the text (a precomposed
// `á` goes from 2 bytes to 1 and NFD combining marks disappear), and applying
// folded offsets to the original sliced out of range with accented text. The
// window is snapped to word boundaries and bounded to keep the output stable.
const (
	fragmentBefore = 60
	fragmentAfter  = 120
)

func fragment(text string, tokens []string) string {
	orig := []rune(text)
	folded, src := foldIndex(orig)

	best, bestLen := -1, 0
	for _, token := range tokens {
		if i := indexRunes(folded, []rune(token)); i >= 0 && (best == -1 || i < best) {
			best = i
			bestLen = len([]rune(token))
		}
	}
	if best < 0 {
		return ""
	}

	startRune := best - fragmentBefore
	if startRune > 0 {
		if space := lastIndexRune(folded[:startRune], ' '); space >= 0 {
			startRune = space + 1
		}
	} else {
		startRune = 0
	}

	endRune := best + bestLen + fragmentAfter
	end := len(orig)
	if endRune < len(folded) {
		if space := indexRune(folded[endRune:], ' '); space >= 0 {
			endRune += space
		}
		end = src[endRune]
	}
	return strings.TrimSpace(string(orig[src[startRune]:end]))
}

// foldIndex folds orig rune by rune (the same per-rune transform as foldText)
// and returns the folded runes together with src, where src[k] is the index
// in orig of the rune that produced folded[k]. Combining marks disappear from
// folded and get no entry, which is exactly what keeps the two offset systems
// aligned.
func foldIndex(orig []rune) (folded []rune, src []int) {
	folded = make([]rune, 0, len(orig))
	src = make([]int, 0, len(orig))
	for i, r := range orig {
		r = unicode.ToLower(r)
		if unicode.Is(unicode.Mn, r) {
			continue // combining mark of an already decomposed letter
		}
		if plain, ok := foldMap[r]; ok {
			r = plain
		}
		folded = append(folded, r)
		src = append(src, i)
	}
	return folded, src
}

// indexRunes returns the rune index of the first occurrence of needle in hay,
// or -1. Every offset here is a rune index, so a match can never be located
// on byte offsets that cut a multi-byte rune in half.
func indexRunes(hay, needle []rune) int {
	if len(needle) == 0 {
		return 0
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// indexRune and lastIndexRune are rune-slice searches for word-boundary
// snapping; a space is a single rune, so its index never depends on encoding.
func indexRune(rs []rune, r rune) int {
	for i := range rs {
		if rs[i] == r {
			return i
		}
	}
	return -1
}

func lastIndexRune(rs []rune, r rune) int {
	for i := len(rs) - 1; i >= 0; i-- {
		if rs[i] == r {
			return i
		}
	}
	return -1
}
