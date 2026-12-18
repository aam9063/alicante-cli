# SEDE-02 · `holidays`: días inhábiles y `holidays check`

Rama `al/ola2-sede-02`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-sede-02`, base `dev`.
Dueño de superficie: `internal/source/sede/**`, `internal/app/**`, `internal/cli/**`, `internal/model/**`, `schemas/**`, `testdata/sede/**`, `docs/feature-map.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| SEDE-02 | `holidays` y `holidays check` |»

**S2.** ARRANQUE §5.1, verbatim: «| `holidays [--year]` / `holidays check DATE` | `inhabiles` | Días inhábiles en Alicante |»

**S3.** ARRANQUE §4, verbatim: «| `Holiday` | `date`, `scope` (`nacional`, `autonomico`, `local`), `name`, `source` |»

**S4.** ARRANQUE §3 P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`.»

**S5.** ARRANQUE §3 P-08, verbatim: «**Frescura visible.** `meta.retrieved_at`, `meta.published_at`, `meta.age_seconds`, `meta.stale`. Un agente nunca da como "ahora" un dato viejo sin decirlo.»

**S6.** AGENTS.md §5.1: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`» · «Solo `internal/httpx` importa `net/http`» · «`cli`, `mcp` y `tui` solo hablan con `internal/app`» · «Todo comando visible está en un grupo del índice» · «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON».

**S7.** SPIKE-02 (`docs/spikes/SPIKE-02-sede.md`), hechos observados: los inhábiles están en `sedeelectronica.alicante.es/inhabiles.php` como lista en prosa (`<li><strong>1 de enero de 2026</strong>: …`), **con un solo año publicado** (2026) y 14 entradas en la captura `testdata/sede/inhabiles.html`; `robots.txt` del subdominio responde 404.

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S1, S2, S6, S7 | `internal/source/sede`: cliente sobre `httpx` con lista de hosts permitidos, y parser de la lista en prosa a `model.Holiday` |
| T2 | S3, S4, S7 | Fecha y nombre salen del texto; **`scope` solo si la página lo dice**: si no lo dice, `null` (no se adivina si un día es nacional, autonómico o local) |
| T3 | S2 | `holidays [--year]` (alias `inhabiles`) y `holidays check DATE` |
| T4 | S4, S5 | **La trampa honesta**: el calendario cubre solo ciertos años. `holidays check` de una fecha fuera de los años publicados **no dice «hábil»**: dice que no tiene el calendario de ese año y hasta qué año llega. Con test |
| T5 | S6 | `schemas/holiday.json` (ya existe; ajústalo si el modelo cambia), goldens de texto y JSON, entrada en `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «dan fallo las 2»
- **L2** (requisito previo): la fila de `SRC-SEDE` está firmada en `docs/legal.md`.
- **L3** (la trampa a no cruzar): un año sin calendario publicado **no es un año sin festivos**. Callar esa diferencia haría que un agente dijera «el 5 de enero puedes presentar» sobre un año que no conocemos.
- **L4** (restricción de red): los tests no tocan la red; se prueban contra `testdata/sede/inhabiles.html`. El test `live` va tras `//go:build live`.
- **L5** (alcance): solo lectura de una página. La identificación y la firma no aparecen aquí.
- **L6** (ronda de corrección, review aprobado con cambios): blocker — una entrada sin dos puntos tras `</strong>` se saltaba en silencio y `check` decía «hábil»; el parser cuenta los `<li …><strong` de la sección y falla con `source_changed` si sobran. Major — fecha imposible («30 de febrero de 2026», «29 de febrero de 2027») se normalizaba por desborde del reloj; ahora el día construido debe hacer ida y vuelta con el texto. Major — `mapFetchError` no mapeaba `httpx.ErrTypeOutsideSede` (un salto de redirección fuera de lista salía `network`, exit 5); mapeado con su propio mensaje y test de redirección real. Menores — los años publicados viajan en `meta.notice` y en el pie de texto; `check` rechaza `--year`/`--grep`/`--limit` con error de uso; `schemas/holiday-check.json` nuevo y validado en `internal/model/schemas_test.go`; `TestFetchRefusesAForeignHost` sustituido por una negativa real de la lista de permitidos vía redirección; test de mes desconocido fijado; `sampleCalendar` lleva un segundo año (2028) con hueco (2027); la fila de `docs/feature-map.md` dice que la caché es dentro del proceso.
