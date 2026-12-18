// Package equip is the client of the facility sheets of the portal
// (SRC-EQUIP, ARRANQUE §2): every ficha lives at
// /es/equipamientos/<slug>, a Drupal page of content type
// node-type-equipamientos with the address, the schedule as free text, the
// contact details and, in its related-content block, the links of the
// sibling facilities — the only inventory the portal publishes (SPIKE-13:
// no listing page, no JSON:API, faceted search answers 2 of 11). It is the
// only place that knows this HTML: every other package reaches it through
// internal/app (AGENTS.md §5.1).
package equip
