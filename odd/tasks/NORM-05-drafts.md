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
