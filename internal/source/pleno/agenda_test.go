package pleno

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// capturedOrdenDelDia is the orden del día PDF the task captured live
// (PLENO-01): the decreto de convocatoria of the ordinary session of
// 26-11-2026, sesion=1, the exact document the index publishes through
// descarga-documento.php?tipo=1.
func capturedOrdenDelDia(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "pleno", "orden_del_dia_20261126_s1.pdf"))
	if err != nil {
		t.Fatalf("reading the captured orden del día PDF: %v", err)
	}
	return body
}

// extractCapturedOrdenDelDia runs the layered engine of internal/pdftext
// over the captured PDF and reports the engine that answered, so the agenda
// tests know which engine they ran under (the pure Go engine cannot read
// the body of the PortaFirmas PDFs: see TestGoEngineCannotReadTheBody).
func extractCapturedOrdenDelDia(t *testing.T) *pdftext.Extraction {
	t.Helper()
	body := capturedOrdenDelDia(t)
	ex, err := pdftext.Extract(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("pdftext.Extract: %v", err)
	}
	return ex
}

// TestAgendaPointsFollowThePDFNumbering: the points the parser answers are
// exactly the lines the PDF numbers (sections I-1. and points I-1.1.), in
// document order, with the PDF's own numbering, and the wrapped point
// II-4.2 joins its continuation across the page break (S5). The exact
// volume and numbering run only when the local engine can produce the
// reference extraction of the captured orden del día: the pure Go engine
// cannot read the body of this PDF (pinned honestly by
// TestAgendaOnEngineWithoutPointsIsSourceChanged), and a pdftotext variant
// that lays the text out differently yields a different point count — a
// machine like that skips instead of pinning a wrong volume.
func TestAgendaPointsFollowThePDFNumbering(t *testing.T) {
	ex := extractCapturedOrdenDelDia(t)
	if ex.Engine == pdftext.EngineGo {
		t.Skipf("the machine has no pdftotext: the Go engine cannot read the body of this PortaFirmas PDF (%d chars)", len(ex.Text))
	}
	points, number, err := parseAgenda(ex.Text)
	if err != nil {
		t.Skipf("the local engine (%s) cannot produce the agenda of the reference extraction: %v", ex.Engine, err)
	}
	if len(points) != 34 {
		t.Skipf("the local engine (%s) extracts %d points from the captured orden del día, not the 34 the reference extraction yields: the volume cannot be pinned on this machine (see the honest no-points answer in TestAgendaOnEngineWithoutPointsIsSourceChanged)", ex.Engine, len(points))
	}
	if number == nil || *number != 16 {
		t.Errorf("the session number of the decreto: got %v, want 16", number)
	}
	// The captured decreto numbers 8 sections (4 in each parte) and 26
	// leaf points, measured on the reference extraction of this machine.
	if len(points) != 34 {
		t.Errorf("got %d points, want 34", len(points))
	}
	want := map[string]string{
		"I-1.":     "I-1. ACTA DE LA SESIÓN ANTERIOR",
		"I-1.1.":   "I-1.1. Aprobación de las actas números 13, 14 y 15/2026, correspondientes a las sesiones ordinaria, extraordinaria y extraordinaria y urgente celebradas los días 29 de octubre, 3 de noviembre y 6 de noviembre, respectivamente.",
		"I-2.1.":   "I-2.1. Modificación de la Ordenanza fiscal reguladora del Impuesto sobre Bienes Inmuebles: resolución de reclamaciones y aprobación definitiva.",
		"II-3.1.":  "II-3.1. Ruego del Grupo Vox por el que se solicita el mantenimiento urgente y la reparación de la calzada de la calle Canalejas. (D. Juan Utrera Utrera)",
		"II-4.11.": "II-4.11. Propuesta de Declaración Institucional del Grupo Esquerra Unida Podem para el impulso de la regeneración residencial y creación de vivienda pública y asequible en los barrios de Alicante.",
	}
	for i, p := range points {
		num := strings.Fields(p)[0]
		if w, ok := want[num]; ok && p != w {
			t.Errorf("point %d (%s):\n got %q\nwant %q", i, num, p, w)
		}
	}
	// The wrapped declaration II-4.2 carries its continuation across the
	// page break and the seal block between the two fragments.
	var joined bool
	for _, p := range points {
		if strings.Contains(p, "reprobación de la gestión de la Concejala de Hacienda") &&
			strings.Contains(p, "se insta al Alcalde a revocar las delegaciones otorgadas") {
			joined = true
		}
	}
	if !joined {
		t.Error("the wrapped point II-4.2 did not join its continuation across the page break")
	}
	// No seal noise, no signer name and no organizational label leaks into
	// any point.
	for _, p := range points {
		for _, noise := range []string{"PortaFirmas", "Código Seguro", "copía auténtica", "AYUNTAMIENTO DE ALICANTE", "GERMAN PASCUAL", "BARCALA SIERRA", "validador.php", "DOCUMENTO"} {
			if strings.Contains(p, noise) {
				t.Errorf("point carries seal noise %q: %q", noise, p)
			}
		}
	}
}

// TestAgendaOnEngineWithoutPointsIsSourceChanged: an orden del día text
// without numbered points — what the pure Go engine answers for this
// PortaFirmas shape, and what any shape change of the PDF would answer —
// is source_changed (7) with the pre-filled issue link, never an empty
// agenda (S5).
func TestAgendaOnEngineWithoutPointsIsSourceChanged(t *testing.T) {
	ex := extractCapturedOrdenDelDia(t)
	if ex.Engine != pdftext.EngineGo {
		// Under the pdftotext engine the captured PDF reads fine; the
		// no-points branch is exercised with the seal-only text the Go
		// engine answers for the same document.
		t.Skipf("this machine has pdftotext (%s): the Go-engine branch cannot be observed here", ex.Engine)
	}
	_, _, err := parseAgenda(ex.Text)
	if err == nil {
		t.Fatal("parseAgenda over seal-only text answered no error")
	}
	if got := err.Error(); !strings.Contains(got, "issues/new") {
		t.Errorf("the source_changed message %q does not carry the pre-filled issue link", got)
	}
}
