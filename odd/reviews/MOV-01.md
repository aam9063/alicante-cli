# MOV-01 · review

`bus`: paradas, próximas salidas y rutas del bus urbano desde el GTFS del NAP.
Rama `al/mov-01-bus`. Ola 6.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra un doble local en `127.0.0.1` y tiendas
aisladas. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez lo verificó ejecutando, no leyendo, y lo
que el dueño marcó como crítico aguanta:

- **La credencial está bien guardada.** `ALICANTE_NAP_TOKEN` se lee del entorno
  en el momento de la llamada; sin la variable el comando sale con **código 3**
  y el fallo tipado que nombra variable y conjunto 1392, **sin hacer ni una
  petición** (el doble registró 0). Un 401 se reporta como **credencial
  rechazada**, no como host bloqueado. No queda ningún literal de credencial
  en el repo.
- **El flujo son exactamente dos peticiones** por vista (el log del doble:
  `/descarga` con `ApiKey`, `/zip` **sin** ella), la cabecera solo viaja en el
  paso 1, la lista de hosts del paso 2 se **deriva del host que la respuesta
  nombra** (nunca un literal ni un comodín) y un enlace vacío, no-JSON, sin
  host, no-http(s) o de otro host se responde como `source_changed` antes de
  abrir socket. El ZIP va al `parseGTFS` compartido con el tram: no hay segundo
  parser.
- **Honestidad del dato**: las tres vistas dicen que los tiempos son el
  **horario publicado y no tiempo real** (no hay GTFS-Realtime), nombran el
  conjunto 1392 de Vectalia/UTE MIA, llevan «Powered by MITRAMS» con enlace y
  dicen que las condiciones del operador no están publicadas. Nada se inventa:
  las respuestas vacías se nombran con su motivo.
- **Resoluciones**: línea ambigua → error de uso que nombra los candidatos;
  parada que no casa → `not_found`; sin salidas → éxito vacío con aviso.
- **Contrato**: goldens iguales a los renders, ítems validados contra sus
  esquemas, fila familia en el índice (atajo 24). **Docs**: la columna de
  Firma de SRC-MOV es **byte a byte** la de `dev`.

Lo que había era **una fuga de la URL prefirmada en los errores** (media) y tres
avisos. Todos corregidos.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/source/movilidad/bus.go` | La **URL prefirmada de S3 es su propia autorización** (lleva `X-Amz-Signature` y `X-Amz-Credential` en la query) y llegaba al texto del error en cualquier fallo del paso 2, y en el camino de un `enlaceDescarga` malformado. Reproducido: un 403 imprimía la URL firmada en stderr. Es una capacidad equivalente a una credencial en un canal loggable, y rompía la invariante que `httpx` declara. El `ALICANTE_NAP_TOKEN` en sí **nunca** se filtró (verificado sobre veinte salidas, y sigue sin aparecer en stdout, `--json`, goldens, caché ni logs). | **Corregido**: `redactPresigned` deja **host y camino** —lo que una diagnosis necesita— y quita la query; se aplica a los dos caminos que metían el enlace en un error (`mapBusFetchError` y el enlace ilegible). Test `TestBusErrorsNeverPrintThePresignedSignature` que exige que ni la firma ni la credencial AWS salgan y que el host sobreviva. |
| JD-A-002 | aviso | `internal/source/movilidad/bus.go` y `gtfs.go` | Un fallo al parsear el ZIP del bus respondía con la frase del **tram** («El horario del TRAM ya no responde…», porque el parser es compartido) y un fallo del host de S3 se redactaba como «el NAP bloqueó…». La frase que lee la persona nombraba al actor equivocado. | **Corregido**: el fallo de parseo se envuelve con la frase del **bus urbano** y el mismo `Detail` y tipo; los mensajes de fetch hablan del **servidor de la consulta**, no del NAP. |
| JD-A-003 | aviso | `internal/cli/bus.go` + goldens | `renderBusRouteJSONL` era la única ruta de render **sin golden y sin test**: una regresión habría pasado el CI en verde. | **Corregido**: golden `bus-route.jsonl` y `TestGoldenBusRouteJSONL`. |
| JD-A-004 | aviso | `docs/legal.md`, `internal/source/movilidad/doc.go` | La fila legal prometía una caché de 7 días sin decir que la caché de `httpx` es **en memoria**: cada invocación del CLI repite el flujo de dos peticiones y ~1,6 MB. El Feature Map ya lo decía honestamente. | **Corregido**: la fila legal y el doc del paquete dicen «dentro del proceso» y explican la consecuencia. |
| JD-A-005 | sugerencia | `internal/mcp/registry_test.go` | Las tres tools están pinneadas por nombre y `readOnlyHint`, pero ningún test llama a su handler (y el Makefile no tiene `mcp-smoke`). | **Anotado**: hueco de cobertura, no de comportamiento; el servidor MCP es el único sitio donde la caché en proceso y `offline` significan algo, así que merece su tarea. |
| JD-A-006 | sugerencia | `internal/source/movilidad/gtfs.go` | La integridad referencial del parser es asimétrica: un `stop_times→trip` colgante para con código 7, pero un `trip` con `route_id` o `service_id` inexistentes sirve `line:""` o se filtra en silencio. | **Anotado**: **preexistente** y compartido con el tram; por instrucción explícita no se duplicó el parser y no se toca aquí. |

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0** (gofmt, vet,
  staticcheck, govulncheck, tests, arquitectura, `scan_pii` con autoprueba,
  `check_legal`, `lint_comments`, `check_feature_map`, goldens y
  `check_pdf_engine` sin `pdftotext`).
- Con el binario y un doble local en `127.0.0.1` (paso 1 con `enlaceDescarga`,
  paso 2 con el ZIP GTFS commiteado del tram), `ALICANTE_NAP_TOKEN` con un
  valor de mentira **solo en el entorno de la prueba** y tiendas aisladas:
  `bus stops`, `bus arrivals --stop … --at …`, `bus route …`, `--json`,
  rechazos con código 2, y con la variable **sin definir** el fallo de
  credencial con **código 3** y cero peticiones. Tras el barrido, `grep` del
  token de mentira sobre todas las salidas: **0**.
- `git diff docs/legal.md`: la columna de Firma de SRC-MOV es byte a byte la de
  antes; la fila anota las lecturas del 2026-12-13, la LDA del NAP con su
  atribución y las condiciones de Vectalia sin publicar.

## Nota sobre la captura real

`ALICANTE_NAP_TOKEN` **no estaba definido** en el entorno del agente, así que
**no se capturó el GTFS real del bus** y no se inventó nada: los tests usan un
doble local y el ZIP GTFS real ya commiteado del tram, que es GTFS estándar y
ejercita el mismo parser. La captura real se hace el día que el dueño ejecute
con su token (`ALICANTE_NAP_TOKEN=… alicante bus stops`).

## Deuda preexistente que este PR confirma

Los tests `TestPoolsRowAliasAndFamilyPathPrintTheSame` y
`TestTaxesCalendarEndToEnd` fallan de vez en cuando porque
`sameAnswerWithoutFreshness` quita la frescura del `meta` pero **no** el
`retrieved_at` de cada ítem: si una de las tres invocaciones cruza el segundo,
fallan. Es preexistente, no lo toca este diff, y merece su propia tarea.

## Ronda 2 · la captura real del GTFS del bus (T7, 2026-12-15)

Segunda pasada del mismo rol adversarial (`jd-judge-a`, contexto limpio, solo
lectura) sobre el commit de la captura real: `testdata/bus/Vectalia_Alicante.zip`
(1 908 265 B, 7 ficheros, feed del 2026-12-13, agencia UTE MIA), la ficha
`testdata/bus/README.md`, `internal/source/movilidad/bus_capture_test.go`, el
`live_test` del NAP y la fila SRC-MOV anotada.

### Veredicto (ronda 2)

**Aprobado.** El juez ejecutó lo que dice haber comprobado: sha256 recalculado y
descomposición del ZIP fila a fila, los 4 tests de captura en verde, el test live
en SKIP limpio sin `ALICANTE_NAP_TOKEN`, `scan_pii.sh` con su autoprueba,
`lint_comments.sh`, `gofmt`/`go vet`/`go build ./...` y la suite del paquete.
Confirmó que el parser GTFS del tram **no necesitó cambios** (cero referencias
colgantes, `route_type` siempre 3, servicio solo por `calendar_dates.txt`) y que
las cifras de la ficha son todas corroborables desde el ZIP: 29 líneas, 657
paradas, 5 915 viajes, 151 624 pasos, 4 613 filas de calendario, 19 298 puntos de
forma en 71 formas, y la parada `2501` MAISONNAVE-PORTUGAL y la línea `01` SAN
GABRIEL - CIUDAD ELEGIDA entre las filas concretas. La firma de la fila SRC-MOV
sigue idéntica a `dev` y ninguna credencial aparece en el diff (la URL prefirmada
es credencial: se redacta a host y camino; el token solo por entorno).

### Hallazgos (ronda 2)

- **JD-A-006 · sugerencia · `docs/legal.md` (fila SRC-MOV).** La celda arrastraba
  la estimación previa a la captura («~1,6 MB») junto al tamaño medido.
  *Aplicado:* cita «1 908 265 B, medido el 2026-12-15 en la captura de
  testdata/bus/». Firma y columnas intactas.
- **JD-A-007 · sugerencia · `testdata/bus/README.md` y el test.** La ficha afirma
  BOM en las siete cabeceras y `route_type` siempre 3, pero el test solo fijaba el
  BOM de `routes.txt` y no miraba `route_type`. *Aplicado:* el test recorre ahora
  todos los miembros `.txt` y comprueba su BOM, y fija la columna `route_type` (el
  parser no la conserva, así que se comprueba sobre `routes.txt` del propio ZIP).
