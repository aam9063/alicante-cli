# Captura de la ZBE · DIA-05 (2026-12-13)

Respuesta real de `www.alicante.es` del 13-12-2026, guardada tal como llegó
(los mismos bytes, salvo el anonimizado que se detalla abajo) para que el
parser de `internal/source/zbe` se pruebe contra la forma que el portal
sirve de verdad, no contra HTML idealizado.

- **Comentario de captura inyectado:** la primera línea
  `<!-- Captura DIA-05 (2026-12-13): <URL> (completa) -->` **no** viene del
  servidor: es lo único añadido. Va antes del `<!DOCTYPE html>` porque la
  página es HTML 5 (Drupal 10).
- **Anonimizado:** lo juzga `scripts/scan_pii.sh` (pasa limpio). El correo de
  la oficina de la ZBE va como `[[CORREO_OCULTO]]` y los tres teléfonos
  institucionales que publica la página (el 010 del pie, y los dos de la
  respuesta 11) como `[[TELEFONO_OCULTO]]`. Nada más se toca.
- **Sin datos personales de terceros:** la página no publica ninguno.

Ficha: `preguntas-frecuentes-zbe-alicante.html` — la página completa
(75 KB), con la cabecera `og:updated_time` del 2026-07-27 y el cuerpo de la
FAQ (13 preguntas) en
`div.field-name-body > div.field-items > div.field-item[property="content:encoded"]`.

La ordenanza no está aquí: es SRC-NORMA y vive en
`testdata/normativa/pdf/zbe.pdf` (28 páginas, 17 artículos), que es de donde
la lee el índice local de `regs`.
