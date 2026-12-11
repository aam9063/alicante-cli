package tui

// This file pins the golden screens of the home (S4): teatest at a fixed
// size, one golden per size under testdata/golden. The index here is the
// test fixture, not the shipped one: internal/tui cannot import internal/cli
// (AGENTS.md §5.1), and the shipped index is pinned byte for byte by the
// golden tests of internal/cli and the end-to-end test of cmd/alicante.

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
)

// smokeModel builds the home model of a golden screen: full banner, no
// animation, fixed usage lines.
func smokeModel() tea.Model {
	return NewHome(testSections(), testUsage, WithoutAnimation())
}

// quitAfterRender waits until the home carries its footer, then quits the
// program. The golden screen is the frame of the final model — the state the
// program really reached — read straight from the model, because the output
// buffer of teatest is drained by whoever polls it and its byte stream
// depends on the timing of the renderer's repaints.
func quitAfterRender(t *testing.T, tm *teatest.TestModel) string {
	t.Helper()
	teatest.WaitFor(
		t,
		tm.Output(),
		func(bts []byte) bool { return strings.Contains(string(bts), "q  salir") },
		teatest.WithDuration(10*time.Second),
		teatest.WithCheckInterval(50*time.Millisecond),
	)
	if err := tm.Quit(); err != nil {
		t.Fatalf("quitting: %v", err)
	}
	tm.WaitFinished(t, teatest.WithFinalTimeout(10*time.Second))
	return tm.FinalModel(t).View()
}

// TestSmokeHome80x24 pins the home screen at 80x24 (S4): name, banner and
// the beginning of the index, with the footer pinned at the bottom.
func TestSmokeHome80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	tm := teatest.NewTestModel(t, smokeModel(), teatest.WithInitialTermSize(80, 24))
	checkGolden(t, "smoke-80x24.txt", quitAfterRender(t, tm))
}

// TestSmokeHome120x40 pins the home screen at 120x40 (S4): the widest
// banner, with more of the index visible.
func TestSmokeHome120x40(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	tm := teatest.NewTestModel(t, smokeModel(), teatest.WithInitialTermSize(120, 40))
	checkGolden(t, "smoke-120x40.txt", quitAfterRender(t, tm))
}

// TestSmokeHomeNoBanner80x24 pins the home without the banner
// (ALICANTE_NO_BANNER=1): the index from the first line.
func TestSmokeHomeNoBanner80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("ALICANTE_NO_BANNER", "1")
	tm := teatest.NewTestModel(t, smokeModel(), teatest.WithInitialTermSize(80, 24))
	checkGolden(t, "smoke-80x24-no-banner.txt", quitAfterRender(t, tm))
}
