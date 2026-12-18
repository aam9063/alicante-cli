package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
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
	server := newServer(r, version, stderr)
	transport := &mcp.IOTransport{
		Reader: readCloser(stdin),
		Writer: writeCloser(stdout),
	}
	if err := server.Run(ctx, transport); err != nil {
		return runError(err)
	}
	return nil
}

// newServer builds the SDK server over the registry (S3): the same server
// both transports serve — one server, one tool per registered entry with its
// readOnlyHint annotation, the resources and the prompts. The SDK
// diagnostics join ours on the writer the caller passes: stderr in stdio,
// where stdout is the protocol, and the diagnostic writer in HTTP — never
// stdout in either transport (S8).
func newServer(r *Registry, version string, diag io.Writer) *mcp.Server {
	// The pending elicitations live as long as the server serves: one
	// registry for every session and every tool call of both transports.
	tracker := newElicitationRegistry(nil)
	server := mcp.NewServer(&mcp.Implementation{
		Name:    serverName,
		Title:   serverTitle,
		Version: version,
	}, &mcp.ServerOptions{
		Logger:       slog.New(slog.NewTextHandler(diag, nil)),
		Instructions: serverInstructions(r),
	})
	for _, tool := range r.Tools() {
		server.AddTool(sdkTool(tool), callHandler(tool, tracker))
	}
	for _, res := range r.Resources() {
		server.AddResourceTemplate(sdkResourceTemplate(res), resourceHandler(res))
	}
	for _, prompt := range r.Prompts() {
		server.AddPrompt(sdkPrompt(prompt), promptHandler(prompt))
	}
	return server
}

// runError wraps a failed server run into the typed error the CLI reports
// (§6.3: internal, exit code 1), with the real cause on stderr.
func runError(err error) error {
	e := errs.New(errs.TypeInternal, "El servidor MCP terminó de forma inesperada.")
	e.Detail = err.Error()
	return e
}

// sdkTool converts one registry tool into the SDK tool: the same name, the
// same description, the same input schema, and the annotations the contract
// of §9 demands — every read-only tool declares readOnlyHint: true, and a
// mutating one (only with --allow-tramitar) declares destructiveHint: true.
func sdkTool(t Tool) *mcp.Tool {
	ann := &mcp.ToolAnnotations{ReadOnlyHint: !t.Mutating}
	if t.Mutating {
		destructive := true
		ann.DestructiveHint = &destructive
	}
	return &mcp.Tool{
		Name:        t.Name,
		Description: t.Description,
		InputSchema: json.RawMessage(t.InputSchema),
		Annotations: ann,
	}
}

// sdkResourceTemplate converts one registry resource into the SDK template:
// the same URI shape, the same name and description, and the MIME type of
// the indexed text.
func sdkResourceTemplate(res Resource) *mcp.ResourceTemplate {
	return &mcp.ResourceTemplate{
		URITemplate: res.URITemplate,
		Name:        res.Name,
		Description: res.Description,
		MIMEType:    res.MIMEType,
	}
}

// resourceHandler adapts a registry resource to the SDK handler: the
// indexed text becomes one text resource content, and an honest failure of
// the use case becomes the resource-not-found protocol error (SEP-2164),
// never a content the agent could quote as norm text.
func resourceHandler(res Resource) mcp.ResourceHandler {
	return func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		out, err := res.Handler(ctx, req.Params.URI)
		if err != nil {
			return nil, resourceError(req.Params.URI, err)
		}
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{URI: out.URI, MIMEType: out.MIMEType, Text: out.Text},
			},
		}, nil
	}
}

// resourceError maps a typed error of the use case onto the protocol: the
// shapes a client can fix (an unknown norm or article, a URI outside the
// two shapes) answer the resource-not-found error of SEP-2164 with our
// message; anything else is an internal failure the SDK reports as such.
func resourceError(uri string, err error) error {
	var e *errs.Error
	if !errors.As(err, &e) {
		return err
	}
	switch e.Type {
	case errs.TypeNotFound, errs.TypeSourceUnavailable, errs.TypeUsage:
		return resourceNotFound(uri, e)
	default:
		return err
	}
}

// resourceNotFound builds the resource-not-found error of SEP-2164 (code
// -32602, data with the URI) with the message the use case answered, so the
// client sees the honest refusal and the URI it asked for.
func resourceNotFound(uri string, e *errs.Error) error {
	data, _ := json.Marshal(struct {
		URI    string `json:"uri"`
		Detail string `json:"detail,omitempty"`
	}{URI: uri, Detail: e.Detail})
	return &jsonrpc.Error{
		Code:    jsonrpc.CodeInvalidParams,
		Message: e.Message,
		Data:    json.RawMessage(data),
	}
}

// sdkPrompt converts one registry prompt into the SDK prompt: the same
// name, the same description and the same arguments.
func sdkPrompt(p Prompt) *mcp.Prompt {
	args := make([]*mcp.PromptArgument, 0, len(p.Args))
	for _, a := range p.Args {
		args = append(args, &mcp.PromptArgument{Name: a.Name, Description: a.Description, Required: a.Required})
	}
	return &mcp.Prompt{Name: p.Name, Description: p.Description, Arguments: args}
}

// promptHandler adapts a registry prompt to the SDK handler: each message
// becomes one text content with its role.
func promptHandler(p Prompt) mcp.PromptHandler {
	return func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		out, err := p.Handler(ctx, req.Params.Arguments)
		if err != nil {
			return nil, err
		}
		messages := make([]*mcp.PromptMessage, 0, len(out.Messages))
		for _, m := range out.Messages {
			messages = append(messages, &mcp.PromptMessage{
				Role:    mcp.Role(m.Role),
				Content: &mcp.TextContent{Text: m.Text},
			})
		}
		return &mcp.GetPromptResult{Messages: messages}, nil
	}
}

// serverInstructions composes the initialize instructions from the
// registry they describe: the cita writes and watch subcommands with their
// safeguards, and the tramitar tools with theirs when --allow-tramitar
// added them — never the read-only claim over a server that registers
// writes.
func serverInstructions(r *Registry) string {
	const envelope = "Cada respuesta es el JSON del contrato de la CLI (ARRANQUE §6.1 en éxito, §6.3 en error)."
	tramitar := false
	for _, tool := range r.Tools() {
		if tool.Name == "tramitar_plan" {
			tramitar = true
			break
		}
	}
	base := "Herramientas del Ayuntamiento de Alicante. appointments_book y appointments_cancel " +
		"son escrituras de cita (destructiveHint: true): piden el sí de la persona por " +
		"elicitation de MCP y no aceptan un confirm del agente; sin soporte de elicitation " +
		"responden confirmation_required con el comando de la CLI. watch_list es de lectura y " +
		"watch_add, watch_run y watch_remove escriben la configuración local de vigilancias " +
		"(destructiveHint: true, sin elicitation porque la CLI tampoco lleva confirm)."
	if !tramitar {
		return base + " " + envelope
	}
	return base + " Con --allow-tramitar el registro añade " +
		"tramitar_plan, tramitar_status y tramitar_shot (de lectura) y tramitar_start, " +
		"tramitar_fill y tramitar_click (destructiveHint: true): tramitar_click sobre un " +
		"botón que presenta pide el sí de la persona por elicitation de MCP y no acepta " +
		"un confirm del agente. " + envelope
}

// callHandler adapts a registry handler to the SDK handler: the tool answer
// (the JSON contract of the CLI command) becomes one text content, and a
// tool error is reported with IsError instead of a protocol error. A
// session tool receives the client session of the call, so it can elicit
// the person (MCP-04).
func callHandler(t Tool, tracker *elicitationRegistry) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		// A retry is honored only when it echoes the state token this server
		// generated with its input-required answer: any other call that
		// arrives with input responses — a first call that never saw the
		// input-required answer, a replayed retry, a forged state — is
		// served as a fresh first pass and sees no answers at all. The
		// token is what lets the retry be honored on the stateless HTTP
		// transport too, where it arrives on another POST with no session
		// identity (JD-A-R2-001).
		var inputResponses mcp.InputResponseMap
		var state string
		if t.SessionHandler != nil && len(req.Params.InputResponses) > 0 {
			// The arguments are validated before the token is consumed
			// (JD-A-R2-002): a retry with invalid arguments answers its
			// usage error without burning the confirmation the person
			// already gave, and the valid retry with the same token still
			// presses once. The validation is the shared reader of the
			// tool, the one its handler also runs.
			if t.sessionArgs != nil {
				if err := t.sessionArgs(req.Params.Arguments); err != nil {
					return toolResultCall(errorResult(err)), nil
				}
			}
			// And the retry must name the operation the person was shown
			// (JD-A-001): the snapshot of session and button text taken at
			// issue time decides together with the token, exact match. A
			// retry that names another operation is not honored and does
			// not consume the pending elicitation — it is served below as a
			// fresh first pass, which never presses a presenting button, and
			// the legitimate retry with the elicited session and text still
			// works exactly once. If the arguments cannot be named at all,
			// nothing is honored either: no snapshot can match them.
			if t.sessionOp != nil {
				if op, opErr := t.sessionOp(ctx, req.Params.Arguments); opErr == nil {
					if pending, ok := tracker.take(req.Params.RequestState, op); ok {
						inputResponses = req.Params.InputResponses
						state = pending
					}
				}
			}
		}
		var res ToolResult
		var err error
		if t.SessionHandler != nil {
			res, err = t.SessionHandler(ctx, req.Params.Arguments, CallSession{
				Session:        sdkToolSession{req: req},
				InputResponses: inputResponses,
				RequestState:   state,
			})
		} else {
			res, err = t.Handler(ctx, req.Params.Arguments)
		}
		if err != nil {
			return nil, err
		}
		// An input-required answer (SEP-2322) carries the requests and the
		// state and no content: the protocol forbids both at once. The state
		// of the wire is a token this server generated — the client echoes
		// it back with its answers and the retry is honored against it — and
		// the context the handler gave when it asked stays inside the
		// server, with the pending elicitation, together with the snapshot
		// of the operation the handler elicited (JD-A-001).
		if res.InputRequests != nil || res.RequestState != "" {
			wireState := res.RequestState
			if res.InputRequests != nil {
				var op elicitedOp
				switch {
				case res.elicitedOp != nil:
					op = *res.elicitedOp
				case t.sessionOp != nil:
					var opErr error
					op, opErr = t.sessionOp(ctx, req.Params.Arguments)
					if opErr != nil {
						return nil, errs.New(errs.TypeInternal,
							"El servidor no puede nombrar la operación de la elicitation que pide la herramienta.")
					}
				default:
					// A handler that asks for input with no way to name the
					// operation would leave a snapshot nobody can match: it
					// refuses instead of issuing a dead token.
					return nil, errs.New(errs.TypeInternal,
						"El servidor no puede nombrar la operación de la elicitation que pide la herramienta.")
				}
				token, err := tracker.issue(op, res.RequestState)
				if err != nil {
					return nil, err
				}
				wireState = token
			}
			return &mcp.CallToolResult{
				InputRequests: res.InputRequests,
				RequestState:  wireState,
			}, nil
		}
		return toolResultCall(res), nil
	}
}

// toolResultCall converts one ToolResult into the SDK answer: the text of
// the JSON contract as one content, and the IsError of the §6.3 envelope.
func toolResultCall(res ToolResult) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: res.Text}},
		IsError: res.IsError,
	}
}

// sdkToolSession adapts an SDK tool request to the ToolSession a session
// handler receives: the support check reads the capabilities the client
// declared at initialize. The elicitation itself does not go through here:
// at protocol 2026-07-28 the server cannot start a request while serving
// one (SEP-2322), so the input-required answer of the handler and the
// middlewares the SDK installs for both peers carry it.
type sdkToolSession struct {
	req *mcp.CallToolRequest
}

// SupportsElicitation reports whether the client declared the elicitation
// capability at initialize (S2): without it the tool answers
// confirmation_required instead of asking for an elicitation the client
// could never fulfil.
func (s sdkToolSession) SupportsElicitation() bool {
	caps := s.req.ClientCapabilities()
	return caps != nil && caps.Elicitation != nil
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
