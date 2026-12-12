package app

import (
	"strings"
	"testing"
)

// TestSkillsServesTheProductSkill: the use case answers the embedded document
// and its frontmatter, without touching a source, a cache or a store.
func TestSkillsServesTheProductSkill(t *testing.T) {
	a := New("test")
	res, err := a.Skills()
	if err != nil {
		t.Fatalf("Skills: %v", err)
	}
	if res.Name != "alicante" {
		t.Errorf("name = %q, want %q", res.Name, "alicante")
	}
	if res.Description == "" {
		t.Error("the skill has no description, so an agent loader cannot list it")
	}
	if !strings.Contains(res.Markdown, "## Reglas") || !strings.Contains(res.Markdown, "## Recetas") {
		t.Error("the document is missing the Reglas or the Recetas section of ARRANQUE §6.5")
	}
}
