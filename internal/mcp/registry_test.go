package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aam9063/alicante-cli/internal/app"
)

// testRegistry builds the registry over a real app: registering tools never
// fetches, so no server is needed.
func testRegistry(t *testing.T, opts ...Option) *Registry {
	t.Helper()
	r, err := NewRegistry(app.New("test"), opts...)
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	return r
}

// noopHandler stands in for a handler the safeguard tests never call.
func noopHandler() Handler {
	return func(context.Context, json.RawMessage) (ToolResult, error) {
		return ToolResult{}, nil
	}
}

// plainMutatingTools are the only mutating tools the registry may hold
// without --allow-tramitar (owner decision 2026-12-18, AGENTS.md §5.1):
// the two cita writes, which always elicit the person's yes, and the three
// watch subcommands that write the local config (the CLI carries no
// --confirm for those).
var plainMutatingTools = map[string]bool{
	"appointments_book":   true,
	"appointments_cancel": true,
	"watch_add":           true,
	"watch_run":           true,
	"watch_remove":        true,
}

// TestPlainRegistryToolContract walks the whole registry without the flag:
// every tool carries the pieces the server needs, the only mutating tools
// are the documented five, every other tool is read-only, and the cita
// writes always carry their elicitation handlers.
func TestPlainRegistryToolContract(t *testing.T) {
	r := testRegistry(t)
	tools := r.Tools()
	if len(tools) == 0 {
		t.Fatal("the registry registered no tools")
	}
	for _, tool := range tools {
		if tool.Handler == nil && tool.SessionHandler == nil {
			t.Errorf("tool %s has no handler", tool.Name)
		}
		if tool.Description == "" {
			t.Errorf("tool %s has no description", tool.Name)
		}
		var schema struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Errorf("tool %s has no valid input schema: %v", tool.Name, err)
			continue
		}
		if schema.Type != "object" {
			t.Errorf("tool %s input schema is %q, want object", tool.Name, schema.Type)
		}
		if tool.Mutating && !plainMutatingTools[tool.Name] {
			t.Errorf("tool %s is mutating without --allow-tramitar and is not one of the documented five", tool.Name)
		}
		if !tool.Mutating && plainMutatingTools[tool.Name] {
			t.Errorf("tool %s must be mutating", tool.Name)
		}
	}
	for _, name := range []string{"appointments_book", "appointments_cancel"} {
		for _, tool := range tools {
			if tool.Name != name {
				continue
			}
			if tool.SessionHandler == nil || tool.sessionOp == nil {
				t.Errorf("%s lacks the elicitation handlers that guard its write", name)
			}
		}
	}
}

// TestThePlainRegistryServesTheFullToolSet pins the exact set of tools the
// server serves without --allow-tramitar: the read tools of §9 plus the
// parity read gaps of MCP-05 (grants_list, air, tram_stops, tram_arrivals,
// pools_list, recycling_ecoparks, recycling_bulky, pharmacies), and the
// five mutating tools of the owner decision (appointments_book,
// appointments_cancel, watch_add, watch_run, watch_remove). No tramitar
// tool exists without the flag (D-16).
func TestThePlainRegistryServesTheFullToolSet(t *testing.T) {
	r := testRegistry(t)
	wantRead := map[string]bool{
		"appointments_services": true,
		"appointments_slots":    true,
		"appointments_next":     true,
		"appointment_show":      true,
		"procedures_search":     true,
		"procedure_show":        true,
		"access_link":           true,
		"notices_list":          true,
		"regs_list":             true,
		"regs_search":           true,
		"reg_show":              true,
		"regs_drafts":           true,
		"urban_regs_search":     true,
		"jobs_list":             true,
		"job_show":              true,
		"pools_list":            true,
		"bulletin_list":         true,
		"council_next":          true,
		"council_show":          true,
		"contracts_list":        true,
		"grants_list":           true,
		"budget_show":           true,
		"taxes_calendar":        true,
		"holidays":              true,
		"deadline_compute":      true,
		"news":                  true,
		"events":                true,
		"bus_stops":             true,
		"bus_arrivals":          true,
		"bus_route":             true,
		"tram_stops":            true,
		"tram_arrivals":         true,
		"air":                   true,
		"beaches":               true,
		"doctor":                true,
		"search":                true,
		"zbe":                   true,
		"places":                true,
		"place_show":            true,
		"street":                true,
		"pharmacies":            true,
		"recycling_ecoparks":    true,
		"recycling_bulky":       true,
		"watch_list":            true,
		"sports_facilities":     true,
		"sports_account":        true,
		"sports_track":          true,
		"sports_calendar":       true,
		"sports_courses":        true,
		"sports_swim":           true,
		"sports_prices":         true,
		"sports_refund":         true,
		"sports_entities":       true,
		"housing_programs":      true,
		"housing_requirements":  true,
		"housing_census":        true,
		"housing_calls":         true,
		"housing_promotions":    true,
		"water_outages":         true,
		"towing":                true,
		"lost_found":            true,
		"report_issue":          true,
	}
	mutatingSeen := map[string]bool{}
	readSeen := map[string]bool{}
	for _, tool := range r.Tools() {
		if tool.Mutating {
			if !plainMutatingTools[tool.Name] {
				t.Errorf("unexpected mutating tool %s without --allow-tramitar", tool.Name)
			}
			mutatingSeen[tool.Name] = true
			continue
		}
		if !wantRead[tool.Name] {
			t.Errorf("unexpected read tool %s", tool.Name)
			continue
		}
		readSeen[tool.Name] = true
		delete(wantRead, tool.Name)
	}
	for name := range wantRead {
		t.Errorf("tool %s is missing from the plain registry", name)
	}
	for name := range plainMutatingTools {
		if !mutatingSeen[name] {
			t.Errorf("mutating tool %s is missing from the plain registry", name)
		}
	}
	if len(readSeen) != 62 {
		t.Errorf("the plain registry serves %d read tools, want 62", len(readSeen))
	}
}

// TestTheRegistryRefusesAnUnknownMutatingToolWithoutAllowTramitar: the
// safeguard is the registry itself, not the caller's discipline (S1, S5).
func TestTheRegistryRefusesAnUnknownMutatingToolWithoutAllowTramitar(t *testing.T) {
	r := testRegistry(t)
	err := r.add(Tool{
		Name:     "tramitar_click",
		Mutating: true,
		Handler:  noopHandler(),
	})
	if err == nil {
		t.Fatal("the registry accepted a mutating tool without --allow-tramitar")
	}
}

// TestWithAllowTramitarAcceptsAMutatingTool: the flag opens the door for the
// tramitar writes; the real tramitar tools walk through it, and this one
// pins the gate itself with a synthetic tool.
func TestWithAllowTramitarAcceptsAMutatingTool(t *testing.T) {
	r := testRegistry(t, WithAllowTramitar(true))
	if err := r.add(Tool{Name: "test_mutant", Description: "test", Mutating: true, InputSchema: objectSchema(nil, nil), Handler: noopHandler()}); err != nil {
		t.Fatalf("the registry refused a mutating tool with --allow-tramitar: %v", err)
	}
}

// TestWithAllowTramitarAddsExactlyTheTramitarTools: with the flag the only
// additions over the plain registry are the six tramitar tools of MCP-04
// (S3): three read-only and three mutating.
func TestWithAllowTramitarAddsExactlyTheTramitarTools(t *testing.T) {
	plain := testRegistry(t)
	flagged := testRegistry(t, WithAllowTramitar(true))
	plainNames := map[string]bool{}
	for _, tool := range plain.Tools() {
		plainNames[tool.Name] = true
	}
	want := map[string]bool{
		"tramitar_plan":   false,
		"tramitar_status": false,
		"tramitar_shot":   false,
		"tramitar_start":  true,
		"tramitar_fill":   true,
		"tramitar_click":  true,
	}
	got := map[string]bool{}
	for _, tool := range flagged.Tools() {
		if !plainNames[tool.Name] {
			got[tool.Name] = tool.Mutating
		}
	}
	for name, mutating := range want {
		g, ok := got[name]
		if !ok {
			t.Errorf("tool %s does not appear with --allow-tramitar", name)
			continue
		}
		if g != mutating {
			t.Errorf("tool %s mutating = %v, want %v", name, g, mutating)
		}
		delete(got, name)
	}
	if len(got) > 0 {
		t.Errorf("with --allow-tramitar unexpected tools appeared: %v", keysOf(got))
	}
}

// TestAppointmentsWritesAreAlwaysRegisteredWithElicitation: appointments_book
// and appointments_cancel are always registered (owner decision 2026-12-18),
// mutating with destructiveHint, and carry the elicitation safeguard; the
// registry refuses one that lacks the handlers so the safeguard cannot be
// forgotten when a tool is added.
func TestAppointmentsWritesAreAlwaysRegisteredWithElicitation(t *testing.T) {
	for _, opts := range [][]Option{{}, {WithAllowTramitar(true)}} {
		r := testRegistry(t, opts...)
		got := map[string]Tool{}
		for _, tool := range r.Tools() {
			got[tool.Name] = tool
		}
		for _, name := range []string{"appointments_book", "appointments_cancel"} {
			tool, ok := got[name]
			if !ok {
				t.Errorf("%s is not registered with opts %v", name, opts)
				continue
			}
			if !tool.Mutating {
				t.Errorf("%s is not mutating", name)
			}
			if tool.SessionHandler == nil || tool.sessionOp == nil {
				t.Errorf("%s lacks the elicitation handlers", name)
			}
		}
	}
	for _, name := range []string{"appointments_book", "appointments_cancel"} {
		r := &Registry{}
		err := r.add(Tool{
			Name:        name,
			Description: "test",
			InputSchema: objectSchema(nil, nil),
			Mutating:    true,
			Handler:     noopHandler(),
		})
		if err == nil {
			t.Errorf("the registry accepted %s without its elicitation handlers", name)
		}
	}
}

// TestTheRegistryRefusesADuplicateName: two tools cannot answer to the same
// name, or tools/list would be ambiguous.
func TestTheRegistryRefusesADuplicateName(t *testing.T) {
	r := testRegistry(t)
	if err := r.add(Tool{Name: "holidays", Handler: noopHandler()}); err == nil {
		t.Fatal("the registry accepted a duplicate tool name")
	}
}

// TestWithAllowTramitarLeavesThePlainToolsUntouched: the flag adds the
// tramitar tools (MCP-04), it never changes the plain tools: every plain
// tool keeps its name, description, schema and mutating state, and the
// additions are exactly the six tramitar tools.
func TestWithAllowTramitarLeavesThePlainToolsUntouched(t *testing.T) {
	plain := testRegistry(t)
	flagged := testRegistry(t, WithAllowTramitar(true))
	flaggedNames := map[string]Tool{}
	for _, tool := range flagged.Tools() {
		flaggedNames[tool.Name] = tool
	}
	tramitar := map[string]bool{
		"tramitar_plan": true, "tramitar_status": true, "tramitar_shot": true,
		"tramitar_start": true, "tramitar_fill": true, "tramitar_click": true,
	}
	for _, tool := range plain.Tools() {
		if tramitar[tool.Name] {
			t.Errorf("tool %s was in the plain registry and tramitar with the flag", tool.Name)
			continue
		}
		withFlag, ok := flaggedNames[tool.Name]
		if !ok {
			t.Errorf("plain tool %s disappeared with --allow-tramitar", tool.Name)
			continue
		}
		if tool.Mutating != withFlag.Mutating {
			t.Errorf("plain tool %s changed its mutating state with --allow-tramitar", tool.Name)
		}
		if string(tool.InputSchema) != string(withFlag.InputSchema) || tool.Description != withFlag.Description {
			t.Errorf("plain tool %s changed with --allow-tramitar", tool.Name)
		}
	}
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
