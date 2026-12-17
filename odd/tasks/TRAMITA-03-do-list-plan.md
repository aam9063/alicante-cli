# TRAMITA-03 · `procedures do list` y `procedures do plan` con `--browser none|agent|cli`

Rama `al/tramita-03` (worktree `alicante-cli-wt/tramita-03`) desde `dev` · ola 2B
(tramitar) · `internal/tramitar/catalog/` (el tipo de trámite y el registro, hoy
vacío), el caso de uso en `internal/app/`, los subcomandos en `internal/cli/`
(extendiendo `procedures`), esquemas y goldens. Tercera tarea de la ola: los
comandos que deciden el plan según el navegador del que llama. `start/status/
fill/click/shot/close` son TRAMITA-04; el catálogo real (empadronamiento) es
TRAMITA-05 y DEP-08, bloqueado hasta el recorrido real del dueño.

## Specs

- **S1** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 2B: tramitar»), verbatim:
  > | TRAMITA-03 | `procedures do list/plan` con `--browser none\|agent\|cli` |

- **S2** — Filas del índice (docs/ARRANQUE.md §5.1), verbatim:
  > | `procedures do list` | `tramitar lista` | Trámites del catálogo que se pueden hacer con navegador, con lo que hay que tener preparado |
  > | `procedures do plan ID [--browser none\|agent\|cli]` | `tramitar plan` | Plan según el navegador del que llama: enlace, pasos para su propio navegador o sesión movida por el CLI |

- **S3** — Tabla de `--browser` (docs/ARRANQUE.md §5.5), verbatim:
  > | Quien llama | `--browser` | Qué hace el CLI |
  > |---|---|---|
  > | Agente o persona sin navegador | `none` (o `auto` sin nada configurado) | `plan` devuelve el `handoff`, los datos a tener preparados y las reglas |
  > | Agente con su propio navegador | `agent` | `plan` devuelve pasos, URL de inicio, dominios de identificación y de la sede, datos a pedir y reglas. El agente mueve su navegador; el CLI no toca nada |
  > | Agente sin navegador, CLI con navegador | `cli` (o `auto` con proveedor remoto configurado) | El CLI mueve el navegador con chromedp: `start`, `status`, `fill`, `click`, `shot`, `close` |

- **S4** — Regla de oro (docs/ARRANQUE.md §5.5), verbatim:
  > Regla de oro, la misma que alc-connect: **el agente que tiene navegador tramita; el que no, da el enlace. En los dos casos la persona se identifica y firma ella misma.**

- **S5** — Salvaguardas que tocan al plan (docs/ARRANQUE.md §5.5, P-13), verbatim:
  > 1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.
  > 2. Nunca se escribe en campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN, aunque el agente lo pida (se detectan por tipo, nombre, etiqueta y `autocomplete`).
  > 3. Nunca se pulsan botones de firma ("Firmar", "AutoFirma", "Cl@ve Firma", "Sign").
  > 4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen `--confirm`. Sin él: código 2 `confirmation_required` y una captura de lo que se va a presentar para enseñarla.
  > 5. Adjuntar archivos lo hace la persona en la ventana.
  > 6. Fuera de los dominios de la sede del trámite, la sesión pasa a `outside` y no hace nada más.
  > 7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero `0600` que `close` borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.
  > 8. Los campos del formulario no están escritos a mano: se leen en vivo (etiqueta, tipo, opciones, obligatorio), porque detrás de Cl@ve no se puede mirar sin identificarse y las sedes cambian.
  > 9. Una acción por comando, sin bucles ni reintentos de clic. Si un clic no cambia la página, se dice y se para.
  > 10. Sin navegador disponible: código 6 `browser_unavailable` y el `handoff`, que siempre funciona.

- **S6** — Objeto `handoff` (docs/ARRANQUE.md §6.4), verbatim:
  > ```json
  > "handoff": {
  >   "required": true,
  >   "level": "high",
  >   "methods": ["clave", "certificate"],
  >   "url": "https://sedeelectronica.alicante.es/...",
  >   "alternatives": [{"method": "certificate", "url": "..."}],
  >   "instructions": "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
  >   "clave_status": "ok | degraded | down | unknown",
  >   "checked_at": "..."
  > }
  > ```

- **S7** — Ejemplo de uso (docs/ARRANQUE.md §6), verbatim:
  > - Certificado de empadronamiento con navegador: `alicante procedures do plan empadronamiento --browser cli --json`, después `start`, `status` cada 20-30 s hasta `form`, `fill`, `shot`, y `click ... --confirm` solo tras el sí

- **S8** — El catálogo (docs/ARRANQUE.md §5.5), verbatim:
  > Catálogo de trámites (`internal/tramitar/catalog/`): cada trámite es un fichero con id, URL de inicio, dominios, si pide firma, datos a preparar y, si se sabe, el texto esperado de los botones. **Un trámite entra en el catálogo solo después de recorrerlo de verdad** con el propietario identificado (SPIKE-09): piloto certificado de empadronamiento; después volante colectivo, instancia general y domiciliación bancaria si SPIKE-09 lo confirma.

- **S9** — Códigos de salida (docs/ARRANQUE.md §6.3), verbatim:
  > | 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |
  > | 4 | `not_found` | Cita, norma, convocatoria, sesión o vigilancia inexistente |
  > | 6 | `network`, `source_unavailable`, `browser_unavailable` | Sin red y sin caché; o no hay navegador, proveedor o sesión para tramitar (vuelve al `handoff`) |

- **S10** — Alcance del dueño (2026-12-16), verbatim:
  > El catálogo (DEP-08) NO se toca hasta que yo recorra un trámite real.

- **S11** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando visible está en un grupo del índice; el índice y la ayuda coinciden con su golden | `internal/cli/help_test.go` |
  > | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
  > | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |
  > | Solo `internal/browser` importa chromedp; `internal/tramitar` es puro (sin navegador ni red) | `internal/archtest` |
  > | Salvaguardas de tramitar (ARRANQUE 5.5): … la URL de conexión no sale nunca en la salida | `internal/tramitar/policy_test.go` + `make browser-e2e` |
  > | Sin `--allow-tramitar`, ninguna herramienta MCP es mutante (todas `readOnlyHint: true`); con él, solo aparecen las de tramitar; `book`/`cancel` de cita no se registran nunca; `tramitar_click` que presenta exige elicitation y no acepta un `confirm` del agente | `internal/mcp/registry_test.go` |

## Tasks

- T1 · S1–S11 · escritor `gentle-ai-worker` · `internal/tramitar/catalog/`: tipo `Entry` (ID, Name, Summary, StartURL, SedeDomains, IdentificationDomains opcional, NeedsSignature, DataToPrepare []string, ExpectedButtons) y registro `All()` **vacío** hoy (doc comment con la regla de S8 y por qué está vacío: espera el recorrido real; no inventar trámites); caso de uso en `internal/app/` (`TramitarList`, `TramitarPlan` con catálogo inyectable para los tests): `plan` con `--browser none` devuelve el `handoff` (objeto de §6.4), los datos a preparar y las reglas (`tramitar.Safeguards()`); `agent` devuelve pasos, URL de inicio, dominios de identificación y de la sede, datos a pedir y reglas; `cli` describe la sesión que moverá el CLI (`start/status/fill/click/shot/close`); `auto` sin nada configurado → `none`; ID desconocido → `not_found` (código 4); `--browser` inválido → `usage` (código 2); los dominios de identificación salen de `tramitar.IdentificationDomains()`; nunca se embebe una URL de conexión · commit: (pendiente)
- T2 · S2, S9, S11 · escritor `gentle-ai-worker` · CLI en `internal/cli/procedures.go`: `procedures do list` (alias `tramitar lista`) y `procedures do plan ID [--browser none|agent|cli]` (alias `tramitar plan`), con salida legible en español, `--json`/`--jsonl`, esquemas nuevos `schemas/tramitar_list.json` y `schemas/tramitar_plan.json` (si existiera un esquema en `dev`, no se reescribe: el ítem nuevo lleva su fichero), goldens de texto y JSON (lista vacía con `meta.notice` honesto que dice que ningún trámite está en el catálogo todavía porque cada uno entra solo tras recorrerlo de verdad), ayuda, grupo del índice, entrada en `docs/feature-map.md` (dejar de decir «sin implementar» para `do list/plan`; el Estado global de la fila `do` sigue pendiente por `start/status/...`) · commit: (pendiente)
- T3 · S1–S11 · escritor `gentle-ai-worker` · tests: `internal/app` con catálogo falso inyectado (none/agent/cli/auto, ID desconocido, `--browser` inválido), `internal/cli` (goldens, alias, códigos de salida observados con el binario), `gofmt`/`go vet`/`staticcheck`/`go test` de los paquetes tocados, `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` (el padre lo relanza si hace falta), Log con la evidencia · commit: (pendiente)

## Log

L1 (petición del dueño, 2026-12-16, verbatim):
> ORDEN que quiero ahora: Ola 2B tramitar (TRAMITA-01..07) + MCP-04. … Después el navegador (internal/browser con chromedp), el modo `tramitar` del CLI con --confirm, y `make browser-e2e` contra la sede falsa de testdata/tramitar/. El catálogo (DEP-08) NO se toca hasta que yo recorra un trámite real.

L2 (decisión técnica del agente, 2026-12-16): el catálogo de `internal/tramitar/catalog/` nace **vacío**: el tipo `Entry` y el registro `All()` quedan definidos y probados, pero ningún trámite entra hasta el recorrido real del dueño (S8 y S10; TRAMITA-05 y DEP-08 están bloqueados). Por eso `procedures do list` sirve una lista vacía con `meta.notice` honesto y `procedures do plan <id>` responde `not_found` (código 4) para cualquier id hoy; los tres modos de `plan` (`none`, `agent`, `cli`) se prueban en `internal/app` con un catálogo falso inyectado, nunca añadiendo un trámite al registro real. `procedures do` no registra herramientas MCP: `--allow-tramitar` y la elicitation son MCP-04.

L3 (decisión técnica del agente, 2026-12-16): `--browser auto` con nada configurado se comporta como `none` (tabla de §5.5); con proveedor remoto configurado (`ALICANTE_BROWSER_CDP`) se comporta como `cli`, porque el CLI tiene con qué mover el navegador. `--provider` y las sesiones (`start/status/...`) son TRAMITA-04; aquí `plan --browser cli` solo describe los pasos, sin tocar el navegador ni abrir sesión.

L4 (implementación T1-T3, escritor gentle-ai-worker, 2026-12-16):

- T1 (S1-S11) hecho. `internal/tramitar/catalog/catalog.go`: tipo `Entry`
  (ID, Name, Summary, StartURL, SedeDomains, IdentificationDomains,
  NeedsSignature, DataToPrepare, ExpectedButtons), registro `All()` vacío
  (doc comment con la regla de S8/§5.5: un trámite entra solo tras el
  recorrido real con el propietario identificado; la primera entrada llega
  con TRAMITA-05/DEP-08), `Lookup(id)` (coincidencia por id completo, nunca
  prefijo ni minúsculas) y `Validate()` con los cuatro invariantes (id no
  vacío y en forma de slug, nombre no vacío, StartURL https con host, al
  menos un dominio de sede). El `Validate` quedó como método de `Entry`
  (`entry.Validate()`), no como función libre `Validate(Entry)`: el test que
  la pasada anterior dejó escrito lo llama como método y es la misma
  invariante; es la única desviación de forma, aquí dicha.
  `internal/app/tramitar.go`: `TramitarList` y `TramitarPlan` con catálogo
  inyectable (`WithTramitarCatalog`) y env del proveedor inyectable
  (`WithTramitarCDPEnv`; por defecto lee `ALICANTE_BROWSER_CDP`). Modos
  (tabla de §5.5): `none` → handoff de §6.4 (required true, level high,
  methods clave/certificate, url=StartURL, instructions literal) + datos a
  preparar + `tramitar.Safeguards()`; `agent` → pasos, URL de inicio,
  dominios de identificación (`tramitar.IdentificationDomains()` más los
  extras de la entrada), dominios de sede, datos y reglas; `cli` → pasos de
  la sesión que moverá el CLI (start, status cada 20-30 s hasta form, fill,
  shot, click solo con --confirm, close) sin tocar un navegador; `auto` →
  `none` sin nada configurado y `cli` con CDP configurado. Nunca se embebe
  una URL de conexión (el plan solo la describe; salvaguarda 7).
- T2 (S2, S9, S11) hecho. `internal/cli/do.go` (cuerpo de la fila `do` en
  `internal/cli/commands.go`): `procedures do list` (alias `tramitar lista`)
  y `procedures do plan ID [--browser none|agent|cli]` (alias `tramitar
  plan`, defecto `auto`), renderer legible en español sin acentos graves de
  markdown en el texto, `--json`/`--jsonl` (excluyentes), esquemas nuevos
  `schemas/tramitar_list.json` y `schemas/tramitar_plan.json` (ninguno
  existía en dev: no se reescribió nada), goldens de texto y JSON en
  `internal/cli/testdata/golden/` (do-list.txt/json/jsonl, do-plan-none.txt,
  do-plan-agent.txt, do-plan-cli.txt, do-plan.json, do-plan.jsonl), ayuda
  (`doLong`), grupo del índice ya existente y fila `do` de
  `docs/feature-map.md` actualizada (list/plan hechos con sus repro y
  esquemas; start/status/fill/click/shot/close pendientes en TRAMITA-04; el
  Estado global sigue pendiente).
- T3 (S1-S11) hecho. Tests: `internal/app/tramitar_test.go` con catálogo
  falso inyectado (none/agent/cli/auto, id desconocido con catálogo vacío y
  no vacío, `--browser` inválido, lista vacía con notice, sin fuga de la URL
  de conexión); `internal/cli/do_test.go` (goldens de texto/JSON/JSONL, body
  y alias, códigos de salida observados punta a punta, validación de los dos
  esquemas); `internal/tramitar/catalog/catalog_test.go` de la pasada
  anterior, conservado (una condición Yoda y un `strings` sin usar
  retirados por staticcheck).
- RED observado antes del arreglo: `go test ./internal/tramitar/catalog/`
  fallaba de compilación (undefined: Entry/All/Lookup, test de la pasada
  anterior) y `go test ./internal/app -run Tramitar` +
  `go test ./internal/cli -run "GoldenDo|TestDo"` fallaban de compilación
  (undefined: app.TramitarEntry/TramitarPlanResult, renderDoListText,
  renderDoPlanText, renderDoListEnvelope...). GREEN observado después:
  todos los paquetes tocados en verde (abajo).
- Dos tests existentes de `internal/cli/help_test.go` pasaban a depender de
  la fila `tramitar` como agujero sin cuerpo y la fila ya tiene cuerpo: se
  movieron al agujero real `parking`
  (TestNotImplementedCommandExits2, TestNotImplementedCommandJSONEnvelope) y
  el caso `procedures do` de TestFamilyRoutesRunTheRow se retiró (la ruta
  llega al cuerpo desde TRAMITA-03; la equivalencia de ruta queda probada
  punta a punta en TestDoListEndToEndEmptyCatalog con `procedures do list`
  y `tramitar lista`).
- Verificación con el binario (make build primero, observado):
  - `ALICANTE_FIXTURES=1 bin/alicante procedures do list --json` →
    `{"schema_version":"1","data":[],"meta":{"source":"tramitar",
    "source_url":"local://alicante-cli/tramitar","...,"notice":"Ningún
    trámite está en el catálogo todavía: cada uno entra solo después de
    recorrerlo de verdad con el propietario identificado."}}` · exit 0
  - `ALICANTE_FIXTURES=1 bin/alicante procedures do list` → «Catálogo de
    trámites con navegador · 0 trámites», el notice honesto y el pie
    «Fuente: tramitar · Ayuntamiento de Alicante · consultado hace menos de
    un minuto» · exit 0
  - `ALICANTE_FIXTURES=1 bin/alicante procedures do plan empadronamiento
    --browser cli --json; echo $?` → `{"error":{"type":"not_found",
    "message":"El trámite «empadronamiento» no está en el catálogo: Ningún
    trámite está en el catálogo todavía: ...","exit_code":4}}` · EXIT=4
  - `ALICANTE_FIXTURES=1 bin/alicante procedures do plan x --browser nope;
    echo $?` → «El modo --browser «nope» no vale: usa none, agent, cli o
    auto.» · EXIT=2
  - `ALICANTE_FIXTURES=1 bin/alicante tramitar lista` → misma lista vacía
    por el alias · exit 0; y `tramitar plan x --browser nope --json` →
    envelope usage · EXIT=2
  - `ALICANTE_FIXTURES=1 bin/alicante procedures do plan empadronamiento
    --browser agent` (texto) → exit 4 con el mismo mensaje en stderr
  - `ALICANTE_FIXTURES=1 bin/alicante schema tramitar_list --json` sirve el
    esquema nuevo embebido
- Validación completa observada: `gofmt -l internal/` limpio tras
  `gofmt -w` en los paquetes tocados; `go vet ./internal/app/...
  ./internal/cli/... ./internal/tramitar/... ./internal/mcp/...` limpio;
  `staticcheck` en los mismos paquetes limpio (tras quitar un var sin uso
  y la condición Yoda del test del catálogo); `go test ./internal/app/...
  ./internal/cli/... ./internal/tramitar/... ./internal/mcp/... -count=1`
  ok (app 3.4s, cli 38.2s, tramitar 0.25s, catalog 0.24s, mcp 1.2s);
  `go test ./internal/archtest/ -count=1` ok (12.0s); `bash
  scripts/lint_comments.sh` OK; `bash scripts/scan_pii.sh` OK;
  `go test ./... -run Golden -count=1` (el mecanismo de goldens de
  `make golden`) todo ok.
- `bash scripts/check_feature_map.sh` se queda colgado en este entorno
  (exit 124 tras 120 s con timeout, sin salida: lanza el binario por cada
  nombre de fila y las filas que consultan fuente se van a red con sus
  esperas). Las dos mitades del check se corrieron a mano con el mismo
  criterio: (1) cada nombre de fila del índice (los 52 nombres ingleses y
  alias, incluido `tramitar`) tiene cabecera «## <comando>» o
  «## <comando> (alias: <name>)» en docs/feature-map.md → 0 fallos;
  (2) cada nombre resuelve en el árbol (`alicante <name> --help`, que no
  ejecuta el cuerpo, sin «Comando desconocido») → 0 fallos; (3) la mitad
  bidireccional: `go run ./scripts/cmdtree` y cada comando visible
  (excluido `help`/`ayuda`) tiene nombre o alias en una fila del índice →
  0 fallos.
- S cubiertos: S1-S11 (S1 fila de la ola, S2 índice/alias, S3 tabla de
  --browser, S4 regla de oro en los tres modos, S5 salvaguardas en el plan
  y sin URL de conexión, S6 handoff §6.4, S7 la forma de uso, S8 catálogo
  con la regla del recorrido y vacío, S9 códigos 2/4 observados, S10
  alcance del dueño respetado, S11 archtest y registry_test de MCP en
  verde). MCP-04 queda fuera: no se registra ninguna herramienta MCP.

L5 (corrección de la revisión adversaria jd-judge-a, escritor

gentle-ai-worker, 2026-12-17):

- JD-A-001 (drift de las salvaguardas) cerrado. Nueva clavija verbatim en
  `internal/app/tramitar_test.go` (`TestTramitarPlanRulesAreTheSafeguardsVerbatim`):
  para los tres modos (`none`, `agent`, `cli`) construidos con la entrada
  falsa inyectada, `Plan.Rules` es `tramitar.Safeguards()` elemento a
  elemento (mismo orden y mismo texto) y los dominios de identificación
  del plan `agent` llevan `tramitar.IdentificationDomains()` en orden.
  El comentario de la copia fija de `internal/cli/do_test.go`
  (`tramitarSampleRules`) dice ahora que la muestra sirve solo para el
  test de esquema (la regla de capas impide a `internal/cli` importar
  `internal/tramitar`) y que la clavija de ejecución vive en
  `internal/app`. RED no observable de comportamiento: el runtime ya
  leía `tramitar.Safeguards()`, así que la clavija nace en verde; su
  valor es cerrar el agujero (un futuro cambio a mano en la copia del
  CLI o un cambio del runtime ya no pueden pasar desapercibidos).
- JD-A-002 (`TestLookupMatchesWholeIDOnly` vacuo) cerrado. La
  coincidencia se extrajo a `lookupIn(entries []Entry, id string)
  (Entry, bool)` en `internal/tramitar/catalog/catalog.go` y `Lookup(id)`
  la llama con `All()`; el test reescrito ejercita `lookupIn` sobre una
  tabla a mano: el id exacto se encuentra, el prefijo «tramen-de-prue»
  no, «TRAMEN-DE-PRUEBA» con otra caja no (sin plegado de caja) y el id
  vacío no. RED observado: `go test ./internal/tramitar/catalog/`
  fallaba de compilación (undefined: lookupIn).
- JD-A-003 (métodos y alternativas fijados a mano) cerrado.
  `catalog.Entry` gana `Methods []string` (solo «clave» y «certificate»,
  constantes `catalog.MethodClave`/`catalog.MethodCertificate`) y
  `Alternatives []Alternative` con
  `type Alternative struct { Method string; URL string }`; `Validate`
  comprueba, cuando van presentes, que cada método es de los permitidos,
  que `Alternative.Method` lo es y que su URL es https con host cuando va
  puesta; `handoffOf` usa `entry.Methods` cuando no está vacío (si no,
  los dos métodos por defecto) y convierte `entry.Alternatives` a la
  forma `output.Handoff` cuando la entrada lleva. Test nuevo en app
  (`TestTramitarPlanHandoffUsesTheEntryMethodsAndAlternatives`) con una
  entrada que declara `[certificate]` y una alternativa `clave` mapeada,
  y el camino por defecto (los dos métodos, sin alternativas); cuatro
  tests nuevos en el catálogo para los invariantes. RED observado:
  compilación (undefined: Entry.Methods/Alternative/MethodClave/…).
- JD-A-004 cerrado: retirado el bloque `if mode == ""` duplicado e
  inalcanzable de `tramitarResolveMode` (comprobación estructural; sin
  comportamiento observable que testear).
- JD-A-005 cerrado: los dominios de identificación del plan se deduplican
  preservando el orden de primera aparición
  (`tramitarPlanIdentificationDomains` en `internal/app/tramitar.go`).
  RED observado de comportamiento con la ayuda ya compilada:
  `go test ./internal/app -run
  TestTramitarPlanDeduplicatesIdentificationDomains` fallaba porque
  `clave.gob.es` aparecía dos veces; en verde aparece exactamente una y
  los extras conservan su orden relativo.
- JD-A-006 cerrado: la línea Fuente de la fila `do` de
  `docs/feature-map.md` dice ahora que el catálogo es local hoy (`do
  list` y `do plan` se sirven del catálogo local, sin contacto con
  `bpm.alicante.es` hasta las sesiones de TRAMITA-04), sin quitar la
  referencia legal SRC-BPM ni su estado pendiente de firma.
- Validación observada: `gofmt -w` en los paquetes tocados y
  `gofmt -l internal/` limpio; `go vet ./internal/app/...
  ./internal/cli/... ./internal/tramitar/...` limpio; `staticcheck` en
  los mismos paquetes limpio (tras un S1010 del propio test nuevo);
  `go test ./internal/app/... ./internal/cli/... ./internal/tramitar/...
  ./internal/archtest/... -count=1` ok (app 3.3s, cli 38.6s, tramitar
  0.26s, catalog 0.26s, archtest 12.1s); goldens de `internal/cli` en
  verde sin regenerar (el esquema no cambia: `methods` no lleva enum y
  las alternativas ya estaban en la forma del handoff §6.4);
  `bash scripts/lint_comments.sh` OK; `make build` ok y
  `ALICANTE_FIXTURES=1 bin/alicante procedures do list --json` exit 0
  con la lista vacía y su notice.
