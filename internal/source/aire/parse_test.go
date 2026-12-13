package aire

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// captureBody loads the committed capture of the open data portal of the
// Generalitat (downloaded 2026-12-13): the last 2000 hourly rows of the
// RVVCCA network, UTF-8, separated by «;», without personal data. Tests
// must never refetch it.
func captureBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "aire", "mediciones-ultimos-2000.csv"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// parseCapture parses the committed capture once per test.
func parseCapture(t *testing.T) ([]Reading, []Station) {
	t.Helper()
	readings, stations, err := parseCSV(captureBody(t), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parseCSV: %v", err)
	}
	return readings, stations
}

// TestParseCaptureServesOnlyTheAlicanteStations: the filter of ENV-01 S4 is
// the station code, never the province (the province of Alcoi, Elche or
// Villena is «Alicante/Alacant» too): only the codes starting with 03014
// enter, the three municipal stations and the five of the port.
func TestParseCaptureServesOnlyTheAlicanteStations(t *testing.T) {
	readings, stations := parseCapture(t)
	if len(readings) != 200 {
		t.Fatalf("got %d readings, want the 200 rows of the Alicante stations in the capture", len(readings))
	}
	want := map[string]string{
		"03014006": "Alacant - El Pla",
		"03014008": "Alacant - Florida Babel",
		"03014009": "Alacant - Rabassa",
		"03014011": "Alacant Met Moll 17",
		"03014012": "Alacant_AP_ISM",
		"03014013": "Alacant_AP_T_Frutero",
		"03014014": "Alacant_AP_D_Pesquera",
		"03014015": "Alacant AP Parc Mar",
	}
	if len(stations) != len(want) {
		t.Fatalf("got %d stations, want the %d of the capture", len(stations), len(want))
	}
	seen := map[string]bool{}
	for _, s := range stations {
		if want[s.Code] != s.Name {
			t.Errorf("station %s is %q, want %q (the name the source publishes, P-04)", s.Code, s.Name, want[s.Code])
		}
		seen[s.Code] = true
	}
	for code := range want {
		if !seen[code] {
			t.Errorf("station %s is missing from the station list", code)
		}
	}
	for _, r := range readings {
		if !strings.HasPrefix(r.Station.Code, "03014") {
			t.Errorf("reading of station %s entered: only the 03014 stations of Alicante may enter (S4)", r.Station.Code)
		}
		if r.Value == "" || r.Value == "Sin datos" {
			t.Errorf("reading %s entered with value %q, and a reading without data must not enter (S5)", r.ID, r.Value)
		}
	}
}

// TestParseCaptureKeepsThePublishedFields pins one row per kind of station:
// the municipal one (El Pla, NO2), the port one (Parc Mar, PM2.5) and a
// meteorology parameter, byte for byte (P-04): nothing is normalized, not
// even the unit, which the source publishes in several spellings.
func TestParseCaptureKeepsThePublishedFields(t *testing.T) {
	readings, _ := parseCapture(t)
	byID := map[string]Reading{}
	for _, r := range readings {
		byID[r.ID] = r
	}

	elPla, ok := byID["03014006-NO2-11/12/2026-23:00"]
	if !ok {
		t.Fatal("the pinned reading 03014006-NO2-11/12/2026-23:00 is missing")
	}
	if elPla.Station.Name != "Alacant - El Pla" {
		t.Errorf("station name %q", elPla.Station.Name)
	}
	if elPla.Parameter.Description != "Dióxido de Nitrógeno" {
		t.Errorf("parameter description %q", elPla.Parameter.Description)
	}
	if elPla.Value != "13" || elPla.Unit != "ug/m3" {
		t.Errorf("value/unit %q %q, want 13 ug/m3 as published", elPla.Value, elPla.Unit)
	}
	if elPla.Color != "Azul" {
		t.Errorf("color %q, want the band the source publishes", elPla.Color)
	}
	if elPla.Date != "11/12/2026" || elPla.Time != "23:00" {
		t.Errorf("date/time %q %q, want them exactly as the source publishes (S5, hora solar)", elPla.Date, elPla.Time)
	}

	parcMar, ok := byID["03014015-PM2.5-11/12/2026-23:00"]
	if !ok {
		t.Fatal("the pinned port reading 03014015-PM2.5-11/12/2026-23:00 is missing")
	}
	if parcMar.Value != "3" || parcMar.Unit != "ug/m3" || parcMar.Color != "Azul" {
		t.Errorf("port reading %q %q %q, want 3 ug/m3 Azul", parcMar.Value, parcMar.Unit, parcMar.Color)
	}

	temp, ok := byID["03014008-Temp.-11/12/2026-23:00"]
	if !ok {
		t.Fatal("the pinned meteorology reading 03014008-Temp.-11/12/2026-23:00 is missing")
	}
	if temp.Value != "16" || temp.Unit != "C" || temp.Color != "Sin datos" {
		t.Errorf("meteorology reading %q %q %q, want 16 C Sin datos", temp.Value, temp.Unit, temp.Color)
	}
}

// TestParseStationsListIncludesStationsWithoutValidValue: a station whose
// rows carry no valid value still appears in the station list, so --station
// can answer honestly that it matched but brought no reading (S5).
func TestParseStationsListIncludesStationsWithoutValidValue(t *testing.T) {
	csv := strings.Join([]string{
		header,
		`"03014006";"Alacant - El Pla";"03";"Alicante/Alacant";"11/12/2026";"23:00";"NO2";"Dióxido de Nitrógeno";"Quimiluminiscencia";;"ug/m3";"Sin datos"`,
	}, "\n") + "\n"
	readings, stations, err := parseCSV([]byte(csv), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parseCSV: %v", err)
	}
	if len(readings) != 0 {
		t.Errorf("a row without value must not enter (S5), got %d readings", len(readings))
	}
	if len(stations) != 1 || stations[0].Code != "03014006" {
		t.Errorf("stations %v, want 03014006 listed even without a valid value", stations)
	}
}

// TestParseDropsRowsWithoutValueAndOtherStations: the S5 and S4 rules over
// one synthetic file: a row with an empty value, a row with «Sin datos» and
// a row of another province (Alcoi carries province «Alicante/Alacant»
// too) stay out; the valid Alicante row enters.
func TestParseDropsRowsWithoutValueAndOtherStations(t *testing.T) {
	csv := strings.Join([]string{
		header,
		`"03014006";"Alacant - El Pla";"03";"Alicante/Alacant";"11/12/2026";"23:00";"NO2";"Dióxido de Nitrógeno";"Quimiluminiscencia";"";"ug/m3";"Azul"`,
		`"03014006";"Alacant - El Pla";"03";"Alicante/Alacant";"11/12/2026";"22:00";"NO2";"Dióxido de Nitrógeno";"Quimiluminiscencia";"Sin datos";"ug/m3";"Sin datos"`,
		`"03009006";"Alcoi - Verge dels Lliris";"03";"Alicante/Alacant";"11/12/2026";"23:00";"CO";"Monóxido de Carbono";"Absorción Infrarroja";0;"mg/m3";"Verde"`,
		`"03014006";"Alacant - El Pla";"03";"Alicante/Alacant";"11/12/2026";"21:00";"NO2";"Dióxido de Nitrógeno";"Quimiluminiscencia";9;"ug/m3";"Azul"`,
	}, "\n") + "\n"
	readings, stations, err := parseCSV([]byte(csv), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parseCSV: %v", err)
	}
	if len(readings) != 1 {
		t.Fatalf("got %d readings, want only the row with a value of a 03014 station", len(readings))
	}
	if readings[0].Value != "9" || readings[0].Time != "21:00" {
		t.Errorf("the surviving reading is %v", readings[0])
	}
	if len(stations) != 1 || stations[0].Code != "03014006" {
		t.Errorf("stations %v, want only the Alicante station", stations)
	}
}

// TestParseRejectsAnotherShape: a header that is not the documented one, a
// row with another column count and an empty body mean the source changed
// shape: source_changed, exit code 7, never guessed rows (P-04).
func TestParseRejectsAnotherShape(t *testing.T) {
	cases := map[string]string{
		"other header": "otra;cabecera;con;menos;columnas\n" + strings.Repeat("a;b;c;d;e;f;g;h;i;j;k;l\n", 3),
		"short row":    header + "\n\"03014006\";\"Alacant - El Pla\"\n",
		"empty body":   "",
	}
	for name, body := range cases {
		_, _, err := parseCSV([]byte(body), time.Unix(0, 0).UTC())
		if err == nil {
			t.Errorf("%s: the parse must refuse a shape the capture does not document", name)
			continue
		}
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
			t.Errorf("%s: error %v, want source_changed", name, err)
		}
	}
}

// TestParseRefusesACsvWithoutAlicanteStations: the dataset always carries
// the Alicante stations; a file where none appears means the naming of the
// source changed and must stop, not answer an empty success.
func TestParseRefusesACsvWithoutAlicanteStations(t *testing.T) {
	csv := header + "\n" + `"46010001";"Albalat dels Tarongers";"46";"València/València";"11/12/2026";"23:00";"NO2";"Dióxido de Nitrógeno";"Quimiluminiscencia";12;"ug/m3";"Azul"` + "\n"
	_, _, err := parseCSV([]byte(csv), time.Unix(0, 0).UTC())
	if err == nil {
		t.Fatal("a CSV without Alicante stations must stop")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Errorf("error %v, want source_changed", err)
	}
}
