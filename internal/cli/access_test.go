package cli

import (
	"bytes"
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

// carpetaE2EServer serves the committed capture of the carpeta ciudadana
// landing over 127.0.0.1 for the end-to-end checks. It refuses any request
// for the identification page: the landing is the only page this source
// reads, and the test fails loudly if the binary ever asks for more (L3).
func carpetaE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "sede", "carpeta-ciudadana.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "identifica") {
			t.Errorf("the binary requested the identification page %q: the handoff carries the link, it is never followed (L3)", r.URL.Path)
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sampleAccessResult builds the deterministic answer of `access padron` over
// the capture, with a fixed freshness so the goldens never depend on the
// clock (the way the holidays goldens fix theirs).
func sampleAccessResult() app.AccessResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 10, 12, 49, 3, 0, madrid)
	link := model.AccessLink{
		Base: model.Base{
			ID:          "carpeta-ciudadana",
			Source:      "SRC-SEDE",
			SourceURL:   "https://sedeelectronica.alicante.es/carpeta-ciudadana/",
			RetrievedAt: ret,
		},
		Section: "Datos de empadronamiento",
		Contents: []string{
			"Tributos municipales",
			"Datos de empadronamiento",
			"Multas de tráfico",
			"Expedientes municipales y registro municipal de entrada y salida",
		},
		Handoff: output.NewHandoff(
			"https://sedeelectronica.alicante.es/carpeta-ciudadana/identifica-clave.php",
			"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
			[]string{output.MethodClave, output.MethodCertificate},
			output.LevelHigh,
			output.ClaveUnknown,
		),
	}
	notice := "La identificación en la carpeta ciudadana es de la persona: este programa nunca la sigue (P-10)."
	meta := output.Meta{
		Source:      "SRC-SEDE",
		SourceURL:   "https://sedeelectronica.alicante.es/carpeta-ciudadana/",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 10, 12, 50, 3, 0, madrid))
	return app.AccessResult{Link: link, Meta: meta}
}

// TestGoldenAccessText pins the readable render of the answer: the section,
// the entry link with the literal instructions of §6.4, the identification
// methods, the four contents of the page and the footer with source and
// freshness.
func TestGoldenAccessText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderAccessText(&buf, sampleAccessResult()); err != nil {
		t.Fatalf("renderAccessText: %v", err)
	}
	checkGolden(t, "access.txt", buf.String())
}

// TestGoldenAccessJSON pins the §6.1 envelope of the same answer.
func TestGoldenAccessJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderAccessEnvelope(&buf, sampleAccessResult()); err != nil {
		t.Fatalf("renderAccessEnvelope: %v", err)
	}
	checkGolden(t, "access.json", buf.String())
}

// TestGoldenAccessJSONL pins the --jsonl line of the same answer.
func TestGoldenAccessJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderAccessJSONL(&buf, sampleAccessResult()); err != nil {
		t.Fatalf("renderAccessJSONL: %v", err)
	}
	checkGolden(t, "access.jsonl", buf.String())
}

// TestGoldenAccessHelp pins the help page of the row: the usage, the
// sections the page publishes and the rule that the identification is never
// followed.
func TestGoldenAccessHelp(t *testing.T) {
	stdout, _, code := runMain("acceder", "--help")
	if code != 0 {
		t.Fatalf("alicante acceder --help: exit code %d, want 0", code)
	}
	checkGolden(t, "help-access.txt", stdout)
}

// TestAccessHasABody: the row answers instead of the not-implemented hole,
// and the alias reaches the same body.
func TestAccessHasABody(t *testing.T) {
	for _, name := range []string{"access", "acceder"} {
		cmd := findByInvocation(New("0.1.0"), name)
		if cmd == nil {
			t.Fatalf("the %s command is not registered", name)
		}
		if cmd.Annotations[annotationNotImplemented] == "true" {
			t.Errorf("the %s row still carries the not-implemented annotation", name)
		}
		if cmd.RunE == nil {
			t.Errorf("the %s row has no body", name)
		}
	}
}

// TestAccessEndToEnd: `access padron` and `acceder padron --json` against
// the capture served on loopback answer the §6.1 envelope with the section
// of the page, the four contents and the handoff of §6.4 (T2, T3).
func TestAccessEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", carpetaE2EServer(t).URL)
	for _, args := range [][]string{{"acceder", "padron", "--json"}, {"access", "padron", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			SchemaVersion string `json:"schema_version"`
			Data          []struct {
				ID       string   `json:"id"`
				Section  string   `json:"section"`
				Contents []string `json:"contents"`
				Handoff  struct {
					Required     bool     `json:"required"`
					Level        string   `json:"level"`
					Methods      []string `json:"methods"`
					URL          string   `json:"url"`
					Instructions string   `json:"instructions"`
					ClaveStatus  string   `json:"clave_status"`
					CheckedAt    *string  `json:"checked_at"`
				} `json:"handoff"`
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
		if len(envelope.Data) != 1 {
			t.Fatalf("alicante %v: %d items, want 1", args, len(envelope.Data))
		}
		item := envelope.Data[0]
		if want := "Datos de empadronamiento"; item.Section != want {
			t.Errorf("alicante %v: section %q, want %q", args, item.Section, want)
		}
		if len(item.Contents) != 4 {
			t.Errorf("alicante %v: %d contents, want the 4 the page lists", args, len(item.Contents))
		}
		if item.Handoff.Level != "high" {
			t.Errorf("alicante %v: handoff level %q, want high", args, item.Handoff.Level)
		}
		if want := "https://sedeelectronica.alicante.es/carpeta-ciudadana/identifica-clave.php"; item.Handoff.URL != want {
			t.Errorf("alicante %v: handoff url %q, want %q", args, item.Handoff.URL, want)
		}
		if want := "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti."; item.Handoff.Instructions != want {
			t.Errorf("alicante %v: handoff instructions %q, want the literal sentence", args, item.Handoff.Instructions)
		}
		if item.Handoff.ClaveStatus != "unknown" || item.Handoff.CheckedAt != nil {
			t.Errorf("alicante %v: clave_status %q checked_at %v, want unknown and null: this program never consults Cl@ve", args, item.Handoff.ClaveStatus, item.Handoff.CheckedAt)
		}
		if envelope.Meta.Source != "SRC-SEDE" {
			t.Errorf("alicante %v: meta source %q, want SRC-SEDE", args, envelope.Meta.Source)
		}
	}
}

// TestAccessTextModeShowsTheSection: the readable mode names the section,
// the literal instructions and the contents of the page, with accents and
// no mojibake.
func TestAccessTextModeShowsTheSection(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", carpetaE2EServer(t).URL)
	stdout, stderr, code := runMain("acceder", "padron")
	if code != 0 {
		t.Fatalf("alicante acceder padron: exit code %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"Datos de empadronamiento", "identifica-clave.php", "Abre este enlace e identifícate tú.", "Multas de tráfico"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the text output does not show %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "Ã") {
		t.Error("the text output is mojibake")
	}
}

// TestAccessUnknownSectionExits2: a section the page does not name is a
// usage error (exit 2) whose message lists the published contents; it never
// invents an URL.
func TestAccessUnknownSectionExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", carpetaE2EServer(t).URL)
	_, stderr, code := runMain("acceder", "vegetales")
	if code != 2 {
		t.Fatalf("acceder vegetales: exit code %d, want 2 (usage)", code)
	}
	for _, want := range []string{"vegetales", "Tributos municipales", "Datos de empadronamiento", "Multas de tráfico", "Expedientes municipales"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not mention %q", stderr, want)
		}
	}
}

// TestAccessNotificacionesSaysNotPublished: `notificaciones` says exactly
// that the page does not publish it; no URL is invented for it (S6).
func TestAccessNotificacionesSaysNotPublished(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", carpetaE2EServer(t).URL)
	_, stderr, code := runMain("acceder", "notificaciones")
	if code != 2 {
		t.Fatalf("acceder notificaciones: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "no publica") || !strings.Contains(stderr, "notificaciones") {
		t.Errorf("stderr %q does not say the page does not publish notifications", stderr)
	}
}

// TestAccessAmbiguousSectionExits2: a token that fits several published
// contents does not pick one silently.
func TestAccessAmbiguousSectionExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", carpetaE2EServer(t).URL)
	_, stderr, code := runMain("acceder", "municipales")
	if code != 2 {
		t.Fatalf("acceder municipales: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "Tributos municipales") || !strings.Contains(stderr, "Expedientes municipales") {
		t.Errorf("stderr %q does not name the candidate sections", stderr)
	}
}

// TestAccessWithoutSectionExits2: the row without its SECTION argument is a
// usage error, not an empty answer.
func TestAccessWithoutSectionExits2(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", carpetaE2EServer(t).URL)
	_, stderr, code := runMain("acceder")
	if code != 2 {
		t.Fatalf("acceder without a section: exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "SECCIÓN") && !strings.Contains(stderr, "sección") {
		t.Errorf("stderr %q does not ask for the section", stderr)
	}
}

// TestAccessOfflineIsAUsageError: like the rest of the sede row, the carpeta
// source has no persistent cache, so --offline can never serve anything.
func TestAccessOfflineIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", carpetaE2EServer(t).URL)
	_, stderr, code := runMain("acceder", "padron", "--offline")
	if code != 2 {
		t.Fatalf("--offline: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stderr, "caché persistente") {
		t.Errorf("stderr %q does not say the source has no persistent cache", stderr)
	}
}

// TestAccessJSONAndJSONLTogetherIsAUsageError: the two output flags are
// exclusive, the same rule as the rest of the row.
func TestAccessJSONAndJSONLTogetherIsAUsageError(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_SEDE", carpetaE2EServer(t).URL)
	stdout, _, code := runMain("acceder", "padron", "--json", "--jsonl")
	if code != 2 {
		t.Fatalf("--json --jsonl: exit code %d, want 2 (usage)", code)
	}
	if !strings.Contains(stdout, "excluyentes") {
		t.Errorf("the error envelope %q does not explain the exclusion", stdout)
	}
}

// TestAccessSourceChangedExits7: a landing without the expected list is the
// typed source_changed failure, and nothing that looks like an answer leaves
// the command (T1).
func TestAccessSourceChangedExits7(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>moved</body></html>"))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_SEDE", srv.URL)
	_, stderr, code := runMain("acceder", "padron")
	if code != 7 {
		t.Fatalf("acceder against a changed page: exit code %d, want 7 (source_changed), stderr %q", code, stderr)
	}
}
