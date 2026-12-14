# SPIKE-14 · Fuentes de vivienda

Lectura en origen del **2026-12-14** (7 peticiones, una por recurso, anónimas,
espaciadas, `Crawl-delay: 10`; ninguna respuesta fue 403, 429 ni anti-bot).
Lo que sigue es lo que publican las páginas, no una interpretación.

## 1. SRC-PMVA — el censo de demandantes (cerrado, parser-ready)

- **Ficha de trámite (alta):**
  `https://www.alicante.es/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal`
  — 200, 85 438 B, `node-type-tramites`, nodo 43009, `article:published_time`
  2024-08-29, `article:modified_time` 2026-10-01.
  Campos: `field-name-field-tramite-descripcion` (objeto, vigencia de **dos
  años** y baja de oficio si no se renueva, alta por **declaración
  responsable**), `field-tramite-modelo` (dos PDF: solicitud general e
  intergeneracional), `field-tramite-bases` (el PDF de bases),
  `field-tramite-documentacion`, y la presentación — que incluye un enlace a
  `bpmpmv.alicante.es/OAC/TramitadorExt.jsp…` con **identificación (Cl@ve)**:
  no se toca.
- **Bases generales (PDF):** `…/documentos/202409/bases-censo-demandantes-vivienda.pdf`,
  **475 121 B, 70 páginas, con capa de texto** (extracción limpia; cabecera
  CSV de PortaFirmas). Requisitos en las cláusulas 8ª y 9ª (inscripción previa
  en el Registro de Demanda de la Comunitat Valenciana; empadronamiento en
  Alicante al menos los dos años anteriores), necesidad de vivienda (12ª),
  límite IPREM (13ª), variación de datos en el plazo máximo de un mes (19ª),
  vigencia de dos años (20ª), y los **tres programas** (7ª): Arrendamiento
  General, Intergeneracional Mayores/Jóvenes, Emancipación para Jóvenes.
- **Baja y modificación:** existen fichas hermanas en `/es/tramites/…`
  (modificación de datos, baja de la persona, baja de toda la unidad de
  convivencia); vistas por búsqueda, **no capturadas**.
- **Equipamiento del Patronato:** `/es/equipamientos/patronato-municipal-vivienda`
  — organismo autónomo (1981), «alrededor de setecientas cincuenta viviendas
  sociales», plaza **Santísima Faz** (03002), horario 9–14.
- **No publica:** el estado del expediente de una persona, el baremo en HTML
  (está en el PDF), viviendas libres, resultados de adjudicación.

## 2. Programas (cerrado, parser-ready con anclas)

- `/es/contenidos/alquiler-viviendas-sociales` — 200, 96 353 B,
  `node-type-contenidos`, nodo 42932, modificado 2026-09-24.
- Forma: un `<h3>REQUISITOS: PROGRAMAS MUNICIPALES DE ARRENDAMIENTO</h3>` y un
  `<h4>` por programa (Arrendamiento General; Intergeneracional; Emancipación
  para Jóvenes en el Casco Antiguo), con los requisitos en prosa y listas.
  Los programas de la Generalitat **no** están aquí.
- **No publica:** viviendas disponibles, número de libres, plazos (son
  «concurso abierto permanente»).

## 3. SRC-PROMO — el estado de las promociones (forma cerrada, dato abierto)

- **No hay ficha por promoción ni campo de estado estructurado.** El estado
  vive en **noticias** dispersas. Capturada una:
  `/es/noticias/patronato-vivienda-da-10-primeras-llaves-viviendas-jovenes-porton`
  — 200, 68 693 B, `node-type-noticias`, con el cuerpo en
  `field-name-field-noticia-contenido` (**no** `field-name-body`) y la fecha
  de la noticia **dentro del primer párrafo** («Alicante, 31 de marzo de
  2026.»); la fecha de máquina está en `article:published_time`
  (2026-04-01T09:05:35+02:00).
- Evidencias citadas por otras noticias (vistas por búsqueda, no capturadas):
  El Portón terminada (2025-12-13) y entregada (2026-04-01), San Gabriel en
  obras (2026-01-12), calle Ceuta en San Blas a concurso (2025-03-13), Plan
  Vive Rabasa en obras (2025-04-04).
- **Decisión de producto pendiente** (ver más abajo).

## 4. Convocatorias (cerrado lo municipal; abierto lo demás)

- **Bono Alquiler Joven municipal:** existe. Bases en
  `…/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf` (9 páginas, JGL
  28-04-2026, **no capturado**), noticia de bases y plazo
  (14/05–12/06/2026), y **está en BDNS**: código **904546**, órgano «LOCAL
  ALICANTE/ALACANT AYUNTAMIENTO», registro 11/05/2026, presupuesto
  **248 000,00 €**, concurrencia competitiva. El dato de BDNS es de **segunda
  mano** (la página de infosubvenciones es una SPA que no se pudo leer sin
  navegador): el repositorio **ya tiene** `internal/source/bdns`, así que se
  consulta por su API REST, no por la SPA.
- **Generalitat (bono joven 2026):** `habitatge.gva.es/…/bono-lloguer-jove-2026/bases-i-convocatoria`
  — 200; convocatoria por DOGV (RESOLUCIÓ 18-08-2026, DOGV 21/08/2026), plazo
  24/08–11/09/2026, trámite en `sede.gva.es`. **Es por ejercicio, no un
  listado por municipio.**
- **No encontrado:** un listado público de convocatorias por municipio de
  **EVha** ni del **Registro de Vivienda de la Comunitat Valenciana**. Línea
  abierta.

## Decisiones que salen de aquí

1. **VIV-01** (programas y requisitos) y **VIV-02** (censo): implementables ya
   con lo capturado; los requisitos se citan **del PDF y de la prosa**, sin
   concluir nunca elegibilidad (regla dura del ARRANQUE §5.1).
2. **VIV-03** (promociones): sin página por promoción, los estados habría que
   sacarlos de noticias con heurística o de una lista curada. Decisión del
   dueño.
3. **VIV-04** (convocatorias): lo municipal cruza BDNS (cliente ya existente)
   con las bases y la noticia; lo de la Generalitat es por ejercicio.
4. **VIV-05** (vigilancias `housing-promo`, `housing-call`, `housing-renewal`):
   depende de lo que se decida en VIV-03 y de que existan formas estables.
