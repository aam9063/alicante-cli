# Review SPIKE-URB-PROY

Trabajo de campo (captura de dos secciones del portal) que cumple la condición
escrita en las filas `SRC-URB` y `SRC-PROY` de `docs/legal.md`.

## Alcance

`testdata/urbanismo/` (listado, 8 fichas, 2 PDF, `entries.json`, README y
registro de peticiones), `testdata/proyectos/` (portada, puente, listado de 65
iniciativas con sus 4 fases, 3 PDF de proyecto, `entries.json`, README y
registro) y `docs/spikes/SPIKE-URB-PROY.md`. No se tocó ni una línea de
`internal/`, `docs/legal.md` ni `docs/ARRANQUE.md`.

## Verificación ejecutada

- `git status --short` antes y después: solo las tres superficies nuevas.
- `bash scripts/scan_pii.sh` → OK, sin DNI, NIE, teléfonos ni correos en
  `testdata/`.
- Recuentos contrastados contra los `entries.json` derivados: 33 fichas
  urbanísticas (12 ordenanzas, 14 instrucciones, 7 criterios con expediente
  `URCI`), 65 iniciativas (1 reglamento orgánico, 28 generales, 33 fiscales
  aprobadas y 3 en tramitación), 63 definitivas (26 con fecha y 37 con «no hubo
  alegaciones»), 121 enlaces al BOP en host externo y 3 documentos internos.
- Cortesía: 23 peticiones, User-Agent propio, una a la vez, 10 s de pausa, cero
  403/429/anti-bot. Las tres repeticiones están declaradas (dos 301 y una por un
  fallo de escritura local tras un 200 del servidor).
- Peso: se retiraron los `raw/` (2,8 MB de páginas completas duplicadas) y los
  README dejan de citarlos; quedan las capturas recortadas, que es lo que usan
  los tests, como en `testdata/normativa/`.

## Hallazgos

**Positivos.** El listado de iniciativas de `w3.alicante.es` es la mejor forma
vista hasta ahora para proyectos: clases `list-group-item` con `asunto`,
`aprobacion_inicial`, `exposicion_publica`, `aprobacion_definitiva` y
`publicacion_bop`, con las fases opcionales en dos formas (fecha o «no hubo
alegaciones»). Es lo que NORM-05 puede parsear sin adivinar.

**Trampas.** El listado urbanístico es una página de contenidos con anotaciones
en texto plano, enlaces absolutos y un duplicado; los criterios van tipados como
«Instrucciones» y su dato propio es el expediente `URCI`; un PDF de 2024 lleva
el rótulo CSV de verificación dentro de la capa de texto (la muestra de SPIKE-03
no lo tenía), lo que confirma que la limpieza del sello de NORM-02 hace falta
también aquí; y las fechas de la propia fuente son incoherentes en algunos
ítems, así que la implementación no puede ordenar por ellas sin comprobarlas.

**Hallazgo negativo, el más importante.** La sección
`w3.alicante.es/urbanismo/normativa/descarga_documento.php?codigo=N` que nombra
ARRANQUE §2 **no está enlazada en ninguna página leída**: el urbanismo de `w3`
son visores de cartografía y registros. No se adivinó la URL. Si URB-01 necesita
esa sección, hace falta el camino de navegación real del propietario.

**Lo que queda fuera, declarado.** Cuatro páginas históricas (2003–2019), 25
fichas urbanísticas y los PDF del BOP en `dip-alicante.es` (host externo, fuera
de la fila legal leída).

## Veredicto

**Aceptada.** La condición de las dos filas legales queda cubierta con evidencia
capturada y recuentos verificables, `scan_pii` en verde y ninguna petición
indebida. NORM-05 puede implementarse contra `testdata/proyectos/`; URB-01 puede
empezar por el listado y las fichas, y su parte `descarga_documento.php` queda a
la espera del recorrido del propietario, declarada en el informe y no inventada.

Riesgo: **item 4** de la rúbrica (una parte de la fuente nombrada en el ARRANQUE
no es alcanzable por enlaces; resolverlo exige el recorrido real del
propietario).
