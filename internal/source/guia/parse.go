package guia

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"time"
)

// Suggestion is one hit of the service: the official name of the street
// verbatim — the uppercase the callejero writes — and its official code.
type Suggestion struct {
	// Value is the official name, exactly as the service publishes it (P-04).
	Value string `json:"value"`
	// Data is the official street code of the callejero.
	Data string `json:"data"`
}

// Suggestions is the parsed outcome of one suggestions read, with the
// freshness data the response envelope needs (P-08).
type Suggestions struct {
	// Query is the query the service echoes back, in the callejero's own
	// uppercase form.
	Query string
	// Items are the hits, in the order the service publishes them (its own
	// ranking).
	Items []Suggestion
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// Point is one published vertex of the street geometry: the two coordinates
// the service writes, in EPSG:25830, untouched (DIA-03 L4).
type Point struct {
	// Easting is X in EPSG:25830, metres.
	Easting float64
	// Northing is Y in EPSG:25830, metres.
	Northing float64
}

// Box is the bounding box of one geometry, in the source's own CRS.
type Box struct {
	MinEasting  float64
	MinNorthing float64
	MaxEasting  float64
	MaxNorthing float64
}

// Geometry is the parsed outcome of one geometry read, with the freshness
// data the response envelope needs (P-08).
type Geometry struct {
	// Type is the geometry type the service publishes.
	Type string
	// Lines are the published lines, each one a run of vertices in the order
	// the service writes them.
	Lines [][]Point
	// Box spans the geometry, in EPSG:25830 metres.
	Box Box
	// Points is the total count of published vertices.
	Points int
	// Segments is the total count of published segments (vertices minus one
	// per line).
	Segments int
	// RetrievedAt, AgeSeconds, Stale and FromCache are the freshness stamps
	// of internal/httpx.
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// streetCode is the shape of an official street code as the captures publish
// it: alphanumeric, no path characters. The URL path is built from it.
var streetCode = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// The shape of the two payloads (captures
// testdata/guia/direccion-mayor.json, direccion-sin-resultados.json and
// direccion-C3985-geojson.json, read in origin the 2026-12-13): a JSON
// object with the echoed query and a suggestions list, and a GeoJSON
// MultiLineString without `properties`. A payload that stops matching this
// shape stops the parse instead of being guessed into the model (P-04).

// rawSuggestions mirrors the suggestions payload.
type rawSuggestions struct {
	Query       string           `json:"query"`
	Suggestions *[]rawSuggestion `json:"suggestions"`
}

// rawSuggestion mirrors one hit.
type rawSuggestion struct {
	Value string `json:"value"`
	Data  string `json:"data"`
}

// rawGeometry mirrors the GeoJSON payload. `properties` is deliberately not
// read: the service publishes none (DIA-03 L3), and reading a future one
// here would be a guess, not a capture.
type rawGeometry struct {
	Type string `json:"type"`
	// Coordinates stays raw until the type is known: a payload of another
	// type must answer «no es un MultiLineString», not a JSON unmarshal
	// error about the number shape (DIA-03, the shape-moves case).
	Coordinates json.RawMessage `json:"coordinates"`
}

// parseSuggestions parses one suggestions payload. A missing or null
// suggestions list, or a hit without its name or its code, stops with
// source_changed; an empty list is the empty search the service publishes
// (L5), a success with no hits.
func parseSuggestions(body []byte) (Suggestions, error) {
	var raw rawSuggestions
	if err := json.Unmarshal(body, &raw); err != nil {
		return Suggestions{}, changed("la respuesta no es el JSON del servicio de direcciones: " + err.Error())
	}
	if raw.Suggestions == nil {
		return Suggestions{}, changed("la respuesta no lleva la lista suggestions")
	}
	sugg := Suggestions{Query: raw.Query, Items: []Suggestion{}}
	for i, hit := range *raw.Suggestions {
		if hit.Value == "" {
			return Suggestions{}, changed(suggestionDetail(i, "no lleva el valor de la vía"))
		}
		if hit.Data == "" {
			return Suggestions{}, changed(suggestionDetail(i, "no lleva el código de la vía"))
		}
		sugg.Items = append(sugg.Items, Suggestion(hit))
	}
	return sugg, nil
}

// suggestionDetail names the hit that lost the shape.
func suggestionDetail(i int, cause string) string {
	return "la sugerencia " + itoa(i) + " " + cause
}

// itoa is the decimal of a suggestion index, for the messages of the parse.
func itoa(i int) string {
	return strconv.Itoa(i)
}

// parseGeometry parses one GeoJSON payload. A geometry of another type, no
// coordinates, a line that is not a line or a vertex without its two
// coordinates stops with source_changed.
func parseGeometry(body []byte) (Geometry, error) {
	var raw rawGeometry
	if err := json.Unmarshal(body, &raw); err != nil {
		return Geometry{}, changed("la respuesta no es el JSON del servicio de direcciones: " + err.Error())
	}
	if raw.Type != "MultiLineString" {
		return Geometry{}, changed("el GeoJSON no es un MultiLineString: llega " + raw.Type)
	}
	if len(raw.Coordinates) == 0 || string(raw.Coordinates) == "null" {
		return Geometry{}, changed("el GeoJSON no lleva coordenadas")
	}
	var coordinates [][][]float64
	if err := json.Unmarshal(raw.Coordinates, &coordinates); err != nil {
		return Geometry{}, changed("las coordenadas del GeoJSON no son líneas de pares este/norte: " + err.Error())
	}
	if len(coordinates) == 0 {
		return Geometry{}, changed("el GeoJSON lleva la lista de líneas vacía")
	}
	geom := Geometry{Type: raw.Type}
	geom.Box = Box{
		MinEasting:  math.Inf(1),
		MinNorthing: math.Inf(1),
		MaxEasting:  math.Inf(-1),
		MaxNorthing: math.Inf(-1),
	}
	for i, line := range coordinates {
		if len(line) < 2 {
			return Geometry{}, changed("la línea " + strconv.Itoa(i) + " no es una línea: lleva menos de dos vértices")
		}
		points := make([]Point, 0, len(line))
		for j, coord := range line {
			if len(coord) < 2 {
				return Geometry{}, changed("la coordenada " + strconv.Itoa(j) + " de la línea " + strconv.Itoa(i) + " no lleva este y norte")
			}
			x, y := coord[0], coord[1]
			if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
				return Geometry{}, changed("la coordenada " + strconv.Itoa(j) + " de la línea " + strconv.Itoa(i) + " no es un número")
			}
			points = append(points, Point{Easting: x, Northing: y})
			geom.Box.MinEasting = math.Min(geom.Box.MinEasting, x)
			geom.Box.MaxEasting = math.Max(geom.Box.MaxEasting, x)
			geom.Box.MinNorthing = math.Min(geom.Box.MinNorthing, y)
			geom.Box.MaxNorthing = math.Max(geom.Box.MaxNorthing, y)
			geom.Points++
		}
		geom.Segments += len(points) - 1
		geom.Lines = append(geom.Lines, points)
	}
	return geom, nil
}
