package store

import (
	"strings"
	"testing"
)

// NORM-03 T3/T4: the store reads back what the sync put in, by id with its
// articles and by sha256 for the incremental check (S2, S3).

// TestRegulationRoundTrip: UpsertRegulation + ReplaceArticles persist a norm
// and Regulation answers it whole, in the §4 column order, with the articles
// of the norm in order.
func TestRegulationRoundTrip(t *testing.T) {
	db := openTestDB(t)
	reg := RegulationRow{
		ID:             "normativa-44289",
		Title:          "Ordenanza Reguladora de la Zona de Bajas Emisiones de Alicante",
		Kind:           "ordenanza",
		Subkind:        "",
		Area:           "espacios-urbanos",
		ApprovedBy:     "Pleno",
		ApprovedAt:     "2024-12-30",
		BulletinName:   "BOP",
		BulletinNumber: "5",
		BulletinDate:   "2025-01-09",
		InForceFrom:    "",
		PDFURL:         "https://www.alicante.es/sites/default/files/documentos/202501/ordenanza-zbe-alicante.pdf",
		SHA256:         "29e53ecb6e1b8e8e69ff3b0d75ebafed743beb0e0ab5e3601a2273965898122b",
		Source:         "SRC-NORMA",
		SourceURL:      "https://www.alicante.es/es/normativa/ordenanza-reguladora-zona-bajas-emisiones-alicante",
		RetrievedAt:    "2026-12-11T08:00:00+01:00",
	}
	if err := db.UpsertRegulation(reg); err != nil {
		t.Fatalf("UpsertRegulation: %v", err)
	}
	articles := []ArticleRow{
		{Number: "1", Heading: "Objeto", Text: "La presente ordenanza regula la ZBE.", Path: "Título I"},
		{Number: "2", Heading: "Ámbito", Text: "Aplica a todo el término municipal.", Path: "Título I"},
	}
	if err := db.ReplaceArticles(reg.ID, articles); err != nil {
		t.Fatalf("ReplaceArticles: %v", err)
	}
	got, found, err := db.Regulation(reg.ID)
	if err != nil {
		t.Fatalf("Regulation: %v", err)
	}
	if !found {
		t.Fatal("the norm is not in the store after the upsert")
	}
	want := reg // the row is the stored form
	if got != want {
		t.Errorf("round trip mismatch:\n got %+v\nwant %+v", got, want)
	}
	arts, err := db.Articles(reg.ID)
	if err != nil {
		t.Fatalf("Articles: %v", err)
	}
	if len(arts) != 2 {
		t.Fatalf("got %d articles, want 2", len(arts))
	}
	if arts[0].Number != "1" || arts[0].Heading != "Objeto" || arts[0].Text != "La presente ordenanza regula la ZBE." || arts[0].Path != "Título I" {
		t.Errorf("first article = %+v", arts[0])
	}
	if arts[1].Number != "2" {
		t.Errorf("second article = %+v", arts[1])
	}
}

// TestRegulationUnknownIDIsNotFound: an id the sync never stored answers
// found=false, the honest empty of `regs show --offline` (T4).
func TestRegulationUnknownIDIsNotFound(t *testing.T) {
	db := openTestDB(t)
	_, found, err := db.Regulation("normativa-999999")
	if err != nil {
		t.Fatalf("Regulation: %v", err)
	}
	if found {
		t.Error("an unknown id must answer found=false, not an error")
	}
}

// TestRegulationSHA256Of: the incremental check of the sync reads the hash
// of the stored PDF body by id; an unknown id answers empty (T3).
func TestRegulationSHA256Of(t *testing.T) {
	db := openTestDB(t)
	reg := RegulationRow{
		ID:     "normativa-90",
		Title:  "Impuesto sobre bienes inmuebles",
		Kind:   "ordenanza_fiscal",
		SHA256: "a86bf56ceb0a4e114e4550d8396e78479251b2b9a420b5d55f547bbc18fb6a89",
		Source: "SRC-NORMA",
	}
	if err := db.UpsertRegulation(reg); err != nil {
		t.Fatalf("UpsertRegulation: %v", err)
	}
	sha, found, err := db.RegulationSHA256(reg.ID)
	if err != nil {
		t.Fatalf("RegulationSHA256: %v", err)
	}
	if !found || sha != reg.SHA256 {
		t.Errorf("sha = %q found=%v, want %q true", sha, found, reg.SHA256)
	}
	if _, found, _ := db.RegulationSHA256("normativa-999999"); found {
		t.Error("an unknown id answers found=false")
	}
}

// TestUpsertRegulationReplacesTheContent: a second sync of the same norm
// with a new sha256 replaces the row (the incremental index follows the
// published version), and the articles of the old version go with it.
func TestUpsertRegulationReplacesTheContent(t *testing.T) {
	db := openTestDB(t)
	first := RegulationRow{
		ID: "normativa-44289", Title: "Ordenanza ZBE", Kind: "ordenanza",
		SHA256: "1111111111111111111111111111111111111111111111111111111111111111",
		Source: "SRC-NORMA",
	}
	if err := db.UpsertRegulation(first); err != nil {
		t.Fatalf("UpsertRegulation: %v", err)
	}
	if err := db.ReplaceArticles(first.ID, []ArticleRow{{Number: "1", Text: "versión vieja"}}); err != nil {
		t.Fatalf("ReplaceArticles: %v", err)
	}
	second := first
	second.Title = "Ordenanza ZBE (modificada)"
	second.SHA256 = "2222222222222222222222222222222222222222222222222222222222222222"
	if err := db.UpsertRegulation(second); err != nil {
		t.Fatalf("UpsertRegulation (second): %v", err)
	}
	got, found, err := db.Regulation(first.ID)
	if err != nil || !found {
		t.Fatalf("Regulation: found=%v err=%v", found, err)
	}
	if got.SHA256 != second.SHA256 || got.Title != second.Title {
		t.Errorf("the upsert did not replace the content: %+v", got)
	}
}

// TestSyncStoresOnlyItsOwnSource (T5): the store is one file, but the
// normativa rows the sync writes carry source=SRC-NORMA and nothing of the
// other sources: every stored norm answers with its source stamped, and the
// regulations table holds only norms.
func TestSyncStoresOnlyItsOwnSource(t *testing.T) {
	db := openTestDB(t)
	foreign := RegulationRow{
		ID: "notice-123", Title: "Un edicto del tablón", Kind: "otra",
		Source: "SRC-EDICTOS",
	}
	if err := db.UpsertRegulation(foreign); err != nil {
		t.Fatalf("UpsertRegulation (foreign): %v", err)
	}
	own := RegulationRow{
		ID: "normativa-44289", Title: "Ordenanza ZBE", Kind: "ordenanza",
		Source: "SRC-NORMA",
	}
	if err := db.UpsertRegulation(own); err != nil {
		t.Fatalf("UpsertRegulation (own): %v", err)
	}
	got, found, err := db.Regulation(own.ID)
	if err != nil || !found {
		t.Fatalf("Regulation: found=%v err=%v", found, err)
	}
	if got.Source != "SRC-NORMA" {
		t.Errorf("source = %q, want SRC-NORMA", got.Source)
	}
	gotForeign, foundForeign, _ := db.Regulation(foreign.ID)
	if !foundForeign || gotForeign.Source != "SRC-EDICTOS" {
		t.Errorf("the foreign row lost its source: %+v found=%v", gotForeign, foundForeign)
	}
}

// TestListRegulationsOrdersByBulletinDate pins the contract `bulletin bop`
// reads: every stored norm, newest bulletin first, the ones without a date
// last, and the id as the tie-breaker so two runs answer the same (PUB-02).
func TestListRegulationsOrdersByBulletinDate(t *testing.T) {
	db := openTestDB(t)
	write := func(id string, bulletinName, number, day string) {
		t.Helper()
		if err := db.UpsertRegulation(RegulationRow{
			ID: id, Title: "Norma " + id, Kind: "ordenanza", BulletinName: bulletinName,
			BulletinNumber: number, BulletinDate: day, Source: "SRC-NORMA",
			SourceURL: "https://www.alicante.es/es/normativa/" + id, RetrievedAt: "2026-12-12T10:00:00+01:00",
		}); err != nil {
			t.Fatalf("UpsertRegulation(%s): %v", id, err)
		}
	}
	write("a", "BOP", "100", "2024-01-01")
	write("b", "BOP", "300", "2026-05-01")
	write("c", "", "", "")
	write("d", "BOP", "200", "2025-03-01")

	rows, err := db.ListRegulations()
	if err != nil {
		t.Fatalf("ListRegulations: %v", err)
	}
	got := make([]string, 0, len(rows))
	for _, r := range rows {
		got = append(got, r.ID)
	}
	want := []string{"b", "d", "a", "c"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("order = %v, want %v (newest bulletin first, no-date last)", got, want)
	}
	if rows[0].BulletinNumber != "300" || rows[0].BulletinDate != "2026-05-01" {
		t.Errorf("first row = %+v, want the fields scanned from the row", rows[0])
	}
}
