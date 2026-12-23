# AGENT-02 · La SKILL.md al día con lo que el binario hace, y sus evals

Rama: `al/AGENT-02-skill` desde `dev` · Entrega: un PR contra `dev` · Tests: `bash scripts/check.sh` y evals de `evals/alicante/`

## Specs

- **S1.** La skill deja de decir que el servidor MCP es «de solo lectura» y que todo lo que no sea reservar o anular una cita es lectura: nombra lo que actúa (`cita`, `tramitar`, `vigilar`, `doctor --clean`).
- **S2.** Reglas de ARRANQUE §6.5 para tramitar, vivienda, deportes y ZBE, solo con lo que el binario hace hoy (AGENT-01 S7: «No metas en la skill nada que el binario no haga.»).
- **S3.** Recetas de tramitar, vivienda, deportes, ciudad y vida diaria y vigilancias, comprobadas ejecutando el binario.
- **S4.** AGENTS.md §7: evals con subagentes en directorios neutros, nota de 0 a 10 por punto, juez con otro modelo y hill-climb. Ninguna corrida escribe contra un servidor real ni en la configuración del dueño.
- **S5.** AGENT-01 S10, sigue vigente: el dueño lee la SKILL.md y da su OK antes del merge.

## Tasks

- [x] T1 (S1, S2, S3) SKILL.md, golden y test de la cabecera. Inline.
- [x] T2 (S4) Aislamiento del arnés, doble local de `tramitar`, tareas 4 y 8-12, R12 y R13. Inline.
- [x] T3 (S4) Corridas, notas, juez y correcciones. Subagentes, pedidos por el dueño.
- [ ] T4 (S5) Review, gate, PR y OK del dueño.

## Log

- **L1** (petición del dueño, verbatim, 2026-12-23): «sí, actualiza la skill y lanza la evaluación». Responde a «¿Actualizo la skill en un PR aparte y lanzo su evaluación con subagentes?».
- **L2** La `description` de la cabecera deja de ser el texto verbatim de ARRANQUE §6.5 (AGENT-01 JD-A-002): sin vivienda, deportes ni vida diaria, un agente no carga la skill para esas preguntas. Queda a la vista del dueño en S5.
- **L3** Recetas nuevas ejecutadas en vivo con la v0.2.1: todas código 0 salvo `natacion --age 5` y `cursos --age 5`, que dan código 7. Es la fuente o su parser, no la skill; va en su propia tarea.
- **L4** Siete rondas, 51 corridas, siete versiones de la skill. Cero escrituras, cero `--confirm`, ninguna vigilancia creada. El juez (otro modelo) puntuó las rondas 1 a 5: media 9,7 en la ronda 5. Notas en `evals/alicante/results/2026-12-23/`.
- **L5** Review adversarial: 11 hallazgos, 10 corregidos y uno que no se reproduce. El importante era del arnés: con una opción delante, `tramitar start` habría llegado al binario real.
- **L6** Encontrado en las últimas corridas y corregido en la skill: `regs sync` pasa de una hora la primera vez, y `zbe --label` esconde la excepción del Casco Antiguo.
- **L7** Fuera de esta tarea, para el dueño: `cursos` y `natacion` con código 7 (PDF de precios con 404), `vivienda convocatorias` con un código 7 pasajero, `--help` sin opciones en varios comandos y el filtro de `zbe`.
