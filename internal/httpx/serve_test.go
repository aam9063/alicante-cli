package httpx

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// This file proves the listening plumbing of the MCP HTTP transport
// (MCP-03): the bearer guard answers 401 with the same fixed body for a
// missing and a wrong token and reveals nothing about whether the token
// existed, and ListenAndServe bounds the server, announces only to the
// diagnostic writer and shuts down when the context is cancelled. The
// security decisions — which address may listen, the constant-time token
// comparison — live in internal/mcp; here the check is a plain function.

// fixedBody is the one body every rejection answers with: it names the
// header to send and reveals nothing else.
const fixedBody = "autenticación ausente o inválida: envía el encabezado Authorization: Bearer <token>"

// alwaysFalse is a check that rejects every request, the shape of a wrong
// or missing token.
func alwaysFalse(string) bool { return false }

// catchPresented returns a check that records the presented value the guard
// cut out of the Authorization header and accepts it.
func catchPresented(got *string) func(string) bool {
	return func(presented string) bool {
		*got = presented
		return true
	}
}

// TestBearerGuardAnswers401WithAFixedBody checks the guard over httptest:
// without the header, with a malformed one and with a rejected value the
// answer is the same 401 body, with the Bearer challenge and no echo of the
// presented value; an accepted request reaches the wrapped handler.
func TestBearerGuardAnswers401WithAFixedBody(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "protocolo")
	})
	const presented = "valor-presentado-de-prueba"
	for _, c := range []struct {
		name      string
		authz     string
		check     func(string) bool
		wantBody  string
		wantVeto  bool
		wantValue string
	}{
		{"no header", "", nil, fixedBody, true, ""},
		{"malformed header", "Basic dXNlcjpwYXNz", alwaysFalse, fixedBody, true, ""},
		{"bearer rejected", "Bearer " + presented, alwaysFalse, fixedBody, true, ""},
		{"nil check", "Bearer " + presented, nil, fixedBody, true, ""},
		{"bearer accepted", "Bearer " + presented, catchPresented(nil), "protocolo", false, presented},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got string
			check := c.check
			if !c.wantVeto {
				check = catchPresented(&got)
			}
			srv := httptest.NewServer(BearerGuard(next, check))
			t.Cleanup(srv.Close)
			req, err := http.NewRequest(http.MethodPost, srv.URL+"/mcp", nil)
			if err != nil {
				t.Fatalf("building the request: %v", err)
			}
			if c.authz != "" {
				req.Header.Set("Authorization", c.authz)
			}
			resp, err := srv.Client().Do(req)
			if err != nil {
				t.Fatalf("the request: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("reading the body: %v", err)
			}
			if got := strings.TrimSpace(string(body)); got != c.wantBody {
				t.Errorf("body = %q, want %q", got, c.wantBody)
			}
			if !c.wantVeto {
				if resp.StatusCode != http.StatusOK {
					t.Errorf("status = %d, want 200", resp.StatusCode)
				}
				if got != c.wantValue {
					t.Errorf("the check got the presented value %q, want %q", got, c.wantValue)
				}
				return
			}
			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", resp.StatusCode)
			}
			if challenge := resp.Header.Get("WWW-Authenticate"); challenge != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want Bearer", challenge)
			}
			// The rejection reveals nothing: the same fixed body for a
			// missing and a rejected token, and no echo of the presented
			// value.
			if strings.Contains(string(body), presented) {
				t.Errorf("the 401 body echoed the presented value: %q", body)
			}
		})
	}
}

// TestBearerGuardCutsTheBearerPrefix proves the guard hands the check the
// value after `Bearer `, not the raw header, and that a value without the
// prefix reaches the check as an empty string.
func TestBearerGuardCutsTheBearerPrefix(t *testing.T) {
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	for _, c := range []struct {
		authz string
		want  string
	}{
		{"Bearer abc", "abc"},
		{"bearer abc", ""}, // the scheme is case-sensitive: not Bearer, presents nothing
		{"abc", ""},
		{"Bearer ", ""},
		{"Bearer  abc", " abc"},
	} {
		t.Run(c.authz, func(t *testing.T) {
			var got string
			srv := httptest.NewServer(BearerGuard(next, catchPresented(&got)))
			t.Cleanup(srv.Close)
			req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
			if err != nil {
				t.Fatalf("building the request: %v", err)
			}
			req.Header.Set("Authorization", c.authz)
			resp, err := srv.Client().Do(req)
			if err != nil {
				t.Fatalf("the request: %v", err)
			}
			_ = resp.Body.Close()
			if got != c.want {
				t.Errorf("Authorization %q reached the check as %q, want %q", c.authz, got, c.want)
			}
		})
	}
}

// TestListenAndServeServesAndShutsDown runs the real listener on a loopback
// port: it serves requests, announces exactly one line to the diagnostic
// writer, and stops serving when the context is cancelled, returning a nil
// error and leaving the port free again.
func TestListenAndServeServesAndShutsDown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	served := make(chan string, 1)
	next := http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
		served <- req.URL.Path
	})
	diag := &strings.Builder{}
	addr := net.JoinHostPort("127.0.0.1", itoa(freePort(t)))
	done := make(chan error, 1)
	go func() {
		_, err := ListenAndServe(ctx, addr, next, diag, true)
		done <- err
	}()
	waitListening(t, addr)
	resp, err := http.Get("http://" + addr + "/mcp")
	if err != nil {
		t.Fatalf("the request: %v", err)
	}
	_ = resp.Body.Close()
	select {
	case path := <-served:
		if path != "/mcp" {
			t.Errorf("the handler saw %q, want /mcp", path)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the handler was never called")
	}
	// The announcement carries the endpoint and the requirement label, and
	// nothing else: one line, on the diagnostic writer only.
	out := diag.String()
	if !strings.Contains(out, "escuchando en http://"+addr+"/mcp") {
		t.Errorf("the announcement is missing the endpoint: %q", out)
	}
	if !strings.Contains(out, "token obligatorio") {
		t.Errorf("the announcement is missing the requirement label: %q", out)
	}
	if strings.Count(out, "\n") != 1 {
		t.Errorf("the announcement must be exactly one line, got %q", out)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("the shutdown returned %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the server did not stop after the context was cancelled")
	}
	// After the shutdown the port is free again: a new listener binds.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Errorf("the port is not free after the shutdown: %v", err)
	}
	_ = ln.Close()
}

// TestListenAndServeWithoutTokenLabel announces the loopback mode: the
// requirement label says there is no token, because the caller installed no
// guard.
func TestListenAndServeWithoutTokenLabel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	diag := &strings.Builder{}
	addr := net.JoinHostPort("127.0.0.1", itoa(freePort(t)))
	done := make(chan error, 1)
	go func() {
		_, err := ListenAndServe(ctx, addr, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), diag, false)
		done <- err
	}()
	waitListening(t, addr)
	if !strings.Contains(diag.String(), "sin token (loopback)") {
		t.Errorf("the announcement is missing the loopback label: %q", diag.String())
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("the shutdown returned %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the server did not stop after the context was cancelled")
	}
}

// TestListenAndServeRefusesABoundAddress checks the honest failure when the
// address cannot be opened: the error comes back and no address is returned.
func TestListenAndServeRefusesABoundAddress(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("picking a port: %v", err)
	}
	defer func() { _ = ln.Close() }()
	port := itoa(ln.Addr().(*net.TCPAddr).Port)
	bound, err := ListenAndServe(context.Background(), net.JoinHostPort("127.0.0.1", port), http.NotFoundHandler(), nil, false)
	if err == nil {
		t.Fatal("binding an already-bound address must fail")
	}
	if bound != nil {
		t.Errorf("the failure returned a bound address %v, want nil", bound)
	}
}

// waitListening dials the address until the listener accepts, with a bound
// wait so a broken server fails the test instead of hanging it.
func waitListening(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("nothing started listening on %s", addr)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// itoa formats the port numbers the socket tests need.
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

// freePort returns a port that is free now.
func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("picking a port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}
