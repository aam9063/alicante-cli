// Package tramites is the only package that knows the tramites of the sede
// electronica (SRC-TRAMITES, docs/ARRANQUE.md §2.1): the catalog of services
// served as HTML at sedeelectronica.alicante.es/servicios.php and the Drupal
// sheets of every procedure at www.alicante.es. No other package may import
// or interpret their HTML shapes (AGENTS.md §5.1).
//
// The catalog groups its procedures by epigrafe (div.epigrafe, SPIKE-02):
// the area of a procedure comes from that grouping, never from guessing
// inside the title. The sheets are Drupal 10 nodes with the structured
// field-tramite-* fields; what a sheet does not give stays null (P-04).
//
// The online link of a sheet goes to the tramitador of the sede
// (bpm.alicante.es). This package classifies such links to let the use case
// build the handoff of §6.4, but it never opens them: identification and
// signature belong to the person (P-10, task log L3). The rule holds in
// production, not only in tests: every request of this source carries an
// allowlist with the hosts of its own bases, httpx refuses anything outside
// it — in the initial URL and in every redirect hop — before a socket is
// opened (outside_sede, exit code 2), and a catalog entry whose link lives
// outside those hosts is never fetched at all: Sheet returns what the
// catalog already gives for it.
package tramites
