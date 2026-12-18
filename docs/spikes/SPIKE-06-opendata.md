# SPIKE-06 · Datos abiertos: API del portal, conjuntos y licencias

- **Fecha:** 2026-12-10
- **Alcance:** confirmar si `datosabiertos.alicante.es` expone API (CKAN/DKAN/ninguna),
  listar los conjuntos reales con su licencia tal cual aparece, y bajar dos recursos
  (callejero y uno fiscal) para documentar formato, codificación y columnas.
- **Reglas de la sesión:** solo lectura de ficheros públicos, nada que pida cuenta, una
  petición a la vez, User-Agent honesto `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`,
  sin bucles, y recorte de todo dato personal antes de guardar.
- **Marco de evidencia:** «confirmado con captura» = hay fichero en `testdata/opendata/`;
  «observado en la sesión, sin captura» = se comprobó en vivo y no dejó fichero guardado
  (se marca así donde aplique).

## Resultado en una línea

El portal es **DKAN sobre Drupal 7** (plataforma confirmada con HTML capturado; DKAN
incluye de fábrica una API compatible con CKAN v3), pero **el portal no fue alcanzable en
vivo desde esta máquina el día del spike** y el archivo público no conserva ni una sola
página de conjunto: **no se pudo listar el catálogo real, ni leer `robots.txt`, ni bajar
ningún recurso.** El spike sale **parcial** y deja pendiente una pasada en vivo.

## Estado de la fuente (bloqueo principal)

`datosabiertos.alicante.es` resuelve correctamente (no es DNS comodín: un subdominio
inventado no resuelve) a `194.179.69.55`. Desde la máquina del spike:

- TCP a `194.179.69.55` en los puertos 80 y 443: **connect timeout** en todos los intentos
  (5 intentos espaciados entre 11:46 y 11:54 UTC del 2026-12-10; el último,
  `curl -m 30 --connect-timeout 25`, acaba en `Failed to connect ... Could not connect to server`).
  **Observado en la sesión, sin captura.** Los cinco intentos espaciados a mano no son el
  bucle que prohíbe la regla: no hubo reintentos automatizados en corta sucesión, sino cinco
  comprobaciones manuales decididas una a una (cambiando de puerto y de timeout), separadas
  minutos entre sí, y se dejaron de repetir en cuanto el resultado fue uniforme y se pasó a
  la vía del archivo.
- Contraste de la misma ventana: `https://alicante.es/` respondió 301→200 y
  `https://www.alicante.es/robots.txt` 200, así que la conexión general funciona; el
  bloqueo es específico de ese host (o caído, o filtra por red de origen).
- `https://datos.gob.es/es/catalogo?q=alicante` (agregador nacional, vía alternativa para
  el catálogo): responde con un **reto anti-bot de Incapsula** (212 B, `_Incapsula_Resource`,
  `META robots noindex,nofollow`, sin contenido). Anotado y descartado: nada de fingir
  navegador ni rescriptar retos.

Se siguió con instantáneas públicas del Wayback Machine, cada una bajada una vez y
recortada; la capturas están en `testdata/opendata/` con su `README.md` que documenta
URL original, fecha de instantánea y qué demuestra cada una.

## 1. Aviso legal y `robots.txt` (con fecha)

- **Aviso legal — confirmado con captura del 2024-07-25 18:27:13**
  (`testdata/opendata/aviso-legal-2024-07-25.txt`, URL original
  `https://datosabiertos.alicante.es/?q=aviso-legal`). Resumen de lo que exige:
  - Autorización de reutilización comercial y no comercial bajo la Ley 37/2007 y el
    RD 1495/2011; condiciones permanentes referenciadas en `alicante.opendata.es/avisolegal`.
  - Prohibido desnaturalizar el sentido de la información.
  - Cita de fuente obligatoria, literal: «Origen de los datos: Ayuntamiento de Alicante».
  - Mencionar la fecha de última actualización si el documento original la lleva.
  - Conservar los metadatos de fecha y condiciones de reutilización.
  - No insinuar que el Ayuntamiento patrocina la reutilización.
- **`robots.txt` de `datosabiertos.alicante.es` — NO confirmado.** El portal en vivo no
  responde (connect timeout) y el archivo no capturó nunca ese fichero (consulta a
  `archive.org/wayback/available`, sin instantáneas; **observada en la sesión, sin captura**).
  Para cuando haya pasada en vivo:
  el fichero es la primera petición y se archiva junto a estas capturas.

## 2. ¿Expone API el portal? (CKAN / DKAN / ninguna)

- **Plataforma confirmada: DKAN (Drupal Data Catalog App) sobre Drupal 7.** Evidencia, del
  HTML de portada capturado el **2024-11-06 21:13:59**
  (`testdata/opendata/home-2024-11-06-extracto.txt`):
  - `<meta name="Generator" content="Drupal 7 (http://drupal.org)" />`.
  - Más de 30 rutas servidas bajo `profiles/dkan/...`, entre ellas los módulos propios de
    DKAN: `profiles/dkan/modules/dkan/dkan_dataset/...`,
    `dkan_harvest/modules/dkan_harvest_dashboard/...`, `dkan_data_story`, `dkan_topics`,
    `dkan_plugins`, y el tema `nuboot_radix` de DKAN.
- Lo que esto implica para la API: DKAN distribuye de fábrica una **API compatible con
  CKAN v3** (módulo `ckan_api`, rutas `/api/3/action/<endpoint>`), y su módulo de catálogo
  DCAT sirve un `catalog.xml`. La propia portada del portal enlaza
  `https://datosabiertos.alicante.es/?q=catalog.xml`.
- **Respuesta real de las rutas candidatas — NO confirmada.** Las tres rutas de la tarea
  (`/api/3/action/package_list`, `/api/`, `/jsonapi`) no respondieron en vivo (host
  inaccesible) y el archivo no capturó ninguna respuesta de API. Quedan como hipótesis
  fuertes (el software es DKAN), no como hecho:
  - `/api/3/action/package_list` → probable lista de conjuntos si el módulo CKAN API está activo.
  - `/api/` → probable envoltorio de la misma API.
  - `/jsonapi` → improbable: JSON API es de Drupal 8+, este portal es Drupal 7.
  - `?q=catalog.xml` → probable catálogo DCAT completo, alternativa si la API CKAN está
    desactivada.
- La verificación en vivo, cuando el host responda, es una petición por ruta con el mismo
  User-Agent y `--json` de comparación contra los esquemas del proyecto.

## 3. Conjuntos reales: título, formato y licencia tal cual aparece

**No confirmado: ni el número ni la lista.** El catálogo no se pudo leer en vivo y el
archivo público no conserva ninguna página de conjunto: el índice CDX del Wayback Machine
(consulta del 2026-12-10, `testdata/opendata/cdx-index-2026-12-10.txt`) lista todo lo
archivado bajo el dominio y son solo **7 páginas HTML de navegación** (portada, about,
aviso-legal, licencias, normativa, groups, un group) más estáticos del tema — cero
páginas de dataset, cero recursos, cero API. El índice CDX tampoco registra ninguna
instantánea de `?q=search/type/dataset` ni de `?q=catalog.xml`: eso solo demuestra que
nunca se archivaron, no una respuesta 404 del portal; de hecho, la portada 2024 enlaza
`?q=search/type/dataset` como enlace del portal (y `?q=catalog.xml` como URL absoluta
del catálogo DCAT). El agregador nacional (datos.gob.es), única
vía alternativa, está detrás del anti-bot de Incapsula.

Lo único que se puede afirmar del **conjunto de conjuntos** es lo estructural:

- Temas del menú (captura 2019-07-21): Transportes, Educación, Economía, Salud, Seguridad
  y Urbanismo. La portada 2024-11-06 no muestra el menú de temas y ninguna captura
  menciona «Vivienda».
- Etiquetas enlazadas en portada (captura 2024-11-06): `ayuntamiento-42`, `espacios-32`,
  `recaudación-43` («recaudación» apunta a conjuntos fiscales, coherente con SRC-OPEN).
- Grupos: el CDX registra `?q=groups` (instantánea 2019-10-14) y `?q=group/espacios-urbanos`
  (instantánea 2020-08-03). Esta última está capturada
  (`testdata/opendata/group-espacios-urbanos-2020-08-03-extracto.txt`): grupo «ESPACIOS
  URBANOS», sin listado de conjuntos en la instantánea. De `?q=groups` no hay captura
  guardada, solo la fila del CDX.
- Formatos que el buscador del portal filtra («filtros por etiquetas, grupos, formatos»,
  captura 2019-07-21) — los formatos concretos del catálogo no se pudieron leer.

## 4. Licencias

**Por conjunto: no confirmado** (mismo bloqueo que §3). Lo que sí quedó documentado es la
**política de licencias del portal**, captura del **2024-07-25 18:47:58**
(`testdata/opendata/licencias-2024-07-25.txt`, URL original `?q=licencias`):

- La mayoría de los conjuntos se publican bajo **«Creative Commons - Attribution
  (CC-BY 4.0)»** (literal del portal), con uso comercial y no comercial, obras derivadas
  y obligación de mencionar la autoría del Ayuntamiento de Alicante.
- Los conjuntos con **participación de terceros** se publican bajo **«Creative Commons -
  Attribution - SinObraDerivada (CC BY-ND 4.0)»** (literal del portal).
- El Ayuntamiento se reserva publicar conjuntos bajo **otras condiciones específicas**
  (art. 7 de la Ley 37/2007, con posible contraprestación económica).
- Coherente con SRC-OPEN: «licencias mezcladas (ODbL, CC BY, sin especificar)». **ODbL y
  «sin especificar» no se vieron por ninguna vía** — la página de licencias no los
  menciona y el catálogo por conjunto no fue accesible. Quedan como pendiente de
  verificación, no como confirmados ni descartados.

## 5. Recursos inspeccionados (callejero y conjunto fiscal)

**No inspeccionados: nada se pudo bajar.** El callejero oficial (CSV/XLS) y un conjunto
fiscal (IBI/IVTM/IAE/vados/veladores) exigían el catálogo y los ficheros del portal, que
no responden en vivo y no están en el archivo. Formato, codificación y columnas quedan
sin documentar. Cuando el host responda: bajar cada fichero **una vez**, recortar a las
primeras filas antes de guardar (los ficheros fiscales pueden traer titulares de recibos
con nombre y DNI: filtro de columnas personales obligatorio antes de comitear) y
registrar encoding según BOM/`file`, cabeceras de la primera fila y separador.

## Lo que no se confirmó

1. **`robots.txt` del portal** — sin acceso en vivo ni captura archivada.
2. **Respuestas reales de las rutas API candidatas** (`/api/3/action/package_list`,
   `/api/`, `/jsonapi`) — solo hipótesis basada en el software (DKAN).
3. **Número y lista de conjuntos reales** — catálogo ilegible por las dos vías (viva y
   archivo; agregador nacional tras anti-bot).
4. **Licencia tal cual aparece de cada conjunto** — solo la política general del portal.
5. **Formatos y codificaciones de los recursos** del callejero y de los conjuntos fiscales.
6. **Si el portal sigue existiendo en la URL histórica** — el DNS sigue resuelto, pero el
   host no respondió en toda la ventana del spike; podría estar caído, migrado o filtrando
   redes. Un intento desde otra red (o en otra fecha) es lo que falta, y la fila de
   `docs/sources.md#opendata` debe firmarse solo con esa pasada en vivo.

## Siguientes pasos (mínimos para cerrar el spike)

1. Repetir el bloque de peticiones en vivo (una a la vez, mismo User-Agent) desde una red
   donde el host conteste: `robots.txt`, las 4 rutas API candidatas, `?q=search/type/dataset`
   y `?q=catalog.xml`.
2. Con el catálogo: tabla de conjuntos con título, formato y **licencia literal** (marcando
   los que no la especifiquen) para la futura fila de `docs/sources.md`.
3. Bajar callejero y un conjunto fiscal (una vez cada uno, recortados y sin datos
   personales) y documentar formato, encoding y columnas.

## Capturas

En `testdata/opendata/` (ver el `README.md` del directorio): portada 2019 y 2024,
aviso legal 2024, licencias 2024, grupo espacios-urbanos 2020 e índice CDX. Todas son de
páginas públicas, sin datos
personales; `scripts/scan_pii.sh` del gate debe salir limpio sobre ellas.
