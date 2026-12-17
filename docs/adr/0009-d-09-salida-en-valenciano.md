# D-09 · Salida en valenciano: `--lang va` en la v1.1

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

La web municipal ya publica versión `/va/`, así que el valenciano es material de
primera mano y no una traducción inventada. La salida legible del CLI es
castellana por defecto (D-01).

## Decisión

`--lang va` en la v1.1; la web municipal ya tiene versión `/va/`.

## Consecuencias

- El flag global `--lang` (`es|va`, por defecto `es`) está registrado en
  `internal/cli/cli.go` como parte de la superficie común de comandos, y el
  Feature Map lo lista entre los flags comunes.
- Los comprobadores y golden files de `internal/cli` y `internal/tui` siguen
  asumiendo castellano como idioma por defecto; una pantalla o salida en
  valenciano tiene que seguir validando contra su esquema de `schemas/`.
- Un tramo de fuente que sirva valenciano debe salir de la captura `/va/`
  documentada en `docs/sources.md` (cuando esa sección exista), nunca de una
  traducción propia.
