# Captura de deportes · DEP-03 (2026-12-15)

Respuesta real de `www.alicante.es` del 15-12-2026, guardada tal como llegó
(los mismos bytes, salvo el anonimizado de abajo) para que el parser de
`internal/source/dep-web` se pruebe contra la forma que el portal sirve de
verdad. La forma de la fuente está medida en
`docs/spikes/SPIKE-15-deportes.md` §3 (y §8-§9), y el registro de las
peticiones en origen está en su §9.

## Cómo se tomó

- **Una petición por recurso, 10 s entre una y otra**: es el
  `Crawl-delay: 10` que el `robots.txt` del portal publica (SPIKE-15 §1).
  Todas anónimas, sin identificarse, con compresión aceptada; ninguna 403
  ni 429 ni página anti-bot.
- **30 recursos, 30 ficheros**, la página completa (no recortes): la Guía
  de Equipamientos Deportivos, sus **27 fichas** `/es/equipamientos/<slug>`
  (28 enlaces en la guía, uno es la guía a sí misma), la noticia de
  horarios de baño libre y la ficha del trámite de alta como usuario
  registrado.
- Sin comentario de captura inyectado: los ficheros empiezan en
  `<!DOCTYPE html>` (HTML 5, Drupal), tal como llegó la respuesta.
- **Anonimizado:** lo juzga `scripts/scan_pii.sh` (pasa limpio). Los
  teléfonos institucionales de las fichas y de la noticia van como
  `[[TELEFONO_OCULTO]]` y los correos institucionales (incluido el
  `mailto:` del formulario de cita presencial de la oficina central y el
  del envío del Boletín de los deportistas de élite) van como
  `[[CORREO_OCULTO]]`. Ningún nombre de persona en los datos servidos:
  decisión del dueño de 2026-12-15 (los nombres propios que aparecen son
  los de las propias instalaciones, que el portal publica como su nombre
  oficial).

## Los 30 recursos

| # | Ruta (`https://www.alicante.es` + …) | Fichero |
|---|---|---|
| 1 | `/es/equipamientos/deportes` | `guia-deportes.html` |
| 2 | `/es/equipamientos/campo-futbol-cabo` | `campo-futbol-cabo.html` |
| 3 | `/es/equipamientos/campo-futbol-divina-pastora-sandra-panos` | `campo-futbol-divina-pastora-sandra-panos.html` |
| 4 | `/es/equipamientos/campo-futbol-virgen-del-remedio-luis-gomez` | `campo-futbol-virgen-del-remedio-luis-gomez.html` |
| 5 | `/es/equipamientos/centro-tecnificacion-alicante` | `centro-tecnificacion-alicante.html` |
| 6 | `/es/equipamientos/ciudad-deportiva-antonio-solana` | `ciudad-deportiva-antonio-solana.html` |
| 7 | `/es/equipamientos/ciudad-deportiva-antonio-valls` | `ciudad-deportiva-antonio-valls.html` |
| 8 | `/es/equipamientos/complejo-piscinas-monte-tossal-jose-antonio-chicoy` | `complejo-piscinas-monte-tossal-jose-antonio-chicoy.html` |
| 9 | `/es/equipamientos/dependencia-atencion-al-publico-actividades-municipales-y-deporte-escolar` | `dependencia-atencion-al-publico-actividades-municipales-y-deporte-escolar.html` |
| 10 | `/es/equipamientos/estadio-atletismo-joaquin-villar` | `estadio-atletismo-joaquin-villar.html` |
| 11 | `/es/equipamientos/oficina-central-concejalia-deportes` | `oficina-central-concejalia-deportes.html` |
| 12 | `/es/equipamientos/pabellon-ciudad-jardin-nacho-novoa` | `pabellon-ciudad-jardin-nacho-novoa.html` |
| 13 | `/es/equipamientos/pabellon-municipal-central-pitiu-rochel` | `pabellon-municipal-central-pitiu-rochel.html` |
| 14 | `/es/equipamientos/pabellon-municipal-florida-babel-vicente-crespo` | `pabellon-municipal-florida-babel-vicente-crespo.html` |
| 15 | `/es/equipamientos/pabellon-municipal-rafael-pastor-mico` | `pabellon-municipal-rafael-pastor-mico.html` |
| 16 | `/es/equipamientos/piscina-municipal-luis-asensi-antigua-cochera-tranvias` | `piscina-municipal-luis-asensi-antigua-cochera-tranvias.html` |
| 17 | `/es/equipamientos/piscina-municipal-parque` | `piscina-municipal-parque.html` |
| 18 | `/es/equipamientos/polideportivo-carolinas` | `polideportivo-carolinas.html` |
| 19 | `/es/equipamientos/polideportivo-del-garbinet` | `polideportivo-del-garbinet.html` |
| 20 | `/es/equipamientos/polideportivo-florida-babel` | `polideportivo-florida-babel.html` |
| 21 | `/es/equipamientos/polideportivo-juan-antonio-samaranch-cross` | `polideportivo-juan-antonio-samaranch-cross.html` |
| 22 | `/es/equipamientos/polideportivo-monte-tossal-antiguo-hipodromo` | `polideportivo-monte-tossal-antiguo-hipodromo.html` |
| 23 | `/es/equipamientos/polideportivo-parque` | `polideportivo-parque.html` |
| 24 | `/es/equipamientos/polideportivo-ruben-berenguer-ayala-albufereta` | `polideportivo-ruben-berenguer-ayala-albufereta.html` |
| 25 | `/es/equipamientos/polideportivo-san-blas` | `polideportivo-san-blas.html` |
| 26 | `/es/equipamientos/polideportivo-tombola` | `polideportivo-tombola.html` |
| 27 | `/es/equipamientos/polideportivo-virgen-del-carmen-justo-hidalgo` | `polideportivo-virgen-del-carmen-justo-hidalgo.html` |
| 28 | `/es/equipamientos/zona-deportiva-playa-san-juan` | `zona-deportiva-playa-san-juan.html` |
| 29 | `/es/noticias/horario-bano-libre-piscinas-municipales-4` | `horario-bano-libre.html` |
| 30 | `/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes` | `alta-usuario.html` |

## Qué trae cada forma

- **La Guía** (`guia-deportes.html`): la vista que agrupa las 27 fichas por
  tipo (títulos en `field-name-title`, con el `<h2>` de taxonomía por
  bloque). Es el inventario que lista `sports facilities`.
- **Cada ficha** (`node-type-equipamientos`): `h1#page-title`,
  `field-equipamiento-tipo` (la taxonomía, uno o varios
  `field-item` con su `lineage-item`), `field-ubicacion-*` (tipo de vía,
  calle, número, CP y el enlace a la Guía Urbana con lat/lon),
  `field-equipamiento-horario` (el horario en texto, o el enlace a la
  noticia de horarios en las piscinas), `field-equipamiento-descripcion`
  (donde la mayoría de fichas escribe «Lugar y forma de reserva: En las
  oficinas de la Concejalía de Deportes») y `field-equipamiento-masinfo`.
- **La noticia de horarios** (`horario-bano-libre.html`,
  `node-type-noticias`): cuerpo en `field-name-field-noticia-contenido`,
  una instalación por `<h2>`, una piscina o espacio por `<h3>`, las líneas
  con días y franjas, los estados «CERRADA al baño libre» y las fechas de
  entrada en vigor «a partir del …» (el año lo da la propia página con su
  `og:updated_time` / «Última actualización», 2026).
- **El alta de usuario** (`alta-usuario.html`, `node-type-tramites`): la
  plataforma de gestiones (`https://w2.alicante.es/ciudadano/`, handoff),
  lo que permite, la exclusión de entidades deportivas, los 10 puntos de
  tramitación presencial y la documentación a presentar.
