package httpx

import "testing"

// MAJOR 3 (P-06: one request at a time per host): the slot key is the bare
// hostname — hostParts must strip the port, so two ports of the same server
// share one slot. The dial-level behavior is pinned by
// TestSameHostnameAcrossPortsSharesOneSlot.
func TestSlotKeyIsHostname(t *testing.T) {
	for _, raw := range []string{"http://127.0.0.1:8080/x", "http://127.0.0.1:9090/"} {
		host, hostPort, err := hostParts(raw)
		if err != nil {
			t.Fatalf("hostParts(%q): %v", raw, err)
		}
		if host != "127.0.0.1" {
			t.Errorf("hostParts(%q) = %q, want the bare hostname 127.0.0.1 (the slot key must not carry the port)", raw, host)
		}
		if hostPort != "127.0.0.1:8080" && hostPort != "127.0.0.1:9090" {
			t.Errorf("hostParts(%q) normalized host = %q, want the host with its non-default port", raw, hostPort)
		}
	}
	host, hostPort, err := hostParts("http://localhost:8080/x")
	if err != nil || host != "localhost" {
		t.Errorf("hostParts(localhost) = %q, %v", host, err)
	}
	if hostPort != "localhost:8080" {
		t.Errorf("hostParts(localhost) normalized host = %q, want localhost:8080", hostPort)
	}
	// A URL without port keeps only the hostname in both forms.
	if host, hostPort, err := hostParts("http://127.0.0.1"); err != nil || host != "127.0.0.1" || hostPort != "127.0.0.1" {
		t.Errorf("hostParts(127.0.0.1) = %q / %q, %v", host, hostPort, err)
	}
	// Default ports drop out of the normalized host: 443 of https and 80 of
	// http are the host itself.
	if _, hostPort, err := hostParts("https://www.alicante.es:443/ficha"); err != nil || hostPort != "www.alicante.es" {
		t.Errorf("hostParts(https default port) normalized host = %q, %v, want www.alicante.es", hostPort, err)
	}
}
