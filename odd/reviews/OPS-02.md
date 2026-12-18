# OPS-02 · review

`schema`: los esquemas del contrato servidos desde el binario. Rama
`al/ops-02-schema`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario ejecutado y comparado byte a byte.

## Veredicto

**Aprobado tras corregir.** El comportamiento salió correcto y verificado; lo
que faltaba era el informe (el bloqueante de proceso) y dos clavos menores en
los tests, ambos puestos. Queda una desviación consciente del literal de §5.1
—sin golden de `schema`— que se razona abajo.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | bloqueante para mergear | `odd/reviews/OPS-02.md` | El informe de review (S8/T4) no existía, y `scripts/require_review.sh` lo exige con el ID en el título. | **Corregido**: es este fichero. |
| JD-A-002 | seguimiento | `internal/cli/schema_test.go` | §5.1 pide golden de texto y de JSON para todo comando que imprime datos, y `schema` no lo tiene. | **Aceptado con razón, no llevado al literal**: la salida de `schema` es el propio fichero del contrato, y un golden sería una copia byte a byte de `schemas/beach.json` —dos artefactos que se desincronizan— mientras que el test compara la salida con el fichero versionado (`TestSchemaServesTheVersionedFile`), que pinza lo mismo y más. La excepción está dicha en el Feature Map y aquí. |
| JD-A-003 | sugerencia | `internal/cli/schema_test.go` | El test del nombre desconocido miraba `stdout + stderr` y el de los flags no comprobaba stderr vacío: habría pasado aunque el diagnóstico se fuera a stdout. | **Corregido**: el nombre desconocido exige `stdout == ""` y la lista en stderr; los flags exigen stderr vacío. |
| JD-A-004 | sugerencia (observacional) | `internal/cli/schema.go` | La cabecera de ayuda muestra `Uso: alicante schema [flags]` sin el `NAME` de la forma canónica. | **No se cambia, a propósito**: todas las filas del árbol usan `Use: <nombre>` y la forma la dice el `Long` y el error de uso; alinear solo `schema` rompería la coherencia del índice por una ventaja cosmética. |

## Verificación

- `bash scripts/check.sh`: **exit 0**, `==> check: OK`.
- `bin/alicante schema beach | cmp - schemas/beach.json` → **idénticos**; lo
  mismo con `--json` y `--jsonl`.
- `bin/alicante schema` sin nombre → exit 2, stdout vacío, uso a stderr.
- `bin/alicante schema no-existe` → exit 2 con la lista de los 48 nombres
  disponibles, en stderr.
- `bin/alicante schema ../go.mod` → error de uso: `embed.FS` no deja salir del
  directorio embebido.
- `TestSchemaNamesMatchTheDirectory` cruza la lista que sirve el binario con los
  ficheros de `schemas/`, así que un esquema nuevo está disponible en cuanto se
  versiona.
- `bin/alicante buscar schema` encuentra la fila; el índice golden la pinta en
  HERRAMIENTAS sin atajo.

## Riesgo

`Risk: item 3` — el cambio añade un paquete Go dentro de `schemas/` (el
directorio del contrato) y una fila a la tabla `bodies`. El paquete embebe los
mismos ficheros que los tests ya validan y no introduce dependencias; el resto
de filas no cambia y sus goldens siguen idénticos.

## Seguimiento

- La excepción del golden (§5.1 frente a §6.2) queda razonada aquí y en el
  Feature Map; si el dueño prefiere el literal, es un test trivial que compare
  `testdata/golden/schema-beach.txt` con `schemas/beach.json`.
