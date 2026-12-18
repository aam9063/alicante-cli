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
- **L4** (entrega de la rebanada): T1-T5 hechas. El pliegue vive en `internal/filter` (`Fold`/`Match`, paquete de contrato puro); el caso de uso en `internal/app/search.go` con la vista propia de la app (`SearchCommand`, `SearchHit`, `SearchResult`: sin cambio en `internal/model` ni en `schemas/`); el cuerpo de la fila en `internal/cli/search.go` (texto legible por bloques, `--json`, `--jsonl` y goldens `search.txt`/`search.json`/`search.jsonl`). El índice de comandos cruza de `internal/cli/index.go` a la app como vista (`app.WithCommandIndex`), porque cli solo habla con app (S5). Los tipos del resultado: hit `command` con clave de fila, nombre inglés, aliases, descripción, grupo, atajo y fila; hit `article` con norma, artículo, camino y fragmento, más `open` con `alicante normativa show <id> --article <n>`. `--in` valida el vocabulario cerrado de §5.1 en el caso de uso; `procedures`, `jobs`, `notices` y `council` se aceptan y el aviso nombra lo que falta (S4). En `meta` la frescura va con la convención de `regs search` (el instante de consulta y su edad), y el sello de sincronización por norma sigue en `regs show`; la frescura del índice como tal (un «sincronizado hace X») necesita un acceso barato que el adaptador actual no ofrece y se queda para cuando algún índice lo pida.
- **L5** (hallazgo del test RED de la app): el primer aviso de «sin índice todavía» nombraba `regs sync` aunque el bloque de normativa no se hubiera buscado; el test lo cazó y el aviso nombra el relleno solo cuando la normativa fue de la partida.
- **L6** (ronda de correcciones del review): (a) el aviso más útil era que **nada fijaba la regla de inicio de palabra**: los casos negativos usaban tokens ausentes, así que volver a coincidencia por subcadena habría pasado la suite. Añadido `TestMatchRequiresAWordStart` con los dos lados (`terra` sí, `habil` y `cita` en «Licitaciones» no). (b) el literal que abre un artículo estaba duplicado en tres sitios; ahora es `openArticleCommand()` en un solo lugar. (c) con dos argumentos el error decía «Falta el texto»; ahora distingue que sobra.
- **L7** (orden de bloques, decidido): con `--in regs,commands` la Normativa va primero, porque el orden de los bloques sigue el orden en que la persona pidió los ámbitos; sin `--in`, el defecto es comandos primero. Queda documentado en el Feature Map y fijado por test el caso por defecto.
