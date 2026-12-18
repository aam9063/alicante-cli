package httpx

// This file holds the HTTP-server side of the MCP HTTP transport (MCP-03,
// copied from trafico-cli D-11): the bearer guard that answers 401 without
// revealing whether a token existed, the bounded http.Server with its single
// announcement, and the two pass-through adapters over the SDK streamable
// handler. The security decisions — which address may listen, the
// constant-time token comparison, the protocol options — live with the
// server in internal/mcp (ARRANQUE §9, D-11); this file is plumbing and
// never prints or logs the token value. The adapters exist because the SDK
// handler and its get-server callback name net/http types, which internal/mcp
// may not import (AGENTS.md §5.1, pinned in internal/archtest); they add no
// behavior and make no security decision.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Listen bounds are the http.Server limits of the HTTP transport (S7 of
// MCP-03, copied from trafico-cli D-11): a hung client must not hold a
// connection forever, and an oversized header is refused. There is no
// ReadTimeout or WriteTimeout on purpose: responses are JSON in stateless
// mode, and cutting an in-flight protocol answer mid-body would be worse
// than a slow client.
const (
	listenHeaderTimeout = 10 * time.Second
	listenIdleTimeout   = 120 * time.Second
	listenMaxHeaderByte = 64 << 10
	listenShutdownTime  = 5 * time.Second
)

// BearerGuard wraps next with the bearer check (S5): the guard cuts the
// `Authorization: Bearer <value>` header and hands the value to check — the
// constant-time comparison lives with the caller, never here. When check is
// nil or rejects the request, the answer is 401 with the same fixed body for
// a missing and a wrong token: nothing in the response reveals whether a
// token existed or why it was rejected, and the token value is never echoed.
func BearerGuard(next http.Handler, check func(presented string) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		presented, ok := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
		if !ok {
			// No `Bearer ` prefix (a missing or malformed header) presents
			// nothing: the check sees an empty value and rejects it.
			presented = ""
		}
		if check == nil || !check(presented) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, "autenticación ausente o inválida: envía el encabezado Authorization: Bearer <token>\n")
			return
		}
		next.ServeHTTP(w, req)
	})
}

// ListenAndServe opens the socket on addr (host:port) and serves h until
// ctx is cancelled, with the bounded http.Server of the transport (S7). It
// returns the address the listener actually bound, so a port of 0 resolves
// in tests; on ctx cancellation it shuts the server down gracefully and
// returns a nil error. Opening the socket is the last thing this function
// does with the caller's trust: the address and the token must have been
// validated before it is called (S4, fail closed). tokenRequired is only a
// label for the announcement; the caller has already decided the mode.
func ListenAndServe(ctx context.Context, addr string, h http.Handler, diag io.Writer, tokenRequired bool) (net.Addr, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("no se pudo escuchar en %s: %w", addr, err)
	}
	server := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: listenHeaderTimeout,
		IdleTimeout:       listenIdleTimeout,
		MaxHeaderBytes:    listenMaxHeaderByte,
	}
	announce(ln, diag, tokenRequired)
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(ln) }()
	select {
	case err := <-serveErr:
		// The listener failed on its own: there is nothing left to shut
		// down, and waiting for the context here would hang the command
		// forever.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return ln.Addr(), fmt.Errorf("el servidor HTTP se detuvo por un error: %w", err)
		}
		return ln.Addr(), nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), listenShutdownTime)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
		}
		if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return ln.Addr(), fmt.Errorf("el servidor HTTP se detuvo por un error: %w", err)
		}
		return ln.Addr(), nil
	}
}

// announce writes the one diagnostic of the HTTP transport to diag — stderr
// in production, never stdout (S8): the bound address and whether a token is
// required. The requirement is named, never the token value itself (S5).
func announce(ln net.Listener, diag io.Writer, tokenRequired bool) {
	if diag == nil {
		return
	}
	requirement := "sin token (loopback)"
	if tokenRequired {
		requirement = "token obligatorio (Authorization: Bearer)"
	}
	_, _ = fmt.Fprintf(diag, "alicante mcp: escuchando en http://%s/mcp, %s\n", ln.Addr(), requirement)
}

// StreamableHandler returns the SDK's streamable-HTTP handler for the
// get-server callback and options the caller provides (MCP-03). The server
// decides stateless mode, the JSON responses, the body limit and the
// DNS-rebinding defense; this wrapper only carries the handler across the
// net/http boundary.
func StreamableHandler(getServer func(*http.Request) *mcp.Server, opts *mcp.StreamableHTTPOptions) http.Handler {
	return mcp.NewStreamableHTTPHandler(getServer, opts)
}

// SingleServer adapts one server to the get-server callback the SDK
// streamable handler expects: every request is served by the same server,
// which is what a single-process MCP server needs.
func SingleServer(server *mcp.Server) func(*http.Request) *mcp.Server {
	return func(*http.Request) *mcp.Server { return server }
}
