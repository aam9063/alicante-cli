package mcp

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"io"
	"net"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file holds the security core of the HTTP transport (MCP-03, copied
// from trafico-cli D-11): the address validation that fails closed before
// any socket exists (S4), the constant-time token comparison (S5) and the
// streamable-HTTP handler over the same server the stdio transport serves
// (S3). The listening plumbing lives in internal/httpx: internal/mcp is the
// one layer package allowed to import it (the server and the client use the
// same network stack; internal/archtest pins this). The token is never
// printed, logged or echoed anywhere, and the announcement goes to the
// diagnostic writer — stderr in production, never stdout (S8).

// DefaultHTTPAddr is the address the HTTP transport listens on with no
// --http-addr (S4): loopback only, never a public interface. The endpoint
// the announcement names is /mcp.
const DefaultHTTPAddr = "127.0.0.1:7861"

// maxRequestBodyBytes is the body limit the SDK enforces while reading a
// request (S7): 1 MiB is far above any tool call and far below a buffering
// attack.
const maxRequestBodyBytes = int64(1 << 20)

// HTTPOptions is the security configuration of the HTTP transport (S4, S5).
type HTTPOptions struct {
	// Addr is the host:port to listen on. Empty means DefaultHTTPAddr (S4).
	Addr string
	// Token is the bearer token every request must present when the address
	// is not loopback (S4). It is required there and optional on loopback;
	// it is compared in constant time (S5) and never printed or logged.
	Token string
	// Diag is the diagnostic writer: the single announcement and the SDK
	// logs land here, never on stdout (S8).
	Diag io.Writer
}

// validate refuses to serve on a non-loopback address without a token (S4):
// the transport fails closed — it answers a usage error and never opens the
// socket, instead of warning and continuing. An empty Addr means the
// loopback default; a whitespace-only Token counts as empty.
func (o HTTPOptions) validate() error {
	addr := strings.TrimSpace(o.Addr)
	if addr == "" {
		addr = DefaultHTTPAddr
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		e := errs.New(errs.TypeUsage, "La dirección del transporte HTTP debe tener la forma host:puerto (por ejemplo "+DefaultHTTPAddr+").")
		e.Detail = "Se pidió --http con la dirección " + addr + ", que no es host:puerto."
		return e
	}
	if port == "" {
		e := errs.New(errs.TypeUsage, "La dirección del transporte HTTP debe llevar puerto (por ejemplo "+DefaultHTTPAddr+").")
		e.Detail = "Se pidió --http con la dirección " + addr + ", que no lleva puerto."
		return e
	}
	if isLoopbackHost(host) {
		return nil
	}
	if strings.TrimSpace(o.Token) != "" {
		return nil
	}
	e := errs.New(errs.TypeUsage, "Escuchar fuera de 127.0.0.1 exige un token: sin --token el servidor MCP quedaría expuesto sin autenticación. Pasa --token o vuelve a la dirección por defecto "+DefaultHTTPAddr+".")
	e.Detail = "La dirección " + addr + " no es de loopback y no hay token; el socket no se abre (S4)."
	return e
}

// isLoopbackHost reports whether host is a loopback address (S4): the whole
// 127.0.0.0/8, ::1 or the name localhost. An empty host (":port" binds every
// interface) and 0.0.0.0 are deliberately NOT loopback: only addresses that
// cannot be reached from outside skip the token requirement.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// tokenCheck returns the authorization check of the transport (S5): the
// presented bearer value and the configured token are compared through their
// SHA-256 digests with crypto/subtle in constant time, so neither the value
// nor its length leaks from the comparison. The token never appears in any
// message, log or output of this file.
func tokenCheck(token string) func(presented string) bool {
	configured := sha256.Sum256([]byte(token))
	return func(presented string) bool {
		got := sha256.Sum256([]byte(presented))
		return subtle.ConstantTimeCompare(got[:], configured[:]) == 1
	}
}

// RunHTTP serves the registry over the streamable-HTTP transport (MCP-03).
// It validates the options before anything else (S4: without a token a
// non-loopback address is a usage error and no socket is ever opened), then
// serves the same server the stdio transport serves (S3): one server, the
// same tools with their readOnlyHint annotations, the same resources and the
// same prompts. The session is stateless and answers JSON, so there is no
// stream to hold open; the SDK's DNS-rebinding defense stays active. The
// address it returns is the one the listener actually bound (a port of 0
// resolves there, which the tests use). Cancelling ctx shuts the server down
// gracefully and returns a nil error. The token value never reaches any
// output: the announcement names the requirement, never the secret (S5).
func RunHTTP(ctx context.Context, r *Registry, version string, o HTTPOptions) (net.Addr, error) {
	if err := o.validate(); err != nil {
		return nil, err
	}
	addr := strings.TrimSpace(o.Addr)
	if addr == "" {
		addr = DefaultHTTPAddr
	}
	token := strings.TrimSpace(o.Token)
	server := newServer(r, version, o.Diag)
	protocol := httpx.StreamableHandler(httpx.SingleServer(server), &mcp.StreamableHTTPOptions{
		// Stateless and JSON (D-11): no per-session state and no SSE
		// stream to hold open, so a request is one POST with one answer.
		Stateless:    true,
		JSONResponse: true,
		// The body limit is enforced by the SDK's own reader (S7).
		MaxRequestBodyBytes: maxRequestBodyBytes,
		// DisableLocalhostProtection stays false: the DNS-rebinding
		// defense (403 on a loopback request with a non-local Host header)
		// is active by default and is never switched off.
	})
	// The bearer check is the outermost middleware (S5): an unauthenticated
	// request never reaches the protocol. Without a configured token — the
	// loopback default — the guard is not installed at all, because there
	// is no secret to present.
	served := protocol
	if token != "" {
		served = httpx.BearerGuard(served, tokenCheck(token))
	}
	bound, err := httpx.ListenAndServe(ctx, addr, served, o.Diag, token != "")
	if err != nil {
		return bound, runError(err)
	}
	return bound, nil
}
