# Review NORM-04

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor) sobre `origin/dev...al/norm-04-regs-search`, más la ronda de
correcciones aplicada después.

## Alcance

`store.SearchArticlesIn` (filtros por tipo y área de la norma, y el arreglo del
contrato de `limit`), `App.RegsSearch` (consulta el índice local y enriquece
cada acierto con su norma), el subcomando oculto `regs search` con sus renders
de texto, JSON y JSONL, el test del seam sobre SQLite real y el Feature Map.
Specs S1–S4 de `odd/tasks/NORM-04-regs-search.md`.

## Verificación ejecutada

- `go test ./...` verde; `bash scripts/check.sh` → `check: OK`.
- Binario con `XDG_*` de scratch e índice vacío: `search` sin texto → exit 2;
  `search "terrazas"` → exit 0 con el aviso de `regs sync` en texto y en
  `--json`; `--json --jsonl` → exit 2; `--limit -3` → exit 2.
- Binario contra índice poblado: «limites» encuentra «límites» (pliegue);
  `--kind` y `--area` filtran; el fragmento es el texto almacenado, no
  inventado; el render abre con el comando exacto de §563.
- SQL: parámetros vinculados, sin inyección por filtros; `EXPLAIN QUERY PLAN`
  confirma que el `MATCH` sigue usando el índice FTS.
- Contrato de `limit` comprobado por ejecución: cero y negativo devuelven todos.

## Hallazgos

**Bloqueos (corregidos).**

1. **Filtros fuera de catálogo respondían exit 0 culpando al índice.** `--kind
   noexiste` sobre un índice lleno devolvía «0 artículos» con el aviso de
   `regs sync`, que es falso. **Corregido**: ambos filtros se validan contra el
   catálogo cerrado y son error de uso, igual que en el listado;
   `TestRegsSearchRefusesFiltersOutsideTheCatalogue`.
2. **Flags heredados ignorados en silencio.** `--grep`, `--since`, `--until` y
   `--year` no los leía nadie y la respuesta parecía filtrada. **Corregido**:
   se rechazan con un mensaje que dice qué no pueden hacer;
   `TestRegsSearchRefusesFlagsItCannotApply`.
3. **El render `--jsonl` no tenía test ni golden.** **Corregido**:
   `TestGoldenRegsSearchJSONL` y `regs-search.jsonl`, un sobre por línea.

**Advisories.**

4. La ayuda de la fila seguía diciendo que la búsqueda «llega con NORM-04».
   **Corregido**: nombra `regs search` y qué hace.
5. El aviso de índice vacío y el de «sin aciertos» son el mismo texto: la
   frase es condicional y honesta, pero no distingue los dos casos. Anotado
   como mejora; distinguirlos exige consultar si el índice tiene normas.
6. El JSON de cada acierto no tiene esquema propio en `schemas/`. Anotado: el
   patrón del repo es un esquema por vista de comando (`holiday-check.json`), y
   añadirlo es un PR de esquema aparte (AGENTS §6).
7. La rama que descarta un acierto cuya norma ya no está no tiene test; el
   índice se escribe en una transacción, así que es una defensa, no un camino
   vivo.

## Veredicto

**Aprobada.** S1, S3 y S4 cumplidas con evidencia; S2 cumplida tras corregir
los bloqueos 1 y 2 (filtros y flags), y T2 completa con el golden de JSONL. Los
avisos quedan anotados con motivo.

Riesgo del cambio: **item 3** (un comando público nuevo con su contrato JSON) e
**item 6** (el contrato de `limit` del store, que era incorrecto y ahora está
fijado). Verificado por el gate del repositorio y por esta revisión
independiente; la revisión nativa del proveedor no llega a ejecutarse en esta
sesión.
