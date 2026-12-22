# CITA-04 · review

`cita dias --from` con una fecha posterior al horizonte de la gestión sale con
código 2 y nombra el último día consultable. Un recorrido sin ningún día que
preguntar lleva la hora en que se leyó el listado de gestiones, también en
`cita proxima`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), una ronda y una tanda de correcciones.

## Veredicto

**Aprobado con correcciones, aplicadas.** Sin BLOCKER, HIGH ni MEDIUM. Los dos
criterios de S5 se cumplen y tienen test.

## Hallazgos

- **JD-A-001 · LOW · corregido.** «Hoy» se calculaba en la zona horaria del
  equipo. En una máquina en UTC, entre la medianoche de Madrid y la de UTC, el
  último día consultable salía un día corto. Ahora se cuentan los días de Madrid
  (`TestAppointmentDaysCountsTheDaysOfMadrid`).
- **JD-A-002 · NIT · corregido.** Con horizonte 0, un `--from` lejano también es
  error de uso, como dice la ayuda.
- **JD-A-003 · NIT · corregido.** Comentario que narraba el fallo antiguo.

## Verificación

- En rojo antes del cambio: el día siguiente al último, una fecha lejana, el
  horizonte 0 y el cambio de día en Madrid.
- En vivo (22-12-2026): `alicante cita dias R-A --from 2027-06-01` sale con código 2
  y nombra el 2027-01-06. Solo lee los listados; no reserva nada.
