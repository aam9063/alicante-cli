package bdns

import "testing"

// TestEmisorKeepsTheAyuntamientoIn (S5): the positive side of the criterion
// — the pair of published fields the Ayuntamiento carries. No real row of
// the Ayuntamiento fell inside the authorized capture window (the two
// captured pages carry the most recent convocatorias of the day, none of
// them the emisor's), so the positive side is pinned with the values the
// fields publish for every LOCAL row: nivel2 is the municipio, nivel3 is
// the órgano.
func TestEmisorKeepsTheAyuntamientoIn(t *testing.T) {
	if !isEmisor("ALICANTE", "AYUNTAMIENTO DE ALICANTE") {
		t.Error("the Ayuntamiento de Alicante did not pass the emisor criterion")
	}
}

// TestEmisorCriterionIsThePublishedFieldsNeverTheTitle (S5): the criterion
// loosens the moment anything but the exact pair of published fields
// enters. Every variation here must stay out — a neighbouring town of the
// province whose convocatorias say Alicante in the title or in the órgano,
// the same words in another letter case, a provincial or autonomic órgano
// of the same name, an empty field, extra text around the órgano. A change
// to the criterion that lets any of these in fails this test.
func TestEmisorCriterionIsThePublishedFieldsNeverTheTitle(t *testing.T) {
	for _, row := range []struct{ nivel2, nivel3 string }{
		{"ALMORADÍ", "AYUNTAMIENTO DE ALMORADÍ"},
		{"BENISSA", "AYUNTAMIENTO DE BENISSA"},
		{"CASTELLDEFELS", "AYUNTAMIENTO DE CASTELLDEFELS"},
		{"FOLGOSO DO COUREL", "AYUNTAMIENTO DE FOLGOSO DO COUREL"},
		// Same words, other letter case.
		{"alicante", "AYUNTAMIENTO DE ALICANTE"},
		{"ALICANTE", "ayuntamiento de alicante"},
		{"ALICANTE", "Ayuntamiento de Alicante"},
		// The órganos of the city that are not the Ayuntamiento: provincial,
		// autonomic, state.
		{"ALICANTE", "DIPUTACIÓN DE ALICANTE"},
		{"COMUNITAT VALENCIANA", "AYUNTAMIENTO DE ALICANTE"},
		{"ANDALUCÍA", "CONSEJERÍA DE CULTURA"},
		// Loosened matchings of the órgano: prefix, suffix, containment,
		// whitespace.
		{"ALICANTE", ""},
		{"", "AYUNTAMIENTO DE ALICANTE"},
		{"ALICANTE", "AYUNTAMIENTO DE ALICANTE Y OTROS"},
		{"ALICANTE", "AYUNTAMIENTO DE ALICANT"},
	} {
		if isEmisor(row.nivel2, row.nivel3) {
			t.Errorf("the pair (%q, %q) entered the emisor, and the criterion is loose", row.nivel2, row.nivel3)
		}
	}
}

// TestEmisorCriterionIsPinnedByTheRealCapture (S5): every row of the two
// captured pages — ten towns and órganos of the whole country, among them
// three towns of the province of Alicante — must stay out with the real
// bytes of the source, not with a derivation.
func TestEmisorCriterionIsPinnedByTheRealCapture(t *testing.T) {
	for _, name := range []string{"convocatorias_page0.raw.json", "convocatorias_page1.raw.json"} {
		parsed, err := parseSearch(fixtureBytes(t, name))
		if err != nil {
			t.Fatalf("parseSearch(%s): %v", name, err)
		}
		for _, row := range parsed.rows {
			if isEmisor(row.Nivel2, row.Nivel3) {
				t.Errorf("the real row %s (%s / %s) of the capture passed the emisor criterion", row.NumeroConvocatoria, row.Nivel2, row.Nivel3)
			}
		}
	}
}
