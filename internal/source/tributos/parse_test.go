package tributos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// readCapture loads the committed capture of the page for the parser tests.
func readCapture(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "tributos", "calendario-del-contribuyente.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return b
}

// TestParseCalendarFromCapture: the capture read live on 2026-12-12 parses
// into the seven padrón rows and the six instalment rows the page publishes,
// with the dates built from the published day and month and the year asked.
func TestParseCalendarFromCapture(t *testing.T) {
	cal, err := parseCalendar(readCapture(t), 2026)
	if err != nil {
		t.Fatalf("parseCalendar: %v", err)
	}
	if len(cal.Periods) != 13 {
		t.Fatalf("the page yields %d periods, want the 7 padrón rows plus the 6 instalments", len(cal.Periods))
	}
	if cal.Rule == "" || !strings.Contains(cal.Rule, "trasladará al día hábil posterior") {
		t.Errorf("the transfer rule the page publishes: %q", cal.Rule)
	}
	if cal.UpdatedAt == nil {
		t.Fatal("the page publishes an «Última actualización» stamp and the parser lost it")
	}
	if want := time.Date(2021, 3, 9, 0, 0, 0, 0, time.FixedZone("CET", 3600)); !cal.UpdatedAt.Equal(want) {
		t.Errorf("UpdatedAt = %s, want %s", cal.UpdatedAt, want)
	}
}

// TestParseCalendarTableRows: the period and charge dates of the seven
// padrón rows are the ones the page publishes, never shifted and never
// computed (S5).
func TestParseCalendarTableRows(t *testing.T) {
	cal, err := parseCalendar(readCapture(t), 2026)
	if err != nil {
		t.Fatalf("parseCalendar: %v", err)
	}
	want := map[string]struct{ from, to, dd string }{
		"Padrón de Vados": {"2026-03-01", "2026-04-30", "2026-04-03"},
		"Padrón de Impuesto sobre Bienes Inmuebles Urbanos (I.B.I.)":              {"2026-03-15", "2026-06-30", "2026-06-03"},
		"Padrón de Impuesto sobre Bienes Inmuebles de características especiales": {"2026-03-15", "2026-06-30", "2026-06-03"},
		"Padrón de Impuesto sobre Bienes Inmuebles rústicos":                      {"2026-09-01", "2026-10-31", "2026-10-03"},
		"Padrón de la Tasa de Recogida de Residuos Sólidos Urbanos (Basuras)":     {"2026-03-15", "2026-06-30", "2026-06-03"},
		"Padrón del Impuesto de Vehículos de Tracción Mecánica (I.V.T.M.)":        {"2026-09-01", "2026-10-31", "2026-10-03"},
		"Padrón del Impuesto sobre Actividades Económicas (I.A.E.)":               {"2026-09-01", "2026-10-31", "2026-10-03"},
	}
	seen := map[string]bool{}
	for _, p := range cal.Periods[:7] {
		w, ok := want[p.Tax]
		if !ok {
			t.Fatalf("unexpected tributo row %q", p.Tax)
		}
		seen[p.Tax] = true
		checkPeriod(t, p.Tax, p, w.from, w.to, w.dd)
	}
	for tax := range want {
		if !seen[tax] {
			t.Errorf("the page lost the tributo row %q", tax)
		}
	}
}

// TestParseCalendarInstalmentRows: the six instalments of the special IBI
// payment plan carry their charge dates as the list publishes them, with no
// voluntary period of their own.
func TestParseCalendarInstalmentRows(t *testing.T) {
	cal, err := parseCalendar(readCapture(t), 2026)
	if err != nil {
		t.Fatalf("parseCalendar: %v", err)
	}
	instalments := cal.Periods[7:]
	if len(instalments) != 6 {
		t.Fatalf("the special-payment section yields %d instalments, want 6", len(instalments))
	}
	want := []string{"2026-04-03", "2026-05-03", "2026-06-03", "2026-07-03", "2026-08-03", "2026-09-03"}
	for i, p := range instalments {
		if !strings.HasPrefix(p.Tax, "Sistemas especiales de pago") {
			t.Errorf("instalment %d carries the name %q, want the heading of the section", i, p.Tax)
		}
		if p.From != nil || p.To != nil {
			t.Errorf("instalment %d carries a voluntary period the page does not publish for it", i)
		}
		if p.DirectDebitDate == nil {
			t.Fatalf("instalment %d lost its charge date", i)
		}
		if got := p.DirectDebitDate.String(); got != want[i] {
			t.Errorf("instalment %d charge date = %s, want %s", i, got, want[i])
		}
		if p.ID == "" {
			t.Errorf("instalment %d carries no identifier", i)
		}
	}
}

// TestParseCalendarStampsTheRequestedYear: the page publishes recurring
// periods («de cada año») and no year label, so the year of the dates is the
// one the caller asked for, and it reaches the identifiers too.
func TestParseCalendarStampsTheRequestedYear(t *testing.T) {
	cal, err := parseCalendar(readCapture(t), 2029)
	if err != nil {
		t.Fatalf("parseCalendar: %v", err)
	}
	first := cal.Periods[0]
	if first.From == nil || first.From.String() != "2029-03-01" {
		t.Errorf("the first period carries %v, want the published day and month with the year 2029", first.From)
	}
	if !strings.HasSuffix(first.ID, "-2029") {
		t.Errorf("id %q does not carry the stamped year", first.ID)
	}
}

// TestParseCalendarIdentifiersAreDerived: the identifiers come from the tax
// name and the year, never from a row position, so the same row yields the
// same identifier whatever the order of the table.
func TestParseCalendarIdentifiersAreDerived(t *testing.T) {
	cal, err := parseCalendar(readCapture(t), 2026)
	if err != nil {
		t.Fatalf("parseCalendar: %v", err)
	}
	if cal.Periods[0].ID != "tributos-padron-de-vados-2026" {
		t.Errorf("the vados identifier is %q, want tributos-padron-de-vados-2026", cal.Periods[0].ID)
	}
	ibi := cal.Periods[1]
	if ibi.ID != "tributos-padron-de-impuesto-sobre-bienes-inmuebles-urbanos-i-b-i-2026" {
		t.Errorf("the IBI identifier is %q", ibi.ID)
	}
}

// TestParseCalendarUnexpectedShapes: a page that changed shape stops the
// parse with source_changed instead of being guessed (P-04, S6).
func TestParseCalendarUnexpectedShapes(t *testing.T) {
	good := readCapture(t)
	cases := []struct {
		name   string
		mutate func(string) string
	}{
		{"no table", func(s string) string {
			return strings.Replace(s, `summary="Calendario tributario"`, `summary="otra tabla"`, 1)
		}},
		{"no tbody", func(s string) string { return strings.Replace(s, "</thead>\n<tbody>", "</thead><t divorciado>", 1) }},
		{"empty body", func(s string) string {
			return strings.Replace(s, "</thead>\n<tbody>", "</thead>\n<tbody></tbody><tbody disabled>", 1)
		}},
		{"one cell", func(s string) string {
			return strings.Replace(s, "</p>\n</td>\n<td>\n<p>Del 1 de septiembre al 31 de octubre de cada año.</p>", "</p>\n</td>\n</tr>\n<tr>\n<td>\n<p>Del 1 de septiembre al 31 de octubre de cada año.</p>", 1)
		}},
		{"no published dates", func(s string) string {
			return strings.Replace(s, "Del 1 de marzo al 30 de abril de cada año.</p>\n<p>Recibos domiciliados, la fecha de cargo será el 3 de abril de cada año.", "Se anuncia próximamente.", 1)
		}},
		{"no instalment list", func(s string) string {
			return strings.Replace(s, "fechas de cargo en cuenta)</p>\n<ul>", "fechas de cargo en cuenta)</p>\n<ol>", 1)
		}},
		{"unknown instalment", func(s string) string {
			return strings.Replace(s, "Plazo abril: el 3 de abril", "Cuota abril: el 3 de abril", 1)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := parseCalendar([]byte(c.mutate(string(good))), 2026)
			if err == nil {
				t.Fatal("the mutated page parsed, want source_changed")
			}
			if !strings.Contains(err.Error(), "issues/new") {
				t.Errorf("the error does not carry the pre-filled issue link: %v", err)
			}
		})
	}
}

// TestSlugFolds: the slug folds accents and punctuation, so the identifier
// stays stable across editorial changes of spacing or casing.
func TestSlugFolds(t *testing.T) {
	cases := map[string]string{
		"Padrón de Vados":                       "padron-de-vados",
		"I.B.I.":                                "i-b-i",
		"IVTM (impuesto)":                       "ivtm-impuesto",
		"  multiple   spaces  and, punctuation": "multiple-spaces-and-punctuation",
	}
	for in, want := range cases {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
	}
}

// checkPeriod asserts one parsed period against the published dates.
func checkPeriod(t *testing.T, tax string, p Period, from, to, dd string) {
	t.Helper()
	if p.From == nil || p.From.String() != from {
		t.Errorf("%s: from = %v, want %s", tax, p.From, from)
	}
	if p.To == nil || p.To.String() != to {
		t.Errorf("%s: to = %v, want %s", tax, p.To, to)
	}
	if p.DirectDebitDate == nil || p.DirectDebitDate.String() != dd {
		t.Errorf("%s: direct debit = %v, want %s", tax, p.DirectDebitDate, dd)
	}
	if p.ID == "" {
		t.Errorf("%s: the period carries no identifier", tax)
	}
}
