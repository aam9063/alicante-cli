package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/sede"
)

// carpetaStubSource is a fixed answer of the carpeta ciudadana landing, with
// the facts of the committed capture (SPIKE-02 §6), so the use-case tests
// never touch the network.
type carpetaStubSource struct {
	carpeta sede.Carpeta
	err     error
	got     sede.Query
	asked   bool
}

func (s *carpetaStubSource) FetchCarpeta(_ context.Context, q sede.Query) (sede.Carpeta, error) {
	s.got = q
	s.asked = true
	if s.err != nil {
		return sede.Carpeta{}, s.err
	}
	return s.carpeta, nil
}

// carpetaAccessURL is the entry link the capture offers, resolved to its
// absolute URL. It travels as data for the person: no test of this package
// ever requests it.
const carpetaAccessURL = "https://sedeelectronica.alicante.es/carpeta-ciudadana/identifica-clave.php"

// sampleCarpeta mirrors the committed capture: the entry link and the four
// contents the landing enumerates, in the page's own order.
func sampleCarpeta() sede.Carpeta {
	retrieved := time.Date(2026, 12, 10, 12, 49, 3, 0, time.FixedZone("CET", 3600))
	return sede.Carpeta{
		AccessURL: carpetaAccessURL,
		Contents: []string{
			"Tributos municipales",
			"Datos de empadronamiento",
			"Multas de tráfico",
			"Expedientes municipales y registro municipal de entrada y salida",
		},
		RetrievedAt: retrieved,
	}
}

// newCarpetaStubApp builds an app whose carpeta source is the stub, with a
// fixed clock for the freshness computation (P-08).
func newCarpetaStubApp(t *testing.T, s *carpetaStubSource, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithCarpetaSource(s),
	)
}

// TestAccessReturnsHandoffOfS64: the answer carries the handoff of §6.4 with
// the fixed shape of SEDE-04: level high, both identification methods of the
// page, clave_status unknown and checked_at null, because this program never
// consults Cl@ve (T2). The instructions are the literal sentence of the
// charter.
func TestAccessReturnsHandoffOfS64(t *testing.T) {
	s := &carpetaStubSource{carpeta: sampleCarpeta()}
	a := newCarpetaStubApp(t, s, time.Date(2026, 12, 10, 12, 50, 3, 0, time.FixedZone("CET", 3600)))

	res, err := a.Access(context.Background(), AccessQuery{Section: "padron"})
	if err != nil {
		t.Fatalf("Access: %v", err)
	}
	if want := "Datos de empadronamiento"; res.Link.Section != want {
		t.Errorf("section %q, want %q", res.Link.Section, want)
	}
	if res.Link.Handoff.Required != true {
		t.Error("handoff.required is not true")
	}
	if res.Link.Handoff.Level != output.LevelHigh {
		t.Errorf("handoff.level %q, want %q", res.Link.Handoff.Level, output.LevelHigh)
	}
	if len(res.Link.Handoff.Methods) != 2 || res.Link.Handoff.Methods[0] != output.MethodClave || res.Link.Handoff.Methods[1] != output.MethodCertificate {
		t.Errorf("handoff.methods %v, want [clave certificate]", res.Link.Handoff.Methods)
	}
	if res.Link.Handoff.URL != carpetaAccessURL {
		t.Errorf("handoff.url %q, want %q", res.Link.Handoff.URL, carpetaAccessURL)
	}
	if want := "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti."; res.Link.Handoff.Instructions != want {
		t.Errorf("handoff.instructions %q, want the literal sentence %q", res.Link.Handoff.Instructions, want)
	}
	if res.Link.Handoff.ClaveStatus != output.ClaveUnknown {
		t.Errorf("handoff.clave_status %q, want unknown: this program never consults Cl@ve", res.Link.Handoff.ClaveStatus)
	}
	if res.Link.Handoff.CheckedAt != nil {
		t.Errorf("handoff.checked_at %q, want null", *res.Link.Handoff.CheckedAt)
	}
	if len(res.Link.Contents) != 4 {
		t.Errorf("got %d contents, want the 4 the page publishes", len(res.Link.Contents))
	}
	if res.Meta.Source != sede.SourceID || res.Meta.SourceURL != sede.CarpetaURL {
		t.Errorf("meta %s/%s, want %s/%s", res.Meta.Source, res.Meta.SourceURL, sede.SourceID, sede.CarpetaURL)
	}
}

// TestAccessNormalizesSection: the section matches with case and accents
// folded, and short tokens that identify exactly one published content are
// accepted (T2: `padron` finds «Datos de empadronamiento»).
func TestAccessNormalizesSection(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{"padron", "Datos de empadronamiento"},
		{"PADRÓN", "Datos de empadronamiento"},
		{"Padrón", "Datos de empadronamiento"},
		{"empadronamiento", "Datos de empadronamiento"},
		{"tributos", "Tributos municipales"},
		{"Tributos Municipales", "Tributos municipales"},
		{"multas", "Multas de tráfico"},
		{"MULTAS DE TRAFICO", "Multas de tráfico"},
		{"expedientes", "Expedientes municipales y registro municipal de entrada y salida"},
	} {
		s := &carpetaStubSource{carpeta: sampleCarpeta()}
		a := newCarpetaStubApp(t, s, time.Now())
		res, err := a.Access(context.Background(), AccessQuery{Section: tc.input})
		if err != nil {
			t.Errorf("Access(%q): %v", tc.input, err)
			continue
		}
		if res.Link.Section != tc.want {
			t.Errorf("Access(%q) section %q, want %q", tc.input, res.Link.Section, tc.want)
		}
	}
}

// TestAccessUnknownSectionIsAUsageErrorThatLists: a section the page does
// not name is a usage error (exit 2) whose message lists the four published
// contents; it never invents an URL for it (T2, S6).
func TestAccessUnknownSectionIsAUsageErrorThatLists(t *testing.T) {
	s := &carpetaStubSource{carpeta: sampleCarpeta()}
	a := newCarpetaStubApp(t, s, time.Now())
	_, err := a.Access(context.Background(), AccessQuery{Section: "vegetales"})
	if err == nil {
		t.Fatal("Access with an unknown section returned no error")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v is not a usage error", err)
	}
	for _, want := range []string{"vegetales", "Tributos municipales", "Datos de empadronamiento", "Multas de tráfico", "Expedientes municipales"} {
		if !strings.Contains(e.Message, want) {
			t.Errorf("message %q does not mention %q", e.Message, want)
		}
	}
}

// TestAccessNotificacionesSaysNotPublished: `notificaciones` is a known
// input the page does not publish, so the error says exactly that instead of
// inventing a URL (T2, S6).
func TestAccessNotificacionesSaysNotPublished(t *testing.T) {
	s := &carpetaStubSource{carpeta: sampleCarpeta()}
	a := newCarpetaStubApp(t, s, time.Now())
	_, err := a.Access(context.Background(), AccessQuery{Section: "notificaciones"})
	if err == nil {
		t.Fatal("Access(notificaciones) returned no error")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v is not a usage error", err)
	}
	if !strings.Contains(e.Message, "no publica") || !strings.Contains(e.Message, "notificaciones") {
		t.Errorf("message %q does not say the page does not publish notifications", e.Message)
	}
}

// TestAccessAmbiguousSectionIsAUsageError: a token that fits several
// published contents does not pick one silently; the error names the
// candidates (T2).
func TestAccessAmbiguousSectionIsAUsageError(t *testing.T) {
	s := &carpetaStubSource{carpeta: sampleCarpeta()}
	a := newCarpetaStubApp(t, s, time.Now())
	_, err := a.Access(context.Background(), AccessQuery{Section: "municipales"})
	if err == nil {
		t.Fatal("Access(municipales) returned no error")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("error %v is not a usage error", err)
	}
	for _, want := range []string{"Tributos municipales", "Expedientes municipales"} {
		if !strings.Contains(e.Message, want) {
			t.Errorf("message %q does not name the candidate %q", e.Message, want)
		}
	}
}

// TestAccessPropagatesSourceErrors: a fetch failure of the source (network,
// source_changed) leaves the use case untouched.
func TestAccessPropagatesSourceErrors(t *testing.T) {
	want := errs.New(errs.TypeNetwork, "No hay conexión con la Sede Electrónica ahora mismo.")
	s := &carpetaStubSource{err: want}
	a := newCarpetaStubApp(t, s, time.Now())
	_, err := a.Access(context.Background(), AccessQuery{Section: "tributos"})
	if err == nil {
		t.Fatal("Access returned no error on a failed fetch")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e != want {
		t.Fatalf("error %v is not the propagated source error", err)
	}
}

// TestAccessShortOrEmptySectionIsRefusedBeforeTheFetch: a token too short to
// identify a content is a usage error answered without asking the page, so a
// typo never costs a request (JD-A-003, JD-A-004).
func TestAccessShortOrEmptySectionIsRefusedBeforeTheFetch(t *testing.T) {
	for _, token := range []string{"", " ", "y", "tra", "io"} {
		src := &carpetaStubSource{carpeta: sampleCarpeta()}
		a := New("test", WithCarpetaSource(src))
		_, err := a.Access(context.Background(), AccessQuery{Section: token})
		var e *errs.Error
		if !errors.As(err, &e) || e.Type != errs.TypeUsage {
			t.Errorf("Access(%q): error %v, want usage", token, err)
			continue
		}
		if src.asked {
			t.Errorf("Access(%q) asked the page, want no request for an input already known to be wrong", token)
		}
	}
}
