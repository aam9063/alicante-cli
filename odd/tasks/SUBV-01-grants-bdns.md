# SUBV-01 · `grants [--open]` (convocatorias del Ayuntamiento en BDNS)

Rama: `al/subv-01` · Ola 5 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `grants [--open]` | `subvenciones` | Convocatorias en BDNS |». Alias de primer nivel: `subvenciones`.

**S2.** ARRANQUE §15, Ola 5, verbatim: «| SUBV-01 | `grants` desde BDNS |».

**S3.** La fila legal de **EXT-BDNS** nombra el paquete `internal/source/bdns/` y dice «pendiente» en lectura y «Condiciones de reutilización pendientes»: **P-12 manda leer el aviso legal y el `robots.txt` en origen y anotarlos antes de escribir el paquete**, con fecha. **No se toca la firma.**

**S4.** **La forma de la fuente ya está comprobada** (2026-12-12) y no hace falta adivinarla: `infosubvenciones.es` es una SPA y sus datos salen de un API JSON **sin autenticación**:

```
GET https://www.infosubvenciones.es/bdnstrans/api/convocatorias/busqueda?vpd=GE&page=0&pageSize=N
Accept: application/json  → 200
```

La respuesta trae `content[]`, `totalElements`, `totalPages`, `pageable`, `last`, `number`. Cada elemento de `content` trae, al menos: `id`, `numeroConvocatoria`, `descripcion`, `fechaRecepcion`, `nivel1` (`LOCAL`), `nivel2` (municipio, p. ej. `ALMORADÍ`) y `nivel3` (órgano, p. ej. `AYUNTAMIENTO DE ALMORADÍ`). Se autoriza **una lectura en vivo acotada** más (una petición por recurso) para fijar el detalle de una convocatoria y la paginación, con el `User-Agent` de `httpx`, y la respuesta guardada **anonimizada** en `testdata/bdns/` con sus cabeceras. Si algo no cuadra, para y reporta.

**S5.** El emisor es el **Ayuntamiento de Alicante y sus organismos**, filtrado por `nivel2`/`nivel3` (el municipio y el órgano que la fuente publica), **nunca por parecido del título**. Un municipio distinto de la provincia no entra, y eso se pinza con un test que falle si el criterio se afloja.

**S6.** Cada convocatoria lleva lo que publica la fuente: código BDNS (`numeroConvocatoria` e `id`), título (`descripcion`), órgano, fechas de recepción y, si el detalle las trae, el plazo de solicitud, el importe y la URL del anuncio o del extracto. **Nada se calcula y nada se deduce**: un campo que la fuente no publica no aparece inventado (P-04). `--open` filtra por el plazo que la fuente publica; si la fuente no lo da, `--open` lo dice en `meta.notice` en vez de inventar una apertura.

**S7.** Códigos de §6.3: lista vacía → `0` con su `meta`; fuente caída → `5`; forma inesperada → `7` con la issue prellenada; uso → `2`. Caché en proceso.

**S8.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.» El esquema `schemas/grant.json` ya existe en el modelo: la salida valida contra él o contra uno propio si el modelo no alcanza; dilo en el informe.

**S9.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete»; «Solo `internal/httpx` importa `net/http`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S10.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/SUBV-01.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S4 | Lectura en vivo acotada (detalle y paginación), captura anonimizada y fila legal anotada | `testdata/bdns/`, `docs/legal.md` |
| T2 | S4, S5, S6 | Paquete de la fuente: búsqueda paginada, criterio de emisor por municipio/órgano, forma de la convocatoria con lo que publica | `internal/source/bdns/` |
| T3 | S5, S6, S7 | Caso de uso `App.Grants` y cuerpo de `grants`/`subvenciones` con `--open` y las comunes | `internal/app/`, `internal/cli/` |
| T4 | S8, S9, S10 | Render legible, esquema, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = ace954c): ola 4 cerrada, ola 5 con CONT-01/TRIB-01/TRIB-02, MCP-01/02/03 y TUI-01/02 mergeados. `subvenciones` sigue como stub y `internal/source/bdns/` no existe.
- **L3** (por qué se desbloquea ahora): la tarea estaba esperando captura, pero una comprobación del 2026-12-12 encontró el API JSON de la SPA sin autenticación. Con eso, la lectura en vivo acotada basta y no hace falta que el propietario capture nada.
