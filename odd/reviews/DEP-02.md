# DEP-02 · review

El catálogo de actividades y cursos de la temporada y el atajo de natación:
`sports courses [--age N] [--family acuaticas|fisicas] [--level TEXTO] [--facility
TEXTO]` (alias `deportes cursos`) y la fila nueva `sports swim [--age N]` (alias
`deportes natacion`), servidos desde los tres PDF que enlaza la página de
actividades. Rama `al/dep-02`, worktree `alicante-cli-wt/dep-02`, ola 5C.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra las capturas servidas en `127.0.0.1` y **con
los dos motores de `pdftext`** (con `pdftotext` y sin él). Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez verificó ejecutando, con `pdftotext` y sin él:
`go test ./...` en verde, `gofmt`/`vet`/`staticcheck` limpios, `scan_pii`,
`check_legal`, `check_feature_map`, `lint_comments` y `check_pdf_engine` en verde;
`--age 4` → sólo Natación preescolar (36–60 meses); edades de todas las actividades
según el texto capturado (bebés 12–36, infantil 72–108, cadete 120–144, juvenil
156–180, adultos y aquagym ≥192, mayores ≥756, embarazadas sin tramo); precios
100.05/100.05/52.20/52.20 + 54.05/54.05/28.20 con 23/23/12/12 sesiones; temporada
2026/2027 en los dos motores; código 2 para `--age -1`, `--family acuatica` y
`--family` en `swim`; código 6 en `--offline` sin caché con stdout vacío;
`--facility` vacío con aviso; `--level yoga` → Yoga; `deportes natacion` idéntico a
`sports swim`; esquema, goldens, Feature Map y tools MCP en su sitio; el degrado
del motor Go es real (acuáticas fuera con aviso y enlace, físicas y precios
servidos, sin atribución cruzada).

## Hallazgos

- **JD-A-001 · medio · `scripts/check_pdf_engine.sh`.** La lista de paquetes con PDF
  no incluía `./internal/source/dep-web/`, el único paquete nuevo que lee PDF.
  *Corregido:* añadido a `pdfPackages` (el gate vuelve a probar el camino PDF en una
  máquina sin `pdftotext`).

- **JD-A-002 · medio · `courses.go` (calendario de precios).** No tenía guarda de
  degrado como las descripciones: si la maqueta cambiaba, los precios desaparecían
  en silencio. *Corregido:* si los bloques no son dos o hay filas sin sesiones, el
  calendario entra en `Degraded` y la respuesta lo dice con el enlace; además las
  sesiones se agrupan por bloque.

- **JD-A-003 · medio · la actividad adaptada servía el correo institucional.** El
  pie del calendario da `Actividad acuática adaptada: <correo>` y la salida lo
  llevaba, contradiciendo la ficha de captura. *Corregido:* la descripción se corta
  en los dos puntos; ningún correo sale.

- **JD-A-004 · medio · descripción de «Actividad acuática bebés» se comía la frase
  de los niveles de natación.** *Corregido:* el bloque acaba también en `NATACIÓN:`,
  así que cada descripción queda en su actividad.

- **JD-A-005 · bajo/medio · `TestCoursePDFsExtractOrDegrade`.** Con un motor que
  parsea sólo comprobaba no vacío. *Corregido:* cuando parsea, exige los mismos
  hechos que los tests del texto (edades de preescolar; Ritmos Energy 192; Mayores
  en activo 756).

- **JD-A-006 · bajo · ruta española `deportes cursos` sin prueba de alias.**
  *Corregido:* `TestSportsCoursesAliasEqualsRow`.

- **JD-A-007 · bajo · guardas de conteo flojas.** `< 8` acuáticas (la captura fija
  9) y `< 5` físicas (fija 8). *Corregido:* pinneadas a 9 y 8.

- **JD-A-008 · bajo · `FromCache`.** La lógica por igualdad de `RetrievedAt` fallaba
  con tres PDF cacheados en momentos distintos. *Corregido:* se pliega por lectura
  (`first sets, later AND`).

- **JD-A-009 · bajo · sesiones compartidas entre bloques de precio.** *Corregido:*
  las sesiones se asocian al bloque que las publica.

- **JD-A-010 · bajo · render legible.** No imprimía la temporada y decía «1
  actividades». *Corregido:* temporada en la cabecera y plural correcto.

- **JD-A-011 · bajo · tarea.** T1–T3 con «(pendiente)» y L2 sin citar el gate.
  *Corregido:* hashes puestos y `scripts/check_pdf_engine.sh` citado.
