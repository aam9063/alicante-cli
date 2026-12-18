package boe

import (
	"regexp"
	"strings"
)

// This file holds the emisor criterion (S5): of everything a day's sumario
// carries, only what the Ayuntamiento de Alicante (and its organisms) enters.
//
// The department catalogue the API itself serves (departamentos.json) is the
// source of truth of the emisor: the catalogue does not enumerate
// municipalities, so the items of the ayuntamientos hang from the
// «Administración Local» department, resolved through the catalogue, and a
// department the catalogue does not serve never enters. The catalogue would
// distinguish the Ayuntamiento if it ever listed it as a department, so that
// name is accepted too.
//
// The emisor only exists as free text in item.titulo (SPIKE-05 §2.3: the
// DIR3 appears nowhere in the sumario or the catalogue), so the title is
// anchored to «del Ayuntamiento de Alicante/Alacant»: the parenthetical
// «(Alicante/Alacant)» belongs to other municipalities of the province and
// organisms with «Alicante» in the name publish under other departments.

// emisorDepartments are the catalogue department names an announcement of a
// ayuntamiento can hang from, compared case- and accent-insensitively. A
// department outside this set never enters.
var emisorDepartments = []string{
	"administración local",
	"ayuntamiento de alicante",
}

// emisorTitle is the anchored title pattern of the Ayuntamiento's
// announcements, observed in the capture of 2026-10-14: «…, del Ayuntamiento
// de Alicante/Alacant, referente a …». The punctuation after the name (or the
// end of the title) is part of the pattern, so longer names do not match
// («Alicante Provincial» carries a space, not a comma).
var emisorTitle = regexp.MustCompile(`(?i)del Ayuntamiento de Alicante(/Alacant)?(?:[,;.)]|$)`)

// issuerName is the emisor the answer reports (§4 BulletinEntry.issuer).
const issuerName = "Ayuntamiento de Alicante/Alacant"

// municipal applies the emisor criterion to one day's items: the department
// resolved through the catalogue plus the anchored title. The order of the
// source is kept (P-04).
func municipal(items []rawAnnouncement, catalog map[string]string) []Announcement {
	out := make([]Announcement, 0, len(items))
	for _, item := range items {
		if !isEmisorDepartment(item.departmentCode, catalog) {
			continue
		}
		if emisorTitle.FindString(item.title) == "" {
			continue
		}
		out = append(out, Announcement{
			ID:         item.id,
			Title:      item.title,
			Section:    item.section,
			Epigraph:   item.epigraph,
			Department: item.department,
			Issuer:     issuerName,
			URL:        item.urlHTML,
			PDFURL:     item.urlPDF,
		})
	}
	return out
}

// isEmisorDepartment reports whether the department code resolves, through
// the catalogue the API itself serves, to a department the ayuntamientos
// publish from. An unknown code is not the Ayuntamiento's (S5: the catalogue
// is the source of truth).
func isEmisorDepartment(code string, catalog map[string]string) bool {
	name, ok := catalog[code]
	if !ok {
		return false
	}
	norm := normalizeName(name)
	for _, allowed := range emisorDepartments {
		if norm == normalizeName(allowed) {
			return true
		}
	}
	return false
}

// normalizeName folds a department name for comparison: lower case, without
// accents, whitespace collapsed.
func normalizeName(name string) string {
	folded := strings.ToLower(name)
	var b strings.Builder
	for _, r := range folded {
		b.WriteRune(foldRune(r))
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// foldRune maps the accented letters the department names carry onto their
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
