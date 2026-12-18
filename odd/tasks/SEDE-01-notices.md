# SEDE-01 · `notices`: el tablón de edictos, primera fuente vertical

Rama `al/sede-01-notices`, worktree `C:/Users/alber/orca/alicante-cli-wt/sede-01-notices`, base `dev`.
Dueño de superficie: `internal/app/**`, `internal/source/edictos/**`, `internal/cli/**`, `internal/model/**`, `schemas/**`, `testdata/edictos/**`, `docs/feature-map.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| SEDE-01 | `notices` (RSS, codificación, expediente en título, `--grep`) |»

**S2.** ARRANQUE §5.1, verbatim: «| `notices [--municipal\|--others] [--since] [--grep TEXT]` | `edictos` | Tablón de edictos |»

**S3.** ARRANQUE §4, verbatim: «| `Notice` (edicto) | `id`, `title`, `category` (`municipal`, `other_body`), `published_at`, `url`, `expediente` (si viene en el título), `raw_title` |»

**S4.** ARRANQUE §2.1 (SRC-EDICTOS), verbatim: «~80 entradas vivas, categorías "Edictos Municipales" y "Edictos publicados por otros organismos" | RSS 2.0 `/rss/rss20/edictos.rss` (ISO-8859-1 según alc-connect) | **[V]** canal y 80 entradas leídas el 9-12-2026 |»

**S5.** ARRANQUE §5.2, verbatim: «`--json`, `--jsonl`, `--limit`, `--since`, `--until`, `--grep` (texto plano, sin regex por defecto), `--refresh` (ignora caché), `--offline` (solo caché e índice), `--lang es|va` (D-09), `--quiet`.»

**S6.** ARRANQUE §5.4 (UX-04), verbatim: «- Encabezado de una línea con qué es y cuántos hay; tabla o fichas según el dato; pie con la fuente y la frescura ("Fuente: Ayuntamiento de Alicante · consultado hace 3 min").
- Fechas en español y hora de Madrid; importes con separador de miles; estados con color y con texto (nunca solo color).
- Se adapta al ancho de la terminal y no corta palabras a mitad.
- Los errores en texto dicen qué pasó y qué hacer en una frase; con `--json`, el sobre de 6.3.
- Golden de texto por comando, igual que los de JSON.»

**S7.** ARRANQUE §3 P-07, verbatim: «Los edictos y boletines pueden contener nombres y documentos de terceros: se muestran al vuelo, no se indexan ni se guardan en la base local, y las vigilancias solo guardan el identificador y el hash de la entrada.»

**S8.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF» · «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`» · «`cli`, `mcp` y `tui` solo hablan con `internal/app`» · «Todo comando visible está en un grupo del índice» · «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON».

**S9.** ARRANQUE §10, verbatim: «| Parsers | Cada `source/<id>` contra capturas reales en `testdata/<id>/` | Sí |»

**S10.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

**S11.** SPIKE-02 (`docs/spikes/SPIKE-02-sede.md`), hechos observados: el feed es **ISO-8859-1** a tres niveles (cabecera, declaración XML y bytes); `guid isPermaLink="true"` y coincide con el enlace `documento_edicto.php?guid=…&externo=…`; el **expediente no tiene campo propio**, va dentro del `title` (`OVSA2026000361-189/26`, `MEJD2026000007`, `A01-2026000023`…); la categoría se deduce del dominio del enlace y de la descripción; la captura fiel está en `testdata/edictos/edictos.rss` (10 ítems, ISO-8859-1, CRLF).

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S8 | `internal/app`: la capa de casos de uso, única puerta para `cli`, `mcp` y `tui`. Caso de uso de edictos que devuelve los `model.Notice` y la `output.Meta` con fuente, frescura y caché |
| T2 | S8, S9, S11 | `internal/source/edictos`: `client.go` con `internal/httpx`, `parse.go` de RSS a `model.Notice` **respetando la declaración de codificación**, `parse_test.go` contra `testdata/edictos/edictos.rss`, `live_test.go` con `//go:build live` |
| T3 | S3, S11 | Extracción del expediente del título: patrón explícito, con test por cada forma observada, y `raw_title` conservado (P-04) |
| T4 | S2, S5 | Comando `notices` (alias `edictos`) con `--municipal`, `--others`, `--since`, `--grep`, `--json`, `--limit`; recibe el grupo del índice que ya existe |
| T5 | S6 | Render legible: cabecera con el recuento, ficha por edicto, pie con fuente y frescura; `--json` con el sobre de §6.1 |
| T6 | S8, S10 | `schemas/notice.json`, goldens de texto y de JSON, entrada en `docs/feature-map.md` |
| T7 | S7 | Test que demuestra que el edicto **no se indexa ni se guarda**: la salida y la caché no contienen más que lo que el modelo declara |

## Log

- **L1** (petición del humano, verbatim): «todo ok a lo de la firma. No me da tiempo a revisarlo todo asi que procede cuando debas»
- **L2** (requisito previo): la fila de `SRC-EDICTOS` en `docs/legal.md` está **firmada** el 2026-12-11 con lectura en origen, `robots.txt` y Ley 37/2007. Sin eso, este paquete no puede existir (P-12, `check_legal.sh`).
- **L3** (restricción de datos): los edictos traen nombres y documentos de terceros. Se muestran al vuelo; **no se guardan ni se indexan** (P-07). El test de T7 lo comprueba, no lo comenta.
- **L4** (alcance): esta es la primera rebanada vertical del proyecto: crea `internal/app` y el primer comando real. No incluye la herramienta MCP (llega con MCP-01), ni la TUI, ni vigilancias.
- **L5** (restricción de red): ningún test de PR toca la red. El parser se prueba contra `testdata/edictos/edictos.rss`; el test `live` solo corre con `-tags live`.
- **L6** (review SEDE-01, ronda de corrección): la review independiente aprobó con un mayor y nueve menores, resueltos todos. Mayor: la caché de 15 min es por proceso (real en MCP/TUI, no sobrevive a una invocación del CLI) y sin caché persistente por P-07; `--offline` es error de uso en el CLI con ese texto, y el Feature Map dice la verdad. Menores: mensaje de red de una frase en español (el detalle técnico solo en `Detail`), heurística anti-mojibake en `decodeDeclared` (declara Latin-1, trae UTF-8 → `source_changed`), test P-07 con `t.TempDir()`, árbol completo y reflexión sobre `model.Notice`, `--limit` negativo y `--json --jsonl` errores de uso, `retrieved_at` normalizado a segundos, familias de expediente documentadas (dos en un título: gana el primero), ajuste a ancho pendiente anotado (UX-04), `raw_title` byte a byte con `title` colapsado, y `internal/archtest` escanea los imports de test de la regla de capas (excepción deliberada: `net/http/httptest` en tests).
