# TRAMITA-09 · review

Cierre de `tramitar` según la decisión del dueño (2026-12-21): sin navegador
remoto autónomo; el flujo es llegar a la URL de inicio para que la persona se
identifique con Cl@ve o certificado y siga por su cuenta (los proveedores
`local`/`cdp` abren esa página; el empadronamiento ya lo hace). Dos piezas:

- **T1 — `doctor --clean` y sesiones de `tramitar`**: `App.DoctorWith` con
  `DoctorOptions{Clean}` y `App.TramitarSessionsClean`, que borra **entera** la
  raíz `sesiones/` del directorio de datos (cada sesión: ficha, conexión
  `0600`, perfil y capturas) reutilizando el cierre best-effort del navegador y
  la eliminación acotada existentes, con `Lstat` que rechaza una raíz symlink,
  timeout de cierre acotado (`tramitarCleanupTimeout = 3s` hilado como
  `ConnectTimeout` hasta `browser.Options`, que acota dial y contexto solo si
  `>0`), y contador con singular/plural. `doctor` añade siempre el check
  `tramitar-sessions` (missing/ok con cuántas hay y pista `doctor --clean` /
  error honesto, incluido el fallo de limpieza sin tumbar el resto del
  diagnóstico); `doctor --clean` renderiza texto/JSON/JSONL y sigue siendo
  error de uso con argumentos. Sin cambio de campos en `DoctorResult`/
  `DoctorCheck` (no cambia `schemas/doctor.json`).
- **T2 — TRAMITA-06 no-go honesto**: `browserbase` sigue aceptado en
  `--provider`/`ALICANTE_BROWSER` y en el enum de entrada MCP, y responde
  `browser_unavailable` (código 6) con mensaje verdadero: no se ofrece
  navegador remoto ni tramitación autónoma; `local`/`cdp` abre la URL en tu
  navegador o se da el handoff y la persona se identifica. Se quita la
  palabrería «pendiente TRAMITA-06» de código, ayuda, descripción MCP, ayuda
  del esquema (`schemas/tramitar_session.json`: **solo descripción**, enum
  `["local","cdp"]` intacto) y goldens `do-session-*`. Docs al día:
  `docs/feature-map.md` (doctor con `--clean`; `do` con estado real —
  TRAMITA-01..05 y 07 hechas, 06 no-go por decisión del dueño, 08 abierta
  cuando el dueño recorra más; catálogo se queda en 3), `docs/cli-spec.md` §9,
  `docs/mcp.md` §8 y `CHANGELOG.md [Unreleased]`. `--allow-tramitar` global
  queda como estaba (decisión del dueño). Catálogo sin cambios; `docs/legal.md`
  sin tocar. Rama `al/tramita-09` desde `dev` (`29a32f8`).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), dos rondas (la segunda de re-judgment tras las correcciones).
Gate del padre: `bash scripts/check.sh > check.log 2>&1` → `EXIT=0` (12m 12s
antes de correcciones; 9m 53s final).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** Sin BLOCKER/HIGH. La primera
ronda encontró dos MEDIUM, tres LOW y un NIT, todos corregidos y verificados en
la ronda 2: la descripción del esquema ya no promete browserbase, `doctor
--clean` no puede colgarse con un CDP inalcanzable (dial y contexto acotados a
~3s en la limpieza, con tests herméticos de loopback que aceptan y no
responden), una raíz `sesiones` symlink se rechaza sin tocar el destino, las
afirmaciones de red quedan matizadas, el singular es correcto y el fallo de
limpieza se muestra como check en error sin ocultar el resto del diagnóstico.

## Hallazgos

- **JD-A-001 (MEDIUM, corregido)** — `schemas/tramitar_session.json` decía en
  la descripción de `provider` que «browserbase llega con TRAMITA-06»; ahora
  dice que se acepta pero no se ofrece (`browser_unavailable`, código 6) y que
  `local`/`cdp` abre la URL o se da el handoff. Solo descripción; enum, forma y
  versión intactos; tests/goldens de esquema verdes.
- **JD-A-002 (MEDIUM, corregido)** — `doctor --clean` podía esperar el TTL de
  la sesión (5–60 min) por sesión `cdp` si el endpoint configurado no
  respondía. `tramitarCleanupTimeout = 3s` se hila como `ConnectTimeout` hasta
  `browser.Options` (`remote.WithDialTimeout` y tope del contexto padre cuando
  `>0`); tests: `TestOpenConnectTimeoutBoundsTheDial` (~0.40s) y
  `TestTramitarSessionsCleanDoesNotWaitForTheSessionTTL` (3.01s, sesión
  borrada).
- **JD-A-003 (LOW, corregido)** — La raíz `sesiones` symlink se seguía con
  `os.Stat`; ahora `Lstat` + rechazo tipado en la limpieza y en el check
  (`TestDoctorRefusesASymlinkedSessionsRoot`,
  `TestTramitarSessionsCleanRefusesASymlinkedRoot`; el destino queda intacto).
- **JD-A-004 (LOW, corregido)** — Las frases absolutas «nunca toca la red» de
  `internal/app/doctor.go`, `internal/cli/doctor.go` y `docs/feature-map.md`
  se matizan: doctor no consulta fuentes ni Cl@ve; solo `--clean` hace el
  cierre best-effort del navegador de las sesiones (loopback en `local`,
  endpoint CDP configurado en `cdp`), acotado.
- **JD-A-005 (NIT, corregido)** — Singular/plural: «Se ha borrado 1 sesión de
  tramitar…» vs «Se han borrado N sesiones…», con la frase exacta fijada en el
  test.
- **JD-A-006 (LOW, corregido)** — Un fallo de limpieza (p. ej. perfil
  bloqueado) ya no devuelve error antes de diagnosticar: se refleja como check
  `tramitar-sessions` en estado error con detalle honesto y el resto del
  diagnóstico se renderiza (exit 0 como cualquier check de doctor);
  `TestDoctorCleanErrorsWhenTheSessionsPathIsNotADir` y
  `TestDoctorCleanReportsAFailedCleanInsideTheDiagnosis` lo fijan.

## Residuales anotados (no bloqueantes)

- El test del endpoint CDP colgado espera los 3s del timeout a propósito (~3s
  más en la suite de app).
- Los tests de symlink se saltan en sistemas sin `os.Symlink` (p. ej. Windows
  sin modo desarrollador); en Linux CI sí los ejercitan.
- La entrada histórica de `CHANGELOG [0.1.0]` sigue diciendo que browserbase
  espera TRAMITA-06 (sección publicada, no se reescribe); `docs/ARRANQUE.md`
  conserva la planificación histórica.

## Verificación observada

- RED del worker: el detalle con n=1 era «Se han borrado 1 sesiones…»;
  `DoctorWith` devolvía error ante raíz no-directorio; la raíz symlink se
  contaba/limpiaba (destino borrado); la limpieza con endpoint CDP colgado
  tardaba ~10s; el dial del navegador esperaba 10s sin `ConnectTimeout`; los
  tests de browserbase/ayuda fallaban con el texto viejo de TRAMITA-06.
  GREEN tras las correcciones: todos los focales en verde (limpieza con
  endpoint colgado 3.01s y sesión borrada; symlink rechazado con destino
  intacto; dial acotado a 0.40s; frase exacta de singular).
- `gofmt -l` vacío; `go vet` y `staticcheck` de `internal/cli`,
  `internal/app`, `internal/browser`; `go test` de cli/app/browser/mcp/tui/
  archtest en verde; `go test ./internal/cli -run 'TestGoldenDoctor|TestDoctor|TestGoldenHelp|TestGoldenIndex|TestSchema'`
  ok (goldens y esquema válidos); `scripts/lint_comments.sh` ok.
- Re-judgment ronda 2: JD-A-001..006 verificados; sin regresiones ni tests
  debilitados; esquema solo descripción.
- `check.log` restaurado con `git checkout dev -- check.log`.
