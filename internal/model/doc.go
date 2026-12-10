// Package model holds the normalized data model of alicante-cli: the common
// fields every object carries (docs/ARRANQUE.md §4) and the entities of §4.
// The response envelope of §6.1, its Meta and the handoff object of §6.4 are
// owned by internal/output; model imports output and never the other way
// round.
//
// Conventions the package enforces:
//
//   - Fidelity to the source (P-04): no field is ever invented. When the
//     source does not give a value the field is a pointer and marshals as
//     explicit JSON null; the zero value of a Go type never leaks into JSON.
//     Original text is kept in the raw_* fields the spec names.
//   - Attribution and official reference always (P-05): a regulation without
//     a publication reference is marked unverified_publication.
//   - Instants are time.Time in RFC 3339 with zone (§4); calendar days use
//     Date and wall-clock times use Clock. The readable output uses the
//     Europe/Madrid location (Madrid), with time/tzdata embedded (§8.1).
//   - The models are pure: no network, no disk and no global clock.
//
// The JSON Schema files under schemas/ are the contract of these types (P-09,
// §6.2); the tests of this package validate real marshaled output against
// them, which is the "Validación en CI" criterion of MODEL-01.
package model
