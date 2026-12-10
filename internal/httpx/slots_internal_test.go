package httpx

import "testing"

// MAJOR 3 (P-06: one request at a time per host): the slot key is the bare
// hostname — hostParts must strip the port, so two ports of the same server
// share one slot. The dial-level behavior is pinned by
// TestSameHostnameAcrossPortsSharesOneSlot.
func TestSlotKeyIsHostname(t *testing.T) {
	for _, raw := range []string{"http://127.0.0.1:8080/x", "http://127.0.0.1:9090/", "http://127.0.0.1"} {
		host, err := hostParts(raw)
		if err != nil {
			t.Fatalf("hostParts(%q): %v", raw, err)
		}
		if host != "127.0.0.1" {
			t.Errorf("hostParts(%q) = %q, want the bare hostname 127.0.0.1 (the slot key must not carry the port)", raw, host)
		}
	}
	if host, err := hostParts("http://localhost:8080/x"); err != nil || host != "localhost" {
		t.Errorf("hostParts(localhost) = %q, %v", host, err)
	}
}
