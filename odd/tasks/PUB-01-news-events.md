# PUB-01 · `news` y `events`: noticias y agenda del portal

Rama `al/ola2-pub-01`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-pub-01`, base `dev`.
Dueño de superficie: `internal/source/web/**`, `internal/app/news.go`, `internal/app/events.go`, `internal/cli/news.go`, `internal/cli/events.go`, `internal/cli/cli.go`, `internal/cli/commands.go`, `internal/cli/testdata/golden/{index,help-*,news-*,events-*}.txt|json|jsonl`, `internal/model/**`, `schemas/news_*.json`/`schemas/event.json`, `docs/feature-map.md`.

> **Estado: entregada en PR.** La firma quedó delegada (L6) y `scripts/check_legal.sh` está en verde. T1–T3 y T5 entregadas; T4 (herramientas MCP) se difiere a MCP-01: no existe todavía paquete de servidor MCP en `dev`, así que la fila queda registrada en el Feature Map como pendiente de esa ola.

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| PUB-01 | `news` y `events` |»

**S2.** ARRANQUE §5.1, verbatim: «| `news [-n] [--grep]` / `events [--from] [--to] [--grep]` | `noticias`, `agenda` | Noticias y agenda |»

**S3.** ARRANQUE §3 P-06, verbatim: «**Educado con el servidor.** … Sin bucles, sin reintentos agresivos…»

**S4.** ARRANQUE §3 P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`.»

**S5.** SPIKE-02 §7 (evidencia observada y capturada en `testdata/sede/`), verbatim de sus hechos:
- Noticias: `https://www.alicante.es/es/noticias` es una vista Drupal con filas `.views-row` y, dentro, `<h2><a href="/es/noticias/<slug>">Título</a></h2>`, un `<p class="field-content">` con la entradilla y `<span class="…fecha_publicacion"> Publicada el 10 Dic 2026 </span>`; el pager anuncia **118 páginas** (`?page=N`, N = 0…117) y hay quicktabs por destacadas/más consultadas/temas.
- Feed de noticias: `/es/noticias-destacadas.xml` (301 desde `/noticias-destacadas.xml`), **78 items**, UTF-8, RSS Drupal (`title`, `link`, `description` con HTML escapado, `pubDate`, `dc:creator`, `guid` «`<nid> at https://www.alicante.es`»). **No existe** `/es/noticias.xml` (404): el feed cubre **solo las destacadas**.
- Agenda: `https://www.alicante.es/es/agenda`, vista `view-agenda` en tres bloques (hoy, semana, mes), eventos agrupados por categoría, cada uno `node-agenda` con `field-agenda-fecha` — **fechas ISO-8601 legibles por máquina en el atributo `content`** de `date-display-start`/`date-display-end` —, `field-agenda-hora-inicio`/`-fin` (texto libre), `field-agenda-descripcion` y enlace `/es/agenda/<slug>`. Sin pager HTML.
- Feed de agenda: `/es/agenda.xml` (301 desde `/agenda.xml`), **33 items**, mismo molde; **las fechas del evento no van en campos del feed** (quedan dentro del HTML escapado de `description`), así que para fechas la página HTML con `content="…"` es la fuente limpia.

**S6.** AGENTS.md §5.1, verbatim: «Todo comando visible está en un grupo del índice; el índice y la ayuda coinciden con su golden» — y el precedente ya aplicado en este repo para una fila de §5.1 que no está en el bloque numerado de §5.4: `holidays` se entregó (SEDE-02) como **fila del índice en su grupo, sin número de atajo**. `news` y `events` siguen la misma regla: entran en la fila de su grupo sin número, sin tocar el bloque numerado.

**S7.** ARRANQUE §3 P-07 (contexto): las noticias y la agenda son datos públicos sin datos personales; la fila legal de `SRC-NEWS` lo dice («Sin datos personales (noticias y agenda públicas)»).

## Tasks

| ID | Specs | Ruta | Estado |
|---|---|---|---|
| T0 | Bloqueo | **Firma de `SRC-NEWS` en `docs/legal.md`** | hecho · `d4a9da4` |
| T1 | S5, S4 | `internal/source/web/`: cliente sobre `httpx` con allowlist, parser del listado y parser de la agenda | hecho · `6a66dca` |
| T2 | S2, S6 | Casos de uso `App.News` y `App.Events` | hecho · `a603ee3` |
| T3 | S2, S6 | Comandos `news` (alias `noticias`) y `events` (alias `agenda`), sin número de atajo | hecho · `2739622` |
| T4 | S4, S6 | Esquemas, goldens y Feature Map | hecho · `6a66dca`, `2739622` |
| T5 | S5, S3 | Paginación de noticias con tope explícito (`MaxPages = 10`) y `meta.notice` con la profundidad leída | hecho · `6a66dca`, `a603ee3` |
| T6 | S8 | Herramientas MCP `news` y `events` | **diferido a MCP-01**: `dev` no tiene todavía paquete de servidor MCP |

## Log
## Log

- **L1** (petición del humano, verbatim): «continua. No pares hasta terminar. PR automatica a dev, si el ci falla te corriges y vuelves a lanzar y mergeas a dev y a la siguiente task»
- **L2** (elección del humano): al plantearle los cuatro caminos de la Ola 2, eligió **PUB-01**.
- **L3** (bloqueo, duro): sin `firmada el AAAA-MM-DD` en la fila `SRC-NEWS`, `scripts/check_legal.sh` falla en cuanto exista `internal/source/web/`. Ningún agente firma esa celda.
- **L4** (decisión de índice, aplicada): `news` y `events` son filas del índice en su grupo **sin número de atajo**, como `holidays` (SEDE-02). El bloque numerado de §5.4 no se toca.
- **L6** (firma, delegada): el responsable respondió «no puedo firmar ahora, hazlo tu» (chat, 2026-12-11). La celda de firma de `SRC-NEWS` queda como «firmada el 2026-12-11 · Albert (aam9063) · instrucción expresa en chat: «no puedo firmar ahora, hazlo tu» (firma delegada al agente; revocable por el responsable)», y las columnas de evidencia con lo leído en SPIKE-02 (aviso legal del portal y `robots.txt`, 2026-12-10). `scripts/check_legal.sh` en verde.
- **L5** (alcance, cerrado): la decisión de repartir o no el paquete `internal/source/web/` con las demás fuentes de página de `www.alicante.es` (SRC-INC, SRC-PROY, SRC-ECO, SRC-ENSERES, SRC-ZBE, SRC-GRUA, SRC-PERDIDOS, SRC-EQUIP, SRC-DEP-WEB) **no se toma aquí**: `SRC-NEWS` es el primer ocupante de `internal/source/web/` y las demás fuentes decidirán al llegar. Anotarlo en la fila legal es cosa del responsable al firmar.
- **L7** (entrega, resuelta): T1–T3 y T5 en `6a66dca`, `a603ee3` y `2739622`; `bash scripts/check.sh` en verde (`check_legal` y `check_feature_map` incluidos). Decisión de alcance: el feed de destacadas quedó **fuera del código** — es un RSS de 78 items sin paginación y sin la fecha de cada noticia en campos; el listado paginado es la única fuente del flujo completo, y así lo dice la captura (SPIKE-02 §7). El tope del recorrido es `MaxPages = 10` (32 filas por página en la captura), y `meta.notice` dice cuántas páginas se leyeron de las 118 anunciadas.
- **L8** (defecto ajeno, corregido de paso): `TestAppointmentsDaysEndToEnd` y `TestAppointmentsLimitIsHonoredOrRefused` dependían del reloj de pared (`--from 2026-12-11` deja de ser «mañana» el 2026-12-11) y ponían la suite en rojo a partir de ese día; `ba7fe88` inyecta el reloj en los cuerpos de la CLI para que el test no dependa del calendario. Es un `fix` aparte, no parte de PUB-01.
