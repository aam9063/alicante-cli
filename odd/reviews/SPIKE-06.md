# Review report: SPIKE-06

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura)
- **Date:** 2026-12-10
- **Scope reviewed:** `docs/spikes/SPIKE-06-opendata.md` y las capturas de `testdata/opendata/`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| minor | `SPIKE-06-opendata.md` | Los temas del menú se atribuían a la captura de 2024, pero solo aparecen en la de 2019, y «Vivienda» no aparece en ninguna. | **Corregido.** Reatribuido a 2019 y «Vivienda» eliminado con nota de que ninguna captura lo sostiene. |
| minor | `SPIKE-06-opendata.md` | Los cinco intentos TCP con timeout, la consulta a `archive.org/wayback/available` y la página vacía de `group/espacios-urbanos` no tenían captura ni marca, y los cinco intentos conviven con la regla de «sin bucles». | **Corregido.** Marcados como observados sin captura, con una frase que justifica los cinco intentos manuales espaciados y por qué no son un bucle. La página del grupo se capturó, que era la opción fuerte. |
| minor | `SPIKE-06-opendata.md` | «`?q=search/type/dataset` y `?q=catalog.xml` devuelven 404 en el archivo»: el índice CDX solo prueba que nunca se archivaron, y la captura de 2024 lista uno de ellos como enlace vivo. | **Corregido.** Reformulado a lo que la evidencia sostiene. |
| nit | `SPIKE-06-opendata.md` | `?q=group/espacios-urbanos` estaba en el CDX pero sin fichero capturado. | **Resuelto con captura** del archivo (una petición, UA honesto). |

## Veredicto

Approve. Es un parcial honesto por fuerza mayor: el portal **no respondió** en toda la sesión (timeouts de conexión en 80/443, cinco intentos espaciados) y el agregador nacional devolvió un desafío anti-bot que **no se intentó esquivar**, que es exactamente lo que el charter manda. Lo verificable está capturado con fecha: DKAN sobre Drupal 7, el aviso legal y la política de licencias (CC BY 4.0 y CC BY-ND 4.0). ODbL y «sin especificar» quedan como no vistos, ni confirmados ni descartados.

### Not verified

- Todo lo que el propio informe declara no confirmado: `robots.txt`, las respuestas reales de las rutas API, el catálogo con licencia por conjunto, y los dos recursos (callejero y fiscal).
- La alcanzabilidad en vivo del host: puede estar caído, migrado o filtrando por red de origen.
- Las evidencias por instantánea son de 2019 a 2024; el estado actual del portal puede no coincidir.
