# Review report: CORE-02

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de pulido aplicada por `gentle-ai-worker`
- **Date:** 2026-12-10
- **Scope reviewed:** `dev..HEAD` en `al/core-02-config`: `internal/config/` (9 ficheros, ~1800 líneas con tests) y la dependencia `go-toml/v2`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| minor | `internal/config/write.go` (`Save`) | Tras el `os.Rename` no se sincronizaba el **directorio**. El fichero temporal sí recibía `Sync()`, así que no había corrupción ni fichero a medias, pero un corte de luz podía perder el rename y reaparecer el fichero anterior: la durabilidad que prometía el doc comment no estaba completa. | **Corregido.** `syncDir(dir)` tras el rename; en Windows es no-op y el error se descarta a propósito (el rename ya ocurrió y un sistema de ficheros que no sincroniza directorios no debe romper la escritura). Test propio. |
| minor | `internal/config/write.go` y `write_test.go` | El doc comment afirmaba que no queda nunca un temporal, y el test decía cubrir un fallo a mitad de escritura, pero ambos fallos simulados ocurrían **antes** de crear el temporal. | **Corregido.** Comentarios y test dicen lo que de verdad cubren. Los caminos posteriores a la creación del temporal siguen sin cubrir porque no hay punto de inyección portable sin añadir una costura de producción; queda escrito, no disimulado. |
| minor | `internal/config/paths.go` y `load.go` | `MkdirAll(0700)` no corregía ni detectaba un directorio **preexistente** más ancho (0755), y la carga validaba el modo del fichero pero no el del directorio: los nombres de fichero quedaban enumerables. | **Corregido.** `checkPrivateDirPermissions` con el mismo estilo auditable que el error del fichero (incluye el `chmod` a ejecutar), en `EnsureDirs`, `Load` y `LoadProfiles`. Rechaza en vez de corregir, coherente con la filosofía del paquete. |
| minor | `internal/config/profiles.go` | Un perfil inválido hacía `continue` antes del chequeo de duplicados: un nombre duplicado de dos entradas inválidas no se reportaba como duplicado. | **Corregido.** El nombre se registra en `seen` también cuando el perfil es inválido. |
| nit | `internal/config/profiles.go` (`RemoveProfile`) | `profiles[:0]` reutilizaba el array subyacente; seguro hoy solo porque el slice siempre viene de `LoadProfiles`. | **Corregido.** Slice nuevo con el motivo documentado. |
| nit | `internal/config/paths.go` | El comentario afirmaba como hecho de plataforma que macOS usa `$HOME/.config`. | **Corregido.** Se enuncia como convención elegida, no como comportamiento del sistema. |
| nit | `internal/config/doc.go` | «Ningún otro paquete lee el entorno para rutas» solo se sostenía en prosa. | **Pendiente para QA-01**: el test de arquitectura que lo fuerza no existe todavía. |

## Veredicto

Approve. El revisor no encontró ningún blocker ni ningún major: `0600` desde la creación sin ventana legible (`CreateTemp` ya nace en 0600 en POSIX), rechazo de permisos antes de leer y parsear, atomicidad por rename en el mismo directorio, XDG con equivalentes y errores ruidosos, merge-over-defaults que distingue «clave ausente» de «clave vacía», y perfiles con aviso exportado y borrado que limpia el directorio. Los seis hallazgos de pulido están aplicados antes del merge, cada uno con su evidencia (uno de ellos con RED observable; los dos de permisos POSIX solo se pueden observar en la pata Linux/macOS de la CI, y así queda dicho).

Decisión de diseño ratificable: los perfiles viven en un fichero `profiles.toml` `0600` junto a la configuración, **no** en una tabla SQLite. El revisor lo considera la lectura correcta: P-07 y D-06 dicen «en config `0600`», §7.3 mete `profiles` en la sección de SQLite pero lo describe como fichero y su borrado es `alicante profile rm`. Coste asumido: dos mecanismos de almacenamiento, `doctor` y las copias cubren dos ficheros, y `store` no puede consultar perfiles (aislamiento que además favorece P-07).

### Not verified

- Windows real: las rutas `%AppData%`/`%LocalAppData%` y las comprobaciones POSIX de permisos solo se ejercitan en la pata Windows de la CI (las de permisos se saltan por diseño en ese sistema).
- macOS real: la convención XDG bajo `$HOME` no se ha observado en una máquina macOS.
- Corte de luz o crash del proceso: no hay test de crash; el `fsync` del directorio no se puede verificar aquí.
- Los caminos de fallo posteriores a la creación del temporal: sin punto de inyección portable, no cubiertos.
- Que ningún otro paquete lea el entorno para rutas: garantizado hoy por prosa; el test de arquitectura llega con QA-01.
