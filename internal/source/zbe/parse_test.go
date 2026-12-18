package zbe

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fixtureBody loads the committed capture of the page: the Drupal content
// page of the portal, UTF-8, with the institutional phone numbers and the
// office address masked the way the other captures are. Tests must never
// transcode it.
func fixtureBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "zbe", "preguntas-frecuentes-zbe-alicante.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// TestParseCaptureServesTheThirteenQuestions pins the published shape: the
// thirteen numbered questions of the capture, in order, with the number the
// page writes (P-04).
func TestParseCaptureServesTheThirteenQuestions(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(1765630000, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if page.Title != "Preguntas frecuentes sobre la ZBE de Alicante" {
		t.Errorf("title %q, want the published one", page.Title)
	}
	if len(page.FAQs) != 13 {
		t.Fatalf("the capture publishes 13 questions, got %d", len(page.FAQs))
	}
	for i, faq := range page.FAQs {
		if faq.Number != i+1 {
			t.Errorf("question %d carries the number %d, want %d", i, faq.Number, i+1)
		}
		if faq.Question == "" {
			t.Errorf("question %d has no text", faq.Number)
		}
		if faq.Answer == "" {
			t.Errorf("question %d has no answer", faq.Number)
		}
	}
	first := page.FAQs[0]
	if first.Question != "¿Qué es la Zona de Bajas Emisiones (ZBE) de Alicante?" {
		t.Errorf("first question %q, want the published one verbatim", first.Question)
	}
	if !strings.Contains(first.Answer, "No implica restricciones de acceso automáticas") {
		t.Errorf("first answer does not carry the published sentence: %q", first.Answer)
	}
}

// TestParseKeepsTheAnswerParagraphs: an answer of several paragraphs keeps
// them, one per line, in the order the page publishes them (P-04).
func TestParseKeepsTheAnswerParagraphs(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	first := page.FAQs[0]
	lines := strings.Split(first.Answer, "\n")
	if len(lines) != 2 {
		t.Fatalf("the first answer publishes 2 paragraphs, got %d: %q", len(lines), first.Answer)
	}
	if !strings.HasPrefix(lines[0], "La ZBE de Alicante #AlicanTeCuida es una iniciativa") {
		t.Errorf("first paragraph %q, want the published one", lines[0])
	}
	if !strings.HasPrefix(lines[1], "No implica restricciones de acceso automáticas") {
		t.Errorf("second paragraph %q, want the published one", lines[1])
	}
}

// TestParseCollectsThePublishedLinks: the second answer links the municipal
// page of the ZBE and the eleventh publishes no http link after the
// anonymised mailto, so no answer invents one.
func TestParseCollectsThePublishedLinks(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	second := page.FAQs[1]
	if len(second.Links) != 1 {
		t.Fatalf("the second answer publishes 1 link, got %v", second.Links)
	}
	if second.Links[0] != "https://www.alicante.es/es/contenidos/nuevo-alicante-zona-bajas-emisiones-alicante" {
		t.Errorf("link %q, want the published one", second.Links[0])
	}
	for _, faq := range page.FAQs {
		for _, link := range faq.Links {
			if strings.HasPrefix(link, "mailto:") {
				t.Errorf("question %d serves a mailto link: %q", faq.Number, link)
			}
		}
	}
}

// TestParseAnswersCarryNoMarkup: the served answers are text, with no tag
// left and the entities decoded, so the render never prints HTML (P-04).
func TestParseAnswersCarryNoMarkup(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	for _, faq := range page.FAQs {
		if strings.ContainsAny(faq.Answer, "<>") {
			t.Errorf("question %d keeps markup: %q", faq.Number, faq.Answer)
		}
		for _, entity := range []string{"&nbsp;", "&amp;", "&quot;", "&#"} {
			if strings.Contains(faq.Answer, entity) {
				t.Errorf("question %d keeps the entity %q: %q", faq.Number, entity, faq.Answer)
			}
		}
		if strings.Contains(faq.Answer, "\u00a0") {
			t.Errorf("question %d keeps a non-breaking space", faq.Number)
		}
	}
}

// TestParseReadsTheUpdateStamp: the page publishes `og:updated_time`, and
// the parser serves that instant as the page's own update stamp (P-04), not
// the fetch clock.
func TestParseReadsTheUpdateStamp(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if page.UpdatedAt == nil {
		t.Fatal("the capture publishes og:updated_time and the parser read none")
	}
	if got := page.UpdatedAt.Format(time.RFC3339); got != "2026-07-27T13:10:51+02:00" {
		t.Errorf("update stamp %q, want the published one", got)
	}
}

// TestParseRefusesAPageWithoutBody: a page that loses the body field stops
// with source_changed instead of serving an empty answer (P-04).
func TestParseRefusesAPageWithoutBody(t *testing.T) {
	body := []byte(`<html><head><title>x</title></head><body><h1 id="page-title">ZBE</h1><div>sin cuerpo</div></body></html>`)
	_, err := parsePage(body, time.Unix(0, 0).UTC())
	if !isSourceChanged(t, err) {
		t.Fatalf("want a source_changed failure, got %v", err)
	}
}

// TestParseRefusesAPageWithoutTitle: the title is part of the shape.
func TestParseRefusesAPageWithoutTitle(t *testing.T) {
	body := []byte(`<html><body><div property="content:encoded"><p><strong>1. Uno</strong></p><p>Dos.</p></div></div></div></body></html>`)
	_, err := parsePage(body, time.Unix(0, 0).UTC())
	if !isSourceChanged(t, err) {
		t.Fatalf("want a source_changed failure, got %v", err)
	}
}

// TestParseRefusesQuestionsOutOfOrder: the page numbers its questions, so a
// repeated or out-of-order number is a shape change (P-04).
func TestParseRefusesQuestionsOutOfOrder(t *testing.T) {
	body := []byte(`<html><body><h1 id="page-title">ZBE</h1><div property="content:encoded">` +
		`<p><strong>2. Dos</strong></p><p>Respuesta.</p>` +
		`<p><strong>1. Uno</strong></p><p>Respuesta.</p>` +
		`</div></div></div></body></html>`)
	_, err := parsePage(body, time.Unix(0, 0).UTC())
	if !isSourceChanged(t, err) {
		t.Fatalf("want a source_changed failure, got %v", err)
	}
}

// TestParseRefusesAQuestionWithoutAnswer: a question with no answer is not
// something to serve as it came (P-04).
func TestParseRefusesAQuestionWithoutAnswer(t *testing.T) {
	body := []byte(`<html><body><h1 id="page-title">ZBE</h1><div property="content:encoded">` +
		`<p><strong>1. Uno</strong></p>` +
		`</div></div></div></body></html>`)
	_, err := parsePage(body, time.Unix(0, 0).UTC())
	if !isSourceChanged(t, err) {
		t.Fatalf("want a source_changed failure, got %v", err)
	}
}

// isSourceChanged reports whether err is the typed source_changed failure of
// the package, and fails the test when it is some other error.
func isSourceChanged(t *testing.T, err error) bool {
	t.Helper()
	if err == nil {
		return false
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("want a typed error, got %T: %v", err, err)
	}
	return e.Type == errs.TypeSourceChanged
}

// TestParseReadsQuestionTenWithThePublishedMarkup: the portal leaves the
// «1» of question 10 outside the <strong> (`<p>1<strong>0. ¿Qué pasa…`).
// The parser still opens the question, because the text outside the bold run
// is the bare digit of the number, and serves the published question as one
// question and not as the tail of the previous answer (P-04).
func TestParseReadsQuestionTenWithThePublishedMarkup(t *testing.T) {
	page, err := parsePage(fixtureBody(t), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	var ten *FAQ
	for i := range page.FAQs {
		if page.FAQs[i].Number == 10 {
			ten = &page.FAQs[i]
		}
	}
	if ten == nil {
		t.Fatal("the capture publishes question 10 and the parser dropped it")
	}
	if ten.Question != "¿Qué pasa si mi vehículo es necesario para mi trabajo pero no tiene etiqueta?" {
		t.Errorf("question 10 %q, want the published one verbatim", ten.Question)
	}
	if !strings.HasPrefix(ten.Answer, "Puede continuar utilizando su vehículo") {
		t.Errorf("question 10 answer %q, want the published one", ten.Answer)
	}
	for _, faq := range page.FAQs {
		if strings.Contains(faq.Answer, "¿Qué pasa si mi vehículo") {
			t.Errorf("question %d swallowed the header of question 10", faq.Number)
		}
	}
}

// TestParseDoesNotPromoteABareNumberToAQuestion: a bold paragraph that is
// only a number («2026») is not a question header. The separator after the
// number is mandatory, so the header rule that reads the portal's
// `<p>1<strong>0. …` cannot turn a year into «Pregunta 202» (JD-A-004).
func TestParseDoesNotPromoteABareNumberToAQuestion(t *testing.T) {
	body := []byte(`<html><body><h1 id="page-title">ZBE</h1><div property="content:encoded">` +
		`<p><strong>1. ¿Qué es la ZBE?</strong></p><p>Una iniciativa municipal.</p>` +
		`<p><strong>2026</strong></p><p>El año en que se revisa la ordenanza.</p>` +
		`</div></div></div></body></html>`)
	page, err := parsePage(body, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if len(page.FAQs) != 1 {
		t.Fatalf("the page publishes 1 numbered question, got %d", len(page.FAQs))
	}
	if page.FAQs[0].Number != 1 {
		t.Errorf("question number %d, want 1", page.FAQs[0].Number)
	}
	if !strings.Contains(page.FAQs[0].Answer, "El año en que se revisa la ordenanza") {
		t.Errorf("the year paragraph did not stay as prose of the answer: %q", page.FAQs[0].Answer)
	}
}
