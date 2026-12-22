package banner

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"testing"
)

// TestDrawIsDeterministic: the banner is pure geometry, so the same grid
// always produces the same image (D-15).
func TestDrawIsDeterministic(t *testing.T) {
	for _, g := range Grids {
		if !bytes.Equal(Draw(g.Cols, g.Rows).Pix, Draw(g.Cols, g.Rows).Pix) {
			t.Fatalf("two draws of the grid %v differ", g)
		}
	}
}

// TestBandsAreChainedHalfCircles pins the pattern at hand-computed points,
// for half circles of radius 10: the first column hangs its crescents, the
// second one raises them, and the bands follow blue, cream, pink, cream.
func TestBandsAreChainedHalfCircles(t *testing.T) {
	for _, c := range []struct {
		name string
		x, y float64
		want color.RGBA
	}{
		{"inside the hanging cream disc", 10, 5, Cream},
		{"blue crescent at its lowest", 10, 15, Blue},
		{"cream under the blue crescent", 10, 25, Cream},
		{"pink crescent at its lowest", 10, 35, Pink},
		{"the band is higher at the side of the column", 0.1, 5, Blue},
		{"rising cream over the pink", 30, 5, Cream},
		{"rising pink at its highest", 30, 15, Pink},
		{"rising cream under the pink", 30, 25, Cream},
		{"rising blue at its highest", 30, 35, Blue},
		{"blue left of a joint", 19.99, 5, Blue},
		{"blue right of a joint", 20.01, 5, Blue},
		{"one wave to the right", 50, 15, Blue},
		{"one repeat below", 10, 55, Blue},
	} {
		if got := BandAt(10, c.x, c.y); got != c.want {
			t.Errorf("%s: (%v, %v) is %v, want %v", c.name, c.x, c.y, got, c.want)
		}
	}
}

// TestEveryGridShowsTheWholePalette: each terminal grid keeps solid cells of
// the three colours, an even number of rows and crescents that point down in
// one column and up in the next.
func TestEveryGridShowsTheWholePalette(t *testing.T) {
	for _, g := range Grids {
		t.Run(fmt.Sprintf("%dcolumns", g.Cols), func(t *testing.T) {
			if g.Rows%2 != 0 {
				t.Errorf("the grid has %d rows; a character cell carries two", g.Rows)
			}
			img := Draw(g.Cols, g.Rows)
			solid := map[color.RGBA]int{}
			for y := 0; y < g.Rows; y++ {
				for x := 0; x < g.Cols; x++ {
					solid[img.RGBAAt(x, y)]++
				}
			}
			for _, c := range []color.RGBA{Blue, Cream, Pink} {
				if solid[c] < g.Cols {
					t.Errorf("only %d solid cells of %v; the band is lost in the blend", solid[c], c)
				}
			}
			radius := g.Rows / 4
			if c := img.RGBAAt(radius, g.Rows-1-radius/2); c != Pink {
				t.Errorf("the bottom of the first column is %v, want the pink crescent", c)
			}
			if c := img.RGBAAt(g.Rows*3/4, g.Rows-1); c != Blue {
				t.Errorf("the bottom of the second column is %v, want the blue crescent", c)
			}
		})
	}
}

// TestSceneMatchesTheReferencePNG: the committed reference drawing is exactly
// this scene on the reference grid.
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
	for y := 0; y < want.Rect.Dy(); y++ {
		for x := 0; x < want.Rect.Dx(); x++ {
			if got := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA); got != want.RGBAAt(x, y) {
				t.Fatalf("the reference drawing at (%d, %d) is %v, want %v", x, y, got, want.RGBAAt(x, y))
			}
		}
	}
}
