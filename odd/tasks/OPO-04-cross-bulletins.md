# OPO-04 · cruce de una convocatoria con edictos, BOP, BOE y DOGV

Rama: `al/opo-04-cross` · Ola 4 de ARRANQUE §15 · **arranca cuando PUB-04 esté mergeado** (comparte la raíz de composición con el boletín)

## Specs

**S1.** ARRANQUE §15, Ola 4, verbatim: «| OPO-04 | Cruce con edictos, BOP, BOE y DOGV para cada convocatoria |».

**S2.** El cruce es de **lectura** y no inventa: cada coincidencia que se muestre tiene que poder explicarse —por identificador (signatura, referencia, número de boletín) o por título normalizado— y la salida dice **cómo** casó. Un parecido de título que no llega al umbral no es una coincidencia; es silencio. Nada de «quizá».

**S3.** **BOP**: por la decisión del propietario del 2026-12-11 (fila EXT-BOP de `docs/legal.md`, PR 49) se permiten peticiones puntuales a URLs conocidas y **nunca** el rastreo ni el listado. Así que el cruce usa **los enlaces que la ficha de la convocatoria ya publica** hacia el BOP (están en `testdata/oposiciones/ficha/` y en las capturas de bolsas): se clasifican y se muestran con su fecha y su referencia. No se pide nada al BOP.

**S4.** **BOE y DOGV**: se buscan por el camino que cada uno permite —el sumario del BOE por fecha y el listado del DOGV por fecha, con los criterios de emisor que ya tienen sus paquetes (PUB-03, PUB-04)— y se casan con la convocatoria por título normalizado y por identificador cuando la ficha lo trae. No se duplica el parseo de esos boletines: se usan sus casos de uso.

**S5.** **Edictos**: se busca en el tablón del Ayuntamiento por el identificador de la convocatoria (año y número) y por título, sobre lo que ya sirve `notices`. P-07 sigue en pie: se muestran al vuelo, no se indexan.

**S6.** **Una fuente caída no rompe el cruce.** Si el BOE, el DOGV o los edictos no responden, el cruce informa qué parte no se pudo comprobar en `meta.notice` y sigue con las demás; el código de salida es `0` si la ficha se pudo leer y decir eso. Solo si la ficha de la convocatoria falla el comando falla con el código de §6.3 que corresponda.

**S7.** «Para cada convocatoria»: el caso de uso acepta una convocatoria (`YEAR/NCONV`) y también el modo lote acotado (`--open`, `--year`), con el mismo `--limit` que el resto. Un lote grande no puede convertirse en decenas de peticiones a un boletín: el tope se dice en `meta.notice`.

**S8.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.» Aquí la forma natural es una bandera del comando que ya existe —`jobs show YEAR/NCONV --cross`— o un subcomando si el render no cabe; se elige una y se dice por qué en el informe.

**S9.** AGENTS.md §5.1, restricciones duras que este comando toca, verbatim: «Cada fuente vive en un solo paquete»; «Solo `internal/httpx` importa `net/http`»; «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Ningún test de PR toca la red».

**S10.** Códigos de §6.3: ficha ilegible → el que corresponda; fuentes del cruce caídas → `0` con el aviso de qué no se comprobó (S6); uso → `2`.

**S11.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/OPO-04.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S2, S3 | Clasificar los enlaces a boletines que trae la ficha de una convocatoria (BOP, BOE, DOGV) con su fecha y su referencia, sin pedir nada al BOP | `internal/source/oposiciones/`, `internal/app/` |
| T2 | S4, S5, S6 | Cruce con BOE, DOGV y edictos por identificador y por título normalizado, con la degradación por fuente caída | `internal/app/` |
| T3 | S7, S8 | La bandera o el subcomando, el modo lote acotado y su `meta.notice` | `internal/cli/` |
| T4 | S9, S11 | Render legible, esquema, goldens de texto y JSON, y la fila del Feature Map | `internal/cli/`, `schemas/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 7b51d22 + PUB-04 en PR 51): `jobs show` (OPO-02) lee la ficha y sus documentos; `bulletin boe` (PUB-03) y `bulletin dogv` (PUB-04) listan sus boletines; `bulletin bop` no lista por la decisión del propietario y solo enlaza lo que el Ayuntamiento publica. Las fichas capturadas ya traen 4-5 enlaces a `dip-alicante.es` y `boe.es`, que es la materia prima del cruce.
