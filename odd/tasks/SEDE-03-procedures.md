# SEDE-03 · `procedures search/show`: catálogo de trámites y fichas

Rama `al/ola2-03-tramites`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-03-tramites`, base `dev`.
Dueño de superficie: `internal/source/tramites/**`, `internal/app/**`, `internal/cli/**`, `internal/model/**`, `schemas/**`, `testdata/sede/**`, `docs/feature-map.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| SEDE-03 | `procedures search/show` con `handoff` |»

**S2.** ARRANQUE §5.1, verbatim: «| `procedures search [TEXT] [--area]` / `procedures show ID` | `tramites` | Catálogo y ficha, con `handoff` si es online |»

**S3.** ARRANQUE §4, verbatim: «| `Procedure` | `id`, `title`, `area`, `description`, `documents[]`, `places[]`, `online_url`, `auth` (`none`, `clave`, `certificate`), `handoff` |»

**S4.** ARRANQUE §2.1 (SRC-TRAMITES), verbatim: «Descripción, documentación, lugares, enlace al tramitador `bpm.alicante.es/OAC/TramitadorExt.jsp?texpcod=...` | Drupal, HTML | [A] SPIKE-02 |»

**S5.** ARRANQUE §6.4, verbatim: «```json
"handoff": {
  "required": true,
  "level": "high",
  "methods": ["clave", "certificate"],
  "url": "https://sedeelectronica.alicante.es/...",
  "alternatives": [{"method": "certificate", "url": "..."}],
  "instructions": "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
  "clave_status": "ok | degraded | down | unknown",
  "checked_at": "..."
}
```»

**S6.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`» · «Solo `internal/httpx` importa `net/http`» · «`cli`, `mcp` y `tui` solo hablan con `internal/app`» · «Todo comando visible está en un grupo del índice» · «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON».

**S7.** ARRANQUE §10, verbatim: «| Parsers | Cada `source/<id>` contra capturas reales en `testdata/<id>/` | Sí |»

**S8.** SPIKE-02 (`docs/spikes/SPIKE-02-sede.md`), hechos observados: el catálogo está en `sedeelectronica.alicante.es/servicios.php`, con 35 `div.epigrafe` y `li.tramite`; cada trámite enlaza a una ficha Drupal (`node/1793` en la captura) con campos `field-tramite-*`; la ficha del empadronamiento enlaza a `bpm.alicante.es/OAC/TramitadorExt.jsp?texpcod=**ES03**` (no `ES02`), que **no se tocó**; la captura fiel está en `testdata/sede/servicios.html` y `testdata/sede/ficha-tramite-empadronamiento.html`.

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S6, S8 | `internal/source/tramites`: cliente sobre `httpx` y parser del catálogo por epígrafes, con la captura como fixture |
| T2 | S3, S8 | Parser de la ficha: título, área, descripción, documentos, lugares, y el enlace al tramitador con su `texpcod`; nada de campos inventados: lo que no venga, `null` (P-04) |
| T3 | S3, S5 | `auth` y `handoff` derivados de lo observado: si el enlace es un tramitador de la sede, `handoff` con `clave` y `certificate`; si no hay enlace online, `none` y sin handoff. El texto de `instructions` es el de §6.4, literal |
| T4 | S2 | Comandos `procedures search [TEXT] [--area]` y `procedures show ID` (alias `tramites`) en su grupo del índice |
| T5 | S6 | `schemas/procedure.json`, goldens de texto y de JSON, entrada en `docs/feature-map.md` |
| T6 | S5 | Test que demuestra que el handoff **nunca** se construye con una identificación intentada: no existe código que abra el tramitador |

## Log

- **L1** (petición del humano, verbatim): «ok sigue»
- **L2** (requisito previo): la fila de `SRC-TRAMITES` está firmada en `docs/legal.md`.
- **L3** (restricción dura): el tramitador `bpm.alicante.es` **no se toca**. Este comando lee fichas públicas y devuelve el enlace; la identificación y la firma son de la persona (P-10).
- **L4** (restricción de red): los tests no tocan la red; se prueba contra `testdata/sede/`.
- **L5** (dato del charter a corregir): la ficha de empadronamiento usa `texpcod=ES03`, no `ES02`. Anotarlo en el feature map; no corregir el ARRANQUE en este PR.
