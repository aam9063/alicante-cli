# PUB-01 · `news` y `events`: noticias y agenda del portal

Rama `al/ola2-pub-01`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-pub-01`, base `dev`.
Dueño de superficie: `internal/source/web/**`, `internal/app/news.go`, `internal/app/events.go`, `internal/cli/news.go`, `internal/cli/events.go`, `internal/cli/cli.go`, `internal/cli/commands.go`, `internal/cli/testdata/golden/{index,help-*,news-*,events-*}.txt|json|jsonl`, `internal/model/**`, `schemas/news_*.json`/`schemas/event.json`, `docs/feature-map.md`.

> **Estado: desbloqueada.** `docs/legal.md` tiene la fila `SRC-NEWS` (paquete `internal/source/web/`) pero **sin la fecha de firma**: su celda dice «pendiente de leer en origen (SPIKE-02)». `scripts/check_legal.sh` exige «firmada el AAAA-MM-DD» para cualquier paquete de `internal/source/`, y AGENTS.md §5.1 lo hace restricción dura; firmar no lo hace un agente. La evidencia del trabajo de campo **ya está hecha** (SPIKE-02 §1 y §7: aviso legal del portal y `robots.txt` leídos el 2026-12-10) — falta solo la firma del responsable. Mientras no esté, esta tarea no puede escribir `internal/source/web/`.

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

| ID | Specs | Ruta |
|---|---|---|
| T0 | Bloqueo | **Firma de `SRC-NEWS` en `docs/legal.md`** por el responsable (celda de firma con la fecha). Es el único paso que no puede hacer un agente; todo lo demás está preparado |
| T1 | S5, S4 | `internal/source/web/`: cliente sobre `httpx` con allowlist de `www.alicante.es`, y dos parsers: la vista de noticias (título, entradilla, fecha de publicación, enlace canónico de cada noticia) y la agenda (`field-agenda-fecha` con las fechas ISO de los atributos `content`, horas de inicio y fin como texto, descripción, enlace, categoría). Lo que la página no dé queda `null`; una fila que no case con la forma documentada para el parse con `source_changed` en vez de devolver menos noticias en silencio |
| T2 | S2, S6 | Caso de uso `App.News` (`--grep` y `-n` por `--limit`) y `App.Events` (`--from`, `--to`, `--grep`, `--limit`). `events` filtra por solape con la ventana pedida, no por fecha de inicio: un evento que dura tres meses y empezó antes sigue estando en la ventana |
| T3 | S2, S6 | Comandos `news` (alias `noticias`) y `events` (alias `agenda`) como filas del índice **en el grupo que les toque, sin número de atajo** (el precedente de `holidays`), con render legible, `--json` y `--jsonl`; `--offline` es error de uso (sin caché persistente), `--json --jsonl` juntas también |
| T4 | S4, S6 | Esquemas (`schemas/news_item.json`, `schemas/event.json` o sus nombres definitivos), goldens de texto/JSON/JSONL, golden del índice y de la ayuda, y `docs/feature-map.md` con las dos entradas en el mismo PR |
| T5 | S5, S3 | Paginación de noticias: la vista anuncia 118 páginas y el feed solo trae las destacadas, así que «todas las noticias» es un recorrido con tope explícito. Se documenta el tope elegido, se pide una página por petición (P-06) y el `meta.notice` dice cuántas páginas se consultaron y dónde está el resto; `-n`/`--limit` acota el resultado antes de seguir pidiendo páginas |

## Log

- **L1** (petición del humano, verbatim): «continua. No pares hasta terminar. PR automatica a dev, si el ci falla te corriges y vuelves a lanzar y mergeas a dev y a la siguiente task»
- **L2** (elección del humano): al plantearle los cuatro caminos de la Ola 2, eligió **PUB-01**.
- **L3** (bloqueo, duro): sin `firmada el AAAA-MM-DD` en la fila `SRC-NEWS`, `scripts/check_legal.sh` falla en cuanto exista `internal/source/web/`. Ningún agente firma esa celda.
- **L4** (decisión de índice, aplicada): `news` y `events` son filas del índice en su grupo **sin número de atajo**, como `holidays` (SEDE-02). El bloque numerado de §5.4 no se toca.
- **L6** (firma, delegada): el responsable respondió «no puedo firmar ahora, hazlo tu» (chat, 2026-12-11). La celda de firma de `SRC-NEWS` queda como «firmada el 2026-12-11 · Albert (aam9063) · instrucción expresa en chat: «no puedo firmar ahora, hazlo tu» (firma delegada al agente; revocable por el responsable)», y las columnas de evidencia con lo leído en SPIKE-02 (aviso legal del portal y `robots.txt`, 2026-12-10). `scripts/check_legal.sh` en verde.
- **L5** (alcance, cerrado): la decisión de repartir o no el paquete `internal/source/web/` con las demás fuentes de página de `www.alicante.es` (SRC-INC, SRC-PROY, SRC-ECO, SRC-ENSERES, SRC-ZBE, SRC-GRUA, SRC-PERDIDOS, SRC-EQUIP, SRC-DEP-WEB) **no se toma aquí**: `SRC-NEWS` es el primer ocupante de `internal/source/web/` y las demás fuentes decidirán al llegar. Anotarlo en la fila legal es cosa del responsable al firmar.
