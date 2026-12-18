# WATCH-01 + WATCH-02 · motor de vigilancias, tipos y todos los sinks

Rama: `al/watch-01-02` · Ola 7 de ARRANQUE §15

Las dos tareas van juntas y en este orden: primero el motor y los sinks
(WATCH-01), después los tipos de la tabla con sus intervalos y P-07
(WATCH-02).

## Specs

**S1.** ARRANQUE §15, Ola 7, verbatim:

```
| WATCH-01 | Motor y sinks copiados de trafico-cli |
| WATCH-02 | Tipos de la tabla 5.3 (incluidos `ecopoint`, `water`, `taxes` y `service-online`), con intervalos mínimos y P-07 en el contenido del aviso |
```

**S2.** ARRANQUE §5.3, verbatim (los tipos y sus intervalos mínimos):

| Tipo | Ejemplo | Intervalo mínimo |
|---|---|---|
| `appointment` | Hueco para `S-H` antes del 20-12 por la mañana | 15 min |
| `job` | Cambio de estado de `2025/34` | 1 h |
| `jobs-new` | Nueva convocatoria del grupo A1 | 6 h |
| `notice` | Edicto con "A01-2026000023" | 30 min |
| `regs` | Norma nueva o modificada, o nueva consulta pública | 1 día |
| `bulletin` | Anuncio del Ayuntamiento en BOP que contenga "ordenanza" | 6 h |
| `council` | Orden del día del próximo pleno publicado | 6 h |
| `contracts` | Licitación nueva de tipo servicios > 50.000 € | 6 h |
| `ecopoint` | El ecopunto pasa mañana por mi barrio | 1 día |
| `water` | Corte de agua programado en una calle guardada | 6 h |
| `taxes` | Recordatorio: empieza o acaba el periodo voluntario de IBI, IVTM, IAE, vados o basura | 1 día (recordatorio local, sin red) |
| `service-online` | Sale la consulta en línea de grúa o de objetos perdidos | 7 días |
| `housing-promo` | Una promoción cambia de estado (por ejemplo, abre adjudicación a demandantes) o aparece una nueva | 1 día |
| `housing-call` | Abre una convocatoria de vivienda o de ayuda al alquiler en Alicante | 1 día |
| `sports-window` | Se abre (o quedan 48 h para que cierre) una preinscripción, un sorteo, una matrícula, una reserva de temporada o una inscripción del Deporte Escolar | 1 día |
| `sports-course` | Aparece publicado un curso que encaja con una edad e instalación dadas | 1 día |
| `sports-grant` | Abre, se requiere subsanación o se resuelve una subvención deportiva | 1 día |
| `track` | La pista cambia de horario, cierra por una competición u obra, o se publica un protocolo nuevo | 6 h |
| `sports-school` | Cambia el calendario o la clasificación de una categoría del Deporte Escolar | 6 h |
| `housing-renewal` | La inscripción en el censo caduca en 30 días (fecha de alta que introduce la persona; recordatorio local, sin red) | 1 día |

**S3.** ARRANQUE §5.3, verbatim: «Sinks: los mismos de trafico-cli (ntfy, Telegram, webhook, stdout). Un aviso nunca incluye datos personales: ni documento, ni teléfono, ni texto completo de un edicto con nombres de terceros (solo título recortado y enlace).»

**S4.** ARRANQUE §5.3, verbatim: «Las calles guardadas para `water` o `ecopoint` viven solo en la config local `0600` y nunca salen en un aviso más allá del nombre de la calle que la propia persona eligió (P-07).»

**S5.** ARRANQUE §8.2, verbatim: «`internal/watch` (vigilancias y sinks)» dentro de `internal/app`, y §8.3: `internal/` lleva `store/ watch/ output/ errs/ config/`.

**S6.** Decisión del dueño (2026-12-12), verbatim: «Sinks: archivo/JSONL, webhook HTTP genérico, notificación de escritorio por SO (notify-send, osascript, PowerShell/toast). Los que dependan de credenciales del dueño —correo SMTP, Telegram, ntfy u otros— se implementan también, con su sink propio, y FALLAN CERRADO con un mensaje claro cuando falta la credencial: nunca en silencio. Cada sink se prueba con un doble local (servidor httptest, binario de notificación falso en el PATH) y sin tocar la red en tests.» Y: «no hagas que un binario de test escuche en 0.0.0.0».

**S7.** AGENTS.md §5.1, verbatim: «Solo `internal/httpx` importa `net/http`. Solo `internal/source/*` importa `internal/httpx`» — y esa segunda frase se amplía en este mismo PR con la excepción de `internal/watch` aprobada por el dueño (D1); «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Ningún test de PR toca la red»; «stdout solo lleva el resultado; diagnóstico a stderr»; «Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON»; «La salida de cada comando valida contra su JSON Schema».

**S8.** AGENTS.md §5.2, verbatim: «Para una **vigilancia nueva**, copia el tipo `notice` de `internal/watch/`.»

**S9.** ARRANQUE §5.1, verbatim: «| `watch add|list|run|rm` | `vigilar` | ...» — la fila ya existe con alias `vigilar`; sus cuatro subcomandos son los que esta tarea implementa.

**S10.** ARRANQUE §6.3, la tabla de códigos: falta una credencial o una URL de sink es un error **de uso (2)** que dice cuál falta; una fuente caída es **5**; una forma inesperada, **7**; una vigilancia inexistente, **4**.

**S11.** El dueño pide los canales «todos los alcanzables» y se le pregunta qué credenciales o URLs usar: **no se supone ninguna**. Los nombres de las variables van en el README y en `docs/feature-map.md`, y una de ellas ausente es un fallo cerrado con su nombre escrito.

**S12.** Informe de review en `odd/reviews/WATCH-01.md` y `odd/reviews/WATCH-02.md` (uno por ID, como exige `scripts/require_review.sh`), cada uno con `## Veredicto` y `## Hallazgos`.

## Decisiones de diseño (fijadas; no se reabren sin parar y preguntar)

**D1 · Capas.** `internal/httpx` sigue siendo el **único** paquete que importa
`net/http` (regla `only-httpx-imports-net-http`, intacta). Para los sinks HTTP
se añade **una excepción fijada más** a `only-source-imports-httpx`, con el
mismo patrón que la de MCP-03: `internal/watch` —y solo él, además de
`internal/source/*` e `internal/mcp`— puede importar `internal/httpx`, porque
ARRANQUE §8.2 le da los sinks a `internal/watch`. La excepción se documenta en
`AGENTS.md` §5.1 y se pinza con `TestWatchHTTPXAllowanceIsPinned` (hermano de
`TestMCPHTTPXAllowanceIsPinned`), que falla si alguien la amplía a otro paquete
o si `internal/watch` deja de ser su único dueño. Decisión del dueño del
2026-12-12 (§5.3 de AGENTS.md); la sonda del worker demostró que sin ella
`internal/app` tampoco puede entregar por HTTP y `internal/archtest` queda en
rojo.

**D2 · Estado.** El estado de cada vigilancia va a `store.watch_state`, que ya
existe (`SetWatchState`/`WatchState`): **solo** el id de la última entrada vista
y su hash. Ni cuerpos ni datos personales (P-07, ya probado en
`internal/store/watch_test.go`). La huella se calcula sobre los campos que
definen un cambio (id + estado + fecha, según el tipo), con SHA-256.

**D3 · Fallo cerrado.** Un sink sin su credencial devuelve un error de uso
(código 2) con este formato exacto: `La vigilancia necesita la variable de
entorno ALICANTE_WATCH_SMTP_HOST para el sink «smtp», y no está definida. No se
envía nada.` Nunca se entrega el aviso por otro canal en su lugar, nunca se
ignora en silencio.

**D4 · P-07 en el contenido.** El `Event` que ve un sink se construye con
`watch.Notice(...)`, que arma `Title` recortado (máximo 120 caracteres, sin
saltos de línea) y `URL`, y **nunca** `Summary` con texto de la fuente. Los
tipos que traen cuerpos (edictos, bolsas) pasan solo por título y enlace. Un
test pinza que el JSON del aviso no contiene el texto completo del edicto ni
un documento con forma de DNI.

**D5 · Intervalos.** `watch.MinInterval(kind)` devuelve la tabla de S2 y
`watch add` rechaza un `--every` menor con un error de uso que dice el mínimo
del tipo. Un `--every` mayor se acepta.

**D6 · Dobles de test.** `webhook`, `telegram` y `ntfy` contra
`httptest.NewServer` (que ya escucha en `127.0.0.1`): se comprueba método, ruta,
cabeceras y cuerpo. `desktop` con un binario falso en el `PATH` (`notify-send`,
`osascript` o `powershell`, según el SO) que escribe sus argumentos en un
fichero temporal. `smtp` contra un servidor mínimo de `net.Listen` +
`textproto` en `127.0.0.1`. Ningún test abre una conexión fuera de loopback.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S2, S5, D1, D5 | Paquete `internal/watch`: tipos, intervalos mínimos, `Spec`, `Event`, `Notice` (P-07), huella y motor | `internal/watch/` |
| T2 | S3, S6, D3, D4 | Sinks: `file` (JSONL), `stdout`, `desktop` (los tres SO), `smtp`, `telegram`, `ntfy`, `webhook`; credenciales del entorno y fallo cerrado | `internal/watch/`, `internal/app/` |
| T3 | S2, S9, S10 | Caso de uso y `watch add|list|run|rm` con `--type`, `--subject`, `--every`, `--sink`, `--json` | `internal/app/`, `internal/cli/` |
| T4 | S7 | Esquemas, render legible, goldens de texto y JSON y fila del Feature Map (con las variables de cada sink) | `schemas/`, `internal/cli/`, `docs/feature-map.md` |
| T5 | S11, S12 | README de las variables, verificación con el binario, revisión e informe | `README.md`, `odd/reviews/` |

## Log

- **L1** (petición del humano, verbatim): «WATCH-01 + WATCH-02 (juntas, en ese orden) — con TODOS los canales alcanzables: · Motor y tipos de §5.3, con intervalos mínimos y P-07 en el contenido del aviso. · Sinks: archivo/JSONL, webhook HTTP genérico, notificación de escritorio por SO (notify-send, osascript, PowerShell/toast). Los que dependan de credenciales del dueño —correo SMTP, Telegram, ntfy u otros— se implementan también, con su sink propio, y FALLAN CERRADO con un mensaje claro cuando falta la credencial: nunca en silencio. Cada sink se prueba con un doble local (servidor httptest, binario de notificación falso en el PATH) y sin tocar la red en tests. · Dime qué credenciales o URLs quieres usar para los canales que las necesiten; no supongas ninguna.»
- **L2** (estado al abrir la tarea, `dev` = add3c66): `internal/watch/` no existe; `store.watch_state` sí, con `SetWatchState`/`WatchState` y su test de P-07; `internal/cli/commands.go` ya registra la fila `watch`/`vigilar` como stub.
- **L3** (alcance de los tipos): se implementan de verdad los tipos cuya fuente existe y se sirve hoy —`appointment`, `job`, `jobs-new`, `notice`, `regs`, `bulletin`, `council`, `contracts`, `taxes`—. Los tipos cuya fuente no existe todavía (`ecopoint`, `water`, `service-online`, `housing-*`, `sports-*`, `track`, `sports-school`) **se registran** con su intervalo y su forma de asunto, y `watch add` los acepta, pero `watch run` falla cerrado con un error de uso que nombra la tarea pendiente (`DIA-01`, `DIA-04`, `DIA-06`, `ola 6B`...) en vez de inventar una consulta. Es lo único honesto sin fuente.
- **L4** (decisión del dueño, 2026-12-12, verbatim): el worker se paró porque D1 no era implementable sin tocar una restricción de §5.1 (`internal/app` tampoco puede importar `internal/httpx`). Se le presentaron tres salidas y eligió: «Opción 1: excepción para internal/watch» — una excepción fijada y pinzada más en `internal/archtest`, documentada en AGENTS.md §5.1 y en el Feature Map. D1 quedó reescrita con esa decisión.
