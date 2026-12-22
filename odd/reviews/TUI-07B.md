# TUI-07B · review

Pantallas TUI de solo lectura para las cuatro filas restantes de DEPORTES
(2/2): `instalaciones` (`SportsFacilities`, con `Limit: listLimit`; tipo,
dirección, horario y novedades de horario con fecha y enlace, y la respuesta
de reserva con su texto y enlace), `cuenta` (`SportsAccount`: handoff de alta
en la plataforma, exclusiones por entidad y puntos presenciales), `precios`
(`SportsPrices`: ordenanza, referencias, URL, bonificaciones con porcentaje y
exigencia de empadronamiento, y bloques de tarifas) y `devoluciones`
(`SportsRefund`: normas de devolución con documento, artículo, texto literal
y enlace, más el handoff del trámite de devolución). Renderizan los mismos
hechos y palabras que la salida legible del CLI con `metaNote` y
`Meta.Notice` cuando existe, estados vacíos honestos, hojas sin detalle
inventado, sin escrituras, sin fuentes nuevas, sin datos personales ni
menores, y sin calcular `open_now`. Tests nuevos en
`cmd/alicante/screens_test.go` extendiendo `fakeSports` por
`app.WithSportsSource` (sin red; 14 tests + 1 directo de la rama notice de
`cuenta`). `docs/feature-map.md` actualizado en las cuatro filas «Pantalla
TUI». `internal/tui` y `internal/app` sin tocar. Rama `al/tui-07b` desde
`dev` (`01ed321`).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda. Los tres NIT de la ronda se corrigieron/anotaron y
la ronda de correcciones bajas se verificó con tests y por el padre (precedente
MCP-05). Gate del padre: `bash scripts/check.sh > check.log 2>&1` →
`EXIT=0` (7m 17s antes de la ronda de correcciones; 7m 35s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM. La
fidelidad con `internal/cli/sports.go` y los casos de uso de `internal/app` se
verificó cadena por cadena; el diff de `screens_test.go` (~19 borrados) solo
cambia stubs de `fakeSports` que devolvían cero por implementaciones que
devuelven el mismo cero por defecto (conducta previa intacta y suite completa
en verde); `listLimit` y las rutas de error quedan pinneados; las filas del
feature map coinciden con la conducta sin sobreprometer.

## Hallazgos

- **JD-A-001 (NIT, corregido)** — La rama `Meta.Notice` de `sportsAccountNode`
  es inalcanzable hoy (el caso de uso no la setea) y no tenía test. Se añadió
  `TestCuentaScreenNoticeRenders`, llamada directa al nodo con `Meta.Notice`
  como hace `TestInstalacionesScreenEmptyState`, fijando la línea del aviso.
- **JD-A-002 (NIT, corregido)** — `sportsFacilitiesNode` omitía `Tipo:` y
  `Dirección:` cuando `KindPath`/`Address` eran nil, mientras el CLI siempre
  imprime ambas líneas (valor vacío tras los dos puntos). Ahora emite siempre
  ambas líneas con `sportsTextOf`, igual que el CLI; ningún test afirmaba la
  omisión antigua.
- **JD-A-003 (NIT, residual anotado)** — `sportsPricesNode` sustituye el
  título de la ordenanza por «Precios» cuando la fuente no publica ninguno;
  el CLI imprime título vacío. No inventa ningún hecho y sigue el patrón de
  frases vacías propias de la TUI ya aceptado en TUI-04..06; se deja como
  residual en el ledger.

## Residuales anotados (no bloqueantes)

- Espejos de helpers no exportados de `internal/cli` (misma deuda que
  TUI-04..07 JD-A-002).
- Título fallback «Precios» de JD-A-003.

## Verificación observada

- RED del worker: los 14 tests de las cuatro filas fallaban al compilar
  (`undefined: sportsFacilitiesNode`) antes de implementar y las claves caían
  al error «todavía no tiene pantalla»; GREEN: 15 tests de TUI-07B en verde
  (14 iniciales + `TestCuentaScreenNoticeRenders`), con
  `TestScreenLoaderKeepsTheExistingScreens` y el resto de TUI-04..07 sin
  cambios.
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` y `staticcheck` ok; `go test
  ./cmd/alicante/... ./internal/tui/... ./internal/archtest/... -count=1` ok;
  `go build ./...` ok.
- Correcciones NIT verificadas por tests y por el padre (`go test
  ./cmd/alicante/... -count=1` ok).
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
