package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/source/grua"
	"github.com/aam9063/alicante-cli/internal/store"
)

// towingSheet is the sheet the fake source serves: the parts the capture
// publishes, byte for byte, so the test pins the composition and the
// verbatim citation (L3), not the parser (the parser has its own tests).
var towingSheet = grua.Sheet{
	Title:     "Retirada del depósito municipal de un vehículo que ha sido retirado por encontrarse mal estacionado",
	Where:     "Diríjase al Depósito Municipal de Vehículos de la calle Metalurgias s/n (tfno. [[TELEFONO_OCULTO]]-[[TELEFONO_OCULTO]]) , donde deberá abonar las tasas correspondientes al remolque y a la estancia del vehículo.",
	FeesIntro: "La cuota tributaria exigida se corresponderá con las siguientes tarifas:",
	Fees: []grua.FeeGroup{
		{
			Heading: "Retiradas de vehículos de la vía pública.",
			Lines: []string{
				"Por retirada de motocicletas o cualquier otro vehículo de dos ruedas 51,81 €",
				"Por retirada de vehículos de hasta 1.500 Kg. de peso 106,09 €",
				"Por retirada de vehículos de más de 1.500 Kg. de peso 159,14 €",
			},
		},
		{
			Heading: "Cuotas por almacenaje de vehículos.",
			Lines: []string{
				"Por almacenaje de motocicletas o cualquier otro vehículo de dos ruedas. 10,61 € / día",
				"Por almacenaje de vehículos de hasta 1.500 Kg. de peso. 21,22 € / día",
				"Por almacenaje de vehículos de más de 1.500 Kg. de peso. 31,83 € / día",
				"Por la inmovilización de vehículos de cualquier clase. 53,05 €",
			},
		},
	},
	Ordinance: "Para más información, consulte la ordenanza fiscal por la cual se regulan las tasas de servicios generales.",
	Documentation: []string{
		"DNI y Permiso de Conducción.",
		"Permiso de Circulación del vehículo.",
		"Tarjeta de Inspección Técnica.",
		"Certificado de Seguro Obligatorio.",
		"Si no es el propietario, autorización escrita del mismo.",
	},
	Annexes: []grua.Annex{
		{
			Label: "Autorización Retirada Vehículo Depósito Municipal",
			URL:   "https://www.alicante.es/sites/default/files/documentos/tramites/retirada-del-deposit-municipal-dun-vehicle-robat-que-ha-sigut-recuperat/autorizacion-retirada-vehiculo-deposito.pdf",
		},
	},
	PublishedAt: "2024-04-05T10:11:38+02:00",
	ChangedAt:   "2024-04-05",
	RetrievedAt: time.Date(2026, 12, 13, 12, 0, 0, 0, time.FixedZone("CET", 3600)),
}

// fakeTowingSource stands in for the grua client.
type fakeTowingSource struct{ fetches int }

func (f *fakeTowingSource) Fetch(context.Context, grua.Query) (grua.Sheet, error) {
	f.fetches++
	return towingSheet, nil
}

// towingDepotRow is the depot's facility row the way `places sync` stores
// it, with the schedule the equip capture publishes («Nunca cierra.»).
func towingDepotRow() store.FacilityRow {
	return store.FacilityRow{
		Slug:        "deposito-municipal-vehiculos-babel",
		Title:       "Depósito Municipal de Vehículos (Babel)",
		Kind:        "Otros equipamientos",
		Lineage:     "Equipamientos › Otros equipamientos",
		Address:     "Calle Metalúrgicas, 1, 03008",
		Phones:      "[[TELEFONO_OCULTO]]",
		Schedule:    "Nunca cierra.",
		District:    "Polígono Babel",
		PublishedAt: "2023-04-05T16:06:53+02:00",
		ChangedAt:   "2023-04-05",
		SourceURL:   "https://www.alicante.es/es/equipamientos/deposito-municipal-vehiculos-babel",
		RetrievedAt: "2026-12-13T12:00:00+01:00",
		SHA256:      "abc123",
	}
}

// towingTestApp builds an app with the fake sheet source and a local
// `places` index over a temp store, filled with the rows the caller names.
func towingTestApp(t *testing.T, rows ...store.FacilityRow) *App {
	t.Helper()
	db, err := store.Open(t.TempDir() + "/index.db")
	if err != nil {
		t.Fatalf("opening the temp store: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, row := range rows {
		if err := db.SaveFacility(row); err != nil {
			t.Fatalf("SaveFacility: %v", err)
		}
	}
	index := &storePlacesIndex{db: db}
	fixed := time.Date(2026, 12, 13, 12, 1, 0, 0, time.FixedZone("CET", 3600))
	return New("test",
		WithTowingSource(&fakeTowingSource{}),
		WithPlacesIndex(index, index),
		WithClock(func() time.Time { return fixed }),
	)
}

// TestTowingComposesTheSheetAndTheDepotSchedule: the answer carries the
// sheet verbatim and the depot's schedule read through the `places` index
// (L4), with the depot's own source and date.
func TestTowingComposesTheSheetAndTheDepotSchedule(t *testing.T) {
	a := towingTestApp(t, towingDepotRow())
	res, err := a.Towing(context.Background(), TowingQuery{})
	if err != nil {
		t.Fatalf("Towing: %v", err)
	}
	ans := res.Answer
	if ans.Source != "SRC-GRUA" {
		t.Errorf("source %q, want SRC-GRUA", ans.Source)
	}
	if ans.SourceURL != grua.PageURL {
		t.Errorf("source_url %q, want the canonical sheet (P-05)", ans.SourceURL)
	}
	if ans.Where != towingSheet.Where {
		t.Errorf("where %q, want the published sentence verbatim", ans.Where)
	}
	if len(ans.Fees) != 2 || len(ans.Fees[0].Lines) != 3 || len(ans.Fees[1].Lines) != 4 {
		t.Fatalf("fees %d groups (%d/%d lines), want 2 groups (3/4 lines)", len(ans.Fees),
			len(ans.Fees[0].Lines), len(ans.Fees[1].Lines))
	}
	if ans.Fees[1].Heading != "Cuotas por almacenaje de vehículos." {
		t.Errorf("group 2 heading %q", ans.Fees[1].Heading)
	}
	if ans.Ordinance != towingSheet.Ordinance {
		t.Errorf("ordinance remission %q", ans.Ordinance)
	}
	if len(ans.Documentation) != 5 || len(ans.Annexes) != 1 {
		t.Fatalf("documentation %d items, annexes %d, want 5 and 1", len(ans.Documentation), len(ans.Annexes))
	}
	if ans.Depot == nil {
		t.Fatal("the depot is in the index: the answer must carry its schedule (L4)")
	}
	depot := ans.Depot
	if depot.Source != "SRC-EQUIP" {
		t.Errorf("depot source %q, want SRC-EQUIP (the schedule comes with its source)", depot.Source)
	}
	if depot.SourceURL != towingDepotRow().SourceURL {
		t.Errorf("depot source_url %q", depot.SourceURL)
	}
	if len(depot.Schedule) != 1 || depot.Schedule[0] != "Nunca cierra." {
		t.Errorf("depot schedule %v, want the published «Nunca cierra.»", depot.Schedule)
	}
	if depot.Address == nil || *depot.Address != "Calle Metalúrgicas, 1, 03008" {
		t.Errorf("depot address %v", depot.Address)
	}
	if depot.IndexedAt == nil || !strings.HasPrefix(*depot.IndexedAt, "2026-12-13T12:00:00") {
		t.Errorf("depot indexed_at %v, want the sync date", depot.IndexedAt)
	}
	notice := *res.Meta.Notice
	for _, want := range []string{"consulta por matrícula", "ordenanza fiscal", "índice local de `places`"} {
		if !strings.Contains(notice, want) {
			t.Errorf("notice %q does not say %q", notice, want)
		}
	}
	if strings.Contains(notice, "no tiene todavía la ficha del depósito") {
		t.Errorf("notice %q says the depot is missing while the index carries it", notice)
	}
	if res.Meta.PublishedAt == nil || *res.Meta.PublishedAt != "2024-04-05T10:11:38+02:00" {
		t.Errorf("meta published_at %v, want the sheet's own stamp", res.Meta.PublishedAt)
	}
	if res.Meta.Attribution != attribution {
		t.Errorf("attribution %q, want %q", res.Meta.Attribution, attribution)
	}
}

// TestTowingWithoutDepotSaysSo: when the local index has no facility for
// the depot the answer serves no hour and the notice says so (L4): the
// absence is data, not an invented schedule.
func TestTowingWithoutDepotSaysSo(t *testing.T) {
	a := towingTestApp(t)
	res, err := a.Towing(context.Background(), TowingQuery{})
	if err != nil {
		t.Fatalf("Towing: %v", err)
	}
	if res.Answer.Depot != nil {
		t.Fatalf("depot %+v, want null (the index is empty)", res.Answer.Depot)
	}
	if !strings.Contains(*res.Meta.Notice, "no tiene todavía la ficha del depósito municipal") {
		t.Errorf("notice %q does not say the depot is not in the index", *res.Meta.Notice)
	}
	if strings.Contains(*res.Meta.Notice, "Nunca cierra") {
		t.Error("the notice invented an hour")
	}
}

// TestTowingCitesFeesAndNeverComputes: the fees travel as the sheet's own
// lines, and nothing in the answer adds, rounds or selects an amount by
// case (L3).
func TestTowingCitesFeesAndNeverComputes(t *testing.T) {
	a := towingTestApp(t, towingDepotRow())
	res, err := a.Towing(context.Background(), TowingQuery{})
	if err != nil {
		t.Fatalf("Towing: %v", err)
	}
	for _, group := range res.Answer.Fees {
		for _, line := range group.Lines {
			if !strings.Contains(line, "€") {
				t.Errorf("fee line %q lost its published amount", line)
			}
		}
	}
	total := 51.81 + 106.09 + 159.14 + 10.61 + 21.22 + 31.83 + 53.05
	if strings.Contains(*res.Meta.Notice, "total") {
		t.Errorf("the notice computes a total (%.2f) nobody asked for", total)
	}
}

// TestTowingSourceFailureIsTyped: a failing fetch keeps its typed error,
// so the CLI maps it to its envelope (the source's own tests pin each
// type).
func TestTowingSourceFailureIsTyped(t *testing.T) {
	a := New("test", WithTowingSource(failingTowingSource{}))
	_, err := a.Towing(context.Background(), TowingQuery{})
	if err == nil {
		t.Fatal("expected the source failure to travel")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error %v, want a typed source_changed", err)
	}
}

type failingTowingSource struct{}

func (failingTowingSource) Fetch(context.Context, grua.Query) (grua.Sheet, error) {
	return grua.Sheet{}, errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado.")
}
