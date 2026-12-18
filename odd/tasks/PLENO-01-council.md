# PLENO-01 · `council sessions/show/next` con orden del día

Rama: `al/pleno-01` · Ola 4 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `council next` / `council sessions [--year]` / `council show ID` | `pleno` | Próximo pleno, sesiones, orden del día |». Alias de primer nivel: `pleno`.

**S2.** ARRANQUE §15, Ola 4, verbatim: «| PLENO-01 | `council sessions/show/next` con orden del día desde el PDF |».

**S3.** ARRANQUE §2, fila de la fuente: «SRC-PLENO | Pleno y Junta de Gobierno Local», y el paquete que nombra la fila legal es `internal/source/pleno/`. P-12: antes de escribir el paquete hay que leer en origen lo que la fila pida y anotarlo. **Las capturas comprometidas del Pleno son finas** (`testdata/publicaciones/pleno/`: `home.txt`, `noticia.txt`, `noticia_pdf.html`, `pleno.headers`): si no alcanzan para fijar la forma del listado de sesiones o del orden del día, **para y reporta** en vez de inventar la forma; con capturas insuficientes no se escribe un parser adivinado.

**S4.** ARRANQUE §7.2: la caché de `council` es de 6 horas. Se respeta con `httpx` y se dice la frescura en el `meta`.

**S5.** El orden del día sale **del PDF de la sesión**, y el PDF se lee con `internal/pdftext` (NORM-02), que ya sabe limpiar el sello CSV y partir texto: no se añade otra librería de PDF ni se llama a `pdftotext`. Los puntos del orden del día se numeran como los numera el PDF; si el PDF no se puede leer, es `source_changed` (7) con la issue prellenada, **nunca un orden del día vacío como si la sesión no tuviera puntos**.

**S6.** Los tres modos: `council next` es la **próxima** sesión publicada por fecha (la primera que no ha pasado; si no hay ninguna futura, la última publicada y el `meta.notice` lo dice), `council sessions [--year]` lista las sesiones del año con su fecha, su tipo (ordinaria, extraordinaria, Junta de Gobierno si la fuente las mezcla) y su identificador, y `council show ID` da la sesión con su orden del día. El identificador tiene que ser estable y derivable de lo que publica la fuente, no un índice de posición.

**S7.** P-07 y §13: el orden del día y los acuerdos son información institucional pública, y este comando no la enriquece con nada: se sirve lo que la fuente publica, sin buscar personas, sin cruzar con otros datos y sin guardar cuerpos. Caché **en proceso**, como el resto.

**S8.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S9.** AGENTS.md §5.1, restricciones duras que este comando toca, verbatim: «Cada fuente vive en un solo paquete»; «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S10.** Códigos de §6.3: lista vacía → `0` con su `meta`; fuente caída → `5`; forma inesperada o PDF ilegible → `7`; sesión inexistente → `4`; uso → `2`.

**S11.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». El alias `pleno` ya tiene fila en el índice (atajo del grupo AYUNTAMIENTO Y DINERO PÚBLICO) y entrada en `docs/feature-map.md`: se actualiza. Informe de review en `odd/reviews/PLENO-01.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S4, S9 | Paquete de la fuente: listado de sesiones y su PDF, con `httpx` y su caché de 6 h; la fila legal anotada con lo que se lea | `internal/source/pleno/`, `docs/legal.md` |
| T2 | S5, S6, S7 | Orden del día desde el PDF con `pdftext`, identificador estable, sin inventar puntos | `internal/source/pleno/` |
| T3 | S6, S8, S10 | Caso de uso `App.Council` y el cuerpo de `council`/`pleno` con sus tres modos y `--year`, `--limit`, `--json`, `--jsonl`, `--refresh`, `--offline` | `internal/app/`, `internal/cli/` |
| T4 | S8, S9, S11 | Render legible, `schemas/`, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = d7bae04): ola 4 cerrada — TUI-01, OPO-02, OPO-03, PUB-02 (reencuadrado), PUB-03, PUB-04 y OPO-04 (el cruce). `pleno` sigue como stub. `internal/pdftext` existe (NORM-02) y `testdata/publicaciones/pleno/` trae capturas finas: portada, una noticia y las cabeceras de la página del pleno.
- **L3** (riesgo conocido al abrir): como en PUB-02, puede que las capturas no fijen la forma del listado. La tarea manda parar y reportar en ese caso; no se adivina un parser.
