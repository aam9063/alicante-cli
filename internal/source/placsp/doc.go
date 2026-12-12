// Package placsp is the only package that knows the ATOM syndication of the
// Plataforma de Contratación del Sector Público (EXT-PLACSP,
// docs/ARRANQUE.md §2): the channel of the licitaciones of the perfiles del
// contratante. No other package may import or interpret its XML shape
// (AGENTS.md §5.1).
//
// Channel (L4, documented by the official specification «Mecanismos de
// Sindicación de la Plataforma de Contratación del Sector Público», v1.10,
// 17-09-2024):
//
//	GET https://contrataciondelestado.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom
//
// The channel serves files of 500 entries chained with rel="next" and is
// updated daily. The read of this source is one request per file: the
// command reads the first page, the most recent one, and never walks the
// chain in a loop (CONT-01 S4 forbids crawling the portal; the robots.txt of
// the host is `Disallow: /`, docs/legal.md EXT-PLACSP). The entries are
// CODICE: cac-place-ext:ContractFolderStatus with the expediente, the state,
// the órgano (with its DIR3), the procurement project (type, budget) and the
// submission deadline. Nothing of this source is ever written to disk or to
// the local database (S8, P-07: adjudicatarios are served as published, on
// the fly): the only cache is the in-process one of internal/httpx.
//
// The capture the parser is pinned to is the recorte of the owner's feed
// (testdata/publicaciones/placsp/licitaciones.fixture.atom.txt,
// 2026-12-12): five real entries of other órganos plus the real entry of
// the Ayuntamiento de Alicante (69/26) from the complete copy of the same
// channel snapshot — the emisor criterion is pinned by real bytes, not by a
// derivation.
package placsp
