# Review TRIB-02

Revisión de `budget` / `presupuesto` sobre `c13c293..HEAD` en `al/trib-02`.

## Veredicto

**Apto**, con dos riesgos técnicos declarados y uno que es decisión del
propietario. Los técnicos: las cantidades por capítulo se emparejan con su
capítulo **por posición** en el PDF de resumen (con guarda de conteo y con los
PDF capturados pinzándolo), y solo está capturada la página del ejercicio 2025,
así que los demás años se sirven si su página tiene la misma forma y si no el
comando para con `source_changed`, nunca con datos inventados. El del
propietario: la fila de SRC-TRANSP sigue diciendo «aviso legal: pendiente de
fijar»; las lecturas se hicieron y se anotaron, pero cerrar esa condición es suya.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio.** La
revisión nativa de RDD no está debida para este candidato (misma política que en
las tareas anteriores: riesgo medio, bajo presupuesto) y el verificador
independiente solo se admite con un ítem de riesgo alto declarado, que este
cambio no tiene.

## Alcance

`internal/source/transparencia/` (portal de gobierno abierto: página del ejercicio,
listado de modificaciones y los dos PDF de resumen por capítulos), `App.Budget`,
el cuerpo de `budget`/`presupuesto`, esquema, cuatro goldens, las capturas nuevas
y las filas de `docs/legal.md` y del Feature Map.

## Verificación ejecutada

- `bash scripts/check.sh` con el código de salida **real** → verde (el escritor
  reportó un primer `EXIT=1` por una comparación de alias que cruzaba el segundo
  y hacía diferir `retrieved_at`; corregido comparando el sobre sin las marcas de
  frescura, que es lo correcto).
- `go test ./internal/source/transparencia/ ./internal/app/ ./internal/cli/ -count=1`
  → los tres `ok`.
- `bash scripts/scan_pii.sh` → `OK`.
- Golden de texto leído entero: capítulos con sus importes **y su moneda**, el
  total **etiquetado como «Total publicado por la fuente»**, la liquidación y las
  modificaciones con su fecha y su enlace.
- Contra las capturas en loopback: `presupuesto --year 2025` (5 documentos en el
  golden, 47 en la captura completa), `--json`, `--jsonl`, `--limit`, un año no
  publicado (lista vacía, exit 0) y un año listado cuya página no está en la
  fixture (exit 7 con la issue prellenada).
- Lectura del código con hipótesis hostiles en el emparejamiento por posición, en
  la derivación del año desde el título y en la selección de enlaces.

## Hallazgos

**Sin bloqueos.**

1. **Nada se calcula, y se puede comprobar.** *Hecho observado.* Los importes por
   capítulo y el total salen del PDF que publica el Ayuntamiento, y el render los
   etiqueta como publicados por la fuente. No hay sumas, ni desviaciones, ni
   porcentajes: si la fuente no publica un total, no aparece.
2. **El emparejamiento capítulo↔importe es posicional, y está guardado.**
   *Riesgo técnico declarado.* Los PDF de resumen son dos columnas de texto que
   `pdftext` extrae en orden; el parser empareja por posición y **comprueba que
   el conteo cuadre** (capítulos + total). Si el PDF cambia de forma, el conteo
   no cuadra y el comando para con `source_changed` en vez de servir importes
   cruzados. Los PDF capturados lo pinzan en los tests.
3. **Solo el ejercicio 2025 está capturado.** *Riesgo declarado.* El listado del
   portal publica 18 filas de 2018 a 2026, pero solo la página de 2025 tiene
   captura; el resto se sirve si comparte la forma y, si no, `source_changed`. Es
   la decisión correcta: mejor parar que servir un presupuesto de otro año con la
   forma del 2025.
4. **Tres lecturas del `robots.txt`.** *Hecho observado y declarado por el
   escritor.* Una sonda, una copia y una comparación de bytes con la captura
   previa. Son 28 bytes por petición y no hay rastreo, pero se declara en lugar
   de esconderse: una petición habría bastado.
5. **La condición de la fila legal se cumplió, pero no la cierra un agente.**
   *Hecho observado.* El aviso legal y el `robots.txt` se leyeron y se anotaron
   con fecha; la celda de la firma está intacta y la decisión de la fila sigue
   siendo «go condicionado». Si el propietario quiere cerrarla, es su palabra.

## Lo que no se pudo verificar

- **Los ejercicios distintos de 2025.** No hay captura de sus páginas: la
  suposición de forma está declarada y el comando falla cerrado si no se cumple.
- **Los resúmenes de los organismos autónomos.** La página del ejercicio los
  publica como documentos de cada organismo; el parser sirve el del Ayuntamiento y
  los demás como enlaces, sin leer sus PDF. Si el propietario quiere los cuatro, es
  una tarea aparte con su captura.
- **La fuente en vivo más allá de las siete páginas capturadas.** No se rastreó ni
  se paginó nada.

## Seguimiento: CI en ubuntu (sin `pdftotext`) · corrección del producto

El CI de ubuntu-latest fallaba porque la máquina no lleva `pdftotext`: el motor
Go de `pdftext` extrae el texto de los dos PDF «resumen por capítulos», pero su
layout junta cada fila en una sola línea («…Año 20251IMPUESTOS DIRECTOS.
133.176.863,60») y el parser no encuentra ninguna fila de capítulo; el paquete
respondía `source_changed` (exit 7) y hundía la respuesta entera. Era un defecto
de producto, no solo de tests: una máquina sin motor de PDF no recibía el
presupuesto.

**Regla nueva (el cambio):** si los PDF de resumen declaran su identidad (el
ejercicio y la fila de total que la página enlaza) pero el motor local no
separa sus filas, es el layout del motor, no una forma cambiada. La respuesta
se degrada: los documentos del ejercicio (del HTML, sin PDF) se sirven igualmente,
los resúmenes quedan como enlaces sin importes, la razón viaja en
`transparencia.Budget.ChapterNotes` y sale en `meta.notice` («Los importes por
capítulo no se han podido leer en esta máquina: …»), y el comando sale 0.
`source_changed` queda para una página cuya forma cambió, nunca para un motor
que no puede leer.

**Verificado en ambos entornos** (con y sin `pdftotext` en el PATH):
`go test ./internal/source/transparencia/ ./internal/app/ ./internal/cli/
-count=1` en verde; los tests de importes pinzan los valores publicados en la
máquina con motor (PASS, no skip) y en la sin motor asertan el camino degradado
(documentos servidos, notice presente, exit 0). A mano sobre el servidor de
capturas en loopback, con el motor escondido: exit 0, 47 documentos, ningún
importe, `meta.notice` con la razón; con el motor: mismos documentos con sus
importes y el total publicado, y el notice normal.
