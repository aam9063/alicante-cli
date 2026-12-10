# Review report: CORE-01

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-10
- **Scope reviewed:** `dev..HEAD` en `al/core-01-output`: `internal/errs/` y `internal/output/` (paquetes nuevos, 11 goldens)

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| major | `internal/errs/errs.go` (`JSON`) | Un error de tipo `internal` con `Handoff` informado filtraba el handoff completo (URL, métodos, instrucciones) en el sobre de código 1, contra §6.3 («internal: solo se muestra el tipo»). Reproducido por el revisor con una URL marcada. `TestInternalShowsOnlyType` no lo habría detectado nunca: no asignaba handoff antes de renderizar. | **Corregido.** `JSON` descarta el handoff para `internal` y para cualquier tipo fuera de la tabla de §6.3. El test se reescribió para fallar sin la guarda (falla con el marcador de la URL presente en el sobre). |
| major | `internal/output/output.go` (`JSONL`) | `--jsonl` emitía los datos desnudos: sin `schema_version` y sin `meta`, así que `retrieved_at`, `age_seconds` y `stale` desaparecían. Choca con P-08 y con §6.1, y el ARRANQUE no define la forma de esa salida. | **Resuelto por decisión del propietario** (rama `al/core-01-jsonl`): `JSONL` emite ahora un sobre completo por línea — `{"schema_version":"1","data":[<un elemento>],"meta":{...}}` —, así que cada línea lleva `source`, `retrieved_at`, `age_seconds` y `stale` (P-08) y valida contra el sobre de §6.1. La repetición de `meta` se asume a sabiendas. Vacío → cero líneas. Cubierto por `TestJSONLEachLineIsCompleteEnvelope` (falla si una línea sale sin meta) y los goldens `ok_jsonl.jsonl` / `ok_jsonl_empty.jsonl`. Charter escrito en ARRANQUE §6.1. |
| minor | `internal/errs/errs.go` | Un tipo no catalogado caía en el código 1 pero pasaba su mensaje tal cual, mientras `internal` se redacta. | **Corregido.** La redacción depende de «tipo conocido», no de ser exactamente `internal`. Con test que falla antes. |
| minor | `internal/output/handoff.go` | El enum de `clave_status` y el de `level` solo se validaban en un helper que nadie llamaba: un literal con valor inventado se serializaba tal cual. | **Corregido.** `NewHandoff` valida y normaliza (nivel inválido → `high`, estado inválido → `unknown`), con test del caso inválido. |
| minor | `internal/output/output.go` (`Meta`) | Nada impedía que la frescura mintiera por combinación: `Stale: false` con `age_seconds` enorme salía validado, sin decir de quién es la responsabilidad. | **Corregido.** El campo documenta que la capa `app` fija `stale` a partir del TTL por fuente y que `WithAge` no lo toca. |
| nit | `internal/output/output.go` (`JSON`) | Compactaba in situ y mutaba el array subyacente del llamador. | **Corregido.** Compacta una copia; test que comprueba que el slice del llamador no cambia. |
| nit | `internal/errs/errs.go` | `CodeInterrupted = 130` no lo fijaba ningún test. | **Corregido.** Test de una línea y nota en el doc del paquete de que 130 no lleva sobre. |
| nit | `internal/errs/errs.go` (`JSON`) | `errs.JSON(w, nil)` entraba en pánico por desreferencia del puntero tipado nulo. | **Corregido.** Guarda temprana que escribe el sobre de error interno, con test. |

## Veredicto

Approve after one correction round — **cumplido**. El revisor aprobó el núcleo del contrato (18 tipos mapeados uno a uno a su código, tipo desconocido sin caer en éxito, frescura desde un `now` explícito sin reloj oculto, colecciones nulas como `[]`, handoff de ocho claves exactas, `Detail` nunca serializado) y condicionó la aprobación a los dos majors. El major de la fuga está corregido con test que falla sin la guarda, y los cinco minors y nits también, cada uno con su evidencia RED→GREEN. El major de `--jsonl` queda como decisión abierta del propietario, documentada, sin consumidores todavía y sin bloquear el merge.

### Not verified

- El reparto de flujos a nivel de proceso (stdout/stderr del binario real): `cmd/alicante` todavía no está cableado a estos paquetes.
- La validación del sobre contra `schemas/`: MODEL-01 los está escribiendo en otro worktree.
- El consumo real de `--jsonl` por un agente o por el MCP: no hay cliente todavía.
- La regla de arquitectura («solo `httpx` importa `net/http`», «`cli`/`mcp`/`tui` solo hablan con `app`») llega con QA-01, que aún no existe.
