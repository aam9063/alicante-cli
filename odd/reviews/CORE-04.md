# Review report: CORE-04

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-10
- **Scope reviewed:** `dev..HEAD` en `al/core-04-store`: `internal/store/` (7 ficheros, ~1200 líneas con tests) y la dependencia `modernc.org/sqlite`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **blocker** | `internal/store/search.go` (`fragment`) | **Pánico en el camino central de la unidad.** Los offsets de la coincidencia se calculaban sobre el texto plegado y se aplicaban al texto original, que en bytes es más largo (una `á` precompuesta pasa de 2 bytes a 1 y las marcas NFD desaparecen). Con ~60 acentos tras la coincidencia: `PANIC: runtime error: slice bounds out of range [234:123]`, que escapaba de `SearchArticles` sin recuperación. El mismo desajuste cortaba runas a la mitad y devolvía UTF-8 inválido. Reproducido por el revisor con 100 `ó` descompuestas, la forma que deja el extractor de PDFs. | **Corregido.** La búsqueda y el recorte trabajan en runas y un mapa de índices (`foldIndex`) devuelve del plegado al original, así que los dos sistemas de offsets no pueden divergir. Tests con NFD, coincidencia al final del cuerpo y la frontera exacta que entraba en pánico. Sin `recover()` como arreglo. |
| major | `internal/store/migrate.go` | La migración 2 creaba `articles_fts` vacía sin rellenarla con los artículos que la migración 1 ya tenía: abrir una base `user_version = 1` dejaba la búsqueda devolviendo cero resultados **sin ningún error**. | **Corregido.** `backfillArticlesFTS` en Go dentro de la migración, idempotente. El test ahora busca inmediatamente después de `Open`, antes de cualquier re-sincronización, que es la aserción que habría cazado el defecto. |
| major | `internal/store/migrate.go` | La versión se leía fuera de la transacción y cada paso confirmaba por su cuenta: dos procesos abriendo la misma base vieja leían la misma versión y aplicaban el mismo paso. Hoy convergía solo porque todo era `IF NOT EXISTS`; el backfill y cualquier `ALTER TABLE` futuro lo rompen. | **Corregido.** `BEGIN IMMEDIATE`, relectura de `user_version` dentro de la transacción y salto del paso que otro proceso ya aplicó, sobre una conexión fijada. Test con dos `Open` concurrentes y recuento de filas de índice. |
| minor | `internal/store/store.go` | Los pragmas se aplicaban por `Exec` tras abrir, y `busy_timeout` iba después de `journal_mode`: una conexión de repuesto nacía sin ellos y un bloqueo inicial podía fallar antes de que existiera el timeout. | **Corregido.** Pragmas en el DSN (el driver los aplica a cada conexión nueva), `busy_timeout` primero. Test que fuerza una segunda conexión física y comprueba ambas. |
| minor | `internal/store/migrate.go` | `ON DELETE CASCADE` limpiaba `articles` pero no `articles_fts`: filas huérfanas en el índice, la deriva que la unidad debe impedir. | **Corregido.** Trigger de borrado en cascada sobre el índice, con test de que no queda ninguna fila huérfana ni ningún resultado fantasma. |
| minor | `internal/store/search.go` | Si la coincidencia estaba solo en el encabezado, el hit volvía con fragmento vacío. | **Corregido.** Retrocede al encabezado. |
| minor | `internal/store/perf_test.go` | El límite de 100 ms se medía contra textos sintéticos de ~250 bytes y sobre la media. | **Corregido.** Textos de 2-4 KB, aserción sobre el peor de 30, y comentario de que el presupuesto de §8.2 se verifica de nuevo de punta a punta en `internal/cli`. |
| nit | `internal/store/search.go` | El plegado colapsa pares como `año`/`ano` sin test que lo documente. | **Corregido.** Test que fija el compromiso y comentario del mapa citando S7. |

## Veredicto

Reject en la primera ronda → **correcciones aplicadas y verificadas**. El revisor aprobó el esqueleto (migraciones transaccionales, `ReplaceArticles` re-sincronizando tabla e índice en una transacción, todas las consultas parametrizadas, el constructor de FTS que solo admite letras y dígitos, y `watch_state` demostrando P-07 con esquema y escaneo en disco) y rechazó por el pánico y por el hueco de la migración. Los ocho hallazgos están corregidos con evidencia RED→GREEN observada: el mismo input que entraba en pánico ahora devuelve un fragmento UTF-8 válido, y el test de upgrade busca justo después de `Open`.

### Not verified

- **`-race` no se ejecutó**: este host Windows no tiene compilador de C, y `go test -race` no compila sin cgo. Sustituido por cinco repeticiones limpias de los dos tests de concurrencia. Si el host de review tiene gcc/clang, corresponde repetir `go test ./internal/store/ -race` antes de dar por buena la parte de concurrencia.
- Locking real con dos procesos sobre el mismo fichero y sistemas de ficheros de red.
- Rendimiento de punta a punta de `regs search` (CLI y TUI): fuera de la superficie de este commit.
- La migración a una versión 3 futura: el patrón queda fijado y probado con dos versiones, no con tres.
