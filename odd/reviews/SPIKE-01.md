# Review report: SPIKE-01

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura)
- **Date:** 2026-12-10
- **Scope reviewed:** `docs/spikes/SPIKE-01-cita.md` y las capturas de `testdata/cita/`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| major | `SPIKE-01-cita.md` (cabeceras) | El informe afirmaba cabeceras HTTP (`application/json` sin charset, `Vary`, `Server: Apache/2.4.6`, ausencia de `X-RateLimit-*` y `Retry-After`) **sin ninguna captura de cabeceras**, y sin marcar que se hubieran observado en vivo. La convención de `testdata/sede/headers-resumen.txt` demuestra que el proyecto ya la tenía. | **Corregido.** `testdata/cita/headers-resumen.txt` con las cabeceras reales del `robots.txt` 404, de los cuatro endpoints de consulta y de `cola?idServicio=Y`; cada afirmación del informe apunta a su captura. |
| major | `SPIKE-01-cita.md` §4, §6 | Las conclusiones estructurales fuertes («exactamente 7 llamadas», «no hay endpoint de días», `colaRestringida` oculta el panel, la forma de `crear`/`cancelar`/`consultar-cita-previa`) se apoyaban en **chunks JS que no estaban en la captura**: si la SPA se regenera, no queda evidencia. | **Corregido.** `chunk-QQCODXCQ.js` literal (las 7 llamadas) y tres extractos del chunk de formulario y calendario, con el SHA-256 del fichero completo anotado. El informe añade la advertencia de que un rebuild invalida los chunks. |
| minor | `SPIKE-01-cita.md` §3.2/§3.4 | Observaciones en vivo sin captura y sin marca: las cinco gestiones de `Y` (incluida la `K` local que sostiene el hueco `(idServicio, idCola)`), `D` y `X` vacías, el array de ocho horas y el domingo con `[]`. | **Corregido.** `cola-Y.json` y un día vacío capturados; el resto marcado como «visto en vivo, sin captura». |
| minor | `SPIKE-01-cita.md` | Aritmética: «14 del shell» sumaba 13 y el registro tenía 11 JS. | **Corregido.** El total real es 24 en la sesión original (8 API + 14 del shell, incluido `main-*.js` que faltaba) y 8 más en la ronda de corrección: 32, todas de lectura. |

## Veredicto

Approve after one correction round → **cumplido**. El trabajo de campo era correcto y honesto —ninguna petición de escritura, `colaRestringida: true` declarado como no observado, PII enmascarada sin romper la estructura— pero las afirmaciones centrales de T2/T4 no eran verificables con lo comiteado. Ahora cada una tiene su captura o su marca.

### Not verified

- `colaRestringida: true` sigue sin observarse en vivo.
- `consultar-cita-previa`, los errores del API y las fechas fuera del horizonte no se probaron, y no deben probarse sin una cita real.
- Las cabeceras corresponden a una sesión; el servidor puede cambiarlas sin aviso.
