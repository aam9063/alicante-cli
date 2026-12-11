package pdftext

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Article is one article of the a posteriori partition (SPIKE-03 §5,
// point 3): the partition never trusts the engine's structure and never
// invents a number, so an article it cannot number keeps Number nil (P-04).
type Article struct {
	// Number is the article number, nil when the partition cannot number it.
	Number *string `json:"number"`
	// Heading is the heading of the article, nil when it has none.
	Heading *string `json:"heading,omitempty"`
	// Text is the text of the article, from its header to the next one.
	Text string `json:"text"`
	// Path holds the enclosing divisions (título, capítulo, sección),
	// outermost first.
	Path []string `json:"path,omitempty"`
}

// articleHeaderRe matches the article headers of the corpus (SPIKE-03 §5,
// point 3): "Artículo 1º.-", "Artículo 2.-", "Artículo 1. Objeto.",
// "Artículo.- 7º." (the reordered shape one captured ordenanza prints) and
// "Art. 1". It is case-sensitive on purpose: a lowercase "artículo" in
// running prose is a reference to an article, not a header.
var articleHeaderRe = regexp.MustCompile(`Art(?:[íi]culo|\.)\s*(?:N[ºo°]?\s*)?(?:\s*[.-]{1,2}\s*)?(\d{1,3})[º°ª]?(\s*[.-]{1,2}\s*)?`)

// articleUnicoRe matches "Artículo único", the shape of a norm with a single
// article; the partition cannot number it, so Number stays nil (P-04).
var articleUnicoRe = regexp.MustCompile(`Artículo\s+únic[oa]\b`)

// divisionRe matches the TÍTULO / CAPÍTULO / Sección divisions the path
// tracks, with their ordinal. Case-sensitive so a lowercase mention in prose
// ("el Título II del reglamento") is not a division. The ordinal carries no
// word-boundary anchor: the Go regexp word boundary is ASCII-only and would
// reject the ordinals that end in º or ª ("Sección 1ª").
var divisionRe = regexp.MustCompile(`(T[IÍ]TULO|Título|CAP[IÍ]TULO|Capítulo|SECCI[OÓ]N|Sección)\s+(?:[IVXLCDM]{1,5}[ºª]?|[0-9]{1,3}[ºª]|PRELIMINAR)`)

// maxDivisionLabelLen bounds the label captured for one division, so a line
// that runs together cannot swallow the whole text into a path element.
const maxDivisionLabelLen = 160

// maxHeadingLen bounds the heading captured for one article, for the same
// reason.
const maxHeadingLen = 200

// maxDivisionBeforeFirstArticle is how far before the first article a
// division may sit and still open the path of the partition (the título that
// introduces the first article of the body, not a division of the index).
const maxDivisionBeforeFirstArticle = 300

// Partition splits the text of a regulation into its articles, a posteriori
// by regular expressions (SPIKE-03 §5, point 3). It keeps the run of
// consecutively numbered headers that spans the most text (the body, not the
// index that lists the same articles), tracks the TÍTULO / CAPÍTULO /
// Sección in force into each article path and never numbers an article it
// cannot number (P-04).
func Partition(text string) []Article {
	numbered := numberedHeaderCandidates(text)
	chosen := chooseArticles(numbered, len(text))
	if len(chosen) == 0 {
		chosen = unicoCandidates(text)
	}
	if len(chosen) == 0 {
		return nil
	}

	divisions := divisionsInForce(text, chosen)
	articles := make([]Article, 0, len(chosen))
	for i, c := range chosen {
		article := Article{Number: c.number}
		if c.heading != "" {
			heading := c.heading
			article.Heading = &heading
		}
		article.Text = articleText(text, c, chosen[i+1:])
		article.Path = divisions.pathAt(c.pos)
		articles = append(articles, article)
	}
	if len(articles) == 1 && articles[0].Number == nil {
		// A single unnumbered article has no path to report.
		articles[0].Path = nil
	}
	return articles
}

// headerCandidate is one article header found in the text.
type headerCandidate struct {
	number  *string
	heading string
	pos     int
	end     int
}

// numberedHeaderCandidates finds every article header that names a number
// and passes the two guards of the partition: the characters that follow the
// number must look like a heading (a digit after the number is a
// cross-reference such as "Artículo 11.3 de la Ley 7/2022"), and the heading
// must start uppercase (a lowercase fragment is prose such as "Artículo 5º
// apartado f)").
func numberedHeaderCandidates(text string) []headerCandidate {
	var out []headerCandidate
	for _, loc := range articleHeaderRe.FindAllStringSubmatchIndex(text, -1) {
		num := text[loc[2]:loc[3]]
		rest := text[loc[1]:]
		if !looksLikeHeading(rest) {
			continue
		}
		heading := headingOf(rest)
		if heading != "" && !startsUpper(heading) {
			continue
		}
		n := num
		out = append(out, headerCandidate{
			number:  &n,
			heading: heading,
			pos:     loc[0],
			end:     loc[1],
		})
	}
	return out
}

// unicoCandidates finds the "Artículo único" headers; they carry no number.
func unicoCandidates(text string) []headerCandidate {
	var out []headerCandidate
	for _, loc := range articleUnicoRe.FindAllStringIndex(text, -1) {
		rest := text[loc[1]:]
		if !looksLikeHeading(rest) {
			continue
		}
		out = append(out, headerCandidate{
			number:  nil,
			heading: headingOf(rest),
			pos:     loc[0],
			end:     loc[1],
		})
	}
	return out
}

// looksLikeHeading checks the text right after a header: skipping spaces and
// line breaks, the next rune must be a letter (a digit after the number is a
// cross-reference such as "Artículo 74.2.quáter", a dot is a broken match).
func looksLikeHeading(rest string) bool {
	i := 0
	for i < len(rest) && (rest[i] == ' ' || rest[i] == '\t' || rest[i] == '\n' || rest[i] == '\r') {
		i++
	}
	if i >= len(rest) {
		return true // the header is at the end of the text
	}
	r, _ := utf8.DecodeRuneInString(rest[i:])
	return unicode.IsLetter(r) || r == '(' || r == '¿' || r == '«' || r == '"'
}

// headingOf extracts the heading that follows a header: up to the first
// sentence end or line break, whichever comes first, within bounds. Empty
// when the header carries no heading.
func headingOf(rest string) string {
	limit := len(rest)
	for i, r := range rest {
		if r == '\n' {
			limit = i
			break
		}
		if r == '.' || r == ':' {
			// A sentence end closes the heading; the next character
			// (after optional spaces) starts the body.
			limit = i
			break
		}
		if i >= maxHeadingLen {
			limit = i
			break
		}
	}
	heading := strings.TrimSpace(rest[:limit])
	heading = strings.TrimRight(heading, ".:-· ")
	return heading
}

// startsUpper reports whether the first rune of s is an uppercase letter, so
// that a lowercase fragment of prose is not taken for a heading.
func startsUpper(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsUpper(r)
}

type runSpan struct {
	items []headerCandidate
}

// chooseArticles picks, out of every candidate header, the ones that make
// the article sequence of the norm.
//
// Two selections are tried, in order:
//
//  1. Per number, the occurrence whose text spans the most before the next
//     candidate: the body of the article spans more than the same number in
//     the index that lists it, and more than a cross-reference that quotes
//     it ("incluidas en el Artículo 13 A) C) F) H) e I)."). The chosen
//     occurrences must keep their order in the text; when a cross-reference
//     after its own article would break that order, selection 2 answers.
//
//  2. The single run of consecutively numbered headers that spans the most
//     text (the body, not the index that lists the same articles).
func chooseArticles(candidates []headerCandidate, textLen int) []headerCandidate {
	if len(candidates) == 0 {
		return nil
	}
	if chosen := selectByLongestSpan(candidates, textLen); chosen != nil {
		return chosen
	}
	return selectBestRun(candidates)
}

// candidateSpan is one candidate with the text span it opens.
type candidateSpan struct {
	candidate headerCandidate
	span      int
}

// selectByLongestSpan keeps, per number, the occurrence that spans the most
// text before the next candidate. It returns nil when the chosen occurrences
// are not in text order (a cross-reference after its own article), leaving
// the run selection to answer.
func selectByLongestSpan(candidates []headerCandidate, textLen int) []headerCandidate {
	next := make([]int, len(candidates))
	for i := range next {
		next[i] = textLen
	}
	for i := 0; i+1 < len(candidates); i++ {
		next[i] = candidates[i+1].pos
	}
	best := map[string]candidateSpan{}
	for i, c := range candidates {
		cs := candidateSpan{candidate: c, span: next[i] - c.pos}
		old, ok := best[*c.number]
		if !ok || cs.span > old.span {
			best[*c.number] = cs
		}
	}
	chosen := make([]headerCandidate, 0, len(best))
	for _, num := range sortedNumbers(best) {
		chosen = append(chosen, best[num].candidate)
	}
	for i := 1; i < len(chosen); i++ {
		if chosen[i].pos <= chosen[i-1].pos {
			return nil // the order of the text broke: cross-reference won
		}
	}
	return chosen
}

// sortedNumbers returns the keys of best sorted by their numeric value.
func sortedNumbers(best map[string]candidateSpan) []string {
	nums := make([]string, 0, len(best))
	for num := range best {
		nums = append(nums, num)
	}
	sort.Slice(nums, func(i, j int) bool {
		a, _ := strconv.Atoi(nums[i])
		b, _ := strconv.Atoi(nums[j])
		return a < b
	})
	return nums
}

// selectBestRun keeps the run of consecutively numbered headers that spans
// the most text (the body, not the index that lists the same articles; a
// restart of the numbering, for example from 1 after an index, closes the
// run).
func selectBestRun(candidates []headerCandidate) []headerCandidate {
	runs := splitRuns(candidates)
	if len(runs) == 1 {
		return runs[0].items
	}
	// The body spans more text than the index that lists it: pick the
	// widest span, and the later run on a tie.
	best := len(runs) - 1
	for i := len(runs) - 2; i >= 0; i-- {
		if bestSpan(runs[i]) > bestSpan(runs[best]) {
			best = i
		}
	}
	return runs[best].items
}

// splitRuns splits the numbered candidates into runs of strictly increasing
// numbers: each candidate that does not exceed the number of the run's tail
// opens a new run.
func splitRuns(candidates []headerCandidate) []runSpan {
	var runs []runSpan
	var current []headerCandidate
	last := -1
	for _, c := range candidates {
		num, _ := strconv.Atoi(*c.number)
		if len(current) > 0 && num <= last {
			runs = append(runs, runSpan{items: current})
			current = nil
		}
		current = append(current, c)
		last = num
	}
	return append(runs, runSpan{items: current})
}

func bestSpan(r runSpan) int {
	if len(r.items) < 2 {
		return 0
	}
	return r.items[len(r.items)-1].pos - r.items[0].pos
}

// articleText returns the text of one article: from its header to the next
// header of the winning run (or to the end of the text for the last one).
func articleText(text string, c headerCandidate, rest []headerCandidate) string {
	end := len(text)
	if len(rest) > 0 {
		end = rest[0].pos
	}
	body := text[c.end:end]
	// The heading is already reported separately; keep it in the text too,
	// the partition is faithful to the source, it does not edit it.
	return strings.TrimSpace(body)
}

// division is one TÍTULO / CAPÍTULO / Sección found in the text.
type division struct {
	pos   int
	level int // 0 título, 1 capítulo, 2 sección
	label string
}

// divisionsInForce finds the divisions of the text and prepares the path
// lookup for the chosen articles. Only divisions inside the span of the body
// count: the index lists the same division headings, and a division right
// before the first article (within the margin) opens the body.
func divisionsInForce(text string, chosen []headerCandidate) *divisionTracker {
	first := chosen[0].pos
	last := chosen[len(chosen)-1].end
	var divs []division
	for _, loc := range divisionRe.FindAllStringIndex(text, -1) {
		if loc[0] < first-maxDivisionBeforeFirstArticle || loc[0] > last {
			continue
		}
		label := divisionLabel(text, loc)
		if label == "" {
			continue
		}
		divs = append(divs, division{
			pos:   loc[0],
			level: divisionLevel(text[loc[0]:loc[1]]),
			label: label,
		})
	}
	return &divisionTracker{divisions: divs}
}

// divisionLevel classifies a division match by its first word.
func divisionLevel(match string) int {
	switch {
	case strings.HasPrefix(match, "TÍTULO") || strings.HasPrefix(match, "TITULO") || strings.HasPrefix(match, "Título"):
		return 0
	case strings.HasPrefix(match, "CAPÍTULO") || strings.HasPrefix(match, "CAPITULO") || strings.HasPrefix(match, "Capítulo"):
		return 1
	default:
		return 2
	}
}

// divisionLabel builds the label of one division: the matched heading plus
// the words that follow it in the same line, up to the next article header,
// the next division or the bounds.
func divisionLabel(text string, loc []int) string {
	end := loc[1]
	limit := loc[0] + maxDivisionLabelLen
	if limit > len(text) {
		limit = len(text)
	}
	for i := loc[1]; i < limit; i++ {
		r, _ := utf8.DecodeRuneInString(text[i:])
		if r == '\n' {
			end = i
			break
		}
	}
	if rest := articleHeaderRe.FindStringIndex(text[loc[1]:limit]); rest != nil {
		if at := loc[1] + rest[0]; at < end {
			end = at
		}
	}
	if rest := divisionRe.FindStringIndex(text[loc[1]:limit]); rest != nil && rest[0] > 0 {
		if at := loc[1] + rest[0]; at < end {
			end = at
		}
	}
	label := strings.TrimSpace(text[loc[0]:end])
	label = strings.TrimRight(label, ".: ")
	return label
}

// divisionTracker answers the path in force at one position of the text.
type divisionTracker struct {
	divisions []division
}

// pathAt returns the divisions in force at pos, outermost first: a new
// TÍTULO resets the capítulo and the sección in force; a new CAPÍTULO
// resets the sección. The answer is a fresh slice, never shared.
func (t *divisionTracker) pathAt(pos int) []string {
	stack := []string{}
	for _, d := range t.divisions {
		if d.pos > pos {
			break
		}
		switch d.level {
		case 0:
			stack = []string{d.label}
		case 1:
			if len(stack) > 1 {
				stack = stack[:1]
			}
			stack = append(stack, d.label)
		default:
			if len(stack) > 2 {
				stack = stack[:2]
			}
			stack = append(stack, d.label)
		}
	}
	if len(stack) == 0 {
		return nil
	}
	out := make([]string, len(stack))
	copy(out, stack)
	return out
}
