package mcp

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// This file holds the pending-elicitation registry of the server (MCP-04):
// an input-required answer of a tool leaves behind exactly one answerable
// elicitation, keyed by the state token the server generated — not by the
// identity of the session object. A retry of the call is honored only when
// it echoes that token AND names the operation the person was shown, and
// honoring consumes it: one elicitation, one answer. Keying by the token is
// what lets the retry work over the stateless HTTP transport (MCP-04
// re-judgment, JD-A-R2-001): there every request is a new session, so a
// retry arrives on another POST with no session identity of its own — only
// the RequestState the server handed with the input-required answer.
//
// The token alone is not the whole key (JD-A-001, ronda de corrección de
// RES-01): over a shared stateless process a token could reach a call that
// names another session or another button — possibly another client's —
// and press what the person never saw. So the registry snapshots at issue
// time the operation the handler elicited (the session id and the exact
// button text the handler itself validated), and a retry is honored only
// when the call names that same operation, exact match. A retry that names
// a different operation is served as a fresh first pass — which never
// presses a presenting button — and leaves the entry in place, so the
// legitimate retry with the elicited session and text still works exactly
// once. A call that arrives with input responses of its own — a first call
// that never saw the input-required answer of this server, a replayed
// retry, a forged state — matches nothing and is served as a fresh first
// pass too, so nothing is pressed twice and nothing is pressed without the
// person's answer having been asked.
//
// The token crosses the wire, opaque; the context the tool handler gave
// when it asked (the refusal that names the capture) stays inside the
// server and comes back to the handler with its answer. The token is the
// capability: it is random (crypto/rand), one-shot, and it stops being
// honored when its answer window closes.

// elicitationTTL is how long a pending elicitation stays answerable, from
// the moment the server asked: after it, the entry is expired and a late
// retry is a fresh first pass. It bounds the memory of answers that never
// come.
const elicitationTTL = 15 * time.Minute

// elicitedOp is the operation the person saw in the elicitation: the
// session id and the exact button text of the click that asked (JD-A-001).
// The handler validated both when it asked, and a retry is honored only
// when the call names this same pair, exact match.
type elicitedOp struct {
	Session string
	Text    string
}

// pendingElicitation is one unanswered elicitation of one tool call: the
// operation the person was shown, the context the handler gave when it
// asked, and the moment its answer stops being honored.
type pendingElicitation struct {
	op       elicitedOp
	context  string
	deadline time.Time
}

// elicitationRegistry holds the pending elicitations of one server, shared
// by the tool calls of every session it serves.
type elicitationRegistry struct {
	mu      sync.Mutex
	pending map[string]pendingElicitation
	now     func() time.Time
}

// newElicitationRegistry builds the registry; now is the clock it reads,
// time.Now unless a test injects one.
func newElicitationRegistry(now func() time.Time) *elicitationRegistry {
	if now == nil {
		now = time.Now
	}
	return &elicitationRegistry{
		pending: make(map[string]pendingElicitation),
		now:     now,
	}
}

// issue registers one pending elicitation and answers the state token the
// client must echo back with its answers. The token is random: a caller
// cannot forge it and press with an elicitation this server never asked.
// op is the snapshot of the operation the handler elicited — the session
// and the button text it just validated — and it takes part in the
// honoring: a retry that names another operation is not this answer. The
// context the handler gave stays inside the server, under the token; the
// token itself never reaches the handler payload — the handler gets its
// own context back on an honored retry (CallSession.RequestState).
func (r *elicitationRegistry) issue(op elicitedOp, context string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("mcp: generando el token de estado de la elicitation: %w", err)
	}
	token := hex.EncodeToString(raw[:])
	r.mu.Lock()
	defer r.mu.Unlock()
	r.purgeExpiredLocked()
	r.pending[token] = pendingElicitation{
		op:       op,
		context:  context,
		deadline: r.now().Add(elicitationTTL),
	}
	return token, nil
}

// take consumes the pending elicitation of the echoed state token — one-shot,
// the entry is gone after this answer, whatever it was — but only when the
// call names the operation the person was shown: the same session id and the
// same button text, exact match (JD-A-001). It answers the context the
// handler gave when it asked.
//
// A retry that names a different operation is not honored and does NOT
// consume the entry: the token stays pending until its answer window
// closes, so the legitimate retry — the one with the elicited session and
// text — is still honored exactly once, and the mismatched call is served
// by its caller as a fresh first pass, which never presses a presenting
// button. The token alone still decides who can answer at all (no session
// identity takes part, which is what lets a retry be honored on another
// stateless HTTP request); the snapshot decides what the answer may press.
func (r *elicitationRegistry) take(token string, op elicitedOp) (string, bool) {
	if token == "" {
		return "", false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.purgeExpiredLocked()
	entry, ok := r.pending[token]
	if !ok {
		return "", false
	}
	if entry.op != op {
		return "", false
	}
	delete(r.pending, token)
	if r.now().After(entry.deadline) {
		return "", false
	}
	return entry.context, true
}

// purgeExpiredLocked drops the entries whose answer window closed; the
// caller holds the lock.
func (r *elicitationRegistry) purgeExpiredLocked() {
	now := r.now()
	for key, entry := range r.pending {
		if now.After(entry.deadline) {
			delete(r.pending, key)
		}
	}
}
