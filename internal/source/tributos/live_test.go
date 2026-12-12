//go:build live

package tributos

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestLiveFetchesTheCalendar reads the real page once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request, never in PR tests, ARRANQUE
// §10): the table yields its rows and the dates carry the consultation year.
func TestLiveFetchesTheCalendar(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cal, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(cal.Periods) < 7 {
		t.Errorf("the live calendar yields %d periods, want at least the 7 padrón rows of the 2026-12-12 capture", len(cal.Periods))
	}
	if cal.Rule == "" {
		t.Error("the live page carries no transfer rule")
	}
	for i, p := range cal.Periods {
		if p.Tax == "" || p.ID == "" {
			t.Errorf("period %d misses tax or id: %+v", i, p)
		}
		if p.From == nil && p.DirectDebitDate == nil {
			t.Errorf("period %d carries no published date", i)
		}
		if p.From != nil && p.From.Time().Year() != cal.Year {
			t.Errorf("period %d date %s is not in the stamped year %d", i, p.From.Time(), cal.Year)
		}
	}
	if !strings.Contains(strings.Join(periodNames(cal), "|"), "I.B.I.") {
		t.Errorf("the live calendar does not name the IBI padrón: %v", periodNames(cal))
	}
}

// periodNames lists the tax names of a calendar, for the failure messages.
func periodNames(cal Calendar) []string {
	names := make([]string, 0, len(cal.Periods))
	for _, p := range cal.Periods {
		names = append(names, p.Tax)
	}
	return names
}
