# Review report: CITA-01

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-11
- **Scope reviewed:** `dev..03cf64c` en `al/ola2-cita-01`: `internal/model/appointments.go` y los dos esquemas (commit 1), `internal/source/cita/`, `internal/app/appointments.go`, `internal/cli/appointments.go`, los goldens y el feature map (commit 2)

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| major | `internal/app/appointments.go`, `internal/cli/appointments.go` | **`cita horas` pedía la disponibilidad de una gestión inexistente sin comprobar nada**: `cita horas Z-Q --date …` devolvía **ocho horas libres con código 0**. Si el servidor real responde `[]` a un par desconocido, la salida leería «Sin horas libres ese día»: un fallo de búsqueda disfrazado de día vacío, justo lo que `services --area` evita con su código 4. | **Corregido.** El área se valida contra el endpoint de áreas (caché de 24 h) antes de preguntar disponibilidad, con el mismo error de uso. La cola queda como dato vivo —la fuente no tiene endpoint para validarla sola— y eso queda escrito en el feature map como resto deliberado. |
| minor | `internal/cli/appointments_test.go` (arnés) | El arnés respondía el mismo día para **cualquier** par, así que ningún test podía distinguir un par bueno de basura: el agujero anterior era invisible para la suite. | **Corregido.** El arnés solo responde su par conocido y rechaza el resto; test de área desconocida con código 4. |
| minor | `internal/cli/appointments.go` | `cita servicios --date` se aceptaba y se ignoraba en silencio. | **Corregido.** Error de uso, simétrico al que ya existía para `--area` en `horas`. |
| minor | `internal/app/appointments.go` | Tras un `--refresh`, el memo de cortesía no se actualizaba: una llamada normal treinta segundos después servía la entrada vieja de t=0 en vez de la respuesta fresca ya obtenida. | **Corregido.** La respuesta fresca se guarda siempre; test de los dos sentidos. |
| minor | `internal/model/appointments.go` | `Appointment` conserva la forma antigua (`code`, `service_code`) —correcto, es CITA-03— pero **nada lo decía**: ni el comment, ni el test de contrato, ni el feature map. | **Corregido.** Frase en el doc comment y aserción que fija la retención hasta CITA-03. |
| minor | `internal/cli/appointments_test.go` | El golden de `services` decía representar la captura `Y` pero llevaba `days_ahead: null` y contactos nulos, cuando la captura trae `maxCitas: 15` y los contactos enmascarados: el golden no representaba lo que decía. | **Corregido.** La muestra del golden se construye con el caso de uso y el parser reales sobre las capturas, así que golden y captura no pueden volver a discrepar. |
| minor | `internal/cli/appointments_test.go` | `TestAppointmentServicesEmptyIsASuccessContext` no podía fallar salvo pánico. | **Corregido.** Aserta la frase del listado vacío. |
| minor | `internal/cli/` | `--jsonl` no tenía test ni golden, mientras el feature map lo prometía. | **Corregido.** Dos goldens nuevos: `appointments-services.jsonl` y `appointments-slots.jsonl`. |
| nit | `internal/cli/appointments.go` | `cita horas r-a` aceptaba minúsculas pero `cita servicios --area r` salía con código 4: asimetría sin motivo. | **Corregido.** `--area` se normaliza igual que el token. |
| nit | `internal/source/cita/parse.go` | `cleanHTMLPointer` no trataba `"."` como ausencia mientras el otro normalizador sí: la misma trampa con dos reglas. | **Corregido.** Criterio único. |
| nit | `internal/cli/appointments.go` | El aviso de cortesía del pie no tenía test. | **Corregido.** Aserción sobre el pie. |
| **falso positivo** | — | El revisor informó de que «los dos commits no existen» y que el contrato no estaba separado. | **Sin acción.** Los commits `05bdecb` y `03cf64c` existen, están empujados y la PR los muestra; la causa fue que lancé la review sin apuntarla al worktree, así que miró `git log` en `dev`. |

## Veredicto

Approve after one correction round → **cumplido**. El revisor dio por buenos los puntos que pedían demostración: **no hay camino de escritura** —`crear-cita-previa` y `cancelar-cita-previa` solo aparecen en documentación y comentarios, y el cliente construye únicamente las tres rutas de consulta con lista de hosts—, el par `(area_id, queue_id)` es la identidad en modelo, esquemas, goldens y parser sin residuos del `code` viejo, P-04 se respeta con las tres trampas de la fuente (`email` nulo o `"."`, código postal rellenado, HTML dentro de la descripción), la cortesía es por gestión **y** día con reloj inyectado y `--refresh` la esquiva, y el día vacío es éxito de punta a punta.

Lo que impedía el aprobado era un fallo de honestidad, del mismo tipo que los que cazamos en las fuentes anteriores: responder «no hay horas» a una gestión que no existe. Ahora se niega a contestar y dice qué áreas hay.

### Not verified

- El comportamiento del servidor real ante un par inexistente, una fecha fuera del horizonte o un formato raro: **prohibido provocarlo**. La cola queda sin validar por diseño y así está documentado.
- `colaRestringida: true` real: nunca observado; viaja como dato vivo por gestión, no como catálogo estático.
- Las 18 áreas reales: la captura recortada tiene cuatro.
- El memo de cortesía a través del binario: cada invocación es un proceso nuevo, así que solo es observable a nivel de `internal/app` con reloj inyectado.
- MCP y TUI para esta fuente: llegan con sus tareas.
