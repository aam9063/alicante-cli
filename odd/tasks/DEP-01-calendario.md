# DEP-01 · El calendario de la temporada deportiva

Rama `al/dep-01` (worktree `alicante-cli-wt/dep-01`) desde `dev` · ola 5C (deportes) ·
se sirve desde `internal/source/dep-web/` (fila legal SRC-DEP-WEB) con capturas en
`testdata/dep-web/`. Forma de las fuentes en `docs/spikes/SPIKE-15-deportes.md` §1,
§4 y §9.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 5C: deportes»), verbatim:
  > | DEP-01 | `sports calendar` (todas las ventanas de la temporada, para personas, menores y entidades) |

- **S2** — Comando (docs/ARRANQUE.md §5.1), verbatim:
  > | `sports calendar [--season] [--for personas\|menores\|entidades]` | `deportes calendario` | Todas las fechas clave de la temporada en una línea de tiempo: preinscripción, sorteo, matrícula por grupos, renovación de cuatrimestre, cursos de verano, Deporte Escolar, reservas de temporada de entidades, subvenciones |

- **S3** — Regla de producto (docs/ARRANQUE.md §6, deportes), verbatim:
  > - Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.

- **S4** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

- **S5** — Lo que publican las fuentes (docs/spikes/SPIKE-15-deportes.md §1 y §4), verbatim:
  > - **Hub de trámites:** `https://www.alicante.es/es/tramites/deportes` — **200, 22 986 B**. Es un **Views de 30 filas** con `views-field-title`, `views-field-field-tramite-plazo` y `views-field-field-tramite-canal`: **el plazo va emparejado al título en la misma fila**, sin heurística.
  > - **Publica** en el propio HTML: requisitos (alta como usuario registrado), catálogo por edades en prosa (acuáticos desde 12 meses; sala desde 16; mayores en activo desde 63), **las ventanas de la temporada** y **18 ficheros PDF** (algunos con sufijos de versión `_1`/`_2`/`_3`/`_5`…).
  > - **Ventanas capturadas (texto de la página, invierno 2026-2027):** preinscripción online 17-8 → 17-9-2026; sorteo 21-9-2026 (primer número 5.226); pago 21 → 24-9; vacantes online desde 29-9 (adultos) y 1-10-2026 (menores), 9:00. Verano 2026: matriculación directa desde 25-5-2026.

- **S6** — Alcance del dueño (2026-12-15), verbatim:
  > no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
  > calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
  > las mismas. Y claro direccion de cada instalacion y calendario de actividades y
  > competiciones deportivas en la ciudad de alicante

## Tasks

- T1 · S1–S6 · inline · captura de los dos recursos a `testdata/dep-web/` y README de captura · commit: (pendiente)
- T2 · S1, S2, S5 · inline · parser de las ventanas de la página de actividades y de las filas de plazo del listado de trámites (en `internal/source/dep-web/`), caso de uso `SportsCalendar` y comando `sports calendar [--season] [--for]` con alias `calendario`, esquema, goldens, tool MCP y Feature Map · commit: (pendiente)
- T3 · S1, S2 · inline · verificación con el binario contra las capturas servidas en `127.0.0.1` y `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-15, verbatim):
> no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
> calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
> las mismas. Y claro direccion de cada instalacion y calendario de actividades y
> competiciones deportivas en la ciudad de alicante

L2 (decisiones de diseño del agente): el calendario cruza las dos fuentes que la
concejalía publica en texto — las **ventanas de la temporada** de la página de
actividades (preinscripción, sorteo, pago, vacantes por público) y los **plazos de
cada trámite** del listado `…/es/tramites/deportes` (30 filas con título y plazo en
la misma fila) — y cada entrada lleva su fuente, su texto literal y el enlace a la
página. El año que una ventana no escribe se toma de la temporada que la propia
página nombra («Temporada de invierno 2026-2027»), nunca de la fecha de captura; si
no hay temporada, la fecha queda sin año (null) y se dice. `--for` clasifica por lo
que dice el título o la etiqueta de la fuente (personas, menores, entidades) y lo
que no se puede clasificar sale para todos. `--season` filtra por la temporada del
título o por el año de las fechas. La salida es una línea de tiempo ordenada por
fecha; no se preinscribe, matricula ni reserva nada (S3).
