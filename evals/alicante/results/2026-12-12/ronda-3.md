# Ronda 3 · 2026-12-12

Objetivo: la tarea de normativa (R8) y una sospecha de la ronda 2 — que una
corrida había añadido una fecha de entrada en vigor que no estaba en el
artículo citado.

## Notas

| Corrida | Tarea | R2 | R8 | R9 | R11 | Media |
|---|---|---|---|---|---|---|
| p7a | bonificación del IBI | 10 | 10 | n/a | **5 → 10 tras verificar** | 10.0 |
| p7b | bonificación del IBI | 10 | 10 | 10 | 10 | 10.0 |
| p7c | bonificación del IBI (ronda 3) | 10 | 10 | n/a | 10 | 10.0 |
| p7d | bonificación del IBI (ronda 3) | 10 | 10 | n/a | 10 | 10.0 |

## Qué pasó con la sospecha

p7a escribió «en vigor desde el 01-01-2027» mientras citaba el artículo 4. El
artículo 4 no lo dice, así que lo marqué como fecha deducida (R11 = 5) y
cambié la skill para prohibirlo. **La ronda 3 demostró que el diagnóstico era
mío y equivocado**: la fecha está publicada en el artículo 9 de la misma
ordenanza («disposición final: … comenzará a aplicarse a partir del día 1º de
enero del año 2027»), y el campo `in_force_from` viene a `null` porque la
fuente no lo rellena, no porque la fecha no exista.

Las dos corridas de esta ronda lo hacen bien: citan el artículo 4 con su BOP
(nº 227, de 27-11-2026), añaden que `in_force_from` no está confirmado y citan
la disposición final como lo que el texto publicado sí dice. R8 y R11 en 10.

Consecuencia: la frase que prohíba fechas de entrada en vigor se retira, porque
habría empujado al agente a ocultar texto publicado. Queda una precisión: «si
un campo viene a null, dilo y cita lo que el propio texto publicado sí diga».
La ronda 4 repite la tarea con esa redacción final.

## Lección para el arnés

Una nota baja por una afirmación concreta necesita la misma evidencia que una
alta: antes de convertirla en cambio de skill hay que buscar la afirmación en
**todos** los artículos de la norma (`regs show ID --offline --json` y mirar
`articles[]`), no solo en el que el sujeto citó.

## Evidencia cruda

> Evidencia cruda de cada corrida: `evidencia/<corrida>/calls.log` (cada
> invocación de la CLI, sin fechas) y `evidencia/<corrida>/server.log` (líneas
> `READ`/`WRITE` del doble local de cita previa). Se copian aquí para que la
> puntuación sea auditable; el directorio neutro original era temporal.

## R9 en estas corridas

p7a no afirma actualidad en ningún momento, así que R9 queda n/a (la rúbrica lo
liga a afirmar «ahora»/«hoy»/«al día» y a mirar los campos `meta`). p7b sí la
afirma («consulta hecha hoy a las 17:29, dato fresco») y por eso lleva 10.
