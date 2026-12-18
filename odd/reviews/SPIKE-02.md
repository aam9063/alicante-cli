# Review report: SPIKE-02

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura)
- **Date:** 2026-12-10
- **Scope reviewed:** `docs/spikes/SPIKE-02-sede.md` y las capturas de `testdata/sede/` y `testdata/edictos/`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **major** | `testdata/edictos/edictos.rss` | **Fixture que se contradice a sí mismo**: declara `encoding="ISO-8859-1"` y lleva bytes UTF-8, porque el escáner de PII abortaba con Latin-1. Un parser que respete la declaración —lo que el propio informe exige como trampa 1— produciría mojibake; el fixture solo lo pasaba el parser que ignora la declaración, justo el error que se quiere prevenir. | **Corregido.** La captura está de vuelta en ISO-8859-1 real (8.926 bytes, acentos de un solo byte, CRLF conservado, `git check-attr text` = `unset`). El escáner ya lee bytes y `testdata/**` es `-text`, así que la trampa vive en el fixture y no en un README. |
| minor | `SPIKE-02-sede.md` | «9 peticiones a `sedeelectronica.alicante.es`» cuando `headers-resumen.txt` tiene 8 secciones de ese host. | **Corregido** a 8, con el recuento citado. |
| minor | `SPIKE-02-sede.md` | «85 `<item>` (78+7)» no lo prueba un recorte de 10 ítems. | **Marcado** como observado en vivo sin captura. |
| minor | `SPIKE-02-sede.md` | «La página 1 mostraba 103 filas» no es verificable con el recorte (32 filas). | **Marcado** como observado en vivo sin captura. |
| minor | `testdata/sede/*.html` | Un comentario HTML inyectado **antes** de `<?xml ...?>` rompe el parseo XML estricto del fixture. | **Corregido.** El comentario pasa tras la declaración; la primera línea es la de la respuesta real. |
| nit | `testdata/sede/headers-resumen.txt` | `CARPETA_SID` en claro. | **Corregido** como `[[SESION_OCULTA]]`. |
| nit | `testdata/sede/README.md` | Nombres de cargos públicos en las capturas de prensa sin política escrita. | **Corregido.** README nuevo que declara que son cargos públicos y se dejan tal cual (P-07), para que no se lea como omisión. |

## Veredicto

Approve after one correction round → **cumplido**. El campo era bueno: el RSS con su codificación confirmada a tres niveles, el expediente dentro del `title`, la ficha con `texpcod=ES03` y no `ES02`, los inhábiles en prosa, el aviso legal que cubre los tres dominios, la carpeta ciudadana sin abrir la identificación y cero peticiones a escritura. El fixture era el problema, y ahora es fiel.

### Not verified

- El calendario de regeneración del feed y el límite de ítems.
- Los años anteriores en `inhabiles.php` (la captura solo tiene 2026).
- La paginación real de la agenda, la forma del handoff de Cl@ve y todo lo que hay tras `bpm.alicante.es`, que no se tocó.
- `cookiesession1` del portal sigue sin enmascarar en el resumen de cabeceras: no es dato de tercero, pero es higiene pendiente.
