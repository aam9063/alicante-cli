package banner

import "image/color"

// A character cell is matched on a grid of CellW by CellH dots, the finest
// step the block elements of Unicode can express: an eighth of the cell.
const (
	CellW = 8
	CellH = 16
)

// CellArt is one character cell of the terminal art. Blank cells are one
// flat colour, the background.
type CellArt struct {
	Glyph  rune
	FG, BG color.RGBA
}

// The glyphs the art is built from: lower eighths, left eighths and
// quadrants. They all live in the Block Elements range of Unicode, which
// terminals draw themselves; the finer sextants are left out because a font
// without them shows an empty box.
var (
	lowerEighths = []rune("▁▂▃▄▅▆▇")
	leftEighths  = []rune("▏▎▍▌▋▊▉")
	// quadrants are indexed by the bits of the quarters they fill, minus
	// one: 1 upper left, 2 upper right, 4 lower left, 8 lower right.
	quadrants = []rune("▘▝▀▖▌▞▛▗▚▐▜▄▙▟")
)

// mask is the dots of a cell a glyph fills with the foreground.
type mask [CellH][CellW]bool

// glyph is a character with its mask.
type glyph struct {
	char rune
	mask mask
}

var glyphs = buildGlyphs()

func buildGlyphs() []glyph {
	var out []glyph
	add := func(char rune, filled func(x, y int) bool) {
		g := glyph{char: char}
		for y := range g.mask {
			for x := range g.mask[y] {
				g.mask[y][x] = filled(x, y)
			}
		}
		out = append(out, g)
	}
	for i, char := range lowerEighths {
		add(char, func(_, y int) bool { return y >= CellH-(i+1)*CellH/8 })
	}
	for i, char := range leftEighths {
		add(char, func(x, _ int) bool { return x < (i+1)*CellW/8 })
	}
	for i, char := range quadrants {
		add(char, func(x, y int) bool {
			return (i+1)>>(y/(CellH/2)*2+x/(CellW/2))&1 == 1
		})
	}
	return out
}

// Filled reports whether a glyph of the art paints the dot (x, y) of its cell
// with the foreground. Any other character, the blank included, paints none.
func Filled(char rune, x, y int) bool {
	for i := range glyphs {
		if glyphs[i].char == char {
			return glyphs[i].mask[y][x]
		}
	}
	return false
}

// Art renders the scene for a terminal: every cell takes the glyph whose
// shape follows the edge that crosses it, in the two main colours of the
// cell. The colours are never blended, so the edges stay sharp.
func Art(g Grid) [][]CellArt {
	art := make([][]CellArt, g.Rows/2)
	for row := range art {
		art[row] = make([]CellArt, g.Cols)
		for col := range art[row] {
			art[row][col] = matchCell(float64(g.Rows)/4, col, row)
		}
	}
	return art
}

// matchCell picks the glyph and the colours of one cell: the pair that
// leaves the fewest dots in the wrong colour.
func matchCell(radius float64, col, row int) CellArt {
	palette := [...]color.RGBA{Cream, Blue, Pink}
	var dots [CellH][CellW]color.RGBA
	count := map[color.RGBA]int{}
	for y := range dots {
		for x := range dots[y] {
			c := BandAt(radius, float64(col)+(float64(x)+0.5)/CellW, float64(row*2)+(float64(y)+0.5)/CellW)
			dots[y][x] = c
			count[c]++
		}
	}
	main := palette[0]
	for _, c := range palette[1:] {
		if count[c] > count[main] {
			main = c
		}
	}
	best := CellArt{Glyph: ' ', FG: main, BG: main}
	fewest := CellW*CellH - count[main]
	for _, other := range palette {
		if other == main || count[other] == 0 {
			continue
		}
		for i := range glyphs {
			for _, pair := range [2][2]color.RGBA{{main, other}, {other, main}} {
				wrong := 0
				for y := range dots {
					for x := range dots[y] {
						want := pair[1]
						if glyphs[i].mask[y][x] {
							want = pair[0]
						}
						if dots[y][x] != want {
							wrong++
						}
					}
				}
				if wrong < fewest {
					fewest = wrong
					best = CellArt{Glyph: glyphs[i].char, FG: pair[0], BG: pair[1]}
				}
			}
		}
	}
	return best
}
