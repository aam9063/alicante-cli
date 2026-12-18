package boe

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// rawSumarioFixture loads the committed raw capture of one day's sumario
// (SPIKE-05: testdata/publicaciones/boe/sumario20261014.raw.json, the
// unedited API response of 2026-10-14): the shape of the source, byte for
// byte.
func rawSumarioFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "boe", "sumario20261014.raw.json"))
	if err != nil {
		t.Fatalf("reading the committed sumario capture: %v", err)
	}
	return body
}

// departamentosFixture loads the committed capture of the department
// catalogue the API itself serves (testdata/publicaciones/boe/departamentos.json).
func departamentosFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "boe", "departamentos.json"))
	if err != nil {
		t.Fatalf("reading the committed departamentos capture: %v", err)
	}
	return body
}

// TestParseSumarioReadsTheCommittedCapture pins the shape the source
// documents (SPIKE-05 §2.2): data.sumario → metadatos → diario[] →
// seccion[] → departamento[] → epigrafe[] → item, with the day stamped by
// metadatos.fecha_publicacion and the announcement fields read from item.
func TestParseSumarioReadsTheCommittedCapture(t *testing.T) {
	parsed, err := parseSumario(rawSumarioFixture(t))
	if err != nil {
		t.Fatalf("parseSumario: %v", err)
	}
	if parsed.Date != "20261014" {
		t.Errorf("Date %q, want 20261014 (metadatos.fecha_publicacion)", parsed.Date)
	}
	if parsed.Number != "255" {
		t.Errorf("Number %q, want 255 (diario.numero)", parsed.Number)
	}
	// The capture holds 28 epigrafes whose item is a JSON object and the
	// rest as arrays: the count only reaches 128 when both forms parse.
	if len(parsed.Items) != 128 {
		t.Fatalf("got %d items, want 128", len(parsed.Items))
	}
	var found *rawAnnouncement
	for i := range parsed.Items {
		if parsed.Items[i].id == "BOE-A-2026-21368" {
			found = &parsed.Items[i]
		}
	}
	if found == nil {
		t.Fatal("the Ayuntamiento de Alicante announcement of the capture is missing")
	}
	wantTitle := "Resolución de 8 de octubre de 2026, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria para proveer varias plazas."
	if found.title != wantTitle {
		t.Errorf("title %q, want %q", found.title, wantTitle)
	}
	if found.section != "II. Autoridades y personal. - B. Oposiciones y concursos" {
		t.Errorf("section %q, want the 2B section name", found.section)
	}
	if found.epigraph != "Personal funcionario y laboral" {
		t.Errorf("epigraph %q, want Personal funcionario y laboral", found.epigraph)
	}
	if found.department != "ADMINISTRACIÓN LOCAL" {
		t.Errorf("department %q, want ADMINISTRACIÓN LOCAL", found.department)
	}
	if found.departmentCode != "9525" {
		t.Errorf("departmentCode %q, want 9525", found.departmentCode)
	}
	if found.urlHTML != "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368" {
		t.Errorf("url_html %q, want the txt.php URL", found.urlHTML)
	}
	if found.urlPDF != "https://www.boe.es/boe/dias/2026/10/14/pdfs/BOE-A-2026-21368.pdf" {
		t.Errorf("url_pdf %q, want the BOE-A-2026-21368.pdf URL", found.urlPDF)
	}
}

// TestParseSumarioReadsSingleItemObjects pins the trap the flattened extract
// hid (SPIKE-05 §2.2): an epigrafe with one document carries item as a JSON
// object, not as an array. BOE-A-2026-21322 is the observed case.
func TestParseSumarioReadsSingleItemObjects(t *testing.T) {
	parsed, err := parseSumario(rawSumarioFixture(t))
	if err != nil {
		t.Fatalf("parseSumario: %v", err)
	}
	for _, item := range parsed.Items {
		if item.id == "BOE-A-2026-21322" {
			return
		}
	}
	t.Error("the single-item object of MINISTERIO DE HACIENDA did not parse")
}

// TestParseSumarioRejectsUnexpectedShapes: every shape the API could stop
// answering with stops the parse with source_changed (exit 7), never a guess
// (P-04).
func TestParseSumarioRejectsUnexpectedShapes(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"not json", `<html>Forbidden</html>`},
		{"status not ok", `{"status":{"code":"500","text":"error"},"data":{"sumario":{}}}`},
		{"other publication", `{"status":{"code":"200","text":"ok"},"data":{"sumario":{"metadatos":{"publicacion":"BORME","fecha_publicacion":"20261014"},"diario":[]}}}`},
		{"bad date", `{"status":{"code":"200","text":"ok"},"data":{"sumario":{"metadatos":{"publicacion":"BOE","fecha_publicacion":"no-fecha"},"diario":[]}}}`},
		{"no diario", `{"status":{"code":"200","text":"ok"},"data":{"sumario":{"metadatos":{"publicacion":"BOE","fecha_publicacion":"20261014"},"diario":[]}}}`},
		{"item without identificador", `{"status":{"code":"200","text":"ok"},"data":{"sumario":{"metadatos":{"publicacion":"BOE","fecha_publicacion":"20261014"},"diario":[{"numero":"255","seccion":[{"codigo":"2B","nombre":"II-B","departamento":[{"codigo":"9525","nombre":"ADMINISTRACIÓN LOCAL","epigrafe":[{"nombre":"Personal funcionario y laboral","item":[{"titulo":"Resolución","url_html":"https://www.boe.es/diario_boe/txt.php?id=X"}]}]}]}]}]}}}`},
		{"item without url_html", `{"status":{"code":"200","text":"ok"},"data":{"sumario":{"metadatos":{"publicacion":"BOE","fecha_publicacion":"20261014"},"diario":[{"numero":"255","seccion":[{"codigo":"2B","nombre":"II-B","departamento":[{"codigo":"9525","nombre":"ADMINISTRACIÓN LOCAL","epigrafe":[{"nombre":"Personal funcionario y laboral","item":[{"identificador":"BOE-A-2026-21368","titulo":"Resolución"}]}]}]}]}]}}}`},
		{"item without title", `{"status":{"code":"200","text":"ok"},"data":{"sumario":{"metadatos":{"publicacion":"BOE","fecha_publicacion":"20261014"},"diario":[{"numero":"255","seccion":[{"codigo":"2B","nombre":"II-B","departamento":[{"codigo":"9525","nombre":"ADMINISTRACIÓN LOCAL","epigrafe":[{"nombre":"Personal funcionario y laboral","item":[{"identificador":"BOE-A-2026-21368","url_html":"https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368"}]}]}]}]}]}}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSumario([]byte(tc.body))
			if err == nil {
				t.Fatal("the unexpected shape parsed without error")
			}
			e, ok := err.(*errs.Error)
			if !ok || e.Type != errs.TypeSourceChanged {
				t.Fatalf("error type %v, want source_changed", err)
			}
			if !contains(e.Message, "issues/new") {
				t.Errorf("message %q does not carry the pre-filled issue link", e.Message)
			}
		})
	}
}

// TestParseSumarioReadsDepartamentoAsObject pins the other single-element
// form the capture shows: the departamento of one section comes as a JSON
// object instead of an array.
func TestParseSumarioReadsDepartamentoAsObject(t *testing.T) {
	body := `{"status":{"code":"200","text":"ok"},"data":{"sumario":{"metadatos":{"publicacion":"BOE","fecha_publicacion":"20261014"},"diario":[{"numero":"255","seccion":[{"codigo":"2B","nombre":"II-B","departamento":{"codigo":"9525","nombre":"ADMINISTRACIÓN LOCAL","epigrafe":[{"nombre":"Personal funcionario y laboral","item":[{"identificador":"BOE-A-2026-21368","titulo":"Resolución","url_html":"https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368"}]}]}}]}]}}}`
	parsed, err := parseSumario([]byte(body))
	if err != nil {
		t.Fatalf("parseSumario: %v", err)
	}
	if len(parsed.Items) != 1 {
		t.Fatalf("got %d items, want 1", len(parsed.Items))
	}
	if parsed.Items[0].departmentCode != "9525" {
		t.Errorf("departmentCode %q, want 9525", parsed.Items[0].departmentCode)
	}
}

// TestParseDepartamentosReadsTheCatalogue: the auxiliary table the API
// itself serves maps code → name, and it is the emisor's source of truth
// (S5).
func TestParseDepartamentosReadsTheCatalogue(t *testing.T) {
	catalog, err := parseDepartamentos(departamentosFixture(t))
	if err != nil {
		t.Fatalf("parseDepartamentos: %v", err)
	}
	if len(catalog) != 211 {
		t.Fatalf("got %d departments, want 211", len(catalog))
	}
	if catalog["9525"] != "Administración Local" {
		t.Errorf("catalog[9525] = %q, want Administración Local", catalog["9525"])
	}
}

// TestParseDepartamentosRejectsUnexpectedShapes.
func TestParseDepartamentosRejectsUnexpectedShapes(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"not json", `<html>error</html>`},
		{"status not ok", `{"status":{"code":"404","text":"no"},"data":{}}`},
		{"data not a table", `{"status":{"code":"200","text":"ok"},"data":["9525","Administración Local"]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseDepartamentos([]byte(tc.body))
			if err == nil {
				t.Fatal("the unexpected shape parsed without error")
			}
			e, ok := err.(*errs.Error)
			if !ok || e.Type != errs.TypeSourceChanged {
				t.Fatalf("error type %v, want source_changed", err)
			}
		})
	}
}

// TestSumarioDayURL pins the canonical day endpoint the source documents
// (SPIKE-05 §2.1).
func TestSumarioDayURL(t *testing.T) {
	if got, want := SumarioDayURL("20261014"), "https://www.boe.es/datosabiertos/api/boe/sumario/20261014"; got != want {
		t.Errorf("SumarioDayURL = %q, want %q", got, want)
	}
}

// contains is a tiny helper the shape tests share.
func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (func() bool {
		for i := 0; i+len(needle) <= len(haystack); i++ {
			if haystack[i:i+len(needle)] == needle {
				return true
			}
		}
		return false
	})()
}

// withoutLocalDepartment derives, from the committed capture, the same day
// without the ADMINISTRACIÓN LOCAL department: the day the source serves
// when the Ayuntamiento publishes nothing (S5). The rest of the bytes stay
// the capture's.
func withoutLocalDepartment(t *testing.T, body []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parsing the capture: %v", err)
	}
	data := doc["data"].(map[string]any)
	sumario := data["sumario"].(map[string]any)
	diario := sumario["diario"].([]any)
	day := diario[0].(map[string]any)
	sections := day["seccion"].([]any)
	for _, s := range sections {
		section := s.(map[string]any)
		dep, ok := section["departamento"]
		if !ok {
			continue
		}
		switch d := dep.(type) {
		case []any:
			kept := d[:0]
			for _, entry := range d {
				if entry.(map[string]any)["codigo"] != "9525" {
					kept = append(kept, entry)
				}
			}
			section["departamento"] = kept
		case map[string]any:
			if d["codigo"] == "9525" {
				section["departamento"] = []any{}
			}
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("re-marshalling the derived capture: %v", err)
	}
	return out
}
