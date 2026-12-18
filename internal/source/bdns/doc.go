// Package bdns is the only package that knows the JSON API of the Base de
// Datos Nacional de Subvenciones (EXT-BDNS, docs/ARRANQUE.md §2.2): the
// convocatorias the SNPSAP portal of infosubvenciones.es serves. No other
// package may import or interpret its JSON shape (AGENTS.md §5.1).
//
// Endpoints (SUBV-01 S4; the shape is pinned by the captures of
// testdata/bdns/, 2026-12-12):
//
//	GET https://www.infosubvenciones.es/bdnstrans/api/convocatorias/busqueda?vpd=GE&page=N&pageSize=10
//	GET https://www.infosubvenciones.es/bdnstrans/api/convocatorias?numConv=<codigoBDNS>&vpd=GE
//
// The search answers pages of thin convocatoria rows (id, numeroConvocatoria,
// descripcion, fechaRecepcion and the nivel1/nivel2/nivel3 of the órgano);
// the detail answers one convocatoria with the presupuesto, the window of
// solicitud and the tipos de beneficiario. The read is bounded: at most the
// two first pages of the search (the most recent ones, page 0 and page 1 —
// never a walk of the 67083 pages the API reports) and one detail per
// convocatoria that passes the emisor criterion, each once per cache window
// (docs/ARRANQUE.md §7.2: subvenciones, 6 h; P-06). The robots.txt of the
// host answers the WAF rejection page of Hacienda instead of a robots file
// (docs/legal.md EXT-BDNS), so nothing is ever crawled.
//
// The reuse conditions the aviso legal of the portal states (read in origin
// the 2026-12-12, docs/legal.md EXT-BDNS) demand citing the origin as
// «Origen de los datos: Intervención General de la Administración del
// Estado», not distorting the information and not removing its metadata;
// the API stamps the same warning in every answer (the dynamic-data notice
// the meta carries).
package bdns
