package pdftext

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
	"strings"
	"testing"
)

// T4: the engine variant is parsed from the version banner of the binary.
func TestVariantOfVersionBanner(t *testing.T) {
	cases := []struct {
		banner string
		want   string
	}{
		{"pdftotext version 4.00\nCopyright 1996-2017 Glyph & Cog, LLC\n", EnginePDFToTextXPDF},
		{"pdftotext version 24.08.0\nCopyright 2005-2024 The Poppler Authors\n", EnginePDFToTextPoppler},
		{"", EnginePDFToText},
		{"pdftotext version 99.9 unknown vendor\n", EnginePDFToText},
	}
	for _, c := range cases {
		if got := variantOf(c.banner); got != c.want {
			t.Errorf("variantOf(%q) = %q, want %q", c.banner, got, c.want)
		}
	}
}

// T4: a failing primary engine falls back to the Go engine, marking the
// extraction low with the reason.
func TestFallbackToGoMarksLow(t *testing.T) {
	primary := fakeEngine{engineName: EnginePDFToTextXPDF, err: errors.New("exit status 1: child died")}
	data := buildPDF(t, [][]byte{contentOf(t, "Artículo 1.- Objeto", "El objeto es único.", "Cuerpo suficiente para el texto.")})

	ex, err := extractWithFallback(&primary, bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("extractWithFallback: %v", err)
	}
	if ex.Engine != EngineGo {
		t.Errorf("Engine = %q, want %q (the fallback answered)", ex.Engine, EngineGo)
	}
	if ex.Quality != QualityLow {
		t.Errorf("Quality = %q, want low after a failed primary engine", ex.Quality)
	}
	if !strings.Contains(ex.LowReason, "pdftotext") {
		t.Errorf("LowReason = %q, want the name of the failed engine", ex.LowReason)
	}
	if ex.Pages != 1 {
		t.Errorf("Pages = %d, want 1", ex.Pages)
	}
}

// T4: a working primary engine answers and records its variant.
func TestPrimaryEngineAnswers(t *testing.T) {
	primary := fakeEngine{
		engineName: EnginePDFToTextPoppler,
		pages:      []string{"Artículo 1.- Objeto\nEl objeto es único.\n"},
	}
	data := buildPDF(t, [][]byte{contentOf(t, "Artículo 1.- Objeto", "El objeto es único.")})

	ex, err := extractWithFallback(&primary, bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("extractWithFallback: %v", err)
	}
	if ex.Engine != EnginePDFToTextPoppler {
		t.Errorf("Engine = %q, want %q", ex.Engine, EnginePDFToTextPoppler)
	}
	if ex.Quality != QualityOK {
		t.Errorf("Quality = %q, want ok", ex.Quality)
	}
	if len(ex.Articles) != 1 {
		t.Fatalf("len(articles) = %d, want 1", len(ex.Articles))
	}
}

// fakeEngine is a textExtractor stub for the layering tests.
type fakeEngine struct {
	engineName string
	pages      []string
	err        error
}

func (f *fakeEngine) name() string { return f.engineName }

func (f *fakeEngine) extract(in io.ReaderAt, size int64) ([]string, []int, error) {
	if f.err != nil {
		return nil, nil, f.err
	}
	return f.pages, nil, nil
}

// T4: Extract dispatches to pdftotext when the binary exists and to the Go
// engine otherwise; the answer records which engine produced the text.
func TestExtractRecordsEngine(t *testing.T) {
	data := buildPDF(t, [][]byte{contentOf(t, "Artículo 1.- Objeto", "El objeto es único.")})

	ex, err := Extract(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	// The primary engine answers when the binary exists, whatever its
	// flavour: xpdf here and poppler on another machine are both pdftotext,
	// and the test must not demand one of them.
	if _, lookErr := exec.LookPath("pdftotext"); lookErr == nil {
		if ex.Engine != EnginePDFToTextXPDF && ex.Engine != EnginePDFToTextPoppler {
			t.Errorf("Engine = %q, want a pdftotext engine when the binary exists", ex.Engine)
		}
		return
	}
	if ex.Engine != EngineGo {
		t.Errorf("Engine = %q, want %q without the binary", ex.Engine, EngineGo)
	}
}

// pdftotext splits its output on form feeds, one per page; the page count
// and the per-page texts come from that split.
func TestPDFTotextPageSplit(t *testing.T) {
	pages := splitPages("uno\f\f\r\ndos\f\n")
	if len(pages) != 3 {
		t.Errorf("len(pages) = %d, want 3", len(pages))
	}
	if pages[0] != "uno" || pages[2] != "dos" {
		t.Errorf("pages = %q, want the texts without form feeds", pages)
	}
}
