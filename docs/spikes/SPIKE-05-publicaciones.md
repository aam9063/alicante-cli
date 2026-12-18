# SPIKE-05 · Publicaciones: BOP, BOE, DOGV y Pleno

- **Fecha de las capturas:** 10-12-2026 (jueves).
- **User-Agent de todas las peticiones:** `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.
- **Cortesía:** una petición a la vez por host, sin reintentos ante 403/429 ni desafíos. La lista completa se recorrió una sola vez; las redirecciones se resolvieron una vez con `-L` cuando el destino era el objeto de la observación, y el POST de búsqueda del DOGV se repitió dos veces solo para corregir el formato de fecha del cuerpo (las tres respuestas 400 están capturadas). Peticiones totales: **43 en la ronda original + 6 en la ronda de corrección del mismo día** (sonda de conectividad a `boe.es/robots.txt` con cuerpo descartado, `robots.txt` completo, sumario del BOE en JSON crudo, sumario del BOE en XML, HTML del índice del Pleno, HTML de la noticia de sesión); el desglose por host está en `testdata/publicaciones/README.md`.
- **Solo lectura:** ninguna petición escribe en ningún servidor; los dos PDF del Pleno se sondearon con el cuerpo descartado (solo cabeceras).
- **Capturas:** `testdata/publicaciones/` (recortadas a lo que aporta evidencia; teléfonos y correos de los portales enmascarados con `[[TELEFONO_OCULTO]]`/`[[CORREO_OCULTO]]`; `scan_pii.sh` pasa).
- **El hallazgo que manda:** el BOP de la Diputación está **bloqueado para listado automatizado** (robots.txt + 403) y el DOGV tiene **todos sus PDF detrás de `Disallow: /datos/`**. Las dos fuentes listables sin fricción son el **BOE (API REST de datos abiertos)** y el **Pleno (índice propio en `w3.alicante.es`)**.

## 1. `robots.txt` y aviso legal por host

| Host | robots.txt | Aviso legal / condiciones |
|---|---|---|
| `www.boe.es` | **200** el 10-12-2026 (Last-Modified el mismo día; 504.779 B según cabecera). El archivo completo se volvió a bajar en la ronda de corrección y se contó (`boe/robots_counts.txt`): 14.395 líneas, un único bloque `User-agent: *`, **12.578 reglas `Disallow`** (casi todas `noindex` por documento) y 4 `Allow` puntuales. **Cero `Crawl-delay` y cero `Sitemap`**, contados sobre el archivo entero, no sobre un recorte. Prohibe **`/diario_boe/xml.php?`** (el XML clásico de cada documento), `/datos/pdfs/`, `/boe_n/`, `/boe_j/`, y las rutas de búsqueda con `?`. **Nada prohíbe `/datosabiertos/` ni los PDF de `/boe/dias/…/pdfs/`** | «Aviso legal» en `/informacion/aviso_legal/index.php` (**200** el 10-12-2026). Titular: Agencia Estatal Boletín Oficial del Estado, dominios `boe.es` y `boe.gob.es`. Condiciones de reutilización conforme a la licencia tipo aprobada por Resolución de la Agencia de 27-06-2024, en el marco de la Ley 37/2007: reutilización comercial y no comercial permitida con «utilización diligente»; excluye dominios, diseño, marcas y contenido de terceros |
| `dogv.gva.es` | **200** el 10-12-2026 (Last-Modified el mismo día; 135.649 B). Sin `Crawl-delay` ni `Sitemap`. Reglas: **`Disallow: /datos/`** (todo el árbol de PDF del diario, de 1990 a hoy) y cientos de reglas `noindex` sueltas de `resultat-dogv?signatura=…` y `disposicio?sig=…` concretos | «Aviso legal» en `/es/avis-legal` (**200** el 10-12-2026). La edición electrónica del DOGV es oficial, auténtica y única desde el 01-01-2007 (art. 2 del Decreto 183/2006, del Consell); documentos firmados con la ACCV. «El contenido facilitado a través de este portal se emite con efectos meramente informativos»; la Generalitat «puede limitar o no permitir el acceso» |
| `www.dip-alicante.es` | **200** el 10-12-2026 (Last-Modified 20-04-2021; 531 B): `Disallow: /bop2/`, `/bop/`, `/BOP/`, `/BOP2/`, `/pdf/`, `/pdftotal/`, `/cgi-bin/` + ocho reglas `noindex` de PDF concretos. **Todo el BOP está prohibido al rastreo** | No publica uno propio: la portada es un meta-refresh a `http://www.diputacionalicante.es` (host corporativo) |
| `www.diputacionalicante.es` | **200** el 10-12-2026 (WordPress/Yoast, 183 B): `User-agent: *`, `Disallow:` vacío, `Sitemap: https://www.diputacionalicante.es/sitemap_index.xml` | «Aviso legal» en `/aviso-legal/` (**200** el 10-12-2026). LSSICE 34/2002: Excma. Diputación Provincial de Alicante, CIF P0300000G (teléfonos y correos del aviso van enmascarados en la captura) |
| `datosabiertos.diputacionalicante.es` | Mismo bloque Yoast (host hermano; el robots que se leyó y capturó es el del dominio corporativo) | Pie con el mismo aviso legal de la Diputación |
| `www.alicante.es` / `w3.alicante.es` | Capturados hoy mismo (10-12-2026) por SPIKE-04 con el mismo User-Agent: `www` con `Crawl-delay: 10`, `w3` sin robots.txt (404). No se repitieron | Igual: aviso legal de `www.alicante.es/es/contenidos/aviso-legal` (SPIKE-04, 10-12-2026) |

Consecuencia operativa: en `www.alicante.es` hay que respetar `Crawl-delay: 10`; en el resto la cortesía la marca nuestro código.

## 2. BOE — API de datos abiertos (listable: sí, por fecha)

### 2.1 Endpoints confirmados

- **Sumario por fecha:** `GET https://www.boe.es/datosabiertos/api/boe/sumario/{AAAAMMDD}` → **200** con `Accept: application/json` (respuesta entera sin retocar en `boe/sumario20261014.raw.json`). **`Accept: application/xml` también confirmado** (ronda de corrección, `boe/sumario20261014.xml`: **200**, `application/xml`, 219.937 B).
- **Tablas auxiliares:** `GET https://www.boe.es/datosabiertos/api/datos-auxiliares/departamentos` (**200**, JSON, pares código→nombre).
- Todo por debajo de `/datosabiertos/` y los PDF de `/boe/dias/…/pdfs/` están permitidos por el robots.txt de `boe.es`.
- **Documentación:** el explorador `/datosabiertos/api/api.php` (la raíz `/datosabiertos/` responde **302** hacia él) está capturado solo como texto recortado (`boe/api.txt` conserva la introducción y el bloque de legislación consolidada). **Los nombres `APIsumarioBOE.pdf` y el XSD `download_schema.php?id=diario-boe-sumario` se leyeron en la página en vivo, pero no aparecen en el recorte capturado** (ver §7).

### 2.2 Forma real de la respuesta (capturas `boe/sumario20261014.raw.json` y `boe/sumario20261014.xml`)

**Sobre las capturas JSON:** la primera captura del sumario (`sumario20261014.json`, 21.429 B) es un **extracto reestructurado y aplanado** que se hizo para leerlo a ojo: junta en la raíz `metadatos`, `diario` como **objeto**, un `resumen_secciones[]` computado con `n_items`, un `total_items` y el bloque de `ADMINISTRACIÓN LOCAL` bajo la clave `departamento_extraido` con `item[]` normalizado a array. **Esa forma aplanada no es la de la API y no se debe parsear contra ella.** En la ronda de corrección se volvió a pedir el mismo día y se guardó la respuesta entera sin retocar (`boe/sumario20261014.raw.json`, **388.516 B**, la evidencia de la forma real):

```json
{
  "status": {"code": "200", "text": "ok"},
  "data": {
    "sumario": {
      "metadatos": {"publicacion": "BOE", "fecha_publicacion": "20261014"},
      "diario": [
        {
          "numero": "255",
          "sumario_diario": {
            "identificador": "BOE-S-2026-255",
            "url_pdf": {"szBytes": "466795", "szKBytes": "456",
                        "texto": "https://www.boe.es/boe/dias/2026/10/14/pdfs/BOE-S-2026-255.pdf"}
          },
          "seccion": [
            {"codigo": "1", "nombre": "I. Disposiciones generales", "departamento": [ … ]},
            ...
            {"codigo": "2B",
             "nombre": "II. Autoridades y personal. - B. Oposiciones y concursos",
             "departamento": [
               {"codigo": "9525", "nombre": "ADMINISTRACIÓN LOCAL",
                "epigrafe": [
                  {"nombre": "Personal funcionario y laboral",
                   "item": [
                     {"identificador": "BOE-A-2026-21348", ...  /* Madrid */ },
                     ...,
                     {"identificador": "BOE-A-2026-21368",
                      "control": "2026/105610",
                      "titulo": "Resolución de 8 de octubre de 2026, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria para proveer varias plazas.",
                      "url_pdf": {"szBytes": "192140", "szKBytes": "188",
                                  "pagina_inicial": "136753", "pagina_final": "136753",
                                  "texto": "https://www.boe.es/boe/dias/2026/10/14/pdfs/BOE-A-2026-21368.pdf"},
                      "url_html": "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2026-21368",
                      "url_xml":  "https://www.boe.es/diario_boe/xml.php?id=BOE-A-2026-21368"
                     }
                     /* siguen 21369-21378, otros ayuntamientos */
                   ]
                  }
                ]
               }
             ]}
          ]
        }
      ]
    }
  }
}
```

(El fragmento está abreviado con `…` en los tramos que no aportan a la forma; las líneas que se muestran son las del `.raw.json` tal cual.) La estructura real es `data.sumario → diario[0] → seccion[] → departamento[] → epigrafe[] → item`, y el diario del 14-10-2026 es el nº **255** (`BOE-S-2026-255`), no otro número. El XML de la misma petición (`boe/sumario20261014.xml`) replica la misma jerarquía con atributos: `<diario numero="255">`.

**Trampa que el recorte aplanado escondía: `item` no es siempre un array.** En la respuesta cruda del mismo día, un `epigrafe` con un solo documento lo trae como **objeto** (p. ej. «Destinos» de MINISTERIO DE HACIENDA: `"item": { "identificador": "BOE-A-2026-21322", … }`) y con varios, como **array** (`"item": [ … ]`, como el bloque 9525 de arriba). El parser tiene que aceptar las dos formas; en el XML no existe el problema (ahí `item` se repite como elemento hermano dentro de `epigrafe`).

### 2.3 Cómo filtrar por el Ayuntamiento (S6: DIR3 `L01030149`)

- **El DIR3 no aparece en ninguna parte.** Se buscó `L01030149` en tres sumarios reales (09-12, 08-12 y 14-10-2026) y en la tabla auxiliar de departamentos: cero apariciones. La tabla auxiliar es una taxonomía genérica («Administración Local», código 9525) que no enumera municipios.
- **El emisor solo existe como texto libre en `item.titulo`.** Los ítems municipales cuelgan siempre (en lo observado) de la sección `II. Autoridades y personal. - B. Oposiciones y concursos` con `departamento = ADMINISTRACIÓN LOCAL (9525)` y el título con la forma `Resolución de D de mes de AAAA, del Ayuntamiento de Alicante/Alacant, referente a la convocatoria para proveer …`.
- **El filtro es, por tanto, cliente**: bajar el sumario del día (una petición, con caché diaria) y quedarse con los ítems cuyo `titulo` contiene «del Ayuntamiento de Alicante/Alacant». **Trampa del filtro**: la forma `(Alicante/Alacant)` entre paréntesis pertenece a *otros* ayuntamientos de la provincia («del Ayuntamiento de Rafal (Alicante/Alacant)»), y también hay organismos ajenos con «Alicante» en el nombre (INSS-Dirección provincial de Alicante, Universidad de Alicante…). El patrón tiene que anclar al «Ayuntamiento de Alicante/Alacant» con «del» delante.
- La API no ofrece ni rango de fechas ni filtro por emisor: solo el sumario de un día. Vigilar el BOE = una petición al día, lo que encaja con el tipo `notice` de `internal/watch/`.

### 2.4 Trampas

| Trampa | Detalle |
|---|---|
| `url_xml` de cada ítem está prohibida por robots | `Disallow: /diario_boe/xml.php?` — el campo `url_xml` del JSON apunta a una URL que un rastreador no puede pedir. Para el texto del documento hay que usar `url_html` (`txt.php?id=…`, permitida salvo `?lang=`) o el PDF de `/boe/dias/…/pdfs/` (permitido; el `Disallow: /datos/pdfs/` es otra ruta) |
| Filtrado solo por texto libre | Sin DIR3 ni campo de emisor municipal, el match por `titulo` es best-effort; un cambio de redacción del BOE rompe el patrón |
| Solo un día por petición | No hay endpoint de rango; un histórico completo son tantas peticiones como días (prohibido en bucle: la vigilancia diaria es el único uso razonable) |
| El robots.txt cambia a diario | Last-Modified el mismo día de la consulta: el AEBOE reescribe el archivo (12.578 reglas por documento, contadas sobre el archivo completo en `boe/robots_counts.txt`). Un check de robots debería re-leerlo, no cachearlo para siempre |

## 3. BOP de Alicante (Diputación) — no listable; bloqueado por robots y 403

### 3.1 Lo confirmado

- **El BOP vive en el host antiguo** `www.dip-alicante.es` (la web corporativa `www.diputacionalicante.es`, a la que la portada redirige con meta-refresh, no enlaza el BOP en su menú).
- **robots.txt del 20-04-2021 prohíbe rastrear todo el BOP**: `Disallow: /bop2/`, `/bop/`, `/BOP/`, `/BOP2/`, `/pdf/`, `/pdftotal/`, `/cgi-bin/`.
- **El portal del BOP responde 403 sin identificación**: `GET https://www.dip-alicante.es/bop2/` → **403 Forbidden** (IIS 8.5/ASP.NET). Cumpliendo la regla del SPIKE, no se reintentó ni se disfrazó nada.
- **El PDF del issue completo sí responde**: `GET /bop2/pdftotal/2026/09/03_167/bop.pdf` → **200 OK, application/pdf, 5.361.419 B** (cuerpo no versionado). La forma de la URL es `/bop2/pdftotal/YYYY/MM/DD_NUM/bop.pdf`, donde `DD_NUM` junta día y **número del BOP** (`03_167` = nº 167 del 03-09-2026; es la misma forma que ya enlazaban las fichas de oposiciones en SPIKE-04: «B.O.P. nº 167 (03/09/2026)»). Los PDF por anuncio (`/bop2/pdf/YYYY/MM/DD/NNNNNN.pdf`) existen como reglas del robots.txt, pero no se pidieron.
- **No hay alternativa en datos abiertos**: el catálogo de `datosabiertos.diputacionalicante.es` (conjuntos de padrón, presupuestos, fiestas, banderas azules…) **no tiene ningún conjunto del BOP ni de boletines** (catálogo consultado el 10-12-2026). Tampoco se encontró RSS en los portales explorados.

### 3.2 Conclusión para la fuente

**No se puede listar por fecha y por emisor sin certificado.** No hay listing accesible: el área está prohibida por robots y el portal responde 403; sin listing no se puede descubrir el número de BOP de una fecha (y adivinarlo sería un bucle, prohibido). Lo único accesible sin certificado es el PDF de un issue **cuando ya se conoce** fecha y número (que es lo que hace SPIKE-04 desde `w3.alicante.es`). Filtrar por emisor exigiría extraer texto del PDF de ~5 MB por día (`internal/pdftext`) y raspar sin robots → **decisión de la puerta legal (H-01)**, no de este SPIKE. Si la fila legal de EXT-BOP no se firma, la fuente queda fuera.

## 4. DOGV — buscador por signatura y listado por fecha (listable: sí, vía API REST oculta)

### 4.1 Cómo está montado

El portal es Liferay con el buscador en un **iframe** a una SPA Angular (`/dogv-portal-frontend/es/resultat-dogv`), que habla con una **API REST no documentada en el portal** en `https://dogv.gva.es/dogv-portal`. El mapa de endpoints sale del bundle `main.js` (extracto en `dogv/api_map.txt`):

| Endpoint | Confirmado en vivo | Qué da |
|---|---|---|
| `GET /dogv-portal/dogv/latest?lang=es` | **200** | Último número del DOGV (nº 10511, 10-12-2026) con sus 62 disposiciones |
| `GET /dogv-portal/dogv?date=YYYY-MM-DD&lang=es` | **200** | El número de una fecha concreta, misma forma → **listado por fecha** |
| `GET /dogv-portal/dogv/obtenerIdDogv/{N}-{AAAA}` | **200** → `499661` | Resuelve la signatura al id interno (así funciona el buscador por signatura) |
| `GET /dogv-portal/busquedaAvanzada/organismosEmisores?lang=es` | **200** | 6.568 organismos emisores con id; **«Ayuntamiento de Alicante» = id 8720** (tipoOrganismo «A») |
| `POST /dogv-portal/dogv/search?lang=es&page=0&size=10&sort=…` | **400 ×3** | Búsqueda avanzada; ver 4.4 |
| `GET /dogv-portal/dogv/calendar?startDate=…&endDate=…` | no probado | Calendario de fechas con número (lo usa el calendario del buscador) |
| `GET /dogv-portal/dogv/{id}?ordenSumario=…` | no probado | El número por id con orden de sumario |
| `GET /dogv-portal/disposicion/{id}` y `/dogv-portal/disposicion/{id}/permalink` | no probado | Ficha de la disposición (texto) |

### 4.2 Forma real del listado por fecha (captura `dogv/api_latest.json`)

```json
{
  "cabecera": {"numeroDogv": 10511, "fecha": "Dijous, 10 de desembre de 2026", "any": "XLIX"},
  "disposiciones": [{
    "id": 499353,
    "titulo": "RESOLUCIÓN de 30 de noviembre de 2026, de la Dirección General de Función Pública, …",
    "seccion": {"id": 13, "descripcion": "II. AUTORIDADES Y PERSONAL"},
    "subseccion": {"id": 28, "descripcion": "A) OFERTAS DE EMPLEO PÚBLICO, OPOSICIONES Y CONCURSOS"},
    "paginaInicial": "5024",
    "organismo": "Conselleria de Economía, Hacienda y Administración Pública",
    "consolidacion": false,
    "fechaPublicacion": "10/12/2026",
    "codigoInsercion": "2026/38026",
    "numOrden": 0,
    "urlPdf": "/2026/12/10/pdf/2026_38026_es.pdf",
    "borrador": false
  }],
  "esBis": …, "fechaSumario": "10-12-2026",
  "codigoInsercion": null,
  "existeUrl": …,
  "urlPdf": "/2026/12/10/pdf/sumario_2026_10511_es.pdf"
}
```

La URL del PDF de cada disposición es `https://dogv.gva.es/datos/YYYY/MM/DD/pdf/{codigoInsercion}_{lang}.pdf` (con `/` por el código: `2026/38026` → `2026_38026_es.pdf`) y la del sumario completo, `…/pdf/sumario_{año}_{número}_{lang}.pdf`.

### 4.3 La búsqueda por signatura (`resultat-dogv?signatura=AAAA/N`)

- **Formato real de la signatura: `AAAA/N`** (año/número de inserción), igual que `codigoInsercion`: `2026/38026`. El robots.txt lo corrobora (`signatura=2020/2469`, `signatura=2022/2211`).
- Mecánica confirmada leyendo el bundle y comprobando el backend: `resultat-dogv?signatura=2026/38334` → `GET /dogv-portal/dogv/obtenerIdDogv/2026-38334` → **200** con el id `499661` (captura `dogv/api_id.json`). Con el id, la ficha es `disposicion/{id}`.
- La página `resultat-dogv` **no devuelve nada sin JavaScript** (shell Liferay con iframe vacío); lo que funciona sin navegador es el par REST: `obtenerIdDogv` + `disposicion/{id}`.

### 4.4 El listado por organismo: vocabulario sí, POST sin confirmar

El POST de búsqueda acepta en el cuerpo (`fillSearch` del bundle; **lista leída del bundle en vivo, no capturada: el extracto guardado en `dogv/api_map.txt` no incluye esa función, y el bundle completo no se versionó**): `texto`, `soloTitulo`, `tiposDocumentosId[]`, `seccionId[]`, `organismosEmisoresId[]`, `organismosPublicadoresId[]`, `legislaturas[]`, `numeroDocumento`, `fechaInicioPublicacion`, `fechaFinPublicacion`, `numeroDiarioOficial`, `fechaInicioDocumento`, `fechaFinDocumento`, `descriptoresOrganismosId[]`, `descriptoresGeograficosId[]`, `descriptoresTematicosId[]`, `enVigor`, `soloDerogadas`. Con `{"organismosEmisoresId":[8720], "fechaInicioPublicacion":…, "fechaFinPublicacion":…}` el backend respondió **400** con los tres formatos de fecha probados (`yyyy-MM-dd`, `dd/MM/yyyy`, `yyyyMMdd`), siempre con `HttpMessageNotReadableException` sobre `BusquedaDTO["fechaInicioPublicacion"]`. **El formato exacto de fecha del DTO quedó sin confirmar** y con él, el listado por emisor/fecha vía POST. Se dejó de probar a la tercera (cortesía). El listado por fecha vía GET (`/dogv?date=…`) sí está confirmado, y el filtro por emisor se puede aplicar en cliente con `organismo`.

### 4.5 Trampas

| Trampa | Detalle |
|---|---|
| **Todos los PDF están prohibidos por robots** | `Disallow: /datos/`: tanto el PDF del sumario como el de cada disposición. Listar metadatos es viable (la API es otra ruta); **servir el PDF no pasa el gate de robots** |
| La API no está documentada | Sale del bundle JS de la SPA: puede cambiar con una re-publicación del frontend. Las cabeceras no revelan versión |
| `cabecera.fecha` en valenciano aunque `lang=es` | «Dijous, 10 de desembre de 2026»; la fecha fiable es `fechaSumario` («10-12-2026»), y `fechaPublicacion` de cada ítem va en `dd/mm/yyyy` |
| `any` en romano | «XLIX» (año 49 de la serie); el año real hay que sacarlo de las fechas |
| Texto de la disposición en otra pieza | La ficha con el texto íntegro es `disposicion/{id}` (no probado en vivo); la búsqueda solo da metadatos |
| 6.568 organismos sin jerarquía visible | La tabla `organismosEmisores` incluye empresas históricas con `fechaBaja`; filtrar por `fechaBaja` vacía si se quiere vigilar |

## 5. Pleno — índice de sesiones en `w3.alicante.es` (listable: sí)

### 5.1 Los dos caminos

- **Web del Ayuntamiento (`www.alicante.es`):** `/es/contenidos/pleno-del-ayuntamiento` (enlaza el índice antiguo y el reglamento) y **una noticia por sesión**: `/es/noticias/pleno-ordinario-26-noviembre-2026`, `pleno-extraordinario-4-diciembre-2026`, `pleno-extraordinario-y-urgente-6-noviembre-2026`… La noticia da fecha y hora, la frase «se emite en directo a través del canal municipal de Youtube» y la documentación: «Orden del Día del Pleno ordinario de 26 de noviembre de 2026» como PDF.
- **Índice de sesiones (`w3.alicante.es`):** `https://w3.alicante.es/ayuntamiento/plenos/` («Consulta de sesiones del Pleno Municipal»), que es la fuente estructurada. (`/ayuntamiento/plenos` sin barra final redirige **301** a la misma ruta con barra.)

### 5.2 El índice (`w3_plenos.txt` + `w3_plenos_fila.html`)

- Muestra el **año en curso por defecto** (2026) y admite el histórico **1999–2027** con un `<select name="anyo">` que se envía por GET a la misma página: `?anyo=2025` (**200**, 34 enlaces de documentos). Sin paginación por sesión.
- Una fila por sesión (una tarjeta `<div class="card">`; los href están en la nueva captura `pleno/w3_plenos_fila.html`) con: **día**, **clase** («Ordinario», «Extraordinario», «Extraordinario y Urgente») y hasta tres enlaces:
  - **Extracto:** `href="extracto.php?fecha=26%2F11%2F2026&sesion=1"` con `title="Ver el extracto del pleno de fecha 26/11/2026"` (ninguno se pidió).
  - **Orden del día:** `href="descarga-documento.php?tipo=1&fecha=26%2F11%2F2026&sesion=1"` → **200, application/pdf, 134.100 B**. **El tamaño viene del contador de bytes de curl, no de una cabecera**: la respuesta va `Transfer-Encoding: chunked`, sin `Content-Length` (`pleno/tipo1.headers`).
  - **Acta:** `href="descarga-documento.php?tipo=2&fecha=24%2F09%2F2026&sesion=1"` → **200, application/pdf, 961.212 B**, también del contador de curl (misma forma `chunked`, `pleno/tipo2.headers`). **Solo aparece cuando está publicada**: las sesiones de octubre–diciembre de 2026 no tienen acta todavía en el índice capturado (salvo la urgente del 08-10).
- **Clave de sesión = `(fecha, sesion)`**: un mismo día puede tener dos o tres sesiones (el 08-10-2026 tiene `sesion=2` Extraordinario y `sesion=3` Extraordinaria y Urgente; el ordinario del 26-11 y el del 24-09 van con `sesion=1`; el 05-02-2026, `sesion=3`; y el 04-12-2026, aunque es una sola tarjeta ese día, va con `sesion=2`). El número de `sesion` no es ni el número de pleno del año ni el ordinal de la tarjeta: hay que copiarlo del `href`, no contarlo.
- Extras de la página: línea «Próximo Pleno» («Próximamente se publicará la fecha del siguiente pleno» el día de la captura) y una «Búsqueda por extracto» que llama a `busqueda.php` (no probada).

### 5.3 La forma de la URL del orden del día (S3)

Dos formas coexisten y **no son convertibles entre sí**:

1. **w3 (índice):** `descarga-documento.php?tipo=1&fecha=DD%2FMM%2FYYYY&sesion=N` — renderizador con la clave de sesión; es el que se puede construir desde el listado.
2. **www (noticia):** PDF directo en `https://www.alicante.es/sites/default/files/documentos/AAAAMM/<nombre-libre>.pdf` — el de la sesión del 26-11-2026 es `documentos/202611/decreto-y-orden-2026-16.pdf`; el `<a>` de la noticia lo declara con sus metadatos, capturados en `pleno/noticia_pdf.html`: `<a href="https://www.alicante.es/sites/default/files/documentos/202611/decreto-y-orden-2026-16.pdf" type="application/pdf; length=130540" download="" target="_blank">Orden del Día del Pleno ordinario de 26 de noviembre de 2026</a>`. **El nombre de archivo es libre** («decreto-y-orden-2026-16»): no se puede inferir desde la fecha; hay que cogerlo del `href` de la noticia. Coincide con la forma `AAAAMM` que ya anotaba ARRANQUE §2.1.

### 5.4 Actas y vídeo (S4: `CouncilSession`)

- **Actas: sí**, como PDF `descarga-documento.php?tipo=2&…` en el índice de w3, con retraso (las últimas sesiones aún no la tienen).
- **Vídeo: solo el canal.** La noticia dice «se emite en directo a través del canal municipal de Youtube» y enlaza **`http://www.youtube.com/user/AytoAlicante`** — el canal, no una URL por sesión. Enlace por sesión a la emisión/acta en vídeo: no observado.
- **Agenda (`agenda[]`):** el texto de los puntos está dentro del PDF del orden del día (haría falta `internal/pdftext`); el índice HTML no lo da.

## 6. Cruce con los modelos (ARRANQUE §4)

`BulletinEntry` (`bulletin`, `number`, `date`, `issuer`, `title`, `kind`, `url`, `pdf_url`):

| Campo | BOE | BOP | DOGV |
|---|---|---|---|
| `bulletin` | `BOE` | `BOP` (fuente bloqueada, véase §3) | `DOGV` |
| `number` | `diario.numero` (nº del BOE) | nº del BOP dentro de la URL del PDF (`03_167`) | `cabecera.numeroDogv` |
| `date` | `metadatos.fecha_publicacion` (`AAAAMMDD`) | la fecha de la URL del PDF | `fechaSumario` (`dd-mm-yyyy`; `cabecera.fecha` va en valenciano) |
| `issuer` | texto de `titulo` («del Ayuntamiento de Alicante/Alacant»); el campo `departamento` es genérico (9525) | solo del PDF | `organismo` de cada disposición («Ayuntamiento de Alicante» existe en la tabla con id 8720) |
| `title` | `item.titulo` | solo del PDF | `titulo` de la disposición |
| `kind` | `seccion.nombre` (+ `epigrafe.nombre`) | solo del PDF | `subseccion.descripcion` |
| `url` | `url_html` (no `url_xml`: prohibida por robots) | — | ficha `disposicion/{id}` (no probada) |
| `pdf_url` | `url_pdf.texto` (`/boe/dias/…`, permitido) | PDF del issue (accesible, pero robots prohíbe el árbol) | **`/datos/…`: prohibida por robots** |

`CouncilSession` (`body`, `number`, `kind`, `date`, `agenda[]`, `stream_url`, `minutes_url`):

| Campo | Fuente Pleno |
|---|---|
| `body` | `pleno` (la JGL tiene su propio índice hermano: `w3.alicante.es/ayuntamiento/organos-colegiados-municipales/sesiones`, enlazado, no capturado) |
| `number` | `sesion` del índice w3 — **es el ordinal dentro del día, no del año** |
| `kind` | texto del índice: `Ordinario`, `Extraordinario`, `Extraordinario y Urgente` |
| `date` | `fecha` del índice (`DD/MM/YYYY`, URL-encoded como `%2F`) |
| `agenda[]` | dentro del PDF del orden del día; hace falta `pdftext` |
| `stream_url` | solo el canal `youtube.com/user/AytoAlicante`; por sesión, no observado |
| `minutes_url` | `descarga-documento.php?tipo=2&fecha=…&sesion=…` cuando existe (con retraso) |

## 7. Lo no confirmado y riesgos

- **BOP:** la forma del listing interno de `/bop2/` (por fecha y por emisor) queda **sin confirmar**: el área responde 403 y su robots.txt la prohíbe. No se probó ningún User-Agent alternativo (prohibido). Tampoco hay confirmación de RSS ni de una web moderna del BOP fuera de `dip-alicante.es` (ninguna pista apareció en los tres hosts de la Diputación explorados). El número de BOP de una fecha solo se conoce si ya lo tienes (vía fichas de `w3.alicante.es`, como SPIKE-04).
- **DOGV:** el formato de fecha del POST de búsqueda (y con él el listado por emisor+fecha vía API) quedó sin confirmar tras tres formatos rechazados; la lista de campos de `BusquedaDTO` viene de leer el bundle en vivo, no de una captura (el extracto de `api_map.txt` no incluye `fillSearch`). `calendar`, `disposicion/{id}`, `{id}?ordenSumario` y `busqueda.php` del extracto del Pleno no se pidieron (la petición del POST no cubre esos GET, y la cortesía del SPIKE manda parar cuando el dato ya no es imprescindible). La ficha pública `resultat-dogv` requiere JavaScript; lo confirmado es el par REST que la alimenta.
- **BOE:** el patrón de `titulo` de los ítems del Ayuntamiento está observado en un solo día (14-10-2026); los 09 y 08-12 no traían ningún anuncio de Alicante. Cómo exactamente aparecen los anuncios de contratación del Ayuntamiento (sección V) queda sin muestra: tocaría esperar un día con anuncios, no escanear fechas en bucle. La documentación de la operación `sumario` en el explorador de la API se capturó solo como texto recortado: **los nombres `APIsumarioBOE.pdf` y el XSD del sumario se leyeron en la página en vivo y no hay captura de ellos**; el PDF técnico no se descargó y el XSD no se pidió (la forma real quedó evidenciada por la respuesta JSON cruda y el XML, no por el esquema).
- **Pleno:** los PDF no se versionaron (cuerpo descartado en las sondas): el interior del orden del día y del acta queda sin captura, y con él la forma de `agenda[]`; los tamaños 134.100 y 961.212 B son del contador de curl, no de cabeceras. `extracto.php` y `busqueda.php` sin probar (los href ya están capturados en `pleno/w3_plenos_fila.html`).
- **`docs/sources.md`** sigue sin existir en el repo; la fila `#publicaciones` que pide S1 se redactará al crearlo, con este SPIKE y sus capturas como evidencia.
- **Riesgo de forma:** toda la API del DOGV sale de un bundle JS sin documentar (puede cambiar sin aviso); el índice del Pleno depende de las clases/estructura de una página PHP antigua estable pero sin contrato; el filtrado del BOE depende de la redacción del `titulo` del BOE.
- **Riesgo legal:** tres hallazgos para la puerta H-01: (1) el árbol del BOP prohibido por robots + 403 — la fuente EXT-BOP no puede activarse sin decisión del propietario; (2) los PDF del DOGV bajo `Disallow: /datos/` — el comando podría listar metadatos pero no servir sus PDF; (3) el `url_xml` del BOE prohibido — usar `url_html` o el PDF.
