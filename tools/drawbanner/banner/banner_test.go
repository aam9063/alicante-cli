package banner

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

// grids are the cell grids the banner is rendered on: the reference drawing
// and the grid of each terminal width (tools/img2blocks derives the art of
// 44, 66 and 88 columns from exactly these grids).
var grids = [][3]int{
	{RefCols, RefRows, Cell},
	{44, 11, 1},
	{66, 17, 1},
	{88, 22, 1},
}

// pixel returns the RGBA colour of one pixel of the drawing.
func pixel(t *testing.T, img *image.RGBA, x, y int) color.RGBA {
	t.Helper()
	return color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
}

// TestDrawIsDeterministic: the banner is drawn from fixed geometry and a
// seeded star field, so the same grid always produces the same image (D-15:
// nothing is random that is not seeded fixed).
func TestDrawIsDeterministic(t *testing.T) {
	for _, g := range grids {
		first := Draw(g[0], g[1], g[2])
		second := Draw(g[0], g[1], g[2])
		if first.Bounds() != second.Bounds() {
			t.Fatalf("bounds differ for %v", g)
		}
		for y := first.Rect.Min.Y; y < first.Rect.Max.Y; y++ {
			for x := first.Rect.Min.X; x < first.Rect.Max.X; x++ {
				if first.At(x, y) != second.At(x, y) {
					t.Fatalf("grid %v: two draws differ at (%d, %d)", g, x, y)
				}
			}
		}
	}
}

// isNight reports whether a pixel belongs to the night sky: dark and
// blue-led, never one of the bright elements (star, moon, tiles).
func isNight(c color.RGBA) bool {
	return c.R < 100 && c.G < 110 && c.B < 150 && c.B > c.R
}

// isMosaic reports whether a pixel is one of the three colours of the
// Explanada tiles: red, cream or dark blue.
func isMosaic(c color.RGBA) bool {
	return c == red || c == cream || c == deepBlue
}

// isStone reports whether a pixel belongs to the silhouette: the hill body
// or the castle outline on its ridge.
func isStone(c color.RGBA) bool {
	return c == hillCol || c == castleCol
}

// TestReferenceMotif: night sky at the top, the Benacantil with the outline
// of the Santa Bárbara castle on its ridge behind, and the wavy mosaic of
// the Explanada in the foreground (D-15).
func TestReferenceMotif(t *testing.T) {
	img := DrawReference()
	if c := pixel(t, img, 2, 2); !isNight(c) {
		t.Errorf("the top-left corner is %v, want night sky", c)
	}
	if c := pixel(t, img, RefCols*Cell/2, (RefRows-2)*Cell); !isMosaic(c) {
		t.Errorf("the foreground is %v, want a tile colour of the Explanada", c)
	}
	// The peak of the Benacantil sits around 57 % of the width; its body
	// rises well over half the sky above the mosaic.
	if c := pixel(t, img, Cell*100+2, Cell*20+2); !isStone(c) {
		t.Errorf("the hill body at the peak is %v, want the silhouette", c)
	}
	// The castle wall and its merlons sit above the ridge, in a lighter
	// stone against the sky.
	if c := pixel(t, img, Cell*88+2, Cell*12+2); c != castleCol {
		t.Errorf("the castle outline is %v, want %v", c, castleCol)
	}
}

// TestReferenceMosaicWaves: the bands of the mosaic undulate, so the same
// band colour does not start at the same row on every column.
func TestReferenceMosaicWaves(t *testing.T) {
	img := DrawReference()
	row := Cell * (mosaicLine + 2)
	same := true
	for x := Cell; x < RefCols*Cell-Cell; x += Cell {
		if pixel(t, img, x, row) != pixel(t, img, 0, row) {
			same = false
			break
		}
	}
	if same {
		t.Fatal("the mosaic band is a straight line: the tiles do not undulate")
	}
}

// TestSceneMatchesTheReferencePNG: the committed reference drawing is
// exactly this scene on the reference grid, cell by cell. It is the chain
// that makes the terminal art and the PNG two renderings of the same
// drawing: the art of every width is checked against the scene, and the
// scene is checked against the PNG here.
func TestSceneMatchesTheReferencePNG(t *testing.T) {
	f, err := os.Open("../../../assets/banner/banner.png")
	if err != nil {
		t.Fatalf("opening the reference drawing: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decoding the reference drawing: %v", err)
	}
	want := DrawReference()
	if img.Bounds() != want.Bounds() {
		t.Fatalf("the reference drawing is %v, want %v", img.Bounds(), want.Bounds())
	}
	stars := starField(RefCols, RefRows)
	for cy := 0; cy < RefRows; cy++ {
		for cx := 0; cx < RefCols; cx++ {
			expect := ColorAt(RefCols, RefRows, cx, cy, stars)
			for dy := 0; dy < Cell; dy++ {
				for dx := 0; dx < Cell; dx++ {
					got := color.RGBAModel.Convert(img.At(cx*Cell+dx, cy*Cell+dy)).(color.RGBA)
					if got != expect {
						t.Fatalf("the reference drawing at cell (%d, %d) pixel (+%d, +%d) is %v, want %v", cx, cy, dx, dy, got, expect)
					}
				}
			}
		}
	}
}

// TestSceneUndulatesAtEveryWidth: the mosaic of every terminal grid
// undulates like the drawing: along a row of tiles the colour changes with
// the column, so the bands stay waves instead of straight bars at 44, 66
// and 88 columns.
func TestSceneUndulatesAtEveryWidth(t *testing.T) {
	for _, g := range grids[1:] {
		cols, rows := g[0], g[1]
		stars := starField(cols, rows)
		row := mosaicLine*rows/RefRows + 2
		classes := map[color.RGBA]int{red: 0, cream: 1, deepBlue: 2}
		first := classes[ColorAt(cols, rows, 0, row, stars)]
		changed := false
		for cx := 1; cx < cols && !changed; cx++ {
			if classes[ColorAt(cols, rows, cx, row, stars)] != first {
				changed = true
			}
		}
		if !changed {
			t.Fatalf("at %d columns the mosaic row %d is one flat colour: the bands do not undulate", cols, row)
		}
	}
}

// TestSceneKeepsItsMotifAtEveryWidth: the silhouette with its castle, the
// moon and the stars survive on the grid of every terminal width, one cell
// of the grid per element where the width allows them.
func TestSceneKeepsItsMotifAtEveryWidth(t *testing.T) {
	for _, g := range grids[1:] {
		cols, rows := g[0], g[1]
		stars := starField(cols, rows)
		var castle, moon, star int
		for cy := 0; cy < rows; cy++ {
			for cx := 0; cx < cols; cx++ {
				c := ColorAt(cols, rows, cx, cy, stars)
				switch {
				case c == castleCol:
					castle++
				case c == moonCol:
					moon++
				case c == starCol:
					star++
				}
			}
		}
		if castle == 0 {
			t.Errorf("at %d columns the castle outline disappeared", cols)
		}
		if moon == 0 {
			t.Errorf("at %d columns the moon disappeared", cols)
		}
		if star < 2 {
			t.Errorf("at %d columns only %d stars survive, want at least 2", cols, star)
		}
	}
}
