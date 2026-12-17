# D-01 · Comandos en inglés con alias en español, salida en español

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El proyecto se sirve a dos públicos: personas de Alicante (que leen castellano y
valenciano) y agentes (que consumen JSON estable). El patrón ya funcionaba en el
proyecto hermano trafico-cli. La ayuda y el índice de la TUI se muestran en
español (AGENTS.md §2: «salida legible en español»).

## Decisión

Comandos en inglés con alias en español, como trafico-cli; salida en español.

## Consecuencias

- Todo comando visible se define en `internal/cli/commands.go` con `name` en
  inglés y `aliases` en español (`appointments`/`cita`, `procedures`/`tramites`,
  `deadline`/`plazo`, `sports`/`deportes`, `report-issue`/`aviso`).
- Los textos cortos (`short`) y toda la salida legible van en español; el
  contrato para agentes es `--json`.
- Los nombres del índice de la TUI son los alias en español y los comandos en
  inglés funcionan igual (lo que espera el grupo del índice de AGENTS.md §5.1 y
  la ayuda de `internal/cli`).
- Los grupos del índice también van en español (CITAS Y TRÁMITES, CIUDAD, …)
  según el Feature Map de `docs/feature-map.md`.
