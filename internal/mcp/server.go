package mcp

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file wires the registry to the official MCP Go SDK (S9): one server
// over the stdio transport, one tool per registered entry, each with its
// readOnlyHint annotation. stdout is the protocol channel: the server writes
// only JSON-RPC frames to it, and every diagnostic — the SDK logs and the
// typed error envelope of a failed run — goes to stderr (S7).

// serverName and serverTitle are the implementation identity the SDK
// reports in `initialize`.
const (
	serverName  = "alicante"
	serverTitle = "Ayuntamiento de Alicante"
)

// Run serves the registry over the stdio transport until the input closes.
// The input is the process stdin in production and a pipe in the tests; the
// output is the writer the composition root passed as stdout, and stderr
// carries the diagnostics, never the protocol. A nil error means the client
// closed the session, which exits 0.
func Run(ctx context.Context, r *Registry, version string, stdin io.Reader, stdout, stderr io.Writer) error {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    serverName,
		Title:   serverTitle,
		Version: version,
	}, &mcp.ServerOptions{
		// The SDK diagnostics join ours on stderr: on a stdio server stdout
		// is the protocol, so nothing of the activity logging may reach it.
		Logger:       slog.New(slog.NewTextHandler(stderr, nil)),
		Instructions: "Herramientas de solo lectura del Ayuntamiento de Alicante. Cada respuesta es el JSON del contrato de la CLI (ARRANQUE §6.1 en éxito, §6.3 en error).",
	})
	for _, tool := range r.Tools() {
		server.AddTool(sdkTool(tool), callHandler(tool))
	}
	transport := &mcp.IOTransport{
		Reader: readCloser(stdin),
		Writer: writeCloser(stdout),
	}
	if err := server.Run(ctx, transport); err != nil {
		return runError(err)
	}
	return nil
}

// runError wraps a failed server run into the typed error the CLI reports
// (§6.3: internal, exit code 1), with the real cause on stderr.
func runError(err error) error {
	e := errs.New(errs.TypeInternal, "El servidor MCP terminó de forma inesperada.")
	e.Detail = err.Error()
	return e
}

// sdkTool converts one registry tool into the SDK tool: the same name, the
// same description, the same input schema, and the annotation the contract
// of §9 demands — every read-only tool declares readOnlyHint: true.
func sdkTool(t Tool) *mcp.Tool {
	return &mcp.Tool{
		Name:        t.Name,
		Description: t.Description,
		InputSchema: json.RawMessage(t.InputSchema),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: !t.Mutating},
	}
}

// callHandler adapts a registry handler to the SDK handler: the tool answer
// (the JSON contract of the CLI command) becomes one text content, and a
// tool error is reported with IsError instead of a protocol error.
func callHandler(t Tool) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := t.Handler(ctx, req.Params.Arguments)
		if err != nil {
			return nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: res.Text}},
			IsError: res.IsError,
		}, nil
	}
}

// nopReader and nopWriter add the Close method the transport needs to a
// plain reader or writer: os.Stdin, os.Stdout and the pipes of the tests
// are closers, but a bytes.Buffer or a test writer is not, and the
// transport should not decide when a stream it does not own closes.
type nopReader struct{ io.Reader }
type nopWriter struct{ io.Writer }

func (nopReader) Close() error { return nil }
func (nopWriter) Close() error { return nil }

// readCloser returns r as a closer, wrapping it when it already is not one.
func readCloser(r io.Reader) io.ReadCloser {
	if rc, ok := r.(io.ReadCloser); ok {
		return rc
	}
	return nopReader{r}
}

// writeCloser returns w as a closer, wrapping it when it already is not one.
func writeCloser(w io.Writer) io.WriteCloser {
	if wc, ok := w.(io.WriteCloser); ok {
		return wc
	}
	return nopWriter{w}
}
