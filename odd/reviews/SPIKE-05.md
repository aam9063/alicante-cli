# Review report: SPIKE-05

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-11
- **Scope reviewed:** `docs/spikes/SPIKE-05-publicaciones.md` y `testdata/publicaciones/` (capturas de BOE, BOP, DOGV y Pleno)

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **major** | `SPIKE-05-publicaciones.md` (§2.2) | El bloque «forma real de la respuesta» del BOE **no coincidía con su captura**: la captura estaba aplanada y reestructurada —`diario` como objeto, número **255** (`BOE-S-2026-255`)— mientras el informe mostraba un envoltorio `data.sumario`, `diario[0]` como array, número **240** y `item` singular donde la captura tiene `item[]`. El 240 no lo sostenía ninguna captura, y de ese bloque se decide la forma del futuro parser. | **Corregido.** Bloque reescrito contra una captura cruda nueva (388 KB, sin modificar): número **255** y anidamiento real `data.sumario → diario[0] → seccion[] → departamento[] → epigrafe[] → item`. La captura vieja queda etiquetada como recorte aplanado que **no se debe parsear**. Y una trampa nueva, observada: `item` es **objeto** cuando el epígrafe tiene un solo documento y **array** cuando tiene varios. |
| **major** | `SPIKE-05-publicaciones.md` (§5) | Las **formas de URL del Pleno**, que son el entregable central del SPIKE, no estaban en las capturas: los recortes sustituían el HTML por texto y perdían todos los `href`. No había evidencia de `extracto.php?fecha=…&sesion=N`, de `descarga-documento.php?tipo=1/2`, de los valores concretos de `sesion`, ni del PDF que enlaza la noticia. | **Corregido.** Dos fragmentos HTML nuevos con los `href`: la fila del índice con sus cuatro tarjetas y el enlace de la noticia al PDF. Con eso T6 queda cerrado. |
| minor | `SPIKE-05-publicaciones.md` (§DOGV) | El extracto del bundle no contiene `fillSearch`, `organismosEmisoresId` ni la lista de campos del POST que el informe le atribuía. | **Corregido.** Marcado como «leído del bundle en vivo, no capturado». |
| minor | `SPIKE-05-publicaciones.md` (§BOE robots) | «504.779 B, 12.580 reglas `Disallow`» y «sin `Crawl-delay` ni `Sitemap`» no se podían comprobar desde un recorte que guarda las primeras 60 reglas. | **Corregido.** `robots.txt` completo contado: 14.395 líneas, **12.578** `Disallow` (el informe decía 12.580), 4 `Allow`, cero `Crawl-delay`, cero `Sitemap`, con las últimas doce líneas guardadas. |
| nit | `SPIKE-05-publicaciones.md` (§BOE API) | «También `application/xml`» no se había sondeado, y los nombres `APIsumarioBOE.pdf` y el XSD no aparecían en el recorte. | **Corregido.** Formato XML sondeado y capturado (200, 219 KB recortado); los nombres de la documentación, marcados como leídos en vivo sin captura. |
| nit | `SPIKE-05-publicaciones.md` (§Pleno) | Los tamaños 134.100 y 961.212 B no están en las cabeceras de los PDF (van con `Transfer-Encoding: chunked`). | **Corregido.** Atribuidos al contador de bytes de `curl`, no a cabeceras. |

## Veredicto

Approve after one correction round → **cumplido**. Las conclusiones legales estaban bien sostenidas y el revisor las confirmó contra las capturas: el `robots.txt` del BOP prohíbe todos los árboles del boletín y la portada responde **403 real**, con el catálogo de datos abiertos sin ningún conjunto de boletines — de ahí el `no-go` que el informe deja, correctamente, en manos de la puerta H-01; el `Disallow: /datos/` del DOGV cubre los PDF mientras la ruta de la API no aparece en su robots, que es exactamente «listar metadatos sí, servir PDF no»; y el BOE **no** se filtra por DIR3: `L01030149` no aparece en ninguno de los tres sumarios ni en la tabla de departamentos, así que el filtro es por título y en cliente.

Los dos majors eran la misma enfermedad en distinto sitio: la evidencia no era la que el informe decía. Ahora el bloque del BOE viene de una captura cruda, y las URL del Pleno tienen sus `href`.

### Not verified

- El formato de fecha del POST de búsqueda del DOGV sigue sin confirmarse tras tres intentos fallidos, y su API sale de un bundle no documentado: puede cambiar sin aviso.
- El patrón de títulos del BOE para Alicante está observado en un solo día con anuncio municipal; la sección V (contratación) no tiene muestra.
- El interior de los PDF de orden del día y acta, el comportamiento de `extracto.php` y `busqueda.php`, y la regla de numeración de `sesion` (una sesión del 4 de diciembre lleva `sesion=2` siendo una sola tarjeta).
