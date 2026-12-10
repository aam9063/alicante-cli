# Review report: CITA-02

- **Reviewer:** `jd-judge-a` (juez adversarial ciego, contexto limpio, solo lectura, sin acceso a la implementación previa) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-10
- **Scope reviewed:** `dev..HEAD` en `al/ola2-cita-02`: `internal/model/appointments.go`, `schemas/appointment_day.json`, `internal/app/appointments.go` (+test), `internal/cli/appointments.go` (+test), goldens de `internal/cli/testdata/golden/` y `docs/feature-map.md`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| major | `internal/cli/appointments.go` (`refuseForeignFlags`, `daysQuery`, `slotsQuery`, `servicesQuery`) | **Los flags de una manera de la fila se ignoraban en silencio en las otras**, y el feature map del propio PR afirmaba lo contrario. Verificado ejecutando: `cita dias R-A --morning`, `--afternoon`, `--before`; `cita horas … --from/--before/--morning/--afternoon`; `cita servicios … --from/--before/--morning/--afternoon` → todos exit 0 sin efecto. Un agente que pidiera `cita dias R-A --before 2026-12-20` recibía el horizonte completo como si el filtro existiera. | **Corregido.** `refuseForeignFlags` cubre el conjunto entero en las cuatro maneras, cada flag con el motivo de dónde vive. 12 casos nuevos en `TestAppointmentsUsageErrors`, y la frase del feature map reescrita para nombrar el conjunto real. |
| major | `internal/app/appointments.go` (`citaWalk`) | **El fin del recorrido estaba anclado a `--from`, no al horizonte de la gestión.** Con `--from` futuro, hoy + 15 días quedaba dentro de un recorrido que se extendía más allá del último día reservable: hasta `maxCitas−1` peticiones inútiles por invocación (P-06) y una ventana que se desplazaba con el flag. Contradecía T1 y el feature map. | **Corregido.** El último día consultable es `hoy + maxCitas`; `--from` solo mueve el principio y no puede ensanchar la ventana que la fuente publica (P-04). `TestAppointmentDaysFromDoesNotMoveTheHorizonEnd` fija la regla con un `--from` posterior al inicio. |
| medium | `internal/app/appointments.go` (`AppointmentDays`) | **`--from` en el pasado se aceptaba en silencio**, mientras que `--before` anterior a mañana es exit 2 en `cita proxima`: dos reglas distintas para la misma pregunta dentro de la fila. Con `--from 2026-12-10` el recorrido incluía el día de hoy y perdía el extremo lejano del horizonte. | **Corregido.** `--from` anterior a mañana es `usage` (exit 2) antes de la primera petición, con la fecha y el primer día consultable en el mensaje. Test en las dos capas. |
| low | `internal/app/appointments.go` (`citaSlots`, `slotsEntry`) | **La entrada del memo de cortesía perdía la frescura**: al refactorizar el memo para compartirlo entre las tres maneras, la entrada guardaba solo los slots, así que un golpe de cortesía informaba `stale: false` aunque la respuesta original viniera caducada. Regresión de fidelidad de T5. | **Corregido.** La entrada guarda `stale` y el instante del fetch original, y el golpe de memo los sirve. `TestAppointmentSlotsMemoKeepsStale`. |
| suggestion | `internal/cli/appointments.go` (`renderDaysJSONL`, `renderNextJSONL`) | **Un recorrido vacío con `--jsonl` escribía cero bytes y exit 0**: el `meta.notice` con el motivo no aparecía por ninguna parte, así que un agente que solo lee JSONL no distinguía «no hay hueco» de un fallo silencioso. | **Corregido.** Un recorrido vacío emite una línea con `data: []` y su meta con el notice, en las dos maneras que recorren. `TestAppointmentsEmptyWalkJSONLKeepsTheNotice` y el e2e de `proxima --afternoon --jsonl`. |
| suggestion | `internal/app/appointments.go` (`unknownQueueError`) | **Mensaje degenerado con lista vacía**: si `/cola` responde `[]` para el área, el error leía «Las gestiones del área X son: .». | **Corregido.** Con lista vacía el mensaje dice que el área no publica hoy gestiones con cita previa, sin lista colgando. `TestAppointmentDaysAreaWithoutGestionesIsNotFound`. |
| nit | `AGENTS.md` §2 y `docs/feature-map.md` (todas las filas) | **La receta `ALICANTE_FIXTURES=1` no existe en el código**: ningún fichero lee esa variable, así que un comando «contra capturas» va en vivo. Deuda previa de todo el repo, pero CITA-02 la encarece: una invocación mal usada lanza ~17 peticiones reales. | **Registrado, no corregido aquí.** Fuera de la superficie de este PR (es del arnés `make e2e`, tarea propia): el revisor lo detectó al lanzar sus propias pruebas y pasó a servidores loopback en cuanto lo vio. Va al backlog de QA. |

## Veredicto

Aprobar tras una ronda de correcciones → **cumplido**. Los dos majors eran reales y del tipo que envejece mal: una promesa del feature map (flags cruzados) que el código no cumplía, y un recorrido que podía preguntar días fuera de la ventana que la fuente publica. Ambos quedaron cerrados con test, no con prosa. Los medium y el low eran de la misma familia —una regla aplicada en un sitio y no en su vecino, y una frescura que se perdía en el camino corto— y también están fijados con test.

Lo que la tarea existía para demostrar se verificó ejecutando: el recorrido no se pasa del horizonte `maxCitas`, no lanza bucles ni peticiones en paralelo, un fallo a mitad es un error honesto y no un resultado parcial, la cortesía de dos minutos se comparte de verdad entre `horas`, `dias` y `proxima`, la frontera de las 14:00 corta al carácter, `--before` es inclusivo, y ningún campo se inventa.

## Verificación

Todo se comprobó **ejecutando**, no leyendo:

- `go build`, `go test ./...` y `bash scripts/check.sh` en verde (gofmt, vet, staticcheck, govulncheck, archtest, escáner de DNI, legal, feature map, goldens).
- RED→GREEN observado en los puntos 1, 3, 5 y 6 (exit 6 o resultado vacío antes del fix; exit 2 y la línea con notice después).
- Binario real, solo lectura: `cita dias R-A --morning` → exit 2 nombrando `cita proxima`; `cita servicios --from …` → exit 2; `cita dias R-A --from 2020-01-01` → exit 2 con la fecha válida; `cita proxima R-A --afternoon --jsonl` → una línea con `data: []` y el motivo.
- Cortesía compartida: un único `slotsMemo` con clave `área/cola/fecha` sirve a `horas`, `dias` y `proxima`; `TestAppointmentNextReusesTheCourtesyMemo` y `TestAppointmentSlotsMemoKeepsStale` lo fijan.
- Frontera mañana/tarde: el revisor la probó con horas en 13:59/14:00/14:01 — corte exacto en 14:00, coincidente con la ayuda al carácter. La comparación léxica es segura porque el parser valida `HH:MM:SS` y recorta a `HH:MM` cero-rellenado.
- Fallo de red a mitad del recorrido: exit 5, stdout vacío, diagnóstico por stderr, nada de resultado parcial silencioso.
- P-04: ningún campo inventado (`free_count` contado, `horizon` del listado, `from` eco de la consulta); `maxCitas` ausente detiene el recorrido con `source_changed` en vez de inventar un límite.

### Not verified

- La TUI y las herramientas MCP de esta fila: fuera de la superficie (llegan con TUI-01 y MCP-01).
- `maxCitas` = 0 o negativo en la fuente real: no observado en SPIKE-01; el código trata el horizonte ausente como `source_changed` y un horizonte 0 como recorrido vacío con su notice.
- Cambios de hora (DST) alrededor de un `AddDate`: las fechas de prueba están en diciembre; `model.Date` no lleva zona, así que el riesgo es del cálculo, no del contrato.
- El arnés `ALICANTE_FIXTURES` (ver el nit): no existe en el código, y no se ha creado aquí.
