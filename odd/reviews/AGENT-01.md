# AGENT-01 · Review

Rama `al/agent-01-skill` (base `add3c66`, `dev`). Tarea: `skills` sirve la
`SKILL.md` del producto, sus recetas y las evals de AGENTS.md §7.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), sobre el árbol completo y con el binario recompilado. Juez de
las evals: un segundo subagente de otro modelo (`jd-judge-b`), a ciegas.

## Veredicto

**Aprobado tras corregir.** La primera pasada devolvió «cambios necesarios» por
un hallazgo bloqueante en el texto de la skill (una promesa que el binario no
cumple) y por el informe ausente; las siete observaciones están resueltas o
anotadas como seguimiento, y la verificación final se repitió entera sobre el
árbol corregido (`scripts/check.sh`, exit 0).

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | bloqueante | `internal/agentdocs/SKILL.md` (regla del índice de normativa) | La skill decía que `regs sync` es «la única escritura local del programa». Es falso: `jobs show` guarda el historial de estados observados en la base local (`internal/app/jobs.go`, `AppendJobStatus`). Un agente habría creído que ninguna otra consulta deja huella. | **Corregido**: la regla nombra las dos escrituras y para qué sirve cada una. |
| JD-A-002 | no bloqueante | `SKILL.md`, cabecera | La `description` decía «…plazos y boletines…» donde ARRANQUE §6.5 fija «…plazos y movilidad…», y el ARRANQUE no se tocaba: los dos documentos del producto se contradecían. | **Corregido**: la cabecera vuelve al texto verbatim de §6.5 y el test de `internal/agentdocs` lo fija. |
| JD-A-003 | no bloqueante | `SKILL.md`, regla del código 7 | Mandaba «usa el enlace de la issue que el error trae», pero los `source_changed` de `regs`, `urban` y `regs_index` no traen enlace, y en `--json` el `Detail` que lo lleva no se serializa. | **Corregido**: «si el error trae un enlace de issue, pásalo; si no, ofrece la ficha del trámite y la sede oficial». |
| JD-A-004 | no bloqueante | `evals/alicante/results/2026-12-12/` | Ninguna ronda registraba el paso 5 del playbook (juez con otro modelo), así que las notas 10,0 no tenían control de sesgo. | **Corregido**: `juez.md` con las notas ciegas del juez de otro modelo, las discrepancias resueltas (p5b R10 10→9, por reintento único documentado en la traza) y los n/a corregidos. |
| JD-A-005 | seguimiento | resultados de las rondas | Las notas se apoyaban en `calls.log` y registros del doble en directorios temporales que no se conservaban: la puntuación no era auditable. | **Corregido**: `evidencia/<corrida>/calls.log` y `server.log` (20 corridas), `evidencia/respuestas-resumen.md` con el extracto decisivo de cada respuesta y `evidencia/indice-local-2026-12-12.txt` con el índice usado y el artículo que sostiene la nota de p7a. |
| JD-A-006 | seguimiento | resultados de la ronda 2 | Las corridas p5/p6 se puntuaban sin fichero de tarea, y R9 se puntuaba 10 con la fecha de la consulta como evidencia en vez de los campos `meta`. | **Corregido**: `tasks/06-cita-fuente-rota.md` y `tasks/07-edictos-semana.md`, y R9 y su criterio fijados en `rubric.md` sobre `meta.retrieved_at`/`age_seconds`/`stale`. |
| JD-A-007 | seguimiento | ronda 2 | La nota decía que el sujeto no podía distinguir la gestión sintética de una real, cuando el doble la rotula como tal en su nombre y descripción. | **Corregido**: la nota describe el arnés como es. |

### Observaciones que quedan como seguimiento (fuera de esta tarea)

- **`alicante bulletin dogv` responde código 7 en vivo** el 2026-12-12 («La API
  del DOGV ha cambiado de forma») con su issue prellenada. No se toca aquí: es
  una fuente, no la skill, y merece su propio `SPIKE`/task con captura y
  `docs/sources.md` al día.
- **El juez de las evals es un subagente**, no una persona: `gentle-ai-verify`
  tiene instrucción de sistema de verificación, así que las notas sirven para
  comparar rondas de la misma skill, no como medida absoluta. Está declarado en
  `evals/alicante/README.md` y en `juez.md`.
- **La tarea «música en la terraza»** sigue esperando a que el índice local
  tenga la Ordenanza de Convivencia (`normativa-33418`) o la de Contaminación
  Acústica (`normativa-72`): `regs sync` recorre 154 fichas en orden y en la
  sesión quedaron 15. La pregunta hermana (bonificación del IBI) cubre R8 con la
  misma rúbrica; la variante de terrazas se corre cuando el índice la tenga.

## Verificación

- `bash scripts/check.sh`: **exit 0**, `==> check: OK` (gofmt, build, vet,
  staticcheck, govulncheck, toda la suite, archtest, tui-smoke, lint_comments,
  scan_pii y su self-test, check_legal, check_feature_map, check_pdf_engine).
- `bin/alicante skills` → `cmp` contra `internal/agentdocs/SKILL.md`:
  **idénticos**. `bin/alicante skills > SKILL.md` produce el fichero.
- `bin/alicante skills --json` y `skills reglas` → exit 2 con el motivo.
- Golden `internal/cli/testdata/golden/skills.txt`: idéntico al SKILL.md.
- `search skills --json` encuentra la fila; `check_feature_map` en verde con la
  fila nueva del mapa.
- Evals: 18 corridas en cuatro rondas; cada punto de la rúbrica tiene al menos
  una corrida en 10, con su evidencia cruda en `evals/alicante/results/`.

## Riesgo

`Risk: item 3` — el cambio toca `internal/cli/commands.go` (la tabla `bodies`
la comparten todas las filas) y añade una fila al Feature Map que consume
`scripts/check_feature_map.sh`. El efecto sobre el resto de filas está cubierto
por `TestRouteMatchesRow`, `TestGoldenIndex` y `check_feature_map`; ninguna otra
fila cambia de comportamiento (la entrada nueva solo registra `skills`).
