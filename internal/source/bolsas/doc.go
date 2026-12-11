// Package bolsas is the only package that knows the temporal employment
// pools of SRC-BOLSAS (docs/ARRANQUE.md §2): the HTML listing
// w3.alicante.es serves at /rrhh/bolsas/ with one card per active bolsa,
// and the ficha of each bolsa, a second page of the same site. No other
// package may import or interpret its markup, card fields or section
// headers (AGENTS.md §5.1).
//
// The listing shape is the sister of the oposiciones listing (SPIKE-04 §6):
// cards with title, Grupo, Turno, Acceso and Estado, and a link that
// carries the (anyo, nconv, idconv) triple of the bolsa. The bolsas cards
// carry no «Plazas» span, so the seats of the model stay unset.
//
// A bolsa is, by definition, a list of people. This command serves
// convocatorias, their states and their documents, never the people of the
// pool, their marks, their documents or their identifiers (S4, P-07): the
// pages of the admitted and excluded lists are never downloaded and never
// served, and the ficha documents keep them out even when the ficha links
// them.
package bolsas
