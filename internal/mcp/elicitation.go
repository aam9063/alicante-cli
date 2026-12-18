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
// it echoes that token, and honoring consumes it: one elicitation, one
// answer. Keying by the token is what lets the retry work over the
// stateless HTTP transport (MCP-04 re-judgment, JD-A-R2-001): there every
// request is a new session, so a retry arrives on another POST with no
// session identity of its own — only the RequestState the server handed
// with the input-required answer. A call that arrives with input responses
// of its own — a first call that never saw the input-required answer of
// this server, a replayed retry, a forged state — matches nothing and is
// served as a fresh first pass, so nothing is pressed twice and nothing is
// pressed without the person's answer having been asked.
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

// pendingElicitation is one unanswered elicitation of one tool call: the
// context the handler gave when it asked and the moment its answer stops
// being honored.
type pendingElicitation struct {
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
// The context the handler gave stays inside the server, under the token;
// the token itself never reaches the handler payload — the handler gets
// its own context back on an honored retry (CallSession.RequestState).
func (r *elicitationRegistry) issue(context string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("mcp: generando el token de estado de la elicitation: %w", err)
	}
	token := hex.EncodeToString(raw[:])
	r.mu.Lock()
	defer r.mu.Unlock()
	r.purgeExpiredLocked()
	r.pending[token] = pendingElicitation{
		context:  context,
		deadline: r.now().Add(elicitationTTL),
	}
	return token, nil
}

// take consumes the pending elicitation of the echoed state token, one-shot:
// the entry is gone after this answer, whatever it was, so a replay of the
// same retry finds nothing. It answers the context the handler gave when it
// asked. The token alone decides: no session identity takes part, which is
// exactly what lets a retry be honored on another stateless HTTP request.
func (r *elicitationRegistry) take(token string) (pendingElicitation, bool) {
	if token == "" {
		return pendingElicitation{}, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.purgeExpiredLocked()
	entry, ok := r.pending[token]
	if !ok {
		return pendingElicitation{}, false
	}
	delete(r.pending, token)
	if r.now().After(entry.deadline) {
		return pendingElicitation{}, false
	}
	return entry, true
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
