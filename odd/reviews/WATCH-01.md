# WATCH-01 · review

Motor de vigilancias y sinks (ARRANQUE §15, Ola 7). Rama `al/watch-01-02`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), sobre el árbol completo y con el binario recompilado. La
implementación la empezó un worker acotado y la cerró el coordinador: el worker
se colgó una hora en un intérprete interactivo y dejó el árbol con dos
violaciones de arquitectura, así que se canceló y se terminó a mano.

## Veredicto

**Aprobado tras corregir.** La primera pasada devolvió «cambios necesarios»: el
contrato de `--json` se rompía con el sink `stdout`, el sink de fichero no
fallaba cerrado como los demás y el aviso de escritorio de Windows no podía
funcionar. Los cuatro hallazgos de esta mitad están resueltos, cada uno con su
test, y la verificación se repitió sobre el árbol corregido.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | bloqueante | `internal/app/watch.go` + `internal/cli/watch.go` | Con `--json`, el sink `stdout` escribía las líneas del aviso en **stdout**, antes del sobre: el contrato de §6.1 dejaba de parsear (`JSONDecodeError` en la línea 1) en el camino feliz. | **Corregido**: `app.WithWatchOutput(w)` fija el escritor del sink y el CLI pasa **stderr** con `--json`/`--jsonl` (`watchNoticesWriter`). Verificado con el binario: stdout parsea (`changed: true, delivered: {stdout: 1}`) y el aviso sale por stderr. Tests: `TestWatchRunStdoutSinkUsesTheInstalledWriter`, `TestWatchNoticesWriterFollowsTheContractFlag`. |
| JD-A-003 | mayor | `internal/watch/sink_basic.go`, `errors.go` | El sink `file` sin `ALICANTE_WATCH_FILE` no fallaba cerrado: daba error de entrega (exit 6), citaba un `--file RUTA` que no existe y duplicaba el punto final. | **Corregido**: responde `missingCredential(ALICANTE_WATCH_FILE, "file")` —uso, código 2— y `delivery()` conserva un solo punto. Test actualizado: `TestFileSinkEmptyPath`. |
| JD-A-004 | mayor | `internal/watch/sink_basic.go` (`desktopFor`, Windows) | El toast de Windows no podía funcionar: título y URL iban como argumentos sueltos (PowerShell los concatena al comando y lo rechaza) y el script nunca rellenaba los nodos del toast. | **Corregido**: un único `-Command` con el script completo, el par interpolado como literales de PowerShell (`psSingleQuote`) y los dos nodos de `ToastText02` rellenos. Tests: `TestDesktopArgsPerOS`, `TestPSSingleQuoteEscapesTheQuotes`. |
| JD-A-005 | no bloqueante | `README.md` | Prometía `alicante schema watch`, y `schema` sigue siendo un stub. | **Corregido**: el README nombra los esquemas y dice que `schema` es un stub. |
| JD-A-008 | no bloqueante | varios | `var _ =` que mantenían código muerto, doble punto en `delivery()`, relectura de la config al guardar y dos parámetros ignorados en `watchRunnerFor`. | **Corregido** todo. |

## Verificación

- `bash scripts/check.sh`: **exit 0**, `==> check: OK`.
- **Diferencial contra `dev`**: binario de la rama frente al de `origin/dev`,
  `alicante`, `help` y `--help` de las dieciocho filas restantes byte a byte →
  **cero diferencias**.
- **Con el binario y un doble local de cita en `127.0.0.1`**: `watch add` guarda
  en `config.toml` 0600, `watch list` lo relee, la primera ejecución guarda la
  línea base sin avisar, un cambio entrega el aviso, con `--json` el aviso sale
  por stderr y stdout es un sobre válido, `watch rm` sale 4 con un id
  inexistente y `--every 5m` en `notice` sale 2 con el mínimo.
- Sinks con doble local: `httptest` para webhook, Telegram y ntfy; binario
  notificador falso en el `PATH` para escritorio; SMTP mínimo en `127.0.0.1`.
  Los que necesitan credencial fallan cerrado nombrando la variable
  (`TestHTTPSinksFailClosedWithoutTheirCredential`). Nada escucha en `0.0.0.0`.

## Riesgo

`Risk: item 3` — el cambio toca código compartido (`internal/cli/commands.go`,
el `App` y su `Close`, `internal/config` y una excepción fijada más en
`internal/archtest`). El diferencial contra `dev` sobre todas las filas y los
goldens de cada comando —que la suite compara byte a byte y ninguno cambió—
cubren esa superficie; la excepción está pinzada por
`TestWatchHTTPXAllowanceIsPinned` y documentada en AGENTS.md §5.1.
