# TRIB-01 · `taxes calendar`

Rama: `al/trib-01` · Ola 5 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `taxes calendar [--year]` | `tributos calendario` | Periodos de pago voluntario |». Alias de primer nivel: `tributos`, con el subcomando `calendario`.

**S2.** ARRANQUE §15, Ola 5, verbatim: «| TRIB-01 | `taxes calendar` |».

**S3.** ARRANQUE §2 y fila legal: la fuente es SRC-TRIB, «Calendario del contribuyente», en `https://www.alicante.es/es/contenidos/calendario-del-contribuyente`, y el paquete que nombra la fila es `internal/source/tributos/`. La fila está firmada con «aviso legal del portal: pendiente de fijar» y `robots.txt` «pendiente»: **P-12 manda leerlos en origen y anotarlos antes de escribir el paquete**, con fecha. **No se toca la firma.** El portal responde (301 → 200, comprobado el 2026-12-12).

**S4.** **No hay captura de esta fuente en el repositorio.** Se autoriza una **lectura en vivo acotada** para fijar la forma: una petición por página, con el `User-Agent` de `httpx`, y la respuesta guardada **anonimizada** en `testdata/tributos/` con sus cabeceras. Si la página no existe, cambia de forma o el portal bloquea, **para y reporta**; no se inventa la forma.

**S5.** El comando sirve los **periodos de pago voluntario** que publica el Ayuntamiento: por tributo (IBI, IVTM, IAE, vados, tasa de residuos/basura y lo que la página publique de verdad), con su periodo y sus fechas **tal como las publica la fuente**, más el enlace a la página. `--year` selecciona el año si la fuente publica más de uno; si solo hay el vigente, se dice en `meta.notice`. **Este comando no calcula vencimientos ni desplaza fechas por festivos**: eso es PLZ-01. Si la fuente no publica un año pedido, es lista vacía con su `meta`, no un error.

**S6.** Códigos de §6.3: lista vacía → `0` con su `meta`; fuente caída → `5`; forma inesperada → `7` con la issue prellenada; uso → `2`. Caché en proceso con el TTL de §7.2.

**S7.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S8.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete»; «Solo `internal/httpx` importa `net/http`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S9.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/TRIB-01.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S4, S8 | Lectura en vivo acotada, captura anonimizada con cabeceras y fila legal anotada (aviso legal, `robots.txt`) | `testdata/tributos/`, `docs/legal.md` |
| T2 | S5 | Paquete de la fuente: tributos con sus periodos y fechas tal como se publican; sin calcular vencimientos | `internal/source/tributos/` |
| T3 | S5, S6 | Caso de uso `App.TaxesCalendar` y cuerpo de `taxes calendar` / `tributos calendario` con `--year` y las comunes | `internal/app/`, `internal/cli/` |
| T4 | S7, S8, S9 | Render legible, `schemas/`, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 3a51613): ola 4 cerrada y CONT-01 mergeado. `tributos` sigue como stub. La fila legal pide leer aviso legal y `robots.txt` antes de escribir el paquete; no hay capturas.
- **L3** (por qué esta tarea y no SRC-01): el portal de datos abiertos municipal **no fue alcanzable** en SPIKE-06 (timeout TCP en cinco intentos) y `datos.gob.es` responde con anti-bot, así que SRC-01 queda esperando captura. El sitio del Ayuntamiento sí responde, y esta fuente vive ahí.
