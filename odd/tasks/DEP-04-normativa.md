# DEP-04 · Precios y devoluciones: la ordenanza y el reglamento

Rama `al/dep-04` (worktree `alicante-cli-wt/dep-04`) desde `dev` · ola 5C (deportes) ·
se sirve desde `internal/source/dep-web/` (filas legales SRC-DEP-NORMA y
SRC-DEP-WEB) con capturas en `testdata/dep-norma/`. Forma de las fuentes en
`docs/spikes/SPIKE-15-deportes.md` §6.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 5C: deportes»), verbatim:
  > | DEP-04 | `sports prices` y `sports refund` (ordenanza y reglamento citados) |

- **S2** — Comandos (docs/ARRANQUE.md §5.1), verbatim:
  > | `sports prices [--activity] [--resident]` | `deportes precios` | Precio público y bonificaciones, artículo por artículo de la ordenanza; las bonificaciones solo para personas empadronadas |
  > | `sports refund` | `deportes devoluciones` | Reglas de baja, devolución de precios públicos y anulación de reservas con sus plazos, citadas; trámite de devolución por handoff |

- **S3** — Regla de producto (docs/ARRANQUE.md §6, deportes), verbatim:
  > - Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.

- **S4** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

- **S5** — Lo que publica la fuente (docs/spikes/SPIKE-15-deportes.md §6), verbatim:
  > - **Índice:** `https://www.alicante.es/es/normativa/deportes` — **200, 18 638 B**: reglamento de uso, ordenanza de precios públicos, ordenanza de escuelas deportivas, reglamento del Consejo Local de Deportes y tarjeta ciudadana.
  > - **Ordenanza de precios:** `…/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales` — **200, 20 266 B**, `node-type-normativa`, `og:updated_time` 2016-02-03; PDF `…/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf`.
  > - **Reglamento de uso:** `…/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante` — **200, 19 381 B**, `node-type-normativa`, `og:updated_time` 2022-01-21; PDF `…/documentos/202201/reglamento-instal-deport-municip.pdf`.
  > - **El número de BOP no está en el HTML de las fichas**: la fila de ARRANQUE cita BOP nº 244 de 24-12-2021 para el reglamento; se confirma en el PDF, no aquí.

- **S6** — Alcance del dueño (2026-12-15), verbatim:
  > no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
  > calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
  > las mismas. Y claro direccion de cada instalacion y calendario de actividades y
  > competiciones deportivas en la ciudad de alicante

## Tasks

- T1 · S1–S6 · captura de las fichas, el índice y los dos PDF a `testdata/dep-norma/`
  con su README (y textos extraídos anonimizados para los tests) · commit: (pendiente)
- T2 · S1, S2, S5 · parser de la ordenanza (artículos y precios/bonificaciones) y
  del reglamento (reglas de baja, devolución y anulación con sus plazos) en
  `internal/source/dep-web/`, casos de uso `SportsPrices` y `SportsRefund` con
  `--activity` y `--resident`, comandos con alias `deportes precios` y `deportes
  devoluciones`, esquema, goldens, tools MCP y Feature Map · commit: (pendiente)
- T3 · S1, S2 · verificación con el binario contra las capturas servidas en
  `127.0.0.1`, tests con `pdftotext` y sin él (y el degrado con aviso si el motor Go
  no da la maqueta), `scripts/check_pdf_engine.sh` y
  `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-15, verbatim):
> no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
> calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
> las mismas. Y claro direccion de cada instalacion y calendario de actividades y
> competiciones deportivas en la ciudad de alicante

L2 (decisiones de diseño del agente): los precios y bonificaciones se citan **de la
ordenanza** (artículo por artículo, con su enlace y su fecha) y las reglas de baja y
devolución **del reglamento**, sin resumir ni concluir elegibilidad: el texto que la
salida sirve es el del documento, y la bonificación exige empadronamiento como la
fuente dice. `--resident` filtra por las bonificaciones que exigen empadronamiento;
`--activity` busca por texto en el artículo y el concepto. La devolución remite al
trámite de handoff. Los PDF se leen con `internal/pdftext`; si el motor disponible no
da la maqueta de la captura, la respuesta **degrada con aviso y enlace** (como DEP-02)
y nunca inventa un precio.
