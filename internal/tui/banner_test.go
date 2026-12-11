package tui

// This file pins the behaviours of the banner and the home screen that
// AGENTS.md §5.1 makes hard: the letters of the name are fixed, the banner
// is absent with ALICANTE_NO_BANNER=1, NO_COLOR=1 drops the colour, the
// animation of the reveal can be skipped, and the art of every width is
// faithful to the drawing (S14: the art is the scene drawn on the grid that
// width shares with the terminal, with no bars, no chevrones and no lost
// stars).

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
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
	if !strings.Contains(v, "▀") {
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
	for _, art := range []string{"▀", "▄", "█", "░", "▒", "▓"} {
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
			// The row is cell characters plus its colour escapes; the visible
			// width is the number of cells.
			if cells := strings.Count(hm.banner[0], "▀"); cells > tc.cols {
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

// artGridRows is the height of the drawing grid of an art width, in cell
// rows: a fourth of the width, rounded — 44 columns from 11 rows, 66 from
// 17 and 88 from 22. The art derives from the scene drawn on exactly this
// grid, one pixel per cell, so it must be this tall.
func artGridRows(cols int) int {
	return (11*cols + 22) / 44
}

// pixel is one colour of the art, as a channel triple.
type pixel = [3]uint8

// tileRed, tileCream and tileDeepBlue are the three colours of the tiles of
// the Explanada, and starPixel is the colour of a star: the palette the
// drawing paints the mosaic and the sky with.
var (
	tileRed      = pixel{178, 52, 53}
	tileCream    = pixel{240, 227, 196}
	tileDeepBlue = pixel{27, 42, 94}
	starPixel    = pixel{214, 220, 240}
)

// decodeArt reads the colour art back into pixel rows: every cell is an
// upper half block whose foreground is the pixel above and whose background
// is the pixel below, so one text row carries two rows of the drawing.
func decodeArt(t *testing.T, art []string) [][]pixel {
	t.Helper()
	px := func(s string) pixel {
		var r, g, b int
		if _, err := fmt.Sscanf(s, "%d;%d;%d", &r, &g, &b); err != nil {
			t.Fatalf("decoding the art: %q: %v", s, err)
		}
		return pixel{uint8(r), uint8(g), uint8(b)}
	}
	rows := make([][]pixel, 0, 2*len(art))
	for _, line := range art {
		top := make([]pixel, 0, len(line))
		bottom := make([]pixel, 0, len(line))
		var fg, bg pixel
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
			if r != '▀' {
				t.Fatalf("decoding the art: %q is not an upper half block", line[i:i+size])
			}
			top = append(top, fg)
			bottom = append(bottom, bg)
			i += size
		}
		rows = append(rows, top, bottom)
	}
	return rows
}

// sceneArt is the colour the scene paints the cell (x, y) of the grid of
// that width with — the drawing the art of that width derives from.
func sceneArt(cols, x, y int) pixel {
	rows := artGridRows(cols)
	if y > rows-1 {
		y = rows - 1 // the bottom pixel of the last text row repeats the last row
	}
	stars := banner.StarField(cols, rows)
	c := banner.ColorAt(cols, rows, x, y, stars)
	return pixel{c.R, c.G, c.B}
}

// checkArtIsTheScene pins one width's colour art against the scene of
// tools/drawbanner/banner on the grid that width shares with the terminal
// (S14): the top pixel of every cell is the foreground, the bottom one the
// background, and nothing is resampled.
func checkArtIsTheScene(t *testing.T, cols int, colour []string) {
	t.Helper()
	rows := artGridRows(cols)
	if got := len(colour); got != (rows+1)/2 {
		t.Fatalf("the art of %d columns has %d text rows, want %d (grid of %d rows)", cols, got, (rows+1)/2, rows)
	}
	got := decodeArt(t, colour)
	for y := 0; y < len(got); y++ {
		if len(got[y]) != cols {
			t.Fatalf("the art of %d columns has a row of %d cells", cols, len(got[y]))
		}
		for x := 0; x < cols; x++ {
			if want := sceneArt(cols, x, y); got[y][x] != want {
				t.Fatalf("the art of %d columns at pixel (%d, %d) is %v, want %v", cols, x, y, got[y][x], want)
			}
		}
	}
}

// TestBannerArtIsTheSceneOfItsGrid: the colour art of every width is the
// scene of tools/drawbanner/banner drawn on the grid that width shares with
// the terminal (S14), pixel for pixel: the top pixel of every cell is the
// foreground, the bottom one the background, and nothing is resampled.
func TestBannerArtIsTheSceneOfItsGrid(t *testing.T) {
	for _, c := range []struct {
		cols   int
		colour []string
	}{
		{44, banner44}, {66, banner66}, {88, banner88},
	} {
		t.Run(fmt.Sprintf("%dcolumns", c.cols), func(t *testing.T) {
			checkArtIsTheScene(t, c.cols, c.colour)
		})
	}
}

// TestBannerPlainIsTheSameDrawing: the plain variant of every width carries
// the same shapes as the colour art — one shade character per cell, by the
// luminance of the two pixels it covers, with no colour escape at all.
func TestBannerPlainIsTheSameDrawing(t *testing.T) {
	// The shade ramp of the generator, from empty ground to full block.
	ramp := []rune{' ', '░', '▒', '▓', '█'}
	for _, c := range []struct {
		cols  int
		plain []string
	}{
		{44, bannerPlain44}, {66, bannerPlain66}, {88, bannerPlain88},
	} {
		t.Run(fmt.Sprintf("%dcolumns", c.cols), func(t *testing.T) {
			got := decodeArt(t, colourOf(c.cols))
			if len(c.plain) != len(got)/2 {
				t.Fatalf("the plain art of %d columns has %d rows, want %d", c.cols, len(c.plain), len(got)/2)
			}
			for r, line := range c.plain {
				if strings.ContainsRune(line, '\x1b') {
					t.Fatalf("the plain art of %d columns carries a colour escape in row %d", c.cols, r)
				}
				if got := utf8.RuneCountInString(line); got != c.cols {
					t.Fatalf("the plain art of %d columns has a row of %d cells", c.cols, got)
				}
				for x := 0; x < c.cols; x++ {
					top, bottom := got[2*r][x], got[2*r+1][x]
					luma := func(c pixel) int { return (299*int(c[0]) + 587*int(c[1]) + 114*int(c[2])) / 1000 }
					want := ramp[(luma(top)+luma(bottom))/2*(len(ramp)-1)/255]
					if have := []rune(line)[x]; have != want {
						t.Fatalf("the plain art of %d columns at cell (%d, %d) is %q, want %q", c.cols, x, r, have, want)
					}
				}
			}
		})
	}
}

// colourOf returns the colour art of a width, the rows the plain variant
// must agree with.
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

// waveTile is the tile of the Explanada that the drawing paints at the
// position (u, v) of the reference grid: bands of red, cream and dark blue
// that undulate with the column, re-derived here from the documented wave
// (tools/drawbanner/banner) so the art of every width is pinned to the
// drawing itself, not to the code that renders it. 0 red, 1 cream,
// 2 dark blue.
func waveTile(cols, rows, x, y int) int {
	u := float64(x) * 176 / float64(cols)
	v := float64(y) * 44 / float64(rows)
	// The drawing's wave, at the amplitude the scene documents for this grid:
	// a whole band at the reference drawing and half a band on a coarser one.
	amplitude := 4.0
	if rows < 44 {
		amplitude = 3
	}
	wave := int(amplitude / 4 * (2.5*math.Sin(u*2*math.Pi/56) + 1.5*math.Sin(u*2*math.Pi/23+1.3)))
	band := int((v + float64(wave)) / 4)
	return ((band % 3) + 3) % 3
}

// wavePalette is the colour of each tile class of the wave.
var wavePalette = [3]pixel{tileRed, tileCream, tileDeepBlue}

// TestBannerMosaicFollowsTheDrawing: in the region of the mosaic, every
// pixel of the art of every width is exactly the tile the wave of the
// drawing paints at that position of the grid the width shares with the
// terminal (S14). The bands of the drawing are continuous waves, so an art
// built this way cannot show them as vertical bars or chevrones: any bar,
// chevron or broken band is a pixel that disagrees with the wave.
func TestBannerMosaicFollowsTheDrawing(t *testing.T) {
	for _, c := range []struct {
		cols   int
		colour []string
	}{
		{44, banner44}, {66, banner66}, {88, banner88},
	} {
		t.Run(fmt.Sprintf("%dcolumns", c.cols), func(t *testing.T) {
			rows := artGridRows(c.cols)
			got := decodeArt(t, c.colour)
			// The mosaic starts at the row whose top edge reaches the
			// mosaic line of the reference grid (27 of 44 rows).
			firstMosaic := (27*rows + 43) / 44
			for y := firstMosaic; y < len(got); y++ {
				for x := 0; x < c.cols; x++ {
					want := wavePalette[waveTile(c.cols, rows, x, min(y, rows-1))]
					if got[y][x] != want {
						t.Fatalf("the mosaic of %d columns at pixel (%d, %d) is %v, want the tile %v of the drawing", c.cols, x, y, got[y][x], want)
					}
				}
			}
		})
	}
}

// starsIn counts the stars the colour art of a width shows, one cell of the
// grid per star wherever the width allows it (S14).
func starsIn(t *testing.T, colour []string) int {
	t.Helper()
	rows := decodeArt(t, colour)
	got := 0
	for _, row := range rows {
		for _, px := range row {
			if px == starPixel {
				got++
			}
		}
	}
	return got
}

// TestBannerStarsSurvive: the stars of the drawing survive in the art of
// every width, one cell of the grid per star wherever the width allows them
// (S14).
func TestBannerStarsSurvive(t *testing.T) {
	for _, c := range []struct {
		cols int
		want int
	}{
		{44, 2}, {66, 6}, {88, 10},
	} {
		t.Run(fmt.Sprintf("%dcolumns", c.cols), func(t *testing.T) {
			if got := starsIn(t, colourOf(c.cols)); got < c.want {
				t.Errorf("the art of %d columns shows %d stars, want at least %d", c.cols, got, c.want)
			}
		})
	}
}

// allTiles reports whether every pixel of a row is a tile of the mosaic.
func allTiles(row []pixel) bool {
	for _, p := range row {
		if p != tileRed && p != tileCream && p != tileDeepBlue {
			return false
		}
	}
	return true
}

// TestBannerMosaicReadsAsBands pins the mosaic as bands, not as a checkerboard
// of tiles (S14). The drawing tessellates its mosaic, which reads as bands only
// on the reference grid where a band is four pixels tall; on the grids of the
// home screen a band is one or two rows, and if the wave that moves it is as
// tall as the band, a row alternates colour every couple of cells and the
// Explanada turns into noise. A row may only change colour where a band
// boundary crosses it, so the changes stay few and the bands stay bands.
func TestBannerMosaicReadsAsBands(t *testing.T) {
	for _, cols := range []int{44, 66, 88} {
		grid := decodeArt(t, colourOf(cols))
		rows := 0
		for y, row := range grid {
			if !allTiles(row) {
				continue
			}
			rows++
			changes := 0
			for x := 1; x < len(row); x++ {
				if row[x] != row[x-1] {
					changes++
				}
			}
			if changes > 10 {
				t.Errorf("%d columns: mosaic pixel row %d changes colour %d times across %d cells: that is tiles, not bands",
					cols, y, changes, len(row))
			}
		}
		if rows < 2 {
			t.Fatalf("%d columns: the art has %d mosaic rows, want the mosaic of the drawing", cols, rows)
		}
	}
}
