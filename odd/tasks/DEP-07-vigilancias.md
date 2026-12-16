# DEP-07 · Las vigilancias de deportes

Rama `al/dep-07` (worktree `alicante-cli-wt/dep-07`) desde `dev` · ola 5C
(deportes) · `internal/watch/kind.go` y las sondas de `internal/app/watch.go`, con
las capturas ya en `testdata/dep-web/`, `testdata/dep-catalogo/` y
`testdata/dep-ent/`.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 5C: deportes»), verbatim:
  > | DEP-07 | Vigilancias `sports-window`, `sports-course`, `sports-grant`, `sports-school` |

- **S2** — Tabla de vigilancias (docs/ARRANQUE.md §5.3), verbatim:
  > | `sports-window` | Se abre (o quedan 48 h para que cierre) una preinscripción, un sorteo, una matrícula, una reserva de temporada o una inscripción del Deporte Escolar | 1 día |

- **S3** — Regla de producto (docs/ARRANQUE.md §6, deportes), verbatim:
  > - Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.

- **S4** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |

- **S5** — Estado de las fuentes al empezar la tarea: `track` ya está activa (DEP-09);
  `sports-window`, `sports-course` y `sports-grant` tienen su fuente en `dev`
  (DEP-01, DEP-02 y DEP-06); **`sports-school` depende de
  `deporte-escolar.alicante.es`, bloqueada por 429 y sin DEP-05**, así que se queda
  en `Pending`.

## Tasks

- T1 · S1–S5 · activar `sports-window`, `sports-course` y `sports-grant` en
  `internal/watch/kind.go` (quitar `Pending`) y añadir sus sondas en
  `internal/app/watch.go` (entradas ordenadas por día descendente) con sus tests en
  `internal/app/watch_test.go`, la ayuda de `watch` y `kind_test.go` · commit: (pendiente)
- T2 · S1, S2 · verificación con `bash scripts/check.sh > check.log 2>&1; echo
  EXIT=$?` y los tests con `pdftotext` y sin él · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-15, verbatim):
> no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
> calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
> las mismas. Y claro direccion de cada instalacion y calendario de actividades y
> competiciones deportivas en la ciudad de alicante

L2 (decisiones de diseño del agente): las sondas leen por los casos de uso ya
probados (no duplican parsers): `sports-window` llama a `SportsCalendar` y se queda
con las ventanas de la página de actividades (la fecha de apertura es el día de la
entrada y el tramo va en el estado, para que mover el cierre cambie la huella); los
plazos de trámite no son ventanas; `sports-course` llama a `SportsCourses` y
devuelve una entrada por actividad (sin día publicado); `sports-grant` llama a
`SportsEntities` con la sección `grants` y sirve las nueve líneas del hub y las
filas de subvención del listado con su fecha de cierre. **El motor compara solo el
ancla (`entries[0]`)**, así que cada sonda antepone una **entrada resumen** (tamaño
y hash de los pares id|estado ordenados del conjunto filtrado): una actividad o una
línea nueva o ida en medio de la lista cambia el resumen y entrega. El resto de las
entradas va ordenado por día descendente y filtrado por texto plano del título. **`sports-school` sigue en `Pending`** porque su fuente (`deporte-escolar.alicante.es`)
responde 429 y DEP-05 está bloqueada; activarla sobre datos capturados a medias
sería inventar. Nada de las sondas preinscribe, matricula ni reserva (S3).
