package cli

import (
	"io"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
)

// stdinMarker is a reader that identifies itself, so the test can prove the
// hook got exactly the reader the body built.
type stdinMarker struct{ n int }

func (m *stdinMarker) Read([]byte) (int, error) { return 0, io.EOF }

// This file holds the checks of the `mcp` row body (MCP-01): the flag of
// the tramitar tools is refused with the task named, and the body hands the
// process stdio to the hook the composition root installs. The server
// itself — initialize, tools/list, tools/call over stdio — is proven at the
// binary level against the real composition root (internal/mcp proves it in
// process over pipes).

// TestMCPBodyIsImplemented: the row stopped being a stub, it carries its
// flag and its body, and it still belongs to the index group.
func TestMCPBodyIsImplemented(t *testing.T) {
	mcp := findByInvocation(New("0.1.0"), "mcp")
	if mcp == nil {
		t.Fatal("the mcp command is not registered")
	}
	if mcp.Annotations[annotationNotImplemented] == "true" {
		t.Fatal("the mcp command still answers the not-implemented stub")
	}
	if mcp.RunE == nil {
		t.Fatal("the mcp command has no body")
	}
	if mcp.Flags().Lookup("allow-tramitar") == nil {
		t.Fatal("the mcp command has no --allow-tramitar flag")
	}
}

// The tramitar flag of MCP-04: without it the hook gets AllowTramitar false
// and the server stays read-only; with it the flag crosses to the registry
// (TestMCPWiresAllowTramitarToTheHook). That no mutating tool exists
// without the flag and that with it only the tramitar tools appear — never
// the cita writes (D-05) — is the registry's own contract, proven in
// internal/mcp (registry_test.go): internal/cli cannot name the tools
// (AGENTS.md §5.1). That `--http --allow-tramitar` without a token answers
// usage 2 is TestMCPHTTPAllowTramitarRequiresToken below.
// TestMCPWithoutTheHookAnswersInternal: the hook is installed by the
// composition root; a binary without it answers an internal failure
// (§6.3, exit 1) instead of panicking.
func TestMCPWithoutTheHookAnswersInternal(t *testing.T) {
	prev := RunMCP
	RunMCP = nil
	t.Cleanup(func() { RunMCP = prev })
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Main("0.1.0", []string{"mcp"}, stdout, stderr)
	if code != errs.ExitCode(errs.TypeInternal) {
		t.Errorf("exit code = %d, want 1", code)
	}
	if strings.Contains(stderr.String(), "panic") {
		t.Errorf("the body panicked instead of answering: %q", stderr.String())
	}
	if stdout.String() != "" {
		t.Errorf("the failure wrote to the protocol channel: %q", stdout.String())
	}
}

// TestMCPHandsTheProcessStdioToTheHook: the body passes the version, the
// command index the search tool matches over, the transport options of the
// flags, the protocol input and the two streams to the hook, and its error
// becomes the run's exit path. Without --http the options are the zero
// MCPOptions: the stdio transport is the default and nothing changed (S7).
func TestMCPHandsTheProcessStdioToTheHook(t *testing.T) {
	marker := &stdinMarker{1}
	prevStdin := mcpStdinReader
	mcpStdinReader = func() io.Reader { return marker }
	t.Cleanup(func() { mcpStdinReader = prevStdin })

	var gotVersion string
	var gotCommands []app.SearchCommand
	var gotOptions MCPOptions
	var gotStdin io.Reader
	var gotStdout, gotStderr io.Writer
	hookErr := errs.New(errs.TypeInternal, "fallo del servidor")
	prev := RunMCP
	RunMCP = func(version string, commands []app.SearchCommand, opts MCPOptions, stdin io.Reader, stdout, stderr io.Writer) error {
		gotVersion, gotCommands, gotOptions, gotStdin, gotStdout, gotStderr = version, commands, opts, stdin, stdout, stderr
		return hookErr
	}
	t.Cleanup(func() { RunMCP = prev })

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Main("0.1.0", []string{"mcp"}, stdout, stderr)
	if code != errs.ExitCode(errs.TypeInternal) {
		t.Errorf("exit code = %d, want 1", code)
	}
	if gotVersion != "0.1.0" {
		t.Errorf("the hook got version %q, want 0.1.0", gotVersion)
	}
	if len(gotCommands) == 0 {
		t.Error("the hook got an empty command index: the search tool would match no command")
	}
	if gotOptions != (MCPOptions{}) {
		t.Errorf("the hook got %+v, want the zero MCPOptions: stdio is the default transport (S7)", gotOptions)
	}
	if gotStdin != io.Reader(marker) {
		t.Error("the hook did not get the protocol input reader")
	}
	if gotStdout != io.Writer(stdout) || gotStderr != io.Writer(stderr) {
		t.Error("the hook did not get the command's own streams")
	}
}

// TestMCPHandsTheHTTPOptionsToTheHook: with --http the transport choice and
// its address cross the hook in the cli-owned shape, and the token value
// never appears in any output of the command (S5).
func TestMCPHandsTheHTTPOptionsToTheHook(t *testing.T) {
	prevStdin := mcpStdinReader
	mcpStdinReader = func() io.Reader { return strings.NewReader("") }
	t.Cleanup(func() { mcpStdinReader = prevStdin })
	var gotOptions MCPOptions
	prev := RunMCP
	RunMCP = func(_ string, _ []app.SearchCommand, opts MCPOptions, _ io.Reader, _, _ io.Writer) error {
		gotOptions = opts
		return nil
	}
	t.Cleanup(func() { RunMCP = prev })

	const token = "mcp-cli-test-token"
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Main("0.1.0", []string{"mcp", "--http", "--http-addr", "0.0.0.0:9000", "--token", token}, stdout, stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if gotOptions != (MCPOptions{HTTP: true, HTTPAddr: "0.0.0.0:9000", Token: token}) {
		t.Errorf("the hook got %+v", gotOptions)
	}
	if strings.Contains(stdout.String(), token) || strings.Contains(stderr.String(), token) {
		t.Errorf("the token value leaked to the command output: %q / %q", stdout.String(), stderr.String())
	}
}

// TestMCPWiresAllowTramitarToTheHook: with MCP-04 the flag stops being
// refused and crosses to the composition root in the cli-owned options
// (D-16): with the flag the hook gets AllowTramitar true, without it false,
// and the command exits 0 either way.
func TestMCPWiresAllowTramitarToTheHook(t *testing.T) {
	prevStdin := mcpStdinReader
	mcpStdinReader = func() io.Reader { return strings.NewReader("") }
	t.Cleanup(func() { mcpStdinReader = prevStdin })
	var gotOptions MCPOptions
	prev := RunMCP
	RunMCP = func(_ string, _ []app.SearchCommand, opts MCPOptions, _ io.Reader, _, _ io.Writer) error {
		gotOptions = opts
		return nil
	}
	t.Cleanup(func() { RunMCP = prev })

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Main("0.1.0", []string{"mcp", "--allow-tramitar"}, stdout, stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0; stderr: %q", code, stderr.String())
	}
	if !gotOptions.AllowTramitar {
		t.Errorf("the hook got AllowTramitar = false with --allow-tramitar")
	}

	gotOptions = MCPOptions{}
	stdout.Reset()
	stderr.Reset()
	code = Main("0.1.0", []string{"mcp"}, stdout, stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0; stderr: %q", code, stderr.String())
	}
	if gotOptions.AllowTramitar {
		t.Errorf("the hook got AllowTramitar = true without the flag")
	}
}

// TestMCPHTTPAllowTramitarRequiresToken: with --http, --allow-tramitar
// demands a token (ARRANQUE §9/S3): without --token and without
// ALICANTE_MCP_TOKEN the command answers a usage error (exit 2 of §6.3)
// without starting the server, in Spanish, and the token never appears in
// any output; with a token the hook gets both values.
func TestMCPHTTPAllowTramitarRequiresToken(t *testing.T) {
	prevStdin := mcpStdinReader
	mcpStdinReader = func() io.Reader { return strings.NewReader("") }
	t.Cleanup(func() { mcpStdinReader = prevStdin })
	var gotOptions MCPOptions
	prev := RunMCP
	RunMCP = func(_ string, _ []app.SearchCommand, opts MCPOptions, _ io.Reader, _, _ io.Writer) error {
		gotOptions = opts
		return nil
	}
	t.Cleanup(func() { RunMCP = prev })

	// Without any token: usage 2, and the message is Spanish that names the
	// token, never an English refusal nor a server start.
	t.Setenv("ALICANTE_MCP_TOKEN", "")
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Main("0.1.0", []string{"mcp", "--http", "--allow-tramitar"}, stdout, stderr)
	if code != errs.ExitCode(errs.TypeUsage) {
		t.Errorf("exit code = %d, want 2; stderr: %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "token") {
		t.Errorf("the refusal does not name the token; stderr: %q", stderr.String())
	}
	if stdout.String() != "" {
		t.Errorf("the refusal wrote to the protocol channel: %q", stdout.String())
	}

	// With --token: the hook gets the flag and the token, and the token
	// value never leaks to any output.
	const token = "mcp-tramitar-http-token"
	stdout.Reset()
	stderr.Reset()
	code = Main("0.1.0", []string{"mcp", "--http", "--allow-tramitar", "--token", token}, stdout, stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0; stderr: %q", code, stderr.String())
	}
	if !gotOptions.AllowTramitar || gotOptions.Token != token {
		t.Errorf("the hook got %+v, want AllowTramitar with the token", gotOptions)
	}
	if strings.Contains(stdout.String(), token) || strings.Contains(stderr.String(), token) {
		t.Errorf("the token value leaked to the command output: %q / %q", stdout.String(), stderr.String())
	}
}

// TestMCPHTTPFlagsWithoutHTTPAreAUsageError: --http-addr and --token belong
// to the HTTP transport; in stdio they are surface with no effect, which is
// a usage error (exit code 2 of §6.3), not a silent ignore (S7).
func TestMCPHTTPFlagsWithoutHTTPAreAUsageError(t *testing.T) {
	prev := RunMCP
	RunMCP = func(_ string, _ []app.SearchCommand, _ MCPOptions, _ io.Reader, _, _ io.Writer) error {
		return nil
	}
	t.Cleanup(func() { RunMCP = prev })
	for _, args := range [][]string{
		{"mcp", "--http-addr", "127.0.0.1:7861"},
		{"mcp", "--token", "whatever"},
		{"mcp", "--http-addr", "127.0.0.1:7861", "--token", "whatever"},
	} {
		stdout := &strings.Builder{}
		stderr := &strings.Builder{}
		code := Main("0.1.0", args, stdout, stderr)
		if code != errs.ExitCode(errs.TypeUsage) {
			t.Errorf("%v: exit code = %d, want 2", args, code)
		}
		if !strings.Contains(stderr.String(), "--http") {
			t.Errorf("%v: the refusal does not name --http; stderr: %q", args, stderr.String())
		}
		if stdout.String() != "" {
			t.Errorf("%v: the failure wrote to the protocol channel: %q", args, stdout.String())
		}
	}
}

// TestMCPRefusesAllowTramitarAlsoWithHTTP — replaced by MCP-04: the flag
// stopped being refused on both transports; with --http it demands a token
// (TestMCPHTTPAllowTramitarRequiresToken) and without --http it crosses to
// the registry (TestMCPWiresAllowTramitarToTheHook).
// TestMCPTokenFallsBackToTheEnvironment: with --http and no --token, the
// token comes from ALICANTE_MCP_TOKEN (S5: the person provides it, the
// binary never invents one), crosses the hook and never appears in any
// output.
func TestMCPTokenFallsBackToTheEnvironment(t *testing.T) {
	prevStdin := mcpStdinReader
	mcpStdinReader = func() io.Reader { return strings.NewReader("") }
	t.Cleanup(func() { mcpStdinReader = prevStdin })
	var gotOptions MCPOptions
	prev := RunMCP
	RunMCP = func(_ string, _ []app.SearchCommand, opts MCPOptions, _ io.Reader, _, _ io.Writer) error {
		gotOptions = opts
		return nil
	}
	t.Cleanup(func() { RunMCP = prev })

	const token = "mcp-env-test-token"
	t.Setenv("ALICANTE_MCP_TOKEN", token)
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Main("0.1.0", []string{"mcp", "--http"}, stdout, stderr)
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if gotOptions.Token != token {
		t.Errorf("the hook got token %q, want the environment value", gotOptions.Token)
	}
	if strings.Contains(stdout.String(), token) || strings.Contains(stderr.String(), token) {
		t.Errorf("the token value leaked to the command output: %q / %q", stdout.String(), stderr.String())
	}
}
