# MCP-03 · transporte HTTP

Rama: `al/mcp-03` · Ola 8 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §9, verbatim: «Transporte HTTP copiado de trafico-cli (loopback por defecto, token fuera de loopback). Con `--http`, `--allow-tramitar` exige además `--token`.»

**S2.** ARRANQUE §9, verbatim: «MCP remoto por HTTP: desde MCP-03, copiado de trafico-cli (D-11).» y §15: «| MCP-03 | Transporte HTTP (copia de trafico-cli) |».

**S3.** Lo que MCP-01 y MCP-02 dejaron hecho manda: el servidor vive en `internal/mcp`, los resguardos en el registro, y `internal/cli` **no** importa `internal/mcp` (el cruce es `cli.RunMCP` en la raíz de composición). Este corte **añade un transporte**; no cambia las herramientas, los resources ni los prompts.

**S4.** **Loopback por defecto**: sin bandera de dirección, `--http` escucha en `127.0.0.1` (y en el puerto que se indique, con un defecto documentado). Escuchar en una dirección no loopback **exige token**: sin `--token`, el comando responde error de uso y no abre el socket. Una sola bandera no debe poder exponer el servidor sin autenticación.

**S5.** **El token se compara en tiempo constante** (`crypto/subtle`), **nunca** se imprime, ni se registra en logs, ni aparece en un mensaje de error. Una petición sin token o con token equivocado responde **401** y no filtra si el token existía.

**S6.** Con `--allow-tramitar` (cuando exista, MCP-04) el token es obligatorio también en loopback (§9). En este corte `--allow-tramitar` sigue rechazándose como en MCP-01: la regla que se implementa es la del transporte, y la del flag queda escrita para MCP-04.

**S7.** El transporte **stdio sigue siendo el defecto** y no cambia su comportamiento. `--http` y stdio son excluyentes: pedir los dos es error de uso.

**S8.** AGENTS.md §5.1 y §9: ninguna herramienta mutante sin `--allow-tramitar` (el registro ya lo garantiza y no se toca); `stdout` sigue siendo el protocolo en stdio; el servidor HTTP no escribe en `stdout` más que el aviso de arranque que corresponda **a `stderr`**.

**S9.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/MCP-03.md`.

**S10.** Sin dependencia nueva más allá del SDK de MCP que ya está (`modelcontextprotocol/go-sdk`), que trae el transporte HTTP.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S4, S5, S7 | El transporte HTTP en `internal/mcp`: dirección, puerto, token obligatorio fuera de loopback, comparación en tiempo constante, `401` sin filtrar | `internal/mcp/` |
| T2 | S4, S6, S7 | Las banderas del comando: `--http`, dirección y puerto, `--token`; stdio por defecto; excluyentes; errores de uso claros | `internal/cli/mcp.go` |
| T3 | S1, S5, S8 | Tests: arranque en loopback y petición real con el cliente del SDK, `401` sin token y con token equivocado, rechazo de escuchar fuera sin token, stdio intacto, y que el token no aparece en ningún log | `internal/mcp/`, `internal/cli/` |
| T4 | S9 | La fila `mcp` del Feature Map con el transporte y sus trampas | `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 163b571): MCP-01 (stdio, 26 herramientas), MCP-02 (resources y prompts), TUI-02 y las olas 4 y 5 mergeadas. `internal/mcp` tiene registro, servidor y adaptadores; el transporte es stdio.
- **L3** (por qué ahora): no necesita ninguna fuente externa, y es la última pieza de MCP que no depende de `tramitar` (MCP-04) ni de fuentes bloqueadas.
