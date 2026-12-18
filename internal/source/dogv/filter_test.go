package dogv

import (
	"strings"
	"testing"
)

// TestEmisorCriterionIsTheCatalogue (S5): the criterion is the exact
// organism name the DOGV's own catalogue serves for the Ayuntamiento de
// Alicante (id 8720, capture api_organismos.json). Anything else — other
// municipalities, municipal organisms of Alicante with their own name,
// bodies that merely carry «Alicante» — never enters.
func TestEmisorCriterionIsTheCatalogue(t *testing.T) {
	enter := []string{
		"Ayuntamiento de Alicante",
		" Ayuntamiento de Alicante ", // the catalogue serves padded names too
		"ayuntamiento de alicante",
	}
	for _, organismo := range enter {
		if !isEmisor(organismo) {
			t.Errorf("organismo %q does not enter and should", organismo)
		}
	}
	never := []string{
		"Ayuntamiento de Catarroja",
		"Ayuntamiento de Xirivella",
		"Ayuntamiento de València",
		"Ayuntamiento de Ibi",
		"Patronato Municipal de Educación Infantil",
		"Universidad de Alicante",
		"Universitat d'Alacant",
		"Ajuntament d'Alacant", // the valencian name of the catalogue entry is not the served edition
		"Excma. Diputación de Alicante",
		"Fiscalía Provincial de Alicante",
		"", // an unattributable disposition is nobody's
	}
	for _, organismo := range never {
		if isEmisor(organismo) {
			t.Errorf("organismo %q entered and must not (S5)", organismo)
		}
	}
}

// TestMunicipalKeepsSourceOrderAndCopiesByteForByte (P-04, S6): the
// announcements that enter keep the order the day listing serves and their
// titles byte for byte; the issuer is the catalogue name, never a
// translation or a merge of the two languages the DOGV publishes.
func TestMunicipalKeepsSourceOrderAndCopiesByteForByte(t *testing.T) {
	day := parsedDay{
		Number: "10511",
		Date:   "2026-12-10",
		Items: []rawItem{
			{titulo: "ANUNCIO del Ayuntamiento", organismo: "Ayuntamiento de Catarroja", codigoInsercion: "2026/36505", kind: "B) NOMBRAMIENTOS Y CESES"},
			{titulo: "ANUNCIO de la convocatoria del proceso selectivo para la provisión en propiedad de una plaza de cocinero o cocinera, del turno de promoción interna, y sistema concurso-oposición, de la oferta pública de empleo del año 2025.", organismo: "Ayuntamiento de Alicante", codigoInsercion: "2026/36524", kind: "A) OFERTAS DE EMPLEO PÚBLICO, OPOSICIONES Y CONCURSOS"},
			{titulo: "RESOLUCIÓN de la Conselleria", organismo: "Conselleria de Educación, Cultura y Universidades", codigoInsercion: "2026/38026", kind: "B) SUBVENCIONES Y BECAS"},
		},
	}
	items := municipal(day.Items)
	if len(items) != 1 {
		t.Fatalf("items %+v, want the one Ayuntamiento announcement", items)
	}
	a := items[0]
	if a.ID != "2026/36524" {
		t.Errorf("ID %q, want the codigoInsercion", a.ID)
	}
	if a.Issuer != "Ayuntamiento de Alicante" {
		t.Errorf("Issuer %q, want the catalogue name", a.Issuer)
	}
	if a.Title != day.Items[1].titulo {
		t.Errorf("Title %q is not the served title byte for byte (S6)", a.Title)
	}
	if a.Kind != "A) OFERTAS DE EMPLEO PÚBLICO, OPOSICIONES Y CONCURSOS" {
		t.Errorf("Kind %q, want the subsection", a.Kind)
	}
	if a.URL != "https://dogv.gva.es/es/resultat-dogv?signatura=2026/36524" {
		t.Errorf("URL %q, want the signatura page the ARRANQUE row documents", a.URL)
	}
	if a.PDFURL != "" {
		t.Errorf("PDFURL %q must stay empty: robots.txt forbids the /datos/ tree (SPIKE-05 §4.5)", a.PDFURL)
	}
}

// TestNormalizeNameIsAccentAndCaseInsensitive: the criterion survives the
// case and the accents of the served organism, but nothing beyond the exact
// name.
func TestNormalizeNameIsAccentAndCaseInsensitive(t *testing.T) {
	if normalizeName("AYUNTAMIENTO DE ALICANTE") != normalizeName("ayuntamiento de alicante") {
		t.Error("case folding differs")
	}
	if normalizeName("Ayuntamiento de Alacant") == normalizeName(emisorName) {
		t.Error("the valencian name must not fold onto the spanish catalogue name")
	}
	if normalizeName("Ayuntamiento de  Alicante") != normalizeName(emisorName) {
		t.Error("whitespace inside the name must collapse")
	}
	if !strings.Contains(normalizeName(emisorName), "alicante") {
		t.Error("the normalized name lost its content")
	}
}
