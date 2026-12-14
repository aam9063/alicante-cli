// Package guia reads the address service of the Guía Urbana
// (`guiaurbana.alicante.es`, SRC-GUIA, ARRANQUE §2): the JSON API that the
// viewer's own search box calls. The viewer is a SPA whose HTML carries no
// street; the service was found reading its bundle (`/main-77JJRPKB.js`),
// where the search base is the relative route `/callejero/servicios/direccion/`
// — the same host as the viewer, so no new source row exists.
//
// The service answers two reads: `GET /callejero/servicios/direccion/?query=<texto>`
// with the suggestions (`{query, suggestions:[{value, data}]}`, the official
// name in the uppercase the callejero writes and the official street code),
// and `GET /callejero/servicios/direccion/<código>/geojson` with the geometry
// of one street, a MultiLineString in EPSG:25830 (UTM huso 30N) without
// `properties`: no barrio, no district, no nearby facilities (DIA-03 L3).
//
// The package is the only place that knows the payloads of that service
// (AGENTS.md §5.1); every other package reaches it through internal/app.
//
// Cache window (§7.2): the table names no callejero. The street catalogue is
// static municipal data — a street that changes its official name or code is
// an event of years, not minutes — so the closest published value is the 7
// days of the other static data («calendario fiscal, inhábiles»), chosen here
// as 7 days for both reads. It is never a shorter-lived window: nothing in
// this service changes inside a day.
package guia
