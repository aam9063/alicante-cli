package mcp

// The tests of the pending-elicitation registry: one input-required answer
// leaves behind exactly one answerable elicitation, keyed by the state
// token the server generated — not by the identity of the session object,
// so a retry that arrives on another stateless HTTP request, with the
// issued RequestState, is honored exactly once; honoring it consumes it, a
// forged token matches nothing, and an entry whose answer window closed
// stops being honored. The token is not the whole key: the entry carries
// the snapshot of the operation the person was shown — session and button
// text — and a retry that names another operation is not honored and does
// not consume the entry (JD-A-001).

import (
	"testing"
	"time"
)

// elicitedTestOp is the operation of the registry tests: the elicited click
// the person saw.
func elicitedTestOp() elicitedOp {
	return elicitedOp{Session: "s1", Text: "Presentar solicitud"}
}

// TestElicitationRegistryHonorsAMatchingRetryOnce: the entry is answerable
// exactly once, with the state the server handed and the operation the
// person saw; the second take of the same token and operation finds nothing.
// The token is what lets the retry work over the stateless HTTP transport,
// where the retry does not need the session the first pass ran on.
func TestElicitationRegistryHonorsAMatchingRetryOnce(t *testing.T) {
	registry := newElicitationRegistry(nil)
	token, err := registry.issue(elicitedTestOp(), "contexto del rechazo")
	if err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	if token == "" {
		t.Fatal("issue returned an empty state token")
	}
	context, ok := registry.take(token, elicitedTestOp())
	if !ok {
		t.Fatal("the retry with the issued state token was not honored")
	}
	if context != "contexto del rechazo" {
		t.Errorf("the honored retry got the context %q, want the one the handler gave", context)
	}
	if _, ok := registry.take(token, elicitedTestOp()); ok {
		t.Error("the replay of the same retry was honored a second time")
	}
}

// TestElicitationRegistryRefusesForgedTokens: a token nobody issued, the
// empty token and an already-consumed token match nothing — the token is
// the capability, and only this server can mint it.
func TestElicitationRegistryRefusesForgedTokens(t *testing.T) {
	registry := newElicitationRegistry(nil)
	token, err := registry.issue(elicitedTestOp(), "contexto")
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
			if _, ok := registry.take(tc.token, elicitedTestOp()); !ok {
				t.Fatalf("the honest take of the token was not honored")
			}
		}
		if _, ok := registry.take(tc.token, elicitedTestOp()); ok {
			t.Errorf("%s was honored", tc.name)
		}
	}
}

// TestElicitationRegistryKeepsTheEntryWhenTheRetryNamesAnotherOperation
// pins JD-A-001 (RES-01, ronda de corrección): the snapshot of the
// elicited operation — session id and button text, exact match — decides
// the honoring together with the token. A retry that names another session
// or another button is not honored, and it does NOT consume the entry: the
// token stays pending, so the legitimate retry — the one with the elicited
// session and text — is still honored exactly once. The empty operation
// (arguments the server could not name) matches nothing either.
func TestElicitationRegistryKeepsTheEntryWhenTheRetryNamesAnotherOperation(t *testing.T) {
	registry := newElicitationRegistry(nil)
	op := elicitedTestOp()
	token, err := registry.issue(op, "contexto")
	if err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	for _, tc := range []struct {
		name string
		op   elicitedOp
	}{
		{"another session", elicitedOp{Session: "s2", Text: "Presentar solicitud"}},
		{"another button", elicitedOp{Session: "s1", Text: "Presentar d'acte final"}},
		{"empty operation", elicitedOp{}},
	} {
		if _, ok := registry.take(token, tc.op); ok {
			t.Errorf("the retry for %s was honored", tc.name)
		}
	}
	context, ok := registry.take(token, op)
	if !ok || context != "contexto" {
		t.Errorf("the legitimate retry was not honored after the mismatched ones: (%q, %v)", context, ok)
	}
	if _, ok := registry.take(token, op); ok {
		t.Error("the entry was honored a second time after the legitimate retry")
	}
}

// TestElicitationRegistryMintsDistinctTokens: two pending elicitations of
// the same server carry two different tokens, so the answer of one can
// never honor the other.
func TestElicitationRegistryMintsDistinctTokens(t *testing.T) {
	registry := newElicitationRegistry(nil)
	first, err := registry.issue(elicitedOp{Session: "s1", Text: "uno"}, "contexto-uno")
	if err != nil {
		t.Fatalf("issuing the first pending elicitation: %v", err)
	}
	second, err := registry.issue(elicitedOp{Session: "s2", Text: "dos"}, "contexto-dos")
	if err != nil {
		t.Fatalf("issuing the second pending elicitation: %v", err)
	}
	if first == second {
		t.Fatal("two pending elicitations carry the same state token")
	}
	context, ok := registry.take(second, elicitedOp{Session: "s2", Text: "dos"})
	if !ok || context != "contexto-dos" {
		t.Errorf("the retry with the second token got (%q, %v), want contexto-dos", context, ok)
	}
}

// TestElicitationRegistryExpiresTheAnswerWindow: with the clock of the
// registry past the window, the answer of a late retry is not honored —
// and the entry is gone, so it does not pile up.
func TestElicitationRegistryExpiresTheAnswerWindow(t *testing.T) {
	moment := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	registry := newElicitationRegistry(func() time.Time { return moment })
	token, err := registry.issue(elicitedTestOp(), "contexto")
	if err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	if _, ok := registry.take(token, elicitedTestOp()); !ok {
		t.Fatal("the answer inside the window was not honored")
	}
	if _, err := registry.issue(elicitedTestOp(), "contexto"); err != nil {
		t.Fatalf("issuing the second pending elicitation: %v", err)
	}
	moment = moment.Add(elicitationTTL + time.Minute)
	if _, ok := registry.take(token, elicitedTestOp()); ok {
		t.Error("the answer after the window was honored")
	}
	registry.mu.Lock()
	left := len(registry.pending)
	registry.mu.Unlock()
	if left != 0 {
		t.Errorf("the expired entry stayed in the registry: %d left", left)
	}
}
