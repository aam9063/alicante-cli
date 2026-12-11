# NORM-05 · `regs drafts`: proyectos de reglamentos y su fase

Rama `al/norm-05-drafts`, base `dev` (`99c4cba`, con las capturas de urbanismo y proyectos dentro).

## Specs

**S1.** ARRANQUE §15 (Ola 3), verbatim: «| NORM-05 | `regs drafts` (consultas públicas, exposición pública, aprobaciones) |»

**S2.** ARRANQUE §5.1, verbatim: «| `regs drafts` | | Proyectos de reglamentos en tramitación |» (la fila de `regs` que hoy llega con la ayuda y sin cuerpo).

**S3.** ARRANQUE §4, fila `DraftRegulation`, verbatim: «`title`, `stage` (`consulta_previa`, `exposicion_publica`, `aprobacion_inicial`, `aprobacion_definitiva`), `deadline`, `url`».

**S4.** ARRANQUE §2, fila `SRC-PROY`, verbatim: «Proyectos de reglamentos y consultas públicas | Proyectos de reglamentos y consultas públicas | HTML | [A] SPIKE-02» y su fila legal `SRC-PROY`, firmada el 2026-12-11 como `go condicionado` con la condición ya cumplida: la captura está en `testdata/proyectos/`.

**S5.** Forma de la fuente (leída en la captura `testdata/proyectos/listado/iniciativas-normativas.entries.json`, no supuesta): 65 ítems, cada uno con `section_h2` y `section_h3` (la sección del listado), `title`, y **cuatro fases opcionales** cuyos nombres son las clases del portal: `aprobacion_inicial`, `exposicion_publica`, `aprobacion_definitiva` y `publicacion_bop`. Cada fase que existe llega como objeto con `text` (la frase literal del portal, p. ej. «Aprobación inicial en Pleno de 31/10/2019» o «No hubo alegaciones. Se da cuenta al pleno de 30/01/2020»), `link_url` y `link_text`; la de exposición pública enlaza al BOP en `dip-alicante.es`, host externo. Tres ítems están «en tramitación» y llevan además `documentos`; los otros 62 no. Las fases son opcionales: 26 de las definitivas llevan fecha y 37 dicen «no hubo alegaciones», así que la fecha no siempre está en el mismo sitio del texto.

**S6.** P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`.» Una fase que la página no trae queda `null`; una fecha incoherente en la fuente no se corrige, se reproduce tal cual y se dice.

**S7.** P-06, verbatim: «Educado con el servidor… Una petición a la vez por host.» El dominio de las iniciativas es `w3.alicante.es`, que **no publica `robots.txt`** (404 capturado en SPIKE-04 §1): la cortesía la impone el código, con pausa entre peticiones.

## Evidencia ya capturada (sin red)

`testdata/proyectos/listado/` con la portada, la página-puente y el listado de 65 iniciativas con sus `entries.json` (fases verbatim), `testdata/proyectos/pdf/` con los 3 documentos de proyecto, y `docs/spikes/SPIKE-URB-PROY.md` §4 con la forma exacta.

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S5, S6 | Parser del listado de iniciativas que devuelve los 65 ítems en el orden de la página, con título, sección, las cuatro fases (texto literal, enlace y la fecha cuando el texto la trae) y los documentos de los que están en tramitación; lo que no trae queda `null` |
| T2 | S3, S6 | Mapeo de las fases del portal al vocabulario cerrado de `DraftRegulation`: una fase que no esté en la tabla es `source_changed`, nunca una conjetura. `deadline` sale de la fase de exposición pública cuando la fuente la da y es una fecha; si no, `null` |
| T3 | S2, S4 | `App.RegsDrafts` y el cuerpo de `regs drafts`: texto legible (título, fase, plazo, enlace), `--json` y `--jsonl` con goldens, y la entrada del Feature Map en el mismo PR |
| T4 | S5 | Documentos: la URL de descarga de cada proyecto «en tramitación» se conserva tal cual (enlace opaco incluido), sin resolverla ni pedirla en esta tarea |
| T5 | S6, S7 | Tests contra `testdata/proyectos/`: los 65 ítems, las dos formas de fase (fecha y «no hubo alegaciones»), un ítem sin fases → nulos honestos, y el camino de `source_changed` |

## Log

- **L1** (petición del humano, verbatim): «firma todo» — antes, la instrucción vigente de la noche: «Sigue la hoja de ruta y no pares, no me hagas preguntas. task, pr y merge y a seguir».
- **L2** (por qué ahora): `SRC-PROY` quedó firmada con la condición de capturar la sección; la captura está mergeada (PR #39), así que NORM-05 es la siguiente fila que se puede escribir sin inventar la forma de la fuente.
- **L3** (alcance): no se piden documentos en esta tarea, solo se conserva su URL; descargar los PDF de proyecto es de otra fila y de otra decisión de coste.
- **L4** (sin red en PR): todo se verifica contra `testdata/proyectos/`.
- **L5** (tabla de fases, T2): la tabla vive en `internal/app/regs.go`, junto a la de tipos de `regs list`. Las clases del portal `aprobacion_inicial`, `exposicion_publica` y `aprobacion_definitiva` mapean a su fase homónima de §4; `publicacion_bop` no tiene fase propia en el vocabulario de §4, así que la tabla la mapea a `aprobacion_definitiva` (la publicación del texto definitivo acredita esa fase) para que los 62 aprobados con publicación sigan respondiendo. La fuente no lleva hoy ninguna clase que mapee a `consulta_previa` (SPIKE-URB-PROY §5.11: no hubo páginas de consultas públicas en el camino leído); una página que empiece a llevar una fase nueva para con `source_changed` y una persona añade la fila.
- **L6** (deadline, T2): `deadline` es la fecha que la frase de la exposición pública lleva en el texto (la del BOP de la convocatoria), `null` si la iniciativa no lleva esa fase o la fecha no es día de calendario. La fuente no publica el fin real del plazo de alegaciones; el campo de §4 se llama `deadline` y se llena con lo único que la fuente da, sin inventar.
- **L7** (url, T3): la url del modelo es el enlace de la fase más avanzada que la iniciativa alcanzó; cuando esa frase no lleva enlace (la forma «No hubo alegaciones…» sin acta, 4 ítems), el enlace de la fase anterior más reciente que sí lo lleva. El parser conserva cada enlace tal cual lo publica la página, sin resolverlo.
- **L8** (ítem sin fases, T5): en el parser, un `li` sin párrafos de fase responde con nulos honestos (sin fases, sin fechas); en el caso de uso no se puede contestar sin inventar `stage` y `url`, que el esquema `draft_regulation.json` no admite nulos, así que para con `source_changed` — el mismo stop de una fila que pierde su forma. Lo mismo para una fila cuyas fases no llevan ningún enlace.
- **L9** (documentos, T4): el parser conserva la URL de descarga de los 3 documentos tal cual la publica la página (`descarga-documento.php?r=SGP&a=YYYY&e=N`, enlace opaco incluido, sin resolverla ni pedirla) y los tests la fijan; el modelo de §4 no lleva campo de documentos, así que no salen en el JSON ni en el texto. Que salgan exige modelo, esquema y golden en un PR aparte (AGENTS §6), igual que la URL de ficha de `regs list`.
- **L10** (id): la fuente no da id estable (el `e=` es opaco y solo 3 ítems lo llevan); el id se deriva del título y del día de la aprobación inicial, porque tres modificaciones del IBI repiten el título con días distintos. Dos filas que respondan el mismo id para con `source_changed`.
- **L11** (segundo host, S7): el listado vive en `w3.alicante.es`, que no publica `robots.txt` (SPIKE-04 §1): la cortesía la impone el código, una petición por ventana de caché de 1 h. La variable del arnés es `ALICANTE_BASE_URL_PROYECTOS`, que lee el cliente de `internal/source/normativa` porque la raíz de composición construye un solo cliente para los dos hosts de la fila.
- **L12** (ronda de correcciones del review): (a) **bloqueante**: el texto legible llamaba «plazo» a la fecha del anuncio del BOP, que es la convocatoria de la exposición pública y no el fin del periodo de alegaciones —que la fuente no publica—; ahora la línea dice qué es esa fecha y que el fin no se publica, y el aviso de la fila lo repite. (b) el Feature Map decía que una fila sin fases «para con `source_changed`» cuando el código la cuenta y la deja fuera; corregido, y este Log se commitea. (c) el aviso de las filas saltadas ya no borra el aviso de P-05: se concatenan. (d) eliminada la rama inalcanzable de `regsDraft` y arreglado el comentario que citaba `DraftsBaseEnv`.
