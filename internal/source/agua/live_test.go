//go:build live

package agua

import (
	"context"
	"testing"
	"time"
)

// TestLiveFetchesThePage reads the real page once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request, never in PR tests, AGENTS.md
// §2): the dashboard link, the emergency phone and the introduction the
// 2026-12-13 capture documents are still published.
func TestLiveFetchesThePage(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	page, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if page.DashboardURL == "" {
		t.Error("the live page carries no dashboard link")
	}
	if page.Phone == "" {
		t.Error("the live page carries no emergency phone")
	}
	if page.Intro == "" {
		t.Error("the live page carries no introductory text")
	}
}
