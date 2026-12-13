# OPS-02 · `schema`: los esquemas del contrato, desde el binario

Rama: `al/ops-02-schema` · Utilidad de la Ola 8 (la fila existe en el índice desde UX-02)

## Specs

**S1.** ARRANQUE §6.2, verbatim: «`alicante schema <nombre>` imprime el JSON Schema. Los tests validan la salida real contra él.»

**S2.** ARRANQUE §5.1, verbatim: «| `schema NAME` / `skills` / `mcp [--http] [--bind] [--token] [--allow-tramitar]` / `tui` / `version` | | Agentes y utilidades. El transporte HTTP es el de trafico-cli (loopback por defecto, token obligatorio fuera de loopback) |». `NAME` es obligatorio en la forma documentada.

**S3.** ARRANQUE §6.1, verbatim: «Toda respuesta» es el sobre `{"schema_version","data","meta"}`; §6.2 es la excepción documentada: `schema` imprime **el esquema**, no un sobre. La salida es por tanto JSON directo, y `--json`/`--jsonl` no cambian nada (el documento ya es JSON): se aceptan y el resultado es idéntico, porque rechazarlos sería una trampa para el agente que los pasa por costumbre.

**S4.** El binario lleva sus esquemas **dentro**: `schemas/` sigue siendo la fuente de verdad del repositorio (AGENTS.md §8.3) y el paquete `schemas` la embebe con `go:embed`, así que `alicante schema beach` funciona sin red, sin ficheros a mano y en la misma versión que el binario. No hay copia: el fichero que se sirve es el que se versiona.

**S5.** Un nombre desconocido es **error de uso (código 2)** que lista los nombres disponibles; sin argumento, lo mismo (S2: `NAME` es obligatorio). La lista sale de los ficheros embebidos, ordenada.

**S6.** AGENTS.md §5.1, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «stdout solo lleva el resultado; diagnóstico a stderr».

**S7.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.» `schema` no lee ninguna fuente y no va en MCP (§9 no lo lista).

**S8.** Informe de review en `odd/reviews/OPS-02.md` con `## Veredicto` y `## Hallazgos`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S4 | Embeber `schemas/*.json` desde el propio directorio del contrato | `schemas/` |
| T2 | S1, S3, S5 | Caso de uso `App.Schema(name)` y cuerpo de la fila, con la lista de nombres | `internal/app/`, `internal/cli/` |
| T3 | S6, S7 | Goldens, fila del Feature Map y verificación con el binario | `internal/cli/`, `docs/feature-map.md` |
| T4 | S8 | Revisión e informe | `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «vale vale. no, quiero que esté todo bien armado y completo. o todo o nada.» Y, antes: «¿qué nos queda para poder yo mergear a main y hacer la release?» — `schema` es uno de los dos comandos que la release no puede dejar en stub, porque es la cara del contrato JSON del producto.
- **L2** (estado al abrir la tarea, `dev` = 1a202c8): AGENT-01, WATCH-01/02, SPIKE-07 y ENV-02 mergeados; la fila `schema` sigue siendo un stub del registro de UX-02.
- **L3** (decisión de empaquetado): los esquemas viven en `schemas/` (AGENTS.md §8.3) y el paquete `schemas` del mismo directorio los embebe con `go:embed`. Es la única forma de que el binario sirva exactamente el fichero versionado sin una copia que se desincronice ni un `go:generate` que haya que acordarse de correr.
