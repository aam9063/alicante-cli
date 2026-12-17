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

// TestEveryToolIsReadOnlyAndComplete walks the whole registry: without
// --allow-tramitar every tool is read-only (S2), and every tool a client
// would call carries the pieces the server needs.
func TestEveryToolIsReadOnlyAndComplete(t *testing.T) {
	r := testRegistry(t)
	tools := r.Tools()
	if len(tools) == 0 {
		t.Fatal("the registry registered no tools")
	}
	for _, tool := range tools {
		if tool.Mutating {
			t.Errorf("tool %s is mutating without --allow-tramitar", tool.Name)
		}
		if tool.Handler == nil {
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
	}
}

// TestTheRegistryAnswersTheReadToolsOfSection9Today pins the exact set of
// tools the server serves: the read tools of §9 whose use case exists, and
// never the pending ones (S6: grants_list, air — the `transit_arrivals` row
// of §9 is served as the three bus_* tools of MOV-01) or the two writes of
// D-05. `beaches` entered with ENV-02.
func TestTheRegistryAnswersTheReadToolsOfSection9Today(t *testing.T) {
	r := testRegistry(t)
	want := map[string]bool{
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
		"bulletin_list":         true,
		"council_next":          true,
		"council_show":          true,
		"contracts_list":        true,
		"budget_show":           true,
		"taxes_calendar":        true,
		"holidays":              true,
		"deadline_compute":      true,
		"news":                  true,
		"events":                true,
		"bus_stops":             true,
		"bus_arrivals":          true,
		"bus_route":             true,
		"beaches":               true,
		"doctor":                true,
		"search":                true,
		"zbe":                   true,
		"places":                true,
		"place_show":            true,
		"street":                true,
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
	got := map[string]bool{}
	for _, tool := range r.Tools() {
		got[tool.Name] = true
	}
	for _, name := range []string{"grants_list", "transit_arrivals", "air"} {
		if got[name] {
			t.Errorf("tool %s is registered but its use case does not exist yet (S6)", name)
		}
	}
	for name := range want {
		if !got[name] {
			t.Errorf("tool %s of §9 is missing from the registry", name)
		}
		delete(want, name)
		delete(got, name)
	}
	if len(got) > 0 {
		t.Errorf("unexpected extra tools: %v", keysOf(got))
	}
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestTheRegistryRefusesAMutatingToolWithoutAllowTramitar: the safeguard is
// the registry itself, not the caller's discipline (S2, S5).
func TestTheRegistryRefusesAMutatingToolWithoutAllowTramitar(t *testing.T) {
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

// TestWithAllowTramitarAcceptsAMutatingTool: the flag opens the only door a
// mutating tool may go through; the real tramitar tools of MCP-04 walk
// through it, and this one pins the gate itself with a synthetic tool.
func TestWithAllowTramitarAcceptsAMutatingTool(t *testing.T) {
	r := testRegistry(t, WithAllowTramitar(true))
	if err := r.add(Tool{Name: "test_mutant", Description: "test", Mutating: true, InputSchema: objectSchema(nil, nil), Handler: noopHandler()}); err != nil {
		t.Fatalf("the registry refused a mutating tool with --allow-tramitar: %v", err)
	}
}

// TestWithAllowTramitarAddsExactlyTheTramitarTools: with the flag the only
// additions over the plain registry are the six tramitar tools of MCP-04
// (S2, S4) — three of them read-only and three mutating — and no cita write
// ever appears (D-05).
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
		delete(plainNames, name)
	}
	if len(got) > 0 {
		t.Errorf("with --allow-tramitar unexpected tools appeared: %v", keysOf(got))
	}
	for _, name := range []string{"appointments_book", "appointments_cancel"} {
		if plainNames[name] {
			t.Errorf("%s is registered in the plain registry (D-05 forbids it)", name)
		}
	}
}

// TestBookAndCancelAreNeverRegistered: no flag exists that registers the two
// cita writes in MCP (D-05): the agent hands the person the CLI command.
func TestBookAndCancelAreNeverRegistered(t *testing.T) {
	for _, opts := range [][]Option{{}, {WithAllowTramitar(true)}} {
		r := testRegistry(t, opts...)
		for _, name := range []string{"appointments_book", "appointments_cancel"} {
			err := r.add(Tool{Name: name, Mutating: true, Handler: noopHandler()})
			if err == nil {
				t.Errorf("the registry accepted %s", name)
			}
			for _, tool := range r.Tools() {
				if tool.Name == name {
					t.Errorf("%s is registered (D-05 forbids it)", name)
				}
			}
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

// TestWithAllowTramitarLeavesTheReadToolsUntouched: the flag adds the
// tramitar tools (MCP-04), it never demotes the read ones: every read-only
// tool of the plain registry keeps its name, description and schema, and
// the additions are exactly the six tramitar tools.
func TestWithAllowTramitarLeavesTheReadToolsUntouched(t *testing.T) {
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
			t.Errorf("tool %s was read-only without the flag and tramitar with it", tool.Name)
			continue
		}
		withFlag, ok := flaggedNames[tool.Name]
		if !ok {
			t.Errorf("read tool %s disappeared with --allow-tramitar", tool.Name)
			continue
		}
		if tool.Mutating || withFlag.Mutating {
			t.Errorf("read tool %s became mutating with --allow-tramitar", tool.Name)
		}
		if string(tool.InputSchema) != string(withFlag.InputSchema) || tool.Description != withFlag.Description {
			t.Errorf("read tool %s changed with --allow-tramitar", tool.Name)
		}
	}
}
