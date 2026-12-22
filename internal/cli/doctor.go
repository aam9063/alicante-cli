package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `doctor` row (OPS-03): the local diagnosis.
// It asks the use-case layer of internal/app (AGENTS.md §5.1), which reads the
// paths, the config and the embedded schemas and makes no source or Cl@ve
// request; `doctor --clean` is the only path that opens a connection (the
// best-effort browser stop of the stored tramitar sessions: loopback for
// local, the configured CDP endpoint for cdp).

// doctorLong is the help text of the row: what it checks and what it refuses to
// check by itself.
const doctorLong = `Diagnóstico de la instalación local (ARRANQUE §5.1):

  alicante doctor            texto legible, una línea por comprobación
  alicante doctor --clean    borra entera la carpeta de sesiones de tramitar
                             y después diagnostica la instalación
  alicante doctor --json     el sobre de §6.1

Comprueba lo que se puede ver sin red: la versión y el binario, la
configuración, los perfiles de cita, la base local, la caché, las sesiones de
tramitar y los esquemas del contrato que lleva el binario.

--clean borra la raíz sesiones/ del directorio de datos (ficha, fichero 0600
de conexión, perfil y capturas de todas las sesiones de tramitar) y no toca
nada más: ni la configuración, ni la caché, ni la base local. La comprobación
tramitar-sessions cuenta las sesiones abiertas y nombra este flag.

No consulta las fuentes ni Cl@ve: no se hace red para decir si algo
responde. Esas dos comprobaciones salen como «sin comprobar», con la forma de
usarlas cuando haga falta. La única conexión posible es la del cierre
best-effort de las sesiones de tramitar guardadas que hace --clean: loopback
para un navegador local y el punto ALICANTE_BROWSER_CDP para cdp.`

// registerDoctorBody attaches the real body of the `doctor` row.
func registerDoctorBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = doctorLong
	cmd.Flags().Bool("clean", false, "borra la carpeta de sesiones de tramitar antes de diagnosticar")
	cmd.RunE = b.runDoctor
}

// runDoctor runs the body: no arguments, the diagnosis out.
func (b *builder) runDoctor(c *cobra.Command, args []string) error {
	if len(args) > 0 {
		e := errs.New(errs.TypeUsage, "`doctor` no lleva argumentos: diagnostica la instalación y ya está.")
		e.Detail = "argumentos de más: " + args[0]
		return e
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	clean, err := c.Flags().GetBool("clean")
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.DoctorWith(app.DoctorOptions{Clean: clean})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderDoctorJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderDoctorJSON(w, res)
	}
	return renderDoctorText(w, res)
}

// renderDoctorText writes one line per check, grouped by status: what is
// missing or broken first, because that is what the person came for.
func renderDoctorText(w io.Writer, res app.DoctorResult) error {
	if _, err := fmt.Fprintf(w, "Diagnóstico · alicante-cli %s · %s/%s · %s\n\n", res.Version, res.GOOS, res.GOARCH, res.Go); err != nil {
		return err
	}
	for _, status := range []string{app.DoctorError, app.DoctorMissing, app.DoctorUnchecked, app.DoctorOK} {
		printed := false
		for _, check := range res.Checks {
			if check.Status != status {
				continue
			}
			if !printed {
				if _, err := fmt.Fprintf(w, "%s\n", doctorStatusTitle(status)); err != nil {
					return err
				}
				printed = true
			}
			line := "  " + doctorStatusMark(status) + " " + check.ID + ": " + check.Detail
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
		}
		if printed {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: instalación local · %s\n", freshness(res.Meta))
	return err
}

// doctorStatusTitle is the heading of a status group.
func doctorStatusTitle(status string) string {
	switch status {
	case app.DoctorError:
		return "Con problemas"
	case app.DoctorMissing:
		return "Todavía no existe"
	case app.DoctorUnchecked:
		return "Sin comprobar (a propósito)"
	default:
		return "Correcto"
	}
}

// doctorStatusMark is the one-character mark of a check.
func doctorStatusMark(status string) string {
	switch status {
	case app.DoctorError:
		return "!"
	case app.DoctorMissing:
		return "-"
	case app.DoctorUnchecked:
		return "·"
	default:
		return "+"
	}
}

// renderDoctorJSON writes the §6.1 envelope with the diagnosis as the item.
func renderDoctorJSON(w io.Writer, res app.DoctorResult) error {
	item, err := marshalDoctor(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{item}, Meta: res.Meta})
}

// renderDoctorJSONL writes the same envelope as one line.
func renderDoctorJSONL(w io.Writer, res app.DoctorResult) error {
	item, err := marshalDoctor(res)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{item}, Meta: res.Meta})
}

// marshalDoctor encodes the diagnosis without HTML escaping.
func marshalDoctor(res app.DoctorResult) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(res); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
