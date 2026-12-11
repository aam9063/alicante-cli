# Capturas de SPIKE-URB-PROY · Normativa urbanística (SRC-URB)

Capturas de la sección de normativa urbanística municipal, recortadas al igual
que las de `testdata/normativa/` (línea `<title>` + bloque de contenido hasta el
fin de la página) tal y como las devolvió cada servidor. Los teléfonos públicos
del pie municipal (el del aviso: 900 más 6 cifras, compacto y con grupos) van enmascarados
con `[[TELEFONO_OCULTO]]` y el correo de contacto del portal de gobierno abierto
con `[[CORREO_OCULTO]]`, porque el gate (`scripts/scan_pii.sh`) rechaza cualquier
cadena con forma de teléfono o correo, sea municipal o no.

- Fecha de captura: 11-12-2026 (una sola pasada; dos redirecciones 301 y un fallo
  de escritura local resueltos con una única repetición declarada cada uno;
  desglose en `peticiones-resumen.md`).
- User-Agent: `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- Una petición a la vez, pausa de 10 s entre peticiones (Crawl-delay de
  `www.alicante.es`; en `w3.alicante.es` no hay robots, la cortesía es nuestra).
- Un maestro del detalle: `docs/spikes/SPIKE-URB-PROY.md`.

## Contenido

| Ruta | Qué es | Petición |
|---|---|---|
| `listado/normativa-urbanistica-municipal.html` | Listado `https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal` (página de contenidos Drupal `node-contenidos-44439`): 33 fichas enlazadas en tres bloques (Ordenanzas 12, Instrucciones 14, Criterios interpretativos 7) | `GET https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal` |
| `listado/normativa-urbanistica-municipal.entries.json` | Las 33 entradas extraídas (sección, título, URL de ficha y anotación en texto plano: BOP/fecha o expediente URCI). Claves derivadas en inglés (`section`, `title`, `url`, `note`); los valores verbatim en español | derivado, sin red |
| `ficha/<slug>.html` | Ocho fichas Drupal `node-normativa` (la misma forma que SPIKE-03): un criterio con anexos, dos instrucciones, dos ordenanzas reguladoras, dos fiscales y las bases reguladoras | `GET https://www.alicante.es/es/normativa/<slug>` |
| `ficha/fichas.entries.json` | Los campos extraídos de las ocho fichas: `node_id`, título, `tipo` (niveles del lineage), `areas`, `servicio`, `ultima_actualizacion`, `descripcion`, `anexos` y `documentos` con su `length` | derivado, sin red |
| `pdf/criterio-interpretacion-areas-normativa-anterior.pdf` | PDF principal del criterio URCI2024000001 (4 páginas, capa de texto completa, con rótulo CSV de verificación en el pie de cada página) | `GET https://www.alicante.es/sites/default/files/documentos/202502/criterio-interpretacion-areas-normativa-anterior.pdf` |
| `pdf/ordenanza-impuesto-construcciones-instalaciones-y-obras.pdf` | Ordenanza fiscal ICIO (19 páginas, capa de texto completa) | `GET https://www.alicante.es/sites/default/files/documentos/202312/ordenanza-impuesto-construcciones-instalaciones-y-obras.pdf` |

## Lo que NO está

- El listado `w3.alicante.es/urbanismo/normativa/…` y su
  `descarga_documento.php?codigo=N` (los que nombra el ARRANQUE §2) **no se
  capturaron**: ninguna página leída enlaza esa sección; la portada de
  `w3.alicante.es` solo ofrece de urbanismo los visores de Plan General
  (`/urbanismo/pgmoa-1987`, `/urbanismo/pgou-1987`) y los registros. No se
  adivinó la URL (regla de la tarea). Detalle en SPIKE-URB-PROY §2.
- Los 8 fichas que quedan fuera de la muestra y los 31 PDF restantes de la
  sección: misma forma que los capturados; se bajarán con presupuesto propio
  cuando nazca URB-01.
