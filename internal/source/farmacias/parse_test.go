package farmacias

import (
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// parseAt parses a capture at a fixed retrieval instant.
func parseAt(t *testing.T, name string, day model.Date, zone string) ([]model.PharmacyDuty, error) {
	t.Helper()
	roster, err := parseDuties(fixture(t, name), day, zone, time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()), SourceURL)
	return roster.Duties, err
}

// TestParseAlicanteCapture pins the normalized shape of the Alicante roster:
// 10 pharmacies (T5), names and addresses as the API publishes them, no
// telephone (the API leaves it empty, so phone stays null, S5), lat/lon null
// (the API has no coordinates) and the attribution of the Colegio.
func TestParseAlicanteCapture(t *testing.T) {
	day := mustDate(t, "2026-12-11")
	duties, err := parseAt(t, "alicante-2026-12-11.json", day, "Alicante/Alacant")
	if err != nil {
		t.Fatalf("parseDuties: %v", err)
	}
	if len(duties) != 10 {
		t.Fatalf("the capture holds 10 pharmacies, got %d", len(duties))
	}
	first := duties[0]
	if first.Name != "JORNET GARCIA, ISABEL" {
		t.Errorf("first name %q", first.Name)
	}
	if first.Address == nil || *first.Address != "AV. JIJONA, Nº44 ESQ. C/CREVILLENTE" {
		t.Errorf("first address %+v", first.Address)
	}
	if first.Phone != nil {
		t.Errorf("the API leaves the telephone empty, got %q", *first.Phone)
	}
	if first.Lat != nil || first.Lon != nil {
		t.Error("the API gives no coordinates: lat/lon must stay null")
	}
	if first.Date != day {
		t.Errorf("date %s, want %s", first.Date, day)
	}
	if first.From != "09:30" || first.To != "09:30" {
		t.Errorf("shift %s-%s, want 09:30-09:30 (the shift ends the next day)", first.From, first.To)
	}
	if first.Zone != "Alicante/Alacant" {
		t.Errorf("zone %q", first.Zone)
	}
	if first.Source != SourceID {
		t.Errorf("source %q, want %s", first.Source, SourceID)
	}
	if first.SourceURL != SourceURL {
		t.Errorf("source_url %q, want %s", first.SourceURL, SourceURL)
	}
	if first.ID == "" {
		t.Error("every duty needs a stable id")
	}
	if first.RetrievedAt.IsZero() {
		t.Error("every duty needs retrieved_at")
	}
	// IDs are unique and stable across parses.
	seen := map[string]bool{}
	for _, d := range duties {
		if seen[d.ID] {
			t.Errorf("duplicate id %s", d.ID)
		}
		seen[d.ID] = true
	}
}

// TestParseKeepsTheDayEachShiftStarted pins the honest mapping of the two
// groups the roster carries: for d=D the API answers the shift starting D
// (open "today") and the shift that started D-1 and ended at 09:30 of D
// (open "yesterday"). Each duty keeps the day its own shift started, never
// the requested day for all of them.
func TestParseKeepsTheDayEachShiftStarted(t *testing.T) {
	day := mustDate(t, "2026-12-11")
	duties, err := parseAt(t, "alicante-2026-12-11.json", day, "Alicante/Alacant")
	if err != nil {
		t.Fatalf("parseDuties: %v", err)
	}
	yesterday := 0
	today := 0
	for _, d := range duties {
		switch d.Date.String() {
		case "2026-12-11":
			today++
		case "2026-12-10":
			yesterday++
		default:
			t.Errorf("%s carries date %s, outside the two shifts the roster covers", d.Name, d.Date)
		}
	}
	if today != 5 || yesterday != 5 {
		t.Errorf("the capture holds 5 shifts of the 11th and 5 of the 10th, got %d and %d", today, yesterday)
	}
}

// TestParseTorreviejaCapture pins the second locality: 6 pharmacies (T5),
// its own shift change at 09:00, and every telephone left null.
func TestParseTorreviejaCapture(t *testing.T) {
	day := mustDate(t, "2026-12-11")
	duties, err := parseAt(t, "torrevieja-2026-12-11.json", day, "Torrevieja")
	if err != nil {
		t.Fatalf("parseDuties: %v", err)
	}
	if len(duties) != 6 {
		t.Fatalf("the capture holds 6 pharmacies, got %d", len(duties))
	}
	for _, d := range duties {
		if d.From != "09:00" || d.To != "09:00" {
			t.Errorf("%s: shift %s-%s, want 09:00-09:00", d.Name, d.From, d.To)
		}
		if d.Phone != nil {
			t.Errorf("%s carries a telephone the capture does not publish", d.Name)
		}
		if d.Zone != "Torrevieja" {
			t.Errorf("zone %q, want Torrevieja", d.Zone)
		}
	}
}

// TestParseSecondDayCaptureDiffers proves the roster of the 12th is a
// different list from the roster of the 11th (T5).
func TestParseSecondDayCaptureDiffers(t *testing.T) {
	first, err := parseAt(t, "alicante-2026-12-11.json", mustDate(t, "2026-12-11"), "Alicante/Alacant")
	if err != nil {
		t.Fatalf("parseDuties of the 11th: %v", err)
	}
	second, err := parseAt(t, "alicante-2026-12-12.json", mustDate(t, "2026-12-12"), "Alicante/Alacant")
	if err != nil {
		t.Fatalf("parseDuties of the 12th: %v", err)
	}
	if len(second) != 10 {
		t.Fatalf("the 12th capture holds 10 pharmacies, got %d", len(second))
	}
	ids := map[string]bool{}
	for _, d := range first {
		ids[d.ID] = true
	}
	same := 0
	for _, d := range second {
		if ids[d.ID] {
			same++
		}
	}
	if same == len(second) {
		t.Error("the two days parsed to the same roster")
	}
}

// TestParseEmptyRosterIsValid: an envelope with an empty pharmacies list is
// a valid answer with zero duties, not a failure — the shape is right even
// when the day has no duty.
func TestParseEmptyRosterIsValid(t *testing.T) {
	body := []byte(`{"data":{"query_datetime":"2026-12-11 13:49","pharmacies":[]}}`)
	roster, err := parseDuties(body, mustDate(t, "2026-12-11"), "Alicante/Alacant",
		time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()), SourceURL)
	if err != nil {
		t.Fatalf("an empty roster is a valid answer, got %v", err)
	}
	if len(roster.Duties) != 0 {
		t.Fatalf("got %d duties", len(roster.Duties))
	}
}

// TestParseReshapedEnvelopeIsSourceChanged pins the strict envelope (T1):
// every reshape the parser cannot read stops with source_changed, in
// particular the bare `[]` a Spanish date (S8) or a lost envelope leaves.
func TestParseReshapedEnvelopeIsSourceChanged(t *testing.T) {
	cases := map[string]string{
		"bare array":            `[]`,
		"no data":               `{"pharmacies":[]}`,
		"no pharmacies":         `{"data":{"query_datetime":"2026-12-11 13:49"}}`,
		"pharmacies not a list": `{"data":{"pharmacies":{}}}`,
		"item without name":     `{"data":{"pharmacies":[{"code":"1","from":"09:30","until":"09:30","open":"today","state":"opened"}]}}`,
		"item without code":     `{"data":{"pharmacies":[{"name":"X","from":"09:30","until":"09:30","open":"today","state":"opened"}]}}`,
		"bad from":              `{"data":{"pharmacies":[{"code":"1","name":"X","from":"9:30","until":"09:30","open":"today","state":"opened"}]}}`,
		"bad until":             `{"data":{"pharmacies":[{"code":"1","name":"X","from":"09:30","until":"25:00","open":"today","state":"opened"}]}}`,
		"unknown open":          `{"data":{"pharmacies":[{"code":"1","name":"X","from":"09:30","until":"09:30","open":"tomorrow","state":"opened"}]}}`,
		"unknown state":         `{"data":{"pharmacies":[{"code":"1","name":"X","from":"09:30","until":"09:30","open":"today","state":"paused"}]}}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := parseDuties([]byte(body), mustDate(t, "2026-12-11"), "Alicante/Alacant",
				time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()), SourceURL)
			if !typeIs(err, errs.TypeSourceChanged) {
				t.Fatalf("want source_changed, got %v", err)
			}
		})
	}
}

// TestParseTelephoneWhenTheSourceGivesOne pins the null-vs-string rule: a
// non-empty telephone becomes the string, an empty one stays null (S3).
func TestParseTelephoneWhenTheSourceGivesOne(t *testing.T) {
	body := []byte(`{"data":{"query_datetime":"2026-12-11 13:49","pharmacies":[
		{"code":"1","name":"CON TELEFONO","location":"Alicante/Alacant","address":"C/ MAYOR 1","pc":"03001",
		 "from":"09:30","until":"09:30","phone":"965 000 000","alternative_phone":"","open":"today","state":"opened"},
		{"code":"2","name":"SIN TELEFONO","location":"Alicante/Alacant","address":"C/ MAYOR 2","pc":"03001",
		 "from":"09:30","until":"09:30","phone":"","alternative_phone":"","open":"today","state":"opened"}]}}`)
	roster, err := parseDuties(body, mustDate(t, "2026-12-11"), "Alicante/Alacant",
		time.Date(2026, 12, 11, 13, 49, 0, 0, model.Madrid()), SourceURL)
	if err != nil {
		t.Fatalf("parseDuties: %v", err)
	}
	duties := roster.Duties
	if duties[0].Phone == nil || *duties[0].Phone != "965 000 000" {
		t.Errorf("phone %+v, want 965 000 000", duties[0].Phone)
	}
	if duties[1].Phone != nil {
		t.Errorf("phone %+v, want null", duties[1].Phone)
	}
}

// TestParseLocationsCatalogue pins the catalogue: 140 localities ordered by
// name, each with its value (S5).
func TestParseLocationsCatalogue(t *testing.T) {
	locations, err := parseLocations(fixture(t, "locations.json"))
	if err != nil {
		t.Fatalf("parseLocations: %v", err)
	}
	if len(locations) != 140 {
		t.Fatalf("the catalogue holds 140 localities, got %d", len(locations))
	}
	var alicante, torrevieja *Location
	for i := range locations {
		switch locations[i].Name {
		case "Alicante/Alacant":
			alicante = &locations[i]
		case "Torrevieja":
			torrevieja = &locations[i]
		}
	}
	if alicante == nil || alicante.Value != "13" {
		t.Errorf("Alicante/Alacant = %+v, want value 13", alicante)
	}
	if torrevieja == nil || torrevieja.Value != "58" {
		t.Errorf("Torrevieja = %+v, want value 58", torrevieja)
	}
	for i := 1; i < len(locations); i++ {
		if strings.ToLower(locations[i].Name) < strings.ToLower(locations[i-1].Name) {
			t.Fatalf("the catalogue is not sorted by name at %d: %q after %q",
				i, locations[i].Name, locations[i-1].Name)
		}
	}
}

// TestParseLocationsReshapedIsSourceChanged pins the strict catalogue shape.
func TestParseLocationsReshapedIsSourceChanged(t *testing.T) {
	cases := map[string]string{
		"object not list":    `{"locations":[]}`,
		"item without name":  `[{"value":"13"}]`,
		"item without value": `[{"name":"Alicante/Alacant"}]`,
		"item not object":    `["Alicante/Alacant"]`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := parseLocations([]byte(body))
			if !typeIs(err, errs.TypeSourceChanged) {
				t.Fatalf("want source_changed, got %v", err)
			}
		})
	}
}
