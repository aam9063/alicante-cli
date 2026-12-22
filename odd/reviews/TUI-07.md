# TUI-07 · review

Pantallas TUI de solo lectura para cinco filas de DEPORTES (1/2):
`calendario` (`SportsCalendar`), `cursos` (`SportsCourses`), `natacion`
(`SportsSwim`), `pista` (`SportsTrack`, menú de las cinco secciones del CLI
`status`/`hours`/`rules`/`tickets`/`closures`; nunca calcula `open_now`) y
`entidades` (`SportsEntities`, las cuatro secciones agrupadas, bases y hub de
subvenciones). Renderizan los mismos hechos y palabras que la salida legible
del CLI con `metaNote`/`Meta.Notice`, estados vacíos honestos, sin escrituras,
sin fuentes nuevas, sin datos personales ni nombres de menores y sin
preinscripción/matrícula. `reservar` (sports book) y `escolar` (DEP-05) siguen
pendientes sin cuerpo en el CLI y no entran (TUI-07B cubrirá
`instalaciones`, `cuenta`, `precios`, `devoluciones`).

Como los casos de uso de Deportes de `internal/app` no tenían inyección
`With*Source` (usaban un `newSportsSource` no exportado), esta tarea añade el
seam de test `WithSportsSource(SportsSource) Option` en `internal/app` y pasa
los nueve call sites (incluido el probe de `watch`) a `a.sportsSource()`, con
fallback a `newSportsSource(a.version)` para no cambiar el comportamiento de
producción ni los tests existentes. Tests nuevos en
`internal/app/sports_source_test.go` (seam y fallback, con guarda canary) y en
`cmd/alicante/screens_test.go` (`fakeSports` por `WithSportsSource`, 19
tests). `docs/feature-map.md` actualizado en las cinco filas «Pantalla TUI».
`internal/tui` sin tocar. Rama `al/tui-07` desde `dev` (`99f3422`). Diff ~1300
líneas (870+ de tests); cohesivo y atómico, sin división recomendada.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), dos rondas (la segunda de re-judgment tras las correcciones).
Gate del padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (7m 53s
antes de la ronda de correcciones; 7m 56s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM; la
primera ronda encontró dos LOW y dos NIT. El seam de `internal/app` se verificó
como behavior-preserving: los nueve call sites usan `a.sportsSource()` y el
fallback reproduce exactamente `newSportsSource(a.version)`; los tests
existentes de `internal/app` pasan sin tocar.

## Hallazgos

- **JD-A-001 (LOW, corregido)** — El test del seam solo probaba la inyección
  en `SportsCalendar` y `SportsSwim` (y el fallback en `SportsCourses`); los
  demás call sites convertidos (`SportsAccount`, `SportsFacilities`,
  `SportsPrices`, `SportsRefund` y los probes de `watch`) no tenían test que
  afirmara que usan la fuente inyectada. Se reescribió
  `TestWithSportsSourceReplacesTheDepWebSource` en subtests por caso de uso
  (los 8 + probes de watch) con una guarda `newSportsSource` canary que hace
  fallar el test si se toma el fallback; mutation check del worker (revertir
  `sports_account.go` a `newSportsSource` hace fallar el test) y restauración
  sin residuo. `TestSportsSourceFallsBackToNewSportsSource` conserva y prueba
  el fallback.
- **JD-A-002 (NIT, corregido)** — El comentario de `sportsSource` afirmaba que
  existían tests previos que reemplazaban `newSportsSource`; se reescribió para
  decir lo que de verdad mantiene (la variable hook y su seam de reemplazo
  disponibles para tests).
- **JD-A-003 (NIT, corregido)** — `fakeSports` de `cmd/alicante/screens_test.go`
  no registraba las queries de `FetchBasesReservas`/`FetchSubvencionesHub`;
  ahora las registra y `TestEntidadesScreenListsTheSectionsBasesAndHub` las
  afirma (una petición educada de cada una).
- **JD-A-004 (LOW, proceso, corroborado sin cambio)** — Los tests del seam se
  añadieron después del código (RED honesto anotado en el Log). La ronda 2 lo
  corrobora; el seam queda pinneado en este mismo PR y se mantiene el hábito
  test-first para TUI-07B.

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (misma deuda que
  TUI-04/05/06 JD-A-002).
- `SportsCourses` no tiene subtest dedicado en el seam (cubierto por
  `SportsSwim` en el mismo call path y por el test de fallback) y
  `tramitesCalls` no se afirma en el subtest de calendario (sí `activities`);
  observaciones informativas sin acción.

## Verificación observada

- RED del worker: los 19 tests de pantalla fallaban al compilar (helpers/keys
  inexistentes antes de implementar); GREEN: 19 tests de las cinco filas + 2
  tests de seam en `internal/app` en verde, con `TestScreenLoaderKeepsTheExistingScreens`
  y el resto de `cmd/alicante` sin cambios de comportamiento.
- `gofmt -l` vacío; `go vet ./cmd/alicante/... ./internal/app/...` y
  `staticcheck` ok; `go test ./cmd/alicante/... ./internal/app/...
  ./internal/tui/... ./internal/archtest/... -count=1` ok.
- Re-judgment ronda 2: JD-A-001..003 verificados y JD-A-004 corroborado; grep
  confirma que no queda ningún `newSportsSource` fuera del seam y el fallback;
  sin hallazgos nuevos ni residuo de mutación.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
