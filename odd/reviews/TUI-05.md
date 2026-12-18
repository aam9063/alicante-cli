# TUI-05 · review

Pantalla TUI de solo lectura para la fila `bolsas` (EMPLEO PÚBLICO, atajo 10):
`poolList` en `cmd/alicante/screens.go` lee `app.JobPools` con `Limit: listLimit`
y renderiza los mismos hechos que la salida legible del CLI: cabecera
`Bolsas de empleo temporal · N bolsa(s)`, cada bolsa numerada con su título,
`Convocatoria ID · Grupo · Turno`, `acceso · Estado: …`, `Ficha: URL` y el
bloque `Documentos · N documento(s)` con `- título · url`; `metaNote` con
fuente y frescura; estado vacío honesto («Sin bolsas con los filtros
indicados.») y sin inventar datos. Las bolsas quedan como hojas (no hay caso de
uso de detalle en `internal/app`). Tests nuevos en `cmd/alicante/screens_test.go`
con `fakePools` inyectado por `app.WithPoolsSource` (sin red), incluido un test
de las ramas nil (grupo/turno/acceso ausentes y documento sin URL) y el tope
`listLimit`. `docs/feature-map.md` actualizado (fila «Pantalla TUI» de
`pools`/`bolsas`). `internal/tui` sin tocar. Rama `al/tui-05` desde `dev`
(`86df140`).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), dos rondas (la segunda de re-judgment tras las correcciones).
Gate del padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (7m 27s
antes de la ronda de correcciones; 7m 25s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/CRITICAL; la
primera ronda encontró un LOW y dos NIT. Corregidos y verificados en la ronda 2:

## Hallazgos

- **JD-A-001 (LOW, corregido)** — Las ramas nil de `jobGroup`, `jobShift`,
  `jobAccess` y el fallback de `doc.URL` en `poolList` no estaban cubiertas.
  Se añadió `TestBolsasScreenRendersDashForAbsentFieldsAndEmptyDocumentURL`
  con una bolsa sin Group/Shift/Access y un documento sin URL, que fija
  byte a byte el guion del CLI (`Convocatoria … · Grupo - · Turno -`,
  `- · Estado: …`, `  - BASES SIN ENLACE · `). Mutation check del worker:
  quitar cualquiera de las cuatro guardas hace fallar el test por pánico;
  restaurado `screens.go` byte a byte, sin residuo.
- **JD-A-002 (NIT, corregido)** — La rama defensiva de `Meta.Notice` en
  `poolList` no puede dispararse hoy (la pantalla no pasa `--year`/`--grep`);
  la fila de `docs/feature-map.md` se reescribió para no prometer ese aviso y
  decir que el filtro no está en la pantalla, manteniendo la rama defensiva.
- **JD-A-003 (NIT, corroborado, sin cambio)** — La numeración de la TUI usa
  `%d  ` donde el CLI usa `%2d`; sigue el patrón de la casa (como
  `bulletinEntries`) y no se toca.

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (`poolCount`,
  `jobCountDocuments`, `jobGroup`, `jobShift`, `jobAccess`, `jobState`),
  misma deuda que TUI-04 JD-A-002 (candidato a exportar desde `internal/cli`
  en una tarea de refactor).

## Verificación observada

- RED del worker: 4 tests de `bolsas` fallaban con «todavía no tiene pantalla»;
  GREEN: 5 tests de `bolsas` en verde (`TestBolsasScreenListsPoolsWithStateAndDocuments`,
  `TestBolsasScreenEmptyState`, `TestBolsasScreenPropagatesErrors`,
  `TestBolsasScreenCapsTheListAtListLimit`,
  `TestBolsasScreenRendersDashForAbsentFieldsAndEmptyDocumentURL`).
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` ok; `staticcheck
  ./cmd/alicante/...` ok; `go test ./cmd/alicante/... ./internal/tui/...
  ./internal/archtest/... -count=1` ok.
- Re-judgment ronda 2: JD-A-001 verificado (pins byte a byte), JD-A-002
  verificado (docs ajustadas), JD-A-003 corroborado; sin hallazgos nuevos ni
  residuo de mutación.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
