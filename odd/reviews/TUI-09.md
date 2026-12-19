# TUI-09 · review

Pantallas TUI de solo lectura para las cuatro filas de CIUDAD con caso de uso:
`bus` (`BusStops` con `Limit: listLimit`; cada parada abre sus próximas
salidas con `BusArrivalsQuery{Stop, Limit: listLimit}` por el id publicado de
la parada, como la CLI, con tiempos, línea y destino, los motivos honestos de
vacío y la frase de lista cortada; sin ETA, retraso ni posición inventados),
`tram` (`TramQuery{Limit: listLimit}` sin filtro de parada: lista paradas con
id, zona y líneas y no inventa salidas porque el caso de uso no las calcula
sin parada), `aire` (`Air` agrupado por estación y ordenado por código, sin
`Limit` porque `AirQuery` no lo tiene; hora, parámetro, valor, unidad y banda
publicada tal cual, sin medias ni conversiones) y `playas` (`Beaches` con
`Limit: listLimit`; bloque completo de la playa como la CLI, con ausencias
como «—» y la frase publicada, pH y día de análisis, recomendación multilínea
y sello de publicación). Todas con `metaNote`, atribución y `Meta.Notice`,
estados vacíos honestos, sin escrituras, sin fuentes nuevas y sin datos
personales. `parking` sigue fuera (MOV-03 pendiente sin cuerpo). Tests nuevos
en `cmd/alicante/screens_test.go` con `fakeBus`/`fakeTram`/`fakeAir`/
`fakePlayas` por `WithBusSource`/`WithTramSource`/`WithAirSource`/
`WithPlayasSource` (sin red; 18 tests). `docs/feature-map.md` actualizado en
las cuatro filas «Pantalla TUI». `internal/tui` e `internal/app` sin tocar.
Rama `al/tui-09` desde `dev` (`60fb2c8`). Diff ~1295 líneas (930+ de tests).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda. El NIT de tests se corrigió en el padre y el otro
queda como residual. Gate del padre: `bash scripts/check.sh > check.log 2>&1`
→ `EXIT=0` (7m 19s antes de correcciones; 7m 16s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM/LOW.
La fidelidad con los casos de uso de `internal/app` y los renderers legibles de
`internal/cli` se verificó campo por campo; el doble nivel de `bus` es sólido
(guarda `Next == nil` para paradas sin id, copia del bucle y resolución por id
exacto); la decisión de `tram` solo paradas es honesta y coincide con la fila
del feature map; los topes `listLimit`, errores y estados vacíos quedan
pinneados; `parking` no se toca.

## Hallazgos

- **JD-A-001 (NIT, residual anotado)** — Para `n == 1`, `busStopCount` y
  `busDepartureCount` renderizan «1 parada»/«1 salida» mientras el CLI imprime
  «1 paradas»/«1 salidas» (su `busCount` recibe solo la palabra plural). La
  concordancia de la TUI es mejor; igualar la literalidad exigiría tocar
  `internal/cli`, fuera del alcance de TUI-09. Queda como residual junto con
  el espaciado de numeración ya adjudicado.
- **JD-A-002 (NIT, corregido)** — El comentario sobre `screenCtx` nombraba
  `busArrivalsCtx` (nombre obsoleto de un borrador); corregido inline en el
  padre (`cmd/alicante/screens_test.go`), sin cambio de comportamiento.

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (misma deuda que
  TUI-04..08 JD-A-002).
- Concordancia singular/plural de `bus` (JD-A-001; requiere cambio en
  `internal/cli` si se quiere paridad literal).

## Verificación observada

- RED del worker: los tests de las cuatro filas fallaban al compilar primero y
  después con «todavía no tiene pantalla» para `bus`, `tram`, `aire`,
  `playas`; GREEN: 18 tests en verde, incluido
  `TestBusScreenLeavesAStopWithoutIDAsLeaf` y
  `TestScreenLoaderKeepsTheExistingScreens` sin cambios.
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` y `staticcheck` ok; `go test
  ./cmd/alicante/... ./internal/tui/... ./internal/archtest/... -count=1` ok.
- Corrección del comentario verificada por el padre; `go test
  ./cmd/alicante/... -count=1` ok en el gate final.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
