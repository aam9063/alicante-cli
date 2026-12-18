package incidencias

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// capturedBody is the committed capture of the trámite sheet, the only
// fixture the parser tests need: the parser is pinned to the shape the
// portal served on 2026-12-14 (testdata/avisos/README.md).
func capturedBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "avisos", "avisos-incidencias-y-solicitud-informacion.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// capturedTime is the fetch moment the tests stamp, fixed so nothing
// depends on the clock.
var capturedTime = time.Date(2026, 12, 14, 12, 0, 0, 0, time.FixedZone("CET", 3600))

// TestParsePageServesTheCapture: the parser answers the channels as the
// sheet publishes them — the general list in the page's own order, the
// concessionaries' list after it, each channel with its links and its phone
// pieces as published — and nothing is re-grouped by incident type (P-04).
func TestParsePageServesTheCapture(t *testing.T) {
	page, err := parsePage(capturedBody(t), capturedTime)
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if len(page.General) != 5 {
		t.Fatalf("the general list carries %d channels, want the 5 the capture publishes", len(page.General))
	}
	if len(page.Concessionaries) != 3 {
		t.Fatalf("the concessionaries' list carries %d channels, want the 3 the capture publishes", len(page.Concessionaries))
	}
	wantGeneral := []string{
		"A través del siguiente FORMULARIO.",
		"A través de las redes sociales SAIC.",
		"A través del Servicio de Atención Telefónica 010 - [[TELEFONO_OCULTO]].",
		"Presencialmente con cita previa en las Oficinas de Atención Ciudadana (OAC), con modelo de Instancia General del Ayuntamiento.",
		"A través de la Sede Electrónica.",
	}
	for i, want := range wantGeneral {
		if page.General[i].Text != want {
			t.Errorf("general channel %d text %q, want the published wording verbatim %q", i, page.General[i].Text, want)
		}
	}
	wantConcessionaries := []string{
		"Aguas de Alicante: Tel. [[TELEFONO_OCULTO]] / www.aguasdealicante.es/contacta",
		"Limpieza Pública 'Tú haces Alicante': Whatsapp [[TELEFONO_OCULTO]] / Tel. [[TELEFONO_OCULTO]] / https://tuhacesalicante.com",
		"Tratamiento contra plagas Mancomunidad de l'Alacantí: Tel. [[TELEFONO_OCULTO]] / http://www.mancomunidad-alacanti.org/denuncias/",
	}
	for i, want := range wantConcessionaries {
		if page.Concessionaries[i].Text != want {
			t.Errorf("concessionary channel %d text %q, want the published wording verbatim %q", i, page.Concessionaries[i].Text, want)
		}
	}
}

// TestParsePageServesThePublishedLinks: every anchor the sheet publishes
// stays, with its label and its target byte for byte, in the page's own
// order — the OAC item publishes two, and both stay (P-04).
func TestParsePageServesThePublishedLinks(t *testing.T) {
	page, err := parsePage(capturedBody(t), capturedTime)
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if len(page.General[0].Links) != 1 {
		t.Fatalf("the form channel carries %d links, want 1", len(page.General[0].Links))
	}
	if page.FormURL != "https://www.alicante.es/es/formularios/formulario-avisos-incidencias-y-solicitud-informacion" {
		t.Errorf("FormURL %q, want the link the sheet publishes for the form", page.FormURL)
	}
	if page.General[3].Links[0].Label != "Oficinas de Atención Ciudadana (OAC)" {
		t.Errorf("OAC label %q", page.General[3].Links[0].Label)
	}
	if page.General[3].Links[0].URL != "https://www.alicante.es/es/contenidos/oficinas-atencion-ciudadana-oac" {
		t.Errorf("OAC url %q", page.General[3].Links[0].URL)
	}
	if page.General[3].Links[1].Label != "Instancia General" {
		t.Errorf("second anchor label %q, want the one the sheet publishes", page.General[3].Links[1].Label)
	}
	if page.General[3].Links[1].URL != "http://www.alicante.es/es/tramites/instancia-general-del-ayuntamiento-alicante" {
		t.Errorf("second anchor url %q", page.General[3].Links[1].URL)
	}
	if page.Concessionaries[1].Links[0].URL != "https://tuhacesalicante.com/atencion-al-ciudadano/" {
		t.Errorf("cleaning url %q, want the one the sheet publishes", page.Concessionaries[1].Links[0].URL)
	}
	if page.Concessionaries[2].Links[0].URL != "http://www.mancomunidad-alacanti.org/denuncias/" {
		t.Errorf("pests url %q", page.Concessionaries[2].Links[0].URL)
	}
}

// TestParsePageServesThePublishedPhones: the phone pieces stay exactly as
// the sheet writes them. The committed capture masks the digits, so the
// assertions pin the shape — the masked token, never the digits (L5) — and
// the service number 010 stays in the text instead of becoming a phone
// piece, while the cleaning channel keeps its two published phones
// (WhatsApp and telephone).
func TestParsePageServesThePublishedPhones(t *testing.T) {
	page, err := parsePage(capturedBody(t), capturedTime)
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	for i, channel := range page.General {
		if i == 2 {
			continue
		}
		if len(channel.Phones) != 0 {
			t.Errorf("general channel %d carries %d phones, want none: %v", i, len(channel.Phones), channel.Phones)
		}
	}
	if phones := page.General[2].Phones; len(phones) != 1 || !phoneShaped(phones[0]) {
		t.Errorf("the 010 channel carries %v, want one published phone piece", phones)
	}
	if phones := page.General[2].Phones; len(phones) != 1 || phones[0] != "[[TELEFONO_OCULTO]]" {
		t.Errorf("the 010 channel carries %v, want the masked token of the capture", phones)
	}
	if phones := page.Concessionaries[0].Phones; len(phones) != 1 || phones[0] != "[[TELEFONO_OCULTO]]" {
		t.Errorf("the water channel carries %v, want the masked token of the capture", phones)
	}
	if phones := page.Concessionaries[1].Phones; len(phones) != 2 || phones[0] != "[[TELEFONO_OCULTO]]" || phones[1] != "[[TELEFONO_OCULTO]]" {
		t.Errorf("the cleaning channel carries %v, want the two phones the sheet publishes (WhatsApp and telephone)", phones)
	}
	if phones := page.Concessionaries[2].Phones; len(phones) != 1 || phones[0] != "[[TELEFONO_OCULTO]]" {
		t.Errorf("the pests channel carries %v, want the masked token of the capture", phones)
	}
}

// TestPhoneShapedIsAboutTheForm: the shape check counts digits and never
// compares them, so a live wording with the separators the sheet uses is a
// phone and a short number or a text is not (L5).
func TestPhoneShapedIsAboutTheForm(t *testing.T) {
	for _, piece := range []string{"965149280", "965 14 92 80", "965-14-92-80", "+34 965 149280", "[[TELEFONO_OCULTO]]"} {
		if !phoneShaped(piece) {
			t.Errorf("phoneShaped(%q) = false, want true", piece)
		}
	}
	for _, piece := range []string{"010", "FORMULARIO", "96514", "", "www.alicante.es"} {
		if phoneShaped(piece) {
			t.Errorf("phoneShaped(%q) = true, want false", piece)
		}
	}
}

// TestParsePageStampsTheFreshness: the fetch moment the caller stamps stays
// on the page (P-08).
func TestParsePageStampsTheFreshness(t *testing.T) {
	page, err := parsePage(capturedBody(t), capturedTime)
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if !page.RetrievedAt.Equal(capturedTime) {
		t.Errorf("retrieved_at %v, want %v", page.RetrievedAt, capturedTime)
	}
}

// TestParsePageRejectsAForeignShape: a body that lost any of the parts the
// row serves is a source_changed, never a shorter sheet (P-04).
func TestParsePageRejectsAForeignShape(t *testing.T) {
	body := string(capturedBody(t))
	cuts := []struct {
		name string
		mark string
	}{
		{"the content type", "node-type-tramites"},
		{"the description field", "field-name-field-tramite-descripcion"},
		{"the general list heading", "¿Dónde pueden presentarse?"},
		{"the concessionaries' paragraph", "<strong>Además</strong>"},
		{"the form link", "FORMULARIO"},
		{"both lists", "<ul>"},
	}
	for _, cut := range cuts {
		cutBody := strings.ReplaceAll(body, cut.mark, "eliminado")
		if _, err := parsePage([]byte(cutBody), capturedTime); err == nil {
			t.Errorf("a sheet without %s was parsed instead of refused", cut.name)
		} else {
			assertChanged(t, err)
		}
	}
	if _, err := parsePage([]byte("<html>otra cosa</html>"), capturedTime); err == nil {
		t.Error("a foreign content type was parsed instead of refused")
	} else {
		assertChanged(t, err)
	}
}

// assertChanged checks that the error is the typed source_changed failure
// with its stable exit code and its issue-link message (§6.3).
func assertChanged(t *testing.T, err error) {
	t.Helper()
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error of internal/errs", err, err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
	if code := errs.ExitCode(e.Type); code != 7 {
		t.Errorf("exit code for source_changed is %d, want 7", code)
	}
	if !strings.Contains(e.Message, "ha cambiado") {
		t.Errorf("error message %q does not say the web changed", e.Message)
	}
}

// TestParseDoesNotDropAnAnchorInSilence: an anchor whose label or address
// comes out empty, or one whose shape the parser does not read, is a shape
// change — serving the channel without its link would look complete and not
// be it (JD-A-002).
func TestParseDoesNotDropAnAnchorInSilence(t *testing.T) {
	body := string(capturedBody(t))
	broken := strings.Replace(body, `>FORMULARIO</a>`, `></a>`, 1)
	if broken == body {
		t.Fatal("the capture changed: the form anchor the test empties is no longer there")
	}
	_, err := parsePage([]byte(broken), time.Unix(0, 0).UTC())
	if err == nil {
		t.Fatal("the parse served a list with an anchor it could not read")
	}
	assertErrs(t, err, errs.TypeSourceChanged)
}
