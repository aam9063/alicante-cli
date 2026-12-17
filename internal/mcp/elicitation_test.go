package mcp

// The tests of the pending-elicitation registry: one input-required answer
// leaves behind exactly one answerable elicitation, keyed by the session
// and the state token the server generated; honoring it consumes it, a
// forged or foreign state matches nothing, and an entry whose answer
// window closed stops being honored.

import (
	"testing"
	"time"
)

// TestElicitationRegistryHonorsAMatchingRetryOnce: the entry is answerable
// exactly once, with the state the server handed and from the session it
// was issued for; the second take of the same pair finds nothing.
func TestElicitationRegistryHonorsAMatchingRetryOnce(t *testing.T) {
	registry := newElicitationRegistry(nil)
	token, err := registry.issue("sesion-uno", "contexto del rechazo")
	if err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	if token == "" {
		t.Fatal("issue returned an empty state token")
	}
	entry, ok := registry.take("sesion-uno", token)
	if !ok {
		t.Fatal("the retry of the same session and state was not honored")
	}
	if entry.context != "contexto del rechazo" {
		t.Errorf("the honored retry got the context %q, want the one the handler gave", entry.context)
	}
	if _, ok := registry.take("sesion-uno", token); ok {
		t.Error("the replay of the same retry was honored a second time")
	}
}

// TestElicitationRegistryRefusesForgedOrForeignStates: a token nobody
// issued, a state echoed from another session and an empty pair match
// nothing.
func TestElicitationRegistryRefusesForgedOrForeignStates(t *testing.T) {
	registry := newElicitationRegistry(nil)
	if _, err := registry.issue("sesion-uno", "contexto"); err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	for _, tc := range []struct {
		name      string
		sessionID string
		token     string
	}{
		{"forged token", "sesion-uno", "no-lo-genero-el-servidor"},
		{"empty token", "sesion-uno", ""},
		{"foreign session", "sesion-dos", "no-lo-genero-el-servidor"},
		{"empty session", "", "no-lo-genero-el-servidor"},
	} {
		if _, ok := registry.take(tc.sessionID, tc.token); ok {
			t.Errorf("%s was honored", tc.name)
		}
	}
}

// TestElicitationRegistryExpiresTheAnswerWindow: with the clock of the
// registry past the window, the answer of a late retry is not honored —
// and the entry is gone, so it does not pile up.
func TestElicitationRegistryExpiresTheAnswerWindow(t *testing.T) {
	moment := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	registry := newElicitationRegistry(func() time.Time { return moment })
	token, err := registry.issue("sesion-uno", "contexto")
	if err != nil {
		t.Fatalf("issuing the pending elicitation: %v", err)
	}
	if _, ok := registry.take("sesion-uno", token); !ok {
		t.Fatal("the answer inside the window was not honored")
	}
	if _, err := registry.issue("sesion-uno", "contexto"); err != nil {
		t.Fatalf("issuing the second pending elicitation: %v", err)
	}
	moment = moment.Add(elicitationTTL + time.Minute)
	if _, ok := registry.take("sesion-uno", token); ok {
		t.Error("the answer after the window was honored")
	}
	registry.mu.Lock()
	left := len(registry.pending)
	registry.mu.Unlock()
	if left != 0 {
		t.Errorf("the expired entry stayed in the registry: %d left", left)
	}
}
