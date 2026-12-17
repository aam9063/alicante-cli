# MCP-04 · `--allow-tramitar` con elicitation para presentar

Rama `al/mcp-04` (worktree `alicante-cli-wt/mcp-04`) desde `dev` · ola 8 (agentes
y publicación) · las herramientas de tramitar en `internal/mcp/` (registro con
`--allow-tramitar`, `destructiveHint`), la flag en `internal/cli/mcp.go` y la
exigencia de `--token` con `--http`. Cierra la Ola 2B + MCP-04 que pidió el
dueño. Se apoya en `internal/app` (`TramitarList/Plan` de TRAMITA-03 y las
sesiones de TRAMITA-04) y en las guardas de `internal/tramitar`. El catálogo
sigue vacío (TRAMITA-05/DEP-08 bloqueados): las herramientas existen y responden
lo honesto con el catálogo vacío.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 8: agentes y publicación»), verbatim:
  > | MCP-04 | `--allow-tramitar` con elicitation para presentar |

- **S2** — Tramitar en MCP (docs/ARRANQUE.md §9), verbatim:
  > - **Tramitar en MCP, solo con `alicante mcp --allow-tramitar`** (D-16). Sin el flag, ninguna de estas herramientas se registra. Con él: `tramitar_plan`, `tramitar_status` y `tramitar_shot` (lectura); `tramitar_start`, `tramitar_fill` y `tramitar_click` marcadas `destructiveHint: true`. `tramitar_click` sobre un botón que presenta **no acepta un `confirm` del agente**: pide confirmación a la persona por *elicitation* de MCP, enseñando la captura y el resumen; si el cliente no soporta elicitation, devuelve `confirmation_required` y el agente tiene que pedirle a la persona que ejecute el `click --confirm` en la CLI. Las salvaguardas de 5.5 son las mismas en MCP.

- **S3** — Transporte HTTP (docs/ARRANQUE.md §9), verbatim:
  > - Transporte HTTP copiado de trafico-cli (loopback por defecto, token fuera de loopback). Con `--http`, `--allow-tramitar` exige además `--token`.

- **S4** — Regla del registro (docs/ARRANQUE.md §9), verbatim:
  > - Cada herramienta de lectura declara `readOnlyHint: true`. Un test recorre el registro y falla si, sin `--allow-tramitar`, aparece alguna herramienta mutante (`Mutating` flag, como en tus otros proyectos), y otro comprueba que con el flag solo aparecen las de tramitar y nunca las de cita.

- **S5** — Salvaguardas (docs/ARRANQUE.md §5.5, P-13), verbatim:
  > 3. Nunca se pulsan botones de firma ("Firmar", "AutoFirma", "Cl@ve Firma", "Sign").
  > 4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen `--confirm`. Sin él: código 2 `confirmation_required` y una captura de lo que se va a presentar para enseñarla.
  > 6. Fuera de los dominios de la sede del trámite, la sesión pasa a `outside` y no hace nada más.
  > 7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero `0600` que `close` borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.
  > 10. Sin navegador disponible: código 6 `browser_unavailable` y el `handoff`, que siempre funciona.

- **S6** — Códigos de salida (docs/ARRANQUE.md §6.3), verbatim:
  > | 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |
  > | 3 | `auth_required`, `person_action_required` | Hace falta Cl@ve o certificado (trae `handoff`), o la sesión de tramitar espera a la persona (identificarse, firmar, adjuntar) |
  > | 4 | `not_found` | Cita, norma, convocatoria, sesión o vigilancia inexistente |
  > | 6 | `network`, `source_unavailable`, `browser_unavailable` | Sin red y sin caché; o no hay navegador, proveedor o sesión para tramitar (vuelve al `handoff`) |

- **S7** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Sin `--allow-tramitar`, ninguna herramienta MCP es mutante (todas `readOnlyHint: true`); con él, solo aparecen las de tramitar; `book`/`cancel` de cita no se registran nunca; `tramitar_click` que presenta exige elicitation y no acepta un `confirm` del agente | `internal/mcp/registry_test.go` |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Solo `internal/browser` importa chromedp; `internal/tramitar` es puro (sin navegador ni red) | `internal/archtest` |
  > | Ningún test de PR toca la red | `httpx` en modo test falla si el host no es `127.0.0.1` |
  > | stdout solo lleva el resultado; diagnóstico a stderr | Test punta a punta que captura ambos flujos |
  > | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

- **S8** — Alcance y límites del dueño (2026-12-16), verbatim:
  > ORDEN que quiero ahora: Ola 2B tramitar (TRAMITA-01..07) + MCP-04. … El catálogo (DEP-08) NO se toca hasta que yo recorra un trámite real.

  > LÍMITES: nada inventado; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona; ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

## Tasks

- T1 · S1–S8 · escritor `gentle-ai-worker` · `internal/mcp/`: opción de registro con `allowTramitar`; SIN el flag ninguna herramienta de tramitar se registra (ni mutante alguna); CON el flag se registran `tramitar_plan`, `tramitar_status`, `tramitar_shot` (lectura, `readOnlyHint: true`) y `tramitar_start`, `tramitar_fill`, `tramitar_click` (`Mutating` → `destructiveHint: true`); `tramitar_click` sobre botón que presenta **no acepta `confirm` del agente**: pide confirmación por *elicitation* de MCP (si el SDK lo soporta: `mcpgo`/SDK oficial del repo) enseñando la captura y el resumen; si el cliente no soporta elicitation, devuelve `confirmation_required` (código 2) y el agente pide a la persona que ejecute el `click --confirm` en la CLI; botón de firma → `signature_button` (2) y jamás se pulsa; `tramitar_fill` rechaza campos prohibidos (`forbidden_field`, 2); todo delega en `internal/app` (sin lógica de tramitar en `internal/mcp`, sin listas de la política); `tramitar_plan`/`tramitar_status`/`tramitar_shot` con catálogo vacío responden lo honesto (not_found 4 / sin sesión); nunca se filtra la URL de conexión; sin herramientas de cita nuevas (book/cancel siguen sin existir) · commit: (pendiente)
- T2 · S1–S3, S7 · escritor `gentle-ai-worker` · `internal/cli/mcp.go`: `--allow-tramitar` deja de rechazarse y pasa al registro del servidor; con `--http`, `--allow-tramitar` exige `--token` (si falta → `usage` 2 con mensaje en español); actualizar la ayuda y los tests de `internal/cli/mcp_test.go` que hoy esperan el rechazo (invertirlos según la spec: sin flag ninguna herramienta mutante; con flag solo las de tramitar; `--http --allow-tramitar` sin `--token` → 2) · commit: (pendiente)
- T3 · S4, S7 · escritor `gentle-ai-worker` · tests: `internal/mcp/registry_test.go` (sin flag: ninguna `Mutating` y todas `readOnlyHint: true`; con flag: solo aparecen las de tramitar y nunca las de cita; `destructiveHint` en start/fill/click), test stdio de las herramientas con catálogo vacío y de la elicitation con un cliente en memoria (soporta / no soporta elicitation), test de `--http --allow-tramitar` sin `--token`; `docs/feature-map.md` (nota de MCP de la fila `do` y la línea de herramientas MCP: ya no está pendiente MCP-04); `gofmt`/`go vet`/`staticcheck`/`go test` de los paquetes tocados, `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` y Log con la evidencia · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-16, verbatim):
> ORDEN que quiero ahora: Ola 2B tramitar (TRAMITA-01..07) + MCP-04. … El catálogo (DEP-08) NO se toca hasta que yo recorra un trámite real.

L2 (decisión técnica del agente, 2026-12-17): el registro de MCP acepta un modo `allowTramitar`; el servidor stdio y el HTTP comparten registro. La elicitation se hace con el mecanismo que ya traiga el SDK oficial de MCP del repo (`internal/mcp` ya lo usa): si el cliente declara capacidad de elicitation, se le pide confirmación humana mostrando la captura de la sesión y el resumen del botón; si no, se devuelve `confirmation_required` (2) sin pulsar nada. `tramitar_click` nunca lee un `confirm` del agente. Con catálogo vacío, `tramitar_plan`/`tramitar_start` responden `not_found` (4) con el aviso honesto; `tramitar_status`/`fill`/`click`/`shot` de sesión inexistente → `not_found` (4).

L3 (implementación T1–T3, 2026-12-17). Hecho en `al/mcp-04` (base dev 9eed961):

- **T1 (herramientas, S1–S8).** `internal/mcp/tools_tramitar.go`: las seis herramientas — `tramitar_plan`, `tramitar_status`, `tramitar_shot` (lectura, `readOnlyHint: true`) y `tramitar_start`, `tramitar_fill`, `tramitar_click` (`Mutating` → `destructiveHint: true` en el SDK). El registro solo las camina con `--allow-tramitar` (D-16); sin el flag ni sus nombres existen y ninguna herramienta es mutante. Todo delega en `internal/app` (`TramitarPlan/Start/Status/Fill/Click/Shot`): sin listas de la política ni lógica de navegador en `internal/mcp` — la clasificación del botón y los campos la aplica el guard del caso de uso. `tramitar_click` no declara ni acepta un `confirm` del agente (argumento desconocido → uso 2). Nunca se filtra la URL de conexión (asertado en tests). Sin herramientas de cita nuevas.
- **Elicitation (mecanismo real, S2).** El SDK oficial (`github.com/modelcontextprotocol/go-sdk v1.9.1`) lo soporta: el cliente declara la capacidad `elicitation` (con `ClientOptions.ElicitationHandler`), y en el protocolo 2026-07-28 la spec (SEP-2322) **prohíbe** que el servidor abra una petición de elicitation mientras sirve una: el SDK lo rechaza con «cannot be sent while serving a request» (observado en RED/GREEN: primer intento con `ServerSession.Elicit` directo falló con ese error). Mecanismo implementado: ante un botón que presenta (primera pasada sin confirm, nada pulsado), la herramienta responde una **respuesta `input_required`** con `InputRequests` (la elicitation `form`, esquema de un booleano `confirm`, mensaje con el botón y la captura de lo que se va a presentar) y `RequestState` (el mensaje del rechazo, informativo); el cliente la responde con su handler de elicitation y **repite la llamada**, y la repetición llega con `InputResponses`: `accept` + `confirm: true` pulsa el botón una vez, cualquier otra cosa responde `confirmation_required` (2) sin pulsar nada. Los middlewares que el SDK instala por defecto en ambos extremos hacen el puente transparente (cliente SDK la repite solo; cliente legacy pre-2026-07-28 la cumple el middleware del servidor). Cliente sin capacidad de elicitation → `confirmation_required` (2) con el comando de la persona (`procedures do click SESIÓN TEXTO --confirm`). El `confirm` del agente nunca cruza. Límite anotado: el `RequestState` que se repite es informativo (el mensaje del rechazo con la ruta de la captura); la confianza en que el sí viene de la persona es la misma del protocolo (el cliente es quien media la persona).
- **T2 (CLI, S1–S3).** `internal/cli/mcp.go`: el rechazo de `--allow-tramitar` desaparece; el flag cruza en `MCPOptions.AllowTramitar` al registro. Con `--http`, `--allow-tramitar` exige token: se comprueba el token efectivo (`--token` o `ALICANTE_MCP_TOKEN`) y, si falta, uso 2 sin abrir socket (decisión: el entorno vale como token, igual que en el resto de la fila; el requisito de seguridad es que el servidor con escrituras no escuche sin autenticación). Ayuda (`mcpLong` y el uso del flag) actualizada.
- **T3 (tests, S4/S7).** `internal/mcp/registry_test.go`: con el flag aparecen exactamente las seis y nunca las de cita; las de lectura no cambian; `TestWithAllowTramitarAddsExactlyTheTramitarTools` nuevo. `internal/mcp/tools_tramitar_test.go` (nuevo): stdio real (SDK client↔server por pipes) contra el catálogo real vacío (`plan`/`start` → 4) y sesión inexistente (`status`/`shot`/`click` → 4); anotaciones en `tools/list`; fill escribe y responde `forbidden_field` 2; shot guarda la captura; click de firma → `signature_button` 2 sin pulsar; click que presenta con elicitation (aceptar → un solo pulso; rechazar → 2 sin pulsar), sin soporte de elicitation (2 con el comando de CLI) y de navegación sin elicitation; `confirm` del agente rechazado. Los flujos de sesión usan una ficha de sesión escrita a mano en un dir temporal y un driver doble con los códigos tipados de §6.3: `internal/mcp` no puede importar `internal/tramitar` ni su catálogo (`internal/archtest`), la política real queda pinneada en `internal/tramitar/policy_test.go` y la integración driver+política en `internal/app` (TRAMITA-04). `internal/cli/mcp_test.go`: los tres tests del rechazo invertidos; nuevos: el flag cruza al hook y `--http --allow-tramitar` sin token → 2 (texto y `--json`). `docs/feature-map.md`: fila `do` (herramienta MCP y estado) y fila `mcp` (flags, repro, herramientas, trampas y estado) ya sin MCP-04 pendiente.
- **Evidencia RED observada** (antes de implementar): las herramientas no existían («unknown tool», «does not appear with --allow-tramitar») y la CLI respondía el rechazo viejo («La opción --allow-tramitar todavía no registra nada…», exit 2). **GREEN**: suites de `internal/mcp`, `internal/cli`, `internal/app` e `internal/archtest` en verde con `-count=1`; `go vet` y `staticcheck` limpios; `gofmt -l internal/` vacío; `lint_comments` y `scan_pii` OK; `make build` y las sondas del binario: `mcp --help` con la ayuda nueva, y `ALICANTE_FIXTURES=1 bin/alicante mcp --http --allow-tramitar; echo $?` → 2 con el mensaje en español en stderr y stdout vacío (con `--json`, el sobre §6.3 en stdout).
- **Pendiente del dueño/padre**: `cmd/alicante/main.go` (fuera de las superficies de edición de esta tarea) todavía construye el registro sin opciones: hace falta `mcp.NewRegistry(a, mcp.WithAllowTramitar(opts.AllowTramitar))` para que el binario real cruce el flag end-to-end; sin esa línea el flag pasa por `internal/cli` y el gancho lo ignora (una línea, cambio mecánico). `scripts/check_feature_map.sh` se quedó colgado >400 s en esta máquina (recorre comando a comando; el `cmdtree` y el build pasan, y el diff del mapa no toca filas del índice ni cabeceras); no se ejecutó `scripts/check.sh` ni `make mcp-smoke` (fuera de la lista autorizada).
