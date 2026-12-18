# Registro de peticiones · SPIKE-URB-PROY (11-12-2026)

- Hosts consultados: `www.alicante.es` y `w3.alicante.es`. No se tocó la sede
  (`sedeelectronica`), ni `bpm`, ni `w2`, ni hosts externos (Diputación, DOGV).
- User-Agent en las 23 peticiones (20 recursos, 3 repetidos y declarados):
  `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- Cortesía: una petición a la vez y pausa de 10 s entre peticiones
  (`Crawl-delay: 10` del `robots.txt` de `www.alicante.es`, ya capturado el
  10-12-2026 en `testdata/normativa/robots.txt`; `w3.alicante.es` no publica
  robots — 404 capturado en SPIKE-04 —, así que la cortesía es la nuestra y
  aplicamos la misma pausa). **Sin reintentos ante 403/429 ni páginas anti-bot:
  no se produjo ninguno.** Todo lo demás devolvió 200 a la primera.
- Solo GET de lectura. No se envió ningún formulario, no se identificó nadie,
  no se suscribió nadie a nada. Cada URL salió de un enlace de una página ya
  leída; ninguna URL se adivinó ni se construyó por patrón.
- `robots.txt` y aviso legal **no se volvieron a pedir**: ya están capturados y
  citados en las filas SRC-URB y SRC-PROY de `docs/legal.md` (SPIKE-02 §1,
  SPIKE-03 §1, SPIKE-04 §1); volver a pedirlos no añade evidencia y gasta
  peticiones al portal.

## Recursos pedidos (cronológico; 23 peticiones en el cable, 20 recursos)

| # | Recurso | Resultado | Captura |
|---|---|---|---|
| 1 | `https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal` | 200 (70 455 B) | `testdata/urbanismo/listado/normativa-urbanistica-municipal.html` (+ completo en `raw/`) |
| 2 | `https://w3.alicante.es/profesionales-organismos` | **301** (enlace del listado urbanístico de www) | cuerpos en `raw/` |
| 3 | `https://w3.alicante.es/profesionales-organismos` con `-L` (repetida 1 vez, declarada, para resolver la redirección) | 301 → 200 (16 993 B, destino `/profesionales-organismos/`) | `raw/w3.profesionales-organismos.html` + `raw/w3.profesionales-organismos.headers.txt` |
| 4 | `https://w3.alicante.es/` (portada, enlazada desde el listado urbanístico) | 200 (29 487 B) | `testdata/urbanismo/w3/portada.html` |
| 5 | `https://w3.alicante.es/urbanismo/pgmoa-1987` (enlace de la portada) | **301** | — |
| 6 | `https://w3.alicante.es/urbanismo/pgmoa-1987` con `-L` (repetida 1 vez, declarada) | 301 → 200 (95 427 B, destino `/urbanismo/pgmoa-1987/`) | `testdata/urbanismo/w3/urbanismo-pgmoa-1987.html` + headers |
| 7–14 | 8 fichas `https://www.alicante.es/es/normativa/<slug>` | 200 ×8 | `testdata/urbanismo/ficha/<slug>.html` |
| 15 | `https://www.alicante.es/sites/default/files/documentos/202502/criterio-interpretacion-areas-normativa-anterior.pdf` | 200, `application/pdf` (126 760 B) | `testdata/urbanismo/pdf/…` |
| 16 | `https://www.alicante.es/sites/default/files/documentos/202312/ordenanza-impuesto-construcciones-instalaciones-y-obras.pdf` | 200, `application/pdf` (379 278 B) | `testdata/urbanismo/pdf/…` |
| 17 | `https://www.alicante.es/es/gobierno-abierto` | **200 del servidor pero la escritura local falló** (curl error 23: el directorio de destino se creó después de lanzar curl); el cuerpo se descartó. Repetida 1 vez, declarada | — |
| 18 | `https://www.alicante.es/es/gobierno-abierto` (repetida, declarada) | 200 (48 381 B) | `testdata/proyectos/listado/gobierno-abierto.html` |
| 19 | `https://www.alicante.es/es/gobierno-abierto/transparencia/informaci%C3%B3n-de-relevancia-jur%C3%ADdica/proyectos-de-reglamentos-y-ordenanzas` | 200 (45 183 B) | `testdata/proyectos/listado/proyectos-de-reglamentos-y-ordenanzas.html` |
| 20 | `https://w3.alicante.es/ayuntamiento/iniciativas-normativas/` (enlazada por la anterior) | 200 (130 130 B) | `testdata/proyectos/listado/iniciativas-normativas.html` |
| 21 | `https://w3.alicante.es/ayuntamiento/iniciativas-normativas/descarga-documento.php?r=SGP&a=2018&e=283` | 200, `application/pdf` (791 739 B) | `testdata/proyectos/pdf/sgp-2018-e283-proteccion-animal.pdf` |
| 22 | `https://w3.alicante.es/ayuntamiento/iniciativas-normativas/descarga-documento.php?r=SGP&a=2026&e=113` | 200, `application/pdf` (169 337 B) | `testdata/proyectos/pdf/sgp-2026-e113-estatutos-aldes.pdf` |
| 23 | `https://w3.alicante.es/ayuntamiento/iniciativas-normativas/descarga-documento.php?r=SGP&a=2026&e=406` | 200, `application/pdf` (343 299 B) | `testdata/proyectos/pdf/sgp-2026-e406-mercados.pdf` |

Los tres repetidos están declarados: dos son la resolución de un 301 (una vez
cada uno, misma política que el 301 de `/rrhh/bolsas` en SPIKE-04) y uno es el
fallo de escritura local del #17 (el servidor contestó 200; el reintento es del
lado del cliente y no añadió carga al portal más allá de una petición).

## Enlaces seguidos y no seguidos

- Seguidos: todos los de la tabla anterior, siempre desde una página ya leída.
- No seguidos, enlazados desde el listado de iniciativas (declarados):
  `anteriores/iniciativas20032007.php`, `iniciativas20072011.php`,
  `iniciativas20112015.php`, `iniciativas20152019.php` (historial de
  corporaciones); 121 PDF del BOP en `www.dip-alicante.es` (host externo);
  actas del Pleno vía `/ayuntamiento/plenos/descarga-documento.php?tipo=2…`
  (fuente SRC-PLENO).
- No seguidos, enlazados desde las páginas de `www`: el resto de fichas del
  listado urbanístico (25 de 33) y sus PDF; enlaces de menú, redes sociales y
  del pie.
- No seguidos, enlazados desde la portada de `w3`: secciones ajenas a las dos
  filas legales de este SPIKE (`/rrhh/…`, `/hacienda/…`, `/cultura/…`, …).

## Máscara aplicada

El teléfono del pie municipal (`010` y el 900-6-cifras, compacto y con grupos), el
teléfono 965-6-cifras de la Concejalía de Transparencia y el correo
`transparencia@…` van enmascarados con `[[TELEFONO_OCULTO]]` y
`[[CORREO_OCULTO]]` en todas las capturas HTML (mismo tratamiento que SPIKE-03 y
SPIKE-04). Los PDF son binarios y el escáner los salta; se comprobó con
`pdftotext` que sus capas de texto no contienen DNI, teléfonos ni correos (las
coincidencias numéricas son tablas de coeficientes y el hex del rótulo CSV de
verificación). `scripts/scan_pii.sh` pasa en verde.
