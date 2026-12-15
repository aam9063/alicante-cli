// Package depweb parses the sports pages the Concejalía de Deportes
// publishes on www.alicante.es (SRC-DEP-WEB): the Guide of Sports Facilities
// (/es/equipamientos/deportes) and its 27 facility sheets
// (/es/equipamientos/<slug>), the news piece that carries the opening and
// closing hours of the pools (/es/noticias/horario-bano-libre-piscinas-
// municipales-4) and the sign-up procedure page (alta como usuario
// registrado). It is the only package that knows this HTML (AGENTS.md
// §5.1): every other package goes through it via internal/app.
//
// The shape is the one measured in docs/spikes/SPIKE-15-deportes.md §3 and
// captured in testdata/dep-web (capture of 2026-12-15, one request per
// resource, 10 s apart). A body that stops matching the capture stops the
// parse with the source_changed error instead of returning a half-filled
// page that looks like data (P-04).
//
// It never carries a person's name: no field of this package holds one
// (owner's decision 2026-12-15), and the captures keep the institutional
// phones and e-mails scrubbed, so nothing here could re-emit them.
package depweb
