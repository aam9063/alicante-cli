package model

import (
	"github.com/aam9063/alicante-cli/internal/output"
)

// AccessLink is one answer of `access SECTION` (SEDE-04): the section of the
// carpeta ciudadana the person asked for, the contents the landing enumerates
// with their literal text, and the handoff of §6.4 that carries the entry
// link the page offers. The handoff is data for the person: the
// identification it points at is never followed (P-10).
type AccessLink struct {
	Base
	Section  string         `json:"section"`
	Contents []string       `json:"contents"`
	Handoff  output.Handoff `json:"handoff"`
}

func (AccessLink) isEntity() {}
