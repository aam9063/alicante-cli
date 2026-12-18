package pdftext

import (
	"strings"
	"testing"
)

// The CSV validation seal is printed vertically along the edge of the page;
// extracted, it arrives as runs of one- or two-letter lines. The cleanup
// removes such runs and never a word of prose.

func TestCleanSealRemovesVerticalRun(t *testing.T) {
	in := strings.Join([]string{
		"Artículo 1.- Objeto",
		"C", "S", "V", "0", "1", "0", "2", "3", "4", "5", "6", "7", "8", "9", "a", "b",
		"Esta Ordenanza tiene por objeto el uso de la vía pública.",
	}, "\n")
	out := cleanSeal(in)
	if strings.Contains(out, "\nC\n") || strings.Contains(out, "\n0\n") || strings.Contains(out, "\na\n") {
		t.Errorf("seal run survived: %q", out)
	}
	if !strings.Contains(out, "Artículo 1.- Objeto") || !strings.Contains(out, "vía pública") {
		t.Errorf("prose was removed by the seal cleanup: %q", out)
	}
}

func TestCleanSealRemovesCSVMarkerAndHash(t *testing.T) {
	in := strings.Join([]string{
		"El plazo de presentación termina el día 30.",
		"CSV",
		"0123456789abcdef0123456789abcdef",
		"Puede verificar el documento en la sede electrónica.",
	}, "\n")
	out := cleanSeal(in)
	if strings.Contains(out, "0123456789abcdef") {
		t.Errorf("the seal hash survived: %q", out)
	}
	if !strings.Contains(out, "plazo de presentación") || !strings.Contains(out, "sede electrónica") {
		t.Errorf("prose was removed by the seal cleanup: %q", out)
	}
}

func TestCleanSealKeepsShortBulletRuns(t *testing.T) {
	// A run shorter than a stamp is prose structure (lists, table cells):
	// the conservative cleanup leaves it in place.
	in := strings.Join([]string{
		"a) Primera obligación.",
		"b) Segunda obligación.",
		"c) Tercera obligación.",
	}, "\n")
	if out := cleanSeal(in); out != in {
		t.Errorf("cleanSeal changed ordinary text: %q", out)
	}
}

func TestCleanSealLeavesProseIntact(t *testing.T) {
	in := "Artículo 3º Servicio Municipal de Alcantarillado.\n\nEl servicio comprende la recogida y el tratamiento.\n"
	if out := cleanSeal(in); out != in {
		t.Errorf("cleanSeal changed ordinary prose: %q", out)
	}
}
