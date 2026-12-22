# Review fix/banner-explanada-mosaic

Revisión independiente de contexto limpio (agente distinto del escritor, otro
modelo, solo lectura) del árbol de trabajo contra `dev`, más la ronda de
correcciones que el escritor aplicó después.

## Alcance

El banner de la TUI pasa a ser el mosaico de la Explanada a todo el ancho: la
escena geométrica y su arte en bloques (`tools/drawbanner/banner`), el generador
(`tools/img2blocks.go`), la vista previa (`tools/tuipreview`), la línea de
separación bajo el nombre (`internal/tui/home.go`), tests, goldens y
documentación (D-15). El motivo lo eligió y aprobó el responsable.

## Verificación ejecutada

Por el revisor:

- `go test -count=1 -v ./internal/tui ./tools/...`: en verde. Puntos que no
  coinciden con la escena: 4,76 % (44 columnas), 4,68 % (66) y 3,59 % (88).
- `go vet` y `gofmt -l` sobre los mismos paquetes: sin avisos.
- Arte y PNG regenerados fuera del repositorio: idénticos a los del árbol.
- `scripts/lint_comments.sh`: OK.

Por el escritor, todas las partes de `make check` lanzadas por separado: `go
build`, `go vet`, `staticcheck`, `govulncheck`, `go test ./...`, `TestSmoke`,
`lint_comments`, `scan_pii` y su autotest, `check_legal`, `check_feature_map` y
`check_pdf_engine`, en verde.

## Hallazgos

1. **Bloqueante. El Feature Map describía el banner anterior** (rejillas,
   amplitud de la onda y dos tests que ya no existen). **Corregido.**
2. **Menor. El ADR 0015 decía que el arte sale del PNG**, cuando el PNG solo se
   valida. **Corregido.**
3. **Menor. `docs/ARRANQUE.md` hablaba de medias celdas y de un generador
   copiado de trafico-cli.** **Corregido** en las tres líneas. `AGENTS.md` (tabla
   de verificación y §5.2) tiene una redacción parecida: **no corregido**, queda
   a decisión del responsable.
4. **Detalle. Comentario mal cortado en `tools/tuipreview/render.go`.**
   **Corregido.**

Sin errores de código. `TestArtFollowsTheCurves` tiene poco margen a 44 columnas
(4,76 % con un límite del 5 %), pero el resultado es determinista.

## Veredicto

Apto para `dev` con las correcciones aplicadas.
