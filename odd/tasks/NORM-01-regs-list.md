# NORM-01 · `regs list` desde todas las áreas

Rama `al/norm-01-regs`, base `dev` (`927569e`).
Dueño de superficie: `internal/source/normativa/**`, `internal/app/regs.go`, `internal/app/regs_test.go`, `internal/cli/regs.go`, `internal/cli/regs_test.go`, `internal/cli/commands.go`, `internal/cli/testdata/golden/regs-*`, `internal/model/regulation.go`, `schemas/regulation.json`, `docs/feature-map.md`, `docs/legal.md` (solo la fila `SRC-NORMA`, para anotar lo leído; no se firma nada sin el responsable).

## Specs

**S1.** ARRANQUE §15 (Ola 3), verbatim: «| NORM-01 | `regs list` desde todas las áreas, con tipo, subtipo y referencia BOP |»

**S2.** ARRANQUE §5.1, verbatim: «| `regs list [--area] [--kind] [--year]` | `normativa` | Ordenanzas, reglamentos y ordenanzas fiscales |»

**S3.** SPIKE-03 §2, verbatim: «La portada `https://www.alicante.es/es/normativa` … es **un único listado Drupal sin paginación** con las **154 normas** … agrupadas por la taxonomía `Tipo` de dos niveles (`h3.lineage-item`).» y «Existen 20 filtros: las 18 áreas temáticas del menú más `el-ayuntamiento` y `la-ciudad` … La **unión de los 20 filtros es exactamente 154**».

**S4.** SPIKE-03 §3, verbatim: «**Del listado** (portada o por área) sale solo: `title` … el `Tipo` de dos niveles (cabecera del grupo `h3.lineage-item`), el `node id` Drupal en el marcado (`id="node-normativa-92"`), útil como `id` estable, la URL de la ficha `/es/normativa/<slug>`.» y «**De la ficha** … sale además: `Tipo` completo (taxonomía, campo `field-normativa-tipo`), `Clasificación` (áreas, con enlaces a `/es/area-tematica/<slug>`), `Servicio` responsable … `Última actualización` … la URL del PDF con su tamaño en el marcado (`field-normativa-documento`, `type="application/pdf; length=..."` …)».

**S5.** SPIKE-03 §3, verbatim: «**Solo dentro del PDF**: la **aprobación** con órgano y fecha exacta …, el **BOP de publicación** con número y fecha …, los **artículos** con su texto, títulos, capítulos y secciones …». Por eso esta tarea entrega `bulletin: null` con `unverified_publication: true` (P-05) y el BOP llega con NORM-02/NORM-03.

**S6.** ARRANQUE §4, fila `Regulation`, verbatim: «`id`, `title`, `kind` (`ordenanza_fiscal`, `ordenanza`, `reglamento`, `estatutos`, `instruccion`, `criterio_urbanistico`, `decreto`, `otra`), `subkind` (impuesto, tasa, precio público...), `area`, `approved_by`, `approved_at`, `bulletin` (`{name: "BOP", number, date}`), `in_force_from`, `pdf_url`, `sha256`, `articles[]`».

**S7.** P-05, verbatim: «**Atribución y referencia oficial siempre** (2.3). Una norma sin referencia de publicación se marca `unverified_publication: true`.»

**S8.** P-06, verbatim: «**Educado con el servidor.** … Reintentos solo ante 5xx y conexión caída, 3 como máximo con espera creciente. Nunca reintenta 403, 429 ni páginas anti-bot. Una petición a la vez por host.»

**S9.** El `Regulation` ya existe en `internal/model/regulation.go` con su esquema: esta tarea **no cambia el modelo ni el esquema** salvo que el listado obligue; si obliga, el cambio va en el mismo PR con su golden y se anota en el Log.

## Evidencia ya capturada (no hace falta red)

- `testdata/normativa/listado/normativa.index.html` + `normativa.index.entries.json`: la portada con las 154 normas y su agrupación.
- `testdata/normativa/listado/area.<área>.html` + `.entries.json`: los 20 filtros por área, cada uno con sus entradas esperadas (`group`, `slug`, `url`, `title`).
- `testdata/normativa/ficha.*.html`: 15 fichas con tipo, áreas, servicio, actualización y PDF.
- `testdata/normativa/aviso-legal.html`: el aviso del portal.

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S3, S4 | `internal/source/normativa/`: cliente sobre `httpx` (allowlist `www.alicante.es`, caché, una petición a la vez) y parser del listado (portada y por área) que devuelve las entradas en el orden de la página, con `id` estable del `node-normativa-<n>`, `title`, `tipo`/`subtipo` del `h3.lineage-item`, `slug` y URL de la ficha. Test contra `*.entries.json` de la portada y de al menos tres áreas; una fila que no case con la forma documentada para con `source_changed` |
| T2 | S4 | Parser de ficha: tipo completo, áreas de «Clasificación», servicio, última actualización y URL del PDF (con el segundo PDF cuando la ficha lo lleva) |
| T3 | S1, S6, S7 | `App.Regs`: `--area` (por slug de área), `--kind` (por tipo normalizado), `--year` (solo si el listado o la ficha dan fecha; si no, no se inventa) y límite, con `kind`/`subkind` mapeados al vocabulario de §4 y `unverified_publication: true` mientras no haya BOP |
| T4 | S2 | Comando `regs list` (alias `normativa`) como cuerpo real de la fila existente del índice: texto legible, `--json`, `--jsonl`, goldens, `--offline` como error de uso si no hay caché persistente, y entrada del Feature Map en el mismo PR |

## Log

- **L1** (petición del humano, verbatim): «me tengo que ir a dormir, lo digo porque no puedo estar contestando preguntas. Sigue la hoja de ruta y no pares, no me hagas preguntas. task, pr y merge y a seguir»
- **L2** (orden): UX-01 va primero (Ola 2) y se está implementando en paralelo en otra superficie. NORM-01 es la primera fila de la Ola 3 y no comparte ficheros con UX-01 salvo `internal/cli/commands.go`, que esta tarea edita y UX-01 no.
- **L3** (alcance): el BOP no entra aquí porque solo vive dentro del PDF (S5): se entrega `bulletin: null` y `unverified_publication: true`, y NORM-02/NORM-03 lo completan. Queda anotado en el Feature Map.
- **L4** (sin red): todo se verifica contra `testdata/normativa/`, que ya tiene la portada, los 20 filtros y 15 fichas capturados por SPIKE-03.

- **L5** (ejecución NORM-01): T1-T4 hechos y verificados contra `testdata/normativa/` (sin red): `bash scripts/check.sh` y `go test ./...` en verde, y el binario comprobado a mano contra las capturas servidas en loopback (154 normas en la portada, 42 en `hacienda`, `bulletin: null`, `unverified_publication: true`). Dos ediciones mínimas fuera de la lista de superficie, necesarias y sin dueño en paralelo: `internal/app/notices.go` (donde vive el struct `App`: campo `regs`, línea de `New()` e import, 3 líneas) y `internal/cli/help_test.go` (la lista de `TestNotImplementedCommandExits2` ya no puede incluir `normativa`, que ahora tiene cuerpo; mismo gesto que OPO-01 hizo con `oposiciones`). Nada del modelo ni del esquema cambió (S9 se cumple). La fila `SRC-NORMA` de `docs/legal.md` no se ha firmado ni tocado. `--year` queda cableado y probado con fechas del modelo, pero el listado del portal no lleva fechas (S5): responde vacío con el aviso en `meta.notice` hasta NORM-02/NORM-03.
- **L6** (firma de `SRC-NORMA`, hecha): el responsable dio consentimiento expreso en chat — «src norma ok doy mi consentimiento de firma» (2026-12-11) — y la fila quedó firmada en `eaf3564`, con las celdas de evidencia de SPIKE-03 §1 (aviso legal del portal y `robots.txt` con `Crawl-delay: 10`), la lectura de la Ley 37/2007 y la cita literal del consentimiento en la celda de firma, para poder comprobarla o revocarla. `check_legal.sh` en verde.
- **L7** (verificación del padre, binario contra capturas): el texto legible imprimía la URL del **listado** en cada norma, como si fuera su ficha, porque `Regulation` no tiene campo de URL en ARRANQUE §4. Se retiró esa línea: el bloque enseña tipo y, cuando la ficha lo da, el PDF; la dirección de la norma exige un campo de modelo y un cambio de esquema, y eso va en PR aparte (AGENTS §6). Test nuevo: `TestRenderRegsTextNeverPresentsTheListingAsTheNorm`.
- **L8** (falsa alarma, anotada): un `regs list --json` canalizado por `python -c` mostró el título como «econÃ³micas». No era el parser ni el cliente: `python` en Windows decodifica su entrada con la página de códigos local (cp1252) y rompe el UTF-8 antes de imprimirlo. El texto plano del binario sale correcto y el test de la captura compara byte a byte. Se deja escrito para que nadie persiga ese fantasma.
