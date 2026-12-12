package tui

// This file pins the screens below the index of TUI-01: the group screen a
// shortcut opens, the node screen a command lends to the interface, the way
// back through the navigation stack, and the note an unavailable source
// leaves on screen instead of a crash or a frozen interface.

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// screenHome is the home screen with a loader installed, at the fixed size
// the goldens use.
func screenHome() *homeModel {
	return NewHome(testSections(), testUsage, WithoutAnimation(), WithSize(80, 24), WithLoader(testLoader())).(*homeModel)
}

// testLoader is a stand-in of the loader the composition root installs: a
// service with a day and a slot under it, a phone-only service, a listing of
// a command that has no screen yet, a norm with two indexed articles (TUI-02)
// and a convocatoria with its observed history, plus a source that is down.
func testLoader() Loader {
	return func(_ context.Context, key string) (Node, error) {
		switch key {
		case "normativa":
			return Node{
				Title: "Normativa · normas",
				Note:  "fuente: normativa · leído: 2026-12-11T09:00:00Z",
				Items: []Item{{
					Label: "Ordenanza reguladora de terrazas",
					Hint:  "BOP nº 92, de 11 de diciembre de 2026",
					Next: func(context.Context) (Node, error) {
						return Node{
							Title: "Ordenanza reguladora de terrazas",
							Note:  "fuente: normativa · leído: 2026-12-11T09:00:00Z",
							Lines: []string{
								"BOP nº 92, de 11 de diciembre de 2026",
								"",
								"Artículo 1 · Objeto",
								"Esta ordenanza regula la instalación de terrazas en el",
								"término municipal.",
								"",
								"Artículo 2 · Licencia",
								"Toda terraza necesita licencia municipal y ocupa solo la",
								"anchura autorizada.",
							},
							Anchors: []int{2, 5},
						}, nil
					},
				}},
			}, nil
		case "oposiciones":
			return Node{
				Title: "Oposiciones · convocatorias",
				Note:  "fuente: oposiciones · leído: 2026-12-11T09:00:00Z",
				Items: []Item{{
					Label: "2025  Bombero",
					Hint:  "plazo de instancias abierto",
					Next: func(context.Context) (Node, error) {
						return Node{
							Title: "Convocatoria 2025/34 · Bombero",
							Note:  "fuente: oposiciones · leído: 2026-12-11T09:00:00Z",
							Lines: []string{
								"Estado: plazo de instancias abierto",
								"",
								"Historial de estados observado por este programa · el más antiguo primero:",
								"- publicación de bases · observado el 1 de diciembre de 2026",
								"- plazo de instancias abierto · observado el 11 de diciembre de 2026",
							},
						}, nil
					},
				}},
			}, nil
		case "cita":
			return Node{
				Title: "Cita previa · servicios",
				Note:  "fuente: cita · leído: 2026-12-11T09:00:00Z",
				Items: []Item{
					{
						Label: "Padrón · Certificado de empadronamiento",
						Hint:  "días con hueco",
						Next: func(context.Context) (Node, error) {
							return Node{
								Title: "Certificado de empadronamiento · días",
								Items: []Item{{
									Label: "2026-12-15",
									Hint:  "3 huecos",
									Next: func(context.Context) (Node, error) {
										return Node{
											Title: "2026-12-15",
											Lines: []string{"09:15 · Oficina de Atención al Ciudadano"},
										}, nil
									},
								}},
							}, nil
						},
					},
					{Label: "Padrón · Volante", Hint: "solo por teléfono"},
				},
			}, nil
		case "tramites":
			return Node{
				Title: "Trámites · catálogo",
				Items: []Item{{
					Label: "Certificado de empadronamiento",
					Hint:  "en línea",
					Next: func(context.Context) (Node, error) {
						return Node{
							Title: "Certificado de empadronamiento",
							Lines: []string{"En línea: https://sede.alicante.es", "", "Documents:", "  · Documento de identidad"},
						}, nil
					},
				}},
			}, nil
		case "farmacias":
			return Node{}, errors.New("la fuente de farmacias no responde")
		}
		return Node{}, errors.New("sin pantalla para " + key)
	}
}

// step feeds one message to the model and keeps its concrete type.
func step(m *homeModel, msg tea.Msg) (*homeModel, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(*homeModel), cmd
}

// typeKeys sends one rune at a time, the way a person types a shortcut.
func typeKeys(m *homeModel, s string) {
	for _, r := range s {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

// TestShortcutOpensTheGroupScreen: a shortcut and Enter open the group of its
// row, with that row under the cursor and its usage line pinned above the
// footer (T1, T2).
func TestShortcutOpensTheGroupScreen(t *testing.T) {
	m := screenHome()
	typeKeys(m, "1")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	v := m.View()
	for _, want := range []string{"CITAS Y TRÁMITES", ">  1  cita", "Uso: alicante cita [flags]"} {
		if !strings.Contains(v, want) {
			t.Errorf("the group screen does not show %q:\n%s", want, v)
		}
	}
	if m.view != viewGroup {
		t.Errorf("the shortcut opened view %d, want the group screen", m.view)
	}
}

// TestEnterLoadsTheCommandScreenAndEscWalksBack: Enter on a group screen
// loads the command's screen, esc returns to the group and then to the home,
// and esc on the home quits (T1, T3).
func TestEnterLoadsTheCommandScreenAndEscWalksBack(t *testing.T) {
	m := screenHome()
	typeKeys(m, "1")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, cmd := step(m, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on the group screen did not start the loader")
	}
	m.Update(cmd())
	v := m.View()
	for _, want := range []string{"Cita previa · servicios", "fuente: cita", "Padrón · Certificado de empadronamiento"} {
		if !strings.Contains(v, want) {
			t.Errorf("the command screen does not show %q:\n%s", want, v)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if v := m.View(); !strings.Contains(v, "Uso: alicante cita [flags]") {
		t.Errorf("esc did not return to the group screen:\n%s", v)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewHome {
		t.Errorf("esc did not return to the home screen, view is %d", m.view)
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc}); cmd == nil {
		t.Error("esc on the home screen did not quit")
	}
}

// TestItemDrillDownReachesTheSlot: the items of a loaded screen drill further
// down and come back to the screen they were opened from (T3).
func TestItemDrillDownReachesTheSlot(t *testing.T) {
	m := screenHome()
	typeKeys(m, "1")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, cmd := step(m, tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(cmd())
	m, cmd = step(m, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on the first service did not start the loader")
	}
	m.Update(cmd())
	if v := m.View(); !strings.Contains(v, "Certificado de empadronamiento · días") {
		t.Fatalf("the day screen was not opened:\n%s", v)
	}
	m, cmd = step(m, tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(cmd())
	v := m.View()
	if !strings.Contains(v, "09:15") {
		t.Errorf("the slots screen does not show the free slot:\n%s", v)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if v := m.View(); !strings.Contains(v, "2026-12-15") || strings.Contains(v, "09:15") {
		t.Errorf("esc did not return to the days screen:\n%s", v)
	}
}

// TestPhoneOnlyServiceIsALeaf: a phone-only service opens nothing, because
// its queue is not bookable from the interface.
func TestPhoneOnlyServiceIsALeaf(t *testing.T) {
	m := screenHome()
	typeKeys(m, "1")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, cmd := step(m, tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(cmd())
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, cmd = step(m, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Error("a phone-only service started a loader")
	}
	if v := m.View(); !strings.Contains(v, "Volante") {
		t.Errorf("the leaf item moved the screen away:\n%s", v)
	}
}

// TestUnavailableSourceShowsItsNote: a source that is down leaves its error
// in the note line of the screen the person asked for, instead of quitting,
// panicking or freezing the interface.
func TestUnavailableSourceShowsItsNote(t *testing.T) {
	m := screenHome()
	typeKeys(m, "25")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m, cmd := step(m, tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on the group screen did not start the loader")
	}
	m.Update(cmd())
	v := m.View()
	if !strings.Contains(v, "la fuente de farmacias no responde") {
		t.Errorf("the screen does not show the error of the source:\n%s", v)
	}
	if m.loading {
		t.Error("the screen stayed in the loading state after the loader returned")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewGroup {
		t.Error("esc did not leave the failed screen")
	}
}

// TestDigitsDoNotActOnTheScreensBelowTheIndex: a digit typed on a group
// screen is an ordinary key, not a shortcut that opens another row.
func TestDigitsDoNotActOnTheScreensBelowTheIndex(t *testing.T) {
	m := screenHome()
	typeKeys(m, "1")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	typeKeys(m, "24")
	v := m.View()
	if strings.Contains(v, "Uso: alicante bus") {
		t.Errorf("a digit on the group screen opened another row:\n%s", v)
	}
}

// TestHelpReturnsToTheScreenItWasOpenedFrom: ? opens the help over the group
// screen and esc returns to it, not to the home screen.
func TestHelpReturnsToTheScreenItWasOpenedFrom(t *testing.T) {
	m := screenHome()
	typeKeys(m, "1")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if m.view != viewHelp {
		t.Fatalf("? did not open the help, view is %d", m.view)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewGroup {
		t.Errorf("esc from the help returned to view %d, want the group screen", m.view)
	}
}

// TestNoLoaderKeepsTheUsageScreen: without a loader the shortcut still shows
// the usage line, which is the screen UX-01 shipped.
func TestNoLoaderKeepsTheUsageScreen(t *testing.T) {
	m := NewHome(testSections(), testUsage, WithoutAnimation(), WithSize(80, 24)).(*homeModel)
	typeKeys(m, "1")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if v := m.View(); !strings.Contains(v, "Uso: alicante cita [flags]") {
		t.Errorf("the usage screen is gone:\n%s", v)
	}
}

// TestResultOfAnAbandonedLoadIsDropped: a loader that answers after the
// person already went back does not replace the screen they are looking at
// and does not leave its loading state behind (S5, S9).
func TestResultOfAnAbandonedLoadIsDropped(t *testing.T) {
	m := screenHome()
	typeKeys(m, "1")
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // the group screen
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // the services screen
	if v := m.View(); !strings.Contains(v, "Cita previa · servicios") {
		t.Fatalf("the services screen was not opened:\n%s", v)
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // start the days loader, without waiting for it
	m = next.(*homeModel)
	if cmd == nil || !m.loading {
		t.Fatal("Enter on the service did not start the loader")
	}
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.loading {
		t.Error("esc left the loading state of the screen it abandoned")
	}
	m = drive2(m, cmd())
	if v := m.View(); !strings.Contains(v, "Cita previa · servicios") || strings.Contains(v, "· días") {
		t.Errorf("the result of an abandoned load replaced the screen:\n%s", v)
	}
}

// drive2 feeds one message to the model and keeps its concrete type.
func drive2(m *homeModel, msg tea.Msg) *homeModel {
	next, _ := m.Update(msg)
	return next.(*homeModel)
}
