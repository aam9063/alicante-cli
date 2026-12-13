# OPS-03 · review

`doctor`: el diagnóstico de la instalación. Rama `al/ops-03-doctor`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario compilado y el servidor MCP consultado por stdio.

## Veredicto

**Aprobado tras corregir.** El comportamiento salió bien —no hace red, no miente
con lo que no observa, y las cuatro comprobaciones que promete están— con dos
reservas de proceso y pruebas, las dos cerradas: el informe y el test del caso
de uso. La tercera era cosmética y también está.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media (puerta de CI) | `odd/reviews/OPS-03.md` | Faltaba el informe (S8/T4); `require_review.sh` lo pide con el ID en el título. | **Corregido**: es este fichero. |
| JD-A-002 | media | `internal/app/doctor_test.go` (no existía) | El caso de uso no tenía test propio: la rama de error del render y los estados reales de `fileCheck`/`dirCheck`/`configCheck` no se ejercitaban, y la muestra sintética del golden omitía `cache`, `config-loaded` y `sources`. | **Corregido**: tres tests del caso de uso con las rutas locales apuntadas a un directorio temporal — instalación nueva (todo `missing`, y `clave`/`sources` `unchecked`), configuración leída (idioma y recuentos, sin valores) y configuración rota (un directorio donde va el fichero → `error`). |
| JD-A-003 | sugerencia | `internal/cli/doctor.go` | La marca del estado correcto era `ok` (dos caracteres) y el resto uno, así que el grupo «Correcto» quedaba desplazado. | **Corregido**: la marca es `+` y los cuatro grupos alinean; golden regenerado. |

## Sobre el campo `version` del `App`

El revisor lo juzgó correcto y pidió no cambiarlo: `app.New(version)` ya recibía
la versión (la usaba para el UserAgent) y guardarla evita duplicar el paso en
cada cuerpo del CLI, donde el patrón establecido es `newApp(b.version)`. La
herramienta MCP la obtiene gratis porque recibe el `App` ya construido.

## Verificación

- `bash scripts/check.sh`: **exit 0**.
- `bin/alicante doctor` → cuatro grupos en el orden en que se lee lo que
  importa, una línea por comprobación, stderr vacío. En esta máquina:
  `profiles` como «todavía no existe», `clave` y `sources` «sin comprobar (a
  propósito)», y el resto correcto, incluidos los 48 esquemas.
- `doctor --json` y `--jsonl` → sobre de §6.1, validado contra
  `schemas/doctor.json`; `doctor algo` y `--json --jsonl` → exit 2 con stdout
  vacío.
- MCP por stdio: **28** herramientas, `doctor` con `readOnlyHint: true`, sin
  argumentos, y un argumento desconocido devuelve error de la herramienta.
- El diagnóstico no hace red: el paquete no importa `httpx` ni `net/http`, y la
  respuesta es inmediata sin peticiones.

## Riesgo

`Risk: item 3` — el cambio añade un campo al `App` (`version`, que el
constructor ya recibía) y una herramienta al registro MCP, del que se cae
`doctor` de la lista de pendientes. El golden de `doctor` es nuevo; los demás no
cambian.

## Seguimiento

- `doctor --clean` (borrar sesiones de tramitar) llega con la Ola 2B, cuando
  existan sesiones que limpiar.
- `alicante --version` no existe como flag: la versión sale en el encabezado del
  índice y en `doctor`. Es una fila aparte si el dueño la quiere.
