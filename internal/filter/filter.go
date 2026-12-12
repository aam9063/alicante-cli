// Package filter holds the text folding the universal search needs: the
// pliegue of ARRANQUE §5.4 (UX-03 S3) that makes `inhabil` find `inhabiles`
// and `inhàbils`. It is a contract package like model or deadline: pure
// functions, no network, no clock, no storage.
package filter

import (
	"strings"
	"unicode"
)

// foldMap maps the accented Latin letters of Spanish and Valencian to their
// plain form (the standard library has no normalization package). Upper-case
// variants are handled by ToLower first; combining marks of already
// decomposed letters are dropped below. The trade-off — search folds,
// display keeps the original text — is the same one the local store applies
// to its FTS index.
var foldMap = map[rune]rune{
	'à': 'a', 'á': 'a', 'â': 'a', 'ä': 'a', 'ã': 'a',
	'è': 'e', 'é': 'e', 'ê': 'e', 'ë': 'e',
	'ì': 'i', 'í': 'i', 'î': 'i', 'ï': 'i',
	'ò': 'o', 'ó': 'o', 'ô': 'o', 'ö': 'o', 'õ': 'o',
	'ù': 'u', 'ú': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n', 'ý': 'y', 'ÿ': 'y', 'š': 's', 'ž': 'z',
}

// Fold returns s folded for matching: lower-case, without accents or
// diacritics. `inhabil`, `Inhábiles` and `inhàbils` share the folded stem,
// so a plain query reaches every spelling (UX-03 S3).
func Fold(s string) string {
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

// tokens splits a query into folded tokens: only letters and digits survive,
// so punctuation of the query can never widen or narrow a match by accident.
func tokens(query string) []string {
	return strings.FieldsFunc(Fold(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// Match reports whether every token of the query appears (folded) in one of
// the searchable texts of an entry — the alias, the name and the description
// of a command, for example. The token test is a substring test, so
// `inhabil` finds `inhabiles` by pliegue, not by equality. An empty query
// matches nothing: the caller answers a missing text before calling.
func Match(query string, texts ...string) bool {
	queryTokens := tokens(query)
	if len(queryTokens) == 0 {
		return false
	}
	haystack := make([]string, 0, len(texts))
	for _, text := range texts {
		if f := Fold(text); f != "" {
			haystack = append(haystack, f)
		}
	}
	joined := strings.Join(haystack, " ")
	for _, token := range queryTokens {
		if !matchesAtWordStart(joined, token) {
			return false
		}
	}
	return true
}

// matchesAtWordStart reports whether token appears in haystack starting a
// word. A prefix is what a person typing expects: `inhabil` finds «inhábiles»
// and `cita` does not drag in «Licitaciones» from the middle of a word.
func matchesAtWordStart(haystack, token string) bool {
	for offset := 0; ; {
		i := strings.Index(haystack[offset:], token)
		if i < 0 {
			return false
		}
		at := offset + i
		if at == 0 || !isWordRune(rune(haystack[at-1])) {
			return true
		}
		offset = at + 1
	}
}

// isWordRune reports whether r belongs to a word, so a match after it is not
// the start of one.
func isWordRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == 'ñ'
}
