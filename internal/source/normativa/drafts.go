package normativa

// This file parses the listing of iniciativas normativas (SRC-PROY,
// SPIKE-URB-PROY §4): the single w3.alicante.es page that carries the 65
// initiatives from the current ROP, each with its section, its four optional
// phase paragraphs and, for the ones in tramitación, the link of the project
// document. The capture in testdata/proyectos/ is the shape this parser
// answers for; a body that stops matching it stops the parse with
// source_changed instead of returning fewer entries in silence (P-04).

import (
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// DraftPhase is one phase paragraph of an initiative, in the raw shape of
// the portal (S5): the class of the paragraph, the literal sentence, the
// link and the day the text carries when it does (P-04: what the page does
// not give stays empty or nil).
type DraftPhase struct {
	// Class is the first token of the paragraph class attribute, the portal
	// class of the phase. The mapping onto the §4 stages belongs to the use
	// case; a class it does not name stops with source_changed (T2).
	Class string
	// Text is the literal sentence of the phase with the whitespace runs the
	// markup carries collapsed, as the captured entries.json preserves it.
	Text string
	// LinkURL is the href of the first link of the phase, exactly as the
	// page publishes it: unresolved, so a relative href stays relative.
	LinkURL string
	// LinkText is the visible text of that link.
	LinkText string
	// Date is the first dd/mm/yyyy of the text when it is a calendar day;
	// an incoherent day stays nil and the text keeps it verbatim (P-04).
	Date *model.Date
}

// DraftDoc is the link of the project document of an initiative in
// tramitación (T4): the URL is kept exactly as the page publishes it — the
// opaque descarga-documento.php?... included — and is never resolved or
// fetched in this task.
type DraftDoc struct {
	Title string
	URL   string
}

// DraftEntry is one initiative of the listing in the raw shape of the
// portal (S5): the two section levels of the list, the title and the phases
// in page order. The mapping onto DraftRegulation belongs to the use case
// (internal/app), not to this package.
type DraftEntry struct {
	SectionH2 string
	SectionH3 string
	Title     string
	Phases    []DraftPhase
	Docs      []DraftDoc
}

// h2Split finds the section headers of the page; the segments between two of
// them carry the cards of one section.
var h2Split = regexp.MustCompile(`(?s)<h2[^>]*>(.*?)</h2>`)

// h3Header matches the card header that opens one group of initiatives.
var h3Header = regexp.MustCompile(`(?s)<h3 class="card-header"[^>]*>(.*?)</h3>`)

// liRow splits a card segment into its initiative rows.
var liRow = regexp.MustCompile(`(?s)<li\b[^>]*>(.*?)</li>`)

// asunto matches the title of one initiative; a row without it no longer
// matches the captured shape.
var asunto = regexp.MustCompile(`(?s)<h4 class="asunto[^"]*">(.*?)</h4>`)

// phasePara matches one phase paragraph; the first class token is the
// portal class of the phase (T2) and the rest is layout.
var phasePara = regexp.MustCompile(`(?s)<p\s+class="([^"]*)"[^>]*>(.*?)</p>`)

// linkIn matches the first link of a phase paragraph or of the asunto.
var linkIn = regexp.MustCompile(`(?s)<a\s[^>]*href="([^"]*)"[^>]*>(.*?)</a>`)

// wsRuns folds the whitespace runs the markup carries into single spaces,
// the way the captured entries.json preserves the literal sentences.
var wsRuns = regexp.MustCompile(`\s+`)

// slashDay matches the dd/mm/yyyy the phase texts carry, with the boundary
// guards so a longer number never matches.
var slashDay = regexp.MustCompile(`(?:^|[^0-9])([0-9]{1,2})/([0-9]{1,2})/([0-9]{4})(?:[^0-9]|$)`)

// parseDrafts parses one listing body into its entries, in page order. The
// rows live in the cards of the sections (h2 › h3.card-header › li); every
// li of a card must carry its asunto, so a page that changed shape never
// degrades into a shorter list that looks like data (P-04). A row without
// phase paragraphs parses with no phases: what the page does not give stays
// null (S6), and the mapping of the use case decides whether it can answer.
func parseDrafts(body []byte) ([]DraftEntry, error) {
	sections := h2Split.FindAllSubmatchIndex(body, -1)
	if len(sections) == 0 {
		return nil, draftsChanged("el listado de iniciativas no lleva ninguna sección (h2)")
	}
	entries := make([]DraftEntry, 0, 65)
	rows := 0
	cards := 0
	for i, s := range sections {
		segEnd := len(body)
		if i+1 < len(sections) {
			segEnd = sections[i+1][0]
		}
		section := body[s[1]:segEnd]
		h2 := collapse(body[s[2]:s[3]])
		sectionCards := h3Header.FindAllSubmatchIndex(section, -1)
		cards += len(sectionCards)
		for j, c := range sectionCards {
			cardEnd := len(section)
			if j+1 < len(sectionCards) {
				cardEnd = sectionCards[j+1][0]
			}
			h3 := collapse(section[c[2]:c[3]])
			card := section[c[1]:cardEnd]
			for _, li := range liRow.FindAllSubmatch(card, -1) {
				rows++
				entry, err := parseDraftRow(li, rows)
				if err != nil {
					return nil, err
				}
				entry.SectionH2 = h2
				entry.SectionH3 = h3
				entries = append(entries, entry)
			}
		}
	}
	if cards == 0 {
		return nil, draftsChanged("el listado de iniciativas no lleva ninguna sección de grupos (h3.card-header)")
	}
	if rows == 0 {
		return nil, draftsChanged("el listado de iniciativas no lleva ninguna iniciativa (h4.asunto dentro de una tarjeta h3.card-header)")
	}
	return entries, nil
}

// parseDraftRow parses one li into its entry. A missing or empty asunto is a
// row that no longer matches the captured shape: the parse stops (P-04).
func parseDraftRow(li [][]byte, row int) (DraftEntry, error) {
	titleMatch := asunto.FindSubmatch(li[1])
	if titleMatch == nil {
		return DraftEntry{}, draftsChanged(fmt.Sprintf("la fila %d del listado de iniciativas no lleva su asunto (h4.asunto)", row))
	}
	title := collapse(titleMatch[1])
	if title == "" {
		return DraftEntry{}, draftsChanged(fmt.Sprintf("la fila %d del listado de iniciativas lleva el asunto vacío", row))
	}
	entry := DraftEntry{Title: title}
	for _, p := range phasePara.FindAllSubmatch(li[1], -1) {
		phase, err := parseDraftPhase(p)
		if err != nil {
			return DraftEntry{}, err
		}
		entry.Phases = append(entry.Phases, phase)
	}
	// The project document of an initiative in tramitación is the link the
	// asunto itself carries (T4): the href stays exactly as published.
	if doc := linkIn.FindSubmatch(titleMatch[1]); doc != nil {
		entry.Docs = append(entry.Docs, DraftDoc{
			Title: collapse(doc[2]),
			URL:   html.UnescapeString(string(doc[1])),
		})
	}
	return entry, nil
}

// parseDraftPhase reads one phase paragraph: its portal class, its literal
// sentence, its link and the day the text carries when it does (P-04).
func parseDraftPhase(p [][]byte) (DraftPhase, error) {
	classes := strings.Fields(string(p[1]))
	if len(classes) == 0 {
		return DraftPhase{}, draftsChanged(fmt.Sprintf("una fase del listado de iniciativas lleva una clase vacía: %q", p[1]))
	}
	text := collapse(p[2])
	phase := DraftPhase{Class: classes[0], Text: text}
	if link := linkIn.FindSubmatch(p[2]); link != nil {
		phase.LinkURL = html.UnescapeString(string(link[1]))
		phase.LinkText = collapse(link[2])
	}
	phase.Date = draftsDateOf(text)
	return phase, nil
}

// draftsDateOf returns the first dd/mm/yyyy of a phase text as a calendar
// day, parsed day-first and never reordered (T2). A day outside the calendar
// is not corrected: the answer is nil and the text keeps it verbatim (P-04).
func draftsDateOf(text string) *model.Date {
	m := slashDay.FindStringSubmatch(text)
	if m == nil {
		return nil
	}
	day, ok := slashDate(m[1], m[2], m[3])
	if !ok {
		return nil
	}
	return &day
}

// collapse decodes the entities of a captured value, drops the tags it may
// embed and folds the whitespace runs the markup carries into single
// spaces, the way the captured entries.json preserves the literal sentences
// (P-04).
func collapse(b []byte) string {
	return strings.TrimSpace(wsRuns.ReplaceAllString(stripTags(html.UnescapeString(string(b))), " "))
}

// draftsChanged is the source_changed error of the initiatives listing
// (exit 7): a page that changed shape is a finding for a person, never a
// shorter answer.
func draftsChanged(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: el listado de iniciativas ya no responde como antes.")
	e.Detail = detail
	return e
}
