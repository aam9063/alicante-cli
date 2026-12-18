package tui

// This file pins the detail screens of TUI-02: the norm with its indexed
// articles navigable article by article inside the same screen, the
// convocatoria with the history this program observed, and the honest
// screen of a norm the local index does not have. The fixture loader of
// navigate_test.go carries the screens; the composition root builds the
// real ones from the use cases (AGENTS.md §5.1).

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// openDetail drives the model straight to the screen of one row key,
// without walking the fixture index of TUI-01, which has no row for the
// screens this task adds.
func openDetail(t *testing.T, m *homeModel, key string) *homeModel {
	t.Helper()
	cmd := m.load(key)
	if cmd == nil {
		t.Fatal("the loader is not installed")
	}
	next, _ := m.Update(cmd())
	return next.(*homeModel)
}

// enterFirst opens the screen the item under the cursor drills into.
func enterFirst(t *testing.T, m *homeModel) *homeModel {
	t.Helper()
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("enter did not start the loader of the item")
	}
	next, _ = m.Update(cmd())
	return next.(*homeModel)
}

// TestNormDetailNavigatesArticleByArticle: the articles of a norm are read
// inside the same screen, up and down walking header to header (T1, S4),
// the page keys paging the body, and esc leaving the screen.
func TestNormDetailNavigatesArticleByArticle(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openDetail(t, screenModel(), "normativa")
	if v := m.View(); !strings.Contains(v, "Ordenanza reguladora de terrazas") {
		t.Fatalf("the norm listing was not opened:\n%s", v)
	}
	m = enterFirst(t, m)
	if m.cursor != 0 {
		t.Fatalf("the detail screen does not start at the first article, cursor is %d", m.cursor)
	}
	if !strings.Contains(m.View(), "Artículo 1") {
		t.Fatalf("the detail screen does not show the articles:\n%s", m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Errorf("down did not move to the second article, cursor is %d", m.cursor)
	}
	if m.offset != m.anchorRow(1) {
		t.Errorf("the view did not jump to the second article, offset is %d", m.offset)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Errorf("up did not return to the first article, cursor is %d", m.cursor)
	}
	// Up on the first article stays there instead of scrolling away.
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Errorf("up past the first article moved to %d", m.cursor)
	}
	// The page keys still page the body (the keys the screen already had).
	before := m.offset
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if m.offset == before {
		t.Error("pgdown did not page the body of the norm")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewNode || !strings.Contains(m.View(), "Ordenanza reguladora de terrazas") {
		t.Errorf("esc did not return to the listing of normas:\n%s", m.View())
	}
}

// TestNormNotInIndexSaysSoInsteadOfAnEmptyNorm: when the loader answers
// that the norm is not in the index, the screen shows that note and no
// article at all, never a norm that looks empty because the source had no
// articles (S4).
func TestNormNotInIndexSaysSoInsteadOfAnEmptyNorm(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := NewHome(testSections(), testUsage, WithoutAnimation(), WithSize(80, 24), WithLoader(func(_ context.Context, _ string) (Node, error) {
		return Node{}, errors.New("No hay ninguna norma \"normativa-92\" en el índice local: ejecuta `regs sync` para llenarlo y prueba de nuevo.")
	})).(*homeModel)
	m = openDetail(t, m, "normativa")
	v := m.View()
	if !strings.Contains(v, "índice local") || !strings.Contains(v, "sync") {
		t.Errorf("the screen does not say the norm is not in the index:\n%s", v)
	}
	if strings.Contains(v, "Artículo") {
		t.Errorf("the screen invented articles for a norm the index does not have:\n%s", v)
	}
}

// TestOposicionDetailStaysOnOneScreenAndEscWalksBack: the ficha of a
// convocatoria carries its state and the observed history on the same
// screen, and esc returns to the listing (T2, S5).
func TestOposicionDetailStaysOnOneScreenAndEscWalksBack(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openDetail(t, screenModel(), "oposiciones")
	m = enterFirst(t, m)
	v := m.View()
	for _, want := range []string{
		"Estado:",
		"Historial de estados observado por este programa",
		"observado el",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("the convocatoria screen does not show %q:\n%s", want, v)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewNode || !strings.Contains(m.View(), "Oposiciones · convocatorias") {
		t.Errorf("esc did not return to the listing of convocatorias:\n%s", m.View())
	}
}

// The golden screens of the two new details at 80x24 (T3): the norm with
// its articles and the convocatoria with its observed history.
func TestSmokeNodeNormativa80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openDetail(t, screenModel(), "normativa")
	m = enterFirst(t, m)
	checkGolden(t, "smoke-node-normativa-80x24.txt", m.View())
}

func TestSmokeNodeOposicion80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := openDetail(t, screenModel(), "oposiciones")
	m = enterFirst(t, m)
	checkGolden(t, "smoke-node-oposicion-80x24.txt", m.View())
}
