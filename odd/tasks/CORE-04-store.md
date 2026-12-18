# CORE-04 · Store SQLite con FTS5 y migraciones

Rama `al/core-04-store`, worktree `C:/Users/alber/orca/alicante-cli-wt/core-04-store`, base `al/ops-01-esqueleto` (OPS-01).
Dueño de superficie: `internal/store/` (más la dependencia `modernc.org/sqlite` en `go.mod`/`go.sum`).

## Specs

**S1.** ARRANQUE §15, verbatim: «| CORE-04 | Store SQLite con FTS5 y migraciones | Test de búsqueda con acentos y valenciano |»

**S2.** ARRANQUE §7.3, verbatim: «- `regulations`, `articles` con índice FTS5 para `regs search` (texto público, sin datos personales).
- `job_status_history` para el historial de estados que observamos.
- `watch_state` con identificador y hash de la última entrada vista. Nunca el contenido de edictos.
- `profiles` opcional para citas: cifrado no; se avisa de que vive en un fichero `0600` y se puede borrar con `alicante profile rm`.
- Sesiones de tramitar: **fuera de SQLite**. Un directorio temporal `0700` por sesión con la URL de conexión (`0600`), el perfil del navegador y las capturas. `close`, la caducidad o `alicante doctor --clean` lo borran entero. Nunca se guardan los datos que se rellenaron.»

**S3.** ARRANQUE §8.1, verbatim: «| SQLite | `modernc.org/sqlite` con FTS5 | Sin CGO |»

**S4.** ARRANQUE §3 P-07, verbatim: «Los edictos y boletines pueden contener nombres y documentos de terceros: se muestran al vuelo, no se indexan ni se guardan en la base local, y las vigilancias solo guardan el identificador y el hash de la entrada.»

**S5.** ARRANQUE §8.2, verbatim: «`internal/app` es la única puerta para `cli`, `mcp` y `tui`.»

**S6.** ARRANQUE §4, verbatim: «| `Regulation` | `id`, `title`, `kind` (`ordenanza_fiscal`, `ordenanza`, `reglamento`, `estatutos`, `instruccion`, `criterio_urbanistico`, `decreto`, `otra`), `subkind` (impuesto, tasa, precio público...), `area`, `approved_by`, `approved_at`, `bulletin` (`{name: "BOP", number, date}`), `in_force_from`, `pdf_url`, `sha256`, `articles[]` |
| `Article` | `regulation_id`, `number`, `heading`, `text`, `path` (título/capítulo/sección) |»

**S7.** ARRANQUE §5.4, verbatim: «| Artículos de normativa y normativa urbanística | FTS5 del índice local (`regs sync`) |» — y el pliegue: «Coincidencia difusa (pliegue de mayúsculas, tildes y valenciano: `inhabil` encuentra `inhàbils`)»

**S8.** AGENTS.md §4, verbatim: «Rendimiento: el arranque de `alicante --help` por debajo de 50 ms; `regs search` sobre el índice completo por debajo de 100 ms; nada de red en el camino de `--offline`.»

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S1, S3 | Apertura de la base con `modernc.org/sqlite` (sin CGO), pragmas de concurrencia y cierre limpio | pendiente |
| T2 | S1 | Migraciones versionadas: esquema inicial y camino para añadir la siguiente sin romper una base existente | pendiente |
| T3 | S2, S6 | Tablas `regulations`, `articles`, `job_status_history`, `watch_state`, con sus claves y campos de la §4 | pendiente |
| T4 | S2, S4, S7 | Índice FTS5 de artículos con pliegue de mayúsculas, tildes y valenciano; búsqueda con fragmento y referencia al artículo; nada de edictos ni de contenido con datos de terceros | pendiente |
| T5 | S1, S7 | Tests: búsqueda con acentos y valenciano (`inhabil` encuentra `inhàbils`), migración desde una base vacía y desde la versión anterior, `watch_state` guardando solo identificador y hash | pendiente |
| T6 | S8 | Test de rendimiento de la búsqueda sobre el índice, con un tamaño de referencia y un límite explícito | pendiente |

## Log

- **L1** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L2** (petición del humano, verbatim): «Vamos a empezar este proyecto. Dentro tienes los dos md para que los leas. Lo primero de todo crea la rama main y push al repo remoto y como default branch, sacas dev e igual al repo y a partir de ahi empiezas a trabajar»
- **L3** (decisión): Ola 1 autorizada por L1/L2 y por ARRANQUE §0 y §17. CORE-04 va en su propio worktree porque su superficie (`internal/store/`) no la toca ninguna otra unidad del lote.
- **L4** (restricción de esta unidad): no importar `internal/output`, `internal/errs`, `internal/config`, `internal/httpx` ni `internal/model` (MODEL-01 se escribe en paralelo). Definir los tipos de fila aquí mismo, con los nombres de columna de la §4, y dejar el mapeo a los modelos de dominio para `internal/app`.
- **L5** (restricción de plataforma): los tests usan una base temporal por test, nunca la del usuario, y pasan en Linux, macOS y Windows.
