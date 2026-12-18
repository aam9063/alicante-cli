package pdftext

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// pdftotextEngine is the optional engine of SPIKE-03 §5: the pdftotext
// binary of xpdf or poppler, detected by exec.LookPath. When the binary is
// missing, pdftotextEngine returns nil and the Go engine answers alone.
type pdftotextEngine struct {
	variant string
	path    string
}

func (e pdftotextEngine) name() string { return e.variant }

// pdftotextEngine returns the engine when the binary is on the machine, nil
// otherwise.
func newPDFTotextEngine() textExtractor {
	path, err := exec.LookPath("pdftotext")
	if err != nil {
		return nil
	}
	return pdftotextEngine{variant: variantOf(versionBanner(path)), path: path}
}

// versionBanner runs pdftotext -v: both variants print their banner to
// stderr and exit with a failure code, so the combined output is the banner
// even when the exit code is not zero.
func versionBanner(path string) string {
	out, err := exec.Command(path, "-v").CombinedOutput()
	if err != nil && len(out) == 0 {
		return ""
	}
	return string(out)
}

// variantOf names the variant that answered: xpdf prints Glyph & Cog,
// poppler prints The Poppler Authors; anything else stays unnamed.
func variantOf(banner string) string {
	low := strings.ToLower(banner)
	switch {
	case strings.Contains(low, "poppler"):
		return EnginePDFToTextPoppler
	case strings.Contains(low, "xpdf") || strings.Contains(low, "glyph"):
		return EnginePDFToTextXPDF
	default:
		return EnginePDFToText
	}
}

func (e pdftotextEngine) extract(in io.ReaderAt, size int64) ([]string, []int, error) {
	data := make([]byte, size)
	if _, err := io.ReadFull(io.NewSectionReader(in, 0, size), data); err != nil {
		return nil, nil, fmt.Errorf("leer el PDF: %w", err)
	}
	// pdftotext reads a real file: the xpdf build does not read stdin, so
	// the bytes go to a temporary file that is removed before returning.
	inFile, err := os.CreateTemp("", "alicante-pdftext-*.pdf")
	if err != nil {
		return nil, nil, fmt.Errorf("archivo temporal: %w", err)
	}
	tmpName := inFile.Name()
	defer os.Remove(tmpName)
	if _, err := inFile.Write(data); err != nil {
		inFile.Close()
		return nil, nil, fmt.Errorf("escribir el temporal: %w", err)
	}
	if err := inFile.Close(); err != nil {
		return nil, nil, fmt.Errorf("cerrar el temporal: %w", err)
	}
	out, err := exec.Command(e.path, "-enc", "UTF-8", tmpName, "-").Output()
	if err != nil {
		return nil, nil, fmt.Errorf("pdftotext: %w", err)
	}
	// pdftotext ends every page with a form feed; the split is the page
	// health the Go engine reports: one text per page, no silent losses.
	return splitPages(string(out)), nil, nil
}

// splitPages splits the pdftotext output on the form feeds that separate
// pages: one entry per page, keeping empty pages (a scanned page inside a
// text PDF) so the page count stays honest.
func splitPages(out string) []string {
	if out == "" {
		return nil
	}
	parts := strings.Split(out, "\f")
	last := parts[len(parts)-1]
	if strings.IndexFunc(last, func(r rune) bool { return !isSpaceRune(r) }) < 0 {
		// The tail after the final form feed is not a page.
		parts = parts[:len(parts)-1]
	}
	for i, part := range parts {
		// The line break the previous page left behind is not part of
		// this page.
		parts[i] = strings.TrimSpace(part)
	}
	return parts
}

func isSpaceRune(r rune) bool {
	return r == ' ' || r == '\n' || r == '\r' || r == '\t' || r == '\v' || r == '\f'
}
