//go:build live

package incidencias

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestLiveFetchesTheSheet reads the real sheet once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request, never in PR tests, AGENTS.md
// §2): the sheet is still a trámite of node-type-tramites and still
// publishes the two channel lists and the form link of the 2026-12-14
// capture. The read is the only request of the run: this source never
// writes anything (P-03).
func TestLiveFetchesTheSheet(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	page, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(page.General) == 0 {
		t.Error("the live sheet publishes no general list of channels")
	}
	if len(page.Concessionaries) == 0 {
		t.Error("the live sheet publishes no concessionaries' list of channels")
	}
	if page.FormURL == "" || !strings.Contains(page.FormURL, "formulario-avisos") {
		t.Errorf("the live sheet does not link the form of notices: %q", page.FormURL)
	}
}
