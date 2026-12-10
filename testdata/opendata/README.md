# testdata/opendata — capturas de SPIKE-06 (Datos abiertos del Ayuntamiento de Alicante)

Origen: `datosabiertos.alicante.es`. Todas las capturas son de páginas **públicas y de solo
lectura**; ninguna petición pidió cuenta ni identificó a nadie.

## Estado de la fuente en el momento del spike (2026-12-10)

El portal **no fue alcanzable en vivo desde la máquina del spike**:

- `datosabiertos.alicante.es` resuelve (no es DNS comodín) a `194.179.69.55` (AAAA del
  resolver local, no del dominio).
- TCP a `194.179.69.55` puertos 80 y 443: **connect timeout** en todos los intentos
  (5 intentos espaciados entre 11:46 y 11:54 UTC del 2026-12-10, el último
  `curl --connect-timeout 25` → `Failed to connect ... Could not connect to server`).
- Contraste: `https://alicante.es/` respondió HTTP 301→200 en el mismo intervalo, así que
  la conexión general de la máquina funciona.
- `https://datos.gob.es/es/catalogo?q=alicante` (agregador nacional): página de reto
  anti-bot de Incapsula (`_Incapsula_Resource`), 212 B sin contenido. Anotado y se siguió
  con lo siguiente, sin reintento.

Por eso las capturas que siguen vienen de **instantáneas públicas del Wayback Machine**
(`web.archive.org`), con su fecha de instantánea. Ninguna se descargó dos veces.
User-Agent de todas las peticiones: `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.

## Capturas

| Fichero | URL original | Instantánea | Qué demuestra |
|---|---|---|---|
| `home-2019-07-21-extracto.txt` | `http://datosabiertos.alicante.es/` | 2019-07-21 06:57:58 | Página de portada del portal, menú (Datasets, Temas, Licencias…), búsqueda de conjuntos |
| `home-2024-11-06-extracto.txt` | `https://datosabiertos.alicante.es/` | 2024-11-06 21:13:59 | Plataforma: `<meta Generator content="Drupal 7">` y rutas `profiles/dkan/...` (DKAN sobre Drupal 7); enlaces a `?q=catalog.xml`, `?q=aviso-legal`, `?q=licencias`, `?q=search/type/dataset` |
| `aviso-legal-2024-07-25.txt` | `https://datosabiertos.alicante.es/?q=aviso-legal` | 2024-07-25 18:27:13 | Aviso legal: autorización de reutilización (Ley 37/2007, RD 1495/2011), condiciones generales, cita de fuente obligatoria |
| `licencias-2024-07-25.txt` | `https://datosabiertos.alicante.es/?q=licencias` | 2024-07-25 18:47:58 | Política de licencias del portal: CC BY 4.0 por defecto, CC BY-ND 4.0 con terceros, otras condiciones posibles |
| `group-espacios-urbanos-2020-08-03-extracto.txt` | `http://datosabiertos.alicante.es/?q=group/espacios-urbanos` | 2020-08-03 09:20:28 | Grupo «ESPACIOS URBANOS»: existe como grupo del portal, sin listado de conjuntos en la instantánea; menú de temas (Transportes… Urbanismo) idéntico al de 2019 |
| `cdx-index-2026-12-10.txt` | Índice CDX de `web.archive.org` para `datosabiertos.alicante.es` (consulta 2026-12-10) | — | Inventario completo de lo archivado: 7 páginas HTML y estáticos; **ninguna página de conjunto, ni API, ni recurso** |

Lo que **no** hay en estas capturas y por qué: `robots.txt`, listado real de conjuntos,
licencia por conjunto y ficheros de recursos (callejero, IBI/IVTM…) no están ni en el
portal vivo (inaccesible) ni en el archivo (nunca se capturaron). Ver
`docs/spikes/SPIKE-06-opendata.md` § «Lo que no se confirmó».

Observaciones de la sesión **sin captura guardada** (marcadas también en el informe):
los 5 intentos TCP espaciados del 2026-12-10 (connect timeout), la consulta
`archive.org/wayback/available` para `robots.txt` (sin instantáneas) y `?q=groups`
(solo fila en el CDX, sin instantánea bajada).
