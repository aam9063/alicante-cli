# TUI-10 · review

Pantallas TUI de solo lectura para cinco filas de VIDA DIARIA (1/2):
`farmacias` (handoff del Colegio y aviso; `app.Pharmacies` no tiene seam de
fuente ni error), `reciclaje` (`Recycling` con `Limit: listLimit`; ecoparques
con horarios y lista de residuos, y handoff de enseres), `agua` (`Water` con
`Subcommand: "outages"`: canal oficial, teléfono e instrucciones y campos
publicados), `zbe` (`Zbe` con `Limit: listLimit`; pasajes citados de la
ordenanza y FAQ entre comillas angulares con referencia/enlace, rama de
ordenanza desde el índice, y la línea de que no decide) y `grua` (`Towing`:
tasas por grupos con sus rótulos literales, documentación, anexos, depósito y
avisos). Todas con `metaNote`, atribución y `Meta.Notice`, estados vacíos
honestos, sin escrituras, sin fuentes nuevas y sin inventar veredictos ni
datos. `equipamientos` sigue sin tocar (TUI-10B). Tests nuevos en
`cmd/alicante/screens_test.go` con `fakeEco`/`fakeAgua`/`fakeZbe`/`fakeGrua`
por `WithEcoSource`/`WithAguaSource`/`WithZbeSource`/`WithTowingSource` y los
dobles de índice ya existentes (sin red; 20 tests). `docs/feature-map.md`
actualizado en las cinco filas «Pantalla TUI». `internal/tui` e `internal/app`
sin tocar. Rama `al/tui-10` desde `dev` (`b53c79b`). Diff ~1170 líneas (830+
de tests).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda. Gate del padre: `bash scripts/check.sh > check.log
2>&1` → `EXIT=0` (7m 13s antes de la ronda; 7m 18s final).

## Veredicto

**Aprobado. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM/LOW. La fidelidad con
los casos de uso de `internal/app` y los renderers legibles de `internal/cli`
se verificó línea por línea (handoffs, teléfonos, horarios, listas de residuos
con su sangrado, pasajes ZBE verbatim y línea de no-decisión, tasas y depósito
de la grúa, avisos y atribución). Se verificó también que los cambios en
`fakeRegsIndex` y el retarget de `TestScreenLoaderKeepsTheExistingScreens` a
`equipamientos` no debilitan cobertura previa: las cinco pantallas originales
siguen pinneadas y `equipamientos` sigue realmente sin mapear; las ramas
directas de nodo están cubiertas y los errores se propagan con `errors.Is`.

## Hallazgos

- **JD-A-001 (NIT, residual anotado)** — Dos sub-ramas defensivas sin test:
  `waterScreenNode` con `Handoff.Instructions` y sin `Intro`/`MapURL`/`Phone`,
  y `towingNode` con `FeesIntro` y cero grupos de tasas. Son inalcanzables
  hoy con `app.Water`/`app.Towing`; sin impacto salvo cambio de los casos de
  uso. Queda anotado.
- **JD-A-002 (NIT, residual anotado)** — La rama de error de
  `pharmaciesScreen` y la frase vacía de `pharmaciesNode` son código muerto
  en producción (`app.Pharmacies` nunca falla y siempre trae URL e
  instrucciones); son inofensivas y coherentes con el patrón de estados
  vacíos factorizados de rondas previas. Queda anotado.

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (misma deuda que
  TUI-04..09 JD-A-002).
- Ramas defensivas inalcanzables de `waterScreenNode`, `towingNode` y
  `pharmaciesNode` (JD-A-001/JD-A-002).

## Verificación observada

- RED del worker: los 16 tests de loader de las cinco filas fallaban con
  «todavía no tiene pantalla» antes de implementar; GREEN: 20 tests en verde,
  con `TestScreenLoaderKeepsTheExistingScreens` (retarget a `equipamientos`)
  y el resto de pantallas previas sin cambios de comportamiento.
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` y `staticcheck` ok; `go test
  ./cmd/alicante/... ./internal/tui/... ./internal/archtest/... -count=1` ok.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
