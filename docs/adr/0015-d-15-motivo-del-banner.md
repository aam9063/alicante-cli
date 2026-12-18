# D-15 · Motivo del banner: mosaico de la Explanada y Benacantil de noche, dibujo propio

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

La TUI abre con un banner ASCII generado desde un dibujo. Se necesita un motivo
propio y reconocible de la ciudad, y distinto del de alc-connect (que usa la
Senyera, el castillo, la playa con palmeras, la uva y el turrón). No se parte de
fotos ni de obras de terceros.

## Decisión

Mosaico de la Explanada y Benacantil de noche, dibujo propio. Distinto del de
alc-connect.

## Consecuencias

- El dibujo es `assets/banner/banner.png` y se pasa por `tools/img2blocks.go`
  para generarlo en bloques: `go generate ./internal/tui` regenera
  `internal/tui/banner_gen.go` desde el PNG.
- Los ficheros de la TUI son `internal/tui/banner.go`, `internal/tui/banner_gen.go`
  y `internal/tui/banner_test.go`; el test `TestBannerSpellsTheName` fija que las
  letras del banner digan `ALICANTE-CLI`.
- El banner y el color solo salen con terminal en stdin y stdout; nunca con
  `--json`, en tubería o en CI; `NO_COLOR` y `ALICANTE_NO_BANNER` se respetan
  (AGENTS.md §5.1).
- Herramientas auxiliares propias: `tools/drawbanner` y `tools/tuipreview`
  para mirarlo en 80x24 y 120x40.
