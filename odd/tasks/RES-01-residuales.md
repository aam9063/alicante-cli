# RES-01 · Residuales no bloqueantes de las reviews de MCP-04 y TRAMITA-04

Rama `al/res-01` (worktree `alicante-cli-wt/res-01`) desde `dev` · cierre de la ola
2B + MCP-04 · los cinco hallazgos residuales de la re-judgment que quedaron
anotados como seguimiento en `odd/reviews/MCP-04.md` y `odd/reviews/TRAMITA-04.md`.
Son fallos seguros hoy (nunca pulsan ni leen de más), pero dejan una capacidad a
medias (elicitation de presentar por HTTP sin estado), fricción (reintento con
argumentos inválidos consume la confirmación) o documentación/comentario
incompletos. No se toca el catálogo ni se añaden capacidades nuevas.

## Specs

- **S1** — Tramitar en MCP (docs/ARRANQUE.md §9), verbatim:
  > - **Tramitar en MCP, solo con `alicante mcp --allow-tramitar`** (D-16). Sin el flag, ninguna de estas herramientas se registra. Con él: `tramitar_plan`, `tramitar_status` y `tramitar_shot` (lectura); `tramitar_start`, `tramitar_fill` y `tramitar_click` marcadas `destructiveHint: true`. `tramitar_click` sobre un botón que presenta **no acepta un `confirm` del agente**: pide confirmación a la persona por *elicitation* de MCP, enseñando la captura y el resumen; si el cliente no soporta elicitation, devuelve `confirmation_required` y el agente tiene que pedirle a la persona que ejecute el `click --confirm` en la CLI. Las salvaguardas de 5.5 son las mismas en MCP.

- **S2** — Salvaguardas que tocan (docs/ARRANQUE.md §5.5), verbatim:
  > 1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.
  > 4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen `--confirm`. Sin él: código 2 `confirmation_required` y una captura de lo que se va a presentar para enseñarla.
  > 7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero `0600` que `close` borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.
  > 9. Una acción por comando, sin bucles ni reintentos de clic. Si un clic no cambia la página, se dice y se para.

- **S3** — Residuales verbatim de la re-judgment de MCP-04 (odd/reviews/MCP-04.md):
  > JD-A-R2-001 (LOW: sobre HTTP sin estado, un reintento de elicitación llega en otra sesión efímera y la primera pasada se repite; es fail-safe —nunca pulsa sin la respuesta aceptada—, pero la elicitación de presentar no se puede completar por HTTP; seguimiento)
  > JD-A-R2-002 (NIT: un reintento con argumentos inválidos consume la elicitación pendiente y obliga a preguntar otra vez)
  > JD-A-R2-003 (NIT: el comando de CLI que sugiere el mensaje lleva el texto del botón sin comillas; con espacios hay que entrecomillarlo)

- **S4** — Residuales verbatim de la re-judgment de TRAMITA-04 (odd/reviews/TRAMITA-04.md):
  > JD-A-R2-001 (ventana sub-segundo entre la guarda y la firma previa al clic, misma clase que la de `Fields()/Buttons()`, expone solo longitud y hash)
  > JD-A-R2-002 (el comentario del código no detalla que un registro corrupto con endpoint de bucle puede terminar un CDP propio de la persona; acotado a bucle y documentado como tradeoff)

- **S5** — Límites del dueño (2026-12-16), verbatim:
  > LÍMITES: nada inventado; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona; ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

- **S6** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Sin `--allow-tramitar`, ninguna herramienta MCP es mutante (todas `readOnlyHint: true`); con él, solo aparecen las de tramitar; `book`/`cancel` de cita no se registran nunca; `tramitar_click` que presenta exige elicitation y no acepta un `confirm` del agente | `internal/mcp/registry_test.go` |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Solo `internal/browser` importa chromedp; `internal/tramitar` es puro (sin navegador ni red) | `internal/archtest` |

## Tasks

- T1 · S1, S3, S6 · escritor `gentle-ai-worker` · MCP: la elicitación pendiente se identifica por el **token de estado que emite el servidor** (no por la identidad del objeto sesión), de modo que un reintento que llega en otra petición HTTP sin estado, con el `RequestState` emitido, se honra una sola vez; un `input_responses` en una primera llamada sin token emitido sigue siendo primera pasada y no pulsa; el token sigue siendo de `crypto/rand`, one-shot y con TTL; se mantiene el rechazo de `confirm` del agente y la ausencia de pulsación sin aceptación · commit: (pendiente)
- T2 · S3 · escritor `gentle-ai-worker` · MCP: los argumentos se validan **antes** de consumir la elicitación pendiente (un reintento inválido no gasta la confirmación); el comando de CLI que sugiere el mensaje (elicitation y camino sin soporte) entrecomilla el texto del botón cuando hace falta para que se pueda pegar tal cual (`alicante procedures do click <sesión> 'Presentar solicitud' --confirm`) · commit: (pendiente)
- T3 · S2, S4 · escritor `gentle-ai-worker` · `internal/browser`: re-clasificar la URL inmediatamente antes de evaluar la firma previa y posterior al clic (y, en lo posible, de las lecturas de campos/botones) para que una navegación a un dominio de identificación en esa ventana no se lea; si la URL dejó de ser sede, devolver el error tipado correspondiente sin evaluar el JS. `internal/app/tramitar_sesiones.go`: ampliar el comentario de `tramitarStoredProviderOf` para decir explícitamente que un registro corrupto con endpoint de bucle también puede ser un CDP propio de la persona apuntado a bucle (tradeoff a favor de la salvaguarda 7) · commit: (pendiente)
- T4 · S1–S6 · escritor `gentle-ai-worker` · tests de cada cosa (HTTP sin estado: dos POST con el mismo `RequestState` pulsan una sola vez; reintento inválido no consume; comando entrecomillado; re-clasificación antes de la firma con una prueba de que el guard corre antes de evaluar el JS; comentario al día), `docs/feature-map.md` si la trampa de MCP sobre el reintento lo menciona; `gofmt`/`go vet`/`staticcheck`/`go test` de los paquetes tocados; `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` y Log con la evidencia · commit: (pendiente)

## Log

L1 (orden del dueño, 2026-12-18, verbatim):
> vale pues empieza por el 1

Referido al punto 1 del resumen de la sesión: «Residuales no bloqueantes anotados en las reviews» (S3 y S4).

L2 (decisión técnica del agente, 2026-12-18): la elicitación pendiente pasa a estar indexada por el token de estado que el servidor emite en la respuesta `input_required` (el protocolo lo devuelve en el reintento como `RequestState`), no por la identidad del objeto de sesión: es lo que permite que el reintento funcione sobre HTTP sin estado y elimina a la vez la reutilización de direcciones. El token es la capacidad: aleatorio de `crypto/rand`, de un solo uso, con TTL, y la primera llamada con `input_responses` pero sin token emitido se sirve como primera pasada y no pulsa nada. La validación de argumentos va antes de consumir el token. Nada de esto abre una vía nueva para presentar sin la aceptación de la persona.

L3 (evidencia observada del worker, 2026-12-18): implementados T1–T4 en
`internal/mcp`, `internal/browser`, `internal/app` y `docs/feature-map.md`.

- **T1 · S1, S3 (JD-A-R2-001), S6** — La elicitation pendiente ya no se
  indexa por (sesión, token) sino por el token de estado solo, que el
  servidor emite con `crypto/rand` (16 bytes, hex), es de un solo uso
  (se borra bajo mutex antes de honrar), tiene TTL de 15 min con purga y
  nunca llega al payload del manejador (el manejador recibe su propio
  contexto como `CallSession.RequestState`). `internal/mcp/server.go`
  pierde `callSessionKey`: el reintento con el `RequestState` emitido se
  honra aunque llegue en otro POST sin estado de HTTP. Una primera llamada
  con `input_responses` sin token emitido sigue siendo primera pasada.
  Evidencia nueva: `TestElicitationRegistryHonorsAMatchingRetryOnce`,
  `TestElicitationRegistryRefusesForgedTokens` (falsificado, vacío y ya
  consumido), `TestElicitationRegistryMintsDistinctTokens`,
  `TestElicitationRegistryExpiresTheAnswerWindow` y, sobre el transporte
  HTTP real sin estado, `TestTramitarClickStatelessHTTPRetryPressesOnce`
  (dos POST: primera pasada → `input_required` con estado; reintento con
  `InputResponses`/`RequestState` en otro POST → pulsa exactamente una
  vez; repetición del reintento aceptado → primera pasada de nuevo, sin
  segunda pulsación) y
  `TestTramitarClickStatelessHTTPForgedInputResponsesIsAFirstPass`
  (`input_responses` falsificados en primera llamada → primera pasada, sin
  pulsación, y el estado que devuelve es un token del servidor, nunca el
  falsificado). Detalle del SDK v1.9.1 observado al construir la prueba:
  por HTTP sin estado la capacidad de elicitation viaja en el `_meta` de
  cada petición (SEP-2575/2577) y el cliente del SDK la declara solo con
  `ElicitationHandler`; el cliente manual de la prueba lo lleva. Con eso,
  `SupportsElicitation()` funciona petición a petición y la elicitación de
  presentar se completa por HTTP, que era la capacidad a medias del
  hallazgo.
- **T2 · S3 (JD-A-R2-002, JD-A-R2-003)** — Los argumentos del click se
  validan con un lector compartido (`tramitarClickArgs`, el mismo del
  primer pase) que `callHandler` ejecuta sobre un reintento ANTES de
  consumir el token (`Tool.sessionArgs`): un reintento inválido responde
  su error de uso sin gastar la confirmación, y el reintento válido con el
  mismo token pulsa una vez. RED observado con la validación
  desactivada temporalmente: el reintento válido tras uno inválido se
  servía como primera pasada (la prueba falló con «0 text contents», es
  decir, `input_required` en vez de pulsación). El comando de CLI que
  sugieren los mensajes (elicitation, camino sin soporte y reintento sin
  respuesta) entrecomilla el texto del botón cuando lleva espacios
  (`cliQuote`): literal comprobado contra `internal/cli/do.go`
  (`runDoClick`: `SESSION TEXT [--confirm]`, fila `do` bajo `procedures`)
  → `alicante procedures do click <sesión> 'Presentar solicitud'
  --confirm`; las pruebas fijan ese literal para los tres mensajes.
- **T3 · S2, S4 (JD-A-R2-001, JD-A-R2-002)** — `internal/browser`: nueva
  guarda `guardSedeReadNow` (lee la URL en vivo con `Location` y
  re-clasifica con `tramitar.ClassifyURL` vía `tramitar.GuardRead`, así el
  error tipado es el de la política: `person_action_required`/3 para
  identificación, `outside_sede`/2 para fuera) aplicada justo antes de
  evaluar `signatureJS` previo al clic —si la URL dejó de ser sede no se
  evalúa el JS y no se pulsa nada— y una segunda re-clasificación justo
  antes de `signatureJS` posterior (la ventana de la espera de settle, de
  hasta 5 s): si la página dejó de ser sede no se lee y el veredicto se
  mantiene como el de la rama ya revisada («un clic que sale de la sede es
  un cambio», `true`), porque la pulsación ya ocurrió; el error tipado es
  el del camino previo a la pulsación. `Fields()`/`Buttons()` ya
  re-clasificaban en el momento de la lectura (su propio `CurrentURL` +
  `GuardRead`): se documenta en su comentario, sin cambio de conducta.
  Prueba unitaria sin navegador:
  `TestGuardSedeReadDecidesAtTheMomentOfTheRead` (sede legible; Cl@ve →
  `person_action_required`/3; fuera → `outside_sede`/2; `autofirma` en la
  propia sede → identificación). Honesto: la ventana sub-segundo en sí (la
  navegación entre la guarda y la firma) no se puede fijar de forma
  determinista sin un gancho en el navegador; lo que queda fijado es la
  decisión del ayudante y que cada evaluación de firma pasa por la guarda
  en el momento de la lectura (revisión de código). La e2e de navegador
  (build tag `browser`) no se tocó, así que no se reejecutó
  `make browser-e2e`. `internal/app/tramitar_sesiones.go`: comentario de
  `tramitarStoredProviderOf` ampliado (registro corrupto con endpoint de
  bucle puede ser un cdp propio apuntado a bucle: la limpieza lo termina
  también; acotado a bucle y a fichas ya ilegibles, tradeoff a favor de la
  salvaguarda 7). Sin cambio de conducta: los tres tests de registro
  corrupto existentes siguen en verde.
- **T4 · S1–S6** — `docs/feature-map.md` (fila mcp, trampa): la frase «por
  sesión y estado» era falsa tras T1; ahora describe el índice por token
  emitido, el reintento honrado en otro POST sin estado, el rechazo de
  repetidos/falsificados, la validación previa al consumo y el
  entrecomillado. Verificación observada: `gofmt -l internal/` → vacío;
  `go vet ./internal/mcp/ ./internal/browser/ ./internal/app/` → OK;
  `staticcheck` en los tres paquetes → OK; `go test ./internal/mcp/...
  ./internal/browser/... ./internal/app/... ./internal/archtest/...
  -count=1` → ok los cuatro; `bash scripts/lint_comments.sh` → OK;
  `bash scripts/scan_pii.sh` → OK; `make build` → binario generado. El gate
  completo (`scripts/check.sh`) no corre en este worktree de agente: lo
  ejecutó el orquestador antes de esta ronda (`bash scripts/check.sh >
  check.log 2>&1; echo EXIT=$?` → **EXIT=0 en 12m 11s**, sobre el estado
  previo a esta corrección) y lo volverá a ejecutar al cierre de esta ronda,
  antes del PR; `check.log` no se toca aquí, ni `docs/legal.md` ni
  `docs/ARRANQUE.md`.

L4 (ronda de corrección 1 tras la revisión adversaria jd-judge-a, 2026-12-18):
cerrados los cinco hallazgos de la ronda (JD-A-001..005) en `internal/mcp`,
`internal/browser`, `docs/feature-map.md` y este fichero.

- **JD-A-001 (HIGH)** — La elicitación pendiente ya no se honra por el token
  solo: `internal/mcp/elicitation.go` guarda en la entrada, junto al contexto
  y al TTL, la **foto de la operación que la persona vio** (`elicitedOp`:
  sesión + texto exacto del botón, los mismos valores que el manejador
  validó al pedir la elicitación) y `take(token, op)` solo honra y consume
  cuando el reintento nombra esa misma operación, en exacto. Un reintento
  con otra sesión u otro botón **no se honra y no consume la entrada**: se
  sirve como primera pasada (que nunca pulsa un botón que presenta) y el
  reintento legítimo con la sesión y el texto elicitados sigue funcionando
  una sola vez; la entrada caduca por su TTL si nadie la reclama.
  `internal/mcp/server.go` calcula la operación con un lector nuevo de la
  herramienta (`Tool.sessionOp`, en `internal/mcp/registry.go`, el mismo
  `tramitarClickArgs` del primer pase) y la usa al emitir el token y al
  honrar el reintento; si el servidor no puede nombrar los argumentos, no
  honra nada y no emite un token muerto. RED observado antes del arreglo
  (`go test ./internal/mcp/ -run 'TestTramitarClickRetryForAnother|...'`):
  **sobre HTTP sin estado, el reintento con otra sesión PULSABA el botón de
  esa otra sesión** («the retry for another session pressed the button over
  HTTP: [Presentar solicitud]», el hallazgo tal cual), y en stdio el
  reintento legítimo tras uno con otra sesión u otro botón se servía como
  primera pasada (la prueba falló con «0 text contents», es decir,
  `input_required` en vez de pulsación). GREEN observado después:
  `TestTramitarClickRetryForAnotherSessionIsAFirstPass`,
  `TestTramitarClickRetryForAnotherButtonIsAFirstPass`,
  `TestTramitarClickStatelessHTTPRetryForAnotherSessionIsAFirstPass` (con
  dos sesiones reales del almacén y el reintento cruzado de sesión sobre
  otro POST) y `TestElicitationRegistryKeepsTheEntryWhenTheRetryNamesAnotherOperation`
  (otra sesión, otro botón y operación vacía: nada se honra, la entrada
  sigue y el reintento legítimo pulsa exactamente una vez) — todos en verde,
  y los test de elicitación previos adaptados a la firma nueva siguen en
  verde (`TestElicitationRegistryHonorsAMatchingRetryOnce`,
  `TestElicitationRegistryRefusesForgedTokens`,
  `TestElicitationRegistryMintsDistinctTokens`,
  `TestElicitationRegistryExpiresTheAnswerWindow`,
  `TestTramitarClickAcceptedRetryPlaysOnce`,
  `TestTramitarClickInvalidRetryDoesNotBurnTheConfirmation`,
  `TestTramitarClickStatelessHTTPRetryPressesOnce`).
- **JD-A-002 (MEDIUM)** — `cliQuote` (`internal/mcp/tools_tramitar.go`)
  entrecomilla ahora con comillas simples POSIX cualquier etiqueta que un
  shell partiría o expandiría (el conjunto seguro es alfabético, dígitos y
  `_@%+=:,./-`), con el apóstrofe incrustado a la manera POSIX (cerrar,
  `\'`, reabrir): `Presentar d'acte final` →
  `'Presentar d'\''acte final'`, pegable e inerte. RED observado:
  `cliQuote("Presentar d'acte final")` devolvía `'Presentar d'acte final'`
  (la sugería rota e inyectable) y `cliQuote("")` devolvía la cadena vacía.
  GREEN: `TestCliQuoteEscapesShellMetacharacters` (apóstrofe, `;`, comillas
  dobles, `$`, comillas invertidas, espacios, etiqueta plana sin comillas,
  id de sesión sin comillas, vacío) y
  `TestTramitarClickNoSupportNamesAnApostropheLabelSafely` (el mensaje de
  ausencia de soporte nombra el comando pegable con el apóstrofe escapado;
  la etiqueta entra en `presentingLabels` del doble para que el falso
  conductor la clasifique como la política).
- **JD-A-003 (LOW)** — `internal/browser/act.go`: la sonda de settle ya no
  va rodeada de lecturas: el `waitCtx` se crea antes de la clasificación, de
  modo que la re-clasificación es la sentencia inmediatamente anterior a la
  evaluación de `settleJS` (y se salta si la página dejó de ser sede) y hay
  una segunda re-clasificación inmediatamente después, antes de la firma
  posterior. El comentario dice honestamente, una vez para todo el paquete,
  que la ventana guarda-evalúa es inherente a cualquier evaluación de
  script — una navegación que aterrice entre la clasificación y la
  evaluación es una carrera que ninguna clasificación cierra — y que lo que
  hace la clasificación a ambos lados es estrechar esa ventana al instante
  entre dos sentencias contiguas: en una página de identificación o fuera
  de la sede no se evalúa nada.
- **JD-A-005 (LOW)** — `internal/browser`: costura nueva (`read.go`) por la
  que pasa todo lo que toca la página: `locateURL` (toda lectura de URL:
  `CurrentURL`, la re-clasificación alrededor del settle, `guardSedeReadNow`)
  y `evaluateJS` (todo script: `Fields`, `Buttons`, `Fill`, las sondas de
  firma y la de settle; `runJS` decodifica el valor JSON crudo que la
  costura devuelve). Con ella, `TestClickNeverEvaluatesAScriptOnAnIdentificationOrOutsidePage`
  fija de forma determinista, sin navegador, que `Click` nunca evalúa un
  script en una página que la política clasifica de identificación o fuera:
  cuatro escenarios (identificación y fuera entre la guarda y la firma
  previa → error tipado 3/2 y solo la lectura de botones; identificación
  tras el clic, antes del settle → se pulsa y el veredicto es cambio, sin
  settle ni firma; fuera durante el settle → sin firma posterior). Dos
  comprobaciones de mutación sobre el propio arreglo, observadas: quitando
  la llamada a `guardSedeReadNow` fallan los cuatro escenarios (la firma
  previa llegaba a evaluarse) y quitando la re-clasificación posterior al
  settle falla exactamente el escenario de fuera tras el settle («the
  post-click signature of an outside page must never run»); restaurado el
  código, los cuatro escenarios vuelven a verde y `git diff` no deja
  resto de la mutación. La costura mantiene la producción intacta: los test
  previos del paquete y `make browser-e2e` (Chrome real contra la sede
  falsa) pasan por ella sin cambio de conducta.
- **JD-A-004 (LOW)** — L3 corregida arriba: la evidencia del gate la aporta
  el orquestador (EXIT=0 en 12m 11s antes de esta ronda; lo volverá a
  ejecutar antes del PR). Este Log (L4) queda como registro de la ronda.
- **Verificación observada al cierre de la ronda** — `gofmt -w` en los
  paquetes tocados y `gofmt -l internal/` → vacío; `go vet ./internal/mcp/
  ./internal/browser/ ./internal/app/` → OK; `staticcheck
  ./internal/mcp/... ./internal/browser/...` → OK; `go test
  ./internal/mcp/... ./internal/browser/... ./internal/app/...
  ./internal/archtest/... -count=1` → ok los cuatro (mcp 1.654s, browser
  0.524s, app 3.761s, archtest 12.192s); `make browser-e2e` → ok (3.970s);
  `bash scripts/lint_comments.sh` → OK; `bash scripts/scan_pii.sh` → OK.
  `docs/feature-map.md`: la trampa de la fila `mcp` describe ahora la foto
  de la operación (JD-A-001) y el entrecomillado de cualquier metacarácter
  de shell (JD-A-002). No se tocó `check.log`, `docs/legal.md`,
  `docs/ARRANQUE.md` ni el catálogo de tramitar.
