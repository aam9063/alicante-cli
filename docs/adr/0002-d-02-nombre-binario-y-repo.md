# D-02 · Nombre del binario y del repo: `alicante` y `aam9063/alicante-cli`

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El proyecto necesitaba un nombre propio y reconocible de la ciudad, distinto de
otros proyectos de la misma familia. La alternativa descartada era `alacant`.

## Decisión

`alicante` y `aam9063/alicante-cli` (alternativa: `alacant`).

## Consecuencias

- El punto de entrada es `cmd/alicante` y el binario que produce `make build`
  es `bin/alicante`.
- El módulo Go se declara en `go.mod` como
  `module github.com/aam9063/alicante-cli`; todos los imports internos
  (`internal/cli`, `internal/app`, `internal/source/*`, …) cuelgan de esa ruta.
- Toda la documentación (`AGENTS.md`, `docs/feature-map.md`, `docs/legal.md`)
  se refiere al binario como `alicante`.
