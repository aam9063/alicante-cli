# Captura de los cortes de agua · DIA-04 (2026-12-13)

Respuesta real de `www.aguasdealicante.es/cortes-programados` del 13-12-2026
(Liferay 7, no Drupal), guardada tal como llegó salvo el anonimizado.

- **Comentario de captura inyectado:** la primera línea
  `<!-- Captura DIA-04 (2026-12-13): <URL> (completa) -->` **no** viene del
  servidor.
- **Anonimizado:** `scripts/scan_pii.sh` es el juez y pasa limpio. El teléfono
  de averías 24 h que publica la página va como `[[TELEFONO_OCULTO]]`, igual
  que un número que aparece en un script incrustado del propio portal.

## Qué trae la página — y qué no

El contenido visible es **un solo artículo de web-content** de Liferay
(`div.journal-content-article`, id 27011853, título «Cortes Programados
Links»), con tres cosas:

1. Una introducción: los cortes son interrupciones necesarias para mantener o
   reparar la red de distribución.
2. Un botón que lleva a **un dashboard externo de ArcGIS Online**
   (`https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a`),
   que es donde vive el detalle.
3. El teléfono de averías e incidencias, disponible 24 h los 365 días.

**No publica ni una calle, ni una fecha, ni una hora.** No hay tabla, ni
lista, ni RSS, ni JSON: el único dato por calle está en el dashboard de
ArcGIS, que es una aplicación y no una página. Por eso `water` es un
**handoff**: sirve el canal y el teléfono oficiales y dice en `meta.notice`
que el detalle por calle no lo publica esta web (decisión del dueño,
DIA-04 L2). El servicio de ArcGIS no se consume.

Cuidado al parsear: dentro del artículo hay un `<script>` del portal con
jQuery (`$(window).on("load", ...)`); el texto útil se lee de los párrafos,
no del bloque entero.
