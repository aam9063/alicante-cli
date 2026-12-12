# WATCH-01 / WATCH-02 · Review

Rama `al/watch-01-02` (base `add3c66`). Tareas: el motor de vigilancias, los
tipos de ARRANQUE §5.3 y todos los canales alcanzables.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), sobre el árbol completo y con el binario recompilado. La
implementación la empezó un worker acotado y la cerró el coordinador: el worker
se colgó una hora en un intérprete interactivo y dejó el árbol con dos
violaciones de arquitectura, así que lo cancelé y terminé yo.

## Veredicto

**Aprobado tras corregir.** La primera pasada devolvió «cambios necesarios» con
dos hallazgos bloqueantes reales —`watch run --json` rompía el contrato de
stdout y el tipo `appointment` estaba declarado servido sin sonda— más dos
mayores (el sink de fichero sin ruta fallaba como fuente caída, y el aviso de
escritorio de Windows no podía funcionar). Los ocho están resueltos o anotados,
cada uno con su test, y la verificación final se repitió sobre el árbol
corregido.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | bloqueante | `internal/app/watch.go` + `internal/cli/watch.go` | Con `--json`, el sink `stdout` escribía las líneas del aviso en **stdout**, antes del sobre: el contrato de §6.1 dejaba de parsear (`JSONDecodeError` en la línea 1) justo en el camino feliz. | **Corregido**: `app.WithWatchOutput(w)` fija el escritor del sink y el CLI pasa **stderr** con `--json`/`--jsonl` (`watchNoticesWriter`). Verificado con el binario: stdout parsea (`changed: true, delivered: {stdout: 1}`) y el aviso sale por stderr. Tests: `TestWatchRunStdoutSinkUsesTheInstalledWriter`, `TestWatchNoticesWriterFollowsTheContractFlag`. |
| JD-A-002 | bloqueante | `internal/watch/kind.go` + `internal/app/watch.go` | `appointment` se registraba como servido (y el README y la ayuda lo listaban) pero no tenía sonda: `watch run` respondía un «error de composición interna» con exit 6, como si la fuente estuviera caída. | **Corregido**: sonda real que lee el caso de uso de cita y devuelve el primer hueco como entrada (el asunto es `ÁREA-COLA`; sin el par, error de uso que nombra la forma). Verificado con el binario y el doble de cita: `hueco-A-P-2026-12-13-09:00`. Tests: `TestWatchAppointmentProbeReadsTheFirstSlot`, `TestWatchAppointmentProbeRejectsASubjectWithoutThePair`. |
| JD-A-003 | mayor | `internal/watch/sink_basic.go`, `errors.go` | El sink `file` sin `ALICANTE_WATCH_FILE` no fallaba cerrado como los demás: daba un error de entrega (exit 6), citaba un `--file RUTA` que no existe y duplicaba el punto final. | **Corregido**: responde `missingCredential(ALICANTE_WATCH_FILE, "file")` —uso, código 2— y `delivery()` conserva un solo punto. Test actualizado: `TestFileSinkEmptyPath`. |
| JD-A-004 | mayor | `internal/watch/sink_basic.go` (`desktopFor`, Windows) | El aviso de escritorio de Windows no podía funcionar: título y URL viajaban como argumentos sueltos (PowerShell los concatena al comando y lo rechaza) y el script nunca rellenaba los nodos del toast, así que el aviso saldría vacío. | **Corregido**: un único `-Command` con el script completo, título y URL interpolados como literales de PowerShell (`psSingleQuote`, que dobla comillas y quita saltos) y los dos nodos de `ToastText02` rellenos. Tests: `TestDesktopArgsPerOS`, `TestPSSingleQuoteEscapesTheQuotes`. |
| JD-A-005 | no bloqueante | `README.md` | Prometía `alicante schema watch`, y `schema` sigue siendo un stub: un agente que ejecutara lo que el README dice recibía exit 2. | **Corregido**: el README nombra los tres esquemas y dice que `alicante schema` es un stub. |
| JD-A-006 | no bloqueante | `internal/cli/watch.go` + `schemas/` | La respuesta de `watch run` no validaba contra ningún esquema: no existía la forma del sobre de `run`. | **Corregido**: `schemas/watch_run.json` y `TestWatchRunValidatesAgainstItsSchema`. |
| JD-A-007 | no bloqueante | `odd/reviews/` | Faltaba este informe (S12). | **Corregido**: es este fichero. |
| JD-A-008 | no bloqueante | varios | Olores: dos `var _ =` que mantenían código muerto, un doble punto en `delivery()`, una relectura de la config al guardar, un test que prometía un DNI sin usarlo, variables muertas en otro test y dos parámetros ignorados en `watchRunnerFor`. | **Corregido** todo: helpers muertos borrados, punto único, `watch add --json` reutiliza el spec que acaba de guardar, `TestNoticeJSONNeverCarriesDNI` mete ahora un DNI, un teléfono y un cuerpo y comprueba que no salen, y `watchRunnerFor` ya no finge parámetros. |

## Verificación

- `bash scripts/check.sh`: **exit 0**, `==> check: OK` (gofmt, build, vet,
  staticcheck, govulncheck, toda la suite, archtest, tui-smoke, lint_comments,
  scan_pii y su self-test, check_legal, check_feature_map, check_pdf_engine).
- **Diferencial contra `dev`**: con el binario de la rama y el de `origin/dev`,
  comparadas byte a byte `alicante`, `help`, `skills` y `--help` de las dieciocho
  filas restantes: sin diferencias (la única que apareció fue `skills`, porque la
  rama nació antes de AGENT-01; el rebase la iguala).
- **Con el binario y un doble local de cita** (`127.0.0.1`): `watch add` guarda
  en `config.toml` 0600; `watch list` lo relee; `watch run` guarda la línea base
  y no avisa; un cambio entrega el aviso; con `--json` el aviso sale por **stderr**
  y stdout es un sobre válido; `watch rm` borra y sale 4 con un id inexistente;
  `--every 5m` en `notice` sale 2 con el mínimo; `water` se guarda como «fuente
  pendiente (DIA-04)».
- Sinks: cada uno con su doble local — `httptest` para webhook, Telegram y ntfy;
  binario notificador falso en el `PATH` para escritorio (más los argumentos por
  SO pinchados); servidor SMTP mínimo en `127.0.0.1` — y los que necesitan
  credencial fallan cerrado nombrando la variable (`TestHTTPSinksFailClosedWithoutTheirCredential`).
- Nada escucha en `0.0.0.0` y ningún test sale de loopback.

## Riesgo

`Risk: item 3` — el cambio toca código compartido que otros comandos usan:
`internal/cli/commands.go` (tabla `bodies`), el `App` de `internal/app` y su
`Close`, `internal/config` (sección `watches` nueva en el TOML) y
`internal/archtest` (una excepción fijada más). El diferencial contra `dev`
sobre todas las filas y el golden de cada comando —que la suite compara byte a
byte y ninguno cambió— cubren esa superficie; la excepción de arquitectura está
pinzada por `TestWatchHTTPXAllowanceIsPinned` y documentada en AGENTS.md §5.1.

## Seguimiento (fuera de esta tarea)

- `alicante bulletin dogv` responde código 7 en vivo (observado el 2026-12-12);
  merece su propia tarea con captura y `docs/sources.md` al día.
- El worker acotado necesita, en el próximo encargo, superficies que incluyan
  `internal/config/` y los ficheros del `App` cuando la fila persiste estado:
  la mitad de este incidente fue mía por dárselas cortas.
