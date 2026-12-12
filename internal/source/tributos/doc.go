// Package tributos reads the "Calendario del contribuyente" page the
// Ayuntamiento publishes in its own portal (SRC-TRIB, ARRANQUE §2.1). The
// package is the only place that knows the HTML of that page (AGENTS.md
// §5.1); every other package reaches it through internal/app.
//
// The page publishes one table with the voluntary collection periods of the
// municipal taxes as recurring sentences («Del 1 de marzo al 30 de abril de
// cada año»), the direct-debit charge date of each padrón, and a section
// with the special IBI instalment plan (six monthly charge dates). It
// publishes no year label and no year selector: the periods recur every
// year, so the dates the package serves carry the year the caller asked
// for, or the year of the consultation, and the sentences are never
// recomputed and never shifted for a holiday (that rule stays the note the
// page itself publishes; PLZ-01 owns every deadline computation).
package tributos
