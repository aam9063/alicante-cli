# Capturas de las convocatorias · VIV-04 (2026-12-14)

Lectura en origen del 2026-12-14, una petición por recurso, anónima y
espaciada.

| Fichero | URL | Bytes | Tipo |
|---|---|---|---|
| `bono-noticia.html` | `https://www.alicante.es/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda` | 70 584 | `node-type-noticias` |
| `bases-bono-2026.pdf` | `https://www.alicante.es/sites/default/files/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf` | 130 153 | PDF |

- **Comentario de captura inyectado** en el HTML: la primera línea
  `<!-- Captura VIV-04 (2026-12-14): <URL> (completa) -->`.
- **Anonimizado**: `scripts/scan_pii.sh` pasa limpio; el 010 y el 900 del pie
  del portal van como `[[TELEFONO_OCULTO]]`.

## Qué publica la noticia

El cuerpo está en `field-name-field-noticia-contenido` (no `field-name-body`),
con la fecha en el primer párrafo. Publica las condiciones de la ayuda —contrato
de arrendamiento de un año mínimo, no habitaciones ni subarrendamientos,
incompatible con otras ayudas—, la **cuantía** («un máximo de 400 euros
mensuales con un máximo de 12 mensualidades en 2026, lo que permite recibir
hasta 4.800 euros por beneficiario») y el **plazo**: «del 14 de mayo de 2026 al
12 de junio de 2026 a través de la sede electrónica municipal mediante el
trámite específico habilitado».

## Lo que se sabe de BDNS (SPIKE-14, segunda mano)

La convocatoria municipal está en BDNS con código **904546**, órgano
«LOCAL ALICANTE/ALACANT AYUNTAMIENTO DE ALICANTE», registro 11/05/2026,
presupuesto **248 000,00 €**, concurrencia competitiva. El dato viene de una
página indexada (infosubvenciones es una SPA), pero el repositorio **ya tiene**
`internal/source/bdns` —cliente REST con filtro de emisor por
`nivel2 = ALICANTE` y `nivel3 = AYUNTAMIENTO DE ALICANTE`— así que se consulta
por ahí, no por la SPA.

## Lo que no publica

Ni la Generalitat (que publica su bono **por ejercicio**, no por municipio) ni
EVha ni el Registro de Vivienda tienen un listado público de convocatorias por
municipio: lo de Alicante sale de BDNS y de la web municipal.
