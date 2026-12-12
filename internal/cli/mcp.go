package cli

import (
	"io"
	"os"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/spf13/cobra"
)

// This file holds the body of the `mcp` row (HERRAMIENTAS, MCP-01): the
// stdio server of ARRANQUE §9 — its tools (MCP-01) and, since MCP-02, its
// resources of normativa and its three prompts. The body refuses
// --allow-tramitar until MCP-04 and hands the process stdio to the hook the
// composition root installs: stdout is the protocol channel, so this
// command prints no index, no banner and no diagnostic of its own —
// everything it says goes to stderr (S7). internal/cli cannot import
// internal/mcp (AGENTS.md §5.1, the same reason the TUI crosses a RunTUI
// hook), so the server crosses this hook from cmd/alicante.

// RunMCP serves the MCP stdio server (MCP-01). The composition root
// (cmd/alicante) installs it; internal/cli and internal/mcp cannot import
// each other (AGENTS.md §5.1), so the server crosses this hook. The
// arguments are everything the server needs: the version it reports in
// initialize, the command index the `search` tool matches over, the
// protocol input, and the two streams — stdout carries only protocol
// frames, stderr the diagnostics. A nil error is a clean session end; a
// non-nil one is a failure of internal/errs or of the server itself.
var RunMCP func(version string, commands []app.SearchCommand, stdin io.Reader, stdout, stderr io.Writer) error

// mcpStdinReader reads the protocol input of the server. Production reads
// the process stdin; the tests swap it, the same way newApp and RunTUI are
// swappable hooks.
var mcpStdinReader = func() io.Reader { return os.Stdin }

// mcpLong is the help text of the row: what the server serves, how an agent
// connects to it, and what it refuses until MCP-04.
const mcpLong = `Servidor MCP para agentes, sobre la entrada y la salida estándar.

  alicante mcp < tools.jsonl            (un agente conecta por stdio)

Las herramientas son solo de lectura y cada una declara readOnlyHint: true;
la lista completa sale de tools/list. Los resources alicante://regs/<id> y
alicante://regs/<id>/articles/<n> sirven el texto indexado de la normativa,
sin reescribir, y los prompts (normativa_pregunta, oposicion_estado,
cita_preparar) arman el mensaje del agente sin ejecutar nada. Cada
respuesta es el JSON del contrato: el sobre de §6.1 en éxito y el sobre de
§6.3 en error, con sus códigos de salida.

La salida estándar es el canal del protocolo: este comando no imprime el
índice ni el banner, y el diagnóstico va a la salida de error.

Las herramientas de tramitar llegan con MCP-04 y piden --allow-tramitar;
hasta entonces la opción se rechaza. ` + "`cita reservar`" + ` y ` + "`cita anular`" + `
no existen en MCP (D-05): el agente le da a la persona el comando de CLI.`

// registerMCPBody attaches the real body of the `mcp` row.
func registerMCPBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = mcpLong
	cmd.Flags().Bool("allow-tramitar", false, "registra las herramientas de tramitar (llega con MCP-04)")
	cmd.RunE = b.runMCP
}

// runMCP runs the body: refuse the flag of MCP-04, and serve the tools the
// composition-root hook builds over the process stdio until the client
// closes the session.
func (b *builder) runMCP(c *cobra.Command, _ []string) error {
	// The tramitar tools are MCP-04: the flag exists so agents get a clear
	// refusal with the task named, and not a silent ignore (§5.2). When
	// MCP-04 lands, this check becomes the --allow-tramitar wiring of D-16.
	if allowed, err := c.Flags().GetBool("allow-tramitar"); err != nil {
		return usageFlag(err)
	} else if allowed {
		e := errs.New(errs.TypeUsage, "La opción --allow-tramitar todavía no registra nada: las herramientas de tramitar llegan con MCP-04. Mientras tanto este servidor solo sirve herramientas de lectura, y `cita reservar` y `cita anular` no existen en MCP.")
		e.Detail = "El flag pertenece a MCP-04 (D-16): sin él, ninguna herramienta mutante se registra."
		return e
	}
	if RunMCP == nil {
		// The composition root installs the hook; a binary built without it
		// answers an internal failure instead of panicking.
		e := errs.New(errs.TypeInternal, "El servidor MCP no pudo arrancar.")
		e.Detail = "La raíz de composición no instaló el gancho RunMCP: reconstruye el binario con cmd/alicante."
		return e
	}
	return RunMCP(b.version, commandIndex(b), mcpStdinReader(), c.OutOrStdout(), c.ErrOrStderr())
}
