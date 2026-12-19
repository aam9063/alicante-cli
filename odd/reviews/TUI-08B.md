# TUI-08B · review

Pantallas TUI de solo lectura para cuatro filas de AYUNTAMIENTO Y DINERO
PÚBLICO (2/2): `presupuesto` (`Budget` con `Limit: listLimit`; tipo,
organismo, fechas de aprobación/BOP, capítulos, total publicado y URL),
`tributos` (`TaxesCalendar` con `Limit: listLimit`; periodos con su ventana
voluntaria y fecha de cargo, avisos), `inhabiles` (`Holidays` con
`Limit: listLimit`; días con fecha, nombre y ámbito, años cubiertos por aviso)
y `plazo`, que se renderiza como **pantalla informativa honesta**: explica el
uso de `alicante plazo` y las reglas de la Ley 39/2015 que el motor aplica,
sin llamar al caso de uso ni calcular nada, porque `DeadlineQuery` exige fecha
de inicio y una cantidad y el caso de uso rechaza la consulta vacía con error
de uso; el test fija que no se lee la fuente de la sede y que no aparece
ningún «vence el». Todos los hechos y palabras coinciden con la salida legible
del CLI, con `metaNote`, atribución y `Meta.Notice`, estados vacíos honestos,
sin escrituras, sin fuentes nuevas y sin inventar datos. Tests nuevos en
`cmd/alicante/screens_test.go` con `fakeBudget`/`fakeTaxes`/`fakeSede` por
`WithBudgetSource`/`WithTaxesSource`/`WithSedeSource` (sin red; 15 tests + 1 de
la ronda NIT). `docs/feature-map.md` actualizado en las cuatro filas «Pantalla
TUI». `internal/tui` e `internal/app` sin tocar. Rama `al/tui-08b` desde `dev`
(`c2911f4`).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda. Los tres NIT se corrigieron/anotaron y la ronda de
correcciones bajas se verificó con tests y por el padre (precedente MCP-05).
Gate del padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (7m 45s
antes de la ronda de correcciones; 7m 11s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM/LOW.
La fidelidad con los casos de uso de `internal/app` y los renderers legibles de
`internal/cli` se verificó hecho por hecho; la decisión de `plazo` se validó
como honesta y fiel: no calcula, no inventa fechas ni lee el calendario, cita
los artículos exactos que aplica el motor y remite al uso real del CLI y a
`inhabiles`.

## Hallazgos

- **JD-A-001 (NIT, residual anotado)** — Las frases de estado vacío de
  `tributos` e `inhabiles` («… con los filtros indicados.») se copian literales
  del CLI aunque la TUI no aplica `--year`/`--grep`; es paridad deliberada con
  el CLI (y la fila de `inhabiles` del feature map la fija), solo afecta a la
  redacción y queda como residual.
- **JD-A-002 (NIT, residual anotado)** — Numeración `%d` vs `%2d` del CLI:
  patrón de la casa ya corroborado en TUI-05 y TUI-08; sin impacto de datos.
- **JD-A-003 (NIT, corregido)** — Tres ramas de render sin pin: el ámbito
  nacional de `spanishScope`, el fallback de regla vacía del aviso de
  `tributos` y los separadores en blanco entre documentos de `presupuesto`.
  se ampliaron los fixtures/tests (`TestInhabilesScreenListsDaysAndNotice` con
  día de ámbito nacional, `TestTributosScreenFallbackRuleNotice`,
  separadores en `TestPresupuestoScreenListsDocumentsAndNotice`) con mutation
  checks donde aplicaba; sin cambio de producción.

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (misma deuda que
  TUI-04..08 JD-A-002).
- Frases de estado vacío con paridad literal del CLI (JD-A-001) y espaciado de
  numeración (JD-A-002).

## Verificación observada

- RED del worker: los 14 tests de las cuatro filas fallaban con «todavía no
  tiene pantalla» antes de implementar; GREEN: 15 tests + 1 de la ronda NIT en
  verde, con `TestScreenLoaderKeepsTheExistingScreens` y TUI-04..08 sin
  cambios.
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` y `staticcheck` ok; `go test
  ./cmd/alicante/... ./internal/tui/... ./internal/archtest/... -count=1` ok.
- Correcciones NIT verificadas con tests y por el padre (`go test
  ./cmd/alicante/... -count=1` ok), con mutation checks de las ramas de ámbito
  y separadores.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
