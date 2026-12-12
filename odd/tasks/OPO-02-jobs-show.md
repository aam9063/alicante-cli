# OPO-02 · `jobs show` con documentos e historial observado

Rama: `al/opo-02` · Ola 4 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `jobs show YEAR/NCONV` | | Ficha, documentos y estado, con historial de estados visto por nosotros |».

**S2.** ARRANQUE §15, Ola 4, verbatim: «| OPO-02 | `jobs show` con documentos e historial observado |».

**S3.** ARRANQUE §5.4, verbatim: «- Estado de una oposición: `alicante jobs show 2025/34 --json`». Ese es el contrato de invocación: dos números separados por `/`, sin flags para identificarla.

**S4.** Hechos observados de SPIKE-04, ya fijados por OPO-01 en `odd/tasks/OPO-01-jobs-list.md` S8: la clave de una convocatoria es el triple `(anyo, nconv, idconv)` porque **`idconv` se reutiliza entre años**; las cabeceras de sección no casan con sus entradas y están truncadas a 60 caracteres; el vocabulario de estados es una lista cerrada de ocho cadenas, con la errata de la fuente «Fecha primer exámen»; las capturas están en `testdata/oposiciones/`. La ficha de una convocatoria es una página del mismo sitio `w3.alicante.es/rrhh/oposiciones/`.

**S5.** «Historial observado» significa lo que dice: lo que **este CLI ha visto** cambiar, no la historia oficial de la fuente. Cada entrada del historial lleva la fecha en que se observó el estado, y la salida no puede presentar el historial como un dato publicado por el Ayuntamiento. Si no hay observaciones previas, el historial trae solo el estado de la lectura actual, y el comando lo dice; no se rellena con estados inventados ni se deduce del orden de los documentos.

**S6.** Documentos de la ficha (§4, `model.DocumentRef`): título y URL. Este comando **no descarga documentos** ni convierte PDF: solo lista lo que la ficha enlaza. P-07 sigue en pie: nada de datos personales de terceros, y los nombres de personas que aparezcan en una lista de resultados no se guardan ni se sirven.

**S7.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.» Copiar el patrón, no inventar estructura.

**S8.** AGENTS.md §5.1, restricciones duras que este comando toca: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF»; «Solo `internal/httpx` importa `net/http`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema; los golden files están al día»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S9.** Un identificador que no existe no puede parecer un éxito: sale con el código de ARRANQUE §6.3 para «no encontrado» y un mensaje que diga qué se buscó y en qué sitio. Un identificador mal formado (sin `/`, o con partes no numéricas) sale con el código de uso. Ningún caso devuelve un objeto vacío con código 0.

**S10.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Y AGENTS.md §1, salida del bucle: informe de review en `odd/reviews/OPO-02.md`, porque el título del PR lleva el ID.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S1, S4, S8 | Fuente: leer la ficha de una convocatoria del sitio de oposiciones por el triple `(anyo, nconv, idconv)` y devolver `model.DocumentRef` y el estado con sus observaciones; captura real anonimizada en `testdata/oposiciones/` | `internal/source/oposiciones/` |
| T2 | S1, S3, S5 | Caso de uso `App.Job(ctx, JobQuery)`: resuelve `YEAR/NCONV` contra el listado, lee la ficha y arma el historial observado con fecha por entrada | `internal/app/` |
| T3 | S3, S9 | Comando `jobs show YEAR/NCONV` con `--json`, `--jsonl` y los comunes de §5.2; códigos de salida de §6.3; identificador mal formado y desconocido con sus mensajes | `internal/cli/jobs.go` |
| T4 | S5, S7, S8 | Render legible, `schemas/` y goldens de texto y JSON | `internal/cli/`, `schemas/` |
| T5 | S10 | Feature Map: subcomando, herramienta MCP pendiente, esquema y capturas de `jobs show` | `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = af22556): TUI-01 mergeado (PR 46). `jobs list` existe (OPO-01) con sus filtros; no hay `jobs show`, ni caso de uso `Job` en `internal/app`, ni lectura de fichas en `internal/source/oposiciones`.
