# URB-01 · `urban`: normativa urbanística y criterios

Rama `al/urb-01`, base `dev` (`76174a1`, con las capturas de urbanismo dentro).

## Specs

**S1.** ARRANQUE §15 (Ola 3), verbatim: «| URB-01 | Normativa urbanística y criterios de interpretación |»

**S2.** ARRANQUE §5.1, verbatim: «| `urban` | `urbanismo` | Normativa urbanística y criterios |» (la fila 6 del índice, hoy sin cuerpo).

**S3.** `docs/spikes/SPIKE-URB-PROY.md` §2-§3 y las capturas de `testdata/urbanismo/`: el listado vive en `https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal`, es una página de contenidos con anotaciones en texto plano y enlaces a **33 fichas** `https://www.alicante.es/es/normativa/<slug>` (12 ordenanzas, 14 instrucciones —entre ellas los criterios de interpretación, cuyo dato propio es el expediente `URCI…`— y 7 criterios), y cada ficha es una página Drupal con los **mismos campos** que las fichas de `regs`: `field-normativa-tipo` (taxonomía de dos niveles), `field-normativa-documento` (el PDF con su `length`), servicio, última actualización y las áreas de «Clasificación». `entries.json` da la lista esperada del listado y `fichas.entries.json` la de las fichas capturadas.

**S4.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF.» Urbanismo son páginas del **mismo portal y la misma forma Drupal** que `SRC-NORMA`, así que el código va en `internal/source/normativa/` y la celda Paquete de la fila `SRC-URB` se actualizó a ese paquete antes de abrir la tarea (2026-12-11); el worker no toca `docs/legal.md`. No se crea un paquete que importe a otro.

**S5.** P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null` …» Un criterio sin tipo, una ficha sin PDF o una fecha de actualización ausente quedan nulos y la fila se muestra igual; solo una forma que ya no case para el parse con `source_changed`.

**S6.** P-05, verbatim: «Una norma sin referencia de publicación se marca `unverified_publication: true`.» El listado y las fichas urbanísticas dan el tipo y el PDF, pero **no** el BOP: las filas salen con `unverified_publication: true` y el enlace al PDF oficial, como en `regs list`.

**S7.** `docs/spikes/SPIKE-URB-PROY.md` §5: un PDF urbanístico de 2024 lleva el **rótulo CSV dentro de la capa de texto** (la muestra de SPIKE-03 no lo tenía), así que la limpieza del sello de `internal/pdftext` hace falta también aquí; y las fechas de la propia fuente son incoherentes en algunos ítems: se reproducen, no se corrigen.

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S3, S5 | Parser del listado urbanístico en `internal/source/normativa`: las 33 entradas en orden de página, con su grupo (ordenanzas, instrucciones, criterios), el título, el slug y la URL de su ficha; una anotación en texto plano que no case con el patrón para con `source_changed` |
| T2 | S3, S5 | Ficha urbanística reutilizando el parser de ficha que ya existe (`regs show`), con lo que la ficha dé: tipo y subtipo, áreas, servicio, actualización y PDF; sin campos nuevos |
| T3 | S1, S2 | `App.Urban` y el cuerpo de la fila `urban` (alias `urbanismo`): la lista con su grupo, el tipo y el enlace a la ficha; texto legible, `--json`, `--jsonl`, goldens y Feature Map en el mismo PR. `--area` y `--kind` si encajan con las columnas del vocabulario de §4; lo que no encaje se rechaza con error de uso, no se ignora |
| T4 | S4, S6 | La fila legal `SRC-URB` ya nombra el paquete: comprobar con `check_legal` que sigue verde y no tocar la firma. La salida lleva `unverified_publication: true` y el PDF oficial |
| T5 | S3, S7 | Tests contra las capturas: las 33 entradas del listado, las 8 fichas con sus campos, el criterio con expediente `URCI`, un ítem sin PDF (si lo hay) y el camino de `source_changed` |

## Log

- **L1** (petición del humano, verbatim): «no, nada de pedir nada. Sigue con lo demas».
- **L2** (paquete compartido, decidido): urbanismo y normativa son el mismo portal y la misma forma Drupal; el código va junto en `internal/source/normativa` y la fila `SRC-URB` nombra ese paquete. Crear un paquete nuevo que importe al de normativa rompería la regla de aislamiento.
- **L3** (el endpoint viejo): la sección `descarga_documento.php?codigo=N` del ARRANQUE §2 no está enlazada desde ninguna página leída y su hermana en `w2` responde 404; la vía moderna (listado → ficha → PDF) es la que se implementa, y el hallazgo queda en el spike.
- **L4** (sin red en PR): todo se verifica contra `testdata/urbanismo/`.
- **L5** (T3, el `kind` del listado): la página de contenidos no es una vista: no lleva taxonomía por fila, solo los tres bloques h2. El `kind` sale del bloque (tabla cerrada: Ordenanzas → `ordenanza`, Instrucciones → `instruccion`, Criterios interpretativos → `criterio_urbanistico`); es grueso — el bloque Ordenanzas mezcla reguladoras y fiscales — y el tipo fino de dos niveles sale de la ficha (`urban show SLUG`), que reutiliza la tabla cerrada de `regs`. El id de fila deriva del slug (`urban-<slug>`), porque el listado no publica node ids.
- **L6** (T2/T4, la ficha y el PDF): la fila del listado no lleva PDF (la página no lo publica, P-04); el PDF oficial sale en `urban show SLUG`, que lee la ficha con el parser que ya existe. El modelo de §4 no lleva columnas para el grupo, el servicio responsable, la última actualización ni el expediente URCI: salen en el texto legible (`urban show`) y quedan fuera del JSON; entrar ahí exige PR de esquema aparte (AGENTS §6).
- **L7** (S5, ficha sin PDF): ninguna de las 8 fichas capturadas va sin PDF, así que el caso «ficha sin PDF → nulo» no tiene captura que lo pida; el parser compartido con `regs` para con `source_changed` sin PDF y ese contrato está clavado por su propio test. Ampliarlo exigiría una variante urbana del parser sin evidencia de captura; se deja como está y se reporta.
- **L8** (corrección del review): el listado extraía la anotación en texto plano de cada fila —la referencia del BOP, la frase de entrada en vigor, el expediente `URCI`— y **ninguna salida la usaba**, mientras la ayuda prometía que el expediente se veía. Ahora viaja junto a las filas (`UrbanResult.Notes`, por id) y el render de texto la imprime; el JSON sigue sin ella porque §4 no tiene campo y añadirlo es un PR de esquema. Test nuevo: `TestUrbanListTextCarriesTheAnnotation`.
- **L9** (observación aceptada): el mismo criterio puede responder `criterio_urbanistico` en el listado (su bloque h2) y `instruccion` en `urban show` (la taxonomía de la ficha, que es la tabla cerrada de `regs`). No se inventa en ninguno de los dos: cada superficie dice lo que la suya publica, y queda escrito en el Feature Map para que un consumidor no lo lea como contradicción.
