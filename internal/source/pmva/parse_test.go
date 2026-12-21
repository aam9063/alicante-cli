package pmva

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fixture reads one committed capture of testdata/vivienda.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/vivienda/" + name)
	if err != nil {
		t.Fatalf("reading the capture %s: %v", name, err)
	}
	return data
}

// contains reports whether the published lines carry s verbatim.
func contains(lines []string, s string) bool {
	for _, line := range lines {
		if line == s {
			return true
		}
	}
	return false
}

// TestParseProgrammesCapture pins the programmes the committed capture
// publishes: one per published h4, in page order, with the published
// requirements verbatim and the presentation channels of the page.
func TestParseProgrammesCapture(t *testing.T) {
	page, err := parseProgrammes(fixture(t, "alquiler-viviendas-sociales.html"))
	if err != nil {
		t.Fatalf("parseProgrammes: %v", err)
	}
	if got, want := len(page.Programmes), 3; got != want {
		t.Fatalf("the page answers %d programmes, want %d", got, want)
	}
	wantNames := []string{
		"Programa Municipal de Arrendamiento General",
		"Programa Municipal de Arrendamiento Intergeneracional",
		"Programa Municipal de Emancipación para Jóvenes (Casco Antiguo)",
	}
	wantIDs := []string{
		"programa-municipal-de-arrendamiento-general",
		"programa-municipal-de-arrendamiento-intergeneracional",
		"programa-municipal-de-emancipacion-para-jovenes-casco-antiguo",
	}
	for i, prog := range page.Programmes {
		if prog.Name != wantNames[i] {
			t.Errorf("programme %d name = %q, want %q", i, prog.Name, wantNames[i])
		}
		if prog.ID != wantIDs[i] {
			t.Errorf("programme %d id = %q, want %q", i, prog.ID, wantIDs[i])
		}
		if len(prog.Lines) == 0 {
			t.Errorf("programme %q answers no requirement lines", prog.Name)
		}
	}
	// The published requirements stay verbatim, byte for byte (P-04).
	general := page.Programmes[0]
	wantFirst := "Este programa está dirigido a cubrir la necesidad de alojamiento de la ciudadanía en general."
	if got := general.Lines[0]; got != wantFirst {
		t.Errorf("first line of the general programme = %q, want %q", got, wantFirst)
	}
	wantLimit := "Los ingresos de la unidad convivencial, que se encuentren en el Barrio de San Blas, deben tener ingresos inferiores o iguales a 2,5 veces IPREM."
	if !contains(general.Lines, wantLimit) {
		t.Errorf("the general programme lost the published San Blas IPREM limit")
	}
	emancipacion := page.Programmes[2]
	found := false
	for _, line := range emancipacion.Lines {
		if strings.Contains(line, "mayor de 18 y menor de 36 años") {
			found = true
		}
	}
	if !found {
		t.Error("the emancipación programme lost its published age requirement")
	}
	// The Intergeneracional section keeps its two published groups.
	inter := page.Programmes[1]
	if !strings.Contains(strings.Join(inter.Lines, "\n"), "Mayores de 65 años") ||
		!strings.Contains(strings.Join(inter.Lines, "\n"), "Jóvenes menores de 36 años") {
		t.Error("the intergeneracional programme lost its mayores/jóvenes groups")
	}
}

// TestParseProgrammesPresentation pins the published presentation
// channels: the electronic links and the in-person lines of the page.
func TestParseProgrammesPresentation(t *testing.T) {
	page, err := parseProgrammes(fixture(t, "alquiler-viviendas-sociales.html"))
	if err != nil {
		t.Fatalf("parseProgrammes: %v", err)
	}
	if len(page.Presentation.Electronic) == 0 {
		t.Fatal("the page answers no electronic channel")
	}
	wantLabel := "Solicitud inscripción"
	wantURL := "https://www.alicante.es/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal"
	first := page.Presentation.Electronic[0]
	if first.Label != wantLabel || first.URL != wantURL {
		t.Errorf("first electronic link = %q → %q, want %q → %q", first.Label, first.URL, wantLabel, wantURL)
	}
	if len(page.Presentation.InPerson) == 0 {
		t.Error("the page answers no in-person channel")
	}
}

// TestParseProgrammesChanged pins the source_changed guard: a body that
// lost the shape the capture documents stops with source_changed, never
// with a shorter answer (P-04).
func TestParseProgrammesChanged(t *testing.T) {
	body := fixture(t, "alquiler-viviendas-sociales.html")
	// Drop the anchor of the programmes block.
	trimmed := strings.Replace(string(body), "PROGRAMAS MUNICIPALES DE ARRENDAMIENTO</h3>", "OTRA COSA</h3>", 1)
	if _, err := parseProgrammes([]byte(trimmed)); err == nil {
		t.Fatal("a page without the programmes anchor parsed anyway")
	}
	// Drop one programme heading entirely: one h4 lost is one programme
	// lost, and its lines merge into the previous one.
	trimmed = strings.Replace(string(body), "<h4>Programa Municipal de Emancipación para Jóvenes (Casco Antiguo)</h4>", "", 1)
	page, err := parseProgrammes([]byte(trimmed))
	if err != nil {
		t.Fatalf("a dropped h4 is a partial loss the parse must still read honestly: %v", err)
	}
	if len(page.Programmes) != 2 {
		t.Errorf("a dropped h4 left %d programmes, want 2 (the anchor still holds)", len(page.Programmes))
	}
}

// TestParseCensusCapture pins the census trámite sheet: the object, the
// two-year validity and the responsible declaration, the models, the
// bases link, the documentation, and the identification handoff the
// presentation block carries with the direct tramitador href it publishes.
func TestParseCensusCapture(t *testing.T) {
	sheet, err := parseCensus(censoFixture(t, "inscripcion.html"))
	if err != nil {
		t.Fatalf("parseCensus: %v", err)
	}
	if sheet.Title == "" {
		t.Error("the sheet carries no title")
	}
	if len(sheet.Object) == 0 {
		t.Error("the sheet answers no object")
	}
	if !sheet.ValidityYears {
		t.Error("the sheet does not report the two-year validity it publishes")
	}
	if !sheet.ResponsibleDeclaration {
		t.Error("the sheet does not report the declaración responsable it publishes")
	}
	if len(sheet.Models) < 2 {
		t.Errorf("the sheet answers %d models, want at least the two PDF models of the capture", len(sheet.Models))
	}
	if sheet.Bases.URL == "" {
		t.Error("the sheet answers no bases link")
	}
	if got, want := sheet.Bases.URL, "https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf"; got != want {
		t.Errorf("bases URL = %q, want %q", got, want)
	}
	if len(sheet.Documentation) == 0 {
		t.Error("the sheet answers no documentation")
	}
	if !sheet.IdentificationRequired {
		t.Error("the presentation block links an identification tramitador: the sheet must report it")
	}
}

// TestParseCensusCarriesThePublishedTramitadorURL pins that the exact
// href of the field-tramite-enlace link travels on the parsed sheet: the
// published URL is data for the person to identify with certificate or
// Cl@ve and continue on their own, and the program never calls it.
func TestParseCensusCarriesThePublishedTramitadorURL(t *testing.T) {
	body := censoFixture(t, "inscripcion.html")
	sheet, err := parseCensus(body)
	if err != nil {
		t.Fatalf("parseCensus: %v", err)
	}
	want := "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV02&useClave=true"
	if sheet.TramitadorURL != want {
		t.Errorf("TramitadorURL = %q, want the published href %q", sheet.TramitadorURL, want)
	}
	if !strings.Contains(sheet.stringDump(), want) {
		t.Errorf("the parsed sheet does not carry the published tramitador href:\n%s", sheet.stringDump())
	}
}

// stringDump joins every URL and label the census sheet parsed, for the
// tests that pin what travels in the answer.
func (s CensusSheet) stringDump() string {
	parts := []string{s.Title, s.Bases.Label, s.Bases.URL, s.TramitadorURL}
	parts = append(parts, s.Object...)
	parts = append(parts, s.Documentation...)
	for _, m := range s.Models {
		parts = append(parts, m.Label, m.URL)
	}
	return strings.Join(parts, "\n")
}

// TestParseCensusChanged: a body that lost the fields the capture
// documents stops with source_changed.
func TestParseCensusChanged(t *testing.T) {
	body := censoFixture(t, "inscripcion.html")
	trimmed := strings.Replace(string(body), "field-tramite-bases", "field-tramite-otro", 1)
	if _, err := parseCensus([]byte(trimmed)); err == nil {
		t.Fatal("a sheet without its bases field parsed anyway")
	}
}

// basesUnreadableWithoutPDFTotext reports whether the machine has the
// external engine the capture's body text needs: the pure Go engine of
// internal/pdftext cannot decode every embedded font the capture carries,
// so on a machine without pdftotext the honest answer of parseBases is
// the typed unreadable error, never a shorter list of clauses (the shape
// the corpus tests of internal/pdftext follow).
func basesUnreadableWithoutPDFTotext(t *testing.T) bool {
	t.Helper()
	_, lookErr := exec.LookPath("pdftotext")
	return lookErr != nil
}

// TestParseBasesClauses pins the clause extraction of the bases PDF over
// the committed capture: the requirements clauses of the capture (8ª,
// 9ª, 12ª, 13ª, 19ª, 20ª) and the three programmes (7ª) come out with
// their number, their heading and their text, and the PortaFirmas noise
// of the seal pages never reaches a clause. On a machine without
// pdftotext the same capture must answer the honest unreadable error,
// never a shorter clause list and never a false changed web (S8: a test
// with a PDF passes with the binary off the PATH).
func TestParseBasesClauses(t *testing.T) {
	bases, err := parseBases(fixture(t, "bases-censo-demandantes-vivienda.pdf"))
	if basesUnreadableWithoutPDFTotext(t) {
		if err == nil {
			t.Fatal("a capture the engine cannot read answered clauses anyway")
		}
		e, ok := err.(*errs.Error)
		if !ok || e.Type != errs.TypeUpstreamUnavailable {
			t.Fatalf("error = %v, want the typed unreadable answer (exit 5), not a changed web", err)
		}
		if !strings.Contains(e.Message, BasesURL) {
			t.Errorf("the unreadable answer does not link the original: %s", e.Message)
		}
		return
	}
	if err != nil {
		t.Fatalf("parseBases: %v", err)
	}
	if got, want := len(bases.Clauses), 41; got != want {
		t.Fatalf("the bases answer %d clauses, want %d", got, want)
	}
	if bases.Pages != 70 {
		t.Errorf("the bases report %d pages, want 70", bases.Pages)
	}
	if bases.Quality == "none" {
		t.Error("the capture has a text layer: the quality must not be none")
	}
	byNumber := map[string]Clause{}
	for _, c := range bases.Clauses {
		byNumber[c.Number] = c
	}
	for _, n := range []string{"7", "8", "9", "12", "13", "19", "20"} {
		c, ok := byNumber[n]
		if !ok {
			t.Errorf("clause %s is missing", n)
			continue
		}
		if c.Heading == "" || c.Text == "" {
			t.Errorf("clause %s lost its heading or its text", n)
		}
	}
	if want := "Programas municipales en Arrendamiento"; !strings.Contains(byNumber["7"].Heading, want) {
		t.Errorf("clause 7 heading = %q, want it to name %q", byNumber["7"].Heading, want)
	}
	if want := "Registro de Demanda de Vivienda de la Comunitat Valenciana"; !strings.Contains(byNumber["9"].Text, want) {
		t.Errorf("clause 9 lost the published requirement about the Registro de Demanda")
	}
	if want := "dos años"; !strings.Contains(byNumber["20"].Text, want) {
		t.Errorf("clause 20 lost the published two-year validity")
	}
	for _, c := range bases.Clauses {
		if strings.Contains(c.Text, "Código Seguro de Verificación") || strings.Contains(c.Text, "Doc. Anexado PortaFirmas") {
			t.Errorf("clause %s carries PortaFirmas noise", c.Number)
		}
		if strings.Contains(c.Heading, "Código Seguro de Verificación") {
			t.Errorf("clause %s heading carries PortaFirmas noise", c.Number)
		}
	}
}

// TestParseBasesClauseNine pins the split of clause 9ª: the common
// requirements and the three specific sections of the programmes, as the
// bases publish them. Engine-aware like the capture test above.
func TestParseBasesClauseNine(t *testing.T) {
	bases, err := parseBases(fixture(t, "bases-censo-demandantes-vivienda.pdf"))
	if basesUnreadableWithoutPDFTotext(t) {
		if err == nil {
			t.Fatal("a capture the engine cannot read answered clauses anyway")
		}
		return
	}
	if err != nil {
		t.Fatalf("parseBases: %v", err)
	}
	var nine *Clause
	for i, c := range bases.Clauses {
		if c.Number == "9" {
			nine = &bases.Clauses[i]
		}
	}
	if nine == nil {
		t.Fatal("clause 9 is missing")
	}
	access, err := ClauseNine(nine.Text)
	if err != nil {
		t.Fatalf("clauseNine: %v", err)
	}
	if got, want := len(access.Common), 5; got != want {
		t.Fatalf("clause 9 answers %d common requirements, want %d", got, want)
	}
	if !strings.Contains(access.Common[0], "Registro de Demanda de Vivienda de la Comunitat Valenciana") {
		t.Errorf("common item 1 = %q, want the Registro de Demanda requirement", access.Common[0])
	}
	if got, want := len(access.Sections), 3; got != want {
		t.Fatalf("clause 9 answers %d specific sections, want %d", got, want)
	}
	wantLetters := []string{"A", "B", "C"}
	for i, s := range access.Sections {
		if s.Letter != wantLetters[i] {
			t.Errorf("section %d letter = %q, want %q", i, s.Letter, wantLetters[i])
		}
		if len(s.Lines) == 0 {
			t.Errorf("section %s carries no lines", s.Letter)
		}
	}
	if want := "2,5 veces IPREM"; !strings.Contains(strings.Join(access.Sections[0].Lines, "\n"), want) {
		t.Errorf("section A lost the published IPREM limit of the San Blas neighbourhood")
	}
}

// TestParseBasesChanged pins the source_changed guard of the PDF: a
// document without a text layer or without clauses stops with
// source_changed, never with an invented list.
func TestParseBasesChanged(t *testing.T) {
	if _, err := parseBases([]byte("esto no es un pdf")); err == nil {
		t.Fatal("a non-PDF body parsed anyway")
	}
}
