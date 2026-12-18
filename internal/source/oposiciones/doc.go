// Package oposiciones is the only package that knows the jobs listing of
// SRC-OPO (docs/ARRANQUE.md §2.1): the HTML page w3.alicante.es serves at
// /rrhh/oposiciones/ with every call card and no pagination. No other
// package may import or interpret its markup, card fields or section
// headers (AGENTS.md §5.1).
//
// The section headers («<h2 class="lista_convocatorias">») are decorative:
// they do not match their entries and are truncated at 60 characters
// (SPIKE-04 §5). The parser never reads them; shift, group, access and
// status come from each card alone. The identity of a call is the triple
// (anyo, nconv, idconv) of the card link, because idconv is reused across
// years and even within one year.
//
// The pages of the lists of admitted and excluded candidates carry names
// and documents of people: the legal row of SRC-OPO forbids downloading
// and indexing them, so this package has no method that builds or fetches
// their URLs (T6).
package oposiciones
