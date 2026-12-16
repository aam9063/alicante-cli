# Captura · el catálogo de actividades de deportes (DEP-02)

Lectura en origen del **2026-12-15**, anónima, una petición por recurso y 10 s
entre peticiones (`robots.txt` de `www.alicante.es`: `Crawl-delay: 10`). La
página que enlaza estos PDF es `testdata/dep-web/actividades-deportivas.html`
(capturada en DEP-01, 2026-12-15, 25 330 B).

| Fichero | URL | Estado | Bytes |
|---|---|---|---|
| `descripcion_actv._acuaticas.pdf` | `https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actv._acuaticas.pdf` | 200 | 1 054 105 |
| `descripcion_actividades_fisicas.pdf` | `https://www.alicante.es/sites/default/files/documentos/202503/descripcion_actividades_fisicas.pdf` | 200 | 1 290 645 |
| `_calendario_precios_gradas_2026-2027.pdf` | `https://www.alicante.es/sites/default/files/documentos/202406/_calendario_precios_gradas_2026-2027.pdf` | 200 | 1 310 170 |

- Los dos primeros describen las actividades (nombre, tramos de edad en su
  texto y descripción); el tercero publica el calendario de días, sesiones y
  **precios sin bonificar** de actividades acuáticas y «seco» por bloque de
  días y la apertura de gradas.
- Los demás PDF que enlaza la página (cartel de 22 MB, normas de acceso,
  preguntas frecuentes, PDF por instalación con rejillas de horarios, el 301 de
  dos `normas_…` que redirigen) no se versionan: el catálogo se sirve de estos
  tres y la salida enlaza la página para el resto.
- Los PDF son binarios y `scripts/scan_pii.sh` los salta por extensión; sus
  textos traen teléfonos y correos institucionales y la dirección
  `[[CORREO_OCULTO]]` de contacto: la salida no los sirve, sólo enlaza el PDF.
- Los mismos tres documentos van también como texto extraído en origen
  (`*.txt`, `pdftotext`, pasados a UTF-8 y anonimizados con los tokens de
  `scripts/scan_pii.sh`): los tests del parser leen estos textos, así son
  iguales en cualquier máquina aunque no tenga `pdftotext`. El camino PDF se
  prueba aparte y degrada con aviso cuando el lector Go de `internal/pdftext`
  no devuelve la maqueta esperada de los encabezados y las descripciones.
