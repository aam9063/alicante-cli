# TUI-03 · El buscador de la TUI sobre todos los índices

Rama `al/tui-03` (worktree `alicante-cli-wt/tui-03`) desde `dev` · olas 2 y 8
(experiencia de terminal) · `internal/tui/` con tests `teatest` y goldens de
pantalla. Hoy el pie de la pantalla de inicio dice `/  buscar en todo` pero la
tecla `/` contesta «pendiente en la TUI» (`internal/tui/home.go`); el buscador
universal del caso de uso ya existe (`internal/app/search.go`, UX-03) y sirve a
`alicante search` y a la herramienta MCP `search`. Esta tarea conecta la caja de
la TUI a ese mismo buscador, sobre todos los índices.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 8: agentes y publicación»), verbatim:
  > | TUI-03 | Buscador de la TUI sobre todos los índices |

- **S2** — Buscador universal (docs/ARRANQUE.md §5.4), verbatim:
  > **Buscador universal (UX-03).** Una sola caja (`/` en la TUI, `alicante search` en la CLI, `search` en MCP) que busca a la vez en:
  >
  > | Dónde | Cómo |
  > |---|---|
  > | Comandos, alias y descripciones del índice | Coincidencia difusa (pliegue de mayúsculas, tildes y valenciano: `inhabil` encuentra `inhàbils`) |
  > | Artículos de normativa y normativa urbanística | FTS5 del índice local (`regs sync`) |
  > | Catálogo de trámites | Índice local del catálogo |
  > | Oposiciones | Último listado en caché |
  > | Edictos y órdenes del día del Pleno | Solo lo que está en caché, sin guardar datos personales (P-07) |
  > | Equipamientos y calles | Índice local de equipamientos y callejero oficial |
  > | Vivienda | Programas, promociones y convocatorias en caché |
  > | Deportes | Cursos de la temporada, instalaciones, fechas y normas en caché |
  >
  > Resultados agrupados por tipo, con la acción al pulsar `enter` (abrir la norma en el artículo, la ficha del trámite, la convocatoria, o ejecutar el comando). En la CLI, `alicante search "terrazas ruido"` devuelve la misma lista en texto o `--json`. Sin red: si el índice no está, lo dice y propone `alicante regs sync`.

- **S3** — La TUI (docs/ARRANQUE.md §5.4), verbatim:
  > **TUI (TUI-01..03).** Pantalla de inicio (banner + índice), una pantalla por grupo, el buscador, y vistas de detalle para norma (con navegación por artículos), oposición (con historial de estados), cita (huecos por día) y sesión de tramitar (fase, campos, botones; la vista en directo se abre en el navegador). Llama a las mismas funciones de `internal/app` que la CLI y el MCP; no parsea nada por su cuenta.

- **S4** — El pie del índice (docs/ARRANQUE.md §5.4), verbatim:
  >   /  buscar en todo       ?  ayuda       q  salir

- **S5** — Principios que tocan al buscador (docs/ARRANQUE.md §3), verbatim:
  > | P-01 | **Texto legible por defecto** en stdout; con `--json`, un único valor JSON (o JSONL con `--jsonl`). Diagnóstico solo en stderr. |
  > | P-07 | **Datos personales fuera.** Lo que la persona da para una cita (DNI/NIE, teléfono, correo) no se guarda salvo que lo pida (`profile`, en config `0600`). Los edictos y boletines pueden contener nombres y documentos de terceros: se muestran al vuelo, no se indexan ni se guardan en la base local, y las vigilancias solo guardan el identificador y el hash de la entrada. |
  > | P-14 | **Se usa sin leer el manual.** Cada comando tiene salida legible pensada para leerse (no un volcado de JSON), aparece en el índice de su grupo y se encuentra con el buscador. Si no está en el índice, no está terminado. |

- **S6** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Banner y color solo con terminal en stdin y stdout; nunca con `--json`, en tubería o en CI; `NO_COLOR` y `ALICANTE_NO_BANNER` respetados | `internal/tui/banner_test.go` + test punta a punta |
  > | Todo comando visible está en un grupo del índice; el índice y la ayuda coinciden con su golden | `internal/cli/help_test.go` |
  > | Ningún test de PR toca la red | `httpx` en modo test falla si el host no es `127.0.0.1` |
  > | `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |

  Y §2 (Skill de verificación), verbatim:
  > | TUI | `make tui-smoke` (teatest con tamaño fijo y golden de pantalla: inicio con banner e índice, buscador, una pantalla por grupo) |

- **S7** — Orden y límites del dueño (2026-12-16), verbatim:
  > Después de la ola 2B: TUI-03, REL-01 y las docs públicas (docs/sources.md no existe; faltan cli-spec.md, mcp.md, adr/ y glossary.md).

  > LÍMITES: nada inventado; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona.

## Tasks

- T1 · S1–S7 · escritor `gentle-ai-worker` · `internal/tui/`: la tecla `/` abre la caja de búsqueda de verdad (sustituir el «pendiente en la TUI»), consulta `internal/app` (`Search`, todos los ámbitos por defecto: comandos, normativa, trámites, oposiciones, edictos y pleno, equipamientos y calles, vivienda, deportes — los que el caso de uso sirva), pinta los resultados **agrupados por tipo** con su etiqueta en español y la acción al pulsar `enter` (abrir la pantalla de detalle si existe o ejecutar/indicar el comando como hace la CLI), `esc` cierra/atrás, `q` sale; estado sin resultados honesto; si falta un índice, el aviso de `internal/app` que lo dice y propone `alicante regs sync`; nada de parsear fuentes en `internal/tui` (solo `internal/app`); el pie sigue siendo el de S4 sin la palabra «pendiente»; respeta `NO_COLOR` y el tamaño fijo de los tests (sin anchos mágicos) · commit: (pendiente)
- T2 · S6 · escritor `gentle-ai-worker` · tests `teatest` + goldens de pantalla en `internal/tui/testdata/golden/` (caja abierta con texto, resultados agrupados con datos de `testdata/` y sin red, estado vacío, aviso de índice ausente, `esc` de vuelta al inicio) con `XDG_DATA_HOME` temporal —nunca el directorio real—; `make tui-smoke` en verde; `internal/tui/home.go` y `banner_test.go` al día si cambian textos; `docs/feature-map.md` (si la fila de `search` menciona la pantalla TUI, actualizarla; sin actualizar el Estado del buscador si ya estaba hecho en CLI/MCP) · commit: (pendiente)
- T3 · S1–S7 · escritor `gentle-ai-worker` · verificación: `gofmt -l`, `go vet ./internal/tui/...`, `staticcheck`, `go test ./internal/tui/... ./internal/app/... -count=1`, `make tui-smoke`, `bash scripts/lint_comments.sh`, `bash scripts/scan_pii.sh`, `make build` y una prueba con el binario (`printf` de teclas mínimo o el test de teatest es suficiente; documento en el Log), Log con RED/GREEN observado · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-16, verbatim):
> Después de la ola 2B: TUI-03, REL-01 y las docs públicas (docs/sources.md no existe; faltan cli-spec.md, mcp.md, adr/ y glossary.md).

L2 (decisión técnica del agente, 2026-12-17): la TUI no busca por su cuenta: llama a la misma función de `internal/app` que la CLI `search` y la herramienta MCP `search` (S3), así los ocho ámbitos y el aviso de índice ausente son los mismos y no hay dos buscadores que se separen. `enter` sobre un resultado de comando ejecuta o muestra el comando como la CLI; sobre un resultado de datos abre la pantalla de detalle existente si la hay y, si no, muestra la ficha/resumen con su enlace y el comando equivalente. Los tests usan `testdata/` y un `XDG_DATA_HOME` temporal: ningún test toca la base real del dueño ni la red.

L3 (implementación, 2026-12-17):

- **Qué**: T1 — la tecla `/` abre la caja de búsqueda de verdad (`internal/tui/search.go`, nueva pantalla `viewSearch`); envía la consulta al buscador universal de `internal/app` (`Search`) con el mismo valor por defecto que la CLI (sin `--in`, es decir, los bloques con índice: comandos y artículos hoy; el vocabulario cerrado acepta `procedures`, `jobs`, `notices` y `council` con el aviso honesto «Sin índice todavía», y solo los valores fuera del vocabulario son error de uso — S2; corregido en L4, JD-A-005). Los resultados se pintan agrupados por tipo con las etiquetas en español de la CLI («Comandos», «Normativa») y numerados en una sola lista. `enter` sobre un comando abre la pantalla que el índice ya abre para su fila y, si el cargador no tiene pantalla, cae a la ficha del resultado con su descripción, su grupo, su atajo y la línea de uso, conservando el mensaje del cargador como nota; `enter` sobre un artículo muestra la ficha con sección, ruta, fragmento y el comando `alicante normativa show <id> --article <n>` (el mismo literal que imprime la CLI). `esc` cierra y vuelve al inicio, `q` es carácter mientras se escribe y sale con los resultados en pantalla. Estados honestos: «buscando…», «Sin resultados.», el aviso de `internal/app` que propone `alicante regs sync` cuando el índice no da nada, y «El buscador no está disponible en esta sesión.» si no hay buscador instalado. El pie del inicio sigue siendo el de S4 y la ayuda ya no dice «pendiente en la TUI» (S4).
- **Cómo se conecta**: la TUI sigue sin parsear fuentes ni buscar por su cuenta (S3, S6): `Run` instala por defecto un `Searcher` sobre `internal/app` (arquitectura lo permite: `cli-mcp-tui-app-and-contract` admite `internal/app` en `internal/tui`; verificado con `go test ./internal/archtest/`) y lo cierra al salir; el bloque de comandos se proyecta desde las mismas filas del índice que la pantalla de inicio ya muestra, una entrada por clave de fila con las claves de la fila como alias (sin los nombres en inglés, que el índice de la interfaz no muestra, D-01; proyección corregida en L4, JD-A-007). El buscador se instala con `WithSearcher` en los tests.
- **T2 — RED observado**: `go test ./internal/tui/ -run 'TestSearch|TestSlash|TestDefaultSearcher'` falla a compilar contra la API sin implementar (`undefined: Searcher`, `undefined: viewSearch`, `m.submitted undefined`, …), con los tests escritos antes del código. Dos fallos de comportamiento observados en la primera pasada en verde parcial y corregidos antes del resultado final: el aviso de índice ausente no se pintaba en el estado vacío, y la `q` salía incluso mientras se escribía la consulta.
- **T2 — GREEN observado**: los 12 tests nuevos pasan (`TestSlashOpensTheSearchBox`, `TestSearchSubmitsAndGroupsResults`, `TestSearchEnterOpensTheDetailScreenOfACommand`, `TestSearchEnterOnACommandWithoutScreenShowsTheSummary`, `TestSearchEnterOnAnArticleShowsTheFichaWithItsCommand`, `TestSearchEmptyStateIsHonest`, `TestSearchErrorShowsItsNote`, `TestSearchQIsATextCharacterUntilTheResultsAreShown`, `TestSearchEscWalksHomeAndDropsTheStaleResult`, `TestSearchWithoutSearcherSaysSo`, `TestDefaultSearcherAnswersThroughTheApp`, `TestSmokeSearch{Box,Results,Empty}80x24`). Goldens nuevos en `internal/tui/testdata/golden/`: `smoke-search-box-80x24.txt`, `smoke-search-results-80x24.txt`, `smoke-search-empty-80x24.txt`, con datos de prueba y sin red; la prueba del caso de uso real usa `XDG_DATA_HOME=t.TempDir()`, nunca el directorio real del dueño (el paquete `tui` no tocó `%APPDATA%/alicante-cli` en ninguna tanda: verificado por mtime).
- **T3 — verificación observada**: `gofmt -l internal/` sin salida; `go vet ./internal/tui/...` sin salida; `staticcheck ./internal/tui/...` sin salida; `go test ./internal/tui/... ./internal/app/... -count=1` ok (0.401s / 5.659s); `make tui-smoke` ok; `bash scripts/lint_comments.sh` OK; `bash scripts/scan_pii.sh` OK; `make build` deja `bin/alicante`; `go test ./internal/archtest/ -count=1` ok.
- **Cobertura**: S1 (fila de la ola TUI-03, implementada), S2 (buscador universal en la TUI: una caja, los ámbitos que el caso de uso sirve, resultados agrupados, aviso de `regs sync`), S3 (llama a las mismas funciones de `internal/app`; no parsea nada), S4 (pie sin «pendiente»), S5 (P-14: el buscador encuentra lo que está en el índice; P-07: la TUI no guarda ni indexa datos de terceros), S6 (archtest en verde, sin red en tests, sin datos personales en `testdata/`, goldens al día), S7 (dentro de la ola 2B, sin tocar main).

L4 (ronda de corrección de la review adversarial jd-judge-a, 2026-12-17):

- **Qué**: cierre de JD-A-001, JD-A-002, JD-A-004, JD-A-005, JD-A-006 y JD-A-007. Se corrigen en L3 dos frases que la review dejó falsas: la del vocabulario de `--in` (el buscador de `internal/app` acepta `procedures`, `jobs`, `notices` y `council` con el aviso honesto «Sin índice todavía», y solo los valores fuera del vocabulario cerrado son error de uso; la TUI usa el valor por defecto, los ámbitos con índice de hoy: comandos y regs) y la de la proyección del bloque de comandos (ahora una entrada por clave de fila, no por fila).
- **JD-A-001 — RED observado**: el nuevo `TestSearchBackspaceDeletesTheLastRune` falla contra el código anterior: la consulta se queda en «citax» con la tecla de retroceso y con ctrl+h (la rama de `'\b'` de `editQuery` era código muerto: bubbletea manda la tecla de retroceso sin runas y el 0x08 como ctrl+h). **GREEN observado**: el mismo test pasa tras borrar la última runa de la consulta directamente en `backspace`/`ctrl+h`; `editQuery` y su rama muerta se eliminan.
- **JD-A-002 — RED observado**: el nuevo `TestSearchReopenShowsTheBoxNotTheStaleResults` falla: reabrir `/` tras esc muestra los resultados de la entrega anterior y `enter` abre el acierto viejo (viewNode) en vez de buscar de nuevo. **GREEN observado**: `openSearch` reinicia `submitted`/`searching`/`searchErr` conservando la consulta anterior editable en la caja, y `enter` vuelve a enviar la búsqueda.
- **JD-A-006 — RED observado**: el nuevo `TestSearchQuestionMarkIsAQueryCharacter` falla: `?` dentro de la caja abre la ayuda (viewHelp) en vez de entrar en la consulta. **GREEN observado**: `?` pasa por `searchKey` mientras la vista es la del buscador (como `q`), entra como carácter y sobre los resultados reanuda la edición; desde el inicio sigue abriendo la ayuda.
- **JD-A-007 — RED observado**: el nuevo `TestDefaultSearcherMatchesEveryDisplayKeyOfARow` falla: la consulta «aire», segunda clave de la fila `bus · tram · parking · aire · playas`, contesta el acierto de «bus» (la proyección de la TUI solo llevaba la primera clave de cada fila y sin descripción en las filas de varias claves). **GREEN observado**: `commandIndexOf` proyecta una entrada por clave de fila, con la descripción que el índice imprime para la fila y todas las claves de la fila como alias, así una palabra de la descripción en español o cualquiera de las claves de la fila encuentra la fila; los nombres en inglés siguen fuera del índice de la TUI por D-01 (documentado en el comentario de `commandIndexOf`). Diferencia con la CLI que el re-juez señaló (JD-A-R2-001, corregida en la documentación): la CLI lleva los alias propios de cada comando, así que una fila de varias claves da UN acierto en `alicante search` y aquí da un acierto por clave de la fila (la misma fila repetida, cada uno con su clave y abriendo el uso de esa clave). El nuevo `TestDefaultSearcherMatchesADescriptionWord` («huecos», palabra que solo está en la descripción de la fila de cita) ya pasaba antes del cambio: no es RED, pinaba la parte de descripción durante la reescritura.
- **JD-A-004**: comentario desfasado de `cmd/alicante/screens.go` corregido: `internal/tui` sí puede importar `internal/app` (lo lee el buscador de TUI-03; lo admite `internal/archtest`), solo `internal/source` le está vedado.
- **JD-A-003 — seguimiento fuera de esta tarea**: los `TestZbe*` de `internal/app` tocan el directorio de datos real del dueño (observado: el mtime de `alicante.db-shm` de `%APPDATA%/alicante-cli` avanza al ejecutar `go test ./internal/app/ -run TestZbe`, mientras que el paquete `tui` no lo toca en ninguna tanda). Es anterior en `dev`; no se toca en este PR.
- **T3 — verificación observada** (ronda 2): `gofmt -l internal/ cmd/` sin salida; `go vet ./internal/tui/...` sin salida; `staticcheck ./internal/tui/...` sin salida; `go test ./internal/tui/... ./internal/app/... ./internal/archtest/... -count=1` ok; `make tui-smoke` ok; `bash scripts/lint_comments.sh` OK; `bash scripts/scan_pii.sh` OK; `make build` deja `bin/alicante`. Los goldens de pantalla no se regeneran: ninguna pantalla cambió de dibujo (la caja, los resultados y el vacío de los goldens usan `cannedSearcher`, no la proyección de `commandIndexOf`), y `make tui-smoke` confirma que siguen en verde.
