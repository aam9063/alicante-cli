# SPIKE-02 · Sede: catálogo, inhábiles, trámites, edictos, noticias y agenda

Rama `al/spike-02-sede`, worktree `C:/Users/alber/orca/alicante-cli-wt/spike-02-sede`, base `dev`.
Dueño de superficie: `docs/spikes/**`, `testdata/sede/**`, `testdata/edictos/**`, `odd/tasks/SPIKE-02-sede.md`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| SPIKE-02 | Sede: catálogo, ficha de trámite, inhábiles, carpeta ciudadana (solo la URL de entrada), RSS de edictos (codificación), noticias y agenda | H-01 | `docs/sources.md#sede` y capturas |»

**S2.** ARRANQUE §2.1 (SRC-EDICTOS), verbatim: «RSS 2.0 `/rss/rss20/edictos.rss` (ISO-8859-1 según alc-connect) | **[V]** canal y 80 entradas leídas el 9-12-2026 |»

**S3.** ARRANQUE §2.1 (SRC-SEDE / SRC-TRAMITES), verbatim: «Catálogo de servicios (`/servicios.php`), días inhábiles (`/inhabiles.php`), carpeta ciudadana (handoff Cl@ve vía SAML) | PHP propia, HTML» y «Descripción, documentación, lugares, enlace al tramitador `bpm.alicante.es/OAC/TramitadorExt.jsp?texpcod=...` | Drupal, HTML».

**S4.** ARRANQUE §3 P-06, verbatim: «**Educado con el servidor.** User-Agent propio `alicante-cli/<versión> (+repo)`, sin fingir navegador. (…) Una petición a la vez por host.»

**S5.** ARRANQUE §3 P-07, verbatim: «Los edictos y boletines pueden contener nombres y documentos de terceros: se muestran al vuelo, no se indexan ni se guardan en la base local, y las vigilancias solo guardan el identificador y el hash de la entrada.»

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S4 | Leer `robots.txt` y el aviso legal de `sedeelectronica.alicante.es` y de `www.alicante.es`, y anotar qué dicen con fecha |
| T2 | S2 | Confirmar el RSS: codificación real, número de entradas, campos de cada item, categorías, y de dónde sale el expediente del título |
| T3 | S3 | Confirmar el catálogo de servicios, la ficha de trámite y los días inhábiles: URL, forma del HTML, qué se puede extraer sin heurísticas frágiles |
| T4 | S3 | Confirmar la URL de entrada de la carpeta ciudadana (solo la URL; **no** se intenta identificar) |
| T5 | S3 | Confirmar noticias y agenda: URL, paginación, forma |
| T6 | S1, S5 | Guardar capturas recortadas y **anonimizadas** en `testdata/sede/` y `testdata/edictos/` (los edictos llevan datos de terceros: se sustituyen nombres y documentos) |
| T7 | S1 | Escribir `docs/spikes/SPIKE-02-sede.md` con URL, forma, cabeceras, trampas, lo no confirmado y lo que debería decir la fila de H-01 |

## Log

- **L1** (petición del humano, verbatim): «vale ya sigue»
- **L2** (restricción dura): solo lectura. Nada de formularios, nada de identificarse, nada de tocar `bpm.alicante.es`.
- **L3** (cortesía): una petición a la vez por host, User-Agent honesto, sin reintentos automáticos, sin bucles.
- **L4** (datos): las capturas de edictos y noticias se anonimizan antes de comitear; `scan_pii.sh` falla el build si hay un DNI, un teléfono o un correo real.
- **L5** (ejecución, 10-12-2026): T1–T7 hechos. 9 peticiones a `sedeelectronica.alicante.es` y 13 a `www.alicante.es`, GET de lectura, secuencial, sin reintentos; `identifica-clave.php` no se abrió y `bpm.alicante.es` no se tocó. Informe: `docs/spikes/SPIKE-02-sede.md`. Capturas: `testdata/sede/` y `testdata/edictos/`; el RSS se transcodificó a UTF-8 (el original es ISO-8859-1) porque el awk de `scan_pii.sh` aborta con bytes Latin-1, y queda documentado en `testdata/edictos/README.md`. `scripts/scan_pii.sh` y su self-test en verde.
- **L6** (ronda de corrección, 10-12-2026, tras rebase a dev): el escáner ya lee bytes y `testdata/**` es `-text`, así que `edictos.rss` vuelve a ser Latin-1 byte-fiel (0xF3 en la «ó», CRLF restaurado; ningún carácter del recorte dejó de ser representable en ISO-8859-1). Recuento de peticiones sobre `headers-resumen.txt`: 8 a la sede y 13 al portal (L5 decía 9; corregido en el informe). «85 items» y «103 filas en la página 1 de noticias» marcados como observados en vivo sin captura. Comentario de captura movido tras el PI `<?xml ...?>` en `servicios.html`, `inhabiles.html` y `carpeta-ciudadana.html`. `CARPETA_SID` enmascarado como `[[SESION_OCULTA]]`. Creado `testdata/sede/README.md` (comentario de captura, máscara de sesión y política de nombres de cargos públicos). `scripts/scan_pii.sh`, su self-test y `scripts/check.sh` en verde.
