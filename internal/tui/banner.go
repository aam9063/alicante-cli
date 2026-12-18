package tui

//go:generate go run ../../tools/img2blocks.go -in ../../assets/banner/banner.png -out banner_gen.go

import (
	"os"
	"time"
)

// revealInterval is how long each row of the drawing takes to appear.
const revealInterval = 60 * time.Millisecond

// bannerTick is one step of the reveal.
type bannerTick struct{}

// bannerEnabled reports whether the banner shows at all: ALICANTE_NO_BANNER
// set to anything removes it, the name included (S2). It never removes the
// index.
func bannerEnabled() bool {
	return os.Getenv("ALICANTE_NO_BANNER") == ""
}

// colorEnabled reports whether ANSI colour may appear: NO_COLOR set to
// anything turns it off, and the drawing falls back to its plain shade ramp
// (S2), so the shapes survive without the colour.
func colorEnabled() bool {
	return os.Getenv("NO_COLOR") == ""
}

// bannerArt returns the rows of the banner for a terminal of that many
// columns: the widest generated variant that fits. It returns nil when the
// banner is disabled or the terminal is too narrow to carry any of them.
func bannerArt(cols int) []string {
	if !bannerEnabled() {
		return nil
	}
	switch {
	case cols >= 88:
		return artFor(banner88, bannerPlain88)
	case cols >= 66:
		return artFor(banner66, bannerPlain66)
	case cols >= 44:
		return artFor(banner44, bannerPlain44)
	default:
		return nil
	}
}

// artFor picks the colour variant, or the plain shade ramp when the
// terminal asked for no colour.
func artFor(colour, plain []string) []string {
	if colorEnabled() {
		return colour
	}
	return plain
}
