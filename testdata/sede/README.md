# Capturas de la sede y del portal · SPIKE-02 (2026-12-10)

Recortes de las respuestas reales de `sedeelectronica.alicante.es` y
`www.alicante.es` del 10-12-2026, guardados tal como llegaron (mismos bytes,
misma forma) para que los parsers se prueben contra la forma real, no contra
HTML idealizado.

- **Comentario de captura inyectado:** cada ficha lleva una línea
  `<!-- Captura SPIKE-02 (2026-12-10): <URL> (recorte) -->` que **no** viene del
  servidor: es la única cosa inyectada. En las tres páginas PHP de la sede
  (`servicios.html`, `inhabiles.html`, `carpeta-ciudadana.html`) la respuesta
  empieza de verdad por el PI `<?xml version="1.0" encoding="UTF-8"?>`
  (XHTML servido como `text/html`), así que el comentario va **después** de esa
  declaración y antes del `<!DOCTYPE ...>`; así las primeras líneas son las de la
  respuesta real y un parser estricto llega al contenido. En las capturas del
  portal (Drupal, HTML 5) el comentario va antes del `<!DOCTYPE html>`.
- **Anonimizado:** lo juzga `scripts/scan_pii.sh` (pasa limpio). Teléfonos,
  correos y nombres de terceros sustituidos por marcas `[[..._OCULTO]]`.
  Los valores de sesión también se ocultan: el `CARPETA_SID` de la landing de la
  carpeta ciudadana va como `[[SESION_OCULTA]]`.
- **Nombres de cargos públicos:** en las capturas de prensa/avisos del portal los
  nombres de cargos públicos se conservan tal como los publica el propio
  Ayuntamiento: son roles públicos, no datos personales de terceros bajo P-07.
  Su presencia no es una omisión del anonimizado.

Fichas: `headers-resumen.txt` (cabeceras de todas las peticiones, con la
`Set-Cookie` de `cookiesession1` tal cual se recibió), `aviso-legal-sede.html`,
`aviso-legal-portal.html`, `www-alicante-robots.txt`,
`sedeelectronica-robots-404.txt`, `servicios.html`, `inhabiles.html`,
`carpeta-ciudadana.html`, `ficha-tramite-empadronamiento.html`,
`noticias.html`, `noticias-destacadas.xml`, `agenda.html`, `agenda.xml`.

`noticias.html` es de otra fecha y otra tarea: la página completa del
22-12-2026 (SEDE-05), con el menú y todas sus vistas. Conserva las
118 filas, sus clases, sus fechas y el paginador; salvo la primera noticia, los
titulares, entradillas, enlaces e imágenes de las filas van sustituidos por
texto neutro (`noticia-N`, `mas-vistos-N`, `por-temas-N`), porque el portal
nombra a particulares. También van ocultos el teléfono del pie y el
`theme_token` de Drupal.
