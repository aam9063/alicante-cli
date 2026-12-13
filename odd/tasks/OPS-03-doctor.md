# OPS-03 · `doctor`: el diagnóstico de la instalación

Rama: `al/ops-03-doctor` · Utilidad de la Ola 8 (fila del índice desde UX-02)

## Specs

**S1.** ARRANQUE §5.1, verbatim: «| `air [--station]` / `beaches` | `aire`, `playas` | Ola 6 |» no aplica; la fila es «| `search` / `watch` / `doctor` … | Diagnóstico: fuentes, Cl@ve, caché y esquemas |»: el diagnóstico es **local** y cubre esas cuatro cosas.

**S2.** AGENTS.md §5.1, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Ningún test de PR toca la red»; «La salida de cada comando valida contra su JSON Schema»; «stdout solo lleva el resultado; diagnóstico a stderr».

**S3.** **Nada de red.** Un diagnóstico que consulta las fuentes para decir si responden es una petición de más por cada `doctor`, y contradice P-06. Las fuentes y Cl@ve salen como **`unchecked`** con la forma de usarlas: los comandos ya dicen su frescura en `meta`.

**S4.** Lo que comprueba, y solo eso: la versión y el binario (`runtime`), la configuración (existencia y, si existe, idioma, cachés propias y vigilancias guardadas), los perfiles de cita, la base local, la carpeta de caché y los **esquemas** que el binario lleva (el paquete `schemas` de OPS-02). Un fichero que no existe todavía es `missing`, no un error: los valores por defecto rigen.

**S5.** La salida legible agrupa por estado en el orden en que se lee lo que importa —problemas, lo que falta, lo no comprobado y lo correcto— y una línea por comprobación. La salida `--json` es el sobre de §6.1 con `schemas/doctor.json`.

**S6.** §9 lista `doctor` entre las herramientas MCP de lectura: se registra con `readOnlyHint: true` y sin argumentos.

**S7.** §6.1/§6.2: `doctor` es un comando de datos (no un documento como `schema`), así que lleva sobre, `--json` y `--jsonl` excluyentes, y golden de texto y de JSON.

**S8.** Informe de review en `odd/reviews/OPS-03.md` con `## Veredicto` y `## Hallazgos`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S1, S3, S4 | Caso de uso `App.Doctor` con las comprobaciones locales | `internal/app/` |
| T2 | S5, S7 | Cuerpo de la fila, render por grupos, sobre y JSONL | `internal/cli/` |
| T3 | S5, S6, S7 | Esquema, goldens, herramienta MCP y fila del Feature Map | `schemas/`, `internal/mcp/`, `docs/feature-map.md` |
| T4 | S8 | Verificación con el binario, revisión e informe | `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «vale vale. no, quiero que esté todo bien armado y completo. o todo o nada.» `doctor` es el otro comando que la release no puede dejar en stub: es lo primero que abre quien tiene un problema.
- **L2** (estado al abrir la tarea, `dev` = d08b4e6): OPS-02 (`schema`) mergeado; `doctor` seguía siendo stub y el registro MCP lo listaba como pendiente «sin caso de uso en internal/app».
- **L3** (decisión): el diagnóstico no hace red. Cl@ve y las fuentes salen `unchecked` con su explicación, porque comprobarlas exige red y el valor de `doctor` es decir la verdad sobre lo local sin efectos colaterales.
