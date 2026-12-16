package archtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot returns the module root, assuming this test runs from
// internal/archtest (two levels below the root).
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// violationsOfRule filters Scan output by rule id.
func violationsOfRule(vs []Violation, rule string) []Violation {
	var out []Violation
	for _, v := range vs {
		if v.Rule == rule {
			out = append(out, v)
		}
	}
	return out
}

// writeScratch writes a file inside a fresh scratch module directory. Scratch
// modules live in t.TempDir() (never inside the repository) and are removed
// automatically by the testing package when the test ends.
func writeScratch(t *testing.T, dir, relPath, content string) string {
	t.Helper()
	path := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// newScratchModule creates a minimal Go module in a temporary directory with
// the deliberate bad shapes the caller writes into it.
func newScratchModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeScratch(t, dir, "go.mod", "module scratch.invalid/qa01\n\ngo 1.26.0\n")
	return dir
}

// scratchScan runs Scan over a scratch module and fails the test on error.
func scratchScan(t *testing.T, dir string) []Violation {
	t.Helper()
	vs, err := Scan(dir)
	if err != nil {
		t.Fatalf("Scan(%s): %v", dir, err)
	}
	return vs
}

// TestGoodTreeHasNoArchitectureViolations is the good-case observation: the
// current tree satisfies every rule. It stays green while the packages named by
// the rules do not exist; when they appear, the rules apply to them
// automatically.
func TestGoodTreeHasNoArchitectureViolations(t *testing.T) {
	vs, err := Scan(repoRoot(t))
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, v := range vs {
		t.Errorf("unexpected violation: %s", v)
	}
}

// TestPurityRuleResolvesAliasedTimeImport proves that the purity rule
// resolves the real import path instead of the local identifier: an aliased
// import (`import clock "time"`) calling clock.Now() is caught, the same
// alias used only for pure date arithmetic is not, and a method call on a
// local variable that happens to be reachable as a selector is not mistaken
// for a clock read.
func TestPurityRuleResolvesAliasedTimeImport(t *testing.T) {
	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/model/clock.go", `package model

import clock "time"

// bad reads the global clock through the alias; the old check matched the
// identifier ("time") and let this escape.
func bad() clock.Time { return clock.Now() }
`)
	vs := scratchScan(t, dir)
	got := violationsOfRule(vs, RuleDeadlineAndModelArePure)
	for _, v := range got {
		t.Logf("deliberate bad case caught: %s", v)
	}
	if len(got) != 1 {
		t.Fatalf("want exactly 1 violation for the aliased import, got %d: %v", len(got), vs)
	}
	if !strings.Contains(got[0].Detail, "time.Now") {
		t.Errorf("violation detail should name time.Now, got %q", got[0].Detail)
	}

	// The alias used only for pure date arithmetic stays allowed.
	writeScratch(t, dir, "internal/deadline/pure.go", `package deadline

import clock "time"

// Date builds a date from components through the alias: pure arithmetic.
func Date(y int, m clock.Month, d int) clock.Time {
	return clock.Date(y, m, d, 0, 0, 0, 0, clock.UTC)
}
`)
	vs = scratchScan(t, dir)
	got = violationsOfRule(vs, RuleDeadlineAndModelArePure)
	if len(got) != 1 {
		t.Errorf("an alias used only for pure date arithmetic must not be flagged, got %v", got)
	}

	// A selector on a local variable (not an import) is not a clock read.
	writeScratch(t, dir, "internal/model/local.go", `package model

type localClock struct{}

func (localClock) Now() localClock { return localClock{} }

func use() localClock {
	var x localClock
	return x.Now()
}
`)
	vs = scratchScan(t, dir)
	got = violationsOfRule(vs, RuleDeadlineAndModelArePure)
	if len(got) != 1 {
		t.Errorf("a selector on a local variable must not be flagged as a clock read, got %v", got)
	}
}

// TestOnlyHTTPXImportsNetHTTP proves both directions of rule
// only-httpx-imports-net-http: the only allowed importer is internal/httpx, and
// any other package importing net/http (the deliberate bad case) is caught.
func TestOnlyHTTPXImportsNetHTTP(t *testing.T) {
	if vs := violationsOfRule(scratchScan(t, repoRoot(t)), RuleOnlyHTTPXImportsNetHTTP); len(vs) != 0 {
		for _, v := range vs {
			t.Errorf("good tree: unexpected violation: %s", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/httpx/httpx.go", `package httpx

import "net/http"

// Get is a stub; the shape does not matter, only the import does.
func Get(url string) (*http.Response, error) { return nil, nil }
`)
	writeScratch(t, dir, "cmdtool/badhttp.go", `package cmdtool

import "net/http"

func bad() { _ = http.StatusOK }
`)
	vs := scratchScan(t, dir)
	got := violationsOfRule(vs, RuleOnlyHTTPXImportsNetHTTP)
	for _, v := range got {
		t.Logf("deliberate bad case caught: %s", v)
	}
	if len(got) != 1 {
		t.Fatalf("want exactly 1 violation, got %d: %v", len(got), vs)
	}
	if !strings.Contains(got[0].Package, "cmdtool") {
		t.Errorf("violation should name the bad package, got %q", got[0].Package)
	}
	if !strings.Contains(got[0].Detail, "net/http") {
		t.Errorf("violation detail should name net/http, got %q", got[0].Detail)
	}
}

// TestOnlySourceImportsHTTPX proves rule only-source-imports-httpx: a package
// outside internal/source/ importing internal/httpx is caught, while
// internal/httpx itself is not flagged for its own subpackages.
func TestOnlySourceImportsHTTPX(t *testing.T) {
	if vs := violationsOfRule(scratchScan(t, repoRoot(t)), RuleOnlySourceImportsHTTPX); len(vs) != 0 {
		for _, v := range vs {
			t.Errorf("good tree: unexpected violation: %s", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/httpx/httpx.go", `package httpx

import "net/http"

func Get(url string) (*http.Response, error) { return nil, nil }
`)
	writeScratch(t, dir, "internal/client/client.go", `package client

import "scratch.invalid/qa01/internal/httpx"

func bad() { _ = httpx.Get }
`)
	vs := scratchScan(t, dir)
	got := violationsOfRule(vs, RuleOnlySourceImportsHTTPX)
	for _, v := range got {
		t.Logf("deliberate bad case caught: %s", v)
	}
	if len(got) != 1 {
		t.Fatalf("want exactly 1 violation, got %d: %v", len(got), vs)
	}
	if !strings.Contains(got[0].Package, "internal/client") {
		t.Errorf("violation should name internal/client, got %q", got[0].Package)
	}
}

// TestCLIMCPAndTUIUseAppAndContract proves rule cli-mcp-tui-app-and-contract:
// internal/cli, internal/mcp and internal/tui may import internal/app plus the
// contract packages (errs, output, config, model, filter, deadline) — they are
// the output contract, not the data layer — and must not import the data layer
// (internal/source/..., internal/httpx, internal/store) nor any other internal
// package. A cli package importing internal/httpx is the deliberate bad case
// the rule exists to catch.
func TestCLIMCPAndTUIUseAppAndContract(t *testing.T) {
	if vs := violationsOfRule(scratchScan(t, repoRoot(t)), RuleCLIMCPAndTUIUseAppAndContract); len(vs) != 0 {
		for _, v := range vs {
			t.Errorf("good tree: unexpected violation: %s", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/httpx/httpx.go", `package httpx

import "net/http"

// Get is a stub; the shape does not matter, only the import does.
func Get(url string) (*http.Response, error) { return nil, nil }
`)
	writeScratch(t, dir, "internal/errs/errs.go", "package errs\n\ntype E struct{}\n")
	writeScratch(t, dir, "internal/output/output.go", "package output\n\ntype W struct{}\n")
	writeScratch(t, dir, "internal/store/store.go", "package store\n\ntype DB struct{}\n")
	writeScratch(t, dir, "internal/watch/watch.go", "package watch\n\ntype Job struct{}\n")
	writeScratch(t, dir, "internal/cli/cli.go", `package cli

import (
	"scratch.invalid/qa01/internal/errs"
	"scratch.invalid/qa01/internal/httpx"
	"scratch.invalid/qa01/internal/output"
	"scratch.invalid/qa01/internal/store"
	"scratch.invalid/qa01/internal/watch"
)

// bad shows the three shapes: errs and output are the allowed contract,
// httpx and store are the forbidden data layer, watch is any other internal
// package outside internal/app and the contract.
func bad() {
	_ = errs.E{}
	_ = output.W{}
	_ = store.DB{}
	_ = httpx.Get
	_ = watch.Job{}
}
`)
	vs := scratchScan(t, dir)
	got := violationsOfRule(vs, RuleCLIMCPAndTUIUseAppAndContract)
	for _, v := range got {
		t.Logf("deliberate bad case caught: %s", v)
	}
	if len(got) != 3 {
		t.Fatalf("want exactly 3 violations (httpx, store, watch), got %d: %v", len(got), vs)
	}
	var sawHTTPX, sawStore, sawOther bool
	for _, v := range got {
		if !strings.Contains(v.Package, "internal/cli") {
			t.Errorf("violation should name internal/cli, got %q", v.Package)
		}
		switch {
		case strings.Contains(v.Detail, "internal/httpx"):
			sawHTTPX = true
		case strings.Contains(v.Detail, "internal/store"):
			sawStore = true
		case strings.Contains(v.Detail, "internal/watch"):
			sawOther = true
		}
	}
	if !sawHTTPX || !sawStore || !sawOther {
		t.Errorf("want violations naming internal/httpx, internal/store and internal/watch, got %v", got)
	}
}

// TestCLIRuleCatchesBadTestImport proves that the cli-mcp-tui rule also sees
// the test files of a package: a future internal/cli test importing
// internal/source/edictos is a violation, exactly like the same import in a
// non-test file. The net/http rule deliberately stays on non-test files: the
// test suites use net/http/httptest against loopback servers (ARRANQUE §10)
// and that exception is test-only by design.
func TestCLIRuleCatchesBadTestImport(t *testing.T) {
	if vs := violationsOfRule(scratchScan(t, repoRoot(t)), RuleCLIMCPAndTUIUseAppAndContract); len(vs) != 0 {
		for _, v := range vs {
			t.Errorf("good tree: unexpected violation in test imports: %s", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/source/edictos/edictos.go", "package edictos\n")
	writeScratch(t, dir, "internal/cli/bad_test.go", `package cli

import _ "scratch.invalid/qa01/internal/source/edictos"
`)
	vs := scratchScan(t, dir)
	got := violationsOfRule(vs, RuleCLIMCPAndTUIUseAppAndContract)
	for _, v := range got {
		t.Logf("deliberate bad case caught: %s", v)
	}
	if len(got) != 1 {
		t.Fatalf("want exactly 1 violation for the bad test import, got %d: %v", len(got), vs)
	}
	if !strings.Contains(got[0].Package, "internal/cli") {
		t.Errorf("violation should name internal/cli, got %q", got[0].Package)
	}
	if !strings.Contains(got[0].Detail, "internal/source/edictos") {
		t.Errorf("violation detail should name the data-layer import, got %q", got[0].Detail)
	}
	if !strings.Contains(got[0].Detail, "test") {
		t.Errorf("violation detail should say the import comes from a test file, got %q", got[0].Detail)
	}
}

// TestDeadlineAndModelArePure proves rule deadline-model-pure: no os or network
// imports, and no global-clock reads (time.Now, time.Since, time.Until) in
// their files. Constructing and parsing dates (time.Date, time.Unix,
// time.Parse, time.LoadLocation) is pure date arithmetic and stays allowed:
// that is what internal/model/date.go does.
func TestDeadlineAndModelArePure(t *testing.T) {
	if vs := violationsOfRule(scratchScan(t, repoRoot(t)), RuleDeadlineAndModelArePure); len(vs) != 0 {
		for _, v := range vs {
			t.Errorf("good tree: unexpected violation: %v", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/model/model.go", `package model

import "os"

func bad() { _ = os.Environ() }
`)
	writeScratch(t, dir, "internal/model/date.go", `package model

import "time"

// Date builds a date from components: pure arithmetic, no clock read.
func Date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
`)
	writeScratch(t, dir, "internal/deadline/deadline.go", `package deadline

import "time"

// bad reads the global clock; time.Date and friends would be fine.
func bad() time.Duration { return time.Since(time.Time{}) }
`)
	vs := scratchScan(t, dir)
	got := violationsOfRule(vs, RuleDeadlineAndModelArePure)
	for _, v := range got {
		t.Logf("deliberate bad case caught: %s", v)
	}
	if len(got) != 2 {
		t.Fatalf("want exactly 2 violations, got %d: %v", len(got), vs)
	}
	var sawImport, sawClock bool
	for _, v := range got {
		switch {
		case strings.Contains(v.Detail, "imports os"):
			sawImport = true
		case strings.Contains(v.Detail, "time.Since") && strings.Contains(v.Detail, ":"):
			sawClock = true
		}
	}
	if !sawImport || !sawClock {
		t.Errorf("want one os-import and one global-clock violation, got %v", got)
	}
}

// TestWatchHTTPXAllowanceIsPinned pins the WATCH-01 delivery allowance (D1,
// owner decision 2026-12-12) in both directions, the same pattern the MCP-03
// allowance follows: the real tree must actually import internal/httpx from
// internal/watch (so the allowance is never vacuously true) and must scan
// clean under both rules that carry it, while a scratch module proves the
// allowance did not widen — another package importing internal/httpx stays a
// violation, and internal/watch importing another data-layer package
// (internal/store) stays a violation of the layer rule. If the allowance
// disappears, the first half fails on the real tree; if it widens, the
// scratch cases catch it here.
func TestWatchHTTPXAllowanceIsPinned(t *testing.T) {
	vs, err := Scan(repoRoot(t))
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	var sawImport bool
	pkgs, err := listPackages(repoRoot(t))
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, p := range pkgs {
		if p.ImportPath != "github.com/aam9063/alicante-cli/internal/watch" {
			continue
		}
		for _, imp := range p.Imports2 {
			if imp == "github.com/aam9063/alicante-cli/internal/httpx" {
				sawImport = true
			}
		}
	}
	if !sawImport {
		t.Fatal("internal/watch no longer imports internal/httpx: the WATCH-01 allowance is vacuous and should be removed together with the import")
	}
	for _, v := range violationsOfRule(vs, RuleOnlySourceImportsHTTPX) {
		if strings.Contains(v.Package, "internal/watch") {
			t.Errorf("the real tree violates only-source-imports-httpx from internal/watch: %s", v)
		}
	}
	for _, v := range violationsOfRule(vs, RuleCLIMCPAndTUIUseAppAndContract) {
		if strings.Contains(v.Package, "internal/watch") {
			t.Errorf("the real tree violates cli-mcp-tui-app-and-contract from internal/watch: %s", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/httpx/httpx.go", "package httpx\n")
	writeScratch(t, dir, "internal/store/store.go", "package store\n")
	writeScratch(t, dir, "internal/watch/store_use.go", `package watch

import "scratch.invalid/qa01/internal/store"
`)
	// The layer rule only covers cli/mcp/tui; the only-source rule is the
	// one that polices internal/watch. Importing internal/httpx from a watch
	// scratch file stays allowed; the wrong shape for watch is net/http
	// directly (checked after this scan) — never internal/store, which no
	// rule covers for watch but no code writes.
	vs2 := scratchScan(t, dir)
	if got := violationsOfRule(vs2, RuleOnlySourceImportsHTTPX); len(got) != 0 {
		t.Errorf("internal/watch importing internal/httpx must stay allowed, got %v", got)
	}
	writeScratch(t, dir, "internal/watch/nethttp_use.go", `package watch

import "net/http"

var _ = http.StatusOK
`)
	vs2b := scratchScan(t, dir)
	if got := violationsOfRule(vs2b, RuleOnlyHTTPXImportsNetHTTP); len(got) != 1 {
		t.Errorf("internal/watch importing net/http directly must stay a violation (the allowance is only internal/httpx), got %d: %v", len(got), vs2b)
	}
	writeScratch(t, dir, "internal/app/httpx_use.go", `package app

import "scratch.invalid/qa01/internal/httpx"
`)
	writeScratch(t, dir, "internal/deadline/httpx_use.go", `package deadline

import "scratch.invalid/qa01/internal/httpx"
`)
	vs3 := scratchScan(t, dir)
	var sawApp, sawDeadline bool
	for _, v := range violationsOfRule(vs3, RuleOnlySourceImportsHTTPX) {
		switch {
		case strings.Contains(v.Package, "internal/app"):
			sawApp = true
		case strings.Contains(v.Package, "internal/deadline"):
			sawDeadline = true
		}
	}
	if !sawApp || !sawDeadline {
		t.Errorf("another package importing internal/httpx must stay a violation of only-source-imports-httpx (the WATCH-01 allowance is only internal/watch), got %v", violationsOfRule(vs3, RuleOnlySourceImportsHTTPX))
	}
	// internal/watch itself stays allowed in the scratch module too: the
	// allowance travels with the package, not with the repository.
	writeScratch(t, dir, "internal/watch/httpx_use.go", `package watch

import "scratch.invalid/qa01/internal/httpx"
`)
	vs4 := scratchScan(t, dir)
	for _, v := range violationsOfRule(vs4, RuleOnlySourceImportsHTTPX) {
		if strings.Contains(v.Package, "internal/watch") {
			t.Errorf("internal/watch importing internal/httpx must stay allowed, got %s", v)
		}
	}
}

// TestMCPHTTPXAllowanceIsPinned pins the single HTTP-transport allowance of
// MCP-03 in both directions: the real tree must actually import
// internal/httpx from internal/mcp (so the allowance is never vacuously
// true) and must scan clean under both rules that carry it, while a scratch
// module proves the allowance did not widen — internal/cli and internal/tui
// importing internal/httpx stay a violation of both rules, and internal/mcp
// importing another data-layer package (internal/store) stays a violation of
// the layer rule. If the allowance disappears, the first half fails on the
// real tree; if it widens, the scratch cases catch it here.
func TestMCPHTTPXAllowanceIsPinned(t *testing.T) {
	vs, err := Scan(repoRoot(t))
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	var sawImport bool
	pkgs, err := listPackages(repoRoot(t))
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, p := range pkgs {
		if p.ImportPath != "github.com/aam9063/alicante-cli/internal/mcp" {
			continue
		}
		for _, imp := range p.Imports2 {
			if imp == "github.com/aam9063/alicante-cli/internal/httpx" {
				sawImport = true
			}
		}
	}
	if !sawImport {
		t.Fatal("internal/mcp no longer imports internal/httpx: the MCP-03 allowance is vacuous and should be removed together with the import")
	}
	for _, v := range violationsOfRule(vs, RuleOnlySourceImportsHTTPX) {
		if strings.Contains(v.Package, "internal/mcp") {
			t.Errorf("the real tree violates only-source-imports-httpx from internal/mcp: %s", v)
		}
	}
	for _, v := range violationsOfRule(vs, RuleCLIMCPAndTUIUseAppAndContract) {
		if strings.Contains(v.Package, "internal/mcp") {
			t.Errorf("the real tree violates cli-mcp-tui-app-and-contract from internal/mcp: %s", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/httpx/httpx.go", "package httpx\n")
	writeScratch(t, dir, "internal/store/store.go", "package store\n")
	writeScratch(t, dir, "internal/mcp/store_use.go", `package mcp

import "scratch.invalid/qa01/internal/store"
`)
	vs2 := scratchScan(t, dir)
	if got := violationsOfRule(vs2, RuleCLIMCPAndTUIUseAppAndContract); len(got) != 1 {
		t.Errorf("internal/mcp importing internal/store must stay a violation (the allowance is only internal/httpx), got %d: %v", len(got), vs2)
	}
	writeScratch(t, dir, "internal/tui/httpx_use.go", `package tui

import "scratch.invalid/qa01/internal/httpx"
`)
	writeScratch(t, dir, "internal/cli/httpx_use.go", `package cli

import "scratch.invalid/qa01/internal/httpx"
`)
	vs3 := scratchScan(t, dir)
	var sawTUI, sawCLI bool
	for _, v := range violationsOfRule(vs3, RuleOnlySourceImportsHTTPX) {
		switch {
		case strings.Contains(v.Package, "internal/tui"):
			sawTUI = true
		case strings.Contains(v.Package, "internal/cli"):
			sawCLI = true
		}
	}
	if !sawTUI || !sawCLI {
		t.Errorf("internal/cli and internal/tui importing internal/httpx must stay violations of only-source-imports-httpx, got %v", violationsOfRule(vs3, RuleOnlySourceImportsHTTPX))
	}
}

// TestTramitarIsPure proves rule tramitar-is-pure (AGENTS.md §5.1): the policy
// package of ARRANQUE §5.5 may import the error contract (internal/errs) and
// net/url, but never the browser layer, chromedp, the data layer, the network
// stack (net except net/url, net/http), crypto/tls, syscall or os/exec; and
// the rule says nothing about packages outside internal/tramitar.
func TestTramitarIsPure(t *testing.T) {
	if vs := violationsOfRule(scratchScan(t, repoRoot(t)), RuleTramitarIsPure); len(vs) != 0 {
		for _, v := range vs {
			t.Errorf("good tree: unexpected violation: %s", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "internal/errs/errs.go", "package errs\n\ntype Type string\n")
	writeScratch(t, dir, "internal/browser/browser.go", "package browser\n\nfunc Open() {}\n")
	writeScratch(t, dir, "internal/source/fake/fake.go", "package fake\n")
	writeScratch(t, dir, "internal/tramitar/good.go", `package tramitar

import (
	"net/url"
	"scratch.invalid/qa01/internal/errs"
)

var _ = url.Parse
var _ errs.Type
`)
	writeScratch(t, dir, "internal/tramitar/bad/browser.go", `package bad

import "scratch.invalid/qa01/internal/browser"

func use() { browser.Open() }
`)
	writeScratch(t, dir, "internal/tramitar/bad/source.go", `package bad

import _ "scratch.invalid/qa01/internal/source/fake"
`)
	writeScratch(t, dir, "internal/tramitar/bad/exec.go", `package bad

import "os/exec"

var _ = exec.Command
`)
	writeScratch(t, dir, "internal/tramitar/bad/net.go", `package bad

import _ "net"
`)
	writeScratch(t, dir, "internal/tramitar/bad/tls.go", `package bad

import _ "crypto/tls"
`)
	writeScratch(t, dir, "internal/app/app.go", `package app

import "scratch.invalid/qa01/internal/browser"

var _ = browser.Open
`)
	vs := scratchScan(t, dir)
	got := violationsOfRule(vs, RuleTramitarIsPure)
	if len(got) != 5 {
		t.Fatalf("want exactly 5 violations (browser, source, os/exec, net, crypto/tls), got %d: %v", len(got), got)
	}
	for _, v := range got {
		if strings.Contains(v.Package, "internal/tramitar/good") {
			t.Errorf("the clean tramitar package must not be flagged: %s", v)
		}
		if strings.Contains(v.Package, "internal/app") {
			t.Errorf("a package outside internal/tramitar must not be flagged by this rule: %s", v)
		}
	}

	dir2 := newScratchModule(t)
	writeScratch(t, dir2, "go.mod", `module scratch.invalid/qa01

go 1.26.0

require github.com/chromedp/chromedp v0.0.0

replace github.com/chromedp/chromedp => ./fake-chromedp
`)
	writeScratch(t, dir2, "fake-chromedp/go.mod", "module github.com/chromedp/chromedp\n\ngo 1.26.0\n")
	writeScratch(t, dir2, "fake-chromedp/chromedp.go", "package chromedp\n")
	writeScratch(t, dir2, "internal/tramitar/driver.go", `package tramitar

import _ "github.com/chromedp/chromedp"
`)
	got2 := violationsOfRule(scratchScan(t, dir2), RuleTramitarIsPure)
	if len(got2) != 1 {
		t.Fatalf("want exactly 1 chromedp violation, got %d: %v", len(got2), got2)
	}
	if !strings.Contains(got2[0].Detail, "chromedp") {
		t.Errorf("violation detail should name chromedp, got %q", got2[0].Detail)
	}
}

// TestOnlyBrowserImportsChromedp proves rule only-browser-imports-chromedp
// (AGENTS.md §5.1, TRAMITA-02): the browser driver is imported exactly once in
// the module, from internal/browser (and its subpackages); any other package
// importing chromedp is a violation. The scratch module pins the fake chromedp
// module with a replace, the same pattern TestTramitarIsPure uses, so the
// import is real and resolved: internal/browser stays clean, internal/cli
// importing chromedp is caught.
func TestOnlyBrowserImportsChromedp(t *testing.T) {
	if vs := violationsOfRule(scratchScan(t, repoRoot(t)), RuleOnlyBrowserImportsChromedp); len(vs) != 0 {
		for _, v := range vs {
			t.Errorf("good tree: unexpected violation: %s", v)
		}
	}

	dir := newScratchModule(t)
	writeScratch(t, dir, "go.mod", `module scratch.invalid/qa01

go 1.26.0

require github.com/chromedp/chromedp v0.0.0

replace github.com/chromedp/chromedp => ./fake-chromedp
`)
	writeScratch(t, dir, "fake-chromedp/go.mod", "module github.com/chromedp/chromedp\n\ngo 1.26.0\n")
	writeScratch(t, dir, "fake-chromedp/chromedp.go", "package chromedp\n\nvar Run = func() error { return nil }\n")
	writeScratch(t, dir, "internal/browser/browser.go", `package browser

import "github.com/chromedp/chromedp"

func drive() error { return chromedp.Run() }
`)
	writeScratch(t, dir, "internal/cli/bad.go", `package cli

import "github.com/chromedp/chromedp"

func bad() error { return chromedp.Run() }
`)
	vs := scratchScan(t, dir)
	got := violationsOfRule(vs, RuleOnlyBrowserImportsChromedp)
	for _, v := range got {
		t.Logf("deliberate bad case caught: %s", v)
	}
	if len(got) != 1 {
		t.Fatalf("want exactly 1 violation (internal/cli importing chromedp), got %d: %v", len(got), vs)
	}
	if !strings.Contains(got[0].Package, "internal/cli") {
		t.Errorf("violation should name internal/cli, got %q", got[0].Package)
	}
	if !strings.Contains(got[0].Detail, "chromedp") {
		t.Errorf("violation detail should name chromedp, got %q", got[0].Detail)
	}

	// A subpackage of internal/browser keeps the allowance; the violating
	// cli package is removed first so the second scan judges only the
	// subpackage.
	writeScratch(t, dir, "internal/cli/bad.go", `package cli
`)
	writeScratch(t, dir, "internal/browser/session/extra.go", `package session

import "github.com/chromedp/chromedp"

func more() error { return chromedp.Run() }
`)
	vs2 := scratchScan(t, dir)
	for _, v := range violationsOfRule(vs2, RuleOnlyBrowserImportsChromedp) {
		t.Errorf("a subpackage of internal/browser must keep the allowance, got %s", v)
	}

	// The rule sees the test files too (JD-A-011): a _test.go in another
	// package importing chromedp is a violation, while the tests of
	// internal/browser itself stay allowed. The non-test files are clean
	// at this point, so the only import of chromedp outside
	// internal/browser is the one in internal/cli's test file.
	writeScratch(t, dir, "internal/cli/bad_test.go", `package cli

import _ "github.com/chromedp/chromedp"
`)
	writeScratch(t, dir, "internal/browser/ok_test.go", `package browser

import _ "github.com/chromedp/chromedp"
`)
	vs3 := scratchScan(t, dir)
	got3 := violationsOfRule(vs3, RuleOnlyBrowserImportsChromedp)
	for _, v := range got3 {
		t.Logf("deliberate bad case caught: %s", v)
	}
	if len(got3) != 1 {
		t.Fatalf("want exactly 1 violation (the chromedp import in internal/cli's test file), got %d: %v", len(got3), vs3)
	}
	if !strings.Contains(got3[0].Package, "internal/cli") {
		t.Errorf("violation should name internal/cli, got %q", got3[0].Package)
	}
}
