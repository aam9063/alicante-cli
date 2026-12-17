# D-17 · Nombre del subcomando: `procedures do` con alias `tramitar`

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El modo tramitar necesita un hueco en la superficie de comandos coherente con
D-01 (comandos en inglés con alias en español). La alternativa descartada era
`tramitar` como comando de primer nivel en inglés `file`.

## Decisión

`procedures do` con alias `tramitar` (alternativa: `tramitar` como comando de
primer nivel en inglés `file`).

## Consecuencias

- El registro de comandos de `internal/cli/commands.go` define `procedures`
  (alias `tramites`, grupo CITAS Y TRÁMITES) y su subcomando `do`
  (alias `tramitar`), con descripción corta en español: «Hacer un trámite con
  navegador (tú te identificas y firmas)».
- `internal/cli/do.go` implementa `procedures do` (lista y sesión) y es el único
  camino de la CLI hacia `internal/tramitar` + `internal/browser` (D-07, D-14).
- `internal/cli/procedures.go` lleva el cuerpo del grupo `procedures`
  (catálogo y fichas, lectura).
- En MCP, las herramientas correspondientes se llaman `tramitar_*` (D-16); el
  nombre del comando y el de las herramientas se citan así en
  `docs/feature-map.md`.
