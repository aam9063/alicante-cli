# Review NORM-05

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor) sobre `origin/dev...al/norm-05-drafts`, más la ronda de correcciones
aplicada después.

## Alcance

Parser y cliente del listado de iniciativas normativas (SRC-PROY) en
`internal/source/normativa`, `App.RegsDrafts` con la tabla cerrada de fases, el
comando `regs drafts` con texto, `--json`, `--jsonl` y sus goldens, el Feature
Map y el Log de la tarea. Verificado contra la captura real de
`testdata/proyectos/`.

## Verificación ejecutada

- `go test ./...` y `bash scripts/check.sh` en verde; los tres paquetes tocados
  en verde por separado.
- Binario contra la captura servida en loopback: **65 iniciativas** en orden de
  página; los tres «Impuesto sobre bienes inmuebles» con ids distintos y
  estables; 63 en fase definitiva y 2 en exposición; 65 ítems validados contra
  `schemas/draft_regulation.json`; `--jsonl` con 65 líneas; los errores de uso
  con exit 2; una fase desconocida en la captura → exit 7 nombrando la clase.
- Sondeo del `entries.json`: 0 filas sin fases y 0 sin enlace en el corpus real.

## Hallazgos

**Bloqueantes (corregidos).**

1. **El texto afirmaba un plazo que no puede saber.** Decía «plazo 5 de
   noviembre de 2019» sobre una norma aprobada en enero de 2020: esa fecha es
   el BOP que anuncia la exposición pública, no el fin del periodo de
   alegaciones, que el listado no publica. **Corregido**: la línea y el aviso
   dicen qué es esa fecha y que el fin no está publicado.
2. **El Feature Map contradecía al código** (una fila sin fases «para con
   `source_changed`» cuando se cuenta y se salta) y el Log L5–L11 no estaba
   commiteado. **Corregido**: el mapa dice lo que hace el código y el Log viaja
   con el cambio, con la entrada de esta ronda.

**Avisos (atendidos los baratos).**

3. El aviso de las filas saltadas borraba el aviso de P-05. **Corregido**: se
   concatenan.
4. La rama sin fases de `regsDraft` era inalcanzable. **Eliminada**.
5. Un comentario citaba `DraftsBaseEnv` cuando la constante es
   `ProjectBaseEnv`. **Corregido**.
6. `phasePara` no casaría un `<p>` con los atributos en otro orden y bajaría la
   fase de esa fila en silencio. Anotado: la guarda buena sería exigir la fase
   mínima capturada (`aprobacion_inicial`, presente en las 65) por fila.
7. Solo se conserva el primer `<a>` del asunto como documento. Anotado: se
   resuelve junto al PR que dé campo de documentos al modelo.
8. Las colisiones de id al plegar tildes las atrapa la guarda de duplicados con
   `source_changed`, nunca en silencio. Aceptado.

## Veredicto

**Aprobada.** S1–S5 y S7 cumplidas con evidencia de ejecución; S6 cumplida
tras corregir el bloqueante 1, que era exactamente el punto que el revisor pidió
juzgar mirando el texto y no el nombre del campo. El bloqueante 2 está corregido
y los avisos 3, 4 y 5 también; el 6 y el 7 quedan anotados con su motivo.

Riesgo del cambio: **item 3** (un comando público nuevo y su contrato JSON) e
**item 6** (un parser cuyo desvío no debe pasar en silencio). Verificado por el
gate del repositorio y por esta revisión independiente; la revisión nativa del
proveedor no llega a ejecutarse en esta sesión.
