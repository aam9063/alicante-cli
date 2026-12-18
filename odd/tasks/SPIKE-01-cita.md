# SPIKE-01 · Cita previa: confirmar los endpoints de consulta

Rama `al/spike-01-cita`, worktree `C:/Users/alber/orca/alicante-cli-wt/spike-01-cita`, base `dev`.
Dueño de superficie: `docs/spikes/**`, `testdata/cita/**`, `odd/tasks/SPIKE-01-cita.md`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| SPIKE-01 | Cita previa: confirmar cada endpoint [A], forma de las respuestas, colas restringidas, cómo se nombran gestiones, cabeceras, límites. **Solo consulta**: no crear citas reales | H-01 fila CITA | `docs/sources.md#cita` y capturas en `testdata/cita/` |»

**S2.** ARRANQUE §2.1 (SRC-CITA), verbatim: «App Angular con API JSON anónima en `/citaprevia/api` (`servicio`, `cola?idServicio=`, `tipos-documento`, `citas-disponibles?idServicio&idCola&fecha`, `crear-cita-previa`, `consultar-cita-previa`, `cancelar-cita-previa`). Sin endpoint de días: se pregunta día a día. Algunas colas son solo por teléfono (`colaRestringida`). La cita se identifica con código + documento | [A] SPIKE-01 |»

**S3.** ARRANQUE §3 P-06, verbatim: «**Educado con el servidor.** User-Agent propio `alicante-cli/<versión> (+repo)`, sin fingir navegador. Caché por fuente (sección 7.2). Reintentos solo ante 5xx y conexión caída, 3 como máximo con espera creciente. Nunca reintenta 403, 429 ni páginas anti-bot. Una petición a la vez por host.»

**S4.** AGENTS.md §2, verbatim: «**Nunca** lances una petición real que escriba: nada de `crear-cita-previa` ni `cancelar-cita-previa` contra el servidor del Ayuntamiento (…) ni siquiera "para probar".»

**S5.** ARRANQUE §3 P-07, verbatim: «Lo que la persona da para una cita (DNI/NIE, teléfono, correo) no se guarda salvo que lo pida».

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S3 | Leer `robots.txt` y el aviso legal del dominio y anotar qué dicen, con fecha de consulta |
| T2 | S1, S2 | Confirmar cada endpoint **de consulta** (`servicio`, `cola`, `tipos-documento`, `citas-disponibles`): URL exacta, método, parámetros, códigos de estado, `content-type`, forma del JSON y nombres de campo reales. Sin `crear-cita-previa` ni `cancelar-cita-previa` |
| T3 | S2 | Averiguar cómo se nombran las gestiones (¿código `ÁREA-GESTIÓN`?), qué es `colaRestringida` y si hay un endpoint de días que el charter no conoce |
| T4 | S3 | Medir la cortesía: cuántas peticiones hacen falta para una consulta útil, qué cabeceras de límite responde el servidor, y si una petición a la vez por host es suficiente |
| T5 | S1, S5 | Guardar en `testdata/cita/` una o dos respuestas **de consulta**, anonimizadas (sin documentos ni datos personales reales) y recortadas |
| T6 | S1 | Escribir `docs/spikes/SPIKE-01-cita.md` con: URL y forma de cada endpoint, cabeceras, trampas, lo que queda sin confirmar y qué debería decir la fila de H-01 |

## Log

- **L1** (petición del humano, verbatim): «vale ya sigue»
- **L2** (restricción dura): **solo consulta**. Ninguna petición que cree, modifique o cancele nada. Si un endpoint de consulta no responde, se anota y se para; no se prueba el de escritura «para ver».
- **L3** (restricción de cortesía): una petición a la vez, User-Agent honesto, sin reintentos automáticos, sin paralelizar contra el mismo host.
- **L4** (restricción de datos): ninguna captura puede contener un documento, teléfono, nombre o correo real; el gate `scan_pii.sh` lo comprueba y falla el build.
- **L5** (10-12-2026, ejecución): T1–T6 hechas. 8 peticiones de API de consulta más el shell de la SPA a `citaprevia.alicante.es`, una a una y con esperas; 2 a `www.alicante.es`. Ninguna escritura, ningún 403/429. Endpoints de consulta confirmados con su forma exacta (`docs/spikes/SPIKE-01-cita.md`); `crear`/`cancelar` no tocados; `consultar-cita-previa` solo su forma desde el JS. Sin confirmar: `colaRestringida:true` real, límites del servidor, errores del API. Capturas en `testdata/cita/servicio.json` y `testdata/cita/cola.json` (recortadas y anonimizadas).
- **L6** (10-12-2026, ronda de corrección): hallazgos del review resueltos con 8 peticiones nuevas de lectura a `citaprevia.alicante.es`, una a una con esperas de 5–6 s, misma UA honesta, sin reintentos y sin escrituras (registro en el informe §10.1). Cabeceras de los 4 endpoints de consulta y del 404 de robots guardadas en `testdata/cita/headers-resumen.txt`; chunk del API capturado íntegro (`chunk-QQCODXCQ.js`) y recortes del chunk del formulario (`chunk-BGAE7MYP-excerpt.js`) con aviso de que un rebuild de la SPA los invalida; `cola?idServicio=Y` capturada y anonimizada (`cola-Y.json`); un día vacío capturado (`citas-disponibles-2026-12-11.json`). Las observaciones de la ronda original sin captura quedan marcadas «visto en vivo, sin captura». Aritmética del registro corregida: shell = 14 (robots + HTML + `main-*.js` + 10 chunks + i18n). `bash scripts/check.sh` en verde.
