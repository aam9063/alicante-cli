# Registro de peticiones · SPIKE-03 (10-12-2026)

- Host consultado: solo `www.alicante.es` (la normativa vive en el portal; no se tocó la sede, ni `w3`, ni `bpm`).
- User-Agent en las 50 peticiones (48 recursos, 2 repetidas y declaradas): `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- Cortesía: una petición a la vez por host y `Crawl-delay: 10` del `robots.txt` respetado (pausa de 10 s entre peticiones a `www`). Sin reintentos: todo devolvió 200 a la primera; ningún 403/429 ni página anti-bot.
- Solo GET de lectura. No se envió ningún formulario ni se identificó nadie.
- `robots.txt` (200, capturado en `robots.txt`): Drupal estándar, `User-agent: *`, `Crawl-delay: 10`; despermite `/admin/`, `/search/`, `/user/*`, rutas internas de Drupal. **No bloquea** `/es/normativa`, ni las fichas, ni `/sites/default/files/documentos/...`.
- Aviso legal `/es/contenidos/aviso-legal` (200 el 10-12-2026, capturado en `aviso-legal.html`): titular Ayuntamiento de Alicante (Plaza del Ayuntamiento 1, CIF P-0301400-H, dominios `www.alicante.es`, `www.alacant.es`, `sedeelectronica.alicante.es`), LSSI 34/2002. «Todos los derechos están reservados. No está permitida la modificación de la Web ni de sus contenidos»; reproducción libre «para fines no lucrativos por cualquier persona perteneciente a una institución de carácter educativo o investigador, siempre y cuando se cite la fuente» (ver SPIKE-04: la misma interpretación por la que la CLI sirve lectura con cita).

Desglose de los 48 recursos (50 peticiones en el cable; las 2 repetidas están declaradas abajo):

| # | Tipo | Detalle |
|---|---|---|
| 1 | robots.txt | 200 |
| 1 | aviso legal | 200 |
| 1 | índice `/es/normativa` | 200 |
| 20 | listados por área `/es/normativa/<área>` | 200 ×20 (las 18 áreas temáticas del menú + `el-ayuntamiento` + `la-ciudad`) |
| 15 | fichas `/es/normativa/<slug>` | 200 ×15 (10 elegidas + `contribuciones-especiales` + 4 descartadas de la muestra: `impuesto-bienes-inmuebles`, `ordenanza-municipal-playas-y-calas-…`, `ordenanza-municipal-reguladora-fiestas-populares-…`, `estatutos-del-patronato-municipal-turismo-y-playas-…`) |
| 10 | PDF | 200 ×10, una descarga por ficha, sin repeticiones |

Excepción honesta declarada (L2: «bajar diez PDF es aceptable; bajarlos dos veces no» — afecta a HTML, no a PDF): `area.el-ayuntamiento` y `area.hacienda` se pidieron dos veces porque la comprobación de estado (`-o /dev/null`) ya trajo el cuerpo completo antes de la pasada de captura. Ningún otro recurso se pidió dos veces y ningún PDF se bajó dos veces.

Máscara aplicada a las capturas HTML (los teléfonos y el correo del pie se repiten en todas las páginas; mismo tratamiento que SPIKE-04): el teléfono del aviso legal y el del pie municipal (900 + 6 cifras, compacto y con grupos) → `[[TELEFONO_OCULTO]]`, y el correo genérico de «nuevas tecnologías» del aviso legal → `[[CORREO_OCULTO]]`. `scripts/scan_pii.sh` pasa (los PDF son binarios y el escáner los salta; el decreto escaneado solo lleva imagen).
