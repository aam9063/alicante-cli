# ENV-01 · review

`air` (alias `aire`). Rama `al/env-01-air`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra un doble local de la captura.

## Veredicto

**Aprobado tras corregir.** El único hallazgo accionable era real y de contrato:
la ventana de fechas del aviso se comparaba como texto `dd/mm/yyyy`, que ordena
por día y no por tiempo, así que una ventana que cruza de mes o de año salía
invertida en `meta.notice`. Corregido comparando la fecha ya parseada, con su
test. Las otras dos sugerencias quedan como seguimiento documentado.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | aviso | `internal/app/air.go` | La ventana servida se calculaba comparando `Date` como string: con un CSV que cruza medianoche (y mes), el aviso podía decir «del 01/01/2027 al 31/12/2026». Texto del contrato JSON, invisible en la captura actual. | **Corregido**: las fechas se parsean (`02/01/2006`) antes de comparar; test `TestAirNoticeWindowCrossesMonths`, que cruza de año y exige el orden cronológico. |
| JD-A-002 | sugerencia | `internal/app/air.go` | El `Meta` se construía dos veces (rama `--station` y rama por defecto), con riesgo de divergir al añadir un campo. | **Pendiente como seguimiento**: hoy las dos ramas producen el mismo `Meta` salvo el texto del aviso, y unificarlas sin necesidad observable sería un refactor de drive-by. Queda anotado. |
| JD-A-003 | sugerencia | `internal/cli/air.go` | Las comunes `--limit`/`--grep`/`--since`/`--until` se aceptan y se ignoran sin aviso. | **Documentado**: el Feature Map ya dice que la fila no las usa; queda como candidato a rechazarlas como uso en una tarea transversal de flags (afecta a varias filas). |

## Verificación

- `bash scripts/check.sh`: **exit 0**.
- **Con el binario** contra la captura: 200 lecturas de 8 estaciones (3
  municipales y 5 del puerto); `--station 03014012` → 8 filas; por nombre
  (`Florida Babel`) → 40; ambiguo o desconocido → exit 2; `--offline` → exit 2;
  `--json`/`--jsonl` excluyentes; stderr vacío y stdout limpio.
- `meta.notice` dice lo que la fuente no garantiza: dato **provisional**
  (pendiente de validación del Centro de Control) y hora **solar**.
- El filtro es por código `03014`, no por provincia (la provincia dice
  «Alicante/Alacant» también para Alcoi o Elx), y hay un test que lo pinza.
- Un `valor` vacío o «Sin datos» no entra; la unidad y el color se sirven byte a
  byte, sin normalizar grafías.

## Riesgo

`Risk: item 3` — el cambio añade un campo al `App` y su wiring, una fila a la
tabla `bodies` y completa `schemas/air_reading.json`. Los goldens de otras filas
no cambian y `internal/model` sigue validando sus entidades contra el esquema.

## Seguimiento

- `docs/sources.md` no existe: las notas de formato de cada fuente (aquí, las
  grafías de unidad) no tienen hogar todavía; va con las docs de la release.
- La API Pentaho que el HTML de la RVVCCA deja ver no se usa: es una fuente
  interna no documentada y entraría primero en `docs/sources.md`.
