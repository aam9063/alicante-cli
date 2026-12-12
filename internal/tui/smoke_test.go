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

// The screens below the index are pinned from the model, driven at the fixed
// size of the golden, and not through teatest: the output stream of teatest
// is drained by whoever polls it, so a second screen read from it depends on
// the timing of the renderer's repaints (see quitAfterRender). The model
// state a person really reaches is the same one these goldens capture.

// screenModel builds the model of the screens below the index at 80x24: the
// fixture index of the home goldens and the stand-in loader of the
// navigation tests.
func screenModel() *homeModel {
	return NewHome(testSections(), testUsage, WithoutAnimation(), WithSize(80, 24), WithLoader(testLoader())).(*homeModel)
}

// drive sends one key and runs the loader that key starts, so a golden never
// waits on the timer of the shortcut buffer.
func drive(t *testing.T, m *homeModel, msg tea.KeyMsg) *homeModel {
	t.Helper()
	next, cmd := m.Update(msg)
	m = next.(*homeModel)
	if cmd == nil || !m.loading {
		return m
	}
	next, _ = m.Update(cmd())
	return next.(*homeModel)
}

// TestSmokeGroupScreens pins one screen per group of the fixture index at
// 80x24 (S4): the title of the group, its rows with the cursor on the row
// whose shortcut was typed, and the usage line of that row.
func TestSmokeGroupScreens(t *testing.T) {
	cases := []struct{ name, keys, golden string }{
		{"citas y trámites", "1", "smoke-group-citas-80x24.txt"},
		{"ciudad", "24", "smoke-group-ciudad-80x24.txt"},
		{"vida diaria", "25", "smoke-group-vida-diaria-80x24.txt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", "1")
			m := screenModel()
			typeKeys(m, c.keys)
			m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter})
			checkGolden(t, c.golden, m.View())
		})
	}
}

// TestSmokeNodeScreen pins the screen of a command at 80x24 (S4): the title,
// the freshness note of the source and the items one Enter drills into.
func TestSmokeNodeScreen(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := screenModel()
	typeKeys(m, "1")
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	checkGolden(t, "smoke-node-cita-80x24.txt", m.View())
}
