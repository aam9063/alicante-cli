package dogv

import (
	"strings"
)

// This file holds the emisor criterion (S5): of everything a day's number
// carries, only the announcements of the Ayuntamiento de Alicante enter.
//
// The organism catalogue the API itself serves is the source of truth: the
// capture api_organismos.json (SPIKE-05, 2026-12-10) names «Ayuntamiento de
// Alicante» with id 8720 and tipoOrganismo «A». The raw response of the
// catalogue endpoint was never captured whole (SPIKE-05 §4.4), so the
// criterion holds that exact name, served by the catalogue, and matches it
// against the organismo field the day listing carries in each disposition.
// A different organism never enters: the other municipalities of the
// province (Catarroja, Xirivella, València), the municipal organisms with
// their own catalogue entry (Patronato Municipal de Educación Infantil) and
// every body that merely carries «Alicante» (Universidad de Alicante,
// Diputación, Fiscalía). A day where the Ayuntamiento publishes nothing is
// an empty list, never an error.

// emisorName is the organism name the catalogue serves for the id 8720
// (capture api_organismos.json). It is the only organism string that enters
// (S5).
const emisorName = "Ayuntamiento de Alicante"

// issuerName is the emisor the answer reports (§4 BulletinEntry.issuer): the
// catalogue name, never a translation (S6).
const issuerName = emisorName

// municipal applies the emisor criterion to one day's dispositions: only
// the ones whose organismo is the catalogue's Ayuntamiento name enter, in
// the order the source serves them (P-04).
func municipal(items []rawItem) []Announcement {
	out := make([]Announcement, 0, len(items))
	for _, item := range items {
		if !isEmisor(item.organismo) {
			continue
		}
		out = append(out, Announcement{
			ID:     item.codigoInsercion,
			Title:  item.titulo,
			Kind:   item.kind,
			Issuer: issuerName,
			URL:    AnnouncementURL(item.codigoInsercion),
			PDFURL: "", // robots.txt forbids /datos/: no PDF URL is served
		})
	}
	return out
}

// isEmisor reports whether the organismo the day listing serves is the
// catalogue's Ayuntamiento name, compared case- and accent-insensitively
// after trimming. Any other organism string — including the valencian name
// of the same body, which the es edition this package serves does not use —
// is a different organism and never enters (S5).
func isEmisor(organismo string) bool {
	return normalizeName(organismo) == normalizeName(emisorName)
}

// normalizeName folds an organism name for comparison: lower case, without
// accents, whitespace collapsed.
func normalizeName(name string) string {
	folded := strings.ToLower(name)
	var b strings.Builder
	for _, r := range folded {
		b.WriteRune(foldRune(r))
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// foldRune maps the accented letters the organism names carry onto their
// plain form.
func foldRune(r rune) rune {
	switch r {
	case 'á', 'à', 'ä':
		return 'a'
	case 'é', 'è', 'ë':
		return 'e'
	case 'í', 'ì', 'ï':
		return 'i'
	case 'ó', 'ò', 'ö':
		return 'o'
	case 'ú', 'ù', 'ü':
		return 'u'
	}
	return r
}
