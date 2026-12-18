// Package dogv fetches the DOGV (Diari Oficial de la Generalitat
// Valenciana), source EXT-DOGV of docs/ARRANQUE.md §2.2, and answers the
// announcements of the Ayuntamiento de Alicante in one day's number.
//
// What SPIKE-05 confirmed in vivo (2026-12-10, captures in
// testdata/publicaciones/dogv/): the portal is a Liferay shell around an
// Angular SPA that talks to an undocumented REST API on dogv.gva.es
// (endpoint map extracted from the frontend bundle, api_map.txt):
//
//	GET https://dogv.gva.es/dogv-portal/dogv?date=YYYY-MM-DD&lang=es
//	                                                (day listing, JSON)
//	GET https://dogv.gva.es/dogv-portal/busquedaAvanzada/organismosEmisores?lang=es
//	                                                (organism catalogue)
//
// The day listing is the only form of listing this package fetches: the
// advanced POST /dogv/search rejected every date format the spike tried
// (three 400 captures), so the emisor filter is applied in the client over
// the organismo field each disposition carries.
//
// The emisor criterion (S5): the organism catalogue the API itself serves
// names «Ayuntamiento de Alicante» with id 8720 (capture api_organismos.json,
// the source of truth of the emisor). The criterion is that exact name,
// matched against the organismo the day listing serves. The raw response of
// the catalogue endpoint was never captured whole (SPIKE-05 §4.4), so the
// package does not fetch it: a day whose organismo spells the emisor
// differently answers empty rather than guessing. A day without an
// Ayuntamiento announcement is an empty list, never an error.
//
// Languages (S6): the DOGV publishes every announcement in valencian and in
// Spanish. This package asks lang=es and serves that edition only; the
// served title is copied byte for byte, never translated and never merged
// with the other language.
//
// robots.txt (read and captured 2026-12-10): the only crawl rule is
// «Disallow: /datos/», the whole tree of daily PDFs from 1990 to today.
// Listing metadata stays on the API path; the package therefore never
// serves a PDF URL. The aviso legal (captured the same day) states the
// electronic edition is the official one and is informative.
//
// P-07: the DOGV publishes notification edicts with third-party names. This
// package keeps nothing on disk: the in-process TTL cache of internal/httpx
// is all the cache there is (docs/ARRANQUE.md §7.2: boletines, 6 h).
package dogv
