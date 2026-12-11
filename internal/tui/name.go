package tui

import "strings"

// fixedName is the name the home screen spells above the drawing, in block
// letters (S2). The letters are pinned by TestBannerSpellsTheName.
const fixedName = "ALICANTE-CLI"

// nameRows is the height of the block alphabet.
const nameRows = 5

// nameGlyphs is the fixed block alphabet the name is spelled with, in the
// style of figlet's banner face: solid blocks, one glyph per letter. A
// character without a glyph cannot ship, so renderName refuses to draw a
// hole and the test catches the missing letter first.
var nameGlyphs = map[rune][nameRows]string{
	'A': {
		"████",
		"█  █",
		"████",
		"█  █",
		"█  █",
	},
	'C': {
		"████",
		"█   ",
		"█   ",
		"█   ",
		"████",
	},
	'E': {
		"████",
		"█   ",
		"███ ",
		"█   ",
		"████",
	},
	'I': {
		"███",
		" █ ",
		" █ ",
		" █ ",
		"███",
	},
	'L': {
		"█   ",
		"█   ",
		"█   ",
		"█   ",
		"████",
	},
	'N': {
		"█   █",
		"██  █",
		"█ █ █",
		"█  ██",
		"█   █",
	},
	'T': {
		"█████",
		"  █  ",
		"  █  ",
		"  █  ",
		"  █  ",
	},
	'-': {
		"    ",
		"    ",
		"████",
		"    ",
		"    ",
	},
}

// renderName spells fixedName in block letters: one row of the alphabet per
// output row, glyphs separated by one space. It fails loudly when a letter
// has no glyph.
func renderName() string {
	rows := make([][]string, nameRows)
	for i := range rows {
		rows[i] = make([]string, 0, len(fixedName))
	}
	for _, r := range fixedName {
		glyph, ok := nameGlyphs[r]
		if !ok {
			panic("the name letter " + string(r) + " has no glyph")
		}
		for i, row := range glyph {
			rows[i] = append(rows[i], row)
		}
	}
	out := make([]string, nameRows)
	for i, row := range rows {
		out[i] = strings.Join(row, " ")
	}
	return strings.Join(out, "\n")
}
