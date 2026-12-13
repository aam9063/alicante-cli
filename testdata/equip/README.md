# Captura de equipamientos · DIA-02 (2026-12-13)

Respuesta real de `www.alicante.es` del 13-12-2026, guardada tal como llegó
(los mismos bytes, salvo el anonimizado de abajo) para que el parser de
`internal/source/equip` se pruebe contra la forma que el portal sirve de
verdad.

- **Comentario de captura inyectado:** la primera línea
  `<!-- Captura DIA-02 (2026-12-13): <URL> (completa) -->` **no** viene del
  servidor. Va antes del `<!DOCTYPE html>` (HTML 5, Drupal 10).
- **Anonimizado:** lo juzga `scripts/scan_pii.sh` (pasa limpio). El correo de
  la biblioteca va como `[[CORREO_OCULTO]]` y sus dos teléfonos (el de la
  ficha y el 900 del pie del portal) como `[[TELEFONO_OCULTO]]`.

## Qué trae esta ficha

`equipamientos` es un tipo de contenido propio del portal (`node-type-equipamientos`).
La captura es la ficha de **Biblioteca Central Florida-Babel**, y sirve para
las dos cosas que DIA-02 necesita:

1. **Los campos de la ficha**, que es lo que sirve `places show`:
   `h1#page-title`, `field-name-field-equipamiento-tipo` (la línea de
   taxonomía, «Equipamientos culturales › Bibliotecas»),
   `field-name-field-ubicacion` (tipo de vía, calle, número, piso, CP y el
   enlace a la Guía Urbana con lat/lon dentro de la URL),
   `field-name-field-equipamiento-horario` (el horario **en texto**, por
   temporada y por sala), `field-name-field-contacto` (teléfono y correo),
   la descripción y el bloque lateral con el barrio (`field-distrito`) y la
   fecha de última actualización (`views-field-changed`).
2. **El inventario de su tipo**, que es lo que alimenta `places sync`: la
   propia ficha enlaza las **11 bibliotecas municipales** en su bloque de
   contenido relacionado. No hay listado en el portal (`/es/equipamientos` da
   404, `/es/directorio` es de departamentos, JSON:API deshabilitado y la
   búsqueda facetada solo devuelve 2 de 11), así que el inventario se
   descubre desde las fichas, respetando el `Crawl-delay: 10` del portal.
