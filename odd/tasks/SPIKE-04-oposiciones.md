# SPIKE-04 · Oposiciones y bolsas: lista, fichas, documentos y estados

Rama `al/spike-04-oposiciones`, worktree `C:/Users/alber/orca/alicante-cli-wt/spike-04-oposiciones`, base `dev`.
Dueño de superficie: `docs/spikes/**`, `testdata/oposiciones/**`, `odd/tasks/SPIKE-04-oposiciones.md`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| SPIKE-04 | Oposiciones y bolsas: lista completa, fichas, documentos, estados reales, cabeceras de sección incoherentes, organismos autónomos | H-01 | `docs/sources.md#empleo` y capturas |»

**S2.** ARRANQUE §2.1 (SRC-OPO), verbatim: «Convocatorias de 2019 a 2025 con grupo, turno, plazas, acceso y estado (Publicación bases, Plazo instancias, Fin plazo instancias, Listas provisionales, Listas definitivas, Fecha primer examen, Calificación oposición, Calificación global). Ficha en `oposicion.php?anyo=YYYY&nconv=N&idconv=M` | HTML | **[V]** estructura y patrón de URL leídos el 9-12-2026; las cabeceras de sección no siempre casan con sus entradas (ojo al parsear) |»

**S3.** ARRANQUE §2.1 (SRC-BOLSAS), verbatim: «Convocatorias de bolsas | HTML | [S] SPIKE-04 |»

**S4.** ARRANQUE §3 P-06, verbatim: «Una petición a la vez por host.»

**S5.** ARRANQUE §4 (`JobCall`), verbatim: «`year`, `nconv`, `idconv`, `title`, `group` (A1...OAP), `shift` (`libre`, `promocion_interna`, `movilidad`, `estabilizacion`, `diversidad_funcional`...), `seats`, `access` (`oposicion`, `concurso`, `concurso_oposicion`), `status`, `status_history[]`, `documents[]`».

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S4 | Leer `robots.txt` y el aviso legal de `w3.alicante.es` y de `www.alicante.es`, con fecha |
| T2 | S2 | Recorrer la lista completa de convocatorias: URL, paginación, qué años hay de verdad, y cómo se relaciona cada entrada con su ficha |
| T3 | S2 | Confirmar la ficha: URL, campos, estados reales (los textos exactos que aparecen, no los que el charter supone) y los documentos que cuelga |
| T4 | S2 | Confirmar la trampa conocida: cabeceras de sección que no casan con sus entradas. Documentar el caso concreto que la demuestra |
| T5 | S3 | Confirmar dónde están las bolsas de empleo temporal y qué forma tienen |
| T6 | S5 | Cruzar lo observado con `JobCall`: qué campos vienen, cuáles no, y qué hace falta para normalizar `group`, `shift` y `access` |
| T7 | S1 | Capturas recortadas y anonimizadas en `testdata/oposiciones/` y `docs/spikes/SPIKE-04-oposiciones.md` con URL, forma, trampas y lo no confirmado |

## Log

- **L1** (petición del humano, verbatim): «vale ya sigue»
- **L2** (restricción dura): solo lectura; nada de formularios ni de presentar instancias.
- **L3** (cortesía): una petición a la vez por host, User-Agent honesto, sin bucles ni reintentos automáticos. Recorrer la lista completa es aceptable; recorrerla dos veces en el mismo trabajo, no.
- **L4** (datos): las listas de admitidos pueden llevar nombres y documentos de personas; las capturas se anonimizan y `scan_pii.sh` debe pasar.
- **L5** (10-12-2026, trabajo hecho): robots y aviso legal de ambos hosts leídos (w3 sin robots.txt: 404); lista completa de oposiciones recorrida una sola vez: 126 convocatorias (2019: 1, 2020 inexistente, 2021: 6, 2022: 45, 2023: 8, 2024: 29, 2025: 37), sin paginación; 8 fichas + índice de listas + 1 PDF de prueba de `bases.php`; bolsas confirmadas en `w3.alicante.es/rrhh/bolsas/` (1 activa, `bolsa.php?anyo=2026&nconv=501&idconv=1`). Trampa confirmada con dos casos concretos («PSICOLOGO/A,MONITOR DEPORTIVO C2,...» sin Monitor bajo la cabecera; «...PROM.INTERNA» con una tarjeta de Turno Libre). Vocabulario real de estados y normalización de `group`/`shift`/`access` en `docs/spikes/SPIKE-04-oposiciones.md`. Capturas en `testdata/oposiciones/`. 22 peticiones, una sola lista recorrida; único reintento: el 301 de `/rrhh/bolsas`. SRC-OOAA queda fuera (fuera del MVP).
- **L6** (10-12-2026, ronda de corrección de review): recuento de peticiones corregido de 22 a **20**: el desglose documentado suma exactamente 20 y cada petición tiene captura o es un sondeo documentado; no se identificaron dos peticiones adicionales que sostengan el 22, así que se corrigió el total, no el desglose. `bases.php` marcado en el informe como **observado en vivo sin captura** (el README de `testdata/oposiciones/` ya lo declaraba). Claves derivadas de `oposiciones.listado.entries.json` normalizadas al inglés (`group`, `shift`, `seats`, `access`, `status`) alineadas con `JobCall`, con los valores verbatim; verificado que los 126×10 valores no cambian. `scripts/check.sh` en verde.
