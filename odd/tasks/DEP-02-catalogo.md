# DEP-02 · El catálogo de actividades y cursos de la temporada

Rama `al/dep-02` (worktree `alicante-cli-wt/dep-02`) desde `dev` · ola 5C (deportes) ·
se sirve desde `internal/source/dep-web/` (fila legal SRC-DEP-WEB) con capturas en
`testdata/dep-web/` (la página de actividades, ya capturada en DEP-01) y
`testdata/dep-catalogo/` (los PDF del catálogo que esa página enlaza). Forma de las
fuentes en `docs/spikes/SPIKE-15-deportes.md` §1.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 5C: deportes»), verbatim:
  > | DEP-02 | `sports courses` y `sports swim` (catálogo por edad, familia, instalación y nivel) |

- **S2** — Comandos (docs/ARRANQUE.md §5.1), verbatim:
  > | `sports courses [--age N] [--family] [--facility] [--level]` | `deportes cursos` | Catálogo de actividades y cursos de la temporada, con horarios, instalación y precio citado; `--age 4` devuelve lo que puede hacer un niño de 4 años |
  > | `sports swim [--age N]` | `deportes natacion` | Atajo de `courses` para natación y actividades acuáticas, incluida la adaptada |

- **S3** — Regla de producto (docs/ARRANQUE.md §6, deportes), verbatim:
  > - Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.

- **S4** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

- **S5** — Lo que publica la fuente (docs/spikes/SPIKE-15-deportes.md §1), verbatim:
  > - **Publica** en el propio HTML: requisitos (alta como usuario registrado), catálogo por edades en prosa (acuáticos desde 12 meses; sala desde 16; mayores en activo desde 63), **las ventanas de la temporada** y **18 ficheros PDF** (algunos con sufijos de versión `_1`/`_2`/`_3`/`_5`, que es la razón de que 9 programas den 18 enlaces: normas de acceso a sala y libre ×4, piscinas ×2, piscina Babel ×2, y el resto de uno en uno).
  > - **No publica:** plazas ni cupos (no aparecen en la página; lo probable es que estén dentro de `w2`, tras login, pero eso no se observó), catálogo en JSON, un PDF único por temporada.

- **S6** — Alcance del dueño (2026-12-15), verbatim:
  > no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
  > calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
  > las mismas. Y claro direccion de cada instalacion y calendario de actividades y
  > competiciones deportivas en la ciudad de alicante

## Tasks

- T1 · S1–S6 · captura de los PDF del catálogo a `testdata/dep-catalogo/` con su README
  · commit: 36b8517
- T2 · S1, S2, S5 · parser del catálogo (de la página y de los PDF que enlaza, con el
  motor `pdftext` del repo: el texto se colapsa antes de parsear para que sirvan las
  dos maquetas, pdftotext y el lector Go), caso de uso `SportsCourses` con `--age`,
  `--family`, `--facility`, `--level`, y `sports swim` como atajo; esquema, goldens,
  tool MCP y Feature Map · commit: 36b8517
- T3 · S1, S2 · verificación con el binario contra las capturas servidas en
  `127.0.0.1`, tests con `PATH` sin `pdftotext` (y `scripts/check_pdf_engine.sh`, que ya
  incluye `internal/source/dep-web/`) y `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` · commit: 36b8517

## Log

L1 (petición del dueño, 2026-12-15, verbatim):
> no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
> calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
> las mismas. Y claro direccion de cada instalacion y calendario de actividades y
> competiciones deportivas en la ciudad de alicante

L2 (decisiones de diseño del agente): el catálogo se sirve de la **página de
actividades** (lo que publica en HTML: los tramos de edad por familia y las ventanas)
y de los **PDF del catálogo** que la página enlaza (descripciones de actividades
acuáticas y físicas, piscinas Tossal y Babel, actividades de sala y aire libre,
calendario de precios de gradas, natación para embarazadas, cartel de verano): cada
actividad sale con su nombre, la instalación y el horario/precio **tal como el PDF los
publica**, y con la URL del PDF y la fecha de captura. Lo que la fuente no publica
(plazas, cupos, grupos) no se sirve: la salida lo dice. `--age N` filtra por los
tramos de edad que la fuente escribe; sin tramo publicado, no se adivina. `sports swim`
es el atajo de `courses` con la familia de actividades acuáticas (incluida la adaptada
y la de embarazadas). Ningún test depende de `pdftotext`: los del parser leen las capturas de texto y
`scripts/check_pdf_engine.sh` incluye el paquete `internal/source/dep-web/` para
probar el camino PDF en una máquina sin la herramienta.
