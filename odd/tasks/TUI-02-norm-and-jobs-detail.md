# TUI-02 · detalle de norma con artículos y de oposición con historial

Rama: `al/tui-02` · Ola 8 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §15, Ola 8, verbatim: «| TUI-02 | Detalle de norma con navegación por artículos y de oposición con historial |».

**S2.** Lo que TUI-01 dejó hecho manda: la TUI navega con una pila (`home → grupo → pantalla de datos`), los datos entran por un **loader inyectado** desde la raíz de composición, y toda llamada va con contexto acotado y su error en la nota de la pantalla. Esta tarea **añade** dos pantallas; no rehace la navegación ni el loader.

**S3.** AGENTS.md §5.1, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app`», y la razón por la que el loader existe: `internal/tui` no importa `internal/app` ni ninguna fuente; los datos cruzan por `cmd/alicante`. **No se toca `internal/archtest`.**

**S4.** **Norma con artículos**: la pantalla de una norma muestra su título, su referencia de boletín y sus artículos, y se navega **artículo a artículo** con las teclas que ya existen (`↑/↓`, `pgup/pgdn`) sin salir de la pantalla. El texto es el del índice local, **tal cual** (P-04): no se resume ni se reescribe. Si el índice no tiene la norma —o no hay índice todavía— la pantalla lo **dice** y sugiere `alicante normativa sincronizar`; no muestra una norma vacía como si la fuente no tuviera artículos.

**S5.** **Oposición con historial**: la pantalla de una convocatoria muestra su estado y el **historial observado**, cada entrada con su fecha, y con la misma frase que el CLI: el historial es **lo que este programa ha visto**, no un dato publicado como historia oficial (OPO-02). Si no hay observaciones anteriores, lo dice.

**S6.** Las dos pantallas respetan lo que ya está pinzado: banner y color solo con terminal y sin `NO_COLOR`, `esc` vuelve un nivel y `q` sale, los atajos numéricos solo actúan en el inicio, y **los goldens existentes no cambian** (se añaden los nuevos).

**S7.** Nada de red nueva: las pantallas leen por los casos de uso que ya existen (`RegsShow`, `Job`). Una fuente caída se ve como nota en la pantalla, no como cierre de la TUI.

**S8.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/TUI-02.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S2, S4, S7 | La norma con sus artículos navegables artículo a artículo, con el texto indexado y su error honesto cuando no hay | `internal/tui/`, `cmd/alicante/screens.go` |
| T2 | S2, S5, S7 | La convocatoria con su historial observado y su frase | `internal/tui/`, `cmd/alicante/screens.go` |
| T3 | S6 | Goldens nuevos de las dos pantallas (80x24 y 120x40 si aportan algo) y el test de navegación | `internal/tui/testdata/golden/`, `internal/tui/` |
| T4 | S8 | Las filas «Pantalla TUI:» de `regs` y de `jobs` en el Feature Map | `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 9c51667): TUI-01 y MCP-01/02 mergeados. La TUI tiene pantallas por grupo, de cita y de trámite; el detalle de norma y de oposición es lo que falta de esta tarea. `make preview-color` renderiza las pantallas a HTML para revisarlas.
- **L3** (por qué esta tarea ahora): no necesita ninguna fuente nueva: lee del índice local de normativa y del listado de oposiciones que ya existen.
