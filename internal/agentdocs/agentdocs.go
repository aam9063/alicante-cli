// Package agentdocs carries the product skill: the SKILL.md an agent loads to
// use the CLI (ARRANQUE §6.5) and the frontmatter of that file. It reads no
// source, no cache and no store; what it serves travels inside the binary, so
// `alicante skills` answers the same bytes offline.
package agentdocs

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"
)

// skillMarkdown is the embedded document. It is the product's face: the file
// a person copies into their agent's skill directory, served byte by byte.
//
//go:embed SKILL.md
var skillMarkdown string

// Skill is the product skill of `alicante skills` (ARRANQUE §6.5): the
// frontmatter an agent's skill loader reads, plus the whole document.
type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Markdown    string `json:"markdown"`
}

// ErrMalformed marks a SKILL.md whose frontmatter cannot be read.
var ErrMalformed = errors.New("SKILL.md malformed")

// document is parsed once, at package initialisation: the file is embedded in
// the binary, so a malformed frontmatter is a build-time defect the tests
// catch, not a runtime condition that changes between invocations.
var (
	document Skill
	parseErr error
)

func init() {
	document, parseErr = parse(skillMarkdown)
}

// Load returns the product skill, with the document exactly as embedded.
func Load() (Skill, error) {
	if parseErr != nil {
		return Skill{}, parseErr
	}
	return document, nil
}

// Markdown returns the embedded document as it is on disk.
func Markdown() string { return skillMarkdown }

// parse reads the YAML frontmatter of a SKILL.md: a block delimited by `---`
// lines at the top of the file, with one `key: value` per line. Only the two
// keys of ARRANQUE §6.5 are read; the body is kept verbatim.
func parse(markdown string) (Skill, error) {
	skill := Skill{Markdown: markdown}
	rest, ok := strings.CutPrefix(markdown, "---\n")
	if !ok {
		return skill, fmt.Errorf("%w: it does not start with a --- line", ErrMalformed)
	}
	front, _, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return skill, fmt.Errorf("%w: the frontmatter is not closed by a --- line", ErrMalformed)
	}
	for _, line := range strings.Split(front, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return skill, fmt.Errorf("%w: the line %q is not key: value", ErrMalformed, line)
		}
		switch strings.TrimSpace(key) {
		case "name":
			skill.Name = strings.TrimSpace(value)
		case "description":
			skill.Description = strings.TrimSpace(value)
		}
	}
	if skill.Name == "" {
		return skill, fmt.Errorf("%w: the frontmatter has no name", ErrMalformed)
	}
	if skill.Description == "" {
		return skill, fmt.Errorf("%w: the frontmatter has no description", ErrMalformed)
	}
	return skill, nil
}
