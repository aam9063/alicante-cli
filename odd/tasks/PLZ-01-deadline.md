# PLZ-01 · `deadline`: cómputo de plazos con el calendario de Alicante

Rama `al/plz-01-deadline`, base `dev` (`fd844c0`).
Dueño de superficie: `internal/deadline/**`, `internal/app/deadline.go`, `internal/app/deadline_test.go`, `internal/cli/deadline.go`, `internal/cli/deadline_test.go`, `internal/cli/commands.go`, `internal/cli/testdata/golden/deadline-*`, `internal/app/notices.go` (solo el cableado del `App`), `docs/feature-map.md`, `odd/tasks/PLZ-01-deadline.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 3), verbatim: «| PLZ-01 | `deadline` reutilizando el motor de tramites-cli con el calendario de Alicante (D-08) |»

**S2.** ARRANQUE §5.1, verbatim: «| `deadline --from DATE --days N [--business\|--natural] \| --months N` | `plazo` | Cómputo de plazos con el calendario de Alicante (reutiliza el motor de tramites-cli, D-08) |»

**S3.** Decisión del responsable en la sesión (2026-12-11), verbatim de la opción elegida: «Implémentalo aquí con la Ley 39/2015 citada — Motor propio en `internal/deadline` (puro, sin red ni reloj global), cada regla con su artículo citado y sus tests; el calendario de Alicante ya está en SEDE-02.»

**S4.** AGENTS.md §5.1, verbatim: «`internal/deadline` y `internal/model` no importan red, reloj global ni `os`» — el paquete recibe el calendario y el instante de arranque como datos.

**S5.** Reglas del cómputo, de la Ley 39/2015 (LPAC), que este paquete implementa y cita en cada caso:
- **Art. 30.1**: «Siempre que por Ley o en el Derecho de la Unión Europea no se exprese otro cómputo, cuando los plazos se señalen por días, se entiende que estos son hábiles, excluyéndose del cómputo los sábados, los domingos y los declarados festivos.»
- **Art. 30.2**: «Si los plazos se señalan en días naturales, se hará constar esta circunstancia en las correspondientes notificaciones» → el modo naturales es explícito (`--natural`), nunca el defecto.
- **Art. 30.3**: los plazos en meses o años «se computarán a partir del día siguiente al de la notificación o publicación, o desde el día siguiente a aquel en que se produzcan sus efectos», y «si el día de vencimiento del mes de que se trate fuera inhábil, se entenderá que el plazo expira el primer día hábil siguiente»; cuando el mes de vencimiento no tiene día equivalente, expira el último día de ese mes.
- **Art. 30.4**: «Cuando el último día del plazo sea inhábil, se entenderá prorrogado al primer día hábil siguiente.»

**S6.** El calendario de días inhábiles es el de Alicante, que ya sirve `internal/source/sede` (SEDE-02): el paquete recibe el conjunto de festivos y el rango de años publicados, y una fecha fuera de ese rango **no se computa**: es el error honesto de rango (`holidays` ya lo hace).

**S7.** Lo que el paquete **no** hace, y hay que decirlo en la salida cuando aplique: **no** asume agosto inhábil (esa declaración es de cada Administración para cada procedimiento, art. 43.4 LPAC, y ninguna fuente capturada la hace para Alicante). Si el texto de la salida menciona agosto, es para decir que se cuenta como hábil.

**S8.** P-04: `--from` sin fecha, un plazo que no se puede computar o un calendario sin el año pedido son errores tipados que dicen qué falta, nunca una fecha inventada.

## Tasks

| ID | Specs | Qué |
|---|---|---|
| T1 | S4, S5 | `internal/deadline`: paquete puro (sin red, reloj global ni `os`) con `Calendar` (festivos por año y rango publicado) y `Compute(query) (Result, error)`: días hábiles, días naturales y meses/años, con la regla del art. 30 citada en cada paso |
| T2 | S5 | Pasos del cómputo: `starts_at` (día siguiente al de la notificación), cada exclusión (fin de semana, festivo), la prórroga del último día inhábil y, en meses, la regla del día equivalente inexistente. El `Result` los lleva en una lista corta y legible |
| T3 | S6 | Rango: un `--from` o un vencimiento fuera de los años publicados es error tipado con el rango del calendario, como `holidays` |
| T4 | S2, S3 | `App.Deadline`: pide el calendario a la sede y llama al paquete puro; la CLI expone `alicante plazo --from AAAA-MM-DD --days N [--business\|--natural] [--months N]` con texto legible, `--json` y `--jsonl`, goldens y entrada en el Feature Map |
| T5 | S5, S8 | Tests: cada regla con su caso (fin de semana, festivo, prórroga, mes sin día equivalente, 31 de un mes a otro, rango fuera), más un test que fije los artículos citados en los mensajes |

## Log

- **L1** (petición del humano, verbatim): «como vas?» y la decisión tomada después en la sesión: implementar aquí con la Ley 39/2015 citada (S3).
- **L2** (por qué no se reutiliza `tramites-cli`): su `docs/plazos.md` no está en este repositorio y D-08 no puede cumplirse sin él; el responsable eligió el motor propio con las reglas citadas.
- **L3** (agosto): no se asume inhábil; se dice en la salida y se documenta (S7). Cambiarlo es una decisión del responsable, no del código.
- **L4** (calendario): los festivos vienen de `internal/source/sede` (SEDE-02, ya en `dev`), así que esta tarea no toca ninguna fuente ni fila legal.
- **L5** (implementación, Ola 3): motor propio en `internal/deadline` (`Calendar` con años y festivos como datos, `Compute` con los pasos citados), rango honesto con los años publicados, `App.Deadline` sobre la fuente de la sede y `alicante plazo` con texto, `--json` y `--jsonl` (goldens `deadline.*`) y Feature Map actualizado. `--years` entra junto a `--days` y `--months` porque el art. 30.3 cubre meses y años; la vista JSON es la propia de la fila (`DeadlineView` en `internal/app`), sin cambio en `internal/model` ni en `schemas/`.
