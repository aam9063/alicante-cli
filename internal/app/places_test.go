package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/source/equip"
	"github.com/aam9063/alicante-cli/internal/store"
)

// captureSchedule is the schedule text of the committed capture, the exact
// lines the equip parser answers for. Every open_now branch is pinned over
// this real text (L4), never over an invented one.
var captureSchedule = []string{
	"Invierno",
	"Sala adultos:",
	"De lunes a viernes, de 9:30 h a 20:00 h",
	"Sábados, domingos y festivos, cerrado",
	"Sala infantil-juvenil:",
	"De lunes a viernes, de 16:30 h a 20:00 h",
	"Mañanas, sábados, domingos y festivos, cerrado.",
	"Verano (desde 15 de junio, julio, agosto y hasta 15 de septiembre)",
	"Salas adultos e infantil-juvenil:",
	"Lunes a viernes: mañanas, de 9:00 h a 13:45 h",
}

// madrid is the civil time of Alicante for the fixtures below; only the
// weekday and the time of day matter to the arithmetic.
var alicanteZone = time.FixedZone("CET", 3600)

// TestScheduleOpenNowCaptureTable pins every branch the arithmetic can
// answer over the real schedule text of the capture: the weekday ranges,
// the closed weekends, the per-room union and both season boundaries of
// 15 June and 15 September (L4).
func TestScheduleOpenNowCaptureTable(t *testing.T) {
	cases := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"viernes en horario de invierno", time.Date(2026, 1, 16, 10, 0, 0, 0, alicanteZone), true},
		{"viernes antes de abrir", time.Date(2026, 1, 16, 9, 0, 0, 0, alicanteZone), false},
		{"viernes justo al abrir", time.Date(2026, 1, 16, 9, 30, 0, 0, alicanteZone), true},
		{"viernes justo al cerrar", time.Date(2026, 1, 16, 20, 0, 0, 0, alicanteZone), false},
		{"sábado de invierno", time.Date(2026, 1, 17, 12, 0, 0, 0, alicanteZone), false},
		{"domingo de invierno", time.Date(2026, 1, 18, 12, 0, 0, 0, alicanteZone), false},
		{"miércoles de verano por la mañana", time.Date(2026, 7, 1, 10, 0, 0, 0, alicanteZone), true},
		{"miércoles de verano por la tarde", time.Date(2026, 7, 1, 17, 0, 0, 0, alicanteZone), false},
		{"víspera del último día de la ventana de verano", time.Date(2026, 9, 14, 10, 0, 0, 0, alicanteZone), true},
		{"último día de la ventana de verano (15 de septiembre, extremo incluido)", time.Date(2026, 9, 15, 10, 0, 0, 0, alicanteZone), true},
		{"primer día fuera de la ventana de verano", time.Date(2026, 9, 16, 12, 0, 0, 0, alicanteZone), true},
		{"domingo dentro de la ventana pero cerrado", time.Date(2026, 7, 5, 12, 0, 0, 0, alicanteZone), false},
		{"primer día de la ventana de verano", time.Date(2026, 6, 15, 10, 0, 0, 0, alicanteZone), true},
		{"último día antes de la ventana de verano", time.Date(2026, 6, 14, 12, 0, 0, 0, alicanteZone), false},
	}
	for _, c := range cases {
		got := scheduleOpenNow(captureSchedule, c.at)
		if got == nil {
			t.Errorf("%s: open_now = nil, want %v", c.name, c.want)
			continue
		}
		if *got != c.want {
			t.Errorf("%s: open_now = %v, want %v", c.name, *got, c.want)
		}
	}
}

// TestScheduleOpenNowUninterpretable: a schedule that does not match a
// recognizable published form answers nil, never a guess (L4). The pointer
// shape is the contract: JSON carries null.
func TestScheduleOpenNowUninterpretable(t *testing.T) {
	friday := time.Date(2026, 1, 16, 10, 0, 0, 0, alicanteZone)
	unreadable := map[string][]string{
		"texto libre sin forma":       {"Consultar en el mostrador"},
		"ventana sin días":            {"de 9 h a 14 h"},
		"marcador de verano sin días": {"Verano (julio y agosto)", "De lunes a viernes, de 9 h a 14 h"},
		"horario vacío":               {},
	}
	for name, schedule := range unreadable {
		if got := scheduleOpenNow(schedule, friday); got != nil {
			t.Errorf("%s: open_now = %v, want nil", name, *got)
		}
	}
	// A sheet that publishes only its winter schedule answers nothing
	// inside the summer window: the published text cannot cover it.
	winterOnly := []string{"Invierno", "De lunes a viernes, de 9 h a 14 h"}
	if got := scheduleOpenNow(winterOnly, time.Date(2026, 7, 1, 10, 0, 0, 0, alicanteZone)); got != nil {
		t.Errorf("winter-only sheet in July: open_now = %v, want nil", *got)
	}
	if got := scheduleOpenNow(winterOnly, friday); got == nil || !*got {
		t.Errorf("winter-only sheet in winter: open_now = %v, want true", got)
	}
	if got := scheduleOpenNow(captureSchedule, friday); got == nil {
		t.Errorf("the capture schedule must stay interpretable")
	}
}

// TestScheduleOpenNowOneSeasonSheet: a sheet that publishes no seasons is
// one season — its window answers inside the summer window too, because
// the sheet never meant the marker arithmetic.
func TestScheduleOpenNowOneSeasonSheet(t *testing.T) {
	schedule := []string{"De lunes a viernes, de 8 h a 15 h"}
	if got := scheduleOpenNow(schedule, time.Date(2026, 7, 1, 10, 0, 0, 0, alicanteZone)); got == nil || !*got {
		t.Errorf("one-season sheet in July: open_now = %v, want true", got)
	}
	if got := scheduleOpenNow(schedule, time.Date(2026, 7, 1, 16, 0, 0, 0, alicanteZone)); got == nil || *got {
		t.Errorf("one-season sheet in July after closing: open_now = %v, want false", got)
	}
}

// TestScheduleOpenNowClosedWithoutDays: a closed line that names no day
// does not say which days it closes, so the schedule is not interpretable
// and the answer is nil with the notice — reading it as a permanent closure
// would answer closed every day of the year, which is a guess (JD-A-002).
func TestScheduleOpenNowClosedWithoutDays(t *testing.T) {
	for _, closeLine := range []string{"Agosto, cerrado", "Festivos, cerrado"} {
		schedule := []string{"De lunes a viernes, de 9 h a 14 h", closeLine}
		if got := scheduleOpenNow(schedule, time.Date(2026, 1, 16, 10, 0, 0, 0, alicanteZone)); got != nil {
			t.Errorf("%q: open_now = %v, want nil (the line names no day)", closeLine, *got)
		}
	}
}

// TestScheduleOpenNowTwoWindowsInOneLine: a published line may carry two
// windows, and both open the facility; reading only the first one answered
// closed at the hours the second one opens (JD-A-001).
func TestScheduleOpenNowTwoWindowsInOneLine(t *testing.T) {
	schedule := []string{"Todos los días, de 9 h a 14 h y de 17 h a 21 h"}
	sunday := func(hour int) time.Time { return time.Date(2026, 1, 18, hour, 0, 0, 0, alicanteZone) }
	if got := scheduleOpenNow(schedule, sunday(19)); got == nil || !*got {
		t.Errorf("19:00 inside the second window: open_now = %v, want true", got)
	}
	if got := scheduleOpenNow(schedule, sunday(15)); got == nil || *got {
		t.Errorf("15:00 between the two windows: open_now = %v, want false", got)
	}
	if got := scheduleOpenNow(schedule, sunday(10)); got == nil || !*got {
		t.Errorf("10:00 inside the first window: open_now = %v, want true", got)
	}
}

// TestScheduleOpenNowRangeThatDoesNotStartOnMonday: «De viernes a lunes»
// grants every day of the wrap-around, not only its two ends (JD-A-001).
func TestScheduleOpenNowRangeThatDoesNotStartOnMonday(t *testing.T) {
	schedule := []string{"De viernes a lunes, de 10 h a 14 h"}
	at := func(day int, hour int) time.Time {
		return time.Date(2026, 1, day, hour, 0, 0, 0, alicanteZone) // 16 Jan 2026 is a Friday
	}
	for _, c := range []struct {
		name string
		when time.Time
		want bool
	}{
		{"viernes", at(16, 11), true},
		{"sábado", at(17, 11), true},
		{"domingo", at(18, 11), true},
		{"lunes", at(19, 11), true},
		{"martes fuera del rango", at(20, 11), false},
		{"domingo fuera de hora", at(18, 15), false},
	} {
		got := scheduleOpenNow(schedule, c.when)
		if got == nil {
			t.Errorf("%s: open_now = nil, want %v", c.name, c.want)
			continue
		}
		if *got != c.want {
			t.Errorf("%s: open_now = %v, want %v", c.name, *got, c.want)
		}
	}
}

// placesTestApp builds an App over a real store in a temporary directory,
// with the clock fixed so freshness and open_now never depend on the run.
// It returns the pointer: an App carries sync state and must not be copied.
func placesTestApp(t *testing.T, now time.Time) (*App, *store.DB) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "alicante.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	adapter := &storePlacesIndex{db: db}
	return New("test", WithClock(func() time.Time { return now }), WithPlacesIndex(adapter, adapter)), db
}

// placeRow is the stored row of the capture facility, the way the sink
// maps it; the golden sample and the use-case tests read from it.
func placeRow(slug, title string, retrieved string) store.FacilityRow {
	lat, lon := 38.3388381, -0.513913099999968
	return store.FacilityRow{
		Slug:        slug,
		Title:       title,
		Kind:        "Bibliotecas",
		Lineage:     "Equipamientos culturales › Bibliotecas",
		Address:     "Calle Vicente Chávarri, 47, 1º, 03007",
		Phones:      "[[TELEFONO_OCULTO]]",
		Email:       "[[CORREO_OCULTO]]",
		Schedule:    strings.Join(captureSchedule, "\n"),
		Description: "En esta Biblioteca Pública Municipal, puedes encontrar servicios de lectura en sala.",
		District:    "Florida Baja, Polígono Babel",
		GuideURL:    "https://guiaurbana.alicante.es?lat=38.3388381&lon=-0.513913099999968&z=8",
		Latitude:    &lat,
		Longitude:   &lon,
		PublishedAt: "2024-07-10T10:53:42+02:00",
		ChangedAt:   "2024-07-10",
		SourceURL:   "https://www.alicante.es/es/equipamientos/" + slug,
		RetrievedAt: retrieved,
		SHA256:      "sha-" + slug,
	}
}

// TestPlacesServesTheIndex: the listing reads the stored rows with the
// filters of §5.1 and the meta of §6.1, and never an error on an index the
// filters empty out.
func TestPlacesServesTheIndex(t *testing.T) {
	fixedNow := time.Date(2026, 12, 11, 12, 5, 0, 0, alicanteZone)
	a, db := placesTestApp(t, fixedNow)
	if err := db.SaveFacility(placeRow("biblioteca-central-florida-babel", "Biblioteca Central Florida-Babel", "2026-12-13T12:00:00+01:00")); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}
	other := placeRow("polideportivo-pla-barona", "Polideportivo Pla del Bon Repós", "2026-12-13T12:00:00+01:00")
	other.Kind = "Polideportivos"
	other.Lineage = "Equipamientos deportivos › Polideportivos"
	other.Schedule = "De lunes a sábado, de 7 h a 22 h"
	other.Address = "Avenida de Denia, 47"
	other.Description = "Pistas de tenis y fútbol sala."
	if err := db.SaveFacility(other); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}

	res, err := a.Places(t.Context(), PlacesQuery{})
	if err != nil {
		t.Fatalf("Places: %v", err)
	}
	if len(res.Places) != 2 {
		t.Fatalf("Places answered %d facilities, want 2", len(res.Places))
	}
	if res.Places[0].Name != "Biblioteca Central Florida-Babel" {
		t.Errorf("title order put %q first", res.Places[0].Name)
	}
	if res.Meta.Source != "SRC-EQUIP" || res.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("meta = %+v", res.Meta)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "places sync") {
		t.Errorf("the answer must carry the P-05 notice: %v", res.Meta.Notice)
	}
	// Without --open-now the field is not computed: it stays null.
	if res.Places[0].OpenNow != nil {
		t.Errorf("open_now = %v without --open-now, want null", *res.Places[0].OpenNow)
	}
	// The §4 mapping of the stored row.
	place := res.Places[0]
	if place.Kind == nil || *place.Kind != "Bibliotecas" {
		t.Errorf("kind = %v, want Bibliotecas", place.Kind)
	}
	if len(place.Lineage) != 2 || place.Lineage[1] != "Bibliotecas" {
		t.Errorf("lineage = %v", place.Lineage)
	}
	if place.Address == nil || *place.Address != "Calle Vicente Chávarri, 47, 1º, 03007" {
		t.Errorf("address = %v", place.Address)
	}
	if len(place.Schedule) != len(captureSchedule) {
		t.Errorf("schedule lines = %d, want %d verbatim", len(place.Schedule), len(captureSchedule))
	}
	if place.PublishedAt == nil || *place.PublishedAt != "2024-07-10T10:53:42+02:00" {
		t.Errorf("published_at = %v", place.PublishedAt)
	}
	if place.MapURL == nil || !strings.Contains(*place.MapURL, "guiaurbana") {
		t.Errorf("map_url = %v", place.MapURL)
	}

	// --kind folds case and accents against the published taxonomy.
	res, err = a.Places(t.Context(), PlacesQuery{Kind: "BIBLIOTECÁS"})
	if err != nil {
		t.Fatalf("Places --kind: %v", err)
	}
	if len(res.Places) != 1 || res.Places[0].ID != "biblioteca-central-florida-babel" {
		t.Errorf("--kind bibliotecas answered %d facilities, want the library", len(res.Places))
	}
	res, err = a.Places(t.Context(), PlacesQuery{Kind: "mercados"})
	if err != nil {
		t.Fatalf("Places --kind mercados: %v", err)
	}
	if len(res.Places) != 0 {
		t.Errorf("--kind mercados answered %d facilities, want none", len(res.Places))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "filtros") {
		t.Errorf("an exhausted kind filter must say so: %v", res.Meta.Notice)
	}

	// --limit caps the answer.
	res, err = a.Places(t.Context(), PlacesQuery{Limit: 1})
	if err != nil {
		t.Fatalf("Places --limit: %v", err)
	}
	if len(res.Places) != 1 {
		t.Errorf("--limit 1 answered %d facilities", len(res.Places))
	}

	// --grep goes to the FTS index, folded.
	res, err = a.Places(t.Context(), PlacesQuery{Grep: "chávarri"})
	if err != nil {
		t.Fatalf("Places --grep: %v", err)
	}
	if len(res.Places) != 1 || res.Places[0].ID != "biblioteca-central-florida-babel" {
		t.Errorf("--grep chávarri answered %v", res.Places)
	}

	// --open-now computes the field only when the schedule is readable.
	res, err = a.Places(t.Context(), PlacesQuery{OpenNow: true})
	if err != nil {
		t.Fatalf("Places --open-now: %v", err)
	}
	if res.Places[0].OpenNow == nil || !*res.Places[0].OpenNow {
		t.Errorf("friday 12:05 in winter: open_now = %v, want true", res.Places[0].OpenNow)
	}
	unreadable := placeRow("biblioteca-rara", "Biblioteca con horario raro", "2026-12-13T12:00:00+01:00")
	unreadable.Schedule = "Consultar en el mostrador"
	if err := db.SaveFacility(unreadable); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}
	res, err = a.Places(t.Context(), PlacesQuery{OpenNow: true})
	if err != nil {
		t.Fatalf("Places --open-now: %v", err)
	}
	for _, place := range res.Places {
		if place.ID == "biblioteca-rara" && place.OpenNow != nil {
			t.Errorf("the unreadable schedule answered open_now %v, want null", *place.OpenNow)
		}
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no se ha podido interpretar") {
		t.Errorf("the notice must name the unreadable schedule: %v", res.Meta.Notice)
	}
}

// TestPlacesEmptyIndexIsASuccess: an empty index answers zero facilities
// with the notice that sends the person to `places sync` — a success, exit
// 0, never an error (S9).
func TestPlacesEmptyIndexIsASuccess(t *testing.T) {
	a, _ := placesTestApp(t, time.Date(2026, 12, 13, 12, 0, 0, 0, alicanteZone))
	res, err := a.Places(t.Context(), PlacesQuery{})
	if err != nil {
		t.Fatalf("Places on an empty index: %v", err)
	}
	if len(res.Places) != 0 {
		t.Fatalf("an empty index answered %d facilities", len(res.Places))
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "places sync") {
		t.Errorf("the notice must send the person to places sync: %v", res.Meta.Notice)
	}
}

// TestPlacesShowServesOneFacility: the full sheet of one facility from the
// local index, with the meta naming the facility's own URL and the page's
// published stamp (P-05).
func TestPlacesShowServesOneFacility(t *testing.T) {
	fixedNow := time.Date(2026, 12, 11, 12, 5, 0, 0, alicanteZone)
	a, db := placesTestApp(t, fixedNow)
	if err := db.SaveFacility(placeRow("biblioteca-central-florida-babel", "Biblioteca Central Florida-Babel", "2026-12-13T12:00:00+01:00")); err != nil {
		t.Fatalf("SaveFacility: %v", err)
	}
	res, err := a.PlacesShow(t.Context(), PlacesShowQuery{ID: "biblioteca-central-florida-babel", OpenNow: true})
	if err != nil {
		t.Fatalf("PlacesShow: %v", err)
	}
	if res.Place.Name != "Biblioteca Central Florida-Babel" || res.Place.Address == nil {
		t.Errorf("show lost the name or the address: %+v", res.Place)
	}
	if res.Place.OpenNow == nil || !*res.Place.OpenNow {
		t.Errorf("show --open-now: open_now = %v, want true", res.Place.OpenNow)
	}
	if res.Meta.SourceURL != "https://www.alicante.es/es/equipamientos/biblioteca-central-florida-babel" {
		t.Errorf("meta source_url = %q", res.Meta.SourceURL)
	}
	if res.Meta.PublishedAt == nil || *res.Meta.PublishedAt != "2024-07-10T10:53:42+02:00" {
		t.Errorf("meta published_at = %v", res.Meta.PublishedAt)
	}
	if _, err := a.PlacesShow(t.Context(), PlacesShowQuery{ID: "no-existe"}); err != nil {
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
			t.Errorf("unknown slug answered %v, want not_found", err)
		}
	} else {
		t.Errorf("unknown slug answered success")
	}
	if _, err := a.PlacesShow(t.Context(), PlacesShowQuery{}); err == nil {
		t.Errorf("show without ID answered success")
	}
}

// equipWalkServer serves the committed capture plus one synthetic sheet
// for the sibling the walk discovers first, over loopback; the other
// sibling links the capture carries answer 404, which the walk counts as
// failed without inventing anything. No test touches the network beyond
// 127.0.0.1 (ARRANQUE §10).
func equipWalkServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "equip", "biblioteca-central-florida-babel.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	pages := map[string][]byte{
		"/es/equipamientos/biblioteca-central-florida-babel": body,
		"/es/equipamientos/biblioteca-pla-carolinas":         []byte(appSiblingSheet),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// appSiblingSheet is the minimal sheet of the sibling the walk discovers
// from the capture's own related-content links: same content type, its own
// title and a schedule line, and one link back to the seed so the walk
// terminates at the sheets the server serves.
const appSiblingSheet = `<!DOCTYPE html><html lang="es"><body class="node-type-equipamientos">
<h1 class="title" id="page-title">Biblioteca Pla-Carolinas</h1>
<div class="field field-name-field-equipamiento-tipo field-type-taxonomy-term-reference"><div class="field-items"><div class="field-item even"><span class="lineage-item lineage-item-level-0">Equipamientos culturales</span><span class="hierarchical-select-item-separator">›</span><span class="lineage-item lineage-item-level-1">Bibliotecas</span></div></div></div>
<div class="field field-name-field-equipamiento-horario field-type-text-long"><div class="field-items"><div class="field-item even"><p>De lunes a viernes, de 8:30 h a 14:00 h</p></div></div></div>
<a href="/es/equipamientos/biblioteca-central-florida-babel">Biblioteca Central Florida-Babel</a>
</body></html>`

// TestPlacesSyncFillsTheIndex: the sync use case runs the real walk
// against the capture served on loopback, stores what it found with the
// meta of §6.1, and a second run skips what the index already holds with
// the same sha256. The crawl delay is injected, so the test never waits a
// real second (S9, P-06).
func TestPlacesSyncFillsTheIndex(t *testing.T) {
	fixedNow := time.Date(2026, 12, 13, 12, 0, 0, 0, alicanteZone)
	srv := equipWalkServer(t)
	var sleeps []time.Duration
	var mu sync.Mutex
	client := equip.NewWithClient(srv.URL, httpx.New(httpx.Options{Version: "test", TestMode: true, Cache: httpx.NewCache(nil)})).
		WithSleep(func(d time.Duration) {
			mu.Lock()
			sleeps = append(sleeps, d)
			mu.Unlock()
		}) // the delay is injected: recorded, never slept
	db, err := store.Open(filepath.Join(t.TempDir(), "alicante.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	adapter := &storePlacesIndex{db: db}
	progress := make([]string, 0, 11)
	a := New("test",
		WithClock(func() time.Time { return fixedNow }),
		WithPlacesIndex(adapter, adapter),
		WithPlacesSync(client.Sync))
	res, err := a.PlacesSync(t.Context(), PlacesSyncQuery{
		Progress: func(slug string) { progress = append(progress, slug) },
	})
	if err != nil {
		t.Fatalf("PlacesSync: %v", err)
	}
	if res.Seen != 2 || res.Downloaded != 2 || res.Skipped != 0 || res.Failed != 9 {
		t.Errorf("sync summary %+v, want the seed and its sibling stored and the nine 404 siblings failed", res)
	}
	if res.Meta.Source != "SRC-EQUIP" || res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "Crawl-delay") {
		t.Errorf("sync meta = %+v", res.Meta)
	}
	mu.Lock()
	delays := len(sleeps)
	mu.Unlock()
	if delays != 10 {
		t.Errorf("the walk waited %d times, want one delay between two requests", delays)
	}
	if len(progress) != 11 {
		t.Errorf("progress saw %d slugs, want the seed and every sibling attempt", len(progress))
	}
	listing, err := a.Places(t.Context(), PlacesQuery{})
	if err != nil {
		t.Fatalf("Places after sync: %v", err)
	}
	if len(listing.Places) != 2 {
		t.Fatalf("the walk stored %d facilities, want 2", len(listing.Places))
	}
	var seedPlace Place
	for _, place := range listing.Places {
		if place.ID == "biblioteca-central-florida-babel" {
			seedPlace = place
		}
	}
	if seedPlace.Name != "Biblioteca Central Florida-Babel" || len(seedPlace.Schedule) != len(captureSchedule) {
		t.Errorf("the stored sheet lost its shape: %+v", seedPlace)
	}
	if seedPlace.Kind == nil || *seedPlace.Kind != "Bibliotecas" {
		t.Errorf("kind = %v", seedPlace.Kind)
	}
	// A second run skips what the index already holds with the same
	// sha256: nothing new is stored.
	second, err := a.PlacesSync(t.Context(), PlacesSyncQuery{})
	if err != nil {
		t.Fatalf("second PlacesSync: %v", err)
	}
	if second.Downloaded != 0 || second.Skipped != 2 || second.Seen != 2 || second.Failed != 9 {
		t.Errorf("second pass summary %+v, want every stored sheet skipped by sha256", second)
	}
}

// TestPlacesSyncOfflineIsSourceUnavailable: an offline walk is the typed
// source_unavailable error (exit 6), never a silent success (S9).
func TestPlacesSyncOfflineIsSourceUnavailable(t *testing.T) {
	fixedNow := time.Date(2026, 12, 13, 12, 0, 0, 0, alicanteZone)
	srv := equipWalkServer(t)
	client := equip.NewWithClient(srv.URL, httpx.New(httpx.Options{Version: "test", TestMode: true, Cache: httpx.NewCache(nil)})).
		WithSleep(func(time.Duration) {})
	db, err := store.Open(filepath.Join(t.TempDir(), "alicante.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	adapter := &storePlacesIndex{db: db}
	a := New("test",
		WithClock(func() time.Time { return fixedNow }),
		WithPlacesIndex(adapter, adapter),
		WithPlacesSync(client.Sync))
	_, err = a.PlacesSync(t.Context(), PlacesSyncQuery{Offline: true})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceUnavailable {
		t.Errorf("offline sync answered %v, want source_unavailable", err)
	}
	listing, err := a.Places(t.Context(), PlacesQuery{})
	if err != nil || len(listing.Places) != 0 {
		t.Errorf("the offline walk must store nothing: %v, %d places", err, len(listing.Places))
	}
}
