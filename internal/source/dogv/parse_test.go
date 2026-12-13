package dogv

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fixturePath resolves a committed capture of the DOGV SPIKE-05.
func fixturePath(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "..", "testdata", "publicaciones", "dogv", name)
}

// fixtureBytes loads a committed capture of the DOGV SPIKE-05.
func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(fixturePath(t, name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// TestCapturesPresent guards against a silent path break of the captures
// every other test reads (SPIKE-05, 2026-12-10).
func TestCapturesPresent(t *testing.T) {
	for _, name := range []string{
		"api_dogv_date.json", "api_latest.json", "api_id.json",
		"api_organismos.json", "api_map.txt", "avis_legal.txt",
		"robots.txt", "frontend.resultat.html", "resultat.form.txt",
	} {
		if _, err := os.Stat(fixturePath(t, name)); err != nil {
			t.Errorf("capture %s is missing: %v", name, err)
		}
	}
}

// TestParseReadsTheCapture parses the committed day capture (2026-12-10, nº
// 10511): the header number, the date the response stamps and the shape of
// the dispositions, byte for byte (P-04).
func TestParseReadsTheCapture(t *testing.T) {
	parsed, err := parseDay(fixtureBytes(t, "api_dogv_date.json"))
	if err != nil {
		t.Fatalf("parseDay: %v", err)
	}
	if parsed.Number != "10511" {
		t.Errorf("Number %q, want 10511", parsed.Number)
	}
	if parsed.Date != "2026-12-10" {
		t.Errorf("Date %q, want 2026-12-10", parsed.Date)
	}
	if parsed.Total != 62 {
		t.Errorf("Total %d, want the 62 dispositions of the capture", parsed.Total)
	}
	if len(parsed.Items) != 62 {
		t.Fatalf("items %d, want 62", len(parsed.Items))
	}
	// One disposition of the capture, read byte for byte: the Catarroja
	// announcement (another municipality, never the Ayuntamiento's).
	var catarroja *rawItem
	for i := range parsed.Items {
		if parsed.Items[i].codigoInsercion == "2026/36505" {
			catarroja = &parsed.Items[i]
		}
	}
	if catarroja == nil {
		t.Fatal("the capture's Ayuntamiento de Catarroja disposition is missing")
	}
	want := "ANUNCIO del nombramiento como personal funcionario en prácticas en la categoría de personal auxiliar administrativo. Código de convocatoria: 1809582J."
	if catarroja.titulo != want {
		t.Errorf("titulo %q, want %q", catarroja.titulo, want)
	}
	if catarroja.organismo != "Ayuntamiento de Catarroja" {
		t.Errorf("organismo %q, want Ayuntamiento de Catarroja", catarroja.organismo)
	}
	if catarroja.kind != "B) NOMBRAMIENTOS Y CESES" {
		t.Errorf("kind %q, want the subsection of the capture", catarroja.kind)
	}
}

// TestParseRejectsUnexpectedShapes: a body that stopped answering as the
// capture documents stops the parse with source_changed, never a guess.
func TestParseRejectsUnexpectedShapes(t *testing.T) {
	cases := map[string]string{
		"not json":               `<html>no json</html>`,
		"no header":              `{"fechaSumario":"10-12-2026","disposiciones":[]}`,
		"no date":                `{"cabecera":{"numeroDogv":10511},"disposiciones":[]}`,
		"bad date":               `{"cabecera":{"numeroDogv":10511},"fechaSumario":"2026/12/10","disposiciones":[]}`,
		"no numero":              `{"cabecera":{},"fechaSumario":"10-12-2026","disposiciones":[]}`,
		"dispositions garbage":   `{"cabecera":{"numeroDogv":10511},"fechaSumario":"10-12-2026","disposiciones":42}`,
		"item without title":     `{"cabecera":{"numeroDogv":10511},"fechaSumario":"10-12-2026","disposiciones":[{"id":1,"codigoInsercion":"2026/1"}]}`,
		"item without insercion": `{"cabecera":{"numeroDogv":10511},"fechaSumario":"10-12-2026","disposiciones":[{"id":1,"titulo":"ANUNCIO"}]}`,
	}
	for name, body := range cases {
		if _, err := parseDay([]byte(body)); err == nil {
			t.Errorf("%s: parseDay answered without error", name)
		}
	}
}

// TestParseDayWithoutDispositions: an empty dispositions list is a valid
// shape (S5: a day the Ayuntamiento publishes nothing is empty data, not an
// error), and a missing key reads as empty too.
func TestParseDayWithoutDispositions(t *testing.T) {
	for _, body := range []string{
		`{"cabecera":{"numeroDogv":10511},"fechaSumario":"10-12-2026","disposiciones":[]}`,
		`{"cabecera":{"numeroDogv":10511},"fechaSumario":"10-12-2026"}`,
		`{"cabecera":{"numeroDogv":10511},"fechaSumario":"10-12-2026","disposiciones":null}`,
	} {
		parsed, err := parseDay([]byte(body))
		if err != nil {
			t.Fatalf("parseDay(%s): %v", body, err)
		}
		if len(parsed.Items) != 0 || parsed.Total != 0 {
			t.Errorf("parseDay(%s): items %+v, want empty", body, parsed.Items)
		}
	}
}

// TestParseAcceptsSingleObjectDispositions: the DOGV frontend bundle shows
// the API collapsing single values into objects elsewhere (SPIKE-05 §4.4);
// the parser accepts both forms like the BOE branch does.
func TestParseAcceptsSingleObjectDispositions(t *testing.T) {
	body := `{"cabecera":{"numeroDogv":10511},"fechaSumario":"10-12-2026","disposiciones":{"id":1,"titulo":"ANUNCIO","organismo":"Ayuntamiento de Alicante","codigoInsercion":"2026/1"}}`
	parsed, err := parseDay([]byte(body))
	if err != nil {
		t.Fatalf("parseDay: %v", err)
	}
	if parsed.Total != 1 || len(parsed.Items) != 1 {
		t.Fatalf("items %+v, want the single object form", parsed.Items)
	}
}

// TestParseOnlyTheObservedEmptyDocumentIsNoPublication pins the border of the
// PUB-06 exception (review JD-A-002, JD-A-004, JD-A-005): only the document the
// DOGV was observed to send on a day without publication — every section
// present and literally null — is «no hay DOGV». An error envelope, a missing
// key or a header with number 0 are still a changed shape (exit 7).
func TestParseOnlyTheObservedEmptyDocumentIsNoPublication(t *testing.T) {
	cases := []struct {
		name string
		body string
		// noPublication is what the parser must answer.
		noPublication bool
	}{
		{
			name:          "the captured empty day",
			body:          `{"cabecera":null,"disposiciones":null,"esBis":null,"fechaSumario":null,"codigoInsercion":null,"existeUrl":null,"urlPdf":null}`,
			noPublication: true,
		},
		{
			name:          "an error envelope with 200",
			body:          `{"error":"fallo interno","codigo":500}`,
			noPublication: false,
		},
		{
			name:          "an empty object",
			body:          `{}`,
			noPublication: false,
		},
		{
			name:          "the empty day with a section missing",
			body:          `{"cabecera":null,"fechaSumario":null}`,
			noPublication: false,
		},
		{
			name:          "a header without number and a stamped date",
			body:          `{"cabecera":{"numeroDogv":0},"disposiciones":null,"fechaSumario":"12-12-2026"}`,
			noPublication: false,
		},
		{
			name:          "a header without number and an empty list",
			body:          `{"cabecera":null,"disposiciones":[],"fechaSumario":null}`,
			noPublication: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			day, err := parseDay([]byte(tc.body))
			if tc.noPublication {
				if err != nil {
					t.Fatalf("parseDay: %v, want the empty day", err)
				}
				if !day.NoPublication {
					t.Error("NoPublication = false, want true")
				}
				return
			}
			if err == nil {
				t.Fatalf("parseDay answered %+v with no error, want a source-changed error", day)
			}
			var e *errs.Error
			if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
				t.Errorf("error = %v, want a source-changed error", err)
			}
		})
	}
}
