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
- **L6** (blocker de review, decisión del humano): «el tramitador no se toca» (L3) tenía que cumplirse también en producción, no solo bajo `go test`. `Sheet` de `internal/source/tramites/client.go` hacía `GET` de `e.URL` para cualquier entrada cuyo id no es node id: la fila 15 del catálogo (Urbanismo) enlaza directo a `bpm.alicante.es/OAC/TramitadorExt.jsp`, así que `tramites show` de esa fila pedía el tramitador (demostrado con proxy muerto: cuatro reintentos contra ese host, exit 6); y `httpx` solo rechazaba hosts ajenos en modo test, así que un `301` de una ficha hacia el tramitador se seguía en producción. Decisión y mecanismo: `httpx.Request` gana `AllowedHosts []string` (entrada: hostname o hostname:puerto; los puertos por defecto 80/443 se normalizan fuera), impuesta sobre la URL inicial y en cada salto de redirección **antes de abrir socket**, sea en modo test o en producción; la negativa se clasifica con el tipo existente `outside_sede` (exit 2, ARRANQUE §6.3) y su mensaje dice qué pasó. `internal/source/tramites` pide catálogo y fichas con la lista fijada a los hosts de sus dos bases (en producción `sedeelectronica.alicante.es` y `www.alicante.es`). Una entrada de catálogo cuyo id no es node id y cuyo enlace no vive en esos hosts **no se consulta**: elección del implementador de las dos formas que daba la decisión — `Sheet` devuelve lo que el catálogo ya da (título, enlace, clase de tramitador) con `RetrievedAt` a cero, y el caso de uso lo fecha con la hora del catálogo y construye el handoff §6.4 desde la fila; se elige porque la persona que pide `show` quiere el enlace y las instrucciones, que el catálogo ya tiene, y las instrucciones del handoff ya dicen «ese enlace lo abres tú». Una ficha que responde `301` hacia fuera sale con `outside_sede` y sin abrir socket. Tests RED→GREEN: la fila de Urbanismo con cero peticiones de ficha y el `301` hacia el tramitador rechazado (`internal/source/tramites/client_test.go`, `internal/cli/procedures_test.go`, `internal/httpx/allowlist_test.go`).
