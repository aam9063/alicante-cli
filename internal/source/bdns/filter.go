package bdns

// The emisor criterion (SUBV-01 S5): of everything the search serves, only
// what the Ayuntamiento de Alicante and its organismos publish enters. The
// criterion is the pair of fields the API itself publishes in every row —
// nivel2 (the municipio) and nivel3 (the órgano) — compared exactly, never
// the similarity of the convocatoria's title (descripcion): the captures
// carry rows of Almoradí, Benissa and Castelldefels, towns of the same
// province whose titles say Alicante (the extracto of one of them is
// published in the B.O.P. de Alicante), and a title match would let them in.
//
// emisorNivel2 is the municipio value the API publishes for the rows of the
// Ayuntamiento: nivel2 is the municipio of the órgano for every LOCAL row of
// the captures (ALMORADÍ, BENISSA, CASTELLDEFELS), so the Ayuntamiento de
// Alicante publishes ALICANTE. emisorOrganos holds the nivel3 values the
// source publishes for the emisor: today only the Ayuntamiento's own, the
// one its name gives. An organismo autónomo of the Ayuntamiento enters when
// its published nivel3 is derived from the API itself and noted in
// docs/legal.md (SPIKE-08), never by loosening the comparison.
const emisorNivel2 = "ALICANTE"

var emisorOrganos = []string{"AYUNTAMIENTO DE ALICANTE"}

// isEmisor reports whether the pair of published fields names the emisor.
// The comparison is exact and case-sensitive: the parser normalizes the
// values it read (surrounding whitespace), and anything else — a
// neighbouring town of the province, a provincial or autonomic órgano, an
// empty field, a different letter case — never enters (S5).
func isEmisor(nivel2, nivel3 string) bool {
	if nivel2 != emisorNivel2 {
		return false
	}
	for _, allowed := range emisorOrganos {
		if nivel3 == allowed {
			return true
		}
	}
	return false
}
