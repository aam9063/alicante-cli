// Package transparencia reads the budget documentation the Ayuntamiento
// publishes in its portal of open government (SRC-TRANSP, ARRANQUE §2.1).
// The package is the only place that knows the HTML of the portal pages and
// the chapter-summary PDFs of the budget (AGENTS.md §5.1); every other
// package reaches it through internal/app.
//
// The portal publishes the budget of an exercise as one documentation page
// ("Presupuestos generales" lists one entry per exercise), the credit
// modifications as linked expedientes grouped by exercise ("Modificaciones
// presupuestarias"), and the liquidation as PDF documents linked from the
// documentation page of the exercise ("Liquidación ejercicio anterior",
// "Avance liquidacion ejercicio corriente"). The chapter amounts live only
// in the "Ingresos resumen por capítulos" and "Gastos resumen por capítulos"
// PDFs of the municipal section, which this package downloads and reads with
// internal/pdftext.
//
// The package serves what the pages publish: documents with their dates and
// links, and the chapter amounts and totals the PDFs state. It computes
// nothing: no totals beyond the published one, no deviations, no execution
// percentages. A year the portal does not publish is an empty answer, never
// an error.
package transparencia
