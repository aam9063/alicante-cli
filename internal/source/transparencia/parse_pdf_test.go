package transparencia

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestParseChapterPDFIngresos: the chapter rows and the published total of
// the captured ingresos summary, with the amounts verbatim (S5, S6). On a
// machine whose local engine cannot pair the rows of the captured table
// (no pdftotext, or a variant that lays the table out differently), the
// honest outcome is the unreadable degradation — never source_changed,
// which stays for a page whose shape changed, and never an invented
// amount.
func TestParseChapterPDFIngresos(t *testing.T) {
	chapters, total, err := parseChapterPDF(capture(t, "ingresos-resumen-capitulos-2025.pdf"), SideIngresos, 2025)
	if err != nil {
		var u *chapterUnreadable
		if !errors.As(err, &u) {
			t.Fatalf("parseChapterPDF: %v", err)
		}
		if isChanged(err) {
			t.Fatalf("an engine that cannot pair the rows is not a changed source: %v", err)
		}
		if chapters != nil || total != nil {
			t.Fatalf("the degraded outcome carries amounts it did not read: %v / %v", chapters, total)
		}
		if !strings.Contains(u.detail, "ingresos") || !strings.Contains(u.detail, "2025") {
			t.Errorf("the unreadable detail does not name the side and the exercise: %q", u.detail)
		}
		if !strings.Contains(u.detail, "motor de extracción local") {
			t.Errorf("the unreadable detail does not name the engine that failed: %q", u.detail)
		}
		return
	}
	if len(chapters) != 8 {
		t.Fatalf("the PDF publishes %d chapters, want the 8 of the capture (1–5, 7, 8, 9)", len(chapters))
	}
	first := chapters[0]
	if first.Number != 1 || first.Side != SideIngresos {
		t.Errorf("first chapter %+v", first)
	}
	if first.Name != "IMPUESTOS DIRECTOS." {
		t.Errorf("first chapter name %q", first.Name)
	}
	if first.Amount != "133.176.863,60" {
		t.Errorf("first chapter amount %q, want the verbatim amount of the PDF", first.Amount)
	}
	if total == nil || *total != "347.291.019,24" {
		t.Errorf("total %v, want the verbatim total of the PDF", total)
	}
	if chapters[3].Number != 4 || chapters[3].Name != "TRANSFERENCIA CORRIENTES." {
		t.Errorf("chapter 4 %+v", chapters[3])
	}
}

// TestParseChapterPDFGastos: the gastos summary of the same exercise pairs
// its nine chapters and its total the same way, and degrades the same way
// when the local engine cannot pair the rows (see the ingresos test).
func TestParseChapterPDFGastos(t *testing.T) {
	chapters, total, err := parseChapterPDF(capture(t, "gastos-resumen-capitulos-2025.pdf"), SideGastos, 2025)
	if err != nil {
		var u *chapterUnreadable
		if !errors.As(err, &u) {
			t.Fatalf("parseChapterPDF: %v", err)
		}
		if isChanged(err) {
			t.Fatalf("an engine that cannot pair the rows is not a changed source: %v", err)
		}
		if chapters != nil || total != nil {
			t.Fatalf("the degraded outcome carries amounts it did not read: %v / %v", chapters, total)
		}
		if !strings.Contains(u.detail, "gastos") || !strings.Contains(u.detail, "2025") {
			t.Errorf("the unreadable detail does not name the side and the exercise: %q", u.detail)
		}
		return
	}
	if len(chapters) != 9 {
		t.Fatalf("the PDF publishes %d chapters, want the 9 of the capture (1–9)", len(chapters))
	}
	if chapters[0].Name != "GASTOS DE PERSONAL." {
		t.Errorf("chapter 1 name %q", chapters[0].Name)
	}
	if chapters[0].Amount != "133.775.757,34" {
		t.Errorf("chapter 1 amount %q, want the verbatim amount of the PDF", chapters[0].Amount)
	}
	if total == nil || *total != "347.291.019,24" {
		t.Errorf("total %v, want the verbatim total of the PDF", total)
	}
}

// TestParseChapterPDFOverlappedHeader: the 2021 summary prints two header
// lines over each other, so its exercise reads as «Ejercicio EcAoLnIó…del Año
// 2021»; the year is still there and the table is the same (TRIB-03).
func TestParseChapterPDFOverlappedHeader(t *testing.T) {
	chapters, total, err := parseChapterPDF(capture(t, "ingresos-resumen-capitulos-2021.pdf"), SideIngresos, 2021)
	var u *chapterUnreadable
	if errors.As(err, &u) {
		t.Skipf("the local engine does not separate the rows: %v", err)
	}
	if err != nil {
		t.Fatalf("parseChapterPDF: %v", err)
	}
	if len(chapters) != 7 || total == nil || *total != "274.252.555,90" {
		t.Fatalf("%d chapters and total %v, want 7 and 274.252.555,90", len(chapters), total)
	}
	if last := chapters[6]; last.Number != 8 || last.Amount != "868.029,75" {
		t.Errorf("last chapter = %+v, want the 8 with 868.029,75", last)
	}
}

// TestParseChapterPDFScannedPage: a summary without text layer (2019 and
// 2020) degrades with its reason instead of sinking the exercise.
func TestParseChapterPDFScannedPage(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	var offsets []int
	for i, obj := range []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>",
	} {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := b.Len()
	b.WriteString("xref\n0 4\n0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 4 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)

	_, _, err := parseChapterPDF(b.Bytes(), SideIngresos, 2020)
	var u *chapterUnreadable
	if !errors.As(err, &u) || !strings.Contains(u.detail, "imagen sin texto") {
		t.Fatalf("error = %v, want the unreadable outcome of a scanned page", err)
	}
}

// TestParseChapterPDFWrongExercise: a PDF of another exercise stops the
// parse, it is never served as the answer of the year.
func TestParseChapterPDFWrongExercise(t *testing.T) {
	if _, _, err := parseChapterPDF(capture(t, "ingresos-resumen-capitulos-2025.pdf"), SideIngresos, 2024); err == nil {
		t.Fatal("a PDF of another exercise parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
}

// TestParseChapterPDFWrongSide: a PDF linked as one side but declaring the
// other stops the parse instead of mislabeling the amounts.
func TestParseChapterPDFWrongSide(t *testing.T) {
	if _, _, err := parseChapterPDF(capture(t, "ingresos-resumen-capitulos-2025.pdf"), SideGastos, 2025); err == nil {
		t.Fatal("a PDF of the wrong side parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
}

// TestParseChapterPDFUnpairableCounts: a PDF whose chapter count and amount
// count stop matching stops the parse, never an invented pairing.
func TestParseChapterPDFUnpairableCounts(t *testing.T) {
	body := []byte(`PRESUPUESTO MUNICIPAL DE INGRESOS Ejercicio Económico del Año 2025
RESUMEN POR CAPITULOS
Capítulo
1
IMPUESTOS DIRECTOS.
2
IMPUESTOS INDIRECTOS.
TOTAL PRESUPUESTO DE INGRESOS:
Página 1 de 1
Euros 133.176.863,60
347.291.019,24`)
	if _, _, err := parseChapterPDF(body, SideIngresos, 2025); err == nil {
		t.Fatal("an unpairable PDF parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
}

// TestParseChapterPDFNoChapterName: a digit without its name stops the parse.
func TestParseChapterPDFNoChapterName(t *testing.T) {
	body := []byte(`PRESUPUESTO MUNICIPAL DE INGRESOS Ejercicio Económico del Año 2025
RESUMEN POR CAPITULOS
Capítulo
1
Descripcion
2
IMPUESTOS INDIRECTOS.
TOTAL PRESUPUESTO DE INGRESOS:
Página 1 de 1
Euros 133.176.863,60
17.098.576,80
347.291.019,24`)
	if _, _, err := parseChapterPDF(body, SideIngresos, 2025); err == nil {
		t.Fatal("a PDF with an unnamed chapter parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
}

// TestParseChapterPDFEmptyBody: an empty document stops with source_changed,
// never with an empty chapter list.
func TestParseChapterPDFEmptyBody(t *testing.T) {
	if _, _, err := parseChapterPDF([]byte(""), SideIngresos, 2025); err == nil {
		t.Fatal("an empty PDF parsed without error")
	} else if !isChanged(err) {
		t.Fatalf("error type = %v, want source_changed", err)
	}
}

// TestChapterSideFromTitle: the side a chapter summary serves comes from the
// title the page publishes.
func TestChapterSideFromTitle(t *testing.T) {
	if side := chapterSide("ingresos resumen por capítulos"); side != SideIngresos {
		t.Errorf("side %q, want ingresos", side)
	}
	if side := chapterSide("gastos resumen por capítulos"); side != SideGastos {
		t.Errorf("side %q, want gastos", side)
	}
	// The portal also writes it without «por» (2024) and without accent (2019
	// and 2022).
	if side := chapterSide("Presupuesto Municipal de ingresos. Resumen capítulos"); side != SideIngresos {
		t.Errorf("side %q, want ingresos", side)
	}
	if side := chapterSide("Presupuesto municipal de gastos. Resumen por capitulos"); side != SideGastos {
		t.Errorf("side %q, want gastos", side)
	}
	if side := chapterSide("presupuesto ingresos. clasificación económica"); side != "" {
		t.Errorf("side %q, want empty for a document that is no chapter summary", side)
	}
}

// TestIsChapterSummarySectionGate: only the municipal section serves chapter
// amounts; the organism budgets are linked, never parsed.
func TestIsChapterSummarySectionGate(t *testing.T) {
	municipal := Document{Organism: "Presupuesto General del Ayuntamiento de Alicante 2025", Title: "Ingresos resumen por capítulos"}
	aldes := Document{Organism: "Agencia Local de Desarrollo Económico y Social 2025", Title: "Ingresos. Resumen capítulos"}
	other := Document{Organism: "Presupuesto General del Ayuntamiento de Alicante 2025", Title: "Estado de la deuda municipal"}
	if !isChapterSummary(&municipal) {
		t.Error("the municipal chapter summary must be parsed")
	}
	if isChapterSummary(&aldes) {
		t.Error("an organism chapter summary must stay a link")
	}
	if isChapterSummary(&other) {
		t.Error("a document that is no chapter summary must stay a link")
	}
}

// TestSideOfPDF maps the total-row word onto the sides.
func TestSideOfPDF(t *testing.T) {
	if sideOfPDF("INGRESOS") != SideIngresos {
		t.Error("INGRESOS must map to ingresos")
	}
	if sideOfPDF("GASTOS") != SideGastos {
		t.Error("GASTOS must map to gastos")
	}
	if !strings.Contains(strings.ToLower("IMPUESTOS DIRECTOS."), "impuestos") {
		t.Fatal("test sanity: the chapter name keeps its case")
	}
}
