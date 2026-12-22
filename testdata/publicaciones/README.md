# testdata/publicaciones · capturas de SPIKE-05 (10-12-2026)

Capturas de solo lectura de los hosts de publicaciones oficiales, hechas para
`docs/spikes/SPIKE-05-publicaciones.md`.

## Método

- **User-Agent de todas las peticiones:** `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- **Ronda de corrección (mismo día, 10-12-2026):** 6 peticiones más para cerrar los
  huecos de evidencia del review, siempre a la vez por host y sin reintentos:
  (a) sonda de conectividad a `https://www.boe.es/robots.txt` con el cuerpo
  descartado (solo código 200), repetida después con el cuerpo completo;
  (b) `robots.txt` de `boe.es` completo, del que se computa el recuento que
  guarda `boe/robots_counts.txt`;
  (c) el sumario del BOE del 14-10-2026 otra vez, ahora con la respuesta
  **entera sin retocar** (`boe/sumario20261014.raw.json`); (d) la misma petición
  con `Accept: application/xml` (`boe/sumario20261014.xml`, recortada);
  (e) el HTML de `w3.alicante.es/ayuntamiento/plenos/` (directo **200**, sin
  redirect, con la barra final) del que salen los `href` de
  `pleno/w3_plenos_fila.html`; (f) el HTML de la noticia
  `www.alicante.es/es/noticias/pleno-ordinario-26-noviembre-2026` del que sale
  `pleno/noticia_pdf.html`. Los HTML completos no se versionan: se guardan los
  fragmentos que aportan evidencia.
- **Una petición a la vez por host**, sin reintentos automáticos ante 403/429.
  Únicas repeticiones documentadas en la ronda original: (a) una redirección
  301/302 resuelta una vez con `-L` cuando el destino era el objeto de la
  observación (`www.alicante.es/` → `/es`, `w3.alicante.es/ayuntamiento/plenos`
  → `/ayuntamiento/plenos/`, `dogv.gva.es/es/` → `/es/inici/`,
  `datosabiertos…/catalogo` → `/catalogo/`, `www.boe.es/datosabiertos/` →
  `/datosabiertos/api/api.php`); (b) el POST de búsqueda del DOGV se repitió
  **dos veces** solo para corregir el formato de fecha del cuerpo
  (`yyyy-MM-dd` → `dd/MM/yyyy` → `yyyyMMdd`), las tres respondieron 400 y el
  formato quedó sin confirmar.
- **Cuerpo descartado** en las dos sondas de PDF (`pleno/tipo1.headers`,
  `pleno/tipo2.headers`): solo se observó código HTTP, tipo de contenido y
  tamaño; el PDF no se versionó.
- **Recortes y anonimización:** los HTML de páginas de portal se sustituyeron
  por su texto (sin `<script>` ni `<style>`) y todos los teléfonos y correos
  con forma real (pie de página de los portales, aviso legal) se enmascararon
  con `[[TELEFONO_OCULTO]]` / `[[CORREO_OCULTO]]`. `scripts/scan_pii.sh` pasa.
- Los `.headers` conservan la cabecera HTTP íntegra de cada petición (fecha del
  servidor incluida), que es la evidencia del código de respuesta.

## Inventario

### boe/ — API de datos abiertos de `www.boe.es` (12 peticiones)

| Fichero | Qué es |
|---|---|
| `robots.txt` (+`.headers`) | Primeras 60 reglas del robots.txt real (504.779 B). Prohibe `/diario_boe/xml.php?` y `/datos/pdfs/` |
| `robots_counts.txt` | Ronda de corrección: cabeceras y **recuento computado sobre el archivo completo** (14.395 líneas): 1 bloque `User-agent: *`, **12.578** `Disallow`, 4 `Allow`, **cero `Crawl-delay` y cero `Sitemap`**, con las últimas 12 líneas del archivo |
| `datosabiertos.html`/`.headers` | 302 de `/datosabiertos/` → `/datosabiertos/api/api.php` |
| `api.txt` (+`.headers`) | Texto del explorador de la API, **recortado**: la introducción y el bloque de legislación consolidada; **la sección del sumario no está en el recorte** — los nombres `APIsumarioBOE.pdf` y el XSD del sumario se leyeron en la página en vivo y no están capturados |
| `sumario20261209.json`, `sumario20261208.json` (+`.headers`) | Sumario real de un día sin anuncios de Alicante (26 y 23 ítems), recortado a metadatos + resumen por sección |
| `sumario20261014.json` (+`.headers`) | Sumario del 14-10-2026 (BOE nº **255**) recortado y **aplanado** — NO es la forma de la API: `diario` como objeto, `resumen_secciones[]` computado y el bloque de `ADMINISTRACIÓN LOCAL` bajo `departamento_extraido` con `item[]` normalizado. La forma real está en `sumario20261014.raw.json` |
| `sumario20261014.raw.json` (+`.headers`) | **Respuesta entera sin retocar** (388.516 B, ronda de corrección) de `sumario/20261014`: `data.sumario → diario[0] → seccion[] → departamento[] → epigrafe[] → item`, diario nº 255 (`BOE-S-2026-255`), y la trampa de `item` como objeto (un solo documento) o array (varios) |
| `sumario20261014.xml` (+`.headers`) | La misma petición con `Accept: application/xml` (ronda de corrección): **200**, `application/xml`, 219.937 B; recortada tras el ítem `BOE-A-2026-21368` con nota de recorte al final |
| `sumario20261220.404.xml` (+`.headers`) | Respuesta entera del 22-12-2026 a `sumario/20261220`, un domingo sin BOE: **404**, `application/xml`, «La información solicitada no existe» (PUB-07) |
| `operacion-inexistente.404.xml` (+`.headers`) | Respuesta entera del 22-12-2026 a una operación que no existe (`sumarioX/20261220`): **404** con la misma forma y otro texto (PUB-07) |
| `departamentos.json` (+`.headers`) | Tabla auxiliar de departamentos: taxonomía genérica, sin municipios y sin DIR3 |
| `aviso_legal.txt` (+`.headers`) | Aviso legal y condiciones de reutilización (teléfonos/correos enmascarados) |

### bop/ — BOP de Alicante (Diputación) (11 peticiones en tres hosts)

| Fichero | Qué es |
|---|---|
| `robots.txt` (+`.headers`) | robots.txt de `www.dip-alicante.es` (Last-Modified 20-04-2021): `Disallow: /bop2/, /bop/, /BOP/, /BOP2/, /pdf/, /pdftotal/, /cgi-bin/` |
| `bop2.html`/`.headers` | **403 Forbidden** (IIS 8.5) de `GET /bop2/`, el portal del BOP |
| `pdf_probe.headers` | Sonda del PDF de issue completo `bop2/pdftotal/2026/09/03_167/bop.pdf`: **200 OK, application/pdf, 5.361.419 B** (cuerpo no versionado) |
| `home.html`/`.headers` | `www.dip-alicante.es/` es un meta-refresh a `http://www.diputacionalicante.es` |
| `robots_diputacionalicante.txt` (+`.headers`) | robots.txt del host corporativo (Yoast, todo permitido, `sitemap_index.xml`) |
| `home_diputacionalicante.txt` (+`.headers`) | Texto de la portada corporativa: sin sección del BOP |
| `aviso_legal.txt` (+`.headers`) | Aviso legal LSSI de la Diputación (contacto enmascarado) |
| `datosabiertos.txt` (+`.headers`) | Portada del portal de datos abiertos de la Diputación |
| `catalogo.txt` (+`.headers` + `catalogo2.headers`) | Catálogo de datos abiertos: sin ningún conjunto del BOP o boletines |

### dogv/ — DOGV (`dogv.gva.es`) (15 peticiones)

| Fichero | Qué es |
|---|---|
| `robots.txt` (+`.headers`) | 135.649 B; **`Disallow: /datos/`** (todos los PDF del diario) más reglas `noindex` sueltas. Sin `Crawl-delay` ni `Sitemap` |
| `home.txt`, `portal.txt` (+`.headers`, `home2.headers`) | Shell Liferay de `/es/` y `/es/portal`: sin contenido del diario |
| `resultat.form.txt` (+`.headers`) | `GET /es/resultat-dogv` sin parámetros: shell con iframe a `/dogv-portal-frontend/es/resultat-dogv` |
| `frontend.resultat.html` (+`.headers`) | La SPA Angular del buscador (3.695 B) |
| `api_map.txt` (+`main_js.headers`) | Extracto del bundle `main.2de782d451d4153cb7a7.js` (1.493.837 B completos, sin versionar) con el mapa de endpoints REST, los campos del POST de búsqueda y el formato de fecha del frontend |
| `api_latest.json` (+`.headers`) | **`GET /dogv-portal/dogv/latest?lang=es`** real: DOGV nº 10511 de 10-12-2026, 62 disposiciones con `codigoInsercion` |
| `api_dogv_date.json` (+`.headers`) | **`GET /dogv-portal/dogv?date=2026-12-10&lang=es`** real: misma forma, listado por fecha confirmado |
| `api_id.json` (+`.headers`) | **`GET /dogv-portal/dogv/obtenerIdDogv/2026-38334`** → `499661` (así resuelve `resultat-dogv?signatura=2026/38334`) |
| `api_organismos.json` (+`.headers`) | `GET /busquedaAvanzada/organismosEmisores?lang=es` recortado: 6.568 organismos; `Ayuntamiento de Alicante` = id **8720** |
| `api_search.json`, `api_search2.json`, `api_search3.json` (+`.headers`) | Los tres **400 Bad Request** del POST de búsqueda con `organismosEmisoresId:[8720]` y los tres formatos de fecha probados |
| `avis_legal.txt` (+`.headers`) | Aviso legal del DOGV (correo del DPD enmascarado) |

### pleno/ — Pleno (`www.alicante.es` + `w3.alicante.es`) (11 peticiones)

| Fichero | Qué es |
|---|---|
| `home.txt` (+`.headers`, `home2.headers`) | 301 de `/` → `/es`; texto de la portada con los enlaces de Pleno |
| `pleno.txt` (+`.headers`) | Texto de `/es/contenidos/pleno-del-ayuntamiento` |
| `noticia.txt` (+`.headers`) | Texto de la noticia de sesión `pleno-ordinario-26-noviembre-2026` (orden del día en PDF de `documentos/202611/`) |
| `w3_plenos.txt` (+`.headers`, `w3_plenos2.headers`) | **Índice de sesiones** `w3.alicante.es/ayuntamiento/plenos` (sin barra: 301 → la misma ruta con barra): extracto, orden del día y acta por sesión |
| `w3_plenos2025.txt` (+`.headers`) | El mismo índice con `?anyo=2025` (34 enlaces de documentos) |
| `w3_plenos_fila.html` (+`.headers`) | Ronda de corrección: **HTML del índice** (directo 200, 28.722 B completos) recortado a cuatro tarjetas de sesión íntegras con sus `href` (`extracto.php?fecha=…&sesion=N`, `descarga-documento.php?tipo=1/2&fecha=…&sesion=N`) y el formulario del histórico de años |
| `noticia_pdf.html` (+`.headers`) | Ronda de corrección: **HTML de la noticia** de la sesión del 26-11 (78.583 B completos) recortado al cuerpo (directo por el canal de Youtube) y a la tarjeta Documentación con el `<a>` del PDF (`href`, `type="application/pdf; length=130540"`) |
| `tipo1.headers`, `tipo2.headers` | Sondas de `descarga-documento.php?tipo=1` (orden del día: 200, application/pdf) y `tipo=2` (acta: 200, application/pdf); cuerpo no versionado. **Los tamaños 134.100 y 961.212 B vienen del contador de bytes de curl, no de las cabeceras: ambas respuestas van `Transfer-Encoding: chunked`, sin `Content-Length`** |

Los robots.txt y aviso legal de `www.alicante.es` y `w3.alicante.es` ya están
capturados con la misma fecha y el mismo User-Agent en `testdata/oposiciones/`
(SPIKE-04); no se repitieron.
