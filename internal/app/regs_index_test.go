package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/store"
)

// TestStoreRegsIndexRoundTrip is the seam no fake covers: a norm written into
// the real local database comes back out of it, articles included, and the
// show use case reads it through the same adapter the composition root wires.
func TestStoreRegsIndexRoundTrip(t *testing.T) {
	db, err := openTempStore(t)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	index, writer := NewRegsIndex(db)
	norm := model.Regulation{
		Base: model.Base{
			ID:          "normativa-92",
			Source:      "SRC-NORMA",
			SourceURL:   "https://www.alicante.es/es/normativa/impuesto-actividades-economicas",
			RetrievedAt: time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid()),
		},
		Title: "Impuesto sobre actividades económicas",
		Kind:  model.KindOrdenanzaFiscal,
	}
	number := "3"
	heading := "Sujetos pasivos"
	path := []string{"Título I", "Capítulo II"}
	norm.Articles = []model.Article{{
		Base:         norm.Base,
		RegulationID: norm.ID,
		Number:       number,
		Heading:      &heading,
		Text:         "Son sujetos pasivos las personas físicas o jurídicas que realicen la actividad.",
		Path:         path,
	}}
	if _, err := writer.Put(norm); err != nil {
		t.Fatalf("Save: %v", err)
	}

	a := &App{regsIndex: index, now: func() time.Time { return time.Date(2026, 12, 11, 9, 30, 0, 0, model.Madrid()) }}
	res, err := a.RegsShow(context.Background(), RegsShowQuery{ID: "normativa-92", Article: 3})
	if err != nil {
		t.Fatalf("RegsShow: %v", err)
	}
	if res.Norm.Title != norm.Title {
		t.Errorf("title = %q", res.Norm.Title)
	}
	if res.Article == nil {
		t.Fatal("the article asked is missing")
	}
	if res.Article.Number != "3" || res.Article.Heading == nil || *res.Article.Heading != heading {
		t.Errorf("article = %+v", *res.Article)
	}
	if len(res.Article.Path) != 2 {
		t.Errorf("path = %v, want the two levels of the source", res.Article.Path)
	}
	if _, err := a.RegsShow(context.Background(), RegsShowQuery{ID: "normativa-92", Article: 99}); err == nil {
		t.Error("an article the norm does not carry must be a usage error")
	}
	if _, err := a.RegsShow(context.Background(), RegsShowQuery{ID: "normativa-404"}); err == nil {
		t.Error("a norm that is not indexed must be a typed error")
	}
}

// openTempStore opens a SQLite database in the test's temporary directory, so
// the seam test never touches the person's real index.
func openTempStore(t *testing.T) (*store.DB, error) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "index.db"))
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, nil
}

// TestShowCarriesTheSyncStamp: the retrieved_at the sync wrote into the index
// travels back into the §4 base of the norm; a show answer never invents a
// date of its own (S5, P-04).
func TestShowCarriesTheSyncStamp(t *testing.T) {
	db, err := openTempStore(t)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	index, writer := NewRegsIndex(db)
	stamp := time.Date(2030, 1, 2, 15, 4, 5, 0, model.Madrid())
	norm := model.Regulation{
		Base: model.Base{
			ID:          "normativa-92",
			Source:      "SRC-NORMA",
			SourceURL:   "https://www.alicante.es/es/normativa/x",
			RetrievedAt: stamp,
		},
		Title: "X",
		Kind:  model.KindOrdenanza,
	}
	if _, err := writer.Put(norm); err != nil {
		t.Fatalf("Put: %v", err)
	}
	a := &App{regsIndex: index, now: func() time.Time { return stamp.Add(time.Hour) }}
	res, err := a.RegsShow(context.Background(), RegsShowQuery{ID: "normativa-92"})
	if err != nil {
		t.Fatalf("RegsShow: %v", err)
	}
	if got := res.Norm.RetrievedAt.Format(time.RFC3339); got != stamp.Format(time.RFC3339) {
		t.Errorf("norm retrieved_at = %s, want the stamp the sync wrote (%s)", got, stamp.Format(time.RFC3339))
	}
}

// TestRegsSearchOverTheRealIndex is the seam of NORM-04: two norms with their
// articles go into the real database, and the search finds them with the
// accent folding of the index, honouring the kind and the area filters.
func TestRegsSearchOverTheRealIndex(t *testing.T) {
	db, err := openTempStore(t)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	index, writer := NewRegsIndex(db)
	stamp := time.Date(2026, 12, 11, 9, 0, 0, 0, model.Madrid())
	mk := func(id, title, kind, area, number, text string) model.Regulation {
		base := model.Base{ID: id, Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/" + id, RetrievedAt: stamp}
		norm := model.Regulation{Base: base, Title: title, Kind: model.RegulationKind(kind)}
		if area != "" {
			areaCopy := area
			norm.Area = &areaCopy
		}
		norm.Articles = []model.Article{{Base: base, RegulationID: id, Number: number, Text: text}}
		return norm
	}
	for _, norm := range []model.Regulation{
		mk("normativa-120", "Ordenanza de contaminación acústica", "ordenanza", "medio-ambiente", "23", "Las terrazas no podrán superar los límites de ruido."),
		mk("normativa-121", "Ordenanza fiscal de la tasa de terrazas", "ordenanza_fiscal", "hacienda", "4", "La tasa de terrazas se devenga por la ocupación."),
	} {
		if _, err := writer.Put(norm); err != nil {
			t.Fatalf("Put(%s): %v", norm.ID, err)
		}
	}

	a := &App{regsIndex: index, now: func() time.Time { return stamp.Add(time.Hour) }}
	res, err := a.RegsSearch(context.Background(), RegsSearchQuery{Text: "terrazas"})
	if err != nil {
		t.Fatalf("RegsSearch: %v", err)
	}
	if len(res.Hits) != 2 {
		t.Fatalf("got %d hits, want the two norms that mention terrazas", len(res.Hits))
	}
	if res.Hits[0].Title == "" || res.Hits[0].Fragment == "" {
		t.Errorf("the hit carries no title or fragment: %+v", res.Hits[0])
	}
	filtered, err := a.RegsSearch(context.Background(), RegsSearchQuery{Text: "terrazas", Kind: "ordenanza_fiscal"})
	if err != nil {
		t.Fatalf("RegsSearch kind: %v", err)
	}
	if len(filtered.Hits) != 1 || filtered.Hits[0].RegulationID != "normativa-121" {
		t.Errorf("kind filter kept %+v", filtered.Hits)
	}
	byArea, err := a.RegsSearch(context.Background(), RegsSearchQuery{Text: "terrazas", Area: "medio-ambiente"})
	if err != nil {
		t.Fatalf("RegsSearch area: %v", err)
	}
	if len(byArea.Hits) != 1 || byArea.Hits[0].RegulationID != "normativa-120" {
		t.Errorf("area filter kept %+v", byArea.Hits)
	}
	// The accent folding of the index: the text has no accent in the query
	// and the article carries it.
	accented, err := a.RegsSearch(context.Background(), RegsSearchQuery{Text: "limites"})
	if err != nil {
		t.Fatalf("RegsSearch accented: %v", err)
	}
	if len(accented.Hits) == 0 {
		t.Error("an unaccented query must find the accented text of the article")
	}
}

// TestRegsSearchRefusesFiltersOutsideTheCatalogue: a filter the catalogue does
// not name is a usage error, never an empty answer that blames the index (the
// listing command refuses them the same way).
func TestRegsSearchRefusesFiltersOutsideTheCatalogue(t *testing.T) {
	db, err := openTempStore(t)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	index, _ := NewRegsIndex(db)
	a := &App{regsIndex: index, now: time.Now}
	for _, q := range []RegsSearchQuery{
		{Text: "terrazas", Kind: "noexiste"},
		{Text: "terrazas", Area: "no-existe"},
	} {
		_, err := a.RegsSearch(context.Background(), q)
		var typed *errs.Error
		if !errors.As(err, &typed) || typed.Type != errs.TypeUsage {
			t.Errorf("filter %+v: err = %v, want a usage error", q, err)
		}
	}
}
