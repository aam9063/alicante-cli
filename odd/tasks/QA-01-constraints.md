# QA-01 · Restricciones duras: arquitectura, PII, comentarios, legal y feature map

Rama `al/qa-01-constraints`, worktree `C:/Users/alber/orca/alicante-cli-wt/qa-01-constraints`, base `dev`.
Dueño de superficie: `internal/archtest/`, `scripts/`, `testdata/pii/`, `Makefile`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| QA-01 | Restricciones duras de AGENTS.md §5.1: test de arquitectura, escáner de DNI en `testdata/`, test de herramientas MCP mutantes, `check_legal.sh`, `check_feature_map.sh`, `lint_comments.sh` | Cada check falla con un caso malo a propósito |»

**S2.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports)» y «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`» y «`cli`, `mcp` y `tui` solo hablan con `internal/app`» y «`internal/deadline` y `internal/model` no importan red, reloj global ni `os`».

**S3.** AGENTS.md §5.1, verbatim: «`testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check`».

**S4.** AGENTS.md §5.1, verbatim: «Comentarios que narran historia, chats o decisiones ("X dijo que nunca") están prohibidos. El contexto va en el PR o en un ADR. Permitidos: doc comments de Go, `// TODO(<ID>)` con ID del backlog, `//nolint` con motivo, avisos de formato de fuente con enlace a `docs/sources.md` | `scripts/lint_comments.sh`».

**S5.** AGENTS.md §5.1, verbatim: «Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh`».

**S6.** AGENTS.md §5.1, verbatim: «Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh`».

**S7.** AGENTS.md §5.1, verbatim: «Sin escapes de tipos: ni `interface{}`/`any` en modelos públicos, ni `//nolint` sin motivo, ni `unsafe` | `staticcheck` + `scripts/lint_comments.sh`».

**S8.** AGENTS.md §5.1, verbatim: «Sin `--allow-tramitar`, ninguna herramienta MCP es mutante (todas `readOnlyHint: true`); con él, solo aparecen las de tramitar; `book`/`cancel` de cita no se registran nunca; `tramitar_click` que presenta exige elicitation y no acepta un `confirm` del agente | `internal/mcp/registry_test.go`».

**S9.** ARRANQUE §10, verbatim: «| Arquitectura | Solo `httpx` importa `net/http`; solo `source/*` importa `httpx`; `cli`, `mcp` y `tui` solo hablan con `app` | Sí |»

**S10.** ARRANQUE §10, verbatim: «- **Capturas anonimizadas.** Edictos y boletines tienen nombres y documentos de terceros: `make fixtures-scrub` los sustituye antes de versionar, y un test falla si encuentra patrones de DNI/NIE en `testdata/`.»

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S1, S2, S9 | `internal/archtest`: un test por regla de imports (solo `httpx` importa `net/http`; solo `source/*` importa `httpx`; `cli`/`mcp`/`tui` solo `app`; `deadline` y `model` sin red, reloj global ni `os`), con un caso malo a propósito por regla que demuestre que el check puede fallar | pendiente |
| T2 | S1, S3, S10 | `scripts/scan_pii.sh`: DNI, NIE, teléfono y correo en `testdata/`, con fixtures sintéticos en `testdata/pii/` que demuestren que detecta y que no da falsos positivos con un DNI inventado válido | pendiente |
| T3 | S1, S4, S7 | `scripts/lint_comments.sh`: comentarios que narran historia, `//nolint` sin motivo, `// TODO` sin ID del backlog; permitidos doc comments, `// TODO(<ID>)`, `//nolint` con motivo y avisos de formato de fuente | pendiente |
| T4 | S1, S5 | `scripts/check_legal.sh`: un paquete en `internal/source/` sin fila firmada en `docs/legal.md` es un fallo; hoy no hay fuentes, así que el check pasa por vacío y el test del propio script demuestra el caso malo | pendiente |
| T5 | S1, S6 | `scripts/check_feature_map.sh`: cada comando visible de `alicante --help` tiene entrada en `docs/feature-map.md`; hoy el árbol de comandos existe (UX-02) y el fichero no, así que el script debe decir exactamente eso y el informe de la tarea fija el criterio | pendiente |
| T6 | S1 | Los cinco checks entran en `scripts/check.sh`, que sigue siendo la única fuente de verdad de «verde», y en la CI sin cambios de matriz | pendiente |

## Log

- **L1** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L2** (petición del humano, verbatim): «Vamos a empezar este proyecto. Dentro tienes los dos md para que los leas. Lo primero de todo crea la rama main y push al repo remoto y como default branch, sacas dev e igual al repo y a partir de ahi empiezas a trabajar»
- **L3** (decisión): QA-01 se ejecuta ahora porque ya existen los paquetes sobre los que escribe reglas (`config`, `errs`, `httpx`, `model`, `output`, `store`, `cli`). Su superficie (`internal/archtest/`, `scripts/`) no la toca ninguna unidad viva.
- **L4** (alcance de S8): el test de herramientas MCP mutantes **no se puede escribir todavía** porque `internal/mcp` no existe (llega en MCP-01). Se deja un `// TODO(MCP-01)` en el sitio donde vivirá y se dice en el informe; no se inventa un paquete MCP para poder cumplirlo.
- **L5** (restricción de esta unidad): `docs/legal.md` y `docs/feature-map.md` no existen todavía. Los checks tienen que fallar con un mensaje que diga qué falta y cómo se arregla, no pasar en silencio; y ninguno de los dos puede inventar filas ni firmas.
- **L6** (decisión del humano sobre dos checks en desacuerdo con el árbol real, tres puntos):
  - (a) `check_feature_map.sh` ya no puede leer `--help`: `internal/cli` sustituyó la ayuda de cobra por el índice agrupado de §5.4 (el golden lo prueba), así que «Available Commands:» nunca aparece y el script no extrae nada. El índice es el contrato: el check parsea los nombres de cada fila — incluidas las multi-comando (`24 bus · tram · parking · aire · playas`, `31 calle · objetos-perdidos · aviso`) y la fila HERRAMIENTAS sin número — y, además de exigir la entrada en `docs/feature-map.md`, exige que el nombre se ejecute: `alicante <nombre>` no puede responder «Comando desconocido» (P-14).
  - (b) La regla «cli/mcp/tui solo hablan con app» era demasiado ancha: `internal/cli` importa `internal/errs` e `internal/output`, que son contrato de salida, no capa de datos. La regla prohíbe la capa de datos (`internal/source/...`, `internal/httpx`, `internal/store`) y permite `internal/app` más los paquetes de contrato (`errs`, `output`, `config`, `model`, `filter`, `deadline`) y la librería estándar.
  - (c) La pureza de `model`/`deadline` marcaba `time.Date`, que construye una fecha a partir de componentes y no lee el reloj. Prohibidos: `time.Now`, `time.Since`, `time.Until`, el paquete `os` y cualquier paquete de red. Permitidos: `time.Date`, `time.Unix`, `time.Parse`, `time.LoadLocation` y el resto de la API pura de `time`.
