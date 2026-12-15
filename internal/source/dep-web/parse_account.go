package depweb

// This file parses the sign-up procedure page (alta como usuario
// registrado en la Concejalía de Deportes, the captured shape of
// testdata/dep-web/alta-usuario.html). The page publishes the facts of the
// handoff: the platform of gestiones, what it allows, the exclusion of
// entities, the ten in-person sign-up points and the documentation to
// present. It never names a person (owner's decision 2026-12-15): the
// documentation lines name document types, never holders, and the capture
// keeps the institutional e-mail scrubbed, so nothing here could re-emit
// one.

import (
	"regexp"
	"strings"
	"time"
)

// Account is the parsed trámite sheet: the facts of the handoff, verbatim.
type Account struct {
	// PlatformURL is the gestiones platform the sheet links, the handoff
	// URL of `sports account`.
	PlatformURL string
	// Allows are the gestiones the platform allows, the <li> items the
	// sheet lists under «En concreto permite».
	Allows []string
	// EntitiesExcluded is the sentence the sheet publishes about who can
	// use the platform: it is not enabled for sport entities.
	EntitiesExcluded string
	// Points are the ten in-person sign-up points, in page order.
	Points []string
	// Documentation is the block «Documentación a presentar» line by line
	// (adult, minor, élite athlete, clubs), as the page writes it.
	Documentation []string
	// ClubsNote is what the sheet tells clubs and entities: ask the
	// central offices.
	ClubsNote string
	// SHA256 is the identity of the body the sheet was parsed from.
	SHA256 string
	// SourceURL, RetrievedAt, Stale and FromCache are the freshness data
	// of the fetch (P-08).
	SourceURL   string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// nodeTypeAccount is the marker of a trámite sheet.
var nodeTypeAccount = regexp.MustCompile(`node-type-tramites`)

// platformLink is the gestiones platform the sheet links.
var platformLink = regexp.MustCompile(`href="(https://w2\.alicante\.es/ciudadano/[^"]*)"`)

// betweenOf builds a bounded reader: the text between two literal markers
// of the body, first occurrence, end excluded.
func betweenOf(body []byte, start, end string) string {
	s := string(body)
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	s = s[i+len(start):]
	if end != "" {
		if j := strings.Index(s, end); j >= 0 {
			s = s[:j]
		}
	}
	return s
}

// listItemsOf collapses the <li> items of one segment.
var listItemReg = regexp.MustCompile(`(?s)<li[^>]*>(.*?)</li>`)

func listItemsOf(segment string) []string {
	out := make([]string, 0, 8)
	for _, m := range listItemReg.FindAllStringSubmatch(segment, -1) {
		if text := collapse([]byte(m[1])); text != "" {
			out = append(out, text)
		}
	}
	return out
}

// sentenceOf returns the sentence of the collapsed body that carries the
// marker: the markup of the page breaks the phrase (the rule of the
// exclusion sits inside strong tags), so the search runs on the collapsed
// text and the sentence is bounded by the full stops around the marker.
func sentenceOf(body []byte, marker string) string {
	text := collapse(body)
	i := strings.Index(text, marker)
	if i < 0 {
		return ""
	}
	start := 0
	if j := strings.LastIndex(text[:i], ". "); j >= 0 {
		start = j + 2
	}
	end := len(text)
	if j := strings.Index(text[i:], "."); j >= 0 {
		end = i + j + 1
	}
	return strings.TrimSpace(text[start:end])
}

// documentationStart and documentationEnd bound the block the page writes
// about the documents to present.
const (
	documentationStart = "Documentación a presentar:"
	documentationEnd   = "Información complementaria"
)

// clubsMarker bounds the clubs line inside the documentation block.
const clubsMarker = "Clubes Deportivos y otras entidades:"

// parseAccount parses the trámite sheet into its raw shape. A body without
// the trámite shape stops with source_changed (P-04).
func parseAccount(body []byte) (Account, error) {
	if !nodeTypeAccount.Match(body) {
		return Account{}, changed("la ficha de alta ya no es un trámite (node-type-tramites)")
	}
	acc := Account{}
	if m := platformLink.FindSubmatch(body); m != nil {
		acc.PlatformURL = strings.TrimSuffix(collapse(m[1]), "/") + "/"
	}
	acc.Allows = listItemsOf(betweenOf(body, "En concreto permite", "¿QUIÉN"))
	if len(acc.Allows) == 0 {
		return Account{}, changed("la ficha de alta ya no lleva la lista de gestiones de la plataforma")
	}
	acc.EntitiesExcluded = sentenceOf(body, "no está habilitada para su utilización por parte de entidades")
	acc.Points = listItemsOf(betweenOf(body, "Puntos de Tramitación", "Documentación a presentar"))
	if len(acc.Points) == 0 {
		return Account{}, changed("la ficha de alta ya no lleva sus puntos de tramitación")
	}
	doc := betweenOf(body, documentationStart, documentationEnd)
	if doc == "" {
		return Account{}, changed("la ficha de alta ya no lleva su documentación")
	}
	acc.Documentation = richLines([]byte(doc))
	acc.ClubsNote = afterMarker(doc, clubsMarker)
	return acc, nil
}

// afterMarker collapses the text that follows one marker of the block, up
// to the end of the paragraph that carries it.
func afterMarker(block, marker string) string {
	i := strings.Index(block, marker)
	if i < 0 {
		return ""
	}
	rest := block[i+len(marker):]
	return strings.TrimSpace(collapse([]byte(rest)))
}
