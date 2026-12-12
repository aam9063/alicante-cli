# CITA-02 · `cita dias` y `cita proxima`: días con hueco y primer hueco

Rama `al/ola2-cita-02`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-cita-02`, base `dev`.
Dueño de superficie: `internal/app/appointments*.go`, `internal/cli/appointments*.go`, `internal/cli/testdata/golden/appointments-*`, `docs/feature-map.md`, `docs/ARRANQUE.md` (solo lo que el feature map corrige no).

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| CITA-02 | `days`, `slots`, `next` con filtros de mañana/tarde y `--before` |»

**S2.** ARRANQUE §5.1, verbatim: «| `appointments days SERVICE [--from]` | `cita dias` | Días con hueco |» y «| `appointments next SERVICE [--before] [--morning\|--afternoon]` | `cita proxima` | Primer hueco que encaja |»

**S3.** SPIKE-01 §3, hecho observado: «No hay endpoint de días (se pregunta día a día, horizonte `maxCitas`, 15 observado)» y «un día sin huecos es **200 con `[]`**, no un error (T5)». El horizonte de una gestión es su `maxCitas` (campo `days_ahead` del modelo, puntero).

**S4.** ARRANQUE §3 P-06, verbatim: «**Una petición a la vez.** Sin bucles, sin reintentos agresivos…» — el recorrido de días es una petición por día, serializada (el slot por host de `internal/httpx` la impone), nunca en paralelo.

**S5.** CITA-01 T5 (heredado): cortesía de 2 minutos por gestión y día, reloj inyectado, `meta.notice` cuando se sirve la respuesta guardada; un día vacío es éxito con cero resultados.

**S6.** ARRANQUE §6.2/§6.3: salida en texto legible por defecto, `--json` sobre §6.1, `--jsonl` una línea por entidad; `--json --jsonl` juntas son error de uso (exit 2). `--offline` es error de uso (sin caché persistente, igual que `services` y `slots`).

**S7.** AGENTS.md §5.1: renderer legible, golden de texto y de JSON; `cli` solo habla con `internal/app`; el Feature Map se actualiza en el mismo PR.

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S2, S3 | `AppointmentDays(ctx, q DaysQuery)`: días con hueco de una gestión. `--from` (por defecto mañana con el reloj inyectado) acota el inicio; el fin es el horizonte `days_ahead` de la gestión (leído del listado, sin petición extra). Una petición por día dentro del horizonte, en orden, cada una con su cortesía de 2 min reutilizando la misma capa que `slots` (la consulta de un día queda memoizada y el recorrido de `next` la reutiliza). Devuelve solo los días con alguna hora: `[]` con `meta.notice` «ningún día con hueco en el horizonte» cuando no hay ninguno, nunca un error |
| T2 | S2, S3 | `AppointmentNext(ctx, q NextQuery)`: primer hueco que encaja. Recorre los días del horizonte en orden (misma capa que T1, reutiliza la memo de cortesía), se para en el primer día con horas y devuelve la primera hora que pasa los filtros: `--morning` horas antes de las 14:00, `--afternoon` desde las 14:00, `--before FECHA` no busca más allá de esa fecha. Sin hueco que encaje: éxito vacío con `meta.notice` del motivo (límite `--before`, sin mañanas/tardes en el horizonte) |
| T3 | S2, S6 | Comando `appointments days SERVICE [--from]` (alias `cita dias`) y `appointments next SERVICE [--before] [--morning|--afternoon]` (alias `cita proxima`), despachados dentro del comando de fila (P-14). `--morning` y `--afternoon` excluyentes; la gestión se valida contra el listado antes de preguntar (igual que `slots`, exit 4 con áreas válidas); `SERVICE` es el mismo token ÁREA-COLA |
| T4 | S6, S7 | Goldens de texto, JSON y JSONL para los dos subcomandos, esquemas al día (`appointment_day`, `appointment_slot`), entrada del Feature Map actualizada en el mismo PR, ayuda de la fila al día |

## Log

- **L1** (petición del humano, verbatim): «continua. No pares hasta terminar. PR automatica a dev, si el ci falla te corriges y vuelves a lanzar y mergeas a dev y a la siguiente task»
- **L2** (decisión de diseño propia, de la evidencia de SPIKE-01): no hay endpoint de días, así que el recorrido pregunta día a día dentro del horizonte `maxCitas` (15 observado). Elegimos listar los días con hueco (no "los primeros N") porque es lo que dice la columna de §5.1; `next` se para en el primer hueco y no recorre más días.
