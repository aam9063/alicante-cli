# SPIKE-03 · Normativa municipal: recorrer las áreas y medir la extracción de PDF (10 de diciembre de 2026)

Tarea: `odd/tasks/SPIKE-03-normativa.md` (T1–T6). Trabajo de campo con `curl` y un programa
de medición en Go puro, User-Agent `alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)`.

- **Recursos:** 48 recursos (50 peticiones, 2 repetidas y declaradas), todas GET de lectura a `www.alicante.es` (desglose y excepciones honestas en `testdata/normativa/peticiones-resumen.md`). Una a la vez por host y con la pausa de 10 s que pide el `Crawl-delay` del robots. Todo devolvió 200 a la primera; **ni un 403, ni un 429, ni página anti-bot**. Sin reintentos y sin bucles.
- **Descargas de PDF:** 10, una por ficha, nada bajado dos veces (presupuesto de la carta cumplido).
- **Capturas:** `testdata/normativa/` (listados, fichas, robots, aviso legal, los 10 PDF y las muestras de extracción). Teléfonos y correo del pie municipal enmascarados como en SPIKE-04; `scripts/scan_pii.sh` en verde.
- **Solo lectura:** no se envió ningún formulario, no se identificó nadie, no se tocó `sedeelectronica`, `w3` ni `bpm`.

## 1. Legal y `robots.txt` (T1)

| Recurso | Resultado |
|---|---|
| `https://www.alicante.es/robots.txt` | **200 el 10-12-2026** (captura `testdata/normativa/robots.txt`). Drupal estándar: `User-agent: *`, `Crawl-delay: 10`, despermite `/admin/`, `/search/`, `/user/*`, `/includes/`, `/misc/`, `/modules/`, `/profiles/`, `/scripts/`, `/themes/` y ficheros internos (`cron.php`, `update.php`...). **No bloquea** `/es/normativa`, las fichas ni `/sites/default/files/documentos/...`: el corpus es rastreado-legal con `Crawl-delay: 10` |
| Aviso legal `https://www.alicante.es/es/contenidos/aviso-legal` | **200 el 10-12-2026** (captura `testdata/normativa/aviso-legal.html`, recortada). LSSI 34/2002; titular Ayuntamiento de Alicante (Plaza del Ayuntamiento 1, CIF P-0301400-H; dominios `www.alicante.es`, `www.alacant.es`, `sedeelectronica.alicante.es`). «Todos los derechos están reservados. No está permitida la modificación de la Web ni de sus contenidos»; «Pueden ser reproducidos libremente y para fines no lucrativos por cualquier persona perteneciente a una institución de carácter educativo o investigador, siempre y cuando se cite la fuente». La CLI lee con cita y sin modificar nada: encaja igual que en SPIKE-02 y SPIKE-04 |

Consecuencia operativa: el sincronizador de normativa (`regs sync`) tiene que ir a ≤1 petición/10 s por host y cachear; la caché de 24 h del ARRANQUE §13 ya cubre el ritmo real.

## 2. Todas las áreas y recuento real (T2)

La portada `https://www.alicante.es/es/normativa` (captura `testdata/normativa/listado/normativa.index.html`, entradas en `normativa.index.entries.json`) es **un único listado Drupal sin paginación** con las **154 normas** (el ARRANQUE decía «más de 150»: confirmado) agrupadas por la taxonomía `Tipo` de dos niveles (`h3.lineage-item`).

Recuento real por tipo (listado completo, una sola página):

| Tipo (`lineage`) | Normas |
|---|---|
| Ordenanzas fiscales › Impuestos | 5 |
| Ordenanzas fiscales › Tasas | 22 |
| Ordenanzas fiscales › Precios públicos | 13 |
| Ordenanzas fiscales › Contribuciones especiales | 2 |
| Ordenanzas reguladoras | 37 |
| Reglamentos | 32 |
| Estatutos | 5 |
| Decretos y acuerdos | 5 |
| Instrucciones | 23 |
| Otra normativa | 10 |
| **Total** | **154** |

Por **áreas**, las normas llevan etiqueta(s) de «Clasificación» (taxonomía `area-tematica`) y cada área tiene su listado filtrado en `https://www.alicante.es/es/normativa/<área>`. **Existen 20 filtros**: las 18 áreas temáticas del menú más `el-ayuntamiento` y `la-ciudad` (los 8 URLs del ARRANQUE §14 son un subconjunto; faltaban `urbanismo-y-vivienda`, `deportes`, `educacion`, etc.). Capturas y entradas en `testdata/normativa/listado/area.*.html` + `.entries.json`.

| Área (`/es/normativa/<área>`) | Normas | Desglose por tipo |
|---|---|---|
| `urbanismo-y-vivienda` | 43 | Instrucciones 23, Reguladoras 10, Impuestos 3, Estatutos 1, Precios públicos 1, Tasas 1, Contribuciones 1, Reglamentos 1, Otra 2 |
| `hacienda` | 42 | Tasas 21, Impuestos 5, Precios públicos 12, Contribuciones 2, Reglamentos 1, Otra 1 |
| `el-ayuntamiento` | 31 | Reglamentos 13, Reguladoras 8, Otra 7, Decretos 1, Tasas 1, Contribuciones 1 |
| `comercio-consumo-sanidad` | 14 | Reguladoras 9, Tasas 3, Reglamentos 1, Otra 1 |
| `servicios-sociales` | 12 | Reglamentos 5, Decretos 5, Estatutos 1, Reguladoras 1 |
| `trafico-y-transportes` | 10 | Reguladoras 5, Impuestos 1, Tasas 3, Reglamentos 1 |
| `cultura-y-ocio` | 9 | Precios públicos 3, Tasas 3, Reguladoras 2, Reglamentos 1 |
| `medio-ambiente` | 9 | Reguladoras 4, Tasas 3, Reglamentos 1, Instrucciones 1 |
| `espacios-urbanos` | 6 | Reguladoras 3, Tasas 3 |
| `seguridad-ciudadana` | 6 | Reguladoras 3, Tasas 1, Reglamentos 2 |
| `deportes` | 5 | Precios públicos 2, Reguladoras 1, Reglamentos 2 |
| `empleo-y-empresa` | 5 | Estatutos 1, Precios públicos 2, Tasas 2 |
| `educacion` | 3 | Estatutos 1, Precios públicos 1, Reglamentos 1 |
| `fiestas-de-la-ciudad` | 3 | Reguladoras 3 |
| `la-ciudad` | 3 | Reguladoras 1, Reglamentos 2 |
| `limpieza-y-gestion-de-residuos` | 3 | Tasas 1, Reguladoras 2 |
| `nuevas-tecnologias` | 4 | Precios públicos 2, Reguladoras 2 |
| `turismo` | 2 | Estatutos 1, Reguladoras 1 |
| `gente-joven` | 1 | Precios públicos 1 |
| `asociacionismo-y-participacion` | 1 | Reglamentos 1 |

Ojo: la **suma da 212 y no 154** porque muchas normas van etiquetadas con dos o más áreas (p. ej. `contribuciones-especiales` lleva Hacienda y Urbanismo y vivienda). La **unión de los 20 filtros es exactamente 154**: cubren todo el corpus, no queda ninguna norma sin área.

Para `subkind` del modelo (S6): los tres niveles reales que da la fuente son `área` (Clasificación), `kind` (nivel 0 del Tipo: ordenanza fiscal / ordenanza / reglamento / estatutos / decreto / instrucción / otra) y `subkind` (nivel 1: impuestos, tasas, precios públicos, contribuciones especiales). La pareja `(nivel 0, nivel 1)` es la que mapea a `kind`/`subkind` del ARRANQUE §4.

## 3. Qué se saca del listado y qué solo vive en el PDF (T3)

Estudiado con el listado y 15 fichas (capturas `testdata/normativa/ficha.*.html`; detalle en `peticiones-resumen.md`).

**Del listado** (portada o por área) sale solo:
- `title` (enlace del teaser) y el `Tipo` de dos niveles (cabecera del grupo `h3.lineage-item`),
- el `node id` Drupal en el marcado (`id="node-normativa-92"`), útil como `id` estable,
- la URL de la ficha `/es/normativa/<slug>`.

**De la ficha** (una petición más por norma) sale además:
- `Tipo` completo (taxonomía, campo `field-normativa-tipo`),
- `Clasificación` (áreas, con enlaces a `/es/area-tematica/<slug>`),
- `Servicio` responsable (p. ej. «Secretaría General del Pleno»),
- `Última actualización` (p. ej. 24/02/2015),
- la URL del PDF con su tamaño en el marcado (`field-normativa-documento`, `type="application/pdf; length=..."`, enlace directo `/sites/default/files/documentos/...` más alias `/es/file/<nombre>`); algunas fichas llevan un segundo PDF (p. ej. el decreto tiene su modificación de 2015 aparte).

**Solo dentro del PDF**:
- la **aprobación** con órgano y fecha exacta: «Texto definitivo aprobado por el Pleno de 27 de marzo de 2025» (`approved_by`, `approved_at`),
- el **BOP de publicación** con número y fecha: «BOP: nº 82, de 2 de mayo de 2025» (`bulletin`),
- los **artículos** con su texto, títulos, capítulos y secciones (`articles[]`, `path`),
- cuotas y tablas (tarifas IBI/IAE/tasas, límites Ld/Le de la acústica),
- entrada en vigor, disposiciones adicionales/finales.

Es decir: `in_force_from` y los artículos exigen bajar y extraer el PDF; el índice no los da. El campo `sha256` se calcula sobre la descarga.

## 4. Estudio de extracción: 10 PDF variados (T4)

Selección (capturas en `testdata/normativa/pdf/`, hashes en su `README.md`): **fiscal con tablas** ×2 (IAE con cuotas y tabla, tasa de residuos con tarifas), **reglamentario largo** ×1 (reglamento de Policía Local, 119 artículos), **urbanística** ×1 (Normas Urbanísticas Texto Refundido 7, 157 páginas — el único candidato urbanístico de la muestra de fichas y **no es escaneado**: lleva capa de texto completa), y **formas raras** ×6: ordenanza de acústica (tablas Ld/Le, 78 p.), ordenanza de limpieza (96 art.), ZBE (viñetas y esquemas), instrucción 2/2017 (que es la **página del BOP**, no una memoria), ordenanza de vertidos de 2009 (forma antigua, 20 p.) y **decreto de estancias diurnas, escaneado sin capa de texto** (10 p.). Quedaron fuera del presupuesto por variación ya cubierta: playas, fiestas, estatutos y la modificación del IBI de 2026.

Métricas por PDF (número de artículos distintos detectados y cuántas cabeceras quedan "bien partidas", en línea propia; detalle completo en `testdata/normativa/extraccion/metricas.md` y muestras `go-*.muestra.txt` / `pdftotext-*.muestra.txt`):

| PDF (páginas) | Especialidad | Artículos | Go puro: partidos | `pdftotext` (xpdf 4.00): partidos | Ruido |
|---|---|---|---|---|---|
| `iae.pdf` (17) | fiscal con tablas | 8/8 en ambos | 7 | 7 | Empate: viñetas del preámbulo salen como `o.` en el Go |
| `tasa-residuos.pdf` (17) | fiscal, tarifas | Go **7/10**, xpdf 10/10 | 6 | 9 | **El Go pierde la página 1 entera** (`unexpected delimiter '>'`): sin cabecera ni artículos 1º–3º, y sin avisar |
| `normas-urbanisticas-v7.pdf` (157) | urbanística larga | 169/169 en ambos | 345 (con repeticiones) | 206 | Go: 524 fragmentos sueltos de columnas (`-nº 1`, letras `A/B/C/K/L/T/D` del índice); xpdf los limpia |
| `zbe.pdf` (28) | regulación con esquemas | 17/17 en ambos | 4 | 17 | Go: viñetas `➢` sueltas y cabeceras corridas |
| `acustica.pdf` (78) | tablas de límites | 79/79 en ambos | 100 | 12 | Ninguno parte limpio (documento multicolumna): Go funde columnas (182 sueltos tipo `L d`); xpdf da el bloque por capítulo en una línea. La partición por expresión regular sobre `Artículo N. <título>` funciona en ambos |
| `limpieza.pdf` (67) | regulación larga | 96/96 en ambos | 9 | 100 | Go saca el texto completo **sin saltos de línea** (artículos corridos); xpdf lo parte impecable |
| `reg-policia-local.pdf` (39) | reglamento largo | 119/119 en ambos | 46 | 119 | Mismo patrón: Go completo pero corrido; xpdf perfecto |
| `instruccion-patio-ingles.pdf` (2) | página del BOP | 0 (no lleva artículos) | — | — | Ambos la leen; el `BOP Nº 77 de 24/04/2017` está en el rótulo del boletín |
| `vertidos.pdf` (20) | 2009, forma antigua | 23/23 en ambos | 17 | 23 | Go completo pero corrido |
| `decreto-estancias-diurnas.pdf` (10) | **escaneado** | 0 | **0 (10 páginas vacías)** | **0 (10 bytes)** | Sin capa de texto: ni Go ni xpdf; solo OCR u original digital |

Tiempos del extractor Go: 1 ms a 373 ms por PDF, corpus completo ~0,84 s. `pdftotext` tampoco es cuello de botella.

### Sello CSV

En los **diez PDF no hay ni una letra suelta del sello CSV en la capa de texto**: 0 secuencias tipo hash (≥16 hex), 0 apariciones de `CSV`, y en `pdftotext` solo 17 líneas de una letra en el Texto Refundido (letras de clasificación urbanística del índice, no sello). El sello vertical que teme el ARRANQUE §14 aparece en los **PDF escaneados** (como el decreto de estancias diurnas), y ahí la capa de texto no existe: no hay letras que ensuciar, no hay texto en absoluto. El **ruido real** de estos originales digitales es otro y se limpia con post-procesado: viñetas convertidas en letras (`O`, `o.`, `➢`), ejes de tabla (`Ld`, `Le`) y columnas del índice del refundido.

### Comparación y limitaciones honestas

- **Contenido:** salvo el fallo de página, los dos extractores ven los mismos artículos; la diferencia está en la **forma**: `GetPlainText` de `ledongthuc/pdf` (v0.0.0-20261209143936, fork de `rsc/pdf`; licencia BSD-3 según el fichero `LICENSE` del módulo: «Copyright (c) 2009 The Go Authors») reconstruye mal el orden de líneas — artículos corridos sin salto, columnas fundidas, viñetas sueltas —, mientras `pdftotext` da el texto listo para partir por regex con 1–3 líneas de limpieza.
- **Fiabilidad:** el peor caso para el contrato JSON es el fallo **silencioso** del Go (tasa-residuos: una página menos sin error en la salida del programa, solo marcada en el texto). Con `pdftotext` no hubo ni un caso así en el corpus.
- **No confirmado / límites del estudio:** (1) no OCR el decreto escaneado — la métrica ahí es «sin capa de texto», no calidad de OCR; (2) el sello CSV se declaró ausente **en esta muestra de 10**; una fuente escaneada futura (p. ej. un BOP viejo bajado de `dip-alicante.es`) puede reintroducir las letras sueltas que menciona el ARRANQUE; (3) solo probé el extractor que el ARRANQUE nombraba (`ledongthuc/pdf`); no probé `dslipak/pdf` ni `pdfcpu`; (4) la modificación del IBI de 2026 y las normas de tramitación (SRC-PROY) quedan fuera: SRC-PROY vive en `w3.alicante.es/ayuntamiento/iniciativas-normativas/` (enlazado desde la portada) y es otra fuente con su propia fila legal.

## 5. Recomendación (T5)

**D-03 (lenguaje): Go se queda.** No se reabre: Go puro cubre el corpus salvo dos casos — el decreto de estancias diurnas, sin capa de texto, y `tasa-residuos`, donde pierde la página 1 entera y sin avisar (7/10 artículos) —; en los otros 8 PDF con capa de texto saca los artículos completos (169/119/96/79/23/17/8/0) y el cuello de botella no es el lenguaje sino la partición de texto. La salida de emergencia tampoco hace falta.

**Decisión de extracción: motor por capas con `pdftotext` opcional detectado por `doctor`, y Go puro como reserva.**
1. Si `pdftotext` está (el `doctor` lo comprueba con `exec.LookPath` y reporta la variante (xpdf o poppler) además de la versión — las métricas de arriba valen para xpdf 4.00 y el reparto de líneas puede diferir con poppler): es el motor preferente. Particiones limpias (96/96, 119/119, 23/23, 17/17) sin fallos silenciosos.
2. Si no está: `ledongthuc/pdf` cubre el corpus salvo dos casos — el decreto escaneado, sin capa de texto, y `tasa-residuos`, donde pierde la página 1 en silencio (7/10 artículos) —, con `extraction_quality: low` cuando (a) el texto sale sin saltos de línea (medible: proporción de cabeceras `Artículo` al inicio de línea) o (b) una página falla sin perder el resto; y `extraction_quality: none` (solo metadatos) para PDFs sin texto.
3. La partición de artículos no debe fiarse del motor: se hace **a posteriori por regex** (`Art[ií]culo Nº` / `Art. N` + TÍTULO/CAPÍTULO/Sección), que es lo que hace que el 100 % del corpus sea utilizable con cualquiera de los dos motores.
4. Para `internal/source/normativa/` esto significa: paquete puro (sin `net/http` ni binario externo), un interfaz `textExtractor` con dos implementaciones (`poppler`/xpdf si el binario existe, `ledongthuc` como fallback) y el campo `extraction_quality` por norma. La dependencia Go **no hace falta añadirla a `go.mod` ahora** (SPIKE-03 decide, no implementa; L4): se añadirá en la tarea de implementación. Si se añade, `go mod tidy` y gate en verde, como pide la carta.
5. OCR no: para el decreto escaneado la CLI debe señalar `extraction_quality: none` y enlazar el original; el OCR es un tema aparte (y hoy no hay motor OCR en Go puro de calidad; no se propone).

**D-10 (parser HTML): `golang.org/x/net/html` es suficiente; no se justifica `goquery`.** El HTML es Drupal estable y sin JS en el camino de datos: grupos `h3.lineage-item`, teasers `li > div[about]`, fichas con clases de campo fijas (`field-normativa-tipo`, `field-normativa-documento`, bloque `Clasificación`, `views-field-field-area-tematica`). Con un helper de 20 líneas de atributos `class` + `div[about]` se parsea todo. `Crawl-delay: 10` respetado.

## 6. Qué queda para la implementación (fuera de este SPIKE)

- El paquete `internal/source/normativa/` con el listado (portada + por área como filtro), ficha y PDF, y el índice FTS (`regs search`) — L4 de la tarea.
- Filas de `docs/legal.md` y Feature Map correspondientes cuando nazca el comando `regs`.
- Vigilancia de cambios de la portada (nuevas normas) copiando el patrón `notice`.

---

## Log

- **L1** (10-12-2026): `curl` + programa de medición en Go en un módulo temporal fuera del repositorio (`github.com/ledongthuc/pdf` BSD-3). 48 recursos en 50 peticiones (2 repetidas y declaradas), 0 errores HTTP, 0 reintentos. Tareas T1–T6 completadas. Capturas, métricas y muestras en `testdata/normativa/`. Recomendación: Go se queda (D-03), motor de texto por capas con `pdftotext` opcional en `doctor` (go puro como reserva) y `x/net/html` para D-10.
