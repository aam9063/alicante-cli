# Review report: SPIKE-03

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-11
- **Scope reviewed:** `docs/spikes/SPIKE-03-normativa.md` y `testdata/normativa/` (92 capturas, diez PDF, métricas de extracción)

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **major** | `SPIKE-03-normativa.md` (§5 D-03 y §5.2) | La frase de decisión afirmaba que el extractor en Go puro conseguía «el 100 % del contenido» de los nueve PDF con capa de texto, mientras su propia tabla y `metricas.md` dicen **7 de 10** en `tasa-residuos`, con la **página 1 entera perdida en silencio** (cabecera y artículos 1 a 3); la lista incluso escribía «10» donde va «7». Sobreestimaba el respaldo en la métrica que decide. La recomendación —motor por capas, `pdftotext` preferente, `extraction_quality`— sí se seguía de la evidencia. | **Corregido.** Las dos frases dicen lo medido: Go cubre el corpus salvo dos casos —el decreto sin capa de texto y `tasa-residuos`, donde pierde la página 1 en silencio—; en los otros ocho saca los artículos completos. La recomendación no cambia. |
| minor | `SPIKE-03-normativa.md` vs `testdata/normativa/extraccion/metricas.md` | Licencia contradictoria del extractor: el informe decía BSD-3 y el fichero de métricas MIT, con «autores de Go» impreciso: es un fork de `rsc/pdf`. | **Corregido.** BSD-3 verificada en el `LICENSE` del módulo, atribuida como fork de `rsc/pdf`, en los dos sitios. |
| minor | `SPIKE-03-normativa.md` (§5.1) | El `pdftotext` de la máquina es **xpdf 4.00**, no poppler, y los recuentos de líneas partidas son específicos de su motor: no son transferibles. El informe no lo decía. | **Corregido.** Nota de validez para xpdf 4.00, aviso de que con poppler puede variar, y el requisito de que `doctor` informe también el sabor. |
| nit | `SPIKE-03-normativa.md` (recuento de peticiones) | «48 peticiones» cuenta recursos; en el cable hubo 50 con las dos repeticiones ya declaradas. | **Corregido** el titular: «48 recursos (50 peticiones, 2 repetidas y declaradas)». |
| nit | `SPIKE-03-normativa.md` §4 | Artefacto de edición: «( MacBook-calidad no aplica; en esta máquina)». | **Corregido**, eliminado. |

## Veredicto

Approve after one correction round → **cumplido**. El revisor recalculó por su cuenta y confirmó exacto: 154 normas en el índice, la unión de los 20 filtros igual a 154 (suma 212 por las normas multiárea), la tabla por área y por tipo al 100 % en los 20 casos, el desglose de recursos, los diez `sha256` y páginas, y la fila de `tasa-residuos` con su `[PAGE 1 ERR: unexpected delimiter '<']` reproducida. También reprodujo entero el lado `pdftotext` con la misma herramienta y versión. La única corrección de fondo era la frase que sostenía D-03, y ahora dice la verdad: **Go se queda, con motor por capas y la calidad marcada**, porque el fallo real no es del lenguaje sino de la partición de texto.

### Not verified

- El lado Go de la métrica (recuentos exactos por PDF y tiempos) no es reproducible sin red: el programa vivía en un módulo temporal fuera del repo. Corroborado de forma indirecta por las muestras guardadas.
- El sello CSV se declara ausente **en esta muestra de diez**; una fuente escaneada futura puede reintroducirlo. No se intentó OCR.
- `SRC-PROY` (`w3` iniciativas normativas) quedó fuera del alcance y así se declara.
