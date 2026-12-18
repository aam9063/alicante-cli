# SPIKE-03 · Normativa municipal: recorrer las áreas y medir la extracción de PDF

Rama `al/spike-03-normativa`, worktree `C:/Users/alber/orca/alicante-cli-wt/spike-03-normativa`, base `dev`.
Dueño de superficie: `docs/spikes/**`, `testdata/normativa/**`, `odd/tasks/SPIKE-03-normativa.md`.

## Specs

**S1.** ARRANQUE §15, verbatim: «| SPIKE-03 | Normativa: recorrer todas las áreas de `/es/normativa/`, contar normas, bajar 10 PDF variados (fiscal con tablas, reglamento largo, urbanística escaneada si la hay) y medir la extracción en Go puro frente a `pdftotext` | H-01 | Informe con tasa de artículos bien partidos por PDF y decisión de D-03/D-10 |»

**S2.** ARRANQUE §2.1 (SRC-NORMA), verbatim: «Ordenanzas fiscales (impuestos, tasas, precios públicos, contribuciones especiales), ordenanzas reguladoras, reglamentos, estatutos, decretos e instrucciones, por área temática. El portal de gobierno abierto cuenta más de 150 normas publicadas | Listado HTML por área + PDF en `/sites/default/files/documentos/...`. Cada PDF lleva cabecera con aprobación y BOP de publicación | **[V]** páginas por área y PDF localizados; extracción de texto en SPIKE-03 |»

**S3.** ARRANQUE §14, verbatim: «| Extracción de PDF mala (columnas, sello CSV, tablas fiscales) | SPIKE-03 con 10 normas reales y métrica de calidad; `pdftotext` opcional; texto marcado `extraction_quality` |»

**S4.** ARRANQUE §16 (D-03), verbatim: «| D-03 | Lenguaje | Go (8.1). Se reabre solo si SPIKE-03 sale mal |»

**S5.** ARRANQUE §3 P-06, verbatim: «Una petición a la vez por host.»

**S6.** ARRANQUE §4, verbatim: «| `Regulation` | `id`, `title`, `kind` (`ordenanza_fiscal`, `ordenanza`, `reglamento`, `estatutos`, `instruccion`, `criterio_urbanistico`, `decreto`, `otra`), `subkind` (impuesto, tasa, precio público...), `area`, `approved_by`, `approved_at`, `bulletin` (`{name: "BOP", number, date}`), `in_force_from`, `pdf_url`, `sha256`, `articles[]` |
| `Article` | `regulation_id`, `number`, `heading`, `text`, `path` (título/capítulo/sección) |»

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S5 | Leer `robots.txt` y el aviso legal de `www.alicante.es`, con fecha |
| T2 | S2 | Recorrer **todas** las áreas de `/es/normativa/` y contar las normas reales por área y por tipo, con la URL de cada listado |
| T3 | S2, S6 | Para una muestra, comprobar qué se puede sacar del listado (título, tipo, área) sin abrir el PDF, y qué solo está dentro del PDF (aprobación, BOP, artículos) |
| T4 | S1, S3 | Bajar **10 PDF variados**: uno fiscal con tablas, uno reglamentario largo, uno urbanístico, y el resto que cubran las formas raras. Para cada uno: extraer texto con una herramienta de Go puro disponible y, si hay `pdftotext` en la máquina, con ella también; medir cuántos artículos quedan bien partidos y cuánto ruido deja el sello CSV |
| T5 | S3, S4 | Informe con la métrica por PDF, la comparación y una recomendación explícita para D-03 (seguir en Go puro, o activar `pdftotext` opcional en `doctor`) y para D-10 (parser HTML) |
| T6 | S1 | Capturas recortadas en `testdata/normativa/`: los listados por área y los PDF (o su recorte) que sostienen el informe |

## Log

- **L1** (petición del humano, verbatim): «siempre da fallo el review-report … Quiero que los ci pasen»
- **L2** (restricción de cortesía): una petición a la vez por host, User-Agent honesto, sin reintentos ante 403/429. Bajar diez PDF es aceptable; bajarlos dos veces no.
- **L3** (restricción de datos): las normas son públicas y no llevan datos personales; las capturas se recortan y `scan_pii.sh` tiene que pasar igual.
- **L4** (alcance): este SPIKE decide **cómo** se extrae el texto, no extrae todavía el corpus. El paquete `internal/source/normativa/` y el índice FTS llegan después.
- **L5** (10-12-2026): T1–T6 completadas. 48 recursos en 50 peticiones GET a `www.alicante.es` (2 repetidas y declaradas), todas 200, una a la vez con la pausa de 10 s del `Crawl-delay`; ni un 403/429 ni anti-bot; 10 PDF bajados una sola vez. 154 normas reales en 20 filtros de área (unión exacta; la suma de etiquetas da 212 por normas multi-área). Extracción medida con `github.com/ledongthuc/pdf` (BSD-3, en módulo temporal fuera del repo, no añadido a `go.mod`) y `pdftotext` xpdf 4.00: mismos artículos, mejor partición con `pdftotext`; el Go pierde una página en silencio (tasa-residuos); decreto escaneado sin capa de texto para ambos; sello CSV sin letras sueltas en esta muestra. Informe en `docs/spikes/SPIKE-03-normativa.md`; recomendación D-03: Go se queda; D-10: `x/net/html` basta.
