// Command drawbanner draws the banner of alicante-cli (UX-01, D-15) by
// rasterising the scene of tools/drawbanner/banner on the grid of the
// reference drawing: 176 by 44 cells, 4 pixels per cell. The drawing is
// deterministic: the same run always writes the same PNG, and the only
// "randomness" (the stars) comes from a fixed seed.
//
// Usage: go run ./tools/drawbanner -out assets/banner/banner.png
package main

import (
	"flag"
	"image/png"
	"os"

	"github.com/aam9063/alicante-cli/tools/drawbanner/banner"
)

func main() {
	out := flag.String("out", "assets/banner/banner.png", "PNG file to write")
	flag.Parse()
	img := banner.DrawReference()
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
