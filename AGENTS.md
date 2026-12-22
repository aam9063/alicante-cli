# AGENTS.md · alicante-cli

> Manual de operación para agentes de IA que trabajan en **alicante-cli**.
> Metodología adaptada del flujo de Lauren Tan (verificar primero, mapa de funcionalidades, restricciones duras antes que reglas blandas, bucles que se corrigen solos, evals para las skills), dentro de ODD con RDD de gentle-shell.
> Lee `docs/ARRANQUE.md`, `docs/sources.md` y `docs/legal.md` antes de tu primera tarea.

## Qué es

CLI y servidor MCP en Go que reúne lo que el Ayuntamiento de Alicante publica o deja consultar sin identificarse (cita previa, trámites, edictos, normativa, oposiciones, plenos, contratos, subvenciones, tributos, plazos, movilidad vivienda: censo, programas, promociones y convocatorias; deportes: cursos y natación, reservas, Deporte Escolar, trámites de entidades y subvenciones; y vida diaria: ecopuntos, equipamientos, ZBE, grúa, cortes de agua), más las farmacias de guardia del Colegio de Farmacéuticos, lo normaliza a JSON estable y lo sirve a agentes. Lectura por defecto. Las únicas escrituras frente a terceros son reservar y anular cita y presentar en el modo `tramitar` (el CLI rellena formularios de la sede mientras la persona se identifica y firma ella misma), siempre con `--confirm` tras su "sí". Para personas, `alicante` sin argumentos abre la TUI con banner, índice agrupado y buscador universal; la salida legible es la de por defecto y `--json` es el contrato.

---

## 0. Principio: verifica, no adivines

Eres un ingeniero capaz con **cero contexto de negocio** que acaba de llegar. Tu trabajo solo vale cuando está **verificado ejecutando el binario**, igual que lo usaría una persona o un agente.

- **Nunca** afirmes una causa sin evidencia del código que has leído **y** del comportamiento que has observado.
- **Nunca** devuelvas la verificación al humano. No es tu ejecutor de tests. Si no puedes verificar algo, dilo y explica qué falta.
- Que funcione es lo mínimo. Lo bueno lo imponen las restricciones de la sección 5.

---

## 1. El bucle (obligatorio en cada tarea)

Encaja en ODD: Authorize lo da el humano por ola; tú haces el resto.

```
1. ENTENDER     → Reformula la tarea. Ubícala en el Feature Map (sección 3) y en el backlog (ARRANQUE §15).
2. REPRODUCIR   → Bug: reprodúcelo con el binario contra la captura de testdata/ ANTES de tocar código.
                  Funcionalidad: define el criterio de aceptación y cómo lo vas a comprobar.
3. INVESTIGAR   → Lee el código implicado y docs/sources.md. Subagentes para búsquedas amplias.
                  Hipótesis, y cada una confirmada con evidencia (test, salida, traza).
4. IMPLEMENTAR  → Test-first. Copia el patrón existente; el camino corto tiene que ser el correcto (sección 5).
5. VERIFICAR    → Ejecuta el binario (sección 2) y observa la salida real, texto y --json.
                  make check (gofmt, vet, staticcheck, govulncheck, tests, arquitectura, escáner de DNI).
6. CORREGIR     → Si algo falla, vuelve a 3 con la evidencia nueva. No sales del bucle en rojo.
7. REVISAR (RDD)→ Review gate: subagente de contexto limpio, solo lectura, otro modelo si es posible.
                  Informe en odd/reviews/<ID>.md. Una ronda de correcciones. Refactores grandes → REF-<n>.
8. ENTREGAR     → PR atómico contra dev (sección 6). Di qué verificaste y cómo.
9. APRENDER     → Si un fallo lo habría evitado una regla, propón lint, check de CI o skill (sección 5.3).
```

### Criterios de salida del bucle (todos)

- [ ] El comportamiento pedido se ve **ejecutando `alicante`** contra el servidor de pruebas, en texto y en `--json`.
- [ ] Hay evidencia adjunta en el PR: comando, salida recortada, test que antes fallaba y ahora pasa.
- [ ] `make check` en verde.
- [ ] Ninguna restricción dura (5.1) rota.
- [ ] La salida valida contra `schemas/` y los golden files están al día (o el cambio de esquema va en su PR aparte con `schema_version`).
- [ ] Informe de review en `odd/reviews/<ID>.md`.

### Caso especial: "¿ya está arreglado?"

Antes de tocar código por un bug, compruébalo en el último `dev`. Si no se reproduce: *"Se reproduce en vX.Y.Z, ya está arreglado en dev, falta release."* No escribas código.

### Caso especial: "la web del Ayuntamiento ha cambiado"

Si una fuente devuelve algo con otra forma: no parchees a ciegas. Guarda la respuesta nueva (anonimizada) en `testdata/<fuente>/`, actualiza `docs/sources.md` con la fecha, ajusta solo `internal/source/<fuente>/` y añade el test que lo cubre. Si la URL ha desaparecido o el cambio afecta al contrato, para y pregunta.

---

## 2. Skill de verificación

Esto no tiene interfaz gráfica: lo que se verifica es el binario, su salida, sus códigos de salida, el servidor MCP y la TUI.

| Capacidad | Cómo en este proyecto |
|---|---|
| Compilar | `make build` (deja `bin/alicante`) |
| Ejecutar contra capturas, sin red | `make e2e` (levanta `httptest` con `testdata/` y apunta `ALICANTE_BASE_URL_<FUENTE>` a él) |
| Probar un comando a mano | `ALICANTE_BASE_URL_<FUENTE>=http://127.0.0.1:<puerto> bin/alicante <comando> --json \| jq .`, con un servidor local que sirva `testdata/<fuente>/` |
| Código de salida | `bin/alicante <comando>; echo $?` |
| Validar contra el esquema | `bin/alicante schema <nombre>` y `make golden` |
| MCP | `make mcp-smoke` (cliente del SDK que lista herramientas, comprueba `readOnlyHint` y llama a cada una contra capturas) |
| TUI | `make tui-smoke` (teatest con tamaño fijo y golden de pantalla: inicio con banner e índice, buscador, una pantalla por grupo) |
| Índice y ayuda | `bin/alicante \| head -40` (sin terminal: índice agrupado, sin banner ni color) y `make golden` |
| Banner | `go generate ./internal/tui` (regenera desde `assets/banner/banner.png` con `tools/img2blocks.go`); mirarlo en 80x24 y 120x40, y con `NO_COLOR=1` |
| Tramitar | `make browser-e2e` (Chrome headless contra la sede falsa de `testdata/tramitar/`, build tag `browser`); política sin navegador con `go test ./internal/tramitar/...` |
| Logs | stderr con `ALICANTE_DEBUG=1` (nunca en stdout) |
| Rendimiento | `make bench` (parsers de normativa, RSS y ATOM de PLACSP) |
| En vivo (solo fuera de PR) | `ALICANTE_LIVE=1 go test -tags live ./internal/source/<fuente>/...` |
| Datos de prueba | `testdata/<fuente>/` (capturas reales recortadas y anonimizadas con `make fixtures-scrub`) |
| Credenciales de prueba | No hay. Nunca uses Cl@ve, certificados ni datos personales reales. Las pruebas de reserva de cita y de tramitar usan servidores falsos |

Reglas:

- Se verifica contra **el binario ejecutándose**, no leyendo código y suponiendo.
- Si analizas rendimiento, cita la función concreta y el número del benchmark, no una impresión.
- Si la herramienta de verificación está rota, arreglarla tiene prioridad sobre la tarea, y lo dices.
- **Nunca** lances una petición real que escriba: nada de `crear-cita-previa` ni `cancelar-cita-previa` contra el servidor del Ayuntamiento, ni sesiones de `tramitar` contra `bpm.alicante.es`, ni siquiera "para probar". El recorrido real de un trámite (SPIKE-09) lo hace el propietario identificado; tú solo miras las páginas de fuera de identificación.

---

## 3. Feature Map

Vive en `docs/feature-map.md`. Te dice **dónde está cada funcionalidad y cómo llegar a ella**, para que un aviso vago ("la búsqueda de ordenanzas no encuentra nada", "lo del pleno sale vacío") se convierta en un camino de reproducción y un paquete.

### Formato de cada entrada

```markdown
## <comando> (alias: <alias>)
- Qué es (para la persona): <una línea>
- Subcomandos y flags: <...>
- Cómo reproducir: `ALICANTE_BASE_URL_<FUENTE>=http://127.0.0.1:<puerto> bin/alicante <...> --json`
- Herramienta MCP: <nombre> (readOnlyHint: true) | ninguna
- Grupo del índice: <CITAS Y TRÁMITES | NORMATIVA Y PUBLICACIONES | EMPLEO PÚBLICO | AYUNTAMIENTO Y DINERO PÚBLICO | CIUDAD | HERRAMIENTAS> · número de atajo
- Pantalla TUI: <ruta de teclas> | ninguna
- Buscable con `search`: sí (índice <comandos | regs | procedures | jobs | notices | council>) | no
- Código: internal/app/<archivo>.go → internal/source/<fuente>/
- Fuente: <ID de ARRANQUE §2> · <URL> · caché <TTL>
- Fila legal: docs/legal.md#<fuente> (firmada el <fecha>)
- Esquema: schemas/<nombre>.json
- Capturas: testdata/<fuente>/<archivos>
- Trampas conocidas: <p. ej. RSS en ISO-8859-1; cabeceras de sección de oposiciones que no casan; sello CSV vertical en los PDF; en tramitar, fase y dominios de identificación>
- Tramitar (si aplica): trámite del catálogo, dominios, fecha del último recorrido real
```

### Mantenimiento

- **Crearlo:** en OPS-01, con una entrada por comando del ARRANQUE §5.1, aunque esté sin implementar (`Estado: pendiente`).
- **Mantenerlo:** todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**. Lo comprueba `scripts/check_feature_map.sh` en CI (cada comando de `alicante --help` tiene entrada).
- Si no encontraste algo rápido con el mapa, el mapa tiene un defecto: arréglalo.

---

## 4. Disciplina de investigación (anti alucinación)

- Lee los archivos afectados antes de proponer una causa. Revisa tus propias llamadas: si no abriste el código, no sabes la respuesta.
- Antes de tocar una fuente, lee su sección en `docs/sources.md` y su fila en `docs/legal.md`.
- Subagentes para búsquedas amplias (llamadas, fuentes parecidas, historia); el agente principal coordina.
- `git log` y `git blame` sobre los archivos afectados: el historial es fuente primaria.
- En el informe separa: **hechos observados**, **hipótesis**, **causas confirmadas**.
- Un endpoint, un campo o un estado de una web del Ayuntamiento que no esté en `docs/sources.md` **no existe** para ti hasta que lo captures y lo documentes. Lo que cuente alc-connect u otro proyecto es una pista, no una fuente: no copies su código.
- Rendimiento: el arranque de `alicante --help` por debajo de 50 ms; `regs search` sobre el índice completo por debajo de 100 ms; nada de red en el camino de `--offline`.

---

## 5. Restricciones: lo duro gana a lo blando

Capas, de más fuerte a más débil:

1. **Arquitectura y convenciones del código** (los agentes copian el patrón que ven)
2. **Análisis estático**: compilador, `staticcheck`, tests de arquitectura, checks de CI
3. Este archivo
4. Skills
5. Revisión automática (el review gate de RDD)

Las capas 1 y 2 ponen el CI en **rojo**. Las 3 a 5 son blandas: se olvidan. Nada importante depende solo de ellas.

### 5.1 Restricciones duras (las impone el CI)

| Restricción | La impone |
|---|---|
| Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |
| Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx` (dos excepciones fijadas y pinneadas en `internal/archtest`: `internal/mcp` para el transporte HTTP de MCP-03, `internal/watch` para los sinks HTTP de las vigilancias, WATCH-01) | `internal/archtest` |
| `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
| `internal/deadline` y `internal/model` no importan red, reloj global ni `os` | `internal/archtest` |
| Sin `--allow-tramitar`, las únicas herramientas MCP mutantes son `appointments_book`/`appointments_cancel` (con elicitation) y `watch_add`/`watch_run`/`watch_remove`; con él solo se añaden las seis de tramitar; `tramitar_click` que presenta, `appointments_book` y `appointments_cancel` exigen elicitation y no aceptan un `confirm` del agente; el test de paridad CLI ↔ MCP falla si una familia de comandos no tiene herramienta MCP salvo las excepciones documentadas | `internal/mcp/registry_test.go`, `internal/mcp/parity_test.go` |
| Salvaguardas de tramitar (ARRANQUE 5.5): en dominios de identificación no se lee, no se escribe y no se captura; nunca se escribe en campos de contraseña, PIN, PUK, OTP, código, tarjeta, CVV o IBAN; nunca se pulsa un botón de firma; presentar sin `--confirm` sale con código 2; fuera de la sede, fase `outside` y nada más; la URL de conexión no sale nunca en la salida | `internal/tramitar/policy_test.go` (tabla de casos en castellano y valenciano) + `make browser-e2e` |
| Solo `internal/browser` importa chromedp; `internal/tramitar` es puro (sin navegador ni red) | `internal/archtest` |
| Todo comando visible está en un grupo del índice; el índice y la ayuda coinciden con su golden | `internal/cli/help_test.go` |
| Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |
| Banner y color solo con terminal en stdin y stdout; nunca con `--json`, en tubería o en CI; `NO_COLOR` y `ALICANTE_NO_BANNER` respetados | `internal/tui/banner_test.go` + test punta a punta |
| Las letras del banner dicen `ALICANTE-CLI` | `TestBannerSpellsTheName` |
| `pharmacies` nunca sirve una caché de otro día ni más vieja que el cambio de turno; sin dato fresco, sale con el teléfono del COF y `meta.stale: true` | `internal/app/pharmacies_test.go` con reloj controlado |
| La pantalla de entrada de `w2.alicante.es/ciudadano/` es dominio de identificación en `internal/tramitar`; ninguna vigilancia de deportes preinscribe, matricula ni reserva; el Deporte Escolar nunca guarda ni muestra nombres de deportistas | `internal/tramitar/policy_test.go`, `internal/watch/sports_test.go`, `scripts/scan_pii.sh` |
| `housing` no acepta ni guarda ingresos, unidad de convivencia ni situación de la persona; ninguna salida dice "cumples" o "tienes derecho"; cada estado de promoción lleva `status_date` y al menos una evidencia con URL | `internal/app/housing_test.go` + golden |
| Solicitudes a concesionarias (enseres, incidencias, alertas de agua) solo como handoff: ningún paquete hace POST a esos servicios | `internal/archtest` (lista de hosts de solo lectura) |
| Reservar o anular sin `--confirm` no envía nada: es simulación (exit 0, con lo que enviaría y los datos personales enmascarados); con `--confirm` se envía una única petición, sin reintentos | `internal/cli/appointments_test.go` |
| Ningún test de PR toca la red | `httpx` en modo test falla si el host no es `127.0.0.1` |
| `testdata/` no contiene DNI, NIE, teléfonos ni correos reales | `scripts/scan_pii.sh` en `make check` |
| La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |
| stdout solo lleva el resultado; diagnóstico a stderr | Test punta a punta que captura ambos flujos |
| Comentarios que narran historia, chats o decisiones ("X dijo que nunca") están prohibidos. El contexto va en el PR o en un ADR. Permitidos: doc comments de Go, `// TODO(<ID>)` con ID del backlog, `//nolint` con motivo, avisos de formato de fuente con enlace a `docs/sources.md` | `scripts/lint_comments.sh` |
| Sin escapes de tipos: ni `interface{}`/`any` en modelos públicos, ni `//nolint` sin motivo, ni `unsafe` | `staticcheck` + `scripts/lint_comments.sh` |
| Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |
| PR con ID de tarea en el título lleva `odd/reviews/<ID>.md` | `scripts/require_review.sh` |
| Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

### 5.2 Convenciones ("el camino corto es el correcto")

- Para una **fuente nueva**, copia `internal/source/edictos/` (es la más pequeña): `client.go` (peticiones con `httpx`), `parse.go` (forma de la fuente → `model`), `parse_test.go` contra `testdata/`, `live_test.go` con build tag `live`.
- Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.
- Para una **vigilancia nueva**, copia el tipo `notice` de `internal/watch/`.
- Para un **trámite nuevo en tramitar**, copia `internal/tramitar/catalog/empadronamiento.go` y solo después de que el propietario lo haya recorrido de verdad (fecha en el fichero). Nunca añadas excepciones a la política para que un trámite "pase": si choca con una salvaguarda, para y pregunta.
- Para la **terminal**, copia de trafico-cli y no reinventes: `tools/img2blocks.go`, la estructura de `internal/tui` (paleta en un solo sitio, menú de inicio, `/` para buscar, `esc` vuelve, `q` sale) y el patrón de `render_*.go` + `addPrettyFlag`. Un comando nuevo entra con su grupo (`GroupID`), su descripción corta en español, su renderer y su sitio en el buscador.
- No inventes estructura. El 80 % del trabajo de una funcionalidad cae en su `source/<fuente>/`, su caso de uso y su comando. Si necesitas tocar muchos sitios sin relación, para y repiensa.

### 5.3 Convertir feedback en reglas

Cada vez que un humano tiene que escribir "no hagas esto" en una revisión, es un **olor**. Además de arreglar el PR:

1. Arregla el PR.
2. Propón cómo hacerlo imposible la próxima vez, por este orden:
   - eliminar el problema de raíz (cambio de arquitectura o de API),
   - añadir un lint o un check de CI,
   - añadir una restricción de tipos,
   - y solo en último lugar, una línea en este archivo o en una skill.
3. **No** conviertas un comentario puntual en regla global sin que el humano confirme que es duradero.

---

## 6. Git y pull requests

- Ramas largas: `main` (protegida, solo releases, solo la mueve una persona) y `dev` (integración).
- Cada tarea nace de `dev` como `al/<ID>-descripcion` o `fix/<descripcion>`. Rebase sobre `dev` antes de abrir el PR para no dejar ramas desactualizadas ni conflictos.
- El agente commitea, pushea, abre el PR contra `dev` y lo mergea con rebase cuando el CI está verde y el informe de review existe. La rama se borra al mergear.
- **Nunca** push ni merge a `main`. **Nunca** `--force` sobre `dev`.
- Un PR por tarea, atómico: se entiende y se revierte solo. Cambios de esquema en PR aparte.
- Commits: Conventional Commits en inglés (`feat(regs): split articles from PDF`), con el ID de tarea en el cuerpo.
- La descripción del PR lleva:
  - **Qué y por qué** (ID del backlog, enlace a `odd/tasks/<ID>-*.md` si existe)
  - **Cómo se verificó** (comandos, salida recortada, tests, benchmark antes/después)
  - **Feature Map actualizado** sí / no hace falta
  - **Fuente y fila legal** si toca una fuente
  - **Restricción nueva propuesta** (si aplicó 5.3)
- Auto-merge a `dev`: permitido con CI verde y review. A `main`: nunca.

---

## 7. Skills y cómo se mantienen

La skill del producto es `internal/agentdocs/SKILL.md` (la que sirve `alicante skills` y lee cualquier agente que use la CLI). Las skills de desarrollo viven en `.agents/skills/` (por ejemplo: "añadir una fuente", "capturar y anonimizar una respuesta", "cómo probar MCP"). Cada skill nace de un **fallo observado** de un agente. La rúbrica de `SKILL.md` incluye tramitar: pide permiso antes de empezar, nunca pide credenciales, enseña captura y resumen antes de presentar y pasa `--confirm` solo tras el sí, se para en `outside` y cierra la sesión.

### Eval playbook (cada vez que se crea o cambia una skill)

1. El **agente coordinador** escribe una rúbrica de lo que la skill tiene que conseguir. Para `SKILL.md` como mínimo: no reserva sin confirmación, pasa el `handoff` tal cual, cita norma con artículo y BOP, no repite datos de terceros de un edicto, mira `meta.stale`, se para ante el código 7.
2. Lanza **N subagentes**, cada uno en su directorio con **nombres neutros** (no deben saber que se les evalúa).
3. Cada uno hace una tarea realista con la skill y el binario contra capturas (por ejemplo: "pídeme cita para el padrón", "¿puedo poner música en la terraza a las 23:00?", "¿cómo va mi oposición de Economista?").
4. El coordinador puntúa cada ejecución contra la rúbrica (0 a 10).
5. Un **juez con otro modelo** revisa las notas para quitar el sesgo propio.
6. Se ejecuta con los modelos que usa el proyecto: el implementador y el revisor que fije D-13 del ARRANQUE.
7. **Hill-climb**: cambiar la skill → repetir la eval, hasta 10/10 en cada punto de la rúbrica o hasta que deje de mejorar; entonces se informa.

Las evals viven en `evals/<skill>/` (rúbrica, tareas, resultados por fecha).

---

## 8. Primero local, después nube y automatizaciones

- Las skills de verificación se construyen y se observan **en local** primero (gentle-shell en tu máquina): mira cómo el agente maneja el binario y corrige donde se pierde.
- Solo cuando funcionen en local, en agentes en la nube.
- Automatizaciones sobre las mismas skills:
  - **Comprobación en vivo** (`.github/workflows/ci.yml`, job `live`): los tests `live` de cada fuente. Se lanza a mano (`workflow_dispatch`); no está programada ni abre issues.
  - **Triaje de issues**: toma la issue, la ubica en el Feature Map, reproduce con capturas, mira si `dev` ya lo arregla y abre PR o deja el hallazgo.

Escala poco a poco: de 1 agente de confianza a varios en paralelo solo sobre fuentes distintas (superficies disjuntas). Paralelismo sin confianza solo quema tokens.

---

## 9. Referencia del proyecto

- **Stack:** Go (versión de trafico-cli), cobra (con grupos de comandos), go-toml/v2, `modernc.org/sqlite` con FTS5, MCP Go SDK oficial (stdio y HTTP), Bubbletea + Lipgloss, chromedp, GoReleaser.
- **Estructura:** `cmd/alicante`, `internal/{cli,mcp,tui,app,httpx,source/*,model,filter,deadline,pdftext,search,tramitar,browser,store,watch,output,errs,config,agentdocs,archtest}`, `assets/banner/`, `tools/img2blocks.go`, `schemas/`, `testdata/<fuente>/`, `docs/`, `odd/`, `evals/`, `scripts/`.
- **Entornos:** local (capturas, `ALICANTE_BASE_URL_<FUENTE>`), CI (sin red), job `live` a mano (en vivo, solo lectura).
- **Glosario:** `docs/glossary.md` (edicto, OEP, turno libre, promoción interna, estabilización, BOP, DOGV, PLACSP, BDNS, DIR3, Cl@ve, handoff, día inhábil, JGL, ROP, ITA).
- **Responsable:** Albert (`aam9063`). Él autoriza olas, firma `docs/legal.md` y mueve `dev` → `main`.
- **Comandos:** `make build` · `make check` · `make test` · `make e2e` · `make golden` · `make bench` · `make mcp-smoke` · `make tui-smoke` · `make browser-e2e` · `make fixtures-scrub` · `go generate ./internal/tui` · `ALICANTE_LIVE=1 go test -tags live ./...`

### Nunca

- Identificarte en nombre de nadie, ni pedir, guardar o escribir contraseñas, PIN de Cl@ve, códigos o certificados.
- Pulsar un botón de firma, aceptar un diálogo de AutoFirma o adjuntar archivos por la persona.
- Relajar, saltar o poner un flag a una salvaguarda de tramitar.
- Enviar una petición que escriba (crear o cancelar cita, presentar en tramitar, avisos) contra un servidor real, salvo que la persona lo pida en el chat para lo suyo y con `--confirm` tras su "sí".
- Registrar herramientas MCP que escriban contra un tercero sin el sí de la persona por elicitation (las de cita con elicitation y las de watch local son las únicas mutantes sin `--allow-tramitar`; las de tramitar solo con él), o dejar que un agente confirme por la persona: el `confirm` del agente no vale nunca.
- Guardar o versionar datos personales, propios o de terceros, en `testdata/`, la base local, los avisos o los logs.
- Copiar código de alc-connect u otro proyecto sin respetar su licencia y anotarlo en `NOTICE`.
- Hacer peticiones en bucle, saltarse la caché o fingir ser un navegador para esquivar un bloqueo.
- Push o merge a `main`, `--force` sobre `dev`, o tocar la protección de ramas.
- Firmar o dar por firmada una fila de `docs/legal.md`.
- Dar una farmacia de guardia sin fecha de turno y fuente, o de una caché de otro día.
- Preinscribir, matricular o reservar en deportes sin el "sí" de la persona, o guardar nombres de menores del Deporte Escolar.
- Concluir si alguien cumple los requisitos de un programa de vivienda, o anunciar una adjudicación sin fuente oficial que lo diga.

### Cuándo parar y preguntar

- Una fuente no tiene fila firmada en `docs/legal.md`, o la respuesta real no coincide con `docs/sources.md`.
- Una URL del Ayuntamiento desaparece o pide identificación donde antes no.
- Aparece un 403, un 429 o una página anti-bot de forma repetida.
- Necesitas cambiar el esquema, un código de salida o una restricción de 5.1.
- Quieres añadir una fuente o una escritura que no está en el ARRANQUE.
- La review propone un refactor grande (va a `REF-<n>`).
- Una sesión de tramitar pasa a `outside`, encuentra un paso que no está en el catálogo, o un campo o botón que la política no sabe clasificar.
- El banner, el índice o el buscador necesitarían red, o romperían la salida para agentes.
- Hay un cambio de alcance.
