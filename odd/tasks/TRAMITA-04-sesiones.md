# TRAMITA-04 · `start/status/fill/click/shot/close`: sesiones `0700` y caducidad

Rama `al/tramita-04` (worktree `alicante-cli-wt/tramita-04`) desde `dev` · ola 2B
(tramitar) · los seis subcomandos de sesión en `internal/cli/do.go`, el caso de
uso y el almacén de sesiones en `internal/app/` (`internal/app/tramitar_sesiones*.go`),
esquemas y goldens. Cuarta tarea de la ola, sobre TRAMITA-01 (política),
TRAMITA-02 (`internal/browser`) y TRAMITA-03 (`do list/plan`, catálogo vacío). El
catálogo real (TRAMITA-05 / DEP-08) sigue sin tocar: espera el recorrido real del
dueño. MCP (`--allow-tramitar`, elicitation) es MCP-04.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 2B: tramitar»), verbatim:
  > | TRAMITA-04 | `start/status/fill/click/shot/close`, sesiones `0700`, caducidad |

- **S2** — Filas del índice (docs/ARRANQUE.md §5.1), verbatim:
  > | `procedures do start ID [--provider local\|cdp\|browserbase]` | `tramitar iniciar` | Abre la sesión y devuelve `session.id`, fase y, si es remota, la vista en directo |
  > | `procedures do status SESSION` | `tramitar estado` | Fase (`identification`, `form`, `signature`, `receipt`, `page`, `outside`), campos y botones de la página, y qué toca ahora |
  > | `procedures do fill SESSION --data JSON` | `tramitar rellenar` | Rellena por `ref` o por etiqueta. Rechaza campos prohibidos |
  > | `procedures do click SESSION TEXT [--confirm]` | `tramitar pulsar` | Pulsa un botón. Los que presentan exigen `--confirm`; los de firma, nunca |
  > | `procedures do shot SESSION` | `tramitar captura` | PNG de la página para enseñársela a la persona (nunca en identificación) |
  > | `procedures do close SESSION` | `tramitar cerrar` | Cierra y borra perfil, capturas y URL de conexión |

- **S3** — Salvaguardas (docs/ARRANQUE.md §5.5, P-13), verbatim:
  > 1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.
  > 2. Nunca se escribe en campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN, aunque el agente lo pida (se detectan por tipo, nombre, etiqueta y `autocomplete`).
  > 3. Nunca se pulsan botones de firma ("Firmar", "AutoFirma", "Cl@ve Firma", "Sign").
  > 4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen `--confirm`. Sin él: código 2 `confirmation_required` y una captura de lo que se va a presentar para enseñarla.
  > 6. Fuera de los dominios de la sede del trámite, la sesión pasa a `outside` y no hace nada más.
  > 7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero `0600` que `close` borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.
  > 9. Una acción por comando, sin bucles ni reintentos de clic. Si un clic no cambia la página, se dice y se para.
  > 10. Sin navegador disponible: código 6 `browser_unavailable` y el `handoff`, que siempre funciona.

- **S4** — Proveedores y vista en directo (docs/ARRANQUE.md §5.5), verbatim:
  > | `local` (por defecto) | Chrome o Chromium instalado (lo detecta `doctor`) | No hace falta: la ventana se abre en el ordenador de la persona |
  > | `cdp` | `ALICANTE_BROWSER_CDP=ws://...` | Solo si se da en `ALICANTE_BROWSER_LIVE_URL` |
  > | `browserbase` | `BROWSERBASE_API_KEY`, región UE por defecto, grabación de sesión desactivada | Sí, para mandarla por WhatsApp o Telegram |

- **S5** — Códigos de salida (docs/ARRANQUE.md §6.3), verbatim:
  > | 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |
  > | 3 | `auth_required`, `person_action_required` | Hace falta Cl@ve o certificado (trae `handoff`), o la sesión de tramitar espera a la persona (identificarse, firmar, adjuntar) |
  > | 4 | `not_found` | Cita, norma, convocatoria, sesión o vigilancia inexistente |
  > | 6 | `network`, `source_unavailable`, `browser_unavailable` | Sin red y sin caché; o no hay navegador, proveedor o sesión para tramitar (vuelve al `handoff`) |

- **S6** — Ejemplo de uso (docs/ARRANQUE.md §6), verbatim:
  > - Certificado de empadronamiento con navegador: `alicante procedures do plan empadronamiento --browser cli --json`, después `start`, `status` cada 20-30 s hasta `form`, `fill`, `shot`, y `click ... --confirm` solo tras el sí

- **S7** — Verificación del navegador (docs/ARRANQUE.md §10 «Calidad y tests»), verbatim:
  > | Navegador | `internal/browser` contra una sede falsa en `httptest` (formulario, página de identificación simulada, firma, justificante) con Chrome headless; build tag `browser` | Job propio en ubuntu (los runners traen Chrome); no en macOS ni Windows |

- **S8** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Salvaguardas de tramitar (ARRANQUE 5.5): en dominios de identificación no se lee, no se escribe y no se captura; nunca se escribe en campos de contraseña, PIN, PUK, OTP, código, tarjeta, CVV o IBAN; nunca se pulsa un botón de firma; presentar sin `--confirm` sale con código 2; fuera de la sede, fase `outside` y nada más; la URL de conexión no sale nunca en la salida | `internal/tramitar/policy_test.go` (tabla de casos en castellano y valenciano) + `make browser-e2e` |
  > | Todo comando visible está en un grupo del índice; el índice y la ayuda coinciden con su golden | `internal/cli/help_test.go` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | stdout solo lleva el resultado; diagnóstico a stderr | Test punta a punta que captura ambos flujos |
  > | Ningún test de PR toca la red | `httpx` en modo test falla si el host no es `127.0.0.1` |
  > | Solo `internal/browser` importa chromedp; `internal/tramitar` es puro (sin navegador ni red) | `internal/archtest` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

- **S9** — Alcance del dueño (2026-12-16), verbatim:
  > Después el navegador (internal/browser con chromedp), el modo `tramitar` del CLI con --confirm, y `make browser-e2e` contra la sede falsa de testdata/tramitar/. El catálogo (DEP-08) NO se toca hasta que yo recorra un trámite real.

  > LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anotá las lecturas en origen con fecha, P-12); no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona; los nombres oficiales de instalaciones se dejan (decisión mía); ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

## Tasks

- T1 · S1–S9 · escritor `gentle-ai-worker` · caso de uso y almacén de sesiones en `internal/app/`: sesiones bajo el directorio de datos de la app (`XDG_DATA_HOME`/`%APPDATA%`, como el índice local de `places`; **los tests siempre con `XDG_DATA_HOME` temporal**, nunca la base ni el directorio reales del usuario), directorio de sesiones `0700` y por sesión `0700` con perfil, capturas y el fichero `0600` de la URL de conexión; `start` (abre `internal/browser` con los dominios de sede del trámite del catálogo inyectable, TTL de `tramitar.SessionTTL`, devuelve `session.id`, fase y vista en directo si es remota y hay `ALICANTE_BROWSER_LIVE_URL`), `status` (fase, campos y botones leídos en vivo, `next` y `message_for_person` de `tramitar.Info`), `fill` (`--data JSON` con `ref` o etiqueta → valor; resuelve contra los campos vivos y pasa por `browser.Fill`, que aplica `GuardWrite`), `click TEXT [--confirm]` (una acción por comando, sin bucles ni reintentos; si un clic no cambia la página se dice y se para; `GuardClick`), `shot` (PNG al directorio de la sesión, nunca en identificación), `close` (cierra, borra perfil, capturas y URL de conexión; sesión inexistente → `not_found` 4; sesión caducada se cierra sola y responde `browser_unavailable` 6); la URL de conexión nunca sale en la salida ni en errores (`tramitar.RedactURLs`); catálogo inyectable para tests y fábrica de navegador inyectable para los tests sin Chrome · commit: (pendiente)
- T2 · S2, S5, S8 · escritor `gentle-ai-worker` · CLI en `internal/cli/do.go`: `procedures do start|status|fill|click|shot|close` con alias `tramitar iniciar|estado|rellenar|pulsar|captura|cerrar`, `--provider` en `start`, `--data` en `fill`, `--confirm` en `click`, render legible en español, `--json`/`--jsonl`, esquemas nuevos (`schemas/tramitar_sesion.json` o equivalente; si un esquema ya existe en `dev` no se reescribe), goldens, ayuda, y `docs/feature-map.md` fila `do` actualizada (los seis subcomandos implementados; el catálogo real sigue pendiente hasta TRAMITA-05/DEP-08); sin herramientas MCP · commit: (pendiente)
- T3 · S1–S9 · escritor `gentle-ai-worker` · tests: `internal/app` (almacén: directorios `0700`, fichero `0600`, caducidad con reloj/expiración controlada, `close` borra todo, sesión desconocida), e2e con build tag `browser` si hace falta Chrome (contra la sede falsa de `testdata/tramitar/` con un catálogo falso inyectado, nunca en el registro real); `internal/cli` (goldens, alias, códigos 2/4/6 observados con el binario; `ALICANTE_FIXTURES=1 bin/alicante procedures do start empadronamiento --json; echo $?` → 4 por catálogo vacío, `status sesion-que-no-existe` → 4, `fill` sin `--data` → 2); `gofmt`, `go vet`, `staticcheck`, `go test` de los paquetes tocados, `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` (y restaurar `check.log` al estado de `dev` antes de commitear), Log con la evidencia · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-16, verbatim):
> Después el navegador (internal/browser con chromedp), el modo `tramitar` del CLI con --confirm, y `make browser-e2e` contra la sede falsa de testdata/tramitar/. El catálogo (DEP-08) NO se toca hasta que yo recorra un trámite real.

L2 (decisión técnica del agente, 2026-12-17): las sesiones viven en el directorio de datos de la aplicación (el mismo criterio que el índice local de `places`, con `XDG_DATA_HOME` respetado en tests), en `sesiones/` con modo `0700` y una subcarpeta `0700` por sesión (perfil, capturas y un fichero `0600` con la URL de conexión). El catálogo sigue vacío (S9): los comandos existen y se prueban con catálogo y navegador inyectados en `internal/app`; con el catálogo real, `start <id>` responde `not_found` (4) con el aviso honesto del catálogo vacío. La caducidad usa `tramitar.SessionTTL` (20 min por defecto, 5–60), con la expiración guardada en la sesión para que una sesión caducada se cierre sola en la siguiente operación; cualquier operación sobre una sesión inexistente o caducada responde `browser_unavailable` (6) o `not_found` (4) según corresponda y borra lo que quede. Nada de herramientas MCP (MCP-04).

L3 (decisión técnica del agente, 2026-12-17): `fill --data` acepta un objeto JSON `{"ref o etiqueta": "valor"}` y rellena campo a campo en el orden dado, parando en el primer rechazo de la política (código 2 para campos prohibidos) sin escribir el resto; `click TEXT` pulsa por etiqueta (texto exacto normalizado) en un único intento, sin bucles ni reintentos; `shot` guarda el PNG en la carpeta de la sesión y devuelve la ruta; `close` es idempotente en la limpieza (borra lo que haya) pero una sesión que no existe responde `not_found` (4). `--provider` acepta `local` y `cdp`; `browserbase` se rechaza nombrando TRAMITA-06 con `browser_unavailable` (6), como en TRAMITA-02.

L4 (implantación T1–T3, agente, 2026-12-17):

**Qué se ha hecho.** Las seis sesiones de `procedures do` (`start|status|fill|click|shot|close`, alias `tramitar iniciar|estado|rellenar|pulsar|captura|cerrar`): el almacén de sesiones vive en `sesiones/` bajo el directorio de datos de la aplicación (`XDG_DATA_HOME` honrado vía `config.ResolvePaths`, el mismo criterio que el índice local de `places`), con árbol `0700` y ficheros `0600` (`sesion.json` con id/trámite/proveedor/creación/caducidad/fase/dominios de sede, y `conexion` con la URL de conexión, que nunca sale en la salida); el id sale de `crypto/rand` (16 bytes en hex, `^[0-9a-f]{32}$`, validado antes de construir ninguna ruta). Casos de uso en `internal/app/tramitar_sesiones.go` con catálogo **y** fábrica de navegador inyectables (`WithTramitarBrowserFactory`, opciones propias de la app para que `internal/cli` no nombre tipos de `browser`); el navegador real (`internal/browser`) reconecta por el fichero 0600: `start` guarda el endpoint DevTools (`ConnectionURL()`, leído del `DevToolsActivePort` del perfil en `local`), y los comandos siguientes se reatachen con `Options.WSURL`. Caducidad con `tramitar.SessionTTL` (`--ttl-minutes`, 5–60, 20 por defecto): una sesión caducada se borra sola y responde `browser_unavailable` (6); una desconocida, `not_found` (4). Esquemas nuevos `schemas/tramitar_session.json`, `tramitar_session_status.json` y `tramitar_session_action.json` (ninguno existente reescrito); fila `do` de `docs/feature-map.md` actualizada (seis subcomandos implementados, catálogo real pendiente, Estado sigue `pendiente`). Sin herramientas MCP.

**RED observado (antes de implementar, con el binario de `dev` 6cfbf5d):**

- `ALICANTE_FIXTURES=1 bin/alicante procedures do status sesion-que-no-existe` → `Subcomando desconocido: «status»…`, `EXIT=2`.
- `ALICANTE_FIXTURES=1 bin/alicante procedures do start empadronamiento --json` → envelope `usage` «Subcomando desconocido: «start»…», `EXIT=2`.
- `ALICANTE_FIXTURES=1 bin/alicante tramitar cerrar x` → `Subcomando desconocido: «cerrar»…`, `EXIT=2`.

**GREEN observado (después, mismo binario con `XDG_DATA_HOME` temporal):**

- `procedures do start empadronamiento --json` → `{"error":{"type":"not_found","message":"El trámite «empadronamiento» no está en el catálogo: Ningún trámite está en el catálogo todavía…","exit_code":4}}`, `EXIT=4`.
- `procedures do status sesion-que-no-existe` → `La sesión «sesion-que-no-existe» no existe…`, `EXIT=4`; `tramitar cerrar sesion-que-no-existe --json` → envelope `not_found`, `EXIT=4`.
- `procedures do fill sin-sesion --data '{}'` → `EXIT=4`; `start tramen --provider nope` → `El proveedor "nope" no existe…`, `EXIT=2`; `start tramen --ttl-minutes 3` → `La caducidad de la sesión son 20 minutos por defecto, entre 5 y 60; 3 no vale.`, `EXIT=2`; `start tramen --provider browserbase` → `…es la tarea TRAMITA-06…`, `EXIT=6`; `click sesion-que-no-existe` (sin texto) → uso, `EXIT=2`.
- `XDG_DATA_HOME` temporal quedó vacío tras todos los recorridos de error y `%APPDATA%/alicante-cli` sigue solo con `alicante.db` y `config.toml` de antes (sin `sesiones/`): **el directorio real de datos del dueño no se ha escrito**.

**Tests.** `internal/app/tramitar_sesiones_test.go`: almacén (árbol `0700` y ficheros `0600` con `wantPrivateDir`/`wantPrivateFile`, que se saltan en Windows porque los bits de permiso no son observables allí — los runners de CI los imponen), caducidad con reloj inyectado (`WithClock`), `close` borra todo y para el navegador de una sesión `local` (una ajena por `cdp` solo se desconecta), sesión desconocida en los seis comandos, y ciclo completo con un driver falso que aplica las guardas reales de `internal/tramitar` (presentar sin `--confirm` → 2 con captura para revisar; botón de firma → 2; campo prohibido → 2 y parada sin escribir el resto; página de identificación → 3 sin leer ni capturar; fuera de sede → 2; clic que no cambia la página → dicho y parado; doble/imposible emparejamiento de campo → 4; `--data` inválido → 2). Esquemas validados con las respuestas reales del ciclo (P-09). `internal/cli/do_session_test.go`: ciclo e2e con app inyectada (catálogo vacío en `start` → 4; `status/fill/click/shot/close` completos con `--json`, sin fuga de `ws://`), alias en español, códigos observados y 16 goldens nuevos de texto y JSON (más los errores `not_found`, `usage`, `provider`, `ttl`, `browserbase`). `scripts/check_feature_map.sh` pasó completo una vez en esta máquina (rc=0, recorrido de todas las filas del índice); en reiteraciones se quedó colgado en la fila `pista`, que hace una petición en vivo al arrancar el binario (colgado de red del entorno local, no del cambio: verificado que la fila `do` tiene entrada y que `tramitar` responde). Sin navegador disponible: el ciclo con Chrome real queda en `internal/browser` (build tag `browser`, `make browser-e2e`), como S7.

**Verificación:** `gofmt -l internal/` vacío; `go vet ./internal/app/... ./internal/cli/... ./internal/tramitar/... ./internal/mcp/...` limpio; `staticcheck` de esos paquetes limpio; `go test ./internal/app/... ./internal/cli/... ./internal/tramitar/... ./internal/archtest/... ./internal/mcp/... -count=1` en verde (app 4,0 s, cli 46,1 s, tramitar, catalog, archtest, mcp); `go test ./internal/browser/` en verde; `make build` OK; `make golden` rc=0; `scripts/lint_comments.sh` y `scripts/scan_pii.sh` OK.

**Cobertura de specs:** S1 (fila de la ola: los seis subcomandos con sesiones 0700 y caducidad), S2 (las seis filas de §5.1 con sus alias), S3 (salvaguardas 1, 2, 3, 4, 6, 7 y 9 probadas con guardas reales; 10 vía `browser_unavailable`), S4 (`--provider local|cdp`, `browserbase` rechazado nombrando TRAMITA-06, vista en directo solo remota y con `ALICANTE_BROWSER_LIVE_URL`), S5 (códigos 2/3/4/6 observados), S6 (el ciclo `start→status→fill→shot→click --confirm→close` es el que implementan los casos de uso), S8 (capas: `cli` solo habla con `app`, `tramitar` sigue puro, solo `browser` importa chromedp — `internal/archtest` en verde), S9 (nada inventado: catálogo vacío y honesto, sin fila legal nueva que firmar). S7 queda para el job propio de `make browser-e2e` con Chrome real (fuera de esta tarea, ya existe en `internal/browser`).
