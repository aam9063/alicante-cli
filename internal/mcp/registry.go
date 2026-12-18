// Package mcp serves the MCP server of ARRANQUE §9: `alicante mcp` speaks
// the MCP protocol over stdio with the official Go SDK, and exposes the
// tools whose use case exists in internal/app. Tools talk only to
// internal/app (AGENTS.md §5.1): every tool answer is the JSON contract of
// the CLI command — the §6.1 envelope on success, the §6.3 envelope on a
// typed error.
//
// The registry is the safeguard, not the caller's discipline: the plain
// server holds the read tools, the five documented mutating tools of the
// owner decision of 2026-12-18 (appointments_book and appointments_cancel,
// which always elicit the person's yes, and watch_add, watch_run and
// watch_remove, local writes the CLI does not gate with --confirm), and a
// synthetic unknown mutating tool is refused unless the server was built
// with --allow-tramitar (D-16, MCP-04). The tramitar tools of D-16 are the
// only ones added by the flag.
package mcp

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolResult is what a tool handler answers: Text carries the JSON contract
// (the §6.1 envelope, or the §6.3 envelope on a typed error) and IsError
// marks it as a tool error for the MCP client. InputRequests and
// RequestState, when set, turn the answer into an input-required result of
// the multi round-trip protocol (SEP-2322, MCP-04): the client fulfils the
// requests — its elicitation handler asks the person — and retries the call
// echoing the ids, and the retry carries the answers in InputResponses. An
// input-required answer carries no content, as the protocol demands.
type ToolResult struct {
	Text    string
	IsError bool
	// InputRequests maps server-assigned ids to the input requests the
	// client has to fulfil before retrying the call.
	InputRequests mcp.InputRequestMap
	// RequestState is the opaque state the retry echoes back: the context
	// of the pending elicitation, informational only.
	RequestState string
	// elicitedOp is the snapshot of the operation the handler asked the
	// person about, when the handler resolved it from its own preview (the
	// cita writes include the resolved person fields, JD-A-002). When nil,
	// the server takes the snapshot from the tool's sessionOp.
	elicitedOp *elicitedOp
}

// Handler answers one tools/call for a tool. args is the raw JSON object
// the client sent (possibly empty); a returned error is a protocol error,
// so handlers convert their failures into IsError results instead.
type Handler func(ctx context.Context, args json.RawMessage) (ToolResult, error)

// ToolSession is the client session of one tools/call, as a session
// handler sees it: the part a tool may use — knowing whether the client
// declared the elicitation capability (MCP-04). The SDK session adapts to
// it in server.go; the tests answer it with an in-memory client.
type ToolSession interface {
	// SupportsElicitation reports whether the client declared the elicitation
	// capability when it initialized. Without it, the elicitation of the
	// person is impossible: the tool answers confirmation_required instead,
	// pointing at the CLI.
	SupportsElicitation() bool
}

// CallSession is what a session handler gets beyond the arguments: the
// client session of the call and the multi-round-trip pieces of a retry
// (SEP-2322: the client fulfils the input requests of an input-required
// answer and retries the call with them).
type CallSession struct {
	// Session is the client session of the call; a handler that elicits
	// checks its support before asking anything.
	Session ToolSession
	// InputResponses carries the fulfilled input requests of a retry, and
	// it is populated only when the retry echoed the pending one-shot
	// elicitation's state token, the one this server issued with its
	// input-required answer, AND named the operation the person was shown —
	// the same session and button text the handler elicited, exact match:
	// the server enforces both, so a first call that arrives with answers
	// of its own, a replayed retry, a forged state or a retry for another
	// operation reaches the handler as a fresh first pass with none. The
	// token is what lets the retry be honored on the stateless HTTP
	// transport too, where it arrives on another POST with no session
	// identity (JD-A-R2-001); the snapshot of the operation is what keeps
	// a token from pressing a button the person never saw (JD-A-001).
	InputResponses mcp.InputResponseMap
	// RequestState is the state the handler put in its input-required
	// answer — its informational context, the refusal that names the
	// capture — restored here on an honored retry. The state token of the
	// wire stays inside the server and never reaches the handler.
	RequestState string
}

// SessionHandler answers one tools/call for a tool that needs the client
// session: only the tramitar tools need it, to elicit the person's
// confirmation before a button that presents (MCP-04). args is the same raw
// JSON object a Handler receives.
type SessionHandler func(ctx context.Context, args json.RawMessage, call CallSession) (ToolResult, error)

// Tool is one registered tool: its name, its Spanish description, its input
// schema and its mutating state. Mutating stays false for every read-only
// tool of §9; the tramitar writes of MCP-04 will set it.
type Tool struct {
	Name        string
	Description string
	// InputSchema is the JSON Schema (draft 2020-12, type object) of the
	// tool arguments.
	InputSchema json.RawMessage
	// Mutating marks a tool that writes (to a third party or to the local
	// config). Without --allow-tramitar only the five documented tools may
	// set it (the two cita writes with elicitation and the three watch
	// subcommands).
	Mutating bool
	Handler  Handler
	// SessionHandler, when set, answers the call instead of Handler and
	// receives the client session of the call (MCP-04): only the tramitar
	// tools set it, for the elicitation of the person.
	SessionHandler SessionHandler
	// sessionArgs validates the arguments of a session tool with the same
	// shared reader its SessionHandler runs. The server runs it on a retry
	// — a call that arrives with input responses — before consuming the
	// pending elicitation, so an invalid-argument retry does not burn the
	// confirmation the person already gave (JD-A-R2-002): the valid retry
	// with the same state token still presses once. Only the session
	// tools set it; nil means there is nothing to pre-validate.
	sessionArgs func(args json.RawMessage) error
	// sessionOp names the operation a call asks for, with the same shared
	// reader its SessionHandler runs: the session and the button text of a
	// presenting click. The server snapshots it when it issues the pending
	// elicitation and requires the exact match on the retry (JD-A-001), so
	// a token issued for one click can never press a button of another
	// session, or another button, that the person was not shown. Only the
	// session tools that elicit set it; nil means the tool never elicits.
	sessionOp func(ctx context.Context, args json.RawMessage) (elicitedOp, error)
}

// Option configures the registry in tests and the server builder.
type Option func(*options)

// options is the mutable configuration NewRegistry reads.
type options struct {
	allowTramitar bool
}

// WithAllowTramitar opens the registration of mutating tools (D-16). It is
// the MCP counterpart of `alicante mcp --allow-tramitar`; without it, no
// mutating tool can ever enter the registry.
func WithAllowTramitar(v bool) Option {
	return func(o *options) { o.allowTramitar = v }
}

// Registry holds the tools of one server. It enforces the safeguards of
// ARRANQUE §9 and AGENTS.md §5.1 at registration time: an unknown mutating
// tool cannot register without --allow-tramitar and the cita writes cannot
// register without their elicitation handlers.
type Registry struct {
	allowTramitar bool
	tools         []Tool
	resources     []Resource
	prompts       []Prompt
}

// NewRegistry builds the registry over the use-case layer and registers the
// read-only tools of §9 whose use case exists today (S6).
func NewRegistry(a *app.App, opts ...Option) (*Registry, error) {
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}
	r := &Registry{allowTramitar: o.allowTramitar}
	for _, build := range readTools() {
		if err := r.add(build(a)); err != nil {
			return nil, err
		}
	}
	// The cita writes (with elicitation) and the watch subcommands are
	// always registered: the CLI always has them and the owner decision of
	// 2026-12-18 made MCP walk at the same pace (S1).
	for _, build := range appointmentWriteTools() {
		if err := r.add(build(a)); err != nil {
			return nil, err
		}
	}
	for _, build := range watchTools() {
		if err := r.add(build(a)); err != nil {
			return nil, err
		}
	}
	// The tramitar tools of MCP-04 exist only with --allow-tramitar (D-16):
	// without the flag not even their names exist.
	if o.allowTramitar {
		for _, build := range tramitarTools() {
			if err := r.add(build(a)); err != nil {
				return nil, err
			}
		}
	}
	for _, build := range readResources() {
		if err := r.addResource(build(a)); err != nil {
			return nil, err
		}
	}
	for _, prompt := range readPrompts() {
		if err := r.addPrompt(prompt); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// plainMutatingTool reports whether a mutating tool may register without
// --allow-tramitar: the cita writes (which always elicit the person's yes)
// and the watch subcommands (local writes the CLI carries no --confirm for).
// Any other mutating tool needs the flag (D-16).
func plainMutatingTool(name string) bool {
	switch name {
	case "appointments_book", "appointments_cancel", "watch_add", "watch_run", "watch_remove":
		return true
	default:
		return false
	}
}

// add registers one tool under the safeguards of §9 and the owner decision
// of 2026-12-18: a mutating tool may register without --allow-tramitar only
// when it is one of the five documented ones, and the two cita writes must
// carry their elicitation handlers so the person's yes can never be skipped;
// two tools cannot answer to the same name, and a tool always carries a
// handler, a schema and a description.
func (r *Registry) add(t Tool) error {
	if t.Name == "" {
		return errors.New("mcp: tool with no name")
	}
	if t.Handler == nil && t.SessionHandler == nil {
		return errors.New("mcp: tool " + t.Name + " with no handler")
	}
	if len(t.InputSchema) == 0 {
		return errors.New("mcp: tool " + t.Name + " with no input schema")
	}
	if t.Description == "" {
		return errors.New("mcp: tool " + t.Name + " with no description")
	}
	if t.Mutating && !r.allowTramitar && !plainMutatingTool(t.Name) {
		return errors.New("mcp: mutating tool " + t.Name + " refused without --allow-tramitar")
	}
	if (t.Name == "appointments_book" || t.Name == "appointments_cancel") &&
		(t.SessionHandler == nil || t.sessionOp == nil) {
		return errors.New("mcp: " + t.Name + " requires its elicitation handlers")
	}
	for _, existing := range r.tools {
		if existing.Name == t.Name {
			return errors.New("mcp: duplicate tool name " + t.Name)
		}
	}
	r.tools = append(r.tools, t)
	return nil
}

// Tools returns the registered tools in registration order (§9 order).
func (r *Registry) Tools() []Tool {
	out := make([]Tool, len(r.tools))
	copy(out, r.tools)
	return out
}
