# CITA-03 · `cita reservar`, `cita ver` y `cita anular`: la escritura, siempre confirmada

Rama `al/ola2-cita-03`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-cita-03`, base `dev`.
Dueño de superficie: `internal/model/appointments.go`, `schemas/appointment.json`, `internal/app/appointments*.go`, `internal/cli/appointments*.go`, `internal/cli/testdata/golden/appointments-*`, `internal/source/cita/**`, `testdata/cita/**`, `docs/feature-map.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| CITA-03 | `book` y `cancel` con simulación por defecto y `--confirm`; `show` |»

**S2.** ARRANQUE §5.1, verbatim: «| `appointments book SERVICE --date --time --profile NAME \| --from-file F [--confirm]` | `cita reservar` | Reserva. Sin `--confirm` es simulación y devuelve lo que enviaría (sin datos personales en claro) |
| `appointments show --code --document` | `cita ver` | Consulta una cita |
| `appointments cancel --code --document [--confirm]` | `cita anular` | Anula. Sin `--confirm`, simula |»

**S3.** ARRANQUE §3 P-11, verbatim: «**Citas justas.** La vigilancia de huecos consulta como mucho cada 15 minutos por gestión, nunca reserva sola y se apaga cuando la persona reserva o pasa la fecha.»

**S4.** ARRANQUE §3 P-07, verbatim: «**Datos personales fuera.** Lo que la persona da para una cita (DNI/NIE, teléfono, correo) no se guarda salvo que lo pida (`profile`, en config `0600`). Los edictos y boletines pueden contener nombres y documentos de terceros: se muestran al vuelo, no se indexan ni se guardan en la base local, y las vigilancias solo guardan el identificador y el hash de la entrada.»

**S5.** ARRANQUE §3 P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`.»

**S6.** ARRANQUE §6.3, verbatim: «| 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |»

**S7.** ARRANQUE §4, verbatim: «| `Appointment` | `code`, `service_code`, `date`, `time`, `office`, `status` (el documento nunca se devuelve completo: se enmascara `***1234*`) |» — **con la corrección ya fijada en CITA-01 L4/L5 del feature map**: la fuente no tiene código compuesto; la cita se identifica con el par (`area_id`, `queue_id`) y un `code` propio de la cita.

**S8.** SPIKE-01 §3 (evidencia) y `testdata/cita/chunk-QQCODXCQ.js` (captura íntegra del build del 24-11-2026), que documenta las tres formas **sin haber enviado ninguna escritura**:
- `POST /crear-cita-previa` con `{idServicio, idCola, fecha, hora, documento, tipoDocumento, nombre, apellido1, apellido2, telefono, correo, motivo, impuestos, procedencia?}`
- `GET /consultar-cita-previa?codigoCita=&tipoDocumento=&documentoIdentidad=`
- `POST /cancelar-cita-previa` con `{codigoCita, tipoDocumento, documentoIdentidad}`
Las **respuestas** de las tres no están observadas (exigirían escribir): se parsean de forma defensiva y lo que no venga queda `null`, nunca inventado (S5). El tipo de documento es el id de `/tipos-documento` (`1` NIF, `2` NIE, `3` PASAPORTE, `4` CIF).

**S9.** AGENTS.md §2, verbatim: «**Nunca** lances una petición real que escriba: nada de `crear-cita-previa` ni `cancelar-cita-previa` contra el servidor del Ayuntamiento». Los tests usan servidores falsos en loopback y **ningún** test toca la red (AGENTS.md §5.1).

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S7, S5 | **Corregir `Appointment` al par real**: `area_id` + `queue_id` + `code` (el código de la cita), `date`, `time`, `office`, `status`, `document_masked`. Retirar `service_code` (la deuda deliberada de CITA-01) y actualizar `schemas/appointment.json`, la muestra y el test de contrato que la fijaba. Commit propio: cambia la forma de un tipo público |
| T2 | S8, S5 | `internal/source/cita`: las tres operaciones de escritura y la de consulta. El cliente **solo** envía con `Confirm` explícito; sin él devuelve el cuerpo que habría enviado (simulación) sin tocar la red. Lista de hosts permitidos igual que las lecturas (el tramitador y cualquier otro host fuera de `citaprevia.alicante.es` se rechazan antes de abrir socket) |
| T3 | S2, S6, S9 | Comando `cita reservar SERVICE --date --time --profile NAME\|--from-file F [--confirm]`. Sin `--confirm`: simulación, exit 0, con el cuerpo que enviaría **sin datos personales en claro** (documento enmascarado). Con `--confirm`: un único POST y el resultado. El perfil sale de `internal/config` (fichero `0600`); un perfil inexistente es error de uso que nombra los disponibles |
| T4 | S2, S5 | Comando `cita ver --code --document`: consulta y devuelve la cita con el documento enmascarado. Y `cita anular --code --document [--confirm]`: sin `--confirm` simula (exit 0, cuerpo enmascarado), con `--confirm` un único POST |
| T5 | S3, S9 | Salvaguardas como tests: sin `--confirm` no se envía **nada** (servidor falso que falla si recibe una escritura); una gestión `phone_only` responde `phone_only` (exit 2) y no se reserva nunca; el documento nunca sale en claro en ninguna salida ni en stderr; `--json`/`--jsonl` juntas y `--offline` son error de uso |
| T6 | S5, AGENTS §5.1 | Esquema y goldens (texto, JSON, JSONL) de las tres maneras, ayuda de la fila al día y `docs/feature-map.md` actualizado en el mismo PR con las trampas de las respuestas no observadas |

## Log

- **L1** (petición del humano, verbatim): «continua. No pares hasta terminar. PR automatica a dev, si el ci falla te corriges y vuelves a lanzar y mergeas a dev y a la siguiente task»
- **L2** (restricción dura, no negociable): **ninguna escritura real en este PR**. Ni el implementador, ni los tests, ni la verificación envían `crear-cita-previa`, `consultar-cita-previa` ni `cancelar-cita-previa` contra `citaprevia.alicante.es`. Las formas del cuerpo salen del chunk JS capturado (S8); las respuestas se parsean a la defensiva y se documenta que no están observadas.
- **L3** (decisión de diseño): la simulación **no** es un `--dry-run` opcional, es el comportamiento por defecto de §5.1: sin `--confirm`, exit 0 y el cuerpo que enviaría, con el documento enmascarado. Con `--confirm`, un único envío: nada de reintentos (§3 P-06 y P-11: nunca dos reservas).
