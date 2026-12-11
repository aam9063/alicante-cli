package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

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
