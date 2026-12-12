package placsp

// This file holds the emisor criterion (CONT-01 S5): of everything the
// syndication channel carries, only what the Ayuntamiento de Alicante and
// its organismos autónomos publish enters. The criterion is the DIR3 code
// the feed itself publishes in cac:LocatedContractingParty/cac:Party/
// cac:PartyIdentification (schemeName="DIR3"), never the similarity of the
// órgano's name: the capture carries entries of «Ayuntamiento de Chillón»,
// «Ayuntamiento de Écija» and organisms with «Alicante» nowhere in their
// name, and a name match would either let them in or cut real entries of the
// Ayuntamiento out. The positive side is pinned by real bytes too: the
// capture carries the real entry of the Ayuntamiento (69/26, Junta de
// Gobierno Local del Ayuntamiento de Alicante, from the complete copy of
// the channel the owner downloaded on 2026-12-12).
//
// L01030149 is the DIR3 of the Ayuntamiento de Alicante, verified in
// ARRANQUE §2 (the identifier of the Pleno's signed documents,
// ES_L01030149_2026_...). The DIR3 codes of its organismos autónomos are
// pending derivation from the feed itself (docs/legal.md EXT-PLACSP): they
// enter by appending their code here, never by loosening the criterion.

// emisorDIR3s are the DIR3 codes of the Ayuntamiento de Alicante and its
// organismos autónomos. Today only the Ayuntamiento's is documented; an
// autonomous organism enters when its code is derived from the feed and
// noted in docs/legal.md, never by name.
var emisorDIR3s = []string{"L01030149"}

// isEmisor reports whether a DIR3 code is one of the emisor's codes. The
// comparison is exact and case-sensitive: the parser normalizes the value it
// read (surrounding whitespace), and anything else — a foreign code, an
// empty code, a different letter case — never enters (S5).
func isEmisor(dir3 string) bool {
	for _, allowed := range emisorDIR3s {
		if dir3 == allowed {
			return true
		}
	}
	return false
}
