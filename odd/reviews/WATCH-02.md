# WATCH-02 · review

Tipos de la tabla de ARRANQUE §5.3: intervalos mínimos, asuntos y P-07 en el
contenido del aviso. Rama `al/watch-01-02` (con WATCH-01, que va primero).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), sobre el árbol completo y con el binario recompilado.

## Veredicto

**Aprobado tras corregir.** Un tipo figuraba como servido sin sonda —un
`appointment` que respondía «error de composición interna» como si la fuente
estuviera caída— y la respuesta de `watch run` no validaba contra ningún
esquema. Los dos están corregidos y el resto de la tabla quedó verificado con el
binario y con dobles locales.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-002 | bloqueante | `internal/watch/kind.go` + `internal/app/watch.go` | `appointment` se registraba como servido (y el README y la ayuda lo listaban) pero no tenía sonda: `watch run` respondía un «error de composición interna» con exit 6, como si la fuente estuviera caída. | **Corregido**: sonda real que lee el caso de uso de cita y devuelve el primer hueco como entrada (el asunto es `ÁREA-COLA`; sin el par, error de uso que nombra la forma). Verificado con el binario y el doble de cita: `hueco-A-P-2026-12-13-09:00`. Tests: `TestWatchAppointmentProbeReadsTheFirstSlot`, `TestWatchAppointmentProbeRejectsASubjectWithoutThePair`. |
| JD-A-006 | no bloqueante | `internal/cli/watch.go` + `schemas/` | La respuesta de `watch run` no validaba contra ningún esquema: no existía la forma del sobre de `run` (ni `watch.json` ni `watch_event.json` la describen). | **Corregido**: `schemas/watch_run.json` y `TestWatchRunValidatesAgainstItsSchema`. |
| JD-A-007 | no bloqueante | `odd/reviews/` | Faltaba el informe (S12). | **Corregido**: es este fichero y el de WATCH-01. |

## Verificación

- Los tipos de §5.3 están todos registrados con su intervalo mínimo y su forma
  de asunto (`TestMinIntervalTable`, `TestKnownKindsComplete`,
  `TestSubjectShapes`, `TestPendingTasks`).
- Los tipos cuya fuente no existe (`ecopoint`, `water`, `service-online`,
  `housing-*`, `sports-*`, `track`, `sports-school`) se guardan y `watch run` los
  rechaza nombrando la tarea pendiente: verificado con el binario
  (`watch add --type water …` → «fuente pendiente (DIA-04)»).
- P-07: `watch.Notice` recorta el título a 120 caracteres, aplana saltos de línea
  y no tiene campo donde llevar el cuerpo; `TestNoticeJSONNeverCarriesDNI` mete
  un DNI, un teléfono y un cuerpo de edicto y comprueba que no aparecen.
- **Con el binario**: un cambio en la fuente entrega el aviso con el par
  título-enlace, y el estado guarda solo id + hash (`watch_state`).

## Riesgo

`Risk: item 3` — la tabla de tipos se consume desde la CLI, el README y el
Feature Map, y el estado vive en la base local compartida (`store.watch_state`,
por vigilancia). Los tests de `internal/store` siguen verdes y un aviso nunca
guarda cuerpos (P-07).
