// Package playas is the only package that knows the daily beach state of
// Alicante (SRC-PLAYAS, docs/ARRANQUE.md §2.1): the GeoJSON the concession
// holder of the municipal water service publishes on the idrometeo.es
// platform. No other package may import or interpret its envelope, field
// names or shapes (AGENTS.md §5.1).
//
// The state is one anonymous GET (docs/legal.md SRC-PLAYAS, read in origin
// the 2026-12-12, SPIKE-07): the answer is a JSON string that wraps the
// FeatureCollection a second time, so the envelope is unquoted before the
// collection is read. The block UsuarioPublica of UltimaPublicacion names
// the control-room operator: it is not beach data, it is never read into the
// model and it is never served (P-07).
package playas
