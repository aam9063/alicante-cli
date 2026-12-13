# DIA-02 · review

`places`: equipamientos con horario, «abierto ahora» y el inventario por
`places sync`. Rama `al/dia-02-places`. Ola 6B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra `testdata/equip/` servido en
`127.0.0.1` y tiendas locales aisladas. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El revisor atacó primero lo que el dueño marcó
como crítico y aguantó: nada se inventa (la ficha es la única fuente, el
parser falla con `source_changed`/código 7 ante cualquier forma que no sea la
capturada, y lo que la ficha no publica sale `null` con su `meta.notice`), y
el incidente del almacén real está cerrado de raíz — todos los test de `sync`
inyectan adaptador y fuente, los de store usan `t.TempDir()`, los de CLI fijan
`XDG_DATA_HOME` a un directorio temporal (que en Windows se honra por delante
de `%APPDATA%`) y el revisor no encontró ningún camino de test que llegue a la
base real. También aguantaron: el `Crawl-delay: 10` literal entre peticiones
(medido: 1 m 40 s para 11 peticiones), el salto incremental por **sha256 del
cuerpo**, el 404 de una hermana (cuenta como fallida y el recorrido sigue), el
recorte de enlaces ajenos al portal, la migración 4 (aditiva, FTS consistente
por DELETE+INSERT en la misma transacción), los rechazos de flags con código
2, `sync` fuera de MCP, el progreso solo por stderr y el índice vacío como
éxito con aviso.

Donde sí había problema era en la promesa central: **«abierto ahora» no puede
adivinar**, y dos formas de texto plausible se respondían mal y en silencio.
Las dos corregidas con su test, más tres avisos de pulido.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/app/places.go` (`windowOf`, `dayWords`) | `open_now` respondía `false` **sin notice** en dos formas reales: (a) una línea con dos ventanas («Todos los días, de 9 h a 14 h y de 17 h a 21 h») usaba solo la primera — a las 19:47 decía cerrado con la ventana 17–21 abierta; (b) un rango que no empieza en lunes («De viernes a lunes, de 10 h a 14 h») solo concedía los extremos. Ambas son texto plausible en un inventario que crece por enlaces hermanos. | **Corregido**: `windowsOf` lee **todas** las ventanas de la línea y `dayWords` expande cualquier rango de días (con vuelta de semana). Tests: `TestScheduleOpenNowTwoWindowsInOneLine` y `TestScheduleOpenNowRangeThatDoesNotStartOnMonday` (con los cinco días del rango y un martes fuera). |
| JD-A-002 | media | `internal/app/places.go` (rama cerrado sin días) | Una línea de cierre sin palabras de día («Agosto, cerrado», «Festivos, cerrado») cerraba **los 365 días**: un `false` permanente, justo lo que L4 prohíbe. El test lo fijaba. | **Corregido**: esa línea hace el horario **no interpretable** → `open_now: null` con el aviso. Test reescrito (`TestScheduleOpenNowClosedWithoutDays`) con las dos formas. |
| JD-A-003 | aviso | `internal/app/places_test.go` | El límite del 15 de septiembre no tenía caso (se probaba el 14 y el 16) y el nombre del test contradecía la lectura «ambos extremos incluidos». | **Corregido**: casos explícitos para el 15/09 (extremo incluido) y nombres honestos. |
| JD-A-004 | aviso | `internal/app/places_sync.go`, `internal/app/notices.go` | El comentario prometía que un adaptador autoconstruido «se reconstruye tras un Close», imposible con el `sync.Once` del índice de normativa. Camino muerto hoy (cada comando del CLI crea su App; el MCP no cierra) pero la afirmación inducía a error. | **Corregido**: el comentario dice lo que pasa (no se reconstruye; responde el fallo interno) y por qué hoy no se alcanza. |
| JD-A-005 | aviso | `internal/source/equip/client.go` | Un fallo del **almacén** (`sink.Put`, disco lleno o base bloqueada) se contaba como ficha fallida y el sync terminaba **exit 0** con «Fallidas: N»: un índice roto se reportaba como problema del portal. | **Corregido**: el recorrido se detiene con el fallo interno tipado que nombra la ficha y la causa (`errs.TypeInternal`), y `places sync` sale con el código de error interno. |
| JD-A-006 | sugerencia | `internal/cli/commands.go` | La línea corta del índice seguía siendo la del stub («Bibliotecas, mercados, oficinas: horarios»), sin «abierto ahora»: es lo que ven la TUI, el índice y el buscador. | **Corregido**: «Equipamientos, horarios y si abren ahora», con los goldens de índice y de la página de ayuda regenerados. |

## Notas de transparencia del revisor, con su remedio

- Un descuido del **arnés del revisor** hizo correr un `places sync` contra el
  portal real: 11 GET de solo lectura, con el `Crawl-delay` respetado, sin
  escrituras. Rehízo la prueba con tiendas limpias. No queda nada que corregir
  en el código por eso; se anota igual, porque es una petición real al
  Ayuntamiento fuera del `sync` autorizado.
- Incidente ya corregido en el branch y **verificado por el padre**: un
  borrador intermedio abrió la base local real durante los tests y escribió
  dos filas de prueba en `%APPDATA%\alicante-cli\alicante.db`. El bug está
  arreglado (los adaptadores inyectados no caen en el índice real) y el estado
  de la base es el correcto: `user_version` 4 (el esquema que embarca este
  código), `facilities` y `facilities_fts` vacías, y las tablas de normativa
  (15 normas, 129 artículos) y de vigilancias intactas.

## Verificación

- `go build ./...`; `go test -count=1 ./internal/... ./cmd/...` verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0** (gofmt, vet,
  staticcheck, govulncheck, tests, arquitectura, `scan_pii`, `check_legal`,
  `lint_comments`, `check_feature_map`, goldens y `check_pdf_engine` sin
  `pdftotext`).
- Con el binario y **tiendas aisladas** (`XDG_DATA_HOME`/`XDG_CONFIG_HOME` en
  el temporal) contra la captura servida en 127.0.0.1: `places sync` recorre y
  guarda; `places` lista desde el índice; `places --kind bibliotecas`,
  `--grep`, `--limit 1` filtran; `places show <slug>` sirve la ficha con el
  horario verbatim; el índice vacío sale con código 0 y el aviso que manda a
  `places sync`.
- `git diff docs/legal.md`: la celda de firma («firmada el 2026-12-11 ·
  Albert (aam9063) · …») es byte a byte la de antes; la fila SRC-EQUIP anota
  las lecturas en origen del 2026-12-13 (ficha HTTP 200, 94 213 bytes, Drupal
  10, `node-type-equipamientos`, `og:updated_time` 2024-07-10) y lo que
  SPIKE-13 probó que no existe (listado, JSON:API, búsqueda facetada), con la
  licencia **pendiente** (P-12).
