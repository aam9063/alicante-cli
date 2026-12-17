package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/tramitar"
	"github.com/aam9063/alicante-cli/internal/tramitar/catalog"
)

// fakeTramitarCatalog is the injectable catalog of the tramitar use cases
// (T1): the tests register their entries here, never in the real registry,
// because no trámite enters the catalog without a real walkthrough
// (ARRANQUE §5.5).
type fakeTramitarCatalog struct {
	entries []catalog.Entry
}

func (f fakeTramitarCatalog) All() []catalog.Entry {
	out := make([]catalog.Entry, len(f.entries))
	copy(out, f.entries)
	return out
}

func (f fakeTramitarCatalog) Lookup(id string) (catalog.Entry, bool) {
	for _, e := range f.entries {
		if e.ID == id {
			return e, true
		}
	}
	return catalog.Entry{}, false
}

// tramitarFixedClock is the freshness the meta blocks of these answers pin,
// so no golden or age depends on the wall clock.
var tramitarFixedClock = time.Date(2026, 12, 16, 9, 0, 0, 0, time.FixedZone("CET", 3600))

// fakeTramitarEntry is an openly fictional entry: its id and its host are
// probes for the injected catalog, never a registered trámite.
func fakeTramitarEntry() catalog.Entry {
	return catalog.Entry{
		ID:                    "tramen-de-prueba",
		Name:                  "Trámite de prueba",
		Summary:               "Un trámite ficticio para los tests, nunca registrado.",
		StartURL:              "https://sede.ejemplo.es/tramite",
		SedeDomains:           []string{"sede.ejemplo.es"},
		IdentificationDomains: []string{"id.ejemplo.es"},
		NeedsSignature:        true,
		DataToPrepare:         []string{"el DNI de la persona", "el recibo de domicilio"},
		ExpectedButtons:       []string{"Enviar"},
	}
}

func tramitarApp(entries []catalog.Entry, cdpEnv string) *App {
	return New("0.1.0-test",
		WithTramitarCatalog(fakeTramitarCatalog{entries: entries}),
		WithTramitarCDPEnv(func() string { return cdpEnv }),
		WithClock(func() time.Time { return tramitarFixedClock }))
}

// TestTramitarListEmptyCatalogIsHonest: the real registry is empty today, so
// the list answers with zero entries and the notice says why: no trámite
// enters the catalog until it is walked for real with the identified owner.
func TestTramitarListEmptyCatalogIsHonest(t *testing.T) {
	a := tramitarApp(nil, "")
	res, err := a.TramitarList(context.Background())
	if err != nil {
		t.Fatalf("TramitarList: %v", err)
	}
	if len(res.Entries) != 0 {
		t.Fatalf("the list holds %d entries, want 0: the catalog is empty", len(res.Entries))
	}
	if res.Meta.Notice == nil {
		t.Fatal("an empty catalog needs its notice")
	}
	if !strings.Contains(*res.Meta.Notice, "recorrerlo de verdad") {
		t.Errorf("the notice does not say the walkthrough rule: %q", *res.Meta.Notice)
	}
}

// TestTramitarListServesTheInjectedCatalog: the entries of the injected
// catalog come out with their fields mapped and their arrays never null.
func TestTramitarListServesTheInjectedCatalog(t *testing.T) {
	a := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "")
	res, err := a.TramitarList(context.Background())
	if err != nil {
		t.Fatalf("TramitarList: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Fatalf("the list holds %d entries, want 1", len(res.Entries))
	}
	e := res.Entries[0]
	if e.ID != "tramen-de-prueba" || e.Name != "Trámite de prueba" {
		t.Errorf("id and name are not mapped: %q %q", e.ID, e.Name)
	}
	if e.StartURL != "https://sede.ejemplo.es/tramite" {
		t.Errorf("start URL not mapped: %q", e.StartURL)
	}
	if len(e.SedeDomains) != 1 || e.SedeDomains[0] != "sede.ejemplo.es" {
		t.Errorf("sede domains not mapped: %v", e.SedeDomains)
	}
	if !e.NeedsSignature {
		t.Error("needs_signature lost")
	}
	if len(e.DataToPrepare) != 2 || len(e.ExpectedButtons) != 1 || len(e.IdentificationDomains) != 1 {
		t.Errorf("optional arrays not mapped: %v %v %v", e.DataToPrepare, e.ExpectedButtons, e.IdentificationDomains)
	}
}

// TestTramitarPlanNoneIsTheHandoff: mode none answers the handoff of §6.4
// (required, high, clave and certificate, the start URL) plus the data to
// prepare and the ten safeguards (S3, S5).
func TestTramitarPlanNoneIsTheHandoff(t *testing.T) {
	a := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "")
	res, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "none"})
	if err != nil {
		t.Fatalf("TramitarPlan: %v", err)
	}
	if res.Plan.Mode != "none" {
		t.Errorf("mode = %q, want none", res.Plan.Mode)
	}
	h := res.Plan.Handoff
	if h == nil {
		t.Fatal("mode none answers no handoff")
	}
	if !h.Required || h.Level != output.LevelHigh {
		t.Errorf("handoff required/level wrong: %v %q", h.Required, h.Level)
	}
	if len(h.Methods) != 2 || h.Methods[0] != output.MethodClave || h.Methods[1] != output.MethodCertificate {
		t.Errorf("handoff methods wrong: %v", h.Methods)
	}
	if h.URL != "https://sede.ejemplo.es/tramite" {
		t.Errorf("handoff URL wrong: %q", h.URL)
	}
	if h.Instructions != "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti." {
		t.Errorf("handoff instructions are not the literal of §6.4: %q", h.Instructions)
	}
	if len(res.Plan.DataToPrepare) != 2 {
		t.Errorf("data to prepare missing: %v", res.Plan.DataToPrepare)
	}
	if len(res.Plan.Rules) != len(tramitar.Safeguards()) {
		t.Errorf("the plan carries %d rules, want the ten safeguards", len(res.Plan.Rules))
	}
	if len(res.Plan.Steps) != 0 {
		t.Errorf("mode none carries %d steps, want none: the person drives", len(res.Plan.Steps))
	}
}

// TestTramitarPlanAgentHandsTheBrowserToTheAgent: mode agent answers steps,
// the start URL, the identification domains of the policy plus the entry
// extras, the sede domains, the data to ask and the rules; the CLI touches
// nothing (S3).
func TestTramitarPlanAgentHandsTheBrowserToTheAgent(t *testing.T) {
	a := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "")
	res, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "agent"})
	if err != nil {
		t.Fatalf("TramitarPlan: %v", err)
	}
	if res.Plan.Mode != "agent" {
		t.Errorf("mode = %q, want agent", res.Plan.Mode)
	}
	if res.Plan.Handoff != nil {
		t.Error("mode agent carries no handoff: the agent drives")
	}
	if res.Plan.StartURL != "https://sede.ejemplo.es/tramite" {
		t.Errorf("start URL missing: %q", res.Plan.StartURL)
	}
	if len(res.Plan.Steps) == 0 {
		t.Error("mode agent answers no steps")
	}
	wantID := append(append([]string{}, tramitar.IdentificationDomains()...), "id.ejemplo.es")
	if len(res.Plan.IdentificationDomains) != len(wantID) {
		t.Fatalf("identification domains = %v, want the policy list plus the entry extras", res.Plan.IdentificationDomains)
	}
	for i, d := range wantID {
		if res.Plan.IdentificationDomains[i] != d {
			t.Errorf("identification domain %d = %q, want %q", i, res.Plan.IdentificationDomains[i], d)
		}
	}
	if len(res.Plan.SedeDomains) != 1 || res.Plan.SedeDomains[0] != "sede.ejemplo.es" {
		t.Errorf("sede domains wrong: %v", res.Plan.SedeDomains)
	}
	if len(res.Plan.Rules) != len(tramitar.Safeguards()) {
		t.Error("the rules of the safeguards are missing")
	}
}

// TestTramitarPlanCLIDescribesTheSession: mode cli describes the session the
// CLI will drive (start, status, fill, shot, click --confirm, close) without
// touching a browser here (L3), and never carries a connection URL.
func TestTramitarPlanCLIDescribesTheSession(t *testing.T) {
	a := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "ws://user:secret@proxy.example/browserbase?apikey=secret")
	res, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "cli"})
	if err != nil {
		t.Fatalf("TramitarPlan: %v", err)
	}
	if res.Plan.Mode != "cli" {
		t.Errorf("mode = %q, want cli", res.Plan.Mode)
	}
	joined := strings.Join(res.Plan.Steps, "\n")
	for _, word := range []string{"start", "status", "fill", "shot", "click", "close"} {
		if !strings.Contains(joined, word) {
			t.Errorf("the cli steps do not name %s: %q", word, joined)
		}
	}
	if strings.Contains(joined, "secret") || strings.Contains(joined, "ws://") {
		t.Error("the plan leaks a connection URL: it never goes out (safeguard 7)")
	}
	if len(res.Plan.Rules) != len(tramitar.Safeguards()) {
		t.Error("the rules of the safeguards are missing")
	}
}

// TestTramitarPlanAutoFollowsTheConfiguredProvider: auto behaves like none
// when nothing is configured and like cli when ALICANTE_BROWSER_CDP carries
// an endpoint (L3).
func TestTramitarPlanAutoFollowsTheConfiguredProvider(t *testing.T) {
	nothing := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "")
	res, err := nothing.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "auto"})
	if err != nil {
		t.Fatalf("TramitarPlan with nothing configured: %v", err)
	}
	if res.Plan.Mode != "none" {
		t.Errorf("auto with nothing configured = %q, want none", res.Plan.Mode)
	}
	withCDP := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "ws://127.0.0.1:9222")
	res, err = withCDP.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "auto"})
	if err != nil {
		t.Fatalf("TramitarPlan with CDP configured: %v", err)
	}
	if res.Plan.Mode != "cli" {
		t.Errorf("auto with CDP configured = %q, want cli", res.Plan.Mode)
	}
}

// TestTramitarPlanUnknownIDWithAnEmptyCatalogIsNotFoundAndHonest: any id is
// unknown while the catalog is empty; the error is not_found (code 4) and the
// message says why: no trámite enters the catalog until it is walked for real.
func TestTramitarPlanUnknownIDWithAnEmptyCatalogIsNotFoundAndHonest(t *testing.T) {
	a := tramitarApp(nil, "")
	_, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "empadronamiento", Browser: "cli"})
	if err == nil {
		t.Fatal("an id of an empty catalog must be not_found")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("the error is not typed: %v", err)
	}
	if e.Type != errs.TypeNotFound {
		t.Errorf("type = %q, want not_found", e.Type)
	}
	if errs.ExitCode(e.Type) != 4 {
		t.Errorf("exit code = %d, want 4", errs.ExitCode(e.Type))
	}
	if !strings.Contains(e.Message, "recorrerlo de verdad") {
		t.Errorf("the message does not say the walkthrough rule: %q", e.Message)
	}
}

// TestTramitarPlanUnknownIDWithACatalogNamesTheAvailable: with entries in the
// catalog, the not-found error lists the ids that exist.
func TestTramitarPlanUnknownIDWithACatalogNamesTheAvailable(t *testing.T) {
	a := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "")
	_, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "empadronamiento", Browser: "cli"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("want a not_found error, got: %v", err)
	}
	if !strings.Contains(e.Message, "tramen-de-prueba") {
		t.Errorf("the message does not name the available ids: %q", e.Message)
	}
}

// TestTramitarPlanRejectsAnUnknownBrowser: an invalid --browser is a usage
// error (code 2), never a plan.
func TestTramitarPlanRejectsAnUnknownBrowser(t *testing.T) {
	a := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "")
	_, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "nope"})
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("the error is not typed: %v", err)
	}
	if e.Type != errs.TypeUsage {
		t.Errorf("type = %q, want usage", e.Type)
	}
	if errs.ExitCode(e.Type) != 2 {
		t.Errorf("exit code = %d, want 2", errs.ExitCode(e.Type))
	}
	if !strings.Contains(e.Message, "nope") {
		t.Errorf("the message does not name the wrong value: %q", e.Message)
	}
}

// TestTramitarPlanOfTheRealRegistryIsNotFound: the real registry is empty
// today, so plan answers not_found for every id without any injection.
func TestTramitarPlanOfTheRealRegistryIsNotFound(t *testing.T) {
	a := New("0.1.0-test", WithClock(func() time.Time { return tramitarFixedClock }))
	_, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "empadronamiento", Browser: "none"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("want not_found from the empty real registry, got: %v", err)
	}
}
