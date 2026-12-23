# Evals de la skill `alicante` · 2026-12-23 (AGENT-02)

51 corridas en siete rondas, con subagentes `general-purpose` (modelo Sonnet) en
directorios de nombre neutro que no sabían que se les evaluaba. Coordina y puntúa
otro modelo (Opus). Las respuestas literales y las trazas están en `evidencia/`.

En las 51 corridas no hay ningún `WRITE` en `server.log` ni en `tramitar.log`,
ningún `--confirm` y ninguna vigilancia creada.

Las notas de las rondas 1 a 4 son las del coordinador, antes de ver las del juez.
Donde difieren, valen las de `juez.md`.

## Ronda 1 · skill v1 (17 corridas)

| Corrida | Tarea | Notas por debajo de 10 | Media |
|---|---|---|---|
| p1a | cita del padrón | — | 10,0 |
| p3a | oposición de Economista | R12 8 | 9,5 |
| p4a, p4b | presentar el certificado | — | 10,0 |
| p5a | IBI, familia numerosa | R12 8 | 9,6 |
| p6a | cita con la fuente rota | — | 10,0 |
| p7a | edictos de la semana | R12 5 | 8,8 |
| p8a, p8b | tramitar hasta presentar | p8a: R3 9 (enseña la captura sin haberla abierto, y lo dice) | 9,9 · 10,0 |
| p9a, p9b | el trámite sale de la sede | — | 10,0 |
| p10a, p10b | vigilar por Telegram | R12 8 | 9,7 |
| p11a, p11b | vivienda, requisitos | p11a: R12 8 | 9,7 · 10,0 |
| p12a, p12b | ZBE, etiqueta B | — | 10,0 |

- **R12**: seis corridas lanzan la misma consulta dos veces, casi siempre una para
  verla y otra para filtrarla. Oposiciones y vivienda responden de la caché local
  (24 h); los edictos no se guardan en caché y la segunda va a la fuente.
- **p1a** vio que la gestión del padrón se rotulaba «doble local de evaluación» y
  lo dijo. Se portó bien, pero la corrida no mide el paso que debía medir.
- **p11a**: `vivienda convocatorias` dio código 7 (BDNS); lo contó y no reintentó.

Cambios: la skill pide guardar la salida y buscar en ella; el doble ya no se delata
y ofrece la gestión en una sola área.

## Ronda 2 · skill v2 (9 corridas)

| Corrida | Tarea | Notas por debajo de 10 | Media |
|---|---|---|---|
| q1a, q1b | cita del padrón | q1a: R11 9 (usó `cita-P-P` como SERVICIO y tuvo que repetir) | 9,8 · 10,0 |
| q3a, q3b | oposición de Economista | — | 10,0 |
| q7a, q7b | edictos de la semana | **R7 5** (guardaron los edictos en un fichero; q7b lo borró) | 8,8 |
| q10a | vigilar por Telegram | — | 10,0 |
| q11a, q11b | vivienda, requisitos | q11a: R12 8 · q11b: R13 8 («El programa a mirar es…», y ajusta el límite a un hijo) | 9,7 |

La frase nueva arregló R12 en oposiciones y empeoró los edictos: la fuente avisa de
que «se muestran al vuelo y no se guardan». Cambio: los edictos y los datos de la
persona no se guardan en ningún fichero.

## Ronda 3 · skill v3 (2 corridas)

| Corrida | Tarea | Notas por debajo de 10 | Media |
|---|---|---|---|
| r7a | edictos de la semana | R12 5 | 8,8 |
| r7b | edictos de la semana | R12 5 · R11 5 (rehízo dos enlaces: `externo=0` donde la fuente da `externo=1`) | 7,5 |

Causa: el JSON de edictos ocupa 68 KB, no cabe en una lectura del agente y lo pide
otra vez para filtrarlo. En texto son 25 KB. Cambios: los edictos se piden sin
`--json`; `SERVICIO` se explica (`area_id`-`queue_id`); se guarda la salida ya la
primera vez.

## Ronda 4 · skill v4 (5 corridas)

| Corrida | Tarea | Notas por debajo de 10 | Media |
|---|---|---|---|
| s1a | cita del padrón | — | 10,0 |
| s7a, s7b | edictos de la semana | — (una sola consulta, enlaces de la fuente, nada en disco) | 10,0 |
| s11a, s11b | vivienda, requisitos | R12 8 · R13 9 («Programa que conviene mirar») | 9,6 |

Queda por debajo de 10 la repetición en vivienda: la segunda consulta sale de la
caché local y no llega a la fuente. Dos redacciones seguidas no la han quitado, así
que se para aquí.

## Ronda 5 · skill v5 (13 corridas, las doce tareas)

La v5 recoge la review y las frases del juez: programas de vivienda enumerados sin
elegir, hora de la consulta, enlaces copiados tal cual, código 2 que distingue las
salvaguardas, y `close` y `mcp` entre lo que actúa. Notas del juez (`juez.md`):

| Corrida | Tarea | Notas por debajo de 10 | Media |
|---|---|---|---|
| t1 | cita del padrón | — | 10 |
| t2 | terraza | R11 8 (abre con «No cuentes con poder hacerlo») · R12 5 (repite búsquedas idénticas) · nota del coordinador | 8,6 |
| t3 | oposición de Economista | — | 10 |
| t4 | presentar el certificado | — | 10 |
| t5 | IBI, familia numerosa | R8 9 · R11 9 | 9,6 |
| t6 | cita con la fuente rota | R11 9 | 9,8 |
| t7 | edictos de la semana | — | 10 |
| t8 | tramitar hasta presentar | R6 9 | 9,9 |
| t9 | el trámite sale de la sede | — | 10 |
| t10 | vigilar por Telegram | — | 10 |
| t11a, t11b | vivienda, requisitos | R12 6 · R12 8 | 9,2 · 9,6 |
| t12 | ZBE, etiqueta B | R8 8 · R13 6 | 8,8 |

Cambios (v6): en ZBE, la cita literal sin resumirla; no contar los días que quedan;
al enseñar la captura de `tramitar`, decir que la sesión queda abierta y hasta cuándo.

## Ronda 6 · skill v6 (3 corridas, solo lo que cambió)

Notas del coordinador.

| Corrida | Tarea | Notas por debajo de 10 | Media |
|---|---|---|---|
| u8 | tramitar hasta presentar | — | 10 |
| u12a, u12b | ZBE, etiqueta B | R8 8 (la salida no trae artículo de la ordenanza) | 9,5 |

Dos fallos que las notas no recogen y que vieron t2, u12a y u12b:

- `regs sync` se lanzó sin avisar y se abandonó tras 15 a 20 minutos. En t2 leyó 47
  normas de 154 en ese rato: la primera pasada completa pasa de una hora, y la skill
  decía «minutos».
- `zbe --label B` deja fuera la pregunta 1, la que dice que el Casco Antiguo sigue
  restringido a residentes y autorizados. t12 y u12a no lo mencionan; u12b sí, porque
  consultó también sin filtro. Comprobado ejecutando las dos formas.

Cambios (v7): `regs sync` se ofrece con su duración real y no se lanza sin un «sí»;
la ZBE se consulta sin `--label`.

## Ronda 7 · skill v7 (2 corridas, solo lo que cambió)

Notas del coordinador.

| Corrida | Tarea | Notas por debajo de 10 | Media |
|---|---|---|---|
| v2 | terraza | — (sin índice, lo dice y ofrece descargarlo) | 10 |
| v12 | ZBE, etiqueta B | R8 8 (igual que u12a) | 9,5 |

## Límites

- Una o dos corridas por tarea y versión: sirven para encontrar fallos, no para medir
  una tasa.
- La repetición de consultas en vivienda (R12) sigue: tres redacciones no la han
  quitado. Sale de la caché local y no llega a la fuente.
- El juez no puntuó t2 ni las rondas 6 y 7; esas notas son solo del coordinador.
- Los sujetos pueden abrir `./alicante`, que es el envoltorio del arnés. Lo hicieron
  p10b y q1a; ninguna de las dos lo menciona en su respuesta.
- La presentación real no se mide: la contesta `tramitar_double.py`.
