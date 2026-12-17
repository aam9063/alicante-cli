# D-13 · Modelos del implementador y del revisor: distintos, decididos con la tasa de hallazgos aceptados

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El bucle RDD de `docs/ARRANQUE.md` §11 exige un review gate con subagente de
contexto limpio, solo lectura y otro modelo si es posible. Dos modelos iguales
comparten sesgos; la elección se tiene que medir, no suponer.

## Decisión

Distintos; decidir con la tasa de hallazgos aceptados (como D-04 de
trafico-cli).

## Consecuencias

- Los informes de review se guardan en `odd/reviews/<ID>.md`; los scripts de CI
  exigen la existencia del informe cuando el título del PR lleva ID de tarea
  (AGENTS.md §5.1) y una ronda de correcciones por review.
- La evaluación de skills y de agentes vive en `evals/alicante/`: el coordinador
  puntúa contra rúbrica y un juez con otro modelo revisa las notas para quitar
  el sesgo propio (AGENTS.md §7); los modelos que se usan son los que fija el
  dueño (D-13 del ARRANQUE), con la tasa de hallazgos aceptados como métrica de
  decisión.
- Ninguna decisión de modelo se firma aquí: se deja constancia en las tareas y
  reviews de `odd/`, y se revisa cuando la tasa cambia.
