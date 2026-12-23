# Captura · el catálogo de actividades de deportes (DEP-02)

Lectura en origen del **2026-12-15**, anónima, una petición por recurso y 10 s
entre peticiones (`robots.txt` de `www.alicante.es`: `Crawl-delay: 10`). La
página que enlaza estos PDF es `testdata/dep-web/actividades-deportivas.html`
(capturada en DEP-01, 2026-12-15, 25 330 B).

| Fichero | URL | Estado | Bytes |
|---|---|---|---|
| `descripcion_actv._acuaticas.pdf` | `https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf` | 200 | 1 054 105 |
| `descripcion_actividades_fisicas.pdf` | `https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actividades_fisicas.pdf` | 200 | 1 290 645 |

Lectura del **2026-12-23**, con las mismas condiciones. El calendario único que se
capturó el 15 (`202406/_calendario_precios_gradas_2026-2027.pdf`) responde **404**: la
página enlaza ahora uno por cuatrimestre.

| Fichero | URL | Estado | Bytes |
|---|---|---|---|
| `actividades-deportivas-2026-12-23.html` | `https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas` | 200 | 86 356 |
| `calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf` | `https://www.alicante.es/sites/default/files/documentos/202405/calendario_precios_gradas_1.cuatrimestre_2026-2027.pdf` | 200 | 1 310 160 |
| `2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf` | `https://www.alicante.es/sites/default/files/documentos/202406/2o_cuatrimestre.calendario_precios_gradas_2026-2027.pdf` | 200 | 1 311 365 |

- Los dos primeros describen las actividades (nombre, tramos de edad en su
  texto y descripción); los calendarios publican la tabla de días, sesiones y
  **precios sin bonificar** de actividades acuáticas y «seco» por bloque de
  días y la apertura de gradas.
- Los demás PDF que enlaza la página (cartel de 22 MB, normas de acceso,
  preguntas frecuentes, PDF por instalación con rejillas de horarios, el 301 de
  dos `normas_…` que redirigen) no se versionan: el catálogo se sirve de estos
  cuatro y la salida enlaza la página para el resto.
- Los PDF son binarios y `scripts/scan_pii.sh` los salta por extensión; sus
  textos traen teléfonos y correos institucionales y la dirección
  `[[CORREO_OCULTO]]` de contacto: la salida no los sirve, sólo enlaza el PDF.
- La página va anonimizada (teléfonos, correos y un nombre de usuario en una ruta local).
- Los mismos cuatro documentos van también como texto extraído en origen
  (`*.txt`, `pdftotext`, pasados a UTF-8 y anonimizados con los tokens de
  `scripts/scan_pii.sh`): los tests del parser leen estos textos, así son
  iguales en cualquier máquina aunque no tenga `pdftotext`. El camino PDF se
  prueba aparte y degrada con aviso cuando el lector Go de `internal/pdftext`
  no devuelve la maqueta esperada de los encabezados y las descripciones.
