# MCP-02 · resources de normativa y prompts

Rama: `al/mcp-02` · Ola 8 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §9, verbatim: «Resources: `alicante://regs/<id>` y `alicante://regs/<id>/articles/<n>` para que el agente cite texto exacto.»

**S2.** ARRANQUE §9, verbatim: «Prompts: "¿qué dice la normativa sobre...?", "estado de mi oposición", "preparar una cita".»

**S3.** Lo que MCP-01 dejó hecho manda: el servidor vive en `internal/mcp`, los resguardos están en el registro, y `internal/cli` **no** importa `internal/mcp` (el cruce es el hook `cli.RunMCP` de la raíz de composición). Esta tarea **no cambia** esa estructura ni la regla de §5.1.

**S4.** Los resources **leen del índice local de normativa**, el mismo que sirve `regs show` y `regs search`, y **no** descargan nada: si el índice no tiene esa norma, el resource responde un error honesto (no un contenido vacío). El texto servido es el que ya está indexado, **sin reescribirlo**: el agente lo cita tal cual (P-04).

**S5.** El resource por artículo existe **si y solo si** ese artículo está en el índice: `alicante://regs/<id>/articles/<n>` con `n` fuera de rango responde error, no el artículo más cercano. Ni un carácter inventado, ni un resumen: texto exacto es el contrato.

**S6.** Los prompts son plantillas de MCP que **no ejecutan nada**: arman un mensaje para que el agente sepa qué pedir y con qué herramienta. No inventan datos, no llaman a la red y no prometen lo que el CLI no hace: el prompt de la cita dice que reservar lo hace **la persona** con el CLI y `--confirm` (D-05), y el de la oposición, que el historial de estados es **lo que este programa ha observado** (como en OPO-02).

**S7.** AGENTS.md §5.1, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Sin `--allow-tramitar`, ninguna herramienta MCP es mutante (todas `readOnlyHint: true`)». Los resources y los prompts tampoco escriben nada.

**S8.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/MCP-02.md`.

**S9.** El transporte sigue siendo stdio (el de MCP-01) y el SDK oficial que ya está en `go.mod`: no se añade dependencia nueva.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S1, S4, S5 | Registro de resources: la norma completa y el artículo suelto, con sus errores honestos | `internal/mcp/` |
| T2 | S2, S6 | Los tres prompts, con lo que el agente debe hacer y lo que la persona hace | `internal/mcp/` |
| T3 | S3, S7, S9 | Conectar resources y prompts al servidor de MCP-01 sin tocar el hook ni el registro de herramientas | `internal/mcp/`, `internal/cli/mcp.go` |
| T4 | S4, S5, S6, S8 | Tests (contrato del texto, artículo fuera de rango, prompts sin datos) y la fila del Feature Map | `internal/mcp/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 294214d): MCP-01 mergeado (26 herramientas, stdio, hook `RunMCP`, `archtest` intacto). `internal/mcp` existe con registro y servidor; los resources y los prompts son lo único de §9 que falta para tener el servidor completo de lectura.
- **L3** (por qué esta tarea ahora): no necesita ninguna fuente externa nueva; lee del índice local de normativa, que ya existe.
- **L4** (implementación T1–T4): resources como plantillas del SDK (`alicante://regs/{id}` y `alicante://regs/{id}/articles/{n}`) registradas en el registro (`internal/mcp/resources.go`) y conectadas al servidor en `server.go`; leen por `a.RegsShow` (el caso de uso de `regs show`, que nunca descarga nada) y sirven el texto indexado byte por byte. El texto de la norma es el de cada artículo con una línea en blanco entre artículos (la partición del PDF ya guarda la cabecera dentro del texto). Fuera de rango o norma ausente: error tipado → error de protocolo resource-not-found de SEP-2164 (-32602, datos con la URI), nunca contenido vacío ni artículo cercano. Prompts (`internal/mcp/prompts.go`): `normativa_pregunta` (tema), `oposicion_estado` (convocatoria) y `cita_preparar` (gestión), plantillas puras que no ejecutan nada. El gancho `cli.RunMCP`, el registro de herramientas y `internal/archtest` no cambian; `internal/cli/mcp.go` solo lleva la ayuda al día. Fila del `mcp` actualizada en `docs/feature-map.md`.
