# PUB-07 · review

`boletin` deja de fallar cuando el rango incluye un día sin BOE. El 404 cuyo
cuerpo dice «La información solicitada no existe» es un día sin sumario
(`boe.Day.NoPublication`); cualquier otro 404 sigue siendo `source_changed`.
`meta.notice` nombra los días sin sumario.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda y una tanda de correcciones.

## Veredicto

**Aprobado con correcciones, aplicadas.** Sin BLOCKER, HIGH ni MEDIUM. Los
cuatro criterios de S1 se cumplen y cada uno tiene test.

## Hallazgos

- **JD-A-001 · LOW · corregido.** `jobs cross` decía que el sumario «no trae
  ningún anuncio» en un día que no tiene sumario. Ahora dice «el BOE no tiene
  sumario del AAAA-MM-DD» (`TestJobCrossSaysTheLinkedDayHasNoSumario`).
- **JD-A-002 · LOW · documentado.** `internal/httpx` solo guarda en caché las
  respuestas 2xx, así que un día sin BOE se vuelve a pedir en cada consulta.
  Queda dicho en el comentario del cliente y en `docs/sources.md`; no se añade
  otra caché.
- **JD-A-003 · NIT · corregido.** Comentario de
  `TestAnnouncementsUnknownDayIsSourceChanged` y ajuste de línea de otro.
- **Hallazgo del gate, corregido:** `internal/source/boe` importaba `net/http`
  (lo prohíbe `internal/archtest`).

## Verificación

- En rojo antes del cambio: `TestAnnouncementsDayWithoutSumario`.
- En vivo (22-12-2026): `alicante boletin --since 2026-12-18 --json` sale con
  código 0 y el aviso «El BOE no tiene sumario del 2026-12-20».
