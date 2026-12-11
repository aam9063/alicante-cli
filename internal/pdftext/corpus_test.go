package pdftext

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The corpus of SPIKE-03: ten captured PDFs with the measured expectations of
// testdata/normativa/extraccion/metricas.md. The article counts below are the
// "Go" column and the "art. esperados" column of that table.

const corpusDir = "../../testdata/normativa/pdf"

func corpusPath(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(corpusDir, name+".pdf")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("corpus PDF %s is missing: %v", path, err)
	}
	return path
}

func extractCorpusGo(t *testing.T, name string) *Extraction {
	t.Helper()
	data, err := os.ReadFile(corpusPath(t, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	ex, extractErr := extractWith(goEngine{}, bytes.NewReader(data), int64(len(data)))
	if extractErr != nil && !errors.Is(extractErr, ErrNoTextLayer) {
		t.Fatalf("extract %s: %v", name, extractErr)
	}
	return ex
}

// T5: the Go engine finds the same article count the spike measured, or a
// stricter one when the spike counter included cross-references.
func TestGoEngineArticleCountsAgainstMetricas(t *testing.T) {
	// iae is measured 7, not the 8 of metricas.md: the eighth match of the
	// spike counter was the cross-reference of its annex, "ANEXO I (Art.
	// 4º)", which names an article instead of opening one.
	cases := map[string]int{
		"iae":                       7,
		"tasa-residuos":             7,
		"normas-urbanisticas-v7":    169,
		"zbe":                       17,
		"acustica":                  79,
		"limpieza":                  96,
		"reg-policia-local":         119,
		"instruccion-patio-ingles":  0,
		"vertidos":                  23,
		"decreto-estancias-diurnas": 0,
	}
	for name, want := range cases {
		ex := extractCorpusGo(t, name)
		if len(ex.Articles) != want {
			t.Errorf("%s: len(articles) = %d, want %d (metricas.md)", name, len(ex.Articles), want)
		}
	}
}

// T5: quality against the spike decisions (S2, S3): the scanned decree is
// none, the silently failed page of tasa-residuos and the texts that come out
// run together are low.
func TestGoEngineQualityAgainstSpike(t *testing.T) {
	decreto := extractCorpusGo(t, "decreto-estancias-diurnas")
	if decreto.Quality != QualityNone {
		t.Errorf("decreto: Quality = %q, want none (scanned, no text layer)", decreto.Quality)
	}

	tasa := extractCorpusGo(t, "tasa-residuos")
	if tasa.Quality != QualityLow {
		t.Errorf("tasa-residuos: Quality = %q, want low (page 1 failed)", tasa.Quality)
	}
	if len(tasa.FailedPages) != 1 || tasa.FailedPages[0] != 1 {
		t.Errorf("tasa-residuos: FailedPages = %v, want [1]", tasa.FailedPages)
	}
	if tasa.Pages != 17 {
		t.Errorf("tasa-residuos: Pages = %d, want 17", tasa.Pages)
	}

	for _, name := range []string{"limpieza", "reg-policia-local", "zbe"} {
		ex := extractCorpusGo(t, name)
		if ex.Quality != QualityLow {
			t.Errorf("%s: Quality = %q, want low (the text comes out run together)", name, ex.Quality)
		}
		if !strings.Contains(ex.LowReason, "salto") {
			t.Errorf("%s: LowReason = %q, want a line-break explanation", name, ex.LowReason)
		}
	}

	iae := extractCorpusGo(t, "iae")
	if iae.Quality != QualityOK {
		t.Errorf("iae: Quality = %q, want ok", iae.Quality)
	}
}

// T2: the no-text-layer answer is a typed error the caller can recognise.
func TestGoEngineDecreeErrNoTextLayer(t *testing.T) {
	data, err := os.ReadFile(corpusPath(t, "decreto-estancias-diurnas"))
	if err != nil {
		t.Fatalf("read decree: %v", err)
	}
	_, err = extractWith(goEngine{}, bytes.NewReader(data), int64(len(data)))
	if !errors.Is(err, ErrNoTextLayer) {
		t.Fatalf("err = %v, want ErrNoTextLayer", err)
	}
}

// T5: with pdftotext on the machine (the preferred engine of the spike),
// Extract answers with the full counts of metricas.md.
func TestExtractFullCorpusWithPDFTotext(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext is not installed; the Go fallback is covered by the other corpus tests")
	}
	// iae is measured 7, not the 8 of metricas.md: the eighth match of the
	// spike counter was the cross-reference of its annex, "ANEXO I (Art.
	// 4º)", which names an article instead of opening one.
	cases := map[string]int{
		"iae":                       7,
		"tasa-residuos":             10,
		"normas-urbanisticas-v7":    169,
		"zbe":                       17,
		"acustica":                  79,
		"limpieza":                  96,
		"reg-policia-local":         119,
		"instruccion-patio-ingles":  0,
		"vertidos":                  23,
		"decreto-estancias-diurnas": 0,
	}
	for name, want := range cases {
		data, err := os.ReadFile(corpusPath(t, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		ex, extractErr := Extract(bytes.NewReader(data), int64(len(data)))
		if name == "decreto-estancias-diurnas" {
			if !errors.Is(extractErr, ErrNoTextLayer) {
				t.Errorf("%s: err = %v, want ErrNoTextLayer", name, extractErr)
			}
			if ex.Quality != QualityNone {
				t.Errorf("%s: Quality = %q, want none", name, ex.Quality)
			}
			continue
		}
		if extractErr != nil {
			t.Fatalf("%s: Extract: %v", name, extractErr)
		}
		if ex.Engine == EngineGo {
			t.Errorf("%s: Engine = %q, want a pdftotext variant (binary is installed)", name, ex.Engine)
		}
		if len(ex.Articles) != want {
			t.Errorf("%s: len(articles) = %d, want %d (metricas.md)", name, len(ex.Articles), want)
		}
	}
}

// T5: after the cleanup no seal residue (a vertical run of one-letter lines)
// is left in the prose of any corpus PDF.
func TestCorpusHasNoSealResidue(t *testing.T) {
	for _, name := range []string{
		"iae", "tasa-residuos", "normas-urbanisticas-v7", "zbe", "acustica",
		"limpieza", "reg-policia-local", "instruccion-patio-ingles", "vertidos",
	} {
		ex := extractCorpusGo(t, name)
		if hasSealResidue(ex.Text) {
			t.Errorf("%s: the text still carries a vertical run of one-letter lines", name)
		}
	}
}

// T5: the package imports neither net/http nor any source package (S4); the
// executable proof reads the import block of the package files themselves.
func TestPackageImportsStayPure(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob package files: %v", err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "\"") && !strings.HasPrefix(line, `_ "`) {
				continue
			}
			imp := strings.Trim(line, "\"_ \t")
			if imp == "net/http" || strings.HasPrefix(imp, "net/http/") {
				t.Errorf("%s imports %s; only internal/httpx may import net/http", file, imp)
			}
			if strings.HasPrefix(imp, "github.com/aam9063/alicante-cli/internal/source") {
				t.Errorf("%s imports %s; internal/pdftext must not know any source package", file, imp)
			}
		}
	}
}
