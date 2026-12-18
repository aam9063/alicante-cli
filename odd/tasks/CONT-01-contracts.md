# CONT-01 · `contracts` desde la sindicación ATOM de PLACSP

Rama: `al/cont-01` · Ola 5 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §5.1, tabla de comandos, verbatim: «| `contracts [--open] [--min-budget] [--type]` | `contratos` | Licitaciones del Ayuntamiento en PLACSP |». Alias de primer nivel: `contratos`.

**S2.** ARRANQUE §15, Ola 5, verbatim: «| CONT-01 | `contracts` desde la sindicación ATOM de PLACSP |».

**S3.** ARRANQUE §2, fila de la fuente: «EXT-PLACSP | Plataforma de Contratación del Sector Público», y el paquete que nombra la fila legal es `internal/source/placsp/`. **P-12: la fila legal dice, en esta misma fila, que las condiciones de reutilización de Hacienda están «pendiente de leer (§13)» y que el `robots.txt` está pendiente.** Antes de escribir el paquete hay que leerlas en origen y anotarlas en la fila, con fecha. **No se toca la firma.**

**S4.** **No hay ni una captura de PLACSP en el repositorio** (`testdata/publicaciones/` tiene `boe`, `bop`, `dogv`, `pleno`). Esta tarea **autoriza una lectura en vivo acotada** para fijar la forma: como mucho una petición por recurso, identificándose en el `User-Agent` que ya pone `httpx`, y guardando la respuesta **anonimizada** en `testdata/publicaciones/placsp/` con sus cabeceras. Está prohibido rastrear el portal, pedir listados paginados en bucle o descargar los pliegos. Si el recurso exige identificación, devuelve 403 o una página anti-bot, **para y reporta**: no se inventa la forma.

**S5.** El emisor son **el Ayuntamiento de Alicante y sus organismos autónomos, por código DIR3**, no por parecido de nombre. SPIKE-08 dejó documentado el órgano del Ayuntamiento en `docs/spikes/`; si el código no está allí, se deriva de la propia sindicación (el feed lo publica) y se **dice** en el informe y en la fila legal. Un contrato de otro órgano no entra, y eso se pinza con un test que falle si el criterio se afloja.

**S6.** Cada licitación lleva: identificador del expediente, título, órgano, tipo de contrato, presupuesto de licitación (con su importe y su moneda tal como los publica la fuente), estado, fechas de publicación y de plazo, y la URL del anuncio. **Nada de pliegos ni de cuerpos**: se enlaza, no se descarga.

**S7.** Banderas: `--open` (solo lo que está en plazo), `--min-budget` (importe mínimo, comparado sobre el presupuesto de licitación), `--type` (el vocabulario real de la fuente, no uno inventado) y las comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--refresh`, `--offline`). Un filtro que no venga del origen se aplica sobre lo leído y `meta.notice` lo dice.

**S8.** P-07 y §13: la fila legal avisa de que las licitaciones y adjudicaciones nombran **adjudicatarios**. Son datos de contratación pública, no de una notificación personal: se sirven tal como los publica la fuente, al vuelo, sin enriquecerlos y **sin guardarlos** en base local ni caché persistente.

**S9.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S10.** AGENTS.md §5.1, restricciones duras que este comando toca, verbatim: «Cada fuente vive en un solo paquete»; «Solo `internal/httpx` importa `net/http`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S11.** Códigos de §6.3: lista vacía → `0` con su `meta`; fuente caída → `5`; forma inesperada del feed → `7` con la issue prellenada; uso → `2`. La caché de `contracts` es de 6 h (§7.2).

**S12.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/CONT-01.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S4, S5 | Lectura en vivo acotada del feed, captura anonimizada con sus cabeceras, y la fila legal anotada (condiciones de reutilización, `robots.txt`, emisor por DIR3) | `testdata/publicaciones/placsp/`, `docs/legal.md` |
| T2 | S5, S6, S8 | Paquete de la fuente: sindicación ATOM, criterio de órgano por DIR3, forma de la licitación, sin pliegos y sin escrituras | `internal/source/placsp/` |
| T3 | S6, S7, S11 | Caso de uso `App.Contracts` y cuerpo de `contracts`/`contratos` con `--open`, `--min-budget`, `--type` y las comunes; códigos de salida | `internal/app/`, `internal/cli/` |
| T4 | S9, S10, S12 | Render legible, `schemas/`, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = e8b9b9b): ola 4 cerrada (TUI-01, OPO-02..04, PUB-02..04, PLENO-01). `contracts`/`contratos` sigue como stub. **No hay capturas de PLACSP**, y la fila legal pide leer las condiciones y el `robots.txt` antes de escribir el paquete.
- **L5** (captura disponible, 2026-12-12): el propietario aportó el feed en `testdata/publicaciones/placsp/licitacionesPerfilesContratanteCompleto3.atom.txt` (3,8 MB, **139 entradas** Atom/CODICE, XML con valores en línea aparte). Lo que muestra: `schemeName="DIR3"` con códigos de otros órganos y **ninguna entrada del Ayuntamiento de Alicante en esa página** (el canal sirve las más recientes); los estados y los tipos vienen en CODICE (`ContractFolderStatusCode`, `ProcurementProject/TypeCode`). Consecuencia para T2: el parser se pinza contra la forma real; el criterio de emisor se pinza con una entrada **derivada** de la captura (un solo `DIR3` cambiado a `L01030149`), comentada como derivación, igual que se hizo en PUB-04. La cabecera del feed trae un correo institucional: se anonimiza para `scan_pii`.

- **L4** (dónde está el feed, verificado en fuentes independientes): el canal de sindicación que publica las licitaciones de los perfiles del contratante es **`https://contrataciondelestado.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom`** (canal `sindicacion_643`, ficheros de 500 entradas encadenados con `rel="next"`, actualización diaria). Lo documenta la especificación oficial *Mecanismos de Sindicación de la Plataforma de Contratación del Sector Público* (`https://contrataciondelsectorpublico.gob.es/datosabiertos/especificacion-sindicacion.pdf`, v1.10, 17-09-2024) y lo citan dos guías técnicas con la URL literal. La forma de una entrada es CODICE: `cac-place-ext:ContractFolderStatus` con `cbc:ContractFolderID` (expediente), `cbc:ContractFolderStatusCode` (PRE, PUB, EV, ADJ, RES, ANUL), `cac:LocatedContractingParty` (con **DIR3**), `cac:ProcurementProject` (`Name`, `TypeCode` 1 suministros / 2 servicios / 3 obras) y `cac:BudgetAmount` (`TaxExclusiveAmount`, `TotalAmount`). Con una captura de ese fichero, T2–T4 se implementan sin adivinar nada.
- **L3** (por qué esta tarea puede leer en vivo): sin captura no hay forma de fijar el parser, y fingirla sería peor. Se acota a una petición por recurso, con captura anonimizada versionada, y si el portal bloquea, se para.
- **L6** (copia completa del canal, 2026-12-12): el propietario volvió a descargar el feed: la página venía **completa** (14 MB, **476 entradas**), es la misma página del canal que la primera copia (mismo `updated` 2026-12-11T20:25:53.571+01:00 y mismo `rel="next"`) y con el texto en UTF-8 limpio (sin la doble codificación de la primera). Trae **una entrada real del Ayuntamiento**: `69/26`, «Junta de Gobierno Local del Ayuntamiento de Alicante», `42510.69 EUR` sin impuestos en el resumen (`TotalAmount` `46761.76 EUR`, que es lo que el parser sirve como presupuesto), estado `RES`, publicado 2026-12-11, DIR3 `L01030149`, dos lotes adjudicados a una empresa. Consecuencia: la entrada **derivada** se quitó de la fixture junto con su comentario, el criterio de emisor (S5) se pinza ahora con bytes reales, y los teléfonos, el fax y el correo de la entrada se ocultan con los tokens de `scan_pii` (el nombre y el NIF del adjudicatario, datos de contratación pública, quedan como los publica el canal). Sigue sin versionarse el fichero crudo.
