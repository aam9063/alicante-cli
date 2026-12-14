package perdidos

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// capturedBody is the committed capture of the contenidos page, the only
// fixture the parser tests need: the parser is pinned to the shape the
// portal served on 2026-12-13.
func capturedBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "perdidos", "objetos-perdidos.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// capturedTime is the fetch moment the tests stamp, fixed so nothing
// depends on the clock.
var capturedTime = time.Date(2026, 12, 13, 12, 0, 0, 0, time.FixedZone("CET", 3600))

// TestParsePageServesTheCapture: the parser answers the procedure one
// paragraph per published paragraph, the hours, the office and the
// announcement fact, every line verbatim as the page publishes it (P-04).
func TestParsePageServesTheCapture(t *testing.T) {
	page, err := parsePage(capturedBody(t), capturedTime)
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if page.Title != "Objetos perdidos" {
		t.Errorf("title %q", page.Title)
	}
	wantProcedure := []string{
		"Si usted ha encontrado algún objeto perdido debe entregarlo a cualquiera de nuestros Agentes.",
		"En caso de pérdida, le será enviado por correo o recibirá aviso. Si algún objeto que debido a su tamaño no pudiera serle enviado por correo, se le enviará una carta comunicándole el hallazgo a su dirección.",
		"Si los documentos que aparezcan son de fácil envío, los recibirá por correo ordinario en su domicilio.",
		"Si usted no reside en Alicante, el hallazgo le será enviado a la Policía Local de la localidad que figure en sus documentos para que se los entreguen.",
		"Si usted es extranjero o reside fuera de España, el hallazgo se enviará a la oficina consular de su país en Alicante o ciudad a la que corresponda por nuestra demarcación.",
		"En breve dispondremos de un portal on line para realizar consultas.",
	}
	if len(page.Procedure) != len(wantProcedure) {
		t.Fatalf("procedure carries %d paragraphs, want %d", len(page.Procedure), len(wantProcedure))
	}
	for i, p := range wantProcedure {
		if page.Procedure[i] != p {
			t.Errorf("procedure %d %q, want %q", i, page.Procedure[i], p)
		}
	}
	wantHours := []string{
		"Atención presencial en las oficinas: 8:00 h. a 13:30 h.",
		"SÁBADOS, DOMINGOS Y FESTIVOS CERRADO.",
	}
	if len(page.Hours) != len(wantHours) {
		t.Fatalf("hours carry %d lines, want %d", len(page.Hours), len(wantHours))
	}
	for i, h := range wantHours {
		if page.Hours[i] != h {
			t.Errorf("hours %d %q, want %q", i, page.Hours[i], h)
		}
	}
	wantOffice := "Oficina situada en Avda. D. Julián Besteiro nº 15 (Edificio Jefatura Policía Local)"
	if page.Office != wantOffice {
		t.Errorf("office %q, want %q", page.Office, wantOffice)
	}
	if page.OnlineQueryAnnounced == nil || !*page.OnlineQueryAnnounced {
		t.Error("the page announces the online portal: the fact must be true (L5)")
	}
	if page.PublishedAt != "2023-04-05T16:26:58+02:00" {
		t.Errorf("published_at %q", page.PublishedAt)
	}
	if page.ChangedAt != "2023-04-05" {
		t.Errorf("changed_at %q", page.ChangedAt)
	}
	if !page.RetrievedAt.Equal(capturedTime) {
		t.Errorf("retrieved_at %v, want %v", page.RetrievedAt, capturedTime)
	}
}

// TestParsePageRejectsAForeignShape: a body that lost the procedure, the
// «Horario» section, the office or the announcement is a source_changed,
// never a shorter page (P-04).
func TestParsePageRejectsAForeignShape(t *testing.T) {
	body := string(capturedBody(t))
	cuts := []struct {
		name string
		mark string
	}{
		{"the «Horario» heading", "<h2>Horario</h2>"},
		{"the attention line", "Atención presencial en las oficinas"},
		{"the office line", "Oficina situada en"},
	}
	// A textual cut has to remove every copy of the phrase: the portal
	// repeats the description in its meta tags, and the parser only reads
	// the field.
	for _, cut := range cuts {
		cutBody := strings.ReplaceAll(body, cut.mark, "eliminado")
		if _, err := parsePage([]byte(cutBody), capturedTime); err == nil {
			t.Errorf("a page without %s was parsed instead of refused", cut.name)
		} else if !strings.Contains(err.Error(), "ha cambiado") {
			t.Errorf("a page without %s answered %v, want the source_changed message", cut.name, err)
		}
	}
	// The requirement «at least one published paragraph of procedure» is
	// violated by a page whose body carries no paragraph at all before the
	// «Horario» heading: every paragraph is removed, the rest stays.
	procedureGone := regexp.MustCompile(`(?s)<h2>Horario</h2>`).ReplaceAllString(
		regexp.MustCompile(`(?s)<p[^>]*>.*?</p>`).ReplaceAllString(body, ""), "<h2>Horario</h2>")
	if _, err := parsePage([]byte(procedureGone), capturedTime); err == nil {
		t.Error("a page with no procedure paragraph was parsed instead of refused")
	}
	if _, err := parsePage([]byte("<html>otra cosa</html>"), capturedTime); err == nil {
		t.Error("a foreign content type was parsed instead of refused")
	}
}
