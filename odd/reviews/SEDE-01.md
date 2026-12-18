# Review report: SEDE-01

- **Reviewers:** review del proyecto (`jd-judge-a`, contexto limpio), review nativa RDD (`review-f1cffb91a1e784d3`, lentes risk y reliability, tier alto por el item 2), y verificador independiente (`gentle-ai-verify`) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-11
- **Scope reviewed:** `dev..4efdcfb` en `al/sede-01-notices`: 16 ficheros, 2.148 líneas — `internal/source/edictos`, el nuevo `internal/app`, el comando `notices`, su esquema, sus goldens y la entrada del feature map

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **major** | `internal/app/notices.go`, `internal/source/edictos/client.go` | **La caché era un contrato que mentía**: `app.New()` y el cliente se crean en cada invocación, así que el TTL de 15 min nunca sobrevivía al proceso. `--offline` salía siempre con código 6, `--refresh` no tenía efecto observable, el pie «dato en caché caducado» era inalcanzable y el feature map anunciaba una caché que no existía. | **Corregido.** Una caché persistente de cuerpos no es opción: P-07 prohíbe guardar edictos con nombres de terceros. El TTL es por proceso —real en MCP y TUI, que viven— y el CLI es honesto: `--offline` devuelve un error de uso que lo explica y dice qué hacer. El feature map cuenta la verdad. Test del mensaje y test de que dos llamadas dentro del mismo proceso solo hacen una petición. |
| minor | `internal/source/edictos/client.go` | El error de red en texto salía **dos veces** y en inglés («dial tcp… connectex…»), sin la frase «qué hacer» que exige S6. | **Corregido.** Mensaje en español de una frase por tipo de fallo; la causa técnica va solo en `Detail`. |
| minor | `internal/source/edictos/parse.go` | Una declaración Latin-1 sobre bytes UTF-8 producía **mojibake silencioso** («AprobaciÃ³n»), sin señal, en el título de un documento de tercero. | **Corregido.** Con declaración Latin-1, la secuencia 0xC2/0xC3 + byte de continuación falla con `source_changed` en vez de transcodificar a ciegas. Test. |
| minor | `internal/app/notices_test.go` (T7) | El test de «no guarda nada» comparaba solo nombres en el directorio de trabajo: una escritura en un fichero existente, en `$HOME` o en la base local habría pasado. | **Corregido.** `t.TempDir()` con `t.Chdir`, árbol completo comparado (nombres, tamaños y SHA-256) y reflexión sobre `model.Notice` para probar que no tiene campo de cuerpo. |
| minor | `internal/cli/notices.go` | `--limit -5` se ignoraba en silencio y `--json --jsonl` juntos preferían `--jsonl` sin avisar: dos contratos de §5.2 desviados sin decirlo. | **Corregido.** Los dos son error de uso con mensaje claro. |
| minor | `internal/app/notices.go` | `meta.retrieved_at` iba a segundos y el de cada item con nanosegundos: precisión distinta en el mismo sobre. | **Corregido.** Ambos a segundos. |
| minor | `internal/source/edictos/parse.go` | La familia de expediente aceptaba más de lo observado y, con dos expedientes en un título, se quedaba con el primero en silencio. | **Documentado** en el feature map: forma genérica de prefijo de área, y «gana el primero» escrito. |
| minor | `internal/source/edictos/parse.go` | Un `<title>` partido en líneas conservaba `\n\t\t\t` dentro de `title` y `raw_title`. | **Corregido.** Espacio interior plegado en `title`, `raw_title` byte a byte (P-04). Test. |
| minor | `internal/archtest/rules.go` | El escaneo usaba `Imports` sin ficheros de test: un test de `cli` que importara `source/edictos` no habría violado la regla de capas. | **Corregido.** `TestImports`/`XTestImports` incluidos en la regla de capas, con test de que un import malo de test se caza. |
| nit | `internal/cli/notices.go` | El render ignora el ancho de terminal (un título de 160 caracteres en una línea). | **Aplazado** a UX-04 y escrito como pendiente en el feature map. |

## Veredicto

Approve after one correction round → **cumplido**, con las tres reviews concordando en lo esencial. El verificador independiente dio **7/7 PASS** ejecutando el binario: el parser honra la declaración y, ante una declaración que miente, **falla en voz alta** con `source_changed` en vez de producir mojibake; `raw_title` es byte a byte en los diez ítems; el expediente aparece solo donde el título lo lleva; dos ejecuciones no dejan **ni un fichero** ni en el directorio ni en `$HOME`; `--jsonl` no lleva ninguna clave de descripción y los errores no llevan títulos; y los filtros y códigos de salida se comportan como dice el charter.

Lo que impidió el aprobado directo era el major: el comando anunciaba una caché y un `--offline` que no podían funcionar jamás por construcción, y eso es un contrato visible roto en silencio. Está cerrado con la decisión correcta —no se cachea el cuerpo de un edicto porque P-07 lo prohíbe— y con el CLI diciendo la verdad.

### Avisos de la review nativa, pendientes como trabajo posterior

Ninguno bloquea y ninguno reabre este candidato:

- **R3-001** (`internal/cli/notices.go:145-158`): el renderer JSONL crea un sobre por edicto sin verificar la capacidad del buffer ni tratar errores de escritura de forma atómica entre líneas.
- **R3-002** (`internal/app/notices.go:154-164`): el filtro de fechas convierte los límites a UTC antes de extraer la fecha de calendario, lo que puede desplazar los bordes entre husos si se pasa una hora local sin zona.
- **R3-003** (`internal/source/edictos/parse.go:83-98`): el parser reinicia el campo en curso solo con su etiqueta de cierre; etiquetas hermanas inesperadas dentro de un ítem pueden dejar estado viejo con un RSS mal formado.
- **R3-004** (`internal/cli/notices_test.go:134-148`): el test de punta a punta comprueba recuento, versión y fuente, pero no `stale`, `attribution` ni `notice`, ni la estructura exacta de cada edicto.

### Not verified

- El feed en vivo (85 ítems, cabeceras reales, calendario de regeneración): sin red en la verificación; todo se probó contra la captura de 10 ítems y contra el código.
- `make e2e` y `ALICANTE_FIXTURES`: el arnés no existe todavía; se usó un servidor loopback ad hoc.
- La caché persistente no existe por diseño (P-07); su comportamiento real solo se podrá ver en MCP y TUI, que aún no existen.
- MCP, TUI y vigilancias: fuera del alcance de esta rebanada.
