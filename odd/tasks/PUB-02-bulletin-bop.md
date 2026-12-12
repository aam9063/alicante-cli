# PUB-02 · `bulletin bop`

Rama: `al/pub-02-bop` · Ola 4 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `bulletin bop\|boe\|dogv [--since] [--grep]` | `boletin` | Anuncios del Ayuntamiento en cada boletín |». El alias de primer nivel es `boletin`; `bulletin bop` es la primera de las tres ramas.

**S2.** ARRANQUE §15, Ola 4, verbatim: «| PUB-02 | `bulletin bop` |».

**S3.** ARRANQUE §2, fila de la fuente, verbatim: «| EXT-BOP | Boletín Oficial de la Provincia de Alicante (Diputación) | Ordenanzas y su aprobación definitiva, bases de oposiciones, calendario fiscal, presupuestos | Web de la Diputación; buscador y PDF por anuncio | [S] SPIKE-05: cómo listar por fecha y emisor sin certificado |». La fila legal de `docs/legal.md` nombra el paquete `internal/source/bop/` y está firmada con la nota «pendiente de leer en origen (SPIKE-05)»: **antes de escribir el paquete** hay que leer el aviso legal y el `robots.txt` y anotarlos en esa fila (P-12). Las capturas ya comprometidas de SPIKE-05 (`testdata/publicaciones/bop/`: `home.html`, `catalogo.txt`, `robots.txt`, `robots_diputacionalicante.txt`, `aviso_legal.txt`, y sus cabeceras) son la evidencia de esa lectura; `docs/spikes/SPIKE-05-publicaciones.md` dice lo que se observó. Si la captura no alcanza para una decisión, se para y se pregunta en lugar de suponer.

**S4.** **P-07 y §13 son la restricción que manda aquí.** El boletín provincial publica edictos de notificación con datos de terceros, y la decisión del propietario es «mostrar al vuelo, no indexar»: este comando **no guarda ni indexa cuerpos**, ni títulos con nombres de terceros en la base local, ni en la caché persistente. Se admite, si la fuente lo exige, una caché **dentro del proceso** con su TTL corto —como la de edictos—, y la salida dice de dónde viene y cuándo se leyó. Nada de esto se escribe en disco.

**S5.** El comando lista **anuncios del Ayuntamiento** en el BOP: fecha del boletín, sección, título, referencia o identificador del anuncio y URL del PDF del anuncio. No convierte el PDF a texto (eso es `pdftext` y su tarea): lista y enlaza. El filtro por emisor (Ayuntamiento de Alicante y sus organismos) es el corazón de la tarea: un anuncio de otro ayuntamiento de la provincia no entra.

**S6.** Banderas: `--since` y `--grep` de §5.1, más los comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--refresh`, `--offline`). Sin certificado y sin identificarse: solo lo que la Diputación deja consultar sin login.

**S7.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S8.** AGENTS.md §5.1, restricciones duras que este comando toca, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF»; «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S9.** Los códigos de §6.3, sin inventar: lista vacía → `0` con su `meta`; fuente caída → `5` (`upstream_unavailable`); la web cambió de forma → `7` (`source_changed`) con el enlace a la issue prellenada; error de uso → `2`.

**S10.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». El alias `boletin` ya tiene su fila en el índice y su entrada en `docs/feature-map.md`: se actualiza, no se duplica. Informe de review en `odd/reviews/PUB-02.md`.

## Reencuadre (L3): lo que la fuente permite

La lectura en origen ordenada por P-12 devolvió un resultado que **invalida la premisa** de la fila: no existe forma de listar el BOP por fecha y emisor sin identificarse, el `robots.txt` de la Diputación prohíbe todo el árbol del BOP y `/bop2/` responde 403. El propietario decidió el 2026-12-11 («autorizar peticiones puntuales a URLs conocidas del BOP»): **se pueden pedir URLs conocidas, no se puede rastrear ni pedir el listado**. Con eso, el contrato de esta tarea queda así y sustituye a S5:

**S5′.** `bulletin bop` lista los anuncios del Ayuntamiento en el BOP **tal como el propio Ayuntamiento los enlaza** en sus fichas y páginas (oposiciones, bolsas, normativa): fecha y número del boletín cuando la referencia los trae, título del asunto, referencia del anuncio y URL del PDF del anuncio. No se pide el listado del BOP, no se rastrea su sitio y no se descarga el PDF: se enlaza. El filtro por emisor se cumple por construcción, porque la fuente del enlace es el propio Ayuntamiento.

**S11.** La primera entrega de esta rama se hace **junto con OPO-04** (el cruce de convocatorias con los boletines), porque sin listado en origen el valor está en el cruce: qué convocatoria o norma tiene anuncio en el BOP, con qué referencia y con qué fecha. No se crea `internal/source/bop/` hasta que exista una forma confirmada de listar; el paquete que hoy se necesita es el que lee los enlaces del BOP en las páginas municipales.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S8 | Paquete de la fuente: listado de anuncios por fecha y emisor desde la web de la Diputación, con `httpx`; aviso legal y `robots.txt` anotados en la fila legal | `internal/source/bop/`, `docs/legal.md` |
| T2 | S4, S5 | Criterio de emisor: solo Ayuntamiento de Alicante y sus organismos; sin cuerpos, sin indexar, sin caché en disco | `internal/source/bop/` |
| T3 | S5, S6, S9 | Caso de uso `App.BulletinBOP` y cuerpo de `bulletin bop` con `--since`, `--grep` y los comunes; códigos de salida | `internal/app/`, `internal/cli/` |
| T4 | S7, S8, S10 | Render legible, `schemas/`, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 73b4fd2): TUI-01 (PR 46), OPO-02 (PR 47) y OPO-03 (PR 48) mergeados. `boletin` existe en el árbol como stub y hay capturas de SPIKE-05 en `testdata/publicaciones/bop/`; no hay `internal/source/bop/`. OPO-04 (el cruce de convocatorias con los boletines) espera a que existan estas tres ramas.
