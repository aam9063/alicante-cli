// Package banner draws the banner of alicante-cli (UX-01, D-15): the wavy
// mosaic of the Explanada of Alicante, edge to edge, in its marine blue,
// cream and pink.
//
// The pattern is pure geometry. The canvas is split into columns two radii
// wide; every boundary between two bands is a chain of half circles that
// hangs down in one column and rises in the next, and the bands are one
// radius thick. That is what makes the crescents of the real pavement.
//
// The scene is resolution independent: tools/drawbanner rasterises it on the
// reference grid into assets/banner/banner.png, and tools/img2blocks on the
// cell grid of each terminal width, so nothing is ever resampled. Art draws it
// with block elements for terminals with colour; Draw rasterises it to pixels
// that blend the colours they cover, for the PNG and the colour-free art.
package banner

import (
	"image"
	"image/color"
	"math"
)

// Reference grid of the drawing: the PNG is RefCols by RefRows cells, and
// each cell is Cell by Cell pixels.
const (
	RefCols = 176
	RefRows = 44
	Cell    = 4
)

// samples is the side of the sample grid that measures how much of a cell
// each band covers.
const samples = 8

// Grid is the cell grid of the art of one terminal width.
type Grid struct{ Cols, Rows int }

// Grids are the grids of the terminal art, narrowest first. The rows are
// even because a character cell carries two of them.
var Grids = []Grid{{44, 12}, {66, 16}, {88, 22}}

// Palette: the colours of the mosaic. The pink is dark enough to take its
// own shade, apart from the cream, in the colour-free art.
var (
	Blue  = color.RGBA{R: 18, G: 72, B: 108, A: 0xFF}
	Cream = color.RGBA{R: 245, G: 239, B: 227, A: 0xFF}
	Pink  = color.RGBA{R: 226, G: 172, B: 172, A: 0xFF}
)

// bands is the vertical repeat of the mosaic, from top to bottom.
var bands = [4]color.RGBA{Blue, Cream, Pink, Cream}

// Draw renders the scene on a grid of cols by rows square cells, one pixel
// per cell. The radius is a fourth of the height, so every grid shows exactly
// one repeat of the four bands. The same grid always produces the same image.
func Draw(cols, rows int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, cols, rows))
	radius := float64(rows) / 4
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			img.SetRGBA(x, y, cellColor(radius, x, y))
		}
	}
	return img
}

// DrawReference renders the reference drawing, the one tools/drawbanner
// writes as assets/banner/banner.png.
func DrawReference() *image.RGBA {
	return Draw(RefCols*Cell, RefRows*Cell)
}

// cellColor is the average colour of the scene over one cell.
func cellColor(radius float64, cx, cy int) color.RGBA {
	var r, g, b int
	for sy := 0; sy < samples; sy++ {
		for sx := 0; sx < samples; sx++ {
			c := BandAt(radius,
				float64(cx)+(float64(sx)+0.5)/samples,
				float64(cy)+(float64(sy)+0.5)/samples)
			r += int(c.R)
			g += int(c.G)
			b += int(c.B)
		}
	}
	const n = samples * samples
	return color.RGBA{R: uint8(r / n), G: uint8(g / n), B: uint8(b / n), A: 0xFF}
}

// BandAt is the colour of the mosaic at one point, for half circles of that
// radius. The products are converted explicitly so no platform fuses them
// into a multiply-add, and the generated art is the same everywhere.
func BandAt(radius, x, y float64) color.RGBA {
	column := math.Floor(x / (2 * radius))
	dx := x - float64((2*column+1)*radius)
	arc := math.Sqrt(math.Max(0, float64(radius*radius)-float64(dx*dx)))
	if int(column)%2 != 0 {
		arc = -arc
	}
	band := int(math.Floor((y - arc) / radius))
	return bands[((band%4)+4)%4]
}
