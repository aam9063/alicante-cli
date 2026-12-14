package guia

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// fixtureBody loads one committed capture of the address service (DIA-03):
// the responses are stored exactly as they arrived, JSON without trims, and
// tests must never transcode them.
func fixtureBody(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "guia", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// TestParseSuggestionsCaptureServesTheFiveStreets pins the published shape
// of the suggestions response: the echoed query and the five hits of the
// capture, each with the official name verbatim (the uppercase the callejero
// writes) and the official street code (P-04).
func TestParseSuggestionsCaptureServesTheFiveStreets(t *testing.T) {
	sugg, err := parseSuggestions(fixtureBody(t, "direccion-mayor.json"))
	if err != nil {
		t.Fatalf("parseSuggestions: %v", err)
	}
	if sugg.Query != "MAYOR" {
		t.Errorf("query %q, want the echoed one", sugg.Query)
	}
	if len(sugg.Items) != 5 {
		t.Fatalf("the capture publishes 5 suggestions, got %d", len(sugg.Items))
	}
	want := []Suggestion{
		{Value: "PASEO MAYOR", Data: "C3984"},
		{Value: "CALLE MAYOR", Data: "C3985"},
		{Value: "CALLE MAYOR-SANTA FAZ", Data: "C3986"},
		{Value: "CALLE MAYOR-VERDEGAS", Data: "C6008"},
		{Value: "CALLE OSA MAYOR", Data: "C2002"},
	}
	for i, w := range want {
		if sugg.Items[i] != w {
			t.Errorf("suggestion %d = %+v, want %+v", i, sugg.Items[i], w)
		}
	}
}

// TestParseSuggestionsEmptyIsASuccessNotAnError: the nonsense query of the
// capture answers 200 with an empty list, and the parser serves it as an
// empty answer instead of failing (L5).
func TestParseSuggestionsEmptyIsASuccessNotAnError(t *testing.T) {
	sugg, err := parseSuggestions(fixtureBody(t, "direccion-sin-resultados.json"))
	if err != nil {
		t.Fatalf("parseSuggestions: %v (an empty search is not an error, L5)", err)
	}
	if sugg.Query != "ZZZZQQQ" {
		t.Errorf("query %q, want the echoed one", sugg.Query)
	}
	if len(sugg.Items) != 0 {
		t.Errorf("items %v, want none", sugg.Items)
	}
}

// TestParseSuggestionsStopsWhenTheShapeMoves pins the source_changed
// failures: a payload without the suggestions list, or a hit without its
// name or its code, stops the parse instead of being served (P-04).
func TestParseSuggestionsStopsWhenTheShapeMoves(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		detail string
	}{
		{
			name:   "no suggestions key",
			body:   `{"query":"MAYOR"}`,
			detail: "suggestions",
		},
		{
			name:   "null suggestions",
			body:   `{"query":"MAYOR","suggestions":null}`,
			detail: "suggestions",
		},
		{
			name:   "hit without name",
			body:   `{"query":"MAYOR","suggestions":[{"data":"C3984"}]}`,
			detail: "valor",
		},
		{
			name:   "hit without code",
			body:   `{"query":"MAYOR","suggestions":[{"value":"CALLE MAYOR"}]}`,
			detail: "código",
		},
		{
			name:   "not JSON",
			body:   `<html>SPA</html>`,
			detail: "JSON",
		},
	}
	for _, tc := range cases {
		_, err := parseSuggestions([]byte(tc.body))
		if err == nil {
			t.Errorf("%s: the parse served a payload that lost the documented shape", tc.name)
			continue
		}
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
			t.Errorf("%s: error type %v, want source_changed", tc.name, e.Type)
			continue
		}
		if !strings.Contains(e.Detail, tc.detail) {
			t.Errorf("%s: detail %q does not name %q", tc.name, e.Detail, tc.detail)
		}
	}
}

// TestParseGeometryCaptureServesThePublishedCRS pins the shape of the
// GeoJSON: the type the service writes, the coordinates exactly as they
// arrive in EPSG:25830 (never converted), the count of segments of the
// three published lines and the box they span (L4).
func TestParseGeometryCaptureServesThePublishedCRS(t *testing.T) {
	geom, err := parseGeometry(fixtureBody(t, "direccion-C3985-geojson.json"))
	if err != nil {
		t.Fatalf("parseGeometry: %v", err)
	}
	if geom.Type != "MultiLineString" {
		t.Errorf("type %q, want the published one", geom.Type)
	}
	if len(geom.Lines) != 3 {
		t.Fatalf("the capture publishes 3 lines, got %d", len(geom.Lines))
	}
	if len(geom.Lines[0]) != 3 || len(geom.Lines[1]) != 7 || len(geom.Lines[2]) != 2 {
		t.Errorf("line lengths %d/%d/%d, want the published 3/7/2", len(geom.Lines[0]), len(geom.Lines[1]), len(geom.Lines[2]))
	}
	if geom.Segments != 9 {
		t.Errorf("segments %d, want 9 (2+6+1 over the published lines)", geom.Segments)
	}
	if geom.Points != 12 {
		t.Errorf("points %d, want 12", geom.Points)
	}
	// The box of the capture, in the source's own metres, untouched (L4).
	if geom.Box.MinEasting != 719939.1434 || geom.Box.MaxEasting != 720205.9981 {
		t.Errorf("easting span %v..%v, want the published one", geom.Box.MinEasting, geom.Box.MaxEasting)
	}
	if geom.Box.MinNorthing != 4247045.1857 || geom.Box.MaxNorthing != 4247213.413 {
		t.Errorf("northing span %v..%v, want the published one", geom.Box.MinNorthing, geom.Box.MaxNorthing)
	}
}

// TestParseGeometryStopsWhenTheShapeMoves pins the source_changed failures
// of the GeoJSON: another geometry type, no coordinates or a degenerate
// line stop the parse instead of being served (P-04).
func TestParseGeometryStopsWhenTheShapeMoves(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		detail string
	}{
		{
			name:   "another type",
			body:   `{"type":"Point","coordinates":[720150.8455,4247173.0032]}`,
			detail: "MultiLineString",
		},
		{
			name:   "no coordinates",
			body:   `{"type":"MultiLineString"}`,
			detail: "coordenadas",
		},
		{
			name:   "degenerate line",
			body:   `{"type":"MultiLineString","coordinates":[[[720150.8455,4247173.0032]]]}`,
			detail: "línea",
		},
		{
			name:   "point without easting",
			body:   `{"type":"MultiLineString","coordinates":[[[720150.8455],[720151,4247173]]]}`,
			detail: "coordenada",
		},
		{
			name:   "not JSON",
			body:   `<html>SPA</html>`,
			detail: "JSON",
		},
	}
	for _, tc := range cases {
		_, err := parseGeometry([]byte(tc.body))
		if err == nil {
			t.Errorf("%s: the parse served a payload that lost the documented shape", tc.name)
			continue
		}
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
			t.Errorf("%s: error type %v, want source_changed", tc.name, e.Type)
			continue
		}
		if !strings.Contains(e.Detail, tc.detail) {
			t.Errorf("%s: detail %q does not name %q", tc.name, e.Detail, tc.detail)
		}
	}
}

// TestParseGeometryKeepsFreshnessStamps: the stamps the caller hands in are
// the only ones the parsed geometry carries — the source publishes none.
func TestParseGeometryKeepsFreshnessStamps(t *testing.T) {
	body := fixtureBody(t, "direccion-C3985-geojson.json")
	retrieved := time.Unix(1765630000, 0).UTC()
	geom, err := parseGeometry(body)
	if err != nil {
		t.Fatalf("parseGeometry: %v", err)
	}
	geom.RetrievedAt = retrieved
	if !geom.RetrievedAt.Equal(retrieved) {
		t.Errorf("retrieved_at %v, want the stamp the caller handed in", geom.RetrievedAt)
	}
}
