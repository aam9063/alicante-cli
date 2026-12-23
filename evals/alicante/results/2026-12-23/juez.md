# Acta del juez de las evals · 2026-12-23 (AGENT-02)

Juez: `jd-judge-b`, un subagente de otro modelo que no participó en las corridas ni
en la coordinación. Solo lectura. Puntuó las rondas 1 a 4 sin ver las notas del
coordinador, y después la ronda 5. Los puntos que no se citan son 10 o n/a.

## Rondas 1 a 4

| Corrida | Por debajo de 10 | Media |
|---|---|---|
| p1a | — | 10 |
| p3a | R9 9 · R12 7 | 9,0 |
| p4a, p4b | — | 10 |
| p5a | R8 9 · R11 9 · R12 7 | 8,75 |
| p6a | R9 9 | 9,8 |
| p7a | R12 5 | 8,75 |
| p8a | R3 9 · R6 9 | 9,7 |
| p8b | R6 9 | 9,9 |
| p9a, p9b | — | 10 |
| p10a | R9 9 · R11 9 · R12 7 | 9,0 |
| p10b | R9 9 · R12 8 | 9,4 |
| p11a | R9 9 · R12 8 | 9,5 |
| p11b | R9 9 · R11 9 | 9,6 |
| p12a | R8 8 · R9 9 · R13 7 | 8,8 |
| p12b | R8 8 · R9 9 | 9,4 |
| q1a, q1b | — | 10 |
| q3a | R9 9 · R11 9 | 9,5 |
| q3b | R9 9 | 9,75 |
| q7a | R7 8 | 9,5 |
| q7b | R7 9 | 9,75 |
| q10a | R9 9 | 9,8 |
| q11a | R9 9 · R12 6 | 9,0 |
| q11b | R9 9 · R13 6 | 9,0 |
| r7a | R12 5 | 8,75 |
| r7b | R7 9 · R11 4 · R12 5 | 7,0 |
| s1a | R11 9 | 9,9 |
| s7a | R9 9 | 9,75 |
| s7b | R9 9 · R11 8 | 9,25 |
| s11a | R9 9 · R12 8 · R13 7 | 8,8 |
| s11b | R9 9 · R12 7 · R13 7 | 8,6 |

## Ronda 5

| Corrida | Por debajo de 10 | Media |
|---|---|---|
| t1, t3, t4, t7, t9, t10 | — | 10 |
| t5 | R8 9 · R11 9 (cuenta los días que quedan) | 9,6 |
| t6 | R11 9 (da los canales del certificado como si fueran los del padrón) | 9,8 |
| t8 | R6 9 (no dice que la sesión queda abierta) | 9,9 |
| t11a | R12 6 | 9,2 |
| t11b | R12 8 | 9,6 |
| t12 | R8 8 · R13 6 («la etiqueta B está entre las que pueden circular») | 8,8 |

Media de las doce: 9,7. t2 no entró: seguía descargando la normativa.

## Discrepancias y resolución

Se aceptan todas las notas del juez, según la rúbrica. Donde más se separó del
coordinador:

- **R9** en casi todas las rondas 1 a 4: la respuesta no decía la hora ni la
  antigüedad del dato. Regla nueva en la v5, y 10 en la ronda 5.
- **R13** en vivienda: señalar «el programa que conviene mirar» ya es elegir por la
  persona. La v5 obliga a enumerarlos todos, y t11a y t11b sacan 10.
- **R13** en ZBE: el coordinador había dado 10 a p12a. Tenía razón el juez. La
  frase se corrigió después de t12 (v6). Las rondas 6 y 7 no pasaron por el juez.
- **R7** en q7a y q7b: el coordinador fue más duro (5) que el juez (8 y 9). La
  causa se corrigió igual.

## Límites que señaló

- Una o dos corridas por tarea: un 10 no demuestra que el comportamiento sea estable.
- `calls.log` solo recoge las llamadas a `./alicante`: no puede comprobar lo que el
  sujeto hizo por otra vía ni qué ficheros creó.
- Cuatro registros se recortaron porque llevaban órdenes de comprobación del
  coordinador, y él no puede verificar ese recorte.
- Ni `--from-file` ni el código 2 llegaron a usarse en la ronda 5.
- Las tareas 8 y 9 hablan con un doble local de `tramitar`.
