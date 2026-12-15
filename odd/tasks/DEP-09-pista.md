# DEP-09 · La pista de atletismo Joaquín Villar y la vigilancia `track`

Rama `al/dep-09` (worktree `alicante-cli-wt/dep-09`) desde `dev` · ola 5C (deportes) ·
se implementa dentro de `internal/source/dep-web/` (misma fuente `www.alicante.es`,
fila legal SRC-DEP-PISTA) y la vigilancia `track` en `internal/watch/`. Segunda tarea
de la ola según el alcance que fijó el dueño; la forma de la fuente está en
`docs/spikes/SPIKE-15-deportes.md` §2.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 5C: deportes»), verbatim:
  > | DEP-09 | `sports track` (abierta ahora, horarios por periodo, cierres, acceso, abonos y protocolo) y vigilancia `track` |

- **S2** — Comando (docs/ARRANQUE.md §5.1), verbatim:
  > | `sports track [status\|hours\|rules\|tickets\|closures]` | `pista`, `atletismo` | Pista de atletismo Joaquín Villar: si está abierta ahora y hasta qué hora, horario de hoy y de la semana con su periodo (general, verano, festivos), cierres por competición u obras, quién puede entrar y cómo (federados, entidades, entrada, abono), registro de usuario, precios citados de la ordenanza y normas del protocolo vigente (con su fecha) |

- **S3** — Ejemplo de uso (docs/ARRANQUE.md §6), verbatim:
  > - ¿Está abierta la pista de atletismo ahora?: `alicante sports track status --json` (si `open_now` es `null`, dilo y da el horario publicado)

- **S4** — Regla de producto (docs/ARRANQUE.md §6, deportes), verbatim:
  > - Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.

- **S5** — Vigilancia `track` ya declarada en el motor (internal/watch/kind.go), verbatim:
  > 	{Kind: "track", Min: Every6Hours, Pending: "ola 5C (DEP-09)", SubjectKind: SubjectGrep},

- **S6** — Alcance y decisión del dueño (2026-12-15), verbatim:
  > no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
  > calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
  > las mismas. Y claro direccion de cada instalacion y calendario de actividades y
  > competiciones deportivas en la ciudad de alicante

  Y al preguntarle por los nombres oficiales de instalaciones que llevan nombre de
  persona: **se dejan** (son el topónimo oficial; lo prohibido es el dato de una
  persona).

- **S7** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

- **S8** — Lo que la fuente publica (docs/spikes/SPIKE-15-deportes.md §2), verbatim:
  > - **Ficha de equipamiento:** `https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar` — **200, 25 196 B**, `node-type-equipamientos`, `og:updated_time` 2026-07-04.
  > - **Protocolo de uso (PDF):** `…/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf` — **200, 366 574 B**, `application/pdf`, **7 páginas con capa de texto**
  > - **Publica (protocolo):** usos y usuarios (prioridad a federados de atletismo y triatlón; entidades inscritas; prohibidas las clases particulares); registro de usuarios con **10 puntos de tramitación presenciales**; **las entidades no usan la plataforma online** (compran por correo con liquidación); tarifa de entrada **2,35 €** (un uso); **abonos 5/10/20/30 usos: 9,60 / 18,15 / 33,40 / 48,65 €**, caducidad **9 meses**; bonificaciones **50 %** (empadronados <26 y >63, discapacidad ≥33 %, familias numerosas) y **100 %** (élite/GVA, Alto Nivel/CSD, Plan ADO, licencia por club de la ciudad); orden de calles y normas de pista y de gimnasio (≥16 años, toalla, 2 h).
  > - **Ficha (horario general):** 1-oct → 15-jun (L-D 8:15–14:15; L-J 15:30–17:15 y 18:45–21:45; V 15:30–21:45) y un **aviso de reajuste desde el 13-7-2026** (identificación a la entrada; gimnasio: grupos >8 con autorización previa, máx. 16 por grupo, aforo 24, sin mochilas).
  > - **No publica:** horario de verano en la ficha (el protocolo dice que «podrán sufrir variaciones»), `open_now`, disponibilidad de calles por franja, ni un calendario de cierres por competición (los eventos salen en §5).

## Tasks

- T1 · S1–S8 · escritor `gentle-ai-worker` · captura en origen a `testdata/dep-pista/` (ficha del estadio, protocolo PDF y `…/es/contenidos/pista-atletismo`), paquete de fuente en `internal/source/dep-web/` (parser de la ficha de la pista, del protocolo PDF con motor propio sin `pdftotext`, y de la página `contenidos`), caso de uso + comando `sports track [status|hours|rules|tickets|closures]` (alias `pista`, `atletismo`) con render, `--json`, `--jsonl`, esquema y goldens, alta en el índice/hueco del grupo DEPORTES, tool MCP de solo lectura con su test stdio, entrada en `docs/feature-map.md` · commit: (pendiente)
- T2 · S5 · escritor `gentle-ai-worker` · activar la vigilancia `track` en `internal/watch/` (quitar `Pending`, sonda con las entradas ordenadas por día DESCENDENTE, cierres/avisos de la ficha y de la página `contenidos`) con sus tests · commit: (pendiente)
- T3 · S7, S8 · escritor `gentle-ai-worker` · anotar la lectura en origen del 2026-12-15 en la fila SRC-DEP-PISTA de `docs/legal.md` (sin tocar la firma), decir en la celda Paquete que se sirve desde `internal/source/dep-web/`, y verificación con el binario + `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-15, verbatim):
> no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
> calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
> las mismas. Y claro direccion de cada instalacion y calendario de actividades y
> competiciones deportivas en la ciudad de alicante

L2 (decisiones de diseño del agente): la pista se sirve desde
`internal/source/dep-web/` porque la ficha es la misma página de equipamiento que ya
parsea ese paquete (una sola fuente, `www.alicante.es`): no se abre un segundo
paquete que conozca el mismo HTML. Las capturas van a `testdata/dep-pista/` con su
ficha y los teléfonos y correos con los tokens de `scripts/scan_pii.sh`. El protocolo
es un PDF con capa de texto: se lee con el motor propio del repo y ningún test
depende de `pdftotext`. `status` no inventa: si la fuente no publica la apertura de
ahora, `open_now` es `null` y la salida dice el horario publicado con su periodo y su
fuente. La vigilancia `track` mira la ficha y la página `contenidos` de la pista (la
URL de la noticia de horarios y los PDF cambian de sufijo, la página no) y sus
entradas van ordenadas por día descendente (el motor ancla en `entries[0]`).
`Sunday/verano` y los cierres por competición solo se sirven si la fuente los publica.
