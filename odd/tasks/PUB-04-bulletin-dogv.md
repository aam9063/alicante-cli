# PUB-04 · `bulletin dogv`

Rama: `al/pub-04-dogv` · Ola 4 de ARRANQUE §15 · **arranca cuando PUB-03 esté mergeado** (comparten `internal/cli/bulletin.go`)

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `bulletin bop\|boe\|dogv [--since] [--grep]` | `boletin` | Anuncios del Ayuntamiento en cada boletín |».

**S2.** ARRANQUE §15, Ola 4, verbatim: «| PUB-04 | `bulletin dogv` |».

**S3.** ARRANQUE §2, fila de la fuente, verbatim: «| EXT-DOGV | DOGV | Extractos de convocatorias y bases del Ayuntamiento, calendario laboral autonómico | Web con buscador por signatura (`dogv.gva.es/es/resultat-dogv?signatura=AAAA/N`) y PDF | [S] SPIKE-05 |». El paquete es `internal/source/dogv/`.

**S4.** P-12: la fila de EXT-DOGV dice «pendiente de leer en origen (SPIKE-05)» y hay que leer el aviso legal y el `robots.txt` y anotarlos en la fila **antes de escribir el paquete**. Las capturas comprometidas están en `testdata/publicaciones/dogv/` (`robots.txt`, `avis_legal.txt`, `api_map.txt`, `api_dogv_date.json`, `api_latest.json`, `api_id.json`, `api_organismos.json`, `api_search*.json`, `frontend.resultat.html`, `resultat.form.txt` y sus `.headers`): son la evidencia y su fecha. Si algo no queda resuelto por ellas, se para y se reporta. **No se toca la firma** de la fila.

**S5.** La API que documenta `api_map.txt` es la forma de listar; el buscador del frontal es la referencia humana. El comando lista **extractos del Ayuntamiento de Alicante**: fecha del DOGV, signatura, organismo, título y URL del anuncio. El catálogo de organismos que sirve la propia API es la fuente de verdad del emisor; un organismo distinto no entra, y eso se pinza con un test que falle si el criterio se afloja. Un día sin anuncios del Ayuntamiento es lista vacía con su `meta`, no error.

**S6.** El DOGV publica en las dos lenguas: cuando el título venga en valenciano y en castellano, se sirve **una** versión, se dice cuál en `meta.notice` y **no se traduce**. Nada de inventar un título uniendo las dos.

**S7.** P-07 y §13: el DOGV publica edictos de notificación con datos de terceros, y la regla es «mostrar al vuelo, no indexar». Este comando no escribe anuncios, cuerpos ni títulos con nombres de terceros en la base local ni en caché persistente; se admite caché **en proceso** con TTL corto, como en edictos.

**S8.** Banderas: `--since` y `--grep` de §5.1, más las comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--refresh`, `--offline`). `--since` sobre una API por día acota el rango consultado y el tope se dice en `meta.notice` y en las trampas del Feature Map.

**S9.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S10.** AGENTS.md §5.1, restricciones duras que este comando toca, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF»; «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S11.** Códigos de §6.3: lista vacía → `0` con su `meta`; fuente caída → `5`; forma inesperada de la API → `7` (`source_changed`); uso → `2`.

**S12.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/PUB-04.md`.

**S13.** `bulletin bop`, `bulletin boe` y `bulletin dogv` comparten la rama del comando: el trabajo de esta tarea se suma al fichero que dejó PUB-03 sin cambiar el contrato de las otras dos (mismas banderas, misma forma de envelope, distinto `source`).

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S4, S10 | Paquete de la fuente: API del DOGV para un día y el catálogo de organismos, con `httpx` y su caché; aviso legal y `robots.txt` anotados en la fila legal | `internal/source/dogv/`, `docs/legal.md` |
| T2 | S5, S6, S7 | Criterio de emisor, una sola lengua en la salida, nada en disco | `internal/source/dogv/` |
| T3 | S5, S8, S11, S13 | Caso de uso `App.BulletinDOGV` y la rama `dogv` del comando | `internal/app/`, `internal/cli/` |
| T4 | S9, S10, S12 | Render legible, `schemas/`, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 29a989a): TUI-01 (46), OPO-02 (47), OPO-03 (48) y el acuerdo del BOP (49) mergeados. `boletin` sigue como stub; no hay `internal/source/dogv/`. Capturas de SPIKE-05 del DOGV en `testdata/publicaciones/dogv/`, con la API documentada en `api_map.txt`.
- **L3**: esta rama se abre cuando PUB-03 esté en `dev`, porque las dos escriben `internal/cli/bulletin.go`; no se trabaja en paralelo sobre el mismo fichero.
