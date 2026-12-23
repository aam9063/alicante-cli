# Fuentes de datos (`docs/sources.md`)

Este documento es el **resultado de los SPIKE** (`docs/spikes/*.md`): para cada fuente,
la URL, el formato, las cabeceras y codificaciones observadas, las capturas que hay en
`testdata/<fuente>/`, la frescura/caché documentada en `docs/feature-map.md` y lo que la
fuente **no publica o está bloqueado**. ARRANQUE §8.3 lo define como «resultado de los
SPIKE: URL, formato, cabeceras, ejemplos».

Reglas de este documento:

- Todo lo aquí escrito sale del repositorio: filas de `docs/legal.md`, `docs/feature-map.md`,
  `docs/spikes/*.md` y los ficheros reales de `testdata/`. **Nada inventado**: lo que el
  repositorio no registra se dice «no registrado» o «pendiente».
- No sustituye a `docs/legal.md`: la condición legal vigente de cada fuente es su fila allí
  (decisión `go` / `go condicionado` / `no-go` y firma del responsable). Antes de tocar una
  fuente, lee su sección aquí **y** su fila en `docs/legal.md` (AGENTS §4).
- Las fechas de captura son las que el repositorio declara (spikes, filas legales, README de
  `testdata/`); donde no hay fecha registrada, no se indica.
- Los ficheros de `testdata/` son capturas reales recortadas y anonimizadas
  (`scripts/scan_pii.sh`); los nombres de personas y datos personales van con tokens
  (`[[TELEFONO_OCULTO]]`, `[[CORREO_OCULTO]]`, …) o no se capturaron.
- Cuando la fuente no publica un dato, el CLI lo declara en `meta.notice`: nunca se rellena.

---

## Servicios municipales propios

### SRC-CITA · Cita previa (`citaprevia.alicante.es/citaprevia/`)

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** `https://citaprevia.alicante.es/citaprevia/` con API JSON anónima en `/citaprevia/api`:
  `servicio`, `cola?idServicio=`, `tipos-documento`, `citas-disponibles?idServicio&idCola&fecha`,
  `crear-cita-previa`, `consultar-cita-previa`, `cancelar-cita-previa`.
- **Formato:** app Angular con API JSON; 18 áreas; sin endpoint de días (se pregunta día a día);
  algunas colas son solo por teléfono (`colaRestringida`); la cita se identifica con código + documento.
- **Robots/cabeceras:** `citaprevia.alicante.es` **no publica `robots.txt`** (404, 10-12-2026,
  SPIKE-01); `www.alicante.es` tiene robots Drupal estándar con `Crawl-delay: 10`, nada sobre
  `/citaprevia`. Cabeceras capturadas en `testdata/cita/headers-resumen.txt`; sin límites ni
  cabeceras de límite publicadas por el servidor (la cortesía la marca el código).
- **Capturas:** `testdata/cita/`: `servicio.json` (4 áreas), `cola.json` (R íntegra), `cola-Y.json`
  (Y íntegra, teléfonos y correos sustituidos), `citas-disponibles-2026-12-11.json` (día vacío:
  200 con `[]`), `headers-resumen.txt`, `chunk-QQCODXCQ.js`, `chunk-BGAE7MYP-excerpt.js` (SPIKE-01, 10-12-2026).
- **Caché:** 24 h en proceso (áreas y gestiones) y 2 min (huecos); cortesía de 2 min por gestión y día
  (`--refresh` reconsulta a propósito).
- **No publica / pendiente:** escritura (crear/anular) y `consultar-cita-previa` sin verificar en
  servidor. **Nunca** se envía una petición de escritura al servidor real salvo petición de la
  persona con `--confirm`.
- **Estado legal:** `go condicionado` (fila firmada el 2026-12-11; aviso legal del portal y Ley
  37/2007 leídos en origen). Evidencia: SPIKE-01 y `docs/legal.md` fila SRC-CITA.

### SRC-SEDE · Sede electrónica (`sedeelectronica.alicante.es`)

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** catálogo `/servicios.php` (35 epígrafes), fichas de trámite en Drupal
  (`/es/node/…`, ejemplo node/1793 empadronamiento), carpeta ciudadana `/carpeta-ciudadana/`
  (handoff Cl@ve vía SAML), días inhábiles `/inhabiles.php`.
- **Formato:** PHP propia (catálogo, `h3[data-epigrafe]` con `div.epigrafe`) y HTML Drupal en fichas.
- **Robots/cabeceras:** `sedeelectronica.alicante.es` **no publica `robots.txt`** (404, 10-12-2026,
  SPIKE-02); el aviso legal del portal declara expresamente que cubre este subdominio.
- **Capturas:** `testdata/sede/`: `servicios.html` (catálogo recortado, 5 de 35 epígrafes),
  `ficha-tramite-empadronamiento.html`, `carpeta-ciudadana.html`, `inhabiles.html`, `noticias.html`,
  `noticias-destacadas.xml`, `agenda.html`, `agenda.xml`, `aviso-legal-portal.html` (SPIKE-02, 10-12-2026).
- **Caché:** 7 días en proceso para carpeta (`sede-carpeta`) e inhábiles (`sede-inhabiles`);
  24 h para el catálogo de trámites (`tramites`); sin caché persistente.
- **No publica / pendiente:** identificación (Cl@ve) fuera de alcance: solo handoff (P-10); su forma
  queda para SPIKE-09.
- **Estado legal:** `go condicionado` (firmada el 2026-12-11). Evidencia: SPIKE-02 y fila SRC-SEDE.

### SRC-EDICTOS · Tablón de anuncios y edictos

- **Publicador:** Ayuntamiento de Alicante (sede electrónica).
- **URLs:** feed `https://sedeelectronica.alicante.es/rss/rss20/edictos.rss`.
- **Formato/codificación:** RSS 2.0, **ISO-8859-1 a tres niveles** (cabecera HTTP, declaración XML y
  bytes): el parser respeta la declaración; líneas con CRLF. 85 items observados (10-12-2026, SPIKE-02).
- **Robots:** mismo estado de la sede (404, sin robots).
- **Capturas:** `testdata/edictos/edictos.rss` (10 items) y capturas relacionadas en `testdata/sede/`.
- **Caché:** TTL 15 min en proceso; **sin caché persistente para edictos**: P-07 prohíbe guardar
  cuerpos con nombres de terceros (las vigilancias solo guardan identificador y hash).
- **No publica / pendiente:** los edictos de notificación llevan datos de terceros: se muestran al
  vuelo, **no se indexan ni se guardan** (P-07; RGPD, LPAC art. 44).
- **Estado legal:** `go condicionado` (firmada el 2026-12-11). Evidencia: SPIKE-02, fila SRC-EDICTOS.

### SRC-TRAMITES · Fichas de trámite en `www.alicante.es`

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** catálogo `https://sedeelectronica.alicante.es/servicios.php`; fichas en
  `www.alicante.es` (Drupal; ejemplo node/1793).
- **Formato:** HTML Drupal con campos estructurados (`field-tramite-*`), confirmado en SPIKE-02.
- **Robots/cabeceras:** `www.alicante.es`: robots Drupal estándar del 21-04-2023 con
  `Crawl-delay: 10` (consultado el 10-12-2026, SPIKE-02).
- **Capturas:** `testdata/sede/servicios.html` y `testdata/sede/ficha-tramite-empadronamiento.html`.
- **Caché:** 24 h en proceso (catálogo y fichas, namespaces `tramites` y `tramites-ficha`);
  sin caché persistente.
- **No publica / pendiente:** nada registrado como bloqueado; las fichas que piden identificación
  no se recorren (sede, SPIKE-09).
- **Estado legal:** `go condicionado` (firmada el 2026-12-11). Evidencia: SPIKE-02, fila SRC-TRAMITES.

### SRC-BPM · Tramitador online (`bpm.alicante.es/OAC/TramitadorExt.jsp`)

- **Publicador:** Ayuntamiento de Alicante (sede, tramitador OAC).
- **URLs:** entrada `https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true`
  (trámite ES02, certificado de empadronamiento); sin sesión redirige directamente a la identificación
  (Cl@ve / AutoFirma), sin pantalla intermedia en `bpm`; ya autenticado, la URL queda en
  `bpm.alicante.es/OAC/TramitadorExt.jsp` con un token de sesión en el parámetro `h`, que no se
  guarda ni se documenta. Sesiones en vivo, sin caché.
- **Formato:** aplicación GWT en el dominio `bpm.alicante.es`. Recorrido real del propietario con
  certificado digital el 2026-12-21 (TRAMITA-05, sin datos personales): pantalla «Certificado de
  empadronamiento (Principal) - Generar documento : Seleccionar tipo de Certificado», con el select
  `ES02TIPO` (`INDIVIDUAL`, `INDIVIDUAL HISTÓRICO`, `COLECTIVO NOMBRE`, `COLECTIVO NÚMERO`),
  los campos del trámite `ES02TIDO`, `ES02PROC`, `ES02CHKV`, `ES02CORR`, `ES02DERT`, `ES02IDI`,
  `ES02DERV` (e internos `AUD_ACCIO`, `CLAU`, `ROL`, `USER`, `VALORSINICIALS`) y los botones GWT
  `Retroceder`, `Cerrar`, `Guardar` y `Siguiente`
  (`PanellJVariable_botoRetrocedir/Cancelar/Guardar/Aceptar`); el propietario eligió
  `INDIVIDUAL`. Sigue «… : Confeccionar Documento» con el mensaje «Se está generando el documento.
  Espere por favor.» y la fase «… : Firma con sello de órgano» («Firmado 0 de 1» con botón
  `Siguiente`). Tras pulsar `Siguiente` aparece el PDF (justificante) y el `Siguiente` siguiente
  devuelve el tramitador a «Seleccionar tipo de Certificado».
- **No observado en el recorrido del 2026-12-21:** no hubo pago (no se pidió); no se recorrió Cl@ve
  (la identificación fue con certificado digital); la pantalla de identificación no se leyó (fuera
  de identificación solo se observaron URL, dominios, campos, botones y fases).
- **Robots/cabeceras:** `https://bpm.alicante.es/robots.txt` responde **404** (consultado el
  2026-12-21): no publica reglas de rastreo. El aviso legal del portal
  `https://www.alicante.es/es/contenidos/aviso-legal` (30-03-2023) declara dominios
  `www.alicante.es`, `www.alacant.es` y `sedeelectronica.alicante.es` y **no menciona
  `bpm.alicante.es`**; el tramitador no muestra enlace ni texto de aviso legal.
- **Capturas:** ninguna todavía; `testdata/tramitar/` son fixtures sintéticos escritos a mano para
  `make browser-e2e` (no capturas de la sede) y el recorrido del 2026-12-21 no dejó capturas (la
  pantalla de identificación no se leyó).
- **Caché:** sin caché; hoy `do list` y `do plan` se sirven del catálogo local
  (`internal/tramitar/catalog/`, sin red), que tras el recorrido del 2026-12-21 lleva tres
  trámites: los dos de Deportes (SRC-DEP-PLAT) y el certificado de empadronamiento (SRC-BPM).
- **No publica / bloqueado:** modo `tramitar` con salvaguardas en código (P-13): en dominios de
  identificación no se lee, no se escribe ni se captura; presentar sin confirm es código 2; fuera
  de la sede, fase `outside`; la URL de conexión no sale en la salida. La política clasifica como
  identificación toda ruta de `bpm.alicante.es` salvo `/OAC/TramitadorExt.jsp` con el parámetro
  `h` no vacío (la página autenticada observada, sede solo si el trámite declara el host); la fase
  «Firma con sello de órgano» («Firmado N de M») se detecta por esos marcadores y en ella la CLI
  no pulsa ningún botón, tampoco `Siguiente`. El tramitador no publica aviso legal propio ni
  reglas de rastreo, y el aviso legal del portal no lista su dominio.
- **Estado legal:** `go condicionado`, fila firmada el 2026-12-11 con anotación de la lectura en
  origen del 2026-12-21 (aviso legal del portal y `robots.txt` 404). Evidencia: fila SRC-BPM.

### SRC-NORMA · Normativa municipal

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** portada `https://www.alicante.es/es/normativa` (154 normas, un único listado Drupal sin
  paginación), 20 filtros por área `/es/normativa/<área>`, fichas `/es/normativa/<slug>` y PDF en
  `/sites/default/files/documentos/…` (con alias `/es/file/<nombre>`).
- **Formato:** HTML Drupal (grupos `h3.lineage-item` de dos niveles, teasers `li > div[about]`,
  campos `field-normativa-tipo`, `field-normativa-documento`) + PDF. Recuento real por tipo y área
  en SPIKE-03 §2 (la unión de los 20 filtros es exactamente el corpus de 154).
- **Robots/cabeceras:** robots 200 (10-12-2026, SPIKE-03 §1), `Crawl-delay: 10`, **no bloquea**
  `/es/normativa`, las fichas ni los PDF. 48 recursos en 50 peticiones, cero 403/429.
- **Capturas:** `testdata/normativa/`: `listado/` (portada + 20 áreas con `*.entries.json`),
  `ficha.*.html` (15 fichas), `robots.txt`, `aviso-legal.html`, `pdf/` (10 PDF con hashes en su
  README), `extraccion/` (métricas y muestras Go/pdftotext), `peticiones-resumen.md` (SPIKE-03, 10-12-2026).
- **Caché:** 24 h en proceso (namespace `normativa-listado`); `regs sync` respeta el
  `Crawl-delay: 10` (una primera pasada tarda minutos; incrementales por `sha256`).
- **No publica / pendiente:** la referencia de publicación (BOP), la aprobación (órgano y fecha),
  los artículos y las cuotas **solo viven dentro del PDF** (SPIKE-03 §3): sin ella,
  `bulletin: null` y `unverified_publication: true`. La portada y las áreas no llevan fechas
  (`--year`/`--since`/`--until` no pueden filtrar). Un PDF escaneado (decreto de estancias
  diurnas) sale `extraction_quality: none`; el Go pierde en silencio la página 1 de
  `tasa-residuos.pdf`. Motor de extracción por capas: `pdftotext` si está (preferente), Go puro
  como reserva (`internal/pdftext`).
- **Estado legal:** `go` (única fila municipal con decisión `go`; aviso legal y robots confirmados
  con capturas). Evidencia: SPIKE-03, fila SRC-NORMA.

### SRC-URB · Normativa urbanística

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** `https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal` (página de
  contenidos Drupal, node-contenidos-44439, campo `field-name-body`).
- **Formato:** página de contenidos, no una vista: tres bloques `h2` con **33 fichas únicas**
  (Ordenanzas 12, Instrucciones 14, Criterios interpretativos 7, cada uno con su expediente
  `URCI…`); las anotaciones oficiales (BOP y fecha, «Entra en vigor…», expediente) van en texto
  plano tras el enlace, no estructuradas.
- **Robots/cabeceras:** `www.alicante.es` con `Crawl-delay: 10`; los PDF viven en
  `www.alicante.es/sites/default/files/documentos/…` (SPIKE-URB-PROY, 23 peticiones / 20 recursos,
  cero 403/429).
- **Capturas:** `testdata/urbanismo/`: `listado/` con `entries.json`, 8 fichas con
  `fichas.entries.json`, 2 PDF, `peticiones-resumen.md` (SPIKE-URB-PROY, 11-12-2026).
- **Caché:** 24 h (feature-map).
- **No publica / pendiente:** la sección `w3.alicante.es/urbanismo/normativa/descarga_documento.php`
  que nombra ARRANQUE §2 **no se encontró enlazada** en ninguna página leída; no se adivinó la URL.
  El listado no tiene páginas de área ni fechas; sin BOP en la fuente: cada fila sale
  `unverified_publication: true` y el enlace al PDF oficial va en la ficha.
- **Estado legal:** `go condicionado` (el código comparte el paquete `internal/source/normativa/`).
  Evidencia: SPIKE-URB-PROY, fila SRC-URB.

### SRC-PROY · Proyectos de reglamentos y consultas públicas

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** camino `www.alicante.es/es/gobierno-abierto` → página puente «Proyectos de reglamentos
  y ordenanzas» → `https://w3.alicante.es/ayuntamiento/iniciativas-normativas/` (una sola página sin
  paginación con las **65 iniciativas** desde el ROP vigente: 1 reglamento orgánico + 28 ordenanzas
  y reglamentos + 33 fiscales aprobados + 3 en tramitación).
- **Formato:** HTML (secciones `h2`/`h3`); entradas extraídas en
  `testdata/proyectos/listado/iniciativas-normativas.entries.json`; fases mapeadas al vocabulario
  de ARRANQUE §4 (`consulta_previa`, `exposicion_publica`, `aprobacion_inicial`,
  `aprobacion_definitiva`).
- **Robots/cabeceras:** `w3.alicante.es` **no publica `robots.txt`** (404, SPIKE-04): la cortesía
  la impone el código.
- **Capturas:** `testdata/proyectos/`: portada de gobierno abierto, página puente, listado de
  iniciativas y `pdf/` (los 3 documentos de proyecto) (SPIKE-URB-PROY, 11-12-2026).
- **Caché:** 1 h en proceso (namespace `normativa-proyectos`).
- **No publica / pendiente:** no existe sección de «consultas públicas» enlazada en la portada
  (la exposición pública vive fase a fase dentro del listado); cuatro páginas históricas por
  corporación (`anteriores/iniciativas2003…`) no capturadas; una fila sin fases se cuenta y se
  deja fuera con aviso; una fecha incoherente de la fuente se reproduce tal cual (P-04).
- **Estado legal:** `go condicionado`. Evidencia: SPIKE-URB-PROY, fila SRC-PROY.

### SRC-OPO · Oposiciones (`w3.alicante.es/rrhh/oposiciones/`)

- **Publicador:** Ayuntamiento de Alicante (RRHH).
- **URLs:** `https://w3.alicante.es/rrhh/oposiciones/`.
- **Formato:** HTML de `w3`; lista **sin paginación con 126 entradas**, clave de convocatoria
  `(anyo, nconv, idconv)`; trampa conocida: las cabeceras de sección no casan con sus entradas
  (formato, no legal).
- **Robots/cabeceras:** `w3.alicante.es` **no publica `robots.txt`** (404, 10-12-2026, SPIKE-04);
  `www.alicante.es` con `Crawl-delay: 10`.
- **Capturas:** `testdata/oposiciones/`: listado completo de 126 tarjetas con entradas derivadas,
  8 fichas, índice de una lista de admitidos sin nombres, robots y aviso legal (SPIKE-04, 10-12-2026).
- **Caché:** 1 h en proceso; sin caché persistente todavía.
- **No publica / bloqueado:** las páginas de listas provisionales y definitivas de admitidos y
  excluidos llevan nombres y documentos de personas: **no se descargan ni se indexan** (P-07).
- **Estado legal:** `go condicionado` (Ley 37/2007 leída en origen el 2026-12-11). Evidencia:
  SPIKE-04, fila SRC-OPO.

### SRC-BOLSAS · Empleo temporal y bolsas

- **Publicador:** Ayuntamiento de Alicante (RRHH).
- **URLs:** página municipal `https://www.alicante.es/es/contenidos/empleo-temporal-ayuntamiento`
  y ficha `https://w3.alicante.es/rrhh/bolsas/bolsa.php`.
- **Formato:** HTML de `w3`; listado con bolsas activas y ficha.
- **Robots/cabeceras:** `w3.alicante.es` sin robots (404, 11-12-2026); `www.alicante.es` con
  `Crawl-delay: 10` y ninguna regla `Disallow` sobre `/es/contenidos/` (11-12-2026).
- **Capturas:** `testdata/oposiciones/bolsas/` (SPIKE-04 §6): página municipal, listado con una
  bolsa activa y ficha de esa bolsa, y las dos otra vez en «Listas provisionales» (OPO-05,
  22-12-2026); las páginas de listas con nombres no están y no se descargarán.
- **Caché:** 1 h en proceso, igual que oposiciones.
- **No publica / pendiente:** aviso legal y robots de la fuente sin lectura en origen acreditada
  (la firma autoriza a trabajar la fuente, no acredita contenido, P-12).
- **Estado legal:** `go condicionado`, propuesta sin verificar en origen. Evidencia: SPIKE-04 §6,
  fila SRC-BOLSAS.

### SRC-OOAA · Organismos autónomos

- **Publicador:** organismos autónomos del Ayuntamiento.
- **URLs:** pendiente de leer en origen (SPIKE-04).
- **Formato/codificación:** no registrado. **Robots:** pendiente. **Capturas:** ninguna.
- **Caché:** no registrado.
- **Estado legal:** `go condicionado`, propuesta sin verificar en origen; fuera del MVP según
  ARRANQUE §2. Evidencia: fila SRC-OOAA.

### SRC-PLENO · Pleno y Junta de Gobierno Local

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** índice `https://w3.alicante.es/ayuntamiento/plenos/?anyo=AAAA`; PDF del orden del día
  `descarga-documento.php?tipo=1&fecha=DD%2FMM%2FAAAA&sesion=N`; enlace al directo de YouTube;
  actas con su referencia.
- **Formato:** índice HTML en `w3` (clave de sesión `(fecha, sesión)` de los `href`) + PDF firmado
  con sello CSV (identificador `ES_L01030149_2026_…`, código DIR3).
- **Robots/cabeceras:** `www.alicante.es` con `Crawl-delay: 10`; `w3.alicante.es` sin robots (404,
  12-12-2026, PLENO-01); cabeceras capturadas.
- **Capturas:** `testdata/publicaciones/pleno/`: `w3_plenos_fila.html`, `w3_plenos.txt`,
  `w3_plenos2025.txt`, `orden_del_dia_20261126_s1.pdf`, cabeceras (PLENO-01, 12-12-2026).
- **Caché:** 6 h.
- **No publica / pendiente:** el PDF del orden del día lleva los nombres de quienes suscriben y
  presentan iniciativas: texto institucional publicado por el órgano, se sirve tal cual sin
  indexar ni enriquecer (P-07).
- **Estado legal:** `go condicionado` (aviso legal, robots y Ley 37/2007 confirmados el
  2026-12-12). Evidencia: SPIKE-05, fila SRC-PLENO.

### SRC-TRANSP · Portal de gobierno abierto

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** `https://www.alicante.es/es/gobierno-abierto`: «Presupuestos generales» (ejercicios
  2018–2026, una página de documentación por ejercicio), «Modificaciones presupuestarias»
  (expedientes 2019–2026) y liquidación (PDF «Liquidación ejercicio anterior» y «Avance
  liquidacion ejercicio corriente»); también los indicadores ITA.
- **Formato:** HTML + PDF; los importes por capítulo están en los PDF «Ingresos/Gastos resumen
  por capítulos».
- **Redacciones de la página de ejercicio** (leídas las diez el 22-12-2026): la fecha de aprobación
  va como «de fecha D de M de AAAA» (2025), «el día D…» (2016, 2017, 2019-2022) o «el D…» (2024), y la
  del BOP como «el D…» o «con fecha D…». 2026 cuenta la aprobación inicial y dice que queda elevada
  a definitiva sin dar una fecha de aprobación definitiva; 2018 no da ninguna; 2023 es el decreto de
  prórroga de 2022. 2018 y 2023 publican sus documentos sin secciones por organismo. 2018, 2023 y
  2026 no enlazan los PDF por capítulos (2026 publica ZIP). Los PDF de ingresos de 2019 y 2020 son
  imágenes sin texto.
- **Robots/cabeceras:** `www.alicante.es` con `Crawl-delay: 10`, ninguno sobre gobierno-abierto ni
  los PDF de presupuesto (releído y comparado byte a byte con la captura del 21-04-2023, TRIB-02).
- **Capturas:** `testdata/transparencia/` (portal, listado de presupuestos, página del ejercicio
  2025, listado de modificaciones y los dos PDF «resumen por capítulos» de 2025; TRIB-02,
  12-12-2026; páginas de 2018, 2022, 2023, 2024 y 2026 y tres PDF «resumen por capítulos» de 2021
  y 2024; TRIB-03, 22-12-2026) más aviso legal y robots en `testdata/tributos/`.
- **Caché:** 6 h en proceso (namespace `transparencia`).
- **No publica / pendiente:** contratos y subvenciones: los adjudicatarios son empresas; si
  aparece una persona física, P-07 (mostrar al vuelo, no indexar).
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-TRANSP, capturas TRIB-02.

### SRC-OPEN · Datos abiertos (`datosabiertos.alicante.es`)

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** portal `datosabiertos.alicante.es` (resuelve a `194.179.69.55`); rutas API candidatas
  `/api/3/action/package_list`, `/api/`, `/jsonapi`, `?q=catalog.xml`.
- **Formato:** plataforma confirmada por HTML de portada: **DKAN sobre Drupal 7**, que incluye de
  fábrica una API compatible con CKAN v3 (hipótesis fuerte, no confirmada: las rutas no
  respondieron en vivo ni están en el archivo).
- **Robots/cabeceras:** **no confirmado**: sin acceso en vivo ni instantánea archivada del
  `robots.txt`.
- **Bloqueado:** el portal **no respondió en vivo el 2026-12-10** (SPIKE-06: connect timeout en los
  cinco intentos manuales espaciados, 11:46–11:54 UTC); el agregador nacional datos.gob.es está
  tras un anti-bot de Incapsula (anotado y descartado); el archivo público solo conserva 7 páginas
  HTML de navegación, cero páginas de conjunto.
- **Capturas:** `testdata/opendata/` (vía Wayback, con su README que documenta URL original y fecha
  de instantánea): portada 2019 y 2024, `aviso-legal-2024-07-25.txt`, `licencias-2024-07-25.txt`,
  `group-espacios-urbanos-2020-08-03-extracto.txt`, `cdx-index-2026-12-10.txt`. Sin capturas en vivo.
- **Caché:** no registrado (sin fila vigente; la fuente no se sirve).
- **No publica / pendiente:** número y lista de conjuntos, licencia por conjunto, formatos y
  codificaciones del callejero y de los conjuntos fiscales: todo pendiente de una pasada en vivo.
  Licencias a nivel de portal (2024): mayoría «Creative Commons - Attribution (CC-BY 4.0)»,
  «CC BY-ND 4.0» con participación de terceros, y reserva de publicar bajo otras condiciones;
  ODbL y «sin especificar» no se vieron por ninguna vía. El aviso legal archivado exige cita
  literal «Origen de los datos: Ayuntamiento de Alicante».
- **Estado legal:** `go condicionado`, **la fila no se firma hasta que una pasada en vivo tenga
  éxito**; conjunto sin licencia confirmada: no reutilizable. Evidencia: SPIKE-06, fila SRC-OPEN.

### SRC-TRIB · Calendario del contribuyente

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** `https://www.alicante.es/es/contenidos/calendario-del-contribuyente`.
- **Formato:** página única sin selector de año, tabla «Calendario tributario» con 7 tributos,
  periodos recurrentes («de cada año») con fecha de cargo del recibo domiciliado, y sección
  «Sistemas especiales de pago» con el fraccionamiento IBI en 6 plazos.
- **Robots/cabeceras:** robots del 21-04-2023 con `Crawl-delay: 10`, ninguno sobre la página
  (consultado el 12-12-2026, TRIB-01).
- **Capturas:** `testdata/tributos/calendario-del-contribuyente.html` (página completa, TRIB-01,
  12-12-2026) más `www_robots.txt` y `www_aviso_legal.html`.
- **Caché:** 7 días en proceso (namespace `tributos`).
- **No publica / pendiente:** la página no publica año ni «última actualización» de la tabla (la
  ficha dice 09/03/2021); la regla de traslado al hábil siguiente va como nota publicada (el
  cómputo es PLZ-01); pago y recibos: solo handoff.
- **Estado legal:** `go` (leído en origen el 2026-12-12). Evidencia: fila SRC-TRIB.

### SRC-NEWS · Noticias y agenda

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** `https://www.alicante.es/es/noticias` (vista `view-id-Noticias`, una sola página), feed de
  destacadas, `https://www.alicante.es/es/agenda`.
- **Formato/codificación:** HTML Drupal + XML; feed de destacadas con 78 items UTF-8; agenda en
  tres bloques (hoy, semana y mes) con 33 items **sin fechas en campos** (las fechas van en el
  contenido; la agenda las lleva ISO en atributos `content`, SPIKE-02 §7).
- **Robots:** `www.alicante.es` con `Crawl-delay: 10`.
- **Capturas:** `testdata/sede/noticias.html` (página completa, SEDE-05, 22-12-2026),
  `noticias-destacadas.xml`, `agenda.html`, `agenda.xml` (SPIKE-02, 10-12-2026).
- **Varias vistas en la página (22-12-2026):** la página lleva 118 filas `views-row` de varias
  vistas de Drupal (menú, «Más consultadas», «Por temas») y solo 91 son del listado, dentro de
  `view-id-Noticias`. El único paginador (118 páginas) es de «Por temas»: con `?page=1` el listado
  repite las mismas 91 noticias. El listado llega más o menos a un mes atrás.
- **Caché:** 15 min (noticias) y 6 h (agenda) en proceso; sin caché persistente.
- **Estado legal:** `go condicionado`. Evidencia: SPIKE-02 §7, fila SRC-NEWS.

### SRC-MOV · «Alicante se mueve» (`movilidad.alicante.es`)

- **Publicador:** Ayuntamiento de Alicante / concesionarias (Vectalia-UTE MIA para el bus, FGV
  para el TRAM).
- **URLs:** portal `movilidad.alicante.es` (parkings); GTFS del bus vía NAP: conjunto 1392
  «Autobuses urbanos de Alicante» (`https://nap.transportes.gob.es/ConjuntoDato/Detail/1392`),
  descarga en dos pasos (`GET /api/v2/fichero/1607/descarga` con cabecera `ApiKey` → URL prefirmada
  de S3 → ZIP sin cabecera); GTFS del TRAM: `http://www.tramalicante.es/google_transit_feed/google_transit.zip`
  (~330 KB, sin autenticación).
- **Formato:** GTFS (ZIP) para bus y TRAM; el bus real capturado pesa 1 908 265 B (sha256
  `468e…eaa1`, 7 ficheros, 6 146 133 B desempaquetados, 29 líneas, 657 paradas, 5 915 viajes,
  151 624 pasos, calendario solo con `calendar_dates.txt`, agencia UTE MIA). El TRAM capturado
  (12-12-2026) sirve de carga GTFS estándar en los tests.
- **Robots/cabeceras:** sin NAP-token la descarga contesta 401 «Api Key was not provided.»; la URL
  prefirmada es en sí una credencial: no se imprime ni se guarda; el token solo por
  `ALICANTE_NAP_TOKEN`.
- **Capturas:** `testdata/bus/` (`Vectalia_Alicante.zip` con su `README.md`; captura del dueño con
  su token, 15-12-2026) y `testdata/tram/google_transit.zip` (GTFS oficial del operador,
  12-12-2026). Parkings: capturas **ninguna todavía**.
- **Caché:** parkings 60 s; bus (NAP) 7 días en proceso (el GTFS se republica por mes); TRAM 24 h.
- **No publica / pendiente:** licencia propia del feed del TRAM sin publicar (pendiente de
  confirmar); el conjunto del bus se reutiliza con la atribución «Powered by MITRAMS»; sin
  GTFS-Realtime. La API interna de movilidad es propuesta sin verificar en origen (SPIKE-07):
  si es interna, no-go hasta que se publique o se pida permiso.
- **Estado legal:** `go condicionado` (LDA del NAP verificada en origen el 2026-12-13, MOV-01).
  Evidencia: fila SRC-MOV.

### SRC-INC · Avisos de incidencias (SAIC) y «Tú haces Alicante»

- **Publicador:** Ayuntamiento de Alicante / concesionaria de limpieza.
- **URLs:** el nodo del inventario `/es/node/8136` responde **301** a la ficha
  `https://www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion`.
- **Formato:** ficha de trámite Drupal (`node-type-tramites`); los canales viven en la prosa de
  `field-name-field-tramite-descripcion`.
- **Capturas:** `testdata/avisos/avisos-incidencias-y-solicitud-informacion.html` (leída en origen
  el 14-12-2026, ENV-03, teléfonos enmascarados).
- **Caché:** 24 h.
- **No publica / bloqueado:** el formulario de avisos puede llevar datos de la persona: **no se
  envía ni se guarda nada por ella** (P-03); fuera de la v1 como escritura: solo handoff de los
  canales (formulario web, app y WhatsApp de limpieza); ningún POST al formulario de la concesionaria.
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-INC.

### SRC-AIRE-M · Calidad del aire municipal

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** `https://www.alicante.es/es/contenidos/calidad-del-aire`.
- **Formato:** la página municipal **solo describe el servicio, no publica lecturas**; las medidas
  vienen de la fuente externa EXT-AIRE.
- **Robots/cabeceras:** pendiente. **Capturas:** no registradas para esta página (la captura de
  `testdata/aire/` es del portal de la GVA, EXT-AIRE).
- **Caché:** 24 h (compartida con EXT-AIRE en el comando `air`).
- **Estado legal:** `go condicionado`, aviso legal del portal pendiente de fijar. Evidencia: fila SRC-AIRE-M.

### SRC-PLAYAS · Playas (estado diario)

- **Publicador:** el dato diario **no lo publica el Ayuntamiento**: lo publica la concesionaria
  del agua en una plataforma de terceros (`idrometeo.es`); el Ayuntamiento solo enlaza.
- **URLs:** una sola petición GET:
  `https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES`
  (el `pLoginID=18` está escrito en el HTML del microsite). El Ayuntamiento enlaza el microsite
  desde `www.alicante.es/es/contenidos/calidad-playas` (página estática, sin estado diario).
- **Formato/codificación:** respuesta JSON (`application/json; charset=utf-8`, ~54 KB) con un
  **string JSON doblemente codificado** que contiene un `FeatureCollection` GeoJSON: primer
  feature el polígono de la costa, resto puntos, uno por playa (9 observadas: Postiguet, Cabo de
  las Huertas, Albufereta, Almadraba, San Gabriel, San Juan, Tabarca, Saladar, Parque La Marjal).
  Por playa: `Id`, `Nombre`, `BanderaAzul` y `UltimaPublicacion` con `FechaRegistro`, `Banyo`
  (bandera), `CalidadAgua`, `TempAgua`, `FechaAnalitica`, mareas y más.
- **Robots/cabeceras:** `idrometeo.es/robots.txt` **sin directivas `Disallow`**, solo el preámbulo
  de señales de Cloudflare con **reserva expresa de derechos** (art. 4 de la Directiva (UE)
  2019/790); la página del microsite no muestra condiciones de reutilización; cabeceras capturadas.
- **Capturas:** `testdata/playas/playas.json` (GeoJSON interior ya un-quoteado, 10 features,
  **sin** `UsuarioPublica`) y `headers-playas.txt` (SPIKE-07, 12-12-2026).
- **Caché:** 1 h (TTL propuesto por ENV-02; ARRANQUE §7.2 no lo fija: pendiente de ratificación).
- **No publica / pendiente:** el 12-12-2026 (fuera de temporada) `Banyo` viene `null` en todas las
  playas; no hay bloque de ocupación/aforo; pH siempre `null`; mareas con `PublicarMareas` a 0.
  Lo ausente se declara en `meta.notice`, nunca se inventa. Dentro de `UltimaPublicacion` viene
  un `UsuarioPublica` con el correo del centro de control: **no se modela, no se sirve y la
  captura no lo lleva** (P-07).
- **Estado legal:** `go condicionado` (ENV-02 bloqueado por decisión, no por acceso: la fuente es
  de un tercero y exige atribución y fila firmada, que existe). Evidencia: SPIKE-07, fila SRC-PLAYAS.

### SRC-PMVA · Patronato Municipal de la Vivienda (censo y programas)

- **Publicador:** Patronato Municipal de la Vivienda (organismo autónomo, 1981).
- **URLs:** página de programas `https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales`;
  las **cinco fichas de trámite del censo** (inscripción, renovación, modificación, baja de la
  persona y baja de la unidad de convivencia) bajo `/es/tramites/…`; bases generales
  `…/documentos/202409/bases-censo-demandantes-vivienda.pdf` (475 121 B, 70 páginas con capa de
  texto, cabecera CSV de PortaFirmas). Cada una de las cinco fichas publica en su
  `field-tramite-enlace` la URL del tramitador de identificación de `bpmpmv.alicante.es`
  (`…/OAC/TramitadorExt.jsp?idioma=es&texpcod=…&useClave=true`, con `texpcod` PV02 alta, PV14
  renovación, PV03 modificación, PV04 baja-persona y PV05 baja-unidad, tal cual las capturas de
  `testdata/censo/`): `housing census` la sirve verbatim como dato en `handoff.url` para que la
  persona se identifique con certificado o Cl@ve y siga por su cuenta, y **nunca** la llama, no
  rellena la solicitud y no presenta nada (sin datos personales: es la URL publicada).
- **Formato:** HTML Drupal (fichas `node-type-tramites`; programas con `<h3>REQUISITOS…</h3>` y un
  `<h4>` por programa) + PDF con capa de texto (se lee con el motor disponible de
  `internal/pdftext`; el propio en Go no decodifica la del Bono y lo dice en `meta.notice`).
- **Robots/cabeceras:** lecturas en origen del 14-12-2026 (SPIKE-14 y VIV-02: 7 + 5 peticiones
  anónimas y espaciadas, `Crawl-delay: 10`, ninguna 403/429/anti-bot); dos slug construidos a mano
  devolvieron 403 con «Página no encontrada» (así sirve el portal los nodos que no existen, no es
  un bloqueo).
- **Capturas:** `testdata/vivienda/` (`alquiler-viviendas-sociales.html`,
  `bases-censo-demandantes-vivienda.pdf`, SPIKE-14, 14-12-2026) y `testdata/censo/` (las cinco
  fichas del censo con su ficha de captura, VIV-02, 14-12-2026).
- **Caché:** TTL 24 h.
- **No publica / pendiente:** el estado del expediente de una persona, el baremo en HTML (está en
  el PDF), viviendas libres y resultados de adjudicación. Datos socioeconómicos fuera: no se
  recogen ni guardan ingresos, unidad de convivencia ni situación (P-07); nunca se concluye si
  alguien cumple requisitos (AGENTS 5.1).
- **Estado legal:** `go condicionado`. Evidencia: SPIKE-14, fila SRC-PMVA.

### SRC-PROMO · Promociones de vivienda pública y protegida

- **Publicador:** Ayuntamiento de Alicante / Patronato.
- **URLs:** las cinco noticias del portal que sostienen los estados de la lista curada
  (`…/es/noticias/…`: El Portón ×2, San Gabriel, calle Ceuta, Plan Vive Rabasa).
- **Formato:** noticias Drupal (`node-type-noticias`) con el cuerpo en
  `field-name-field-noticia-contenido` (no `field-name-body`) y la fecha de la noticia dentro del
  primer párrafo (la fecha de máquina va en `article:published_time`). **No hay ficha por
  promoción ni campo de estado estructurado.**
- **Capturas:** `testdata/promociones/` (`porton-fin.html`, `porton-entrega.html`, `san-gabriel.html`,
  `ceuta.html`, `rabasa.html`, con su ficha de captura; VIV-03/SPIKE-14, 14-12-2026).
- **Caché:** sin red y sin caché: la lista se sirve del repositorio
  (`internal/source/promociones/list.go`) con el sello de revisión del 14-12-2026 como `retrieved_at`.
- **No publica / pendiente:** listado oficial único de promociones: no existe; decisión de
  producto pendiente (VIV-03, heurística sobre noticias o lista curada). Cada estado lleva
  `status_date` y evidencia con URL.
- **Estado legal:** `go condicionado`. Evidencia: SPIKE-14, fila SRC-PROMO.

### SRC-BONO · Bono Alquiler Joven municipal

- **Publicador:** Ayuntamiento de Alicante (bases aprobadas por la Junta de Gobierno Local de
  28-04-2026); cruza BDNS y DOGV.
- **URLs:** noticia `https://www.alicante.es/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda`
  (cuantía 400 €/mes, 12 mensualidades, hasta 4 800 €; plazo del 14-05 al 12-06-2026 por la sede
  electrónica) y bases `…/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf` (130 153 B, 9
  páginas con capa de texto). En BDNS: código **904546**, órgano «LOCAL ALICANTE/ALACANT
  AYUNTAMIENTO», registro 11/05/2026, presupuesto 248 000,00 €.
- **Formato:** noticia Drupal + PDF con capa de texto (el motor en Go no la decodifica;
  `pdftotext` sí).
- **Capturas:** `testdata/convocatorias/` (noticia y bases PDF con su ficha de captura;
  VIV-04/SPIKE-14, 14-12-2026).
- **Caché:** 24 h el portal; 6 h BDNS y DOGV (VIV-04 cruza tres fuentes desde
  `internal/source/pmva/`, sin abrir un segundo paquete de vivienda).
- **Estado legal:** `go condicionado`; se cruza con EXT-BDNS y EXT-DOGV. Evidencia: SPIKE-14, fila SRC-BONO.

### SRC-ECO · Ecoparques y ecopuntos

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** `https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos` (una petición GET anónima).
- **Formato:** página estática de contenido municipal; su sello propio «Última actualización»
  llega en `meta.published_at`.
- **Capturas:** `testdata/eco/ecoparque-y-ecopuntos.html` (leída en origen el 13-12-2026,
  teléfonos enmascarados).
- **Caché:** 24 h.
- **Pendiente:** formato del calendario en SPIKE-13; aviso legal del portal pendiente de fijar.
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-ECO.

### SRC-ENSERES · Recogida de enseres («Tú haces Alicante», Netial)

- **Publicador:** concesionaria de limpieza (Netial) bajo el servicio municipal.
- **URLs:** páginas de limpieza y enseres; reglas y canales documentados en ARRANQUE §2.1
  (teléfono de servicio, WhatsApp, app y web de la concesionaria).
- **Formato:** HTML.
- **Capturas:** no registradas para esta fuente.
- **Caché:** no registrado.
- **Bloqueado:** la solicitud es **escritura en un servicio de la concesionaria**: solo handoff,
  ningún POST (P-03).
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-ENSERES.

### SRC-ZBE · Zona de Bajas Emisiones

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** FAQ `https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante` (200,
  75 347 B, Drupal 10, `og:updated_time` 27-07-2026); la ordenanza vive en SRC-NORMA (Pleno de
  30-12-2024, **BOP nº 5 de 9-1-2025**): el comando solo la lee del índice local.
- **Formato:** HTML Drupal (FAQ).
- **Robots/cabeceras:** robots de `www` leído el 13-12-2026 (`Crawl-delay: 10`, sin `Disallow`
  sobre `/es/contenidos/`).
- **Capturas:** `testdata/zbe/preguntas-frecuentes-zbe-alicante.html` con su `README.md`
  (leída en origen el 13-12-2026, teléfonos y correo enmascarados).
- **Caché:** 24 h (el sello propio llega en `meta.published_at` desde `og:updated_time`).
- **Estado legal:** `go condicionado`; licencia pendiente de fijar (P-12). Evidencia: fila SRC-ZBE.

### SRC-GRUA · Grúa y depósito municipal

- **Publicador:** Ayuntamiento de Alicante (Policía Local / depósito).
- **URLs:** ficha de trámite de la retirada
  `https://www.alicante.es/es/tramites/retirada-del-deposito-municipal-vehiculo-que-ha-sido-retirado-encontrarse-mal-estacionado`
  (200, 70 423 B, `node-type-tramites`, `og:updated_time` 05-04-2024) y ficha de equipamiento del
  depósito `https://www.alicante.es/es/equipamientos/deposito-municipal-vehiculos-babel`
  (200, 66 396 B).
- **Formato:** HTML Drupal.
- **Capturas:** `testdata/grua/retirada-deposito-mal-estacionado.html` y
  `deposito-municipal-vehiculos-babel.html` (leídas en origen el 13-12-2026, DIA-06).
- **Caché:** 24 h.
- **No publica / pendiente:** no hay consulta por matrícula en línea: vigilar cuándo salga la
  plataforma anunciada; el horario del depósito llega del índice local de `places sync` (SRC-EQUIP);
  con el índice sin la ficha no se inventa horario y `meta.notice` lo dice. Tasas en la ordenanza fiscal.
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-GRUA.

### SRC-PERDIDOS · Objetos perdidos (Policía Local)

- **Publicador:** Ayuntamiento de Alicante (Policía Local).
- **URLs:** `https://www.alicante.es/es/contenidos/objetos-perdidos` (200, 61 643 B,
  `node-type-contenidos`, `og:updated_time` 05-04-2023).
- **Formato:** HTML Drupal (información de oficina, horarios y devolución).
- **Capturas:** `testdata/perdidos/objetos-perdidos.html` (leída en origen el 13-12-2026, DIA-06).
- **Caché:** 24 h (sello propio en `meta.published_at`).
- **Pendiente:** la consulta en línea aún no existe; solo información, sin automatizar nada.
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-PERDIDOS.

### SRC-EQUIP · Equipamientos y directorio municipal

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** fichas `www.alicante.es/es/equipamientos/<slug>` (Drupal 10, `node-type-equipamientos`).
- **Formato:** HTML Drupal con campos `field-equipamiento-horario`, `field-equipamiento-tipo`,
  `field-equipamiento-descripcion`, `field-contacto(-email)` y ubicación desglosada
  (`field-ubicacion-tipocalle`, `-calle`, `-numero`, `-codigo-postal`, `-geolocalizacion`,
  `-guia-urbana`, `-telefono`).
- **Robots/cabeceras:** `Crawl-delay: 10` entre peticiones del descubrimiento incremental.
- **Bloqueado (lo que la fuente no da):** **no hay listado**: `/es/equipamientos` responde 404,
  `/es/directorio` es un listado de departamentos (Views, sin `content:encoded`),
  `/jsonapi/node/equipamientos` redirige y `/es/jsonapi/…` da 404 (JSON:API deshabilitado), y
  `/es/buscar?busqueda=biblioteca` devuelve 2 de las 11 bibliotecas (SPIKE-13). El inventario se
  descubre desde los enlaces hermanos del bloque de contenido relacionado de cada ficha,
  incremental por `sha256` (patrón `regs sync`).
- **Capturas:** `testdata/equip/biblioteca-central-florida-babel.html` (ficha completa leída en
  origen el 13-12-2026, SPIKE-13/DIA-02, correo y teléfonos enmascarados).
- **Caché:** 24 h.
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-EQUIP.

### SRC-GUIA · Guía Urbana y mapas municipales

- **Publicador:** Ayuntamiento de Alicante.
- **URLs:** visor `guiaurbana.alicante.es` (SPA Angular sin una sola calle en el HTML) y su
  servicio de direcciones `/callejero/servicios/direccion/` — **el mismo host del visor**; el
  servicio se descubrió leyendo el bundle `/main-77JJRPKB.js` (decisión del dueño S8: la vía del
  callejero CSV de SRC-OPEN queda fuera de la ola).
- **Formato/codificación:** JSON (búsqueda: 251 B con resultados; 36 B sin resultados) y GeoJSON
  (`/callejero/servicios/direccion/C3985/geojson`, 405 B, un `MultiLineString` en **EPSG:25830**
  sin `properties`).
- **Robots/cabeceras:** pendiente: condiciones del visor y de sus servicios de mapas por confirmar.
- **Capturas:** `testdata/guia/direccion-mayor.json`, `direccion-sin-resultados.json`,
  `direccion-C3985-geojson.json` (leídas en origen el 13-12-2026, SPIKE-13/DIA-03).
- **Caché:** 7 días para las dos lecturas (elección documentada en `odd/tasks/DIA-03-street.md` L6).
- **Estado legal:** `go condicionado`, propuesta sin verificar en origen. Evidencia: fila SRC-GUIA.

### SRC-DEP-WEB · Concejalía de Deportes en `www.alicante.es`

- **Publicador:** Concejalía de Deportes.
- **URLs:** página de actividades
  `https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas`
  (el slug sin sufijo responde **301** vacío; 200, 25 401 B, `og:updated_time` 16-11-2026), hub de
  trámites `/es/tramites/deportes` (Views de 30 filas con `views-field-field-tramite-plazo`
  emparejado al título), Guía de Equipamientos Deportivos `/es/equipamientos/deportes` (enlaza 27
  fichas), páginas por tipo de instalación, calendarios anuales de eventos 2026 y 2027, y la
  noticia de horarios de baño libre `…/es/noticias/horario-bano-libre-piscinas-municipales-4`
  (la URL lleva sufijo `-4`: cambia; la vigilancia mira la página).
- **Formato:** HTML Drupal + 18 PDF de la temporada con patrón
  `/sites/default/files/documentos/<YYYYMM>/<nombre>[_<n>].pdf` (los sufijos de versión `_1/_2/_5`
  y la carpeta cambian cada temporada: la vigilancia sigue la página, nunca una URL de PDF). La
  página enlaza **un calendario de precios por cuatrimestre** desde el 23-12-2026 (el PDF único
  anterior responde 404): el catálogo sigue los enlaces de la página, nunca una URL fija. La
  página tiene un enlace roto a un fichero local (`file:///C:/Users/…`): no se sigue ni se sirve.
- **Robots/cabeceras:** lecturas en origen del 15-12-2026 (SPIKE-15: 26 peticiones anónimas, una
  por recurso, 10 s entre peticiones, ninguna 403 ni 429; un 301 de slug).
- **Capturas:** `testdata/dep-web/` (30 recursos del 15-12-2026 con su ficha: la guía, las 27
  fichas, la noticia de horarios y el alta de usuario), `testdata/dep-catalogo/` (los PDF del
  catálogo y sus textos extraídos, y la página del 23-12-2026), `testdata/dep-norma/` (fichas, índice y dos PDF de las normas
  del deporte), `testdata/dep-pista/` (ficha, protocolo y página `contenidos` del estadio).
- **Caché:** 24 h.
- **No publica / pendiente:** plazas ni cupos (no aparecen en la página), catálogo en JSON, un PDF
  único por temporada, calendario de apertura/cierre estructurado (solo notas por noticia) ni
  disponibilidad de pistas (va dentro de `w2`). Decisión del dueño (15-12-2026): los nombres
  oficiales de instalaciones con nombre de persona («Luis Asensi», «Joaquín Villar», «Pitiu
  Rochel», «Sandra Paños») se sirven tal cual por ser nombre oficial de la instalación; el dato de
  cualquier persona, menor o adulta, no se guarda ni se sirve. Discrepancia de plazos del Deporte
  Escolar anotada en SPIKE-15 §4 (no decidida allí).
- **Estado legal:** `go condicionado`. Evidencia: SPIKE-15, fila SRC-DEP-WEB.

### SRC-DEP-PLAT · Plataforma de gestiones `w2.alicante.es/ciudadano/`

- **Publicador:** Ayuntamiento de Alicante (gestiones deportivas online).
- **URLs:** `https://w2.alicante.es/ciudadano/` (entrada) y `/ciudadano/home.php`; tras el login
  de Deportes, `https://w2.alicante.es/ciudadano/deportes/reservas/home.php`,
  `…/deportes/reservas/instalaciones/`, `…/deportes/reservas/actividades/` (fichas
  `…/actividades/actividad.php?actividad=<ID>`) y `…/deportes/reservas/pago/home.php`.
- **Bloqueado / pendiente:** lectura en origen del 15-12-2026 (SPIKE-15): **fetch fallido, estado
  desconocido** (dos recursos); no se insistió por ser dominio de identificación. Los hechos de
  handoff están en la ficha de alta
  `…/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes` (200, 23 089 B: alta
  presencial en 10 instalaciones; la aplicación no admite entidades) y en el PDF
  `…/documentos/202509/guia-basica-preguntas-frecuentes-1.pdf` (974 694 B, 1 página con capa de
  texto). Ninguna página pública de disponibilidad de pistas.
- **Lectura en origen del 2026-12-18 (DEP-08, P-12), recorrido real del propietario con
  certificado digital:** entrada con usuario + clave + «Entrar» o «Acceder mediante certificado
  digital» (aviso del nuevo portal: mantendrá usuario/clave y certificado, añadirá Cl@ve y
  usuario/clave pedirá doble factor por email o SMS). Tras el login, home de Deportes con Reserva
  de Instalaciones, Inscripción en Actividades, Compra de Abonos, Mi Cuenta y Ayuda; reserva de
  instalaciones por pasos (fecha, instalación, horario, confirmación con importe) con botones
  «Continuar >>», «Reservar >>» y «Pagar»; inscripción en actividades con tabla de plazas
  libres, ficha con periodo, horario y tarifas y botón «Iniciar la inscripción» y «Pagar». Ambos
  flujos llegan a `pago/home.php` (aviso de 30 minutos para finalizar el pago; nada queda
  registrado hasta pagar). **El pago y el justificante no se observaron**: no se pulsó «Pagar»,
  así que el dominio de la pasarela bancaria y el justificante siguen sin observar; tampoco se
  observó «Inicio» tras el login fuera de Deportes. Capturas no versionadas por llevar datos
  personales (redactadas como `[oculto]`); el detalle está en SPIKE-15 §8, adenda 2026-12-18.
- **Capturas:** ninguna de la plataforma (el alta de usuario está en
  `testdata/dep-web/alta-usuario.html`); las capturas del recorrido del 2026-12-18 no se
  versionan por llevar datos personales.
- **Caché:** TTL sin fijar en ARRANQUE §7.2.
- **Estado legal:** `go condicionado` ([V] existe y es solo con usuario: handoff; las dos entradas
  de Deportes ya están en el catálogo de `tramitar` tras el recorrido real del 2026-12-18;
  condiciones de la plataforma por confirmar antes de firmar). Evidencia: fila SRC-DEP-PLAT.

### SRC-DEP-ESC · Deporte Escolar Municipal (`deporte-escolar.alicante.es`)

- **Publicador:** Ayuntamiento de Alicante sobre un **SaaS de terceros** (Clupik, antes Levrade:
  assets en `cdn.leverade.com`, login de gestores por OAuth contra `clupik.pro`); las
  modificaciones de partido van por Google Forms externo.
- **URLs:** `https://deporte-escolar.alicante.es` (`/` → `/en/` 200; `/es/section/baloncesto` 200).
- **Bloqueado:** `https://deporte-escolar.alicante.es/es/tournaments` responde **429** a la tercera
  petición del host (15-12-2026, SPIKE-15): parada de la fuente; forma de calendarios, horarios y
  clasificaciones sin verificar.
- **Capturas:** ninguna todavía.
- **Caché:** TTL sin fijar en ARRANQUE §7.2.
- **No publica / pendiente:** decisión del dueño (15-12-2026): **ningún nombre de ninguna persona,
  ni menor ni adulta**; nivel de detalle limitado a equipos y centros.
- **Estado legal:** `go condicionado`; condiciones del sitio por confirmar antes de firmar. Evidencia: fila SRC-DEP-ESC.

### SRC-DEP-ENT · Trámites de entidades deportivas

- **Publicador:** Concejalía de Deportes.
- **URLs:** hub `/es/tramites/deportes` (plazos emparejados al título: Deporte Escolar «De 14 Sep
  2026 hasta 19 Dic 2026», reservas en pistas de la Playa de San Juan «De 10 Mar 2026 hasta 24 Mar
  2026», campus «De 18 Feb 2026 hasta 10 Mar 2026», reservas de temporada 2026-2027) y bases de
  reservas `…/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf`
  (246 345 B, con capa de texto; portada e índice de doce secciones, el cuerpo llega con las
  letras partidas y no se cita).
- **Capturas:** `testdata/dep-ent/` (hub, bases PDF y ficha de reservas del 16-12-2026, DEP-06,
  con README) y `testdata/dep-web/tramites-deportes.html`.
- **Caché:** 24 h.
- **Bloqueado:** la presentación en la sede lleva firma: la firma es de la persona (P-10);
  las vigilancias solo avisan de plazos (P-11).
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-DEP-ENT.

### SRC-DEP-SUBV · Subvenciones deportivas

- **Publicador:** Concejalía de Deportes.
- **URLs:** hub `/es/contenidos/subvenciones-ambito-del-deporte` (200, 21 007 B, `node-type-contenidos`)
  con las **nueve líneas de 2026** enlazadas a su trámite (Turismo Deportivo, Alto Nivel,
  Transporte, Deporte Federado, Escuelas Deportivas, Deportes Náuticos, Deporte Escolar, Élite y
  Cheste); los plazos salen del listado `/es/tramites/deportes` (filas con y sin plazo; Deporte
  Federado «De 2 Dic 2026 hasta 23 Dic 2026»).
- **Capturas:** `testdata/dep-ent/` (16-12-2026, DEP-06).
- **Caché:** 24 h.
- **Estado legal:** `go condicionado`; se cruza con `grants`. Evidencia: fila SRC-DEP-SUBV.

### SRC-DEP-PISTA · Estadio de Atletismo «Joaquín Villar»

- **Publicador:** Concejalía de Deportes. Se sirve desde `internal/source/dep-web/` (la misma
  fuente `www.alicante.es`, para no abrir un segundo paquete que conozca ese HTML).
- **URLs:** ficha `…/es/equipamientos/estadio-atletismo-joaquin-villar` (200, 25 196 B,
  `og:updated_time` 04-07-2026), página `…/es/contenidos/pista-atletismo` (200, corta: apunta a
  ficha, reglamento, ordenanza, alta de usuario y ordenanza de precios) y protocolo
  `…/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf`
  (366 574 B, 7 páginas **con capa de texto**).
- **Capturas:** `testdata/dep-pista/` (ficha 25 320 B, protocolo y contenidos, del 15-12-2026,
  DEP-09, con README y los teléfonos/correos con tokens de anonimización).
- **Caché:** 24 h.
- **No publica / pendiente:** horario de verano en la ficha (el protocolo dice que «podrán sufrir
  variaciones»), `open_now`, disponibilidad de calles por franja ni calendario de cierres por
  competición. Publica (del protocolo): tarifas 2,35 € entrada, abonos 5/10/20/30 usos
  (9,60/18,15/33,40/48,65 €, caducidad 9 meses), bonificaciones 50 % y 100 %, y el aviso de
  reajuste desde el 13-07-2026.
- **Estado legal:** `go condicionado` (la fila legal anterior decía que el PDF no se podía abrir:
  queda resuelto, se lee). Evidencia: SPIKE-15, fila SRC-DEP-PISTA.

### SRC-DEP-NORMA · Normas del deporte municipal

- **Publicador:** Ayuntamiento de Alicante. Datos dentro de SRC-NORMA; se sirve desde
  `internal/source/dep-web/`.
- **URLs:** índice `…/es/normativa/deportes`; ordenanza
  `…/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales` con PDF
  `…/ppinstadep.pdf` (104 568 B, con capa de texto: aprobada por el Pleno de 29-10-2015,
  definitiva 28-01-2016, **BOP nº 243, de 21-12-2015**); reglamento
  `…/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante`
  con PDF `…/202201/reglamento-instal-deport-municip.pdf` (359 147 B, con capa de texto: Pleno de
  25-11-2021, **BOP nº 244, de 24-12-2021**).
- **Trampa:** el número de BOP no aparece en el HTML de las fichas: sale del PDF.
- **Capturas:** `testdata/dep-norma/` (fichas, índice y los dos PDF del 16-12-2026, DEP-04; HTML
  anonimizados, PDF binarios).
- **Caché:** 24 h.
- **Estado legal:** `go condicionado`. Evidencia: fila SRC-DEP-NORMA.

---

## Fuentes externas

### EXT-BOP · Boletín Oficial de la Provincia de Alicante (Diputación)

- **Publicador:** Excma. Diputación Provincial de Alicante.
- **URLs:** el único host que sirve el BOP es `www.dip-alicante.es` (portal `GET /bop2/`).
- **Bloqueado (no-go para el listado):** `robots.txt` del 20-04-2021 **prohíbe rastrear todo el
  árbol del BOP** (`Disallow: /bop2/, /bop/, /BOP/, /BOP2/, /pdf/, /pdftotal/, /cgi-bin/`);
  el portal responde **403** sin identificación; el PDF de un issue conocido responde 200 pero
  bajo las mismas rutas prohibidas; el host corporativo `www.diputacionalicante.es` permite el
  rastreo (robots Yoast) pero su portada no enlaza ninguna sección del BOP, y el catálogo de datos
  abiertos de la Diputación no tiene ningún conjunto del BOP. Su aviso legal (LSSICE 34/2002)
  prohíbe reproducir o registrar los contenidos «por ningún sistema de recuperación de
  información» sin autorización previa por escrito.
- **Lo que sirve el CLI:** `bulletin bop` entrega las **referencias al BOP que publica el propio
  Ayuntamiento** (no un listado del BOP): en normativa salen dentro del PDF (SPIKE-03 §3) y en
  oposiciones solo se clasifican los enlaces que la ficha ya publica (decisión del propietario del
  11-12-2026: el BOP no se pide nunca).
- **Capturas:** `testdata/publicaciones/bop/` (`aviso_legal.txt`, `robots.txt`, `bop2.html` +
  `.headers`, `pdf_probe.headers`) (SPIKE-05, 10-12-2026).
- **Caché:** no aplicable (no hay cliente de descarga).
- **Estado legal:** decisión de la fila EXT-BOP según `docs/legal.md` (el listado está vetado por
  robots + aviso + 403). Evidencia: SPIKE-05, fila EXT-BOP.

### EXT-BOE · BOE, API de datos abiertos

- **Publicador:** Agencia Estatal Boletín Oficial del Estado.
- **URLs:** `https://www.boe.es/datosabiertos/api/boe/sumario/AAAAMMDD` y tabla auxiliar
  `/datos-auxiliares/departamentos`; el texto consolidado de la Ley 37/2007 se leyó en origen en
  `https://www.boe.es/buscar/act.php?id=BOE-A-2007-19814` (SPIKE-LEGAL-37-2007, 11-12-2026).
- **Formato:** JSON REST; fricción cero (SPIKE-05).
- **Día sin BOE (22-12-2026):** la API responde **404** con un cuerpo XML (aunque se pida JSON) cuyo
  `status/text` es «La información solicitada no existe». Una operación inexistente responde 404 con
  la misma forma y otro texto: «No se ha localizado la operación requerida.». Solo el primero es un
  día sin sumario; cualquier otro 404 es `source_changed` (PUB-07). Un 404 no entra en la caché: un
  día sin BOE se vuelve a pedir en cada consulta.
- **Capturas:** `testdata/publicaciones/boe/` (`sumario20261220.404.xml` y
  `operacion-inexistente.404.xml` son los dos 404; `sumario20261014.raw.json` es la forma real de la
  API; `sumario20261014.json` es un extracto aplanado que **no** se parsea; `departamentos.json`,
  `api.txt`, `aviso_legal.txt`, `robots.txt`, `robots_counts.txt`) (SPIKE-05, 10-12-2026); captura
  de la ley en `docs/spikes/captura-ley-37-2007.txt`.
- **Caché:** 6 h por día (boletines) y 24 h (catálogo de departamentos) en proceso; sin caché
  persistente (P-07: nada de los boletines se escribe en disco ni en la base local).
- **Estado legal:** según fila EXT-BOE en `docs/legal.md`. Evidencia: SPIKE-05, fila EXT-BOE.

### EXT-DOGV · Diari Oficial de la Generalitat Valenciana

- **Publicador:** Generalitat Valenciana.
- **URLs:** API del portal `https://dogv.gva.es/dogv-portal/dogv?date=YYYY-MM-DD&lang=es`.
- **Formato:** JSON; listado por fecha con catálogo de organismos (id 8720 «Ayuntamiento de
  Alicante»); tres 400 del POST de búsqueda sin confirmar quedaron registrados.
- **Robots/cabeceras:** aviso legal y `robots.txt` capturados (10-12-2026, SPIKE-05); los PDF del
  DOGV están detrás de `Disallow: /datos/` (SPIKE-05).
- **Capturas:** `testdata/publicaciones/dogv/` (`api_dogv_date.json`, `api_latest.json`,
  `api_organismos.json`, `api_search*.json`, `api_map.txt`, `avis_legal.txt`, `robots.txt`,
  `frontend.resultat.html`, `resultat.form.txt`, `api_id.json`) (SPIKE-05, 10-12-2026).
- **Caché:** 6 h por día en proceso; sin caché persistente (P-07).
- **Estado legal:** «leída en origen» desde el 10-12-2026 según `docs/legal.md`. Evidencia: SPIKE-05,
  fila EXT-DOGV.

### EXT-PLACSP · Plataforma de Contratación del Sector Público

- **Publicador:** Ministerio (Plataforma de Contratación del Sector Público).
- **URLs:** feed de sindicación
  `https://contrataciondelestado.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom`.
- **Formato/codificación:** ATOM/CODICE; ficheros de 500 entradas encadenados con `rel="next"`
  (el comando lee **solo la primera página** y no rastrea); el criterio de emisor es el **DIR3**
  que publica el feed (`L01030149`), nunca el parecido del nombre; los DIR3 de la cadena
  `ParentLocatedParty` son de otros órganos y no se leen. La primera copia de la captura llega con
  la codificación doble del texto («Ã³») y la conserva; la entrada real del Ayuntamiento (69/26)
  llega en UTF-8 limpio: el parser sirve los bytes tal cual (P-04). El plazo es solo
  `TenderSubmissionDeadlinePeriod`; `--type` compara el `TypeCode` de CODICE tal cual (vocabulario
  real de la captura: 1, 2, 3, 7, 8, 50).
- **Robots/cabeceras:** `robots.txt` con `Disallow: /` y rechazos del WAF registrados (P-12).
- **Capturas:** `testdata/publicaciones/placsp/licitaciones.fixture.atom.txt` (derivada,
  12-12-2026: 5 entradas reales de otros órganos + la entrada real del Ayuntamiento, sin entradas
  derivadas; teléfonos, correos y NIE ocultos con tokens) y las lecturas del portal
  (`aviso_legal.html`, `robots.txt`, rechazos del WAF).
- **Caché:** 6 h.
- **Estado legal:** según fila EXT-PLACSP en `docs/legal.md`. Evidencia: fila EXT-PLACSP en
  `docs/feature-map.md` (contratos), capturas PLACSP.

### EXT-BDNS · Base de Datos Nacional de Subvenciones (`infosubvenciones.es`)

- **Publicador:** Ministerio (BDNS).
- **URLs:** API REST JSON `https://infosubvenciones.es/bdnstrans/api/convocatorias/busqueda?vpd=GE`
  y `/bdnstrans/api/convocatorias?numConv=…`; la web es una SPA que no se pudo leer sin navegador.
- **Formato:** JSON REST (la SPA del portal no se lee: se consulta por su API).
- **Robots/cabeceras:** el `robots.txt` rechazado por el WAF quedó registrado junto a las
  cabeceras de las respuestas. Un 200 cuyo cuerpo no es JSON (página de rechazo, vacío o
  cortado) se trata como fallo pasajero (`upstream_unavailable`), no como cambio de forma.
- **Capturas:** `testdata/bdns/` (12-12-2026: dos páginas de la búsqueda y el detalle de la 948274
  de Almoradí, con sus cabeceras; el shell de la SPA, el `robots.txt` rechazado por el WAF y el
  aviso legal del propio portal).
- **Caché:** 6 h.
- **Estado legal:** según fila EXT-BDNS en `docs/legal.md`. Evidencia: fila EXT-BDNS, capturas BDNS.

### EXT-GTFS-BUS · Autobús urbano (Vectalia) en el Punto de Acceso Nacional

- **Publicador:** Vectalia / UTE MIA, a través del NAP del MITRAMS (conjunto 1392).
- **URLs y formato:** ver SRC-MOV (descarga en dos pasos con cabecera `ApiKey`; ZIP GTFS de
  1 908 265 B capturado en `testdata/bus/Vectalia_Alicante.zip`).
- **Licencia:** LDA del NAP con atribución «Powered by MITRAMS» y enlace al conjunto; las
  condiciones propias de Vectalia **no están publicadas**.
- **Caché:** 7 días en proceso. **Estado legal:** ver fila SRC-MOV/EXT-GTFS-BUS (misma descarga).

### EXT-GTFS-TRAM · TRAM d'Alacant (FGV)

- **Publicador:** FGV / operador del TRAM.
- **URLs:** `http://www.tramalicante.es/google_transit_feed/google_transit.zip` (~330 KB, sin
  autenticación, publicado para que lo consuman aplicaciones).
- **Formato:** GTFS ZIP (agency, calendar, calendar_dates, trips, stop_times de 1,7 MB, stops,
  routes, shapes; capturado el 12-12-2026).
- **Capturas:** `testdata/tram/google_transit.zip`.
- **Licencia:** la licencia propia del feed **no está publicada**: pendiente de confirmar.
- **Caché:** 24 h en proceso. **Estado legal:** ver fila EXT-GTFS-TRAM en `docs/legal.md`.

### EXT-AIRE · Red Valenciana de Vigilancia y Control de la Contaminación Atmosférica (GVA)

- **Publicador:** Generalitat Valenciana.
- **URLs:** portal `https://rvvcca.pica.gva.es` (pendiente de leer en origen) y descarga directa
  del conjunto de medidas en `dadesobertes.gva.es` (CSV «medidas-de-contaminacion-por-horas-ultimos-2000-registros»,
  una petición GET anónima; el portal declara «actualización diaria» en el título del conjunto).
- **Formato:** CSV (2000 filas).
- **Capturas:** `testdata/aire/mediciones-ultimos-2000.csv` (capturado el 13-12-2026, sin datos
  personales).
- **Caché:** 24 h.
- **Estado legal:** `go condicionado`, propuesta sin verificar en origen; la API del portal es [S]
  (SPIKE-07). Evidencia: fila EXT-AIRE.

### EXT-AEMET · AEMET OpenData

- **Publicador:** Agencia Estatal de Meteorología.
- **URLs:** API con clave gratuita del usuario (la clave es de cada usuario: **nunca incrustada en
  el repo**).
- **Formato/capturas/caché:** no registrado; fuente opcional (Ola 6), sin SPIKE asignado.
- **Estado legal:** `go condicionado`, propuesta sin verificar en origen. Evidencia: fila EXT-AEMET.

### EXT-EXTR · Cita de extranjería (Policía)

- **Publicador:** Cuerpo Nacional de Policía (cita previa de extranjería).
- **URLs:** enlace desde la web municipal a `https://icp.administracionelectronica.gob.es`
  (enlace [V] según ARRANQUE §2: existe en la web municipal).
- **Bloqueado / alcance:** **solo enlace (handoff)**; no se automatiza; ni la página ni su aviso
  legal se han leído en origen (pendiente de leer). La cita de extranjería es de la persona.
- **Capturas:** ninguna (no hay paquete previsto). **Caché:** no aplicable.
- **Estado legal:** ver fila EXT-EXTR. Evidencia: fila EXT-EXTR.

### EXT-FARMA · Farmacias de guardia (COF de Alicante)

- **Publicador:** Colegio Oficial de Farmacéuticos de Alicante.
- **URLs:** página `https://cofalicante.com/farmacias-de-guardia/`; API REST de WordPress que usa
  su JavaScript (`/wp-json/wp-cofa/v2/locations` y `/wp-json/wp-cofa/v2/pharmacies?d=AAAA-MM-DD&l=<localidad>[&pc=<CP>]`),
  con la forma del endpoint y los hechos medidos conservados en el informe del spike.
- **Bloqueado (no-go para el API):** el aviso legal del COF (leído el 11-12-2026) prohíbe
  reproducir y «extraer y/o reutilizar … las bases de datos»; el turno de guardia es una base de
  datos del Colegio: **este programa no la copia**. Las capturas del API **se retiraron de
  `testdata/`** por la misma razón. `pharmacies` entrega el buscador oficial y el teléfono del
  COF (la salida degradada que prevé ARRANQUE §15); servir el turno exigiría autorización escrita
  del Colegio.
- **Robots/cabeceras:** `cofalicante.com/robots.txt` (200, 11-12-2026) solo prohíbe `/wp-admin/`;
  el API no está vetado por robots (el no-go es del aviso legal).
- **Capturas:** ninguna: retiradas (el spike conserva la forma del endpoint y los hechos medidos).
- **Caché:** sin peticiones (feature-map: «sin peticiones»); la regla dura del producto: nunca
  servir una caché de otro día ni más vieja que el cambio de turno; sin dato fresco, el teléfono
  del COF y `meta.stale: true`.
- **Trampas documentadas:** la fecha tiene que ser ISO (un `dd/mm/yyyy` devuelve `[]` con 200, sin
  error); el turno dura 24 h y empieza a las 09:30; el teléfono de la farmacia no viene del API;
  fines de semana y pedanías sin confirmar.
- **Estado legal:** no-go para el API según la conclusión legal del SPIKE-12 (11-12-2026). Evidencia:
  SPIKE-12, fila EXT-FARMA.

### EXT-GVA-VIV · Generalitat: Registro de Vivienda y EVha

- **Publicador:** Generalitat Valenciana (habitatge.gva.es, EVha) y DOGV.
- **URLs:** `habitatge.gva.es/…/bono-lloguer-jove-2026/bases-i-convocatoria` (200; convocatoria por
  DOGV: RESOLUCIÓN 18-08-2026, DOGV 21/08/2026, plazo 24/08–11/09/2026, trámite en `sede.gva.es`).
- **No encontrado / pendiente:** un listado público de convocatorias por municipio de EVha ni del
  Registro de Vivienda de la Comunitat Valenciana (línea abierta, SPIKE-14). La Generalitat publica
  su Bono **por ejercicio**, no por municipio; lo dice `meta.notice`.
- **Capturas:** ninguna propia.
- **Estado legal:** ver fila EXT-GVA-VIV. Evidencia: SPIKE-14 §4, fila EXT-GVA-VIV.

### EXT-AGUA · Aguas de Alicante (empresa mixta)

- **Publicador:** Aguas de Alicante (empresa mixta del servicio de agua).
- **URLs:** `https://www.aguasdealicante.es/cortes-programados` (una petición GET anónima; el único
  host que toca el paquete); teléfono de averías documentado en ARRANQUE §2 (los SMS o correo del
  propio servicio se enlazan, no se replican).
- **Formato:** página HTML de la concesionaria.
- **Capturas:** `testdata/agua/cortes-programados.html` (página completa, leída en origen el
  13-12-2026, teléfonos enmascarados, con su `README.md`).
- **Caché:** 6 h (ARRANQUE §7.2: «cortes de agua»).
- **Estado legal:** ver fila EXT-AGUA. Evidencia: fila EXT-AGUA, capturas de `testdata/agua/`.
