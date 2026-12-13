// Package zbe reads the «Preguntas frecuentes sobre la ZBE de Alicante» page
// the Ayuntamiento publishes in its own portal (SRC-ZBE, ARRANQUE §2).
//
// The package is the only place that knows the HTML of that page (AGENTS.md
// §5.1); every other package reaches it through internal/app. The page
// publishes, in text, thirteen numbered questions with their answers, plus a
// link to the municipal page of the ZBE. The ordenanza itself is not here:
// it is SRC-NORMA and the local index of `regs` serves it.
//
// The page writes in its own prose that every vehicle will be able to
// circulate. The package serves those bytes as what they are — the answer of
// one numbered question — and never turns them into a verdict (DIA-05 S2,
// S3): the command that renders them quotes the question number and the
// ordenanza article, and says who decides.
package zbe
