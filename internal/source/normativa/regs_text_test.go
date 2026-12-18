package normativa

import (
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
)

// T2 · parser of the fields that only live inside the PDF (SPIKE-03 §3).
// The fragments below are the first lines the two engines of internal/pdftext
// extract from the captured PDFs (testdata/normativa/extraccion/): the
// parser answers the captured shapes and never invents a date (P-04).

// TestParseRegulationTextDefinitiveApproval reads the shape of limpieza
// (and zbe, tasa-residuos, acustica): «Texto definitivo aprobado por el
// Pleno de 27 de marzo de 2025» plus «BOP: nº 82, de 2 de mayo de 2025»,
// one per line and both on one line.
func TestParseRegulationTextDefinitiveApproval(t *testing.T) {
	text := "AYUNTAMIENTO DE ALICANTE\n\n" +
		"ORDENANZA DE LIMPIEZA DE LOS ESPACIOS PÚBLICOS\n\n" +
		"APROBACIÓN: PUBLICACIÓN:\n\n" +
		"Texto definitivo aprobado por el Pleno de 27 de marzo de 2025 BOP: nº 82, de 2 de mayo de 2025\n"
	facts := parseRegulationText(text)
	if facts.ApprovedBy == nil || *facts.ApprovedBy != "Pleno" {
		t.Fatalf("approved_by = %v, want Pleno", facts.ApprovedBy)
	}
	if facts.ApprovedAt == nil {
		t.Fatalf("approved_at = nil, want 2025-03-27")
	}
	if got := facts.ApprovedAt.String(); got != "2025-03-27" {
		t.Errorf("approved_at = %s, want 2025-03-27", got)
	}
	if facts.Bulletin == nil {
		t.Fatalf("bulletin = nil, want BOP nº 82 of 2025-05-02")
	}
	if string(facts.Bulletin.Name) != "BOP" {
		t.Errorf("bulletin name %q, want BOP", facts.Bulletin.Name)
	}
	if facts.Bulletin.Number == nil || *facts.Bulletin.Number != "82" {
		t.Errorf("bulletin number = %v, want 82", facts.Bulletin.Number)
	}
	if facts.Bulletin.Date == nil || facts.Bulletin.Date.String() != "2025-05-02" {
		t.Errorf("bulletin date = %v, want 2025-05-02", facts.Bulletin.Date)
	}
}

// TestParseRegulationTextTwoLines reads the shape of zbe and reg-policia-local,
// where the approval and the publication sit on separate lines.
func TestParseRegulationTextTwoLines(t *testing.T) {
	text := "APROBACIÓN:\n\nTexto definitivo aprobado por el Pleno de 30 de diciembre de 2024\n\n" +
		"PUBLICACIÓN: BOP: nº 5, de 9 de enero de 2025\n"
	facts := parseRegulationText(text)
	if facts.ApprovedAt == nil || facts.ApprovedAt.String() != "2024-12-30" {
		t.Errorf("approved_at = %v, want 2024-12-30", facts.ApprovedAt)
	}
	if facts.Bulletin == nil || facts.Bulletin.Number == nil || *facts.Bulletin.Number != "5" {
		t.Fatalf("bulletin = %v, want BOP nº 5", facts.Bulletin)
	}
	if facts.Bulletin.Date == nil || facts.Bulletin.Date.String() != "2025-01-09" {
		t.Errorf("bulletin date = %v, want 2025-01-09", facts.Bulletin.Date)
	}
}

// TestParseRegulationTextInitialThenDefinitive reads the shape of iae and
// vertidos: the initial approval first and, after the elevation, the
// definitive one. approved_at is the definitive day, never the initial one.
func TestParseRegulationTextInitialThenDefinitive(t *testing.T) {
	text := "APROBACIÓN: Texto aprobado, inicialmente, por el Pleno de 24 de septiembre de 2020, " +
		"de cuya elevación a definitivo se dio cuenta al Pleno de 17 de diciembre de 2020.\n" +
		"PUBLICACIÓN: BOP: nº 235, de 10 de diciembre de 2020\n"
	facts := parseRegulationText(text)
	if facts.ApprovedAt == nil || facts.ApprovedAt.String() != "2020-12-17" {
		t.Errorf("approved_at = %v, want the definitive 2020-12-17", facts.ApprovedAt)
	}
	if facts.ApprovedBy == nil || *facts.ApprovedBy != "Pleno" {
		t.Errorf("approved_by = %v, want Pleno", facts.ApprovedBy)
	}
	if facts.Bulletin == nil || facts.Bulletin.Date == nil || facts.Bulletin.Date.String() != "2020-12-10" {
		t.Errorf("bulletin = %v, want BOP nº 235 of 2020-12-10", facts.Bulletin)
	}
}

// TestParseRegulationTextLooseWhitespace reads the shape the Go engine
// extracts from vertidos: the number after nº carries two spaces and the
// approval line breaks in the middle.
func TestParseRegulationTextLooseWhitespace(t *testing.T) {
	text := "APROBACIÓN: Texto aprobado, inicialmente, por el Pleno de 29 de septiembre de 2008, de cuya elevación a definitivo se dio \n" +
		"cuenta al Pleno de 27 de marzo de 2009 \n" +
		"PUBLICACIÓN: BOP: nº  93, de 20 de mayo de 2009 \n"
	facts := parseRegulationText(text)
	if facts.ApprovedAt == nil || facts.ApprovedAt.String() != "2009-03-27" {
		t.Errorf("approved_at = %v, want 2009-03-27", facts.ApprovedAt)
	}
	if facts.Bulletin == nil || facts.Bulletin.Number == nil || *facts.Bulletin.Number != "93" {
		t.Fatalf("bulletin = %v, want BOP nº 93", facts.Bulletin)
	}
	if facts.Bulletin.Date == nil || facts.Bulletin.Date.String() != "2009-05-20" {
		t.Errorf("bulletin date = %v, want 2009-05-20", facts.Bulletin.Date)
	}
}

// TestParseRegulationTextWithoutTheBlock: a text without the approval and
// publication block answers everything null, never a guess (P-04). The
// refundido of the Normas Urbanísticas carries neither.
func TestParseRegulationTextWithoutTheBlock(t *testing.T) {
	text := "Excmo. Ayuntamiento de Alicante\n\nNormas Urbanísticas – Texto Refundido – 7\n\n" +
		"PLAN GENERAL MUNICIPAL DE ORDENACIÓN ALICANTE\n\nActualizado: febrero 2025\n"
	facts := parseRegulationText(text)
	if facts.ApprovedBy != nil || facts.ApprovedAt != nil || facts.Bulletin != nil || facts.InForceFrom != nil {
		t.Errorf("facts = %+v, want everything null without the block", facts)
	}
}

// TestParseRegulationTextBoletinCover: the instruction PDF is the BOP page
// itself; its cover carries «Nº 77 de 24/04/2017» and the parser reads the
// publication reference from there.
func TestParseRegulationTextBoletinCover(t *testing.T) {
	text := "Butlletí Oficial de la Província d´Alacant\n" +
		"edita excma. diputació provincial d´alacant\n" +
		"Boletín Oficial de la Provincia de Alicante\n" +
		"edita excma. diputación provincial de alicante\n\n" +
		"Nº 77 de 24/04/2017\n\n" +
		"III. ADMINISTRACIÓN LOCAL\n"
	facts := parseRegulationText(text)
	if facts.Bulletin == nil {
		t.Fatalf("bulletin = nil, want BOP nº 77 of 2017-04-24")
	}
	if facts.Bulletin.Number == nil || *facts.Bulletin.Number != "77" {
		t.Errorf("bulletin number = %v, want 77", facts.Bulletin.Number)
	}
	if facts.Bulletin.Date == nil || facts.Bulletin.Date.String() != "2017-04-24" {
		t.Errorf("bulletin date = %v, want 2017-04-24", facts.Bulletin.Date)
	}
	if facts.ApprovedBy != nil || facts.ApprovedAt != nil {
		t.Errorf("the cover is not an approval block: %+v", facts)
	}
}

// TestParseRegulationTextInForceDate reads an explicit in-force day. The
// captured corpus carries none, so the positive case is documented with a
// synthetic text (the parser answer, not an invented capture).
func TestParseRegulationTextInForceDate(t *testing.T) {
	for _, text := range []string{
		"Entrará en vigor el 12 de mayo de 2025.",
		"La presente ordenanza entrará en vigor el día 1 de marzo de 2024.",
		"Entrada en vigor: 20/05/2009",
	} {
		facts := parseRegulationText(text)
		if facts.InForceFrom == nil {
			t.Errorf("in_force_from = nil for %q, want the explicit day", text)
			continue
		}
		want := map[string]string{
			"Entrará en vigor el 12 de mayo de 2025.":                           "2025-05-12",
			"La presente ordenanza entrará en vigor el día 1 de marzo de 2024.": "2024-03-01",
			"Entrada en vigor: 20/05/2009":                                      "2009-05-20",
		}[text]
		if facts.InForceFrom.String() != want {
			t.Errorf("in_force_from = %s for %q, want %s", facts.InForceFrom, text, want)
		}
	}
}

// TestParseRegulationTextRelativeInForceStaysNull: «Entrará en vigor a
// partir del día siguiente al de su publicación» names no calendar day, so
// in_force_from stays null (P-04: never a computed date without a source).
func TestParseRegulationTextRelativeInForceStaysNull(t *testing.T) {
	text := "La presente Instrucción se publicará mediante Edicto en el Boletín Oficial de la Provincia.\n" +
		"Entrará en vigor a partir del día siguiente al de su publicación.\n"
	facts := parseRegulationText(text)
	if facts.InForceFrom != nil {
		t.Errorf("in_force_from = %s, want null: the text names no calendar day", facts.InForceFrom)
	}
}

// TestParseRegulationTextImpossibleDates: a date outside the calendar is a
// non-match, never a clamped date (P-04).
func TestParseRegulationTextImpossibleDates(t *testing.T) {
	text := "Texto definitivo aprobado por el Pleno de 31 de febrero de 2025\n" +
		"PUBLICACIÓN: BOP: nº 99, de 32 de diciembre de 2024\n"
	facts := parseRegulationText(text)
	if facts.ApprovedAt != nil || facts.Bulletin != nil {
		t.Errorf("facts = %+v, want null for impossible dates", facts)
	}
}

// TestParseRegulationTextApprovalOutsideTheHeaderStaysOut: an approval
// sentence deep in the body is prose, not the publication block; the header
// window bounds the search so a body mention cannot manufacture a date.
func TestParseRegulationTextApprovalOutsideTheHeaderStaysOut(t *testing.T) {
	header := "ORDENANZA MUNICIPAL\n\nArtículo 1. Objeto.\n\n"
	deep := "Como acordó el Pleno de 3 de junio de 1998 en una sesión anterior, "
	for i := 0; i < 200; i++ {
		deep += "prosa de relleno del cuerpo de la norma para empujar la mención fuera de la cabecera. "
	}
	facts := parseRegulationText(header + deep)
	if facts.ApprovedAt != nil || facts.ApprovedBy != nil {
		t.Errorf("facts = %+v, want null: the mention lives outside the header window", facts)
	}
}

// TestParseRegulationTextMonthNames: the month table is the Spanish one the
// corpus uses, in lower and upper case, and nothing outside it matches.
func TestParseRegulationTextMonthNames(t *testing.T) {
	for _, tc := range []struct {
		text string
		want string
	}{
		{"aprobado por el Pleno de 5 de enero de 2024", "2024-01-05"},
		{"aprobado por el Pleno de 5 de DICIEMBRE de 2024", "2024-12-05"},
		{"aprobado por el Pleno de 5 de septiembre de 2024", "2024-09-05"},
	} {
		facts := parseRegulationText(tc.text)
		if facts.ApprovedAt == nil || facts.ApprovedAt.String() != tc.want {
			t.Errorf("%q: approved_at = %v, want %s", tc.text, facts.ApprovedAt, tc.want)
		}
	}
	// An unknown month name is a non-match.
	facts := parseRegulationText("aprobado por el Pleno de 5 de wibble de 2024")
	if facts.ApprovedAt != nil {
		t.Errorf("unknown month matched: %v", facts.ApprovedAt)
	}
}

// TestParseRegulationTextZeroValueDatePinsTheType: the facts carry *model.Date
// values built by the parser, never zero dates (P-04).
func TestParseRegulationTextZeroValueDatePinsTheType(t *testing.T) {
	facts := parseRegulationText("Texto definitivo aprobado por el Pleno de 27 de marzo de 2025")
	var _ *model.Date = facts.ApprovedAt
	if facts.ApprovedAt.Time().Equal(time.Time{}) {
		t.Error("approved_at is the zero time")
	}
}
