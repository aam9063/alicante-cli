package main

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/aam9063/alicante-cli/tools/drawbanner/banner"
)

// encode renders the reference drawing to PNG bytes, the same way the
// command writes the file.
func encode(img *image.RGBA) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// TestDrawIsDeterministic: the banner is drawn from fixed geometry and a
// seeded star field, so two runs produce the same PNG byte for byte (D-15:
// nothing is random that is not seeded fixed).
func TestDrawIsDeterministic(t *testing.T) {
	first := encode(banner.DrawReference())
	second := encode(banner.DrawReference())
	if !bytes.Equal(first, second) {
		t.Fatal("two draws of the banner differ: the drawing is not deterministic")
	}
}

// TestDrawCanvasIsWide: the TUI reads the drawing as half-cell blocks, so
// the canvas carries the wide aspect the home screen expects.
func TestDrawCanvasIsWide(t *testing.T) {
	img := banner.DrawReference()
	want := image.Rect(0, 0, banner.RefCols*banner.Cell, banner.RefRows*banner.Cell)
	if img.Bounds() != want {
		t.Fatalf("canvas is %v, want %v", img.Bounds(), want)
	}
}
