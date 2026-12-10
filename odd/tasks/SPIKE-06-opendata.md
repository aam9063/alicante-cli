# SPIKE-06 · Datos abiertos: API del portal, conjuntos y licencias

Rama `al/spike-06-opendata`, worktree `C:/Users/alber/orca/alicante-cli-wt/spike-06-opendata`, base `dev`.
Dueño de superficie: `docs/spikes/**`, `testdata/opendata/**`, `odd/tasks/SPIKE-06-opendata.md`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| SPIKE-06 | Datos abiertos: API del portal (si es CKAN/DKAN), lista de conjuntos, licencias | H-01 | `docs/sources.md#opendata` y capturas |»

**S2.** ARRANQUE §2.1 (SRC-OPEN), verbatim: «Pocos conjuntos y sobre todo fiscales: IBI, IVTM, IAE, vados, veladores, callejero oficial (CSV y XLS), con licencias mezcladas (ODbL, CC BY, sin especificar) | Portal Drupal tipo DKAN; si expone API CKAN se confirma en SPIKE-06 | **[V]** portal y conjuntos; API [S] |»

**S3.** ARRANQUE §2.3, verbatim: «Datos abiertos: la licencia de cada conjunto se copia tal cual en `meta.license`. Si es "no especificada", se dice.»

**S4.** ARRANQUE §13, verbatim: «| SRC-OPEN | Licencia por conjunto (hay ODbL, CC BY y sin especificar) |»

**S5.** ARRANQUE §3 P-06, verbatim: «Una petición a la vez por host.»

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S5 | Leer `robots.txt` y el aviso legal de `datosabiertos.alicante.es`, con fecha |
| T2 | S2 | Confirmar si el portal expone API (CKAN, DKAN o ninguna): rutas candidatas (`/api/3/action/package_list`, `/api/`, `/jsonapi`), y qué responde cada una |
| T3 | S2 | Listar los conjuntos reales con su título, formato y **licencia tal cual aparece**; señalar los que no la especifican |
| T4 | S2, S3 | Para dos conjuntos (el callejero y uno fiscal), bajar el recurso real y documentar formato, codificación y columnas |
| T5 | S1 | Capturas recortadas en `testdata/opendata/` y `docs/spikes/SPIKE-06-opendata.md` con URL, forma, licencias por conjunto y lo no confirmado |

## Log

- **L1** (petición del humano, verbatim): «vale ya sigue»
- **L2** (restricción dura): solo lectura de ficheros públicos; nada de subir ni consultar nada que pida cuenta.
- **L3** (cortesía): una petición a la vez, User-Agent honesto, sin bucles. Un fichero grande se baja una vez y se recorta, no se vuelve a bajar.
- **L4** (datos): el callejero y los conjuntos fiscales pueden traer titulares de recibos; si aparece un dato personal, se recorta antes de comitear y `scan_pii.sh` tiene que pasar.
