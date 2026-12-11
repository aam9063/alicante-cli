package pdftext

import (
	"bytes"
	"fmt"
	"testing"
)

// buildPDF assembles a minimal valid PDF (catalog, page tree, one font and
// one content stream per page) with correct xref offsets, so the extraction
// tests never depend on the captured corpus.
func buildPDF(t *testing.T, contents [][]byte) []byte {
	t.Helper()

	type object struct {
		num  int
		body []byte
	}
	var objects []object
	add := func(body string) int {
		n := len(objects) + 1
		objects = append(objects, object{n, []byte(body)})
		return n
	}

	catalogNum := add("") // placeholder for the catalog, filled below
	pagesNum := add("")   // placeholder for the page tree, filled below
	fontNum := add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")

	var kids []string
	for _, content := range contents {
		stream := append([]byte(nil), content...)
		contentObj := add(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
		pageNum := add(fmt.Sprintf(
			"<< /Type /Page /Parent %d 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 %d 0 R >> >> /Contents %d 0 R >>",
			pagesNum, fontNum, contentObj))
		kids = append(kids, fmt.Sprintf("%d 0 R", pageNum))
	}
	objects[catalogNum-1].body = []byte(fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R >>", pagesNum))
	objects[pagesNum-1].body = []byte(fmt.Sprintf(
		"<< /Type /Pages /Kids [%s] /Count %d >>", bytes.Join(strRefs(kids), []byte(" ")), len(contents)))

	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, obj := range objects {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", obj.num, obj.body)
	}
	xrefStart := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, off := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefStart)
	return out.Bytes()
}

func strRefs(kids []string) [][]byte {
	refs := make([][]byte, len(kids))
	for i, k := range kids {
		refs[i] = []byte(k)
	}
	return refs
}

// winAnsi encodes a UTF-8 string as the WinAnsi bytes of a PDF literal
// string, escaping the parentheses and the backslash. It fails on runes
// outside Latin-1, which keeps the fixture builder honest: the corpus tests
// cover anything richer.
func winAnsi(s string) (string, error) {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '(', ')', '\\':
			b.WriteByte('\\')
			b.WriteByte(byte(r))
		default:
			if r > 0xFF {
				return "", fmt.Errorf("rune %q outside WinAnsi", r)
			}
			b.WriteByte(byte(r))
		}
	}
	return b.String(), nil
}

func encodeLine(t *testing.T, line string) string {
	t.Helper()
	enc, err := winAnsi(line)
	if err != nil {
		t.Fatalf("fixture line %q: %v", line, err)
	}
	return enc
}

// contentOf renders a content stream with one text object per given line,
// each on its own PDF line (T*), so the text layer has real line breaks.
func contentOf(t *testing.T, lines ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	b.WriteString("BT\n/F1 12 Tf\n72 720 Td\n")
	for i, line := range lines {
		if i > 0 {
			b.WriteString("T*\n")
		}
		fmt.Fprintf(&b, "(%s) Tj\n", encodeLine(t, line))
	}
	b.WriteString("ET")
	return b.Bytes()
}

// contentOfRun renders the lines as one continuous text object without line
// moves between them, the shape the Go engine leaves on some of the corpus
// PDFs (everything runs together, article headers mid-line).
func contentOfRun(t *testing.T, lines ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	b.WriteString("BT\n/F1 12 Tf\n72 720 Td\n(")
	for i, line := range lines {
		if i > 0 {
			b.WriteString(" ")
		}
		b.WriteString(encodeLine(t, line))
	}
	b.WriteString(") Tj\nET")
	return b.Bytes()
}
