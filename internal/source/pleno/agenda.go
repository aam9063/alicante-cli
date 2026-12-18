package pleno

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The orden del día is read from the PDF of the session with
// internal/pdftext (S5, NORM-02). The captured PDF
// (`testdata/publicaciones/pleno/orden_del_dia_20261126_s1.pdf`, PLENO-01)
// is a decreto de convocatoria signed through PortaFirmas: every page
// repeats a header block (DOCUMENTO / Doc. Anexado PortaFirmas / Código
// Seguro de Verificación / ÓRGANO / REFERENCIA / FIRMAS / the CSV seal and
// the authenticity note) between the blocks of the text, and the points are
// numbered as the PDF numbers them: sections `I-1.` and points `I-1.1.`.

// pointRe matches one numbered point of the orden del día: a Roman section
// number, a dash, a number, optional `.sub` levels and the trailing dot the
// PDF prints («I-1.», «I-1.1.», «II-3.9.»). The number travels with the
// point: the agenda carries the PDF's own numbering (S5).
var pointRe = regexp.MustCompile(`^([IVXLCDM]{1,4}-\d{1,3}(?:\.\d{1,3})*\.?)\s+(.+)$`)

// sessionHeaderRe matches the session header the decreto prints («Sesión
// ORDINARIA Nº 16/2026 Día 26 de NOVIEMBRE de 2026 (jueves)»): the session
// number and year of the model, which the index does not publish.
var sessionHeaderRe = regexp.MustCompile(`Sesión\s+(ORDINARIA|EXTRAORDINARIA(?:\s+Y\s+URGENTE)?)\s+N[ºo°]\s*(\d{1,3})/(\d{4})`)

// continuationMinLen is how long an unnumbered line must be to count as the
// continuation of the previous point instead of one of the short
// organizational labels and section headers the PDF prints between points
// («Hacienda», «Ruegos», «Grupo Vox», «II- PARTE INFORMATIVA…»). Measured on
// the captured orden del día (PLENO-01): the wrapped sentence fragments of a
// point are 84 characters or more, and every label and section header stays
// under 64, so 80 separates the two without touching either.
const continuationMinLen = 80

// sealNoise are the fixed prefixes the signing service prints on every page
// (capture PLENO-01). A line starting with any of them is the repeated
// header of the page, never agenda content.
var sealNoise = []string{
	"DOCUMENTO",
	"Doc. Anexado PortaFirmas",
	"Código Seguro de Verificación:",
	"Origen: Administración",
	"ÓRGANO",
	"REFERENCIA",
	"FIRMAS",
	// The signer lines of the FIRMAS block (they carry the names and the
	// signature timestamps of the signing service, never agenda content).
	"1.- ",
	"2.- ",
	"Decret Conv.-Orden del día",
	"AYUNTAMIENTO DE ALICANTE",
	"Lo manda y firma",
	"Firmado electrónicamente",
}

// parseAgenda extracts the numbered points of one orden del día text and
// the session number the decreto states. The points are exactly the lines
// the PDF numbers, in document order, each one carrying its PDF numbering;
// a wrapped point joins the unnumbered lines that continue it (longer than
// a label, continuationMinLen). The seal noise of the signing service and
// the short labels between points are not agenda points: a numbered line is
// never mislabelled, and nothing is invented (P-04). A text with no
// numbered point at all is a PDF whose shape changed: source_changed (7),
// never an empty agenda (S5).
func parseAgenda(text string) ([]string, *int, error) {
	var (
		points  []string
		number  *int
		current string // the point the continuations join, "" before the first
	)
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || isSealNoise(line) {
			continue
		}
		if m := pointRe.FindStringSubmatch(line); m != nil {
			num := m[1]
			body := strings.Join(strings.Fields(m[2]), " ")
			// The extraction sometimes glues the first word of the signing
			// header (DOCUMENTO) to the end of the point line, without a
			// space; the seal block starts there, so the glued word goes.
			if strings.HasSuffix(body, "DOCUMENTO") && !strings.HasSuffix(body, " DOCUMENTO") {
				body = strings.TrimSuffix(body, "DOCUMENTO")
			}
			current = num + " " + body
			points = append(points, current)
			continue
		}
		if m := sessionHeaderRe.FindStringSubmatch(line); m != nil {
			n, err := strconv.Atoi(m[2])
			if err != nil {
				return nil, nil, changed(fmt.Sprintf("el número de sesión del decreto es ilegible: %q", m[2]))
			}
			number = &n
			continue
		}
		if current != "" && len([]rune(line)) > continuationMinLen {
			joined := strings.Join(strings.Fields(line), " ")
			points[len(points)-1] = points[len(points)-1] + " " + joined
			continue
		}
	}
	if len(points) == 0 {
		return nil, number, changed("el texto del orden del día no lleva ningún punto numerado como el PDF los numera (I-1.1. …)")
	}
	return points, number, nil
}

// isSealNoise reports whether a line opens the repeated signing header of
// the page. The garbled seal line the extraction prints (the vertical seal
// surviving cleanup) starts with a non-letter rune: noise too.
func isSealNoise(line string) bool {
	if strings.HasPrefix(line, "Ì") {
		return true
	}
	for _, prefix := range sealNoise {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}
