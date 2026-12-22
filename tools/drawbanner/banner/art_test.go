package banner

import (
	"fmt"
	"testing"
)

// TestFilledMatchesTheShapeOfTheGlyph pins the masks of one glyph of each
// family against what Unicode says it fills.
func TestFilledMatchesTheShapeOfTheGlyph(t *testing.T) {
	for _, c := range []struct {
		char rune
		x, y int
		want bool
	}{
		{'▂', 0, 11, false}, {'▂', 0, 12, true},
		{'▊', 5, 0, true}, {'▊', 6, 0, false},
		{'▚', 0, 0, true}, {'▚', 7, 0, false}, {'▚', 0, 15, false}, {'▚', 7, 15, true},
		{'▙', 0, 0, true}, {'▙', 7, 0, false}, {'▙', 0, 15, true}, {'▙', 7, 15, true},
		{'▀', 0, 7, true}, {'▀', 0, 8, false},
		{' ', 0, 0, false},
	} {
		if got := Filled(c.char, c.x, c.y); got != c.want {
			t.Errorf("Filled(%q, %d, %d) = %v, want %v", c.char, c.x, c.y, got, c.want)
		}
	}
}

// TestArtFollowsTheCurves: at every width the art paints almost every dot in
// the colour of the scene, and only with colours of the palette.
func TestArtFollowsTheCurves(t *testing.T) {
	for _, g := range Grids {
		t.Run(fmt.Sprintf("%dcolumns", g.Cols), func(t *testing.T) {
			art := Art(g)
			if len(art) != g.Rows/2 || len(art[0]) != g.Cols {
				t.Fatalf("the art is %dx%d, want %dx%d", len(art[0]), len(art), g.Cols, g.Rows/2)
			}
			wrong := 0
			for row := range art {
				for col, cell := range art[row] {
					for y := 0; y < CellH; y++ {
						for x := 0; x < CellW; x++ {
							got := cell.BG
							if Filled(cell.Glyph, x, y) {
								got = cell.FG
							}
							if got != Blue && got != Cream && got != Pink {
								t.Fatalf("cell (%d, %d) uses %v, out of the palette", col, row, got)
							}
							if got != BandAt(float64(g.Rows)/4, float64(col)+(float64(x)+0.5)/CellW, float64(row*2)+(float64(y)+0.5)/CellW) {
								wrong++
							}
						}
					}
				}
			}
			share := 100 * float64(wrong) / float64(g.Cols*g.Rows/2*CellW*CellH)
			t.Logf("%.2f%% of the dots are off", share)
			if share > 5 {
				t.Errorf("%.2f%% of the dots miss the scene, want 5%% at most", share)
			}
		})
	}
}
