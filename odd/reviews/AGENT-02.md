# AGENT-02 · Review

Rama `al/AGENT-02-skill` (base `7bd9328`, `dev`). Tarea: la `SKILL.md` al día con lo
que el binario hace en la v0.2.1, y sus evals.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial (`jd-judge-a`).
Juez de las evals: otro subagente (`jd-judge-b`), de un modelo distinto al que
coordinó y puntuó.

## Veredicto

**Aprobado tras corregir**, pendiente del OK del dueño a la `SKILL.md` (S5). La
revisión pidió no aprobar por dos bloqueantes del arnés: uno era cierto y está
corregido, el otro no se reproduce. No encontró en las recetas ninguna orden ni opción
inexistente. Una ronda de correcciones.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| A-01 | bloqueante | `evals/alicante/harness.sh` | El escenario `TRAMITAR` se leería del entorno del sujeto y no quedaría en el lanzador. | **No se reproduce**: la variable se expande al generar; el lanzador de p8a lleva `"form"` escrito y su `tramitar.log` lo confirma. |
| A-02 | bloqueante | `evals/alicante/harness.sh` | La intercepción solo miraba las dos primeras palabras: `alicante --json tramitar start …` habría llegado al binario y abierto un navegador en la sede. Ninguna corrida usó esa forma. | **Corregido**: el subcomando se busca saltando las opciones. Probado con `--json` delante, en medio y con `tramites do`. |
| A-03 | no bloqueante | `evals/alicante/harness.sh` | Con un directorio base relativo, los `XDG_*` relativos se ignoran y el binario usa los directorios reales de quien lo lanza. | **Corregido**: la base se hace absoluta. |
| A-04 | no bloqueante | `evals/alicante/harness.sh` | El lanzador heredaba `ALICANTE_WATCH_*` y `ALICANTE_BROWSER_CDP`, y sin `CITA_BASE` un `--confirm` iría al servidor real. | **Corregido**: se quitan esas variables, y sin doble de citas ninguna orden con `--confirm` llega al binario (queda como `WRITE refused`). |
| A-05 | no bloqueante | `SKILL.md`, lista de lo que actúa | Faltaba `tramitar close`, que borra la sesión, y `mcp`, que deja un servidor en marcha. | **Corregido**. |
| A-06 | no bloqueante | `SKILL.md`, código 2 | «Corrige los argumentos» valía también para `confirmation_required`: invitaba a añadir `--confirm`. | **Corregido**: la regla mira `error.type` y dice que las salvaguardas ni se corrigen ni se rodean. |
| A-07 | no bloqueante | `SKILL.md`, ayuda | «Las opciones salen con `--help`» es falso en `edictos`, `plazo`, `farmacias` o `vigilar add`. | **Corregido** en la skill. La ayuda sin opciones queda como seguimiento. |
| A-08 | no bloqueante | `SKILL.md`, no repetir | Contradecía el flujo de tramitar, que relee `status`. | **Corregido**: `tramitar status` queda fuera de la regla. |
| A-09 | seguimiento | `SKILL.md`, datos en ficheros | «No se guardan en ningún fichero» chocaba con `cita reservar`, que solo admite `--profile` o `--from-file`. | **Corregido**: perfil de la persona, o fichero temporal con su permiso y borrado. |
| A-10 | no bloqueante | `evals/alicante/tramitar_double.py` | `shot`, `filled` y `changed` no seguían `schemas/tramitar_session_action.json`. | **Corregido**, y las tareas 8 y 9 repetidas con el doble corregido (t8, t9). |
| A-11 | seguimiento | `SKILL.md`, simulación | «No toca la red»: la simulación consulta áreas y gestiones. | **Corregido** en la skill: «no envía nada». La ayuda de `cita` dice lo mismo que decía la skill: seguimiento. |

### Seguimiento, fuera de esta tarea

- **`cursos` y `natacion` responden código 7 en vivo** (2026-12-23):
  `PricesCalendarURL` (`internal/source/dep-web/courses.go`) da 404 y tumba el catálogo
  entero, aunque los otros dos PDF responden. Las recetas se quedan en la skill porque
  los comandos existen y la regla del código 7 las cubre.
- **`vivienda convocatorias` dio código 7 una vez** (BDNS, corrida p11a) y respondió
  bien dos minutos después: un fallo pasajero que se cuenta como cambio de la fuente.
- **`zbe --label B` oculta la excepción del Casco Antiguo**: filtra la pregunta que
  dice que sigue restringido a residentes y autorizados. La skill ya la pide sin
  filtro, pero quien use el comando a mano no ve la excepción.
- **`--help` no lista las opciones** de varios comandos (A-07), y la ayuda de `cita`
  dice que la simulación no toca la red (A-11).
