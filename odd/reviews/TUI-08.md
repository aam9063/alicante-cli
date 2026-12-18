# TUI-08 · review

Pantallas TUI de solo lectura para tres filas de AYUNTAMIENTO Y DINERO PÚBLICO
(1/2): `pleno` (`Council` con `Mode sessions` y `Limit: listLimit`; cada
sesión abre su detalle con `Mode show` y su agenda PDF), `contratos`
(`Contracts` con `Limit: listLimit` y línea de atribución) y `subvenciones`
(`Grants` con `Limit: listLimit` y línea de atribución). Renderizan los mismos
hechos y palabras que la salida legible del CLI (estados, fechas, importes,
plazos, URLs, atribución, avisos), con `metaNote`/`Meta.Notice`, estados
vacíos honestos y sin inventar sesiones ni agenda ni fechas. Tests nuevos en
`cmd/alicante/screens_test.go` con fakes `fakeCouncil`/`fakePlacsp`/
`fakeGrants` por `WithPlenoSource`/`WithPlacspSource`/`WithGrantsSource` (sin
red; 15 tests + 2 de la ronda NIT). `docs/feature-map.md` actualizado en las
tres filas «Pantalla TUI». `internal/tui` e `internal/app` sin tocar. Rama
`al/tui-08` desde `dev` (`9954f12`). Diff ~970 líneas (680+ de tests).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda. Los tres NIT se corrigieron/anotaron y la ronda de
correcciones bajas se verificó con tests y por el padre (precedente MCP-05).
Gate del padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (7m 41s
antes de la ronda de correcciones; 7m 11s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM. La
fidelidad con los casos de uso de `internal/app` y los renderers legibles de
`internal/cli` se verificó cadena por cadena; `pleno` no inventa sesiones ni
orden del día (lista las sesiones que devuelve el caso de uso y abre su agenda
PDF real); atribución y avisos colocados como el CLI; estados vacíos, errores y
`listLimit` pinneados; las filas del feature map coinciden con la conducta.

## Hallazgos

- **JD-A-001 (NIT, residual anotado)** — La numeración de `contratos` y
  `subvenciones` en la TUI usa `%d  ` donde el CLI usa `%2d`; ningún hecho ni
  palabra del contrato/subvención difiere. Es el patrón de la casa ya
  adjudicado en TUI-05 (JD-A-003) y queda anotado en el ledger.
- **JD-A-002 (NIT, corregido)** — `TestSubvencionesScreenCapsTheListAtListLimit`
  construía exactamente `listLimit` subvenciones; ahora el fake sirve
  `listLimit+5`, honra `Query.Limit` como la fuente real y el test afirma la
  ausencia de la `(listLimit+1)`-ésima, igual que los tests de `pleno` y
  `contratos`.
- **JD-A-003 (NIT, corregido)** — La rama singular de `councilSessionCount`
  («1 sesión») no se ejercitaba; se añadió
  `TestCouncilSessionCountSpanishAgreement` (tabla 0/1/2).

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (misma deuda que
  TUI-04..07 JD-A-002).
- Espaciado de numeración `%d` vs `%2d` (JD-A-001, patrón de la casa).

## Verificación observada

- RED del worker: los 15 tests de las tres filas fallaban con «todavía no tiene
  pantalla» antes de implementar; GREEN: 15 tests + 2 de la ronda NIT en verde,
  con `TestScreenLoaderKeepsTheExistingScreens` y TUI-04..07 sin cambios.
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` y `staticcheck` ok; `go test
  ./cmd/alicante/... ./internal/tui/... ./internal/archtest/... -count=1` ok.
- Correcciones NIT verificadas por tests y por el padre (`go test
  ./cmd/alicante/... -count=1` ok).
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
