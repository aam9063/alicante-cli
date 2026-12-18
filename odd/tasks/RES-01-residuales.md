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
  `bash scripts/scan_pii.sh` → OK; `make build` → binario generado. No se
  ejecutó `scripts/check.sh` (orden del dueño para esta tarea) ni se tocó
  `check.log`, `docs/legal.md` ni `docs/ARRANQUE.md`.
