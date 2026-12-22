# TUI-10B · review

Pantallas TUI de solo lectura para las cuatro filas restantes de VIDA DIARIA
(2/2): `equipamientos` (`Places` con `Limit: listLimit` desde el índice local
inyectado por `WithPlacesIndex`; cada equipamiento abre su ficha por
`PlacesShow`; nunca calcula `open_now`), `calle` (**pantalla informativa
honesta** con el uso de `alicante calle` y sus límites, sin consultar el
callejero porque `StreetQuery` exige texto que la TUI no puede pedir; el test
fija cero llamadas a la fuente), `objetos-perdidos` (`LostFound`:
procedimiento, horario, oficina, anuncio del portal y avisos) y `aviso`
(`ReportIssue`: canales agrupados con enlaces y teléfonos, handoff y avisos).
Todas con `metaNote`, atribución y `Meta.Notice`, estados vacíos honestos, sin
escrituras, sin fuentes nuevas y sin datos inventados. Tests nuevos en
`cmd/alicante/screens_test.go` con `fakeStreet`/`fakePerdidos`/`fakeIncidencias`
y el `fakePlacesIndex` extendido (sin red; 12 tests). El probe de clave no
mapeada de `TestScreenLoaderKeepsTheExistingScreens` pasa de `equipamientos` a
`parking` (MOV-03, aún sin cuerpo) manteniendo las cinco pantallas originales.
`docs/feature-map.md` actualizado en las cuatro filas «Pantalla TUI».
`internal/tui` e `internal/app` sin tocar. Rama `al/tui-10b` desde `dev`
(`b9c9477`). Diff ~900 líneas (620+ de tests).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda. Gate del padre: `bash scripts/check.sh > check.log
2>&1` → `EXIT=0` (7m 11s antes de la ronda; 7m 25s final).

## Veredicto

**Aprobado. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM/LOW. La fidelidad con
los casos de uso de `internal/app` y los renderers legibles de `internal/cli`
se verificó línea por línea; `open_now` nunca se calcula (pinneado en dos
direcciones); la trampa de cero consultas de `calle` está pinneada; el cambio
en `fakePlacesIndex` no debilita los tests de `grua`, y el retarget a
`parking` conserva los cinco pins originales con una clave realmente sin
mapear; las filas del feature map coinciden con la conducta sin sobreprometer.

## Hallazgos

- **JD-A-001 (NIT, residual anotado)** — En `lostFoundNode`, si la página
  anunciara el portal en línea pero no trajera título/procedimiento/horario/
  oficina, la rama vacía pierde la línea del anuncio (el hecho sigue en
  `meta.notice`). Inalcanzable con la fuente real (el parser corta con
  `source_changed` sin `h1`); queda anotado.
- **JD-A-002 (NIT, residual anotado)** — `equipamientos` numera con `%d` donde
  el CLI usa `%2d` y sustituye la pista literal `alicante equipamientos show
  <id>` por la pista de ítem «ficha del equipamiento»; adaptación cosmética al
  idioma de la TUI, sin hechos erróneos, mismo residual de patrón de la casa.
- **JD-A-003 (NIT, residual anotado)** — El listado de `equipamientos` corta
  en `listLimit=40` sin indicador de «hay más»; es el patrón de todas las
  pantallas de listado desde TUI-04 y coincide con la semántica de `--limit`
  del CLI; observación, no regresión.

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (misma deuda que
  TUI-04..10 JD-A-002).
- Los tres NIT informativos de esta ronda (JD-A-001..003).

## Verificación observada

- RED del worker: los 11 tests de comportamiento fallaban con «todavía no
  tiene pantalla» antes de implementar; GREEN: 12 tests en verde, con
  `TestScreenLoaderKeepsTheExistingScreens` retargeteado a `parking` y las
  cinco pantallas originales intactas.
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` y `staticcheck` ok; `go test
  ./cmd/alicante/... ./internal/tui/... ./internal/archtest/... -count=1` ok.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
