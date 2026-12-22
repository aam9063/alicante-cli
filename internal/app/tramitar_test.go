package app

import (
	"context"
	"errors"
	"fmt"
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

// TestTramitarListEmptyCatalogIsHonest: with an injected empty catalog the
// list answers with zero entries and the notice says why: no trámite enters
// the catalog until it is walked for real with the identified owner.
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

// TestTramitarPlanRulesAreTheSafeguardsVerbatim is the runtime pin of the
// review: for the three modes built from an injected entry, Plan.Rules is
// tramitar.Safeguards() element by element (same order and same text), and
// the identification domains of the agent plan carry
// tramitar.IdentificationDomains() in order. The hardcoded sample in
// internal/cli/do_test.go (schema test only) can never drift from these.
func TestTramitarPlanRulesAreTheSafeguardsVerbatim(t *testing.T) {
	for _, browser := range []string{"none", "agent", "cli"} {
		a := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "")
		res, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: browser})
		if err != nil {
			t.Fatalf("TramitarPlan(%s): %v", browser, err)
		}
		want := tramitar.Safeguards()
		if len(res.Plan.Rules) != len(want) {
			t.Fatalf("mode %s carries %d rules, want the %d safeguards", browser, len(res.Plan.Rules), len(want))
		}
		for i := range want {
			if res.Plan.Rules[i] != want[i] {
				t.Errorf("mode %s rule %d drifted: got %q, want %q", browser, i, res.Plan.Rules[i], want[i])
			}
		}
		if browser == "agent" {
			base := tramitar.IdentificationDomains()
			j := 0
			for _, d := range res.Plan.IdentificationDomains {
				if j < len(base) && d == base[j] {
					j++
				}
			}
			if j != len(base) {
				t.Errorf("mode agent does not carry the policy identification domains in order: %v", res.Plan.IdentificationDomains)
			}
		}
	}
}

// TestTramitarPlanDeduplicatesIdentificationDomains: an extra that repeats a
// domain of the policy base appears once, and the order of the base and the
// remaining extras holds (first appearance wins).
func TestTramitarPlanDeduplicatesIdentificationDomains(t *testing.T) {
	e := fakeTramitarEntry()
	e.IdentificationDomains = []string{"clave.gob.es", "id.ejemplo.es", "otro.ejemplo.es"}
	a := tramitarApp([]catalog.Entry{e}, "")
	res, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "agent"})
	if err != nil {
		t.Fatalf("TramitarPlan: %v", err)
	}
	domains := res.Plan.IdentificationDomains
	count := 0
	for _, d := range domains {
		if d == "clave.gob.es" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("clave.gob.es appears %d times, want exactly once: %v", count, domains)
	}
	seen := map[string]bool{}
	for _, d := range domains {
		if seen[d] {
			t.Errorf("domain %q repeats: %v", d, domains)
		}
		seen[d] = true
	}
	// The extras that are not in the base keep their relative order at the end.
	last := domains[len(domains)-2:]
	if last[0] != "id.ejemplo.es" || last[1] != "otro.ejemplo.es" {
		t.Errorf("the extras lost their order: %v", domains)
	}
}

// TestTramitarPlanHandoffUsesTheEntryMethodsAndAlternatives: an entry that
// declares its methods and alternatives shapes the handoff of §6.4 with
// them; the default entry keeps the two sede methods and no alternatives.
func TestTramitarPlanHandoffUsesTheEntryMethodsAndAlternatives(t *testing.T) {
	e := fakeTramitarEntry()
	e.Methods = []string{catalog.MethodCertificate}
	e.Alternatives = []catalog.Alternative{{Method: catalog.MethodClave, URL: "https://clave.ejemplo.es"}}
	a := tramitarApp([]catalog.Entry{e}, "")
	res, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "none"})
	if err != nil {
		t.Fatalf("TramitarPlan with declared methods: %v", err)
	}
	h := res.Plan.Handoff
	if h == nil {
		t.Fatal("mode none answers no handoff")
	}
	if len(h.Methods) != 1 || h.Methods[0] != "certificate" {
		t.Errorf("handoff methods = %v, want the declared [certificate]", h.Methods)
	}
	if len(h.Alternatives) != 1 || h.Alternatives[0].Method != "clave" || h.Alternatives[0].URL != "https://clave.ejemplo.es" {
		t.Errorf("handoff alternatives not mapped from the entry: %v", h.Alternatives)
	}
	// The default path: the entry carries nothing and the handoff keeps the
	// two methods of the sede with an empty alternatives array.
	def := tramitarApp([]catalog.Entry{fakeTramitarEntry()}, "")
	res, err = def.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-de-prueba", Browser: "none"})
	if err != nil {
		t.Fatalf("TramitarPlan default path: %v", err)
	}
	h = res.Plan.Handoff
	if len(h.Methods) != 2 || h.Methods[0] != output.MethodClave || h.Methods[1] != output.MethodCertificate {
		t.Errorf("default handoff methods = %v, want [clave certificate]", h.Methods)
	}
	if len(h.Alternatives) != 0 {
		t.Errorf("default handoff carries %d alternatives, want none", len(h.Alternatives))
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

// TestTramitarSessionThreadsNeedsSignatureToTheBrowser pins JD-A-004 on the
// app side: the signature flag of the catalog entry reaches the driver options
// on start and on every reconnect (the record keeps no copy of it: the catalog
// stays the owner of the entry), so the browser only probes the observed
// signature markers of the page on a trámite that declares a signature.
func TestTramitarSessionThreadsNeedsSignatureToTheBrowser(t *testing.T) {
	for _, needs := range []bool{true, false} {
		t.Run(fmt.Sprintf("needs_signature=%t", needs), func(t *testing.T) {
			entry := fakeTramitarEntry()
			entry.NeedsSignature = needs
			driver := &fakeTramitarBrowser{
				sede:     []string{"sede.ejemplo.es"},
				url:      "https://sede.ejemplo.es/tramite",
				connURL:  "ws://127.0.0.1:9222/devtools/browser/fake-id-12345",
				targetID: tramitarFakeTargetID,
			}
			var last TramitarDriverOptions
			opens := 0
			a := New("0.1.0-test",
				WithTramitarCatalog(fakeTramitarCatalog{entries: []catalog.Entry{entry}}),
				WithTramitarCDPEnv(func() string { return "" }),
				WithClock(func() time.Time { return tramitarFixedClock }),
				WithTramitarSessionsDir(t.TempDir()),
				WithTramitarBrowserFactory(func(opts TramitarDriverOptions) (TramitarDriver, error) {
					last = opts
					opens++
					return driver, nil
				}))
			res, err := a.TramitarStart(context.Background(), TramitarStartQuery{ID: entry.ID})
			if err != nil {
				t.Fatalf("TramitarStart: %v", err)
			}
			if last.NeedsSignature != needs {
				t.Fatalf("start opened the driver with NeedsSignature=%v, want %v", last.NeedsSignature, needs)
			}
			last = TramitarDriverOptions{}
			if _, err := a.TramitarStatus(context.Background(), TramitarSessionQuery{Session: res.Session.ID}); err != nil {
				t.Fatalf("TramitarStatus (reconnect): %v", err)
			}
			if opens < 2 {
				t.Fatalf("the reconnect did not open the driver again (%d opens)", opens)
			}
			if last.NeedsSignature != needs {
				t.Fatalf("the reconnect opened the driver with NeedsSignature=%v, want %v", last.NeedsSignature, needs)
			}
		})
	}
	// The mapping to the browser options carries the flag unchanged.
	if got := browserOptionsOf(TramitarDriverOptions{NeedsSignature: true}); !got.NeedsSignature {
		t.Error("browserOptionsOf dropped NeedsSignature")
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

// TestTramitarListServesTheRealCatalog: the real registry serves the three
// trámites walked for real: the two of Deportes on 2026-12-18 (DEP-08) and
// the certificado de empadronamiento on 2026-12-21 (TRAMITA-05), in
// deterministic order by id and without the empty-catalogue notice.
func TestTramitarListServesTheRealCatalog(t *testing.T) {
	a := New("0.1.0-test", WithClock(func() time.Time { return tramitarFixedClock }))
	res, err := a.TramitarList(context.Background())
	if err != nil {
		t.Fatalf("TramitarList: %v", err)
	}
	want := []string{"deportes-inscripcion-actividades", "deportes-reserva-instalaciones", "empadronamiento"}
	if len(res.Entries) != len(want) {
		t.Fatalf("the real catalog serves %d entries, want %d", len(res.Entries), len(want))
	}
	for i, id := range want {
		if res.Entries[i].ID != id {
			t.Errorf("entry %d = %q, want %q", i, res.Entries[i].ID, id)
		}
	}
	if res.Meta.Notice != nil {
		t.Errorf("a non-empty catalog carries the empty notice: %q", *res.Meta.Notice)
	}
}

// TestTramitarPlanOfTheRealCatalogIsTheHandoff: plan of each real id in mode
// none answers the §6.4 handoff with url = StartURL, methods clave and
// certificate, the plan data and the ten safeguards.
func TestTramitarPlanOfTheRealCatalogIsTheHandoff(t *testing.T) {
	a := New("0.1.0-test", WithClock(func() time.Time { return tramitarFixedClock }))
	for _, id := range []string{"deportes-reserva-instalaciones", "deportes-inscripcion-actividades", "empadronamiento"} {
		entry, ok := catalog.Lookup(id)
		if !ok {
			t.Fatalf("the real catalog does not carry %q", id)
		}
		res, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: id, Browser: "none"})
		if err != nil {
			t.Fatalf("TramitarPlan(%s): %v", id, err)
		}
		if res.Plan.Mode != "none" || res.Plan.Handoff == nil {
			t.Fatalf("%s: mode none answers mode %q and handoff %v", id, res.Plan.Mode, res.Plan.Handoff)
		}
		h := res.Plan.Handoff
		if h.URL != entry.StartURL {
			t.Errorf("%s: handoff URL = %q, want StartURL %q", id, h.URL, entry.StartURL)
		}
		if len(h.Methods) != 2 || h.Methods[0] != output.MethodClave || h.Methods[1] != output.MethodCertificate {
			t.Errorf("%s: handoff methods = %v, want [clave certificate]", id, h.Methods)
		}
		if len(res.Plan.Rules) != len(tramitar.Safeguards()) {
			t.Errorf("%s: plan carries %d rules, want the ten safeguards", id, len(res.Plan.Rules))
		}
		if len(res.Plan.DataToPrepare) != len(entry.DataToPrepare) {
			t.Errorf("%s: plan data = %v, want %v", id, res.Plan.DataToPrepare, entry.DataToPrepare)
		}
	}
}

// TestTramitarPlanOfTheRealRegistryUnknownIDNamesTheAvailable: an unknown id
// on the real registry is not_found (4) and names every available id.
func TestTramitarPlanOfTheRealRegistryUnknownIDNamesTheAvailable(t *testing.T) {
	a := New("0.1.0-test", WithClock(func() time.Time { return tramitarFixedClock }))
	_, err := a.TramitarPlan(context.Background(), TramitarPlanQuery{ID: "tramen-desconocido", Browser: "none"})
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeNotFound {
		t.Fatalf("want not_found from the real registry, got: %v", err)
	}
	for _, id := range []string{"deportes-inscripcion-actividades", "deportes-reserva-instalaciones", "empadronamiento"} {
		if !strings.Contains(e.Message, id) {
			t.Errorf("the not_found does not name %q: %q", id, e.Message)
		}
	}
}
