# TUI-11 · review

Pantalla TUI de solo lectura para la fila `acceder` (CITAS Y TRÁMITES, atajo
4, comando `access`), última de la feature de pantallas pendientes. Es una
**pantalla informativa honesta** (como `plazo` y `calle`): la consulta
`access SECTION` exige una sección posicional que la TUI no puede pedir y
`internal/app.Access` rechaza sección vacía, demasiado corta o
`notificaciones`; no se inventa sección. Muestra la línea de uso de
`alicante access SECCIÓN` y `alicante acceder padron --json`, los cuatro
contenidos que publica la carpeta ciudadana («Tributos municipales», «Datos de
empadronamiento», «Multas de tráfico» y «Expedientes municipales y registro
municipal de entrada y salida»), que notificaciones no existe y que
`--offline` es error de uso, los hechos del handoff de §6.4 (enlace e
instrucciones para que la persona se identifique, métodos Cl@ve o certificado
digital, estado de Cl@ve desconocido), la atribución de la Sede electrónica y
el recordatorio P-10 literal. No elige sección, no consulta la fuente y nunca
sirve ni sigue el enlace de identificación. Tests nuevos en
`cmd/alicante/screens_test.go` con `fakeCarpeta` por `WithCarpetaSource` (sin
red; trampa de cero consultas y ausencia de enlace de identificación).
`docs/feature-map.md`: fila «Pantalla TUI» de `acceder` actualizada y, por la
ronda de review, corregida la fila «Buscable con `search`» (decía «no
todavía» y el índice de comandos sí la recoge: `search acceder --in commands`
devuelve 1 resultado). `internal/tui` e `internal/app` sin tocar. Rama
`al/tui-11` desde `dev` (`cd9281d`). Diff ~135 líneas.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda. El LOW de docs se corrigió en el padre. Gate del
padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (7m 15s antes
de la corrección de docs; 7m 6s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH/MEDIUM; un
LOW de documentación corregido. La decisión de pantalla informativa es
correcta y honesta frente a `internal/app.Access` y `internal/cli/access.go`:
no se inventa sección ni enlace, los contenidos y el handoff coinciden con lo
documentado y el recordatorio P-10 es literal. Los tests pinnean la garantía
de cero consultas (`fakeCarpeta` falla si se consulta) y que el enlace de
identificación nunca aparece.

## Hallazgos

- **JD-A-001 (LOW, corregido)** — La fila `acceder` de
  `docs/feature-map.md` decía «Buscable con `search`: no todavía», falso hoy:
  el índice de comandos recoge todas las claves del índice y
  `search acceder --in commands` devuelve 1 resultado. Corregido en el padre a
  «sí (índice de comandos, fila 4: `acceder`)», verificado con el binario.

## Residuales anotados (no bloqueantes)

- Los cuatro contenidos publicados se muestran como texto literal (igual que la
  ayuda del CLI, `accessLong`) en vez de leerse de
  `internal/source/sede/carpeta.go`, para no importar fuentes desde
  `cmd/alicante`; si la landing cambia sus contenidos, hay que actualizar la
  ayuda del CLI y esta pantalla (la fuente real corta con `source_changed`).

## Verificación observada

- RED del worker: los 2 tests nuevos fallaban con «todavía no tiene pantalla»
  antes de implementar; GREEN: ambos en verde, con
  `TestScreenLoaderKeepsTheExistingScreens` (probe `parking`) y el resto sin
  cambios.
- `gofmt -l` vacío; `go vet ./cmd/alicante/...` y `staticcheck` ok; `go test
  ./cmd/alicante/... ./internal/tui/... ./internal/archtest/... -count=1` ok.
- Corrección de docs verificada por el padre con `go run ./cmd/alicante search
  acceder --in commands` (1 resultado) y el gate final.
- `docs/legal.md` y `docs/ARRANQUE.md` sin tocar; `check.log` restaurado con
  `git checkout dev -- check.log`.
