// Package pleno reads the sessions of the Pleno Municipal and the Junta de
// Gobierno Local that the Ayuntamiento publishes in its own sessions index
// (SRC-PLENO, ARRANQUE §2.1; SPIKE-05 §5). The package is the only place
// that knows the HTML of the index, the PDF of each orden del día and the
// seal noise the signing service prints over every page (AGENTS.md §5.1).
//
// The source is the structured index `w3.alicante.es/ayuntamiento/plenos/`
// (SPIKE-05: the news pages of `www.alicante.es` publish the same PDFs with
// a free file name, so they cannot be inferred; the index `href` is the
// identity). The session key is `(fecha, sesion)`, copied from the `href`
// of the card, never counted: the same day carries two or three sessions
// and the number of `sesion` is neither the pleno number of the year nor
// the card position (SPIKE-05 §5.2).
package pleno
