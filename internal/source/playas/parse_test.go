package playas

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// captureBody loads the committed capture of the platform: the unquoted
// GeoJSON, 10 features (the coastline polygon and the nine beaches), without
// the operator block (SPIKE-07, P-07). Tests must never refetch it.
func captureBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "playas", "playas.json"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// parseCapture parses the committed capture once per test.
func parseCapture(t *testing.T) ([]Beach, *time.Time) {
	t.Helper()
	beaches, publication, err := parseFeed(captureBody(t), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	return beaches, publication
}

// TestParseCaptureServesTheNineBeaches proves the parser serves the nine
// beaches of the capture and discards the coastline polygon: the first
// feature of the collection (Id 12, «Costa Blanca (ALC)», Tipo Costa) is not
// a beach and must not enter the answer (SPIKE-07).
func TestParseCaptureServesTheNineBeaches(t *testing.T) {
	beaches, _ := parseCapture(t)
	if len(beaches) != 9 {
		t.Fatalf("got %d beaches, want the nine the capture carries", len(beaches))
	}
	want := map[string]string{
		"146": "Parque La Marjal",
		"38":  "Cabo de las Huertas",
		"36":  "Playa de la Albufereta",
		"37":  "Playa de la Almadraba",
		"178": "Playa de San Gabriel",
		"39":  "Playa de San Juan",
		"141": "Playa de Tabarca",
		"35":  "Playa del Postiguet",
		"34":  "Playa del Saladar",
	}
	if len(beaches) != len(want) {
		t.Fatalf("the beach set is not the one of the capture")
	}
	for _, beach := range beaches {
		if want[beach.ID] != beach.Name {
			t.Errorf("beach id %s is %q, want %q (the identity of the collection, P-04)", beach.ID, beach.Name, want[beach.ID])
		}
	}
}

// TestParseCaptureKeepsThePublishedState pins the state fields of one beach
// with a full report (San Juan) and the empty state of the one the platform
// publishes almost nothing for (Parque La Marjal): nothing is filled in
// (S5, P-04).
func TestParseCaptureKeepsThePublishedState(t *testing.T) {
	beaches, _ := parseCapture(t)
	byID := map[string]Beach{}
	for _, beach := range beaches {
		byID[beach.ID] = beach
	}

	sanJuan := byID["39"]
	if !sanJuan.BlueFlag {
		t.Error("Playa de San Juan carries blue_flag false, the capture publishes true")
	}
	state := sanJuan.State
	if state == nil {
		t.Fatal("Playa de San Juan carries no state")
	}
	if got := state.PublishedAt.Format(time.RFC3339); got != "2026-12-12T22:40:00+01:00" {
		t.Errorf("FechaRegistro %q, want the Madrid instant of the capture", got)
	}
	if state.Flag != nil {
		t.Errorf("Banyo %q, want null: the capture is out of season and the flag is not published (S5)", *state.Flag)
	}
	if state.Quality == nil || *state.Quality != "Agua excelente" {
		t.Errorf("CalidadAgua %v, want «Agua excelente»", state.Quality)
	}
	if state.WaterTemp == nil || *state.WaterTemp != 17.92 {
		t.Errorf("TempAgua %v, want 17.92", state.WaterTemp)
	}
	if state.TempMax == nil || *state.TempMax != 17 {
		t.Errorf("TempMaxima %v, want 17", state.TempMax)
	}
	if state.TempMin == nil || *state.TempMin != 11 {
		t.Errorf("TempMinima %v, want 11", state.TempMin)
	}
	if state.Weather == nil || *state.Weather != "sol" {
		t.Errorf("PrevisionMeteorologica %v, want «sol»", state.Weather)
	}
	if state.WindDirection == nil || *state.WindDirection != "Viento este" {
		t.Errorf("DireccionViento %v, want «Viento este»", state.WindDirection)
	}
	if state.WindForce == nil || *state.WindForce != 6 {
		t.Errorf("FuerzaViento %v, want 6", state.WindForce)
	}
	if state.Humidity == nil || *state.Humidity != 79 {
		t.Errorf("HumedadRelativa %v, want 79", state.Humidity)
	}
	if state.UVIndex == nil || *state.UVIndex != "UVI Máx: Baja" {
		t.Errorf("RadiacionUltravioleta %v, want «UVI Máx: Baja»", state.UVIndex)
	}
	if state.Jellyfish != nil {
		t.Errorf("PeligroMedusas %q, want null", *state.Jellyfish)
	}
	if state.PH != nil {
		t.Errorf("NivelPH %v, want null: the platform publishes no pH (S5)", *state.PH)
	}
	if state.AnalysisDate == nil || *state.AnalysisDate != "2026-09-06T00:00:00" {
		t.Errorf("FechaAnalitica %v, want the published analysis instant", state.AnalysisDate)
	}
	if state.Recommendation == nil {
		t.Fatal("RecomendacionIndicacion is missing")
	}
	// The recommendation keeps its line breaks byte for byte (P-04).
	wantRec := "Calidad agua: Excelente\r\nAspecto agua: Excelente\r\nAspecto arena: Excelente"
	if *state.Recommendation != wantRec {
		t.Errorf("RecomendacionIndicacion %q is not byte for byte what the capture publishes (P-04)", *state.Recommendation)
	}

	marjal := byID["146"]
	if marjal.BlueFlag {
		t.Error("Parque La Marjal carries blue_flag true, the capture publishes false")
	}
	if marjal.State == nil {
		t.Fatal("Parque La Marjal carries no state")
	}
	// The capture proves the park publishes its weather read but neither a
	// water quality report nor a water temperature: those stay null (P-04).
	if marjal.State.Quality != nil || marjal.State.WaterTemp != nil {
		t.Error("Parque La Marjal carries a report the capture does not publish (P-04)")
	}
	if marjal.State.Weather == nil || *marjal.State.Weather != "sol" {
		t.Errorf("Parque La Marjal weather %v, want the published «sol»", marjal.State.Weather)
	}
}

// TestParseCapturePublicationInstant: the feed carries the publication
// instant the source stamps in FechaRegistro (P-08), read for the freshness
// of the answer.
func TestParseCapturePublicationInstant(t *testing.T) {
	_, publication := parseCapture(t)
	if publication == nil {
		t.Fatal("the capture carries no publication instant")
	}
	if got := publication.Format(time.RFC3339); got != "2026-12-12T22:40:00+01:00" {
		t.Errorf("publication %q, want the FechaRegistro of the capture in the Madrid zone", got)
	}
}

// TestParseNeverServesTheOperatorBlock (P-07): the answer carries the block
// UsuarioPublica with the control-room operator inside UltimaPublicacion.
// Whatever the body carries, the parsed beaches must never serve an operator
// field: the model has none.
func TestParseNeverServesTheOperatorBlock(t *testing.T) {
	beaches, _ := parseCapture(t)
	for _, beach := range beaches {
		b, err := json.Marshal(beach)
		if err != nil {
			t.Fatalf("marshal beach %s: %v", beach.Name, err)
		}
		if strings.Contains(strings.ToLower(string(b)), "usuariopublica") || strings.Contains(string(b), "@") {
			t.Errorf("beach %s serves operator data (P-07): %s", beach.Name, b)
		}
	}
	// And the same over a body that still carries the block: the capture was
	// scrubbed, the wire was not; the parser must keep ignoring it.
	raw := `{"features":[
		{"properties":{"Id":12,"Nombre":"Costa Blanca (ALC)","Tipo":"Costa"}},
		{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa","BanderaAzul":true,
			"UltimaPublicacion":{"FechaRegistro":"2026-12-12T22:40:00","Banyo":null,
			"UsuarioPublica":{"Email":"control@alicante.com","Nombre":"centro de control"}}}}
	]}`
	beaches, _, err := parseFeed([]byte(raw), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if len(beaches) != 1 {
		t.Fatalf("got %d beaches, want only the playa", len(beaches))
	}
	if beaches[0].State == nil {
		t.Fatal("the beach lost its state")
	}
	b, err := json.Marshal(beaches[0])
	if err != nil {
		t.Fatalf("marshal beach: %v", err)
	}
	if strings.Contains(string(b), "control@") || strings.Contains(strings.ToLower(string(b)), "usuariopublica") {
		t.Errorf("the operator block entered the model (P-07): %s", b)
	}
}

// TestParseRejectsUnexpectedFieldShapes pins the honest failure: a field
// that stops matching the captured shape stops the parse with source_changed
// instead of being guessed (P-04).
func TestParseRejectsUnexpectedFieldShapes(t *testing.T) {
	cases := map[string]string{
		"Banyo como objeto":       `{"features":[{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa","UltimaPublicacion":{"FechaRegistro":"2026-12-12T22:40:00","Banyo":{"Id":1,"Descripcion":"bandera verde"}}}}]}`,
		"NivelPH como texto":      `{"features":[{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa","UltimaPublicacion":{"FechaRegistro":"2026-12-12T22:40:00","NivelPH":"8,2"}}}]}`,
		"CalidadAgua como número": `{"features":[{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa","UltimaPublicacion":{"FechaRegistro":"2026-12-12T22:40:00","CalidadAgua":1}}}]}`,
		"TempMaxima como texto":   `{"features":[{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa","UltimaPublicacion":{"FechaRegistro":"2026-12-12T22:40:00","TempMaxima":"17"}}}]}`,
		"FechaRegistro ilegible":  `{"features":[{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa","UltimaPublicacion":{"FechaRegistro":"ayer"}}}]}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := parseFeed([]byte(body), time.Unix(0, 0).UTC())
			assertChanged(t, err)
		})
	}
}

// TestParseDiscardsTheCoastlineFeatures: the collection may carry features
// that are not beaches; only Tipo Playa with a name enters the answer.
func TestParseDiscardsTheCoastlineFeatures(t *testing.T) {
	body := `{"features":[
		{"properties":{"Id":12,"Nombre":"Costa Blanca (ALC)","Tipo":"Costa"}},
		{"properties":{"Id":13,"Tipo":"Playa"}},
		{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa"}}
	]}`
	beaches, _, err := parseFeed([]byte(body), time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if len(beaches) != 1 || beaches[0].ID != "39" {
		t.Fatalf("got %+v, want only the named playa", beaches)
	}
}

// TestParseRejectsEmptyCollections: a collection without beaches is not an
// empty answer, it is a changed source (the nine beaches are always there).
func TestParseRejectsEmptyCollections(t *testing.T) {
	cases := map[string]string{
		"sin features":  `{"features":[]}`,
		"solo la costa": `{"features":[{"properties":{"Id":12,"Nombre":"Costa Blanca (ALC)","Tipo":"Costa"}}]}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := parseFeed([]byte(body), time.Unix(0, 0).UTC())
			assertChanged(t, err)
		})
	}
}

// TestDecodeEnvelopeUnquotes: the service answers with the whole
// FeatureCollection inside one JSON string (SPIKE-07); the envelope is
// unquoted before the collection is read.
func TestDecodeEnvelopeUnquotes(t *testing.T) {
	inner := `{"features":[{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa"}}]}`
	envelope, err := json.Marshal(inner)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	unquoted, err := decodeEnvelope(envelope)
	if err != nil {
		t.Fatalf("decodeEnvelope: %v", err)
	}
	beaches, _, err := parseFeed(unquoted, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if len(beaches) != 1 || beaches[0].ID != "39" {
		t.Errorf("the unquoted collection did not parse: %+v", beaches)
	}
}

// TestDecodeEnvelopeRejectsPlainCollections pins the honest failure: if the
// service stops wrapping the GeoJSON in a string, the shape changed and the
// parse stops instead of reading it by assumption.
func TestDecodeEnvelopeRejectsPlainCollections(t *testing.T) {
	cases := map[string]string{
		"objeto sin envoltura":      `{"features":[]}`,
		"página de error del borde": `<!doctype html><html>cloudflare</html>`,
		"cuerpo vacío":              ``,
		"texto suelto":              `no es json`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := decodeEnvelope([]byte(body))
			assertChanged(t, err)
		})
	}
}

// TestParseMapsTheBathingFlag pins the correspondence of the bathing flag
// the interface of the platform itself documents (infoplayas.js, ICON_BANYO:
// the integers 1, 2 and 3 paint the green, yellow and red flag; SPIKE-07):
// the three integers read verde/amarilla/roja, null keeps the absence, and
// any other form - another number, a text, an object, a boolean - is a shape
// no capture documents and stops the parse (P-04). The test feeds the parser
// directly, so it does not depend on the out-of-season capture.
func TestParseMapsTheBathingFlag(t *testing.T) {
	base := `"features":[{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa","UltimaPublicacion":{"FechaRegistro":"2026-12-12T22:40:00","Banyo":%s}}}]`
	cases := []struct {
		name  string
		raw   string
		want  *string
		fault bool
	}{
		{name: "1 es verde", raw: "1", want: strPtrPlayas("verde")},
		{name: "2 es amarilla", raw: "2", want: strPtrPlayas("amarilla")},
		{name: "3 es roja", raw: "3", want: strPtrPlayas("roja")},
		{name: "null es no publicada", raw: "null", want: nil},
		{name: "4 no es bandera", raw: "4", fault: true},
		{name: "texto no es bandera", raw: `"verde"`, fault: true},
		{name: "objeto no es bandera", raw: `{"Id":1,"Descripcion":"bandera verde"}`, fault: true},
		{name: "booleano no es bandera", raw: "true", fault: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf("{"+base+"}", tc.raw)
			beaches, _, err := parseFeed([]byte(body), time.Unix(0, 0).UTC())
			if tc.fault {
				assertChanged(t, err)
				return
			}
			if err != nil {
				t.Fatalf("parseFeed: %v", err)
			}
			if got := beaches[0].State.Flag; !sameStringPtr(got, tc.want) {
				t.Errorf("flag %v, want %v", got, tc.want)
			}
		})
	}
}

// strPtrPlayas is the pointer helper of the flag table.
func strPtrPlayas(s string) *string { return &s }

// sameStringPtr compares two optional strings by value.
func sameStringPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// TestParseKeepsThePhLevel pins the pH rule: null means not published, a
// number is served as published, and any other form stops the parse (P-04).
// The capture only proves the null side (out of season, SPIKE-07); the
// number side is the shape the field name publishes.
func TestParseKeepsThePhLevel(t *testing.T) {
	base := `"features":[{"properties":{"Id":39,"Nombre":"Playa de San Juan","Tipo":"Playa","UltimaPublicacion":{"FechaRegistro":"2026-12-12T22:40:00","NivelPH":%s}}}]`
	cases := []struct {
		name  string
		raw   string
		want  *float64
		fault bool
	}{
		{name: "null es no publicado", raw: "null", want: nil},
		{name: "número es el valor", raw: "7.8", want: floatPtrPlayas(7.8)},
		{name: "texto no es pH", raw: `"8,2"`, fault: true},
		{name: "objeto no es pH", raw: `{"Id":1}`, fault: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf("{"+base+"}", tc.raw)
			beaches, _, err := parseFeed([]byte(body), time.Unix(0, 0).UTC())
			if tc.fault {
				assertChanged(t, err)
				return
			}
			if err != nil {
				t.Fatalf("parseFeed: %v", err)
			}
			got := beaches[0].State.PH
			if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
				t.Errorf("pH %v, want %v", got, tc.want)
			}
		})
	}
}

// floatPtrPlayas is the pointer helper of the pH table.
func floatPtrPlayas(v float64) *float64 { return &v }

// assertChanged checks that err is the typed source_changed error, exit
// code 7, with a Spanish sentence and the technical cause in Detail.
func assertChanged(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected a source_changed error, got nil")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T) is not a typed error of internal/errs", err, err)
	}
	if e.Type != errs.TypeSourceChanged {
		t.Errorf("error type %q, want source_changed", e.Type)
	}
	if code := errs.ExitCode(e.Type); code != 7 {
		t.Errorf("exit code for %q is %d, want 7", e.Type, code)
	}
	if e.Detail == "" {
		t.Error("the technical cause is missing from Detail")
	}
}
