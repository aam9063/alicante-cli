package app

import "github.com/aam9063/alicante-cli/internal/agentdocs"

// SkillsResult is the answer of `alicante skills`: the product skill of
// ARRANQUE §6.5, with the frontmatter an agent's loader reads.
type SkillsResult = agentdocs.Skill

// Skills returns the skill document this binary carries. It reads no source,
// no cache and no store: the document travels inside the binary, so the answer
// is the same offline, in CI and for an agent (AGENT-01 S4).
func (a *App) Skills() (SkillsResult, error) {
	return agentdocs.Load()
}
