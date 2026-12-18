# NORM-02 · `pdftext`: sello CSV, motor por capas y partición por artículos

Rama `al/norm-02-pdftext`, base `dev` (`4b2a5c0`, con NORM-01 dentro).
Dueño de superficie: `internal/pdftext/**`, `go.mod`, `go.sum`, `docs/feature-map.md`, `odd/tasks/NORM-02-pdftext.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 3), verbatim: «| NORM-02 | `pdftext` con limpieza del sello CSV y partición por artículos |»

**S2.** SPIKE-03 §5, verbatim: «**Decisión de extracción: motor por capas con `pdftotext` opcional detectado por `doctor`, y Go puro como reserva.**
1. Si `pdftotext` está … es el motor preferente. Particiones limpias (96/96, 119/119, 23/23, 17/17) sin fallos silenciosos.
2. Si no está: `ledongthuc/pdf` cubre el corpus salvo dos casos — el decreto escaneado, sin capa de texto, y `tasa-residuos`, donde pierde la página 1 en silencio (7/10 artículos) —, con `extraction_quality: low` cuando (a) el texto sale sin saltos de línea (medible: proporción de cabeceras `Artículo` al inicio de línea) o (b) una página falla sin perder el resto; y `extraction_quality: none` (solo metadatos) para PDFs sin texto.
3. La partición de artículos no debe fiarse del motor: se hace **a posteriori por regex** (`Art[ií]culo Nº` / `Art. N` + TÍTULO/CAPÍTULO/Sección), que es lo que hace que el 100 % del corpus sea utilizable con cualquiera de los dos motores.
4. … paquete puro (sin `net/http` ni binario externo), un interfaz `textExtractor` con dos implementaciones (`poppler`/xpdf si el binario existe, `ledongthuc` como fallback) y el campo `extraction_quality` por norma.»

**S3.** SPIKE-03 §5, verbatim: «5. OCR no: para el decreto escaneado la CLI debe señalar `extraction_quality: none` y enlazar el original.»

**S4.** AGENTS.md §5.1, verbatim: «Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF» — `internal/pdftext` no conoce ninguna fuente: recibe bytes y devuelve texto, artículos y calidad.

**S5.** AGENTS.md §5.1, verbatim: «Sin escapes de tipos: ni `interface{}`/`any` en modelos públicos, ni `//nolint` sin motivo, ni `unsafe`» y «Comentarios que narran historia, chats o decisiones … están prohibidos».

**S6.** SPIKE-03 §4 y `testdata/normativa/extraccion/metricas.md`: el sello de validación CSV de los PDF sale como letras sueltas en el texto y hay que limpiarlo. Evidencia: `testdata/normativa/pdf/` (10 PDF) y las muestras `go-*.muestra.txt` / `pdftotext-*.muestra.txt` de `testdata/normativa/extraccion/`.

**S7.** P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`.» Un artículo que la partición no puede numerar no se numera.

## Evidencia ya capturada (no hace falta red)

`testdata/normativa/pdf/` con 10 PDF (fiscal con tablas, reglamento largo, urbanística, escaneado sin capa, ZBE, acústica…), `testdata/normativa/extraccion/` con las 10 muestras de Go puro y las 10 de `pdftotext`, y `metricas.md` con el recuento de artículos por PDF y motor. `testdata/normativa/ficha.*.html` da las fichas que enlazan esos PDF.

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S2, S6 | `internal/pdftext`: `Extract(io.ReaderAt, size)` sobre `ledongthuc/pdf`, página a página, con limpieza del sello CSV (letras verticales sueltas) y sin perder páginas en silencio: una página que falla se cuenta y baja la calidad |
| T2 | S2, S3 | `Extraction` con `Text`, `Pages`, `FailedPages` y `Quality` (`ok`, `low`, `none`) según las dos condiciones de S2, más `LowReason`; un PDF sin capa de texto da `none` con solo metadatos y `ErrNoTextLayer` |
| T3 | S2, S6 | Partición por artículos a posteriori por regex (`Art[ií]culo Nº`/`Art. N`) con el `path` de TÍTULO/CAPÍTULO/Sección vigente en cada artículo, sin fiarse del motor y sin inventar números |
| T4 | S2 | Motor por capas: interfaz `textExtractor` con la implementación Go; el binario `pdftotext` se detecta y se usa si está (variante xpdf o poppler en el resultado), y si falla se cae a Go con `Quality: low` y el motivo |
| T5 | S1, S4, S5 | Tests contra los 10 PDF y las muestras: recuento de artículos por PDF comparable a `metricas.md`, sello CSV limpio (sin letras sueltas intercaladas), escaneado → `none`, y ninguna dependencia de `net/http` ni de las fuentes |

## Log

- **L1** (petición del humano, verbatim): «me tengo que ir a dormir, lo digo porque no puedo estar contestando preguntas. Sigue la hoja de ruta y no me pares, no me hagas preguntas. task, pr y merge y a seguir» (la forma exacta está en el chat; aquí queda la intención).
- **L2** (contexto): NORM-01 mergeada (PR #31). NORM-02 es la siguiente fila de la Ola 3 y va sobre `internal/pdftext`, superficie disjunta de UX-01 (que corre en otro worktree).
- **L3** (dependencia nueva): `github.com/ledongthuc/pdf` (BSD-3) entra en `go.mod`, como SPIKE-03 §5 anticipó; riesgo item 5 y commit propio.
- **L4** (alcance): el `doctor` que reporta la variante de `pdftotext` no existe todavía como comando; aquí se entrega la detección dentro del paquete y su resultado en `Extraction`, no la fila de `doctor`.
- **L5** (12-12-2026): T1–T5 entregadas en `internal/pdftext/` (extraction.go, engine.go, pdftotext.go, seal.go, partition.go). Recuentos medidos contra `metricas.md` con el motor Go: iae 7 (metricas decía 8: su octavo era la referencia del anexo «ANEXO I (Art. 4º)»), tasa-residuos 7 con página 1 fallida (`low`), urbanísticas 169, zbe 17, acústica 79, limpieza 96, reglamento policía 119, instrucción 0 (`ok`), vertidos 23, decreto escaneado 0 (`none` + `ErrNoTextLayer`). Con `pdftotext` xpdf 4.00: mismos recuentos y tasa-residuos 10. El índice de limpieza y de urbanísticas se descarta por selección por recuento de cabeceras (el cuerpo de cada número ocupa más texto), y las referencias en prosa («Artículo 13 A) C) F) H) e I).», «Artículo 11.3 de la Ley 7/2022», «artículo 14 de la Ley 39/2015») no parten artículos. `go test ./...` y `bash scripts/check.sh` en verde.
- **L6** (ronda de correcciones del review, aplicada): (a) la calidad medía sobre **todas** las menciones de cabecera, así que `limpieza` con `pdftotext` —el caso limpio del spike— salía `low` por su índice corrido; ahora se mide sobre los artículos que la partición **elige**, y el corpus queda como dice `metricas.md`: `limpieza` ok (96), `acústica` low (79, que es su caso real), `tasa-residuos` ok (10) y el decreto `none`. (b) `Extract` con tamaño negativo devuelve error en vez de hacer panic. (c) el test del motor acepta poppler o xpdf, no solo xpdf.
- **L7** (límite aceptado, con motivo): una referencia en prosa con mayúscula tras el punto («conforme al Artículo 4. Lo dispuesto…») puede ganar el hueco de ese número y desplazar artículos. Filtrar las cabeceras a mitad de línea lo resuelve en el caso sintético, pero **rompe el corpus real**: `normas-urbanisticas-v7` baja de 169 a 93 artículos porque la mitad de sus cabeceras no empiezan línea. Se prefiere el corpus fiel y se anota el límite; la guardia son los recuentos por PDF de `corpus_test.go`, que fallarían ante cualquier norma futura con esa forma.
