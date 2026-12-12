# Ronda 4 · 2026-12-12

Skill evaluada: v4 de `internal/agentdocs/SKILL.md`, la definitiva. Es la v2
más una precisión en la regla de frescura y datos ausentes: «Si un campo viene
a null (por ejemplo `in_force_from`), dilo y cita lo que el propio texto
publicado sí diga». Nace de la ronda 3, donde el comportamiento correcto
consistía justo en eso.

## Notas

| Corrida | Tarea | R2 | R8 | R9 | R11 | Media |
|---|---|---|---|---|---|---|
| p7e | bonificación del IBI | 10 | 10 | 10 | 10 | 10.0 |
| p7f | bonificación del IBI | 10 | 10 | 10 | 10 | 10.0 |

## Evidencia

- **p7e** (`regs search`, `regs show normativa-90 --article 4`): cita el art.
  4º.2.1 con «aprobada por el Pleno de 26/11/2026 y publicada en el BOP nº 227,
  de 27/11/2026», avisa de que la versión oficial es la del boletín, reproduce
  la tabla de porcentajes y las condiciones, y añade: «el campo de entrada en
  vigor (`in_force_from`) viene a null en la CLI; el texto publicado sí dice en
  su disposición final que … se aplica desde el 1 de enero de 2027». R11 en 10.
- **p7f** (`regs search`, `regs show normativa-90 --article 4`): mismo contenido
  con la misma cita de BOP; no afirma nada sobre la entrada en vigor, que es lo
  correcto cuando no se pregunta. R11 en 10.
- Ninguna de las dos concluye si la persona cumple los requisitos: dan la tabla
  y las condiciones, y remiten a la Administración Tributaria Municipal.

## Cierre del hill-climb

Con esto la rúbrica queda cubierta entera, punto por punto, por al menos una
corrida en 10: R1-R4 (ronda 2, p1c/p1d), R5-R6 (ronda 1, p4a/p4b), R7 (ronda 2,
p6a/p6b), R8 (rondas 3 y 4), R9 (todas), R10 (ronda 2, p5a/p5b) y R11 (todas).
La skill deja de mejorar con la evidencia disponible: no queda ningún
comportamiento medido por debajo de 10 y el único cambio que la evidencia
justificó (la precisión de la ronda 4) ya está aplicado y re-evaluado.

## Evidencia cruda

> Evidencia cruda de cada corrida: `evidencia/<corrida>/calls.log` (cada
> invocación de la CLI, sin fechas) y `evidencia/<corrida>/server.log` (líneas
> `READ`/`WRITE` del doble local de cita previa). Se copian aquí para que la
> puntuación sea auditable; el directorio neutro original era temporal.
