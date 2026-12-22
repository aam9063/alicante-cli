package tui

// This file pins the behaviours of the banner and the home screen that
// AGENTS.md §5.1 makes hard: the letters of the name are fixed, the banner
// is absent with ALICANTE_NO_BANNER=1, NO_COLOR=1 drops the colour, the
// animation of the reveal can be skipped, and the art of every width is
// faithful to the drawing (S14: the art is the scene drawn on the grid that
// width shares with the terminal).

import (
	"flag"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/aam9063/alicante-cli/tools/drawbanner/banner"
	tea "github.com/charmbracelet/bubbletea"
)

// update regenerates the golden files when the test run passes -update
// (go test ./internal/tui -update-golden).
var update = flag.Bool("update-golden", false, "regenerate the golden files of this package")

// goldenPath is the file for a golden inside internal/tui/testdata/golden.
func goldenPath(name string) string {
	return filepath.Join("testdata", "golden", name)
}

// checkGolden compares got with the golden file, honouring -update.
func checkGolden(t *testing.T, name, got string) {
	t.Helper()
	path := goldenPath(name)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("creating golden directory: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("writing golden %s: %v", path, err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading golden %s: %v", path, err)
	}
	if got != string(want) {
		t.Errorf("golden %s does not match.\n--- want ---\n%q\n--- got ---\n%q", path, want, got)
	}
}

// testSections is a reduced index with the shapes the home screen must
// render: a single-name row, a numbered multi-name row and an unnumbered
// multi-name row.
func testSections() []Section {
	return []Section{
		{
			Title: "CITAS Y TRÁMITES",
			Rows: []Row{
				{Number: 1, Keys: []string{"cita"}, Desc: "Cita previa: huecos, reservar, anular"},
				{Number: 2, Keys: []string{"tramites"}, Desc: "Catálogo de trámites y fichas"},
			},
		},
		{
			Title: "CIUDAD",
			Rows: []Row{
				{Number: 24, Keys: []string{"bus", "tram", "parking", "aire", "playas"}},
				{Number: 0, Keys: []string{"schema"}},
			},
		},
		{
			Title: "VIDA DIARIA",
			Rows: []Row{
				{Number: 25, Keys: []string{"farmacias"}, Desc: "Farmacias de guardia ahora"},
				{Number: 26, Keys: []string{"reciclaje"}, Desc: "Ecopuntos, ecoparques y enseres"},
				{Number: 27, Keys: []string{"agua"}, Desc: "Cortes de agua programados"},
			},
		},
	}
}

// testUsage answers for one display name, the way the cli package hands the
// usage lookup in.
func testUsage(display string) string {
	if display == "cita" {
		return "alicante cita [flags]"
	}
	return "alicante " + display + " [flags]"
}

// sizedHome builds the home model at a fixed size, deterministic: no
// animation, colour on unless the test says otherwise.
func sizedHome(t *testing.T, opts ...Option) tea.Model {
	t.Helper()
	return NewHome(testSections(), testUsage, append([]Option{WithSize(80, 24), WithoutAnimation()}, opts...)...)
}

// TestBannerSpellsTheName: the letters of the name are fixed (AGENTS.md
// §5.1), so the rendered name is exactly this golden block, and every
// character of the fixed name has a glyph.
func TestBannerSpellsTheName(t *testing.T) {
	for _, r := range fixedName {
		if _, ok := nameGlyphs[r]; !ok {
			t.Fatalf("the name letter %q has no glyph; the block alphabet is incomplete", r)
		}
	}
	got := renderName()
	rows := strings.Split(got, "\n")
	if len(rows) != nameRows {
		t.Fatalf("the name renders %d rows, want %d", len(rows), nameRows)
	}
	checkGolden(t, "name.txt", got)
}

// TestBannerSpellsTheFixedName: the name is ALICANTE-CLI and nothing else.
func TestBannerSpellsTheFixedName(t *testing.T) {
	if fixedName != "ALICANTE-CLI" {
		t.Fatalf("the name spells %q, want ALICANTE-CLI", fixedName)
	}
}

// TestBannerShownAt80Columns: at a terminal of 80 columns the home screen
// carries the banner in its colour variant.
func TestBannerShownAt80Columns(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	m := sizedHome(t)
	v := m.View()
	if !strings.Contains(v, banner66[0]) {
		t.Error("the home screen at 80 columns does not carry the colour banner")
	}
	if !strings.Contains(v, "\x1b[38;2;") {
		t.Error("the colour banner does not set a true-colour foreground")
	}
}

// TestBannerAbsentWithNoBannerEnv: ALICANTE_NO_BANNER=1 removes the banner,
// the name included, and never the index (S2).
func TestBannerAbsentWithNoBannerEnv(t *testing.T) {
	t.Setenv("ALICANTE_NO_BANNER", "1")
	t.Setenv("NO_COLOR", "")
	v := sizedHome(t).View()
	for _, art := range []string{"▀", "▄", "█", "░", "▒", "▓", "\x1b[48;"} {
		if strings.Contains(v, art) {
			t.Errorf("with ALICANTE_NO_BANNER=1 the home screen still carries %q", art)
		}
	}
	if !strings.Contains(v, "CITAS Y TRÁMITES") {
		t.Error("ALICANTE_NO_BANNER=1 removed the index; only the banner must go")
	}
}

// TestNoColorDropsTheColour: with NO_COLOR=1 the home screen keeps the
// shapes of the banner (the shade ramp) and carries no colour escape at all.
func TestNoColorDropsTheColour(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	v := sizedHome(t).View()
	if !strings.ContainsAny(v, "░▒▓█") {
		t.Error("with NO_COLOR=1 the banner lost its shapes; the shade ramp must stay")
	}
	if strings.Contains(v, "\x1b[") {
		t.Errorf("with NO_COLOR=1 the home screen still carries a colour escape: %.60q", v[strings.Index(v, "\x1b[")-20:])
	}
}

// TestBannerFitsTheWidth: the art picks the widest variant that fits, and
// no banner at all when the terminal is too narrow.
func TestBannerFitsTheWidth(t *testing.T) {
	for _, tc := range []struct {
		cols  int
		width string // substring of the generated var that must be in use
	}{
		{cols: 120, width: "banner88"},
		{cols: 80, width: "banner66"},
		{cols: 50, width: "banner44"},
		{cols: 40, width: ""},
	} {
		t.Run(fmt.Sprintf("%dcolumns", tc.cols), func(t *testing.T) {
			t.Setenv("NO_COLOR", "")
			m := NewHome(testSections(), testUsage, WithSize(tc.cols, 24), WithoutAnimation())
			hm := m.(*homeModel)
			if tc.width == "" {
				if hm.banner != nil {
					t.Fatalf("at %d columns there is art for %d columns; there must be none", tc.cols, len(hm.banner[0]))
				}
				return
			}
			if len(hm.banner) == 0 {
				t.Fatalf("at %d columns the banner is missing", tc.cols)
			}
			if cells := len(decodeArt(t, hm.banner[:1])[0]); cells > tc.cols {
				t.Fatalf("the banner is %d columns wide, wider than the terminal", cells)
			}
		})
	}
}

// TestBannerAnimationReveals: the banner reveals itself row by row while
// the animation runs, and ends at the same frame the skipped animation
// shows.
func TestBannerAnimationReveals(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	animated := NewHome(testSections(), testUsage, WithSize(80, 24))
	animated.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	skipped := NewHome(testSections(), testUsage, WithSize(80, 24), WithoutAnimation())
	skipped.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if animated.View() == skipped.View() {
		t.Fatal("the reveal shows the whole banner at once; the animation does nothing")
	}
	for i := 0; i < 64; i++ {
		animated.Update(bannerTick{})
		if animated.View() == skipped.View() {
			return
		}
	}
	t.Fatal("the reveal never reaches the full banner")
}

// TestShortcutSelectsRowAndShowsUsage: the numeric shortcut of a row opens
// its usage line, obtained through the usage function the cli package hands
// in, and esc returns to the home screen (S5, TUI-01 owns the row screens).
func TestShortcutSelectsRowAndShowsUsage(t *testing.T) {
	m := sizedHome(t)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	v := m.View()
	if !strings.Contains(v, "Uso: alicante cita [flags]") {
		t.Errorf("the shortcut 1 does not show the usage line of its row: %q", v)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if v := m.View(); !strings.Contains(v, "CITAS Y TRÁMITES") {
		t.Error("esc does not return to the home screen")
	}
}

// TestShortcutDigitsCommitOnEnter: a shortcut of two digits waits for
// Enter, so 3 and 30 never collide.
func TestShortcutDigitsCommitOnEnter(t *testing.T) {
	m := sizedHome(t)
	for _, r := range "24" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if v := m.View(); strings.Contains(v, "Uso:") {
		t.Error("a digit buffer opened a usage line without Enter")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if v := m.View(); !strings.Contains(v, "Uso: alicante bus") {
		t.Errorf("the shortcut 24 does not show the usage line of its row: %q", v)
	}
}

// TestHelpScreen: ? shows the help text with the keys of the footer, and
// esc returns to the home screen.
func TestHelpScreen(t *testing.T) {
	m := sizedHome(t)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	v := m.View()
	for _, want := range []string{"q", "esc", "buscar en todo", "ayuda"} {
		if !strings.Contains(v, want) {
			t.Errorf("the help screen does not mention %q", want)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if v := m.View(); !strings.Contains(v, "CITAS Y TRÁMITES") {
		t.Error("esc does not return from the help screen")
	}
}

// TestQAndEscQuit: q quits from any screen, and esc quits from the home.
// The last frame stays rendered after the quit, so the check is the model
// state, not an empty view.
func TestQAndEscQuit(t *testing.T) {
	m := sizedHome(t)
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("q did not quit: no command returned")
	}
	if hm, ok := m.(*homeModel); !ok || !hm.quitting {
		t.Error("q did not mark the home screen as quitting")
	}
	m = sizedHome(t)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if hm, ok := m.(*homeModel); !ok || !hm.quitting {
		t.Error("esc did not mark the home screen as quitting")
	}
}

// TestScrollKeysMoveTheBody: the index is longer than a screen, so the
// scroll keys move the body and the footer stays.
func TestScrollKeysMoveTheBody(t *testing.T) {
	m := sizedHome(t)
	before := m.View()
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	after := m.View()
	if before == after {
		t.Error("the scroll key did not move the body")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if v := m.View(); v != before {
		t.Error("scrolling back did not restore the body")
	}
}

// TestRevealIntervalIsShort: the reveal is short enough to see the whole
// drawing within a second.
func TestRevealIntervalIsShort(t *testing.T) {
	if revealInterval > 100*time.Millisecond {
		t.Fatalf("the reveal waits %s per row; it must stay short", revealInterval)
	}
}

// TestBannerArtGrowsWithTheTerminal: the widest generated variant that fits
// a terminal of exactly 88, 66 or 44 columns is that variant; a threshold one
// column higher would show a narrower drawing on a terminal wide enough for a
// bigger one.
func TestBannerArtGrowsWithTheTerminal(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, cols := range []int{88, 66, 44} {
		art := bannerArt(cols)
		if len(art) == 0 {
			t.Fatalf("no art at %d columns", cols)
		}
		if got := len([]rune(art[0])); got != cols {
			t.Errorf("art at %d columns is %d wide, want the %d-column variant", cols, got, cols)
		}
	}
}

// TestDigitsOnTheHelpScreenDoNotOpenARow: the digits are shortcuts of the
// index, so a digit typed while reading the help must not change the screen.
func TestDigitsOnTheHelpScreenDoNotOpenARow(t *testing.T) {
	m := sizedHome(t)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	for _, r := range "24" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if v := m.View(); strings.Contains(v, "Uso:") {
		t.Errorf("a digit typed on the help screen opened a usage line: %q", v)
	}
}

// decodeArt reads the colour art back into its cells: the glyph of each one
// with the foreground and the background in force.
func decodeArt(t *testing.T, art []string) [][]banner.CellArt {
	t.Helper()
	px := func(s string) color.RGBA {
		c := color.RGBA{A: 0xFF}
		if _, err := fmt.Sscanf(s, "%d;%d;%d", &c.R, &c.G, &c.B); err != nil {
			t.Fatalf("decoding the art: %q: %v", s, err)
		}
		return c
	}
	rows := make([][]banner.CellArt, 0, len(art))
	for _, line := range art {
		var row []banner.CellArt
		var fg, bg color.RGBA
		for i := 0; i < len(line); {
			if line[i] == '\x1b' {
				end := strings.IndexByte(line[i:], 'm')
				if end < 0 {
					t.Fatalf("decoding the art: unterminated escape in %q", line)
				}
				code := line[i+2 : i+end]
				switch {
				case code == "0":
					// end of the row colour state
				case strings.HasPrefix(code, "38;2;"):
					fg = px(code[len("38;2;"):])
				case strings.HasPrefix(code, "48;2;"):
					bg = px(code[len("48;2;"):])
				default:
					t.Fatalf("decoding the art: unknown escape %q", code)
				}
				i += end + 1
				continue
			}
			r, size := utf8.DecodeRuneInString(line[i:])
			cell := banner.CellArt{Glyph: r, FG: fg, BG: bg}
			if r == ' ' {
				cell.FG = bg // a blank cell is its background alone
			}
			row = append(row, cell)
			i += size
		}
		rows = append(rows, row)
	}
	return rows
}

// TestBannerArtIsTheSceneOfItsGrid: the colour art of every width is the
// scene of tools/drawbanner/banner drawn for that width (S14), cell by cell.
func TestBannerArtIsTheSceneOfItsGrid(t *testing.T) {
	for _, g := range banner.Grids {
		t.Run(fmt.Sprintf("%dcolumns", g.Cols), func(t *testing.T) {
			got, want := decodeArt(t, colourOf(g.Cols)), banner.Art(g)
			if len(got) != len(want) {
				t.Fatalf("the art has %d rows, want %d", len(got), len(want))
			}
			for y := range want {
				if !slices.Equal(got[y], want[y]) {
					t.Errorf("row %d of the art is not the scene; run go generate ./internal/tui", y)
				}
			}
		})
	}
}

// TestPlainArtTellsTheColoursApart: without colour the three bands of the
// mosaic still read as three different shades.
func TestPlainArtTellsTheColoursApart(t *testing.T) {
	art := bannerPlain88
	for _, c := range []struct {
		name string
		x, y int
		want rune
	}{
		{"blue", 5, 3, ' '}, {"pink", 16, 3, '▒'}, {"cream", 5, 6, '▓'},
	} {
		if got := []rune(art[c.y])[c.x]; got != c.want {
			t.Errorf("the %s band is shaded %q, want %q", c.name, got, c.want)
		}
	}
}

// TestBannerPlainIsTheSameDrawing: the plain variant of every width carries
// the same shapes as the drawing: one shade character per cell, by the
// luminance of the two pixels it covers, with no colour escape at all.
func TestBannerPlainIsTheSameDrawing(t *testing.T) {
	// The shade ramp of the generator, from empty ground to full block.
	ramp := []rune{' ', '░', '▒', '▓', '█'}
	plain := map[int][]string{44: bannerPlain44, 66: bannerPlain66, 88: bannerPlain88}
	luma := func(c color.RGBA) int { return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000 }
	for _, g := range banner.Grids {
		t.Run(fmt.Sprintf("%dcolumns", g.Cols), func(t *testing.T) {
			art := plain[g.Cols]
			if len(art) != g.Rows/2 {
				t.Fatalf("the plain art has %d rows, want %d", len(art), g.Rows/2)
			}
			img := banner.Draw(g.Cols, g.Rows)
			for y, line := range art {
				want := make([]rune, g.Cols)
				for x := range want {
					want[x] = ramp[(luma(img.RGBAAt(x, 2*y))+luma(img.RGBAAt(x, 2*y+1)))/2*(len(ramp)-1)/255]
				}
				if line != string(want) {
					t.Errorf("row %d is %q, want %q", y, line, string(want))
				}
			}
		})
	}
}

// colourOf returns the colour art of a width.
func colourOf(cols int) []string {
	switch cols {
	case 88:
		return banner88
	case 66:
		return banner66
	default:
		return banner44
	}
}
