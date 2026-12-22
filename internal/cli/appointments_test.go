package cli

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
)

// citaFixtureServer serves the committed captures of SPIKE-01 on their own
// paths over 127.0.0.1: no PR test touches the network (AGENTS.md §10). The
// availability endpoint answers the empty-day capture for 2026-12-11 and the
// eight times the spike observed live for 2026-12-10.
func citaFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(name string) []byte {
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "cita", name))
		if err != nil {
			t.Fatalf("reading the capture %s: %v", name, err)
		}
		return body
	}
	slotsDay := []byte(`["09:00:00","11:15:00","11:30:00","11:45:00","12:00:00","12:15:00","12:30:00","12:45:00"]`)
	// The committed /servicio capture is trimmed to four áreas that have no
	// cola capture (SPIKE-01 chose them for the email traps), so the harness
	// serves an inline /servicio with the two áreas whose /cola captures
	// exist (R and Y): same field shape, no claim about the live listing.
	servicio := []byte(`[
  {"id":"R","nombre":"Tráfico","nombreValenciano":"Trànsit","nombreIngles":"Traffic","direccion":"C/ Capitán Dema 2","codigoPostal":"03012","email":"[[CORREO_OCULTO]]","telefono":"[[TELEFONO_OCULTO]]"},
  {"id":"Y","nombre":"Servicios Sociales","nombreValenciano":"Serveis Socials","nombreIngles":"Social Services","direccion":".","codigoPostal":".    ","email":".","telefono":"."}
]`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/servicio":
			_, _ = w.Write(servicio)
		case r.URL.Path == "/cola" && r.URL.Query().Get("idServicio") == "R":
			_, _ = w.Write(read("cola.json"))
		case r.URL.Path == "/cola" && r.URL.Query().Get("idServicio") == "Y":
			_, _ = w.Write(read("cola-Y.json"))
		case r.URL.Path == "/cola":
			_, _ = w.Write([]byte(`[]`))
		case r.URL.Path == "/citas-disponibles":
			// The harness answers only its known pair (R, A): the capture
			// exists for that gestión alone, so a test that asks any other
			// pair is refused loudly instead of silently answered — a blind
			// lookup must never be able to read as an empty day.
			if r.URL.Query().Get("idServicio") != "R" || r.URL.Query().Get("idCola") != "A" {
				http.NotFound(w, r)
				return
			}
			// Both empty days are observations of SPIKE-01: 2026-12-11 is the
			// committed capture, 2026-12-13 (a Sunday) was seen live.
			if f := r.URL.Query().Get("fecha"); f == "2026-12-11" || f == "2026-12-13" {
				_, _ = w.Write(read("citas-disponibles-2026-12-11.json"))
				return
			}
			_, _ = w.Write(slotsDay)
		case r.URL.Path == "/consultar-cita-previa":
			// The real answer of the consultation is unobserved (observing it
			// would mean a booking, L2 of CITA-03): this synthetic body is the
			// documented shape of the app's own mapping, used by the golden of
			// `cita ver` on loopback only.
			_, _ = w.Write([]byte(`{"codCita":"202612120900R1","idServicio":"R","idCola":"A","fecha":"2026-12-12","hora":"09:00","estado":"confirmada"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleAppointmentServices builds the deterministic result of the goldens
// by running the real use case — the real parser included — over the
// committed captures served on loopback, so the golden and the capture can
// never disagree again (review CITA-01): the office/phone/email nulls of Y,
// maxCitas 15 and the cleaned description of the registro gestión all come
// from the captures now. It keeps the two entries the golden pins — the
// gestión of the R capture and the first registro gestión of the Y capture
// — and fixes the freshness so the goldens never depend on the clock.
func sampleAppointmentServices(t *testing.T) app.ServicesResult {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	a := app.New("0.1.0")
	res, err := a.AppointmentServices(context.Background(), app.ServicesQuery{})
	if err != nil {
		t.Fatalf("AppointmentServices over the captures: %v", err)
	}
	ret := time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)
	keep := map[string]bool{"cita-R-A": true, "cita-Y-K": true}
	services := make([]model.AppointmentService, 0, len(keep))
	for _, s := range res.Services {
		if !keep[s.Base.ID] {
			continue
		}
		s.Base.RetrievedAt = ret
		services = append(services, s)
	}
	if len(services) != 2 {
		t.Fatalf("the captures built %d golden entries, want 2 (R-A and Y-K)", len(services))
	}
	meta := output.Meta{
		Source:      "SRC-CITA",
		SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 12, 10, 0, 0, time.UTC))
	return app.ServicesResult{Services: services, Meta: meta}
}

// sampleAppointmentSlots builds the deterministic slots result of the
// goldens: the eight times of the day the spike observed live for R-A.
func sampleAppointmentSlots() app.SlotsResult {
	ret := time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)
	times := []string{"09:00", "11:15", "11:30", "11:45", "12:00", "12:15", "12:30", "12:45"}
	slots := make([]model.AppointmentSlot, 0, len(times))
	for _, tt := range times {
		slots = append(slots, model.AppointmentSlot{
			Base: model.Base{
				ID:          "cita-hueco-R-A-20261210-" + strings.Replace(tt, ":", "", 1),
				Source:      "SRC-CITA",
				SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
				RetrievedAt: ret,
			},
			AreaID:  "R",
			QueueID: "A",
			Date:    model.NewDate(2026, 12, 10),
			Time:    model.Clock(tt),
		})
	}
	meta := output.Meta{
		Source:      "SRC-CITA",
		SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 12, 10, 0, 0, time.UTC))
	return app.SlotsResult{
		AreaID: "R", QueueID: "A", Date: model.NewDate(2026, 12, 10),
		Slots: slots, Meta: meta,
	}
}

// TestGoldenAppointmentsServicesText pins the readable render of §5.4/UX-04.
func TestGoldenAppointmentsServicesText(t *testing.T) {
	var buf strings.Builder
	if err := renderServicesText(&buf, sampleAppointmentServices(t)); err != nil {
		t.Fatalf("renderServicesText: %v", err)
	}
	checkGolden(t, "appointments-services.txt", buf.String())
}

// TestGoldenAppointmentsServicesJSON pins the §6.1 envelope.
func TestGoldenAppointmentsServicesJSON(t *testing.T) {
	var buf strings.Builder
	if err := renderServicesEnvelope(&buf, sampleAppointmentServices(t)); err != nil {
		t.Fatalf("renderServicesEnvelope: %v", err)
	}
	checkGolden(t, "appointments-services.json", buf.String())
}

// TestGoldenAppointmentsServicesJSONL pins the one-envelope-per-line
// contract (CORE-01) of the listing, the one the feature map promises.
func TestGoldenAppointmentsServicesJSONL(t *testing.T) {
	var buf strings.Builder
	if err := renderServicesJSONL(&buf, sampleAppointmentServices(t)); err != nil {
		t.Fatalf("renderServicesJSONL: %v", err)
	}
	checkGolden(t, "appointments-services.jsonl", buf.String())
}

// TestGoldenAppointmentsSlotsText pins the readable render of the slots.
func TestGoldenAppointmentsSlotsText(t *testing.T) {
	var buf strings.Builder
	if err := renderSlotsText(&buf, sampleAppointmentSlots()); err != nil {
		t.Fatalf("renderSlotsText: %v", err)
	}
	checkGolden(t, "appointments-slots.txt", buf.String())
}

// TestGoldenAppointmentsSlotsJSON pins the §6.1 envelope of the slots.
func TestGoldenAppointmentsSlotsJSON(t *testing.T) {
	var buf strings.Builder
	if err := renderSlotsEnvelope(&buf, sampleAppointmentSlots()); err != nil {
		t.Fatalf("renderSlotsEnvelope: %v", err)
	}
	checkGolden(t, "appointments-slots.json", buf.String())
}

// TestGoldenAppointmentsSlotsJSONL pins the one-envelope-per-line contract
// (CORE-01) of the free hours, the one the feature map promises.
func TestGoldenAppointmentsSlotsJSONL(t *testing.T) {
	var buf strings.Builder
	if err := renderSlotsJSONL(&buf, sampleAppointmentSlots()); err != nil {
		t.Fatalf("renderSlotsJSONL: %v", err)
	}
	checkGolden(t, "appointments-slots.jsonl", buf.String())
}

// TestAppointmentsServicesEndToEnd: `alicante cita servicios` and the
// English row `appointments services` against the captures on loopback
// return the gestiones with the (area_id, queue_id) pair, --area asks only
// one /cola, and the text output shows the accents of the source.
func TestAppointmentsServicesEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	for _, args := range [][]string{{"cita", "servicios", "--json"}, {"appointments", "services", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				ID        string  `json:"id"`
				AreaID    string  `json:"area_id"`
				QueueID   string  `json:"queue_id"`
				Area      string  `json:"area"`
				Name      string  `json:"name"`
				DaysAhead *int    `json:"days_ahead"`
				Email     *string `json:"email"`
			} `json:"data"`
			Meta struct {
				Source string `json:"source"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("alicante %v: schema_version %q, want 1", args, envelope.SchemaVersion)
		}
		// The harness serves the two áreas whose /cola captures exist:
		// R answers 1 gestión and Y answers 5, so the listing carries
		// 6 gestiones.
		if len(envelope.Data) != 6 {
			t.Fatalf("alicante %v: data holds %d gestiones, want 6", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-CITA" {
			t.Errorf("alicante %v: meta source %q, want SRC-CITA", args, envelope.Meta.Source)
		}
		found := false
		for _, item := range envelope.Data {
			if item.AreaID == "" || item.QueueID == "" {
				t.Errorf("alicante %v: gestión %q has no (area_id, queue_id) pair", args, item.ID)
			}
			if item.AreaID == "R" && item.QueueID == "A" {
				found = true
				if item.DaysAhead == nil || *item.DaysAhead != 15 {
					t.Errorf("alicante %v: R-A days_ahead %v, want maxCitas 15", args, item.DaysAhead)
				}
			}
		}
		if !found {
			t.Errorf("alicante %v: the gestión R-A (SANCIONES) is missing", args)
		}
	}
	// --area R reaches only one /cola: the listing carries just SANCIONES.
	stdout, _, code := runMain("cita", "servicios", "--area", "R", "--json")
	if code != 0 {
		t.Fatalf("servicios --area R: exit code %d", code)
	}
	var envelope struct {
		Data []struct {
			AreaID string `json:"area_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("--area R: stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].AreaID != "R" {
		t.Fatalf("--area R gave %+v, want the single gestión of R", envelope.Data)
	}
	// The readable output shows the accents of the source, no mojibake.
	stdout, _, code = runMain("cita", "servicios", "--area", "R")
	if code != 0 {
		t.Fatalf("servicios text: exit code %d", code)
	}
	if !strings.Contains(stdout, "Tráfico") || !strings.Contains(stdout, "SANCIONES") {
		t.Errorf("the text output lost the source wording:\n%s", stdout)
	}
	if strings.Contains(stdout, "Ã") {
		t.Error("the text output is mojibake")
	}
}

// TestAppointmentsSlotsEndToEnd: `cita horas R-A --date` against the
// captures: the day with times answers the hours normalized to HH:MM, and
// the empty day of the capture is a success with no slots (T5).
func TestAppointmentsSlotsEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	stdout, stderr, code := runMain("cita", "horas", "R-A", "--date", "2026-12-10", "--json")
	if code != 0 {
		t.Fatalf("cita horas with slots: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			AreaID  string `json:"area_id"`
			QueueID string `json:"queue_id"`
			Date    string `json:"date"`
			Time    string `json:"time"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("cita horas: stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" || envelope.Meta.Source != "SRC-CITA" {
		t.Fatalf("cita horas: envelope %+v", envelope)
	}
	if len(envelope.Data) != 8 {
		t.Fatalf("cita horas: %d slots, want the 8 of the day", len(envelope.Data))
	}
	if envelope.Data[0].Time != "09:00" {
		t.Errorf("first slot %q, want the seconds cut to 09:00", envelope.Data[0].Time)
	}
	for _, s := range envelope.Data {
		if s.AreaID != "R" || s.QueueID != "A" || s.Date != "2026-12-10" {
			t.Errorf("slot %+v does not carry the asked pair and day", s)
		}
	}
	// The empty day is not an error (T5).
	stdout, stderr, code = runMain("cita", "horas", "R-A", "--date", "2026-12-13", "--json")
	if code != 0 {
		t.Fatalf("cita horas on an empty day: exit code %d, stderr %q, stdout %q", code, stderr, stdout)
	}
	var empty struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &empty); err != nil {
		t.Fatalf("empty day: stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(empty.Data) != 0 {
		t.Fatalf("empty day: %d slots, want none", len(empty.Data))
	}
	// The lowercase token reaches the same gestión.
	_, _, code = runMain("cita", "horas", "r-a", "--date", "2026-12-13")
	if code != 0 {
		t.Fatalf("cita horas r-a: exit code %d", code)
	}
}

// TestAppointmentsUsageErrors: the two ways of the row are named in the
// usage error, the SERVICE token is explained as our union, --date is
// required with the AAAA-MM-DD format, --area belongs to the listing only,
// and --offline cannot serve anything without a persistent cache.
func TestAppointmentsUsageErrors(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		wantIn  string
		context string
	}{
		{[]string{"cita"}, "servicios", "bare row names its ways"},
		{[]string{"cita", "firmar"}, "desconocido", "a pending subcommand is a usage error"},
		{[]string{"cita", "reservar"}, "--profile", "the booking names its own usage"},
		{[]string{"cita", "ver"}, "--code", "the consultation names its own usage"},
		{[]string{"cita", "anular"}, "--code", "the cancellation names its own usage"},
		{[]string{"cita", "reservar", "R-A", "--date", "2026-12-12", "--time", "09:00"}, "--profile", "the person is required"},
		{[]string{"cita", "reservar", "R-A", "--date", "2026-12-12", "--time", "25:99", "--profile", "ana"}, "HH:MM", "the hour format is named"},
		{[]string{"cita", "ver", "--code", "X", "--document", "12345678Z", "--confirm"}, "--confirm", "ver never confirms"},
		{[]string{"cita", "reservar", "R-A", "--date", "2026-12-12", "--time", "09:00", "--profile", "ana", "--code", "X"}, "cita ver", "--code belongs to the booked cita"},
		{[]string{"cita", "dias"}, "--from", "the walk names its own usage"},
		{[]string{"cita", "proxima"}, "--before", "the next names its own usage"},
		{[]string{"cita", "dias", "R-A", "--date", "2026-12-11"}, "horas libres", "--date belongs to the slots"},
		{[]string{"cita", "dias", "R-A", "--before", "2026-12-11"}, "proxima", "--before belongs to next"},
		{[]string{"cita", "dias", "R-A", "--morning"}, "proxima", "--morning belongs to next"},
		{[]string{"cita", "dias", "R-A", "--afternoon"}, "proxima", "--afternoon belongs to next"},
		{[]string{"cita", "proxima", "R-A", "--from", "2026-12-11"}, "del recorrido de los días", "--from belongs to the days"},
		{[]string{"cita", "horas", "R-A", "--date", "2026-12-11", "--from", "2026-12-11"}, "dias", "--from belongs to the days"},
		{[]string{"cita", "horas", "R-A", "--date", "2026-12-11", "--before", "2026-12-11"}, "proxima", "--before belongs to next"},
		{[]string{"cita", "horas", "R-A", "--date", "2026-12-11", "--morning"}, "proxima", "--morning belongs to next"},
		{[]string{"cita", "horas", "R-A", "--date", "2026-12-11", "--afternoon"}, "proxima", "--afternoon belongs to next"},
		{[]string{"cita", "servicios", "--from", "2026-12-11"}, "dias", "--from belongs to the days"},
		{[]string{"cita", "servicios", "--before", "2026-12-11"}, "proxima", "--before belongs to next"},
		{[]string{"cita", "servicios", "--morning"}, "proxima", "--morning belongs to next"},
		{[]string{"cita", "servicios", "--afternoon"}, "proxima", "--afternoon belongs to next"},
		{[]string{"cita", "dias", "R-A", "--from", "2020-01-01"}, "primer día consultable", "--from earlier than tomorrow is usage"},
		{[]string{"cita", "proxima", "R-A", "--morning", "--afternoon"}, "excluyentes", "morning and afternoon exclude each other"},
		{[]string{"cita", "dias", "R-A", "--offline"}, "caché persistente", "no persistent cache"},
		{[]string{"cita", "proxima", "R-A", "--offline"}, "caché persistente", "no persistent cache"},
		{[]string{"cita", "horas", "RA", "--date", "2026-12-11"}, "ÁREA-COLA", "the token form is explained"},
		{[]string{"cita", "horas", "R-A"}, "--date", "the date is required"},
		{[]string{"cita", "horas", "R-A", "--date", "11/12/2026"}, "AAAA-MM-DD", "the date format is named"},
		{[]string{"cita", "horas", "R-A", "--date", "2026-12-11", "--area", "R"}, "listado", "--area belongs to the listing"},
		{[]string{"cita", "servicios", "--date", "2026-12-10"}, "horas libres", "--date belongs to the slots"},
		{[]string{"cita", "servicios", "--offline"}, "caché persistente", "no persistent cache"},
		{[]string{"cita", "horas", "R-A", "--date", "2026-12-11", "--offline"}, "caché persistente", "no persistent cache"},
	} {
		_, stderr, code := runMain(tc.args...)
		if code != 2 {
			t.Errorf("alicante %v (%s): exit code %d, want 2 (usage)", tc.args, tc.context, code)
		}
		if !strings.Contains(stderr, tc.wantIn) {
			t.Errorf("alicante %v (%s): stderr %q does not say %q", tc.args, tc.context, stderr, tc.wantIn)
		}
	}
}

// TestAppointmentsSlotsJSONAndJSONLTogetherIsAUsageError.
func TestAppointmentsSlotsJSONAndJSONLTogetherIsAUsageError(t *testing.T) {
	_, _, code := runMain("cita", "horas", "R-A", "--date", "2026-12-11", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("--json --jsonl: exit code %d, want 2 (usage)", code)
	}
}

// TestAppointmentsSlotsUnknownAreaIsRefused: `cita horas` validates the área
// against the listing before the availability endpoint is asked, so an
// unknown área gets the same answer `cita servicios --area` gives (exit 4,
// the valid áreas named), never a lookup miss dressed as an empty day.
func TestAppointmentsSlotsUnknownAreaIsRefused(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	_, stderr, code := runMain("cita", "horas", "Z-Q", "--date", "2026-12-10")
	if code != 4 {
		t.Fatalf("cita horas Z-Q: exit code %d, want 4 (not_found), stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "Z") || !strings.Contains(stderr, "no existe") {
		t.Errorf("the error must name the área asked for: %q", stderr)
	}
}

// TestAppointmentsServicesAreaIsNormalized: --area accepts the letter the
// way the SERVICE token does — lower case is normalized, never a refusal
// upper case would pass (§5.2: one trap, one rule).
func TestAppointmentsServicesAreaIsNormalized(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	stdout, stderr, code := runMain("cita", "servicios", "--area", "r", "--json")
	if code != 0 {
		t.Fatalf("cita servicios --area r: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			AreaID string `json:"area_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("--area r: stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 || envelope.Data[0].AreaID != "R" {
		t.Fatalf("--area r gave %+v, want the single gestión of R", envelope.Data)
	}
}

// TestAppointmentsSlotsTextPrintsTheCourtesyNotice: the footer is the only
// place the courtesy memo of T5 reaches a person reading the terminal, so
// the readable render must carry it, not just the meta of the envelope.
func TestAppointmentsSlotsTextPrintsTheCourtesyNotice(t *testing.T) {
	res := sampleAppointmentSlots()
	notice := "Cortesía: la consulta de esta gestión se hizo hace 30 segundos; se sirve esa respuesta y no se repite la petición antes de 2 minutos."
	res.Meta.Notice = &notice
	var buf strings.Builder
	if err := renderSlotsText(&buf, res); err != nil {
		t.Fatalf("renderSlotsText: %v", err)
	}
	if !strings.Contains(buf.String(), "Cortesía") {
		t.Errorf("the slots footer lost the courtesy notice:\n%s", buf.String())
	}
}

// TestAppointmentServicesEmptyIsASuccessContext keeps the renderer honest
// when a filter leaves nothing: exit 0, and the sentence of an empty list —
// asserted, so the test fails without needing a panic if it disappears.
func TestAppointmentServicesEmptyIsASuccessContext(t *testing.T) {
	var buf strings.Builder
	if err := renderServicesText(&buf, app.ServicesResult{Meta: output.Meta{}}); err != nil {
		t.Fatalf("renderServicesText empty: %v", err)
	}
	if !strings.Contains(buf.String(), "Sin gestiones con los filtros indicados.") {
		t.Errorf("the empty listing lost its sentence:\n%s", buf.String())
	}
}

// sampleAppointmentDays builds the deterministic days result of the goldens:
// the walk of R-A from 2026-12-11 over its own horizon, as the captures
// answer it (both empty days of SPIKE-01 removed, the rest with two hours).
func sampleAppointmentDays() app.DaysResult {
	ret := time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)
	days := make([]model.AppointmentDay, 0, 2)
	for _, day := range []model.Date{model.NewDate(2026, 12, 12), model.NewDate(2026, 12, 14)} {
		days = append(days, model.AppointmentDay{
			Base: model.Base{
				ID:          "cita-dia-R-A-" + day.String(),
				Source:      "SRC-CITA",
				SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
				RetrievedAt: ret,
			},
			AreaID:    "R",
			QueueID:   "A",
			Date:      day,
			FreeCount: 8,
		})
	}
	horizon := 15
	meta := output.Meta{
		Source:      "SRC-CITA",
		SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 12, 10, 0, 0, time.UTC))
	return app.DaysResult{
		AreaID: "R", QueueID: "A", From: model.NewDate(2026, 12, 11),
		Horizon: &horizon, Days: days, Meta: meta,
	}
}

// sampleAppointmentNext builds the deterministic next result of the
// goldens: the first free hour of the walk.
func sampleAppointmentNext() app.NextResult {
	slots := sampleAppointmentSlots()
	first := slots.Slots[0]
	ret := time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)
	meta := output.Meta{
		Source:      "SRC-CITA",
		SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 12, 10, 0, 0, time.UTC))
	return app.NextResult{AreaID: "R", QueueID: "A", Slot: &first, Meta: meta}
}

// TestGoldenAppointmentsDaysText pins the readable render of `cita dias`.
func TestGoldenAppointmentsDaysText(t *testing.T) {
	var buf strings.Builder
	if err := renderDaysText(&buf, sampleAppointmentDays()); err != nil {
		t.Fatalf("renderDaysText: %v", err)
	}
	checkGolden(t, "appointments-days.txt", buf.String())
}

// TestGoldenAppointmentsDaysJSON pins the §6.1 envelope of the days.
func TestGoldenAppointmentsDaysJSON(t *testing.T) {
	var buf strings.Builder
	if err := renderDaysEnvelope(&buf, sampleAppointmentDays()); err != nil {
		t.Fatalf("renderDaysEnvelope: %v", err)
	}
	checkGolden(t, "appointments-days.json", buf.String())
}

// TestGoldenAppointmentsDaysJSONL pins the one-envelope-per-line contract.
func TestGoldenAppointmentsDaysJSONL(t *testing.T) {
	var buf strings.Builder
	if err := renderDaysJSONL(&buf, sampleAppointmentDays()); err != nil {
		t.Fatalf("renderDaysJSONL: %v", err)
	}
	checkGolden(t, "appointments-days.jsonl", buf.String())
}

// TestGoldenAppointmentsNextText pins the readable render of `cita proxima`.
func TestGoldenAppointmentsNextText(t *testing.T) {
	var buf strings.Builder
	if err := renderNextText(&buf, sampleAppointmentNext()); err != nil {
		t.Fatalf("renderNextText: %v", err)
	}
	checkGolden(t, "appointments-next.txt", buf.String())
}

// TestGoldenAppointmentsNextJSON pins the §6.1 envelope of the first hueco.
func TestGoldenAppointmentsNextJSON(t *testing.T) {
	var buf strings.Builder
	if err := renderNextEnvelope(&buf, sampleAppointmentNext()); err != nil {
		t.Fatalf("renderNextEnvelope: %v", err)
	}
	checkGolden(t, "appointments-next.json", buf.String())
}

// TestGoldenAppointmentsNextJSONL pins the one-envelope-per-line contract.
func TestGoldenAppointmentsNextJSONL(t *testing.T) {
	var buf strings.Builder
	if err := renderNextJSONL(&buf, sampleAppointmentNext()); err != nil {
		t.Fatalf("renderNextJSONL: %v", err)
	}
	checkGolden(t, "appointments-next.jsonl", buf.String())
}

// TestAppointmentsEmptyWalkJSONLKeepsTheNotice: a walk that ends empty owes
// its --jsonl consumer one line with `data: []` and the meta, so the notice
// that names the reason survives; zero bytes would drop it (review CITA-02).
func TestAppointmentsEmptyWalkJSONLKeepsTheNotice(t *testing.T) {
	notice := "Ningún día con hueco desde el 2026-12-11: la gestión abre citas con 3 días de antelación."
	meta := output.Meta{Source: "SRC-CITA", Notice: &notice}
	for name, render := range map[string]func(io.Writer) error{
		"dias": func(w io.Writer) error {
			return renderDaysJSONL(w, app.DaysResult{AreaID: "R", QueueID: "A", Meta: meta})
		},
		"proxima": func(w io.Writer) error {
			return renderNextJSONL(w, app.NextResult{AreaID: "R", QueueID: "A", Meta: meta})
		},
	} {
		var buf strings.Builder
		if err := render(&buf); err != nil {
			t.Fatalf("empty %s --jsonl: %v", name, err)
		}
		if strings.TrimSpace(buf.String()) == "" {
			t.Fatalf("empty %s --jsonl wrote zero bytes; the notice is lost", name)
		}
		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lines) != 1 {
			t.Fatalf("empty %s --jsonl wrote %d lines (%q), want exactly one envelope", name, len(lines), buf.String())
		}
		var envelope struct {
			SchemaVersion string            `json:"schema_version"`
			Data          []json.RawMessage `json:"data"`
			Meta          struct {
				Notice *string `json:"notice"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(lines[0]), &envelope); err != nil {
			t.Fatalf("empty %s --jsonl: the line is not an envelope: %v\n%s", name, err, lines[0])
		}
		if envelope.SchemaVersion != "1" {
			t.Errorf("empty %s --jsonl: schema_version %q", name, envelope.SchemaVersion)
		}
		if len(envelope.Data) != 0 {
			t.Errorf("empty %s --jsonl: data holds %d items, want an empty array", name, len(envelope.Data))
		}
		if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "Ningún día") {
			t.Errorf("empty %s --jsonl: the line lost the notice: %s", name, lines[0])
		}
	}
}

// withFixedClock installs a clock fixed at the day the captures were taken
// (2026-12-10, SPIKE-01), so every body that walks a horizon answers the
// same dates whatever day the suite runs. Without it, a test asserting
// «tomorrow» is 2026-12-11 passes only on 2026-12-10.
func withFixedClock(t *testing.T) {
	t.Helper()
	previous := newApp
	fixed := time.Date(2026, 12, 10, 9, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestAppointmentsDaysEndToEnd: `cita dias R-A --from` walks the horizon of
// the captures on loopback and answers only the days with hueco, both empty
// days of SPIKE-01 removed; the readable output names them.
func TestAppointmentsDaysEndToEnd(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	stdout, stderr, code := runMain("cita", "dias", "R-A", "--from", "2026-12-11", "--json")
	if code != 0 {
		t.Fatalf("cita dias: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			AreaID    string `json:"area_id"`
			QueueID   string `json:"queue_id"`
			Date      string `json:"date"`
			FreeCount int    `json:"free_count"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("cita dias: stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" || envelope.Meta.Source != "SRC-CITA" {
		t.Fatalf("cita dias: envelope %+v", envelope)
	}
	// The horizon is 15 (maxCitas): 2026-12-11..2026-12-25, both empty days
	// of the capture removed, so 13 days with the 8 morning hours.
	if len(envelope.Data) != 13 {
		t.Fatalf("cita dias: %d days with hueco, want 13 of the 15-day horizon", len(envelope.Data))
	}
	for _, d := range envelope.Data {
		if d.AreaID != "R" || d.QueueID != "A" {
			t.Errorf("day %+v does not carry the asked pair", d)
		}
		if d.Date == "2026-12-11" || d.Date == "2026-12-13" {
			t.Errorf("the empty day %s of the capture became a day with hueco", d.Date)
		}
		if d.FreeCount != 8 {
			t.Errorf("day %s: %d free hours, want the 8 of the day", d.Date, d.FreeCount)
		}
	}
	stdout, _, code = runMain("cita", "dias", "R-A", "--from", "2026-12-11")
	if code != 0 {
		t.Fatalf("cita dias text: exit code %d", code)
	}
	if !strings.Contains(stdout, "2026-12-12") || !strings.Contains(stdout, "horas libres") {
		t.Errorf("the readable output does not name the days with hueco:\n%s", stdout)
	}
}

// TestAppointmentsDaysBeyondTheHorizonEndToEnd: a --from past the window of
// the gestión exits 2 and names the last day (CITA-04).
func TestAppointmentsDaysBeyondTheHorizonEndToEnd(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	stdout, stderr, code := runMain("cita", "dias", "R-A", "--from", "2027-06-01")
	if code != 2 || stdout != "" {
		t.Fatalf("exit code %d, stdout %q, want 2 and nothing", code, stdout)
	}
	if !strings.Contains(stderr, "último día consultable es el 2026-12-25") {
		t.Errorf("stderr does not name the last day: %q", stderr)
	}
}

// TestAppointmentsNextEndToEnd: `cita proxima R-A --morning` answers the
// first free hour of the walk; --afternoon finds none in a horizon whose
// days are all morning, and says so without failing (T5).
func TestAppointmentsNextEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	stdout, stderr, code := runMain("cita", "proxima", "R-A", "--morning", "--json")
	if code != 0 {
		t.Fatalf("cita proxima --morning: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Date    string `json:"date"`
			Time    string `json:"time"`
			AreaID  string `json:"area_id"`
			QueueID string `json:"queue_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("cita proxima: stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("cita proxima --morning: %d slots, want the first one", len(envelope.Data))
	}
	got := envelope.Data[0]
	if got.Time != "09:00" {
		t.Errorf("first morning hour %q, want the earliest of the day", got.Time)
	}
	if got.AreaID != "R" || got.QueueID != "A" {
		t.Errorf("slot %+v does not carry the asked pair", got)
	}
	// --jsonl of an empty walk keeps the meta line: one line, data [].
	stdout, _, code = runMain("cita", "proxima", "R-A", "--afternoon", "--jsonl")
	if code != 0 {
		t.Fatalf("cita proxima --afternoon --jsonl: exit code %d", code)
	}
	if n := strings.Count(strings.TrimSpace(stdout), "\n"); n != 0 {
		t.Errorf("cita proxima --afternoon --jsonl wrote %d lines, want exactly one", n+1)
	}
	if !strings.Contains(stdout, `"data":[]`) || !strings.Contains(stdout, "tarde") {
		t.Errorf("the empty --jsonl walk lost its notice line:\n%s", stdout)
	}
	// Every day of the fixture answers morning hours only: an afternoon
	// walk finds nothing and is an empty success with its notice.
	stdout, stderr, code = runMain("cita", "proxima", "R-A", "--afternoon", "--json")
	if code != 0 {
		t.Fatalf("cita proxima --afternoon: exit code %d, stderr %q", code, stderr)
	}
	var empty struct {
		Data []json.RawMessage `json:"data"`
		Meta struct {
			Notice *string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &empty); err != nil {
		t.Fatalf("cita proxima --afternoon: stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(empty.Data) != 0 {
		t.Errorf("cita proxima --afternoon answered %d slots on a morning-only fixture", len(empty.Data))
	}
	if empty.Meta.Notice == nil || !strings.Contains(*empty.Meta.Notice, "tarde") {
		t.Errorf("notice %v, want it naming the afternoon filter", empty.Meta.Notice)
	}
}

// TestAppointmentsLimitIsHonoredOrRefused: --limit is a common flag of §5.2,
// so the row must apply it or refuse it, never ignore it silently.
// `cita dias` and `cita servicios` cut their results; `cita proxima` answers
// a single hueco, so a non-zero limit there is a usage error that says why;
// a negative value is a usage error everywhere.
func TestAppointmentsLimitIsHonoredOrRefused(t *testing.T) {
	withFixedClock(t)
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	stdout, stderr, code := runMain("cita", "dias", "R-A", "--from", "2026-12-11", "--limit", "2", "--json")
	if code != 0 {
		t.Fatalf("cita dias --limit 2: exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("cita dias --limit 2: stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 2 {
		t.Errorf("cita dias --limit 2 answered %d days, want 2", len(envelope.Data))
	}
	_, stderr, code = runMain("cita", "proxima", "R-A", "--limit", "3")
	if code != 2 || !strings.Contains(stderr, "único hueco") {
		t.Errorf("cita proxima --limit 3: exit %d, stderr %q, want a usage error that says why", code, stderr)
	}
	_, stderr, code = runMain("cita", "dias", "R-A", "--limit", "-1")
	if code != 2 || !strings.Contains(stderr, "negativos") {
		t.Errorf("cita dias --limit -1: exit %d, stderr %q, want a usage error", code, stderr)
	}
}

// The goldens and the end-to-end tests of CITA-03. The fixture server of
// CITA-01 stays read-only; the write fixture is a separate server that fails
// the test if a write arrives without --confirm.

// sampleAppointmentBook builds the deterministic simulation result of the
// goldens by running the real use case — the listing validation of the
// captures on loopback included, the profiles file of the test — so the
// golden and the real output can never disagree again (review CITA-03,
// JD-B-003). It is the simulation (nothing sent), and the freshness instants
// are fixed the way the services goldens fix theirs.
func sampleAppointmentBook(t *testing.T) app.BookResult {
	t.Helper()
	profiles := filepath.Join(t.TempDir(), "profiles.toml")
	body := "[[profiles]]\n" +
		"name = \"ana\"\n" +
		"document = \"12345678Z\"\n" +
		"given_name = \"Ana\"\n" +
		"family_name = \"Pérez\"\n" +
		"second_family_name = \"Gómez\"\n" +
		"phone = \"965123123\"\n" +
		"email = \"ana@ejemplo.es\"\n" +
		"reason = \"empadronamiento\"\n"
	if err := os.WriteFile(profiles, []byte(body), 0o600); err != nil {
		t.Fatalf("writing the profiles file: %v", err)
	}
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	a := app.New("0.1.0", app.WithProfilesPath(profiles))
	res, err := a.AppointmentBook(context.Background(), app.BookQuery{
		Area: "R", Queue: "A",
		Date: model.NewDate(2026, 12, 12), Time: model.Clock("09:00"),
		Profile: "ana",
	})
	if err != nil {
		t.Fatalf("the booking simulation of the golden: %v", err)
	}
	if res.Sent {
		t.Fatal("the golden sample must be the simulation, not a sent booking")
	}
	ret := time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)
	res.Cita.Base.RetrievedAt = ret
	res.Meta = output.Meta{
		Source:      "SRC-CITA",
		SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      res.Meta.Notice,
	}.WithAge(time.Date(2026, 12, 10, 12, 10, 0, 0, time.UTC))
	return res
}

// sampleAppointmentShow builds the deterministic consultation result by
// running the real use case over the captures on loopback (JD-B-003): the
// consultation answer is synthetic (the real one is unobserved, L2 of
// CITA-03) and the freshness instants are fixed the way the services goldens
// fix theirs.
func sampleAppointmentShow(t *testing.T) app.ShowResult {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	a := app.New("0.1.0")
	res, err := a.AppointmentShow(context.Background(), app.ShowQuery{Code: "202612120900R1", Document: "12345678Z"})
	if err != nil {
		t.Fatalf("the consultation of the golden: %v", err)
	}
	ret := time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)
	res.Cita.Base.RetrievedAt = ret
	res.Meta = output.Meta{
		Source:      "SRC-CITA",
		SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}.WithAge(time.Date(2026, 12, 10, 12, 10, 0, 0, time.UTC))
	return res
}

// sampleAppointmentCancel builds the deterministic cancellation simulation
// by running the real use case (JD-B-003): the simulation never touches the
// network, and the freshness instants are fixed.
func sampleAppointmentCancel(t *testing.T) app.CancelResult {
	t.Helper()
	a := app.New("0.1.0")
	res, err := a.AppointmentCancel(context.Background(), app.CancelQuery{Code: "202612120900R1", Document: "12345678Z"})
	if err != nil {
		t.Fatalf("the cancellation simulation of the golden: %v", err)
	}
	if res.Sent {
		t.Fatal("the golden sample must be the simulation, not a sent cancellation")
	}
	ret := time.Date(2026, 12, 10, 12, 8, 0, 0, time.UTC)
	res.Cita.Base.RetrievedAt = ret
	res.Meta = output.Meta{
		Source:      "SRC-CITA",
		SourceURL:   "https://citaprevia.alicante.es/citaprevia/api",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      res.Meta.Notice,
	}.WithAge(time.Date(2026, 12, 10, 12, 10, 0, 0, time.UTC))
	return res
}

// TestGoldenAppointmentsBookText pins the readable render of the booking.
func TestGoldenAppointmentsBookText(t *testing.T) {
	var buf strings.Builder
	if err := renderBookText(&buf, sampleAppointmentBook(t)); err != nil {
		t.Fatalf("renderBookText: %v", err)
	}
	checkGolden(t, "appointments-book.txt", buf.String())
}

// TestGoldenAppointmentsBookJSON pins the §6.1 envelope of the booking.
func TestGoldenAppointmentsBookJSON(t *testing.T) {
	var buf strings.Builder
	if err := renderBookEnvelope(&buf, sampleAppointmentBook(t)); err != nil {
		t.Fatalf("renderBookEnvelope: %v", err)
	}
	checkGolden(t, "appointments-book.json", buf.String())
}

// TestGoldenAppointmentsBookJSONL pins the one-envelope-per-line contract.
func TestGoldenAppointmentsBookJSONL(t *testing.T) {
	var buf strings.Builder
	if err := renderBookJSONL(&buf, sampleAppointmentBook(t)); err != nil {
		t.Fatalf("renderBookJSONL: %v", err)
	}
	checkGolden(t, "appointments-book.jsonl", buf.String())
}

// TestGoldenAppointmentsShowText pins the readable render of `cita ver`.
func TestGoldenAppointmentsShowText(t *testing.T) {
	var buf strings.Builder
	if err := renderShowText(&buf, sampleAppointmentShow(t)); err != nil {
		t.Fatalf("renderShowText: %v", err)
	}
	checkGolden(t, "appointments-show.txt", buf.String())
}

// TestGoldenAppointmentsShowJSON pins the §6.1 envelope of the consultation.
func TestGoldenAppointmentsShowJSON(t *testing.T) {
	var buf strings.Builder
	if err := renderShowEnvelope(&buf, sampleAppointmentShow(t)); err != nil {
		t.Fatalf("renderShowEnvelope: %v", err)
	}
	checkGolden(t, "appointments-show.json", buf.String())
}

// TestGoldenAppointmentsCancelText pins the readable render of `cita anular`.
func TestGoldenAppointmentsCancelText(t *testing.T) {
	var buf strings.Builder
	if err := renderCancelText(&buf, sampleAppointmentCancel(t)); err != nil {
		t.Fatalf("renderCancelText: %v", err)
	}
	checkGolden(t, "appointments-cancel.txt", buf.String())
}

// TestGoldenAppointmentsCancelJSON pins the §6.1 envelope of the cancellation.
func TestGoldenAppointmentsCancelJSON(t *testing.T) {
	var buf strings.Builder
	if err := renderCancelEnvelope(&buf, sampleAppointmentCancel(t)); err != nil {
		t.Fatalf("renderCancelEnvelope: %v", err)
	}
	checkGolden(t, "appointments-cancel.json", buf.String())
}

// TestAppointmentsBookSimulationEndToEnd: `cita reservar` without --confirm
// answers what it would send, with the document masked and nothing on the
// wire.
func TestAppointmentsBookSimulationEndToEnd(t *testing.T) {
	profiles := filepath.Join(t.TempDir(), "profiles.toml")
	// The file shape is the one internal/config writes ([[profiles]]).
	body := "[[profiles]]\nname = \"ana\"\ndocument = \"12345678Z\"\ngiven_name = \"Ana\"\nfamily_name = \"Pérez\"\nphone = \"965123123\"\nemail = \"ana@ejemplo.es\"\n"
	if err := os.WriteFile(profiles, []byte(body), 0o600); err != nil {
		t.Fatalf("writing the profiles file: %v", err)
	}
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	// No ALICANTE_PROFILES here: no production code reads that variable (the
	// profiles file travels through internal/config paths), so setting it in a
	// test would only pretend (review CITA-03, JD-B-006).
	stdout, stderr, code := runMain("cita", "reservar", "R-A", "--date", "2026-12-12", "--time", "09:00", "--from-file", profiles, "--json")
	if code != 0 {
		t.Fatalf("cita reservar (simulation): exit %d, stderr %q", code, stderr)
	}
	if strings.Contains(stdout, "12345678Z") || strings.Contains(stderr, "12345678Z") {
		t.Error("the document reached an output in clear (P-07)")
	}
	if !strings.Contains(stdout, "***678Z*") {
		t.Errorf("the output does not show the documented mask:\n%s", stdout)
	}
	if !strings.Contains(stdout, "Simulación") {
		t.Errorf("the output does not say it was a simulation:\n%s", stdout)
	}
}

// TestAppointmentsCancelSimulationEndToEnd: `cita anular` without --confirm
// never sends, and `cita ver` masks the document.
func TestAppointmentsCancelSimulationEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_CITA", citaFixtureServer(t).URL)
	stdout, stderr, code := runMain("cita", "anular", "--code", "X1", "--document", "12345678Z")
	if code != 0 {
		t.Fatalf("cita anular (simulation): exit %d, stderr %q", code, stderr)
	}
	if strings.Contains(stdout, "12345678Z") {
		t.Error("the document reached the output in clear")
	}
	if !strings.Contains(stdout, "Simulación") {
		t.Errorf("the output does not say it was a simulation:\n%s", stdout)
	}
}

// TestAppointmentsRowFlagsAreHonoredOrRefused (review CITA-03, JD-B-006):
// every flag of the row either applies where it is given or is refused with
// its home named — never ignored in silence. These are the flags that used to
// vanish: the write flags on the writes, the row flags on the reads, and the
// CITA-03 flags given to the four read ways of the row.
func TestAppointmentsRowFlagsAreHonoredOrRefused(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		wantIn  string
		context string
	}{
		// --refresh on a write or on the consultation: nothing of this row is
		// ever cached, so there is nothing to refresh.
		{[]string{"cita", "reservar", "R-A", "--date", "2026-12-12", "--time", "09:00", "--profile", "ana", "--refresh"}, "--refresh", "reservar --refresh"},
		{[]string{"cita", "anular", "--code", "X1", "--document", "12345678Z", "--refresh"}, "--refresh", "anular --refresh"},
		{[]string{"cita", "ver", "--code", "X1", "--document", "12345678Z", "--refresh"}, "--refresh", "ver --refresh"},
		// --limit where the answer is a single cita.
		{[]string{"cita", "reservar", "R-A", "--date", "2026-12-12", "--time", "09:00", "--profile", "ana", "--limit", "2"}, "--limit", "reservar --limit"},
		{[]string{"cita", "anular", "--code", "X1", "--document", "12345678Z", "--limit", "2"}, "--limit", "anular --limit"},
		{[]string{"cita", "ver", "--code", "X1", "--document", "12345678Z", "--limit", "2"}, "--limit", "ver --limit"},
		// --area belongs to the listing: the SERVICE token already names the
		// área in the write, and ver/anular name the cita, not an área.
		{[]string{"cita", "reservar", "R-A", "--date", "2026-12-12", "--time", "09:00", "--profile", "ana", "--area", "R"}, "--area", "reservar --area"},
		{[]string{"cita", "ver", "--code", "X1", "--document", "12345678Z", "--area", "R"}, "--area", "ver --area"},
		{[]string{"cita", "anular", "--code", "X1", "--document", "12345678Z", "--area", "R"}, "--area", "anular --area"},
		// --from-file belongs to the booking.
		{[]string{"cita", "ver", "--code", "X1", "--document", "12345678Z", "--from-file", "profiles.toml"}, "--from-file", "ver --from-file"},
		// The CITA-03 flags given to the four read ways of the row.
		{[]string{"cita", "servicios", "--code", "X1"}, "--code", "servicios --code"},
		{[]string{"cita", "servicios", "--document", "12345678Z"}, "--document", "servicios --document"},
		{[]string{"cita", "servicios", "--document-type", "NIF"}, "--document-type", "servicios --document-type"},
		{[]string{"cita", "servicios", "--profile", "ana"}, "--profile", "servicios --profile"},
		{[]string{"cita", "servicios", "--from-file", "profiles.toml"}, "--from-file", "servicios --from-file"},
		{[]string{"cita", "servicios", "--time", "09:00"}, "--time", "servicios --time"},
		{[]string{"cita", "servicios", "--confirm"}, "--confirm", "servicios --confirm"},
		{[]string{"cita", "dias", "R-A", "--confirm"}, "--confirm", "dias --confirm"},
		{[]string{"cita", "horas", "R-A", "--date", "2026-12-11", "--profile", "ana"}, "--profile", "horas --profile"},
		{[]string{"cita", "proxima", "R-A", "--document-type", "NIF"}, "--document-type", "proxima --document-type"},
		{[]string{"cita", "horas", "R-A", "--date", "2026-12-11", "--code", "X1"}, "--code", "horas --code"},
		{[]string{"cita", "dias", "R-A", "--from-file", "profiles.toml"}, "--from-file", "dias --from-file"},
		{[]string{"cita", "proxima", "R-A", "--time", "09:00"}, "--time", "proxima --time"},
	} {
		_, stderr, code := runMain(tc.args...)
		if code != 2 {
			t.Errorf("alicante %v (%s): exit code %d, want 2 (usage)", tc.args, tc.context, code)
		}
		if !strings.Contains(stderr, tc.wantIn) {
			t.Errorf("alicante %v (%s): stderr %q does not say %q", tc.args, tc.context, stderr, tc.wantIn)
		}
	}
}
