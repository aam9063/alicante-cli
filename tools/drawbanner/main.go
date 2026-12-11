// Command drawbanner draws the banner of alicante-cli (UX-01, D-15): the
// night sky over Alicante, the silhouette of the Benacantil with the
// outline of the Santa Bárbara castle on its ridge, and the wavy mosaic of
// the Explanada in the foreground, in a pixel-art style. The drawing is
// deterministic: the same run always writes the same PNG, and the only
// "randomness" (the stars) comes from a fixed seed.
//
// Usage: go run ./tools/drawbanner -out assets/banner/banner.png
package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const (
	width  = 704
	height = 176
	// cell is the pixel-art cell: the picture is designed on a grid of
	// width/cell by height/cell squares, each painted in one flat colour.
	cell = 4
	// mosaicRow is the first grid row of the Explanada mosaic.
	mosaicRow = 27
	// moonX, moonY and moonR place the moon on the night sky, in grid
	// cells.
	moonX, moonY, moonR = 30, 6, 3
	// castleStart and castleEnd bound the stretch of ridge that carries
	// the outline of the Santa Bárbara castle.
	castleStart, castleEnd = 88, 112
)

// palette: night over Alicante. The mosaic repeats red, cream and dark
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

// draw paints the whole canvas, one flat cell at a time.
func draw() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	cols, rows := width/cell, height/cell
	tops := hillTops(cols)
	stars := starField(cols, mosaicRow-4)
	for cy := 0; cy < rows; cy++ {
		for cx := 0; cx < cols; cx++ {
			fill(img, cx, cy, cellColor(cx, cy, tops[cx], stars))
		}
	}
	return img
}

// fill paints one cell of the grid in one flat colour.
func fill(img *image.RGBA, cx, cy int, c color.RGBA) {
	for dy := 0; dy < cell; dy++ {
		for dx := 0; dx < cell; dx++ {
			img.Set(cx*cell+dx, cy*cell+dy, c)
		}
	}
}

// hillTop returns the first grid row of the silhouette at that column: the
// Benacantil rises from the mosaic line as a steep rock with a lower slope
// towards the port.
func hillTop(cx, cols int) int {
	d := float64(cx-cols*100/176) / (float64(cols) * 34 / 176)
	h := 14 * math.Exp(-d*d)
	d2 := float64(cx-cols*30/176) / (float64(cols) * 26 / 176)
	h += 4 * math.Exp(-d2*d2)
	top := mosaicRow - 1 - int(h+0.5)
	if top < 2 {
		top = 2
	}
	return top
}

// hillTops precomputes the silhouette of every column.
func hillTops(cols int) []int {
	tops := make([]int, cols)
	for cx := range tops {
		tops[cx] = hillTop(cx, cols)
	}
	return tops
}

// cellColor decides the colour of one cell: foreground mosaic first, then
// the silhouette with its castle, then the sky with the moon and the stars.
func cellColor(cx, cy, top int, stars map[[2]int]bool) color.RGBA {
	if cy >= mosaicRow {
		return mosaicColor(cx, cy)
	}
	if cy == top-1 && cx >= castleStart && cx < castleEnd {
		return castleCol // the wall above the ridge
	}
	if cy == top-2 && cx >= castleStart && cx < castleEnd && (cx-castleStart)%2 == 0 {
		return castleCol // a merlon of the outline
	}
	if cy >= top {
		return hillCol
	}
	return skyColor(cx, cy, stars)
}

// mosaicColor picks the colour of a tile: bands of red, cream and dark blue
// that undulate with the position of the column, like the real mosaic of
// the Explanada.
func mosaicColor(cx, cy int) color.RGBA {
	wave := int(2.5*math.Sin(float64(cx)*2*math.Pi/56) +
		1.5*math.Sin(float64(cx)*2*math.Pi/23+1.3))
	band := (cy + wave) / 4
	switch ((band % 3) + 3) % 3 {
	case 0:
		return red
	case 1:
		return cream
	default:
		return deepBlue
	}
}

// skyColor blends the deep blue of the night from top to horizon, and
// places the moon and the stars over it.
func skyColor(cx, cy int, stars map[[2]int]bool) color.RGBA {
	dx, dy := cx-moonX, cy-moonY
	if dx*dx+dy*dy <= moonR*moonR {
		return moonCol
	}
	if stars[[2]int{cx, cy}] {
		return starCol
	}
	t := float64(cy) / float64(mosaicRow)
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

// starField places the stars with a fixed linear congruential generator:
// the sky is never re-rolled, so the PNG is deterministic (D-15).
func starField(cols, maxRow int) map[[2]int]bool {
	stars := map[[2]int]bool{}
	seed := uint32(7)
	next := func() int {
		seed = seed*1103515245 + 12345
		return int(seed >> 16 & 0x7FFF)
	}
	for i := 0; i < 10000 && len(stars) < 90; i++ {
		cx := next() % cols
		cy := next() % maxRow
		dx, dy := cx-moonX, cy-moonY
		if dx*dx+dy*dy <= (moonR+2)*(moonR+2) {
			continue // the moon keeps its surroundings clear
		}
		stars[[2]int{cx, cy}] = true
	}
	return stars
}

func main() {
	out := flag.String("out", "assets/banner/banner.png", "PNG file to write")
	flag.Parse()
	img := draw()
	f, err := os.Create(*out)
	if err != nil {
		flag.Usage()
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		os.Exit(1)
	}
}
