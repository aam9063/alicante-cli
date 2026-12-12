# Review TRIB-01

Revisión de `taxes calendar` / `tributos calendario` sobre `6d85de9..HEAD` en
`al/trib-01`.

## Veredicto

**Apto**, con una decisión de diseño que acepto y explico (el año que la fuente
no publica) y una nota menor. La decisión es correcta y está dicha en la salida,
no escondida: el calendario se publica «de cada año», sin año impreso, así que
las fechas se sirven con el año consultado **y el comando lo dice en el pie**. Lo
que el comando **no** hace, y es lo importante: no computa vencimientos ni
traslada fechas por festivos — eso es PLZ-01, y confundirlo sería inventar plazos.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio.** La
revisión nativa de RDD no está debida para este candidato (misma política que en
las tareas anteriores: riesgo medio, bajo presupuesto) y el verificador
independiente solo se admite con un ítem de riesgo alto declarado, que este
cambio no tiene.

## Alcance

`internal/source/tributos/` (calendario del contribuyente), `App.TaxesCalendar`,
el cuerpo de `taxes`/`tributos` con su subcomando oculto `calendar`/`calendario`,
cuatro goldens, las capturas nuevas y las filas de `docs/legal.md` y del Feature
Map.

## Verificación ejecutada

- `bash scripts/check.sh` con el código de salida **real** → verde, incluidos
  `scan_pii`, `check_legal` y `check_feature_map`.
- `go test ./internal/source/tributos/ ./internal/app/ ./internal/cli/ -count=1`
  → los tres `ok`.
- `bash scripts/scan_pii.sh` → `OK`.
- Golden de texto leído entero: los periodos con sus fechas, el cargo domiciliado
  y el pie que declara el año sellado, la regla de traslado **publicada por la
  fuente** y el aviso de que este comando no computa vencimientos.
- `tributos calendario` contra `taxes calendar`: misma salida en texto y en JSON;
  el atajo suelto `tributos` también.
- Lectura del código con hipótesis hostiles en el sellado del año, en el
  contrato de cambio de forma y en la validación de `--year`.

## Hallazgos

**Sin bloqueos.**

1. **El año de las fechas lo pone el comando, porque la fuente no lo publica.**
   *Hecho observado y decisión aceptada.* La página dice «Del 1 de marzo al 30 de
   abril **de cada año**» y trae «Última actualización: 09/03/2021», sin año ni
   selector. El modelo necesita fechas completas, así que el parser sella el día
   y el mes publicados con el año pedido en `--year` o el de la consulta. Lo que
   lo hace honesto: el pie **lo dice** («El calendario se publica recurrente («de
   cada año»): las fechas se sirven con el año 2026»), la regla de traslado se
   sirve como **nota de la fuente**, y `rule_note` va nulo en cada fila para que
   nadie lea un traslado que no se hizo. Si algún día la fuente publica el año,
   esto se cambia sin tocar el contrato.
2. **Ninguna fecha se calcula.** *Hecho observado.* No hay aritmética de
   festivos ni desplazamiento: la regla de traslado que publica el
   Ayuntamiento se muestra como texto y el comando declara que eso es de
   `deadline` (PLZ-01). `--year 2029` re-sella el calendario (la fuente cubre
   «cada año») y un año imposible sale con código de uso.
3. **Un año que la fuente no publica no es un error.** *Hecho observado.* Como el
   calendario es recurrente, no hay «año vacío»: el aviso lo explica en lugar de
   devolver una lista vacía que parecería «no hay tributos».
4. **La fila legal queda leída en origen, sin tocar la firma.** *Hecho observado
   y comprobado.* Aviso legal del portal (30-03-2023, con el sello que trae la
   propia página), `robots.txt` (`Crawl-delay: 10`, rutas de Drupal desallotadas,
   ninguna sobre `/es/contenidos/`) y la forma observada, fechado el 2026-12-12.
5. **Nota menor: el pie es una línea larga.** *Hecho observado, no corregido a
   propósito.* El aviso del año, la regla publicada y la remisión a PLZ-01 van en
   un solo párrafo de ~400 caracteres que el terminal envuelve solo. A diferencia
   de la línea de boletines de OPO-04 —que era **dato**, cuatro referencias
   seguidas—, esto es una nota de texto corrido: partirla a mano no mejora la
   lectura, la empeora. Se deja así y se dice.
6. **Una segunda pasada de la captura.** *Hecho observado y declarado por el
   escritor.* Un depurador reejecutó el programa de captura una vez: tres URLs
   más, mismo `User-Agent`, sin rastreo, respetando el `Crawl-delay` de 10 s. Las
   capturas versionadas son de la primera pasada, re-anonimizadas.

## Lo que no se pudo verificar

- **El calendario de otro año publicado.** La fuente no publica ninguno: solo el
  recurrente. Si el Ayuntamiento cambia a un calendario por año, el parser lo
  servirá sin sellar y eso es lo que hay que capturar entonces.
- **La fuente en vivo más allá de las tres páginas capturadas.** No se rastreó ni
  se paginó nada.
- **Un calendario vacío de verdad.** No existe en esta fuente; el caso «sin
  periodos» está cubierto con un golden de muestra, no con un byte real.
