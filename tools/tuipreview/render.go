package main

// This file turns the frames of the interface into files a person can look at
// outside a terminal: an HTML page with the exact truecolour of every cell, and
// a PNG of the banner drawing, which is what the terminal shows as two vertical
// pixels per character cell (the ▀ upper half block).

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// cell is one character of a frame with the colours the renderer gave it.
type cell struct {
	r      rune
	fg, bg color.RGBA
	fgSet  bool
	bgSet  bool
}

// defaultText and defaultBackground are the colours assumed for text the
// interface does not colour itself, and for the terminal behind it.
var (
	defaultText       = color.RGBA{R: 0xd8, G: 0xd8, B: 0xd8, A: 0xff}
	defaultBackground = color.RGBA{R: 0x10, G: 0x10, B: 0x14, A: 0xff}
)

// blockGlyphs are the characters of the banner drawing.
const blockGlyphs = "▀█ "

// parseLine decodes one rendered row into its cells.
func parseLine(s string) []cell {
	out := make([]cell, 0, len(s))
	var fg, bg color.RGBA
	fgSet, bgSet := false, false
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			j := strings.IndexByte(s[i:], 'm')
			if j < 0 {
				break
			}
			params := s[i+2 : i+j]
			switch {
			case params == "" || params == "0":
				fgSet, bgSet = false, false
			case strings.HasPrefix(params, "38;2;"):
				fg, fgSet = parseRGB(params[len("38;2;"):])
			case strings.HasPrefix(params, "48;2;"):
				bg, bgSet = parseRGB(params[len("48;2;"):])
			}
			i += j + 1
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		out = append(out, cell{r: r, fg: fg, bg: bg, fgSet: fgSet, bgSet: bgSet})
	}
	return out
}

// parseRGB reads an "r;g;b" triple.
func parseRGB(s string) (color.RGBA, bool) {
	parts := strings.Split(s, ";")
	if len(parts) != 3 {
		return color.RGBA{}, false
	}
	var v [3]uint8
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 255 {
			return color.RGBA{}, false
		}
		v[i] = uint8(n)
	}
	return color.RGBA{R: v[0], G: v[1], B: v[2], A: 0xff}, true
}

// writeHTML renders one frame per screen into a page that shows the same cells
// and the same colours as the terminal.
func writeHTML(path, title string, screens []screen) error {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"es\"><head><meta charset=\"utf-8\">\n")
	fmt.Fprintf(&b, "<title>%s</title>\n", title)
	b.WriteString(`<style>
body { margin: 0; padding: 24px; background: #0b0b0e; color: #d8d8d8;
       font-family: Consolas, "DejaVu Sans Mono", "Courier New", monospace; }
h1 { font: 600 15px/1.5 system-ui, sans-serif; color: #f0e3c4; margin: 0 0 4px; }
p  { font: 13px/1.5 system-ui, sans-serif; color: #9aa0b0; margin: 0 0 18px; }
h2 { font: 600 12px/1.4 system-ui, sans-serif; color: #b23435; letter-spacing: .08em;
     text-transform: uppercase; margin: 26px 0 6px; }
pre { margin: 0; padding: 14px 16px; background: #101014; border-radius: 6px;
      font-size: 13px; line-height: 1.12; letter-spacing: 0; white-space: pre; overflow-x: auto; }
</style></head><body>
`)
	fmt.Fprintf(&b, "<h1>%s</h1>\n", title)
	b.WriteString("<p>Las mismas celdas y los mismos colores que pinta la terminal. El texto sin color propio usa el color de texto por defecto del terminal.</p>\n")
	for _, s := range screens {
		fmt.Fprintf(&b, "<h2>%s</h2>\n<pre>", s.title)
		for _, line := range strings.Split(s.frame, "\n") {
			b.WriteString(htmlLine(parseLine(line)))
			b.WriteString("\n")
		}
		b.WriteString("</pre>\n")
	}
	b.WriteString("</body></html>\n")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creando el directorio de la preview: %w", err)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// htmlLine renders one row as spans of equal colour.
func htmlLine(cells []cell) string {
	var b strings.Builder
	for _, c := range cells {
		style := ""
		if c.fgSet || c.bgSet {
			fg, bg := c.fg, c.bg
			if !c.fgSet {
				fg = defaultText
			}
			if !c.bgSet {
				bg = defaultBackground
			}
			style = fmt.Sprintf("color:#%02x%02x%02x;background:#%02x%02x%02x",
				fg.R, fg.G, fg.B, bg.R, bg.G, bg.B)
		}
		r := c.r
		if r == ' ' && !c.bgSet {
			b.WriteString(" ")
			continue
		}
		if style == "" {
			b.WriteString(htmlEscape(string(r)))
			continue
		}
		fmt.Fprintf(&b, `<span style="%s">%s</span>`, style, htmlEscape(string(r)))
	}
	return b.String()
}

// htmlEscape escapes the characters that are markup in a page.
func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

// writeBannerPNG draws the mosaic rows of a frame as a PNG: one character cell
// is two vertical pixels, the way the terminal shows it, scaled up so a person
// can see it. It is how the drawing the generator produced is compared with the
// PNG it came from (assets/banner/banner.png).
func writeBannerPNG(path, frame string, scale int) error {
	var art [][]cell
	for _, line := range strings.Split(frame, "\n") {
		cells := parseLine(line)
		if isArtRow(cells) {
			art = append(art, cells)
			continue
		}
		if len(art) > 0 {
			break
		}
	}
	if len(art) == 0 {
		return fmt.Errorf("el frame no trae filas de dibujo")
	}
	cols := 0
	for _, row := range art {
		if len(row) > cols {
			cols = len(row)
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, cols*scale, len(art)*2*scale))
	for y, row := range art {
		for x, c := range row {
			top, bottom := c.fg, c.bg
			if !c.fgSet {
				top = defaultText
			}
			if !c.bgSet {
				bottom = c.bg
			}
			fill(img, x*scale, y*2*scale, scale, scale, top)
			fill(img, x*scale, y*2*scale+scale, scale, scale, bottom)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creando el directorio de la preview: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// isArtRow reports whether every cell of a row is a glyph of the drawing and at
// least one of them carries colour: that is a row of the banner.
func isArtRow(cells []cell) bool {
	coloured := false
	for _, c := range cells {
		if !strings.ContainsRune(blockGlyphs, c.r) {
			return false
		}
		if c.fgSet || c.bgSet {
			coloured = true
		}
	}
	return coloured
}

// fill paints one square of the image.
func fill(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			img.SetRGBA(x+dx, y+dy, c)
		}
	}
}
