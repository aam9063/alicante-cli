package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `access` row (alias `acceder`, SEDE-04):
// the entry link of the carpeta ciudadana for one of the sections the page
// publishes. It reads its argument, asks the use-case layer of internal/app
// (never the source packages, AGENTS §5.1) and renders the result: readable
// lines by default, the §6.1 envelope with --json, one envelope per line
// with --jsonl. The handoff it prints is data for the person: the
// identification it points at is never followed (P-10).

// accessLong is the help text of the row: the usage, the four contents the
// landing publishes (SEDE-04 S6) and the rule that the identification is of
// the person.
const accessLong = `La carpeta ciudadana de la Sede Electrónica agrupa tus datos
detrás de tu identificación. La página pública enumera cuatro contenidos:
Tributos municipales, Datos de empadronamiento, Multas de tráfico y
Expedientes municipales y registro municipal de entrada y salida.

SECTION se escribe con una palabra que identifique un solo contenido
— por ejemplo padron, padrón, empadronamiento, tributos, multas o
expedientes. La página no publica un apartado de notificaciones, y ese
input se rechaza con un aviso en lugar de inventar un enlace.

La respuesta es el handoff de §6.4: el enlace de la carpeta y las
instrucciones para que te identifiques tú. Este programa nunca sigue la
identificación, no pide credenciales ni guarda la sesión de la carpeta.`

// registerAccessBody attaches the real body of the `access` row.
func registerAccessBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = accessLong
	cmd.RunE = b.runAccess
}

// runAccess runs the body: the SECTION argument in, the handoff out.
func (b *builder) runAccess(c *cobra.Command, args []string) error {
	if len(args) != 1 {
		return errs.New(errs.TypeUsage, "Indica la sección de la carpeta ciudadana: `alicante access SECCIÓN` (por ejemplo `acceder padron`).")
	}
	refresh, err := c.Flags().GetBool("refresh")
	if err != nil {
		return usageFlag(err)
	}
	offline, err := c.Flags().GetBool("offline")
	if err != nil {
		return usageFlag(err)
	}
	if offline {
		// The sede source has no persistent cache, so in a fresh CLI process
		// --offline can never serve anything: the honest answer is a usage
		// error that says so, the same rule as the rest of the sede row.
		return errs.New(errs.TypeUsage, "La carpeta ciudadana no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := app.New(b.version)
	res, err := a.Access(context.Background(), app.AccessQuery{
		Section: args[0],
		Refresh: refresh,
		Offline: offline,
	})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	switch {
	case jsonlRequested(c.Root()):
		return renderAccessJSONL(w, res)
	case jsonRequested(c.Root()):
		return renderAccessEnvelope(w, res)
	default:
		return renderAccessText(w, res)
	}
}

// renderAccessText writes the readable answer: the section, the entry link
// with the literal instructions of §6.4, the identification methods and the
// contents the page enumerates, with the footer of the source and the
// freshness (UX-04).
func renderAccessText(w io.Writer, res app.AccessResult) error {
	if _, err := fmt.Fprintf(w, "Carpeta Ciudadana · %s\n\n", res.Link.Section); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "   Enlace para identificarte: %s\n", res.Link.Handoff.URL); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "   %s\n", res.Link.Handoff.Instructions); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "   Métodos: Cl@ve o certificado digital · Estado de Cl@ve: desconocido (este programa no lo consulta)\n\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "   La página enumera %d contenidos:\n", len(res.Link.Contents)); err != nil {
		return err
	}
	for i, content := range res.Link.Contents {
		if _, err := fmt.Fprintf(w, "   %d. %s\n", i+1, content); err != nil {
			return err
		}
	}
	footer := fmt.Sprintf("\nFuente: %s · Sede electrónica · %s", res.Meta.Attribution, freshness(res.Meta))
	if res.Meta.Notice != nil {
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// accessViewOf flattens the answer into its JSON shape: the model entity the
// schema schemas/access.json documents, built by the use case.
func accessViewOf(res app.AccessResult) model.AccessLink {
	return res.Link
}

// marshalAccess encodes the entity without HTML escaping, so the contents of
// the page stay readable in the JSON contract.
func marshalAccess(l model.AccessLink) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(l); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderAccessEnvelope writes the §6.1 response: one envelope with the
// entity and the meta block.
func renderAccessEnvelope(w io.Writer, res app.AccessResult) error {
	b, err := marshalAccess(accessViewOf(res))
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderAccessJSONL writes the single line of the --jsonl contract.
func renderAccessJSONL(w io.Writer, res app.AccessResult) error {
	b, err := marshalAccess(accessViewOf(res))
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}
