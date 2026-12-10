// Package archtest enforces the import rules of AGENTS.md §5.1 as executable
// tests (task QA-01):
//
//   - only internal/httpx imports net/http;
//   - only internal/source/... imports internal/httpx;
//   - internal/cli, internal/mcp and internal/tui import only internal/app
//     plus the contract packages (internal/errs, internal/output,
//     internal/config, internal/model, internal/filter, internal/deadline):
//     never the data layer (internal/source/..., internal/httpx,
//     internal/store) nor any other internal package;
//   - internal/deadline and internal/model import no network and no os, and
//     never read the global clock (time.Now, time.Since, time.Until);
//     constructing and parsing dates (time.Date, time.Unix, time.Parse,
//     time.LoadLocation) is pure arithmetic and stays allowed.
//
// The rules are evaluated over the output of `go list -json ./...`, not over a
// hardcoded file list: any package added later is scanned automatically. A rule
// that names a package that does not exist yet (internal/httpx, internal/source,
// internal/cli, ...) is vacuously true until the package appears, because the
// scan only sees packages that are actually in the module. Each rule below
// documents when it starts applying.
package archtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"strings"
)

// Rule identifiers, stable so tests and review reports can reference them.
const (
	RuleOnlyHTTPXImportsNetHTTP       = "only-httpx-imports-net-http"
	RuleOnlySourceImportsHTTPX        = "only-source-imports-httpx"
	RuleCLIMCPAndTUIUseAppAndContract = "cli-mcp-tui-app-and-contract"
	RuleDeadlineAndModelArePure       = "deadline-model-pure"
)

// Violation is one detected breach of an import rule.
type Violation struct {
	// Package is the import path of the offending package.
	Package string
	// Rule is one of the Rule* constants above.
	Rule string
	// Detail explains the breach in one line (file:line where applicable).
	Detail string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s: %s: %s", v.Package, v.Rule, v.Detail)
}

// TODO(MCP-01): AGENTS.md §5.1 also pins the mutating-MCP-tool safeguards
// (S8: readOnlyHint without --allow-tramitar, no book/cancel, elicitation for
// tramitar_click) with internal/mcp/registry_test.go as their home. That test
// cannot exist yet: internal/mcp does not exist until MCP-01. When that task
// creates the package, the test goes there — do not fake a registry here.

// goPackage mirrors the fields of `go list -json` that the rules need.
type goPackage struct {
	Dir        string   // absolute directory of the package
	ImportPath string   // full import path
	Imports2   []string `json:"Imports"` // non-test imports
	GoFiles    []string // non-test .go files, base names relative to Dir
}

// Scan walks every package of the module rooted at root and applies all four
// import rules. It returns one violation per breach; an empty slice means the
// tree is clean.
func Scan(root string) ([]Violation, error) {
	modPath, err := modulePath(root)
	if err != nil {
		return nil, err
	}
	pkgs, err := listPackages(root)
	if err != nil {
		return nil, err
	}

	var violations []Violation
	for _, p := range pkgs {
		own := relImport(modPath, p.ImportPath)
		for _, imp := range p.Imports2 {
			checkNetHTTP(own, imp, &violations)
			checkOnlySourceImportsHTTPX(modPath, own, imp, &violations)
			checkLayerTalksToApp(own, relImport(modPath, imp), &violations)
			checkPureImports(own, imp, &violations)
		}
		if own == "internal/deadline" || own == "internal/model" ||
			strings.HasPrefix(own, "internal/deadline/") ||
			strings.HasPrefix(own, "internal/model/") {
			vs, err := checkNoGlobalClock(p.Dir, p.GoFiles)
			if err != nil {
				return nil, err
			}
			for _, d := range vs {
				violations = append(violations, Violation{
					Package: own,
					Rule:    RuleDeadlineAndModelArePure,
					Detail:  d,
				})
			}
		}
	}
	return violations, nil
}

// modulePath returns the module path of the module rooted at root.
func modulePath(root string) (string, error) {
	out, err := goCommand(root, "list", "-m", "-f", "{{.Path}}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// listPackages returns every package of the module rooted at root, via
// `go list -json ./...`. No file list is hardcoded: the module decides what is
// scanned, so new packages are covered automatically.
func listPackages(root string) ([]goPackage, error) {
	out, err := goCommandBytes(root, "list", "-json", "./...")
	if err != nil {
		return nil, err
	}
	var pkgs []goPackage
	dec := json.NewDecoder(&out)
	for dec.More() {
		var p goPackage
		if err := dec.Decode(&p); err != nil {
			return nil, fmt.Errorf("go list: %w", err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

func goCommand(dir string, args ...string) (string, error) {
	out, err := goCommandBytes(dir, args...)
	if err != nil {
		return "", err
	}
	return out.String(), nil
}

func goCommandBytes(dir string, args ...string) (bytes.Buffer, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stdout, fmt.Errorf("go %s: %w: %s", strings.Join(args, " "), err,
			strings.TrimSpace(stderr.String()))
	}
	return stdout, nil
}

// relImport strips the module path prefix from an import path, so rules can be
// written against "internal/..." instead of the full module path. It returns
// the import path unchanged for external dependencies.
func relImport(modPath, importPath string) string {
	if importPath == modPath {
		return ""
	}
	if strings.HasPrefix(importPath, modPath+"/") {
		return strings.TrimPrefix(importPath, modPath+"/")
	}
	return importPath
}

func addViolation(v *[]Violation, pkg, rule, format string, args ...any) {
	*v = append(*v, Violation{Package: pkg, Rule: rule, Detail: fmt.Sprintf(format, args...)})
}

// checkNetHTTP enforces: only internal/httpx imports net/http.
//
// The rule applies to every package of the module, whether or not
// internal/httpx exists yet. While internal/httpx is absent (it arrives with
// CORE-03), no package may import net/http at all, which is exactly the intent:
// the HTTP client lives in one place or nowhere.
func checkNetHTTP(own, imp string, v *[]Violation) {
	if imp != "net/http" && !strings.HasPrefix(imp, "net/http/") {
		return
	}
	if own == "internal/httpx" || strings.HasPrefix(own, "internal/httpx/") {
		return
	}
	addViolation(v, own, RuleOnlyHTTPXImportsNetHTTP,
		"imports %s; only internal/httpx may import net/http", imp)
}

// checkOnlySourceImportsHTTPX enforces: only internal/source/... imports
// internal/httpx.
//
// The rule starts applying the moment internal/source/ (first source task, SRC
// wave) or any other package appears in go list output; nothing needs to be
// registered here, because the scan is derived from `go list ./...`.
func checkOnlySourceImportsHTTPX(modPath, own, imp string, v *[]Violation) {
	rimped := relImport(modPath, imp)
	if rimped != "internal/httpx" && !strings.HasPrefix(rimped, "internal/httpx/") {
		return
	}
	if own == "internal/source" || strings.HasPrefix(own, "internal/source/") {
		return
	}
	addViolation(v, own, RuleOnlySourceImportsHTTPX,
		"imports %s; only packages under internal/source/ may import internal/httpx", imp)
}

// layerContract lists the internal packages internal/cli, internal/mcp and
// internal/tui may import besides internal/app: they are the output contract
// (errors, rendering, configuration, models, filters, deadlines), not the data
// layer. Standard-library and external imports are unrestricted.
var layerContract = []string{
	"internal/errs",
	"internal/output",
	"internal/config",
	"internal/model",
	"internal/filter",
	"internal/deadline",
}

// layerForbiddenData lists the data-layer roots internal/cli, internal/mcp and
// internal/tui must never import: HTML, RSS, JSON, PDF, HTTP-client and
// storage details belong to internal/source/... and internal/store, behind
// internal/app.
var layerForbiddenData = []string{
	"internal/source",
	"internal/httpx",
	"internal/store",
}

// checkLayerTalksToApp enforces: internal/cli, internal/mcp and internal/tui
// import only internal/app plus the contract packages (internal/errs,
// internal/output, internal/config, internal/model, internal/filter,
// internal/deadline); never the data layer (internal/source/...,
// internal/httpx, internal/store) nor any other internal package. Data comes
// from internal/app.
//
// None of the three packages needs to exist for the rule to make sense: it
// applies automatically as soon as a package under internal/cli, internal/mcp
// or internal/tui appears in `go list ./...` output.
func checkLayerTalksToApp(own, rimp string, v *[]Violation) {
	layer := own == "internal/cli" || strings.HasPrefix(own, "internal/cli/") ||
		own == "internal/mcp" || strings.HasPrefix(own, "internal/mcp/") ||
		own == "internal/tui" || strings.HasPrefix(own, "internal/tui/")
	if !layer {
		return
	}
	if rimp == "" || !strings.HasPrefix(rimp, "internal/") {
		return
	}
	if rimp == "internal/app" || strings.HasPrefix(rimp, "internal/app/") {
		return
	}
	for _, allowed := range layerContract {
		if rimp == allowed || strings.HasPrefix(rimp, allowed+"/") {
			return
		}
	}
	for _, forbidden := range layerForbiddenData {
		if rimp == forbidden || strings.HasPrefix(rimp, forbidden+"/") {
			addViolation(v, own, RuleCLIMCPAndTUIUseAppAndContract,
				"imports %s; the data layer is off limits: %s must import only internal/app plus the contract packages (internal/errs, internal/output, internal/config, internal/model, internal/filter, internal/deadline)", rimp, own)
			return
		}
	}
	addViolation(v, own, RuleCLIMCPAndTUIUseAppAndContract,
		"imports %s; %s must import only internal/app plus the contract packages (internal/errs, internal/output, internal/config, internal/model, internal/filter, internal/deadline)", rimp, own)
}

// checkPureImports enforces the import half of: internal/deadline and
// internal/model import no network and no os.
//
// Neither package exists yet (MODEL-01 and the deadline wave); the rule starts
// applying as soon as one of them appears. Importing "time" is allowed because
// most of the time API is pure date arithmetic (time.Date, time.Unix,
// time.Parse, time.LoadLocation); the call half of the rule (no time.Now,
// time.Since, time.Until) is checkNoGlobalClock below.
func checkPureImports(own, imp string, v *[]Violation) {
	if own != "internal/deadline" && own != "internal/model" &&
		!strings.HasPrefix(own, "internal/deadline/") &&
		!strings.HasPrefix(own, "internal/model/") {
		return
	}
	if imp == "net" || strings.HasPrefix(imp, "net/") ||
		imp == "os" || strings.HasPrefix(imp, "os/") {
		addViolation(v, own, RuleDeadlineAndModelArePure,
			"imports %s; internal/deadline and internal/model must not import network or os", imp)
	}
}

// clockReads are the standard-library calls that read the global clock.
// Constructing and parsing dates (time.Date, time.Unix, time.Parse,
// time.LoadLocation) is pure arithmetic: it derives a time from components or
// data, not from the wall clock, so it stays allowed. Any clockReads
// occurrence in a non-test file of internal/deadline or internal/model is a
// violation. Occurrences inside comments also count: a comment naming the
// global clock in a package that must not read it is a maintenance trap worth
// flagging.
var clockReads = []string{
	"time.Now(", "time.Since(", "time.Until(",
}

// checkNoGlobalClock enforces the call half of the deadline/model purity rule:
// their non-test files must not read the global clock (time.Now, time.Since,
// time.Until). It parses the real Go syntax (instead of grepping) so that a
// "time.Now(" inside a string literal or a similar selector is not a false
// positive.
func checkNoGlobalClock(dir string, files []string) ([]string, error) {
	var found []string
	for _, name := range files {
		fset := token.NewFileSet()
		path := filepath.Join(dir, name)
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok || ident.Name != "time" {
				return true
			}
			for _, call := range clockReads {
				// call is "time.Now(" etc.; compare the selector being called.
				if strings.HasPrefix(call, "time."+sel.Sel.Name+"(") {
					found = append(found, fmt.Sprintf(
						"%s:%d: calls %s; internal/deadline and internal/model may construct and parse dates (time.Date, time.Unix, time.Parse, time.LoadLocation) but must not read the global clock (time.Now, time.Since, time.Until)",
						name, fset.Position(sel.Pos()).Line, "time."+sel.Sel.Name))
					return true
				}
			}
			return true
		})
	}
	return found, nil
}
