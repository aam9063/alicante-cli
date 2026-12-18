# CITA-01 · El modelo de citas y las gestiones

Rama `al/ola2-cita-01`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-cita-01`, base `dev`.
Dueño de superficie: `internal/model/**`, `schemas/**`, `internal/source/cita/**`, `internal/app/**`, `internal/cli/**`, `testdata/cita/**`, `docs/feature-map.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| CITA-01 | `appointments services` y alias por palabras |»

**S2.** ARRANQUE §5.1, verbatim: «| `appointments services [--area]` | `cita servicios` | Gestiones con cita, oficina, si es solo por teléfono |» y «| `appointments slots SERVICE --date` | `cita horas` | Horas libres de un día |»

**S3.** ARRANQUE §4, verbatim: «| `AppointmentService` | `code` (`ÁREA-GESTIÓN`), `area`, `name`, `office`, `phone_only`, `days_ahead`, `needs_reason` |
| `AppointmentSlot` | `service_code`, `date`, `time`, `queue_id`, `office` |»

**S4.** ARRANQUE §3 P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`.»

**S5.** ARRANQUE §3 P-11, verbatim: «**Citas justas.** La vigilancia de huecos consulta como mucho cada 15 minutos por gestión, nunca reserva sola y se apaga cuando la persona reserva o pasa la fecha.»

**S6.** SPIKE-01 (`docs/spikes/SPIKE-01-cita.md`), hechos observados: `/servicio` devuelve **18 áreas** con `id` de una letra (A, B, D, F, …), `nombre` en tres idiomas, `direccion`, `codigoPostal` (con relleno), `email` que puede ser `null` **o `"."`**, y `telefono` que a veces va dentro de la dirección. `/cola?idServicio=X` devuelve las gestiones de esa área, cada una con `id` **local al servicio**, `nombre`, `descripcion` (con HTML dentro), `maxCitas` (15), `motivo`, `bono` y `colaRestringida`. **No existe ningún código `ÁREA-GESTIÓN`**: una gestión es el par `(idServicio, idCola)`. `/citas-disponibles?idServicio&idCola&fecha` devuelve un array de horas `"HH:MM:SS"`, y un día vacío es **200 con `[]`**, no un error. No hay endpoint de días: el horizonte es `maxCitas`. Capturas en `testdata/cita/`.

**S7.** AGENTS.md §5.1: una sola fuente por paquete · solo `internal/httpx` importa `net/http` · `cli`/`mcp`/`tui` solo hablan con `internal/app` · todo comando visible está en el índice · renderer legible, golden de texto y de JSON.

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S3, S4, S6 | **Corregir el contrato antes de escribir el parser**: `AppointmentService` pasa a llevar `area_id` e `queue_id` (el par real) en vez de `code`; `AppointmentSlot` referencia el par y no un `service_code`; los campos que la fuente puede no dar son punteros (`email`, `telefono`, `office`). Actualizar los esquemas y las muestras del modelo. Commit propio y separado del comando |
| T2 | S6 | `internal/source/cita`: cliente sobre `httpx` con lista de hosts permitidos (`citaprevia.alicante.es`), parser de áreas y de gestiones. `email: "."` y `null` son ausencia; el HTML de `descripcion` se limpia conservando el texto |
| T3 | S2, S6 | Comando `appointments services [--area]` (alias `cita servicios`): gestiones con su área, si atienden solo por teléfono (`colaRestringida`) y cuántos días de horizonte tienen (`maxCitas`) |
| T4 | S2, S6 | Comando `appointments slots SERVICE --date` (alias `cita horas`): horas libres de un día. `SERVICE` es `<área>-<cola>` (por ejemplo `R-A`), **una unión nuestra**, documentada como tal en la ayuda y en el feature map: la fuente no tiene ese código |
| T5 | S5, S6 | Cortesía como política: una petición a la vez, sin repetir la consulta de huecos de la misma gestión antes de 2 minutos, y un día vacío no es un error |
| T6 | S7 | Esquemas al día, goldens de texto y JSON, entrada en `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «dan fallo las 2»
- **L2** (requisito previo): la fila de `SRC-CITA` está firmada en `docs/legal.md`.
- **L3** (restricción dura): **solo consulta**. `crear-cita-previa` y `cancelar-cita-previa` no se llaman, ni en tests ni a mano. Reservar es CITA-03 y exige `--confirm` tras el «sí» de la persona.
- **L4** (contrato): la corrección del modelo va en su propio commit porque cambia la forma de un tipo público. Sin consumidores todavía, pero separada para que se lea sola.
- **L5** (dato del charter a corregir): el ARRANQUE dice `code (ÁREA-GESTIÓN)`; la fuente dice otra cosa. Se corrige aquí y se anota en el feature map, sin tocar `docs/ARRANQUE.md`.
