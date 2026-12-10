// Package cita is the only package that knows the anonymous JSON API of the
// citaprevia app (SRC-CITA, docs/ARRANQUE.md §2.1): the endpoints
// /servicio, /cola?idServicio=, /tipos-documento and
// /citas-disponibles?idServicio&idCola&fecha served by
// citaprevia.alicante.es under /citaprevia/api (SPIKE-01). No other package
// may import or interpret its field shapes (AGENTS.md §5.1).
//
// The observed traps the parser owns: email that is null or the bare point
// ".", a postal code padded with spaces, a phone that sometimes lives inside
// the address text, a descripcion with HTML inside, a queue id local to its
// área, and an empty day that answers 200 with an empty array (never an
// error). The source has no days endpoint and no compound ÁREA-GESTIÓN code:
// a gestión is the pair (idServicio, idCola).
//
// Writing endpoints exist (crear-cita-previa, cancelar-cita-previa) but are
// out of scope here forever: booking is CITA-03, behind the person's yes and
// --confirm. This package only reads (docs/ARRANQUE.md §2.1, SPIKE-01 §6).
package cita
