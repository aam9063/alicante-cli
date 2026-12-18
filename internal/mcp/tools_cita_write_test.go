package mcp

// This file proves the two cita writes of MCP-05 (S1, S2, S6) over stdio:
// appointments_book and appointments_cancel are always registered, never
// accept a confirm argument from the agent, ask the person's yes by MCP
// elicitation with the masked summary, execute the same internal/app use
// case as the CLI exactly once after the yes, and answer
// confirmation_required (2) naming the exact CLI command when the client
// has no elicitation capability. The pending elicitation is one-shot and
// bound to the elicited operation (RES-01): a forged token or a retry that
// names another operation neither acts nor consumes the valid entry.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// citaWriteFixture serves the cita previa captures on loopback and counts
// the write requests that reach the source.
type citaWriteFixture struct {
	srv *httptest.Server

	mu       sync.Mutex
	bookings int
	cancels  int
}

func newCitaWriteFixture(t *testing.T) *citaWriteFixture {
	t.Helper()
	f := &citaWriteFixture{}
	read := func(name string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "cita", name))
		if err != nil {
			t.Fatalf("reading the capture %s: %v", name, err)
		}
		return body
	}
	servicio := []byte(`[{"id":"R","nombre":"Tráfico","direccion":"C/ Capitán Dema 2","email":"[[CORREO_OCULTO]]","telefono":"[[TELEFONO_OCULTO]]"}]`)
	slots := []byte(`["09:00:00","09:15:00","11:30:00"]`)
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/crear-cita-previa":
			f.mu.Lock()
			f.bookings++
			f.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"codCita":"202612120900R1","idServicio":"R","idCola":"A","fecha":"2026-12-12","hora":"09:00","estado":"confirmada","documento":"12345678Z"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/cancelar-cita-previa":
			f.mu.Lock()
			f.cancels++
			f.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"codCita":"X1","estado":"anulada","documento":"12345678Z"}`))
		case r.URL.Path == "/servicio":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(servicio)
		case r.URL.Path == "/cola":
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("idServicio") == "R" {
				_, _ = w.Write(read("cola.json"))
				return
			}
			_, _ = w.Write([]byte(`[]`))
		case r.URL.Path == "/citas-disponibles":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(slots)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *citaWriteFixture) bookingCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bookings
}

func (f *citaWriteFixture) cancelCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cancels
}

// citaWriteProfile writes the 0600 profile file of the tests and answers its
// path.
func citaWriteProfile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profiles.toml")
	body := "[[profiles]]\n" +
		"name = \"persona\"\n" +
		"document = \"12345678Z\"\n" +
		"given_name = \"Persona\"\n" +
		"family_name = \"Prueba\"\n" +
		"phone = \"965123123\"\n" +
		"email = \"persona@ejemplo.es\"\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("writing the profiles file: %v", err)
	}
	return path
}

func newCitaWriteApp(t *testing.T, f *citaWriteFixture) *app.App {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_CITA", f.srv.URL)
	return app.New("test",
		app.WithProfilesPath(citaWriteProfile(t)),
		app.WithClock(func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) }),
	)
}

func citaWriteArgs() map[string]any {
	return map[string]any{
		"service": "R-A",
		"date":    "2026-12-12",
		"time":    "09:00",
		"profile": "persona",
	}
}

func cancelWriteArgs() map[string]any {
	return map[string]any{
		"code":     "X1",
		"document": "12345678Z",
	}
}

func TestAppointmentsBookNeverAcceptsAConfirmArgument(t *testing.T) {
	f := newCitaWriteFixture(t)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), nil)
	args := citaWriteArgs()
	args["confirm"] = true
	text := tramitarCall(t, session, "appointments_book", args)
	eType, eCode, _ := tramitarErrorEnvelope(t, text)
	if eType != "usage" || eCode != 2 {
		t.Errorf("error = %s/%d, want usage/2\nTEXT:\n%s", eType, eCode, text)
	}
	if f.bookingCount() != 0 {
		t.Errorf("a booking reached the source without the person's yes: %d", f.bookingCount())
	}
}

func TestAppointmentsCancelNeverAcceptsAConfirmArgument(t *testing.T) {
	f := newCitaWriteFixture(t)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), nil)
	args := cancelWriteArgs()
	args["confirm"] = true
	text := tramitarCall(t, session, "appointments_cancel", args)
	eType, eCode, _ := tramitarErrorEnvelope(t, text)
	if eType != "usage" || eCode != 2 {
		t.Errorf("error = %s/%d, want usage/2\nTEXT:\n%s", eType, eCode, text)
	}
	if f.cancelCount() != 0 {
		t.Errorf("a cancellation reached the source without the person's yes: %d", f.cancelCount())
	}
}

// TestCitaWriteSchemasCarryNoConfirm: the tool schema has no confirm argument;
// the person's yes travels only through the elicitation schema.
func TestCitaWriteSchemasCarryNoConfirm(t *testing.T) {
	session := tramitarServerOverPipes(t, gapFixtureApp(t, nil), nil)
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	seen := map[string]bool{}
	for _, tool := range res.Tools {
		if tool.Name != "appointments_book" && tool.Name != "appointments_cancel" {
			continue
		}
		seen[tool.Name] = true
		raw, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatalf("marshalling %s schema: %v", tool.Name, err)
		}
		var schema struct {
			Properties map[string]any `json:"properties"`
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatalf("%s schema is not an object: %v", tool.Name, err)
		}
		if _, ok := schema.Properties["confirm"]; ok {
			t.Errorf("%s exposes a confirm argument in its schema", tool.Name)
		}
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint {
			t.Errorf("%s annotations = %+v, want destructiveHint true and readOnlyHint false", tool.Name, tool.Annotations)
		}
	}
	for _, name := range []string{"appointments_book", "appointments_cancel"} {
		if !seen[name] {
			t.Errorf("%s is not registered in the plain registry", name)
		}
	}
}

func TestAppointmentsBookWithoutElicitationSupportNamesTheCLICommand(t *testing.T) {
	f := newCitaWriteFixture(t)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), nil)
	text := tramitarCall(t, session, "appointments_book", citaWriteArgs())
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "confirmation_required" || eCode != 2 {
		t.Errorf("error = %s/%d, want confirmation_required/2\nTEXT:\n%s", eType, eCode, text)
	}
	want := "alicante cita reservar R-A --date 2026-12-12 --time 09:00 --profile persona --confirm"
	if !strings.Contains(message, want) {
		t.Errorf("the refusal does not name the exact CLI command %q: %q", want, message)
	}
	if f.bookingCount() != 0 {
		t.Errorf("a booking reached the source without elicitation: %d", f.bookingCount())
	}
}

func TestAppointmentsCancelWithoutElicitationSupportNamesTheCLICommand(t *testing.T) {
	f := newCitaWriteFixture(t)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), nil)
	text := tramitarCall(t, session, "appointments_cancel", cancelWriteArgs())
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "confirmation_required" || eCode != 2 {
		t.Errorf("error = %s/%d, want confirmation_required/2\nTEXT:\n%s", eType, eCode, text)
	}
	want := "alicante cita anular --code X1 --document 12345678Z --confirm"
	if !strings.Contains(message, want) {
		t.Errorf("the refusal does not name the exact CLI command %q: %q", want, message)
	}
	if f.cancelCount() != 0 {
		t.Errorf("a cancellation reached the source without elicitation: %d", f.cancelCount())
	}
}

func TestAppointmentsBookElicitationAcceptsSendsOneRequest(t *testing.T) {
	f := newCitaWriteFixture(t)
	var records []elicitationRecord
	client := tramitarElicitingClient(t, "accept", map[string]any{"confirm": true}, &records)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), client)
	text := tramitarCall(t, session, "appointments_book", citaWriteArgs())
	if strings.Contains(text, "12345678Z") {
		t.Errorf("the answer leaks the clear document:\n%s", text)
	}
	env := decodeEnvelope(t, text)
	if len(env.Data) != 1 {
		t.Fatalf("appointments_book carried %d items, want the cita", len(env.Data))
	}
	if f.bookingCount() != 1 {
		t.Fatalf("the accepted booking sent %d requests, want exactly one", f.bookingCount())
	}
	if len(records) != 1 {
		t.Fatalf("the client got %d elicitations, want exactly one", len(records))
	}
	msg := records[0].message
	for _, want := range []string{"SANCIONES", "R-A", "2026-12-12", "09:00", "C/ Capitán Dema 2", "***678Z*"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the elicitation message does not carry %q: %q", want, msg)
		}
	}
	if strings.Contains(msg, "12345678Z") {
		t.Errorf("the elicitation message leaks the clear document: %q", msg)
	}
	if strings.Contains(msg, "sin --confirm") || strings.Contains(msg, "repite con --confirm") {
		t.Errorf("the elicitation message carries the CLI-only refusal clause: %q", msg)
	}
	props, _ := records[0].schema["properties"].(map[string]any)
	if _, ok := props["confirm"]; !ok {
		t.Errorf("the elicitation schema asks no confirm of the person: %v", records[0].schema)
	}
}

func TestAppointmentsBookElicitationDeclinesSendsNothing(t *testing.T) {
	f := newCitaWriteFixture(t)
	var records []elicitationRecord
	client := tramitarElicitingClient(t, "decline", nil, &records)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), client)
	text := tramitarCall(t, session, "appointments_book", citaWriteArgs())
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "confirmation_required" || eCode != 2 {
		t.Errorf("error = %s/%d, want confirmation_required/2\nTEXT:\n%s", eType, eCode, text)
	}
	if !strings.Contains(message, "no se ha enviado nada") {
		t.Errorf("the refusal does not say nothing was sent: %q", message)
	}
	if f.bookingCount() != 0 {
		t.Errorf("a declined booking reached the source: %d", f.bookingCount())
	}
}

func TestAppointmentsCancelElicitationAcceptsSendsOneRequest(t *testing.T) {
	f := newCitaWriteFixture(t)
	var records []elicitationRecord
	client := tramitarElicitingClient(t, "accept", map[string]any{"confirm": true}, &records)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), client)
	text := tramitarCall(t, session, "appointments_cancel", cancelWriteArgs())
	if strings.Contains(text, "12345678Z") {
		t.Errorf("the answer leaks the clear document:\n%s", text)
	}
	env := decodeEnvelope(t, text)
	if len(env.Data) != 1 {
		t.Fatalf("appointments_cancel carried %d items, want the cita", len(env.Data))
	}
	if f.cancelCount() != 1 {
		t.Fatalf("the accepted cancellation sent %d requests, want exactly one", f.cancelCount())
	}
	if len(records) != 1 {
		t.Fatalf("the client got %d elicitations, want exactly one", len(records))
	}
	msg := records[0].message
	for _, want := range []string{"X1", "***678Z*"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the cancellation elicitation does not carry %q: %q", want, msg)
		}
	}
	if strings.Contains(msg, "12345678Z") {
		t.Errorf("the cancellation elicitation leaks the clear document: %q", msg)
	}
	props, _ := records[0].schema["properties"].(map[string]any)
	if _, ok := props["confirm"]; !ok {
		t.Errorf("the elicitation schema asks no confirm of the person: %v", records[0].schema)
	}
}

func TestAppointmentsCancelElicitationDeclinesSendsNothing(t *testing.T) {
	f := newCitaWriteFixture(t)
	var records []elicitationRecord
	client := tramitarElicitingClient(t, "decline", nil, &records)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), client)
	text := tramitarCall(t, session, "appointments_cancel", cancelWriteArgs())
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "confirmation_required" || eCode != 2 {
		t.Errorf("error = %s/%d, want confirmation_required/2\nTEXT:\n%s", eType, eCode, text)
	}
	if !strings.Contains(message, "no se ha anulado nada") {
		t.Errorf("the refusal does not say nothing was cancelled: %q", message)
	}
	if f.cancelCount() != 0 {
		t.Errorf("a declined cancellation reached the source: %d", f.cancelCount())
	}
}

// TestAppointmentsBookForgedTokenIsAFirstPass: a retry carrying a token this
// server never issued is served as a fresh first pass; nothing is sent and
// the pending elicitation is asked again with a token the server mints.
func TestAppointmentsBookForgedTokenIsAFirstPass(t *testing.T) {
	f := newCitaWriteFixture(t)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), tramitarManualElicitingClient(t))
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_book",
		Arguments: map[string]any(citaWriteArgs()),
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: "token-que-el-servidor-nunca-emitio",
	})
	if err != nil {
		t.Fatalf("tools/call: %v", err)
	}
	if f.bookingCount() != 0 {
		t.Errorf("a forged token sent a booking: %d", f.bookingCount())
	}
	if !res.NeedsInput() || len(res.InputRequests) != 1 {
		t.Fatalf("the forged retry was not served as a first pass: %+v", res)
	}
	if res.RequestState == "" || res.RequestState == "token-que-el-servidor-nunca-emitio" {
		t.Errorf("the server did not mint its own state token: %q", res.RequestState)
	}
}

// TestAppointmentsBookRetryForAnotherOperationDoesNotConsumeTheValidOne: a
// retry that echoes the valid token but names another booking (another date)
// is a fresh first pass, sends nothing and leaves the pending entry in place;
// the legitimate retry then sends exactly one request, and the replay sends
// nothing more.
func TestAppointmentsBookRetryForAnotherOperationDoesNotConsumeTheValidOne(t *testing.T) {
	f := newCitaWriteFixture(t)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), tramitarManualElicitingClient(t))
	args := citaWriteArgs()
	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "appointments_book", Arguments: args})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	if !first.NeedsInput() || first.RequestState == "" {
		t.Fatalf("the first pass did not ask the elicitation: %+v", first)
	}
	token := first.RequestState

	otherArgs := citaWriteArgs()
	otherArgs["date"] = "2026-12-13"
	mismatched, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_book",
		Arguments: otherArgs,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (mismatched retry): %v", err)
	}
	if f.bookingCount() != 0 {
		t.Errorf("a retry for another booking sent a request: %d", f.bookingCount())
	}
	if !mismatched.NeedsInput() {
		t.Errorf("the retry for another operation was not a fresh first pass: %+v", mismatched)
	}

	second, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_book",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (legitimate retry): %v", err)
	}
	if f.bookingCount() != 1 {
		t.Fatalf("the legitimate retry sent %d requests, want exactly one", f.bookingCount())
	}
	if second.IsError {
		t.Fatalf("the legitimate retry answered a tool error: %v", second.Content)
	}

	replay, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_book",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (replay): %v", err)
	}
	if !replay.NeedsInput() {
		t.Errorf("the replay was not served as a fresh first pass: %+v", replay)
	}
	if f.bookingCount() != 1 {
		t.Errorf("the replay sent another booking: %d", f.bookingCount())
	}
}

// TestAppointmentsCancelForgedTokenAndCrossOperation: same one-shot and
// operation binding for the cancellation.
func TestAppointmentsCancelForgedTokenAndCrossOperation(t *testing.T) {
	f := newCitaWriteFixture(t)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), tramitarManualElicitingClient(t))
	args := cancelWriteArgs()
	forged, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_cancel",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: "token-forjado",
	})
	if err != nil {
		t.Fatalf("tools/call (forged): %v", err)
	}
	if f.cancelCount() != 0 || !forged.NeedsInput() {
		t.Fatalf("the forged retry was honored: cancels=%d res=%+v", f.cancelCount(), forged)
	}
	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "appointments_cancel", Arguments: args})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	if !first.NeedsInput() || first.RequestState == "" {
		t.Fatalf("the first pass did not ask the elicitation: %+v", first)
	}
	token := first.RequestState
	other := cancelWriteArgs()
	other["code"] = "X2"
	mismatched, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_cancel",
		Arguments: other,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (mismatched): %v", err)
	}
	if f.cancelCount() != 0 || !mismatched.NeedsInput() {
		t.Fatalf("the mismatched retry was honored: cancels=%d res=%+v", f.cancelCount(), mismatched)
	}
	retry, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_cancel",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (legitimate retry): %v", err)
	}
	if retry.IsError {
		t.Fatalf("the legitimate retry answered a tool error: %s", tramitarTextOf(t, retry))
	}
	if f.cancelCount() != 1 {
		t.Fatalf("the legitimate retry sent %d cancellations, want exactly one", f.cancelCount())
	}
}

// TestAppointmentsBookRetryWithoutTheAnswerNamesTheCLICommand: an honored
// retry whose answer is not the person's accept sends nothing and points at
// the CLI command.
func TestAppointmentsBookRetryWithoutTheAnswerNamesTheCLICommand(t *testing.T) {
	f := newCitaWriteFixture(t)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), tramitarManualElicitingClient(t))
	args := citaWriteArgs()
	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "appointments_book", Arguments: args})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	token := first.RequestState
	second, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_book",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			tramitarElicitationID: &mcp.ElicitResult{Action: "cancel"},
		},
		RequestState: token,
	})
	if err != nil {
		t.Fatalf("tools/call (cancel answer): %v", err)
	}
	text := tramitarTextOf(t, second)
	eType, eCode, message := tramitarErrorEnvelope(t, text)
	if eType != "confirmation_required" || eCode != 2 {
		t.Errorf("error = %s/%d, want confirmation_required/2\nTEXT:\n%s", eType, eCode, text)
	}
	if !strings.Contains(message, "alicante cita reservar") || !strings.Contains(message, "--confirm") {
		t.Errorf("the refusal does not name the CLI command: %q", message)
	}
	if f.bookingCount() != 0 {
		t.Errorf("a cancellation of the elicitation sent a booking: %d", f.bookingCount())
	}
}

// TestAppointmentsBookRetryAfterProfileChangeSendsNothingAndAsksAgain
// (JD-A-002): the elicited snapshot includes the resolved person fields, so a
// profile edited between the preview the person saw and the honored retry
// cannot be sent unconfirmed: the retry is a fresh first pass, nothing is
// sent, and the person is asked again with the new summary.
func TestAppointmentsBookRetryAfterProfileChangeSendsNothingAndAsksAgain(t *testing.T) {
	f := newCitaWriteFixture(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("ALICANTE_BASE_URL_CITA", f.srv.URL)
	profilePath := citaWriteProfile(t)
	a := app.New("test",
		app.WithProfilesPath(profilePath),
		app.WithClock(func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) }),
	)
	session := tramitarServerOverPipes(t, a, tramitarManualElicitingClient(t))
	args := citaWriteArgs()
	first, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "appointments_book", Arguments: args})
	if err != nil {
		t.Fatalf("tools/call (first pass): %v", err)
	}
	if !first.NeedsInput() || first.RequestState == "" {
		t.Fatalf("the first pass did not ask the elicitation: %+v", first)
	}
	firstParams, ok := first.InputRequests[appointmentsElicitationID].(*mcp.ElicitParams)
	if !ok {
		t.Fatalf("the first input request is not the confirm elicitation: %+v", first.InputRequests)
	}
	body := "[[profiles]]\n" +
		"name = \"persona\"\n" +
		"document = \"87654321X\"\n" +
		"given_name = \"Persona\"\n" +
		"family_name = \"Prueba\"\n" +
		"phone = \"965123123\"\n" +
		"email = \"persona@ejemplo.es\"\n"
	if err := os.WriteFile(profilePath, []byte(body), 0o600); err != nil {
		t.Fatalf("editing the profiles file: %v", err)
	}
	retry, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "appointments_book",
		Arguments: args,
		InputResponses: mcp.InputResponseMap{
			appointmentsElicitationID: &mcp.ElicitResult{Action: "accept", Content: map[string]any{"confirm": true}},
		},
		RequestState: first.RequestState,
	})
	if err != nil {
		t.Fatalf("tools/call (retry after profile change): %v", err)
	}
	if f.bookingCount() != 0 {
		t.Fatalf("the retry sent a booking with the edited profile: %d", f.bookingCount())
	}
	if !retry.NeedsInput() || len(retry.InputRequests) != 1 {
		t.Fatalf("the retry with an edited profile was not a fresh first pass: %+v", retry)
	}
	if retry.RequestState == "" || retry.RequestState == first.RequestState {
		t.Errorf("the fresh first pass did not mint its own token: %q", retry.RequestState)
	}
	retryParams, ok := retry.InputRequests[appointmentsElicitationID].(*mcp.ElicitParams)
	if !ok {
		t.Fatalf("the retry input request is not the confirm elicitation: %+v", retry.InputRequests)
	}
	if retryParams.Message == firstParams.Message {
		t.Errorf("the new summary did not change with the edited profile: %q", retryParams.Message)
	}
	if !strings.Contains(retryParams.Message, "***321X*") {
		t.Errorf("the new summary does not carry the edited document mask: %q", retryParams.Message)
	}
}

// TestAppointmentsBookNormalisesTheServiceTokenLikeTheCLI (JD-A-003): the
// MCP reader applies the same trim and upper-case as parseServiceToken in the
// CLI, so "r-a" books the same gestión the CLI books.
func TestAppointmentsBookNormalisesTheServiceTokenLikeTheCLI(t *testing.T) {
	f := newCitaWriteFixture(t)
	var records []elicitationRecord
	client := tramitarElicitingClient(t, "accept", map[string]any{"confirm": true}, &records)
	session := tramitarServerOverPipes(t, newCitaWriteApp(t, f), client)
	args := citaWriteArgs()
	args["service"] = " r-a "
	text := tramitarCall(t, session, "appointments_book", args)
	if f.bookingCount() != 1 {
		t.Fatalf("the lower-case service token sent %d requests, want exactly one:\n%s", f.bookingCount(), text)
	}
	if len(records) != 1 {
		t.Fatalf("the client got %d elicitations, want exactly one", len(records))
	}
	if !strings.Contains(records[0].message, "R-A") {
		t.Errorf("the elicitation summary does not name the normalised R-A: %q", records[0].message)
	}
}
