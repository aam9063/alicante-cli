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
//     time.LoadLocation) is pure arithmetic and stays allowed;
//   - internal/tramitar is pure: no browser (internal/browser, chromedp), no
//     data layer (internal/source, internal/httpx, internal/store,
//     internal/app), no network stack (net except the pure net/url parsing
//     that policy.go needs, net/http, crypto/tls), no syscall and no os/exec.
//     The policy of ARRANQUE §5.5 is judged in tests, not driven by a browser.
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
	RuleTramitarIsPure                = "tramitar-is-pure"
	RuleOnlyBrowserImportsChromedp    = "only-browser-imports-chromedp"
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

// The mutating-MCP-tool safeguards of AGENTS.md §5.1 (readOnlyHint without
// --allow-tramitar, no book/cancel of cita) live with their registry, in
// internal/mcp/registry_test.go; the TODO(MCP-01) that deferred them is
// closed.

// goPackage mirrors the fields of `go list -json` that the rules need.
type goPackage struct {
	Dir        string   // absolute directory of the package
	ImportPath string   // full import path
	Imports2   []string `json:"Imports"` // non-test imports
	// TestImports and XTestImports are the imports of the package's test
	// files (in-package and external test package). The layering rule scans
	// them too: a test of internal/cli is still internal/cli, and reaching
	// the data layer from a test is the same breach. The net/http rule and
	// the purity rules stay on non-test files by design: test suites dial
	// loopback httptest servers (ARRANQUE §10) and tests of pure packages
	// may read the clock to build fixtures.
	TestImports  []string `json:"TestImports"`
	XTestImports []string `json:"XTestImports"`
	GoFiles      []string // non-test .go files, base names relative to Dir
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
			checkLayerTalksToApp(own, relImport(modPath, imp), "", &violations)
			checkPureImports(own, imp, &violations)
			checkTramitarIsPure(own, relImport(modPath, imp), &violations)
			checkOnlyBrowserImportsChromedp(own, imp, "", &violations)
		}
		for _, imp := range append(append([]string{}, p.TestImports...), p.XTestImports...) {
			checkLayerTalksToApp(own, relImport(modPath, imp), " (test file)", &violations)
			// The browser-driver rule covers the test files too (JD-A-011):
			// a chromedp import in another package's test file is the same
			// breach, because that test still reaches the browser layer.
			checkOnlyBrowserImportsChromedp(own, imp, " (test file)", &violations)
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
//
// Two allowances, each pinned by its own test (the same pattern, QA-01): the
// MCP HTTP transport serves its server over the same network stack the CLI's
// HTTP client uses (ARRANQUE §9, D-11), so internal/mcp is allowed to import
// internal/httpx — and only internal/mcp; the listening plumbing lives there
// precisely so internal/mcp itself never imports net/http. And, since
// WATCH-01 (owner decision 2026-12-12, AGENTS.md §5.1), internal/watch may
// import internal/httpx for the delivery sinks: the engine builds its loads
// as pure data (URL, headers, body) and hands them to httpx.Request, which
// owns the network stack. No other package may widen either allowance; the
// pinning tests fail when one of them disappears or when the rule is relaxed
// for anyone else.
func checkOnlySourceImportsHTTPX(modPath, own, imp string, v *[]Violation) {
	rimped := relImport(modPath, imp)
	if rimped != "internal/httpx" && !strings.HasPrefix(rimped, "internal/httpx/") {
		return
	}
	if own == "internal/source" || strings.HasPrefix(own, "internal/source/") {
		return
	}
	if own == "internal/mcp" {
		return
	}
	if own == "internal/watch" {
		return
	}
	addViolation(v, own, RuleOnlySourceImportsHTTPX,
		"imports %s; only packages under internal/source/ may import internal/httpx (internal/mcp is the MCP-03 allowance, internal/watch the WATCH-01 allowance)", imp)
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
// from internal/app. The rule applies to the package's test files too: the
// origin argument marks where the import lives ("" for a non-test import,
// " (test file)" for one of the test files), so the report names it.
//
// None of the three packages needs to exist for the rule to make sense: it
// applies automatically as soon as a package under internal/cli, internal/mcp
// or internal/tui appears in `go list ./...` output.
func checkLayerTalksToApp(own, rimp, origin string, v *[]Violation) {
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
	// The one layer allowance, pinned by TestMCPHTTPXAllowanceIsPinned
	// (MCP-03): the MCP HTTP transport serves its server over the same
	// network stack the CLI's HTTP client uses (ARRANQUE §9, D-11), so
	// internal/mcp may import internal/httpx — only internal/mcp, and only
	// internal/httpx; internal/cli and internal/tui keep the strict rule,
	// and the data layer stays off limits for every layer package.
	if rimp == "internal/httpx" && own == "internal/mcp" {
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
				"test file imports %s; the data layer is off limits: %s must import only internal/app plus the contract packages (internal/errs, internal/output, internal/config, internal/model, internal/filter, internal/deadline)%s", rimp, own, origin)
			return
		}
	}
	addViolation(v, own, RuleCLIMCPAndTUIUseAppAndContract,
		"test file imports %s; %s must import only internal/app plus the contract packages (internal/errs, internal/output, internal/config, internal/model, internal/filter, internal/deadline)%s", rimp, own, origin)
}

// RuleTramitarIsPure enforces AGENTS.md §5.1: internal/tramitar is pure (no
// browser, no network). The policy package of ARRANQUE §5.5 is judged in
// tests, never driven by a browser, and it must not reach the data layer nor
// the browser layer. The rule applies to the non-test imports of internal/tramitar
// and its subpackages (tests may use httptest or testing helpers); it starts
// applying the moment the package exists.
//
// tramitarForbiddenImports lists the import roots that must never appear in the
// package (the browser layer, the data layer, net/http and os/exec), and
// chromedp is matched as a substring because the browser driver's import path
// carries its module and subpackage names. On top of that list,
// checkTramitarIsPure forbids the rest of the network stack: every net root
// except net/url (the pure URL parsing policy.go uses), plus crypto/tls and
// syscall.

var tramitarForbiddenImports = []string{
	"internal/browser",
	"internal/source",
	"internal/httpx",
	"internal/store",
	"internal/app",
	"net/http",
	"os/exec",
}

func checkTramitarIsPure(own, imp string, v *[]Violation) {
	if own != "internal/tramitar" && !strings.HasPrefix(own, "internal/tramitar/") {
		return
	}
	if strings.Contains(imp, "chromedp") {
		addViolation(v, own, RuleTramitarIsPure,
			"imports %s; internal/tramitar is pure and must not drive a browser (chromedp belongs to internal/browser)", imp)
		return
	}
	for _, root := range tramitarForbiddenImports {
		if imp == root || strings.HasPrefix(imp, root+"/") {
			addViolation(v, own, RuleTramitarIsPure,
				"imports %s; internal/tramitar is pure: no browser, no network, no data layer, no os/exec", imp)
			return
		}
	}
	// The rest of the network stack, beyond net/http: net/url stays allowed
	// because it is pure parsing (policy.go classifies and redacts URLs with
	// it), but the raw net package, any other net subpackage (dialing),
	// crypto/tls and the syscall layer underneath are network.
	if imp == "net" || (strings.HasPrefix(imp, "net/") && imp != "net/url") {
		addViolation(v, own, RuleTramitarIsPure,
			"imports %s; internal/tramitar is pure: no network, net/url is the only allowed net import (pure parsing)", imp)
		return
	}
	for _, root := range []string{"crypto/tls", "syscall"} {
		if imp == root || strings.HasPrefix(imp, root+"/") {
			addViolation(v, own, RuleTramitarIsPure,
				"imports %s; internal/tramitar is pure: no TLS, no syscall layer", imp)
			return
		}
	}
}

// checkOnlyBrowserImportsChromedp enforces AGENTS.md §5.1 (TRAMITA-02): only
// internal/browser (and its subpackages) imports chromedp, in the package's
// non-test files and in its test files (TestImports and XTestImports):
// internal/browser's own tests stay allowed, and a chromedp import in any
// other package's test file is a violation. chromedp is matched as a
// substring because the driver's import path carries its module and
// subpackage names, so a driver subpackage (github.com/chromedp/...) is
// caught too. The rule applies to every package of the module as soon as it
// appears in `go list ./...` output.
func checkOnlyBrowserImportsChromedp(own, imp, origin string, v *[]Violation) {
	if !strings.Contains(imp, "chromedp") {
		return
	}
	if own == "internal/browser" || strings.HasPrefix(own, "internal/browser/") {
		return
	}
	addViolation(v, own, RuleOnlyBrowserImportsChromedp,
		"imports %s%s; only internal/browser may import chromedp", imp, origin)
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

// checkNoGlobalClock enforces the call half of the deadline/model purity rule:
// their non-test files must not read the global clock (time.Now, time.Since,
// time.Until). It parses the real Go syntax (instead of grepping) so that a
// "time.Now(" inside a string literal or a similar selector is not a false
// positive. Comments are NOT inspected: the AST walk sees only real selector
// and call expressions, so a comment that mentions time.Now inside a package
// that must not read the clock is documentation, not a violation. The local
// identifier of the time package is resolved through the file's real import
// paths (importsFor), so an aliased import such as `import clock "time"`
// cannot escape the rule.
func checkNoGlobalClock(dir string, files []string) ([]string, error) {
	var found []string
	for _, name := range files {
		fset := token.NewFileSet()
		path := filepath.Join(dir, name)
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		// Map every local package identifier to the real import path it
		// names: `import clock "time"` binds clock to "time", and a plain
		// `import "time"` binds the identifier "time". Blank and dot imports
		// bind no usable identifier and are skipped.
		imports := importsFor(f)
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if imports[ident.Name] != "time" {
				return true
			}
			switch sel.Sel.Name {
			case "Now", "Since", "Until":
				found = append(found, fmt.Sprintf(
					"%s:%d: calls %s; internal/deadline and internal/model may construct and parse dates (time.Date, time.Unix, time.Parse, time.LoadLocation) but must not read the global clock (time.Now, time.Since, time.Until)",
					name, fset.Position(sel.Pos()).Line, "time."+sel.Sel.Name))
			}
			return true
		})
	}
	return found, nil
}

// importsFor maps the local package identifiers of a file to the import
// paths they name. A named import (import clock "time") maps its alias; a
// plain import maps the last element of the path; blank (_) and dot (.)
// imports bind no usable identifier and are left out.
func importsFor(f *ast.File) map[string]string {
	imports := map[string]string{}
	for _, imp := range f.Imports {
		p := strings.Trim(imp.Path.Value, `"`)
		name := ""
		if imp.Name != nil {
			name = imp.Name.Name
		} else {
			name = p[strings.LastIndex(p, "/")+1:]
		}
		if name == "" || name == "_" || name == "." {
			continue
		}
		imports[name] = p
	}
	return imports
}
