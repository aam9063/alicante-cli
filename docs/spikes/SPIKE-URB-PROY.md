# SPIKE-URB-PROY · Normativa urbanística (SRC-URB) y proyectos de reglamentos (SRC-PROY): captura de las dos secciones (11 de diciembre de 2026)

Trabajo de campo, sin código: capturar las dos secciones que la condición
«go condicionado» de las filas SRC-URB y SRC-PROY de `docs/legal.md` exige antes
de escribir sus paquetes. User-Agent `alicante-cli/0.0-spike
(+https://github.com/aam9063/alicante-cli)`.

- **Peticiones:** 23 en el cable, 20 recursos (3 repetidos y declarados en
  `testdata/urbanismo/peticiones-resumen.md`: dos 301 resueltos una vez y un
  fallo de escritura local tras un 200 del servidor). Todas GET de lectura;
  ninguna URL adivinada: cada una salió de un enlace de una página ya leída.
  **Ni un 403, ni un 429, ni página anti-bot.** Sin reintentos de error.
- **Cortesía:** una petición a la vez, pausa de 10 s entre peticiones.
- **Capturas:** `testdata/urbanismo/` y `testdata/proyectos/` (inventarios en
  sus `README.md`, desglose de peticiones en `peticiones-resumen.md`).
  Teléfonos y correo del pie enmascarados como en SPIKE-03 y SPIKE-04;
  `scripts/scan_pii.sh` en verde.
- **Solo lectura:** no se envió ningún formulario, no se identificó nadie, no se
  suscribió nadie a nada, no se tocó `sedeelectronica` ni `bpm`.

## 1. Legal y `robots.txt` (ya cubiertos; sin peticiones nuevas)

Las dos filas legales ya llevan el aviso legal y los robots de ambos hosts
verificados y capturados el 10-12-2026, y volver a pedirlos no añade evidencia:

| Recurso | Estado | Evidencia |
|---|---|---|
| `robots.txt` de `www.alicante.es` | 200 (10-12-2026): Drupal estándar, `Crawl-delay: 10`, no bloquea ni los contenidos, ni las fichas `/es/normativa/…`, ni `/sites/default/files/documentos/…` | `testdata/normativa/robots.txt` (SPIKE-03 §1) |
| `robots.txt` de `w3.alicante.es` | **404** (10-12-2026): no publica robots; la cortesía la impone el código | `testdata/oposiciones/robots/` (SPIKE-04 §1) |
| Aviso legal `https://www.alicante.es/es/contenidos/aviso-legal` | 200 (10-12-2026): LSSI 34/2002, titular Ayuntamiento de Alicante; reproducción libre sin lucro citando la fuente y sin modificar los contenidos; `w3.alicante.es` enlaza el mismo documento | `testdata/normativa/aviso-legal.html`, `testdata/oposiciones/aviso-legal/` (SPIKE-02 §1, SPIKE-03 §1, SPIKE-04 §1) |
| Ley 37/2007 | Leída en origen el 2026-12-11 | SPIKE-LEGAL-37-2007 |

Consecuencia operativa, igual que SPIKE-03 y SPIKE-04: una petición a la vez por
host, `Crawl-delay: 10` en `www`, y en `w3` la pausa la marca el código. Las dos
secciones caben en la caché por fuente del ARRANQUE §13.

## 2. URLs leídas y recuento real

Detalle completo (recursos, tamaños y capturas) en
`testdata/urbanismo/peticiones-resumen.md`.

### 2.1 SRC-URB · Normativa urbanística

- `https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal`
  **200** (captura `testdata/urbanismo/listado/…`). Es **una página de
  contenidos Drupal** (`node-contenidos-44439`, campo `field-name-body`), no una
  vista: tres bloques `h2` con listas `li` que enlazan fichas de
  `/es/normativa/<slug>` **33 fichas únicas** (34 enlaces, uno repetido):

  | Bloque (`h2`) | Fichas |
  |---|---|
  | Ordenanzas | 12 |
  | Instrucciones | 14 |
  | Criterios interpretativos | 7 (cada una con su expediente `URCI…` en texto plano) |
  | **Total** | **33** |

- Cada anotación oficial (BOP y fecha, o «Entra en vigor…», o el expediente) va
  en **texto plano tras el enlace**, no estructurada.
- La sección que nombra el ARRANQUE §2 como segunda mitad de la fuente
  (`w3.alicante.es/urbanismo/normativa/descarga_documento.php?codigo=N`)
  **no se encontró enlazada en ninguna página leída**:
  - el listado urbanístico de `www` solo enlaza la portada de `w3` y
    `/profesionales-organismos` (servicios para entidades; sin normativa),
  - la portada de `w3` (captura `testdata/urbanismo/w3/portada.html`) ofrece de
    urbanismo solo los visores de Plan General (`/urbanismo/pgmoa-1987`,
    `/urbanismo/pgou-1987`, capturado el primero: un visor de cartografía
    manejado por JS con `home.php?vista=1..3`, no un listado HTML) y los
    registros urbanísticos.
  No se adivinó la URL (regla de la tarea): **la implementación de URB-01 puede
  construirse solo con `www.alicante.es`**; los PDF de las 33 fichas viven en
  `www.alicante.es/sites/default/files/documentos/…`, no en `w3`.

### 2.2 SRC-PROY · Proyectos de reglamentos y consultas públicas

Camino seguido, todo por enlaces: portal → sección de relevancia jurídica →
listado en `w3`.

- `https://www.alicante.es/es/gobierno-abierto` **200** (captura
  `testdata/proyectos/listado/gobierno-abierto.html`). El menú de transparencia
  enlaza «Proyectos de reglamentos y ordenanzas» dentro de «Información de
  relevancia jurídica». **No existe ninguna sección de «consultas públicas»
  enlazada en la portada**: la única cadena «consulta» es el botón de los
  indicadores ITA. La exposición pública no tiene sección propia: vive fase a
  fase dentro del listado de iniciativas.
- `…/informaci%C3%B3n-de-relevancia-jur%C3%ADdica/proyectos-de-reglamentos-y-ordenanzas`
  **200** (captura `testdata/proyectos/listado/proyectos-de-reglamentos-…`):
  página puente con un enlace único: «Proyectos normativos en tramitación» →
  `https://w3.alicante.es/ayuntamiento/iniciativas-normativas/`.
- `https://w3.alicante.es/ayuntamiento/iniciativas-normativas/` **200** (captura
  `testdata/proyectos/listado/iniciativas-normativas.html`): **una sola página
  sin paginación con las 65 iniciativas** desde el ROP vigente:

  | Sección (`h2` / `h3`) | Iniciativas |
  |---|---|
  | Normas Municipales aprobadas › Reglamentos Orgánicos | 1 |
  | Normas Municipales aprobadas › Ordenanzas, Reglamentos y Normas de carácter general | 28 |
  | Normas Municipales aprobadas › Ordenanzas fiscales y de precio público | 33 |
  | Normas Municipales en tramitación › Ordenanzas, Reglamentos y Normas de carácter general | 3 |
  | **Total** | **65** |

  Más cuatro enlaces a páginas históricas por corporación
  (`anteriores/iniciativas20032007.php` … `iniciativas20152019.php`), no
  capturadas (fuera de presupuesto; declaradas en el registro de peticiones).
- Los 65 ítems extraídos están en
  `testdata/proyectos/listado/iniciativas-normativas.entries.json`.

## 3. Forma estable del listado y la ficha urbanística

Estudiado con el listado y 8 fichas (capturas `testdata/urbanismo/ficha/…`; una
por familia: criterio con anexos, instrucción 2021, instrucción de supervisión
2023, ordenanza reguladora ×2, fiscal de tasa, fiscal de impuesto y bases
reguladoras de 2014).

**Del listado** sale solo:
- el título y la URL de la ficha `/es/normativa/<slug>` (5 de los 33 enlaces en
  forma absoluta `https://www.alicante.es/es/normativa/…`, el resto relativa),
- el bloque (`h2`) al que pertenece,
- la anotación en texto plano (BOP número y fecha; «Entra en vigor…»;
  «Comisión municipal permanente…»; el expediente `URCI…` de los criterios).

**De la ficha** (la misma forma Drupal `node-normativa` de SPIKE-03) sale además:
- el `node id` estable (`id="node-normativa-<n>"`),
- `Tipo` con el lineage de dos niveles (`span.lineage-item`:
  «Ordenanzas fiscales › Impuestos», «Otra normativa», «Instrucciones»…),
- `Clasificación` (áreas con enlaces a `/es/area-tematica/<slug>`; puede llevar
  varias: la tasa urbanística lleva Hacienda, Medio ambiente y Urbanismo y
  vivienda),
- `Servicio` (en la muestra, siempre «Secretaría General del Pleno») y
  `Última actualización` (bloque `view-categorizacion`),
- `field-normativa-descripcion` (en los criterios repite título + expediente),
- `field-normativa-documento` con la URL del PDF y su tamaño
  (`type="application/pdf; length=…"`, enlace directo a
  `/sites/default/files/documentos/…`), y `field-normativa-anexos` con PDF
  adicionales (el criterio de la muestra lleva dos: «Informe de Planeamiento» e
  «Interpretación de la GVA»),
- bloques de ruido: «Contenido relacionado» (`view-contenidos-relacionados`) y
  la categorización con la Google Analytics config embebida: ignorar.

Las 8 fichas extraídas están en `testdata/urbanismo/ficha/fichas.entries.json`.

**Solo dentro del PDF** (dos descargados, `testdata/urbanismo/pdf/`):
- el articulado y su texto, capítulos y anexos (la ordenanza ICIO: 19 páginas;
  el criterio: 4 páginas, y su texto es un informe de interpretación, sin
  artículos),
- los datos de tramitación electrónica del expediente (rótulo CSV, ver §5).

## 4. Forma estable del listado de iniciativas (SRC-PROY)

**Es la mejor forma de las tres fuentes leídas hasta ahora** (mejor que la lista
de oposiciones de SPIKE-04): cada iniciativo es un

```html
<li class="list-group-item">
  <h4 class="asunto col-12">Título completo</h4>
  <p class="aprobacion_inicial col-12 col-md-6">…Aprobación inicial en Pleno de
     <a href="/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=…&sesion=…">31/10/2019</a></p>
  <p class="exposicion_publica col-12 col-md-6">…Exposición pública en el
     <a href="http://www.dip-alicante.es/bop2/pdftotal/…">B.O.P. nº 210 (05/11/2019)</a></p>
  <p class="aprobacion_definitiva col-12 col-md-6">…Aprobación definitiva / Dación de cuenta al Pleno:
     No hubo alegaciones.		Se da cuenta al pleno de
     <a href="https://w3.alicante.es/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=30/01/2020&sesion=1">30/01/2020</a></p>
  <p class="publicacion_bop col-12 col-md-6">…Publicación texto definitivo en el
     <a href="http://www.dip-alicante.es/bop2/…">B.O.P. n 244 (24/12/2019)</a></p>
</li>
```

- Las cuatro fases son clases `p` independientes y **opcionales**: las 65
  llevan aprobación inicial, 59 llevan exposición pública, 63 llevan aprobación
  definitiva (26 con fecha simple y 37 con la forma «No hubo alegaciones. Se
  da cuenta al pleno de <fecha>») y 62 llevan publicación del texto definitivo
  (todas las aprobadas; ninguna en tramitación). El listado con sus 65 ítems y
  sus fases exactas está en `iniciativas-normativas.entries.json`.
- La fecha de la aprobación inicial y de la definitiva enlazan el **acta de la
  sesión del Pleno** en `/ayuntamiento/plenos/descarga-documento.php?tipo=2&fecha=DD/MM/YYYY&sesion=N`
  (fuente SRC-PLENO, no esta).
- La exposición pública y la publicación definitiva enlazan el **PDF del BOP**
  en `http://www.dip-alicante.es/bop2/pdftotal/YYYY/MM/DD_NUM/…pdf` (121 enlaces
  externos; host de la Diputación, fuera de los hosts del Ayuntamiento).
- La «Aprobación definitiva» tiene **dos formas de texto**: una fecha simple, o
  «No hubo alegaciones. Se da cuenta al pleno de <fecha>» (26 y 37 de las 63
  que la llevan, en el listado completo).
- Los **documentos del proyecto** solo llevan las iniciativas «en tramitación»:
  `descarga-documento.php?r=SGP&a=YYYY&e=N` (3 en el listado, los tres
  capturados). El parámetro `a` es el año de la aprobación inicial del
  expediente, no el año en curso; `e` es un identificador interno opaco: no se
  puede reconstruir ni ordenar por él, solo usarlo tal cual.

**Qué vive solo en los PDF** (los tres capturados en `testdata/proyectos/pdf/`):
- el texto del proyecto: exposición de motivos + articulado (los estatutos
  ALDES: 23 páginas, artículos con forma `Art. N.`; la modificación de Mercados:
  57 páginas, texto corrido con secciones), y en el proyecto de 2018 del
  Consejo de Protección Animal **la capa de texto no existe: es un PDF
  escaneado** de 791 KB (0 bytes de texto con `pdftotext`; mismo caso que el
  decreto de estancias diurnas de SPIKE-03: `extraction_quality: none`).
- Las referencias de publicación y las fechas del trámite **no** están en el PDF:
  están en las fases del listado.

## 5. Trampas encontradas

1. **Listado urbanístico = página de contenidos, no una vista.** Los datos
   oficiales (BOP, expediente) van en texto plano tras el enlace, con `li` que
   mezclan enlaces relativos y absolutos (5 absolutos) y un **enlace
   duplicado** (`ordenanza-reguladora-del-regimen-funcionamiento-entidades-…`
   aparece dos veces dentro de Ordenanzas): deduplicar y normalizar URL antes de
   encolar fichas.
2. **Los criterios interpretativos no son instrucciones** aunque la taxonomía
   los tipa `Tipo: Instrucciones`: el dato propio es el expediente `URCI…`
   (texto en el listado y en `field-normativa-descripcion`) y llevan
   `field-normativa-anexos`. Un parser que confíe en `Tipo` los perdería como
   familia.
3. **El rótulo CSV SÍ está en la capa de texto** de los PDF urbanísticos
   recientes: el criterio de 2024 lleva en las cuatro páginas «Código Seguro de
   Verificación: 5f026112-34b2-4bee-b3379bb113fd2f1f Origen: Administración
   Identificador documento original: ES_L01030149_2024_19841722 Fecha de
   impresión: …». La muestra de SPIKE-03 no lo tenía (allí era 0 en 10 PDF): hay
   que filtrar ese pie por página antes de partir artículos.
4. **La sección de `w3` que nombra el ARRANQUE §2 no es alcanzable por enlaces.**
   `descarga_documento.php?codigo=N` no aparece enlazado en ninguna página
   leída; urbanismo en `w3` son visores de cartografía JS y registros. Si la
   implementación la necesitara, hay que preguntar al propietario por el camino
   de navegación real, no adivinar la URL.
5. **Fases opcionales y con dos formas** (iniciativas): la aprobación definitiva
   es fecha simple o «No hubo alegaciones…» (26 y 37 de 63). «En tramitación»
   (3 hoy) no es un estado uniforme: Mercados solo llega a exposición pública,
   los Estatutos ALDES llevan aprobación definitiva (26/11/2026) sin
   publicación, y Protección Animal (2018) solo tiene aprobación inicial y
   exposición pública. Los tres llevan su proyecto PDF.
6. **Fechas incoherentes en el propio listado de iniciativas**: la publicación
   definitiva del Reglamento Orgánico del Tribunal Económico dice «B.O.P n 244
   (24/12/2019)» con aprobación definitiva el 30/01/2020 (publicada antes de
   aprobarse); la de contribuciones especiales 2025 dice BOP del 01/08/2025 con
   dación de cuenta el 27/11/2025. El parser no debe ordenar ni validar por
   fechas: conservarlas verbatim (P-05) y dejar la incoherencia en la fuente.
7. **Fechas en tres formatos**: `31/10/2019` (dd/mm/yyyy) en las fases, fecha
   larga («5 de Octubre de 2026») en las novedades del portal, y mezcla de
   «nº»/«n » y erratas en los rótulos del BOP (`B.O.P. nº 210` / `B.O.P n 244`).
8. **El proyecto de Protección Animal (2018) es un PDF escaneado sin capa de
   texto**: solo metadatos y enlace al original (`extraction_quality: none`,
   igual que decidió SPIKE-03 para los escaneados).
9. **El proyecto de los estatutos ALDES cuenta la historia del organismo desde
   2000** dentro de su exposición de motivos: fechas de la norma dentro del PDF
   no coinciden con las del expediente del listado (el listado manda: es la
   fase).
10. **No hay paginación en ninguna de las dos secciones**; una sola página por
    listado (~117 KB el de iniciativas con 65 ítems). Cambios de clases
    (`list-group-item`, `asunto`, `aprobacion_inicial`…) romperían el parser:
    son la superficie estable.
11. **P-07 sin caso real:** ninguna página de «consultas públicas» con
    alegaciones de personas existía en el camino leído, así que no hubo nada que
    saltarse; queda documentado el criterio: si una página de exposición pública
    mostrara alegaciones de personas, no se descarga ni se indexa.

## 6. Qué pueden apoyar URB-01 y NORM-05

**URB-01 (normativa urbanística y criterios de interpretación):**
- Ordeño: la página `/es/contenidos/normativa-urbanistica-municipal` es el
  índice curado de la sección (33 fichas: 12 ordenanzas, 14 instrucciones, 7
  criterios con expediente `URCI…`).
- Ficha: forma Drupal `node-normativa` idéntica a la de SPIKE-03 (mismo paquete
  `normativa` puede reutilizar parser y modelo); PDFs en `www`, en
  `/sites/default/files/documentos/…`, con tamaño declarado en el marcado.
- Lo que falta en la ficha vive solo en el PDF; el criterio lleva anexos y rótulo
  CSV por página que filtrar.
- Sin `w3`: nada de URB-01 depende del host `w3`.

**NORM-05 (`regs drafts`: consultas públicas, exposición pública, aprobaciones):**
- El listado de iniciativas da las tres cosas de una vez, fase a fase y con
  referencia oficial: aprobación inicial (fecha + acta del Pleno), exposición
  pública (BOP número + fecha + PDF del BOP externo), aprobación definitiva
  (fecha o «no hubo alegaciones») y publicación del texto definitivo (BOP).
- «En tramitación» (3 hoy) es el estado draft: lleva el proyecto como PDF en
  `descarga-documento.php?r=SGP&a=YYYY&e=N` (enlace opaco, conservar tal cual).
- El texto definitivo no está aquí: remite a «Normativa municipal» (SRC-NORMA).
- El histórico por corporaciones (4 páginas en `anteriores/…`) queda para cuando
  el MVP lo pida, con su propio presupuesto de peticiones.
- Los PDF del BOP son externos (`www.dip-alicante.es`): enlazar, no bajar, salvo
  que EXT-BOP autorice otra cosa.

**Lo que un paquete necesitaría** (fuera de este SPIKE): cliente `httpx` por
host con pausa de 10 s y caché, parser del listado (`field-name-body` en www,
`list-group-item` en w3), parser de ficha Drupal compartido con `normativa`,
descarga y extracción de PDF con el motor por capas decidido en SPIKE-03, y
campos `unverified_publication` cuando la referencia venga solo del texto plano
del listado.

## 7. Lo no confirmado y límites

- El visor de cartografía `pgmoa-1987` (JS, `home.php?vista=1..3`) quedó sin
  estudiar a fondo: es planeamiento, no normativa; URB-01 no lo necesita.
- Los 25 fichas no capturadas del listado urbanístico y sus ~31 PDF: la forma ya
  está confirmada con 8 de 33; bajar el resto es trabajo de implementación con
  presupuesto propio.
- Las 4 páginas históricas de iniciativas (2003-2019) sin capturar: la forma
  puede diferir (corporaciones anteriores); declarado en el registro.
- `descarga-documento.php` solo se probó con los tres enlaces que la fuente
  ofrece; no se probaron variantes de `r`, `a` ni `e` que la fuente no enlaza.
- El PDF de Protección Animal es escaneado: sin OCR no hay texto (decisión ya
  tomada en SPIKE-03: `extraction_quality: none`).

---

## Log

- **L1** (11-12-2026): `curl`, 23 peticiones (20 recursos, 3 repetidos
  declarados), 0 errores del portal, 0 reintentos de error. Capturas y registros
  en `testdata/urbanismo/` y `testdata/proyectos/`. `scripts/scan_pii.sh` en
  verde. Condición de las filas SRC-URB y SRC-PROY: cumplida; queda la firma de
  cierre (§13) para quien corresponda.

## Revisión

La revisión de esta captura está en `odd/reviews/SPIKE-URB-PROY.md`, con los recuentos contrastados, la cortesía de las peticiones y el hallazgo negativo de la sección no enlazada.
