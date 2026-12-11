# FARMA-01 · `pharmacies`: farmacias de guardia del COF

Rama `al/farma-01`, base `dev` (`c046722`, con el spike y sus capturas dentro).

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| FARMA-01 | `pharmacies` (ahora, por fecha, por zona), con su job nocturno; si SPIKE-12 da no-go, enlace oficial + teléfono |»

**S2.** ARRANQUE §5.1, verbatim: «| `pharmacies [--now\|--date D] [--zone Z] [--near CALLE]` | `farmacias` | Farmacias de guardia de Alicante (EXT-FARMA). Por defecto, las de ahora mismo |»

**S3.** ARRANQUE §4, fila `PharmacyDuty`, verbatim: «`date`, `from`, `to` (la guardia puede cruzar medianoche), `zone`, `name`, `address`, `phone`, `lat`, `lon` (si la fuente los da), `source`, `retrieved_at`».

**S4.** AGENTS.md §5.1, verbatim: «`pharmacies` nunca sirve una caché de otro día ni más vieja que el cambio de turno; sin dato fresco, sale con el teléfono del COF y `meta.stale: true`», impuesto por `internal/app/pharmacies_test.go` con reloj controlado.

**S5.** `docs/spikes/SPIKE-12-farmacias.md` (capturado, y las capturas en `testdata/farmacias/`): la fuente es `GET https://cofalicante.com/wp-json/wp-cofa/v2/pharmacies?d=AAAA-MM-DD&l=<value>[&pc=<CP>]`, con `locations` para el catálogo de 140 localidades (Alicante/Alacant = `13`); cada farmacia trae `code`, `name`, `location`, `address`, `pc`, `from`, `until`, `schedule`, `state` (`opened`/`closed`), `time_in_state`, `time_to_next_state`, `image`, `is_delegated`; **el turno empieza y acaba a las 09:30** y dura 24 h; `phone` y `alternative_phone` vienen **vacíos**.

**S6.** P-06, verbatim: «Una petición a la vez por host.» El host del colegio no declara `Crawl-delay`; la cortesía es del código.

**S7.** P-05 y P-08: `source` y `retrieved_at` en cada farmacia, y la frescura en `meta`.

**S8.** SPIKE-12, verbatim de sus hallazgos: «La fecha tiene que ser ISO. Un `dd/mm/yyyy` devuelve `[]` con 200, sin error: parece «no hay guardia»».

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S5, S6 | `internal/source/farmacias`: cliente del API con `d` en ISO, `l` (localidad) y `pc` opcional; parser estricto del sobre `data.pharmacies` (`source_changed` si falta o cambia de forma); catálogo de localidades cacheado; sin reintentos de 403/429 |
| T2 | S3, S4 | `App.Pharmacies`: `--now` (por defecto), `--date`, `--zone`; mapeo a `PharmacyDuty` con `date`, `from`/`to` (09:30 del día pedido a 09:30 del siguiente), `zone` = localidad o CP pedido, `name`/`address`/`phone` (null si el API no lo da), `lat`/`lon` null, `source` y `retrieved_at`. La caché **no cruza el cambio de turno**: pasadas las 09:30, se vuelve a pedir; sin dato fresco, se responde con el teléfono del colegio y `meta.stale: true` |
| T3 | S2 | Cuerpo real de la fila `pharmacies` (alias `farmacias`): texto legible (ahora abierta o cerrada, horario, dirección, teléfono cuando exista), `--json` y `--jsonl`, goldens y entrada del Feature Map |
| T4 | S1, S2 | `--near CALLE` no se puede cumplir todavía: el callejero es otra fuente. Se rechaza con error de uso que diga qué falta, en vez de ignorarlo |
| T5 | S5, S8 | Tests contra las cuatro capturas: 10 farmacias de Alicante, 6 de Torrevieja, las dos fechas distintas, la trampa de la fecha en formato español (respuesta vacía), el corte de las 09:30 y la degradación con `meta.stale` |

## Log

- **L6** (implementación, 2026-12-12): T1–T5 hechos contra las cuatro capturas. Decisiones de la implementación:
  - El roster de `d=D` lleva dos grupos (SPIKE-12): el turno que empieza D (open «today») y el que empezó D-1 y acabó a las 09:30 de D (open «yesterday»; el `time_in_state` de las capturas lo confirma: cerradas 04:19 a las 13:49). Cada `PharmacyDuty` guarda el día en que empezó **su propio turno**, no el día pedido para todas: con date=D para las cerradas, la salida diría que siguen de guardia, y sería falso y peligroso.
  - El corte de frescura de S4 usa el cambio de turno de las 09:30 Europe/Madrid (el de Alicante/Alacant, la localidad del ARRANQUE); Torrevieja publica 09:00 y queda como trampa conocida. La TTL del roster se calcula en cada lectura como min(6 h, tiempo transcurrido desde el cambio de turno): una entrada obtenida antes del cambio nunca pasa el filtro, sea cual sea su edad; el test de `internal/source/farmacias/client_test.go` lo fija con reloj y caché controlados.
  - `--zone` con cinco dígitos va a `pc` sin `l` (SPIKE-12 L4: camino sin captura, marcado en el Feature Map); con un nombre, se resuelve contra el catálogo cacheado (24 h); vacía, la de por defecto del ARRANQUE (Alicante/Alacant = 13).
  - La degradación de S4 (sin datos frescos, o fallo de red del origen) responde vacía, con `meta.stale: true` y el teléfono del COF en `meta.notice`, exit 0; `source_changed` sigue fallando con exit 7 porque el sobre cambió de forma.
  - El teléfono del COF (965 123 123) se capturó el 2026-12-11 de `https://cofalicante.com/` (una petición educada; `tel:+34965123123` en el pie). La captura archivada en `internal/source/farmacias/testdata/` va recortada y con los dígitos enmascarados (`[[TELEFONO_OCULTO]]`, `[[CORREO_OCULTO]]`) porque `scripts/scan_pii.sh` prohíbe teléfonos reales en testdata; la página sin máscara queda fuera del repositorio.
- **L7** (bloqueo heredado del gate legal): `scripts/check_legal.sh` compara la celda «Paquete» de la fila EXT-FARMA con el nombre del directorio. La fila firmada dice «farma/ (por decidir)» y el paquete de esta tarea es `internal/source/farmacias/`, así que el gate cae en rojo mientras el responsable no actualice esa celda (no está entre las superficies de edición de esta tarea, y las filas legales las firma el propietario). Nada del código depende de ello.
- **L1** (petición del humano, verbatim): «ok. lo del cof que?» y, antes, la instrucción vigente: «Sigue la hoja de ruta y no pares, no me hagas preguntas. task, pr y merge y a seguir».
- **L2** (por qué ahora): SPIKE-12 había bloqueado FARMA-01; el spike encontró un API público y sus capturas están en `dev` (PR #42), así que la tarea se escribe contra una fuente JSON, no contra un PDF.
- **L3** (teléfono del colegio): el API no da teléfonos. El número del COF que la degradación muestra tiene que salir de una página del propio colegio, capturada y anotada con su URL; no se escribe de memoria.
- **L4** (zonas): las pedanías del ARRANQUE no son localidades del API; `--zone` acepta el nombre de una de las 140 y también un código postal, que es como se resuelven. Confirmar las pedanías con captura queda para la implementación.
- **L5** (job nocturno): el «job nocturno» de S1 es una vigilancia (Ola de vigilancias); aquí se entrega el comando con su regla de frescura, y la vigilancia se apoya en él cuando llegue.
