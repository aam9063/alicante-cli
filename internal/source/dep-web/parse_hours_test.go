package depweb

import (
	"strings"
	"testing"
)

// TestParseHoursNews pins the structured entries the hours news publishes
// (SPIKE-15 §3): one facility per heading, one space per subheading, the
// day ranges and time ranges of each line, the CERRADA states and the
// effective dates («a partir del …») resolved with the year the page
// itself stamps.
func TestParseHoursNews(t *testing.T) {
	news, err := parseHoursNews(capture(t, "horario-bano-libre.html"))
	if err != nil {
		t.Fatalf("parseHoursNews: %v", err)
	}
	if news.Title != "Horario Baño Libre Piscinas Municipales" {
		t.Errorf("title %q", news.Title)
	}
	if news.PublishedAt != "2026-09-03T11:47:49+02:00" {
		t.Errorf("published %q", news.PublishedAt)
	}
	if news.UpdatedAt != "2026-09-03" {
		t.Errorf("updated %q, want the sidebar day the page stamps", news.UpdatedAt)
	}
	if len(news.Entries) != 7 {
		t.Fatalf("the news carries 7 entries, parsed %d:\n%v", len(news.Entries), dumpEntries(news))
	}
	// Entry order follows the page order: Monte Tossal first (two interior
	// lines, then the exterior), then Florida-Babel (Luis Asensi), then
	// Vía Parque.
	mt := news.Entries[0]
	if mt.Facility != `PISCINA MUNICIPAL MONTE TOSSAL "JOSÉ ANTONIO CHICOY"` {
		t.Errorf("first facility %q", mt.Facility)
	}
	if mt.Space != "PISCINA INTERIOR" {
		t.Errorf("first space %q", mt.Space)
	}
	if mt.Days != "Lunes a viernes" || len(mt.Ranges) != 1 || mt.Ranges[0] != "8:00-21:30" {
		t.Errorf("first entry %q %q", mt.Days, mt.Ranges)
	}
	if mt.Raw != "Lunes a viernes de 8:00h a 21:30h" {
		t.Errorf("first raw %q", mt.Raw)
	}
	if mt.State != "" {
		t.Errorf("first state %q, want empty", mt.State)
	}
	if mt.EffectiveDate != "" {
		t.Errorf("first effective date %q, want empty (Monte Tossal carries none)", mt.EffectiveDate)
	}
	exterior := news.Entries[2]
	if exterior.Space != "PISCINA EXTERIOR" {
		t.Errorf("second space %q", exterior.Space)
	}
	if exterior.State != "cerrada" {
		t.Errorf("second state %q, want cerrada", exterior.State)
	}
	if exterior.Raw != "CERRADA al baño libre." {
		t.Errorf("second raw %q", exterior.Raw)
	}
	if exterior.Days != "" || len(exterior.Ranges) != 0 {
		t.Errorf("second entry days/ranges %q %q, want none", exterior.Days, exterior.Ranges)
	}
	luis := news.Entries[3]
	if luis.Facility != `PISCINA MUNICIPAL FLORIDA-BABEL "LUIS ASENSI"` {
		t.Errorf("third facility %q", luis.Facility)
	}
	if luis.EffectiveDate != "2026-09-07" {
		t.Errorf("luis asensi effective date %q, want 2026-09-07 (a partir del 7 de septiembre, year of the page stamp)", luis.EffectiveDate)
	}
	via := news.Entries[5]
	if via.Facility != "PISCINA MUNICIPAL VÍA PARQUE" {
		t.Errorf("fifth facility %q", via.Facility)
	}
	if via.Days != "Lunes a viernes" || len(via.Ranges) != 2 || via.Ranges[0] != "8:00-11:00" || via.Ranges[1] != "11:30-14:30" {
		t.Errorf("vía parque entry days/ranges %q %q", via.Days, via.Ranges)
	}
	if via.EffectiveDate != "2026-09-28" {
		t.Errorf("vía parque effective date %q, want 2026-09-28", via.EffectiveDate)
	}
	sab := news.Entries[6]
	if sab.Days != "Sábados y domingos" || sab.State != "cerrada" {
		t.Errorf("vía parque sábados entry %q state %q", sab.Days, sab.State)
	}
}

// TestParseHoursNewsEveryFacilityCarriesItsSpaces: the Monte Tossal
// facility publishes two spaces under one heading and each keeps its own
// lines.
func TestParseHoursNewsEveryFacilityCarriesItsSpaces(t *testing.T) {
	news, err := parseHoursNews(capture(t, "horario-bano-libre.html"))
	if err != nil {
		t.Fatalf("parseHoursNews: %v", err)
	}
	facilities := map[string]int{}
	for _, e := range news.Entries {
		facilities[e.Facility]++
	}
	if len(facilities) != 3 {
		t.Fatalf("the news names %d facilities, want 3: %v", len(facilities), facilities)
	}
	if facilities[`PISCINA MUNICIPAL MONTE TOSSAL "JOSÉ ANTONIO CHICOY"`] != 3 {
		t.Errorf("monte tossal carries 3 entries (2 interior + 1 exterior), got %d", facilities[`PISCINA MUNICIPAL MONTE TOSSAL "JOSÉ ANTONIO CHICOY"`])
	}
}

// TestParseHoursNewsNeverCarriesContactTokens: the closing paragraph names
// a phone and an e-mail, both scrubbed in the capture; the parsed entries
// never carry them.
func TestParseHoursNewsNeverCarriesContactTokens(t *testing.T) {
	news, err := parseHoursNews(capture(t, "horario-bano-libre.html"))
	if err != nil {
		t.Fatalf("parseHoursNews: %v", err)
	}
	for _, e := range news.Entries {
		if strings.Contains(e.Raw, "[[") || strings.Contains(e.Facility, "[[") || strings.Contains(e.Space, "[[") {
			t.Errorf("entry carries a scrub token: %+v", e)
		}
	}
}

// TestParseHoursNewsChangedShape stops with source_changed on a foreign
// body.
func TestParseHoursNewsChangedShape(t *testing.T) {
	if _, err := parseHoursNews([]byte("<html><body>no es una noticia</body></html>")); err == nil {
		t.Fatal("a foreign body must stop with source_changed")
	}
}

func dumpEntries(n HoursNews) string {
	var b strings.Builder
	for _, e := range n.Entries {
		b.WriteString(e.Facility + " / " + e.Space + " / " + e.Raw + "\n")
	}
	return b.String()
}

// TestHoursEffectiveDateAfterTheLinesStopsTheParse: the effective date of
// the news is published before the lines of its pool; if the portal ever
// moves that paragraph below them the dates would silently stop applying,
// so the parser reports the ambiguity instead of losing the calendar.
func TestHoursEffectiveDateAfterTheLinesStopsTheParse(t *testing.T) {
	blocks := [][2]string{
		{"h2", "PISCINA MUNICIPAL VÍA PARQUE:"},
		{"li", "Lunes a viernes de 8:00h a 11:00h"},
		{"p", "La instalación retomará el baño libre a partir del 28 de septiembre:"},
	}
	entries, ambiguous := entriesOf(blocks, "2026-09-01T10:00:00+02:00")
	if len(entries) != 1 {
		t.Fatalf("entries: got %d, want 1", len(entries))
	}
	if len(ambiguous) != 1 || ambiguous[0] != "PISCINA MUNICIPAL VÍA PARQUE" {
		t.Fatalf("ambiguous: got %v, want the pool named once", ambiguous)
	}
}
