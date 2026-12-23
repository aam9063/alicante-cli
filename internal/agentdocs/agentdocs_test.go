package agentdocs

import (
	"errors"
	"strings"
	"testing"
)

// TestLoadReadsTheEmbeddedSkill: the document that travels in the binary is
// the one on disk, byte for byte, and its frontmatter carries the name and the
// description an agent's loader reads (ARRANQUE §6.5).
func TestLoadReadsTheEmbeddedSkill(t *testing.T) {
	skill, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if skill.Markdown != Markdown() {
		t.Error("the served document is not the embedded one")
	}
	if skill.Name != "alicante" {
		t.Errorf("name = %q, want %q", skill.Name, "alicante")
	}
	if want := "Cita previa, trámites, edictos, normativa, oposiciones, plenos, contratos, subvenciones, tributos, plazos, vivienda, deportes, movilidad y vida diaria (playas, reciclaje, grúa, farmacias) del Ayuntamiento de Alicante con la CLI alicante."; skill.Description != want {
		t.Errorf("description = %q, want %q", skill.Description, want)
	}
	if !strings.HasPrefix(skill.Markdown, "---\nname: alicante\n") {
		t.Errorf("the document does not start with the frontmatter of ARRANQUE §6.5")
	}
	if !strings.HasSuffix(skill.Markdown, "\n") {
		t.Error("the document does not end with a newline, so a redirect would join it to the next line")
	}
	for _, section := range []string{"## Reglas", "## Recetas"} {
		if !strings.Contains(skill.Markdown, section) {
			t.Errorf("the document has no %q section", section)
		}
	}
}

// TestParseRejectsMalformedFrontmatter: a document without the two keys, or
// without its closing delimiter, is a defect the build has to catch, never a
// silent empty skill.
func TestParseRejectsMalformedFrontmatter(t *testing.T) {
	cases := map[string]string{
		"no opening delimiter": "# alicante\n",
		"no closing delimiter": "---\nname: alicante\ndescription: d\n",
		"no key value":         "---\nname alicante\n---\n",
		"no name":              "---\ndescription: d\n---\n",
		"no description":       "---\nname: alicante\n---\n",
	}
	for name, markdown := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parse(markdown); !errors.Is(err, ErrMalformed) {
				t.Errorf("parse(%q) = %v, want ErrMalformed", markdown, err)
			}
		})
	}
}

// TestParseKeepsTheBody: the parser reads the frontmatter and never rewrites
// the body, so `alicante skills` serves what the file says.
func TestParseKeepsTheBody(t *testing.T) {
	markdown := "---\nname: alicante\ndescription: d\n---\n\n# alicante\n\nTexto: con dos puntos.\n"
	skill, err := parse(markdown)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if skill.Markdown != markdown {
		t.Errorf("Markdown = %q, want the document verbatim", skill.Markdown)
	}
}
