# Fallos detectados en v0.2.1

Objetivo: corregir los cuatro fallos que salieron al evaluar la skill (AGENT-02), en un PR contra `dev`.
Rama `al/fallos-v0.2.1` desde `dev` (`7dee941`). Después, `dev` → `main` por PR (autorizado). Sin release ni tags.
Pruebas: `go test ./internal/...` por paquete y gate `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?`.

## Specs

- **S1 · `cursos` y `natacion`** salen con código 7.
  - Responden contra la web real, con las actividades y los precios de los dos cuatrimestres.
  - Los PDF salen de los enlaces de la página, nunca de una URL fija; 10 s entre peticiones.
  - Un calendario que falta no tumba el catálogo: se avisa con su enlace.
  - Cada precio sale de su columna, con `pdftotext` y con el lector Go; una tabla incompleta no se sirve.
- **S2 · `zbe --label`** oculta la excepción del Casco Antiguo.
  - Con cualquier etiqueta salen también los pasajes que la publican, y `meta.notice` lo dice.
  - `--resident` y `--grep` siguen filtrando.
- **S3 · `--help`** no lista opciones.
  - Todo comando visible lista las suyas y las comunes, en español.
- **S4 · `vivienda convocatorias` y `subvenciones`** cuentan un fallo pasajero de BDNS como cambio de la fuente.
  - Un 200 que no es JSON sale como `upstream_unavailable`, código 5.
  - Un JSON con otra forma y un 404 siguen siendo `source_changed`, código 7.

## Tasks

- [x] T1 · S1 · inline
- [x] T2 · S2 · inline
- [x] T3 · S3 · inline
- [x] T4 · S4 · inline
- [x] T5 · review (`odd/reviews/FALLOS-021.md`) y gate en verde · inline; la entrega va en los PR a `dev` y a `main`

## Log

- **L1** (2026-12-23, dueño, verbatim): «Pasa de dev a main sí. La landing ya está merge. Y los fallos de la cli adelante arreglalos. Y cuando acabes todo me das los comandos para actualizar bien mi version en local. Si quieres antes de dev a main empieza por los fallos asi no perdemos tiempo en mergear primero dev a main. Si total, luego hay que integrar estos fixes en dev y es perder tiempoi»
- **S1, causa**: la web sustituyó el PDF único de precios (404 el 2026-12-23) por uno por cuatrimestre. Además, con `pdftotext` el del 2º entrelaza las columnas y el parser daba precios de acuática como «seco».
- **S1, contrato**: el esquema no tiene campo para el cuatrimestre. Se distingue por `source_url` y `meta.notice`; añadir el campo sería un PR de esquema aparte, a decidir por el dueño.
- **S4, límite**: no quedó registrado qué contestó la BDNS el día del fallo. Se corrige el caso reproducible con captura (página de rechazo del WAF con 200).
- **Hallazgo aparte, sin arreglar**: `calendario` lee «Adulto y menores: a partir del 20 de enero» solo como «menores» y no recoge la renovación ni el pago del 14 al 18 de enero de 2027.
- **Hallazgo aparte, sin arreglar**: los tests `-tags live` no llegan a la red, porque el guardián de `httpx` rechaza todo host externo bajo `go test`.
