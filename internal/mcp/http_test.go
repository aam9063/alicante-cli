package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file proves the security core of the HTTP transport (MCP-03): the
// address validation fails closed before any socket exists (S4), the token
// comparison runs in constant time and the token value never appears in any
// output (S5), and the same server the stdio transport serves answers
// initialize and tools/list over real HTTP with the SDK client (S3). The
// tests dial only 127.0.0.1 (ARRANQUE §10: no network beyond loopback).

// testToken is the token the HTTP tests configure and present. It is a
// test-only value and never leaves the process.
const testToken = "mcp-test-token-0a1b2c"

// bearerRoundTripper injects the Authorization header the transport client
// cannot set directly: the SDK client takes its bearer token from OAuth, and
// the transport under test checks exactly the header a real client sends.
type bearerRoundTripper struct {
	token string
	base  http.RoundTripper
}

func (rt *bearerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if rt.token != "" {
		req = req.Clone(req.Context())
		req.Header.Set("Authorization", "Bearer "+rt.token)
	}
	return rt.base.RoundTrip(req)
}

// httpClient returns an HTTP client that presents the token as the header
// the transport checks.
func httpClient(token string) *http.Client {
	return &http.Client{Transport: &bearerRoundTripper{token: token, base: http.DefaultTransport}}
}

// TestHTTPOptionsValidate is the table of S4: loopback accepts no token and
// accepts one; anything that can be reached from outside — 0.0.0.0, an empty
// host (":port" binds every interface), a LAN address — refuses without a
// token with the usage type (exit code 2 of §6.3) and accepts with one; a
// malformed address is a usage error too. The validation decides before any
// socket exists, so there is no warning-and-continue path.
func TestHTTPOptionsValidate(t *testing.T) {
	cases := []struct {
		name    string
		addr    string
		token   string
		wantErr bool
	}{
		{"empty address defaults to loopback", "", "", false},
		{"loopback without token", "127.0.0.1:7861", "", false},
		{"another 127/8 address without token", "127.9.9.9:7861", "", false},
		{"ipv6 loopback without token", "[::1]:7861", "", false},
		{"localhost without token", "localhost:7861", "", false},
		{"loopback with token", "127.0.0.1:7861", testToken, false},
		{"any-interface without token", "0.0.0.0:7861", "", true},
		{"empty host binds every interface", ":7861", "", true},
		{"ipv6 any-interface without token", "[::]:7861", "", true},
		{"lan address without token", "192.168.1.10:7861", "", true},
		{"hostname without token", "mcp.example.com:7861", "", true},
		{"any-interface with token", "0.0.0.0:7861", testToken, false},
		{"lan address with token", "192.168.1.10:7861", testToken, false},
		{"hostname with token", "mcp.example.com:7861", testToken, false},
		{"missing port", "127.0.0.1", "", true},
		{"missing port outside loopback", "192.168.1.10", testToken, true},
		{"empty port", "127.0.0.1:", "", true},
		{"garbage address", "no address at all", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := (HTTPOptions{Addr: c.addr, Token: c.token}).validate()
			if c.wantErr != (err != nil) {
				t.Fatalf("validate(%q, token=%q) = %v, wantErr = %v", c.addr, c.token, err, c.wantErr)
			}
			if err == nil {
				return
			}
			// A validation refusal is a usage error (exit code 2 of §6.3)
			// and the message never echoes the token value (S5).
			var e *errs.Error
			if !errors.As(err, &e) || e.Type != errs.TypeUsage {
				t.Fatalf("the refusal is not a usage error: %v", err)
			}
			if errs.ExitCode(e.Type) != 2 {
				t.Errorf("exit code = %d, want 2", errs.ExitCode(e.Type))
			}
			if strings.Contains(err.Error(), testToken) {
				t.Errorf("the refusal leaked the token value: %v", err)
			}
		})
	}
}

// freePort returns a port that is free now, so a refused server can be
// proven to have left it free.
func freePort(t *testing.T) int {
	t.Helper()
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("picking a port: %v", err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()
	return port
}

// TestRunHTTPRefusesNonLoopbackWithoutTokenWithoutASocket proves the fail
// closed rule (S4) end to end: the usage error comes back before anything is
// served, and the address was never opened — the same bind still succeeds.
func TestRunHTTPRefusesNonLoopbackWithoutTokenWithoutASocket(t *testing.T) {
	port := freePort(t)
	bound, err := RunHTTP(context.Background(), &Registry{}, "test", HTTPOptions{
		Addr: net.JoinHostPort("0.0.0.0", itoa(port)),
	})
	if err == nil {
		t.Fatal("RunHTTP on 0.0.0.0 without a token must answer an error")
	}
	if bound != nil {
		t.Errorf("the refusal returned a bound address %v, want nil", bound)
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("the refusal is not a usage error: %v", err)
	}
	if errs.ExitCode(e.Type) != 2 {
		t.Errorf("exit code = %d, want 2", errs.ExitCode(e.Type))
	}
	if strings.Contains(err.Error(), testToken) {
		t.Errorf("the refusal leaked the token value: %v", err)
	}
	// The socket must not have been opened. The probe listens on the loopback
	// address of the same port, not on 0.0.0.0: a wildcard listener would also
	// hold the loopback address, so this still fails if the refused server bound
	// it, and it does not ask Windows for a public-network listener — a test
	// binary has no business triggering a firewall prompt.
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", itoa(port)))
	if err != nil {
		t.Fatalf("the refused server left a socket open on port %d: %v", port, err)
	}
	_ = ln.Close()
}

// TestRunHTTPRefusesAMalformedAddressWithoutASocket checks the host:port
// shape refusal (S4) before any socket exists.
func TestRunHTTPRefusesAMalformedAddressWithoutASocket(t *testing.T) {
	bound, err := RunHTTP(context.Background(), &Registry{}, "test", HTTPOptions{Addr: "no address at all"})
	if err == nil {
		t.Fatal("RunHTTP with a malformed address must answer an error")
	}
	if bound != nil {
		t.Errorf("the refusal returned a bound address %v, want nil", bound)
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeUsage {
		t.Fatalf("the refusal is not a usage error: %v", err)
	}
}

// serverOverHTTP runs RunHTTP in its own goroutine on loopback with a free
// port and the test token, waits until the socket accepts connections, and
// returns the endpoint URL the client connects to. The context is cancelled
// at cleanup, which shuts the server down gracefully.
func serverOverHTTP(t *testing.T, diag *strings.Builder, token string) string {
	t.Helper()
	return serverOverHTTPRegistry(t, diag, token, registryForFixtures(t))
}

// serverOverHTTPRegistry is serverOverHTTP for a registry the test built
// (the tramitar tests of the stateless retry serve their own fixture).
func serverOverHTTPRegistry(t *testing.T, diag *strings.Builder, token string, r *Registry) string {
	t.Helper()
	addr := net.JoinHostPort("127.0.0.1", itoa(freePort(t)))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, err := RunHTTP(ctx, r, "test", HTTPOptions{
			Addr:  addr,
			Token: token,
			Diag:  diag,
		}); err != nil {
			t.Errorf("the HTTP server stopped: %v", err)
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the HTTP server did not start listening on %s", addr)
		}
		time.Sleep(50 * time.Millisecond)
	}
	return "http://" + addr + "/mcp"
}

// httpSession connects a real SDK client to a running endpoint and returns
// the session; the test must close it.
func httpSession(t *testing.T, endpoint, token string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	client := mcp.NewClient(&mcp.Implementation{Name: "probe", Version: "0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   endpoint,
		HTTPClient: httpClient(token),
		// Stateless JSON mode (S8 of the transport): there is no GET stream
		// to hold open, so the client must not open one.
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("initialize over HTTP: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// TestRunHTTPServesTheSameRegistryOverHTTP connects a real SDK client over
// streamable HTTP with the bearer token (S3): initialize happens inside
// Connect, and tools/list answers the registry the stdio server serves, with
// every tool declaring its annotation (readOnlyHint on the read tools,
// destructiveHint on the mutating ones).
func TestRunHTTPServesTheSameRegistryOverHTTP(t *testing.T) {
	diag := &strings.Builder{}
	endpoint := serverOverHTTP(t, diag, testToken)
	session := httpSession(t, endpoint, testToken)
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list over HTTP: %v", err)
	}
	if len(res.Tools) == 0 {
		t.Fatal("tools/list over HTTP returned no tools")
	}
	for _, tool := range res.Tools {
		if tool.Annotations == nil {
			t.Errorf("tool %s over HTTP carries no annotations", tool.Name)
			continue
		}
		if plainMutatingTools[tool.Name] {
			if tool.Annotations.ReadOnlyHint {
				t.Errorf("mutating tool %s over HTTP declares readOnlyHint: true", tool.Name)
			}
			if tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint {
				t.Errorf("mutating tool %s over HTTP does not declare destructiveHint: true", tool.Name)
			}
			continue
		}
		if !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %s over HTTP does not declare readOnlyHint: true", tool.Name)
		}
	}
}

// TestRunHTTPAnswers401WithoutTokenAndWithAWrongToken drives the real
// listener with a plain HTTP client (S5): a request with no Authorization
// and one with a wrong token both answer 401 with the same fixed body, the
// response never reveals whether the token existed, and no protocol traffic
// happens over the endpoint.
func TestRunHTTPAnswers401WithoutTokenAndWithAWrongToken(t *testing.T) {
	diag := &strings.Builder{}
	endpoint := serverOverHTTP(t, diag, testToken)
	initBody, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]string{"name": "probe", "version": "0"},
		},
	})
	if err != nil {
		t.Fatalf("building the initialize request: %v", err)
	}
	for _, c := range []struct {
		name  string
		token string
	}{
		{"no authorization header", ""},
		{"wrong token", "not-the-token"},
		{"a prefix of the real token", testToken[:len(testToken)-1]},
		{"bearer with no value", " "},
	} {
		t.Run(c.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(string(initBody)))
			if err != nil {
				t.Fatalf("building the request: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")
			if c.token != "" {
				req.Header.Set("Authorization", "Bearer "+c.token)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("the request: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", resp.StatusCode)
			}
			if challenge := resp.Header.Get("WWW-Authenticate"); challenge != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want Bearer", challenge)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("reading the body: %v", err)
			}
			// The body is fixed for every rejection: it names the header to
			// send and nothing else — never whether a token existed, and
			// never any part of the configured token.
			if got := strings.TrimSpace(string(body)); got != "autenticación ausente o inválida: envía el encabezado Authorization: Bearer <token>" {
				t.Errorf("the 401 body is not the fixed one: %q", got)
			}
			if strings.Contains(string(body), testToken) {
				t.Errorf("the 401 body leaked the token value: %q", body)
			}
		})
	}
	// A GET without a token is refused the same way: the endpoint serves
	// nothing unauthenticated.
	resp, err := http.Get(endpoint)
	if err != nil {
		t.Fatalf("the GET request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("GET status = %d, want 401", resp.StatusCode)
	}
}

// TestRunHTTPNeverWritesTheTokenToAnyOutput proves the no-log rule (S5):
// after rejected traffic and a successful exchange, the diagnostic writer
// carries the announcement and nothing that contains the token value or its
// digest.
func TestRunHTTPNeverWritesTheTokenToAnyOutput(t *testing.T) {
	diag := &strings.Builder{}
	endpoint := serverOverHTTP(t, diag, testToken)
	resp, err := http.Get(endpoint)
	if err != nil {
		t.Fatalf("the rejected request: %v", err)
	}
	_ = resp.Body.Close()
	session := httpSession(t, endpoint, testToken)
	if _, err := session.ListTools(context.Background(), nil); err != nil {
		t.Fatalf("tools/list over HTTP: %v", err)
	}
	out := diag.String()
	if !strings.Contains(out, "escuchando en http://") {
		t.Errorf("the announcement is missing from the diagnostics: %q", out)
	}
	if strings.Contains(out, testToken) {
		t.Errorf("the token value leaked to the diagnostics: %q", out)
	}
	if strings.Contains(out, digestOf(testToken)) {
		t.Errorf("the token digest leaked to the diagnostics: %q", out)
	}
}

// TestTokenCheckPinsTheConstantTimeComparison pins the enforcement of the
// constant-time rule (S5): the comparison runs over SHA-256 digests through
// crypto/subtle, and the check rejects every wrong value — including a
// prefix of the real token and the empty value — while accepting exactly the
// configured one. Timing itself cannot be asserted in a test; the source pin
// makes the crypto/subtle use a fact the suite would catch if it
// disappeared, and the import pin keeps net/http out of internal/mcp.
func TestTokenCheckPinsTheConstantTimeComparison(t *testing.T) {
	check := tokenCheck(testToken)
	if !check(testToken) {
		t.Error("the exact token must be accepted")
	}
	for _, wrong := range []string{"", "not-the-token", testToken[:len(testToken)-1], testToken + "x", " " + testToken, testToken + " "} {
		if check(wrong) {
			t.Errorf("the presented value %q must be rejected", wrong)
		}
	}
	src, err := os.ReadFile(filepath.Join("http.go"))
	if err != nil {
		t.Fatalf("reading http.go: %v", err)
	}
	if !strings.Contains(string(src), "crypto/subtle") || !strings.Contains(string(src), "subtle.ConstantTimeCompare") {
		t.Error("the token comparison must run through crypto/subtle (S5); http.go no longer names it")
	}
	if strings.Contains(string(src), `"net/http"`) {
		t.Error("internal/mcp must not import net/http: the plumbing lives in internal/httpx (AGENTS.md §5.1)")
	}
}

// TestHTTPAndStdioServeTheSameRegistry proves S3 over the public behavior:
// the same registry answers tools/list with the same tool set on both
// transports.
func TestHTTPAndStdioServeTheSameRegistry(t *testing.T) {
	diag := &strings.Builder{}
	endpoint := serverOverHTTP(t, diag, testToken)
	overHTTP, err := httpSession(t, endpoint, testToken).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list over HTTP: %v", err)
	}
	overStdio := serverOverPipes(t, testAppForFixtures(t))
	stdioList, err := overStdio.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list over stdio: %v", err)
	}
	if len(overHTTP.Tools) != len(stdioList.Tools) {
		t.Errorf("the transports serve %d and %d tools, want the same registry", len(overHTTP.Tools), len(stdioList.Tools))
	}
	httpNames := make(map[string]bool, len(overHTTP.Tools))
	for _, tool := range overHTTP.Tools {
		httpNames[tool.Name] = true
	}
	for _, tool := range stdioList.Tools {
		if !httpNames[tool.Name] {
			t.Errorf("tool %s is served over stdio but not over HTTP", tool.Name)
		}
	}
}

// itoa formats the port numbers the socket tests need without strconv.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// digestOf returns the lowercase hex SHA-256 of s, the value the
// announcement test looks for to prove the token leaves no trace in any
// encoding of itself.
func digestOf(s string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))
}

// registryForFixtures builds a registry whose edictos and oposiciones
// sources point at loopback captures, the app the HTTP tests serve.
func registryForFixtures(t *testing.T) *Registry {
	t.Helper()
	r, err := NewRegistry(testAppForFixtures(t))
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	return r
}
