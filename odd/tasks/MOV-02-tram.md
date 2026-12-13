# MOV-02 · `tram`: paradas y próximos tranvías desde el GTFS

Rama: `al/mov-02-tram` · Ola 6 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §15, Ola 6, verbatim: «| MOV-02 | TRAM: paradas y próximos desde GTFS |». La fila del índice es `tram` (sin alias).

**S2.** **La forma está capturada** (2026-12-13). El operador publica el GTFS en abierto, **sin autenticación**, y se descarga en una sola petición:

```
GET http://www.tramalicante.es/google_transit_feed/google_transit.zip
→ 200, 330 KB, ZIP con agency.txt, calendar.txt, calendar_dates.txt, trips.txt,
  stop_times.txt (1,7 MB), stops.txt, routes.txt y shapes.txt
```

Captura: `testdata/tram/google_transit.zip`.

**S3.** Lo que se sirve es el **horario publicado**, no tiempo real: el TRAM no publica GTFS-Realtime (verificado el 2026-12-13). `meta.notice` lo dice con esas palabras: «próximos según el horario publicado; el operador no publica posiciones en vivo».

**S4.** Contrato del comando: `tram` lista las rutas y sus paradas; `tram --stop TEXTO` (subcadena, sin regex) se queda con las paradas que casan y muestra, para cada una, las **próximas salidas** según el horario; `--at HH:MM` fija la hora de referencia (por defecto, la del reloj), `--route CODIGO` filtra por ruta, y las comunes de §5.2. Una parada o ruta que no existe es vacío con su aviso, nunca un error inventado.

**S5.** Nada inventado: las horas son las del `stop_times.txt` del día de servicio (calendario incluido: `calendar` + `calendar_dates`); una parada sin servicio hoy lo dice. No se calculan retrasos ni posiciones.

**S6.** AGENTS.md §5.2: fuente nueva copiando `internal/source/edictos/`; comando copiando `notices`; esquemas existentes `schemas/stop.json` y `schemas/arrival.json` (completarlos solo con lo que el GTFS publica); goldens; fila del Feature Map. §9 no lista `tram`: no va en MCP.

**S7.** AGENTS.md §5.1: una fuente por paquete; solo `internal/httpx` hace HTTP; `cli` solo habla con `internal/app`; ningún test toca la red (la captura manda); la salida valida contra el esquema; stdout solo el resultado.

**S8.** La fila `SRC-MOV` de `docs/legal.md` la anota el coordinador con lo leído en origen (el feed lo publica el operador para que lo consuman aplicaciones; **su licencia propia no está publicada** y el conjunto está también en el NAP bajo la LDA del MITRAMS). **La firma no se toca**; la licencia ausente se anota como condición y se reporta.

**S9.** Informe de review en `odd/reviews/MOV-02.md` con `## Veredicto` y `## Hallazgos`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S2, S3 | Paquete `internal/source/tram`: descarga del ZIP por `httpx` (TTL largo), lectura de los CSV del GTFS y su test contra la captura | `internal/source/movilidad/` |
| T2 | S4, S5 | Caso de uso `App.Tram` con rutas, paradas, `--stop`, `--route`, `--at` y día de servicio | `internal/app/` |
| T3 | S6, S7 | Cuerpo de `tram`, render, esquemas y goldens | `internal/cli/`, `schemas/` |
| T4 | S6, S9 | Fila del Feature Map, verificación con el binario, review e informe | `docs/feature-map.md`, `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «vale vale. no, quiero que esté todo bien armado y completo. o todo o nada.»
- **L2** (estado al abrir, `dev` = 23a23da): `tram` es un stub; el GTFS del bus (MOV-01) está bloqueado porque el NAP exige registro, así que se empieza por el TRAM, que se descarga sin credenciales.
- **L3** (decisión de alcance): sin GTFS-Realtime publicado, «próximos» significa **según horario**, y el aviso lo dice; no se inventan posiciones ni retrasos.
- **L4** (estado al cerrar la implementación, T1-T4): paquete `internal/source/movilidad/` (descarga del ZIP por `httpx`, TTL de 24 h, CSV del GTFS leídos en memoria; forma inesperada → `source_changed`, exit 7), caso de uso `App.Tram` con `--route`/`--stop`/`--at` y día de servicio por `calendar`+`calendar_dates`, comando `tram` con render legible, `--json`/`--jsonl` y `--offline` como error de uso, esquemas `stop.json` y `arrival.json` completados solo con lo que el GTFS publica, cinco goldens, fila del Feature Map actualizada y los tests de fuente, app y cli verdes contra la captura. Pendiente para el coordinador: la fila `SRC-MOV` de `docs/legal.md` declara hoy el paquete `internal/source/movilidad/`; `scripts/check_legal.sh` exige que declare `internal/source/movilidad/` para dejar pasar el gate. El informe de review (`odd/reviews/MOV-02.md`, S9) llega con el review gate, no con esta implementación.
