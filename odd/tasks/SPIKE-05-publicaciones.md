# SPIKE-05 · Publicaciones: BOP, BOE, DOGV y pleno

Rama `al/spike-05-publicaciones`, worktree `C:/Users/alber/orca/alicante-cli-wt/spike-05-publicaciones`, base `dev`.
Dueño de superficie: `docs/spikes/**`, `testdata/publicaciones/**`, `odd/tasks/SPIKE-05-publicaciones.md`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| SPIKE-05 | Publicaciones: cómo listar por fecha y emisor el BOP de Alicante sin certificado; BOE sumario y búsqueda por emisor; DOGV por signatura; índice de sesiones del Pleno | H-01 | `docs/sources.md#publicaciones` y capturas |»

**S2.** ARRANQUE §2.2, verbatim: «| EXT-BOP | Boletín Oficial de la Provincia de Alicante (Diputación) | Ordenanzas y su aprobación definitiva, bases de oposiciones, calendario fiscal, presupuestos | Web de la Diputación; buscador y PDF por anuncio | [S] SPIKE-05: cómo listar por fecha y emisor sin certificado |» y «| EXT-BOE | BOE, API de datos abiertos | Sumario diario (extractos de convocatorias de empleo del Ayuntamiento), legislación consolidada (LBRL, LPAC, TRLRHL, Ley 19/2013) | API REST oficial; ya usada en tramites-cli | **[V]** API conocida |» y «| EXT-DOGV | DOGV | Extractos de convocatorias y bases del Ayuntamiento, calendario laboral autonómico | Web con buscador por signatura (`dogv.gva.es/es/resultat-dogv?signatura=AAAA/N`) y PDF | [S] SPIKE-05 |»

**S3.** ARRANQUE §2.1 (SRC-PLENO), verbatim: «Convocatoria y orden del día del Pleno (PDF firmado), enlace al directo de YouTube, actas | PDF en `/sites/default/files/documentos/AAAAMM/...` + noticia por sesión | **[V]** PDF de orden del día de sesiones de 2026 localizados; índice en SPIKE-05 |»

**S4.** ARRANQUE §4, verbatim: «| `BulletinEntry` | `bulletin` (`BOP`, `BOE`, `DOGV`), `number`, `date`, `issuer`, `title`, `kind`, `url`, `pdf_url` |» y «| `CouncilSession` | `body` (`pleno`, `jgl`), `number`, `kind` (`ordinaria`, `extraordinaria`, `urgente`), `date`, `agenda[]`, `stream_url`, `minutes_url` |»

**S5.** ARRANQUE §3 P-06, verbatim: «Una petición a la vez por host.»

**S6.** DIR3 del Ayuntamiento, ARRANQUE §2: «Código DIR3 del Ayuntamiento de Alicante: **L01030149** [V]».

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S5 | Leer `robots.txt` y aviso legal de cada host (`boe.es`, `dogv.gva.es`, la web de la Diputación) con fecha |
| T2 | S2 | **BOE**: confirmar la API de datos abiertos (sumario por fecha) y cómo filtrar por emisor/organismo; guardar una respuesta real |
| T3 | S2 | **BOP de Alicante**: cómo se lista por fecha y por emisor sin certificado; si hay RSS, API o solo HTML y PDF; qué se puede filtrar por el Ayuntamiento |
| T4 | S2 | **DOGV**: confirmar la búsqueda por signatura y si hay listado por fecha/organismo; forma de la respuesta |
| T5 | S3, S6 | **Pleno**: encontrar el índice de sesiones, la forma de la URL de cada orden del día, y si hay actas y enlace de vídeo |
| T6 | S1 | Capturas recortadas en `testdata/publicaciones/` y `docs/spikes/SPIKE-05-publicaciones.md` con URL, forma, trampas, y qué queda sin confirmar por fuente |

## Log

- **L1** (petición del humano, verbatim): «siempre da fallo el review-report … Quiero que los ci pasen»
- **L2** (restricción de cortesía): una petición a la vez por host, User-Agent honesto, sin reintentos ante 403/429 ni desafíos anti-bot. Ninguno se esquiva.
- **L3** (restricción de datos): los boletines publican edictos con datos de terceros. Las capturas se recortan y se anonimizan; `scan_pii.sh` tiene que pasar.
- **L4** (alcance): este SPIKE confirma **cómo se lista**; los paquetes `internal/source/{bop,boe,dogv,pleno}/` llegan después, cada uno tras su fila legal firmada.
- **L5** (ronda de corrección del review, 10-12-2026): 6 peticiones más documentadas en `testdata/publicaciones/README.md`; se corrigió el nº del BOE (240 → **255**, con la respuesta cruda como evidencia), se capturaron los `href` del índice del Pleno y de la noticia, el robots.txt completo de `boe.es` (12.578 `Disallow` contados), el sumario del BOE en XML y se marcó qué venía «leído del bundle» sin captura.
