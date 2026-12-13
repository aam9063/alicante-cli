# ENV-01 · `air` (alias `aire`): calidad del aire por estación

Rama: `al/env-01-air` · Ola 6 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §15, Ola 6, verbatim: «| ENV-01 | `air` (estaciones municipales y RVVCCA) |». La fila del índice es `air [--station]` (alias `aire`).

**S2.** ARRANQUE §2.1, inventario, verbatim: «| SRC-AIRE-M | Calidad del aire municipal | `www.alicante.es/es/contenidos/calidad-del-aire` … | HTML | **[V]** |» — la página municipal es **descriptiva**: no publica lecturas.

**S3.** **La forma está capturada** (2026-12-13). El dato de las estaciones está en el portal de datos abiertos de la Generalitat (RVVCCA), y se lee con **una sola petición GET**, sin autenticación:

```
GET https://dadesobertes.gva.es/dataset/a6cb2dcf-…/resource/20e3d8ff-…/download/medidas-de-contaminacion-por-horas-ultimos-2000-registros.csv
→ 200 text/csv, ~298 KB
```

- Separador `;`, cabecera: `cd_estacion;ds_estacion;cd_provincia;provincia;fecha;hora;identificador;ds_identificador;ds_medición;valor;unidad;color`.
- Una fila por parámetro y hora; `fecha` dd/mm/yyyy y `hora` hh:mm (hora solar).
- Identificadores: `CO`, `NO`, `NO2`, `NOx`, `O3`, `SO2`, `PM1`, `PM2.5`, `PM10`, `C6H6`, `C7H8`, `C8H10`, `H2S` y meteorología (`Direc.`, `H.Rel.`, `Temp.`, `Veloc.`, `Precip.`).
- Estaciones de Alicante observadas: `03014006 Alacant - El Pla`, `03014008 Alacant - Florida Babel`, `03014009 Alacant - Rabassa`, y del puerto `03014011`…`03014015`.
- Licencia del conjunto: **CC-BY** (la declara el propio portal), y el dato es **provisional** (pendiente de validación del Centro de Control): se dice en `meta.notice`.

**S4.** Por defecto se sirven **las estaciones de Alicante** (las que la fuente rotula `Alicante/Alacant` y cuyo `cd_estacion` empieza por `03014`, más las del puerto `03014*`); `--station ID` pide una. Nada se calcula: el valor y la unidad son los que publica la fuente, y `color` es la banda del índice que ella misma da.

**S5.** Nada inventado: una lectura con `valor` vacío o `"Sin datos"` **no entra**; la marca de tiempo es `fecha`+`hora` tal cual, en hora solar, y así se dice (no se convierte a hora local sin decirlo).

**S6.** AGENTS.md §5.2: fuente nueva copiando `internal/source/edictos/`; comando copiando `notices` (caso de uso, render, esquema `schemas/air_reading.json`, goldens, fila del Feature Map). §9 no lista `air` como herramienta MCP en esta ola (llegará con su tarea).

**S7.** AGENTS.md §5.1: una fuente por paquete; solo `internal/httpx` hace HTTP; `cli` solo habla con `internal/app`; ningún test toca la red; la salida valida contra el esquema; stdout solo el resultado.

**S8.** La fila `SRC-AIRE-M` de `docs/legal.md` la anota el coordinador con la lectura en origen (licencia CC-BY del portal de la GVA, `robots.txt`, y que la página municipal no publica lecturas). **La firma no se toca.**

**S9.** Informe de review en `odd/reviews/ENV-01.md` con `## Veredicto` y `## Hallazgos`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S4 | Paquete `internal/source/aire`: GET del CSV, parseo por `;`, filtro de estaciones de Alicante y forma de la lectura | `internal/source/aire/` |
| T2 | S4, S5 | Caso de uso `App.Air` con `--station` y el aviso de dato provisional | `internal/app/` |
| T3 | S6, S7 | Cuerpo de `air`/`aire`, render, esquema y goldens | `internal/cli/`, `schemas/` |
| T4 | S6, S9 | Fila del Feature Map, verificación con el binario, review e informe | `docs/feature-map.md`, `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «vale vale. no, quiero que esté todo bien armado y completo. o todo y nada.»
- **L2** (estado al abrir, `dev` = 23a23da): `air`/`aire` es un stub; la captura del CSV está en `testdata/aire/`.
- **L3** (de dónde sale el dato): la página municipal solo describe el servicio; las lecturas las publica la Generalitat en abierto (CC-BY) y las estaciones del puerto están en esa red. Se usa esa fuente, con su atribución y su carácter provisional.
- **L4** (T1-T4 hechas): paquete `internal/source/aire` (GET del CSV con `httpx`, TTL 24 h por «actualización diaria» del conjunto, filtro `03014*`, S5 en el parser); `App.Air` con `--station` (código exacto o nombre, una sola; ambiguo o desconocido = usage 2) y `meta` con licencia CC-BY, atribución del portal y notice de dato provisional + hora solar; cuerpo `air`/`aire` con render agrupado por estación, `--json`/`--jsonl`, `--offline` = usage 2; esquema `schemas/air_reading.json` completado y validado en test; goldens `air.txt`/`air.json`/`air.jsonl`; fila del Feature Map al día. La URL canónica del conjunto (con los UUID que la spec S3 elide) se resolvió contra la API CKAN del portal (una petición de lectura, dataset `med-cont-atmos-mh-v2-2026`, licencia `cc-by`, título «actualización diaria»). La verificación con el binario (`air --json` contra la captura y contra la captura doblada) está en el informe de entrega. **S9 queda para el coordinador**: `odd/reviews/` no está en las superficies de edición de esta tarea y el gate de review es RDD.
