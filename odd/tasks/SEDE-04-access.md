# SEDE-04 · `access`: el enlace a la carpeta ciudadana

Rama `al/ola2-sede-04`, worktree `C:/Users/alber/orca/alicante-cli-wt/ola2-sede-04`, base `dev`.
Dueño de superficie: `internal/source/sede/**`, `internal/app/access*.go`, `internal/cli/access*.go`, `internal/cli/testdata/golden/access-*`, `internal/model/**` (solo si hace falta una entidad nueva), `docs/feature-map.md`.

## Specs

**S1.** ARRANQUE §15 (Ola 2), verbatim: «| SEDE-04 | `access` y estado de Cl@ve en `doctor` |» — esta tarea hace **solo** `access`; el estado de Cl@ve en `doctor` es de otra tarea (Doctor no tiene ola fijada todavía) y **no** se toca aquí.

**S2.** ARRANQUE §5.1, verbatim: «| `access SECTION` | `acceder` | Enlace de la carpeta ciudadana (padrón, tributos, multas, expedientes, notificaciones) |»

**S3.** ARRANQUE §3 P-10 (contexto), verbatim: «**La identificación es de la persona.** …», y §6.4, que define el objeto `handoff` (`required`, `level`, `methods`, `url`, `alternatives`, `instructions`, `clave_status`, `checked_at`).

**S4.** ARRANQUE §3 P-04, verbatim: «**Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`.»

**S5.** SPIKE-02 §6, verbatim (evidencia): «**URL de entrada:** `https://sedeelectronica.alicante.es/carpeta-ciudadana` → **301** → `https://sedeelectronica.alicante.es/carpeta-ciudadana/` (200). La landing es informativa («¿Qué es la Carpeta Ciudadana?»: tributos, …). Al llegar establece la cookie de sesión `CARPETA_SID`. **No se siguió `identifica-clave.php` y no se intentó identificarse**». Captura: `testdata/sede/carpeta-ciudadana.html`.

**S6.** Dato observado en la captura de S5, que **corrige la lista de S2**: la landing enumera **cuatro** contenidos y solo hay **una** URL de entrada. Los cuatro, verbatim de la página: «Tributos municipales», «Datos de empadronamiento», «Multas de tráfico», «Expedientes municipales y registro municipal de entrada y salida». **No hay ningún apartado de «notificaciones»**, y no existe una URL por sección. La página enlaza además `https://tributos.alicante.es` (sitio propio de tributos).

**S7.** AGENTS.md §3 (mantenimiento del Feature Map) y §5.1 (renderer legible, golden de texto y JSON; `cli` solo habla con `internal/app`; todo comando visible en el índice).

**S8.** AGENTS.md §5.2, verbatim: «Para un **comando nuevo**, copia el patrón de `notices`: caso de uso en `internal/app/`, comando en `internal/cli/`, render en texto, esquema en `schemas/`, golden, entrada en el Feature Map, herramienta MCP si es de lectura.»

## Tasks

| ID | Specs | Ruta |
|---|---|---|
| T1 | S5, S6, S4 | `internal/source/sede`: cliente y parser de `/carpeta-ciudadana/`. Devuelve la **URL de entrada** (el enlace de acceso que la página ofrece para identificarse) y la **lista de contenidos** que la página enumera, con su texto literal. Una página que no traiga la lista esperada para con `source_changed` (exit 7): nunca se devuelve una lista vacía que se leería como «la carpeta está vacía» |
| T2 | S2, S6, S4 | Caso de uso `App.Access(ctx, q)` en `internal/app/access.go`. `SECTION` se **valida contra los cuatro contenidos observados** (normalizando mayúsculas y tildes: `padron` = `padrón`); un valor que la fuente no nombra es error de uso (exit 2) que **lista los válidos**, y `notificaciones` lo es porque la página no lo publica (se dice tal cual, no se inventa una URL). La respuesta es el `handoff` de §6.4 con `level: high`, `methods: [clave, certificate]`, `clave_status: unknown` y `checked_at: null` (este programa no consulta Cl@ve), más la sección pedida y el contenido literal de la página |
| T3 | S2, S7, S8 | Comando `access SECTION` (alias por palabras `acceder`), despachado en la fila `access` del índice, con render legible, `--json` y `--jsonl`; `--offline` es error de uso (la misma regla que el resto de la fila: sin caché persistente no hay nada que servir) y `--json --jsonl` juntas también |
| T4 | S4, S7 | Esquema (`schemas/handoff.json` ya existe: se reutiliza), goldens de texto y JSON, ayuda de la fila, y `docs/feature-map.md` actualizado en el mismo PR **con la desviación de S6 documentada** (cuatro secciones observadas, no cinco; una sola URL de entrada) |

## Log

- **L1** (petición del humano, verbatim): «continua. No pares hasta terminar. PR automatica a dev, si el ci falla te corriges y vuelves a lanzar y mergeas a dev y a la siguiente task»
- **L2** (precedente del proyecto, aplicado aquí): cuando el charter y lo observado no coinciden, **manda lo observado y se documenta en el feature map** — así se hizo con `texpcod=ES03` (SPIKE-02), con el par `(area_id, queue_id)` de `AppointmentService` (CITA-01 L5) y con `Appointment` (CITA-03). Por eso `access` sirve las cuatro secciones que la página publica y no inventa una URL por sección.
- **L3** (restricción dura): **no se sigue la identificación**. El parser lee la landing pública y su enlace de acceso; no abre `identifica-clave.php`, no envía credenciales y no guarda `CARPETA_SID`. Test que lo prueba con un servidor falso que falla si se pide esa ruta.
- **L4** (fuera de alcance): el «estado de Cl@ve en `doctor`» de S1 necesita su propia tarea y su propio esquema de salida; aquí no se implementa ni se anuncia.
