# Métricas de extracción · SPIKE-03 (medido el 10-12-2026 sobre los 10 PDF de `pdf/`)

Extractor Go puro: `github.com/ledongthuc/pdf` v0.0.0-20261209143936 (fork de `rsc/pdf`, licencia BSD-3 según el fichero `LICENSE` del módulo; solo GOMODCACHE y un módulo de prueba fuera del repositorio — no entra en `go.mod`, ver informe). Extrae con un programa propio (lectura página a página, `GetPlainText`).
`pdftotext`: xpdf **4.00** (Glyph & Cog, el binario de MSYS2/mingw64; no es poppler), `-enc UTF-8`, opciones por defecto. Las métricas de abajo valen para xpdf 4.00 y su motor de reparto de líneas; con poppler los «partidos» pueden diferir.

Métricas:
- **art.** = número de artículos distintos detectados (patrón `Artículo Nº` / `Art. N`; el "esperado" es el máximo de los dos extractores, que coincide en todo el corpus).
- **partidos** = cabeceras de artículo que quedan en línea propia al principio de línea (proxy de "bien partidos").
- **ruido** = fragmentos sueltos de 1–4 caracteres por línea (viñetas convertidas en letras, ejes de tabla, columnas del índice).

| PDF (páginas) | Especialidad | art. esperados | Go: art. / partidos | pdftotext: art. / partidos | Ruido y notas |
|---|---|---|---|---|---|
| `iae.pdf` (17) | fiscal con tablas de cuotas IAE | 8 | 8 / 7 | 8 / 7 | Go: viñetas del preámbulo salen como `o.`; tablas planas pero legibles. Empate técnico. |
| `tasa-residuos.pdf` (17) | fiscal, tarifas | 10 | **7 / 6** | 10 / 9 | **Go pierde la página 1 entera**: `unexpected delimiter '>'` y sigue (sin cabecera ni art. 1º–3º). pdftotext: perfecto. |
| `normas-urbanisticas-v7.pdf` (157) | urbanística, texto refundido largo | 169 | 169 / 345 | 169 / 206 | Ambos sacan los 169 (`Art. N`); el Go deja 524 fragmentos sueltos (`-nº 1`, letras de clasificación `A/B/C/K/L/T/D`); pdftotext los limpia. |
| `zbe.pdf` (28) | regulación reciente con esquemas | 17 | 17 / 4 | 17 / 17 | Go: viñetas `➢` sueltas, cabeceras en medio de línea. pdftotext: perfecto. |
| `acustica.pdf` (78) | tablas de límites Ld/Le | 79 | 79 / 100 | 79 / 12 | El Go mezcla columnas (182 sueltos tipo `L d`, `Le`); pdftotext respeta el bloque por capítulo en una línea, los 79 artículos están pero 12 en línea propia. Ninguno partido limpio; hace falta partir por expresión regular. |
| `limpieza.pdf` (67) | regulación larga (96 artículos) | 96 | 96 / 9 | 96 / 100 | El Go saca el texto completo pero sin saltos de línea (todo el artículo va corrido); pdftotext lo parte impecable. |
| `reg-policia-local.pdf` (39) | reglamento largo (119 artículos) | 119 | 119 / 46 | 119 / 119 | Mismo patrón: Go completo pero corrido; pdftotext perfecto. |
| `instruccion-patio-ingles.pdf` (2) | forma rara: es la página del BOP | 0 (no lleva artículos) | 0 | 0 | Los dos la leen; cabecera del BOP `Nº 77 de 24/04/2017` en ambos. |
| `vertidos.pdf` (20) | 2009, pequeña, forma antigua | 23 | 23 / 17 | 23 / 23 | Go completo pero corrido. |
| `decreto-estancias-diurnas.pdf` (10) | escaneado | 0 | **0 (10 páginas vacías)** | **0 (10 bytes)** | Sin capa de texto: lo único que sirve es OCR o pedir el original digital; ningún extractor de texto vale aquí. |

Tiempos del extractor Go: 1 ms (decreto vacío) a 373 ms (v7, 157 páginas); corpus completo ~0,84 s. `pdftotext` es rápido también; ninguno es cuello de botella frente al red.

Hallazgos que deciden (detalle en el informe):

1. **Contenido**: los dos extractores encuentran los mismos artículos salvo el fallo de página del Go en `tasa-residuos`. El `GetPlainText` de `ledongthuc/pdf` no reconstruye el orden de líneas: saca el texto corrido, funde columnas y convierte viñetas en letras (`O`, `o.`, `➢`).
2. **Sello CSV**: en estos diez no deja letras sueltas en la capa de texto en ningún extractor (0 secuencias tipo hash; 0 `CSV`). El sello vertical del ARRANQUE aparece en PDFs escaneados (como el decreto), que ya van sin texto. El ruido real es otro: viñetas, ejes de tabla y columnas del índice — se limpia con reglas de post-procesado, no con otro extractor.
3. **Fiabilidad**: el fallo silencioso de página del Go (tasa-residuos) es el peor caso para un contrato JSON: perdería artículos sin avisar. Con `pdftotext` no hubo ni un caso en el corpus.
4. La cabecera `APROBACIÓN / PUBLICACIÓN: BOP nº, fecha` sale bien con ambos en los 8 PDFs de texto (y en el BOP de la instrucción es el rótulo del boletín, no cabecera propia).
