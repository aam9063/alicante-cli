# VIV-04 · review

`housing calls`: las convocatorias de vivienda, cruzando BDNS, la noticia del
Bono y el DOGV. Rama `al/viv-04-calls`. Ola 5B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra `testdata/convocatorias/` servido en
`127.0.0.1` —con y sin `pdftotext`— y tiendas aisladas. Una ronda de
correcciones.

## Veredicto

**Aprobado tras corregir.** **Sin bloqueantes ni hallazgos medios.** Se
verificó con el binario y aguanta:

- **La aritmética del estado**: `open` sale únicamente de `windowCovers` (la
  función que ya existía en `grants.go`) sobre las fechas **publicadas** y el
  reloj de la casa; el binario sirvió bono cerrada, BDNS abierta y DOGV con
  `open: null` («sin plazo publicado — no calcula estado y no se asume
  abierta»), y `--open` filtra sobre ese campo contando aparte las
  indecidibles. El aviso dice en cada respuesta que es aritmética y no una
  decisión.
- **El acotado de BDNS y DOGV**: el filtro de emisor que ya existía
  (`nivel2 = ALICANTE` + `nivel3 = AYUNTAMIENTO DE ALICANTE`) más las palabras
  del **título publicado**, con los conteos reales en el aviso («2 convocatorias
  del Ayuntamiento leídas en 1 página; 1 entró»). Una fila de Benissa sale por
  emisor, una de festivales por título. Un día sin número del DOGV degrada a
  dato, no a fallo.
- **Honestidad**: ninguna salida dice «cumples», «tienes derecho» ni «puedes
  optar» (grep sobre todas las salidas, texto y JSON, con y sin `pdftotext`);
  no hay campo de datos personales (test por reflexión); los avisos de que no
  existe listado por municipio de EVha ni del Registro de Vivienda y de que la
  Generalitat publica su Bono por ejercicio están en cada respuesta.
- **La degradación**: con `pdftotext` las bases llegan (9 páginas, puntos
  1/3/7/8); sin él la respuesta sale con código 0 llevando cuantía, condiciones
  y plazo verbatim, y el aviso con el enlace del PDF; una noticia a la que
  falta una parte documentada es código 7 (7 casos mutados).
- **Nada inventado**: el código solo lee `fechaInicioSolicitud`/`fechaFinSolicitud`/
  `fechaRecepcion`, campos que el API real publica.
- **Contratos**: los tres goldens coinciden con los renderers; los ítems validan
  contra `schemas/housing_call.json`, que es **fichero nuevo** (`git diff dev --
  schemas/` vacío); `--json`/`--jsonl`; todas las negativas con código 2; el
  alias `vivienda convocatorias` equivalente; el **test stdio de MCP** es real
  (llama al handler por pipes y aserta 3 ítems y 1 con `open:true`).
- **Docs**: el Feature Map actualizado con `calls` y la fila **SRC-BONO**
  anotada con las lecturas del 2026-12-14, el Paquete a `internal/source/pmva/`
  y «por decidir» en 16; la celda de Firma es **byte a byte** la de `dev`.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | aviso | `internal/cli/housing.go` | `housingCallStatusDate` leía `Evidence[0]` sin comprobar que hubiera evidencia: **panic latente** si un `HousingCall` llegara sin ella. Hoy no es disparable (los tres constructores ponen ≥1 y el esquema exige `minItems: 1`), pero sí para el próximo tipo que se añada. | **Corregido**: guarda de longitud y `return date` cuando no hay evidencia. |
| JD-A-002 | aviso | `internal/app/housing_calls.go` | En un día **sin publicación del DOGV**, `Day.Date` viene vacío y el aviso imprimía «El DOGV no publicó número el día **:**». | **Corregido**: se usa el día que se pidió (la fecha estaba en el ámbito y no se usaba). |
| JD-A-003 | aviso | `internal/app/housing_calls.go` | El aviso del filtro `--open` llamaba **«servidas» a las convocatorias que quedan fuera** y usaba plural con singular («1 convocatorias», «1 entraron»). Es la superficie de honestidad: leía contradictorio. | **Corregido**: la frase dice cuántas quedan fuera y por qué, y los conteos tienen concordancia singular/plural (`housingCalls*Noun`). Tests y aviso al día. |
| JD-A-004 | aviso | `internal/source/pmva/bono_bases.go` | La rama que convierte un **cambio real de la web** en `source_changed` —motor externo leyó el PDF pero los puntos numerados ya no salen— **no tenía test**; solo estaba pinneado el centinela del motor Go. | **Corregido**: extraída `bonoBasesShapeFailure(engine, missing)`, con test de las dos ramas (`TestBonoBasesShapeFailureByEngine`). |
| JD-A-005 | sugerencia | `internal/source/pmva/bono_news.go` | Toda línea del cuerpo que no sea cuantía ni plazo se sirve como `conditions`: una futura frase de entrada se etiquetaría como condición publicada. | **Anotado**: la captura fija exactamente dos líneas y hoy no se inventa nada; si el portal añade prosa, el aviso de forma debería cubrirlo. |
| JD-A-006 | sugerencia | `internal/app/housing_calls.go` (tests) | Faltaban tests de frontera: plazo que **termina hoy**, ventana invertida, plazo pasado de otro año, y BDNS **sin ventana publicada**. | **Corregido**: `TestHousingCallsOpenWindowBoundaries` con los cinco casos y el ítem BDNS sin ventana (estado nulo). |
| JD-A-007 | aviso (solo registro) | `odd/tasks/VIV-04-housing-calls.md` | El Log **no anotaba la excepción de test-first** (regla del ARRANQUE §10). | **Corregido**: entrada L7 que lo dice sin adornos, con la causa (el encargo no lo repetía como condición). |
| JD-A-008 | sugerencia | `internal/cli/housing.go` | «Cuantía: 248000» sin unidad ni formato: es el número exacto del API, pero ambiguo en la salida legible. | **Anotado**: formatear con su moneda en el render de texto es un cambio pequeño y honesto (no toca el JSON); queda para el pulido. |

## Nota de proceso

Esta tarea **no se hizo test-first** y el Log lo dice (L7). Los tests que hay
son de comportamiento observable y fallarían con la funcionalidad rota (lo
comprobó el juez: narrowing, aritmética de apertura, degradación, propagación
de errores y día sin publicación están pinneados), pero la evidencia RED no
existe y no se presenta como si existiera. La causa está anotada: el encargo no
lo repetía como condición explícita.

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde (44 paquetes); `go test ./internal/model/` verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0** (el primer intento de
  la ronda dio `gofmt` sobre un test que edité a mano; formateado y verde).
- Con el binario y tiendas aisladas: `housing calls` (3 ítems: bono cerrada,
  BDNS abierta, DOGV sin plazo), `--open` (1 ítem y el aviso contando las que
  quedan fuera), `--json`, `--grep bono` → código 2, y con el PATH sin
  `pdftotext` la degradación con su aviso. Grep de «cumples» y «tienes
  derecho»: ausente.
- `git diff dev -- schemas/`: vacío (solo el fichero nuevo sin seguimiento).
  `git diff docs/legal.md`: la celda de Firma de SRC-BONO y SRC-PMVA es byte a
  byte la de `dev`.
