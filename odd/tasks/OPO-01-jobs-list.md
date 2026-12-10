# OPO-01 · `jobs list`: convocatorias de oposición

Rama `al/ola2-04-oposiciones`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-04-oposiciones`, base `dev`.
Dueño de superficie: `internal/source/oposiciones/**`, `internal/app/**`, `internal/cli/**`, `internal/model/**`, `schemas/**`, `testdata/oposiciones/**`, `docs/feature-map.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 4), verbatim: «| OPO-01 | `jobs list` con filtros y normalización de estados |»

**S2.** ARRANQUE §5.1, verbatim: «| `jobs list [--year] [--status] [--group] [--shift] [--open]` | `oposiciones` | Convocatorias de oposición |»

**S3.** ARRANQUE §4, verbatim: «| `JobCall` (oposición) | `year`, `nconv`, `idconv`, `title`, `group` (A1...OAP), `shift` (`libre`, `promocion_interna`, `movilidad`, `estabilizacion`, `diversidad_funcional`...), `seats`, `access` (`oposicion`, `concurso`, `concurso_oposicion`), `status`, `status_history[]`, `documents[]` |»

**S4.** ARRANQUE §2.1 (SRC-OPO), verbatim: «Convocatorias de 2019 a 2025 con grupo, turno, plazas, acceso y estado (Publicación bases, Plazo instancias, Fin plazo instancias, Listas provisionales, Listas definitivas, Fecha primer examen, Calificación oposición, Calificación global). Ficha en `oposicion.php?anyo=YYYY&nconv=N&idconv=M` | HTML | **[V]** estructura y patrón de URL leídos el 9-12-2026; las cabeceras de sección no siempre casan con sus entradas (ojo al parsear) |»

**S5.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`» · «Solo `internal/httpx` importa `net/http`» · «`cli`, `mcp` y `tui` solo hablan con `internal/app`» · «Todo comando visible está en un grupo del índice» · «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON».

**S6.** ARRANQUE §10, verbatim: «| Parsers | Cada `source/<id>` contra capturas reales en `testdata/<id>/` | Sí |»

**S7.** AGENTS.md §5.1, verbatim: «Las listas de admitidos y excluidos llevan nombres y documentos de personas» → la política vive en la fila legal de `SRC-OPO`: **esas páginas no se descargan ni se indexan**. El listado y las fichas, sí.

**S8.** SPIKE-04 (`docs/spikes/SPIKE-04-oposiciones.md`), hechos observados: 126 convocatorias sin paginación (2019:1 · 2021:6 · 2022:45 · 2023:8 · 2024:29 · 2025:37; sin 2020); la clave es el triple `(anyo, nconv, idconv)` porque **`idconv` se reutiliza entre años**; las cabeceras de sección **no casan** con sus entradas y están truncadas a 60 caracteres; el vocabulario real de estados es una lista cerrada de ocho cadenas, con la errata de la fuente «Fecha primer exámen»; `group` (A1, A2, B, C1, C2, OAP), `shift` (Libre, Libre-diversidad funcional, Promoción Interna, Promoción Interadministrativa, Movilidad, Estabilización, Estabilización-diver.funcional) y `access` (Oposición, Concurso, Concurso-Oposición) están capturados; las capturas están en `testdata/oposiciones/`.

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S5, S8 | `internal/source/oposiciones`: cliente sobre `httpx` y parser del listado HTML, con la cabecera de sección **solo como agrupación visual**, nunca como verdad del turno; capturas de `testdata/oposiciones/` como fixture |
| T2 | S3, S8 | Normalización de vocabularios a los valores del modelo, conservando el texto original en su campo cuando la §4 lo pide; test por cada valor observado, incluidos los compuestos |
| T3 | S3, S8 | Clave de identidad `(anyo, nconv, idconv)` visible en el modelo o en el id estable; test que demuestra que dos convocatorias de años distintos con el mismo `idconv` no colisionan |
| T4 | S2 | Comando `jobs list` (alias `oposiciones`, dentro del grupo EMPLEO PÚBLICO que ya existe) con `--year`, `--status`, `--group`, `--shift`, `--open` |
| T5 | S5 | `schemas/job_call.json`, goldens de texto y de JSON, entrada en `docs/feature-map.md` |
| T6 | S7 | Test que fija la política: el parser **no** pide ni acepta las páginas de listas de admitidos. No debe existir un método que las descargue |

## Log

- **L1** (petición del humano, verbatim): «ok sigue»
- **L2** (requisito previo): la fila de `SRC-OPO` está firmada en `docs/legal.md` con lectura en origen, `robots.txt` y Ley 37/2007.
- **L3** (restricción de datos): el listado y las fichas son públicos; las listas de admitidos llevan nombres y **no se descargan**. Sin excepciones y sin «solo para probar».
- **L4** (restricción de red): los tests no tocan la red; el parser se prueba contra las capturas de `testdata/oposiciones/`. El test `live` va tras `//go:build live`.
- **L5** (restricción de cortesía): una petición a la vez, User-Agent honesto, sin reintentos ante 403/429.
