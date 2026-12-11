package boe

import (
	"testing"
)

// catalogueOf parses the committed departamentos capture into the catalogue
// the emisor criterion consults.
func catalogueOf(t *testing.T) map[string]string {
	t.Helper()
	catalog, err := parseDepartamentos(departamentosFixture(t))
	if err != nil {
		t.Fatalf("parseDepartamentos: %v", err)
	}
	return catalog
}

// findItem looks one identificador up in the parsed capture.
func findItem(items []rawAnnouncement, id string) *rawAnnouncement {
	for i := range items {
		if items[i].id == id {
			return &items[i]
		}
	}
	return nil
}

// TestMunicipalKeepsOnlyTheAyuntamiento pins the emisor criterion (S5): of
// the 128 items of the capture, exactly one is the Ayuntamiento de
// Alicante's.
func TestMunicipalKeepsOnlyTheAyuntamiento(t *testing.T) {
	parsed, err := parseSumario(rawSumarioFixture(t))
	if err != nil {
		t.Fatalf("parseSumario: %v", err)
	}
	items := municipal(parsed.Items, catalogueOf(t))
	if len(items) != 1 {
		t.Fatalf("got %d announcements, want 1", len(items))
	}
	if items[0].ID != "BOE-A-2026-21368" {
		t.Errorf("id %q, want BOE-A-2026-21368", items[0].ID)
	}
	if items[0].Issuer != "Ayuntamiento de Alicante/Alacant" {
		t.Errorf("issuer %q, want Ayuntamiento de Alicante/Alacant", items[0].Issuer)
	}
}

// TestMunicipalRejectsOtherMunicipalities pins the title anchor: the
// parenthetical «(Alicante/Alacant)» belongs to other municipalities of the
// province (Rafal, BOE-A-2026-21373, same 9525 department). A looser
// substring filter would let it in and this test would fail.
func TestMunicipalRejectsOtherMunicipalities(t *testing.T) {
	parsed, err := parseSumario(rawSumarioFixture(t))
	if err != nil {
		t.Fatalf("parseSumario: %v", err)
	}
	items := municipal(parsed.Items, catalogueOf(t))
	for _, item := range items {
		if item.ID == "BOE-A-2026-21373" {
			t.Errorf("the Ayuntamiento de Rafal announcement entered: %+v", item)
		}
	}
}

// TestMunicipalRejectsOtherDepartments pins the department gate: organisms
// with «Alicante» in the name (Fiscalía Provincial de Alicante, BOE-A-2026-
// 21331, department 4510) never enter, whatever the title says. A criterion
// that matched titles alone would let them in and fail here.
func TestMunicipalRejectsOtherDepartments(t *testing.T) {
	parsed, err := parseSumario(rawSumarioFixture(t))
	if err != nil {
		t.Fatalf("parseSumario: %v", err)
	}
	if findItem(parsed.Items, "BOE-A-2026-21331") == nil {
		t.Fatal("the capture lost the Fiscalía Provincial de Alicante item")
	}
	items := municipal(parsed.Items, catalogueOf(t))
	for _, item := range items {
		if item.ID == "BOE-A-2026-21331" {
			t.Errorf("the Fiscalía announcement of another department entered: %+v", item)
		}
	}
}

// TestMunicipalResolvesDepartmentsThroughTheCatalogue: the catalogue the API
// itself serves is the emisor's source of truth (S5). A department code it
// does not serve never enters, even when the title names the Ayuntamiento.
func TestMunicipalResolvesDepartmentsThroughTheCatalogue(t *testing.T) {
	items := []rawAnnouncement{
		{id: "BOE-A-2026-99998", title: "Resolución de 1 de enero de 2026, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria.", departmentCode: "9999", department: "AYUNTAMIENTO DE ALICANTE", urlHTML: "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-99998"},
		{id: "BOE-A-2026-99999", title: "Resolución de 1 de enero de 2026, del Ayuntamiento de Rafal (Alicante/Alacant).", departmentCode: "9525", department: "ADMINISTRACIÓN LOCAL", urlHTML: "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-99999"},
	}
	if got := municipal(items, catalogueOf(t)); len(got) != 0 {
		t.Fatalf("the uncatalogued department entered: %+v", got)
	}
}

// TestMunicipalMatchesTheCatalogueNameLoosely: the sumario prints the
// department in upper case and the catalogue in mixed case; the comparison
// is case- and accent-insensitive, so «ADMINISTRACIÓN LOCAL»,
// «Administración Local» and «Administracion Local» all resolve to the same
// catalogue entry.
func TestMunicipalMatchesTheCatalogueNameLoosely(t *testing.T) {
	item := []rawAnnouncement{{id: "BOE-A-2026-21368", title: "Resolución de 8 de octubre de 2026, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria.", departmentCode: "9525", department: "ADMINISTRACIÓN LOCAL", urlHTML: "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368"}}
	for _, name := range []string{"Administración Local", "ADMINISTRACIÓN LOCAL", "Administracion Local"} {
		catalog := map[string]string{"9525": name}
		if got := municipal(item, catalog); len(got) != 1 {
			t.Errorf("catalogue name %q did not resolve the department", name)
		}
	}
}

// TestMunicipalWithoutTheDepartmentIsEmpty: the derived day without
// ADMINISTRACIÓN LOCAL answers an empty list, not an error (S5).
func TestMunicipalWithoutTheDepartmentIsEmpty(t *testing.T) {
	parsed, err := parseSumario(withoutLocalDepartment(t, rawSumarioFixture(t)))
	if err != nil {
		t.Fatalf("parseSumario: %v", err)
	}
	items := municipal(parsed.Items, catalogueOf(t))
	if len(items) != 0 {
		t.Fatalf("got %d announcements, want an empty list", len(items))
	}
}

// TestMunicipalKeepsTheSourceOrder: the announcements keep the order the
// API serves them in (P-04: no reordering without evidence).
func TestMunicipalKeepsTheSourceOrder(t *testing.T) {
	items := []rawAnnouncement{
		{id: "BOE-A-2026-10001", title: "Resolución de 1 de enero de 2026, del Ayuntamiento de Alicante/Alacant, primera.", departmentCode: "9525", department: "ADMINISTRACIÓN LOCAL", urlHTML: "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-10001"},
		{id: "BOE-A-2026-10002", title: "Resolución de 2 de enero de 2026, del Ayuntamiento de Alicante/Alacant, segunda.", departmentCode: "9525", department: "ADMINISTRACIÓN LOCAL", urlHTML: "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-10002"},
	}
	got := municipal(items, catalogueOf(t))
	if len(got) != 2 || got[0].ID != "BOE-A-2026-10001" || got[1].ID != "BOE-A-2026-10002" {
		t.Errorf("the order changed: %+v", got)
	}
}
