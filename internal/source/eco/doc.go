// Package eco reads the «Ecoparque y Ecopuntos» page the Ayuntamiento
// publishes in its own portal (SRC-ECO, ARRANQUE §2.1). The package is the
// only place that knows the HTML of that page (AGENTS.md §5.1); every other
// package reaches it through internal/app.
//
// The page publishes, in text, what the ecoparque service is, the two waste
// lists it accepts (no peligrosos and peligrosos), one sentence with the
// schedule and the two locations, and the link to the concession holder's
// ecopunto page. The weekly ecopoint calendar lives on that link and it is a
// PDF that is an image (no text layer, DIA-01 S3): there is nothing to
// parse, so the package serves the published link and the calendar itself is
// never invented.
package eco
