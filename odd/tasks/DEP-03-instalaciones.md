# DEP-03 · Instalaciones deportivas y cuenta de persona usuaria

Rama `al/dep-03` (worktree `alicante-cli-wt/dep-03`) desde `dev` · ola 5C (deportes) ·
`internal/source/dep-web/` (fila legal SRC-DEP-WEB). Primera tarea de la ola según el
alcance que fijó el dueño; la forma de las fuentes está en
`docs/spikes/SPIKE-15-deportes.md`.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 5C: deportes»), verbatim:
  > | DEP-03 | `sports facilities` y `sports account` |

- **S2** — Comandos (docs/ARRANQUE.md §5.1), verbatim:
  > | `sports facilities [--kind] [--open-now]` | `deportes instalaciones` | Instalaciones con dirección, horario, normas de uso y si se reservan en línea |
  > | `sports account` | `deportes cuenta` | Cómo darse de alta como persona usuaria (en persona, dónde y con qué), recuperar la clave y entrar en la plataforma (handoff) |

- **S3** — Regla de producto (docs/ARRANQUE.md §6, deportes), verbatim:
  > - Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.

- **S4** — Alcance que fija el dueño (2026-12-15, verbatim):
  > no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
  > calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
  > las mismas. Y claro direccion de cada instalacion y calendario de actividades y
  > competiciones deportivas en la ciudad de alicante

- **S5** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |
  > | Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx` (dos excepciones fijadas y pinneadas en `internal/archtest`: `internal/mcp` para el transporte HTTP de MCP-03, `internal/watch` para los sinks HTTP de las vigilancias, WATCH-01) | `internal/archtest` |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |
  > | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

- **S6** — Regla dura de nombres (docs/ARRANQUE.md §16, fila SRC-DEP-*) más la
  decisión del dueño (S4), verbatim del ARRANQUE:
  > | SRC-DEP-* | Condiciones de la plataforma `w2.alicante.es/ciudadano/` y de `deporte-escolar.alicante.es`; si las clasificaciones del Deporte Escolar (que incluyen menores y centros) se pueden reutilizar y con qué nivel de detalle. Por defecto: equipos y centros sí, nombres de menores nunca |

- **S7** — Lo que la fuente publica (docs/spikes/SPIKE-15-deportes.md §3), verbatim:
  > - **La guía:** `https://www.alicante.es/es/equipamientos/deportes` — **200, 24 486 B** — enlaza **27 fichas** `/es/equipamientos/<slug>` (28 enlaces, uno es la guía a sí misma): 2 piscinas municipales, el complejo Monte Tossal, 10 polideportivos, 4 pabellones, 3 campos de fútbol, 2 ciudades deportivas, el centro de tecnificación, el estadio de atletismo, la zona deportiva de la playa y las 2 oficinas (central y de atención al público).

- **S8** — Los horarios de apertura y cierre (SPIKE-15 §3), verbatim:
  > - **Horarios de apertura y cierre:** no están en la ficha de las piscinas; el campo `field-equipamiento-horario` remite a la noticia `https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4` — **200, 19 940 B**, `node-type-noticias`, cuerpo en `field-name-field-noticia-contenido`: horario por piscina, con **fecha de entrada en vigor** por instalación («a partir del 7 de septiembre» en Luis Asensi; «a partir del 28 de septiembre» en Vía Parque) y estados como «PISCINA EXTERIOR: CERRADA al baño libre». **Es una noticia, no un campo**: para el calendario de apertura y cierre hay que modelar la variante de temporada y la fecha de entrada en vigor, y la vigilancia debe mirar esta página (la URL lleva sufijo `-4`, o sea que cambia).

## Tasks

- T1 · S1, S5, S7, S8 · escritor `gentle-ai-worker` · captura en origen a `testdata/dep-web/` (guía + 27 fichas + noticia de horarios + ficha de alta de usuario), paquete `internal/source/dep-web/` (cliente + parser + tests contra las capturas), caso de uso en `internal/app/`, comandos `sports facilities` y `sports account` (alias `deportes instalaciones`, `deportes cuenta`) con su render legible, esquema y goldens, alta en el índice y grupo DEPORTES, entrada en `docs/feature-map.md`, herramienta MCP de solo lectura con su test stdio de ejecución, y la celda Paquete de SRC-DEP-WEB a `internal/source/dep-web/` · commit: (pendiente)
- T2 · S2, S4, S6 · escritor `gentle-ai-worker` · verificación con el binario contra las capturas servidas en `127.0.0.1` (texto y `--json`), `--open-now` sin inventar estado, y `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-15, verbatim):
> no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
> calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
> las mismas. Y claro direccion de cada instalacion y calendario de actividades y
> competiciones deportivas en la ciudad de alicante

L2 (orden de la ola que fija el agente a partir de L1, ratificable por el dueño): la
primera tarea de la ola 5C es **DEP-03** (instalaciones con dirección y horario, y la
cuenta de persona usuaria como handoff), porque es lo que el dueño nombró primero;
después DEP-09 (pista y vigilancia `track`), DEP-01/DEP-02 (calendario y catálogo),
DEP-04 (precios y devoluciones), DEP-06 (entidades y subvenciones), DEP-07
(vigilancias); DEP-05 espera a una captura de `deporte-escolar.alicante.es/es/tournaments`
que hoy responde 429, y DEP-08 espera al recorrido real del dueño.

L3 (decisiones de diseño del agente): una sola fuente para lo que sirve
`www.alicante.es` en la Concejalía de Deportes — paquete `internal/source/dep-web/`,
que es el nombre de la fila SRC-DEP-WEB; las capturas van a `testdata/dep-web/` con su
ficha (README) y los teléfonos y correos institucionales con los tokens de
`scripts/scan_pii.sh`; la celda «Paquete» de la fila SRC-DEP-WEB pasa de
«dep-web/ (por decidir)» a `internal/source/dep-web/` y la firma de la fila no se
toca; `--open-now` no puede inventar estado: si la fuente no publica la apertura de
ahora, el campo lo dice (`null`) y la salida da el horario publicado con su enlace;
ningún nombre de persona entra en el esquema, ni de menores ni de adultos (S6 + S4),
y — ratificado por el dueño el 2026-12-15 al preguntarle por la revisión adversarial —
los nombres oficiales de las instalaciones que llevan nombre de persona («Luis
Asensi», «Joaquín Villar», «Pitiu Rochel», «Sandra Paños», «José Antonio Chicoy»,
«Nacho Novoa», «Antonio Valls») se sirven tal cual los publica el Ayuntamiento: son el
topónimo oficial de la instalación, no el dato de una persona.

L4 (implementación de T1-T2 por el agente escritor, 2026-12-15): capturas ya
versionadas (commit de captura); paquete `internal/source/dep-web/` (cliente
con `internal/httpx`, Crawl-delay honrado entre peticiones de red, parsers de
guía, ficha, noticia de horarios y alta, tests contra `testdata/dep-web/`);
casos de uso `SportsFacilities` y `SportsAccount` en `internal/app/`; comandos
`facilities` (alias `instalaciones`) y `account` (alias `cuenta`) con rutas
`deportes instalaciones` y `deportes cuenta`, render legible, esquemas nuevos
`schemas/sports-facilities.json` y `schemas/sports-account.json`, goldens de
texto y JSON, filas del índice DEPORTES (sin atajo, para no mover los
congelados), entrada en `docs/feature-map.md`, herramientas MCP de lectura
`sports_facilities` y `sports_account` (readOnlyHint) con su test stdio de
ejecución, y fila SRC-DEP-WEB con la celda «Paquete» a `internal/source/dep-web/`
sin tocar la firma. `--open-now` no calcula nada: `open_now` es `null` y
`meta.notice` lo dice con el horario y el enlace. Desviación única: la fuente
de los casos de uso se compone con un hook (`newSportsSource` en
`internal/app/sports_facilities.go`, con memo por versión+base) porque el
struct `App` vive en `internal/app/notices.go`, fuera de las superficies de
edición autorizadas de esta tarea; el hook sigue la pauta de composición de
`cli.newApp` y queda señalado en el encabezado del fichero.
