// Package boe is the only package that knows the open-data API of the
// Boletín Oficial del Estado (EXT-BOE, docs/ARRANQUE.md §2.2): the daily
// sumario endpoint and the auxiliary department catalogue. No other package
// may import or interpret its JSON shapes (AGENTS.md §5.1).
//
// Endpoints (SPIKE-05 §2.1, captures of 2026-12-10):
//
//	GET https://www.boe.es/datosabiertos/api/boe/sumario/{AAAAMMDD}   (JSON)
//	GET https://www.boe.es/datosabiertos/api/datos-auxiliares/departamentos
//
// The API serves the sumario of one day per request: the department
// catalogue (its own source of truth for the emisor, S5) and the day walk of
// the use case are what bound the requests. Nothing of this source is ever
// written to disk or to the local database (P-07): the only cache is the
// in-process one of internal/httpx.
package boe
