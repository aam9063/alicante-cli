// Package incidencias reads the trámite sheet of the notices of incidencias
// and information requests (SRC-INC) that the Ayuntamiento publishes at
// www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion.
// The sheet publishes the presentation channels in the prose of its
// description field — the list «¿Dónde pueden presentarse?» and, in a
// separate paragraph, the channels of the concessionaries — so the parser
// cites them as published, in the page's own order and grouped only as the
// page groups them. The package is the only place that knows this page:
// every other package goes through it via internal/app (AGENTS.md §5.1),
// and the client only ever reads — presenting the notice is a write the
// person does on the published form, and nothing here sends anything
// (P-03).
package incidencias
