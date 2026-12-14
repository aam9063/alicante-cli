package app

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/source/equip"
	"github.com/aam9063/alicante-cli/internal/source/guia"
	"github.com/aam9063/alicante-cli/internal/store"
)

// streetSourceFake stands in for the address service of the Guía Urbana:
// it answers with the shape of the committed captures and records what the
// use case asked it, so the tests pin the two requests at most (P-06).
type streetSourceFake struct {
	suggestions guia.Suggestions
	suggestErr  error
	geometry    guia.Geometry
	geometryErr error

	suggestCalls  []string
	geometryCalls []string
}

func (f *streetSourceFake) Fetch(_ context.Context, text string, _ guia.Query) (guia.Suggestions, error) {
	f.suggestCalls = append(f.suggestCalls, text)
	if f.suggestErr != nil {
		return guia.Suggestions{}, f.suggestErr
	}
	return f.suggestions, nil
}

func (f *streetSourceFake) FetchGeometry(_ context.Context, code string, _ guia.Query) (guia.Geometry, error) {
	f.geometryCalls = append(f.geometryCalls, code)
	if f.geometryErr != nil {
		return guia.Geometry{}, f.geometryErr
	}
	return f.geometry, nil
}

// streetSuggestionsOf is the suggestions read of the committed capture
// (`testdata/guia/direccion-mayor.json`), with the fixed clock of the
// tests.
func streetSuggestionsOf() guia.Suggestions {
	return guia.Suggestions{
		Query: "MAYOR",
		Items: []guia.Suggestion{
			{Value: "PASEO MAYOR", Data: "C3984"},
			{Value: "CALLE MAYOR", Data: "C3985"},
			{Value: "CALLE MAYOR-SANTA FAZ", Data: "C3986"},
			{Value: "CALLE MAYOR-VERDEGAS", Data: "C6008"},
			{Value: "CALLE OSA MAYOR", Data: "C2002"},
		},
		RetrievedAt: streetFixedTime,
	}
}

// streetGeometryOf is the geometry read of the committed capture
// (`testdata/guia/direccion-C3985-geojson.json`): a MultiLineString in
// EPSG:25830 without `properties`, with its box in the source's own metres.
func streetCaptureGeometry() guia.Geometry {
	return guia.Geometry{
		Type: "MultiLineString",
		Lines: [][]guia.Point{
			{{Easting: 720150.8455, Northing: 4247173.0032}, {Easting: 720169.2313, Northing: 4247186.4743}, {Easting: 720205.9981, Northing: 4247213.413}},
			{{Easting: 719939.1434, Northing: 4247045.1857}, {Easting: 719982.5791, Northing: 4247069.2385}, {Easting: 720005.358, Northing: 4247082.1886}, {Easting: 720033.0336, Northing: 4247097.9632}, {Easting: 720058.3675, Northing: 4247112.403}, {Easting: 720083.0309, Northing: 4247126.3686}, {Easting: 720089.7702, Northing: 4247130.8521}},
			{{Easting: 720149.5834, Northing: 4247170.5193}, {Easting: 720123.1651, Northing: 4247153.0691}},
		},
		Box: guia.Box{
			MinEasting:  719939.1434,
			MinNorthing: 4247045.1857,
			MaxEasting:  720205.9981,
			MaxNorthing: 4247213.413,
		},
		Points:      12,
		Segments:    9,
		RetrievedAt: streetFixedTime,
	}
}

// streetFixedTime is the fixed clock of the street tests.
var streetFixedTime = time.Date(2026, 12, 13, 12, 0, 0, 0, time.FixedZone("CET", 3600))

// streetIndexFake is the local places index the tests inject, with the
// rows it holds; the real one is the adapter over the store (DIA-02).
type streetIndexFake struct {
	rows []store.FacilityRow
}

func (f *streetIndexFake) Facility(slug string) (store.FacilityRow, bool, error) {
	for _, row := range f.rows {
		if row.Slug == slug {
			return row, true, nil
		}
	}
	return store.FacilityRow{}, false, nil
}

func (f *streetIndexFake) Facilities() ([]store.FacilityRow, error) {
	return f.rows, nil
}

func (f *streetIndexFake) SearchFacilities(query string, limit int) ([]store.FacilityRow, error) {
	return nil, nil
}

// newStreetApp builds the app the street tests use: the fake source and,
// when index is not nil, the fake local places index.
func newStreetApp(t *testing.T, src *streetSourceFake, index PlacesIndex) *App {
	t.Helper()
	opts := []Option{
		WithClock(func() time.Time { return streetFixedTime.Add(5 * time.Minute) }),
		WithStreetSource(src),
	}
	if index != nil {
		opts = append(opts, WithPlacesIndex(index, nil))
	}
	return New("test", opts...)
}

// TestStreetServesTheCandidatesAndTheChosenGeometry: the candidates exactly
// as the service publishes them — official name verbatim and official code
// —, the geometry of the chosen candidate with its box in the source's own
// CRS and the counts of the published shape, and exactly two requests.
func TestStreetServesTheCandidatesAndTheChosenGeometry(t *testing.T) {
	src := &streetSourceFake{suggestions: streetSuggestionsOf(), geometry: streetCaptureGeometry()}
	a := newStreetApp(t, src, &streetIndexFake{})
	res, err := a.Street(context.Background(), StreetQuery{Text: "mayor"})
	if err != nil {
		t.Fatalf("Street: %v", err)
	}
	if len(src.suggestCalls) != 1 || src.suggestCalls[0] != "mayor" {
		t.Errorf("suggestions asked %+v, want one call with the text", src.suggestCalls)
	}
	if len(src.geometryCalls) != 1 || src.geometryCalls[0] != "C3984" {
		t.Errorf("geometry asked %+v, want one call with the chosen code", src.geometryCalls)
	}
	if res.Query != "MAYOR" {
		t.Errorf("query %q, want the echoed one", res.Query)
	}
	if len(res.Candidates) != 5 {
		t.Fatalf("candidates %d, want the 5 of the capture", len(res.Candidates))
	}
	if res.Candidates[0].Name != "PASEO MAYOR" || res.Candidates[0].Code != "C3984" || !res.Candidates[0].Chosen {
		t.Errorf("first candidate %+v, want the published name and code, chosen (the service's own top ranking)", res.Candidates[0])
	}
	if res.Candidates[1].Name != "CALLE MAYOR" || res.Candidates[1].Code != "C3985" || res.Candidates[1].Chosen {
		t.Errorf("second candidate %+v, want the published name and code, not chosen", res.Candidates[1])
	}
	g := res.Geometry
	if g == nil {
		t.Fatal("the answer carries no geometry")
	}
	if g.Name != "PASEO MAYOR" || g.Code != "C3984" {
		t.Errorf("geometry names %q (%s), want the chosen candidate", g.Name, g.Code)
	}
	if g.GeometryType != "MultiLineString" {
		t.Errorf("geometry type %q, want the published one", g.GeometryType)
	}
	if g.CRS != "EPSG:25830" || g.CRSName != "UTM huso 30N" {
		t.Errorf("crs %q (%q), want the published one, never converted", g.CRS, g.CRSName)
	}
	if g.Box != (StreetBox{MinEasting: 719939.1434, MinNorthing: 4247045.1857, MaxEasting: 720205.9981, MaxNorthing: 4247213.413}) {
		t.Errorf("box %+v, want the published one, untouched (L4)", g.Box)
	}
	if g.Lines != 3 || g.Points != 12 || g.Segments != 9 {
		t.Errorf("counts %d/%d/%d, want the published 3/12/9", g.Lines, g.Points, g.Segments)
	}
	if res.Meta.Source != "SRC-GUIA" {
		t.Errorf("meta source %q, want SRC-GUIA", res.Meta.Source)
	}
	if res.Meta.RetrievedAt != "2026-12-13T12:00:00+01:00" {
		t.Errorf("retrieved_at %q, want the stamp of the reads", res.Meta.RetrievedAt)
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 300 {
		t.Errorf("age %+v, want the five minutes of the fixed clock (P-08)", res.Meta.AgeSeconds)
	}
	// The notice carries what the service does not publish (P-05).
	notice := ""
	if res.Meta.Notice != nil {
		notice = *res.Meta.Notice
	}
	for _, want := range []string{
		StreetCatalogNotice,
		StreetUppercaseNotice,
		StreetNoBarrioNotice,
		StreetCRSNotice,
		PlacesEmptyNotice,
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("notice does not carry %q:\n%s", want, notice)
		}
	}
}

// TestStreetEmptySearchIsASuccess: the empty answer of the capture is a
// success with its notice, and the use case asks for no geometry at all
// (L5).
func TestStreetEmptySearchIsASuccess(t *testing.T) {
	src := &streetSourceFake{suggestions: guia.Suggestions{Query: "ZZZZQQQ", Items: nil, RetrievedAt: streetFixedTime}}
	a := newStreetApp(t, src, &streetIndexFake{})
	res, err := a.Street(context.Background(), StreetQuery{Text: "zzzzqqq"})
	if err != nil {
		t.Fatalf("Street: %v (the empty search is a success, L5)", err)
	}
	if len(res.Candidates) != 0 || res.Geometry != nil || len(res.Nearby) != 0 {
		t.Errorf("an empty search answered %+v", res)
	}
	if len(src.geometryCalls) != 0 {
		t.Errorf("the empty search asked for geometry %+v, want no request (L5)", src.geometryCalls)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, StreetEmptyNotice) {
		t.Errorf("notice %v does not say the search found nothing", res.Meta.Notice)
	}
}

// TestStreetServesNearbyFromThePlacesIndex: the nearby facilities come only
// from the local places index (DIA-02), by distance in UTM over the street
// geometry, nearest first, each with its own source and the date its row
// entered the index. Rows without coordinates cannot be placed and are not
// served.
func TestStreetServesNearbyFromThePlacesIndex(t *testing.T) {
	// One facility 300 m from the only segment of the geometry (the
	// perpendicular of the point at its middle), one far away, and one the
	// sheet gave no coordinates for.
	nearLat, nearLon := utm30NInverse(500, 300)
	farLat, farLon := 38.3388381, -0.513913099999968 // the captured equip sheet, kilometres away
	index := &streetIndexFake{rows: []store.FacilityRow{
		{Slug: "museo-de-la-asegurada", Title: "Museo de la Asegurada", Kind: "Museos", Latitude: &farLat, Longitude: &farLon, SourceURL: "https://www.alicante.es/es/equipamientos/museo-de-la-asegurada", RetrievedAt: "2026-12-13T12:00:00+01:00"},
		{Slug: "basilica-de-santa-maria", Title: "Basílica de Santa María", Kind: "Equipamientos culturales", Latitude: &nearLat, Longitude: &nearLon, Address: "Plaza de Santa María, 1", SourceURL: "https://www.alicante.es/es/equipamientos/basilica-de-santa-maria", RetrievedAt: "2026-12-13T12:00:00+01:00"},
		{Slug: "sin-coordenadas", Title: "Ficha sin coordenadas", RetrievedAt: "2026-12-13T12:00:00+01:00"},
	}}
	src := &streetSourceFake{suggestions: streetSuggestionsOf(), geometry: guia.Geometry{
		Type:   "MultiLineString",
		Lines:  [][]guia.Point{{{Easting: 0, Northing: 0}, {Easting: 1000, Northing: 0}}},
		Box:    guia.Box{MinEasting: 0, MinNorthing: 0, MaxEasting: 1000, MaxNorthing: 0},
		Points: 2, Segments: 1,
	}}
	a := newStreetApp(t, src, index)
	res, err := a.Street(context.Background(), StreetQuery{Text: "mayor"})
	if err != nil {
		t.Fatalf("Street: %v", err)
	}
	if len(res.Nearby) != 1 {
		t.Fatalf("nearby %d, want only the facility the index places within the radius", len(res.Nearby))
	}
	near := res.Nearby[0]
	if near.ID != "basilica-de-santa-maria" || near.Name != "Basílica de Santa María" {
		t.Errorf("nearby %+v, want the facility the geometry puts within 500 m", near)
	}
	if near.DistanceM != 300 {
		t.Errorf("distance %d m, want the 300 m of the UTM arithmetic", near.DistanceM)
	}
	if near.FacilityKind == nil || *near.FacilityKind != "Equipamientos culturales" {
		t.Errorf("facility kind %+v, want the published taxonomy leaf", near.FacilityKind)
	}
	if near.Source != equip.SourceID {
		t.Errorf("source %q, want the facility's own source", near.Source)
	}
	if near.IndexedAt == nil || *near.IndexedAt != "2026-12-13T12:00:00+01:00" {
		t.Errorf("indexed_at %v, want the date the index was synced for the row", near.IndexedAt)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, StreetNoRelationNotice) {
		t.Errorf("notice %v does not say where the nearby facilities come from", res.Meta.Notice)
	}
}

// TestStreetNearbySortedNearestFirst: two facilities inside the radius come
// out ordered by distance, nearest first.
func TestStreetNearbySortedNearestFirst(t *testing.T) {
	closeLat, closeLon := utm30NInverse(400, 100)
	fartherLat, fartherLon := utm30NInverse(600, 300)
	index := &streetIndexFake{rows: []store.FacilityRow{
		{Slug: "a", Title: "Más lejos", Kind: "Museos", Latitude: &fartherLat, Longitude: &fartherLon, SourceURL: "u", RetrievedAt: "2026-12-13T12:00:00+01:00"},
		{Slug: "b", Title: "Más cerca", Kind: "Museos", Latitude: &closeLat, Longitude: &closeLon, SourceURL: "u", RetrievedAt: "2026-12-13T12:00:00+01:00"},
	}}
	src := &streetSourceFake{suggestions: streetSuggestionsOf(), geometry: guia.Geometry{
		Type:   "MultiLineString",
		Lines:  [][]guia.Point{{{Easting: 0, Northing: 0}, {Easting: 1000, Northing: 0}}},
		Box:    guia.Box{MinEasting: 0, MinNorthing: 0, MaxEasting: 1000, MaxNorthing: 0},
		Points: 2, Segments: 1,
	}}
	a := newStreetApp(t, src, index)
	res, err := a.Street(context.Background(), StreetQuery{Text: "mayor"})
	if err != nil {
		t.Fatalf("Street: %v", err)
	}
	if len(res.Nearby) != 2 {
		t.Fatalf("nearby %d, want both facilities inside the radius", len(res.Nearby))
	}
	if res.Nearby[0].DistanceM >= res.Nearby[1].DistanceM {
		t.Errorf("nearby %+v, want nearest first", res.Nearby)
	}
}

// TestStreetWithEmptyPlacesIndexSaysSo: with an empty index the answer
// serves no nearby facility and the notice sends the person to `places
// sync` (DIA-03 L3), never an error.
func TestStreetWithEmptyPlacesIndexSaysSo(t *testing.T) {
	src := &streetSourceFake{suggestions: streetSuggestionsOf(), geometry: streetCaptureGeometry()}
	a := newStreetApp(t, src, &streetIndexFake{})
	res, err := a.Street(context.Background(), StreetQuery{Text: "mayor"})
	if err != nil {
		t.Fatalf("Street: %v", err)
	}
	if len(res.Nearby) != 0 {
		t.Errorf("nearby %+v, want none with an empty index", res.Nearby)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, PlacesEmptyNotice) {
		t.Errorf("notice %v does not say the index is empty", res.Meta.Notice)
	}
}

// TestStreetWithNoIndexInjectionStillAnswers: without an injected index the
// use case opens the local store on its own; with the tests' temporary data
// directory the store starts empty and the notice says so, never an error.
func TestStreetWithNoIndexInjectionStillAnswers(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	src := &streetSourceFake{suggestions: streetSuggestionsOf(), geometry: streetCaptureGeometry()}
	a := New("test", WithClock(func() time.Time { return streetFixedTime.Add(5 * time.Minute) }), WithStreetSource(src))
	defer func() { _ = a.Close() }()
	res, err := a.Street(context.Background(), StreetQuery{Text: "mayor"})
	if err != nil {
		t.Fatalf("Street: %v", err)
	}
	if len(res.Nearby) != 0 {
		t.Errorf("nearby %+v, want none with a fresh index", res.Nearby)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "places sync") {
		t.Errorf("notice %v does not send the person to places sync", res.Meta.Notice)
	}
}

// TestStreetLimitCapsTheCandidates: --limit caps the candidate list and the
// chosen candidate stays the service's own first hit.
func TestStreetLimitCapsTheCandidates(t *testing.T) {
	src := &streetSourceFake{suggestions: streetSuggestionsOf(), geometry: streetCaptureGeometry()}
	a := newStreetApp(t, src, &streetIndexFake{})
	res, err := a.Street(context.Background(), StreetQuery{Text: "mayor", Limit: 2})
	if err != nil {
		t.Fatalf("Street: %v", err)
	}
	if len(res.Candidates) != 2 {
		t.Fatalf("candidates %d, want the capped 2", len(res.Candidates))
	}
	if res.Candidates[0].Name != "PASEO MAYOR" || res.Candidates[1].Name != "CALLE MAYOR" {
		t.Errorf("capped candidates %+v, want the first two of the ranking", res.Candidates)
	}
	if res.Geometry == nil || res.Geometry.Code != "C3984" {
		t.Errorf("geometry %+v, want the chosen candidate's", res.Geometry)
	}
}

// TestStreetRefusesWhatItCannotAnswer: a negative limit and an empty text
// are usage errors (§6.3), never a silent search.
func TestStreetRefusesWhatItCannotAnswer(t *testing.T) {
	src := &streetSourceFake{suggestions: streetSuggestionsOf(), geometry: streetCaptureGeometry()}
	a := newStreetApp(t, src, &streetIndexFake{})
	if _, err := a.Street(context.Background(), StreetQuery{Text: "mayor", Limit: -1}); err == nil {
		t.Error("a negative limit was accepted")
	}
	if _, err := a.Street(context.Background(), StreetQuery{Text: "   "}); err == nil {
		t.Error("an empty text was accepted")
	}
}

// TestUTM30NKeepsTheCentralMeridian: on the central meridian of zone 30 the
// easting is the false easting to the femtometre the floating point of the
// series keeps (the terms all vanish with the longitude difference),
// whatever the latitude.
func TestUTM30NKeepsTheCentralMeridian(t *testing.T) {
	for _, lat := range []float64{0, 38.34, 50, 60} {
		e, n := utm30N(lat, -3)
		if d := e - 500000; d < -1e-9 || d > 1e-9 {
			t.Errorf("utm30N(%v, -3) easting %.17f, want the false easting", lat, e)
		}
		if lat == 0 && (n < -1e-9 || n > 1e-9) {
			t.Errorf("utm30N(0, -3) northing %.17f, want 0", n)
		}
	}
}

// TestUTM30NRoundTrips: the inverse answers the forward to the sub-metre
// precision the nearby radius needs, across Alicante and further afield.
func TestUTM30NRoundTrips(t *testing.T) {
	for _, lat := range []float64{38.0, 38.3388381, 38.5, 39.0} {
		for _, lon := range []float64{-1.0, -0.513913099999968, 0.0, 0.5} {
			e, n := utm30N(lat, lon)
			gotLat, gotLon := utm30NInverse(e, n)
			if d := metersBetween(lat, lon, gotLat, gotLon); d > 0.05 {
				t.Errorf("round trip of (%v, %v): %.6f m off (got %.9f, %.9f)", lat, lon, d, gotLat, gotLon)
			}
		}
	}
}

// metersBetween is the planar distance of two geographic positions, in
// metres over the UTM coordinates of the zone (a fine-enough measure for
// the round-trip tolerance of the test).
func metersBetween(lat1, lon1, lat2, lon2 float64) float64 {
	e1, n1 := utm30N(lat1, lon1)
	e2, n2 := utm30N(lat2, lon2)
	dx, dy := e2-e1, n2-n1
	return math.Hypot(dx, dy)
}

// TestUTM30NCaptureBoxCenterIsInAlicante: the center of the capture's box
// must land inside the municipality of Alicante, and the facility the
// committed equip sheet gives (Calle Vicente Chávarri 47, Florida Baja,
// 03007) must project southwest of it — a sign flip, a zone slip or a wrong
// ellipsoid would land far outside these windows.
func TestUTM30NCaptureBoxCenterIsInAlicante(t *testing.T) {
	lat, lon := utm30NInverse((719939.1434+720205.9981)/2, (4247045.1857+4247213.413)/2)
	if lat < 38.30 || lat > 38.40 {
		t.Errorf("latitude %v, want the municipality window 38.30..38.40", lat)
	}
	if lon < -0.55 || lon > -0.40 {
		t.Errorf("longitude %v, want the municipality window -0.55..-0.40", lon)
	}
	e, n := utm30N(38.3388381, -0.513913099999968)
	if !(e < 718000 && n < 4247000) {
		t.Errorf("the captured facility (%.0f, %.0f) must project southwest of the box center (%.0f, %.0f): Florida Baja is southwest of the centre", e, n, 720072.0, 4247129.0)
	}
}

// TestStreetNearbyWithoutADateServesNullAndSaysSo: a row the index holds
// without a readable sync stamp is still a real facility, so it is served
// with indexed_at null — an empty string would break the schema's own
// date-time contract — and the notice counts it (JD-A-002).
func TestStreetNearbyWithoutADateServesNullAndSaysSo(t *testing.T) {
	nearLat, nearLon := utm30NInverse(500, 300)
	index := &streetIndexFake{rows: []store.FacilityRow{
		{Slug: "sin-fecha", Title: "Ficha sin fecha", Kind: "Museos", Latitude: &nearLat, Longitude: &nearLon},
	}}
	src := &streetSourceFake{suggestions: streetSuggestionsOf(), geometry: guia.Geometry{
		Type:   "MultiLineString",
		Lines:  [][]guia.Point{{{Easting: 0, Northing: 0}, {Easting: 1000, Northing: 0}}},
		Box:    guia.Box{MinEasting: 0, MinNorthing: 0, MaxEasting: 1000, MaxNorthing: 0},
		Points: 2, Segments: 1,
	}}
	a := newStreetApp(t, src, index)
	res, err := a.Street(context.Background(), StreetQuery{Text: "mayor"})
	if err != nil {
		t.Fatalf("Street: %v", err)
	}
	if len(res.Nearby) != 1 {
		t.Fatalf("nearby %d, want the row served", len(res.Nearby))
	}
	if res.Nearby[0].IndexedAt != nil {
		t.Errorf("indexed_at = %q, want null when the row carries no readable stamp", *res.Nearby[0].IndexedAt)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no lleva fecha de sincronía") {
		got := ""
		if res.Meta.Notice != nil {
			got = *res.Meta.Notice
		}
		t.Errorf("the notice does not count the row without a date: %q", got)
	}
}
