// Package banner draws the banner of alicante-cli (UX-01, D-15): the night
// sky over Alicante, the silhouette of the Benacantil with the outline of
// the Santa Bárbara castle on its ridge, and the wavy mosaic of the
// Explanada in the foreground, in a pixel-art style.
//
// The scene is defined once, on the cell grid of the reference drawing
// (RefCols by RefRows cells), and every rendering evaluates it on its own
// grid: tools/drawbanner rasterises it at the reference grid into
// assets/banner/banner.png, and tools/img2blocks rasterises it at the cell
// grid of each terminal width (44, 66 and 88 columns), so the art and the
// drawing always share a grid and nothing is ever resampled blindly. The
// only "randomness" (the stars) comes from a fixed seed, so every drawing
// is deterministic (D-15).
package banner

import (
	"image"
	"image/color"
	"math"
)

// Reference grid of the drawing: the scene is designed on RefCols by
// RefRows cells, and the PNG rasterises each cell into Cell by Cell pixels.
const (
	RefCols = 176
	RefRows = 44
	Cell    = 4
	// mosaicLine is the first reference row of the Explanada mosaic:
	// everything at or under it is foreground tiles.
	mosaicLine = 27
	// starLine bounds the stretch of sky the stars live in, above it.
	starLine = mosaicLine - 4
	// moonX, moonY and moonR place the moon on the night sky, in
	// reference cells.
	moonX, moonY, moonR = 30, 6, 3
	// castleStart and castleEnd bound the stretch of ridge that carries
	// the outline of the Santa Bárbara castle, in reference cells.
	castleStart, castleEnd = 88, 112
)

// Palette: night over Alicante. The mosaic repeats red, cream and dark
// blue, the colours of the real tiles of the Explanada.
var (
	skyTop    = color.RGBA{R: 10, G: 15, B: 44, A: 0xFF}
	skyBottom = color.RGBA{R: 36, G: 50, B: 108, A: 0xFF}
	hillCol   = color.RGBA{R: 13, G: 17, B: 40, A: 0xFF}
	castleCol = color.RGBA{R: 28, G: 34, B: 66, A: 0xFF}
	red       = color.RGBA{R: 178, G: 52, B: 53, A: 0xFF}
	cream     = color.RGBA{R: 240, G: 227, B: 196, A: 0xFF}
	deepBlue  = color.RGBA{R: 27, G: 42, B: 94, A: 0xFF}
	starCol   = color.RGBA{R: 214, G: 220, B: 240, A: 0xFF}
	moonCol   = color.RGBA{R: 230, G: 226, B: 210, A: 0xFF}
)

// Draw renders the scene on a grid of cols by rows cells, with cell pixels
// per cell side (cell 1 gives one pixel per cell, the grid of the terminal
// art; the reference PNG uses RefCols, RefRows and Cell). The same run
// always produces the same image.
func Draw(cols, rows, cell int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, cols*cell, rows*cell))
	stars := starField(cols, rows)
	for cy := 0; cy < rows; cy++ {
		for cx := 0; cx < cols; cx++ {
			fill(img, cx, cy, cell, ColorAt(cols, rows, cx, cy, stars))
		}
	}
	return img
}

// fill paints one cell of the grid, cell pixels on a side, in one flat
// colour.
func fill(img *image.RGBA, cx, cy, cell int, c color.RGBA) {
	for dy := 0; dy < cell; dy++ {
		for dx := 0; dx < cell; dx++ {
			img.Set(cx*cell+dx, cy*cell+dy, c)
		}
	}
}

// ColorAt decides the colour of one cell of a cols by rows grid: foreground
// mosaic first, then the silhouette with its castle, then the sky with the
// moon and the stars. The position of the cell is carried in reference
// coordinates (u = cx*RefCols/cols, v = cy*RefRows/rows), so every grid
// evaluates the same scene and only its resolution changes.
func ColorAt(cols, rows, cx, cy int, stars map[[2]int]bool) color.RGBA {
	u := float64(cx) * RefCols / float64(cols)
	v := float64(cy) * RefRows / float64(rows)
	top := hillTopRow(cols, rows, cx)
	if v >= mosaicLine {
		return mosaic(rows, u, v)
	}
	if cx >= castleStartGrid(cols) && cx < castleEndGrid(cols) {
		if cy == top-1 {
			return castleCol // the wall above the ridge
		}
		if cy == top-2 && (cx-castleStartGrid(cols))%2 == 0 {
			return castleCol // a merlon of the outline
		}
	}
	if cy >= top {
		return hillCol
	}
	return sky(cols, rows, cx, cy, stars)
}

// DrawReference renders the reference drawing: the scene on the RefCols by
// RefRows grid, Cell pixels per cell. tools/drawbanner writes it as
// assets/banner/banner.png.
func DrawReference() *image.RGBA {
	return Draw(RefCols, RefRows, Cell)
}

// StarField computes the stars of a cols by rows grid, for callers that
// want the scene colour of single cells without drawing the whole image.
func StarField(cols, rows int) map[[2]int]bool {
	return starField(cols, rows)
}

// mosaic picks the colour of a tile: bands of red, cream and dark blue that
// undulate with the position of the column, like the real mosaic of the
// Explanada. The bands are four reference cells thick and the wave lives in
// reference cells, so the bands keep their place and their period at every
// grid.
//
// The amplitude is the one thing that has to follow the grid: at the reference
// drawing four reference cells are four pixels, but on a coarse grid they are
// one pixel row, and a wave as tall as the band it moves turns every band into
// a zigzag of single cells — a checkerboard of tiles instead of a band. The
// amplitude therefore shrinks with the rows of the grid, so a coarse grid
// undulates by about a row and the bands stay bands.
func mosaic(rows int, u, v float64) color.RGBA {
	// The amplitude is a whole band at the reference drawing, where a band is
	// four pixels tall, and three quarters of a band on any coarser grid: there
	// a band is one or two rows, and a wave as tall as the band it moves turns
	// every row into a zigzag of single tiles instead of a band, while a
	// shorter one leaves the rows flat and forgets the wave.
	amplitude := 4.0
	if rows < RefRows {
		amplitude = 3
	}
	// Truncated, not rounded: at the reference grid this is the integer wave
	// the drawing has always used, so the master PNG cannot drift.
	wave := math.Trunc(amplitude / 4 * (2.5*math.Sin(u*2*math.Pi/56) +
		1.5*math.Sin(u*2*math.Pi/23+1.3)))
	band := int((v + wave) / 4)
	switch ((band % 3) + 3) % 3 {
	case 0:
		return red
	case 1:
		return cream
	default:
		return deepBlue
	}
}

// sky blends the deep blue of the night from top to horizon, and places the
// moon and the stars over it. The moon lives in reference coordinates, so it
// keeps its place and size relative to the drawing; the stars are keyed by
// the cell of the grid they were drawn on.
func sky(cols, rows, cx, cy int, stars map[[2]int]bool) color.RGBA {
	u := float64(cx) * RefCols / float64(cols)
	v := float64(cy) * RefRows / float64(rows)
	dx, dy := u-moonX, v-moonY
	if dx*dx+dy*dy <= moonR*moonR {
		return moonCol
	}
	if stars[[2]int{cx, cy}] {
		return starCol
	}
	t := v / mosaicLine
	lerp := func(a, b uint8) uint8 {
		return uint8(int(a) + (int(b)-int(a))*int(t*100)/100)
	}
	return color.RGBA{
		R: lerp(skyTop.R, skyBottom.R),
		G: lerp(skyTop.G, skyBottom.G),
		B: lerp(skyTop.B, skyBottom.B),
		A: 0xFF,
	}
}

// hillTopRow returns the first grid row of the silhouette at that column:
// the Benacantil rises from the mosaic line as a steep rock with a lower
// slope towards the port. The profile is evaluated in reference cells, so
// the mountain keeps its shape at every grid, and the row of the grid is
// the first one whose top edge reaches it.
func hillTopRow(cols, rows, cx int) int {
	u := float64(cx) * RefCols / float64(cols)
	d := (u - RefCols*100/176) / (RefCols * 34 / 176)
	h := 14 * math.Exp(-d*d)
	d2 := (u - RefCols*30/176) / (RefCols * 26 / 176)
	h += 4 * math.Exp(-d2*d2)
	topRef := mosaicLine - 1 - int(h+0.5)
	if topRef < 2 {
		topRef = 2
	}
	return (topRef*rows + RefRows - 1) / RefRows
}

// castleStartGrid and castleEndGrid are the castle bounds of a grid, in
// columns: the same stretch of ridge the reference bounds name.
func castleStartGrid(cols int) int {
	return cols * castleStart / RefCols
}

func castleEndGrid(cols int) int {
	return cols * castleEnd / RefCols
}

// starRows is the number of rows of the grid that lie above starLine, the
// stretch of sky the stars live in.
func starRows(rows int) int {
	return (rows*starLine + RefRows - 1) / RefRows
}

// starField places the stars of a grid with a fixed linear congruential
// generator: the sky is never re-rolled, so every drawing is deterministic
// (D-15). The field keeps the density of the reference sky: the number of
// stars scales with the area of the sky the grid can carry.
func starField(cols, rows int) map[[2]int]bool {
	stars := map[[2]int]bool{}
	sr := starRows(rows)
	target := 90 * cols * sr / (RefCols * starLine)
	seed := uint32(7)
	next := func() int {
		seed = seed*1103515245 + 12345
		return int(seed >> 16 & 0x7FFF)
	}
	for i := 0; i < 10000 && len(stars) < target; i++ {
		cx := next() % cols
		cy := next() % sr
		u := float64(cx) * RefCols / float64(cols)
		v := float64(cy) * RefRows / float64(rows)
		dx, dy := u-moonX, v-moonY
		if dx*dx+dy*dy <= (moonR+2)*(moonR+2) {
			continue // the moon keeps its surroundings clear
		}
		stars[[2]int{cx, cy}] = true
	}
	return stars
}
