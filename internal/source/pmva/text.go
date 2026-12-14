package pmva

// This file holds the text helpers the three parsers share: the split of a
// rich-text fragment into its published lines and the cleanup of one
// published value. Every served string keeps the source's own wording
// byte for byte (P-04): tags become line breaks, entities are decoded and
// whitespace runs fold into single spaces, nothing else.

import (
	"html"
	"regexp"
	"strings"
)

// blockTag and inlineTag split the markup of a rich-text field: block
// elements open a new line of the answer, inline elements are dropped so
// their text stays joined to the sentence it belongs to.
var (
	blockTag  = regexp.MustCompile(`(?i)<(/?)(p|li|ul|ol|div|h[1-6]|br|tr|table)\b[^>]*/?>`)
	inlineTag = regexp.MustCompile(`<[^>]*>`)
)

// wsRuns folds the whitespace runs the markup carries into single spaces.
var wsRuns = regexp.MustCompile(`\s+`)

// richLines splits the rich text of one field into its lines: block
// elements are the line boundaries, inline tags are dropped, and empty
// lines (a `<p> </p>` of layout) are dropped, because they carry no text
// the answer means.
func richLines(block []byte) []string {
	text := blockTag.ReplaceAll(block, []byte("\n"))
	text = inlineTag.ReplaceAll(text, nil)
	lines := make([]string, 0, 16)
	for _, raw := range strings.Split(string(text), "\n") {
		line := strings.TrimSpace(wsRuns.ReplaceAllString(collapse(raw), " "))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// collapse decodes the entities of a captured value, drops the tags it may
// embed and folds the whitespace runs (including the &nbsp; the labels
// carry) into single spaces.
func collapse(s string) string {
	text := strings.ReplaceAll(html.UnescapeString(string(s)), "\u00a0", " ")
	return strings.TrimSpace(wsRuns.ReplaceAllString(inlineTag.ReplaceAllString(text, ""), " "))
}

// publishedMeta is the og:updated_time stamp the two HTML pages carry.
var publishedMeta = regexp.MustCompile(`<meta property="og:updated_time" content="([^"]+)"`)
