# TRIB-02 · `budget`

Rama: `al/trib-02` · Ola 5 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `budget [--year]` | `presupuesto` | Presupuesto, modificaciones de crédito, liquidación |». Alias de primer nivel: `presupuesto`.

**S2.** ARRANQUE §15, Ola 5, verbatim: «| TRIB-02 | `budget` (presupuesto, modificaciones, liquidación) |».

**S3.** La fuente es **SRC-TRANSP**, «Portal de gobierno abierto `www.alicante.es/es/gobierno-abierto`», y el paquete que nombra la fila legal es `internal/source/transparencia/`. La fila está firmada con «aviso legal del portal: pendiente de fijar» y `robots.txt` «pendiente»: **P-12 manda leerlos y anotarlos antes de escribir el paquete**, con fecha. **No se toca la firma.** El portal responde (200, comprobado el 2026-12-12) y el `robots.txt` de este host ya está leído para otras fuentes: se comprueba que sigue igual y se anota la fecha de esta lectura.

**S4.** **No hay capturas de esta fuente en el repositorio.** Se autoriza una **lectura en vivo acotada**: una petición por página, con el `User-Agent` de `httpx`, y la respuesta guardada **anonimizada** en `testdata/transparencia/` con sus cabeceras. Nada de rastrear el portal ni de bajar los PDF de los anexos si no hacen falta para la forma. Si la página del presupuesto no existe, cambió o bloquea, **para y reporta**: no se inventa.

**S5.** El comando sirve **lo que el portal publica del presupuesto del ejercicio**: el presupuesto (ingresos y gastos por capítulo, con sus importes y su moneda) y, si están en la misma página o enlazados desde ella, las **modificaciones de crédito** y la **liquidación** del ejercicio, cada uno con su fecha y el enlace al documento que lo publica. `--year` selecciona el ejercicio: si ese año no está publicado, es lista vacía con su `meta`, no un error.

**S6.** Nada se calcula: ni totales, ni desviaciones, ni porcentajes de ejecución. Si la fuente publica un total, se sirve; si no, no se deriva. Ni una cifra que no esté en el origen (P-04).

**S7.** Códigos de §6.3: lista vacía → `0` con su `meta`; fuente caída → `5`; forma inesperada → `7` con la issue prellenada; uso → `2`. Caché en proceso con el TTL de §7.2.

**S8.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S9.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete»; «Solo `internal/httpx` importa `net/http`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S10.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/TRIB-02.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S4 | Lectura en vivo acotada, captura anonimizada con cabeceras y fila legal anotada | `testdata/transparencia/`, `docs/legal.md` |
| T2 | S5, S6 | Paquete de la fuente: presupuesto, modificaciones y liquidación tal como se publican, sin calcular nada | `internal/source/transparencia/` |
| T3 | S5, S7 | Caso de uso `App.Budget` y cuerpo de `budget` / `presupuesto` con `--year` y las comunes | `internal/app/`, `internal/cli/` |
| T4 | S8, S9, S10 | Render legible, `schemas/`, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 530da17): ola 4 cerrada, CONT-01 y TRIB-01 mergeados. `presupuesto` sigue como stub. El portal de gobierno abierto responde; no hay capturas de él.
- **L3** (por qué esta tarea): de la ola 5 queda SRC-01, que está bloqueado (el portal de datos abiertos no es alcanzable) y SUBV-01, que probablemente necesite captura del propietario. Esta fuente vive en el sitio del Ayuntamiento, que responde.
