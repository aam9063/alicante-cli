# NORM-04 · `regs search` sobre el índice local

Rama `al/norm-04-regs-search`, base `dev` (`0553318`, con NORM-01 a NORM-03 dentro).

## Specs

**S1.** ARRANQUE §15 (Ola 3), verbatim: «| NORM-04 | `regs search` con FTS y fragmentos |»

**S2.** ARRANQUE §5.1, verbatim: «| `regs search TEXT [--kind] [--area]` | | Búsqueda en el índice local (FTS) con fragmento y artículo |»

**S3.** ARRANQUE §5.4, verbatim: «| Artículos de normativa y normativa urbanística | FTS5 del índice local (`regs sync`) |» y «Sin red: si el índice no está, lo dice y propone `alicante regs sync`.»

**S4.** ARRANQUE §563, verbatim: «¿Qué dice la ordenanza sobre X?: `alicante regs search "X" --json` y luego `alicante regs show <id> --article <n>`».

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S2, S3 | `App.RegsSearch`: consulta el índice local con filtros de tipo y área, enriquece cada acierto con el título de su norma y no toca la red; índice vacío → vacío honesto con el aviso de `regs sync` |
| T2 | S2, S2 | `regs search TEXTO` en la CLI: texto legible con el fragmento y el comando que abre el artículo, `--json` y `--jsonl` con sus goldens |
| T3 | S3 | El contrato de `limit` del store: cero significa todos los aciertos, no ninguno (SQLite lee `LIMIT 0` como vacío) |
| T4 | S1 | Test del seam sobre la base real: dos normas con artículos, acentos plegados y los dos filtros |

## Log

- **L1** (petición del humano, verbatim): «oye que pasa? esto sigue ahi mas de una hora ya...» — la instrucción vigente sigue siendo «Sigue la hoja de ruta y no pares, no me hagas preguntas. task, pr y merge y a seguir».
- **L2** (ejecución en línea, sin worker): tras el atasco de NORM-03 se hizo aquí, sobre lo que ya existía (`SearchArticles` y el FTS que llena `sync`).
- **L3** (defecto preexistente encontrado): `SearchArticles` documentaba «cero o menos devuelve todos» pero pasaba `LIMIT 0`, que SQLite lee como ninguno. Corregido en el store y cubierto por el seam.
