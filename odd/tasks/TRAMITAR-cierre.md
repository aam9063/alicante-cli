# TRAMITA-09 · Cierre de `tramitar`

Rama `al/tramita-09` desde `dev` (`29a32f8`). Cierre de la ola `tramitar` con
la decisión del dueño: **sin navegador remoto autónomo**; el flujo es llegar a
la URL donde la persona pulsa para empezar y se identifica con Cl@ve o
certificado (el proveedor `local`/`cdp` abre la página; como en el
empadronamiento). Queda pendiente de implementar `doctor --clean` (borrado
íntegro de sesiones de `tramitar`) y el estado honesto de TRAMITA-06
(`browserbase`) y del catálogo en docs/mensajes.

## Specs

- **S1** — Orden y decisiones del dueño (2026-12-21), verbatim:
  > ok pues vamos a dejar terminado TRAMITAR
  > No quiero que tramites solo, sino que llegues a la url de donde hay que pulsar para empezar a tramitar, como en el empadronamiento que se abría la pagina para entrar c on cl@ve
  > lo dejamos asi de momento e iremos actualizando
  > Dejarlo como está

  (Lo último, sobre `--allow-tramitar` como flag global del CLI; lo segundo,
  sobre TRAMITA-08/catálogo: se queda en los tres trámites recorridos.)

- **S2** — Borrado de sesiones de `tramitar` (docs/ARRANQUE.md §7.3), verbatim:
  > Sesiones de tramitar: **fuera de SQLite**. Un directorio temporal `0700` por sesión con la URL de conexión (`0600`), el perfil del navegador y las capturas. `close`, la caducidad o `alicante doctor --clean` lo borran entero. Nunca se guardan los datos que se rellenaron.

- **S3** — Salvaguardas que tocan (docs/ARRANQUE.md §5.5), verbatim:
  > 7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero `0600` que `close` borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.
  > 10. Sin navegador disponible: código 6 `browser_unavailable` y el `handoff`, que siempre funciona.

- **S4** — Límites del dueño vigentes, verbatim:
  > LÍMITES: nada inventado; no toques main fuera de esta release; no --force sin autorización; no toques la firma de docs/legal.md; gate con `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` (nunca | tail; restaurar check.log con `git checkout dev -- check.log`).

## Tasks

- T1 · S1–S4 · escritor `gentle-ai-worker` · `alicante doctor --clean`: flag en `internal/cli/doctor.go` + caso de uso en `internal/app` (sin red) que borra **entera** la raíz de sesiones de `tramitar` (cada directorio `sesiones/<id>` con ficha, conexión, perfil y capturas; best-effort de cierre de navegador/limpieza con los helpers existentes si aplica, sin dejar restos ni tocar fuera de `sesiones/`); `doctor` añade una comprobación de sesiones de tramitar (cuántas hay y que `doctor --clean` las borra; sin sesiones → missing/ok honesto), sin cambiar el esquema `schemas/doctor.json` (solo checks existentes); tests con `XDG_DATA_HOME`/dirs temporales (0700/0600, árbol anidado, ausente, `--clean` con args → uso 2, JSON/texto, otras rutas intactas); ayuda `doctorLong` y goldens `doctor.{txt,json}` si cambian; `docs/cli-spec.md`/`docs/feature-map.md` (fila doctor: `--clean` hecho) · commit: (pendiente)
- T2 · S1–S4 · escritor `gentle-ai-worker` · TRAMITA-06 no-go honesto y estado real en docs/mensajes: el proveedor `browserbase` sigue respondiendo `browser_unavailable` (código 6) pero con mensaje que dice la verdad (no se ofrece navegador remoto: el CLI abre la URL en tu navegador con `local`/`cdp` o da el handoff; tú te identificas y sigues), sin mencionar «pendiente TRAMITA-06»; actualizar textos de `--provider`/ayuda (`internal/cli/do.go`), descripción de la herramienta MCP (`internal/mcp/tools_tramitar.go`), tests/goldens `do-session-browserbase.txt`, `do-session-provider-usage.txt`, `internal/browser/browser_test.go`, `internal/app/tramitar_sesiones_test.go`; `docs/feature-map.md` fila `do` (Estado real: TRAMITA-01..05 y 07 hechas, 06 no-go por decisión del dueño —se llega a la URL y la persona se identifica—, 08 abierta cuando el dueño recorra más), `docs/cli-spec.md` §9 y `docs/mcp.md` §8 (browserbase fuera de alcance por decisión del dueño; `--allow-tramitar` global sigue como está), `README.md` si menciona browserbase, `CHANGELOG.md` `[Unreleased]` (Changed: `doctor --clean` y estado de `browserbase`). No cambiar el enum de proveedores del esquema `schemas/tramitar_session.json` ni retirar `browserbase` del enum de entrada MCP (se acepta y responde `browser_unavailable` honesto; sin cambio de esquema) · commit: (pendiente)
- T3 · S1–S4 · escritor `gentle-ai-worker` + padre · tests, `gofmt`/`go vet`/`staticcheck`, gate completo y `check.log` restaurado, review adversarial con informe `odd/reviews/TRAMITA-09.md`, PR a `dev` con CI verde y merge `--rebase` · commit: (pendiente)

## Log

L1 (orden del dueño, 2026-12-21, verbatim):
> ok pues vamos a dejar terminado TRAMITAR

Al preguntarle por TRAMITA-06 (browserbase), TRAMITA-08 y `--allow-tramitar`
global respondió:
> No quiero que tramites solo, sino que llegues a la url de donde hay que pulsar para empezar a tramitar, como en el empadronamiento que se abría la pagina para entrar c on cl@ve
> lo dejamos asi de momento e iremos actualizando
> Dejarlo como está

L2 (estado hallado, 2026-12-21): `doctor` no tiene `--clean` ni mira sesiones de `tramitar` (`internal/cli/doctor.go`, `internal/app/doctor.go`; `docs/feature-map.md:815` lo declara pendiente); `browserbase` responde `browser_unavailable` con mensaje «no está disponible todavía (es la tarea TRAMITA-06)» en `internal/browser/browser.go`, `internal/cli/do.go`, `internal/mcp/tools_tramitar.go`, con tests/goldens que lo fijan; `docs/feature-map.md:91` dice «TRAMITA-01..08» hechos aunque 06 y 08 no lo están; `--allow-tramitar` global solo está declarado pendiente en `docs/cli-spec.md` §9 (ARRANQUE §5.2 no lo lista; el dueño decidió dejarlo como está). El flujo pedido por el dueño (abrir la URL y que la persona se identifique con `local`/`cdp`) ya existe (`procedures do plan` muestra la URL de inicio y `start` abre Chrome visible; empadronamiento abre la página del BPM para Cl@ve/certificado).

L3 (decisiones técnicas del agente, 2026-12-21): (a) `doctor --clean` borra la raíz completa `sesiones/` del directorio de datos (todas las sesiones: fichas, conexión, perfil, capturas), con best-effort de cierre de navegador usando los helpers existentes, y `doctor` añade una comprobación de sesiones de tramitar sin cambiar el esquema `doctor.json` (mismos campos de check); (b) TRAMITA-06 se documenta como no-go por decisión del dueño (sin navegador remoto autónomo) manteniendo `browserbase` aceptado y respondiendo `browser_unavailable` con mensaje honesto, sin cambio de esquema; (c) catálogo se queda en 3 trámites; `--allow-tramitar` global se queda como está.

L4 (evidencia observada al cierre de TRAMITA-09, 2026-12-21): T1 y T2 implementados y revisados. `doctor --clean` borra la raíz `sesiones/` entera con `TramitarSessionsClean` (cierre best-effort del navegador acotado a `tramitarCleanupTimeout = 3s` vía `ConnectTimeout` en `browser.Options`, rechazo de raíz symlink con `Lstat`, singular/plural, fallo de limpieza como check en error sin tumbar el resto del diagnóstico) y `doctor` añade siempre el check `tramitar-sessions` (missing/ok/error, pista `doctor --clean`); sin cambio de campos de `doctor.json`. TRAMITA-06 documentado como no-go honesto: `browserbase` sigue aceptado y responde `browser_unavailable` (6) con mensaje que dice la verdad (sin navegador remoto autónomo; `local`/`cdp` abre la URL o se da el handoff para que la persona se identifique con Cl@ve/certificado), sin «pendiente TRAMITA-06» en código/ayuda/MCP/goldens y con la descripción del enum de `schemas/tramitar_session.json` corregida (solo descripción). Docs al día (`feature-map` con estado real: TRAMITA-01..05 y 07 hechas, 06 no-go, 08 abierta y catálogo en 3; `cli-spec` §9; `mcp.md` §8; CHANGELOG [Unreleased]); `--allow-tramitar` global sin cambios. Review adversarial `jd-judge-a` en dos rondas (`odd/reviews/TRAMITA-09.md`): JD-A-001 y JD-A-002 (MEDIUM) y JD-A-003/004/006 (LOW) y JD-A-005 (NIT) corregidos y verificados (descripción del esquema, timeout acotado con tests de loopback colgado, symlink rechazado, afirmaciones de red matizadas, singular exacto, fallo dentro del check). Gate del padre `bash scripts/check.sh > check.log 2>&1` → EXIT=0 (12m12s antes de correcciones; 9m53s final); `check.log` restaurado con `git checkout dev -- check.log`. `docs/legal.md` y `docs/ARRANQUE.md` sin tocar. Con esto `tramitar` queda cerrado: 3 trámites recorridos, proveedores `local`/`cdp`, `browserbase` no-go honesto, `doctor --clean` operativo.
