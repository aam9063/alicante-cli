# SPIKE-02 · Sede electrónica y portal municipal (10 de diciembre de 2026)

Tarea: `odd/tasks/SPIKE-02-sede.md`. Trabajo de campo con `curl`, User-Agent
`alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`, **una petición
a la vez por host**, sin reintentos y sin bucles. Todas las peticiones fueron GET
de lectura; no se envió ningún formulario, no se intentó identificación y no se
tocó `bpm.alicante.es` (queda para SPIKE-09 con el propietario).

Peticiones hechas: 8 a `sedeelectronica.alicante.es` y 13 a `www.alicante.es`
(reconteo sobre `testdata/sede/headers-resumen.txt`: 8 secciones del subdominio,
13 del portal). Capturas recortadas
y anonimizadas en `testdata/sede/` y `testdata/edictos/` (verificado con
`scripts/scan_pii.sh`).

## 1. Legal y robots (T1)

### `sedeelectronica.alicante.es`

| Recurso | Resultado |
|---|---|
| `/robots.txt` | **404 Not Found** (Apache; el subdominio no publica robots) |
| Aviso legal `/aviso_legal.php` | 200; titularidad del Ayuntamiento de Alicante; sin fecha de actualización visible; leído el 10-12-2026 |

El aviso de la sede es un aviso genérico de web (propiedad intelectual, cookies,
protección de datos con RGPD 2016/679) sin mención expresa de reutilización.

### `www.alicante.es`

| Recurso | Resultado |
|---|---|
| `/robots.txt` | 200, robots.txt por defecto de Drupal 7; `User-agent: *`, **`Crawl-delay: 10`**; `Last-Modified: Fri, 21 Apr 2023 11:01:02 GMT` |
| Aviso legal `/es/aviso-legal` | **404** (la ruta correcta es la de abajo) |
| Aviso legal `/es/contenidos/aviso-legal` | 200 (node/1265); «Última actualización: 30/03/2023»; leído el 10-12-2026 |

Dos datos de la fila legal:

- El aviso del portal **declara expresamente los dominios que cubre**:
  `www.alicante.es`, `www.alacant.es` y **`sedeelectronica.alicante.es`**. Un solo
  aviso legal ampara los dos hosts de este spike.
- Condiciones de uso del portal: reproducción libre «para fines no lucrativos por
  cualquier persona perteneciente a una institución de carácter educativo o
  investigador, siempre y cuando se cite la fuente»; otras entidades/empresas
  «deben solicitar el permiso escrito». Es más restrictivo que el marco general de
  la Ley 37/2007 de reutilización, y la fila de H-01 debe citar ambos (aviso del
  portal del 30/03/2023 + Ley 37/2007), con el aviso como condición concreta.

El `Crawl-delay: 10` del portal y la ausencia de `robots.txt` en la sede refuerzan
P-06: una petición a la vez y caché con TTL, sin rastreo.

## 2. RSS de edictos (T2) — confirmado

`https://sedeelectronica.alicante.es/rss/rss20/edictos.rss`

- **Codificación real:** HTTP `Content-Type: application/rss+xml; charset=iso-8859-1`
  **y** declaración XML `<?xml version="1.0" encoding="ISO-8859-1"?>` **y** bytes
  Latin-1 (la «ó» de «Electrónica» es 0xF3). La nota «ISO-8859-1 según
  alc-connect» de ARRANQUE §2.1 se confirma a los tres niveles. Finales de línea CRLF.
- **Metadatos de cabecera:** `Last-Modified: Thu, 10 Dec 2026 11:00:01 GMT` (regenera
  con reloj), `ETag`, `Content-Length: 65616`, sin `Cache-Control`.
- **Canal:** title «Sede Electrónica del Ayuntamiento de Alicante - Tablón de
  Anuncios y Edictos», link a `/edictos.php`, language `es-ES`, `ttl: 60`, bloque
  `<image>` con el banner RSS, `lastBuildDate` con hora.
- **Número de entradas:** **85 `<item>`** el 10-12-2026 (78 «Edictos Municipales» +
  7 «Edictos publicados por otros organismos»), **observado en vivo sin captura**
  (la captura guardada es un recorte de 10 items). Coincide con el «~80 entradas» de
  ARRANQUE §2.1.
- **Campos de cada item:** `title`, `description`, `link`, `pubDate`
  (`Thu, 10 Dec 2026 00:00:00 +0100`, a medianoche), `category` con
  `domain="sedeelectronica.alicante.es"`, `guid` con `isPermaLink="true"`
  idéntico al `link`. Sin campos Atom ni de contenido extendido.
- **Identidad del item:** `link`/`guid` =
  `https://sedeelectronica.alicante.es/documento_edicto.php?guid=<uuid>&externo=<0|1>`.
  `externo=0` municipales, `externo=1` otros organismos (los 7 items externos lo
  llevan). El identificador estable para P-07 (vigilancias solo guardan id + hash)
  es el `guid` completo, y el hash se toma sobre el `title` + `description` en bytes.
- **Categorías:** exactamente dos valores; el de «otros organismos» va siempre con
  `externo=1`.
- **`description`, dos formas fijas:**
  - municipal: «Edicto del Ayuntamiento de Alicante. En período de exposición
    pública desde el DD/MM/AAAA hasta el DD/MM/AAAA»
  - organismos: «Edicto publicado por: `<ORGANISMO>`. En período de exposición
    pública desde el DD/MM/AAAA hasta el DD/MM/AAAA»
  El `&` va escapado como `&amp;`.
- **De dónde sale el expediente:** **no hay campo dedicado**; el número de
  expediente, cuando el edicto lo lleva, va **dentro del `title`**. Ejemplos vistos
  hoy: `OVSA2026000361-189/26`, `MEJD2026000007`, `A01-2026000023`,
  `A01-2026000025`, `VPRI/2026/03/014/0008/00`, `OVAA2025000058`. Formas observadas:
  prefijo de área (OVSA, OVAA, A01, MEJD…) + año 2026 + correlativo, a veces con
  sufijo `-189/26`. Extraerlo con la regex de esa familia (y no una genérica) es lo
  menos frágil; lo demás del título es prosa.
- **Rango de fechas:** `pubDate` desde abril de 2026 hasta hoy; el tablón mantiene
  la ventana de exposición pública (los items «de otros organismos» exponen hasta
  marzo de 2027).
- **Lo que se puede extraer sin heurísticas frágiles:** todo menos el expediente:
  título, link/guid, categoría, pubDate, ventana desde/hasta con la fórmula fija de
  la description (regex de fecha DD/MM/AAAA anclada al literal «En período de
  exposición pública desde el … hasta el …»).

### Trampas del RSS

1. **ISO-8859-1**: cualquier parser debe respetar la declaración; leer como UTF-8
   rompe acentos y títulos.
2. **Títulos con erratas y duplicados del editor** («sexión» por «sesión»,
   «aproación», «correspondiente, correspondiente»): no corregir; el hash de P-07
   debe tomarse tal cual para no falsear la detección de cambios.
3. El expediente solo vive en el `title`; la `description` es plantilla.
4. 85 items hoy (observado en vivo sin captura), ~80 el 9-12-2026: el feed parece
   recortar a una ventana viva; el límite exacto no se confirmó (ver §9).

## 3. Catálogo de servicios (T3)

`https://sedeelectronica.alicante.es/servicios.php` — PHP propia, servida como
`text/html; charset=UTF-8`, 35 bloques.

Forma del HTML, regular y estructurada:

```html
<div class="epigrafe" id="epigrafe-padron-de-habitantes">
  <h3><a href="servicios.php#padron-de-habitantes" data-epigrafe="padron-de-habitantes">Padrón de habitantes</a></h3>
  <ul>
    <li class="tramite">
      <a href="https://www.alicante.es/es/node/1793" rel="external">Altas y modificaciones en el Padrón Municipal de Habitantes</a>
    </li>
    ...
  </ul>
</div>
```

- **Qué se extrae sin heurísticas frágiles:** las 35 categorías (`div.epigrafe` con
  `id="epigrafe-<slug>"` y `data-epigrafe` en el `h3`) y cada trámite
  (`li.tramite > a`, con su href). Nada de buscar en prosa.
- **Atención:** la mayoría de los href apuntan a **fichas de Drupal en
  `www.alicante.es/es/node/<id>`**; el catálogo es el índice, la ficha vive en el
  portal (§4). Unos pocos son enlaces directos:
  - Urbanismo: `https://bpm.alicante.es/OAC/TramitadorExt.jsp?useClave=true&texpcod=URBA&idioma=es`
    (única familia de enlaces a bpm en el catálogo; **no se tocó**).
  - «Otras solicitudes NO normalizadas»: instancia genérica en node/36887 y 21497.
  - «Solicitudes sin terminar»:
    `https://bpm.alicante.es/OAC/SegExpStandalone.jsp?idioma=es&useClave=true&_NODE=253`.
  - Carpeta ciudadana: `https://sedeelectronica.alicante.es/carpeta-ciudadana`.

## 4. Ficha de trámite (T3)

Ejemplo servido: `https://www.alicante.es/es/node/1793` → **301** →
`https://www.alicante.es/es/tramites/altas-y-cambios-domicilio-padron-municipal-habitantes`
(200; `Link:` con canonical y shortlink a node/1793; `X-Generator: Drupal 10`;
`X-Drupal-Cache: HIT`; `Cache-Control: public, max-age=3600`).

Forma: Drupal con campos estructurados (los nombres de clase son el contrato):

| Campo | Contenido en la ficha de empadronamiento |
|---|---|
| `field-tramite-descripcion` | texto con HTML de la descripción |
| `field-tramite-documentacion` | documentación a presentar |
| `field-tramite-con-certificado` | booleano: «Sí» (lista `field-type-list-boolean`) |
| `field-tramite-enlace` | `https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES03&useClave=true` («Acceso al trámite») |
| `field-tramite-lugarpresentacion` | entityreference a equipamientos (OAC Séneca, OAC Labradores…) |
| `field-enlace` | enlaces relacionados |

- **Se extrae todo sin heurísticas:** descripción, documentación, certificado,
  **código de tramitador** (`texpcod=ES03` para padrón; `URBA` para urbanismo),
  lugares de presentación.
- Coincide con ARRANQUE §2.1 (SRC-TRAMITES): «Descripción, documentación, lugares,
  enlace al tramitador `bpm.alicante.es/OAC/TramitadorExt.jsp?texpcod=...`».
- Trampa: el alias `/es/tramites/<slug>` y el `node/<id>` son la misma ficha; si se
  entra por el catálogo (node) se gasta una redirección 301 por trámite.

## 5. Días inhábiles (T3)

`https://sedeelectronica.alicante.es/inhabiles.php` — PHP propia, UTF-8, 7 KB.

Forma: prosa con lista:

```html
<ul>
<li><strong>1 de enero de 2026</strong>: AÑO NUEVO</li>
<li><strong>6 de enero de 2026</strong>: REYES</li>
...
</ul>
```

- Solo el año en curso (encabezado «Año 2026»); 14 festivos listados; la regla del
  propio texto: «se consideran días inhábiles **todos los sábados y domingos del
  año**, así como los indicados en el siguiente listado».
- Fundamentos citados en la página: Decreto 100/2025, de 1 de julio, del Consell
  (calendario laboral de la Comunitat Valenciana 2026) y acuerdo del Pleno
  11/2025, de 25 de septiembre de 2025.
- **Qué se extrae sin heurísticas frágiles:** el par `<li><strong><fecha en
  castellano></strong>: <nombre></li>` es estable; la fecha necesita un mapa de
  nombres de mes («1 de enero de 2026» → 2026-01-01) y, si se quiere valenciano,
  otro para `?idioma=ca`. Con el mapa y la regla de sábados/domingos el calendario
  sale completo. No hay atributos `data-` ni fechas ISO en el HTML: la conversión
  de fecha es el único paso no estructural.

## 6. Carpeta ciudadana (T4) — solo la URL de entrada

- **URL de entrada:** `https://sedeelectronica.alicante.es/carpeta-ciudadana`
  → **301** → `https://sedeelectronica.alicante.es/carpeta-ciudadana/` (200).
- La landing es informativa («¿Qué es la Carpeta Ciudadana?»: tributos,
  empadronamiento, multas, expedientes y registro) y pone el enlace de acceso
  **`identifica-clave.php`** («Acceder a la Carpeta Ciudadana», con referencia al
  certificado/DNIe y a los métodos de Cl@ve, más enlace externo a
  `https://clave.gob.es/clave_Home/clave.html`).
- Al llegar establece la cookie de sesión `CARPETA_SID` (`HttpOnly`, `Secure`,
  `SameSite=lax`).
- **No se siguió `identifica-clave.php` y no se intentó identificarse** (L2); la
  forma del handoff SAML/Cl@ve queda para el recorrido real de SPIKE-09.

## 7. Noticias y agenda (T5)

### Noticias

- **URL:** `https://www.alicante.es/es/noticias` (canonical node/1180;
  `X-Generator: Drupal 10`).
- **Forma:** vista Drupal `view-contenidos-filtro-expuesto-at` con filas

  ```html
  <div class="views-row views-row-N views-row-odd">
    <div class="views-row-inner">
      <img src="..." width="80" height="80" alt="..." />
      <h2><a href="/es/noticias/<slug>">Título</a></h2>
      <p class="field-content">Entradilla</p>
      <span class="views-field views-field-created fecha_publicacion"> Publicada el 10 Dic 2026 </span>
    </div>
  </div>
  ```

- **Paginación:** `/es/noticias?page=N`, N = 0…**117** (el pager anuncia 118
  páginas); la página 1 mostraba 103 filas (**observado en vivo sin captura**: el
  recorte guardado de `/es/noticias` conserva 32 filas, no la página entra). Además
  hay pestañas quicktabs
  (`?qt-tabs_noticias=0|1|2`: Destacadas, Más consultadas, Por temas) y un filtro
  expuesto por área temática (`field_area_tematica_tid`).
- **Feed:** la página enlaza `/noticias-destacadas.xml` → **301** →
  `https://www.alicante.es/es/noticias-destacadas.xml`, **78 items**, UTF-8, RSS
  Drupal: `title`, `link`, `description` (HTML incrustado escapado, con la imagen y
  la entrilla), `pubDate`, `dc:creator`, `guid` `isPermaLink="false"` con forma
  «`<nid> at https://www.alicante.es`» y `comments`. **No existe** `/es/noticias.xml`
  (**404**): para el flujo completo la vista paginada HTML es la única fuente; el
  feed cubre solo las destacadas.

### Agenda

- **URL:** `https://www.alicante.es/es/agenda` (canonical node/1337).
- **Forma:** **sin pager HTML**. La página compone la vista `view-agenda` en tres
  bloques (quicktabs): `block_agenda_hoy`, `block_agenda_semana` y
  `block_agenda_mes`, con los eventos agrupados por categoría (`<h2>Arte</h2>`,
  etc.) y cada evento como node teaser `node-agenda` con campos:
  - `field-agenda-fecha` → `<span class="date-display-start" content="2026-12-04T00:00:00+01:00">4 Dic 2026</span> hasta <span class="date-display-end" content="2027-04-11T00:00:00+02:00">11 Abr 2027</span>`
    (**fecha ISO-8601 legible por máquina en el atributo `content`**, además del
    texto en castellano),
  - `field-agenda-hora-inicio` / `field-agenda-hora-fin` (texto libre tipo « - 11:00 h»),
  - `field-agenda-descripcion` y enlace `/es/agenda/<slug>`.
- **Feed:** `https://www.alicante.es/es/agenda.xml` (301 desde `/agenda.xml`),
  **33 items**, mismo molde Drupal que el de destacadas; las fechas del evento NO
  van en campos del feed (quedan dentro del HTML escapado de `description`), así
  que para fechas la página HTML con `content="..."` es la fuente limpia.
- **Paginación de la agenda:** no observada (los bloques muestran hoy/semana/mes;
  el histórico no tiene pager en esta página).

## 8. Trampas encontradas

1. **Dos codificaciones en la misma casa:** el RSS de edictos es ISO-8859-1
   (declaración, cabecera y bytes) y todo el HTML (sede PHP y portal Drupal) es
   UTF-8. Un parser por fuente, no uno global.
2. **Sin `robots.txt` en la sede** (404) y `Crawl-delay: 10` en el portal: la
   cortesía la impone el portal, no la sede.
3. **Redirecciones 301 en cadena:** `node/<id>` → `/es/tramites/<slug>`,
   `/agenda.xml` → `/es/agenda.xml`, `/noticias-destacadas.xml` → `/es/...`,
   `/carpeta-ciudadana` → `/carpeta-ciudadana/`. Hay que fijar los alias finales
   para no gastar una redirección por petición.
4. **El expediente de edicto solo está en el `title`** del RSS, sin campo propio,
   y con familias de códigos distintas (OVSA/OVAA/A01/MEJD/VPRI…).
5. **Fechas en prosa en `inhabiles.php`** («1 de enero de 2026»): hace falta mapa
   de meses; sin fechas ISO en el HTML.
6. **Erratas y duplicados del editor en títulos del RSS** («sexión», «aproación»,
   «correspondiente, correspondiente»): el hash de P-07 debe tomarse sobre los
   bytes tal cual.
7. **Cookies en respuestas de lectura:** `cookiesession1` (portal, 1 año) y
   `device`/`device_type` en las respuestas MISS de Drupal; `CARPETA_SID` en la
   landing de la carpeta. Para lectura no hace falta reenviarlas; no conviene
   sostener sesiones.
8. **El catálogo de servicios enlaza a fichas de Drupal**, no al tramitador (salvo
   dos enlaces a bpm: urbanismo y solicitudes sin terminar). La ficha es la que
   lleva el `texpcod`.
9. **El feed de noticias solo cubre las destacadas** (78); el listado completo es
   HTML paginado (118 páginas).
10. `X-Robots-Tag: noindex` en las páginas 404 del portal: Drupal marca; no afecta
    a nuestra lectura.

## 9. Lo que no se confirmó

- El **calendario de regeneración del RSS** (`Last-Modified` con `:00:01` sugiere
  una tarea programada; el TTL real es desconocido).
- Si el feed de edictos **recorta a un máximo fijo** (85 hoy, ~80 el 9-12-2026) o a
  una ventana de exposición viva.
- Si `inhabiles.php` **publica años anteriores** (solo se vio «Año 2026»).
- La **paginación real de la agenda** más allá de los bloques hoy/semana/mes y del
  feed de 33 items.
- La **forma del handoff Cl@ve** (`identifica-clave.php` no se abrió, por regla).
- **`bpm.alicante.es`**: no tocado (SPIKE-09).
- Si el aviso legal tiene **variante valenciana** con contenido distinto
  (`?idioma=ca` no se pidió).
- Qué determina «destacadas» en el feed de noticias (bloque editorial del portal).

## 10. Lo que debería decir la fila de H-01

- **SRC-EDICTOS:** [V] confirmado el 10-12-2026: RSS 2.0 ISO-8859-1 con 85 items
  (observado en vivo sin captura; captura recortada de 10 items),
  dos categorías, guid = link al documento. Condiciones: P-07 (mostrar al vuelo,
  no indexar; vigilancias solo id + hash), atribución con `source_url` y
  `retrieved_at` (P-05).
- **SRC-SEDE:** catálogo (`/servicios.php`), ficha, `inhabiles.php` y carpeta
  ciudadana leídos en origen; aviso legal del portal del 30/03/2023 cubre el
  subdominio; `robots.txt` del subdominio ausente (404, 10-12-2026); la
  identificación queda fuera (Cl@ve solo handoff, SPIKE-09).
- **SRC-TRAMITES:** fichas de Drupal con campos estructurados confirmadas
  (node/1793); `robots.txt` del portal (21-04-2023, Crawl-delay 10); P-06.
- **SRC-NEWS:** noticias HTML paginado + feed de destacadas (78) y agenda con
  bloques y feed de 33; mismos avisos legales y robots.
- Marco legal: aviso legal de `www.alicante.es` (reutilización no lucrativa con
  cita de fuente) + Ley 37/2007; los edictos de notificación conservan su
  finalidad limitada (RGPD, LPAC art. 44).
- Decisión propuesta: **go** (solo lectura) para las cuatro filas; la firma sigue
  siendo del propietario.
