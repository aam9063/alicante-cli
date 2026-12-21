// Package pmva reads the documents of the Patronato Municipal de la
// Vivienda de Alicante (SRC-PMVA): the page of the municipal rental
// programmes, the trámite sheet of the censo de demandantes inscription,
// and the bases generales of the censo (a 70-page PDF with a text layer
// that internal/pdftext extracts in pure Go, never shelling out to
// pdftotext). It is the only package that knows the shape of these three
// documents: every other package goes through it via internal/app
// (AGENTS.md §5.1).
//
// The package never decides who qualifies for a programme: it parses and
// serves the published requirements with their citation — the clause
// number for the bases, the published line for the page — and the
// eligibility decision is the Patronato's (AGENTS.md §5.1). It never
// stores or asks for income, household composition or the person's
// situation, and the identification tramitador the census sheet links
// travels in the answer as data (handoff.url) for the person to identify
// and continue on their own: the package never calls it, never fills the
// application and never presents anything.
package pmva
