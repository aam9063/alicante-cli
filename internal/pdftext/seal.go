package pdftext

import (
	"regexp"
	"strings"
)

// The CSV validation seal that the Ayuntamiento prints vertically on its
// PDFs (ARRANQUE §14): extracted, it arrives as a vertical run of one- or
// two-letter lines (the letters of the code and its hash, one per line).
// The cleanup is conservative: it removes a seal it can name (a long
// vertical run of stamp-sized lines, or a CSV marker next to a hash) and
// never a word of prose. A run shorter than a stamp is prose structure
// (lists, table cells) and stays.
const sealRunMinLines = 8

type sealLineKind int

const (
	sealText sealLineKind = iota
	sealStampish
	sealCSVMarker
	sealHash
)

var sealHashRe = regexp.MustCompile(`^[0-9A-Fa-f]{16,}$|^[0-9A-Za-z+/_=-]{24,}$`)

func sealKind(line string) sealLineKind {
	trimmed := strings.TrimSpace(line)
	switch {
	case trimmed == "":
		return sealText
	case trimmed == "CSV" || strings.HasPrefix(trimmed, "CSV:") || strings.HasPrefix(trimmed, "CSV "):
		return sealCSVMarker
	case sealHashRe.MatchString(trimmed):
		return sealHash
	case len([]rune(trimmed)) <= 2:
		return sealStampish
	default:
		return sealText
	}
}

// cleanSeal removes the CSV validation seal from the text without touching
// the prose: the vertical runs of stamp-sized lines that are long enough to
// be a stamp, and a CSV marker together with the hash next to it.
func cleanSeal(text string) string {
	lines := strings.Split(text, "\n")
	kinds := make([]sealLineKind, len(lines))
	for i, line := range lines {
		kinds[i] = sealKind(line)
	}
	remove := make([]bool, len(lines))
	removed := false
	// A vertical run of stamp-sized lines long enough to be a stamp: the
	// letters of the seal code and its hash, one per line.
	run := 0
	for i := 0; i <= len(lines); i++ {
		stampish := i < len(lines) && (kinds[i] == sealStampish || kinds[i] == sealHash)
		if stampish {
			run++
			continue
		}
		if run >= sealRunMinLines {
			for j := i - run; j < i; j++ {
				remove[j] = true
				removed = true
			}
			// The CSV marker the stamp hangs from, when it is right
			// before or after the run.
			for _, d := range []int{i - run - 1, i} {
				if d >= 0 && d < len(lines) && kinds[d] == sealCSVMarker {
					remove[d] = true
				}
			}
		}
		run = 0
	}
	// A CSV marker with its hash: the seal is named, so it goes, even when
	// the vertical run is not in this piece of text.
	for i, kind := range kinds {
		if kind != sealCSVMarker {
			continue
		}
		remove[i] = true
		removed = true
		for d := -2; d <= 2; d++ {
			j := i + d
			if j >= 0 && j < len(lines) && (kinds[j] == sealHash || kinds[j] == sealStampish) {
				remove[j] = true
			}
		}
	}
	if !removed {
		return text
	}
	var out strings.Builder
	out.Grow(len(text))
	first := true
	for i, line := range lines {
		if remove[i] {
			continue
		}
		if !first {
			out.WriteByte('\n')
		}
		first = false
		out.WriteString(line)
	}
	return out.String()
}

// hasSealResidue reports whether the text still carries a vertical run of
// stamp-sized lines long enough to be a seal, so the corpus tests can prove
// the cleanup did its job.
func hasSealResidue(text string) bool {
	lines := strings.Split(text, "\n")
	run := 0
	for _, line := range lines {
		switch sealKind(line) {
		case sealStampish, sealHash:
			run++
			if run >= sealRunMinLines {
				return true
			}
		default:
			run = 0
		}
	}
	return false
}
