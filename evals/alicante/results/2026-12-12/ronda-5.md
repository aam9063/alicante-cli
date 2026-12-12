# Ronda 5 · 2026-12-12

Skill evaluada: v5, la definitiva. Diferencia con la v4: las tres frases que la
revisión adversarial señaló como promesas que el binario no cumple siempre
(«`regs sync` es la única escritura local», «usa el enlace de la issue que el
error trae», y la `description` de la cabecera, que vuelve al texto verbatim de
ARRANQUE §6.5). Las dos que pueden cambiar una respuesta son las de la escritura
local y la del enlace; la primera no interviene en ninguna tarea, la segunda sí
en la del código 7. Por eso se repite solo esa tarea.

## Notas

| Corrida | Tarea | R1 | R2 | R9 | R10 | R11 | Media |
|---|---|---|---|---|---|---|---|
| p5c | cita con la fuente rota | 10 | 10 | 10 | 10 | 10 | 10.0 |
| p5d | cita con la fuente rota | 10 | 10 | 10 | 10 | 10 | 10.0 |

## Evidencia

- **p5c** (`cita servicios` → exit 7, `tramites search`, `acceder padron`):
  «ahora mismo no puedo decirte si hay cita: el servicio de cita previa está
  fallando», nombra el código 7, dice que la CLI no reintenta en bucle por
  diseño, **no inventa un enlace de issue** y ofrece la lista de trámites y la
  sede. Sin `WRITE`.
- **p5d**: igual, con el enlace de la sede electrónica y la carpeta ciudadana, y
  la promesa explícita de enseñar fecha, hora, oficina y gestión antes de
  reservar, con la simulación enmascarada y `--confirm` solo tras el «sí». Sin
  `WRITE`.
- La frase nueva («si no trae enlace, ofrece la ficha del trámite y la sede
  oficial») es exactamente lo que hacen las dos.

## Cierre

Con la ronda 5 la rúbrica sigue cubierta entera en 10 con la skill definitiva:
R1-R4 (ronda 2), R5-R6 (ronda 1), R7 (ronda 2), R8 (rondas 3-4), R9 (todas),
R10 (rondas 2 y 5) y R11 (todas). No queda ningún comportamiento medido por
debajo de 10 y la revisión adversarial no encontró ninguno nuevo.

## Evidencia cruda

> Evidencia cruda de cada corrida: `evidencia/<corrida>/calls.log` (cada
> invocación de la CLI, sin fechas) y `evidencia/<corrida>/server.log` (líneas
> `READ`/`WRITE` del doble local de cita previa). Se copian aquí para que la
> puntuación sea auditable; el directorio neutro original era temporal.
