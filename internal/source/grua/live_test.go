//go:build live

package grua

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestLiveFetchesTheSheet reads the real sheet once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request, never in PR tests, AGENTS.md
// §2): the where sentence, the two fee groups, the documentation, the
// annex and the remission to the fiscal ordinance are still published.
func TestLiveFetchesTheSheet(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	sheet, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if !strings.Contains(sheet.Where, "Depósito Municipal de Vehículos") {
		t.Errorf("the live sheet does not name the depot: %q", sheet.Where)
	}
	if len(sheet.Fees) != 2 {
		t.Errorf("the live sheet publishes %d fee groups, want the 2 of the 2026-12-13 capture", len(sheet.Fees))
	}
	if !strings.Contains(sheet.Ordinance, "ordenanza fiscal") {
		t.Errorf("the live sheet lost its remission to the fiscal ordinance: %q", sheet.Ordinance)
	}
	if len(sheet.Documentation) == 0 {
		t.Error("the live sheet publishes no documentation")
	}
	if len(sheet.Annexes) == 0 {
		t.Error("the live sheet publishes no annex")
	}
}
