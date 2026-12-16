# DEP-06 · Entidades, eventos, campus y subvenciones deportivas

Rama `al/dep-06` (worktree `alicante-cli-wt/dep-06`) desde `dev` · ola 5C (deportes) ·
se sirve desde `internal/source/dep-web/` (fila legal SRC-DEP-ENT y SRC-DEP-SUBV)
con capturas en `testdata/dep-ent/` y el listado de trámites ya capturado en
`testdata/dep-web/tramites-deportes.html` (DEP-01). Forma de las fuentes en
`docs/spikes/SPIKE-15-deportes.md` §4.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 5C: deportes»), verbatim:
  > | DEP-06 | `sports entities` (reservas de temporada, eventos, campus, subvenciones con requisitos y documentos) |

- **S2** — Comando (docs/ARRANQUE.md §5.1), verbatim:
  > | `sports entities [reservations\|events\|campus\|grants]` | `deportes entidades` | La parte burocrática de clubes, centros y asociaciones: plazos, documentación exigida, bases y enlace al trámite de cada cosa |

- **S3** — Regla de producto (docs/ARRANQUE.md §6, deportes), verbatim:
  > - Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.

- **S4** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

- **S5** — Lo que publica la fuente (docs/spikes/SPIKE-15-deportes.md §4), verbatim:
  > - **Hub de subvenciones:** `…/es/contenidos/subvenciones-ambito-del-deporte` — **200, 20 959 B**, `node-type-contenidos`, `og:updated_time` 2026-12-01.
  > - **Bases de reservas 2026-2027 (PDF):** `…/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf` — **200, 246 345 B**, `application/pdf`, con capa de texto (empieza por «BASES PARA EL REGISTRO DEL TRÁMITE DE SOLICITUD DE RESERVAS DE TEMPORADA, PARA ENTIDADES EN INSTALACIONES DEPORTIVAS MUNICIPALES DE ALICANTE, TEMPORADA 2026-2027»).
  > - **Hub de trámites:** `https://www.alicante.es/es/tramites/deportes` — **200, 22 986 B**. Es un **Views de 30 filas** con `views-field-title`, `views-field-field-tramite-plazo` y `views-field-field-tramite-canal`: **el plazo va emparejado al título en la misma fila**, sin heurística.
  > - **No publican:** estado de la solicitud de una entidad, adjudicaciones por instalación ni listado de resoluciones en el hub (las resoluciones están en fichas).

- **S6** — Alcance del dueño (2026-12-15), verbatim:
  > no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
  > calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
  > las mismas. Y claro direccion de cada instalacion y calendario de actividades y
  > competiciones deportivas en la ciudad de alicante

## Tasks

- T1 · S1–S6 · captura de las bases de reservas 2026-2027, el hub de subvenciones y
  la ficha de reservas a `testdata/dep-ent/` con su README · commit: (pendiente)
- T2 · S1, S2, S5 · parser de las bases (título, temporada y secciones del índice) y
  del hub de subvenciones; clasificación de las filas del listado de trámites en
  `reservations`, `events`, `campus` y `grants`; caso de uso `SportsEntities` y
  comando `sports entities [reservations|events|campus|grants]` (alias `deportes
  entidades`), esquema, goldens, tool MCP y Feature Map · commit: (pendiente)
- T3 · S1, S2 · verificación con el binario contra las capturas servidas en
  `127.0.0.1`, tests con `pdftotext` y sin él (degrado con aviso si el motor Go no
  da la maqueta), `scripts/check_pdf_engine.sh` y
  `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-15, verbatim):
> no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
> calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
> las mismas. Y claro direccion de cada instalacion y calendario de actividades y
> competiciones deportivas en la ciudad de alicante

L2 (decisiones de diseño del agente): `sports entities` junta las tres fuentes de la
parte burocrática — el listado `…/es/tramites/deportes` (una fila por trámite con su
plazo emparejado), el hub de subvenciones (los nombres de las nueve líneas de 2026) y
las bases de reservas 2026-2027 (título, temporada y las doce secciones de su índice,
con el PDF enlazado) — y clasifica las filas por lo que dice el título
(`reserva`→reservations, `campus`→campus, `evento`→events, `subvencion`/`ayudas`→
grants). Cada entrada lleva su enlace, su plazo literal y sus fechas publicadas; lo
que la fuente no publica (estado de una solicitud, adjudicaciones, resoluciones) se
dice en el aviso y no se inventa. La presentación de cada trámite es un handoff: el
programa no presenta nada en nombre de nadie. Si el lector de PDF no da la maqueta de
las bases, se degrada con aviso y enlace.
