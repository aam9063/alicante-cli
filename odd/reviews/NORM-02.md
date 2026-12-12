# Review NORM-02

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor, solo lectura) sobre `origin/dev...al/norm-02-pdftext`, más la ronda de
correcciones que el escritor aplicó después.

## Alcance

`internal/pdftext`: el motor de extracción por capas que decidió SPIKE-03 §5
(Go puro página a página, `pdftotext` cuando el binario existe), la limpieza del
sello CSV, el valor `Extraction` con páginas, páginas fallidas, calidad y motivo,
y la partición de artículos por regex con el camino de
TÍTULO/CAPÍTULO/Sección. Tests sobre PDFs sintéticos y sobre los diez PDF del
corpus. La dependencia `github.com/ledongthuc/pdf` (BSD-3) con el `x/text` que
exige y la promoción de `pflag` que hizo `go mod tidy`.

Specs revisadas: S1–S7 y tareas T1–T5 de `odd/tasks/NORM-02-pdftext.md`, contra
`metricas.md` y los diez PDF capturados.

## Verificación ejecutada

- `go test ./...` → 18 paquetes ok; `bash scripts/check.sh` → `check: OK`;
  `go test ./internal/pdftext/ -count=2 -v` → 30 tests PASS sin flakiness.
- `go mod tidy` en copia aparte → `go.mod` y `go.sum` byte-idénticos; el
  `x/text` 0.14 → 0.34 lo exige la propia dependencia y la promoción de `pflag`
  corrige un marcador obsoleto que ya se importaba en `internal/cli`.
- Sonda propia del revisor sobre los diez PDF, con los dos motores: recuentos
  iguales a `metricas.md` (iae 7, tasa-residuos 10 con pdftotext y 7 con Go,
  urbanísticas 169, zbe 17, acústica 79, limpieza 96, reg-policía 119,
  instrucción 0, vertidos 23, decreto 0).
- Sondas adversarias: PDFs corruptos (basura, solo cabecera, truncado) →
  error tipado, nunca panic; temporales del motor externo borrados siempre.
- `archtest` verde con el paquete nuevo; ni `net/http` ni paquetes de fuente; sin
  `interface{}`/`any` ni comentarios narrativos.

## Hallazgos

**Bloqueantes (resueltos).**

1. **La calidad medía sobre todas las menciones.** `limpieza` con `pdftotext`
   —el caso que el spike mide como limpio, 96/96— salía `low` porque su índice
   interno va corrido y entraba en el recuento; el motivo decía además que solo
   90 de 193 cabeceras empezaban línea, cuando sí lo hacían.
   **Corregido**: la medida recorre los artículos que la partición **elige**.
   Comprobado con el binario: `limpieza` ok con 96, `acústica` low con sus 79
   reales, `tasa-residuos` ok con 10, el decreto `none`, y los recuentos del
   corpus intactos. Test nuevo:
   `TestExtractQualityOKWhenOnlyTheIndexRunsTogether`.
2. **`Extract` con tamaño negativo hacía panic** en la reserva de los motores.
   **Corregido**: error tipado, con test
   (`TestExtractRefusesANegativeSize`).

**Advertencia aceptada con motivo.**

3. **Una referencia en prosa capitalizada puede robar el hueco de un número**
   («conforme al Artículo 4. Lo dispuesto…»), y con ella desplazar artículos.
   Se intentó cerrar filtrando las cabeceras a mitad de línea: resuelve el caso
   sintético y **borra 76 artículos reales** de `normas-urbanisticas-v7`
   (169 → 93), porque en ese PDF la mitad de las cabeceras no empiezan línea.
   Se prefiere el corpus fiel y el límite queda documentado en la ficha de tarea
   (L7) y en el Feature Map; la guardia son los recuentos por PDF de
   `corpus_test.go`, que fallarían ante cualquier norma futura con esa forma.

**Advertencias menores.**

4. `cleanSeal` puede comerse una columna de respuestas de una o dos letras en
   rachas de ocho o más. En los nueve PDF con capa de texto del corpus borra
   **cero** líneas, así que es un riesgo latente, no un fallo vivo.
5. El número con sufijo se trunca («Artículo 4º-A» → `4`) y «Artículo 1 bis» se
   descarta. El corpus no usa ninguna de las dos formas; queda anotado.
6. `Extract` lanza `pdftotext -v` en cada llamada y el test del motor esperaba
   xpdf concretamente: lo segundo **corregido** (acepta poppler o xpdf), lo
   primero anotado como mejora de coste.

## Veredicto

**Aprobada.** S1, S3, S4, S5 y S6 cumplidas con evidencia; S2 cumplida tras la
corrección del bloqueante 1 (motor por capas y reglas de calidad medidas con el
motor preferente); S7 cumplida con el límite del hallazgo 3 documentado y
vigilado por los recuentos del corpus. Los dos bloqueantes y la advertencia 6
están corregidos con su test; el resto queda anotado con motivo.

Riesgo del cambio: **item 5** (una dependencia nueva con su `x/text`, BSD-3,
importada solo por `internal/pdftext`). Verificado por el gate del repositorio y
por esta revisión independiente; la revisión nativa del proveedor no llega a
ejecutarse en esta sesión.
