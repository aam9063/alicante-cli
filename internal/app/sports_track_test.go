package app

// The tests of the `sports track` use case (DEP-09) serve the committed
// captures of testdata/dep-pista from a local server on 127.0.0.1 — the
// only host a test may touch (AGENTS.md §5.1) — and point the dep-web
// source at it. No test writes into the user's real database: the data
// and the config directories go to temp dirs.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// trackPistaServer serves the committed captures of the track the way the
// portal serves them.
func trackPistaServer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file, contentType string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-pista", file))
			if err != nil {
				t.Fatalf("reading the committed capture %s: %v", file, err)
			}
			w.Header().Set("Content-Type", contentType)
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/equipamientos/estadio-atletismo-joaquin-villar", serve("ficha-estadio.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/es/contenidos/pista-atletismo", serve("pista-contenidos.html", "text/html; charset=utf-8"))
	mux.HandleFunc("/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf", serve("protocolo-uso.pdf", "application/pdf"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// trackTestApp builds an app pointed at the track captures, with the
// clock fixed at the capture day so the freshness never depends on the
// wall.
func trackTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", trackPistaServer(t))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return New("test", WithClock(func() time.Time { return time.Date(2026, 12, 15, 12, 0, 0, 0, model.Madrid()) }))
}

// TestSportsTrackStatusNeverInventsOpenNow: the source publishes no live
// open state, so open_now is null and the notice gives the published
// schedule, its period and the link (S3, owner's scope 2026-12-15).
func TestSportsTrackStatusNeverInventsOpenNow(t *testing.T) {
	a := trackTestApp(t)
	res, err := a.SportsTrack(context.Background(), SportsTrackQuery{Mode: "status"})
	if err != nil {
		t.Fatalf("SportsTrack(status): %v", err)
	}
	item := res.Track
	if item.OpenNow != nil {
		t.Errorf("OpenNow = %v, want null (never calculated)", *item.OpenNow)
	}
	if item.Name != `Estadio de Atletismo "Joaquín Villar"` {
		t.Errorf("Name = %q", item.Name)
	}
	if item.Address == nil || *item.Address != "Calle Hondón de las Nieves" {
		t.Errorf("Address = %v, want the street the sheet publishes", item.Address)
	}
	if len(item.Schedule) < 5 {
		t.Fatalf("Schedule = %d lines, want the published schedule", len(item.Schedule))
	}
	if !strings.Contains(strings.Join(item.Schedule, " "), "De lunes a jueves de 15:30h a 17:15h y de 18:45h a 21:45h") {
		t.Error("the schedule misses the published afternoon ranges")
	}
	if item.Period == nil || item.Period.Kind != "general" || item.Period.From != "--10-01" || item.Period.To != "--06-15" {
		t.Errorf("Period = %+v, want the general period the sheet names (no year invented)", item.Period)
	}
	if item.Notice == nil || item.Notice.Date == nil || *item.Notice.Date != "2026-07-13" {
		t.Fatalf("Notice = %+v, want the published users notice with its date", item.Notice)
	}
	if !strings.Contains(strings.Join(item.Notice.Lines, " "), "El aforo máximo del gimnasio será de 24 personas") {
		t.Error("the notice misses the published contents")
	}
	if item.Closures == nil || len(item.Closures) != 0 {
		t.Errorf("Closures = %v, want an empty list (the source publishes none)", item.Closures)
	}
	if res.Meta.Source != "SRC-DEP-WEB" || res.Meta.SourceURL != "https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar" {
		t.Errorf("meta = %s %s, want the attribution of the source (P-05)", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "open_now es null") || !strings.Contains(*res.Meta.Notice, "estadio-atletismo-joaquin-villar") {
		t.Errorf("meta.notice = %v, want the open-now notice with the link", res.Meta.Notice)
	}
	if item.Source == "SRC-DEP-PISTA" || item.Source != "SRC-DEP-WEB" {
		t.Errorf("Source = %q", item.Source)
	}
}

// TestSportsTrackHoursServesThePublishedSchedule: the hours section gives
// the schedule with its period and the link, and never a summer schedule
// the source does not publish.
func TestSportsTrackHoursServesThePublishedSchedule(t *testing.T) {
	a := trackTestApp(t)
	res, err := a.SportsTrack(context.Background(), SportsTrackQuery{Mode: "hours"})
	if err != nil {
		t.Fatalf("SportsTrack(hours): %v", err)
	}
	item := res.Track
	if item.OpenNow != nil {
		t.Error("hours invents an open_now: the source publishes no live state")
	}
	if len(item.Schedule) < 5 || item.Period == nil {
		t.Fatal("hours misses the schedule or its period")
	}
	if item.ProtocolURL == nil || !strings.Contains(*item.ProtocolURL, "protocolo_de_uso") {
		t.Errorf("ProtocolURL = %v, want the link the sheet publishes", item.ProtocolURL)
	}
}

// TestSportsTrackRulesCarriesTheProtocol: the rules section cites the
// protocol with its date: uses, users, access, the ten in-person sign-up
// points and the track and gym rules.
func TestSportsTrackRulesCarriesTheProtocol(t *testing.T) {
	a := trackTestApp(t)
	res, err := a.SportsTrack(context.Background(), SportsTrackQuery{Mode: "rules"})
	if err != nil {
		t.Fatalf("SportsTrack(rules): %v", err)
	}
	item := res.Track
	if item.ProtocolDate == nil || *item.ProtocolDate != "2026-04-01" {
		t.Fatalf("ProtocolDate = %v, want the day the protocol title names", item.ProtocolDate)
	}
	if item.ProtocolURL == nil || !strings.Contains(*item.ProtocolURL, "protocolo_de_uso") {
		t.Errorf("ProtocolURL = %v", item.ProtocolURL)
	}
	if len(item.Uses) < 3 {
		t.Errorf("Uses = %d, want the authorized uses of the protocol", len(item.Uses))
	}
	if !strings.Contains(strings.Join(item.Uses, " "), "Queda expresamente prohibido utilizar las instalaciones para impartir clases particulares") {
		t.Error("Uses misses the prohibition of private classes")
	}
	if len(item.Users) < 3 {
		t.Errorf("Users = %d, want the three user paragraphs", len(item.Users))
	}
	if len(item.Access) < 4 {
		t.Errorf("Access = %d, want the entrance and the three access modes", len(item.Access))
	}
	if len(item.SignupPoints) != 10 {
		t.Errorf("SignupPoints = %d, want the ten in-person points", len(item.SignupPoints))
	}
	if len(item.TrackRules) < 15 {
		t.Errorf("TrackRules = %d, want the fifteen published letters", len(item.TrackRules))
	}
	if !strings.Contains(strings.Join(item.TrackRules, " "), "sentido contrario a las agujas del reloj") {
		t.Error("TrackRules misses the published direction of the track")
	}
	if len(item.GymUsers) < 5 || len(item.GymRules) < 12 || len(item.GymNotes) < 2 {
		t.Errorf("GymUsers/GymRules/GymNotes = %d/%d/%d, want the published gym block", len(item.GymUsers), len(item.GymRules), len(item.GymNotes))
	}
	if !strings.Contains(strings.Join(item.GymRules, " "), "Es obligatorio traer una toalla") {
		t.Error("GymRules misses the towel rule the protocol publishes")
	}
}

// TestSportsTrackTicketsCitesTheTariff: the prices and bonifications with
// the protocol date and source URL, and never a conclusion of eligibility.
func TestSportsTrackTicketsCitesTheTariff(t *testing.T) {
	a := trackTestApp(t)
	res, err := a.SportsTrack(context.Background(), SportsTrackQuery{Mode: "tickets"})
	if err != nil {
		t.Fatalf("SportsTrack(tickets): %v", err)
	}
	item := res.Track
	if item.Tickets == nil {
		t.Fatal("Tickets = nil")
	}
	tk := item.Tickets
	if tk.Entry == nil || *tk.Entry != 2.35 {
		t.Errorf("Entry = %v, want 2.35", tk.Entry)
	}
	wantAbonos := map[int]float64{5: 9.60, 10: 18.15, 20: 33.40, 30: 48.65}
	if len(tk.Abonos) != 4 {
		t.Fatalf("Abonos = %d, want the four of the tariff", len(tk.Abonos))
	}
	for _, ab := range tk.Abonos {
		if wantAbonos[ab.Uses] != ab.Price {
			t.Errorf("Abono %d usos = %v, want %v", ab.Uses, ab.Price, wantAbonos[ab.Uses])
		}
	}
	if tk.ExpiryMonths == nil || *tk.ExpiryMonths != 9 {
		t.Errorf("ExpiryMonths = %v, want 9", tk.ExpiryMonths)
	}
	pcts := map[int]bool{}
	for _, b := range tk.Bonuses {
		pcts[b.Percent] = true
	}
	if !pcts[50] || !pcts[100] {
		t.Errorf("Bonuses = %+v, want the 50%% and the 100%% the protocol publishes", tk.Bonuses)
	}
	if tk.EntitiesNote == nil || !strings.Contains(*tk.EntitiesNote, "Las entidades no pueden utilizar la plataforma de compra de entradas en línea") {
		t.Errorf("EntitiesNote = %v", tk.EntitiesNote)
	}
	if item.ProtocolDate == nil || *item.ProtocolDate != "2026-04-01" {
		t.Errorf("ProtocolDate = %v", item.ProtocolDate)
	}
	if item.SignupURL == nil || item.PurchaseURL == nil {
		t.Errorf("SignupURL/PurchaseURL = %v/%v, want the handoff links the sheet publishes", item.SignupURL, item.PurchaseURL)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no concluye elegibilidad") {
		t.Errorf("meta.notice = %v, want the no-eligibility sentence (S4)", res.Meta.Notice)
	}
	// No eligibility is ever concluded: the item carries no boolean that
	// would say who qualifies.
	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("marshalling the item: %v", err)
	}
	for _, forbidden := range []string{"\"eligible\"", "\"cumples\"", "\"qualifies\""} {
		if strings.Contains(string(raw), forbidden) {
			t.Errorf("the tickets item carries %s: the program never concludes eligibility", forbidden)
		}
	}
}

// TestSportsTrackClosuresSayWhatTheSourcePublishes: today the source
// publishes no closure, so the section says so instead of inventing one.
func TestSportsTrackClosuresSayWhatTheSourcePublishes(t *testing.T) {
	a := trackTestApp(t)
	res, err := a.SportsTrack(context.Background(), SportsTrackQuery{Mode: "closures"})
	if err != nil {
		t.Fatalf("SportsTrack(closures): %v", err)
	}
	if len(res.Track.Closures) != 0 {
		t.Errorf("Closures = %+v, want none (the source publishes none)", res.Track.Closures)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, "no publica cierres") {
		t.Errorf("meta.notice = %v, want the sentence saying the source publishes none", res.Meta.Notice)
	}
}

// TestSportsTrackRejectsAnUnknownMode: an unknown or missing section is a
// usage error that names the five sections, never an empty answer.
func TestSportsTrackRejectsAnUnknownMode(t *testing.T) {
	a := trackTestApp(t)
	for _, mode := range []string{"", "abierta", "precios"} {
		_, err := a.SportsTrack(context.Background(), SportsTrackQuery{Mode: mode})
		if err == nil {
			t.Fatalf("mode %q answered success", mode)
		}
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeUsage {
			t.Fatalf("mode %q answered %v, want a usage error", mode, err)
		}
		for _, want := range []string{"status", "hours", "rules", "tickets", "closures"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("the usage error of mode %q does not name %q: %v", mode, want, err)
			}
		}
	}
}

// TestSportsTrackOfflineFailsWithTheTypedEnvelope: --offline without a
// cached body is the typed source_unavailable answer (§5.2).
func TestSportsTrackOfflineFailsWithTheTypedEnvelope(t *testing.T) {
	a := trackTestApp(t)
	_, err := a.SportsTrack(context.Background(), SportsTrackQuery{Mode: "status", Offline: true})
	if err == nil {
		t.Fatal("an offline fetch without cache answered success")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceUnavailable {
		t.Fatalf("error type %v, want source_unavailable", err)
	}
}
