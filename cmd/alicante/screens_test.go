package main

// This file pins the screens of the composition root (TUI-01, TUI-02, TUI-04):
// every screen reads through the use cases of internal/app, the fake sources
// are injected with the With*Source options of the package and no test touches
// the network (httpx test mode only allows 127.0.0.1). The tests exercise the
// loader the way the interface does — the key of the index row in, the node
// out — so a screen that loses a fact, invents data or drops the meta note
// fails here.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/agua"
	"github.com/aam9063/alicante-cli/internal/source/aire"
	"github.com/aam9063/alicante-cli/internal/source/bdns"
	"github.com/aam9063/alicante-cli/internal/source/boe"
	"github.com/aam9063/alicante-cli/internal/source/bolsas"
	"github.com/aam9063/alicante-cli/internal/source/cita"
	depweb "github.com/aam9063/alicante-cli/internal/source/dep-web"
	"github.com/aam9063/alicante-cli/internal/source/dogv"
	"github.com/aam9063/alicante-cli/internal/source/eco"
	"github.com/aam9063/alicante-cli/internal/source/edictos"
	"github.com/aam9063/alicante-cli/internal/source/grua"
	"github.com/aam9063/alicante-cli/internal/source/guia"
	"github.com/aam9063/alicante-cli/internal/source/incidencias"
	"github.com/aam9063/alicante-cli/internal/source/movilidad"
	"github.com/aam9063/alicante-cli/internal/source/normativa"
	"github.com/aam9063/alicante-cli/internal/source/oposiciones"
	"github.com/aam9063/alicante-cli/internal/source/perdidos"
	"github.com/aam9063/alicante-cli/internal/source/placsp"
	"github.com/aam9063/alicante-cli/internal/source/playas"
	"github.com/aam9063/alicante-cli/internal/source/pleno"
	"github.com/aam9063/alicante-cli/internal/source/pmva"
	"github.com/aam9063/alicante-cli/internal/source/sede"
	"github.com/aam9063/alicante-cli/internal/source/tramites"
	"github.com/aam9063/alicante-cli/internal/source/transparencia"
	"github.com/aam9063/alicante-cli/internal/source/tributos"
	"github.com/aam9063/alicante-cli/internal/source/web"
	"github.com/aam9063/alicante-cli/internal/source/zbe"
	"github.com/aam9063/alicante-cli/internal/store"
	"github.com/aam9063/alicante-cli/internal/tui"
)

// screenClock is the fixed clock every fake App of this file shares, so the
// freshness meta of the screens is deterministic: 2026-12-13 in Madrid.
func screenClock() time.Time {
	return time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
}

// loadKey calls the loader of the composition root the way the interface
// does, with a bounded context.
func loadKey(t *testing.T, a *app.App, key string) (tui.Node, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return screenLoader(a)(ctx, key)
}

// nodeText is everything a person reads on one screen (the meta note and the
// lines), so a test can assert facts without depending on the line order.
func nodeText(n tui.Node) string {
	return n.Note + "\n" + strings.Join(n.Lines, "\n")
}

// hasLine reports whether the screen carries one line byte for byte.
func hasLine(lines []string, want string) bool {
	for _, line := range lines {
		if line == want {
			return true
		}
	}
	return false
}

// ---------- fakes of the four screens of TUI-04 ----------

// fakeUrban feeds the urban use case and records the queries it receives.
type fakeUrban struct {
	listing  normativa.UrbanListing
	ficha    normativa.Ficha
	listErr  error
	fichaErr error
	listQ    []normativa.UrbanQuery
	fichaQ   []normativa.FichaQuery
}

func (f *fakeUrban) FetchUrbanList(_ context.Context, q normativa.UrbanQuery) (normativa.UrbanListing, error) {
	f.listQ = append(f.listQ, q)
	if f.listErr != nil {
		return normativa.UrbanListing{}, f.listErr
	}
	return f.listing, nil
}

func (f *fakeUrban) FetchFicha(_ context.Context, q normativa.FichaQuery) (normativa.Ficha, error) {
	f.fichaQ = append(f.fichaQ, q)
	if f.fichaErr != nil {
		return normativa.Ficha{}, f.fichaErr
	}
	return f.ficha, nil
}

// fakeBOE feeds the BOE branch and records the day it was asked for.
type fakeBOE struct {
	day   boe.Day
	err   error
	dates []string
}

func (f *fakeBOE) Announcements(_ context.Context, date string, _ boe.Query) (boe.Day, error) {
	f.dates = append(f.dates, date)
	if f.err != nil {
		return boe.Day{}, f.err
	}
	d := f.day
	d.Date = date
	return d, nil
}

// fakeDOGV feeds the DOGV branch and records the day it was asked for.
type fakeDOGV struct {
	day   dogv.Day
	err   error
	dates []string
}

func (f *fakeDOGV) Announcements(_ context.Context, date string, _ dogv.Query) (dogv.Day, error) {
	f.dates = append(f.dates, date)
	if f.err != nil {
		return dogv.Day{}, f.err
	}
	d := f.day
	if !d.NoPublication {
		d.Date = date
	}
	return d, nil
}

// fakeNews feeds the portal news listing and records its queries.
type fakeNews struct {
	feed    web.NewsFeed
	err     error
	queries []web.Query
}

func (f *fakeNews) FetchNews(_ context.Context, q web.Query) (web.NewsFeed, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return web.NewsFeed{}, f.err
	}
	return f.feed, nil
}

// fakeAgenda feeds the portal agenda and records its queries.
type fakeAgenda struct {
	feed    web.AgendaFeed
	err     error
	queries []web.Query
}

func (f *fakeAgenda) FetchAgenda(_ context.Context, q web.Query) (web.AgendaFeed, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return web.AgendaFeed{}, f.err
	}
	return f.feed, nil
}

// fakeRegsIndex is the local index the BOP branch reads (PUB-02) and the
// ordenanza of the ZBE reads (TUI-10): the BOP branch uses Regulations() and
// the ZBE screen uses Regulation() over the stored map.
type fakeRegsIndex struct {
	rows   []store.RegulationRow
	stored map[string]app.RegsStored
	err    error
}

func (f *fakeRegsIndex) Regulation(id string) (app.RegsStored, bool, error) {
	if f.err != nil {
		return app.RegsStored{}, false, f.err
	}
	stored, ok := f.stored[id]
	if !ok {
		return app.RegsStored{}, false, nil
	}
	return stored, true, nil
}

func (f *fakeRegsIndex) SearchArticlesIn(string, string, string, int) ([]store.ArticleHit, error) {
	return nil, nil
}

func (f *fakeRegsIndex) RegulationKindArea(string) (string, string, string, bool, error) {
	return "", "", "", false, nil
}

func (f *fakeRegsIndex) Regulations() ([]store.RegulationRow, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.rows, nil
}

// ---------- fakes of the screens that already existed (TUI-01, TUI-02) ----------

type fakeCita struct {
	areas     cita.AreaList
	gestiones cita.GestionList
	err       error
}

func (f *fakeCita) Areas(context.Context, cita.Query) (cita.AreaList, error) {
	if f.err != nil {
		return cita.AreaList{}, f.err
	}
	return f.areas, nil
}

func (f *fakeCita) Gestiones(context.Context, string, cita.Query) (cita.GestionList, error) {
	if f.err != nil {
		return cita.GestionList{}, f.err
	}
	return f.gestiones, nil
}

func (f *fakeCita) Slots(context.Context, string, string, model.Date, cita.Query) (cita.SlotList, error) {
	return cita.SlotList{}, nil
}

func (f *fakeCita) Booking(context.Context, cita.BookingRequest, cita.ConfirmQuery) (cita.BookingResponse, error) {
	return cita.BookingResponse{}, errors.New("the screens never book")
}

func (f *fakeCita) Show(context.Context, cita.ConsultRequest, cita.Query) (cita.BookingResponse, error) {
	return cita.BookingResponse{}, errors.New("the screens never consult")
}

func (f *fakeCita) Cancellation(context.Context, cita.CancelRequest, cita.ConfirmQuery) (cita.CancelResponse, error) {
	return cita.CancelResponse{}, errors.New("the screens never cancel")
}

type fakeTramites struct {
	catalog tramites.Catalog
	err     error
}

func (f *fakeTramites) Catalog(context.Context, tramites.Query) (tramites.Catalog, error) {
	if f.err != nil {
		return tramites.Catalog{}, f.err
	}
	return f.catalog, nil
}

func (f *fakeTramites) Sheet(context.Context, tramites.Entry, tramites.Query) (tramites.Sheet, error) {
	return tramites.Sheet{}, nil
}

type fakeRegsSource struct {
	listing normativa.Listing
	err     error
}

func (f *fakeRegsSource) FetchList(context.Context, normativa.Query) (normativa.Listing, error) {
	if f.err != nil {
		return normativa.Listing{}, f.err
	}
	return f.listing, nil
}

func (f *fakeRegsSource) FetchDrafts(context.Context, normativa.DraftsQuery) (normativa.DraftsListing, error) {
	return normativa.DraftsListing{}, nil
}

type fakeJobs struct {
	listing oposiciones.Listing
	err     error
}

func (f *fakeJobs) Fetch(context.Context, oposiciones.Query) (oposiciones.Listing, error) {
	if f.err != nil {
		return oposiciones.Listing{}, f.err
	}
	return f.listing, nil
}

func (f *fakeJobs) FetchFicha(context.Context, oposiciones.FichaQuery) (oposiciones.Ficha, error) {
	return oposiciones.Ficha{}, nil
}

type fakeEdictos struct {
	feed edictos.Feed
	err  error
}

func (f *fakeEdictos) Fetch(context.Context, edictos.Query) (edictos.Feed, error) {
	if f.err != nil {
		return edictos.Feed{}, f.err
	}
	return f.feed, nil
}

// ---------- urbanismo ----------

// urbanListingFixture is the contents page capture in miniature: one row of
// each of the three sections of the page, all of them with a slug. The row
// whose id carries no slug is added by
// TestUrbanismoScreenCannotResolveFichaWithoutSlug.
func urbanListingFixture() normativa.UrbanListing {
	ret := time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("CET", 3600))
	return normativa.UrbanListing{
		SourceURL: normativa.UrbanListURL,
		Entries: []normativa.UrbanEntry{
			{
				Section: "Ordenanzas",
				Title:   "Ordenanza reguladora de instalaciones publicitarias.",
				Slug:    "ordenanza-municipal-reguladora-instalaciones-publicitarias",
				URL:     "https://www.alicante.es/es/normativa/ordenanza-municipal-reguladora-instalaciones-publicitarias",
				Note:    "BOP nº 157, de 18 de agosto de 2008.",
			},
			{
				Section: "Instrucciones",
				Title:   "Instrucción 1/2021. Modificación proyectos con licencia",
				Slug:    "instruccion-12021-modificacion-proyectos-licencia",
				URL:     "/es/normativa/instruccion-12021-modificacion-proyectos-licencia",
			},
			{
				Section: "Criterios interpretativos",
				Title:   `Criterio de interpretación sobre "Áreas de normativa anterior"`,
				Slug:    "criterio-interpretacion-referente-areas-normativa-anterior",
				URL:     "/es/normativa/criterio-interpretacion-referente-areas-normativa-anterior",
				Note:    "Expediente URCI2024000001",
			},
		},
		RetrievedAt: ret,
	}
}

// urbanFichaFixture is the ficha of the first row of the listing.
func urbanFichaFixture() normativa.Ficha {
	return normativa.Ficha{
		ID:          "44289",
		Slug:        "ordenanza-municipal-reguladora-instalaciones-publicitarias",
		Title:       "Ordenanza reguladora de instalaciones publicitarias.",
		Type:        "Ordenanzas fiscales",
		Subtype:     "Impuestos",
		Areas:       []normativa.FichaArea{{Slug: "espacios-urbanos", Name: "Espacios urbanos"}, {Slug: "urbanismo", Name: "Urbanismo"}},
		Services:    []normativa.FichaService{{URL: "https://www.alicante.es/es/servicio/urbanismo", Name: "Servicio de Urbanismo"}},
		LastUpdate:  model.NewDate(2026, 12, 14),
		PDFs:        []normativa.FichaPDF{{URL: "https://www.alicante.es/sites/default/files/documentos/ordenanza.pdf", Label: "Texto de la norma", Length: 1024}},
		Description: "Expediente URCI2024000001",
		SourceURL:   "https://www.alicante.es/es/normativa/ordenanza-municipal-reguladora-instalaciones-publicitarias",
		RetrievedAt: time.Date(2026, 12, 11, 8, 5, 0, 0, time.FixedZone("CET", 3600)),
	}
}

// TestUrbanismoScreenListsNormsAndOpensFicha: the row `urbanismo` lists the
// four facts of the CLI listing (title, group and type, annotation, ficha)
// with the meta note and the P-05 notice, and each norm with a slug opens
// its ficha with the fields the CLI show renders.
func TestUrbanismoScreenListsNormsAndOpensFicha(t *testing.T) {
	fake := &fakeUrban{listing: urbanListingFixture(), ficha: urbanFichaFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithUrbanSource(fake))

	node, err := loadKey(t, a, "urbanismo")
	if err != nil {
		t.Fatalf("loading urbanismo: %v", err)
	}
	if node.Title != "Urbanismo · normas" {
		t.Errorf("title = %q, want %q", node.Title, "Urbanismo · normas")
	}
	if !strings.Contains(node.Note, "fuente: SRC-URB") || !strings.Contains(node.Note, "leído: 2026-12-11T08:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant of the meta", node.Note)
	}
	if len(fake.listQ) != 1 {
		t.Errorf("urban queries = %+v, want one fetch of the contents page", fake.listQ)
	}
	if len(node.Items) != 3 {
		t.Fatalf("items = %d, want the three norms of the listing", len(node.Items))
	}
	if node.Items[0].Label != "Ordenanza reguladora de instalaciones publicitarias." {
		t.Errorf("first item label = %q, want the title of the norm", node.Items[0].Label)
	}
	if node.Items[0].Hint != "grupo Ordenanzas · tipo ordenanza" {
		t.Errorf("first item hint = %q, want the group and type of the CLI listing", node.Items[0].Hint)
	}
	if node.Items[1].Hint != "grupo Instrucciones · tipo instrucción" {
		t.Errorf("second item hint = %q, want the group and type of the CLI listing", node.Items[1].Hint)
	}
	if node.Items[2].Hint != "grupo Criterios interpretativos · tipo criterio urbanístico" {
		t.Errorf("third item hint = %q, want the group and type of the CLI listing", node.Items[2].Hint)
	}
	if node.Items[0].Next == nil || node.Items[1].Next == nil || node.Items[2].Next == nil {
		t.Fatal("a norm of the listing has no ficha screen")
	}
	if !strings.Contains(nodeText(node), "La referencia de publicación (BOP) no sale del listado ni de la ficha urbanística") {
		t.Errorf("the screen lost the P-05 notice: %q", nodeText(node))
	}

	ctx := context.Background()
	ficha, err := node.Items[0].Next(ctx)
	if err != nil {
		t.Fatalf("opening the ficha: %v", err)
	}
	if len(fake.fichaQ) != 1 || fake.fichaQ[0].Slug != "ordenanza-municipal-reguladora-instalaciones-publicitarias" {
		t.Errorf("ficha queries = %+v, want the slug the id carries", fake.fichaQ)
	}
	if ficha.Title != "Ordenanza reguladora de instalaciones publicitarias." {
		t.Errorf("ficha title = %q, want the title of the norm", ficha.Title)
	}
	if !strings.Contains(ficha.Note, "fuente: SRC-URB") || !strings.Contains(ficha.Note, "leído: 2026-12-11T08:05:00+01:00") {
		t.Errorf("ficha note = %q, want the source and the retrieval instant of the ficha meta", ficha.Note)
	}
	for _, want := range []string{
		"BOP nº 157, de 18 de agosto de 2008.",
		"ordenanza fiscal · impuesto · área espacios-urbanos",
		"Referencia de publicación sin verificar: la versión oficial es la del boletín.",
		"Clasificación: Espacios urbanos y Urbanismo",
		"Servicio: Servicio de Urbanismo",
		"Descripción: Expediente URCI2024000001",
		"Última actualización: 14 de diciembre de 2026",
		"https://www.alicante.es/sites/default/files/documentos/ordenanza.pdf",
	} {
		if !hasLine(ficha.Lines, want) {
			t.Errorf("the ficha lost the line %q:\n%q", want, ficha.Lines)
		}
	}
	if !strings.Contains(nodeText(ficha), "La referencia de publicación (BOP) no sale del listado ni de la ficha urbanística") {
		t.Errorf("the ficha lost the P-05 notice: %q", nodeText(ficha))
	}
}

// TestUrbanismoScreenCapsTheListAtListLimit: the screen asks for the listing
// with the shared limit, so one key press never walks the whole source.
func TestUrbanismoScreenCapsTheListAtListLimit(t *testing.T) {
	listing := urbanListingFixture()
	listing.Entries = nil
	for i := 0; i < listLimit+5; i++ {
		listing.Entries = append(listing.Entries, normativa.UrbanEntry{
			Section: "Ordenanzas",
			Title:   fmt.Sprintf("Ordenanza %d", i),
			Slug:    fmt.Sprintf("ordenanza-%d", i),
			URL:     fmt.Sprintf("https://www.alicante.es/es/normativa/ordenanza-%d", i),
		})
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithUrbanSource(&fakeUrban{listing: listing}))
	node, err := loadKey(t, a, "urbanismo")
	if err != nil {
		t.Fatalf("loading urbanismo: %v", err)
	}
	if len(node.Items) != listLimit {
		t.Errorf("items = %d, want the listing capped at %d", len(node.Items), listLimit)
	}
}

// TestUrbanismoScreenEmptyState: an empty listing says so honestly and keeps
// the P-05 notice.
func TestUrbanismoScreenEmptyState(t *testing.T) {
	listing := urbanListingFixture()
	listing.Entries = nil
	fake := &fakeUrban{listing: listing}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithUrbanSource(fake))
	node, err := loadKey(t, a, "urbanismo")
	if err != nil {
		t.Fatalf("loading urbanismo: %v", err)
	}
	if len(node.Items) != 0 {
		t.Fatalf("items = %d, want the empty listing", len(node.Items))
	}
	if !hasLine(node.Lines, "la fuente no devolvió normas urbanísticas") {
		t.Errorf("empty listing lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(nodeText(node), "La referencia de publicación (BOP)") {
		t.Errorf("the empty screen lost the P-05 notice: %q", nodeText(node))
	}
}

// TestUrbanismoScreenCannotResolveFichaWithoutSlug: a row whose id carries an
// empty urban slug (Slug "" maps to id "urban-", which keeps the prefix) has
// no ficha to open, so it stays a leaf instead of inventing one.
func TestUrbanismoScreenCannotResolveFichaWithoutSlug(t *testing.T) {
	listing := urbanListingFixture()
	listing.Entries = append(listing.Entries, normativa.UrbanEntry{
		Section: "Ordenanzas",
		Title:   "Fila sin ficha enlazada",
		Slug:    "",
		URL:     "https://www.alicante.es/es/normativa",
	})
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithUrbanSource(&fakeUrban{listing: listing}))
	node, err := loadKey(t, a, "urbanismo")
	if err != nil {
		t.Fatalf("loading urbanismo: %v", err)
	}
	if len(node.Items) != 4 {
		t.Fatalf("items = %d, want the three norms plus the row without slug", len(node.Items))
	}
	leaf := node.Items[3]
	if leaf.Label != "Fila sin ficha enlazada" {
		t.Errorf("leaf label = %q, want the title of the row without slug", leaf.Label)
	}
	if leaf.Next != nil {
		t.Errorf("the row without slug opened a ficha, want it to stay a leaf")
	}
}

// TestUrbanismoScreenPropagatesErrors: a failing listing and a failing ficha
// answer with the error of the use case, never an invented norm.
func TestUrbanismoScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("urban boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithUrbanSource(&fakeUrban{listErr: boom}))
	node, err := loadKey(t, a, "urbanismo")
	if !errors.Is(err, boom) {
		t.Fatalf("listing error = %v, want %v", err, boom)
	}
	if node.Title != "Urbanismo" {
		t.Errorf("listing error title = %q, want %q", node.Title, "Urbanismo")
	}

	fake := &fakeUrban{listing: urbanListingFixture(), fichaErr: boom}
	a = app.New("0.1-test", app.WithClock(screenClock), app.WithUrbanSource(fake))
	node, err = loadKey(t, a, "urbanismo")
	if err != nil {
		t.Fatalf("loading urbanismo: %v", err)
	}
	ficha, err := node.Items[0].Next(context.Background())
	if !errors.Is(err, boom) {
		t.Fatalf("ficha error = %v, want %v", err, boom)
	}
	if ficha.Title != "ordenanza-municipal-reguladora-instalaciones-publicitarias" {
		t.Errorf("ficha error title = %q, want the slug that was asked for", ficha.Title)
	}
}

// ---------- boletin ----------

// TestBoletinScreenCoversTheThreeBulletins: the row `boletin` offers the
// three bulletins the use cases and the CLI support, each with the entries
// of the day the use case defaults to, its meta note and its notice.
func TestBoletinScreenCoversTheThreeBulletins(t *testing.T) {
	boeFake := &fakeBOE{day: boe.Day{
		Number: "255",
		Items: []boe.Announcement{
			{ID: "BOE-A-2026-21368", Title: "Ordenanza municipal de convivencia", Section: "Administración Local", Epigraph: "Disposiciones generales", Issuer: "Ayuntamiento de Alicante/Alacant", URL: "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368"},
		},
		RetrievedAt: time.Date(2026, 12, 13, 8, 0, 0, 0, time.FixedZone("CET", 3600)),
	}}
	dogvFake := &fakeDOGV{day: dogv.Day{NoPublication: true, RetrievedAt: time.Date(2026, 12, 13, 8, 0, 0, 0, time.FixedZone("CET", 3600))}}
	index := &fakeRegsIndex{rows: []store.RegulationRow{
		{ID: "normativa-1", Title: "Impuesto sobre bienes inmuebles", Kind: "ordenanza_fiscal", BulletinName: "BOP", BulletinNumber: "227", BulletinDate: "2026-11-27", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/ibi", RetrievedAt: "2026-12-12T10:00:00+01:00"},
		{ID: "normativa-2", Title: "Sin referencia de boletín", Kind: "ordenanza", BulletinName: "BOP", BulletinDate: "2026-10-01", Source: "SRC-NORMA", SourceURL: "https://www.alicante.es/es/normativa/x", RetrievedAt: "2026-12-12T10:00:00+01:00"},
	}}
	a := app.New("0.1-test",
		app.WithClock(screenClock),
		app.WithBOESource(boeFake),
		app.WithDOGVSource(dogvFake),
		app.WithRegsIndex(index, nil),
	)

	menu, err := loadKey(t, a, "boletin")
	if err != nil {
		t.Fatalf("loading boletin: %v", err)
	}
	if menu.Title != "Boletín · anuncios del Ayuntamiento" {
		t.Errorf("title = %q, want the menu of the bulletins", menu.Title)
	}
	if len(menu.Items) != 3 {
		t.Fatalf("items = %d, want the three bulletins (BOE, DOGV, BOP)", len(menu.Items))
	}
	labels := []string{"BOE", "DOGV", "BOP"}
	hints := []string{"API de datos abiertos del BOE", "API del DOGV (dogv.gva.es)", "referencias al BOP publicadas por el Ayuntamiento"}
	for i, label := range labels {
		if menu.Items[i].Label != label {
			t.Errorf("item %d label = %q, want %q", i, menu.Items[i].Label, label)
		}
		if menu.Items[i].Hint != hints[i] {
			t.Errorf("item %d hint = %q, want %q", i, menu.Items[i].Hint, hints[i])
		}
		if menu.Items[i].Next == nil {
			t.Errorf("item %d (%s) has no entries screen", i, label)
		}
	}

	ctx := context.Background()

	// BOE: the entries of today (2026-12-13 in Madrid).
	boeNode, err := menu.Items[0].Next(ctx)
	if err != nil {
		t.Fatalf("opening BOE: %v", err)
	}
	if len(boeFake.dates) != 1 || boeFake.dates[0] != "20261213" {
		t.Errorf("BOE days asked = %v, want the day the use case defaults to (20261213)", boeFake.dates)
	}
	if boeNode.Title != "BOE · 1 anuncio del Ayuntamiento" {
		t.Errorf("BOE title = %q, want the CLI header with the count", boeNode.Title)
	}
	if !strings.Contains(boeNode.Note, "fuente: EXT-BOE") || !strings.Contains(boeNode.Note, "leído: 2026-12-13T08:00:00+01:00") {
		t.Errorf("BOE note = %q, want the source and the retrieval instant", boeNode.Note)
	}
	for _, want := range []string{
		"1  Ordenanza municipal de convivencia",
		"Boletín del 2026-12-13 (nº 255) · Administración Local · Disposiciones generales",
		"https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368",
	} {
		if !hasLine(boeNode.Lines, want) {
			t.Errorf("BOE screen lost %q:\n%q", want, boeNode.Lines)
		}
	}
	if !strings.Contains(nodeText(boeNode), "Se consultó el sumario del BOE del 2026-12-13.") {
		t.Errorf("BOE screen lost the range notice: %q", nodeText(boeNode))
	}

	// DOGV: a day without publication is an honest empty state plus the
	// notice that explains there was no number.
	dogvNode, err := menu.Items[1].Next(ctx)
	if err != nil {
		t.Fatalf("opening DOGV: %v", err)
	}
	if len(dogvFake.dates) != 1 || dogvFake.dates[0] != "2026-12-13" {
		t.Errorf("DOGV days asked = %v, want 2026-12-13", dogvFake.dates)
	}
	if dogvNode.Title != "DOGV · 0 anuncios del Ayuntamiento" {
		t.Errorf("DOGV title = %q, want the CLI header with the count", dogvNode.Title)
	}
	if !hasLine(dogvNode.Lines, "Sin anuncios del Ayuntamiento en los números consultados.") {
		t.Errorf("DOGV empty screen lost the honest sentence:\n%q", dogvNode.Lines)
	}
	if !strings.Contains(nodeText(dogvNode), "El DOGV no publicó número en 1 de esos días") {
		t.Errorf("DOGV screen lost the no-publication notice: %q", nodeText(dogvNode))
	}

	// BOP: the references the Ayuntamiento publishes; a norm without number
	// or date stays out (S6), and the notice says what this row is.
	bopNode, err := menu.Items[2].Next(ctx)
	if err != nil {
		t.Fatalf("opening BOP: %v", err)
	}
	if bopNode.Title != "BOP · 1 anuncio del Ayuntamiento" {
		t.Errorf("BOP title = %q, want the CLI header with the count", bopNode.Title)
	}
	for _, want := range []string{
		"1  Impuesto sobre bienes inmuebles",
		"Boletín del 2026-11-27 (nº 227) · ordenanza_fiscal",
		"https://www.alicante.es/es/normativa/ibi",
	} {
		if !hasLine(bopNode.Lines, want) {
			t.Errorf("BOP screen lost %q:\n%q", want, bopNode.Lines)
		}
	}
	if strings.Contains(nodeText(bopNode), "Sin referencia de boletín") {
		t.Error("the BOP screen listed a norm without number, which the use case leaves out")
	}
	if !strings.Contains(nodeText(bopNode), "no se lista en origen") {
		t.Errorf("BOP screen lost the honest notice: %q", nodeText(bopNode))
	}
}

// TestBoletinScreenPropagatesErrors: a failing branch answers with the error
// of its use case and the name of the bulletin, never empty entries.
func TestBoletinScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("bulletin boom")
	cases := []struct {
		name  string
		opts  []app.Option
		index int
		title string
	}{
		{
			name:  "BOE",
			opts:  []app.Option{app.WithBOESource(&fakeBOE{err: boom}), app.WithDOGVSource(&fakeDOGV{}), app.WithRegsIndex(&fakeRegsIndex{}, nil)},
			index: 0,
			title: "BOE",
		},
		{
			name:  "DOGV",
			opts:  []app.Option{app.WithBOESource(&fakeBOE{}), app.WithDOGVSource(&fakeDOGV{err: boom}), app.WithRegsIndex(&fakeRegsIndex{}, nil)},
			index: 1,
			title: "DOGV",
		},
		{
			name:  "BOP",
			opts:  []app.Option{app.WithBOESource(&fakeBOE{}), app.WithDOGVSource(&fakeDOGV{}), app.WithRegsIndex(&fakeRegsIndex{err: boom}, nil)},
			index: 2,
			title: "BOP",
		},
	}
	for _, tc := range cases {
		a := app.New("0.1-test", append([]app.Option{app.WithClock(screenClock)}, tc.opts...)...)
		menu, err := loadKey(t, a, "boletin")
		if err != nil {
			t.Fatalf("%s: loading boletin: %v", tc.name, err)
		}
		node, err := menu.Items[tc.index].Next(context.Background())
		if !errors.Is(err, boom) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, boom)
		}
		if node.Title != tc.title {
			t.Errorf("%s: error title = %q, want %q", tc.name, node.Title, tc.title)
		}
	}
}

// ---------- noticias ----------

// TestNoticiasScreenListsTheNewsOfThePortal: the row `noticias` renders the
// facts of the CLI news listing (title, publication day, entradilla, link),
// the meta note and the depth notice of the walk.
func TestNoticiasScreenListsTheNewsOfThePortal(t *testing.T) {
	published := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	summary := "Con juegos infantiles y zona de sombra."
	fake := &fakeNews{feed: web.NewsFeed{
		Items: []model.NewsItem{
			{
				Base:        model.Base{ID: "news-1", Source: web.SourceID, SourceURL: web.NewsURL, RetrievedAt: published},
				Title:       "Alicante abre el nuevo parque",
				Summary:     &summary,
				PublishedAt: &published,
				URL:         "https://www.alicante.es/es/noticias/parque",
			},
			{
				Base:  model.Base{ID: "news-2", Source: web.SourceID, SourceURL: web.NewsURL, RetrievedAt: published},
				Title: "Sin fecha de publicación todavía",
				URL:   "https://www.alicante.es/es/noticias/sin-fecha",
			},
		},
		PagesRead:   2,
		PagesTotal:  118,
		RetrievedAt: time.Date(2026, 12, 13, 8, 0, 0, 0, time.FixedZone("CET", 3600)),
	}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithNewsSource(fake))

	node, err := loadKey(t, a, "noticias")
	if err != nil {
		t.Fatalf("loading noticias: %v", err)
	}
	if node.Title != "Noticias del Ayuntamiento" {
		t.Errorf("title = %q, want %q", node.Title, "Noticias del Ayuntamiento")
	}
	if !strings.Contains(node.Note, "fuente: SRC-NEWS") || !strings.Contains(node.Note, "leído: 2026-12-13T08:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.queries) != 1 || fake.queries[0].Pages != 2 {
		t.Errorf("news queries = %+v, want one query for the %d items (2 pages)", fake.queries, listLimit)
	}
	for _, want := range []string{
		"Alicante abre el nuevo parque",
		"Publicada el 10 de diciembre de 2026",
		"Con juegos infantiles y zona de sombra.",
		"https://www.alicante.es/es/noticias/parque",
		"Sin fecha de publicación todavía",
		"Sin fecha de publicación",
		"https://www.alicante.es/es/noticias/sin-fecha",
	} {
		if !hasLine(node.Lines, want) && !strings.Contains(nodeText(node), want) {
			t.Errorf("the screen lost %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "Se leyeron 2 de 118 páginas de la lista de noticias") {
		t.Errorf("the screen lost the depth notice: %q", nodeText(node))
	}
}

// TestNoticiasScreenEmptyState: a listing with no rows says so and invents
// nothing.
func TestNoticiasScreenEmptyState(t *testing.T) {
	fake := &fakeNews{feed: web.NewsFeed{PagesRead: 1, PagesTotal: 1, RetrievedAt: time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithNewsSource(fake))
	node, err := loadKey(t, a, "noticias")
	if err != nil {
		t.Fatalf("loading noticias: %v", err)
	}
	if !hasLine(node.Lines, "la fuente no devolvió noticias") {
		t.Errorf("empty state lines = %q, want the honest sentence", node.Lines)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want none", len(node.Items))
	}
}

// TestNoticiasScreenPropagatesErrors: a failing source answers with its error.
func TestNoticiasScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("news boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithNewsSource(&fakeNews{err: boom}))
	node, err := loadKey(t, a, "noticias")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Noticias" {
		t.Errorf("error title = %q, want %q", node.Title, "Noticias")
	}
}

// ---------- agenda ----------

// TestAgendaScreenListsTheEvents: the row `agenda` renders the facts of the
// CLI agenda (title, dates and hours, category, description, link) and the
// meta note.
func TestAgendaScreenListsTheEvents(t *testing.T) {
	starts := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	ends := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	startTime := "10:00 h"
	endTime := "21:30 h"
	category := "Cultura"
	description := "Auditorio municipal."
	fake := &fakeAgenda{feed: web.AgendaFeed{
		Events: []model.Event{
			{
				Base:        model.Base{ID: "event-1", Source: web.SourceID, SourceURL: web.AgendaURL, RetrievedAt: starts},
				Title:       "Concierto de Navidad",
				Category:    &category,
				StartsAt:    &starts,
				EndsAt:      &ends,
				StartTime:   &startTime,
				EndTime:     &endTime,
				Description: &description,
				URL:         "https://www.alicante.es/es/agenda/concierto",
			},
			{
				Base:  model.Base{ID: "event-2", Source: web.SourceID, SourceURL: web.AgendaURL, RetrievedAt: starts},
				Title: "Actividad sin fecha publicada",
				URL:   "https://www.alicante.es/es/agenda/sin-fecha",
			},
		},
		RetrievedAt: time.Date(2026, 12, 13, 8, 0, 0, 0, time.FixedZone("CET", 3600)),
	}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAgendaSource(fake))

	node, err := loadKey(t, a, "agenda")
	if err != nil {
		t.Fatalf("loading agenda: %v", err)
	}
	if node.Title != "Agenda del Ayuntamiento" {
		t.Errorf("title = %q, want %q", node.Title, "Agenda del Ayuntamiento")
	}
	if !strings.Contains(node.Note, "fuente: SRC-NEWS") || !strings.Contains(node.Note, "leído: 2026-12-13T08:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.queries) != 1 {
		t.Errorf("agenda queries = %d, want one polite fetch", len(fake.queries))
	}
	for _, want := range []string{
		"Concierto de Navidad",
		"20 de diciembre de 2026 – 21 de diciembre de 2026 · 10:00 h 21:30 h",
		"Cultura",
		"Auditorio municipal.",
		"https://www.alicante.es/es/agenda/concierto",
		"Actividad sin fecha publicada",
		"https://www.alicante.es/es/agenda/sin-fecha",
	} {
		if !hasLine(node.Lines, want) && !strings.Contains(nodeText(node), want) {
			t.Errorf("the screen lost %q:\n%q", want, node.Lines)
		}
	}
}

// TestAgendaScreenEmptyState: an empty agenda says so.
func TestAgendaScreenEmptyState(t *testing.T) {
	fake := &fakeAgenda{feed: web.AgendaFeed{RetrievedAt: time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAgendaSource(fake))
	node, err := loadKey(t, a, "agenda")
	if err != nil {
		t.Fatalf("loading agenda: %v", err)
	}
	if !hasLine(node.Lines, "la fuente no devolvió eventos") {
		t.Errorf("empty state lines = %q, want the honest sentence", node.Lines)
	}
}

// TestAgendaScreenPropagatesErrors: a failing agenda answers with its error.
func TestAgendaScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("agenda boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAgendaSource(&fakeAgenda{err: boom}))
	node, err := loadKey(t, a, "agenda")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Agenda" {
		t.Errorf("error title = %q, want %q", node.Title, "Agenda")
	}
}

// ---------- bolsas ----------

// fakePools feeds the bolsas use case and records the listing and ficha
// queries it receives.
type fakePools struct {
	listing  bolsas.Listing
	ficha    bolsas.Ficha
	listErr  error
	fichaErr error
	listQ    []bolsas.Query
	fichaQ   []bolsas.FichaQuery
}

func (f *fakePools) Fetch(_ context.Context, q bolsas.Query) (bolsas.Listing, error) {
	f.listQ = append(f.listQ, q)
	if f.listErr != nil {
		return bolsas.Listing{}, f.listErr
	}
	return f.listing, nil
}

func (f *fakePools) FetchFicha(_ context.Context, q bolsas.FichaQuery) (bolsas.Ficha, error) {
	f.fichaQ = append(f.fichaQ, q)
	if f.fichaErr != nil {
		return bolsas.Ficha{}, f.fichaErr
	}
	return f.ficha, nil
}

// poolsListingFixture is the bolsas listing capture in miniature: one card
// with its identity triple. Its status is the card one on purpose, so the
// test sees that the state of the screen comes from the ficha the use case
// merges over the card (OPO-03).
func poolsListingFixture() bolsas.Listing {
	ret := time.Date(2026, 12, 10, 9, 12, 3, 0, time.FixedZone("CET", 3600))
	group := "A2"
	shift := model.ShiftLibre
	access := model.AccessOposicion
	nconv := "501"
	idconv := "1"
	return bolsas.Listing{
		Cards: []model.JobCall{{
			Base:   model.Base{ID: "2026/501/1", Source: bolsas.SourceID, RetrievedAt: ret},
			Year:   2026,
			NConv:  &nconv,
			IDConv: &idconv,
			Title:  "Técnico de Gestión Cultural",
			Group:  &group,
			Shift:  &shift,
			Access: &access,
			Status: model.JobCallStatePublicacionBases,
		}},
		RetrievedAt: ret,
	}
}

// poolsFichaFixture is the ficha of the one card of the listing: the state
// of its «Fase actual» heading and the documents it publishes.
func poolsFichaFixture() bolsas.Ficha {
	base := "https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=g&numero=5&idioma=es"
	return bolsas.Ficha{
		Status: model.JobCallStateFinPlazoInstancias,
		Documents: []model.DocumentRef{
			{Title: "RECTIFICACION 9-02-2021 BASES NORMAS BOLSAS EMPLEO TEMPORAL", URL: &base},
		},
		RetrievedAt: time.Date(2026, 12, 10, 9, 12, 4, 0, time.FixedZone("CET", 3600)),
	}
}

// TestBolsasScreenListsPoolsWithStateAndDocuments: the row `bolsas` renders
// the facts of the CLI pools listing — the header with the count, each bolsa
// with its identity, group, shift, access, the state of its ficha, its ficha
// link and its documents — with the meta note. The bolsa is a leaf: the use
// case already merges the ficha into the item and there is no detail use
// case to open.
func TestBolsasScreenListsPoolsWithStateAndDocuments(t *testing.T) {
	fake := &fakePools{listing: poolsListingFixture(), ficha: poolsFichaFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPoolsSource(fake))

	node, err := loadKey(t, a, "bolsas")
	if err != nil {
		t.Fatalf("loading bolsas: %v", err)
	}
	if node.Title != "Bolsas de empleo temporal · 1 bolsa" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-BOLSAS") || !strings.Contains(node.Note, "leído: 2026-12-10T09:12:03+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant of the meta", node.Note)
	}
	if len(fake.listQ) != 1 {
		t.Errorf("listing queries = %+v, want one polite fetch", fake.listQ)
	}
	if len(fake.fichaQ) != 1 || fake.fichaQ[0].Year != 2026 || fake.fichaQ[0].NConv != "501" || fake.fichaQ[0].IDConv != "1" {
		t.Errorf("ficha queries = %+v, want the identity triple of the card", fake.fichaQ)
	}
	for _, want := range []string{
		"1  Técnico de Gestión Cultural",
		"Convocatoria 2026/501/1 · Grupo A2 · Turno libre",
		"oposición · Estado: plazo de instancias cerrado",
		"Ficha: https://w3.alicante.es/rrhh/bolsas/bolsa.php?anyo=2026&nconv=501&idconv=1",
		"Documentos · 1 documento",
		"  - RECTIFICACION 9-02-2021 BASES NORMAS BOLSAS EMPLEO TEMPORAL · https://w3.alicante.es/rrhh/bolsas/bases.php?anyo=2026&idconv=1&nconv=501&tipo=g&numero=5&idioma=es",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the bolsas rendered as lines of the listing", len(node.Items))
	}
}

// TestBolsasScreenRendersDashForAbsentFieldsAndEmptyDocumentURL: a card whose
// source gave no group, shift nor access renders the dash the CLI prints
// (P-04), and a document without URL keeps its row with an empty link
// instead of panicking or hiding the document.
func TestBolsasScreenRendersDashForAbsentFieldsAndEmptyDocumentURL(t *testing.T) {
	ret := time.Date(2026, 12, 10, 9, 12, 3, 0, time.FixedZone("CET", 3600))
	nconv := "501"
	idconv := "1"
	listing := bolsas.Listing{
		Cards: []model.JobCall{{
			Base:   model.Base{ID: "2026/501/1", Source: bolsas.SourceID, RetrievedAt: ret},
			Year:   2026,
			NConv:  &nconv,
			IDConv: &idconv,
			Title:  "Técnico de Gestión Cultural",
		}},
		RetrievedAt: ret,
	}
	ficha := bolsas.Ficha{
		Status:      model.JobCallStateFinPlazoInstancias,
		Documents:   []model.DocumentRef{{Title: "BASES SIN ENLACE"}},
		RetrievedAt: ret,
	}
	fake := &fakePools{listing: listing, ficha: ficha}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPoolsSource(fake))

	node, err := loadKey(t, a, "bolsas")
	if err != nil {
		t.Fatalf("loading bolsas: %v", err)
	}
	for _, want := range []string{
		"Convocatoria 2026/501/1 · Grupo - · Turno -",
		"- · Estado: plazo de instancias cerrado",
		"  - BASES SIN ENLACE · ",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the screen lost the line %q:\n%q", want, node.Lines)
		}
	}
}

// TestBolsasScreenEmptyState: a listing without bolsas is a valid answer:
// it says so honestly, with the count at zero, and invents nothing.
func TestBolsasScreenEmptyState(t *testing.T) {
	fake := &fakePools{listing: bolsas.Listing{RetrievedAt: time.Date(2026, 12, 10, 9, 12, 3, 0, time.FixedZone("CET", 3600))}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPoolsSource(fake))

	node, err := loadKey(t, a, "bolsas")
	if err != nil {
		t.Fatalf("loading bolsas: %v", err)
	}
	if node.Title != "Bolsas de empleo temporal · 0 bolsas" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin bolsas con los filtros indicados.") {
		t.Errorf("empty state lines = %q, want the honest sentence of the CLI", node.Lines)
	}
	if len(fake.fichaQ) != 0 {
		t.Errorf("ficha queries = %+v, want none without bolsas", fake.fichaQ)
	}
}

// TestBolsasScreenPropagatesErrors: a failing listing and a failing ficha
// answer with the error of the use case, never an invented bolsa.
func TestBolsasScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("pools boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPoolsSource(&fakePools{listErr: boom}))
	node, err := loadKey(t, a, "bolsas")
	if !errors.Is(err, boom) {
		t.Fatalf("listing error = %v, want %v", err, boom)
	}
	if node.Title != "Bolsas" {
		t.Errorf("listing error title = %q, want %q", node.Title, "Bolsas")
	}

	a = app.New("0.1-test", app.WithClock(screenClock), app.WithPoolsSource(&fakePools{listing: poolsListingFixture(), fichaErr: boom}))
	node, err = loadKey(t, a, "bolsas")
	if !errors.Is(err, boom) {
		t.Fatalf("ficha error = %v, want %v", err, boom)
	}
	if node.Title != "Bolsas" {
		t.Errorf("ficha error title = %q, want %q", node.Title, "Bolsas")
	}
}

// TestBolsasScreenCapsTheListAtListLimit: the screen asks for the listing
// with the shared limit, so one key press neither renders nor asks the
// source for more than listLimit fichas.
func TestBolsasScreenCapsTheListAtListLimit(t *testing.T) {
	listing := bolsas.Listing{RetrievedAt: time.Date(2026, 12, 10, 9, 12, 3, 0, time.FixedZone("CET", 3600))}
	for i := 0; i < listLimit+5; i++ {
		nconv := fmt.Sprintf("%d", 600+i)
		idconv := "1"
		listing.Cards = append(listing.Cards, model.JobCall{
			Base:   model.Base{ID: fmt.Sprintf("2026/%s/1", nconv), Source: bolsas.SourceID},
			Year:   2026,
			NConv:  &nconv,
			IDConv: &idconv,
			Title:  fmt.Sprintf("Bolsa %d", i),
		})
	}
	fake := &fakePools{listing: listing, ficha: poolsFichaFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPoolsSource(fake))

	node, err := loadKey(t, a, "bolsas")
	if err != nil {
		t.Fatalf("loading bolsas: %v", err)
	}
	if len(fake.fichaQ) != listLimit {
		t.Errorf("ficha queries = %d, want the list capped at %d", len(fake.fichaQ), listLimit)
	}
	for i := 0; i < listLimit; i++ {
		if want := fmt.Sprintf("%d  Bolsa %d", i+1, i); !hasLine(node.Lines, want) {
			t.Errorf("the screen lost the bolsa %q:\n%q", want, node.Lines)
		}
	}
	if extra := fmt.Sprintf("%d  Bolsa %d", listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the screen rendered the bolsa beyond the cap: %q", extra)
	}
}

// ---------- the screens that already existed ----------

// TestScreenLoaderKeepsTheExistingScreens: the rows that had a screen before
// TUI-04 (cita, tramites, normativa, oposiciones, edictos) still load through
// the same loader with their titles and their first row, and an unmapped key
// keeps naming the help command.
func TestScreenLoaderKeepsTheExistingScreens(t *testing.T) {
	retrieved := time.Date(2026, 12, 11, 8, 0, 0, 0, time.FixedZone("CET", 3600))
	published := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	a := app.New("0.1-test",
		app.WithClock(screenClock),
		app.WithCitaSource(&fakeCita{
			areas:     cita.AreaList{Areas: []cita.Area{{ID: "R", Name: "Registro"}}, RetrievedAt: retrieved},
			gestiones: cita.GestionList{Gestiones: []cita.Gestion{{AreaID: "R", QueueID: "Q1", Name: "Empadronamiento"}}, RetrievedAt: retrieved},
		}),
		app.WithProceduresSource(&fakeTramites{catalog: tramites.Catalog{
			Entries:     []tramites.Entry{{ID: "node-1", Title: "Certificado de empadronamiento", Area: "Padrón", URL: "https://www.alicante.es/es/tramites/empadronamiento"}},
			URL:         tramites.CatalogURL,
			RetrievedAt: retrieved,
		}}),
		app.WithRegsSource(&fakeRegsSource{listing: normativa.Listing{
			SourceURL:   normativa.IndexURL,
			Entries:     []normativa.ListEntry{{ID: "normativa-1", Type: "Ordenanzas reguladoras", Slug: "ordenanza-1", Title: "Ordenanza de prueba", URL: "https://www.alicante.es/es/normativa/ordenanza-1"}},
			RetrievedAt: retrieved,
		}}),
		app.WithJobsSource(&fakeJobs{listing: oposiciones.Listing{
			Calls:       []model.JobCall{{Base: model.Base{ID: "opo-1", Source: oposiciones.SourceID, SourceURL: oposiciones.ListURL, RetrievedAt: retrieved}, Year: 2026, Title: "Economista", Status: model.JobCallStatePublicacionBases}},
			RetrievedAt: retrieved,
		}}),
		app.WithEdictosSource(&fakeEdictos{feed: edictos.Feed{
			Notices:     []model.Notice{{Base: model.Base{ID: "notice-1", Source: edictos.SourceID, SourceURL: edictos.FeedURL, RetrievedAt: retrieved}, Title: "Edicto de prueba", PublishedAt: &published}},
			RetrievedAt: retrieved,
		}}),
	)

	cases := []struct {
		key   string
		title string
		label string
	}{
		{"cita", "Cita previa · servicios", "Registro · Empadronamiento"},
		{"tramites", "Trámites · catálogo", "Certificado de empadronamiento"},
		{"normativa", "Normativa · normas", "Ordenanza de prueba"},
		{"oposiciones", "Oposiciones · convocatorias", "2026  Economista"},
		{"edictos", "Edictos · tablón", ""},
	}
	for _, tc := range cases {
		node, err := loadKey(t, a, tc.key)
		if err != nil {
			t.Errorf("%s: %v", tc.key, err)
			continue
		}
		if node.Title != tc.title {
			t.Errorf("%s: title = %q, want %q", tc.key, node.Title, tc.title)
		}
		if tc.label != "" {
			if len(node.Items) == 0 || node.Items[0].Label != tc.label {
				t.Errorf("%s: items = %+v, want the first label %q", tc.key, node.Items, tc.label)
			}
		} else if !strings.Contains(nodeText(node), "Edicto de prueba  ·  2026-12-10") {
			t.Errorf("%s: lines = %q, want the edicto with its date", tc.key, node.Lines)
		}
	}

	node, err := loadKey(t, a, "parking")
	if err == nil {
		t.Fatal("an index row without a screen answered with no error")
	}
	want := "«parking» todavía no tiene pantalla: usa `alicante parking --help`"
	if err.Error() != want {
		t.Errorf("unmapped key error = %q, want %q", err.Error(), want)
	}
	if node.Title != "" {
		t.Errorf("unmapped key node = %+v, want the zero node", node)
	}
}

// ---------- vivienda ----------

// fakeHousing feeds the housing use cases and records the programme queries
// it receives, with the error hooks of each fetch the screens exercise.
type fakeHousing struct {
	page         pmva.ProgrammesPage
	bases        pmva.Bases
	census       []pmva.CensusProcedure
	bonoNews     pmva.BonoNews
	bonoBases    *pmva.BonoBases
	pageErr      error
	basesErr     error
	censusErr    error
	bonoNewsErr  error
	bonoBasesErr error
	pageQueries  []pmva.Query
}

func (f *fakeHousing) FetchProgrammes(_ context.Context, q pmva.Query) (pmva.ProgrammesPage, error) {
	f.pageQueries = append(f.pageQueries, q)
	if f.pageErr != nil {
		return pmva.ProgrammesPage{}, f.pageErr
	}
	return f.page, nil
}

func (f *fakeHousing) FetchBases(context.Context, pmva.Query) (pmva.Bases, error) {
	if f.basesErr != nil {
		return pmva.Bases{}, f.basesErr
	}
	return f.bases, nil
}

func (f *fakeHousing) FetchCensusProcedures(context.Context, pmva.Query) ([]pmva.CensusProcedure, error) {
	if f.censusErr != nil {
		return nil, f.censusErr
	}
	return f.census, nil
}

func (f *fakeHousing) FetchBonoNews(context.Context, pmva.Query) (pmva.BonoNews, error) {
	if f.bonoNewsErr != nil {
		return pmva.BonoNews{}, f.bonoNewsErr
	}
	return f.bonoNews, nil
}

func (f *fakeHousing) FetchBonoBases(context.Context, pmva.Query) (pmva.BonoBases, error) {
	if f.bonoBasesErr != nil {
		return pmva.BonoBases{}, f.bonoBasesErr
	}
	if f.bonoBases == nil {
		return pmva.BonoBases{}, pmva.ErrBonoBasesUnreadableHere
	}
	return *f.bonoBases, nil
}

// fakeGrants feeds the BDNS side of the housing calls crossing and the
// `subvenciones` screen; it records the queries it receives.
type fakeGrants struct {
	feed    bdns.Feed
	err     error
	queries []bdns.Query
}

func (f *fakeGrants) Grants(_ context.Context, q bdns.Query) (bdns.Feed, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return bdns.Feed{}, f.err
	}
	feed := f.feed
	if q.Limit > 0 && len(feed.Grants) > q.Limit {
		feed.Grants = feed.Grants[:q.Limit]
	}
	return feed, nil
}

// housingScreenRetrieved is the fixed retrieval instant of the housing
// fakes, the same style the other fake sources of this file use.
func housingScreenRetrieved() time.Time {
	return time.Date(2026, 12, 14, 12, 0, 0, 0, time.FixedZone("CET", 3600))
}

// housingScreenPageFixture is the programmes page in miniature: two
// programmes whose sections the bases also publish, with the published
// presentation channels.
func housingScreenPageFixture() pmva.ProgrammesPage {
	return pmva.ProgrammesPage{
		Programmes: []pmva.Programme{
			{
				ID:   "programa-de-prueba",
				Name: "Programa de Prueba",
				Lines: []string{
					"Estar inscrito en el Registro de Demanda de Vivienda.",
					"Tener necesidad de vivienda.",
				},
			},
			{
				ID:    "programa-intergeneracional",
				Name:  "Programa Intergeneracional",
				Lines: []string{"Mayores de 65 años."},
			},
		},
		Presentation: pmva.Presentation{
			Electronic: []pmva.DocumentLink{{
				Label: "Solicitud inscripción",
				URL:   "https://www.alicante.es/es/tramites/inscripcion-censo",
			}},
			InPerson: []string{"Oficinas de Atención Ciudadana con cita previa."},
		},
		PublishedAt: "2026-09-24T10:00:17+02:00",
		RetrievedAt: housingScreenRetrieved(),
	}
}

// housingScreenBasesFixture is the part of the bases the requirements screen
// cites: the common and per-programme requirements of clause 9ª plus
// clause 8ª.
func housingScreenBasesFixture() pmva.Bases {
	nine := "Serán requisitos comunes para inscribirse en el censo de demandantes:\n" +
		"1. Estar inscrito en el Registro de Demanda de Vivienda de la Comunitat Valenciana.\n" +
		"Serán requisitos específicos para inscribirse en el censo de demandantes:\n" +
		"A. Programa de Prueba.\n" +
		"1. Requisito específico del programa de prueba.\n" +
		"B. Programa Intergeneracional.\n" +
		"1. Requisito específico intergeneracional."
	return pmva.Bases{
		Clauses: []pmva.Clause{
			{Number: "8", Heading: "Censo de demandantes", Text: "1. Estar inscrito en el Censo de Demandantes de vivienda del Patronato."},
			{Number: "9", Heading: "Condiciones de acceso", Text: nine},
		},
		Pages:       70,
		Quality:     "ok",
		Engine:      "test",
		RetrievedAt: housingScreenRetrieved(),
	}
}

// housingScreenCensusFixture is the census answer in miniature: the alta
// sheet with bases and documentation and the renovación sheet with its
// published validity rule.
func housingScreenCensusFixture() []pmva.CensusProcedure {
	ret := housingScreenRetrieved()
	bases := pmva.DocumentLink{Label: "Bases reguladoras", URL: pmva.BasesURL}
	model := pmva.DocumentLink{Label: "Solicitud de inscripción", URL: "https://www.alicante.es/sites/default/files/solicitud.pdf"}
	return []pmva.CensusProcedure{
		{
			Kind:                   pmva.CensusAlta,
			Title:                  "Inscripción en el censo de demandantes",
			Object:                 []string{"Objeto de la inscripción."},
			Observations:           []string{"La inscripción no se presenta aquí."},
			Models:                 []pmva.DocumentLink{model},
			Bases:                  &bases,
			Documentation:          []string{"DNI o NIE de la persona solicitante"},
			IdentificationRequired: true,
			TramitadorURL:          "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV02&useClave=true",
			WithCertificate:        true,
			PublishedAt:            "2026-10-01T09:55:44+02:00",
			RetrievedAt:            ret,
		},
		{
			Kind:                   pmva.CensusRenovacion,
			Title:                  "Renovación de la inscripción en el censo",
			Object:                 []string{"Objeto de la renovación."},
			Observations:           []string{"Observación de la renovación."},
			ValidityRule:           "Las inscripciones mantendrán su vigencia durante dos años a contar desde la fecha de alta.",
			Models:                 []pmva.DocumentLink{model},
			IdentificationRequired: true,
			TramitadorURL:          "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV14&useClave=true",
			PublishedAt:            "2026-10-01T09:55:44+02:00",
			RetrievedAt:            ret,
		},
	}
}

// housingScreenBonoNewsFixture is the Bono call news with its amount,
// conditions, open window, deadline and submission channel.
func housingScreenBonoNewsFixture() pmva.BonoNews {
	return pmva.BonoNews{
		Title:       "Bases Ayudas destinadas al Alquiler de la Vivienda.",
		Amount:      "Cuantía de las ayudas: 400 euros mensuales.",
		Conditions:  []string{"Jóvenes de 18 a 35 años.", "Ingresos no superiores a 3 veces IPREM."},
		Deadline:    "Plazo para presentación de solicitudes del 1 de diciembre de 2026 al 31 de diciembre de 2026 en la sede electrónica municipal.",
		OpenFrom:    "2026-12-01",
		OpenTo:      "2026-12-31",
		Links:       []pmva.DocumentLink{{Label: "Sede electrónica", URL: "https://sede.alicante.es/tramite"}},
		BasesLink:   pmva.DocumentLink{Label: "Bases", URL: pmva.BonoBasesURL},
		PublishedAt: "2026-05-08T10:00:00+02:00",
		RetrievedAt: housingScreenRetrieved(),
	}
}

// housingScreenBonoBasesFixture is the parsed bases of the Bono call.
func housingScreenBonoBasesFixture() *pmva.BonoBases {
	return &pmva.BonoBases{
		Sections:    []pmva.BonoSection{{Number: "8", Heading: "CUANTÍA", Lines: []string{"La cuantía de las ayudas."}}},
		Pages:       9,
		Quality:     "ok",
		Engine:      "test",
		RetrievedAt: housingScreenRetrieved(),
	}
}

// housingScreenGrantsFixture is the BDNS feed with one housing call.
func housingScreenGrantsFixture() bdns.Feed {
	from, to := "2026-12-01", "2026-12-31"
	budget := 248000.0
	return bdns.Feed{
		Grants: []bdns.Grant{{
			ID:           "904546",
			Source:       "EXT-BDNS",
			SourceURL:    "https://www.infosubvenciones.es/bdnstrans/GE/es/index",
			RetrievedAt:  housingScreenRetrieved(),
			BDNSCode:     "904546",
			Title:        "Convocatoria de ayudas para el alquiler de vivienda",
			Organ:        "AYUNTAMIENTO DE ALICANTE",
			Municipality: "ALICANTE",
			ReceivedAt:   "2026-12-01",
			Budget:       &budget,
			OpenFrom:     &from,
			OpenTo:       &to,
			URL:          bdns.PortalURL("904546"),
		}},
		Total:       2,
		PagesRead:   1,
		RetrievedAt: housingScreenRetrieved(),
	}
}

// openVivienda opens one of the four sub-screens of the vivienda menu.
func openVivienda(t *testing.T, a *app.App, index int) (tui.Node, error) {
	t.Helper()
	menu, err := loadKey(t, a, "vivienda")
	if err != nil {
		t.Fatalf("loading vivienda: %v", err)
	}
	if len(menu.Items) != 4 {
		t.Fatalf("vivienda menu items = %d, want the four sub-views", len(menu.Items))
	}
	return menu.Items[index].Next(context.Background())
}

// assertNoEligibilityWording pins the hard constraint: no housing screen
// says «cumples» or «tienes derecho».
func assertNoEligibilityWording(t *testing.T, text string) {
	t.Helper()
	lower := strings.ToLower(text)
	for _, banned := range []string{"cumples", "tienes derecho"} {
		if strings.Contains(lower, banned) {
			t.Errorf("the screen carries the forbidden eligibility wording %q:\n%s", banned, text)
		}
	}
}

// TestViviendaScreenOffersTheFourSubViews: the row `vivienda` is a menu with
// the four read-only sub-views the housing use cases support: programmes,
// census, calls and promotions, each with its own screen.
func TestViviendaScreenOffersTheFourSubViews(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock))
	menu, err := loadKey(t, a, "vivienda")
	if err != nil {
		t.Fatalf("loading vivienda: %v", err)
	}
	if menu.Title != "Vivienda · programas, censo, convocatorias y promociones" {
		t.Errorf("title = %q, want the vivienda menu", menu.Title)
	}
	if len(menu.Items) != 4 {
		t.Fatalf("items = %d, want the four sub-views", len(menu.Items))
	}
	labels := []string{"Programas", "Censo", "Convocatorias", "Promociones"}
	for i, label := range labels {
		if menu.Items[i].Label != label {
			t.Errorf("item %d label = %q, want %q", i, menu.Items[i].Label, label)
		}
		if menu.Items[i].Hint == "" {
			t.Errorf("item %d (%s) has no hint", i, label)
		}
		if menu.Items[i].Next == nil {
			t.Errorf("item %d (%s) has no screen", i, label)
		}
	}
}

// TestViviendaProgramsScreenListsFactsAndOpensCitedRequirements: the
// programmes screen renders the CLI facts — the header count, each
// programme's cited requirements verbatim, the handoff channels — with its
// meta note and notice, and each programme opens its clause-by-clause
// requirements screen.
func TestViviendaProgramsScreenListsFactsAndOpensCitedRequirements(t *testing.T) {
	fake := &fakeHousing{page: housingScreenPageFixture(), bases: housingScreenBasesFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithHousingSource(fake))

	node, err := openVivienda(t, a, 0)
	if err != nil {
		t.Fatalf("opening programas: %v", err)
	}
	if node.Title != "Programas municipales de arrendamiento · 2 programas" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PMVA") || !strings.Contains(node.Note, "leído: 2026-12-14T12:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  Programa de Prueba",
		"— Página «Alquiler de viviendas sociales» del Ayuntamiento, apartado «Programa de Prueba»",
		"    Estar inscrito en el Registro de Demanda de Vivienda.",
		"Cómo apuntarse: " + "La inscripción se presenta en los canales que la página publica: este comando no presenta nada. La presentación electrónica se hace en la Sede del Ayuntamiento con identificación; la tramitación es del Patronato (pmvalicante.org), donde prestan asistencia personalizada.",
		"En línea:",
		"  - Solicitud inscripción: https://www.alicante.es/es/tramites/inscripcion-censo",
		"Presencial:",
		"  - Oficinas de Atención Ciudadana con cita previa.",
		"2  Programa Intergeneracional",
	} {
		if !hasLine(node.Lines, want) && !strings.Contains(nodeText(node), want) {
			t.Errorf("the programmes screen lost %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "El portal no publica viviendas disponibles") {
		t.Errorf("the programmes screen lost the notice: %q", nodeText(node))
	}
	if len(node.Items) != 2 {
		t.Fatalf("items = %d, want one selectable programme per row", len(node.Items))
	}
	if node.Items[0].Label != "Programa de Prueba" || node.Items[0].Next == nil {
		t.Fatalf("first item = %+v, want the programme with its requirements screen", node.Items[0])
	}

	requirements, err := node.Items[0].Next(context.Background())
	if err != nil {
		t.Fatalf("opening requirements: %v", err)
	}
	if requirements.Title != "Requisitos · Programa de Prueba" {
		t.Errorf("requirements title = %q, want the programme name", requirements.Title)
	}
	if !strings.Contains(requirements.Note, "fuente: SRC-PMVA") {
		t.Errorf("requirements note = %q, want the meta note", requirements.Note)
	}
	if len(fake.pageQueries) < 2 {
		t.Errorf("programme queries = %d, want the listing and the requirements fetch", len(fake.pageQueries))
	}
	for _, want := range []string{
		"— Página «Alquiler de viviendas sociales» del Ayuntamiento, apartado «Programa de Prueba»",
		"    Estar inscrito en el Registro de Demanda de Vivienda.",
		"— Bases generales del censo del Patronato (Junta General de 6-8-2024), cláusula 9ª, requisitos comunes",
		"    1. Estar inscrito en el Registro de Demanda de Vivienda de la Comunitat Valenciana.",
		"— Bases generales del censo del Patronato (Junta General de 6-8-2024), cláusula 9ª, apartado A («Programa de Prueba»)",
		"    1. Requisito específico del programa de prueba.",
		"— Bases generales del censo del Patronato (Junta General de 6-8-2024), cláusula 8ª («Censo de demandantes»)",
	} {
		if !hasLine(requirements.Lines, want) {
			t.Errorf("the requirements screen lost the line %q:\n%q", want, requirements.Lines)
		}
	}
	if !strings.Contains(nodeText(requirements), "La elegibilidad la decide el Patronato o la Generalitat") {
		t.Errorf("the requirements screen lost the notice: %q", nodeText(requirements))
	}
	assertNoEligibilityWording(t, nodeText(node))
	assertNoEligibilityWording(t, nodeText(requirements))
}

// TestViviendaProgramsScreenEmptyState: an empty programmes page says so
// honestly and keeps the notice.
func TestViviendaProgramsScreenEmptyState(t *testing.T) {
	page := housingScreenPageFixture()
	page.Programmes = nil
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithHousingSource(&fakeHousing{page: page}))
	node, err := openVivienda(t, a, 0)
	if err != nil {
		t.Fatalf("opening programas: %v", err)
	}
	if node.Title != "Programas municipales de arrendamiento · 0 programas" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin programas que servir.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want none", len(node.Items))
	}
	if !strings.Contains(nodeText(node), "El portal no publica viviendas disponibles") {
		t.Errorf("the empty screen lost the notice: %q", nodeText(node))
	}
}

// TestViviendaProgramsScreenCapsTheListAtListLimit: the screen asks for the
// programmes with the shared limit and renders no programme beyond it.
func TestViviendaProgramsScreenCapsTheListAtListLimit(t *testing.T) {
	page := housingScreenPageFixture()
	page.Programmes = nil
	for i := 0; i < listLimit+5; i++ {
		page.Programmes = append(page.Programmes, pmva.Programme{
			ID:    fmt.Sprintf("programa-%d", i),
			Name:  fmt.Sprintf("Programa %d", i),
			Lines: []string{"Requisito de prueba."},
		})
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithHousingSource(&fakeHousing{page: page}))
	node, err := openVivienda(t, a, 0)
	if err != nil {
		t.Fatalf("opening programas: %v", err)
	}
	if len(node.Items) != listLimit {
		t.Errorf("items = %d, want the listing capped at %d", len(node.Items), listLimit)
	}
	if want := fmt.Sprintf("%d  Programa %d", listLimit, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the screen lost the last capped programme %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Programa %d", listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the screen rendered the programme beyond the cap: %q", extra)
	}
}

// TestViviendaProgramsScreenPropagatesErrors: a failing listing and a
// failing bases fetch answer with the error of the use case, never invented
// programmes or clauses.
func TestViviendaProgramsScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("housing boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithHousingSource(&fakeHousing{pageErr: boom}))
	node, err := openVivienda(t, a, 0)
	if !errors.Is(err, boom) {
		t.Fatalf("listing error = %v, want %v", err, boom)
	}
	if node.Title != "Programas municipales de arrendamiento" {
		t.Errorf("listing error title = %q, want the programmes title", node.Title)
	}

	fake := &fakeHousing{page: housingScreenPageFixture(), basesErr: boom}
	a = app.New("0.1-test", app.WithClock(screenClock), app.WithHousingSource(fake))
	listing, err := openVivienda(t, a, 0)
	if err != nil {
		t.Fatalf("opening programas: %v", err)
	}
	requirements, err := listing.Items[0].Next(context.Background())
	if !errors.Is(err, boom) {
		t.Fatalf("requirements error = %v, want %v", err, boom)
	}
	if requirements.Title != "programa-de-prueba" {
		t.Errorf("requirements error title = %q, want the programme asked for", requirements.Title)
	}
}

// TestViviendaCensusScreenRendersTheHandoffAndReminder: the census screen
// is a handoff listing with the five-step facts the CLI renders — object,
// observations, documentation, models, bases, the renewal reminder, the
// handoff instruction and the direct tramitador link each ficha publishes
// — plus the meta note and notice. The screen shows the URL as data and
// never calls it.
func TestViviendaCensusScreenRendersTheHandoffAndReminder(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithHousingSource(&fakeHousing{census: housingScreenCensusFixture()}))
	node, err := openVivienda(t, a, 1)
	if err != nil {
		t.Fatalf("opening censo: %v", err)
	}
	if node.Title != "Censo de demandantes de vivienda pública en arrendamiento · 2 trámites" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PMVA") || !strings.Contains(node.Note, "leído: 2026-12-14T12:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  [alta] Inscripción en el censo de demandantes",
		"Objeto:",
		"  - Objeto de la inscripción.",
		"Observaciones:",
		"  - La inscripción no se presenta aquí.",
		"Documentación:",
		"  - DNI o NIE de la persona solicitante",
		"Modelos:",
		"  - Solicitud de inscripción: https://www.alicante.es/sites/default/files/solicitud.pdf",
		"Bases: Bases reguladoras — " + pmva.BasesURL,
		"Cómo se presenta: " + app.HousingCensusHandoffNotice,
		"Enlace al tramitador: https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV02&useClave=true",
		"Enlace al tramitador: https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV14&useClave=true",
		"  " + app.HousingCensusLinkInstruction,
		"2  [renovacion] Renovación de la inscripción en el censo",
		"Recordatorio de renovación:",
		"  Regla publicada: «Las inscripciones mantendrán su vigencia durante dos años a contar desde la fecha de alta.»",
		"  — Ficha de trámite «Renovación de la inscripción en el censo» del Ayuntamiento (SRC-PMVA) (" + pmva.CensusProcedureURL(pmva.CensusRenovacion) + ")",
		"  La vigencia dura dos años desde la fecha de alta. Con --inscription-date AAAA-MM-DD el comando calcula hasta cuándo llega la tuya; la fecha no se guarda.",
	} {
		if !hasLine(node.Lines, want) && !strings.Contains(nodeText(node), want) {
			t.Errorf("the census screen lost %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "El censo no publica el estado del expediente de ninguna persona") {
		t.Errorf("the census screen lost the notice: %q", nodeText(node))
	}
	assertNoEligibilityWording(t, nodeText(node))
}

// TestViviendaCensusScreenEmptyState: a census answer without steps says so
// honestly and keeps the notice.
func TestViviendaCensusScreenEmptyState(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithHousingSource(&fakeHousing{}))
	node, err := openVivienda(t, a, 1)
	if err != nil {
		t.Fatalf("opening censo: %v", err)
	}
	if node.Title != "Censo de demandantes de vivienda pública en arrendamiento · 0 trámites" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin trámites que servir.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(nodeText(node), "El censo no publica el estado del expediente") {
		t.Errorf("the empty census lost the notice: %q", nodeText(node))
	}
}

// TestViviendaCensusScreenPropagatesErrors: a failing census fetch answers
// with the error of the use case.
func TestViviendaCensusScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("census boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithHousingSource(&fakeHousing{censusErr: boom}))
	node, err := openVivienda(t, a, 1)
	if !errors.Is(err, boom) {
		t.Fatalf("census error = %v, want %v", err, boom)
	}
	if node.Title != "Censo de demandantes" {
		t.Errorf("census error title = %q, want the census title", node.Title)
	}
}

// housingScreenCallsApp builds an app over the three fake sources of the
// calls crossing: the housing documents, the BDNS grants and the DOGV day.
func housingScreenCallsApp(housing *fakeHousing, grants *fakeGrants, day *fakeDOGV) *app.App {
	return app.New("0.1-test",
		app.WithClock(screenClock),
		app.WithHousingSource(housing),
		app.WithGrantsSource(grants),
		app.WithDOGVSource(day))
}

// housingScreenDOGVFixture is the DOGV day with one housing announcement and
// one of another kind that the crossing leaves out.
func housingScreenDOGVFixture() dogv.Day {
	return dogv.Day{
		Number: "10511",
		Items: []dogv.Announcement{
			{
				ID:     "2026/11234",
				Title:  "AYUDAS AL ALQUILER DE VIVIENDA PARA JÓVENES",
				Issuer: "Ayuntamiento de Alicante",
				URL:    "https://dogv.gva.es/es/resultat-dogv?signatura=2026/11234",
			},
			{
				ID:     "2026/11235",
				Title:  "ANUNCIO DE LICITACIÓN DEL SERVICIO DE LIMPIEZA VIARIA",
				Issuer: "Ayuntamiento de Alicante",
				URL:    "https://dogv.gva.es/es/resultat-dogv?signatura=2026/11235",
			},
		},
		Total:       2,
		RetrievedAt: housingScreenRetrieved(),
	}
}

// TestViviendaCallsScreenListsCallsWithStateEvidenceAndNotice: the calls
// screen renders the crossed listing with the same facts the CLI renders —
// kind, organ, computed state, window, amount, conditions, channels, bases,
// evidence and source — plus the meta note and notice, and nothing concludes
// eligibility.
func TestViviendaCallsScreenListsCallsWithStateEvidenceAndNotice(t *testing.T) {
	housing := &fakeHousing{bonoNews: housingScreenBonoNewsFixture(), bonoBases: housingScreenBonoBasesFixture()}
	grants := &fakeGrants{feed: housingScreenGrantsFixture()}
	day := &fakeDOGV{day: housingScreenDOGVFixture()}
	a := housingScreenCallsApp(housing, grants, day)

	node, err := openVivienda(t, a, 2)
	if err != nil {
		t.Fatalf("opening convocatorias: %v", err)
	}
	if node.Title != "Convocatorias de vivienda · 3 convocatorias" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PMVA") || !strings.Contains(node.Note, "leído: 2026-12-14T12:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  [bono] Bases Ayudas destinadas al Alquiler de la Vivienda.",
		"Órgano: Ayuntamiento de Alicante · Estado: abierta (aritmética sobre las fechas publicadas, no una decisión)",
		"Plazo publicado: " + housingScreenBonoNewsFixture().Deadline,
		"Cuantía: Cuantía de las ayudas: 400 euros mensuales.",
		"Condiciones:",
		"  - Jóvenes de 18 a 35 años.",
		"Canales:",
		"  - Sede electrónica: https://sede.alicante.es/tramite",
		"Bases: " + pmva.BonoBasesURL + " — motor test, 9 páginas, 8. CUANTÍA citados",
		"Evidencia: 2026-05-08 (noticia) — " + pmva.BonoNewsURL,
		"Fuente: SRC-PMVA · " + pmva.BonoNewsURL,
		"2  [bdns] Convocatoria de ayudas para el alquiler de vivienda",
		"Órgano: AYUNTAMIENTO DE ALICANTE · Estado: abierta (aritmética sobre las fechas publicadas, no una decisión)",
		"Plazo publicado: 2026-12-01 → 2026-12-31",
		"Cuantía: 248000",
		"Evidencia: 2026-12-01 (bdns) — " + bdns.PortalURL("904546"),
		"3  [dogv] AYUDAS AL ALQUILER DE VIVIENDA PARA JÓVENES",
		"Órgano: Ayuntamiento de Alicante · Estado: sin plazo publicado — no calcula estado y no se asume abierta",
		"Plazo publicado: la fuente no publica plazo",
		"Evidencia: 2026-12-13 (boletin) — https://dogv.gva.es/es/resultat-dogv?signatura=2026/11234",
		"Fuente: EXT-DOGV · " + dogv.DayDateURL("2026-12-13"),
		"Fuentes: SRC-PMVA · EXT-BDNS · EXT-DOGV",
	} {
		if !hasLine(node.Lines, want) && !strings.Contains(nodeText(node), want) {
			t.Errorf("the calls screen lost %q:\n%q", want, node.Lines)
		}
	}
	if strings.Contains(nodeText(node), "SERVICIO DE LIMPIEZA VIARIA") {
		t.Error("the calls screen listed a DOGV announcement whose title is not a housing one")
	}
	if !strings.Contains(nodeText(node), "El estado abierto o cerrado de una convocatoria es aritmética") {
		t.Errorf("the calls screen lost the notice: %q", nodeText(node))
	}
	assertNoEligibilityWording(t, nodeText(node))
}

// TestViviendaCallsScreenPropagatesErrors: a failing source of the crossing
// answers with its error, never an invented call.
func TestViviendaCallsScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("calls boom")
	cases := []struct {
		name string
		a    *app.App
	}{
		{
			name: "grants",
			a: housingScreenCallsApp(
				&fakeHousing{bonoNews: housingScreenBonoNewsFixture()},
				&fakeGrants{err: boom},
				&fakeDOGV{day: housingScreenDOGVFixture()},
			),
		},
		{
			name: "bono news",
			a: housingScreenCallsApp(
				&fakeHousing{bonoNewsErr: boom},
				&fakeGrants{feed: housingScreenGrantsFixture()},
				&fakeDOGV{day: housingScreenDOGVFixture()},
			),
		},
		{
			name: "dogv",
			a: housingScreenCallsApp(
				&fakeHousing{bonoNews: housingScreenBonoNewsFixture()},
				&fakeGrants{feed: housingScreenGrantsFixture()},
				&fakeDOGV{err: boom},
			),
		},
	}
	for _, tc := range cases {
		node, err := openVivienda(t, tc.a, 2)
		if !errors.Is(err, boom) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, boom)
		}
		if node.Title != "Convocatorias de vivienda" {
			t.Errorf("%s: error title = %q, want the calls title", tc.name, node.Title)
		}
	}
}

// TestViviendaPromotionsScreenListsCuratedStatesWithDateAndEvidence: the
// promotions screen renders the curated list with each state's date and the
// evidence URLs exactly as the use case returns them, with the meta note and
// notice, and never concludes eligibility.
func TestViviendaPromotionsScreenListsCuratedStatesWithDateAndEvidence(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock))
	expected, err := a.HousingPromotions(context.Background(), app.HousingPromotionsQuery{})
	if err != nil {
		t.Fatalf("HousingPromotions: %v", err)
	}
	if len(expected.Promotions) == 0 {
		t.Fatal("the curated list served no promotions: the hard rule cannot be checked over an empty list")
	}
	node, err := openVivienda(t, a, 3)
	if err != nil {
		t.Fatalf("opening promociones: %v", err)
	}
	if want := fmt.Sprintf("Promociones de vivienda pública y protegida · %d promociones", len(expected.Promotions)); node.Title != want {
		t.Errorf("title = %q, want %q", node.Title, want)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PROMO") || !strings.Contains(node.Note, "leído: ") {
		t.Errorf("note = %q, want the source and the review instant", node.Note)
	}
	text := nodeText(node)
	for _, p := range expected.Promotions {
		if p.StatusDate == "" {
			t.Errorf("the use case returned promotion %s without status_date", p.ID)
		}
		if len(p.Evidence) == 0 {
			t.Errorf("the use case returned promotion %s without evidence", p.ID)
		}
		if want := fmt.Sprintf("Régimen: %s · Estado: %s · Fecha del estado: %s", p.Regime, p.Status, p.StatusDate); !hasLine(node.Lines, want) {
			t.Errorf("the promotions screen lost %q:\n%q", want, node.Lines)
		}
		for _, ev := range p.Evidence {
			if ev.URL == "" {
				t.Errorf("the use case returned promotion %s with an evidence without URL", p.ID)
			}
			if !strings.Contains(text, ev.URL) {
				t.Errorf("the promotions screen lost the evidence URL %q of %s:\n%q", ev.URL, p.ID, node.Lines)
			}
			if !strings.Contains(text, "«"+ev.Sentence+"»") {
				t.Errorf("the promotions screen lost the published sentence of %s: %q", p.ID, ev.Sentence)
			}
		}
	}
	if !strings.Contains(text, "La lista de promociones es curada y versionada en el repositorio") {
		t.Errorf("the promotions screen lost the notice: %q", text)
	}
	assertNoEligibilityWording(t, text)
}

// TestViviendaCallsScreenEmptyState: the calls renderer says so honestly and
// invents no call when the answer carries none.
func TestViviendaCallsScreenEmptyState(t *testing.T) {
	node := housingCallsNode(app.HousingCallsResult{
		Meta: output.Meta{Source: "SRC-PMVA", RetrievedAt: "2026-12-14T12:00:00+01:00"},
	})
	if node.Title != "Convocatorias de vivienda · 0 convocatorias" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin convocatorias de vivienda que servir.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !hasLine(node.Lines, "Fuentes: sin fuentes") {
		t.Errorf("empty lines = %q, want no invented sources", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PMVA") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
}

// TestViviendaPromotionsScreenEmptyState: the promotions renderer says so
// honestly and keeps the notice when the filtered list is empty.
func TestViviendaPromotionsScreenEmptyState(t *testing.T) {
	notice := "aviso de prueba"
	node := housingPromotionsNode(app.HousingPromotionsResult{
		Meta: output.Meta{Source: "SRC-PROMO", RetrievedAt: "2026-12-14T12:00:00+01:00", Notice: &notice},
	})
	if node.Title != "Promociones de vivienda pública y protegida · 0 promociones" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin promociones que servir con esos filtros: la lista curada no lleva ninguna que encaje.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(nodeText(node), notice) {
		t.Errorf("the empty promotions screen lost the notice: %q", nodeText(node))
	}
}

// TestViviendaCallsScreenFoldsInteriorLineBreaks: a BDNS or DOGV capture can
// carry a wrapped title, organ or amount; the readable screen folds the
// interior line breaks the way the CLI readable render does, so every call
// fact stays on one line.
func TestViviendaCallsScreenFoldsInteriorLineBreaks(t *testing.T) {
	amount := "Base de 6.000\n€ para jóvenes"
	node := housingCallsNode(app.HousingCallsResult{
		Calls: []app.HousingCall{{
			ID:         "bdns-1",
			Kind:       "bdns",
			Source:     "SRC-BDNS",
			SourceURL:  "https://www.infosubvenciones.es/bdns/1",
			Title:      "Ayuda al alquiler de vivienda\npara jóvenes",
			Organ:      "Patronato Municipal\nde la Vivienda",
			StatusDate: "2026-12-01",
			Amount:     &amount,
			Evidence:   []app.HousingEvidence{{URL: "https://www.infosubvenciones.es/bdns/1", Kind: "bdns"}},
		}},
	})
	for _, want := range []string{
		"1  [bdns] Ayuda al alquiler de vivienda para jóvenes",
		"Órgano: Patronato Municipal de la Vivienda · Estado: sin plazo publicado — no calcula estado y no se asume abierta",
		"Cuantía: Base de 6.000 € para jóvenes",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the calls screen lost the folded line %q:\n%q", want, node.Lines)
		}
	}
	for _, line := range node.Lines {
		if strings.ContainsAny(line, "\r\n") {
			t.Errorf("the calls screen kept an interior line break in %q", line)
		}
	}
}

// TestViviendaCensusReminderLinesCoverFallbackAndDateClauses: the reminder
// helper renders the reachable fallback without dates and the date-bearing
// answers with the same wording the CLI prints, including the honest
// adjustment and future clauses.
func TestViviendaCensusReminderLinesCoverFallbackAndDateClauses(t *testing.T) {
	base := app.HousingCensusReminder{
		Rule:     "Las inscripciones mantendrán su vigencia durante dos años a contar desde la fecha de alta.",
		Citation: "Ficha de trámite «Renovación de la inscripción en el censo» del Ayuntamiento (SRC-PMVA)",
		URL:      "https://www.alicante.es/es/tramites/renovacion-censo",
	}
	t.Run("no date states the published rule", func(t *testing.T) {
		lines := housingCensusReminderLines(&base)
		want := "  La vigencia dura dos años desde la fecha de alta. Con --inscription-date AAAA-MM-DD el comando calcula hasta cuándo llega la tuya; la fecha no se guarda."
		if !hasLine(lines, want) {
			t.Errorf("fallback lines = %q, want %q", lines, want)
		}
		for _, line := range lines {
			if strings.Contains(line, "Si la inscripción es del") {
				t.Errorf("fallback lines = %q, want no date arithmetic", lines)
			}
		}
	})
	t.Run("date computes and adjusts", func(t *testing.T) {
		remind := base
		remind.InscriptionDate = "2024-02-29"
		remind.ValidityUntil = "2026-02-28"
		remind.Adjusted = true
		lines := housingCensusReminderLines(&remind)
		for _, want := range []string{
			"  Si la inscripción es del 2024-02-29, la vigencia de dos años llega hasta el 2026-02-28 y la renovación debe pedirse dentro de ese periodo. La fecha no se guarda: solo se usó para esta aritmética.",
			"  El aniversario de la alta no existe en el año en que los dos años terminan: la vigencia acaba el último día de ese mes.",
		} {
			if !hasLine(lines, want) {
				t.Errorf("date lines lost %q:\n%q", want, lines)
			}
		}
		for _, line := range lines {
			if strings.Contains(line, "posterior a hoy") {
				t.Errorf("date lines = %q, want no future clause", lines)
			}
		}
	})
	t.Run("future date warns and keeps the arithmetic", func(t *testing.T) {
		remind := base
		remind.InscriptionDate = "2026-12-20"
		remind.ValidityUntil = "2028-12-20"
		remind.Future = true
		lines := housingCensusReminderLines(&remind)
		want := "  La fecha de alta que pasaste es posterior a hoy: la aritmética se sirve igual (va sobre la regla publicada), pero comprueba la fecha."
		if !hasLine(lines, want) {
			t.Errorf("future lines lost %q:\n%q", want, lines)
		}
		for _, line := range lines {
			if strings.Contains(line, "El aniversario de la alta no existe") {
				t.Errorf("future lines = %q, want no adjustment clause", lines)
			}
		}
	})
}

// TestViviendaCountHelpersSingular: the four count helpers agree in singular
// with the words the CLI prints.
func TestViviendaCountHelpersSingular(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"programas", housingProgramsCount(1), "1 programa"},
		{"censo", housingCensusCount(1), "1 trámite"},
		{"convocatorias", housingCallsCount(1), "1 convocatoria"},
		{"promociones", housingPromotionsCount(1), "1 promoción"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("count = %q, want %q", tc.got, tc.want)
			}
		})
	}
}

// TestViviendaCallAndPromotionHelpersRenderTheUntestedBranches: the window
// with only an end date, the status date when the source publishes none, and
// the two published dates of one evidence when they differ.
func TestViviendaCallAndPromotionHelpersRenderTheUntestedBranches(t *testing.T) {
	openTo := "2026-12-31"
	if got := housingCallWindow(app.HousingCall{Kind: "bdns", OpenTo: &openTo}); got != "— → 2026-12-31" {
		t.Errorf("window with only OpenTo = %q, want the dashes and the end date", got)
	}
	if got := housingCallStatusDate(app.HousingCall{}); got != "sin fecha" {
		t.Errorf("status date without published date = %q, want %q", got, "sin fecha")
	}
	ev := app.HousingPromotionEvidence{Date: "2026-01-02", Dateline: "2026-01-01"}
	if got := housingPromotionDates(ev); got != "meta 2026-01-02, texto 2026-01-01" {
		t.Errorf("promotion dates = %q, want meta and text dates said which is which", got)
	}
}

// ---------- deportes (TUI-07) ----------

// fakeSports feeds the dep-web sports use cases (DEP-01, DEP-02, DEP-03,
// DEP-04, DEP-06, DEP-09) and records the queries each fetch receives. It
// implements app.SportsSource; no test touches the network.
type fakeSports struct {
	guide            depweb.Guide
	fichas           map[string]depweb.Ficha
	hoursNews        depweb.HoursNews
	account          depweb.Account
	pricesNorm       depweb.PricesNorm
	refundNorm       depweb.RefundNorm
	activities       depweb.ActivitiesCalendar
	tramites         depweb.TramitesCalendar
	courses          depweb.CoursesCatalog
	trackFicha       depweb.TrackFicha
	trackProtocol    depweb.TrackProtocol
	tramiteRows      []depweb.TramitePlazo
	tramiteRowsAt    time.Time
	tramiteRowsStale bool
	bases            depweb.BasesReservas
	hub              depweb.SubvencionesHub

	guideErr      error
	facilityErr   error
	hoursErr      error
	accountErr    error
	pricesErr     error
	refundErr     error
	activitiesErr error
	tramitesErr   error
	coursesErr    error
	trackFichaErr error
	protocolErr   error
	basesErr      error
	hubErr        error
	rowsErr       error

	guideQ      []depweb.Query
	facilityQ   []depweb.FichaQuery
	hoursQ      []depweb.Query
	accountQ    []depweb.Query
	pricesQ     []depweb.Query
	refundQ     []depweb.Query
	activitiesQ []depweb.Query
	tramitesQ   []depweb.Query
	coursesQ    []depweb.Query
	trackQ      []depweb.Query
	protocolQ   []depweb.Query
	rowsQ       []depweb.Query
	basesQ      []depweb.Query
	hubQ        []depweb.Query
}

func (f *fakeSports) FetchGuide(_ context.Context, q depweb.Query) (depweb.Guide, error) {
	f.guideQ = append(f.guideQ, q)
	if f.guideErr != nil {
		return depweb.Guide{}, f.guideErr
	}
	return f.guide, nil
}

func (f *fakeSports) FetchFicha(_ context.Context, q depweb.FichaQuery) (depweb.Ficha, error) {
	f.facilityQ = append(f.facilityQ, q)
	if f.facilityErr != nil {
		return depweb.Ficha{}, f.facilityErr
	}
	return f.fichas[q.Slug], nil
}

func (f *fakeSports) FetchHoursNews(_ context.Context, q depweb.Query) (depweb.HoursNews, error) {
	f.hoursQ = append(f.hoursQ, q)
	if f.hoursErr != nil {
		return depweb.HoursNews{}, f.hoursErr
	}
	return f.hoursNews, nil
}

func (f *fakeSports) FetchAccount(_ context.Context, q depweb.Query) (depweb.Account, error) {
	f.accountQ = append(f.accountQ, q)
	if f.accountErr != nil {
		return depweb.Account{}, f.accountErr
	}
	return f.account, nil
}

func (f *fakeSports) FetchTrackFicha(_ context.Context, q depweb.Query) (depweb.TrackFicha, error) {
	f.trackQ = append(f.trackQ, q)
	if f.trackFichaErr != nil {
		return depweb.TrackFicha{}, f.trackFichaErr
	}
	return f.trackFicha, nil
}

func (f *fakeSports) FetchTrackContents(_ context.Context, q depweb.Query) (depweb.TrackContents, error) {
	f.trackQ = append(f.trackQ, q)
	return depweb.TrackContents{}, nil
}

func (f *fakeSports) FetchTrackProtocol(_ context.Context, q depweb.Query) (depweb.TrackProtocol, error) {
	f.protocolQ = append(f.protocolQ, q)
	if f.protocolErr != nil {
		return depweb.TrackProtocol{}, f.protocolErr
	}
	return f.trackProtocol, nil
}

func (f *fakeSports) FetchActivitiesCalendar(_ context.Context, q depweb.Query) (depweb.ActivitiesCalendar, error) {
	f.activitiesQ = append(f.activitiesQ, q)
	if f.activitiesErr != nil {
		return depweb.ActivitiesCalendar{}, f.activitiesErr
	}
	return f.activities, nil
}

func (f *fakeSports) FetchTramitesCalendar(_ context.Context, q depweb.Query) (depweb.TramitesCalendar, error) {
	f.tramitesQ = append(f.tramitesQ, q)
	if f.tramitesErr != nil {
		return depweb.TramitesCalendar{}, f.tramitesErr
	}
	return f.tramites, nil
}

func (f *fakeSports) FetchCoursesCatalog(_ context.Context, q depweb.Query) (depweb.CoursesCatalog, error) {
	f.coursesQ = append(f.coursesQ, q)
	if f.coursesErr != nil {
		return depweb.CoursesCatalog{}, f.coursesErr
	}
	return f.courses, nil
}

func (f *fakeSports) FetchPricesNorm(_ context.Context, q depweb.Query) (depweb.PricesNorm, error) {
	f.pricesQ = append(f.pricesQ, q)
	if f.pricesErr != nil {
		return depweb.PricesNorm{}, f.pricesErr
	}
	return f.pricesNorm, nil
}

func (f *fakeSports) FetchRefundNorm(_ context.Context, q depweb.Query) (depweb.RefundNorm, error) {
	f.refundQ = append(f.refundQ, q)
	if f.refundErr != nil {
		return depweb.RefundNorm{}, f.refundErr
	}
	return f.refundNorm, nil
}

func (f *fakeSports) FetchBasesReservas(_ context.Context, q depweb.Query) (depweb.BasesReservas, error) {
	f.basesQ = append(f.basesQ, q)
	if f.basesErr != nil {
		return depweb.BasesReservas{}, f.basesErr
	}
	return f.bases, nil
}

func (f *fakeSports) FetchSubvencionesHub(_ context.Context, q depweb.Query) (depweb.SubvencionesHub, error) {
	f.hubQ = append(f.hubQ, q)
	if f.hubErr != nil {
		return depweb.SubvencionesHub{}, f.hubErr
	}
	return f.hub, nil
}

func (f *fakeSports) FetchTramitesRows(_ context.Context, q depweb.Query) ([]depweb.TramitePlazo, time.Time, bool, error) {
	f.rowsQ = append(f.rowsQ, q)
	if f.rowsErr != nil {
		return nil, time.Time{}, false, f.rowsErr
	}
	return f.tramiteRows, f.tramiteRowsAt, f.tramiteRowsStale, nil
}

// sportsScreenRetrieved is the fixed retrieval instant of the sports fakes.
func sportsScreenRetrieved() time.Time {
	return time.Date(2026, 12, 15, 10, 0, 0, 0, time.FixedZone("CET", 3600))
}

// sportsCalendarFake is the season timeline in miniature: two windows of
// the activities page (one for personas, one that names no audience and a
// one-day span) and one deadline of the listing for menores.
func sportsCalendarFake() *fakeSports {
	ret := sportsScreenRetrieved()
	return &fakeSports{
		activities: depweb.ActivitiesCalendar{
			Season:    "2026-2027",
			SourceURL: depweb.ActivitiesURL,
			Windows: []depweb.CalendarWindow{
				{
					Kind:   "preinscripcion",
					Title:  "Preinscripción online",
					For:    []string{"personas"},
					From:   "2026-09-14",
					To:     "2026-09-19",
					Season: "2026-2027",
					Text:   "Preinscripción online: del 14 de septiembre al 19 de septiembre de 2026",
				},
				{
					Kind:  "pago",
					Title: "Pago de la actividad",
					From:  "2026-09-25",
					To:    "2026-09-25",
				},
			},
			RetrievedAt: ret,
		},
		tramites: depweb.TramitesCalendar{
			Rows: []depweb.TramitePlazo{{
				Title: "Deporte Escolar: calendarios y clasificaciones",
				URL:   "https://www.alicante.es/es/tramites/deporte-escolar",
				Plazo: "De 1 Oct 2026 hasta 19 Dic 2026",
				From:  "2026-10-01",
				To:    "2026-12-19",
				For:   []string{"menores"},
			}},
			RetrievedAt: ret,
		},
	}
}

// sportsCoursesFake is the catalogue in miniature: one aquatic activity
// with level and age phrase, one physical activity with neither, and one
// price row of the calendar.
func sportsCoursesFake() *fakeSports {
	ret := sportsScreenRetrieved()
	return &fakeSports{courses: depweb.CoursesCatalog{
		Season: "2026-2027",
		Activities: []depweb.CourseActivity{
			{
				ID:          "acuaticas-natacion-infantil",
				Family:      depweb.FamilyAquatic,
				Title:       "Natación infantil",
				Level:       "Infantil",
				AgesText:    "de 6 a 12 años",
				Description: "Actividad de natación para niños.",
				SourceURL:   "https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf",
			},
			{
				ID:          "fisicas-padel-iniciacion",
				Family:      depweb.FamilyPhysical,
				Title:       "Pádel iniciación",
				Description: "Actividad de pádel para empezar.",
				SourceURL:   "https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actividades_fisicas.pdf",
			},
		},
		Prices: []depweb.CoursePrice{
			{Kind: "acuatica", Days: "LUNES Y MIÉRCOLES", Sessions: 8, PriceEur: 24.5},
		},
		RetrievedAt: ret,
	}}
}

// sportsTrackFake is the track in miniature: the sheet with its period
// and published notice, and the protocol with its tariff and rules.
func sportsTrackFake() *fakeSports {
	ret := sportsScreenRetrieved()
	entry := 2.5
	expiry := 9
	return &fakeSports{
		trackFicha: depweb.TrackFicha{
			Ficha: depweb.Ficha{
				Slug:        depweb.TrackFichaSlug,
				Title:       "Estadio de Atletismo Joaquín Villar",
				Address:     "Calle Foguerer Romeu Zarandieta, 2",
				Schedule:    []string{"Lunes a viernes: 8:00 a 23:00", "Sábados: 9:00 a 14:00"},
				RetrievedAt: ret,
			},
			Period:      &depweb.TrackPeriod{Kind: "general", From: "10-01", To: "06-15"},
			Aviso:       []string{"El aforo del gimnasio queda limitado."},
			AvisoDate:   "2026-07-13",
			ProtocolURL: "https://www.alicante.es/sites/default/files/documentos/protocolo-uso.pdf",
			SignupURL:   "https://www.alicante.es/es/tramites/alta-usuario-deportes",
			PurchaseURL: "https://w2.alicante.es/ciudadano/",
		},
		trackProtocol: depweb.TrackProtocol{
			EffectiveDate: "2026-04-01",
			EntryPrice:    &entry,
			Abonos:        []depweb.TrackAbono{{Uses: 10, Price: 20}},
			ExpiryMonths:  &expiry,
			Bonuses: []depweb.TrackBonus{{
				Percent:    50,
				Who:        "personas empadronadas en Alicante",
				Conditions: []string{"Padrón municipal vigente."},
			}},
			EntitiesNote: "Las entidades no pueden utilizar la plataforma de compra de entradas en línea.",
			Uses:         []string{"Atletismo y entrenamiento."},
			Users:        []string{"Personas usuarias del estadio."},
			Access:       []string{"Entrada con abono o entrada de un uso."},
			SignupPoints: []string{"Oficina Central de la Concejalía de Deportes."},
			TrackRules:   []string{"Respetar las calles asignadas."},
			GymUsers:     []string{"Mayores de 16 años."},
			GymRules:     []string{"Usar toalla."},
			GymNotes:     []string{"El aforo del gimnasio es limitado."},
			RetrievedAt:  ret,
		},
	}
}

// sportsEntitiesFake is the bureaucracy of the entities in miniature: one
// row of each of the four sections, one row of another kind that the use
// case leaves out with its count, the bases cover and the hub of grants.
func sportsEntitiesFake() *fakeSports {
	ret := sportsScreenRetrieved()
	return &fakeSports{
		tramiteRows: []depweb.TramitePlazo{
			{Title: "Reservas de temporada de entidades deportivas", URL: "https://www.alicante.es/es/tramites/reservas", Plazo: "De 1 Sep 2026 hasta 30 Sep 2026", From: "2026-09-01", To: "2026-09-30", For: []string{"entidades"}},
			{Title: "Organización de eventos deportivos", URL: "https://www.alicante.es/es/tramites/eventos", For: []string{"entidades"}},
			{Title: "Campus deportivos municipales", URL: "https://www.alicante.es/es/tramites/campus", Plazo: "De 1 May 2026 hasta 31 May 2026", From: "2026-05-01", To: "2026-05-31"},
			{Title: "Subvenciones a clubes deportivos", URL: "https://www.alicante.es/es/tramites/subvenciones", Plazo: "De 1 Mar 2026 hasta 31 Mar 2026", From: "2026-03-01", To: "2026-03-31"},
			{Title: "Inscripción escolar 2026", URL: "https://www.alicante.es/es/tramites/escolar"},
		},
		tramiteRowsAt: ret,
		bases: depweb.BasesReservas{
			Title:       "Bases para el registro del trámite de solicitud de reservas de temporada",
			Season:      "2026/2027",
			Sections:    []string{"1. Objeto", "2. Destinatarios"},
			PDFURL:      depweb.BasesReservasURL,
			RetrievedAt: ret,
		},
		hub: depweb.SubvencionesHub{
			Title:       "Subvenciones en el ámbito del deporte",
			Grants:      []depweb.HubGrant{{Label: "Subvenciones Élite", URL: "https://www.alicante.es/es/contenidos/subvenciones-elite"}},
			PageURL:     depweb.SubvencionesHubURL,
			RetrievedAt: ret,
		},
	}
}

// TestCalendarioScreenListsTheSeasonTimeline: the row `calendario` renders
// the CLI timeline facts — date span, title, kind and audience, literal
// text and link — with the meta note and the notice, and each entry is a
// leaf of the listing.
func TestCalendarioScreenListsTheSeasonTimeline(t *testing.T) {
	fake := sportsCalendarFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "calendario")
	if err != nil {
		t.Fatalf("loading calendario: %v", err)
	}
	if node.Title != "Calendario de la temporada · 3 ventanas" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") || !strings.Contains(node.Note, "leído: 2026-12-15T10:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.activitiesQ) != 1 || len(fake.tramitesQ) != 1 {
		t.Errorf("calendar queries = %d activities, %d trámites, want one of each", len(fake.activitiesQ), len(fake.tramitesQ))
	}
	for _, want := range []string{
		"1  2026-09-14 → 2026-09-19  Preinscripción online",
		"preinscripcion · personas",
		"Preinscripción online: del 14 de septiembre al 19 de septiembre de 2026",
		"2  2026-09-25  Pago de la actividad",
		"pago · todos",
		"3  2026-10-01 → 2026-12-19  Deporte Escolar: calendarios y clasificaciones",
		"tramite · menores",
		"De 1 Oct 2026 hasta 19 Dic 2026",
		"https://www.alicante.es/es/tramites/deporte-escolar",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the calendar screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the timeline rendered as lines", len(node.Items))
	}
	if !strings.Contains(nodeText(node), "Las ventanas de la temporada salen de la página de actividades deportivas municipales") {
		t.Errorf("the calendar screen lost the sources notice: %q", nodeText(node))
	}
}

// TestCalendarioScreenSpansWithoutDatesAndDefaultAudience: an entry with
// only an end date says «hasta» it and an entry with no dates says «sin
// fecha»; an entry that names no audience is for everyone, as the CLI
// renders it.
func TestCalendarioScreenSpansWithoutDatesAndDefaultAudience(t *testing.T) {
	to := "2026-10-05"
	node := sportsCalendarNode(app.SportsCalendarResult{
		Entries: []app.SportsCalendarEntry{
			{Kind: "vacantes", Title: "Vacantes de adultos", To: &to, URL: "https://www.alicante.es/es/contenidos/actividades"},
			{Kind: "tramite", Title: "Trámite sin fecha publicada", URL: "https://www.alicante.es/es/tramites/x"},
		},
	})
	for _, want := range []string{
		"1  hasta 2026-10-05  Vacantes de adultos",
		"vacantes · todos",
		"2  sin fecha  Trámite sin fecha publicada",
		"tramite · todos",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the calendar screen lost the line %q:\n%q", want, node.Lines)
		}
	}
}

// TestCalendarioScreenEmptyState: a timeline with no entries says so
// honestly and keeps the sources notice.
func TestCalendarioScreenEmptyState(t *testing.T) {
	ret := sportsScreenRetrieved()
	fake := &fakeSports{
		activities: depweb.ActivitiesCalendar{RetrievedAt: ret},
		tramites:   depweb.TramitesCalendar{RetrievedAt: ret},
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "calendario")
	if err != nil {
		t.Fatalf("loading calendario: %v", err)
	}
	if node.Title != "Calendario de la temporada · 0 ventanas" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin fechas con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest sentence of the CLI", node.Lines)
	}
	if !strings.Contains(nodeText(node), "Las ventanas de la temporada salen de la página") {
		t.Errorf("the empty calendar lost the sources notice: %q", nodeText(node))
	}
}

// TestCalendarioScreenPropagatesErrors: a failing activities page and a
// failing listing answer with the error of the use case.
func TestCalendarioScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("calendar boom")
	cases := []struct {
		name string
		fake *fakeSports
	}{
		{"activities", &fakeSports{activitiesErr: boom}},
		{"tramites", &fakeSports{tramitesErr: boom}},
	}
	for _, tc := range cases {
		a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(tc.fake))
		node, err := loadKey(t, a, "calendario")
		if !errors.Is(err, boom) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, boom)
		}
		if node.Title != "Calendario" {
			t.Errorf("%s: error title = %q, want %q", tc.name, node.Title, "Calendario")
		}
	}
}

// TestCursosScreenListsTheCatalogueAndPrices: the row `cursos` renders the
// facts of the CLI catalogue — the season header with the count, each
// activity with its family, level, age phrase, description and PDF link,
// the price table without bonification — with the meta note and notice.
func TestCursosScreenListsTheCatalogueAndPrices(t *testing.T) {
	fake := sportsCoursesFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "cursos")
	if err != nil {
		t.Fatalf("loading cursos: %v", err)
	}
	if node.Title != "Actividades deportivas municipales · temporada 2026-2027 · 2 actividades" {
		t.Errorf("title = %q, want the CLI header with the season and the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") || !strings.Contains(node.Note, "leído: 2026-12-15T10:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.coursesQ) != 1 {
		t.Errorf("catalogue queries = %d, want one polite fetch", len(fake.coursesQ))
	}
	for _, want := range []string{
		"1  Natación infantil",
		"acuaticas · nivel Infantil · de 6 a 12 años",
		"Actividad de natación para niños.",
		"https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf",
		"2  Pádel iniciación",
		"fisicas",
		"Actividad de pádel para empezar.",
		"https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actividades_fisicas.pdf",
		"Precios sin bonificar (calendario de gradas):",
		"  acuatica · LUNES Y MIÉRCOLES · 8 sesiones: 24.50 €",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the catalogue screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the catalogue rendered as lines", len(node.Items))
	}
	if !strings.Contains(nodeText(node), "El catálogo sale de los PDF que enlaza la página de actividades deportivas municipales") {
		t.Errorf("the catalogue screen lost the sources notice: %q", nodeText(node))
	}
}

// TestNatacionScreenFiltersTheAquaticFamily: the row `natacion` is the same
// catalogue with the aquatic family fixed, so the physical activity is not
// served and the header counts one actividad.
func TestNatacionScreenFiltersTheAquaticFamily(t *testing.T) {
	fake := sportsCoursesFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "natacion")
	if err != nil {
		t.Fatalf("loading natacion: %v", err)
	}
	if node.Title != "Actividades deportivas municipales · temporada 2026-2027 · 1 actividad" {
		t.Errorf("title = %q, want the CLI header with one actividad", node.Title)
	}
	for _, want := range []string{
		"1  Natación infantil",
		"acuaticas · nivel Infantil · de 6 a 12 años",
		"  acuatica · LUNES Y MIÉRCOLES · 8 sesiones: 24.50 €",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the swim screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if strings.Contains(nodeText(node), "Pádel iniciación") {
		t.Errorf("the swim screen served the physical activity: %q", nodeText(node))
	}
}

// TestCursosScreenEmptyState: an empty catalogue says so honestly on both
// rows and keeps the sources notice.
func TestCursosScreenEmptyState(t *testing.T) {
	fake := &fakeSports{courses: depweb.CoursesCatalog{RetrievedAt: sportsScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	for _, key := range []string{"cursos", "natacion"} {
		node, err := loadKey(t, a, key)
		if err != nil {
			t.Fatalf("loading %s: %v", key, err)
		}
		if node.Title != "Actividades deportivas municipales · 0 actividades" {
			t.Errorf("%s: title = %q, want the count at zero", key, node.Title)
		}
		if !hasLine(node.Lines, "Sin actividades con los filtros indicados.") {
			t.Errorf("%s: empty lines = %q, want the honest sentence of the CLI", key, node.Lines)
		}
		if !strings.Contains(nodeText(node), "El catálogo sale de los PDF") {
			t.Errorf("%s: the empty catalogue lost the sources notice: %q", key, nodeText(node))
		}
	}
}

// TestCursosScreenPropagatesErrors: a failing catalogue answers with the
// error of the use case on both rows.
func TestCursosScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("catalogue boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(&fakeSports{coursesErr: boom}))

	cursos, err := loadKey(t, a, "cursos")
	if !errors.Is(err, boom) {
		t.Fatalf("cursos error = %v, want %v", err, boom)
	}
	if cursos.Title != "Cursos" {
		t.Errorf("cursos error title = %q, want %q", cursos.Title, "Cursos")
	}

	natacion, err := loadKey(t, a, "natacion")
	if !errors.Is(err, boom) {
		t.Fatalf("natacion error = %v, want %v", err, boom)
	}
	if natacion.Title != "Natación" {
		t.Errorf("natacion error title = %q, want %q", natacion.Title, "Natación")
	}
}

// TestPistaScreenOffersTheFiveSections: the row `pista` is a menu of the
// five sections the use case answers, each with its hint and its screen;
// opening the menu fetches nothing.
func TestPistaScreenOffersTheFiveSections(t *testing.T) {
	fake := sportsTrackFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	menu, err := loadKey(t, a, "pista")
	if err != nil {
		t.Fatalf("loading pista: %v", err)
	}
	if menu.Title != "Pista de atletismo · secciones" {
		t.Errorf("title = %q, want the menu of the sections", menu.Title)
	}
	labels := []string{"status", "hours", "rules", "tickets", "closures"}
	if len(menu.Items) != len(labels) {
		t.Fatalf("items = %d, want the five sections", len(menu.Items))
	}
	for i, label := range labels {
		if menu.Items[i].Label != label {
			t.Errorf("item %d label = %q, want %q", i, menu.Items[i].Label, label)
		}
		if menu.Items[i].Hint == "" {
			t.Errorf("item %d (%s) has no hint", i, label)
		}
		if menu.Items[i].Next == nil {
			t.Errorf("item %d (%s) has no screen", i, label)
		}
	}
	if len(fake.trackQ) != 0 || len(fake.protocolQ) != 0 {
		t.Errorf("menu fetched %d fichas and %d protocols, want no fetch before a section is opened", len(fake.trackQ), len(fake.protocolQ))
	}
}

// openPista opens one section of the track menu through the loader.
func openPista(t *testing.T, a *app.App, index int) (tui.Node, error) {
	t.Helper()
	menu, err := loadKey(t, a, "pista")
	if err != nil {
		t.Fatalf("loading pista: %v", err)
	}
	if len(menu.Items) != 5 {
		t.Fatalf("pista menu items = %d, want the five sections", len(menu.Items))
	}
	return menu.Items[index].Next(context.Background())
}

// TestPistaStatusScreenRendersScheduleNoticeAndProtocol: the status section
// renders the sheet facts the CLI renders — name, address, period, published
// schedule, the source notice with its date and the protocol link — and the
// honest notice that open_now is never calculated.
func TestPistaStatusScreenRendersScheduleNoticeAndProtocol(t *testing.T) {
	fake := sportsTrackFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := openPista(t, a, 0)
	if err != nil {
		t.Fatalf("opening status: %v", err)
	}
	if node.Title != "Estadio de Atletismo Joaquín Villar · status" {
		t.Errorf("title = %q, want the sheet name and the section", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") || !strings.Contains(node.Note, "leído: 2026-12-15T10:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.trackQ) != 1 {
		t.Errorf("ficha queries = %d, want one polite fetch", len(fake.trackQ))
	}
	if len(fake.protocolQ) != 0 {
		t.Errorf("protocol queries = %d, want none for the status section", len(fake.protocolQ))
	}
	for _, want := range []string{
		"Dirección: Calle Foguerer Romeu Zarandieta, 2",
		"Periodo del horario: general (10-01 → 06-15)",
		"Horario publicado:",
		"  Lunes a viernes: 8:00 a 23:00",
		"  Sábados: 9:00 a 14:00",
		"Aviso de la fuente:",
		"  (a partir del 2026-07-13)",
		"  El aforo del gimnasio queda limitado.",
		"Protocolo de uso: https://www.alicante.es/sites/default/files/documentos/protocolo-uso.pdf",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the status screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "La fuente no publica el estado de apertura en vivo de la pista: open_now es null y no se calcula") {
		t.Errorf("the status screen lost the open-now notice: %q", nodeText(node))
	}
}

// TestPistaHoursScreenRendersThePublishedSchedule: the hours section
// renders the same sheet facts and the honest notice that the source
// publishes no separate summer schedule.
func TestPistaHoursScreenRendersThePublishedSchedule(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(sportsTrackFake()))

	node, err := openPista(t, a, 1)
	if err != nil {
		t.Fatalf("opening hours: %v", err)
	}
	if node.Title != "Estadio de Atletismo Joaquín Villar · hours" {
		t.Errorf("title = %q, want the sheet name and the section", node.Title)
	}
	if !hasLine(node.Lines, "  Lunes a viernes: 8:00 a 23:00") {
		t.Errorf("the hours screen lost the published schedule: %q", node.Lines)
	}
	if !strings.Contains(nodeText(node), "la fuente no publica un horario de verano propio ni el estado de apertura en vivo") {
		t.Errorf("the hours screen lost its honest notice: %q", nodeText(node))
	}
}

// TestPistaRulesScreenRendersTheProtocolSections: the rules section renders
// each protocol block the CLI renders with its title, the published protocol
// day and the notice that the alta is in person.
func TestPistaRulesScreenRendersTheProtocolSections(t *testing.T) {
	fake := sportsTrackFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := openPista(t, a, 2)
	if err != nil {
		t.Fatalf("opening rules: %v", err)
	}
	if node.Title != "Estadio de Atletismo Joaquín Villar · rules" {
		t.Errorf("title = %q, want the sheet name and the section", node.Title)
	}
	if len(fake.protocolQ) != 1 {
		t.Errorf("protocol queries = %d, want one polite fetch", len(fake.protocolQ))
	}
	for _, want := range []string{
		"Usos:",
		"  Atletismo y entrenamiento.",
		"Personas usuarias:",
		"  Personas usuarias del estadio.",
		"Acceso:",
		"  Entrada con abono o entrada de un uso.",
		"Puntos de tramitación (el alta es presencial):",
		"  Oficina Central de la Concejalía de Deportes.",
		"Normas de la pista:",
		"  Respetar las calles asignadas.",
		"Gimnasio: personas usuarias:",
		"  Mayores de 16 años.",
		"Gimnasio: normas:",
		"  Usar toalla.",
		"Gimnasio: notas:",
		"  El aforo del gimnasio es limitado.",
		"Protocolo de uso vigente a partir del 2026-04-01",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the rules screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "Las normas y el registro se citan del protocolo de uso vigente con su fecha") {
		t.Errorf("the rules screen lost the protocol notice: %q", nodeText(node))
	}
}

// TestPistaTicketsScreenRendersTheTariff: the tickets section renders the
// protocol tariff the CLI renders — entry, abonos and expiry, bonifications
// verbatim, the entities note and the sign-up and purchase handoffs.
func TestPistaTicketsScreenRendersTheTariff(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(sportsTrackFake()))

	node, err := openPista(t, a, 3)
	if err != nil {
		t.Fatalf("opening tickets: %v", err)
	}
	if node.Title != "Estadio de Atletismo Joaquín Villar · tickets" {
		t.Errorf("title = %q, want the sheet name and the section", node.Title)
	}
	for _, want := range []string{
		"Entrada de un uso: 2.50 €",
		"Abonos:",
		"  10 usos: 20.00 €",
		"  Caducidad: 9 meses",
		"Bonificación del 50 %: personas empadronadas en Alicante",
		"  Padrón municipal vigente.",
		"Las entidades no pueden utilizar la plataforma de compra de entradas en línea.",
		"Alta de persona usuaria: https://www.alicante.es/es/tramites/alta-usuario-deportes",
		"Compra de entradas y abonos (la entrada es tuya): https://w2.alicante.es/ciudadano/",
		"Protocolo de uso vigente a partir del 2026-04-01",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the tickets screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "Los precios y las bonificaciones se citan tal cual el protocolo de uso vigente, con su fecha: el programa no concluye elegibilidad.") {
		t.Errorf("the tickets screen lost the notice: %q", nodeText(node))
	}
}

// TestPistaClosuresScreenSaysTheSourcePublishesNone: the closures section
// is the honest empty state of the track: the source publishes no closures
// and the screen says so instead of inventing one.
func TestPistaClosuresScreenSaysTheSourcePublishesNone(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(sportsTrackFake()))

	node, err := openPista(t, a, 4)
	if err != nil {
		t.Fatalf("opening closures: %v", err)
	}
	if node.Title != "Estadio de Atletismo Joaquín Villar · closures" {
		t.Errorf("title = %q, want the sheet name and the section", node.Title)
	}
	if !hasLine(node.Lines, "La fuente no publica cierres de la pista.") {
		t.Errorf("the closures screen lost the honest sentence: %q", node.Lines)
	}
	if !strings.Contains(nodeText(node), "La fuente no publica cierres de la pista por competición u obras") {
		t.Errorf("the closures screen lost the notice: %q", nodeText(node))
	}
}

// TestPistaSectionsPropagateErrors: a failing sheet and a failing protocol
// answer with the error of the use case and the name of the section asked.
func TestPistaSectionsPropagateErrors(t *testing.T) {
	boom := errors.New("track boom")

	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(&fakeSports{trackFichaErr: boom}))
	node, err := openPista(t, a, 0)
	if !errors.Is(err, boom) {
		t.Fatalf("status error = %v, want %v", err, boom)
	}
	if node.Title != "status" {
		t.Errorf("status error title = %q, want %q", node.Title, "status")
	}

	fake := sportsTrackFake()
	fake.protocolErr = boom
	a = app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))
	node, err = openPista(t, a, 2)
	if !errors.Is(err, boom) {
		t.Fatalf("rules error = %v, want %v", err, boom)
	}
	if node.Title != "rules" {
		t.Errorf("rules error title = %q, want %q", node.Title, "rules")
	}
}

// TestPistaSectionHelperSkipsEmptyBlocksAndFoldsBreaks: a protocol block
// with no published lines renders nothing, and a published line folds the
// interior breaks the way the CLI readable render does.
func TestPistaSectionHelperSkipsEmptyBlocksAndFoldsBreaks(t *testing.T) {
	if lines := sportsTrackSectionLines("Usos", nil); lines != nil {
		t.Errorf("empty block lines = %q, want none", lines)
	}
	got := sportsTrackSectionLines("Usos", []string{"Uno.\nDos."})
	if len(got) != 3 || got[0] != "" || got[1] != "Usos:" || got[2] != "  Uno. Dos." {
		t.Errorf("block lines = %q, want the blank, the title and the folded line", got)
	}
}

// TestEntidadesScreenListsTheSectionsBasesAndHub: the row `entidades`
// renders the CLI table — the four sections with the plazo and link of each
// trámite, the bases cover with its index and PDF, the hub of grants — plus
// the meta note and the notice, and leaves out the rows of other kinds.
func TestEntidadesScreenListsTheSectionsBasesAndHub(t *testing.T) {
	fake := sportsEntitiesFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "entidades")
	if err != nil {
		t.Fatalf("loading entidades: %v", err)
	}
	if node.Title != "Entidades deportivas · 4 trámites" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") || !strings.Contains(node.Note, "leído: 2026-12-15T10:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.rowsQ) != 1 {
		t.Errorf("listing queries = %d, want one polite fetch", len(fake.rowsQ))
	}
	if len(fake.basesQ) != 1 || len(fake.hubQ) != 1 {
		t.Errorf("bases queries = %d, hub queries = %d, want one polite fetch of each", len(fake.basesQ), len(fake.hubQ))
	}
	for _, want := range []string{
		"Reservas de temporada:",
		"  · Reservas de temporada de entidades deportivas",
		"    Plazo: De 1 Sep 2026 hasta 30 Sep 2026",
		"    https://www.alicante.es/es/tramites/reservas",
		"  Bases de la temporada 2026/2027: Bases para el registro del trámite de solicitud de reservas de temporada",
		"    1. Objeto",
		"    2. Destinatarios",
		"    " + depweb.BasesReservasURL,
		"Eventos:",
		"  · Organización de eventos deportivos",
		"    https://www.alicante.es/es/tramites/eventos",
		"Campus:",
		"  · Campus deportivos municipales",
		"    Plazo: De 1 May 2026 hasta 31 May 2026",
		"    https://www.alicante.es/es/tramites/campus",
		"Subvenciones y ayudas:",
		"  · Subvenciones a clubes deportivos",
		"    Plazo: De 1 Mar 2026 hasta 31 Mar 2026",
		"    https://www.alicante.es/es/tramites/subvenciones",
		"  Hub de subvenciones: Subvenciones en el ámbito del deporte",
		"    · Subvenciones Élite",
		"      https://www.alicante.es/es/contenidos/subvenciones-elite",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the entities screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the table rendered as lines", len(node.Items))
	}
	text := nodeText(node)
	if strings.Contains(text, "Inscripción escolar 2026") {
		t.Errorf("the entities screen served a trámite of another kind: %q", text)
	}
	if !strings.Contains(text, "Los plazos y los enlaces salen del listado de trámites de la Concejalía de Deportes") {
		t.Errorf("the entities screen lost the notice: %q", text)
	}
	if !strings.Contains(text, "El listado publica además 1 trámites que no son de estas cuatro secciones") {
		t.Errorf("the entities screen lost the count of the rows left out: %q", text)
	}
}

// TestEntidadesScreenEmptyState: an answer with no trámites, no bases and
// no hub says so honestly and keeps the meta note and the notice.
func TestEntidadesScreenEmptyState(t *testing.T) {
	notice := "aviso de prueba"
	node := sportsEntitiesNode(app.SportsEntitiesResult{
		Meta: output.Meta{Source: "SRC-DEP-WEB", RetrievedAt: "2026-12-15T10:00:00+01:00", Notice: &notice},
	})
	if node.Title != "Entidades deportivas · 0 trámites" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "La fuente no devolvió trámites de entidades.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), notice) {
		t.Errorf("the empty entities screen lost the notice: %q", nodeText(node))
	}
}

// TestEntidadesScreenPropagatesErrors: a failing listing answers with the
// error of the use case.
func TestEntidadesScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("entities boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(&fakeSports{rowsErr: boom}))

	node, err := loadKey(t, a, "entidades")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Entidades" {
		t.Errorf("error title = %q, want %q", node.Title, "Entidades")
	}
}

// ---------- deportes (TUI-07B) ----------

// sportsBoolPtr and sportsIntPtr build the optional fields the dep-web
// captures publish, for the fixtures of the screens below.
func sportsBoolPtr(v bool) *bool { return &v }
func sportsIntPtr(v int) *int    { return &v }
func strPtr(v string) *string    { return &v }

// sportsFacilitiesFake is the guide of facilities in miniature: a pool
// whose ficha links the hours news and speaks of online reservation, and a
// pavilion with neither schedule nor reservation facts.
func sportsFacilitiesFake() *fakeSports {
	ret := sportsScreenRetrieved()
	return &fakeSports{
		guide: depweb.Guide{
			Entries: []depweb.GuideEntry{
				{Slug: "piscina-municipal-monte-tossal", Title: "Piscina Municipal Monte Tossal"},
				{Slug: "pabellon-municipal-san-blas", Title: "Pabellón Municipal San Blas"},
			},
			SourceURL:   depweb.GuideURL,
			RetrievedAt: ret,
		},
		fichas: map[string]depweb.Ficha{
			"piscina-municipal-monte-tossal": {
				Slug:             "piscina-municipal-monte-tossal",
				Title:            "Piscina Municipal Monte Tossal",
				Kind:             "Piscinas",
				KindPath:         "Instalaciones deportivas › Piscinas",
				Address:          "Calle Foguerer Romeu Zarandieta, 2",
				Schedule:         []string{"Lunes a viernes: 8:00 a 22:00"},
				ScheduleURL:      "https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4",
				ReservableOnline: sportsBoolPtr(true),
				ReservationText:  "Reserva en línea en la plataforma de gestiones.",
				RetrievedAt:      ret,
			},
			"pabellon-municipal-san-blas": {
				Slug:        "pabellon-municipal-san-blas",
				Title:       "Pabellón Municipal San Blas",
				Kind:        "Pabellones",
				KindPath:    "Instalaciones deportivas › Pabellones",
				Address:     "Avenida de la Universidad, 1",
				RetrievedAt: ret,
			},
		},
		hoursNews: depweb.HoursNews{
			Entries: []depweb.HoursEntry{{
				Facility:      "PISCINA MUNICIPAL MONTE TOSSAL",
				Space:         "PISCINA INTERIOR",
				Days:          "Lunes a viernes",
				Ranges:        []string{"08:00-22:00"},
				Raw:           "Lunes a viernes: 08:00-22:00",
				EffectiveDate: "2026-06-01",
			}},
			RetrievedAt: ret,
		},
	}
}

// sportsAccountFake is the sign-up trámite in miniature: the platform
// handoff, what it allows, the entities exclusion, two in-person points,
// the documentation and the clubs rule.
func sportsAccountFake() *fakeSports {
	ret := sportsScreenRetrieved()
	return &fakeSports{account: depweb.Account{
		PlatformURL:      "https://w2.alicante.es/ciudadano/",
		Allows:           []string{"Inscripción en actividades y cursos deportivos.", "Reserva de instalaciones deportivas."},
		EntitiesExcluded: "La aplicación no está habilitada para entidades deportivas.",
		Points:           []string{"Oficina Central de la Concejalía de Deportes.", "Centro de Deportes Monte Tossal."},
		Documentation:    []string{"Persona adulta: DNI o NIE.", "Menor: documento del padre, madre o tutor y acreditación de filiación."},
		ClubsNote:        "Los clubes y entidades deben dirigirse a las oficinas centrales.",
		SourceURL:        depweb.AccountURL,
		RetrievedAt:      ret,
	}}
}

// sportsPricesFake is the price ordinance in miniature: its identity, two
// bonifications (one with percentage and empadronamiento, one without
// either) and one tariff block.
func sportsPricesFake() *fakeSports {
	ret := sportsScreenRetrieved()
	return &fakeSports{pricesNorm: depweb.PricesNorm{
		Identity: depweb.NormaIdentity{
			Title:     "Ordenanza reguladora del precio público por utilización de instalaciones deportivas municipales",
			Approved:  "Pleno de 30 de octubre de 2025",
			Published: "BOP nº 233, de 4 de diciembre de 2025",
			PageURL:   depweb.OrdenanzaPageURL,
			PDFURL:    depweb.OrdenanzaPDFURL,
		},
		Bonifications: []depweb.NormaBonification{
			{Text: "Personas empadronadas en Alicante: 50 % de descuento.", Percent: sportsIntPtr(50), RequiresTown: true},
			{Text: "Personas con licencia federativa por club."},
		},
		Tariff:      []depweb.NormaTariffBlock{{Heading: "I. Pista de atletismo", Text: "Entrada de un uso: 2,50 €."}},
		RetrievedAt: ret,
	}}
}

// sportsRefundFake is the refund regime in miniature: the identity of both
// norms and one rule of each, cited article by article.
func sportsRefundFake() *fakeSports {
	ret := sportsScreenRetrieved()
	return &fakeSports{refundNorm: depweb.RefundNorm{
		Ordenanza: depweb.NormaIdentity{
			Title:     "Ordenanza reguladora del precio público por utilización de instalaciones deportivas municipales",
			Published: "BOP nº 233, de 4 de diciembre de 2025",
			PageURL:   depweb.OrdenanzaPageURL,
			PDFURL:    depweb.OrdenanzaPDFURL,
		},
		Reglamento: depweb.NormaIdentity{
			Title:     "Reglamento de uso de las instalaciones deportivas municipales",
			Published: "BOP nº 20, de 31 de enero de 2022",
			PageURL:   depweb.ReglamentoPageURL,
			PDFURL:    depweb.ReglamentoPDFURL,
		},
		Rules: []depweb.RefundRule{
			{Document: "reglamento", Article: "12", Text: "La baja se solicita antes del inicio de la actividad.", URL: depweb.ReglamentoPDFURL},
			{Document: "ordenanza", Article: "C.1", Text: "Devolución del precio público cuando no se presta el servicio.", URL: depweb.OrdenanzaPDFURL},
		},
		RetrievedAt: ret,
	}}
}

// TestInstalacionesScreenListsTheFacilities: the row `instalaciones`
// renders the CLI facts of the guide — count, name, type, address, the
// published schedule, the structured hours of the news with their effective
// date and the reservation facts — with the meta note; the facilities are
// leaves of the listing.
func TestInstalacionesScreenListsTheFacilities(t *testing.T) {
	fake := sportsFacilitiesFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "instalaciones")
	if err != nil {
		t.Fatalf("loading instalaciones: %v", err)
	}
	if node.Title != "Instalaciones deportivas · 2 instalaciones" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") || !strings.Contains(node.Note, "leído: 2026-12-15T10:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.guideQ) != 1 {
		t.Errorf("guide queries = %d, want one polite fetch", len(fake.guideQ))
	}
	if len(fake.facilityQ) != 2 {
		t.Errorf("ficha queries = %d, want one per guide row", len(fake.facilityQ))
	}
	if len(fake.hoursQ) != 1 {
		t.Errorf("hours news queries = %d, want one polite fetch", len(fake.hoursQ))
	}
	for _, want := range []string{
		"1  Piscina Municipal Monte Tossal",
		"Tipo: Instalaciones deportivas › Piscinas",
		"Dirección: Calle Foguerer Romeu Zarandieta, 2",
		"Horario: Lunes a viernes: 8:00 a 22:00",
		"Horario: Lunes a viernes: 08:00-22:00 (desde el 2026-06-01) — PISCINA INTERIOR",
		"Horario publicado en: https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4",
		"Reserva: La ficha habla de reserva en línea",
		"Reserva: Reserva en línea en la plataforma de gestiones.",
		"2  Pabellón Municipal San Blas",
		"Tipo: Instalaciones deportivas › Pabellones",
		"Dirección: Avenida de la Universidad, 1",
		"Horario: la ficha no publica horario",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the facilities screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the guide rendered as lines", len(node.Items))
	}
	if strings.Contains(nodeText(node), "Reserva: La ficha no dice si se reserva en línea") {
		t.Errorf("a ficha with no reservation facts rendered a reservation line: %q", nodeText(node))
	}
}

// TestInstalacionesScreenCapsTheListAtListLimit: the screen asks for the
// guide with the shared limit, so the listing never shows more facilities
// than listLimit.
func TestInstalacionesScreenCapsTheListAtListLimit(t *testing.T) {
	ret := sportsScreenRetrieved()
	fake := &fakeSports{fichas: map[string]depweb.Ficha{}}
	fake.guide.RetrievedAt = ret
	for i := 0; i < listLimit+5; i++ {
		slug := fmt.Sprintf("instalacion-%d", i)
		fake.guide.Entries = append(fake.guide.Entries, depweb.GuideEntry{Slug: slug, Title: fmt.Sprintf("Instalación %d", i)})
		fake.fichas[slug] = depweb.Ficha{Slug: slug, Title: fmt.Sprintf("Instalación %d", i), RetrievedAt: ret}
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "instalaciones")
	if err != nil {
		t.Fatalf("loading instalaciones: %v", err)
	}
	if node.Title != fmt.Sprintf("Instalaciones deportivas · %d instalaciones", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if !hasLine(node.Lines, fmt.Sprintf("%d  Instalación %d", listLimit, listLimit-1)) {
		t.Errorf("the facilities screen lost the last facility kept under the limit:\n%q", node.Lines)
	}
	if hasLine(node.Lines, fmt.Sprintf("%d  Instalación %d", listLimit+1, listLimit)) {
		t.Errorf("the facilities screen served a facility past the limit:\n%q", node.Lines)
	}
}

// TestInstalacionesScreenEmptyState: an empty guide says so honestly and
// keeps the meta note; the notice renders when the use case carries one.
func TestInstalacionesScreenEmptyState(t *testing.T) {
	fake := &fakeSports{guide: depweb.Guide{RetrievedAt: sportsScreenRetrieved(), SourceURL: depweb.GuideURL}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))
	node, err := loadKey(t, a, "instalaciones")
	if err != nil {
		t.Fatalf("loading instalaciones: %v", err)
	}
	if node.Title != "Instalaciones deportivas · 0 instalaciones" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin instalaciones con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest sentence of the CLI", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}

	notice := "La fuente no publica el estado de apertura en vivo de las instalaciones"
	withNotice := sportsFacilitiesNode(app.SportsFacilitiesResult{
		Meta: output.Meta{Source: "SRC-DEP-WEB", Notice: &notice},
	})
	if !hasLine(withNotice.Lines, notice) {
		t.Errorf("the facilities screen lost the notice of the use case:\n%q", withNotice.Lines)
	}
}

// TestInstalacionesScreenReservationBranchWithoutOnlineBooking: a ficha that
// says the reservation goes through the offices renders that answer, the
// same words the CLI prints.
func TestInstalacionesScreenReservationBranchWithoutOnlineBooking(t *testing.T) {
	node := sportsFacilitiesNode(app.SportsFacilitiesResult{
		Facilities: []app.SportsFacility{{
			Name:             "Pabellón de prueba",
			ReservableOnline: sportsBoolPtr(false),
			ScheduleURL:      strPtr("https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4"),
		}},
	})
	for _, want := range []string{
		"Reserva: La ficha no ofrece reserva en línea: la reserva va por las oficinas",
		"Horario publicado en: https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the facilities screen lost the line %q:\n%q", want, node.Lines)
		}
	}
}

// TestInstalacionesScreenPropagatesErrors: a failing guide, ficha and hours
// news answer with the error of the use case.
func TestInstalacionesScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("facilities boom")
	failingHours := sportsFacilitiesFake()
	failingHours.hoursErr = boom
	cases := []struct {
		name string
		fake *fakeSports
	}{
		{"guide", &fakeSports{guideErr: boom}},
		{"ficha", &fakeSports{guide: sportsFacilitiesFake().guide, facilityErr: boom}},
		{"hours", failingHours},
	}
	for _, tc := range cases {
		a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(tc.fake))
		node, err := loadKey(t, a, "instalaciones")
		if !errors.Is(err, boom) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, boom)
		}
		if node.Title != "Instalaciones" {
			t.Errorf("%s: error title = %q, want %q", tc.name, node.Title, "Instalaciones")
		}
	}
}

// TestCuentaScreenRendersTheSignupHandoff: the row `cuenta` renders the
// platform handoff (never opened here), what it allows, the entities
// exclusion, the in-person points with their count, the documentation and
// the clubs rule, with the meta note; the screen is a leaf.
func TestCuentaScreenRendersTheSignupHandoff(t *testing.T) {
	fake := sportsAccountFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "cuenta")
	if err != nil {
		t.Fatalf("loading cuenta: %v", err)
	}
	if node.Title != "Alta como persona usuaria de la Concejalía de Deportes" {
		t.Errorf("title = %q, want the CLI heading", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") || !strings.Contains(node.Note, "leído: 2026-12-15T10:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.accountQ) != 1 {
		t.Errorf("account queries = %d, want one polite fetch", len(fake.accountQ))
	}
	for _, want := range []string{
		"Plataforma de gestiones (la entrada es tuya): https://w2.alicante.es/ciudadano/",
		"La plataforma permite:",
		"  Inscripción en actividades y cursos deportivos.",
		"  Reserva de instalaciones deportivas.",
		"La aplicación no está habilitada para entidades deportivas.",
		"Puntos de tramitación (el alta se hace en persona): 2",
		"  Oficina Central de la Concejalía de Deportes.",
		"  Centro de Deportes Monte Tossal.",
		"Documentación a presentar:",
		"  Persona adulta: DNI o NIE.",
		"  Menor: documento del padre, madre o tutor y acreditación de filiación.",
		"Clubes y entidades: Los clubes y entidades deben dirigirse a las oficinas centrales.",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the account screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the account rendered as lines", len(node.Items))
	}
}

// TestCuentaScreenEmptyState: an account answer with no published facts
// says so honestly and keeps the meta note.
func TestCuentaScreenEmptyState(t *testing.T) {
	fake := &fakeSports{account: depweb.Account{RetrievedAt: sportsScreenRetrieved(), SourceURL: depweb.AccountURL}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))
	node, err := loadKey(t, a, "cuenta")
	if err != nil {
		t.Fatalf("loading cuenta: %v", err)
	}
	if node.Title != "Alta como persona usuaria de la Concejalía de Deportes" {
		t.Errorf("title = %q, want the CLI heading", node.Title)
	}
	if !hasLine(node.Lines, "La ficha del trámite no publica los datos del alta.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
}

// TestCuentaScreenNoticeRenders: an account answer with Meta.Notice set
// renders the notice line after the body, as the facilities screen does.
func TestCuentaScreenNoticeRenders(t *testing.T) {
	notice := "La plataforma es un handoff: la pantalla no la abre ni la lee"
	node := sportsAccountNode(app.SportsAccountResult{
		Meta: output.Meta{Source: "SRC-DEP-WEB", Notice: &notice},
	})
	if !hasLine(node.Lines, notice) {
		t.Errorf("the account screen lost the notice of the use case:\n%q", node.Lines)
	}
}

// TestCuentaScreenPropagatesErrors: a failing trámite sheet answers with the
// error of the use case.
func TestCuentaScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("account boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(&fakeSports{accountErr: boom}))
	node, err := loadKey(t, a, "cuenta")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Cuenta" {
		t.Errorf("error title = %q, want %q", node.Title, "Cuenta")
	}
}

// TestPreciosScreenCitesTheOrdinance: the row `precios` cites the ordinance
// verbatim — identity and references, the bonifications with percentage and
// empadronamiento, the tariff blocks — with the meta note and the notice of
// the use case, and concludes no eligibility.
func TestPreciosScreenCitesTheOrdinance(t *testing.T) {
	fake := sportsPricesFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "precios")
	if err != nil {
		t.Fatalf("loading precios: %v", err)
	}
	if node.Title != "Ordenanza reguladora del precio público por utilización de instalaciones deportivas municipales" {
		t.Errorf("title = %q, want the title of the ordinance", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") || !strings.Contains(node.Note, "leído: 2026-12-15T10:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.pricesQ) != 1 {
		t.Errorf("prices queries = %d, want one polite fetch", len(fake.pricesQ))
	}
	for _, want := range []string{
		"Referencia: BOP nº 233, de 4 de diciembre de 2025",
		"Aprobación: Pleno de 30 de octubre de 2025",
		depweb.OrdenanzaPageURL,
		"Bonificaciones:",
		"  50 % · Personas empadronadas en Alicante: 50 % de descuento. (exige empadronamiento)",
		"  Personas con licencia federativa por club.",
		"Tarifas:",
		"  I. Pista de atletismo",
		"    Entrada de un uso: 2,50 €.",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the prices screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the ordinance cited as lines", len(node.Items))
	}
	if !strings.Contains(nodeText(node), "Los precios y las bonificaciones se citan de la ordenanza del precio público vigente") {
		t.Errorf("the prices screen lost the notice: %q", nodeText(node))
	}
}

// TestPreciosScreenEmptyState: an ordinance with no bonifications nor
// tariff blocks says so honestly and keeps the notice.
func TestPreciosScreenEmptyState(t *testing.T) {
	fake := &fakeSports{pricesNorm: depweb.PricesNorm{RetrievedAt: sportsScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))
	node, err := loadKey(t, a, "precios")
	if err != nil {
		t.Fatalf("loading precios: %v", err)
	}
	if node.Title != "Precios" {
		t.Errorf("title = %q, want the fallback title when the norm names none", node.Title)
	}
	if !hasLine(node.Lines, "Sin bonificaciones ni tarifas que servir.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(nodeText(node), "Los precios y las bonificaciones se citan de la ordenanza") {
		t.Errorf("the empty prices screen lost the notice: %q", nodeText(node))
	}
}

// TestPreciosScreenPropagatesErrors: a failing ordinance answers with the
// error of the use case.
func TestPreciosScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("prices boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(&fakeSports{pricesErr: boom}))
	node, err := loadKey(t, a, "precios")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Precios" {
		t.Errorf("error title = %q, want %q", node.Title, "Precios")
	}
}

// TestDevolucionesScreenCitesTheRefundRules: the row `devoluciones` cites
// both norms, each rule with its document, article, literal text and link,
// and the refund trámite as a handoff, with the meta note and the notice;
// the screen presents nothing and is a leaf.
func TestDevolucionesScreenCitesTheRefundRules(t *testing.T) {
	fake := sportsRefundFake()
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))

	node, err := loadKey(t, a, "devoluciones")
	if err != nil {
		t.Fatalf("loading devoluciones: %v", err)
	}
	if node.Title != "Devoluciones, bajas y anulación de reservas" {
		t.Errorf("title = %q, want the CLI heading", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-DEP-WEB") || !strings.Contains(node.Note, "leído: 2026-12-15T10:00:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.refundQ) != 1 {
		t.Errorf("refund queries = %d, want one polite fetch", len(fake.refundQ))
	}
	for _, want := range []string{
		"Reglamento: Reglamento de uso de las instalaciones deportivas municipales (BOP nº 20, de 31 de enero de 2022)",
		"Ordenanza: Ordenanza reguladora del precio público por utilización de instalaciones deportivas municipales (BOP nº 233, de 4 de diciembre de 2025)",
		"reglamento · artículo 12",
		"  La baja se solicita antes del inicio de la actividad.",
		"  " + depweb.ReglamentoPDFURL,
		"ordenanza · artículo C.1",
		"  Devolución del precio público cuando no se presta el servicio.",
		"  " + depweb.OrdenanzaPDFURL,
		"Trámite de devolución (handoff, lo presenta la persona): " + depweb.RefundTramiteURL,
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the refund screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the rules rendered as lines", len(node.Items))
	}
	if !strings.Contains(nodeText(node), "Las reglas de baja, devolución y anulación se citan del reglamento de uso y de la ordenanza") {
		t.Errorf("the refund screen lost the notice: %q", nodeText(node))
	}
}

// TestDevolucionesScreenEmptyState: a refund answer with no rules says so
// honestly and keeps the notice.
func TestDevolucionesScreenEmptyState(t *testing.T) {
	fake := &fakeSports{refundNorm: depweb.RefundNorm{RetrievedAt: sportsScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(fake))
	node, err := loadKey(t, a, "devoluciones")
	if err != nil {
		t.Fatalf("loading devoluciones: %v", err)
	}
	if node.Title != "Devoluciones, bajas y anulación de reservas" {
		t.Errorf("title = %q, want the CLI heading", node.Title)
	}
	if !hasLine(node.Lines, "Sin reglas de baja, devolución o anulación que servir.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(nodeText(node), "Las reglas de baja, devolución y anulación se citan del reglamento de uso y de la ordenanza") {
		t.Errorf("the empty refund screen lost the notice: %q", nodeText(node))
	}
}

// TestDevolucionesScreenPropagatesErrors: a failing refund regime answers
// with the error of the use case.
func TestDevolucionesScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("refund boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSportsSource(&fakeSports{refundErr: boom}))
	node, err := loadKey(t, a, "devoluciones")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Devoluciones" {
		t.Errorf("error title = %q, want %q", node.Title, "Devoluciones")
	}
}

// ---------- AYUNTAMIENTO Y DINERO PÚBLICO (1/2): pleno, contratos, subvenciones ----------

// fakeCouncil feeds the pleno use case and records the queries it receives.
type fakeCouncil struct {
	sessions    pleno.SessionList
	agenda      pleno.Agenda
	sessionsErr error
	agendaErr   error
	sessionsQ   []pleno.Query
	agendaQ     []pleno.Query
	agendaAsked []pleno.Session
}

func (f *fakeCouncil) FetchSessions(_ context.Context, q pleno.Query) (pleno.SessionList, error) {
	f.sessionsQ = append(f.sessionsQ, q)
	if f.sessionsErr != nil {
		return pleno.SessionList{}, f.sessionsErr
	}
	return f.sessions, nil
}

func (f *fakeCouncil) FetchAgenda(_ context.Context, s pleno.Session, q pleno.Query) (pleno.Agenda, error) {
	f.agendaQ = append(f.agendaQ, q)
	f.agendaAsked = append(f.agendaAsked, s)
	if f.agendaErr != nil {
		return pleno.Agenda{}, f.agendaErr
	}
	return f.agenda, nil
}

// fakePlacsp feeds the PLACSP use case and records the queries it receives.
type fakePlacsp struct {
	feed    placsp.Feed
	err     error
	queries []placsp.Query
}

func (f *fakePlacsp) Tenders(_ context.Context, q placsp.Query) (placsp.Feed, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return placsp.Feed{}, f.err
	}
	return f.feed, nil
}

// plenoScreenRetrieved is the fixed retrieval instant of the pleno fake.
func plenoScreenRetrieved() time.Time {
	return time.Date(2026, 12, 10, 16, 18, 12, 0, time.FixedZone("CET", 3600))
}

// plenoScreenSessionsFixture is the sessions index in miniature: two cards of
// the capture, one of them with its acta published.
func plenoScreenSessionsFixture() pleno.SessionList {
	return pleno.SessionList{
		Year: 2026,
		Sessions: []pleno.Session{
			{
				ID:          "pleno-2026-11-26-s1",
				Date:        model.NewDate(2026, 11, 26),
				Kind:        model.KindOrdinaria,
				Sesion:      1,
				ExtractoURL: "https://w3.alicante.es/ayuntamiento/plenos/",
				AgendaURL:   "https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=1&fecha=26%2F11%2F2026&sesion=1",
			},
			{
				ID:          "pleno-2026-10-08-s3",
				Date:        model.NewDate(2026, 10, 8),
				Kind:        model.KindUrgente,
				Sesion:      3,
				ExtractoURL: "https://w3.alicante.es/ayuntamiento/plenos/",
				AgendaURL:   "https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=1&fecha=08%2F10%2F2026&sesion=3",
				MinutesURL:  "https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=08%2F10%2F2026&sesion=3",
			},
		},
		RetrievedAt: plenoScreenRetrieved(),
		AgeSeconds:  360,
	}
}

// plenoScreenAgendaFixture is the orden del día of the captured session in
// miniature: two points as the PDF numbers them and the session number the
// PDF states.
func plenoScreenAgendaFixture() pleno.Agenda {
	number := 16
	return pleno.Agenda{
		Points: []string{
			"I-1. ACTA DE LA SESIÓN ANTERIOR",
			"II-3.1. Ruego del Grupo Vox por el que se solicita el mantenimiento urgente de la calzada.",
		},
		Number:      &number,
		RetrievedAt: plenoScreenRetrieved(),
		AgeSeconds:  360,
	}
}

// TestPlenoScreenListsSessionsAndOpensSessionWithAgenda: the row `pleno`
// renders the sessions listing with the CLI facts (kind, date, index link and
// acta when published), each session opens its detail through `show` with
// the orden del día read from the PDF, the session number and the notice.
func TestPlenoScreenListsSessionsAndOpensSessionWithAgenda(t *testing.T) {
	fake := &fakeCouncil{sessions: plenoScreenSessionsFixture(), agenda: plenoScreenAgendaFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlenoSource(fake))

	node, err := loadKey(t, a, "pleno")
	if err != nil {
		t.Fatalf("loading pleno: %v", err)
	}
	if node.Title != "Sesiones del Pleno Municipal · 2 sesiones" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PLENO") || !strings.Contains(node.Note, "leído: 2026-12-10T16:18:12+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.sessionsQ) != 1 || fake.sessionsQ[0].Year != 0 {
		t.Errorf("sessions queries = %+v, want one listing of the default year", fake.sessionsQ)
	}
	for _, want := range []string{
		"pleno-2026-11-26-s1 · ordinaria",
		"Fecha: 26 de noviembre de 2026",
		"Índice de sesiones: https://w3.alicante.es/ayuntamiento/plenos/",
		"pleno-2026-10-08-s3 · extraordinaria y urgente",
		"Fecha: 8 de octubre de 2026",
		"Acta (PDF): https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=08%2F10%2F2026&sesion=3",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the pleno screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 2 {
		t.Fatalf("items = %d, want the two sessions of the listing", len(node.Items))
	}
	if node.Items[0].Label != "pleno-2026-11-26-s1" {
		t.Errorf("first item label = %q, want the session identifier", node.Items[0].Label)
	}
	if node.Items[0].Next == nil {
		t.Fatal("the first session has no detail screen")
	}

	detail, err := node.Items[0].Next(context.Background())
	if err != nil {
		t.Fatalf("opening the session: %v", err)
	}
	if detail.Title != "Sesión del Pleno Municipal · pleno-2026-11-26-s1" {
		t.Errorf("detail title = %q, want the CLI heading", detail.Title)
	}
	if len(fake.agendaQ) != 1 {
		t.Errorf("agenda queries = %d, want one agenda fetch for the opened session", len(fake.agendaQ))
	}
	for _, want := range []string{
		"pleno-2026-11-26-s1 · ordinaria",
		"Fecha: 26 de noviembre de 2026",
		"Sesión nº 16 del año",
		"Orden del día (PDF): https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=1&fecha=26%2F11%2F2026&sesion=1",
		"Orden del día:",
		"  - I-1. ACTA DE LA SESIÓN ANTERIOR",
		"  - II-3.1. Ruego del Grupo Vox por el que se solicita el mantenimiento urgente de la calzada.",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(detail.Lines, want) {
			t.Errorf("the session detail lost the line %q:\n%q", want, detail.Lines)
		}
	}
	if !strings.Contains(nodeText(detail), "El orden del día se lee del PDF firmado de la sesión: este programa no lo guarda ni lo enriquece.") {
		t.Errorf("the session detail lost the notice of the use case: %q", nodeText(detail))
	}
	if len(detail.Items) != 0 {
		t.Errorf("detail items = %d, want the session rendered as lines", len(detail.Items))
	}
}

// TestPlenoScreenDoesNotInventAgendaOrNumber: a session whose PDF publishes
// neither a number nor points renders neither the session number nor the
// orden del día block; nothing is invented (S4, P-04).
func TestPlenoScreenDoesNotInventAgendaOrNumber(t *testing.T) {
	fake := &fakeCouncil{
		sessions: plenoScreenSessionsFixture(),
		agenda:   pleno.Agenda{RetrievedAt: plenoScreenRetrieved()},
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlenoSource(fake))
	listing, err := loadKey(t, a, "pleno")
	if err != nil {
		t.Fatalf("loading pleno: %v", err)
	}
	detail, err := listing.Items[0].Next(context.Background())
	if err != nil {
		t.Fatalf("opening the session: %v", err)
	}
	if hasLine(detail.Lines, "Orden del día:") {
		t.Errorf("the detail invented an orden del día block: %q", detail.Lines)
	}
	for _, line := range detail.Lines {
		if strings.HasPrefix(line, "Sesión nº ") {
			t.Errorf("the detail invented a session number: %q", line)
		}
	}
}

// TestPlenoScreenEmptyState: an empty index says so honestly and keeps the
// meta note; there is no session to open.
func TestPlenoScreenEmptyState(t *testing.T) {
	fake := &fakeCouncil{sessions: pleno.SessionList{RetrievedAt: plenoScreenRetrieved(), AgeSeconds: 360}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlenoSource(fake))
	node, err := loadKey(t, a, "pleno")
	if err != nil {
		t.Fatalf("loading pleno: %v", err)
	}
	if node.Title != "Sesiones del Pleno Municipal · 0 sesiones" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "sin sesiones publicadas") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PLENO") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want none when the index is empty", len(node.Items))
	}
}

// TestPlenoScreenPropagatesErrors: a failing index and a failing agenda
// answer with the error of the use case, never an invented session or
// orden del día.
func TestPlenoScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("pleno boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlenoSource(&fakeCouncil{sessionsErr: boom}))
	node, err := loadKey(t, a, "pleno")
	if !errors.Is(err, boom) {
		t.Fatalf("listing error = %v, want %v", err, boom)
	}
	if node.Title != "Pleno" {
		t.Errorf("listing error title = %q, want %q", node.Title, "Pleno")
	}

	fake := &fakeCouncil{sessions: plenoScreenSessionsFixture(), agendaErr: boom}
	a = app.New("0.1-test", app.WithClock(screenClock), app.WithPlenoSource(fake))
	listing, err := loadKey(t, a, "pleno")
	if err != nil {
		t.Fatalf("loading pleno: %v", err)
	}
	detail, err := listing.Items[0].Next(context.Background())
	if !errors.Is(err, boom) {
		t.Fatalf("agenda error = %v, want %v", err, boom)
	}
	if detail.Title != "pleno-2026-11-26-s1" {
		t.Errorf("agenda error title = %q, want the identifier that was asked for", detail.Title)
	}
}

// TestPlenoScreenCapsTheListAtListLimit: the screen asks for the listing
// with the shared limit, so one key press never renders more than listLimit
// sessions.
func TestPlenoScreenCapsTheListAtListLimit(t *testing.T) {
	listing := pleno.SessionList{RetrievedAt: plenoScreenRetrieved(), AgeSeconds: 360}
	for i := 0; i < listLimit+5; i++ {
		listing.Sessions = append(listing.Sessions, pleno.Session{
			ID:     fmt.Sprintf("pleno-2026-01-%02d-s1", i+1),
			Date:   model.NewDate(2026, 1, 1),
			Kind:   model.KindOrdinaria,
			Sesion: 1,
		})
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlenoSource(&fakeCouncil{sessions: listing}))
	node, err := loadKey(t, a, "pleno")
	if err != nil {
		t.Fatalf("loading pleno: %v", err)
	}
	if node.Title != fmt.Sprintf("Sesiones del Pleno Municipal · %d sesiones", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if len(node.Items) != listLimit {
		t.Errorf("items = %d, want the listing capped at %d", len(node.Items), listLimit)
	}
	if want := fmt.Sprintf("pleno-2026-01-%02d-s1", listLimit); !hasLine(node.Lines, want+" · ordinaria") {
		t.Errorf("the screen lost the last capped session %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("pleno-2026-01-%02d-s1", listLimit+1); hasLine(node.Lines, extra+" · ordinaria") {
		t.Errorf("the screen rendered the session beyond the cap: %q", extra)
	}
}

// TestCouncilSessionCountSpanishAgreement: the sessions header counts with
// Spanish agreement, covering the singular branch and the plural at zero and
// two.
func TestCouncilSessionCountSpanishAgreement(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{n: 0, want: "0 sesiones"},
		{n: 1, want: "1 sesión"},
		{n: 2, want: "2 sesiones"},
	}
	for _, tc := range cases {
		if got := councilSessionCount(tc.n); got != tc.want {
			t.Errorf("councilSessionCount(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

// contractsScreenRetrieved is the fixed retrieval instant of the contracts
// and grants fakes.
func contractsScreenRetrieved() time.Time {
	return time.Date(2026, 12, 11, 14, 10, 14, 0, time.FixedZone("CET", 3600))
}

// contractsScreenFeedFixture is the PLACSP feed in miniature: the one tender
// of the Ayuntamiento of the golden, with an interior line break in its title
// so the screen folds it the way the CLI readable render does.
func contractsScreenFeedFixture() placsp.Feed {
	date, hour := "2026-08-31", "13:00:00"
	typeCode, budget, currency := "2", "42510.69", "EUR"
	return placsp.Feed{
		Tenders: []placsp.Tender{{
			ID:           "https://contrataciondelestado.es/sindicacion/licitacionesPerfilContratante/20067846",
			Source:       "EXT-PLACSP",
			SourceURL:    placsp.FeedURL,
			RetrievedAt:  contractsScreenRetrieved(),
			Expediente:   "69/26",
			Title:        "Servicio transporte discrecional de autobús\ncon conductor para salidas culturales",
			Organ:        "Junta de Gobierno Local del Ayuntamiento de Alicante",
			DIR3:         "L01030149",
			TypeCode:     &typeCode,
			BudgetAmount: &budget,
			Currency:     &currency,
			Status:       "PUB",
			PublishedAt:  "2026-12-11T14:10:14.290+01:00",
			DeadlineDate: &date,
			DeadlineTime: &hour,
			URL:          "https://contrataciondelestado.es/wps/poc?uri=deeplink:detalle_licitacion&idEvl=Ylxvkifs5wQ4NavIWzMcHA%3D%3D",
		}},
		Total:       5,
		RetrievedAt: contractsScreenRetrieved(),
	}
}

// TestContratosScreenListsTendersAndNotice: the row `contratos` renders the
// same facts and wording the CLI readable output renders (expediente, title,
// órgano and DIR3, state, type, budget with its currency, publication day,
// deadline and URL), the meta note, the attribution and the notice of the
// use case; every tender is a leaf.
func TestContratosScreenListsTendersAndNotice(t *testing.T) {
	fake := &fakePlacsp{feed: contractsScreenFeedFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacspSource(fake))

	node, err := loadKey(t, a, "contratos")
	if err != nil {
		t.Fatalf("loading contratos: %v", err)
	}
	if node.Title != "Licitaciones del Ayuntamiento · 1 licitación" {
		t.Errorf("title = %q, want the CLI header with the singular count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: EXT-PLACSP") || !strings.Contains(node.Note, "leído: 2026-12-11T14:10:14+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.queries) != 1 {
		t.Errorf("placsp queries = %d, want one fetch of the channel", len(fake.queries))
	}
	for _, want := range []string{
		"1  69/26 · Servicio transporte discrecional de autobús con conductor para salidas culturales",
		"Órgano: Junta de Gobierno Local del Ayuntamiento de Alicante · DIR3 L01030149",
		"Estado: PUB · Tipo: 2 · Presupuesto: 42510.69 EUR",
		"Publicado: 2026-12-11 · Plazo: 2026-08-31 13:00:00",
		"https://contrataciondelestado.es/wps/poc?uri=deeplink:detalle_licitacion&idEvl=Ylxvkifs5wQ4NavIWzMcHA%3D%3D",
		"Fuente: Plataforma de Contratación del Sector Público · Dirección General del Patrimonio del Estado (Ministerio de Hacienda)",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the contracts screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "Se leyó la primera página del canal de sindicación") {
		t.Errorf("the contracts screen lost the notice of the use case: %q", nodeText(node))
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the tenders rendered as lines", len(node.Items))
	}
}

// TestContratosScreenRendersDashForAbsentFields: an entry whose source
// publishes no type, budget, currency or deadline shows the neutral dash or
// the date alone, exactly as the CLI renders it (P-04).
func TestContratosScreenRendersDashForAbsentFields(t *testing.T) {
	date := "2027-01-15"
	typeCode := "1"
	budget := "1000.00"
	feed := placsp.Feed{
		Tenders: []placsp.Tender{
			{
				Expediente:  "1/26",
				Title:       "Obra sin datos opcionales",
				Organ:       "Junta de Gobierno Local del Ayuntamiento de Alicante",
				DIR3:        "L01030149",
				Status:      "PUB",
				PublishedAt: "2026-12-10T08:00:00+01:00",
				URL:         "https://contrataciondelestado.es/wps/poc?uri=deeplink:detalle_licitacion&idEvl=one",
			},
			{
				Expediente:   "2/26",
				Title:        "Servicio con fecha de plazo sin hora",
				Organ:        "Junta de Gobierno Local del Ayuntamiento de Alicante",
				DIR3:         "L01030149",
				TypeCode:     &typeCode,
				BudgetAmount: &budget,
				Status:       "EV",
				PublishedAt:  "2026-12-09T08:00:00+01:00",
				DeadlineDate: &date,
				URL:          "https://contrataciondelestado.es/wps/poc?uri=deeplink:detalle_licitacion&idEvl=two",
			},
		},
		RetrievedAt: contractsScreenRetrieved(),
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacspSource(&fakePlacsp{feed: feed}))

	node, err := loadKey(t, a, "contratos")
	if err != nil {
		t.Fatalf("loading contratos: %v", err)
	}
	for _, want := range []string{
		"1  1/26 · Obra sin datos opcionales",
		"Estado: PUB · Tipo: — · Presupuesto: —",
		"Publicado: 2026-12-10 · Plazo: —",
		"2  2/26 · Servicio con fecha de plazo sin hora",
		"Estado: EV · Tipo: 1 · Presupuesto: —",
		"Publicado: 2026-12-09 · Plazo: 2027-01-15",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the contracts screen lost the line %q:\n%q", want, node.Lines)
		}
	}
}

// TestContratosScreenEmptyState: an empty result after filtering says so
// honestly, keeps the notice of the use case and the meta note.
func TestContratosScreenEmptyState(t *testing.T) {
	feed := placsp.Feed{RetrievedAt: contractsScreenRetrieved()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacspSource(&fakePlacsp{feed: feed}))
	node, err := loadKey(t, a, "contratos")
	if err != nil {
		t.Fatalf("loading contratos: %v", err)
	}
	if node.Title != "Licitaciones del Ayuntamiento · 0 licitaciones" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin licitaciones del Ayuntamiento con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: EXT-PLACSP") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "Se leyó la primera página del canal de sindicación") {
		t.Errorf("the empty contracts screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestContratosScreenPropagatesErrors: a failing PLACSP fetch answers with
// the error of the use case.
func TestContratosScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("placsp boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacspSource(&fakePlacsp{err: boom}))
	node, err := loadKey(t, a, "contratos")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Contratos" {
		t.Errorf("error title = %q, want %q", node.Title, "Contratos")
	}
}

// TestContratosScreenCapsTheListAtListLimit: the screen asks for the listing
// with the shared limit, so one key press never renders more tenders than
// listLimit.
func TestContratosScreenCapsTheListAtListLimit(t *testing.T) {
	feed := placsp.Feed{RetrievedAt: contractsScreenRetrieved()}
	for i := 0; i < listLimit+5; i++ {
		feed.Tenders = append(feed.Tenders, placsp.Tender{
			Expediente: fmt.Sprintf("EX-%d", i),
			Title:      fmt.Sprintf("Licitación %d", i),
			Organ:      "Junta de Gobierno Local del Ayuntamiento de Alicante",
			DIR3:       "L01030149",
			Status:     "PUB",
			URL:        fmt.Sprintf("https://contrataciondelestado.es/wps/poc?id=%d", i),
		})
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacspSource(&fakePlacsp{feed: feed}))
	node, err := loadKey(t, a, "contratos")
	if err != nil {
		t.Fatalf("loading contratos: %v", err)
	}
	if node.Title != fmt.Sprintf("Licitaciones del Ayuntamiento · %d licitaciones", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  EX-%d · Licitación %d", listLimit, listLimit-1, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the contracts screen lost the last tender kept under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  EX-%d · Licitación %d", listLimit+1, listLimit, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the contracts screen served a tender past the limit: %q", extra)
	}
}

// grantsScreenRetrieved is the fixed retrieval instant of the grants fake.
func grantsScreenRetrieved() time.Time {
	return time.Date(2026, 12, 10, 16, 18, 12, 0, time.FixedZone("CET", 3600))
}

// grantsScreenFeedFixture is the BDNS feed in miniature: the convocatoria of
// the golden with its published budget, window and beneficiaries.
func grantsScreenFeedFixture() bdns.Feed {
	from, to := "2026-12-15", "2027-01-31"
	budget := 25000.5
	return bdns.Feed{
		Grants: []bdns.Grant{{
			ID:            "1",
			Source:        "EXT-BDNS",
			SourceURL:     bdns.SourceURL,
			RetrievedAt:   grantsScreenRetrieved(),
			BDNSCode:      "948001",
			Title:         "Convocatoria de subvenciones a proyectos culturales del Ayuntamiento de Alicante",
			Organ:         "AYUNTAMIENTO DE ALICANTE",
			Municipality:  "ALICANTE",
			ReceivedAt:    "2026-12-10",
			Budget:        &budget,
			OpenFrom:      &from,
			OpenTo:        &to,
			Beneficiaries: []string{"ENTIDADES SIN ÁNIMO DE LUCRO"},
			URL:           bdns.PortalURL("948001"),
		}},
		Total:       12,
		PagesRead:   1,
		RetrievedAt: grantsScreenRetrieved(),
		AgeSeconds:  60,
	}
}

// TestSubvencionesScreenListsGrantsAndNotice: the row `subvenciones` renders
// the same facts and wording the CLI readable output renders (title and BDNS
// code, órgano and municipio, reception day, budget, application window,
// beneficiaries and URL), the meta note, the attribution and the notice of
// the use case; every grant is a leaf.
func TestSubvencionesScreenListsGrantsAndNotice(t *testing.T) {
	fake := &fakeGrants{feed: grantsScreenFeedFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithGrantsSource(fake))

	node, err := loadKey(t, a, "subvenciones")
	if err != nil {
		t.Fatalf("loading subvenciones: %v", err)
	}
	if node.Title != "Convocatorias del Ayuntamiento · 1 convocatoria" {
		t.Errorf("title = %q, want the CLI header with the singular count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: EXT-BDNS") || !strings.Contains(node.Note, "leído: 2026-12-10T16:18:12+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.queries) != 1 {
		t.Errorf("bdns queries = %d, want one bounded read", len(fake.queries))
	}
	for _, want := range []string{
		"1  Convocatoria de subvenciones a proyectos culturales del Ayuntamiento de Alicante · BDNS 948001",
		"Órgano: AYUNTAMIENTO DE ALICANTE · ALICANTE",
		"Recibida: 2026-12-10 · Presupuesto: 25000.5",
		"Plazo de solicitud: 2026-12-15 → 2027-01-31",
		"Beneficiarios: ENTIDADES SIN ÁNIMO DE LUCRO",
		"https://www.infosubvenciones.es/bdnstrans/GE/es/convocatorias/948001",
		"Fuente: Origen de los datos: Intervención General de la Administración del Estado",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the grants screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "Se leyó la primera página de la búsqueda de convocatorias") {
		t.Errorf("the grants screen lost the notice of the use case: %q", nodeText(node))
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the grants rendered as lines", len(node.Items))
	}
}

// TestSubvencionesScreenRendersAbsentFieldsAndWindowBranches: a convocatoria
// whose source publishes no budget, window or beneficiaries shows the dash,
// the honest sentence and omits the beneficiaries line; a window with only
// its end published renders exactly as the CLI does (P-04).
func TestSubvencionesScreenRendersAbsentFieldsAndWindowBranches(t *testing.T) {
	onlyTo := "2027-02-01"
	feed := bdns.Feed{
		Grants: []bdns.Grant{
			{
				ID:           "2",
				BDNSCode:     "948002",
				Title:        "Ayuda sin plazo\npublicado",
				Organ:        "AYUNTAMIENTO DE ALICANTE",
				Municipality: "ALICANTE",
				ReceivedAt:   "2026-12-09",
				URL:          bdns.PortalURL("948002"),
			},
			{
				ID:           "3",
				BDNSCode:     "948003",
				Title:        "Ayuda con fin publicado",
				Organ:        "AYUNTAMIENTO DE ALICANTE",
				Municipality: "ALICANTE",
				ReceivedAt:   "2026-12-08",
				OpenTo:       &onlyTo,
				URL:          bdns.PortalURL("948003"),
			},
		},
		Total:       2,
		PagesRead:   1,
		RetrievedAt: grantsScreenRetrieved(),
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithGrantsSource(&fakeGrants{feed: feed}))
	node, err := loadKey(t, a, "subvenciones")
	if err != nil {
		t.Fatalf("loading subvenciones: %v", err)
	}
	for _, want := range []string{
		"1  Ayuda sin plazo publicado · BDNS 948002",
		"Recibida: 2026-12-09 · Presupuesto: —",
		"Plazo de solicitud: la fuente no publica el plazo de solicitud",
		"2  Ayuda con fin publicado · BDNS 948003",
		"Plazo de solicitud: — → 2027-02-01",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the grants screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if strings.Contains(nodeText(node), "Beneficiarios:") {
		t.Errorf("the grants screen invented a beneficiaries line: %q", nodeText(node))
	}
}

// TestSubvencionesScreenEmptyState: an empty result after filtering says so
// honestly, keeps the notice of the use case and the meta note.
func TestSubvencionesScreenEmptyState(t *testing.T) {
	feed := bdns.Feed{PagesRead: 1, RetrievedAt: grantsScreenRetrieved()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithGrantsSource(&fakeGrants{feed: feed}))
	node, err := loadKey(t, a, "subvenciones")
	if err != nil {
		t.Fatalf("loading subvenciones: %v", err)
	}
	if node.Title != "Convocatorias del Ayuntamiento · 0 convocatorias" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin convocatorias del Ayuntamiento con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: EXT-BDNS") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "Se leyó la primera página de la búsqueda de convocatorias") {
		t.Errorf("the empty grants screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestSubvencionesScreenPropagatesErrors: a failing BDNS fetch answers with
// the error of the use case.
func TestSubvencionesScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("bdns boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithGrantsSource(&fakeGrants{err: boom}))
	node, err := loadKey(t, a, "subvenciones")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Subvenciones" {
		t.Errorf("error title = %q, want %q", node.Title, "Subvenciones")
	}
}

// TestSubvencionesScreenCapsTheListAtListLimit: the screen asks the source
// for the shared limit, so one key press never walks further than listLimit
// convocatorias.
func TestSubvencionesScreenCapsTheListAtListLimit(t *testing.T) {
	feed := bdns.Feed{PagesRead: 1, RetrievedAt: grantsScreenRetrieved()}
	for i := 0; i < listLimit+5; i++ {
		feed.Grants = append(feed.Grants, bdns.Grant{
			ID:           fmt.Sprintf("%d", i),
			BDNSCode:     fmt.Sprintf("948%03d", i),
			Title:        fmt.Sprintf("Convocatoria %d", i),
			Organ:        "AYUNTAMIENTO DE ALICANTE",
			Municipality: "ALICANTE",
			ReceivedAt:   "2026-12-10",
			URL:          bdns.PortalURL("948001"),
		})
	}
	feed.Total = len(feed.Grants)
	fake := &fakeGrants{feed: feed}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithGrantsSource(fake))
	node, err := loadKey(t, a, "subvenciones")
	if err != nil {
		t.Fatalf("loading subvenciones: %v", err)
	}
	if len(fake.queries) != 1 || fake.queries[0].Limit != listLimit {
		t.Errorf("bdns queries = %+v, want one read capped at %d", fake.queries, listLimit)
	}
	if node.Title != fmt.Sprintf("Convocatorias del Ayuntamiento · %d convocatorias", listLimit) {
		t.Errorf("title = %q, want the count of the capped read", node.Title)
	}
	if want := fmt.Sprintf("%d  Convocatoria %d · BDNS 948%03d", listLimit, listLimit-1, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the grants screen lost the last convocatoria %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Convocatoria %d · BDNS 948%03d", listLimit+1, listLimit, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the grants screen rendered the convocatoria beyond the cap: %q", extra)
	}
}

// ---------- presupuesto, tributos, plazo e inhabiles (TUI-08B) ----------

// fakeBudget feeds the transparencia use case and records the queries it
// receives.
type fakeBudget struct {
	budget  transparencia.Budget
	err     error
	queries []transparencia.Query
}

func (f *fakeBudget) Fetch(_ context.Context, q transparencia.Query) (transparencia.Budget, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return transparencia.Budget{}, f.err
	}
	return f.budget, nil
}

// fakeTaxes feeds the tributos use case and records the queries it receives.
type fakeTaxes struct {
	calendar tributos.Calendar
	err      error
	queries  []tributos.Query
}

func (f *fakeTaxes) Fetch(_ context.Context, q tributos.Query) (tributos.Calendar, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return tributos.Calendar{}, f.err
	}
	return f.calendar, nil
}

// fakeSede feeds the inhabiles and deadline use cases and records the
// queries it receives, so a test can pin that a screen does not read the
// calendar when it must not.
type fakeSede struct {
	calendar sede.Calendar
	err      error
	queries  []sede.Query
}

func (f *fakeSede) Fetch(_ context.Context, q sede.Query) (sede.Calendar, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return sede.Calendar{}, f.err
	}
	return f.calendar, nil
}

// publicMoneyScreenRetrieved is the fixed retrieval instant of the budget,
// taxes and holidays fakes.
func publicMoneyScreenRetrieved() time.Time {
	return time.Date(2026, 12, 12, 11, 20, 0, 0, time.FixedZone("CET", 3600))
}

// budgetScreenFixture is the portal answer in miniature: a chapter-summary
// document of the municipal budget with its dates, chapters and published
// total, a credit modification and a liquidation without amounts.
func budgetScreenFixture() transparencia.Budget {
	approved := model.NewDate(2025, 4, 8)
	published := model.NewDate(2025, 4, 9)
	total := "347.291.019,24"
	return transparencia.Budget{
		Year: 2025,
		Items: []transparencia.Document{
			{
				ID:          "presupuesto-2025-gastos-resumen-por-capitulos",
				Kind:        transparencia.KindPresupuesto,
				Year:        2025,
				Organism:    "Presupuesto General del Ayuntamiento de Alicante 2025",
				Title:       "Gastos resumen por capítulos",
				URL:         "https://www.alicante.es/sites/default/files/documentos/202504/gastos.pdf",
				ApprovedOn:  &approved,
				PublishedOn: &published,
				Currency:    "Euros",
				Chapters: []transparencia.Chapter{
					{Side: "gastos", Number: 1, Name: "Personal", Amount: "133.176.863,60"},
				},
				Total: &total,
			},
			{
				ID:    "modificacion-2025-expediente-12-2025",
				Kind:  transparencia.KindModificacion,
				Year:  2025,
				Title: "Expediente de modificación presupuestaria 12/2025",
				URL:   "https://www.alicante.es/es/gobierno-abierto/modificaciones-presupuestarias",
			},
			{
				ID:       "liquidacion-2025-liquidacion",
				Kind:     transparencia.KindLiquidacion,
				Year:     2025,
				Organism: "Liquidación del presupuesto 2025",
				Title:    "Liquidación",
				URL:      "https://www.alicante.es/sites/default/files/documentos/202602/liquidacion.pdf",
			},
		},
		RetrievedAt: publicMoneyScreenRetrieved(),
		AgeSeconds:  120,
	}
}

// TestPresupuestoScreenListsDocumentsAndNotice: the row `presupuesto`
// renders the same facts and wording the CLI readable output renders —
// kind, title, organismo, approval and BOP dates, the chapter amounts and
// the published total, and the link — with the meta note, the attribution
// and the notice of the use case. Nothing is computed beyond what the
// source publishes (S6, P-04).
func TestPresupuestoScreenListsDocumentsAndNotice(t *testing.T) {
	fake := &fakeBudget{budget: budgetScreenFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBudgetSource(fake))

	node, err := loadKey(t, a, "presupuesto")
	if err != nil {
		t.Fatalf("loading presupuesto: %v", err)
	}
	if node.Title != "Presupuesto municipal · ejercicio 2025 · 3 documentos" {
		t.Errorf("title = %q, want the CLI header with the exercise and the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-TRANSP") || !strings.Contains(node.Note, "leído: 2026-12-12T11:20:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.queries) != 1 || fake.queries[0].Year != 0 {
		t.Errorf("transparencia queries = %+v, want one fetch asking for no year", fake.queries)
	}
	for _, want := range []string{
		"1  [presupuesto] Gastos resumen por capítulos",
		"Presupuesto General del Ayuntamiento de Alicante 2025",
		"Aprobado el 2025-04-08 · Publicado en el BOP el 2025-04-09",
		"Capítulo 1 Personal — 133.176.863,60 EUR",
		"Total publicado por la fuente: 347.291.019,24 EUR",
		"https://www.alicante.es/sites/default/files/documentos/202504/gastos.pdf",
		"2  [modificación] Expediente de modificación presupuestaria 12/2025",
		"3  [liquidación] Liquidación",
		"Liquidación del presupuesto 2025",
		"https://www.alicante.es/sites/default/files/documentos/202602/liquidacion.pdf",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the budget screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	chapters, totals := 0, 0
	for _, line := range node.Lines {
		if strings.HasPrefix(line, "Capítulo ") {
			chapters++
		}
		if strings.HasPrefix(line, "Total publicado por la fuente:") {
			totals++
		}
	}
	if chapters != 1 {
		t.Errorf("the budget screen rendered %d chapter lines, want only the 1 the source publishes", chapters)
	}
	if totals != 1 {
		t.Errorf("the budget screen rendered %d totals, want only the 1 the source publishes", totals)
	}
	for _, want := range []string{
		"2  [modificación] Expediente de modificación presupuestaria 12/2025",
		"3  [liquidación] Liquidación",
	} {
		at := -1
		for i, line := range node.Lines {
			if line == want {
				at = i
				break
			}
		}
		if at < 0 {
			t.Fatalf("the budget screen lost the document header %q:\n%q", want, node.Lines)
		}
		if at == 0 || node.Lines[at-1] != "" {
			t.Errorf("no blank line separates the document before %q: %q", want, node.Lines)
		}
	}
	separators, end := 0, -1
	for i, line := range node.Lines {
		if line == "https://www.alicante.es/sites/default/files/documentos/202602/liquidacion.pdf" {
			end = i
		}
	}
	if end < 0 {
		t.Fatalf("the budget screen lost the link of the last document:\n%q", node.Lines)
	}
	for _, line := range node.Lines[:end+1] {
		if line == "" {
			separators++
		}
	}
	if separators != 2 {
		t.Errorf("the budget screen has %d blank lines among the documents, want only the one between each pair of the 3 documents:\n%q", separators, node.Lines)
	}
	text := nodeText(node)
	if !strings.Contains(text, "Sin --year se sirve el ejercicio 2025, el más reciente que el portal publica.") {
		t.Errorf("the budget screen lost the default-year notice of the use case: %q", text)
	}
	if !strings.Contains(text, "No se calcula nada: ni desviaciones, ni porcentajes de ejecución.") {
		t.Errorf("the budget screen lost the no-computation rule of the notice: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the documents rendered as lines", len(node.Items))
	}
}

// TestPresupuestoScreenEmptyState: an exercise the portal publishes nothing
// for says so honestly, keeps the meta note and the notice, and renders no
// invented document.
func TestPresupuestoScreenEmptyState(t *testing.T) {
	fake := &fakeBudget{budget: transparencia.Budget{Year: 2027, RetrievedAt: publicMoneyScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBudgetSource(fake))
	node, err := loadKey(t, a, "presupuesto")
	if err != nil {
		t.Fatalf("loading presupuesto: %v", err)
	}
	if node.Title != "Presupuesto municipal · ejercicio 2027 · 0 documentos" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "El portal no publica documentación de este ejercicio.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-TRANSP") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "No se calcula nada") {
		t.Errorf("the empty budget screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestPresupuestoScreenPropagatesErrors: a failing transparencia fetch
// answers with the error of the use case.
func TestPresupuestoScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("transparencia boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBudgetSource(&fakeBudget{err: boom}))
	node, err := loadKey(t, a, "presupuesto")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Presupuesto" {
		t.Errorf("error title = %q, want %q", node.Title, "Presupuesto")
	}
}

// TestPresupuestoScreenCapsTheListAtListLimit: the screen asks the use case
// for the shared limit, so one key press never renders more documents than
// listLimit.
func TestPresupuestoScreenCapsTheListAtListLimit(t *testing.T) {
	budget := transparencia.Budget{Year: 2025, RetrievedAt: publicMoneyScreenRetrieved()}
	for i := 0; i < listLimit+5; i++ {
		budget.Items = append(budget.Items, transparencia.Document{
			ID:    fmt.Sprintf("presupuesto-2025-doc-%d", i),
			Kind:  transparencia.KindPresupuesto,
			Year:  2025,
			Title: fmt.Sprintf("Documento %d", i),
			URL:   fmt.Sprintf("https://www.alicante.es/es/gobierno-abierto/doc-%d", i),
		})
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBudgetSource(&fakeBudget{budget: budget}))
	node, err := loadKey(t, a, "presupuesto")
	if err != nil {
		t.Fatalf("loading presupuesto: %v", err)
	}
	if node.Title != fmt.Sprintf("Presupuesto municipal · ejercicio 2025 · %d documentos", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  [presupuesto] Documento %d", listLimit, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the budget screen lost the last document under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  [presupuesto] Documento %d", listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the budget screen rendered a document past the limit: %q", extra)
	}
}

// taxRuleFixture is the transfer rule the calendar page publishes, verbatim,
// so the notice the screen carries can be checked against it.
const taxRuleFixture = "Cuando coincida el último día del período voluntario o la fecha de cargo del recibo domiciliado con día festivo o inhábil a nivel nacional o de la Comunidad Valenciana, se trasladará al día hábil posterior."

// taxesScreenFixture is the calendar in miniature: one period with its
// voluntary window and its charge date and one instalment row that publishes
// only the charge date.
func taxesScreenFixture() tributos.Calendar {
	d := func(m time.Month, day int) *model.Date {
		dd := model.NewDate(2026, m, day)
		return &dd
	}
	updated := time.Date(2021, 3, 9, 0, 0, 0, 0, time.FixedZone("CET", 3600))
	return tributos.Calendar{
		Year: 2026,
		Periods: []tributos.Period{
			{ID: "tributos-padron-de-vados-2026", Tax: "Padrón de Vados", From: d(time.March, 1), To: d(time.April, 30), DirectDebitDate: d(time.April, 3)},
			{ID: "tributos-padron-de-ibi-fraccionado-2026", Tax: "Padrón del Impuesto sobre Bienes Inmuebles (I.B.I.) fraccionado", DirectDebitDate: d(time.June, 1)},
		},
		Rule:        taxRuleFixture,
		UpdatedAt:   &updated,
		RetrievedAt: publicMoneyScreenRetrieved(),
	}
}

// TestTributosScreenListsPeriodsAndNotice: the row `tributos` renders the
// same facts and wording the CLI readable output renders — tax name,
// voluntary window and direct-debit charge date — with the meta note, the
// attribution and the notice of the use case (the year of the recurring
// dates and the published transfer rule as a note, never computed).
func TestTributosScreenListsPeriodsAndNotice(t *testing.T) {
	fake := &fakeTaxes{calendar: taxesScreenFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTaxesSource(fake))

	node, err := loadKey(t, a, "tributos")
	if err != nil {
		t.Fatalf("loading tributos: %v", err)
	}
	if node.Title != "Calendario del contribuyente · 2 periodos de pago voluntario" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-TRIB") || !strings.Contains(node.Note, "leído: 2026-12-12T11:20:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.queries) != 1 || fake.queries[0].Year != 0 {
		t.Errorf("tributos queries = %+v, want one fetch asking for no year", fake.queries)
	}
	for _, want := range []string{
		"1  Padrón de Vados",
		"Periodo voluntario: del 2026-03-01 al 2026-04-30 · cargo domiciliado: 2026-04-03",
		"2  Padrón del Impuesto sobre Bienes Inmuebles (I.B.I.) fraccionado",
		"cargo domiciliado: 2026-06-01",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the taxes screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, "El calendario se publica recurrente («de cada año»): las fechas se sirven con el año 2026.") {
		t.Errorf("the taxes screen lost the year note of the notice: %q", text)
	}
	if !strings.Contains(text, taxRuleFixture) {
		t.Errorf("the taxes screen lost the published transfer rule of the notice: %q", text)
	}
	if !strings.Contains(text, "Este comando no computa vencimientos ni traslada fechas por festivos; eso lo hace `deadline` (PLZ-01).") {
		t.Errorf("the taxes screen lost the no-computation rule of the notice: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the periods rendered as lines", len(node.Items))
	}
}

// TestTributosScreenOmitsEmptyDetailLine: a period whose row publishes
// neither window nor charge date renders only its tax name, the same way
// the CLI prints no detail line (P-04).
func TestTributosScreenOmitsEmptyDetailLine(t *testing.T) {
	calendar := tributos.Calendar{
		Year:        2026,
		Periods:     []tributos.Period{{ID: "tributos-ibi-2026", Tax: "Padrón del Impuesto sobre Bienes Inmuebles"}},
		Rule:        taxRuleFixture,
		RetrievedAt: publicMoneyScreenRetrieved(),
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTaxesSource(&fakeTaxes{calendar: calendar}))
	node, err := loadKey(t, a, "tributos")
	if err != nil {
		t.Fatalf("loading tributos: %v", err)
	}
	if !hasLine(node.Lines, "1  Padrón del Impuesto sobre Bienes Inmuebles") {
		t.Errorf("the taxes screen lost the tax name:\n%q", node.Lines)
	}
	for _, line := range node.Lines {
		if strings.Contains(line, "Periodo voluntario:") || strings.Contains(line, "cargo domiciliado:") {
			t.Errorf("the taxes screen invented a date line for a row without dates: %q", line)
		}
	}
}

// TestTributosScreenFallbackRuleNotice: a calendar page that publishes no
// transfer rule still carries the notice of the use case, quoting the
// fallback sentence of taxesNotice instead of a blank rule.
func TestTributosScreenFallbackRuleNotice(t *testing.T) {
	calendar := tributos.Calendar{
		Year: 2026,
		Periods: []tributos.Period{
			{ID: "tributos-padron-de-vados-2026", Tax: "Padrón de Vados"},
		},
		RetrievedAt: publicMoneyScreenRetrieved(),
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTaxesSource(&fakeTaxes{calendar: calendar}))
	node, err := loadKey(t, a, "tributos")
	if err != nil {
		t.Fatalf("loading tributos: %v", err)
	}
	text := nodeText(node)
	if !strings.Contains(text, "Regla publicada por la fuente: la página no lleva la regla de traslado al día hábil posterior.") {
		t.Errorf("the taxes screen lost the fallback transfer-rule notice: %q", text)
	}
	if !strings.Contains(text, "Este comando no computa vencimientos ni traslada fechas por festivos") {
		t.Errorf("the taxes screen lost the no-computation rule of the notice: %q", text)
	}
	if !hasLine(node.Lines, "1  Padrón de Vados") {
		t.Errorf("the taxes screen lost the period it serves:\n%q", node.Lines)
	}
}

// TestTributosScreenEmptyState: a calendar without rows says so honestly and
// keeps the meta note and the notice.
func TestTributosScreenEmptyState(t *testing.T) {
	fake := &fakeTaxes{calendar: tributos.Calendar{Year: 2026, Rule: taxRuleFixture, RetrievedAt: publicMoneyScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTaxesSource(fake))
	node, err := loadKey(t, a, "tributos")
	if err != nil {
		t.Fatalf("loading tributos: %v", err)
	}
	if node.Title != "Calendario del contribuyente · 0 periodos de pago voluntario" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin periodos con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-TRIB") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "El calendario se publica recurrente") {
		t.Errorf("the empty taxes screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestTributosScreenPropagatesErrors: a failing tributos fetch answers with
// the error of the use case.
func TestTributosScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("tributos boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTaxesSource(&fakeTaxes{err: boom}))
	node, err := loadKey(t, a, "tributos")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Tributos" {
		t.Errorf("error title = %q, want %q", node.Title, "Tributos")
	}
}

// TestTributosScreenCapsTheListAtListLimit: the screen asks the use case
// for the shared limit, so one key press never renders more periods than
// listLimit.
func TestTributosScreenCapsTheListAtListLimit(t *testing.T) {
	calendar := tributos.Calendar{Year: 2026, Rule: taxRuleFixture, RetrievedAt: publicMoneyScreenRetrieved()}
	for i := 0; i < listLimit+5; i++ {
		calendar.Periods = append(calendar.Periods, tributos.Period{
			ID:  fmt.Sprintf("tributos-2026-%d", i),
			Tax: fmt.Sprintf("Tributo %d", i),
		})
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTaxesSource(&fakeTaxes{calendar: calendar}))
	node, err := loadKey(t, a, "tributos")
	if err != nil {
		t.Fatalf("loading tributos: %v", err)
	}
	if node.Title != fmt.Sprintf("Calendario del contribuyente · %d periodos de pago voluntario", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  Tributo %d", listLimit, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the taxes screen lost the last period under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Tributo %d", listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the taxes screen rendered a period past the limit: %q", extra)
	}
}

// holidaysScreenFixture is the inhabiles page in miniature: days with and
// without the scope the page marks, and the years the page publishes.
func holidaysScreenFixture() sede.Calendar {
	d := func(m time.Month, day int) model.Date { return model.NewDate(2026, m, day) }
	nacional := model.ScopeNacional
	autonomico := model.ScopeAutonomico
	local := model.ScopeLocal
	return sede.Calendar{
		Holidays: []model.Holiday{
			{Date: d(time.January, 1), Name: "AÑO NUEVO"},
			{Date: d(time.January, 6), Name: "REYES"},
			{Date: d(time.March, 19), Scope: &autonomico, Name: "SAN JOSÉ (Fiesta Comunidad)"},
			{Date: d(time.June, 24), Scope: &local, Name: "SAN JUAN (Fiesta Local)"},
			{Date: d(time.October, 12), Scope: &nacional, Name: "FIESTA NACIONAL"},
		},
		Years:       []int{2026, 2028},
		RetrievedAt: publicMoneyScreenRetrieved(),
	}
}

// TestInhabilesScreenListsDaysAndNotice: the row `inhabiles` renders the
// same facts and wording the CLI readable output renders — date, name and
// the scope only when the page marks it — with the meta note, the
// attribution and the notice that carries the years the calendar covers.
func TestInhabilesScreenListsDaysAndNotice(t *testing.T) {
	fake := &fakeSede{calendar: holidaysScreenFixture()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSedeSource(fake))

	node, err := loadKey(t, a, "inhabiles")
	if err != nil {
		t.Fatalf("loading inhabiles: %v", err)
	}
	if node.Title != "Calendario de días inhábiles · 5 días inhábiles" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-SEDE") || !strings.Contains(node.Note, "leído: 2026-12-12T11:20:00+01:00") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.queries) != 1 {
		t.Errorf("sede queries = %d, want one fetch of the calendar", len(fake.queries))
	}
	for _, want := range []string{
		"1  2026-01-01 · AÑO NUEVO",
		"2  2026-01-06 · REYES",
		"3  2026-03-19 · SAN JOSÉ (Fiesta Comunidad) · ámbito autonómico",
		"4  2026-06-24 · SAN JUAN (Fiesta Local) · ámbito local",
		"5  2026-10-12 · FIESTA NACIONAL · ámbito nacional",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the inhabiles screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if !strings.Contains(nodeText(node), "años publicados: 2026, 2028") {
		t.Errorf("the inhabiles screen lost the covered years of the notice: %q", nodeText(node))
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the days rendered as lines", len(node.Items))
	}
}

// TestInhabilesScreenEmptyState: a year with no listed days says so honestly
// and keeps the meta note and the covered years.
func TestInhabilesScreenEmptyState(t *testing.T) {
	fake := &fakeSede{calendar: sede.Calendar{Years: []int{2026}, RetrievedAt: publicMoneyScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSedeSource(fake))
	node, err := loadKey(t, a, "inhabiles")
	if err != nil {
		t.Fatalf("loading inhabiles: %v", err)
	}
	if node.Title != "Calendario de días inhábiles · 0 días inhábiles" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin días inhábiles con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-SEDE") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "años publicados: 2026") {
		t.Errorf("the empty inhabiles screen lost the covered years of the notice: %q", nodeText(node))
	}
}

// TestInhabilesScreenPropagatesErrors: a failing sede fetch answers with the
// error of the use case.
func TestInhabilesScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("sede boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSedeSource(&fakeSede{err: boom}))
	node, err := loadKey(t, a, "inhabiles")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Inhábiles" {
		t.Errorf("error title = %q, want %q", node.Title, "Inhábiles")
	}
}

// TestInhabilesScreenCapsTheListAtListLimit: the screen asks the use case
// for the shared limit, so one key press never renders more days than
// listLimit.
func TestInhabilesScreenCapsTheListAtListLimit(t *testing.T) {
	calendar := sede.Calendar{Years: []int{2026}, RetrievedAt: publicMoneyScreenRetrieved()}
	for i := 0; i < listLimit+5; i++ {
		calendar.Holidays = append(calendar.Holidays, model.Holiday{
			Date: model.NewDate(2026, time.January, 1),
			Name: fmt.Sprintf("Día %d", i),
		})
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSedeSource(&fakeSede{calendar: calendar}))
	node, err := loadKey(t, a, "inhabiles")
	if err != nil {
		t.Fatalf("loading inhabiles: %v", err)
	}
	if node.Title != fmt.Sprintf("Calendario de días inhábiles · %d días inhábiles", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  2026-01-01 · Día %d", listLimit, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the inhabiles screen lost the last day under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  2026-01-01 · Día %d", listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the inhabiles screen rendered a day past the limit: %q", extra)
	}
}

// TestPlazoScreenExplainsUsageWithoutComputing: the deadline calculator
// needs a start date and an amount the interface cannot take, so its screen
// is an honest informative screen with the command's usage and what it
// computes — it never invents a computation and never reads the calendar.
func TestPlazoScreenExplainsUsageWithoutComputing(t *testing.T) {
	fake := &fakeSede{err: errors.New("the plazo screen must not read the sede")}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithSedeSource(fake))

	node, err := loadKey(t, a, "plazo")
	if err != nil {
		t.Fatalf("loading plazo: %v", err)
	}
	if node.Title != "Cómputo de plazos · Ley 39/2015" {
		t.Errorf("title = %q, want the CLI heading", node.Title)
	}
	for _, want := range []string{
		"  alicante plazo --from AAAA-MM-DD --days N [--business|--natural]",
		"  alicante plazo --from AAAA-MM-DD --months N",
		"  alicante plazo --from AAAA-MM-DD --years N",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the plazo screen lost the usage line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, "art. 30.3") {
		t.Errorf("the plazo screen does not cite the articles the computation applies: %q", text)
	}
	if strings.Contains(text, "vence el") {
		t.Errorf("the plazo screen invented a computed deadline: %q", text)
	}
	if len(fake.queries) != 0 {
		t.Errorf("sede queries = %d, want none: the screen computes no deadline", len(fake.queries))
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the usage rendered as lines", len(node.Items))
	}
}

// TestPublicMoneyCountHelpersSingular: the headers of the three listing
// screens count with Spanish agreement, covering the singular branch and the
// plural at zero and two.
func TestPublicMoneyCountHelpersSingular(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"budget 0", budgetCount(0), "0 documentos"},
		{"budget 1", budgetCount(1), "1 documento"},
		{"budget 2", budgetCount(2), "2 documentos"},
		{"taxes 0", taxPeriodCount(0), "0 periodos de pago voluntario"},
		{"taxes 1", taxPeriodCount(1), "1 periodo de pago voluntario"},
		{"taxes 2", taxPeriodCount(2), "2 periodos de pago voluntario"},
		{"holidays 0", holidayCount(0), "0 días inhábiles"},
		{"holidays 1", holidayCount(1), "1 día inhábil"},
		{"holidays 2", holidayCount(2), "2 días inhábiles"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

// ---------- bus, tram, aire y playas (TUI-09) ----------

// fakeBus feeds the bus use case and records the fetch queries it receives.
type fakeBus struct {
	feed    movilidad.Feed
	err     error
	queries []movilidad.BusQuery
}

func (f *fakeBus) Fetch(_ context.Context, q movilidad.BusQuery) (movilidad.Feed, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return movilidad.Feed{}, f.err
	}
	return f.feed, nil
}

// fakeTram feeds the tram use case and records the fetch queries it receives.
type fakeTram struct {
	feed    movilidad.Feed
	err     error
	queries []movilidad.Query
}

func (f *fakeTram) Fetch(_ context.Context, q movilidad.Query) (movilidad.Feed, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return movilidad.Feed{}, f.err
	}
	return f.feed, nil
}

// fakeAir feeds the air quality use case and records its queries.
type fakeAir struct {
	feed    aire.Feed
	err     error
	queries []aire.Query
}

func (f *fakeAir) Fetch(_ context.Context, q aire.Query) (aire.Feed, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return aire.Feed{}, f.err
	}
	return f.feed, nil
}

// fakePlayas feeds the beach platform use case and records its queries.
type fakePlayas struct {
	feed    playas.Feed
	err     error
	queries []playas.Query
}

func (f *fakePlayas) Fetch(_ context.Context, q playas.Query) (playas.Feed, error) {
	f.queries = append(f.queries, q)
	if f.err != nil {
		return playas.Feed{}, f.err
	}
	return f.feed, nil
}

// ciudadScreenRetrieved is the fixed retrieval instant of the mobility, air
// and beach fakes, so the freshness note of the screens is deterministic.
func ciudadScreenRetrieved() time.Time {
	return time.Date(2026, 12, 13, 8, 50, 0, 0, time.UTC)
}

// busScreenFeed is the urban bus timetable in miniature: two stops (one with
// zone, one without), two routes (with the colors the feed publishes), the
// trips and the passes of the day of service, which is the day of the fixed
// screen clock in Madrid (2026-12-13). The passes of stop 102 sit after the
// reference hour of the clock (10:00), so the arrivals view serves them.
func busScreenFeed() movilidad.Feed {
	zoneA := "A"
	return movilidad.Feed{
		Routes: []movilidad.Route{
			{ID: "r21", ShortName: "21", LongName: "Plaza España", Color: "E30613", TextColor: "FFFFFF"},
			{ID: "rC6", ShortName: "C6", LongName: "Aeropuerto", Color: "009EE3"},
		},
		Stops: []movilidad.Stop{
			{ID: "102", Name: "Plaza de los Estudiantes", Zone: &zoneA},
			{ID: "108", Name: "Aeropuerto - Salidas"},
		},
		Trips: map[string]movilidad.Trip{
			"t-21": {ID: "t-21", RouteID: "r21", ServiceID: "s1", Headsign: "Plaza España"},
			"t-c6": {ID: "t-c6", RouteID: "rC6", ServiceID: "s1", Headsign: "Aeropuerto"},
		},
		StopTimes: map[string][]movilidad.StopTime{
			"102": {
				{TripID: "t-c6", ArrivalMinutes: 610, DepartureMinutes: 610, StopID: "102", Sequence: 1},
				{TripID: "t-21", ArrivalMinutes: 625, DepartureMinutes: 625, StopID: "102", Sequence: 2},
			},
			"108": {
				{TripID: "t-c6", ArrivalMinutes: 700, DepartureMinutes: 700, StopID: "108", Sequence: 3},
			},
		},
		ServiceDays: map[string]map[string]bool{"s1": {"20261213": true}},
		RetrievedAt: ciudadScreenRetrieved(),
	}
}

// screenCtx is the bounded context the nested screens are opened with.
func screenCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// TestBusScreenListsStopsAndOpensArrivals: the row `bus` lists the stops with
// the same facts and wording the CLI readable output renders (name, stop id,
// zone, lines) plus the meta note, the attribution and the notice that says
// the times are the published timetable; each stop opens its next scheduled
// passes from the stop id, never from an invented one.
func TestBusScreenListsStopsAndOpensArrivals(t *testing.T) {
	fake := &fakeBus{feed: busScreenFeed()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(fake))

	node, err := loadKey(t, a, "bus")
	if err != nil {
		t.Fatalf("loading bus: %v", err)
	}
	if node.Title != "Paradas del bus urbano · 2 paradas" {
		t.Errorf("title = %q, want the CLI header with the stop count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-MOV") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  Aeropuerto - Salidas · id 108 · sin zona · líneas C6",
		"2  Plaza de los Estudiantes · id 102 · zona A · líneas 21, C6",
		"Fuente: Horario del bus urbano: conjunto 1392 del NAP, publicado por Vectalia / UTE MIA · atribución «Powered by MITRAMS» · https://nap.transportes.gob.es/ConjuntoDato/Detail/1392",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the bus screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, "no llegadas en tiempo real") {
		t.Errorf("the bus screen lost the notice that the times are not real time: %q", text)
	}
	if !strings.Contains(text, "Powered by MITRAMS") {
		t.Errorf("the bus screen lost the attribution the licence asks for: %q", text)
	}
	if len(node.Items) != 2 {
		t.Fatalf("items = %d, want one selectable stop per stop", len(node.Items))
	}
	if node.Items[1].Next == nil {
		t.Fatalf("the stop without an id-less row lost its arrivals screen: %+v", node.Items[1])
	}
	arrivals, err := node.Items[1].Next(screenCtx(t))
	if err != nil {
		t.Fatalf("opening the arrivals of the stop: %v", err)
	}
	if arrivals.Title != "Próximos del bus según el horario publicado · Plaza de los Estudiantes · 2 salidas" {
		t.Errorf("arrivals title = %q, want the CLI header with the stop and the departure count", arrivals.Title)
	}
	for _, want := range []string{
		"    10:10  línea C6 → Aeropuerto",
		"    10:25  línea 21 → Plaza España",
		"Fuente: Horario del bus urbano: conjunto 1392 del NAP, publicado por Vectalia / UTE MIA · atribución «Powered by MITRAMS» · https://nap.transportes.gob.es/ConjuntoDato/Detail/1392",
	} {
		if !hasLine(arrivals.Lines, want) {
			t.Errorf("the bus arrivals screen lost the line %q:\n%q", want, arrivals.Lines)
		}
	}
	if !strings.Contains(arrivals.Note, "fuente: SRC-MOV") {
		t.Errorf("arrivals note = %q, want the meta note", arrivals.Note)
	}
	if !strings.Contains(nodeText(arrivals), "El día de servicio es 2026-12-13") {
		t.Errorf("the bus arrivals screen lost the day-of-service notice: %q", nodeText(arrivals))
	}
}

// TestBusScreenEmptyState: a listing the source answers with no stops says so
// honestly and keeps the note, the attribution and the notice.
func TestBusScreenEmptyState(t *testing.T) {
	fake := &fakeBus{feed: movilidad.Feed{RetrievedAt: ciudadScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(fake))

	node, err := loadKey(t, a, "bus")
	if err != nil {
		t.Fatalf("loading bus: %v", err)
	}
	if node.Title != "Paradas del bus urbano · 0 paradas" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin paradas con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-MOV") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "Powered by MITRAMS") {
		t.Errorf("the empty bus screen lost the notice of the use case: %q", nodeText(node))
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want none when the source serves nothing", len(node.Items))
	}
}

// TestBusScreenCapsStopsAtListLimit: the listing asks the use case for
// listLimit stops, so a feed with more renders only the first listLimit.
func TestBusScreenCapsStopsAtListLimit(t *testing.T) {
	stops := make([]movilidad.Stop, 0, listLimit+1)
	for i := 0; i <= listLimit; i++ {
		stops = append(stops, movilidad.Stop{
			ID:   fmt.Sprintf("S%02d", i),
			Name: fmt.Sprintf("Parada %02d", i),
		})
	}
	fake := &fakeBus{feed: movilidad.Feed{Stops: stops, RetrievedAt: ciudadScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(fake))

	node, err := loadKey(t, a, "bus")
	if err != nil {
		t.Fatalf("loading bus: %v", err)
	}
	if node.Title != fmt.Sprintf("Paradas del bus urbano · %d paradas", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  Parada %02d · id S%02d · sin zona · ninguna línea del horario pasa por aquí", listLimit, listLimit-1, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the bus screen lost the last stop under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Parada %02d · id S%02d · sin zona · ninguna línea del horario pasa por aquí", listLimit+1, listLimit, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the bus screen rendered a stop past the limit: %q", extra)
	}
	if !strings.Contains(nodeText(node), fmt.Sprintf("El límite pedido se alcanzó (--limit %d)", listLimit)) {
		t.Errorf("the capped bus screen lost the limit notice of the use case: %q", nodeText(node))
	}
}

// TestBusScreenPropagatesErrors: a failing bus fetch answers with the error
// of the use case, both in the listing and when a stop is opened.
func TestBusScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("bus boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(&fakeBus{err: boom}))
	node, err := loadKey(t, a, "bus")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Bus urbano" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}

	fake := &fakeBus{feed: busScreenFeed()}
	a2 := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(fake))
	listing, err := loadKey(t, a2, "bus")
	if err != nil {
		t.Fatalf("loading bus: %v", err)
	}
	fake.err = boom
	if _, err := listing.Items[1].Next(screenCtx(t)); !errors.Is(err, boom) {
		t.Errorf("arrivals error = %v, want %v", err, boom)
	}
}

// TestBusArrivalsScreenExplainsEmptyAndTruncatedBranches: the arrivals view
// names why an answer is empty (no service today, or every pass behind the
// reference hour), says when the list was cut by the shared limit, and never
// invents a departure.
func TestBusArrivalsScreenExplainsEmptyAndTruncatedBranches(t *testing.T) {
	t.Run("all passes behind the reference hour", func(t *testing.T) {
		feed := movilidad.Feed{
			Routes:      []movilidad.Route{{ID: "rC6", ShortName: "C6", LongName: "Aeropuerto"}},
			Stops:       []movilidad.Stop{{ID: "102", Name: "Plaza de los Estudiantes"}},
			Trips:       map[string]movilidad.Trip{"t-c6": {ID: "t-c6", RouteID: "rC6", ServiceID: "s1", Headsign: "Aeropuerto"}},
			StopTimes:   map[string][]movilidad.StopTime{"102": {{TripID: "t-c6", ArrivalMinutes: 500, DepartureMinutes: 500, StopID: "102", Sequence: 1}}},
			ServiceDays: map[string]map[string]bool{"s1": {"20261213": true}},
			RetrievedAt: ciudadScreenRetrieved(),
		}
		a := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(&fakeBus{feed: feed}))
		listing, err := loadKey(t, a, "bus")
		if err != nil {
			t.Fatalf("loading bus: %v", err)
		}
		arrivals, err := listing.Items[0].Next(screenCtx(t))
		if err != nil {
			t.Fatalf("opening arrivals: %v", err)
		}
		if arrivals.Title != "Próximos del bus según el horario publicado · Plaza de los Estudiantes · 0 salidas" {
			t.Errorf("title = %q, want the count at zero", arrivals.Title)
		}
		if !hasLine(arrivals.Lines, "No quedan más salidas en el horario de hoy.") {
			t.Errorf("empty arrivals lines = %q, want the honest sentence of the CLI", arrivals.Lines)
		}
		if !strings.Contains(nodeText(arrivals), "Todas las salidas de hoy en la parada quedan detrás de la hora de referencia.") {
			t.Errorf("the arrivals screen lost the notice of the empty answer: %q", nodeText(arrivals))
		}
	})

	t.Run("no service today", func(t *testing.T) {
		feed := movilidad.Feed{
			Routes:      []movilidad.Route{{ID: "rC6", ShortName: "C6", LongName: "Aeropuerto"}},
			Stops:       []movilidad.Stop{{ID: "102", Name: "Plaza de los Estudiantes"}},
			Trips:       map[string]movilidad.Trip{"t-c6": {ID: "t-c6", RouteID: "rC6", ServiceID: "s1", Headsign: "Aeropuerto"}},
			StopTimes:   map[string][]movilidad.StopTime{"102": {{TripID: "t-c6", ArrivalMinutes: 700, DepartureMinutes: 700, StopID: "102", Sequence: 1}}},
			ServiceDays: map[string]map[string]bool{"s1": {"20261214": true}},
			RetrievedAt: ciudadScreenRetrieved(),
		}
		a := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(&fakeBus{feed: feed}))
		listing, err := loadKey(t, a, "bus")
		if err != nil {
			t.Fatalf("loading bus: %v", err)
		}
		arrivals, err := listing.Items[0].Next(screenCtx(t))
		if err != nil {
			t.Fatalf("opening arrivals: %v", err)
		}
		if !hasLine(arrivals.Lines, "Hoy no hay servicio en esta parada según el calendario del horario.") {
			t.Errorf("empty arrivals lines = %q, want the no-service sentence of the CLI", arrivals.Lines)
		}
	})

	t.Run("cut by the shared limit", func(t *testing.T) {
		times := make([]movilidad.StopTime, 0, listLimit+1)
		for i := 0; i <= listLimit; i++ {
			times = append(times, movilidad.StopTime{
				TripID:           "t-c6",
				ArrivalMinutes:   610 + i,
				DepartureMinutes: 610 + i,
				StopID:           "102",
				Sequence:         i + 1,
			})
		}
		feed := movilidad.Feed{
			Routes:      []movilidad.Route{{ID: "rC6", ShortName: "C6", LongName: "Aeropuerto"}},
			Stops:       []movilidad.Stop{{ID: "102", Name: "Plaza de los Estudiantes"}},
			Trips:       map[string]movilidad.Trip{"t-c6": {ID: "t-c6", RouteID: "rC6", ServiceID: "s1", Headsign: "Aeropuerto"}},
			StopTimes:   map[string][]movilidad.StopTime{"102": times},
			ServiceDays: map[string]map[string]bool{"s1": {"20261213": true}},
			RetrievedAt: ciudadScreenRetrieved(),
		}
		a := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(&fakeBus{feed: feed}))
		listing, err := loadKey(t, a, "bus")
		if err != nil {
			t.Fatalf("loading bus: %v", err)
		}
		arrivals, err := listing.Items[0].Next(screenCtx(t))
		if err != nil {
			t.Fatalf("opening arrivals: %v", err)
		}
		if arrivals.Title != fmt.Sprintf("Próximos del bus según el horario publicado · Plaza de los Estudiantes · %d salidas", listLimit) {
			t.Errorf("title = %q, want the count capped at %d", arrivals.Title, listLimit)
		}
		if !hasLine(arrivals.Lines, "    10:49  línea C6 → Aeropuerto") {
			t.Errorf("the capped arrivals screen lost the last departure under the limit:\n%q", arrivals.Lines)
		}
		if hasLine(arrivals.Lines, "    10:50  línea C6 → Aeropuerto") {
			t.Errorf("the arrivals screen rendered a departure past the limit:\n%q", arrivals.Lines)
		}
		if !hasLine(arrivals.Lines, "    … lista cortada por --limit: hay más salidas en el horario.") {
			t.Errorf("the capped arrivals screen lost the cut sentence of the CLI:\n%q", arrivals.Lines)
		}
	})
}

// tramScreenFeed is the TRAM timetable in miniature: two stops with their
// zones and lines, the trips and the passes of the day of service.
func tramScreenFeed() movilidad.Feed {
	zoneA := "A"
	zoneB := "B"
	return movilidad.Feed{
		Routes: []movilidad.Route{
			{ID: "r1", ShortName: "1", LongName: "Luceros - Benidorm", Color: "E30613"},
			{ID: "r2", ShortName: "2", LongName: "Luceros - San Vicente", TextColor: "000000"},
		},
		Stops: []movilidad.Stop{
			{ID: "2", Name: "Alicante - Luceros", Zone: &zoneA},
			{ID: "33", Name: "Benidorm", Zone: &zoneB},
		},
		Trips: map[string]movilidad.Trip{
			"t1": {ID: "t1", RouteID: "r1", ServiceID: "s1", Headsign: "Benidorm"},
			"t2": {ID: "t2", RouteID: "r2", ServiceID: "s1", Headsign: "San Vicente"},
		},
		StopTimes: map[string][]movilidad.StopTime{
			"2": {
				{TripID: "t1", ArrivalMinutes: 610, DepartureMinutes: 610, StopID: "2", Sequence: 1},
				{TripID: "t2", ArrivalMinutes: 630, DepartureMinutes: 630, StopID: "2", Sequence: 2},
			},
			"33": {
				{TripID: "t1", ArrivalMinutes: 700, DepartureMinutes: 700, StopID: "33", Sequence: 3},
			},
		},
		ServiceDays: map[string]map[string]bool{"s1": {"20261213": true}},
		RetrievedAt: ciudadScreenRetrieved(),
	}
}

// TestBusScreenLeavesAStopWithoutIDAsLeaf: a stop the feed publishes without
// an identifier stays a leaf of the listing instead of opening arrivals with
// an invented stop id.
func TestBusScreenLeavesAStopWithoutIDAsLeaf(t *testing.T) {
	feed := movilidad.Feed{
		Stops:       []movilidad.Stop{{Name: "Parada sin identificador"}},
		RetrievedAt: ciudadScreenRetrieved(),
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithBusSource(&fakeBus{feed: feed}))

	node, err := loadKey(t, a, "bus")
	if err != nil {
		t.Fatalf("loading bus: %v", err)
	}
	if len(node.Items) != 1 {
		t.Fatalf("items = %d, want one row for the stop", len(node.Items))
	}
	if node.Items[0].Next != nil {
		t.Errorf("a stop without an id opened an arrivals screen with an invented stop id")
	}
}

// TestTramScreenListsStopsWithLines: the row `tram` follows the CLI default
// behavior (no --stop): the stops with id, zone and lines, with the meta
// note, the attribution and the notice that says there are no live positions
// and no invented departures.
func TestTramScreenListsStopsWithLines(t *testing.T) {
	fake := &fakeTram{feed: tramScreenFeed()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTramSource(fake))

	node, err := loadKey(t, a, "tram")
	if err != nil {
		t.Fatalf("loading tram: %v", err)
	}
	if node.Title != "Paradas del TRAM · 2 paradas" {
		t.Errorf("title = %q, want the CLI header with the stop count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-MOV") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  Alicante - Luceros · id 2 · zona A · líneas 1, 2",
		"2  Benidorm · id 33 · zona B · líneas 1",
		"Fuente: Horario del TRAM: lo publica el operador en tramalicante.es (GTFS)",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the tram screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, "no publica posiciones en vivo") {
		t.Errorf("the tram screen lost the notice of the source: %q", text)
	}
	if strings.Contains(text, "línea 1 →") || strings.Contains(text, "línea 2 →") {
		t.Errorf("the tram listing invented departures without a stop filter: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the stops rendered as lines", len(node.Items))
	}
}

// TestTramScreenEmptyState: a filter that matches no stop says so honestly
// and keeps the note, the attribution and the notice.
func TestTramScreenEmptyState(t *testing.T) {
	fake := &fakeTram{feed: movilidad.Feed{RetrievedAt: ciudadScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTramSource(fake))

	node, err := loadKey(t, a, "tram")
	if err != nil {
		t.Fatalf("loading tram: %v", err)
	}
	if node.Title != "Paradas del TRAM · 0 paradas" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin paradas con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-MOV") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "no publica posiciones en vivo") {
		t.Errorf("the empty tram screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestTramScreenCapsTheListAtListLimit: the listing asks the use case for
// listLimit stops, so a feed with more renders only the first listLimit.
func TestTramScreenCapsTheListAtListLimit(t *testing.T) {
	stops := make([]movilidad.Stop, 0, listLimit+1)
	for i := 0; i <= listLimit; i++ {
		stops = append(stops, movilidad.Stop{
			ID:   fmt.Sprintf("S%02d", i),
			Name: fmt.Sprintf("Parada %02d", i),
		})
	}
	fake := &fakeTram{feed: movilidad.Feed{Stops: stops, RetrievedAt: ciudadScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTramSource(fake))

	node, err := loadKey(t, a, "tram")
	if err != nil {
		t.Fatalf("loading tram: %v", err)
	}
	if node.Title != fmt.Sprintf("Paradas del TRAM · %d paradas", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  Parada %02d · id S%02d · sin zona · ninguna línea del horario pasa por aquí", listLimit, listLimit-1, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the tram screen lost the last stop under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Parada %02d · id S%02d · sin zona · ninguna línea del horario pasa por aquí", listLimit+1, listLimit, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the tram screen rendered a stop past the limit: %q", extra)
	}
	if !strings.Contains(nodeText(node), fmt.Sprintf("El límite pedido se alcanzó (--limit %d)", listLimit)) {
		t.Errorf("the capped tram screen lost the limit notice of the use case: %q", nodeText(node))
	}
}

// TestTramScreenPropagatesErrors: a failing tram fetch answers with the error
// of the use case.
func TestTramScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("tram boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTramSource(&fakeTram{err: boom}))
	node, err := loadKey(t, a, "tram")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "TRAM" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// airScreenFeed is the RVVCCA dataset in miniature: two stations and three
// readings, with the band the network publishes (including «Sin datos»).
func airScreenFeed() aire.Feed {
	return aire.Feed{
		Stations: []aire.Station{
			{Code: "03014006", Name: "Alacant - El Pla"},
			{Code: "03014015", Name: "Alacant AP Parc Mar"},
		},
		Readings: []aire.Reading{
			{
				ID:          "03014015|PM2.5|11/12/2026|23:00",
				Source:      "EXT-AIRE",
				RetrievedAt: ciudadScreenRetrieved(),
				Station:     aire.Station{Code: "03014015", Name: "Alacant AP Parc Mar"},
				Parameter:   aire.Parameter{ID: "PM2.5", Description: "Partículas en Suspensión (< 2,5 µm)"},
				Value:       "3",
				Unit:        "ug/m3",
				Date:        "11/12/2026",
				Time:        "23:00",
				Color:       "Azul",
			},
			{
				ID:          "03014006|NO2|11/12/2026|23:00",
				Source:      "EXT-AIRE",
				RetrievedAt: ciudadScreenRetrieved(),
				Station:     aire.Station{Code: "03014006", Name: "Alacant - El Pla"},
				Parameter:   aire.Parameter{ID: "NO2", Description: "Dióxido de Nitrógeno"},
				Value:       "13",
				Unit:        "ug/m3",
				Date:        "11/12/2026",
				Time:        "23:00",
				Color:       "Azul",
			},
			{
				ID:          "03014006|C6H6|11/12/2026|23:00",
				Source:      "EXT-AIRE",
				RetrievedAt: ciudadScreenRetrieved(),
				Station:     aire.Station{Code: "03014006", Name: "Alacant - El Pla"},
				Parameter:   aire.Parameter{ID: "C6H6", Description: "Benceno"},
				Value:       "0.3",
				Unit:        "ug/m3",
				Date:        "11/12/2026",
				Time:        "23:00",
				Color:       "Sin datos",
			},
		},
		RetrievedAt: ciudadScreenRetrieved(),
	}
}

// TestAireScreenGroupsReadingsByStation: the row `aire` renders the same
// facts and wording the CLI readable output renders — the header with the
// counts, one block per station sorted by code, each reading with its hour,
// parameter, value, unit and published band — with the meta note, the
// attribution and the notice. Nothing is averaged or computed.
func TestAireScreenGroupsReadingsByStation(t *testing.T) {
	fake := &fakeAir{feed: airScreenFeed()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAirSource(fake))

	node, err := loadKey(t, a, "aire")
	if err != nil {
		t.Fatalf("loading aire: %v", err)
	}
	if node.Title != "Calidad del aire · 3 lecturas de 2 estaciones" {
		t.Errorf("title = %q, want the CLI header with the reading and station counts", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: EXT-AIRE") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	if len(fake.queries) != 1 {
		t.Errorf("air queries = %d, want one fetch asking for every station", len(fake.queries))
	}
	for _, want := range []string{
		"Alacant - El Pla (03014006)",
		"   11/12/2026 23:00 · NO2 (Dióxido de Nitrógeno) · 13 ug/m3 · banda Azul",
		"   11/12/2026 23:00 · C6H6 (Benceno) · 0.3 ug/m3 · banda Sin datos",
		"Alacant AP Parc Mar (03014015)",
		"   11/12/2026 23:00 · PM2.5 (Partículas en Suspensión (< 2,5 µm)) · 3 ug/m3 · banda Azul",
		"Fuente: Portal de datos abiertos de la Generalitat Valenciana (dadesobertes.gva.es): red de vigilancia y control de la contaminación atmosférica (RVVCCA)",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the air screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	readings, elPla, parcMar := 0, -1, -1
	for i, line := range node.Lines {
		if strings.HasPrefix(line, "   ") {
			readings++
		}
		if line == "Alacant - El Pla (03014006)" {
			elPla = i
		}
		if line == "Alacant AP Parc Mar (03014015)" {
			parcMar = i
		}
	}
	if readings != 3 {
		t.Errorf("the air screen rendered %d reading lines, want only the 3 the source publishes", readings)
	}
	if elPla < 0 || parcMar < 0 || elPla > parcMar {
		t.Errorf("the stations are not ordered by code: El Pla at %d, Parc Mar at %d", elPla, parcMar)
	}
	text := nodeText(node)
	if !strings.Contains(text, "Las lecturas son datos provisionales") {
		t.Errorf("the air screen lost the provisional notice of the use case: %q", text)
	}
	if !strings.Contains(text, "La hora es la solar que publica la fuente") {
		t.Errorf("the air screen lost the solar-time notice of the use case: %q", text)
	}
	if !strings.Contains(text, "Las lecturas servidas son de la fecha que publica la fuente (11/12/2026).") {
		t.Errorf("the air screen lost the date window of the notice: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the readings rendered as lines", len(node.Items))
	}
}

// TestAireScreenEmptyState: an answer with no readings says so honestly and
// keeps the note, the attribution and the notice.
func TestAireScreenEmptyState(t *testing.T) {
	fake := &fakeAir{feed: aire.Feed{RetrievedAt: ciudadScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAirSource(fake))

	node, err := loadKey(t, a, "aire")
	if err != nil {
		t.Fatalf("loading aire: %v", err)
	}
	if node.Title != "Calidad del aire · 0 lecturas de 0 estaciones" {
		t.Errorf("title = %q, want the counts at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin lecturas de calidad del aire con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: EXT-AIRE") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "Las lecturas son datos provisionales") {
		t.Errorf("the empty air screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestAireScreenPropagatesErrors: a failing air fetch answers with the error
// of the use case.
func TestAireScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("aire boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAirSource(&fakeAir{err: boom}))
	node, err := loadKey(t, a, "aire")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Calidad del aire" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// playasScreenFeed is the daily beach state in miniature: one beach with the
// full state of the platform (flag, quality, temperatures, weather, UV,
// multiline recommendation and publication stamp, with pH absent) and one
// beach whose state publishes nothing.
func playasScreenFeed() playas.Feed {
	green := "verde"
	quality := "Agua excelente"
	waterTemp := 17.92
	tempMax := 17.0
	tempMin := 11.0
	weather := "sol"
	windDir := "Viento este"
	windForce := 6.0
	humidity := 79.0
	uv := "UVI Máx: Baja"
	analysis := "2026-09-06T00:00:00"
	recommendation := "Calidad agua: Excelente\n\nAspecto agua: Excelente\nAspecto arena: Excelente"
	published := time.Date(2026, 12, 12, 22, 40, 0, 0, time.FixedZone("CET", 3600))
	publication := published
	return playas.Feed{
		Beaches: []playas.Beach{
			{
				ID:          "1",
				Name:        "Playa de San Juan",
				BlueFlag:    true,
				Source:      "SRC-PLAYAS",
				RetrievedAt: ciudadScreenRetrieved(),
				State: &playas.State{
					PublishedAt:    &published,
					Flag:           &green,
					Quality:        &quality,
					WaterTemp:      &waterTemp,
					TempMax:        &tempMax,
					TempMin:        &tempMin,
					Weather:        &weather,
					WindDirection:  &windDir,
					WindForce:      &windForce,
					Humidity:       &humidity,
					UVIndex:        &uv,
					AnalysisDate:   &analysis,
					Recommendation: &recommendation,
				},
			},
			{
				ID:          "2",
				Name:        "Playa de la Albufereta",
				Source:      "SRC-PLAYAS",
				RetrievedAt: ciudadScreenRetrieved(),
				State:       &playas.State{},
			},
		},
		Publication: &publication,
		RetrievedAt: ciudadScreenRetrieved(),
	}
}

// TestPlayasScreenListsBeachStateAndNotice: the row `playas` renders the same
// facts and wording the CLI readable output renders — blue flag, bathing
// flag, water quality, temperatures, weather, UV, jellyfish, pH, analysis
// day, the multiline recommendation and the publication stamp — with the meta
// note, the attribution and the notice of the use case.
func TestPlayasScreenListsBeachStateAndNotice(t *testing.T) {
	fake := &fakePlayas{feed: playasScreenFeed()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlayasSource(fake))

	node, err := loadKey(t, a, "playas")
	if err != nil {
		t.Fatalf("loading playas: %v", err)
	}
	if node.Title != "Estado de las playas · 2 playas" {
		t.Errorf("title = %q, want the CLI header with the beach count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PLAYAS") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  Playa de San Juan · bandera azul",
		"    Bandera de baño: verde",
		"    Calidad del agua: Agua excelente",
		"    Agua: 17.92 °C · Aire: 17/11 °C",
		"    Tiempo: sol · Viento: Viento este (fuerza 6) · Humedad: 79 %",
		"    Radiación UV: UVI Máx: Baja · Medusas: —",
		"    pH: — · Análisis del agua: 6 de septiembre de 2026",
		"    Nota de la plataforma:",
		"      Calidad agua: Excelente",
		"      Aspecto agua: Excelente",
		"      Aspecto arena: Excelente",
		"    Publicado: 2026-12-12 22:40",
		"2  Playa de la Albufereta · sin bandera azul",
		"    Bandera de baño: la plataforma no publica bandera ahora mismo",
		"    Calidad del agua: —",
		"    Agua: — °C · Aire: —/— °C",
		"    Tiempo: — · Viento: — (fuerza —) · Humedad: — %",
		"    Radiación UV: — · Medusas: —",
		"    pH: — · Análisis del agua: —",
		"    Publicado: —",
		"Fuente: Estado de playas: la concesionaria del servicio de agua de Alicante en la plataforma idrometeo.es",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the playas screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, "Estado publicado por la plataforma el 2026-12-12 22:40 (hora de Madrid).") {
		t.Errorf("the playas screen lost the publication notice of the use case: %q", text)
	}
	if !strings.Contains(text, "La plataforma no publica la bandera de baño de 1 de las playas servidas.") {
		t.Errorf("the playas screen lost the per-beach absence notice: %q", text)
	}
	if !strings.Contains(text, "La plataforma no publica ocupación ni aforo de las playas.") {
		t.Errorf("the playas screen lost the structural absence notice: %q", text)
	}
	notes := 0
	for _, line := range node.Lines {
		if line == "    Nota de la plataforma:" {
			notes++
		}
	}
	if notes != 1 {
		t.Errorf("the playas screen rendered %d recommendation blocks, want only the 1 the platform publishes", notes)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the beaches rendered as lines", len(node.Items))
	}
}

// TestPlayasScreenEmptyState: a filter that matches no beach says so honestly
// and keeps the note, the attribution and the notice.
func TestPlayasScreenEmptyState(t *testing.T) {
	fake := &fakePlayas{feed: playas.Feed{RetrievedAt: ciudadScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlayasSource(fake))

	node, err := loadKey(t, a, "playas")
	if err != nil {
		t.Fatalf("loading playas: %v", err)
	}
	if node.Title != "Estado de las playas · 0 playas" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin playas con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PLAYAS") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "La plataforma no publica ocupación ni aforo de las playas.") {
		t.Errorf("the empty playas screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestPlayasScreenCapsTheListAtListLimit: the listing asks the use case for
// listLimit beaches, so a feed with more renders only the first listLimit.
func TestPlayasScreenCapsTheListAtListLimit(t *testing.T) {
	beaches := make([]playas.Beach, 0, listLimit+1)
	for i := 0; i <= listLimit; i++ {
		beaches = append(beaches, playas.Beach{
			ID:          fmt.Sprintf("b%d", i),
			Name:        fmt.Sprintf("Playa %02d", i),
			RetrievedAt: ciudadScreenRetrieved(),
			State:       &playas.State{},
		})
	}
	fake := &fakePlayas{feed: playas.Feed{Beaches: beaches, RetrievedAt: ciudadScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlayasSource(fake))

	node, err := loadKey(t, a, "playas")
	if err != nil {
		t.Fatalf("loading playas: %v", err)
	}
	if node.Title != fmt.Sprintf("Estado de las playas · %d playas", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  Playa %02d · sin bandera azul", listLimit, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the playas screen lost the last beach under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Playa %02d · sin bandera azul", listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the playas screen rendered a beach past the limit: %q", extra)
	}
	if !strings.Contains(nodeText(node), fmt.Sprintf("El límite pedido se alcanzó (--limit %d)", listLimit)) {
		t.Errorf("the capped playas screen lost the limit notice of the use case: %q", nodeText(node))
	}
}

// TestPlayasScreenPropagatesErrors: a failing playas fetch answers with the
// error of the use case.
func TestPlayasScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("playas boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlayasSource(&fakePlayas{err: boom}))
	node, err := loadKey(t, a, "playas")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Playas" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// TestPlayasScreenKeepsAnUnreadableAnalysisDateAsPublished: a day the program
// cannot read is kept as it came instead of hidden or invented (P-04).
func TestPlayasScreenKeepsAnUnreadableAnalysisDateAsPublished(t *testing.T) {
	raw := "06/09/2026"
	feed := playas.Feed{
		Beaches: []playas.Beach{
			{
				ID:          "3",
				Name:        "Playa del Postiguet",
				RetrievedAt: ciudadScreenRetrieved(),
				State:       &playas.State{AnalysisDate: &raw},
			},
		},
		RetrievedAt: ciudadScreenRetrieved(),
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlayasSource(&fakePlayas{feed: feed}))

	node, err := loadKey(t, a, "playas")
	if err != nil {
		t.Fatalf("loading playas: %v", err)
	}
	if !hasLine(node.Lines, "    pH: — · Análisis del agua: 06/09/2026") {
		t.Errorf("the playas screen did not keep the published analysis date:\n%q", node.Lines)
	}
}

// TestCiudadCountHelpersSingular: the headers of the four screens of the
// CIUDAD group count with Spanish agreement, covering the singular branch and
// the plural at zero and two.
func TestCiudadCountHelpersSingular(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"bus stops 0", busStopCount(0), "0 paradas"},
		{"bus stops 1", busStopCount(1), "1 parada"},
		{"bus stops 2", busStopCount(2), "2 paradas"},
		{"bus departures 1", busDepartureCount(1), "1 salida"},
		{"bus departures 2", busDepartureCount(2), "2 salidas"},
		{"tram stops 1", tramStopCount(1), "1 parada"},
		{"tram stops 2", tramStopCount(2), "2 paradas"},
		{"air readings 1", airReadingCount(1), "1 lectura"},
		{"air readings 2", airReadingCount(2), "2 lecturas"},
		{"air stations 0", airStationCount(0), "0 estaciones"},
		{"air stations 1", airStationCount(1), "1 estación"},
		{"air stations 2", airStationCount(2), "2 estaciones"},
		{"beaches 0", beachCount(0), "0 playas"},
		{"beaches 1", beachCount(1), "1 playa"},
		{"beaches 2", beachCount(2), "2 playas"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

// ---------- VIDA DIARIA (1/2): farmacias, reciclaje, agua, zbe, grua (TUI-10) ----------

// vidaScreenRetrieved is the read instant the fakes of the five VIDA DIARIA
// screens share.
func vidaScreenRetrieved() time.Time {
	return time.Date(2026, 12, 13, 8, 50, 0, 0, time.UTC)
}

// fakeEco feeds the ecoparque page the recycling use case reads.
type fakeEco struct {
	page eco.Page
	err  error
}

func (f *fakeEco) Fetch(_ context.Context, _ eco.Query) (eco.Page, error) {
	if f.err != nil {
		return eco.Page{}, f.err
	}
	return f.page, nil
}

// fakeAgua feeds the cuts page the water use case reads.
type fakeAgua struct {
	page agua.Page
	err  error
}

func (f *fakeAgua) Fetch(_ context.Context, _ agua.Query) (agua.Page, error) {
	if f.err != nil {
		return agua.Page{}, f.err
	}
	return f.page, nil
}

// fakeZbe feeds the FAQ page the zbe use case reads.
type fakeZbe struct {
	page zbe.Page
	err  error
}

func (f *fakeZbe) Fetch(_ context.Context, _ zbe.Query) (zbe.Page, error) {
	if f.err != nil {
		return zbe.Page{}, f.err
	}
	return f.page, nil
}

// fakeGrua feeds the trámite sheet the towing use case reads.
type fakeGrua struct {
	sheet grua.Sheet
	err   error
}

func (f *fakeGrua) Fetch(_ context.Context, _ grua.Query) (grua.Sheet, error) {
	if f.err != nil {
		return grua.Sheet{}, f.err
	}
	return f.sheet, nil
}

// fakePlacesIndex feeds the local `places` index the equipamientos screen
// and the depot lookup of the towing use case read: the seam replaces the
// index on disk. list fixes the listing order of Facilities; rows answers
// Facility lookups by slug, falling back to list so one fixture serves both
// a listing and its ficha.
type fakePlacesIndex struct {
	rows        map[string]store.FacilityRow
	list        []store.FacilityRow
	err         error
	facilityErr error
}

func (f *fakePlacesIndex) Facility(slug string) (store.FacilityRow, bool, error) {
	if f.facilityErr != nil {
		return store.FacilityRow{}, false, f.facilityErr
	}
	if f.err != nil {
		return store.FacilityRow{}, false, f.err
	}
	if row, ok := f.rows[slug]; ok {
		return row, true, nil
	}
	for _, row := range f.list {
		if row.Slug == slug {
			return row, true, nil
		}
	}
	return store.FacilityRow{}, false, nil
}

func (f *fakePlacesIndex) Facilities() ([]store.FacilityRow, error) {
	if f.err != nil {
		return nil, f.err
	}
	if len(f.list) > 0 {
		return f.list, nil
	}
	out := make([]store.FacilityRow, 0, len(f.rows))
	for _, row := range f.rows {
		out = append(out, row)
	}
	return out, nil
}

func (f *fakePlacesIndex) SearchFacilities(string, int) ([]store.FacilityRow, error) {
	return nil, nil
}

// recyclingScreenPage is the ecoparque page in miniature: two published
// locations with their schedule and the two waste lists, and the ecopoint
// link of the concession holder.
func recyclingScreenPage() eco.Page {
	updated := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	return eco.Page{
		Parks: []eco.Park{
			{
				Location:     "Barítono Paco Latorre, 2",
				Hours:        "de lunes a viernes de 8:00 a 20:00 horas",
				NonHazardous: []string{"Vidrio", "Cartón"},
				Hazardous:    []string{"Pilas", "Aceite usado"},
			},
			{
				Location:     "Calle Otro, 5",
				Hours:        "de lunes a sábado de 9:00 a 14:00 horas",
				NonHazardous: []string{"Vidrio"},
				Hazardous:    []string{"Pilas"},
			},
		},
		EcopointURL: "https://tuhacesalicante.com/quienes-somos/ecopunto/",
		UpdatedAt:   &updated,
		RetrievedAt: vidaScreenRetrieved(),
	}
}

// TestReciclajeScreenRendersParksAndEnseresHandoff: the row `reciclaje`
// renders the same facts and wording the CLI readable output renders — the
// header with the count, each location with its schedule and the two
// published waste lists, the enseres handoff, the attribution and the notice
// — with the meta note.
func TestReciclajeScreenRendersParksAndEnseresHandoff(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithEcoSource(&fakeEco{page: recyclingScreenPage()}))

	node, err := loadKey(t, a, "reciclaje")
	if err != nil {
		t.Fatalf("loading reciclaje: %v", err)
	}
	if node.Title != "Ecoparques y ecopuntos · 2 ecoparques" {
		t.Errorf("title = %q, want the CLI header with the park count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-ECO") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  Barítono Paco Latorre, 2",
		"    Horario: de lunes a viernes de 8:00 a 20:00 horas",
		"    Residuos no peligrosos:",
		"      Vidrio",
		"      Cartón",
		"    Residuos peligrosos:",
		"      Pilas",
		"      Aceite usado",
		"2  Calle Otro, 5",
		"    Horario: de lunes a sábado de 9:00 a 14:00 horas",
		"Enseres (recogida de muebles y voluminosos) · solo handoff",
		"  Canal oficial: https://tuhacesalicante.com/",
		"  La solicitud la hace la persona: en la web de la concesionaria o llamando al servicio de limpieza (900 729 729). Todos los días salvo vísperas de festivo, dos enseres pequeños o uno grande por solicitud, junto al contenedor el día elegido. Este programa no envía nada: la solicitud es tuya (P-03).",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the reciclaje screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, "El calendario semanal de los ecopuntos no lo publica esta página en texto") {
		t.Errorf("the reciclaje screen lost the ecopoint notice of the use case: %q", text)
	}
	if !strings.Contains(text, "https://tuhacesalicante.com/quienes-somos/ecopunto/") {
		t.Errorf("the reciclaje screen lost the ecopoint link the notice publishes: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the parks rendered as lines", len(node.Items))
	}
}

// TestReciclajeScreenEmptyState: a filter that matches no location says so
// honestly and keeps the enseres handoff, the attribution and the notice.
func TestReciclajeScreenEmptyState(t *testing.T) {
	fake := &fakeEco{page: eco.Page{
		EcopointURL: "https://tuhacesalicante.com/quienes-somos/ecopunto/",
		RetrievedAt: vidaScreenRetrieved(),
	}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithEcoSource(fake))

	node, err := loadKey(t, a, "reciclaje")
	if err != nil {
		t.Fatalf("loading reciclaje: %v", err)
	}
	if node.Title != "Ecoparques y ecopuntos · 0 ecoparques" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin ecoparques con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !hasLine(node.Lines, "Enseres (recogida de muebles y voluminosos) · solo handoff") {
		t.Errorf("the empty reciclaje screen lost the enseres handoff: %q", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: SRC-ECO") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "El calendario semanal de los ecopuntos") {
		t.Errorf("the empty reciclaje screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestReciclajeScreenCapsTheListAtListLimit: the listing asks the use case
// for listLimit locations, so a page with more renders only the first ones
// and the notice of the use case says the list was cut.
func TestReciclajeScreenCapsTheListAtListLimit(t *testing.T) {
	parks := make([]eco.Park, 0, listLimit+1)
	for i := 0; i <= listLimit; i++ {
		parks = append(parks, eco.Park{
			Location:     fmt.Sprintf("Ubicación %02d", i),
			Hours:        "de lunes a viernes",
			NonHazardous: []string{"Vidrio"},
			Hazardous:    []string{"Pilas"},
		})
	}
	fake := &fakeEco{page: eco.Page{
		Parks:       parks,
		EcopointURL: "https://tuhacesalicante.com/quienes-somos/ecopunto/",
		RetrievedAt: vidaScreenRetrieved(),
	}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithEcoSource(fake))

	node, err := loadKey(t, a, "reciclaje")
	if err != nil {
		t.Fatalf("loading reciclaje: %v", err)
	}
	if node.Title != fmt.Sprintf("Ecoparques y ecopuntos · %d ecoparques", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  Ubicación %02d", listLimit, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the reciclaje screen lost the last park under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Ubicación %02d", listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the reciclaje screen rendered a park past the limit: %q", extra)
	}
	if !strings.Contains(nodeText(node), fmt.Sprintf("El límite pedido cortó la lista (--limit %d)", listLimit)) {
		t.Errorf("the capped reciclaje screen lost the limit notice of the use case: %q", nodeText(node))
	}
}

// TestReciclajeScreenPropagatesErrors: a failing ecoparque fetch answers with
// the error of the use case.
func TestReciclajeScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("eco boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithEcoSource(&fakeEco{err: boom}))
	node, err := loadKey(t, a, "reciclaje")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Reciclaje" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// aguaScreenPage is the cuts page in miniature: the intro, the dashboard the
// button links and the emergency phone, as the page publishes them.
func aguaScreenPage() agua.Page {
	return agua.Page{
		Intro:        "Cortes de agua programados. A continuación, encontrarás información de todas esas interrupciones.",
		DashboardURL: "https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a",
		Phone:        "900 720 720",
		RetrievedAt:  vidaScreenRetrieved(),
	}
}

// TestAguaScreenRendersHandoffAndPublishedFields: the row `agua` asks the use
// case for the `outages` subcommand and renders the same facts and wording
// the CLI readable output renders — the intro, the official channel, the
// emergency phone, the handoff instructions, the attribution and the notice
// — with the meta note.
func TestAguaScreenRendersHandoffAndPublishedFields(t *testing.T) {
	fake := &fakeAgua{page: aguaScreenPage()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAguaSource(fake))

	node, err := loadKey(t, a, "agua")
	if err != nil {
		t.Fatalf("loading agua: %v", err)
	}
	if node.Title != "Cortes de agua programados · solo handoff" {
		t.Errorf("title = %q, want the CLI header of the handoff", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: EXT-AGUA") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"Cortes de agua programados. A continuación, encontrarás información de todas esas interrupciones.",
		"Canal oficial: https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a",
		"Teléfono de averías e incidencias (24 h, 365 días): 900 720 720",
		"La concesionaria no publica en esa página ningún corte por calle, fecha ni hora: el detalle vive en el mapa de cortes programados que la propia página enlaza, y ábrelo tú. Para averías e incidencias, el teléfono de averías disponible las 24 h, los 365 días del año: 900 720 720. Este programa no envía nada y no consulta el mapa por ti.",
		"Fuente: Aguas de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the agua screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, "La página de cortes programados de la concesionaria no publica ninguna lista de cortes por calle, fecha u hora") {
		t.Errorf("the agua screen lost the notice of the use case: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the handoff rendered as lines", len(node.Items))
	}
}

// TestAguaScreenEmptyPageIsHonest: a page that publishes neither the channel
// nor the phone says so honestly instead of rendering the instructions alone.
func TestAguaScreenEmptyPageIsHonest(t *testing.T) {
	fake := &fakeAgua{page: agua.Page{RetrievedAt: vidaScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAguaSource(fake))

	node, err := loadKey(t, a, "agua")
	if err != nil {
		t.Fatalf("loading agua: %v", err)
	}
	if !hasLine(node.Lines, "La página no publica el canal oficial ni el teléfono de averías.") {
		t.Errorf("empty lines = %q, want the honest absence sentence", node.Lines)
	}
	if strings.Contains(nodeText(node), "Canal oficial: ") {
		t.Errorf("the empty agua screen invented a channel line: %q", node.Lines)
	}
	if !strings.Contains(node.Note, "fuente: EXT-AGUA") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), "La página de cortes programados de la concesionaria no publica ninguna lista") {
		t.Errorf("the empty agua screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestAguaScreenPropagatesErrors: a failing cuts fetch answers with the error
// of the use case.
func TestAguaScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("agua boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithAguaSource(&fakeAgua{err: boom}))
	node, err := loadKey(t, a, "agua")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Agua" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// zbeScreenPassageIndex is the local norm index in miniature: one stored
// ordenanza of the ZBE with one article, as `regs sync` stores it.
func zbeScreenPassageIndex() *fakeRegsIndex {
	return &fakeRegsIndex{
		rows: []store.RegulationRow{{
			ID:        "normativa-9",
			Title:     "Ordenanza de la Zona de Bajas Emisiones de Alicante",
			Source:    "SRC-NORMA",
			SourceURL: "https://www.alicante.es/es/normativa/ordenanza-zona-bajas-emisiones",
		}},
		stored: map[string]app.RegsStored{
			"normativa-9": {
				Title:       "Ordenanza de la Zona de Bajas Emisiones de Alicante",
				ApprovedBy:  "Pleno",
				ApprovedAt:  "2024-12-30",
				Bulletin:    "BOP",
				BulletinNum: "5",
				BulletinDay: "2025-01-09",
				RetrievedAt: "2026-12-11T08:00:00Z",
				Articles: []app.RegsStoredArticle{{
					Number:  "9",
					Heading: "Vehículos con etiqueta ambiental",
					Text:    "Podrán acceder los vehículos con etiqueta B, C, ECO o CERO.",
				}},
			},
		},
	}
}

// TestZbeScreenRendersCitedPassagesHandoffAndNotice: the row `zbe` renders
// the same facts and wording the CLI readable output renders — the cited
// passages with their reference, verbatim text between guillemets and links,
// the closing line that this program does not decide the access, the alta
// handoff, the attribution and the notice — with the meta note.
func TestZbeScreenRendersCitedPassagesHandoffAndNotice(t *testing.T) {
	fake := &fakeZbe{page: zbe.Page{
		FAQs: []zbe.FAQ{
			{
				Number:   4,
				Question: "¿Qué es la ZBE?",
				Answer:   "Es la zona de bajas emisiones.\nSe aplica en el centro.",
				Links:    []string{"https://www.alicante.es/es/contenidos/zbe", "https://www.alicante.es/es/contenidos/otra"},
			},
			{Number: 5, Question: "¿Dónde se aplica?", Answer: "En el distrito centro."},
		},
		RetrievedAt: vidaScreenRetrieved(),
	}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithZbeSource(fake), app.WithRegsIndex(zbeScreenPassageIndex(), nil))

	node, err := loadKey(t, a, "zbe")
	if err != nil {
		t.Fatalf("loading zbe: %v", err)
	}
	if node.Title != "Zona de Bajas Emisiones (ZBE) · 3 pasajes citados" {
		t.Errorf("title = %q, want the CLI header with the passage count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-ZBE") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  Pregunta 4 — ¿Qué es la ZBE?",
		"    «Es la zona de bajas emisiones.",
		"    Se aplica en el centro.»",
		"    Enlaces: https://www.alicante.es/es/contenidos/zbe · https://www.alicante.es/es/contenidos/otra",
		"2  Pregunta 5 — ¿Dónde se aplica?",
		"    «En el distrito centro.»",
		"3  Artículo 9 · Ordenanza de la Zona de Bajas Emisiones de Alicante, BOP nº 5 de 9-1-2025",
		"    Vehículos con etiqueta ambiental",
		"    «Podrán acceder los vehículos con etiqueta B, C, ECO o CERO.»",
		"Este programa no decide sobre el acceso: cita la ordenanza (BOP) y la página de preguntas frecuentes; el alta y la solicitud los hace la persona.",
		"Alta en la plataforma · solo handoff",
		"  Canal oficial: https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante",
		"  El alta y la consulta de la ZBE se hacen en los canales del Ayuntamiento: en persona en el OAC (Plaza del Ayuntamiento, nº 5, 1º piso) o en la web municipal que la propia página enlaza. La solicitud es tuya: este programa no envía nada.",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the zbe screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, "Los pasajes se citan tal como los escriben sus fuentes") {
		t.Errorf("the zbe screen lost the notice of the use case: %q", text)
	}
	if !strings.Contains(text, "Ordenanza: Ordenanza de la Zona de Bajas Emisiones de Alicante (Pleno de 30-12-2024, BOP nº 5 de 9-1-2025).") {
		t.Errorf("the zbe screen lost the stored identity of the ordenanza: %q", text)
	}
	if strings.Contains(strings.ToLower(text), "puedes entrar") || strings.Contains(strings.ToLower(text), "no puedes") {
		t.Errorf("the zbe screen invented a verdict over the access: %q", text)
	}
}

// TestZbeScreenEmptyPassagesKeepsTheHandoffAndTheSyncNotice: an empty answer
// says so honestly, keeps the handoff and carries the regs sync cause the use
// case writes in its notice.
func TestZbeScreenEmptyPassagesKeepsTheHandoffAndTheSyncNotice(t *testing.T) {
	fake := &fakeZbe{page: zbe.Page{RetrievedAt: vidaScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithZbeSource(fake), app.WithRegsIndex(&fakeRegsIndex{}, nil))

	node, err := loadKey(t, a, "zbe")
	if err != nil {
		t.Fatalf("loading zbe: %v", err)
	}
	if node.Title != "Zona de Bajas Emisiones (ZBE) · 0 pasajes citados" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin pasajes con los filtros indicados.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if !hasLine(node.Lines, "Alta en la plataforma · solo handoff") {
		t.Errorf("the empty zbe screen lost the alta handoff: %q", node.Lines)
	}
	if !strings.Contains(nodeText(node), "La ordenanza de la ZBE no está en el índice local de normativa: ejecuta `regs sync`") {
		t.Errorf("the empty zbe screen lost the sync notice of the use case: %q", nodeText(node))
	}
}

// TestZbeScreenCapsTheListAtListLimit: the listing asks the use case for
// listLimit passages, so a page with more renders only the first ones and the
// notice of the use case says the list was cut.
func TestZbeScreenCapsTheListAtListLimit(t *testing.T) {
	faqs := make([]zbe.FAQ, 0, listLimit+1)
	for i := 0; i <= listLimit; i++ {
		faqs = append(faqs, zbe.FAQ{
			Number:   i + 1,
			Question: fmt.Sprintf("¿Pregunta %02d?", i),
			Answer:   "Respuesta publicada.",
		})
	}
	fake := &fakeZbe{page: zbe.Page{FAQs: faqs, RetrievedAt: vidaScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithZbeSource(fake), app.WithRegsIndex(&fakeRegsIndex{}, nil))

	node, err := loadKey(t, a, "zbe")
	if err != nil {
		t.Fatalf("loading zbe: %v", err)
	}
	if node.Title != fmt.Sprintf("Zona de Bajas Emisiones (ZBE) · %d pasajes citados", listLimit) {
		t.Errorf("title = %q, want the count capped at %d", node.Title, listLimit)
	}
	if want := fmt.Sprintf("%d  Pregunta %d — ¿Pregunta %02d?", listLimit, listLimit, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the zbe screen lost the last passage under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Pregunta %d — ¿Pregunta %02d?", listLimit+1, listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the zbe screen rendered a passage past the limit: %q", extra)
	}
	if !strings.Contains(nodeText(node), fmt.Sprintf("El límite pedido cortó la lista (--limit %d)", listLimit)) {
		t.Errorf("the capped zbe screen lost the limit notice of the use case: %q", nodeText(node))
	}
}

// TestZbeScreenPropagatesErrors: a failing FAQ fetch answers with the error
// of the use case.
func TestZbeScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("zbe boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithZbeSource(&fakeZbe{err: boom}), app.WithRegsIndex(&fakeRegsIndex{}, nil))
	node, err := loadKey(t, a, "zbe")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "ZBE" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// gruaScreenSheet is the trámite sheet in miniature: where the depot is, the
// fee groups with their own headings, the remission to the fiscal ordinance,
// the documentation and the annex link.
func gruaScreenSheet() grua.Sheet {
	return grua.Sheet{
		Title:     "Retirada del depósito municipal de un vehículo que ha sido retirado por encontrarse mal estacionado",
		Where:     "Diríjase al Depósito Municipal de Vehículos de la calle Metalurgias s/n, donde deberá abonar las tasas correspondientes al remolque y a la estancia del vehículo.",
		FeesIntro: "La cuota tributaria exigida es la siguiente:",
		Fees: []grua.FeeGroup{
			{Heading: "Retiradas de vehículos de la vía pública.", Lines: []string{"Turismos: 100,00 €", "Motocicletas: 50,00 €"}},
			{Heading: "Cuotas por almacenaje de vehículos.", Lines: []string{"Turismos: 15,00 € por día"}},
		},
		Ordinance:     "Para más información, consulte la ordenanza fiscal por la cual se regulan las tasas de servicios generales.",
		Documentation: []string{"Documento 1", "Documento 2"},
		Annexes:       []grua.Annex{{Label: "Autorización de retirada", URL: "https://www.alicante.es/es/documento.pdf"}},
		PublishedAt:   "2026-12-10T09:00:00+01:00",
		RetrievedAt:   vidaScreenRetrieved(),
	}
}

// gruaScreenDepotRow is the depot facility sheet as the local `places` index
// stores it.
func gruaScreenDepotRow() store.FacilityRow {
	return store.FacilityRow{
		Slug:        "deposito-municipal-vehiculos-babel",
		Title:       "Depósito Municipal de Vehículos",
		Kind:        "Equipamientos",
		Address:     "Calle Metalurgias s/n",
		Schedule:    "Nunca cierra.",
		SourceURL:   "https://www.alicante.es/es/equipamientos/deposito-municipal-vehiculos-babel",
		RetrievedAt: "2026-12-11T08:00:00Z",
	}
}

// TestGruaScreenRendersTheSheetFeesDepotAndNotice: the row `grua` renders the
// same facts and wording the CLI readable output renders — the where
// sentence, the fee groups with their own headings, the remission to the
// fiscal ordinance, the documentation, the annexes, the depot block with its
// source and date, the attribution and the notice — with the meta note.
func TestGruaScreenRendersTheSheetFeesDepotAndNotice(t *testing.T) {
	index := &fakePlacesIndex{rows: map[string]store.FacilityRow{
		"deposito-municipal-vehiculos-babel": gruaScreenDepotRow(),
	}}
	a := app.New("0.1-test",
		app.WithClock(screenClock),
		app.WithTowingSource(&fakeGrua{sheet: gruaScreenSheet()}),
		app.WithPlacesIndex(index, nil),
	)

	node, err := loadKey(t, a, "grua")
	if err != nil {
		t.Fatalf("loading grua: %v", err)
	}
	if node.Title != "Depósito municipal de vehículos · Retirada del depósito municipal de un vehículo que ha sido retirado por encontrarse mal estacionado" {
		t.Errorf("title = %q, want the CLI header with the sheet title", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-GRUA") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"Dónde (tal como lo publica la ficha):",
		"    Diríjase al Depósito Municipal de Vehículos de la calle Metalurgias s/n, donde deberá abonar las tasas correspondientes al remolque y a la estancia del vehículo.",
		"La cuota tributaria exigida es la siguiente:",
		"· Retiradas de vehículos de la vía pública.",
		"    - Turismos: 100,00 €",
		"    - Motocicletas: 50,00 €",
		"· Cuotas por almacenaje de vehículos.",
		"    - Turismos: 15,00 € por día",
		"Para más información, consulte la ordenanza fiscal por la cual se regulan las tasas de servicios generales.",
		"Documentación a presentar:",
		"    - Documento 1",
		"    - Documento 2",
		"Anexos:",
		"    - Autorización de retirada: https://www.alicante.es/es/documento.pdf",
		"Horario del depósito (ficha de equipamiento, índice local de `places`):",
		"    Depósito Municipal de Vehículos · Calle Metalurgias s/n",
		"    Horario: Nunca cierra.",
		"    Fuente: SRC-EQUIP · https://www.alicante.es/es/equipamientos/deposito-municipal-vehiculos-babel",
		"    Leído del índice el 2026-12-11T08:00:00Z",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the grua screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, app.TowingFeesNotice) {
		t.Errorf("the grua screen lost the fees notice of the use case: %q", text)
	}
	if !strings.Contains(text, app.TowingNoOnlineLookupNotice) {
		t.Errorf("the grua screen lost the no-online-lookup notice of the use case: %q", text)
	}
	if !strings.Contains(text, app.TowingDepotScheduleNotice) {
		t.Errorf("the grua screen lost the depot schedule notice of the use case: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the sheet rendered as lines", len(node.Items))
	}
}

// TestGruaScreenDepotMissingServesNoHours: an index without the depot sheet
// says so honestly and invents no schedule, with the notice of the use case.
func TestGruaScreenDepotMissingServesNoHours(t *testing.T) {
	a := app.New("0.1-test",
		app.WithClock(screenClock),
		app.WithTowingSource(&fakeGrua{sheet: gruaScreenSheet()}),
		app.WithPlacesIndex(&fakePlacesIndex{}, nil),
	)

	node, err := loadKey(t, a, "grua")
	if err != nil {
		t.Fatalf("loading grua: %v", err)
	}
	if !hasLine(node.Lines, "    El índice local no tiene todavía la ficha del depósito: no se sirve ningún horario porque no se inventa (ejecuta `places sync`).") {
		t.Errorf("the grua screen lost the honest depot absence sentence:\n%q", node.Lines)
	}
	if !strings.Contains(nodeText(node), app.TowingDepotMissingNotice) {
		t.Errorf("the grua screen lost the depot-missing notice of the use case: %q", nodeText(node))
	}
}

// TestGruaScreenEmptyAnswerIsHonest: a sheet that publishes nothing says so
// honestly instead of rendering empty headings.
func TestGruaScreenEmptyAnswerIsHonest(t *testing.T) {
	a := app.New("0.1-test",
		app.WithClock(screenClock),
		app.WithTowingSource(&fakeGrua{}),
		app.WithPlacesIndex(&fakePlacesIndex{}, nil),
	)

	node, err := loadKey(t, a, "grua")
	if err != nil {
		t.Fatalf("loading grua: %v", err)
	}
	if node.Title != "Depósito municipal de vehículos" {
		t.Errorf("title = %q, want the screen name without a published sheet title", node.Title)
	}
	if !hasLine(node.Lines, "La ficha del trámite no publica los datos de la retirada.") {
		t.Errorf("empty lines = %q, want the honest absence sentence", node.Lines)
	}
	if strings.Contains(nodeText(node), "Horario del depósito") {
		t.Errorf("the empty grua screen rendered the depot block with no sheet: %q", node.Lines)
	}
}

// TestGruaScreenPropagatesErrors: a failing sheet fetch answers with the
// error of the use case.
func TestGruaScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("grua boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithTowingSource(&fakeGrua{err: boom}))
	node, err := loadKey(t, a, "grua")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Grúa" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// TestFarmaciasScreenRendersTheHandoffAndNotice: the row `farmacias` renders
// the handoff of the Colegio — the official searcher, the instructions and
// the telephone — with the meta note, the attribution and the notice of the
// use case. It never invents a duty pharmacy and never copies the roster.
func TestFarmaciasScreenRendersTheHandoffAndNotice(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock))

	node, err := loadKey(t, a, "farmacias")
	if err != nil {
		t.Fatalf("loading farmacias: %v", err)
	}
	if node.Title != "Farmacias de guardia · Colegio Oficial de Farmacéuticos de Alicante" {
		t.Errorf("title = %q, want the Colegio handoff header", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: EXT-FARMA") || !strings.Contains(node.Note, "leído: 2026-12-13T09:00:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"Buscador oficial: https://cofalicante.com/farmacias-de-guardia/",
		"Abre el buscador oficial del Colegio, elige la localidad; si no responde, llama al 965 123 123.",
		"Fuente: Colegio Oficial de Farmacéuticos de Alicante",
		"El turno de guardia lo publica el Colegio Oficial de Farmacéuticos de Alicante y sus condiciones no permiten reutilizar su base de datos, así que este programa no la copia: abre el buscador oficial o llama al Colegio.",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the farmacias screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the handoff rendered as lines", len(node.Items))
	}
}

// TestFarmaciasNodeHonestBranches: a handoff answer without searcher nor
// instructions says so honestly instead of rendering an empty searcher line,
// and an answer with only the searcher renders it without inventing
// instructions.
func TestFarmaciasNodeHonestBranches(t *testing.T) {
	empty := pharmaciesNode(app.PharmaciesResult{})
	if !hasLine(empty.Lines, "El Colegio no publica el buscador ni las instrucciones en esta respuesta.") {
		t.Errorf("empty lines = %q, want the honest absence sentence", empty.Lines)
	}
	if strings.Contains(nodeText(empty), "Buscador oficial: ") {
		t.Errorf("an empty handoff invented a searcher line: %q", empty.Lines)
	}

	urlOnly := pharmaciesNode(app.PharmaciesResult{Handoff: output.Handoff{URL: "https://cofalicante.com/farmacias-de-guardia/"}})
	if !hasLine(urlOnly.Lines, "Buscador oficial: https://cofalicante.com/farmacias-de-guardia/") {
		t.Errorf("urlOnly lines = %q, want the published searcher", urlOnly.Lines)
	}
	if len(urlOnly.Lines) != 1 {
		t.Errorf("urlOnly lines = %q, want only the searcher line", urlOnly.Lines)
	}
}

// TestAguaScreenNodeWithoutIntroKeepsChannelAndPhone: a page that publishes
// the channel and the phone but no intro renders both without the intro line
// nor the honest absence sentence.
func TestAguaScreenNodeWithoutIntroKeepsChannelAndPhone(t *testing.T) {
	node := waterScreenNode(app.WaterResult{Outage: app.WaterOutage{
		MapURL: "https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a",
		Phone:  "900 720 720",
	}})
	if !hasLine(node.Lines, "Canal oficial: https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a") {
		t.Errorf("lines = %q, want the published channel", node.Lines)
	}
	if !hasLine(node.Lines, "Teléfono de averías e incidencias (24 h, 365 días): 900 720 720") {
		t.Errorf("lines = %q, want the published phone", node.Lines)
	}
	if strings.Contains(nodeText(node), "La página no publica el canal oficial") {
		t.Errorf("a page with channel and phone rendered the absence sentence: %q", node.Lines)
	}
}

// TestZbeScreenArticleWithoutHeadingRendersOnlyTheReference: an article the
// stored index carries without a rubric renders its reference and its text
// without an empty heading line.
func TestZbeScreenArticleWithoutHeadingRendersOnlyTheReference(t *testing.T) {
	index := &fakeRegsIndex{
		rows: []store.RegulationRow{{
			ID:        "normativa-9",
			Title:     "Ordenanza de la Zona de Bajas Emisiones de Alicante",
			Source:    "SRC-NORMA",
			SourceURL: "https://www.alicante.es/es/normativa/ordenanza-zona-bajas-emisiones",
		}},
		stored: map[string]app.RegsStored{
			"normativa-9": {
				Title:       "Ordenanza de la Zona de Bajas Emisiones de Alicante",
				RetrievedAt: "2026-12-11T08:00:00Z",
				Articles: []app.RegsStoredArticle{{
					Number: "3",
					Text:   "Texto sin rúbrica del artículo.",
				}},
			},
		},
	}
	fake := &fakeZbe{page: zbe.Page{RetrievedAt: vidaScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithZbeSource(fake), app.WithRegsIndex(index, nil))

	node, err := loadKey(t, a, "zbe")
	if err != nil {
		t.Fatalf("loading zbe: %v", err)
	}
	if !hasLine(node.Lines, "1  Artículo 3 · Ordenanza de la Zona de Bajas Emisiones de Alicante") {
		t.Errorf("lines = %q, want the article reference without a BOP the stored row lacks", node.Lines)
	}
	if !hasLine(node.Lines, "    «Texto sin rúbrica del artículo.»") {
		t.Errorf("lines = %q, want the published article text between guillemets", node.Lines)
	}
	for i, line := range node.Lines {
		if line != "1  Artículo 3 · Ordenanza de la Zona de Bajas Emisiones de Alicante" {
			continue
		}
		if i+1 >= len(node.Lines) || node.Lines[i+1] != "    «Texto sin rúbrica del artículo.»" {
			t.Errorf("the article without a rubric rendered a heading line between its reference and its text: %q", node.Lines)
		}
	}
}

// TestGruaScreenDepotWithoutAddressNorIndexDate: a stored depot row with no
// address and no readable index stamp renders the name and the schedule
// without inventing an address or a date (P-04).
func TestGruaScreenDepotWithoutAddressNorIndexDate(t *testing.T) {
	index := &fakePlacesIndex{rows: map[string]store.FacilityRow{
		"deposito-municipal-vehiculos-babel": {
			Slug:      "deposito-municipal-vehiculos-babel",
			Title:     "Depósito Municipal de Vehículos",
			Schedule:  "Nunca cierra.",
			SourceURL: "https://www.alicante.es/es/equipamientos/deposito-municipal-vehiculos-babel",
		},
	}}
	a := app.New("0.1-test",
		app.WithClock(screenClock),
		app.WithTowingSource(&fakeGrua{sheet: gruaScreenSheet()}),
		app.WithPlacesIndex(index, nil),
	)

	node, err := loadKey(t, a, "grua")
	if err != nil {
		t.Fatalf("loading grua: %v", err)
	}
	if !hasLine(node.Lines, "    Depósito Municipal de Vehículos") {
		t.Errorf("lines = %q, want the depot name without an address the row lacks", node.Lines)
	}
	for _, line := range node.Lines {
		if strings.HasPrefix(line, "    Leído del índice el ") {
			t.Errorf("the depot row without a readable stamp rendered a date: %q", line)
		}
	}
}

// ---------- TUI-10B ----------

// fakeStreet feeds the address service of the Guía Urbana: the informative
// screen of «calle» must never query it, so the counters pin that the source
// is left alone.
type fakeStreet struct {
	suggestions   guia.Suggestions
	geometry      guia.Geometry
	err           error
	fetchCalls    []string
	geometryCalls []string
}

func (f *fakeStreet) Fetch(_ context.Context, text string, _ guia.Query) (guia.Suggestions, error) {
	f.fetchCalls = append(f.fetchCalls, text)
	if f.err != nil {
		return guia.Suggestions{}, f.err
	}
	return f.suggestions, nil
}

func (f *fakeStreet) FetchGeometry(_ context.Context, code string, _ guia.Query) (guia.Geometry, error) {
	f.geometryCalls = append(f.geometryCalls, code)
	if f.err != nil {
		return guia.Geometry{}, f.err
	}
	return f.geometry, nil
}

// fakePerdidos feeds the contenidos page the lost-found use case reads.
type fakePerdidos struct {
	page perdidos.Page
	err  error
}

func (f *fakePerdidos) Fetch(_ context.Context, _ perdidos.Query) (perdidos.Page, error) {
	if f.err != nil {
		return perdidos.Page{}, f.err
	}
	return f.page, nil
}

// fakeIncidencias feeds the trámite sheet the report-issue use case reads.
type fakeIncidencias struct {
	page incidencias.Page
	err  error
}

func (f *fakeIncidencias) Fetch(_ context.Context, _ incidencias.Query) (incidencias.Page, error) {
	if f.err != nil {
		return incidencias.Page{}, f.err
	}
	return f.page, nil
}

// equipamientosScreenRows is the two-sheet local index the equipamientos
// tests feed: one full sheet and one that publishes no type, barrio nor
// address (P-04).
func equipamientosScreenRows() []store.FacilityRow {
	return []store.FacilityRow{
		{
			Slug:        "biblioteca-central-florida-babel",
			Title:       "Biblioteca Central Florida-Babel",
			Kind:        "Bibliotecas",
			Lineage:     "Equipamientos culturales › Bibliotecas",
			Address:     "Calle Vicente Chávarri, 47, 1º, 03007",
			Phones:      "965 123 456\n965 654 321",
			Email:       "biblioteca@ejemplo.test",
			Schedule:    "Invierno\nSala adultos:\nDe lunes a viernes, de 9:30 h a 20:00 h",
			Description: "En esta Biblioteca Pública Municipal puedes encontrar servicios de lectura en sala.",
			District:    "Florida Baja, Polígono Babel",
			GuideURL:    "https://guiaurbana.alicante.es?lat=38.3388381&lon=-0.5139131&z=8",
			ChangedAt:   "2024-07-10",
			PublishedAt: "2024-07-10T08:00:00+01:00",
			SourceURL:   "https://www.alicante.es/es/equipamientos/biblioteca-central-florida-babel",
			RetrievedAt: "2026-12-13T08:00:00Z",
		},
		{
			Slug:        "mercado-sin-tipo",
			Title:       "Mercado sin tipo",
			SourceURL:   "https://www.alicante.es/es/equipamientos/mercado-sin-tipo",
			RetrievedAt: "2026-12-13T08:00:00Z",
		},
	}
}

// objetosPerdidosScreenPage is the contenidos page in miniature: the
// procedure, the hours, the office and the announcement of the online
// portal as the page publishes them.
func objetosPerdidosScreenPage() perdidos.Page {
	announced := true
	return perdidos.Page{
		Title: "Objetos perdidos",
		Procedure: []string{
			"Si usted ha encontrado algún objeto perdido debe entregarlo a cualquiera de nuestros Agentes.",
			"En breve dispondremos de un portal on line para realizar consultas.",
		},
		Hours:                []string{"Atención presencial en las oficinas: 8:00 h. a 13:30 h.", "SÁBADOS, DOMINGOS Y FESTIVOS CERRADO."},
		Office:               "Oficina situada en Avda. D. Julián Besteiro nº 15 (Edificio Jefatura Policía Local)",
		OnlineQueryAnnounced: &announced,
		PublishedAt:          "2026-12-01T08:00:00+01:00",
		RetrievedAt:          vidaScreenRetrieved(),
	}
}

// avisoScreenPage is the trámite sheet in miniature: the general list with
// its links and phones, the concessionaries' list and the form link.
func avisoScreenPage() incidencias.Page {
	return incidencias.Page{
		General: []incidencias.Channel{
			{
				Text:   "A través del siguiente FORMULARIO.",
				Links:  []incidencias.Link{{Label: "FORMULARIO", URL: "https://www.alicante.es/es/formularios/formulario-avisos"}},
				Phones: []string{},
			},
			{
				Text:   "A través del Servicio de Atención Telefónica 010.",
				Links:  []incidencias.Link{{Label: "Servicio de Atención Telefónica 010", URL: "https://www.alicante.es/es/contenidos/servicio-atencion-telefonica-010"}},
				Phones: []string{"[[TELEFONO_OCULTO]]"},
			},
		},
		Concessionaries: []incidencias.Channel{
			{
				Text:   "Aguas de Alicante: Tel. [[TELEFONO_OCULTO]] / www.aguasdealicante.es/contacta",
				Links:  []incidencias.Link{{Label: "www.aguasdealicante.es/contacta", URL: "http://www.aguasdealicante.es/contacta"}},
				Phones: []string{"[[TELEFONO_OCULTO]]"},
			},
		},
		FormURL:     "https://www.alicante.es/es/formularios/formulario-avisos",
		RetrievedAt: vidaScreenRetrieved(),
	}
}

// TestEquipamientosScreenListsPlacesAndOpensTheFicha: the row
// `equipamientos` lists the local index the way the CLI listing does — the
// header with the count, each place with its published type and barrio, its
// address and no open_now the use case did not compute — with the meta note,
// the attribution and the notice, and each place is one Enter away from its
// full sheet (`places show`).
func TestEquipamientosScreenListsPlacesAndOpensTheFicha(t *testing.T) {
	index := &fakePlacesIndex{list: equipamientosScreenRows()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacesIndex(index, nil))

	node, err := loadKey(t, a, "equipamientos")
	if err != nil {
		t.Fatalf("loading equipamientos: %v", err)
	}
	if node.Title != "Equipamientos municipales · 2 equipamientos" {
		t.Errorf("title = %q, want the CLI header with the count", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-EQUIP") || !strings.Contains(node.Note, "leído: 2026-12-13T09:00:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"1  Biblioteca Central Florida-Babel",
		"    Bibliotecas · barrio Florida Baja, Polígono Babel",
		"    Calle Vicente Chávarri, 47, 1º, 03007",
		"2  Mercado sin tipo",
		"    sin tipo publicado",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the equipamientos screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	if strings.Contains(nodeText(node), "Ahora:") {
		t.Errorf("the listing computed open_now without being asked: %q", node.Lines)
	}
	if !strings.Contains(nodeText(node), app.PlacesNotice) {
		t.Errorf("the equipamientos screen lost the notice of the use case: %q", nodeText(node))
	}
	if len(node.Items) != 2 {
		t.Fatalf("items = %d, want one selectable place per row", len(node.Items))
	}
	if node.Items[0].Label != "Biblioteca Central Florida-Babel" {
		t.Errorf("first item label = %q, want the place name", node.Items[0].Label)
	}

	sheet, err := node.Items[0].Next(screenCtx(t))
	if err != nil {
		t.Fatalf("opening the ficha: %v", err)
	}
	if sheet.Title != "Biblioteca Central Florida-Babel" {
		t.Errorf("ficha title = %q, want the place name", sheet.Title)
	}
	if !strings.Contains(sheet.Note, "fuente: SRC-EQUIP") || !strings.Contains(sheet.Note, "leído: 2026-12-13T09:00:00Z") {
		t.Errorf("ficha note = %q, want the source and the retrieval instant", sheet.Note)
	}
	for _, want := range []string{
		"    Bibliotecas · barrio Florida Baja, Polígono Babel",
		"    Dirección: Calle Vicente Chávarri, 47, 1º, 03007",
		"    Teléfono: 965 123 456",
		"    Teléfono: 965 654 321",
		"    Correo: biblioteca@ejemplo.test",
		"  Horario (tal como lo publica la ficha):",
		"    Invierno",
		"    Sala adultos:",
		"    De lunes a viernes, de 9:30 h a 20:00 h",
		"  En esta Biblioteca Pública Municipal puedes encontrar servicios de lectura en sala.",
		"  Guía Urbana: https://guiaurbana.alicante.es?lat=38.3388381&lon=-0.5139131&z=8",
		"  Última actualización de la ficha: 2024-07-10",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(sheet.Lines, want) {
			t.Errorf("the equipamientos ficha lost the line %q:\n%q", want, sheet.Lines)
		}
	}
	if strings.Contains(nodeText(sheet), "Ahora:") {
		t.Errorf("the ficha computed open_now without being asked: %q", sheet.Lines)
	}
	if !strings.Contains(nodeText(sheet), app.PlacesNotice) {
		t.Errorf("the equipamientos ficha lost the notice of the use case: %q", nodeText(sheet))
	}
	if len(sheet.Items) != 0 {
		t.Errorf("ficha items = %d, want the sheet rendered as lines", len(sheet.Items))
	}
}

// TestEquipamientosScreenEmptyState: an empty local index says so honestly and
// keeps the notice that sends the person to `places sync`.
func TestEquipamientosScreenEmptyState(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacesIndex(&fakePlacesIndex{}, nil))

	node, err := loadKey(t, a, "equipamientos")
	if err != nil {
		t.Fatalf("loading equipamientos: %v", err)
	}
	if node.Title != "Equipamientos municipales · 0 equipamientos" {
		t.Errorf("title = %q, want the count at zero", node.Title)
	}
	if !hasLine(node.Lines, "Sin equipamientos que servir.") {
		t.Errorf("empty lines = %q, want the honest empty sentence of the CLI", node.Lines)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want none when the index is empty", len(node.Items))
	}
	if !strings.Contains(node.Note, "fuente: SRC-EQUIP") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
	if !strings.Contains(nodeText(node), app.PlacesEmptyNotice) {
		t.Errorf("the empty equipamientos screen lost the notice of the use case: %q", nodeText(node))
	}
}

// TestEquipamientosScreenCapsTheListAtListLimit: the listing asks the use case
// for listLimit places, so an index with more renders only the first
// listLimit.
func TestEquipamientosScreenCapsTheListAtListLimit(t *testing.T) {
	rows := make([]store.FacilityRow, 0, listLimit+5)
	for i := 0; i <= listLimit+4; i++ {
		rows = append(rows, store.FacilityRow{
			Slug:        fmt.Sprintf("centro-%02d", i),
			Title:       fmt.Sprintf("Centro %02d", i),
			SourceURL:   "https://www.alicante.es/es/equipamientos/centro",
			RetrievedAt: "2026-12-13T08:00:00Z",
		})
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacesIndex(&fakePlacesIndex{list: rows}, nil))

	node, err := loadKey(t, a, "equipamientos")
	if err != nil {
		t.Fatalf("loading equipamientos: %v", err)
	}
	if want := fmt.Sprintf("Equipamientos municipales · %d equipamientos", listLimit); node.Title != want {
		t.Errorf("title = %q, want %q", node.Title, want)
	}
	if len(node.Items) != listLimit {
		t.Errorf("items = %d, want %d", len(node.Items), listLimit)
	}
	if want := fmt.Sprintf("%d  Centro %02d", listLimit, listLimit-1); !hasLine(node.Lines, want) {
		t.Errorf("the equipamientos screen lost the last place under the limit %q:\n%q", want, node.Lines)
	}
	if extra := fmt.Sprintf("%d  Centro %02d", listLimit+1, listLimit); hasLine(node.Lines, extra) {
		t.Errorf("the equipamientos screen rendered a place past the limit: %q", extra)
	}
}

// TestEquipamientosScreenPropagatesErrors: a failing index answers with the
// error of the use case, both in the listing and when a sheet is opened.
func TestEquipamientosScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("places boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacesIndex(&fakePlacesIndex{err: boom}, nil))
	node, err := loadKey(t, a, "equipamientos")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Equipamientos" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}

	index := &fakePlacesIndex{list: equipamientosScreenRows()}
	a2 := app.New("0.1-test", app.WithClock(screenClock), app.WithPlacesIndex(index, nil))
	listing, err := loadKey(t, a2, "equipamientos")
	if err != nil {
		t.Fatalf("loading equipamientos: %v", err)
	}
	index.facilityErr = boom
	if _, err := listing.Items[0].Next(screenCtx(t)); !errors.Is(err, boom) {
		t.Errorf("ficha error = %v, want %v", err, boom)
	}
}

// TestEquipamientosSheetNodeRendersOpenNowOnlyWhenReturned: the node builders
// render the open_now the use case returns with the words of the CLI and
// invent none when the field is null, both in the listing and in the sheet.
func TestEquipamientosSheetNodeRendersOpenNowOnlyWhenReturned(t *testing.T) {
	open := true
	closed := false
	changed := "2024-07-10"
	withOpen := placesSheetNode(app.PlacesShowResult{
		Place: app.Place{
			Name:      "Biblioteca Central Florida-Babel",
			Kind:      strPtr("Bibliotecas"),
			OpenNow:   &open,
			ChangedAt: &changed,
		},
		Meta: output.Meta{Attribution: "Ayuntamiento de Alicante"},
	})
	if !hasLine(withOpen.Lines, "  Ahora: abierto") {
		t.Errorf("the ficha lost the open_now the use case returned: %q", withOpen.Lines)
	}
	if !hasLine(withOpen.Lines, "  Última actualización de la ficha: 2024-07-10") {
		t.Errorf("the ficha lost the last-update stamp: %q", withOpen.Lines)
	}
	withClosed := placesSheetNode(app.PlacesShowResult{Place: app.Place{Name: "Mercado sin tipo", OpenNow: &closed}})
	if !hasLine(withClosed.Lines, "  Ahora: cerrado") {
		t.Errorf("the ficha lost the closed open_now the use case returned: %q", withClosed.Lines)
	}
	if !hasLine(withClosed.Lines, "    sin tipo publicado") {
		t.Errorf("the ficha without a published type invented one: %q", withClosed.Lines)
	}
	noOpen := placesSheetNode(app.PlacesShowResult{Place: app.Place{Name: "Mercado sin tipo"}})
	if strings.Contains(nodeText(noOpen), "Ahora:") {
		t.Errorf("the ficha invented an open_now the use case did not return: %q", noOpen.Lines)
	}
	listingOpen := placesListingNode(app.PlacesResult{Places: []app.Place{{Name: "Biblioteca", OpenNow: &open}}})
	if !hasLine(listingOpen.Lines, "    Ahora: abierto") {
		t.Errorf("the listing lost the open_now the use case returned: %q", listingOpen.Lines)
	}
	listingNoOpen := placesListingNode(app.PlacesResult{Places: []app.Place{{Name: "Biblioteca"}}})
	if strings.Contains(nodeText(listingNoOpen), "Ahora:") {
		t.Errorf("the listing invented an open_now the use case did not return: %q", listingNoOpen.Lines)
	}
}

// TestCalleScreenExplainsUsageWithoutQueryingTheStreetSource: the callejero
// search needs a text the interface cannot take, so the screen is informative:
// it shows the usage lines and what the search serves, and it never queries
// the source nor invents a street.
func TestCalleScreenExplainsUsageWithoutQueryingTheStreetSource(t *testing.T) {
	fake := &fakeStreet{
		suggestions: guia.Suggestions{
			Query: "MAYOR",
			Items: []guia.Suggestion{{Value: "PASEO MAYOR", Data: "C3984"}},
		},
		err: errors.New("the calle screen must not query the callejero"),
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithStreetSource(fake))

	node, err := loadKey(t, a, "calle")
	if err != nil {
		t.Fatalf("loading calle: %v", err)
	}
	if node.Title != "Callejero oficial · Guía Urbana" {
		t.Errorf("title = %q, want the informative heading", node.Title)
	}
	for _, want := range []string{
		"  alicante street TEXTO [--limit N] [--refresh] [--offline]",
		"  alicante calle TEXTO --json",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the calle screen lost the usage line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	for _, want := range []string{
		"catálogo oficial de vías",
		"en mayúsculas",
		"UTM huso 30N (EPSG:25830)",
		"índice local de `places`",
		"lista vacía",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the calle screen lost %q: %q", want, text)
		}
	}
	if strings.Contains(text, "PASEO MAYOR") || strings.Contains(text, "C3984") {
		t.Errorf("the calle screen served a street without searching: %q", text)
	}
	if len(fake.fetchCalls) != 0 || len(fake.geometryCalls) != 0 {
		t.Errorf("street source queried (%v, %v), want none: the screen cannot take a search text", fake.fetchCalls, fake.geometryCalls)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the usage rendered as lines", len(node.Items))
	}
}

// TestObjetosPerdidosScreenRendersProcedureHoursOfficeAndNotice: the row
// `objetos-perdidos` renders the same facts and wording the CLI readable
// output renders — the procedure paragraph by paragraph, the hours, the
// office and the announcement of the online portal — with the meta note, the
// attribution and the notices of the use case.
func TestObjetosPerdidosScreenRendersProcedureHoursOfficeAndNotice(t *testing.T) {
	fake := &fakePerdidos{page: objetosPerdidosScreenPage()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithLostFoundSource(fake))

	node, err := loadKey(t, a, "objetos-perdidos")
	if err != nil {
		t.Fatalf("loading objetos-perdidos: %v", err)
	}
	if node.Title != "Objetos perdidos · Objetos perdidos" {
		t.Errorf("title = %q, want the CLI header with the page title", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PERDIDOS") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"Procedimiento (tal como lo publica la página):",
		"    · Si usted ha encontrado algún objeto perdido debe entregarlo a cualquiera de nuestros Agentes.",
		"    · En breve dispondremos de un portal on line para realizar consultas.",
		"Horario:",
		"    · Atención presencial en las oficinas: 8:00 h. a 13:30 h.",
		"    · SÁBADOS, DOMINGOS Y FESTIVOS CERRADO.",
		"Oficina: Oficina situada en Avda. D. Julián Besteiro nº 15 (Edificio Jefatura Policía Local)",
		"La página anuncia que en breve dispondrá de un portal en línea para realizar consultas: hoy no existe ninguna consulta de objetos perdidos en línea.",
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the objetos-perdidos screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, app.LostFoundAbsencesNotice) {
		t.Errorf("the objetos-perdidos screen lost the absences notice of the use case: %q", text)
	}
	if !strings.Contains(text, app.LostFoundOnlineAnnouncedNotice) {
		t.Errorf("the objetos-perdidos screen lost the announcement notice of the use case: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the procedure rendered as lines", len(node.Items))
	}
}

// TestObjetosPerdidosScreenEmptyAnswerIsHonest: a page that publishes no
// procedure, no hours and no office says so honestly, invents no announcement
// and keeps the notices of the use case.
func TestObjetosPerdidosScreenEmptyAnswerIsHonest(t *testing.T) {
	fake := &fakePerdidos{page: perdidos.Page{RetrievedAt: vidaScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithLostFoundSource(fake))

	node, err := loadKey(t, a, "objetos-perdidos")
	if err != nil {
		t.Fatalf("loading objetos-perdidos: %v", err)
	}
	if node.Title != "Objetos perdidos" {
		t.Errorf("title = %q, want the screen name without a published title", node.Title)
	}
	if !hasLine(node.Lines, "La página no publica el procedimiento, el horario ni la oficina.") {
		t.Errorf("empty lines = %q, want the honest absence sentence", node.Lines)
	}
	text := nodeText(node)
	if strings.Contains(text, "La página anuncia que en breve") {
		t.Errorf("the empty objetos-perdidos screen invented an announcement: %q", node.Lines)
	}
	if !strings.Contains(text, app.LostFoundAbsencesNotice) {
		t.Errorf("the empty objetos-perdidos screen lost the absences notice of the use case: %q", text)
	}
	if !strings.Contains(text, app.LostFoundOnlineUnpublishedNotice) {
		t.Errorf("the empty objetos-perdidos screen lost the unpublished-announcement notice of the use case: %q", text)
	}
	if !strings.Contains(node.Note, "fuente: SRC-PERDIDOS") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
}

// TestObjetosPerdidosScreenPropagatesErrors: a failing page fetch answers
// with the error of the use case.
func TestObjetosPerdidosScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("perdidos boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithLostFoundSource(&fakePerdidos{err: boom}))
	node, err := loadKey(t, a, "objetos-perdidos")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Objetos perdidos" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// TestAvisoScreenListsChannelsLinksPhonesHandoffAndNotice: the row `aviso`
// renders the published channels in the page's own order and grouping — each
// channel with its text, its links and its phones as published — the handoff
// instructions, the meta note, the attribution and the notice of the use
// case. It sends nothing and chooses no channel.
func TestAvisoScreenListsChannelsLinksPhonesHandoffAndNotice(t *testing.T) {
	fake := &fakeIncidencias{page: avisoScreenPage()}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithReportIssueSource(fake))

	node, err := loadKey(t, a, "aviso")
	if err != nil {
		t.Fatalf("loading aviso: %v", err)
	}
	if node.Title != "Canales oficiales para avisar de incidencias · solo handoff" {
		t.Errorf("title = %q, want the CLI header", node.Title)
	}
	if !strings.Contains(node.Note, "fuente: SRC-INC") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the source and the retrieval instant", node.Note)
	}
	for _, want := range []string{
		"¿Dónde pueden presentarse? (la lista de la ficha, en su orden):",
		"    - A través del siguiente FORMULARIO.",
		"      Enlace: FORMULARIO · https://www.alicante.es/es/formularios/formulario-avisos",
		"    - A través del Servicio de Atención Telefónica 010.",
		"      Enlace: Servicio de Atención Telefónica 010 · https://www.alicante.es/es/contenidos/servicio-atencion-telefonica-010",
		"      Teléfono: [[TELEFONO_OCULTO]]",
		"Canales de las concesionarias (el párrafo aparte de la ficha, en su orden):",
		"    - Aguas de Alicante: Tel. [[TELEFONO_OCULTO]] / www.aguasdealicante.es/contacta",
		"      Enlace: www.aguasdealicante.es/contacta · http://www.aguasdealicante.es/contacta",
		"  " + app.ReportIssueHandoffInstructions,
		"Fuente: Ayuntamiento de Alicante",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the aviso screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	if !strings.Contains(text, app.ReportIssueWriteNotice) {
		t.Errorf("the aviso screen lost the write notice of the use case: %q", text)
	}
	if !strings.Contains(text, app.ReportIssueNoCatalogueNotice) {
		t.Errorf("the aviso screen lost the no-catalogue notice of the use case: %q", text)
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the channels rendered as lines", len(node.Items))
	}
}

// TestAvisoScreenEmptyState: a sheet that publishes no channel says so
// honestly, keeps the handoff instructions and the notice, and invents no
// channel.
func TestAvisoScreenEmptyState(t *testing.T) {
	fake := &fakeIncidencias{page: incidencias.Page{RetrievedAt: vidaScreenRetrieved()}}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithReportIssueSource(fake))

	node, err := loadKey(t, a, "aviso")
	if err != nil {
		t.Fatalf("loading aviso: %v", err)
	}
	if node.Title != "Canales oficiales para avisar de incidencias · solo handoff" {
		t.Errorf("title = %q, want the CLI header", node.Title)
	}
	if !hasLine(node.Lines, "La ficha no publica ningún canal de presentación.") {
		t.Errorf("empty lines = %q, want the honest absence sentence", node.Lines)
	}
	if !hasLine(node.Lines, "  "+app.ReportIssueHandoffInstructions) {
		t.Errorf("the empty aviso screen lost the handoff instructions: %q", node.Lines)
	}
	text := nodeText(node)
	if strings.Contains(text, "¿Dónde pueden presentarse?") || strings.Contains(text, "Canales de las concesionarias") {
		t.Errorf("the empty aviso screen rendered channel headings with no channels: %q", node.Lines)
	}
	if !strings.Contains(text, app.ReportIssueWriteNotice) {
		t.Errorf("the empty aviso screen lost the notice of the use case: %q", text)
	}
	if !strings.Contains(node.Note, "fuente: SRC-INC") || !strings.Contains(node.Note, "leído: 2026-12-13T08:50:00Z") {
		t.Errorf("note = %q, want the meta note", node.Note)
	}
}

// TestAvisoScreenPropagatesErrors: a failing sheet fetch answers with the
// error of the use case.
func TestAvisoScreenPropagatesErrors(t *testing.T) {
	boom := errors.New("incidencias boom")
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithReportIssueSource(&fakeIncidencias{err: boom}))
	node, err := loadKey(t, a, "aviso")
	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want %v", err, boom)
	}
	if node.Title != "Avisos e incidencias" {
		t.Errorf("error title = %q, want the screen name", node.Title)
	}
}

// fakeCarpeta feeds the carpeta ciudadana landing the access use case reads
// and records the queries it receives, so a screen that queries it when it
// must not fails here without touching the network.
type fakeCarpeta struct {
	carpeta sede.Carpeta
	err     error
	calls   []sede.Query
}

func (f *fakeCarpeta) FetchCarpeta(_ context.Context, q sede.Query) (sede.Carpeta, error) {
	f.calls = append(f.calls, q)
	if f.err != nil {
		return sede.Carpeta{}, f.err
	}
	return f.carpeta, nil
}

// TestAccederScreenExplainsUsageAlongWithTheFourContentsAndTheP10Notice: the
// row `acceder` needs a section — the positional argument of the CLI — and
// the interface cannot take it, so the screen is informative: it names the
// usage of `alicante acceder <sección>`, the four contents the landing page
// publishes, the handoff facts the answer carries and the P-10 reminder that
// this program never follows the identification link.
func TestAccederScreenExplainsUsageAlongWithTheFourContentsAndTheP10Notice(t *testing.T) {
	a := app.New("0.1-test", app.WithClock(screenClock))
	node, err := loadKey(t, a, "acceder")
	if err != nil {
		t.Fatalf("loading acceder: %v", err)
	}
	if node.Title != "Carpeta Ciudadana · Sede electrónica" {
		t.Errorf("title = %q, want the informative heading", node.Title)
	}
	for _, want := range []string{
		"  alicante access SECCIÓN [--refresh]",
		"  alicante acceder padron --json",
		"  1. Tributos municipales",
		"  2. Datos de empadronamiento",
		"  3. Multas de tráfico",
		"  4. Expedientes municipales y registro municipal de entrada y salida",
		"La identificación en la carpeta ciudadana es de la persona: este programa nunca la sigue (P-10).",
		"Fuente: Ayuntamiento de Alicante · Sede electrónica",
	} {
		if !hasLine(node.Lines, want) {
			t.Errorf("the acceder screen lost the line %q:\n%q", want, node.Lines)
		}
	}
	text := nodeText(node)
	for _, want := range []string{
		"handoff de §6.4",
		"Cl@ve o certificado digital",
		"estado de Cl@ve: desconocido, este programa no lo consulta",
		"no publica un apartado de notificaciones",
		"--offline es error de uso",
		"mayúsculas y tildes no importan",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the acceder screen lost %q: %q", want, text)
		}
	}
	if len(node.Items) != 0 {
		t.Errorf("items = %d, want the usage rendered as lines", len(node.Items))
	}
}

// TestAccederScreenNeverQueriesTheCarpetaSource: the informative screen of
// `acceder` picks no section — the CLI requires one and the use case rejects
// an empty or too-short token — so it queries nothing, never fetches the
// landing and never serves the identification link the page hands over as
// data (P-10).
func TestAccederScreenNeverQueriesTheCarpetaSource(t *testing.T) {
	fake := &fakeCarpeta{
		carpeta: sede.Carpeta{
			AccessURL:   "https://sedeelectronica.alicante.es/carpeta-ciudadana/identifica-clave.php",
			Contents:    sede.CarpetaContents(),
			RetrievedAt: time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC),
		},
		err: errors.New("the acceder screen must not query the carpeta ciudadana"),
	}
	a := app.New("0.1-test", app.WithClock(screenClock), app.WithCarpetaSource(fake))

	node, err := loadKey(t, a, "acceder")
	if err != nil {
		t.Fatalf("the acceder screen queried the carpeta source: %v", err)
	}
	if len(fake.calls) != 0 {
		t.Errorf("carpeta source queried (%v), want none: the screen cannot take a section", fake.calls)
	}
	text := nodeText(node)
	for _, unwanted := range []string{"identifica-clave", "Enlace para identificarte:"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("the acceder screen served the identification link without reading the page (%q): %q", unwanted, text)
		}
	}
}
