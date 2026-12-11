package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// encode renders the drawing to PNG bytes, the same way the command writes
// the file.
func encode(img *image.RGBA) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// pixel returns the RGBA colour of the pixel, as the palette stores it.
func pixel(t *testing.T, img *image.RGBA, x, y int) color.RGBA {
	t.Helper()
	c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
	return c
}

// TestDrawIsDeterministic: the banner is drawn from fixed geometry and a
// seeded star field, so two runs produce the same PNG byte for byte (D-15:
// nothing is random that is not seeded fixed).
func TestDrawIsDeterministic(t *testing.T) {
	first := encode(draw())
	second := encode(draw())
	if !bytes.Equal(first, second) {
		t.Fatal("two draws of the banner differ: the drawing is not deterministic")
	}
}

// TestDrawCanvasIsWide: the TUI reads the drawing as half-cell blocks, so
// the canvas carries the wide aspect the home screen expects.
func TestDrawCanvasIsWide(t *testing.T) {
	img := draw()
	want := image.Rect(0, 0, width, height)
	if img.Bounds() != want {
		t.Fatalf("canvas is %v, want %v", img.Bounds(), want)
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

// TestDrawMotif: night sky at the top, the Benacantil with the outline of
// the Santa Bárbara castle on its ridge behind, and the wavy mosaic of the
// Explanada in the foreground (D-15).
func TestDrawMotif(t *testing.T) {
	img := draw()
	if c := pixel(t, img, 2, 2); !isNight(c) {
		t.Errorf("the top-left corner is %v, want night sky", c)
	}
	if c := pixel(t, img, width/2, height-8); !isMosaic(c) {
		t.Errorf("the foreground is %v, want a tile colour of the Explanada", c)
	}
	// The peak of the Benacantil sits around 57 % of the width; its body
	// rises well over half the sky above the mosaic.
	if c := pixel(t, img, 4*100+2, 4*20+2); !isStone(c) {
		t.Errorf("the hill body at the peak is %v, want the silhouette", c)
	}
	// The castle wall and its merlons sit above the ridge, in a lighter
	// stone against the sky.
	if c := pixel(t, img, 4*88+2, 4*12+2); c != castleCol {
		t.Errorf("the castle outline is %v, want %v", c, castleCol)
	}
}

// TestDrawMosaicWaves: the bands of the mosaic undulate, so the same band
// colour does not start at the same row on every column.
func TestDrawMosaicWaves(t *testing.T) {
	img := draw()
	row := 4 * (mosaicRow + 2)
	same := true
	for x := cell; x < width-cell; x += cell {
		if pixel(t, img, x, row) != pixel(t, img, 0, row) {
			same = false
			break
		}
	}
	if same {
		t.Fatal("the mosaic band is a straight line: the tiles do not undulate")
	}
}
