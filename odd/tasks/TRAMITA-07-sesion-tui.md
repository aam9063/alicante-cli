# TRAMITA-07 · La vista de la TUI para la sesión de tramitar

Rama `al/tramita-07` (worktree `alicante-cli-wt/tramita-07`) desde `dev` · ola 8
(agentes y publicación) · `internal/tui/` con tests `teatest` y goldens de
pantalla. Última pieza de la ola 2B: la pantalla de la sesión de tramitar (fase,
campos y botones; la vista en directo se abre en el navegador), llamando a las
mismas funciones de `internal/app` que la CLI y el MCP — las sesiones de
TRAMITA-04 (`internal/app/tramitar_sesiones.go`) — sin parsear nada por su
cuenta. El catálogo sigue vacío (TRAMITA-05/DEP-08 esperan el recorrido real del
dueño), así que el estado «sin trámites» de la pantalla es honesto y los tests
usan el catálogo y el navegador inyectados, como ya hacen los de `internal/app`.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 8: agentes y publicación»), verbatim:
  > | TRAMITA-07 | TUI: vista de sesión de tramitar |

- **S2** — La TUI (docs/ARRANQUE.md §5.4), verbatim:
  > **TUI (TUI-01..03).** Pantalla de inicio (banner + índice), una pantalla por grupo, el buscador, y vistas de detalle para norma (con navegación por artículos), oposición (con historial de estados), cita (huecos por día) y sesión de tramitar (fase, campos, botones; la vista en directo se abre en el navegador). Llama a las mismas funciones de `internal/app` que la CLI y el MCP; no parsea nada por su cuenta.

- **S3** — Subcomandos de la sesión (docs/ARRANQUE.md §5.1), verbatim:
  > | `procedures do start ID [--provider local\|cdp\|browserbase]` | `tramitar iniciar` | Abre la sesión y devuelve `session.id`, fase y, si es remota, la vista en directo |
  > | `procedures do status SESSION` | `tramitar estado` | Fase (`identification`, `form`, `signature`, `receipt`, `page`, `outside`), campos y botones de la página, y qué toca ahora |
  > | `procedures do fill SESSION --data JSON` | `tramitar rellenar` | Rellena por `ref` o por etiqueta. Rechaza campos prohibidos |
  > | `procedures do click SESSION TEXT [--confirm]` | `tramitar pulsar` | Pulsa un botón. Los que presentan exigen `--confirm`; los de firma, nunca |
  > | `procedures do shot SESSION` | `tramitar captura` | PNG de la página para enseñársela a la persona (nunca en identificación) |
  > | `procedures do close SESSION` | `tramitar cerrar` | Cierra y borra perfil, capturas y URL de conexión |

- **S4** — Fases de `status` (docs/ARRANQUE.md §5.5), verbatim:
  > Fases de `status`: `identification` (Cl@ve, eIDAS, FNMT, AutoFirma: el CLI no lee, no escribe, no captura), `form`, `signature`, `receipt`, `page` (sede sin formulario) y `outside` (otra web: parar y preguntar). Cada estado trae `next`, una frase con lo que toca, y `message_for_person`.

- **S5** — Salvaguardas que tocan a la vista (docs/ARRANQUE.md §5.5, P-13), verbatim:
  > 1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.
  > 4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen `--confirm`. Sin él: código 2 `confirmation_required` y una captura de lo que se va a presentar para enseñarla.
  > 5. Adjuntar archivos lo hace la persona en la ventana.
  > 7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero `0600` que `close` borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.
  > 10. Sin navegador disponible: código 6 `browser_unavailable` y el `handoff`, que siempre funciona.

- **S6** — Códigos de salida (docs/ARRANQUE.md §6.3), verbatim:
  > | 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |
  > | 3 | `auth_required`, `person_action_required` | Hace falta Cl@ve o certificado (trae `handoff`), o la sesión de tramitar espera a la persona (identificarse, firmar, adjuntar) |
  > | 4 | `not_found` | Cita, norma, convocatoria, sesión o vigilancia inexistente |
  > | 6 | `network`, `source_unavailable`, `browser_unavailable` | Sin red y sin caché; o no hay navegador, proveedor o sesión para tramitar (vuelve al `handoff`) |

- **S7** — Restricciones duras aplicables (AGENTS.md §5.1 y §2), verbatim:
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Banner y color solo con terminal en stdin y stdout; nunca con `--json`, en tubería o en CI; `NO_COLOR` y `ALICANTE_NO_BANNER` respetados | `internal/tui/banner_test.go` + test punta a punta |
  > | Solo `internal/browser` importa chromedp; `internal/tramitar` es puro (sin navegador ni red) | `internal/archtest` |
  > | Ningún test de PR toca la red | `httpx` en modo test falla si el host no es `127.0.0.1` |

  Y §2, verbatim:
  > | TUI | `make tui-smoke` (teatest con tamaño fijo y golden de pantalla: inicio con banner e índice, buscador, una pantalla por grupo) |

- **S8** — Límites del dueño (2026-12-16), verbatim:
  > LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anotá las lecturas en origen con fecha, P-12); no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona; los nombres oficiales de instalaciones se dejan (decisión mía); ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

## Tasks

- T1 · S1–S7 · escritor `gentle-ai-worker` · `internal/tui/`: pantalla de la sesión de tramitar (`viewTramitarSession` o el nombre que siga el patrón de las vistas existentes) que muestra **fase** (`identification`, `form`, `signature`, `receipt`, `page`, `outside`), `next` y `message_for_person` de `tramitar.Info`, los **campos** leídos en vivo (ref, etiqueta, tipo, obligatorio; nunca contraseñas ni valores), los **botones** visibles y el resultado de las acciones; la vista en directo: si la sesión es remota y hay URL de vista en directo, se muestra para abrirla en el navegador (la TUI no lanza navegadores ni ejecuta nada del sistema; la URL de conexión nunca se muestra —`tramitar.RedactURLs`/`RedactConnectionURL` ya en `internal/app`/`internal/browser`); las acciones disponibles en la vista (iniciar con un trámite del catálogo, estado, rellenar, pulsar con `--confirm` que pide la acción a la persona, captura, cerrar) llaman a las **funciones de `internal/app`** de TRAMITA-04 (misma puerta que la CLI/MCP, con un seam inyectable como `WithLoader`/`WithSearcher` para los tests: fábrica de sesiones de `internal/app` inyectada); con el catálogo vacío el estado es honesto (lo dice y nombra `alicante procedures do list`); teclas coherentes con la TUI (`esc` vuelve, `q` sale fuera de la caja, confirmación explícita antes de presentar); `NO_COLOR` y el tamaño fijo de los tests respetados; `internal/tui` no importa `internal/browser`, `internal/tramitar` ni `internal/source` (solo `internal/app` y los paquetes de contrato) · commit: (pendiente)
- T2 · S7 · escritor `gentle-ai-worker` · tests `teatest` + goldens en `internal/tui/testdata/golden/` (pantalla de sesión con fase `form`, campos y botones con datos de un doble inyectado; fase `identification` sin campos ni captura posible; estado `outside`; estado sin trámites con el catálogo vacío; `esc` de vuelta y `q` saliendo), `make tui-smoke` en verde, `go test ./internal/tui/... ./internal/app/... ./internal/archtest/... -count=1`; actualizar `docs/feature-map.md` donde corresponda (la fila de `do`/`tramitar` y la pantalla TUI) y el golden de ayuda/index si cambia algo visible · commit: (pendiente)
- T3 · S1–S8 · escritor `gentle-ai-worker` · verificación: `gofmt -l internal/`, `go vet ./internal/tui/...`, `staticcheck ./internal/tui/...`, `go test ./internal/tui/... ./internal/app/... ./internal/archtest/... -count=1`, `make tui-smoke`, `bash scripts/lint_comments.sh`, `bash scripts/scan_pii.sh`, `make build`; que ningún test toque el directorio real de datos (`XDG_DATA_HOME` temporal o inyección); Log con RED/GREEN observado y S# cubiertos · commit: (pendiente)

## Log

L1 (orden del dueño, 2026-12-18, verbatim):
> 1

Referido al candidato 1 del resumen: «TRAMITA-07: vista TUI de la sesión de tramitar (fase, campos, botones; la vista en directo se abre en el navegador) — es la pieza que falta de la ola 2B».

L2 (decisión técnica del agente, 2026-12-18): la pantalla de sesión no habla con `internal/browser` ni con `internal/tramitar` desde `internal/tui` (la regla de capas solo deja `internal/app` y los paquetes de contrato): se inyecta una fábrica/gestor de sesiones apoyado en las funciones de `internal/app` de TRAMITA-04, igual que `WithLoader` y `WithSearcher` en las pantallas existentes. La TUI no abre navegadores ni ejecuta comandos del sistema: enseña la vista en directo para que la persona la abra y nunca muestra la URL de conexión. Con el catálogo vacío, la pantalla lo dice honestamente y nombra el comando de la CLI. Las acciones que presentan exigen confirmación explícita de la persona en la propia pantalla (como `--confirm` en la CLI); los botones de firma no se pulsan nunca.

L3 (implementación T1–T3, 2026-12-18):

- **T1** — Pantalla de la sesión de tramitar en `internal/tui/session.go` (`sessionView`), alcanzada con el atajo `3` (CITAS Y TRÁMITES) → `enter` en «tramitar» (también desde el resultado de `search`), por la excepción en `load()`/`enter()`/`openSearchHit` de `internal/tui/navigate.go` y `search.go` (la fila `tramitar` abre la vista de sesión antes de consultar el loader). Seam `Sessions` (catálogo + las seis sesiones de TRAMITA-04, mismas firmas que la CLI usa) con `WithSessions` para los tests y el valor por defecto sobre `internal/app` que `Run` instala en `internal/tui/tui.go`. La pantalla muestra fase, `next` y `message_for_person` del `Status`/`Start`, campos leídos en vivo (ref, etiqueta, tipo, obligatorio; nunca valores ni campos prohibidos ni adjuntos, filtrados con `app.TramitarFieldShowable`, nuevo método de lectura en `internal/app/tramitar_sesiones.go` que reexporta `tramitar.CheckField`), botones visibles, la vista en directo solo para sesión remota con URL existente (la URL de conexión no aparece nunca) y el resultado de las acciones. Acciones: `enter` inicia (proveedor y TTL por defecto), `s` estado, `r` rellenar (dos pasos: ref/etiqueta y valor; el rechazo de campo prohibido se muestra tal cual), `p` pulsar (dos pasos: texto y confirmación; el `s` de la persona es el `--confirm` y sin él no se envía nada), `c` captura, `x` cerrar (con su propio `s`). Con el catálogo vacío la pantalla lo dice y nombra `alicante procedures do list`. Teclas: `esc` vuelve, `q` sale fuera de un prompt (dentro es un carácter), `ctrl+c` siempre; `NO_COLOR` respetado (salida sin color, tamaño fijo 80x24 en los tests). `internal/tui` no importa `internal/browser`, `internal/tramitar` ni `internal/source` (solo `internal/app`, `internal/output` en el test).
- **T2** — Tests y goldens en `internal/tui/testdata/golden/`: `smoke-session-form-80x24.txt` (fase form con campos y botones del doble, sesión remota con vista en directo), `smoke-session-identification-80x24.txt` (sin campos ni botones, `message_for_person`, captura rechazada y mostrada tal cual), `smoke-session-outside-80x24.txt`, `smoke-session-receipt-80x24.txt` y `smoke-session-empty-catalog-80x24.txt` (catálogo vacío honesto). Comportamiento en `internal/tui/session_test.go`: el resultado de una búsqueda de «tramitar» abre la pantalla, inicio desde el catálogo, campo de contraseña nunca mostrado, `fill` sin eco del valor y con el `--data` JSON exacto enviado al seam, rechazo de campo prohibido, click sin `sí` no envía nada y con `s` envía `confirm: true`, botón de firma rechazado honestamente, captura y cierre con confirmación, `esc` de vuelta (grupo → inicio), `q` que sale y que es carácter dentro del prompt, `ctrl+c` siempre, vista en directo solo remota, error de inicio mostrado. `make tui-smoke` en verde. No cambia ningún golden de ayuda/índice de `internal/cli` (no hay comando nuevo); el Feature Map actualiza la fila `do` (Pantalla TUI, Buscable, Código) y la sección de la TUI (UX-01, Verificación).
- **T3** — Verificación observada (todas contra `dev` 015b069 más este cambio):
  - RED: `go test ./internal/tui/ -run TestSession -count=1` → fallo de compilación (`undefined: WithSessions, tramitarRowKey, viewSession, sesPromptNone, sesCatalog…`): la pantalla no existía. Dos correcciones durante el GREEN: falta del campo `sesCatalog` y choque método/campo `sesAction` (el método pasó a `runSesAction`); dos tests de camino de acceso usaban el modelo sin el loader que la raíz de composición siempre instala y caían en la pantalla de uso — corregidos en los tests, no en el código.
  - GREEN: `go test ./internal/tui/ -run 'TestSession|TestTramitar' -count=1` → ok; goldens generados con `go test ./internal/tui/ -run TestSmokeSession -update-golden -count=1` y revisados a mano (sin valores, sin campo prohibido, sin URL de conexión).
  - `gofmt -w` sobre los ficheros tocados; `gofmt -l internal/` → vacío.
  - `go vet ./internal/tui/...` → ok. `staticcheck ./internal/tui/...` → ok tras quitar un helper no usado y una asignación muerta del propio test nuevo.
  - `go test ./internal/tui/... ./internal/app/... ./internal/archtest/... -count=1` → ok (tui 0.443s, app 9.832s, archtest 19.583s).
  - `make tui-smoke` → ok. `bash scripts/lint_comments.sh` → OK. `bash scripts/scan_pii.sh` → OK. `make build` → ok (`bin/alicante.exe`).
  - Aislamiento: la suite de `internal/tui` pasa con un `XDG_DATA_HOME` temporal y este queda vacío tras la corrida (0 entradas): ningún test escribe el directorio real de datos — los tests inyectan el seam y `Run` (el único sitio que construye `app.New` para sesiones) no se ejecuta en tests.
- S# cubiertos: S1, S2 (la vista de la sesión de tramitar), S3 (las seis acciones de sesión con el mismo seam de `internal/app`), S4 (fases con `next` y `message_for_person`), S5 (salvaguardas 2, 4, 6 y 7 en la vista: campos prohibidos ocultos y su rechazo mostrado, confirmación de la persona antes de presentar, la vista en directo solo remota y la URL de conexión nunca), S6 (los rechazos llegan con su código de `internal/app` y se muestran tal cual), S7 (archtest en verde: `tui` solo habla con `internal/app` más contratos; tests sin red y con `NO_COLOR`; `make tui-smoke` con tamaño fijo), S8 (nada inventado: los datos de los goldens son del doble inyectado y el catálogo vacío se dice con sus palabras).
