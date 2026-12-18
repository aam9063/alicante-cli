package mcp

// This file holds the CLI ↔ MCP parity test of MCP-05 (S1, T4): it walks
// every command family of internal/cli/commands.go and fails when a family
// has no MCP tool, unless the family is in the documented exceptions list
// (local infrastructure that is not a data source, or a CLI command whose
// body does not exist yet). The message names the family and what was
// missing.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// parityFamilyTools maps the CLI family to the MCP tool name or prefix when
// the tool does not carry the family word (sports rows live under their
// sports_* names and `procedures do` under tramitar_*). Every other family
// maps to the hyphen-to-underscore name of the family and its `<family>_`
// tools.
var parityFamilyTools = map[string]string{
	"do":         "tramitar_",
	"calendar":   "sports_calendar",
	"courses":    "sports_courses",
	"swim":       "sports_swim",
	"prices":     "sports_prices",
	"refund":     "sports_refund",
	"track":      "sports_track",
	"entities":   "sports_entities",
	"facilities": "sports_facilities",
	"account":    "sports_account",
}

// parityExceptions documents the CLI families that have no MCP tool on
// purpose. It is the only list of exceptions the parity test accepts.
var parityExceptions = map[string]string{
	"mcp":     "infraestructura local: sirve el propio servidor MCP, no es una fuente de datos",
	"skills":  "documento embebido en el binario, no es una fuente de datos",
	"schema":  "esquemas del contrato embebidos, no es una fuente de datos",
	"parking": "comando de la CLI pendiente (MOV-03), sin cuerpo ni fuente todavía",
	"book":    "comando de la CLI pendiente (DEP-08), sin cuerpo todavía",
	"school":  "comando de la CLI pendiente (DEP-05), sin cuerpo todavía",
	// help / version are not rows of commandSpecs today; if they ever enter
	// the table they join this list for the same reason as mcp/skills/schema.
}

// cliCommandFamilies parses the name of every entry of commandSpecs in
// internal/cli/commands.go, in table order.
func cliCommandFamilies(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "cli", "commands.go"))
	if err != nil {
		t.Fatalf("reading internal/cli/commands.go: %v", err)
	}
	src := string(data)
	start := strings.Index(src, "var commandSpecs = []cmdSpec{")
	if start < 0 {
		t.Fatal("internal/cli/commands.go carries no commandSpecs table")
	}
	block := src[start:]
	if end := strings.Index(block, "\n}"); end >= 0 {
		block = block[:end]
	}
	re := regexp.MustCompile(`\{name:\s*"([^"]+)"`)
	var families []string
	seen := map[string]bool{}
	for _, match := range re.FindAllStringSubmatch(block, -1) {
		if match[1] == "" || seen[match[1]] {
			continue
		}
		seen[match[1]] = true
		families = append(families, match[1])
	}
	if len(families) == 0 {
		t.Fatal("no CLI command family could be parsed from internal/cli/commands.go")
	}
	return families
}

// parityMatches reports whether the tool name answers the family.
func parityMatches(tool, target string) bool {
	if strings.HasSuffix(target, "_") {
		return strings.HasPrefix(tool, target)
	}
	return tool == target || strings.HasPrefix(tool, target+"_")
}

// TestEveryCLIFamilyHasAnMCPTool walks the CLI families of commands.go and
// fails naming the family when no MCP tool answers it and it is not in the
// documented exceptions list. The full registry (with --allow-tramitar)
// serves every tool, including the tramitar family.
func TestEveryCLIFamilyHasAnMCPTool(t *testing.T) {
	r := testRegistry(t, WithAllowTramitar(true))
	var tools []string
	for _, tool := range r.Tools() {
		tools = append(tools, tool.Name)
	}
	families := cliCommandFamilies(t)
	for _, family := range families {
		if reason, excepted := parityExceptions[family]; excepted {
			t.Logf("familia %q exceptuada: %s", family, reason)
			continue
		}
		target := parityFamilyTools[family]
		if target == "" {
			target = strings.ReplaceAll(family, "-", "_")
		}
		found := false
		for _, tool := range tools {
			if parityMatches(tool, target) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("la familia CLI %q no tiene herramienta MCP: falta la herramienta %q (o sus herramientas con prefijo %q); añádela o documenta la excepción en parityExceptions",
				family, strings.TrimSuffix(target, "_"), target)
		}
	}
}

// TestParityExceptionsAreRealFamilies: an exception that no longer exists is
// dead documentation and must be removed (the table stays the real list).
func TestParityExceptionsAreRealFamilies(t *testing.T) {
	families := cliCommandFamilies(t)
	known := map[string]bool{}
	for _, family := range families {
		known[family] = true
	}
	for family, reason := range parityExceptions {
		if !known[family] {
			t.Errorf("parityExceptions names %q (%s), which is not a family of internal/cli/commands.go", family, reason)
		}
		if strings.TrimSpace(reason) == "" {
			t.Errorf("parityExceptions names %q without a documented reason", family)
		}
	}
}
