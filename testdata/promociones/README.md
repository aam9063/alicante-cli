# Capturas de las promociones · VIV-03 (2026-12-14)

Cinco noticias del portal, leídas en origen el 2026-12-14 (una petición por
recurso, anónimas, espaciadas). Son las **evidencias** de la lista curada de
promociones: el Ayuntamiento no publica ficha ni campo de estado por promoción
(SPIKE-14), así que cada estado se sostiene en la noticia que lo dice, con su
fecha y su URL.

| Fichero | URL | Bytes | `article:published_time` |
|---|---|---|---|
| `porton-fin.html` | `…/es/noticias/alicante-termina-15-viviendas-alquiler-joven-del-porton-casco-antiguo` | 67 188 | 2025-12-15 |
| `porton-entrega.html` | `…/es/noticias/patronato-vivienda-da-10-primeras-llaves-viviendas-jovenes-porton` | 68 850 | 2026-04-01 |
| `san-gabriel.html` | `…/es/noticias/alicante-acelera-obras-14-viviendas-jovenes-san-gabriel-darlas-verano` | 69 697 | 2026-01-12 |
| `ceuta.html` | `…/es/noticias/alicante-construira-32-viviendas-sociales-calle-ceuta-35-millones` | 67 472 | 2025-03-13 |
| `rabasa.html` | `…/es/noticias/alicante-acoge-rabasa-promocion-viviendas-alquiler-asequible-del-plan-vive` | 67 181 | 2025-04-04 |

La columna Bytes mide el tamaño del fichero confirmado tal como está en el
repo, con el comentario de captura inyectado y el anonimizado ya aplicados
(`wc -c` sobre lo confirmado).

- **Comentario de captura inyectado**: primera línea
  `<!-- Captura VIV-03 (2026-12-14): <URL> (completa) -->`.
- **Anonimizado**: `scripts/scan_pii.sh` pasa limpio; el 900 del pie del portal
  va como `[[TELEFONO_OCULTO]]`.

## Cuerpo y fechas

El texto vive en `field-name-field-noticia-contenido` (no `field-name-body`) y
la fecha va **dentro del primer párrafo** («Alicante, 31 de marzo de 2026.» o
«Alicante, 13 de marzo de 2025.»); la de máquina está en
`article:published_time`. Las dos se sirven: la publicada en el texto y la del
meta, sin corregir una con la otra.

## Lo que dicen (lo que sostiene la lista curada)

- **El Portón (casco antiguo)**: 15 viviendas de alquiler joven terminadas
  (2025-12-15) y las **primeras 10 entregadas** el 31 de marzo de 2026.
- **San Gabriel**: 14 viviendas jóvenes **en obras** (2026-01-12).
- **Calle Ceuta (San Blas)**: 32 viviendas sociales **a concurso** (2025-03-13).
- **Plan Vive en Rabasa**: promoción de alquiler asequible **en obras**
  (2025-04-04).

## Lo que no publica

No hay página por promoción, ni campo de estado, ni listado consolidado: la
lista de promociones es **curada y versionada** en el repo, y cada estado lleva
su fecha y la URL de la noticia que lo dice (decisión del dueño, VIV-03).
