# NORM-03 · `regs show [--article]` y `regs sync`

Rama `al/norm-03-regs-show`, base `dev` (`e3082b4`, con NORM-01 y NORM-02 dentro).
Dueño de superficie: `internal/app/regs.go`, `internal/app/regs_test.go`, `internal/cli/regs.go`, `internal/cli/regs_test.go`, `internal/cli/testdata/golden/regs-*`, `internal/source/normativa/**`, `internal/store/**`, `docs/feature-map.md`, `odd/tasks/NORM-03-regs-show.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 3), verbatim: «| NORM-03 | `regs sync` incremental y `regs show [--article]` |»

**S2.** ARRANQUE §5.1, verbatim: «| `regs show ID [--article N]` | | Norma completa o un artículo, con referencia BOP |» y «| `regs sync` | | Descarga e indexa (incremental por `sha256`) |»

**S3.** ARRANQUE §4, fila `Regulation`, verbatim: «`id`, `title`, `kind` …, `subkind` …, `area`, `approved_by`, `approved_at`, `bulletin` (`{name: "BOP", number, date}`), `in_force_from`, `pdf_url`, `sha256`, `articles[]`» y fila `Article`: «`regulation_id`, `number`, `heading`, `text`, `path` (título/capítulo/sección)».

**S4.** SPIKE-03 §3, verbatim: «**Solo dentro del PDF**: la **aprobación** con órgano y fecha exacta: «Texto definitivo aprobado por el Pleno de 27 de marzo de 2025» (`approved_by`, `approved_at`), el **BOP de publicación** con número y fecha: «BOP: nº 82, de 2 de mayo de 2025» (`bulletin`), los **artículos** con su texto …». Es decir: `show` y `sync` son los que rellenan lo que `regs list` deja en `null`.

**S5.** ARRANQUE §4, verbatim: «Todos los objetos llevan `id` estable, `source`, `source_url` y `retrieved_at`. Fechas en ISO 8601 con zona» y P-05: «Una norma sin referencia de publicación se marca `unverified_publication: true`».

**S6.** ARRANQUE §7.2 (caché por fuente) y §13: la caché de normativa es de **24 h**; P-06: «Reintentos solo ante 5xx y conexión caída, 3 como máximo … Nunca reintenta 403, 429 ni páginas anti-bot. Una petición a la vez por host», con `Crawl-delay: 10` (fila firmada de `SRC-NORMA`).

**S7.** ARRANQUE §5.4 / §4 (buscador): «Artículos de normativa y normativa urbanística | FTS5 del índice local (`regs sync`)» — `sync` es el que llena ese índice; `search` (NORM-04) lo consume, no se implementa aquí.

**S8.** P-09, verbatim: «**El esquema es un contrato** con `schema_version`. Cambios en PR aparte y en el CHANGELOG.» `Regulation` y `Article` ya existen con su esquema: esta tarea **no los cambia**; si el PDF obliga, se anota y va en PR aparte.

**S9.** AGENTS.md §5.1, verbatim: «`internal/deadline` y `internal/model` no importan red, reloj global ni `os`», «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`» y «`cli`, `mcp` y `tui` solo hablan con `internal/app`».

## Evidencia ya capturada (sin red)

`testdata/normativa/pdf/` con los 10 PDF, `testdata/normativa/listado/` con la portada y los 20 filtros, `testdata/normativa/ficha.*.html` con 15 fichas y `testdata/normativa/extraccion/` con las muestras de texto. `internal/pdftext` (NORM-02) ya extrae texto, artículos y calidad.

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S3, S4, S5 | `internal/source/normativa`: descarga del PDF de la ficha, `sha256` del cuerpo y extracción con `internal/pdftext`, devolviendo la `Regulation` completa (aprobación, BOP, entrada en vigor y artículos) más `extraction_quality`; lo que el texto no dé queda `null` y, sin BOP, `unverified_publication: true` |
| T2 | S3, S4 | Parser del texto extraído para los campos que solo viven en el PDF: órgano y fecha de aprobación («aprobado por el Pleno de 27 de marzo de 2025»), «BOP: nº 82, de 2 de mayo de 2025» y entrada en vigor, con mes en castellano y sin inventar: lo que no case queda `null` |
| T3 | S2, S7 | `regs sync`: recorre el listado (portada y áreas), salta lo que ya está indexado con el mismo `sha256`, descarga e indexa por norma en el store (FTS de artículos), respeta `Crawl-delay: 10` entre peticiones y reporta cuántas descargó, cuántas saltó y cuántas fallaron |
| T4 | S2, S3, S5 | `regs show ID [--article N]`: la norma completa o un artículo concreto, legible por defecto, `--json`/`--jsonl`, con su referencia BOP y aviso de versión oficial; `--offline` sirve del índice local y falla honestamente si no está |
| T5 | S4, S8, S9 | Tests contra capturas y PDF: campos del PDF extraídos, `show` con y sin índice, `sync` incremental (segunda pasada no descarga nada), y el store sin datos de otras fuentes |

## Log

- **L1** (petición del humano, verbatim): «como vas?» (la instrucción vigente de la noche: «Sigue la hoja de ruta y no pares, no me hagas preguntas. task, pr y merge y a seguir»).
- **L2** (orden): NORM-01 y NORM-02 mergeadas; NORM-03 es la siguiente fila y la primera que hace visible el texto de los PDF.
- **L3** (sin cambios de esquema): S8 prohíbe tocar `Regulation`/`Article` en este PR; el índice FTS ya existe en `internal/store`.
- **L4** (sin red en PR): todo se verifica con `testdata/normativa/` servido en loopback.
- **L5** (ejecución, con relevo): el worker dejó T1/T2 y los casos de uso escritos, y se atascó; el padre terminó la tarea en línea: cableado del índice en `App` (apertura perezosa en la ruta de datos 0700, `Close` para no dejar el fichero bloqueado), los cuerpos `show` y `sync` en la CLI con sus cuatro goldens, el test del seam contra SQLite real, el Feature Map y la ayuda de la fila. `bash scripts/check.sh` en verde y `go test ./...` también.
- **L6** (decisión de presentación): `show` y `sync` son subcomandos **ocultos**, como `list`: el índice presenta la fila `normativa` y su ayuda nombra las tres formas, que es lo que exige P-14 sin abrir un árbol de subcomandos que compita con el índice.
- **L7** (verificación con el binario): con un `XDG_DATA_HOME` limpio, `normativa show normativa-92` sale 4 (`not_found`) nombrando `regs sync`, y con `--offline` sale 6 (`source_unavailable`): el índice vacío se dice, no se finge. El `regs sync` completo no se ejecutó contra la red (respeta `Crawl-delay: 10`: 154 normas serían más de 25 minutos); su camino está cubierto por los tests del paseo con `httptest` (salta por URL y por sha256, espera el retardo, honra `--refresh`).
- **L8** (correcciones del review, aplicadas): (a) **bloqueo**: `regs show` respondía un `retrieved_at` hardcodeado; ahora el sello que escribió `sync` viaja de vuelta al `Base` de la norma (y una fecha guardada ilegible es error tipado, no fecha inventada), con `TestShowCarriesTheSyncStamp`. (b) **mayor**: la norma y sus artículos se escribían en dos transacciones; ahora `SaveRegulation` las escribe en una, así un fallo no deja `sha256` nuevo junto al texto viejo. (c) los goldens fijan los avisos que el binario emite, no textos escritos a mano en el test.
- **L9** (desviación de S2, aceptada y con motivo): la pasada incremental salta por **identidad** (`id` + URL del PDF) antes de descargar y comprueba el `sha256` después; el literal de S2 dice «incremental por `sha256`». Descargar los 154 PDF en cada pasada para calcular el hash costaría más de 25 minutos por ejecución con el `Crawl-delay: 10` firmado, así que se prefiere la identidad, con `--refresh` como salida cuando un fichero cambia en la misma URL (el portal suele publicar un nombre nuevo al modificar, que sí se detecta). Queda anotado como coste conocido del índice.
