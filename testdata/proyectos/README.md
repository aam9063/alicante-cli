# Capturas de SPIKE-URB-PROY · Proyectos de reglamentos y consultas públicas (SRC-PROY)

Capturas de la sección de gobierno abierto que cubre los proyectos normativos en
tramitación, recortadas igual que las de `testdata/oposiciones/` (línea
`<title>` + bloque `<main>` en `w3`; línea `<title>` + `block-system-main` en las
páginas del portal). Los teléfonos de contacto (el 900-6-cifras del pie
municipal y el 965-6-cifras de la Concejalía de Transparencia) van
enmascarados con `[[TELEFONO_OCULTO]]` y el correo de transparencia con
`[[CORREO_OCULTO]]`, porque el gate (`scripts/scan_pii.sh`) rechaza cualquier
cadena con forma de teléfono o correo, sea municipal o no.

- Fecha de captura: 11-12-2026 (una sola pasada; los tres repetidos están
  declarados en `peticiones-resumen.md`: dos 301 resueltos una vez y una
  repetición por un fallo de escritura local después de un 200 del servidor).
- User-Agent: `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- Una petición a la vez, pausa de 10 s entre peticiones.
- Un maestro del detalle: `docs/spikes/SPIKE-URB-PROY.md`.

## Contenido

| Ruta | Qué es | Petición |
|---|---|---|
| `listado/gobierno-abierto.html` | Portada del portal de gobierno abierto `https://www.alicante.es/es/gobierno-abierto` (menú de transparencia, datos de interés y últimas novedades; enlaza la sección de proyectos de reglamentos y ordenanzas) | `GET https://www.alicante.es/es/gobierno-abierto` |
| `listado/gobierno-abierto.links.json` | Los enlaces de transparencia y de novedades extraídos de la portada; la sección de relevancia jurídica que se siguió | derivado, sin red |
| `listado/proyectos-de-reglamentos-y-ordenanzas.html` | Página de la sección «Información de relevancia jurídica – Proyectos de reglamentos y ordenanzas»; enlaza el listado de `w3` | `GET https://www.alicante.es/es/gobierno-abierto/transparencia/informaci%C3%B3n-de-relevancia-jur%C3%ADdica/proyectos-de-reglamentos-y-ordenanzas` |
| `listado/iniciativas-normativas.html` | Listado `https://w3.alicante.es/ayuntamiento/iniciativas-normativas/`: 65 normas con su trámite completo (aprobadas y en tramitación), clases estructuradas (`list-group-item`, `asunto`, `aprobacion_inicial`, `exposicion_publica`, `aprobacion_definitiva`, `publicacion_bop`) | `GET https://w3.alicante.es/ayuntamiento/iniciativas-normativas/` |
| `listado/iniciativas-normativas.entries.json` | Las 65 entradas extraídas: sección (h2/h3), título, las cuatro fases con su enlace y su texto verbatim, y los documentos internos. Claves derivadas en inglés; los valores verbatim en español | derivado, sin red |
| `pdf/sgp-2018-e283-proteccion-animal.pdf` | Proyecto del Reglamento del Consejo Local de Protección Animal (item en tramitación desde 2018). **PDF escaneado, sin capa de texto** (791 KB) | `GET https://w3.alicante.es/ayuntamiento/iniciativas-normativas/descarga-documento.php?r=SGP&a=2018&e=283` |
| `pdf/sgp-2026-e113-estatutos-aldes.pdf` | Proyecto de modificación de los Estatutos de la Agencia Local de Desarrollo Económico y Social (23 páginas, capa de texto completa, artículos con forma `Art. N.`) | `GET https://w3.alicante.es/ayuntamiento/iniciativas-normativas/descarga-documento.php?r=SGP&a=2026&e=113` |
| `pdf/sgp-2026-e406-mercados.pdf` | Proyecto de modificación de la Ordenanza Municipal de Mercados (57 páginas, capa de texto completa) | `GET https://w3.alicante.es/ayuntamiento/iniciativas-normativas/descarga-documento.php?r=SGP&a=2026&e=406` |

## Lo que NO está

- **Ninguna página de «consultas públicas»**: la portada del portal no enlaza
  ninguna sección con ese nombre (el menú de relevancia jurídica lleva a
  «Proyectos de reglamentos y ordenanzas», y «consulta» solo aparece en el botón
  de los indicadores ITA). La exposición pública queda documentada fase a fase en
  el listado de iniciativas. Si alguna página hubiera mostrado alegaciones de
  personas, no se habría descargado (P-07); no hizo falta: no se llegó a ninguna.
- Las cuatro páginas históricas `anteriores/iniciativas20032007.php` …
  `iniciativas20152019.php`: enlazadas desde el listado, fuera del presupuesto de
  la captura (corporaciones 2003-2019).
- Los 121 PDF del BOP enlazados por las fases de exposición pública y publicación
  definitiva: viven en `www.dip-alicante.es` (host de la Diputación, fuera de los
  dos hosts del Ayuntamiento); para leerlos haría falta su propia fila legal
  (EXT-BOP).
- Los actas del Pleno enlazados por las fases de aprobación (`/ayuntamiento/plenos/descarga-documento.php?tipo=2…`): del dominio de la fuente de plenos
  (SRC-PLENO), no de esta.
