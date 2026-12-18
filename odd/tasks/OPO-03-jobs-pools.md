# OPO-03 · `jobs pools` (bolsas de empleo temporal)

Rama: `al/opo-03` · Ola 4 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `jobs pools` | `bolsas` | Bolsas de empleo temporal |». Es decir: el subcomando `pools` de `jobs` y el alias de primer nivel `bolsas` son la misma orden, y la fila del índice dice «Bolsas de empleo temporal».

**S2.** ARRANQUE §15, Ola 4, verbatim: «| OPO-03 | `jobs pools` |».

**S3.** ARRANQUE §2, tabla de fuentes, verbatim: «| SRC-BOLSAS | Empleo temporal y bolsas `www.alicante.es/es/contenidos/empleo-temporal-ayuntamiento` | Convocatorias de bolsas | HTML | [S] SPIKE-04 |». La fila legal de `docs/legal.md` está firmada el 2026-12-11 con la nota «sin lectura en origen»: la firma autoriza a trabajar la fuente, no acredita aviso legal ni `robots.txt`, y ambos se leen y se anotan antes de escribir el paquete (P-12). El HTML se lee, no se adivina: la forma está en `testdata/oposiciones/bolsas/` (`bolsas.listado.main.html`, `bolsa.2026.n501.id1.main.html`, `empleo-temporal-ayuntamiento.main.html`).

**S4.** P-07 y AGENTS.md, «Nunca»: «Guardar o versionar datos personales, propios o de terceros». Una bolsa de empleo temporal es, por definición, una lista de personas: este comando sirve **convocatorias y sus estados**, nunca integrantes, puntuaciones, DNI ni nombres de personas. Si la captura trae nombres, se quedan fuera del modelo, de la salida y de los goldens; y el test lo pinza.

**S5.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S6.** AGENTS.md §5.1, restricciones duras que este comando toca, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF»; «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S7.** Filtros y banderas comunes de ARRANQUE §5.2 (`--json`, `--jsonl`, `--limit`, `--refresh`, `--offline`), más los filtros que el listado realmente permita con los hechos de SPIKE-04: año y texto. Nada de filtros que la fuente no pueda responder; si un filtro no se puede aplicar en el origen, se aplica sobre lo leído y el `meta.notice` lo dice.

**S8.** Una lista vacía es un resultado válido: exit 0, lista vacía y `meta` con la fuente y su frescura, nunca un error ni datos inventados. Una fuente caída es `upstream_unavailable` (exit 5) con el mensaje de la fuente, no una lista vacía disfrazada.

**S9.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». El alias `bolsas` ya tiene fila en el índice (atajo 10) y entrada en `docs/feature-map.md` con `Estado: pendiente`: la fila se actualiza, no se duplica. Informe de review en `odd/reviews/OPO-03.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S6 | Paquete de la fuente: listado de bolsas y su ficha, con `httpx` y su caché, a partir de las capturas | `internal/source/bolsas/` |
| T2 | S1, S4, S7 | Caso de uso `App.JobPools(ctx, JobPoolsQuery)`: convocatorias con año, nombre, estado y documentos; sin personas | `internal/app/` |
| T3 | S1, S2, S7, S8 | Cuerpo real de `pools`/`bolsas` y del subcomando `jobs pools`: alias, filtros comunes, `--json`/`--jsonl`, códigos de salida | `internal/cli/` |
| T4 | S5, S6, S9 | Render legible, `schemas/`, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = cf5a6d7): TUI-01 (PR 46) y OPO-02 (PR 47) mergeados. `pools` existe en el árbol de comandos como stub (`internal/cli/commands.go:63`, alias `bolsas`, grupo `empleo`, familia `jobs`) y responde «Este comando todavía no está implementado.» No hay paquete `internal/source/bolsas/` todavía, y sí capturas de SPIKE-04 en `testdata/oposiciones/bolsas/`.
