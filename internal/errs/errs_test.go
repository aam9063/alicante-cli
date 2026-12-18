package errs

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/output"
)

func TestExitCodeTable(t *testing.T) {
	cases := []struct {
		typ  Type
		want int
	}{
		{TypeInternal, 1},
		{TypeUsage, 2},
		{TypeCancelled, 2},
		{TypeConfirmationRequired, 2},
		{TypePhoneOnly, 2},
		{TypeForbiddenField, 2},
		{TypeSignatureButton, 2},
		{TypeOutsideSede, 2},
		{TypeAuthRequired, 3},
		{TypePersonActionRequired, 3},
		{TypeNotFound, 4},
		{TypeRateLimited, 5},
		{TypeBlocked, 5},
		{TypeUpstreamUnavailable, 5},
		{TypeNetwork, 6},
		{TypeSourceUnavailable, 6},
		{TypeBrowserUnavailable, 6},
		{TypeSourceChanged, 7},
	}
	for _, c := range cases {
		if got := ExitCode(c.typ); got != c.want {
			t.Errorf("ExitCode(%q) = %d, want %d", c.typ, got, c.want)
		}
	}
}

func TestExitCodeUnknownTypeIsInternal(t *testing.T) {
	if got := ExitCode(Type("no_such_type")); got != 1 {
		t.Errorf("ExitCode(unknown) = %d, want 1", got)
	}
}

func TestJSONEnvelopeAuthRequired(t *testing.T) {
	e := New(TypeAuthRequired, "Este trámite exige identificarse.")
	h := output.NewHandoff(
		"https://sedeelectronica.alicante.es/carpeta",
		"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
		[]string{"clave", "certificate"},
		output.LevelHigh,
		output.ClaveUnknown,
	)
	e.Handoff = &h

	var buf bytes.Buffer
	if err := JSON(&buf, e); err != nil {
		t.Fatalf("JSON: %v", err)
	}

	var got struct {
		Error struct {
			Type      string          `json:"type"`
			Message   string          `json:"message"`
			ExitCode  int             `json:"exit_code"`
			Handoff   *output.Handoff `json:"handoff"`
			ExtraKeys []string
		} `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, buf.String())
	}
	if got.Error.Type != "auth_required" {
		t.Errorf("type = %q, want auth_required", got.Error.Type)
	}
	if got.Error.Message != "Este trámite exige identificarse." {
		t.Errorf("message = %q", got.Error.Message)
	}
	if got.Error.ExitCode != 3 {
		t.Errorf("exit_code = %d, want 3", got.Error.ExitCode)
	}
	if got.Error.Handoff == nil {
		t.Fatal("handoff is missing")
	}
	if got.Error.Handoff.URL != "https://sedeelectronica.alicante.es/carpeta" {
		t.Errorf("handoff.url = %q", got.Error.Handoff.URL)
	}
	// The envelope must carry exactly the documented keys, nothing else.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal raw: %v", err)
	}
	if len(raw) != 1 {
		t.Fatalf("envelope top level has %d keys, want 1 (error)", len(raw))
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw["error"], &body); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	for _, key := range []string{"type", "message", "exit_code", "handoff"} {
		if _, ok := body[key]; !ok {
			t.Errorf("error envelope is missing key %q", key)
		}
	}
	if len(body) != 4 {
		t.Errorf("error body has %d keys, want 4: %v", len(body), body)
	}
}

// internalMessageMarker goes into a handoff that must never reach the
// code-1 envelope; if the marker shows up in the bytes, the guard is missing.
const internalMessageMarker = "MARKER-HANDOFF-NEVER-SHOWS"

func TestInternalShowsOnlyType(t *testing.T) {
	e := New(TypeInternal, "secret: panic in /home/user/secret.go")
	e.Detail = "stack trace with private paths"
	h := output.NewHandoff(
		"https://sedeelectronica.alicante.es/"+internalMessageMarker,
		"instructions "+internalMessageMarker,
		[]string{"clave"},
		output.LevelHigh,
		output.ClaveUnknown,
	)
	e.Handoff = &h
	var buf bytes.Buffer
	if err := JSON(&buf, e); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	raw := buf.String()
	var got struct {
		Error struct {
			Type     string `json:"type"`
			Message  string `json:"message"`
			ExitCode int    `json:"exit_code"`
			Handoff  any    `json:"handoff"`
		} `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, raw)
	}
	if got.Error.ExitCode != 1 {
		t.Errorf("exit_code = %d, want 1", got.Error.ExitCode)
	}
	if got.Error.Message != "Error inesperado." {
		t.Errorf("message = %q, want the generic message", got.Error.Message)
	}
	if got.Error.Handoff != nil {
		t.Errorf("internal error must not carry a handoff")
	}
	if strings.Contains(raw, "secret") || strings.Contains(raw, "panic") {
		t.Errorf("internal detail leaked into the JSON envelope: %s", raw)
	}
	// The handoff (URL and instructions included) must not reach the code-1
	// envelope either: §6.3 says for code 1 only the type is shown.
	if strings.Contains(raw, internalMessageMarker) {
		t.Errorf("internal error leaked its handoff into the JSON envelope: %s", raw)
	}
}

// TestUnknownTypeNeverLeaks pins that a type outside the §6.3 table is
// treated like internal: generic message, no handoff, exit code 1.
func TestUnknownTypeNeverLeaks(t *testing.T) {
	e := New(Type("tipo_no_catalogado"), "mensaje secreto "+internalMessageMarker)
	h := output.NewHandoff(
		"https://sedeelectronica.alicante.es/"+internalMessageMarker,
		"instructions "+internalMessageMarker,
		[]string{"clave"},
		output.LevelHigh,
		output.ClaveUnknown,
	)
	e.Handoff = &h
	var buf bytes.Buffer
	if err := JSON(&buf, e); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	raw := buf.String()
	var got struct {
		Error struct {
			Type     string `json:"type"`
			Message  string `json:"message"`
			ExitCode int    `json:"exit_code"`
			Handoff  any    `json:"handoff"`
		} `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, raw)
	}
	if got.Error.ExitCode != 1 {
		t.Errorf("exit_code = %d, want 1", got.Error.ExitCode)
	}
	if got.Error.Message != "Error inesperado." {
		t.Errorf("message = %q, want the generic message", got.Error.Message)
	}
	if got.Error.Handoff != nil {
		t.Errorf("unknown type must not carry a handoff")
	}
	if strings.Contains(raw, "mensaje secreto") || strings.Contains(raw, internalMessageMarker) {
		t.Errorf("unknown type leaked its message or handoff into the JSON envelope: %s", raw)
	}
}

// TestJSONNilError pins that JSON with a nil error writes the internal
// envelope instead of panicking.
func TestJSONNilError(t *testing.T) {
	var buf bytes.Buffer
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("JSON(nil) panicked: %v", r)
		}
	}()
	if err := JSON(&buf, nil); err != nil {
		t.Fatalf("JSON(nil): %v", err)
	}
	var got struct {
		Error struct {
			Type     string `json:"type"`
			Message  string `json:"message"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, buf.String())
	}
	if got.Error.Type != "internal" || got.Error.ExitCode != 1 || got.Error.Message != "Error inesperado." {
		t.Errorf("JSON(nil) wrote %+v, want the internal envelope", got.Error)
	}
}

// TestCodeInterruptedIs130 pins the interruption code: 128 + SIGINT, with no
// envelope of its own.
func TestCodeInterruptedIs130(t *testing.T) {
	if CodeInterrupted != 130 {
		t.Errorf("CodeInterrupted = %d, want 130", CodeInterrupted)
	}
	if ExitCode(Type("interrupted")) == 130 {
		t.Errorf("no error type may map to 130")
	}
}

func TestErrorMessageInterface(t *testing.T) {
	var err error = New(TypeNotFound, "No se ha encontrado la convocatoria 2025/34.")
	if err.Error() != "No se ha encontrado la convocatoria 2025/34." {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestErrorFallbackMessage(t *testing.T) {
	if got := New(TypeUsage, "").Error(); got != "usage" {
		t.Errorf("Error() without message = %q, want the type name", got)
	}
}

func TestNewf(t *testing.T) {
	e := Newf(TypeNotFound, "No se ha encontrado la cita %s.", "A1B2C3")
	if e.Message != "No se ha encontrado la cita A1B2C3." {
		t.Errorf("message = %q", e.Message)
	}
	if e.Type != TypeNotFound {
		t.Errorf("type = %q", e.Type)
	}
}
