# CORE-02 · Config TOML, XDG, escrituras atómicas y perfiles 0600

Rama `al/core-02-config`, worktree `C:/Users/alber/orca/alicante-cli-wt/core-02-config`, base `al/ops-01-esqueleto` (OPS-01).
Dueño de superficie: `internal/config/` (más la dependencia `github.com/pelletier/go-toml/v2` en `go.mod`/`go.sum`).

## Specs

**S1.** ARRANQUE §15, verbatim: «| CORE-02 | Config TOML, XDG, escrituras atómicas, perfiles `0600` | Tests de permisos |»

**S2.** ARRANQUE §7.1, verbatim: «XDG en Linux, equivalentes en macOS y Windows (igual que trafico-cli). Config TOML `0600`, escrituras atómicas.»

**S3.** ARRANQUE §3 P-07, verbatim: «**Datos personales fuera.** Lo que la persona da para una cita (DNI/NIE, teléfono, correo) no se guarda salvo que lo pida (`profile`, en config `0600`). Los edictos y boletines pueden contener nombres y documentos de terceros: se muestran al vuelo, no se indexan ni se guardan en la base local, y las vigilancias solo guardan el identificador y el hash de la entrada.»

**S4.** ARRANQUE §7.3, verbatim: «`profiles` opcional para citas: cifrado no; se avisa de que vive en un fichero `0600` y se puede borrar con `alicante profile rm`.»

**S5.** ARRANQUE §16 D-06, verbatim: «| D-06 | ¿Guardar perfiles para citas? | Sí, opcional, `0600`, borrable |»

**S6.** ARRANQUE §8.1, verbatim: «| CLI | `cobra` | |» — no aplica a este paquete; se anota para que la config no dependa de la CLI.

**S7.** AGENTS.md §5.1, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest`»

**S8.** ARRANQUE §3 P-06 (contexto de config, no de red), verbatim: «**Educado con el servidor.** User-Agent propio `alicante-cli/<versión> (+repo)`, sin fingir navegador.»

## Tasks

| ID | Specs | Ruta | Commit |
|---|---|---|---|
| T1 | S1, S2 | Resolución de rutas XDG con equivalentes en macOS y Windows (config, caché, datos), sin red y sin `os.Getenv` disperso | pendiente |
| T2 | S1, S2 | Lectura y escritura de la config TOML con escritura atómica (fichero temporal en el mismo directorio + `rename`) y permisos `0600` | pendiente |
| T3 | S3, S4, S5 | Perfiles opcionales de cita: alta, lectura, borrado, `0600`, con aviso de que no van cifrados | pendiente |
| T4 | S1 | Tests de permisos: el fichero creado no lo puede leer otro usuario; el borrado deja el directorio limpio; la escritura atómica no deja restos ni pierde el contenido anterior si falla a mitad | pendiente |

## Log

- **L1** (petición del humano, verbatim): «Quiero que lances todas las tareas que puedas en paralelo en worktrees diferentes para que no se pisen unos con otors y no hayan conflictos al hacer la pr, si es posible. Tengo que acabar este proyecto lo antes posible»
- **L2** (petición del humano, verbatim): «Vamos a empezar este proyecto. Dentro tienes los dos md para que los leas. Lo primero de todo crea la rama main y push al repo remoto y como default branch, sacas dev e igual al repo y a partir de ahi empiezas a trabajar»
- **L3** (decisión): Ola 1 autorizada por L1/L2 y por ARRANQUE §0 y §17. CORE-02 va en su propio worktree porque su superficie (`internal/config/`) no la toca ninguna otra unidad del lote.
- **L4** (restricción de esta unidad): no importar `internal/output`, `internal/errs`, `internal/httpx`, `internal/store` ni `internal/model`; esas unidades se escriben en paralelo. Devolver errores de Go corrientes (`fmt.Errorf` con `%w`) y dejar el mapeo al contrato para CORE-01/app.
- **L5** (restricción de plataforma): los tests de permisos tienen que pasar en Linux, macOS y Windows, que es la matriz de la CI. En Windows los permisos POSIX no existen: el test compara lo observable en cada sistema y no finge que Windows tiene `0600`.
