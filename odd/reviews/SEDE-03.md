# Review report: SEDE-03

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-11
- **Scope reviewed:** `dev..82eb347` en `al/ola2-03-tramites`: `internal/source/tramites/`, `internal/app/procedures.go`, `internal/cli/procedures.go`, los cuatro goldens y el feature map

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **blocker** | `internal/source/tramites/client.go` (`Sheet`) | **El tramitador era alcanzable por un camino de uso ordinario.** La fila 15 del catálogo (Urbanismo) no enlaza a una ficha: enlaza directo a `https://bpm.alicante.es/OAC/TramitadorExt.jsp?...`, y su `id` es la URL entera. `Sheet` pedía cualquier entrada que no fuera un `node/…`, así que `tramites show` sobre esa fila **hacía la petición** al tramitador —reproducido por el revisor con un proxy muerto: cuatro reintentos contra ese host—. Rompe la regla más dura de la tarea (L3), P-10 y lo que el propio feature map afirmaba. | **Corregido.** El cliente HTTP gana `Request.AllowedHosts`, comprobado en la URL inicial **y en cada salto de redirección antes de abrir el socket**, con el tipo `outside_sede` (código 2) y sin reintentos. `tramites` declara sus dos hosts; una entrada fuera de ellos **no se pide nunca**: se devuelve lo que el catálogo ya da y el handoff se construye desde ahí. Test que exige cero peticiones de ficha para esa fila. |
| **major** | `internal/httpx/httpx.go` (`CheckRedirect`) | Un `301` desde una ficha hacia el tramitador **se seguía en producción**: el guard de hosts existía solo en modo test. Reproducido sirviendo una ficha que redirige a ese host. | **Corregido.** La lista de hosts se valida en cada salto (`CheckRedirect` corre antes de marcar) y la negativa no depende del modo test. Tests con el modo test desactivado para que la única causa posible sea la lista. |
| minor | `internal/source/tramites/parse_test.go` | Una aserción no podía fallar: `if first.Title != want.Title && first.Title == ""`. | **Corregido** para comprobar lo que decía comprobar. |
| minor | `internal/source/tramites/parse_test.go` | `wantAreas["Pagos y Recaudación"] = 0` no prueba nada: una clave ausente en un mapa ya devuelve cero. | **Corregido** a una comprobación de ausencia, que es lo que fija que un epígrafe recortado sin trámites no inventa filas. |
| minor | rama frente a `dev` | El diff presentaba una reversión de `.github/workflows/ci.yml` que no era de esta tarea: la rama se cortó antes del cambio de CI. | **Aclarado.** GitHub aplica al mergear solo los commits de la PR; esta no toca `ci.yml`. |
| nit | — | Ambigüedad de recuento: «cero peticiones» es literal en el cliente, pero un `show` de esa fila sí lee el catálogo una vez para encontrar la fila. | **Documentado** en el feature map: una lectura de catálogo, cero de ficha, y nada sale de los dos hosts permitidos. |

## Veredicto

Approve after one correction round → **cumplido**. El revisor dio por buenos los puntos que pedían demostración, con el binario: el área sale del epígrafe y no del título; `auth` es `null` cuando no se sabe y `none` solo cuando la ficha no da enlace; `documents` y `places` vacíos salen `null`, no `[]`; el handoff es el objeto de §6.4 con las instrucciones **literales**, `clave_status` solo puede ser `unknown` y `checked_at` nulo; sin enlace online no hay handoff, no uno vacío; la frontera de campo ya no arrastra la etiqueta siguiente; y `texpcod=ES03` queda registrado como observado, con el charter intacto y la discrepancia anotada.

El blocker era el que importaba: no un bug de salida, sino la única regla que este comando no podía romper. Está cerrado en el sitio correcto —el cliente HTTP compartido— así que cualquier fuente futura que deba quedarse en su host lo hereda.

### Not verified

- Comportamiento en vivo contra la sede y el portal: sin red en la review; se probó contra las capturas en loopback.
- El catálogo real (35 epígrafes) frente al recorte (5): el parser está anclado al marcador, no al número.
- Validación con un validador JSON Schema independiente: los goldens se comparan, no se validan con una herramienta externa.
- `make e2e`, la TUI y las herramientas MCP de esta fila: llegan con sus tareas.
