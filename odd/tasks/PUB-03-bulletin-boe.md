# PUB-03 · `bulletin boe` (sumario filtrado por emisor)

Rama: `al/pub-03-boe` · Ola 4 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `bulletin bop\|boe\|dogv [--since] [--grep]` | `boletin` | Anuncios del Ayuntamiento en cada boletín |». Alias de primer nivel: `boletin`.

**S2.** ARRANQUE §15, Ola 4, verbatim: «| PUB-03 | `bulletin boe` (sumario filtrado por emisor) |».

**S3.** ARRANQUE §2, fila de la fuente, verbatim: «| EXT-BOE | BOE, API de datos abiertos | Sumario diario (extractos de convocatorias de empleo del Ayuntamiento), legislación consolidada (LBRL, LPAC, TRLRHL, Ley 19/2013) | API REST oficial; ya usada en tramites-cli | **[V]** API conocida |». El paquete es `internal/source/boe/`.

**S4.** P-12: la fila de EXT-BOE en `docs/legal.md` dice que ni la API ni su aviso legal se han leído en origen, y hay que leerlos y anotarlos **antes de escribir el paquete**. Las capturas comprometidas de SPIKE-05 están en `testdata/publicaciones/boe/` (`api.txt`, `aviso_legal.txt`, `robots.txt`, `departamentos.json`, `sumario20261014.json`, `sumario20261014.raw.json`, `sumario20261014.xml`, `sumario20261208.json`, `sumario20261209.json` y sus `.headers`): son la evidencia de esa lectura y su fecha. Si una pregunta no queda resuelta por ellas, se para y se reporta; no se supone. **No se toca la firma** de la fila.

**S5.** El comando lista el **sumario diario del BOE filtrado por emisor**: solo lo que publica el **Ayuntamiento de Alicante** (y sus organismos, si el catálogo del BOE los distingue). El catálogo de departamentos que publica la propia API (`departamentos.json`) es la fuente de verdad del emisor: si el Ayuntamiento no aparece en el catálogo para ese día, es una lista vacía con su `meta`, no un error. Un departamento distinto no entra, y eso se pinza con un test que falle si el criterio se afloja.

**S6.** Cada entrada lleva: fecha del boletín, identificador del anuncio, departamento y sección, título, y la URL del anuncio en el BOE. No se descarga ni se convierte nada más: el texto del anuncio se lee en el BOE, no aquí.

**S7.** P-07 y §13: el BOE publica edictos de notificación con datos de terceros, y la regla del proyecto es «mostrar al vuelo, no indexar». Este comando **no escribe** anuncios, cuerpos ni títulos con nombres de terceros en la base local ni en caché persistente; se admite caché **en proceso** con TTL corto, como en edictos. Un anuncio de notificación no se muestra como si fuera del Ayuntamiento: si el sumario lo publica bajo otro emisor, no entra (S5).

**S8.** Banderas: `--since` y `--grep` de §5.1, más las comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--refresh`, `--offline`). `--since` en un sumario diario significa: desde esa fecha hasta hoy, y el rango de días consultados se acota (la API es por día) y se dice en `meta.notice` si se acotó.

**S9.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S10.** AGENTS.md §5.1, restricciones duras que este comando toca, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF»; «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S11.** Códigos de §6.3: lista vacía → `0` con su `meta`; fuente caída → `5` (`upstream_unavailable`); forma inesperada de la API → `7` (`source_changed`) con el enlace a la issue prellenada; uso → `2`.

**S12.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». La entrada `## boletin` del Feature Map se actualiza con esta rama. Informe de review en `odd/reviews/PUB-03.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S4, S10 | Paquete de la fuente: sumario de un día y catálogo de departamentos, con `httpx` y su caché; aviso legal, `robots.txt` y API anotados en la fila legal | `internal/source/boe/`, `docs/legal.md` |
| T2 | S5, S6, S7 | Criterio de emisor y forma del anuncio; nada en disco, nada de terceros ajenos al Ayuntamiento | `internal/source/boe/` |
| T3 | S6, S8, S11 | Caso de uso `App.BulletinBOE` y cuerpo de `bulletin boe` con `--since`, `--grep` y las comunes; códigos de salida | `internal/app/`, `internal/cli/` |
| T4 | S9, S10, S12 | Render legible, `schemas/`, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 73b4fd2): TUI-01 (46), OPO-02 (47) y OPO-03 (48) mergeados. `boletin` sigue como stub; no hay `internal/source/boe/`; capturas de SPIKE-05 del BOE en `testdata/publicaciones/boe/`.
- **L3** (contexto de la ola): PUB-02 (BOP) quedó reencuadrado a las URLs que el Ayuntamiento enlaza, por decisión del propietario del 2026-12-11 (PR 49), porque la Diputación no permite listar. Esta rama, la del BOE, sí tiene forma de listado confirmada (API de datos abiertos) y por eso se hace primero.
