# Review report: MODEL-01

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-10
- **Scope reviewed:** `dev..HEAD` en `al/model-01`: las 31 entidades de `internal/model/`, los 33 esquemas de `schemas/`, `go.mod`/`go.sum` y el doc de tarea (4072 líneas)

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| major | `schemas/housing_promotion.json` vs `internal/model/housing.go` | El esquema exigía `status`, `status_date` y `evidence` (mínimo uno) como no anulables, pero el modelo los deja nulos cuando la fuente no da el estado: un parser o inventa un estado (prohibido por P-04) o emite un documento que su propio contrato rechaza. El test no lo veía porque la muestra mínima ya los rellenaba. | **Corregido.** El esquema aplica la invariante de AGENTS.md §5.1 de forma condicional con `allOf`/`if`/`then`: cuando hay estado, la fecha y al menos una evidencia son obligatorias; sin estado, los tres pueden ser nulos y el parser no inventa nada. Tests de los dos caminos. |
| major | `internal/model/housing.go`, `procedure.go` | El commit importa `internal/output` en contra de la restricción L4 del doc de tarea, sin levantar la restricción en el Log: dos fuentes de verdad opuestas sobre la dirección de dependencia. | **Corregido.** La decisión queda registrada como L6: el sobre y el handoff son de `internal/output` (dueño de §6.1 y §6.4, que no importa `model`), y L4 se levanta porque `output` entró en `dev` antes que esta unidad. |
| major | `schemas/envelope.json` vs `internal/output/output.go` | `age_seconds` era entero no anulable, pero `Meta.AgeSeconds` queda nulo cuando la antigüedad no se puede calcular: el modelo produce un sobre que su esquema rechaza. | **Corregido.** `["integer","null"]` con la semántica escrita (null = desconocido), y test de un sobre sin edad. |
| minor | `internal/model/base.go` | El contrato de campos base no estaba forzado: una entidad con `id`/`source`/`source_url` vacíos y `retrieved_at` cero compilaba y serializaba. | **Corregido.** `Validate()` en la interfaz sellada `Entity`, implementado por `Base`, con test de que una base vacía se rechaza. |
| minor | `internal/model/date.go` y todos los patrones de fecha | Un `Date` cero serializa `0001-01-01` y pasaba todos los patrones: un campo obligatorio olvidado producía un documento aceptado por el contrato. | **Corregido.** Patrones restringidos a `^2[0-9]{3}-…` y caso negativo en el test de esquemas. |
| minor | `internal/model/appointments.go` y `schemas/appointment.json` | La regla de que el documento nunca se devuelve completo no era visible en el tipo, y el patrón de la máscara habría rechazado un DNI/NIE real que acaba en letra. | **Corregido.** Patrón a cuatro alfanuméricos, la regla en un solo sitio y `// TODO(MODEL-01)` para confirmar la forma real contra una captura anonimizada de `citaprevia` antes de congelarla. |
| minor | `schemas/appointment.json`, `job_call.json`, `deadline.json` | `status` aceptaba cadena vacía: el valor cero de Go pasaba el contrato (fuga que P-04 prohíbe). | **Corregido.** `minLength: 1` en los cuatro sitios, con casos negativos. |
| minor | `internal/model/contract_test.go` | El barrido prohibía **todo** número cero en el sobre, aunque el ejemplo canónico del charter lleva `age_seconds: 0` y un curso gratuito tiene `price: 0`: un falso positivo latente que solo salvaba el valor fijo de la muestra. | **Corregido.** Ceros permitidos solo en `age_seconds` y `price`, test renombrado a lo que de verdad prueba, y muestra con un cero legítimo. |
| minor | `internal/model/samples_test.go` | La muestra «mínima» de promoción rellenaba los tres campos que la ruta mínima debe dejar nulos: era lo que enmascaraba el primer major. | **Corregido.** Muestra mínima de verdad y variante con estado. |
| nit | `odd/tasks/MODEL-01-modelos.md` | La tabla seguía con las seis tareas «pendiente» y el Log no registraba nada. | **Corregido.** Estados al día, commit de referencia, L6 y L7. |

## Veredicto

Reject en la primera ronda → **correcciones aplicadas y verificadas**. El revisor aprobó la base (31 pares modelo↔esquema coherentes en nombres y enums, `unverified_publication` derivado y probado en ambos sentidos, validación contra salida real renderizada por `internal/output` y no contra fixtures a mano) y rechazó por tres contradicciones verificables entre lo que el modelo puede producir y lo que sus esquemas aceptan. Las diez correcciones tienen evidencia RED observada, incluidos los dos majors que solo aparecían al ejercitar la ruta nula.

### Not verified

- **21 esquemas no abiertos línea a línea**: el revisor hizo cruce automático de campos, `required` y `enum` contra el modelo, pero no revisó descripciones ni patrones individuales de `article`, `draft_regulation`, `bulletin_entry`, `council_session`, `tender`, `grant`, `tax_period`, `holiday`, `stop`, `arrival`, `parking`, `air_reading`, `beach`, `eco_point`, `water_outage`, `sports_activity`, `sports_window`, `sports_facility`, `housing_program`, `facility` y `procedure`.
- La forma exacta de la máscara de documento de `citaprevia`: no hay captura en `testdata/` contra la que contrastarla; queda el TODO.
- Comportamiento en vivo de cualquier fuente: no hay parsers todavía.
- El borde en que `retrieved_at` es válido según el esquema pero no parseable por Go para calcular la edad.
- La variante JSONL, que se resolvió en su propio PR (#8).
