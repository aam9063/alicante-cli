# PUB-06 · `bulletin dogv`: un día sin publicación no es una web cambiada

Rama: `al/pub-06-dogv-empty` · Ola 4 (publicaciones), corrección de PUB-04

## Specs

**S1.** ARRANQUE §6.3, verbatim: «| 0 | | Éxito (mira `meta.stale` y `meta.notice`) |», «| 7 | `source_changed` | La web cambió de forma (404 en URL conocida, HTML o JSON con forma inesperada). Mensaje con enlace a issue prellenada |». Un día en que el boletín no se publica **no** es una web cambiada.

**S2.** ARRANQUE §3/§4 y P-04: lo que la fuente no publica no aparece y no se deduce. El DOGV publica de lunes a viernes; en sábado, domingo o festivo no hay número.

**S3.** Observado en origen el 2026-12-12 (sábado), una petición por recurso:

```
GET https://dogv.gva.es/dogv-portal/dogv?date=2026-12-12&lang=es
→ 200 application/json: {"cabecera":null,"disposiciones":null,"esBis":null,
                          "fechaSumario":null,"codigoInsercion":null,
                          "existeUrl":null,"urlPdf":null}
GET …?date=2026-12-11 → 200: cabecera.numeroDogv 10512, 60 disposiciones
GET …?date=2026-12-10 → 200: cabecera.numeroDogv 10511, 62 disposiciones
```

El cuerpo vacío es la respuesta **correcta** de un día sin número, y el parser lo trataba como forma inesperada → `source_changed` (exit 7). Efecto: `alicante bulletin dogv --since <sábado>` fallaba con un error de fuente que no lo era, y en `--json` un agente recibía un 7 en vez de «no hay boletín ese día».

**S4.** La corrección: el día es «sin publicación» (`NoPublication`) **solo** cuando el cuerpo es el documento que la fuente envía en ese caso —las claves `cabecera`, `disposiciones` y `fechaSumario` presentes y literalmente `null`—, tal como se capturó en S3. Un cuerpo que no sea ese documento, aunque no traiga número, sigue siendo `source_changed` (S6): la excepción es la forma observada, no «cualquier 200 sin número». La caminata del rango lo salta, no rompe, y `meta.notice` dice cuántos días de los consultados no tuvieron número.

**S5.** La salida legible imprime `meta.notice` en el pie, como ya hacen `access` y `appointments`: en un día sin boletín la diferencia entre «no hay anuncios» y «no había boletín» es justo la frase que el aviso lleva.

**S6.** Un cuerpo que **sí** cambia de forma (cabecera ilegible con `fechaSumario` presente, `disposiciones` de un tipo que no es lista, JSON inválido) sigue siendo `source_changed` con exit 7 y su issue prellenada: la excepción es solo el documento vacío.

**S7.** AGENTS.md §5.1: «Ningún test de PR toca la red»; la captura del día vacío vive en `testdata/publicaciones/dogv/dia_vacio.json`; «La salida de cada comando valida contra su JSON Schema» y los goldens de texto y JSON quedan al día; «stdout solo lleva el resultado».

**S8.** Informe de review en `odd/reviews/PUB-06.md` con `## Veredicto` y `## Hallazgos`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S3, S7 | Captura del día sin publicación | `testdata/publicaciones/dogv/` |
| T2 | S4, S6 | `parseDay`/`Announcements`: día vacío = sin publicación; forma rota sigue siendo 7 | `internal/source/dogv/` |
| T3 | S4, S5 | La caminata salta el día y el aviso lo cuenta; el pie lo imprime | `internal/app/`, `internal/cli/` |
| T4 | S7, S8 | Goldens, verificación con el binario, revisión e informe | `internal/cli/testdata/golden/`, `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «vale vale. no, quiero que esté todo bien armado y completo. o todo o nada.»
- **L2** (cómo apareció): al revisar los comandos rotos para la release, `bin/alicante bulletin dogv` respondía **código 7** «La API del DOGV ha cambiado de forma». Comprobado en origen el 2026-12-12: la API responde 200 con el documento entero a `null` en un día sin publicación (sábado), y con el sumario completo en los días laborables. No era una web cambiada, era un día vacío leído como error.
- **L3** (alcance): no se toca el criterio del emisor ni la forma de las disposiciones; solo el caso del documento vacío y su aviso.
