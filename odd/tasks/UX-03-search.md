# UX-03 · `search`: buscador universal (primera rebanada)

Rama `al/ux-03-search`, base `dev` (`f87fabe`, con la Ola 3 cerrada).

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| UX-03 | Buscador universal (`search`, `/` en la TUI, herramienta MCP) sobre comandos y catálogo; se amplía solo con cada índice nuevo |»

**S2.** ARRANQUE §5.1, verbatim: «| `search TEXT [--in commands,regs,procedures,jobs,notices,council]` | `buscar` | Buscador universal: comandos, artículos de normativa, trámites, oposiciones, edictos y plenos en una sola lista ordenada |»

**S3.** ARRANQUE §5.4, verbatim: «Una sola caja (`/` en la TUI, `alicante search` en la CLI, `search` en MCP) que busca a la vez en:» … «| Comandos, alias y descripciones del índice | Coincidencia difusa (pliegue de mayúsculas, tildes y valenciano: `inhabil` encuentra `inhàbils`) |» y «| Artículos de normativa y normativa urbanística | FTS5 del índice local (`regs sync`) |» … «Sin red: si el índice no está, lo dice y propone `alicante regs sync`.»

**S4.** **Alcance de esta rebanada, decidido:** solo entran las dos fuentes que hoy tienen índice real: **los comandos** (el índice agrupado, en proceso) y **los artículos de normativa** (el FTS que llena `regs sync`, que incluye también la normativa urbanística desde URB-01). Trámites, oposiciones, edictos y plenos **no tienen índice local**: se aceptan en `--in` solo si se puede decir que no están indexados todavía, y con un aviso que nombra lo que falta. Prometerlos sin índice sería un no-op o una promesa falsa.

**S5.** AGENTS.md §5.1, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app`», y «Sin escapes de tipos: ni `interface{}`/`any` en modelos públicos».

**S6.** P-04 y P-08: un resultado sin índice no se inventa; la frescura del índice (cuándo se sincronizó) va en `meta`.

**S7.** `internal/store` ya sabe buscar: `SearchArticlesIn(query, kind, area, limit)` con pliegue de acentos (`foldText`), y `internal/cli/index.go` tiene el índice agrupado con alias y descripciones en español. Se reutilizan ambos.

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S3, S7 | Búsqueda difusa sobre los comandos: pliega mayúsculas, tildes y valenciano (`inhabil` encuentra `inhàbils` y `inhabiles`), busca en el alias en español, en el nombre inglés y en la descripción, y devuelve el comando con su grupo y su atajo |
| T2 | S3, S7 | Búsqueda de artículos en el FTS local, reutilizando `SearchArticlesIn`, con su fragmento |
| T3 | S2, S4 | `App.Search`: junta los dos orígenes en una sola lista ordenada (primero los comandos, luego los artículos, cada bloque con su cabecera), `--in` con el vocabulario cerrado de §5.1 —un valor fuera de la lista es error de uso— y el aviso honesto de lo que no está indexado todavía |
| T4 | S2, S5 | Cuerpo de la fila `search` (alias `buscar`): texto legible agrupado, `--json`, `--jsonl`, goldens y entrada del Feature Map en el mismo PR |
| T5 | S4, S6 | Tests: `inhabil` encuentra `inhabiles`; una consulta solo de artículos devuelve fragmentos y el comando que los abre; índice vacío → aviso con `regs sync`; `--in council` → el aviso de que el índice de plenos no existe; sin red nunca |

## Log

- **L1** (petición del humano, verbatim): «no, nada de pedir nada. Sigue con lo demas».
- **L2** (alcance, decidido): la carta dice «se amplía solo con cada índice nuevo», y hoy solo hay dos índices reales (comandos y artículos de normativa). Esta rebanada entrega esos dos y **declara** lo que falta; añadir trámites, oposiciones, edictos y plenos es una tarea por índice, cuando cada uno tenga el suyo.
- **L3** (TUI y MCP): el `/` de la TUI y la herramienta `search` de MCP consumen este mismo caso de uso; se entregan cuando existan sus olas (TUI-01 y MCP-01), no aquí.
