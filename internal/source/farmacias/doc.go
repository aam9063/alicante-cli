// Package farmacias is the only package that knows the guard-pharmacy API of
// the Colegio Oficial de Farmacéuticos de Alicante (EXT-FARMA, SPIKE-12): a
// WordPress REST API the calendar of https://cofalicante.com/farmacias-de-guardia/
// paints, with two public endpoints:
//
//	GET https://cofalicante.com/wp-json/wp-cofa/v2/locations
//	GET https://cofalicante.com/wp-json/wp-cofa/v2/pharmacies?d=AAAA-MM-DD&l=<value>[&pc=<CP>]
//
// No other package may import or interpret its JSON shapes, field names or
// shift semantics (AGENTS.md §5.1).
//
// The date parameter must be ISO (S8): a dd/mm/yyyy value answers an empty
// list with HTTP 200 and no error, which reads like "no duty today". The
// client takes its dates as model.Date, so the ISO form is the only one it
// can send, and a test pins the request format.
//
// A roster for d=D carries two groups: the pharmacies whose shift starts D
// at the change of turn (open "today") and the ones whose shift started D-1
// and ended at the change of turn of D (open "yesterday"). Each duty keeps
// the day its own shift started; the shift itself is published as from and
// until with the same wall-clock time (09:30 in Alicante/Alacant, 09:00 in
// Torrevieja), which means 24 hours ending the next day at that time.
//
// The API carries no telephone of the pharmacies (phone and
// alternative_phone come empty in every captured record) and no coordinates.
// The telephone the degraded answer shows belongs to the Colegio itself; it
// was captured from the Colegio's own home page on 2026-12-11
// (https://cofalicante.com/, one polite request, tel:+34965123123 in the
// footer). The committed capture
// testdata/cof-inicio-2026-12-11.html keeps the footer with the tel: links
// and the digits masked ([[TELEFONO_OCULTO]]), because the PII gate of
// AGENTS.md §5.1 forbids real telephone numbers in testdata; the unmasked
// page stays outside the repository.
package farmacias
