package cli

import (
	"io"
	"os"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/spf13/cobra"
)

// This file holds the body of the `mcp` row (HERRAMIENTAS, MCP-01/MCP-03):
// the MCP server of ARRANQUE §9 — its tools (MCP-01), since MCP-02 its
// resources of normativa and its three prompts, since MCP-03 the choice
// between the stdio default and the streamable-HTTP transport, and since
// MCP-04 the --allow-tramitar that registers the six tramitar tools (D-16).
// The body hands the transport choice to the hook the composition root
// installs: stdout is the protocol channel in stdio and stays free in HTTP,
// so this command prints no index, no banner and no diagnostic of its own —
// everything it says goes to stderr (S8). internal/cli cannot import
// internal/mcp (AGENTS.md §5.1, the same reason the TUI crosses a RunTUI
// hook), so the server crosses this hook from cmd/alicante.

// RunMCP serves the MCP server (MCP-01 stdio, MCP-03 HTTP). The composition
// root (cmd/alicante) installs it; internal/cli and internal/mcp cannot
// import each other (AGENTS.md §5.1), so the server crosses this hook. The
// arguments are everything the server needs: the version it reports in
// initialize, the command index the `search` tool matches over, the transport
// options of MCP-03 in the cli-owned shape below, the protocol input, and the
// two streams — stdout carries only protocol frames in stdio and stays free
// in HTTP, stderr the diagnostics. A nil error is a clean session end; a
// non-nil one is a failure of internal/errs or of the server itself.
var RunMCP func(version string, commands []app.SearchCommand, opts MCPOptions, stdin io.Reader, stdout, stderr io.Writer) error

// MCPOptions carries the transport choice of the `mcp` row to the
// composition-root server (MCP-03). internal/cli cannot import internal/mcp
// (AGENTS.md §5.1), so the options cross this cli-owned shape and the
// composition root converts them; the server owns the security decisions
// (loopback default, token required outside loopback, constant-time
// comparison) and this file only refuses the combinations that are already
// wrong at the command surface.
type MCPOptions struct {
	// HTTP requests the streamable-HTTP transport instead of the stdio
	// default (S7: the two transports are exclusive).
	HTTP bool
	// HTTPAddr is the raw --http-addr value; empty means the loopback
	// default the server owns (S4).
	HTTPAddr string
	// Token is the bearer token of the HTTP transport (S4, S5). It crosses
	// here and the server compares it in constant time; no output of the
	// command ever prints it.
	Token string
	// AllowTramitar registers the tramitar tools in the server registry
	// (MCP-04, D-16). It crosses here and the composition root opens the
	// registry with it; without it the server keeps being read-only.
	AllowTramitar bool
}

// mcpStdinReader reads the protocol input of the server. Production reads
// the process stdin; the tests swap it, the same way newApp and RunTUI are
// swappable hooks.
var mcpStdinReader = func() io.Reader { return os.Stdin }

// tokenEnvVar is the environment variable the HTTP transport reads when
// --token is not given (S5): the person provides the token, the binary never
// invents or persists one.
const tokenEnvVar = "ALICANTE_MCP_TOKEN"

// mcpLong is the help text of the row: what the server serves, how an agent
// connects to it, and what --allow-tramitar opens (MCP-04).
const mcpLong = `Servidor MCP para agentes, sobre la entrada y la salida estándar o por HTTP.

  alicante mcp                       (un agente conecta por stdio)
  alicante mcp --http                (el mismo servidor en http://127.0.0.1:7861/mcp)
  alicante mcp --http --http-addr 0.0.0.0:9000 --token <secreto>

Las herramientas de lectura declaran readOnlyHint: true; la lista completa
sale de tools/list. Los resources alicante://regs/<id> y
alicante://regs/<id>/articles/<n> sirven el texto indexado de la normativa,
sin reescribir, y los prompts (normativa_pregunta, oposicion_estado,
cita_preparar) arman el mensaje del agente sin ejecutar nada. Cada
respuesta es el JSON del contrato: el sobre de §6.1 en éxito y el sobre de
§6.3 en error, con sus códigos de salida.

Con --allow-tramitar el registro añade las herramientas de tramitar
(D-16): tramitar_plan, tramitar_status y tramitar_shot (de lectura) y
tramitar_start, tramitar_fill y tramitar_click (destructiveHint: true).
El clic sobre un botón que presenta no acepta un confirm del agente: se le
pregunta a la persona por la elicitation de MCP con la captura de lo que se
va a presentar; si el cliente no la soporta, la herramienta responde
confirmation_required y el agente le pide a la persona que ejecute el
click --confirm en la CLI. Con --http, --allow-tramitar exige además el
token (--token o ALICANTE_MCP_TOKEN): sin él el comando responde un error
de uso sin abrir el socket.

Sin --http el transporte es stdio: la salida estándar es el canal del
protocolo, este comando no imprime el índice ni el banner, y el diagnóstico
va a la salida de error. Con --http el servidor escucha en 127.0.0.1 con el
puerto por defecto 7861 salvo --http-addr, y cada petición lleva
Authorization: Bearer <token> cuando hay token; fuera de loopback el token
es obligatorio y sin él el comando responde un error de uso sin abrir el
socket. El token se compara en tiempo constante y nunca se imprime ni se
registra; el anuncio del puerto va a la salida de error.

` + "`cita reservar`" + ` y ` + "`cita anular`" + ` existen en MCP como
appointments_book y appointments_cancel: piden el sí de la persona por
elicitation de MCP con el resumen de la cita (gestión, fecha, hora,
oficina y documento enmascarado) y nunca aceptan un confirm del agente;
sin soporte de elicitation responden confirmation_required con el comando
exacto de la CLI (--confirm). watch_list, watch_add, watch_run y
watch_remove espejan los subcomandos de watch sin pedir confirmación donde
la CLI tampoco la lleva.`

// registerMCPBody attaches the real body of the `mcp` row.
func registerMCPBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = mcpLong
	cmd.Flags().Bool("allow-tramitar", false, "registra las herramientas de tramitar (con --http exige también el token)")
	cmd.Flags().Bool("http", false, "sirve el protocolo MCP por HTTP en vez de stdio (loopback por defecto)")
	cmd.Flags().String("http-addr", "", "dirección host:puerto para --http (vacío: 127.0.0.1:7861, loopback; fuera de loopback exige --token)")
	cmd.Flags().String("token", "", "token que todo cliente remoto debe presentar como Authorization: Bearer (solo con --http; si falta, ALICANTE_MCP_TOKEN)")
	cmd.RunE = b.runMCP
}

// runMCP runs the body: read the transport flags, demand the token that
// --allow-tramitar requires with --http, and hand the transport choice to
// the composition-root hook, which serves the stdio default (S7) or HTTP
// (S4) over the registry the flag opens (D-16).
func (b *builder) runMCP(c *cobra.Command, _ []string) error {
	allowTramitar, err := c.Flags().GetBool("allow-tramitar")
	if err != nil {
		return usageFlag(err)
	}
	httpMode, err := c.Flags().GetBool("http")
	if err != nil {
		return usageFlag(err)
	}
	httpAddr, err := c.Flags().GetString("http-addr")
	if err != nil {
		return usageFlag(err)
	}
	token, err := c.Flags().GetString("token")
	if err != nil {
		return usageFlag(err)
	}
	// S7: the HTTP flags belong to the HTTP transport; in stdio they are
	// surface with no effect, which is a usage error, not a silent ignore.
	if !httpMode {
		var misused []string
		if c.Flags().Changed("http-addr") {
			misused = append(misused, "--http-addr")
		}
		if c.Flags().Changed("token") {
			misused = append(misused, "--token")
		}
		if len(misused) > 0 {
			e := errs.New(errs.TypeUsage, strings.Join(misused, " y ")+" solo tiene sentido con --http: sin él el transporte es stdio.")
			e.Detail = "El transporte por defecto es stdio (S7); --http-addr y --token solo configuran --http."
			return e
		}
	}
	// S5: the token comes from the person, via --token or the environment;
	// the binary never invents or persists one.
	if token == "" {
		token = os.Getenv(tokenEnvVar)
	}
	// S3: with --http, --allow-tramitar demands a token: a server that
	// registers the tramitar writes must not listen without authentication,
	// not even on loopback. The token is the same of the row: --token or
	// ALICANTE_MCP_TOKEN.
	if httpMode && allowTramitar && strings.TrimSpace(token) == "" {
		e := errs.New(errs.TypeUsage, "Con --http, --allow-tramitar exige un token: sin él el servidor registraría las herramientas de tramitar y quedaría expuesto sin autenticación. Pasa --token, exporta ALICANTE_MCP_TOKEN o quita --allow-tramitar.")
		e.Detail = "Con --allow-tramitar el registro añade tramitar_start, tramitar_fill y tramitar_click, que escriben (D-16): el socket no se abre sin token."
		return e
	}
	if RunMCP == nil {
		// The composition root installs the hook; a binary built without it
		// answers an internal failure instead of panicking.
		e := errs.New(errs.TypeInternal, "El servidor MCP no pudo arrancar.")
		e.Detail = "La raíz de composición no instaló el gancho RunMCP: reconstruye el binario con cmd/alicante."
		return e
	}
	return RunMCP(b.version, commandIndex(b), MCPOptions{
		HTTP:          httpMode,
		HTTPAddr:      httpAddr,
		Token:         token,
		AllowTramitar: allowTramitar,
	}, mcpStdinReader(), c.OutOrStdout(), c.ErrOrStderr())
}
