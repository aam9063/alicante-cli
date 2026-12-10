# Review report: SPIKE-04

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura)
- **Date:** 2026-12-10
- **Scope reviewed:** `docs/spikes/SPIKE-04-oposiciones.md` y las capturas de `testdata/oposiciones/`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| minor | `SPIKE-04-oposiciones.md` | El desglose de «22 peticiones» sumaba 20: dos sin identificar. | **Corregido.** El total pasa a 20, que es lo que el registro documenta, con el desglose reconciliado. No se inventaron las dos que faltaban. |
| minor | `SPIKE-04-oposiciones.md` | «`bases.php`: HTTP 200, `application/pdf`, ~167 KB» observado en vivo sin captura y sin marcarlo. | **Marcado** como observado en vivo sin captura, apuntando a la declaración del README. |
| nit | `testdata/oposiciones/listado/oposiciones.listado.entries.json` | Claves mezcladas: `header`/`year`/`title` en inglés junto a `Grupo`/`Turno`/`Plazas` en español. | **Corregido.** Claves normalizadas al vocabulario del modelo, valores verbatim; comprobado que los 126 × 10 valores son idénticos byte a byte. |

## Veredicto

Approve. El revisor reprodujo casi todo el informe desde las capturas y coincide: 126 convocatorias (2019:1 · 2021:6 · 2022:45 · 2023:8 · 2024:29 · 2025:37, sin 2020, sin paginación), vocabulario de grupo exacto, los siete valores de turno incluidos los compuestos, los ocho estados con la errata de la fuente, `idconv` reutilizado entre años, las dos trampas de cabecera demostradas y las cabeceras truncadas a 60 caracteres. **Todos los huecos de modelo que el informe reclama están probados por las capturas.** Las pegas eran aritmética y marcado, ya corregidas.

### Not verified

- Las páginas de listas con nombres de candidatos no se descargaron (bien), y por eso no se probó su forma.
- Las variantes de `bases.php` (`tipo=e`, `idioma=va`, otros `numero`), el PDF completo y `SRC-OOAA`.
- El desglose de peticiones cuadra ahora con el registro; si la sesión original tuvo dos peticiones más, se perdieron al no guardarse el log.
