package cli

import (
	"io"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/spf13/cobra"
)

// This file holds the body of the `schema` row (OPS-02): the JSON Schema of the
// contract, printed as §6.2 documents. It asks the use-case layer of
// internal/app (AGENTS.md §5.1) and writes the document to stdout byte by byte,
// so a redirect or a pipe gets the same bytes the tests validate against.

// schemaLong is the help text of the row: what it serves and the one thing that
// differs from every other row.
const schemaLong = `Imprime un JSON Schema del contrato de la salida (ARRANQUE §6.2):

  alicante schema NAME        por ejemplo ` + "`alicante schema beach`" + `
  alicante schema             sin nombre: error de uso que lista los disponibles

La respuesta es el esquema, no el sobre de §6.1: es la excepción que §6.2
documenta. Como el documento ya es JSON, --json y --jsonl se aceptan y no
cambian nada — el resultado es el mismo.

Los esquemas viajan dentro del binario: este comando sirve el mismo fichero
que se versiona en schemas/, sin red y sin depender de dónde se ejecute.`

// registerSchemaBody attaches the real body of the `schema` row.
func registerSchemaBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = schemaLong
	cmd.RunE = b.runSchema
}

// runSchema runs the body: one name in, the schema out.
func (b *builder) runSchema(c *cobra.Command, args []string) error {
	a := newApp(b.version)
	if len(args) != 1 {
		names, err := a.SchemaNames()
		if err != nil {
			return err
		}
		return errs.Newf(errs.TypeUsage, "Indica un esquema: `alicante schema NOMBRE`, por ejemplo `alicante schema envelope`. Los disponibles son %s.", strings.Join(names, ", "))
	}
	res, err := a.Schema(args[0])
	if err != nil {
		return err
	}
	return writeSchemaDoc(c.OutOrStdout(), res.Doc)
}

// writeSchemaDoc writes the schema as it is versioned.
func writeSchemaDoc(w io.Writer, doc []byte) error {
	_, err := w.Write(doc)
	return err
}
