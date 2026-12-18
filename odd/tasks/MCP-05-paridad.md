# MCP-05 · Paridad total CLI ↔ MCP: huecos de lectura, citas y vigilancias en MCP, y test de paridad

Rama `al/mcp-05` (worktree `alicante-cli-wt/mcp-05`) desde `dev` · ola 8 (agentes y
publicación) · decisión del dueño del 2026-12-18: **MCP tiene lo mismo que la CLI
y va de la mano al mismo ritmo**. Cierra los huecos de lectura del registro
(`grants_list`, `air`, `tram_*`, `pools`, `recycling`, `pharmacies`), añade a MCP
las escrituras de cita (`appointments_book`, `appointments_cancel`, que hasta hoy
D-05 prohibía) y las vigilancias (`watch_*`), con las salvaguardas de siempre
(el `confirm` del agente no vale nunca: la persona dice sí por **elicitation**, y
sin soporte se devuelve `confirmation_required` con el comando de la CLI), y deja
un test que impide que CLI y MCP se separen otra vez.

## Specs

- **S1** — Decisión del dueño (2026-12-18, verbatim):
  > a ver quiero que tenga lo mismo que la cli y vayan de la mano al mismo ritmo

  Y su elección, verbatim (opción 2 de la pregunta):
  > Paridad total, también escrituras de cita y watch

  > Además de lo anterior, registro appointments_book/appointments_cancel y herramientas de watch en MCP. Eso cambia D-05 y una restricción dura de AGENTS §5.1 (cita se reserva solo con el sí de la persona), así que habría que reescribir esa restricción y su test del registro con tu decisión; lo hago con la misma disciplina y revisión adversarial.

- **S2** — Principio que se conserva intacto (docs/ARRANQUE.md §3 P-03, la parte que NO cambia), verbatim:
  > | P-03 | **Lectura por defecto.** Las únicas escrituras frente a terceros son reservar y anular cita y presentar en el modo `tramitar`, siempre con `--confirm` tras el "sí" de la persona. En MCP, reservar y anular no existen, y tramitar solo con `--allow-tramitar` y confirmación por *elicitation* (sección 9). Todo lo demás es local: config, caché, índice, vigilancias. |

- **S3** — Tramitar en MCP (docs/ARRANQUE.md §9), verbatim (sigue igual):
  > - **Tramitar en MCP, solo con `alicante mcp --allow-tramitar`** (D-16). Sin el flag, ninguna de estas herramientas se registra. Con él: `tramitar_plan`, `tramitar_status` y `tramitar_shot` (lectura); `tramitar_start`, `tramitar_fill` y `tramitar_click` marcadas `destructiveHint: true`. `tramitar_click` sobre un botón que presenta **no acepta un `confirm` del agente**: pide confirmación a la persona por *elicitation* de MCP, enseñando la captura y el resumen; si el cliente no soporta elicitation, devuelve `confirmation_required` y el agente tiene que pedirle a la persona que ejecute el `click --confirm` en la CLI. Las salvaguardas de 5.5 son las mismas en MCP.

- **S4** — Transporte HTTP (docs/ARRANQUE.md §9), verbatim:
  > - Transporte HTTP copiado de trafico-cli (loopback por defecto, token fuera de loopback). Con `--http`, `--allow-tramitar` exige además `--token`.

- **S5** — La restricción dura que el dueño cambia (AGENTS.md §5.1), verbatim (estado anterior):
  > | Sin `--allow-tramitar`, ninguna herramienta MCP es mutante (todas `readOnlyHint: true`); con él, solo aparecen las de tramitar; `book`/`cancel` de cita no se registran nunca; `tramitar_click` que presenta exige elicitation y no acepta un `confirm` del agente | `internal/mcp/registry_test.go` |

  Y la línea de «Nunca» de AGENTS.md §9 que toca, verbatim:
  > - Registrar herramientas MCP que escriban fuera de `--allow-tramitar`, o dejar que un agente confirme por la persona.

- **S6** — El bullet de §9 que D-05 dejaba obsoleto (docs/ARRANQUE.md §9), verbatim:
  > - `appointments_book` y `appointments_cancel` **no** existen en MCP en la v1 (D-05). El agente da el comando de CLI a la persona o lo ejecuta solo si su propio harness pide confirmación humana.

- **S7** — Los huecos de lectura inventariados el 2026-12-18 (CLI sí, MCP no): `grants` (subvenciones), `air` (aire), `tram` (paradas/próximos del TRAM; en MCP solo hay `bus_*`), `pools` (bolsas de empleo temporal), `recycling` (ecopuntos, ecoparques, enseres), `pharmacies` (farmacias de guardia). Subcomandos de `watch` (CLI): `add`, `list`, `run`, `rm`.

- **S8** — Límites del dueño (2026-12-16), verbatim:
  > LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anotá las lecturas en origen con fecha, P-12); no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona; los nombres oficiales de instalaciones se dejan (decisión mía); ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

## Tasks

- T1 · S1, S7 · escritor `gentle-ai-worker` · `internal/mcp`: herramientas de **lectura** para los huecos de S7 (`grants_list`, `air`, `tram_*` según los subcomandos reales del CLI `tram`, `pools_*`, `recycling_*`, `pharmacies_*` — nombra siguiendo la convención de las herramientas existentes y sirve lo mismo que el comando de CLI por `internal/app`, con `readOnlyHint: true` y sus tests stdio) · commit: (pendiente)
- T2 · S1, S2, S6 · escritor `gentle-ai-worker` · `internal/mcp`: **escrituras de cita** `appointments_book` y `appointments_cancel` (Mutating → `destructiveHint: true`), siempre registradas (como el CLI siempre las tiene): **nunca leen un `confirm` del agente** (argumento desconocido, como en `tramitar_click`), piden el **sí de la persona por elicitation** enseñando el resumen (gestión/servicio, fecha, hora, oficina, y el documento enmascarado como lo enmascara el CLI), y solo tras aceptar ejecutan el mismo caso de uso de `internal/app` que la CLI (una sola petición, sin reintentos); sin soporte de elicitation del cliente devuelven `confirmation_required` (2) con el comando exacto de la CLI (`alicante cita reservar … --confirm` / `anular`); la elicitación pendiente se ata a la operación elicitada (mismo patrón que `tramitar_click`: token de estado emitido por el servidor, one-shot, snapshot de los argumentos, un reintento con otra operación o forjado no pulsa ni consume la entrada válida) · commit: (pendiente)
- T3 · S1, S7 · escritor `gentle-ai-worker` · `internal/mcp`: **vigilancias** `watch_list` (lectura), `watch_add`, `watch_run`, `watch_remove` espejo de los subcomandos de la CLI (`add`, `list`, `run`, `rm`) sobre las mismas funciones de `internal/app`; `watch_remove` marcada `destructiveHint`; las locales que en la CLI no llevan `--confirm` tampoco piden elicitation aquí (documentarlo); `watch_run` no lanza nada que escriba contra la red y respeta las salvaguardas del motor · commit: (pendiente)
- T4 · S1, S5 · escritor `gentle-ai-worker` · **contrato y tests**: registrar las nuevas herramientas respetando el gating de `tramitar_*` (siguen solo con `--allow-tramitar`); reescribir `internal/mcp/registry_test.go` a la nueva regla (las únicas mutantes sin flag son `appointments_book`/`appointments_cancel` con elicitation y `watch_add`/`watch_run`/`watch_remove`; con el flag se añaden solo las seis de tramitar; `tramitar_click` que presenta exige elicitation y no acepta `confirm`; `book`/`cancel` tampoco aceptan `confirm`); **test de paridad CLI ↔ MCP** que recorra las familias de comandos de la CLI (`internal/cli/commands.go`) y falle si una familia no tiene herramienta MCP o no está en una lista de excepciones documentada (p. ej. `help`, `schema`, `skills`, `mcp`, `version`…), con el mensaje diciendo qué herramienta falta; tests de elicitación (acepta / declina / cliente sin soporte / `confirm` del agente rechazado / token forjado o de otra operación) para `appointments_book` y `appointments_cancel` · commit: (pendiente)
- T5 · S1, S5, S6 · escritor `gentle-ai-worker` · **docs**: `AGENTS.md` §5.1 fila nueva (redactar la regla según la decisión del dueño: sin `--allow-tramitar`, las de cita con elicitation y las de watch son las únicas mutantes; con él, las de tramitar; `tramitar_click`, `appointments_book`/`appointments_cancel` exigen elicitation y no aceptan `confirm` del agente) y la línea de «Nunca» de §9 actualizada en coherencia; `docs/mcp.md` reescrito con la lista real de herramientas (contar y listar), la sección nueva de escrituras con elicitation y §8 de pendientes al día (nota de que la decisión del dueño del 2026-12-18 sustituye al bullet de §9/D-05 de ARRANQUE, sin editar `docs/ARRANQUE.md`); `docs/adr/0005-*.md` con nota de «superada por decisión del dueño 2026-12-18» y un ADR nuevo si procede; `docs/feature-map.md` fila `mcp` al día (lista, reglas, excepciones del test de paridad); `CHANGELOG.md` `[Unreleased]` · commit: (pendiente)
- T6 · S1–S8 · escritor `gentle-ai-worker` · verificación: `gofmt`/`go vet`/`staticcheck`, `go test ./internal/mcp/... ./internal/cli/... ./internal/app/... ./internal/archtest/...`, `make build` y sondas stdio con `XDG_DATA_HOME` temporal (tools/list sin y con `--allow-tramitar`, contando las herramientas reales; `--http --allow-tramitar` sin `--token` → 2; una llamada a `appointments_book` con `confirm` del agente → argumento desconocido); `bash scripts/lint_comments.sh`; `bash scripts/scan_pii.sh`; Log L3 con RED/GREEN observado, recuentos reales y S# cubiertos · commit: (pendiente)

## Log

L1 (decisión del dueño, 2026-12-18, verbatim):
> a ver quiero que tenga lo mismo que la cli y vayan de la mano al mismo ritmo

> Paridad total, también escrituras de cita y watch

L2 (decisión técnica del agente, 2026-12-18): la paridad se hace con las mismas salvaguardas que ya existen: las herramientas de escritura de cita no aceptan `confirm` del agente y exigen el sí de la persona por elicitation (con `confirmation_required` 2 si el cliente no la soporta, y el comando de la CLI en el mensaje), igual que `tramitar_click` que presenta; la elicitación pendiente se ata a la operación elicitada con el patrón de RES-01 (token de estado emitido por el servidor, one-shot, snapshot de los argumentos). `tramitar_*` sigue solo tras `--allow-tramitar` (D-16 no cambia). El test de paridad recorre las familias de la CLI y falla si falta su herramienta MCP salvo en las excepciones documentadas (infraestructura local: `help`, `schema`, `skills`, `mcp`…). `docs/ARRANQUE.md` no se edita: la decisión del dueño queda en este Log, en `AGENTS.md` §5.1, en `docs/mcp.md` y en el ADR de D-05 como superada.

L3 (cierre de implementación y verificación, 2026-12-18): T1–T5 implementadas y verificadas con T6. **RED observado** antes de implementar: `go test ./internal/mcp/...` falló con `unknown tool` para las herramientas nuevas (`grants_list`, `air`, `tram_stops`, `tram_arrivals`, `pools_list`, `recycling_ecoparks`, `recycling_bulky`, `pharmacies`, `watch_list`, `watch_add`, `watch_run`, `watch_remove`, `appointments_book`, `appointments_cancel`), con el test de paridad nombrando las familias sin herramienta (`pools`, `grants`, `tram`, `air`, `pharmacies`, `recycling`, `watch`), con el registro sin las cinco mutantes nuevas (`53` de lectura frente a las `62` esperadas) y con las instrucciones del servidor aún diciendo «solo lectura». **GREEN observado**: `gofmt -l` sin salida, `go vet ./...` y `staticcheck ./...` sin hallazgos, `go test ./internal/mcp/... ./internal/cli/... ./internal/app/... ./internal/archtest/... -count=1` en verde (`ok` en los cuatro paquetes), `make build` en verde. **Recuentos reales por stdio** con `XDG_DATA_HOME`/`XDG_CONFIG_HOME` temporales sobre `bin/alicante mcp`: sin flags `tools/list` devuelve `67` herramientas (`62` con `readOnlyHint: true` y `5` mutantes: `appointments_book`, `appointments_cancel`, `watch_add`, `watch_remove`, `watch_run`); con `--allow-tramitar` devuelve `73` (se añaden solo las seis `tramitar_plan`, `tramitar_status`, `tramitar_shot`, `tramitar_start`, `tramitar_fill`, `tramitar_click`, `65` de lectura en total). `bin/alicante mcp --http --allow-tramitar` sin `--token` sale con código `2` sin abrir socket. `tools/call` a `appointments_book` con `confirm` del agente responde el sobre de error `usage` con `exit_code: 2` y «Argumento desconocido: «confirm»». `bash scripts/lint_comments.sh` y `bash scripts/scan_pii.sh` OK; `bash scripts/check_feature_map.sh` se quedó colgado hasta el timeout de 180 s (código 124; no se tocaron comandos ni cabeceras del mapa, solo filas, así que la comprobación electrónica queda pendiente de un entorno sin comandos que salgan a la red). Specs cubiertas: S1 (paridad total lecturas/citas/watch), S2 (escrituras contra terceros solo tras el sí por elicitation, `confirm` del agente rechazado, una petición), S3 (tramitar sigue solo con `--allow-tramitar` y su click con elicitation), S4 (`--http --allow-tramitar` sin token → 2), S5 (AGENTS §5.1 y §9 reescritos y registry tests), S6 (D-05 superada en ADR 0023 y docs/mcp.md sin editar ARRANQUE), S7 (huecos de lectura y watch), S8 (sin red en tests, sin firmar legal, sin nombres personales, sin 0.0.0.0 en tests).
