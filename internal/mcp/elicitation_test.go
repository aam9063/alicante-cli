package mcp

// The tests of the pending-elicitation registry: one input-required answer
// leaves behind exactly one answerable elicitation, keyed by the state
// token the server generated — not by the identity of the session object,
// so a retry that arrives on another stateless HTTP request, with the
// issued RequestState, is honored exactly once; honoring it consumes it, a
// forged token matches nothing, and an entry whose answer window closed
// stops being honored.

import (
	"testing"
	"time"
)

// TestElicitationRegistryHonorsAMatchingRetryOnce: the entry is answerable
// exactly once, with the state the server handed; the second take of the
// same token finds nothing. The token alone is the key: the retry does not
// need the session the first pass ran on, which is what lets it work over
// the stateless HTTP transport, where every request is a new session.
func TestElicitationRegistryHonorsAMatchingRetryOnce(t *testing.T) {
	registry := newElicitationRegistry(nil)
	token, err := registry.issue("contexto del rechazo")
	if err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	if token == "" {
		t.Fatal("issue returned an empty state token")
	}
	entry, ok := registry.take(token)
	if !ok {
		t.Fatal("the retry with the issued state token was not honored")
	}
	if entry.context != "contexto del rechazo" {
		t.Errorf("the honored retry got the context %q, want the one the handler gave", entry.context)
	}
	if _, ok := registry.take(token); ok {
		t.Error("the replay of the same retry was honored a second time")
	}
}

// TestElicitationRegistryRefusesForgedTokens: a token nobody issued, the
// empty token and an already-consumed token match nothing — the token is
// the capability, and only this server can mint it.
func TestElicitationRegistryRefusesForgedTokens(t *testing.T) {
	registry := newElicitationRegistry(nil)
	token, err := registry.issue("contexto")
	if err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	for _, tc := range []struct {
		name  string
		token string
	}{
		{"forged token", "no-lo-genero-el-servidor"},
		{"empty token", ""},
		{"consumed token", token},
	} {
		if tc.name == "consumed token" {
			// Consume it first, so the replay of the honored retry is the
			// forged case of this table too.
			if _, ok := registry.take(tc.token); !ok {
				t.Fatalf("the honest take of the token was not honored")
			}
		}
		if _, ok := registry.take(tc.token); ok {
			t.Errorf("%s was honored", tc.name)
		}
	}
}

// TestElicitationRegistryMintsDistinctTokens: two pending elicitations of
// the same server carry two different tokens, so the answer of one can
// never honor the other.
func TestElicitationRegistryMintsDistinctTokens(t *testing.T) {
	registry := newElicitationRegistry(nil)
	first, err := registry.issue("contexto-uno")
	if err != nil {
		t.Fatalf("issuing the first pending elicitation: %v", err)
	}
	second, err := registry.issue("contexto-dos")
	if err != nil {
		t.Fatalf("issuing the second pending elicitation: %v", err)
	}
	if first == second {
		t.Fatal("two pending elicitations carry the same state token")
	}
	entry, ok := registry.take(second)
	if !ok || entry.context != "contexto-dos" {
		t.Errorf("the retry with the second token got (%q, %v), want contexto-dos", entry.context, ok)
	}
}

// TestElicitationRegistryExpiresTheAnswerWindow: with the clock of the
// registry past the window, the answer of a late retry is not honored —
// and the entry is gone, so it does not pile up.
func TestElicitationRegistryExpiresTheAnswerWindow(t *testing.T) {
	moment := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	registry := newElicitationRegistry(func() time.Time { return moment })
	token, err := registry.issue("contexto")
	if err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	if _, ok := registry.take(token); !ok {
		t.Fatal("the answer inside the window was not honored")
	}
	if _, err := registry.issue("contexto"); err != nil {
		t.Fatalf("issuing the second pending elicitation: %v", err)
	}
	moment = moment.Add(elicitationTTL + time.Minute)
	if _, ok := registry.take(token); ok {
		t.Error("the answer after the window was honored")
	}
	registry.mu.Lock()
	left := len(registry.pending)
	registry.mu.Unlock()
	if left != 0 {
		t.Errorf("the expired entry stayed in the registry: %d left", left)
	}
}
