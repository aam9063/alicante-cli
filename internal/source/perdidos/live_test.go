//go:build live

package perdidos

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestLiveFetchesThePage reads the real page once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request, never in PR tests, AGENTS.md
// §2): the procedure, the attention hours, the office and the announcement
// of the online portal are still published.
func TestLiveFetchesThePage(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	page, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(page.Procedure) == 0 {
		t.Error("the live page publishes no procedure")
	}
	if !page.OnlineQueryAnnounced {
		t.Error("the live page lost its announcement of the online portal: the fact changed (L5)")
	}
	if len(page.Hours) == 0 || !strings.Contains(page.Hours[0], "Atención presencial") {
		t.Errorf("the live page lost its attention hours: %v", page.Hours)
	}
	if !strings.Contains(page.Office, "Avda. D. Julián Besteiro") {
		t.Errorf("the live page lost its office: %q", page.Office)
	}
}
