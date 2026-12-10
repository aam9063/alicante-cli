# Review report: SEDE-02

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-11
- **Scope reviewed:** `dev..64ed5a3` en `al/ola2-sede-02`: `internal/source/sede/`, `internal/app/holidays.go`, `internal/cli/holidays.go`, el esquema, los cuatro goldens y el feature map

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **blocker** | `internal/source/sede/parse.go` | **Una entrada saltada en silencio hace decir «hábil».** El regex exigía dos puntos tras `</strong>`: una entrada sin ellos se saltaba, el parseo salía bien, y `holidays check` respondía **«hábil» con código 0** para un día que la fuente lista como inhábil. Es la dirección de fallo peor que esta tarea existía para impedir, y no tenía test. | **Corregido.** Se cuentan los `<li …><strong` de la sección y se falla con `source_changed` si son más que las entradas leídas. Probado con el binario: la captura sin dos puntos da código 7 con «la sección del año 2026 lista 14 entradas y solo 13 se pudieron leer», nunca un día menos ni un «hábil». |
| **major** | `internal/source/sede/parse.go` + `internal/model/date.go` | **Una fecha imposible se normalizaba en silencio**: «30 de febrero de 2026» desbordaba a 2026-03-02 y se aceptaba con código 0. | **Corregido.** La fecha construida debe coincidir con el día, mes y año que dice el texto; si no, `source_changed`. Probado con «30 de febrero de 2026» y «29 de febrero de 2027», con el detalle que nombra el desbordamiento. |
| **major** | `internal/source/sede/client.go` | `mapFetchError` no mapeaba `ErrTypeOutsideSede`: una redirección a un host fuera de la lista degradaba a `network` (código 5) con el mensaje «No hay conexión con la Sede Electrónica», perdiendo `outside_sede` (código 2). | **Corregido.** Mapeado con su mensaje propio, como ya hacía el cliente de trámites, y probado con un servidor que redirige a un host ajeno: `outside_sede`, código 2, una sola petición al servidor local. |
| minor | `internal/app/holidays.go` | Los años publicados se calculaban pero **no se publicaban**: ni el sobre `--json` ni el pie decían qué cobertura tiene el calendario. | **Corregido.** `meta.notice` con «años publicados: 2026» (y «2026, 2028» con varios) y el pie de texto lo añade. |
| minor | `internal/cli/holidays.go` | `holidays check` heredaba `--year`, `--grep` y `--limit` y los ignoraba en silencio. | **Corregido.** Error de uso con código 2. |
| minor | `schemas/` | La vista de `check` no tenía esquema JSON, así que §5.1 se cumplía solo para la lista. | **Corregido.** `schemas/holiday-check.json` y validación del render real en el test de esquemas, con caso negativo. |
| minor | `internal/source/sede/client_test.go` | El test de host ajeno observaba el guard de modo test de `httpx`, no la lista del cliente. | **Corregido.** Reemplazado por un rechazo real a través de redirección. |
| minor | `internal/source/sede/parse_test.go` | Falta el caso de mes desconocido. | **Corregido** y fijado. |
| minor | `internal/app/holidays_test.go` | La muestra tenía un solo año, así que ni el filtro ni el mensaje de varios años tenían test. | **Corregido.** Dos años con un hueco en medio, y un test que prueba que el año del hueco no se responde como lista vacía. |
| nit | `docs/feature-map.md` | La fila decía «caché 7 días» y la caché es en memoria y por proceso. | **Corregido**: «caché de 7 días dentro del proceso, sin caché persistente». |

## Veredicto

Approve after one correction round → **cumplido**. El revisor dio por blindado lo que la tarea declaraba como trampa principal —el rango honesto por año, en listado, check, texto, JSON y códigos de salida—, confirmó que `scope` solo nace de la marca literal de la página, que la regla de fin de semana se aplica exacta y que los atajos congelados y las capas se respetan. Los tres fallos graves eran de la misma familia que el parser promete detectar: fallar en silencio. Ahora fallan en voz alta y con el motivo escrito.

### Not verified

- La página en vivo: sin red en la review; todo contra la captura y fixtures en loopback.
- `make e2e`, `make tui-smoke`, `make mcp-smoke`, `make browser-e2e`: **no existen como objetivos** en el Makefile; no ejecutables.
- La variante en valenciano (`?idioma=ca`): fuera de alcance, sin probar.
- Redirecciones reales de la sede: razonadas sobre `httpx`, no observadas.
- MCP y TUI: llegan con sus tareas.
