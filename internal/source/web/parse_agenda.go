package web

// This file parses the municipal agenda of the portal (SPIKE-02 §7): the
// view-agenda page at /es/agenda, which composes three quicktab blocks
// (hoy, semana, mes) of event teasers grouped by category. The capture in
// testdata/sede/agenda.html is the shape this parser answers for. The
// machine-readable dates live in the content attribute of the
// date-display-start/end spans; the hours are free text kept as published
// (P-04).

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
)

// blockAnchor matches the opening of one of the three quicktab blocks the
// page composes (SPIKE-02 §7): hoy, semana and mes. The id attribute is the
// stable boundary of each block; the class list is Drupal chrome.
var blockAnchor = regexp.MustCompile(`id="block-views-agenda-block-agenda-(hoy|semana|mes)"`)

// agendaRowStart matches the start of one event row inside a block.
var agendaRowStart = regexp.MustCompile(`<div class="views-row views-row-\d+ views-row-(?:odd|even)[^"]*">`)

// categoryHeading matches the category h2 the events sit under inside a
// block («Arte», «Escena», «Ocio», «Otros»…).
var categoryHeading = regexp.MustCompile(`(?s)<h2>([^<]+)</h2>`)

// teaser matches the node teaser div of one event and its canonical alias
// (SPIKE-02 §7): the about attribute the page writes on the node wrapper.
var teaser = regexp.MustCompile(`<div\s+about="([^"]+)"[^>]*id="node-agenda-[0-9]+`)

// agendaTitle matches the title link of the teaser (SPIKE-02 §7).
var agendaTitle = regexp.MustCompile(`(?s)<h3><a href="[^"]*"[^>]*>(.*?)</a></h3>`)

// agendaDescription matches the teaser description field, when the row
// carries one.
var agendaDescription = regexp.MustCompile(`(?s)field-name-field-agenda-descripcion.*?<div class="field-item[^"]*">(.*?)</div>`)

// The free-text hour fields (SPIKE-02 §7): « - 10:00 h», «a 21:30 h»,
// whatever text the editor writes.
var (
	agendaStartHour = regexp.MustCompile(`(?s)field-name-field-agenda-hora-inicio.*?<div class="field-item[^"]*">(.*?)</div>`)
	agendaEndHour   = regexp.MustCompile(`(?s)field-name-field-agenda-hora-fin.*?<div class="field-item[^"]*">(.*?)</div>`)
)

// The machine-readable instants of the date range (SPIKE-02 §7): the content
// attribute of the date-display spans, the only place the page writes
// ISO-8601 dates. A single-day event publishes date-display-single instead of
// a range, and that one day is its start with no end.
var (
	startsAt     = regexp.MustCompile(`date-display-start"[^>]*content="([^"]+)"`)
	endsAt       = regexp.MustCompile(`date-display-end"[^>]*content="([^"]+)"`)
	singleDateAt = regexp.MustCompile(`date-display-single"[^>]*content="([^"]+)"`)
)

// parseAgenda parses one agenda body into its events, in page order with the
// duplicated teasers (an event inside more than one block) kept once.
// retrievedAt stamps every event and sourceURL is the canonical URL for the
// attribution (P-05). A body without any agenda block, or a row that has a
// teaser but no title, stops the parse with source_changed.
func parseAgenda(body []byte, retrievedAt time.Time, sourceURL string) ([]model.Event, error) {
	blocks := blockAnchor.FindAllSubmatchIndex(body, -1)
	if len(blocks) == 0 {
		return nil, changed("la página no declara ningún bloque de agenda (hoy, semana, mes)")
	}
	events := make([]model.Event, 0, 32)
	seen := map[string]bool{}
	for b, loc := range blocks {
		end := len(body)
		if b+1 < len(blocks) {
			end = blocks[b+1][0]
		}
		block := body[loc[0]:end]
		rows := agendaRowStart.FindAllSubmatchIndex(block, -1)
		for r, rloc := range rows {
			rowEnd := len(block)
			if r+1 < len(rows) {
				rowEnd = rows[r+1][0]
			}
			row := block[rloc[0]:rowEnd]
			tm := teaser.FindSubmatch(row)
			if tm == nil {
				// The view also opens chrome rows no teaser belongs to; a
				// row without a teaser is not an event and carries nothing
				// to read.
				continue
			}
			t := agendaTitle.FindSubmatch(row)
			if t == nil {
				return nil, changed(fmt.Sprintf("un evento de la agenda (bloque %s) no lleva título", string(body[loc[2]:loc[3]])))
			}
			href := html.UnescapeString(string(tm[1]))
			event := model.Event{
				Base: model.Base{
					ID:          newsID(href),
					Source:      SourceID,
					SourceURL:   sourceURL,
					RetrievedAt: retrievedAt,
				},
				Title: strings.TrimSpace(html.UnescapeString(stripTags(string(t[1])))),
				URL:   absolute(href),
			}
			if c := lastCategoryBefore(block, rloc[0]); c != "" {
				event.Category = &c
			}
			if s := startsAt.FindSubmatch(row); s != nil {
				instant, err := time.Parse(time.RFC3339, string(s[1]))
				if err != nil {
					return nil, changed(fmt.Sprintf("la fecha de inicio de %q no es ISO-8601: %v", event.Title, err))
				}
				event.StartsAt = &instant
			}
			if event.StartsAt == nil {
				// A single-day event: one date, no range, so it is a start
				// with no end (P-04: nothing is copied into the end).
				if single := singleDateAt.FindSubmatch(row); single != nil {
					instant, err := time.Parse(time.RFC3339, string(single[1]))
					if err != nil {
						return nil, changed(fmt.Sprintf("la fecha de %q no es ISO-8601: %v", event.Title, err))
					}
					event.StartsAt = &instant
				}
			}
			if e := endsAt.FindSubmatch(row); e != nil {
				instant, err := time.Parse(time.RFC3339, string(e[1]))
				if err != nil {
					return nil, changed(fmt.Sprintf("la fecha de fin de %q no es ISO-8601: %v", event.Title, err))
				}
				event.EndsAt = &instant
			}
			if h := agendaStartHour.FindSubmatch(row); h != nil {
				if hour := strings.TrimSpace(html.UnescapeString(stripTags(string(h[1])))); hour != "" {
					event.StartTime = &hour
				}
			}
			if h := agendaEndHour.FindSubmatch(row); h != nil {
				if hour := strings.TrimSpace(html.UnescapeString(stripTags(string(h[1])))); hour != "" {
					event.EndTime = &hour
				}
			}
			if d := agendaDescription.FindSubmatch(row); d != nil {
				if desc := strings.TrimSpace(html.UnescapeString(stripTags(string(d[1])))); desc != "" {
					event.Description = &desc
				}
			}
			if seen[event.ID] {
				continue
			}
			seen[event.ID] = true
			events = append(events, event)
		}
	}
	return events, nil
}

// lastCategoryBefore returns the text of the last category h2 that appears
// before offset inside a block, or "" when the row sits before the first
// heading (P-04: a category the page does not write stays null).
func lastCategoryBefore(block []byte, offset int) string {
	heading := ""
	for _, loc := range categoryHeading.FindAllSubmatchIndex(block, -1) {
		if loc[0] >= offset {
			break
		}
		heading = strings.TrimSpace(html.UnescapeString(string(block[loc[2]:loc[3]])))
	}
	return heading
}
