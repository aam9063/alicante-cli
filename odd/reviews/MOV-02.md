# MOV-02 · review

`tram`: paradas y próximas salidas desde el GTFS del operador. Rama
`al/mov-02-tram`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra un doble local de la captura.

## Veredicto

**Aprobado tras corregir.** El comportamiento cumplía los specs, pero la
revisión encontró dos cosas que se habrían visto en uso: una lista recortada por
`--limit` se presentaba como el horario completo, y las llegadas se sellaban con
el reloj de la aplicación en vez del momento de la descarga (frescura falsa con
la caché de 24 h). Las dos corregidas con su test, más la documentación que aún
nombraba un paquete inexistente y la anotación legal de la fuente.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/app/tram.go` + `internal/cli/tram.go` | `DeparturesTruncated` no lo consumía ningún renderer: con `--limit 5` en la vista de salidas se imprimían 5 y nada más, sin marca de corte — la persona leía un horario recortado como la jornada completa. | **Corregido**: el render avisa «… lista cortada por --limit: hay más salidas en el horario»; test `TestTramTruncatedListSaysSo`. |
| JD-A-002 | aviso | `internal/app/tram.go` | Las llegadas llevaban `retrieved_at = a.now()` (reloj de la app), no el momento de la descarga del feed: con la caché de 24 h afirmaban una frescura falsa y paradas y llegadas del mismo sobre llevaban instantes distintos. | **Corregido**: se sellan con `feed.RetrievedAt`, como las paradas; test `TestTramDeparturesStampTheDownload`. |
| JD-A-003 | aviso | `internal/app/tram.go` | Al repartir el presupuesto de `--limit` entre paradas, si una lo consumía justo, las siguientes quedaban vacías y marcadas sin que el aviso de límite apareciera. | **Corregido**: agotar el presupuesto marca `limitReached` cuando la parada tenía paso. |
| JD-A-004 | aviso | `docs/feature-map.md`, `internal/source/movilidad/doc.go`, `internal/app/tram.go`, task | Cuatro sitios decían `internal/source/tram/`, un paquete que no existe (es `movilidad`, la fuente del inventario). | **Corregido**: los cuatro apuntan al paquete real, y el Log de la tarea ya no afirma que el gate legal exigiera otro nombre. |
| JD-A-005 | media | `docs/legal.md` (SRC-MOV) | La fila cubría `movilidad.alicante.es`, pero este PR empieza a leer `tramalicante.es` (el feed oficial del TRAM), que la fila no nombraba ni tenía licencia anotada. | **Corregido**: la celda de texto legal anota la lectura en origen del 2026-12-13 y que **la licencia propia del feed no está publicada** (el conjunto también está en el NAP bajo su LDA). **La firma no se toca.** |
| JD-A-006 | sugerencia | `internal/source/movilidad/gtfs.go` | Faltan tests para las ramas de error de `route_id`/`stop_id`/`trip_id` repetidos y del tope de rango del calendario. | **Seguimiento**: las ramas están implementadas y dan código 7, pero sin test que las pinche; queda anotado para la tarea del bus, que compartirá el parser. |

## Verificación

- `bash scripts/check.sh`: **exit 0**.
- **Con el binario** contra la captura: 70 paradas con sus líneas, colores y
  zona; `--stop luceros --at 12:00` con las salidas desde esa hora según el
  horario (231 pasadas del servicio del día, hasta las 23:54); `--stop centro`
  vacío con su aviso; `--route 3` filtra por nombre corto o código; `--offline`
  → exit 2.
- Nada de tiempo real: `meta.notice` dice «según el horario publicado; el
  operador no publica posiciones en vivo» y los tiempos son los del GTFS.
- El día de servicio sale de `calendar` + `calendar_dates`, con las excepciones
  aplicadas; una parada sin servicio lo dice.

## Riesgo

`Risk: item 3` — el paquete nuevo se llama `internal/source/movilidad/` porque
SRC-MOV es la fuente del inventario y el bus entrará en él; el cambio toca la
tabla `bodies`, el `App` (campo y wiring) y los esquemas `stop.json` y
`arrival.json`. La fila legal es la misma, con la lectura en origen anotada y la
firma intacta.

## Seguimiento

- El bus (MOV-01) sigue bloqueado: el GTFS del NAP exige registro para obtener
  la cabecera de autenticación, y eso lo tiene que tramitar el dueño.
- Las horas del horario que pasan de 24 (25:xx) se sirven como del día de
  servicio, y el Feature Map lo dice.
