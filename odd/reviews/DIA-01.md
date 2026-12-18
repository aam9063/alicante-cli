# DIA-01 · review

`recycling` (alias `reciclaje`). Rama `al/dia-01-eco`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra un doble local de la captura.

## Veredicto

**Aprobado.** Sin hallazgos bloqueantes. Las tres sugerencias están cerradas
(una de ellas era un aviso que podía mentir con `--limit`), y el informe que
faltaba es este.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | sugerencia | `docs/feature-map.md` | La fila llamaba «error de uso» al `--offline` sin caché, cuando lo observado es `source_unavailable` con **código 6**: «error de uso» es la terminología del 2. | **Corregido**: la fila dice el código real. |
| JD-A-002 | sugerencia | `internal/source/eco/parse.go` | La nota de formato citaba `docs/sources.md`, un fichero que **no existe** (el hueco es real y va con las docs de la release). | **Corregido**: la nota se ancla en la fila `SRC-ECO` de `docs/legal.md`, que es el documento que registra lo que la fuente publica. |
| JD-A-003 | sugerencia | `internal/app/recycling.go` | El aviso de límite saltaba con `served == q.Limit` aunque no se hubiera cortado nada: con `--limit 1` y una sola localización, el aviso afirmaba haber parado la lectura sin haber cortado. | **Corregido**: el límite se aplica después de filtrar y el aviso solo sale cuando de verdad corta; test nuevo `TestRecyclingLimitOnlyTruncatesWhenItCuts`. |
| JD-A-004 | aviso | `odd/reviews/DIA-01.md` | Faltaba el informe (S9). | **Corregido**: es este fichero. |

## Verificación

- `bash scripts/check.sh`: **exit 0** (tras anotar la celda `Paquete` de
  `SRC-ECO` a `internal/source/eco/`; la firma del 2026-12-11 no se tocó).
- **Con el binario** contra la captura: `recycling` (texto) sirve los dos
  ecoparques con su horario íntegro y las dos listas de residuos (17 y 9 ítems),
  el handoff de enseres y el aviso del calendario; `--json` y `--jsonl` con el
  sobre; `reciclaje` idéntico; `--grep elche` filtra; `--offline` sale 6;
  una página con la frase del horario reescrita sale **7** con su issue.
- El esquema `eco_point.json` valida la salida (y conserva la rama `EcoPoint`
  que `internal/model` necesita).

## Riesgo

`Risk: item 3` — la fila toca `internal/app/notices.go` (campo y wiring), la
tabla `bodies` y `docs/legal.md` (una celda, sin firma). Los goldens de otras
filas no cambian.

## Seguimiento

- La página escribe **«Barítono Paco Latorre»** donde la calle es «Barón Paco
  Latorre»: se sirve como la fuente lo publica (P-04). Normalizarlo sería una
  decisión del dueño, no un arreglo del parser.
- `docs/sources.md` no existe todavía: es el hogar natural de estas notas de
  formato y va con las docs públicas de la release.
