package store

import (
	"testing"
)

// facilityRow is the stored form of one facility sheet, the way the app
// adapter maps it.
func facilityRow() FacilityRow {
	lat, lon := 38.3388381, -0.513913099999968
	return FacilityRow{
		Slug:        "biblioteca-central-florida-babel",
		Title:       "Biblioteca Central Florida-Babel",
		Kind:        "Bibliotecas",
		Lineage:     "Equipamientos culturales › Bibliotecas",
		Address:     "Calle Vicente Chávarri, 47, 1º, 03007",
		Phones:      "[[TELEFONO_OCULTO]]",
		Email:       "[[CORREO_OCULTO]]",
		Schedule:    "Invierno\nSala adultos:\nDe lunes a viernes, de 9:30 h a 20:00 h",
		Description: "Servicios de lectura en sala, préstamo interbibliotecario y talleres.",
		District:    "Florida Baja, Polígono Babel",
		GuideURL:    "https://guiaurbana.alicante.es?lat=38.3388381&lon=-0.513913099999968&z=8",
		Latitude:    &lat,
		Longitude:   &lon,
		PublishedAt: "2024-07-10T10:53:42+02:00",
		ChangedAt:   "2024-07-10",
		SourceURL:   "https://www.alicante.es/es/equipamientos/biblioteca-central-florida-babel",
		RetrievedAt: "2026-12-13T12:00:00+01:00",
		SHA256:      "abc123",
	}
}

// facilityEqual compares two rows field by field, dereferencing the
// coordinate pointers: two saves of the same sheet hold equal values, and
// no test should depend on pointer identity.
func facilityEqual(a, b FacilityRow) bool {
	aLat, bLat, aLon, bLon := a.Latitude, b.Latitude, a.Longitude, b.Longitude
	a.Latitude, b.Latitude, a.Longitude, b.Longitude = nil, nil, nil, nil
	if a != b {
		return false
	}
	if (aLat == nil) != (bLat == nil) || (aLon == nil) != (bLon == nil) {
		return false
	}
	if aLat != nil && *aLat != *bLat {
		return false
	}
	return aLon == nil || *aLon == *bLon
}

// TestFacilityRoundTrip: the row the sync stores is the row the listing
// and the show read back, columns and coordinates included.
func TestFacilityRoundTrip(t *testing.T) {
	db := openTestDB(t)
	row := facilityRow()
	if err := db.SaveFacility(row); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}
	got, found, err := db.Facility(row.Slug)
	if err != nil || !found {
		t.Fatalf("Facility: found=%v err=%v", found, err)
	}
	if !facilityEqual(got, row) {
		t.Errorf("round trip lost data:\n got %+v\nwant %+v", got, row)
	}
	sha, found, err := db.FacilitySHA256(row.Slug)
	if err != nil || !found || sha != row.SHA256 {
		t.Errorf("FacilitySHA256 = (%q, %v, %v), want the stored hash", sha, found, err)
	}
}

// TestSaveFacilityReplaces: a second save of the same slug updates the
// stored sheet and its search entries, so a re-synced facility is never
// duplicated.
func TestSaveFacilityReplaces(t *testing.T) {
	db := openTestDB(t)
	row := facilityRow()
	if err := db.SaveFacility(row); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}
	row.Description = "Horario de verano actualizado."
	if err := db.SaveFacility(row); err != nil {
		t.Fatalf("second SaveFacility: %v", err)
	}
	rows, err := db.Facilities()
	if err != nil {
		t.Fatalf("Facilities: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("the store holds %d facilities, want one", len(rows))
	}
	if rows[0].Description != "Horario de verano actualizado." {
		t.Errorf("the second save did not replace the first: %q", rows[0].Description)
	}
}

// TestSearchFacilitiesFolds: the FTS index folds accents and case, so
// `bibliotecas` finds the stored lineage of the capture (the same trade-off
// the article index keeps).
func TestSearchFacilitiesFolds(t *testing.T) {
	db := openTestDB(t)
	if err := db.SaveFacility(facilityRow()); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}
	for _, query := range []string{"biblioteca central", "BIBLIOTECAS", "bibliotecàs", "chávarri"} {
		hits, err := db.SearchFacilities(query, 0)
		if err != nil {
			t.Fatalf("SearchFacilities(%q): %v", query, err)
		}
		if len(hits) != 1 || hits[0].Slug != "biblioteca-central-florida-babel" {
			t.Errorf("SearchFacilities(%q) = %v, want the stored facility", query, hits)
		}
	}
	if hits, err := db.SearchFacilities("polideportivo", 0); err != nil || len(hits) != 0 {
		t.Errorf("a query nothing holds answered %v (%v), want nothing", hits, err)
	}
}

// TestFacilitiesOrderAndEmpty: the listing reads every stored facility in
// title order, and an empty index answers an empty list, never an error.
func TestFacilitiesOrderAndEmpty(t *testing.T) {
	db := openTestDB(t)
	rows, err := db.Facilities()
	if err != nil || len(rows) != 0 {
		t.Fatalf("empty index = (%v, %v), want no rows and no error", rows, err)
	}
	first := facilityRow()
	if err := db.SaveFacility(first); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}
	second := facilityRow()
	second.Slug = "biblioteca-cabo"
	second.Title = "Biblioteca El Cabo"
	if err := db.SaveFacility(second); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}
	rows, err = db.Facilities()
	if err != nil {
		t.Fatalf("Facilities: %v", err)
	}
	if len(rows) != 2 || rows[0].Slug != first.Slug || rows[1].Slug != second.Slug {
		t.Errorf("order = %v, want title order with Florida-Babel first", slugsOf(rows))
	}
}

func slugsOf(rows []FacilityRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Slug)
	}
	return out
}

// TestFacilitySHA256UnknownSlug: a slug the index does not hold answers
// found=false, the honest empty of the incremental walk.
func TestFacilitySHA256UnknownSlug(t *testing.T) {
	db := openTestDB(t)
	sha, found, err := db.FacilitySHA256("no-existe")
	if err != nil || found || sha != "" {
		t.Errorf("unknown slug = (%q, %v, %v), want empty and not found", sha, found, err)
	}
}
