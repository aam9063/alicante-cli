package cli

import (
	"context"
	"encoding/json"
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
		{[]string{"cita", "dias"}, "desconocido", "a pending subcommand is a usage error"},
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
