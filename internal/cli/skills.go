package cli

import (
	"io"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/spf13/cobra"
)

// This file holds the body of the `skills` row (AGENT-01): the product skill
// of ARRANQUE §6.5 as served by `alicante skills`. It asks the use-case layer
// of internal/app (AGENTS §5.1) and writes the document to stdout byte by
// byte, so `alicante skills > SKILL.md` leaves the file an agent loads. It is
// a document, not a data command: --json and --jsonl are refused with the
// reason and the way out, instead of inventing a `meta` of a source that does
// not exist.

// skillsLong is the help text of the row: what the command serves and how to
// save it.
const skillsLong = `Sirve la SKILL.md del producto (ARRANQUE §6.5) por stdout, tal cual:
es el documento que un agente carga para usar esta CLI. Guárdalo con
` + "`alicante skills > SKILL.md`" + ` y colócalo en el directorio de skills del agente.

Es un documento Markdown, no un dato del contrato: --json y --jsonl no
aplican. La skill no consulta ninguna fuente, así que no hay meta que dar.`

// registerSkillsBody attaches the real body of the `skills` row.
func registerSkillsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = skillsLong
	cmd.RunE = b.runSkills
}

// runSkills runs the body: no arguments, no source, the document out.
func (b *builder) runSkills(c *cobra.Command, args []string) error {
	if len(args) > 0 {
		e := errs.New(errs.TypeUsage, "`skills` no lleva argumentos: sirve la skill del producto por stdout.")
		e.Detail = "argumentos: " + strings.Join(args, " ")
		return e
	}
	if jsonRequested(c.Root()) || jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "La skill es un documento Markdown, no un dato del contrato: ejecuta `alicante skills` sin --json ni --jsonl y guárdalo con `alicante skills > SKILL.md`.")
	}
	a := newApp(b.version)
	res, err := a.Skills()
	if err != nil {
		return err
	}
	return writeSkillsText(c.OutOrStdout(), res.Markdown)
}

// writeSkillsText writes the document verbatim: the bytes the binary carries
// are the bytes the agent reads, so a redirect produces the SKILL.md file.
func writeSkillsText(w io.Writer, markdown string) error {
	_, err := io.WriteString(w, markdown)
	return err
}
