# Review report: CHORE-01

- **Reviewer:** el propio orquestador (cambio de una línea en `go.mod`; no hay lógica que revisar y el gate mecánico `scripts/check.sh` es la prueba)
- **Date:** 2026-12-10
- **Scope reviewed:** `dev..HEAD` en `al/chore-govuln-toolchain`: una línea de `go.mod`

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| major | `go.mod` (`toolchain`) | El toolchain fijado, `go1.26.11`, tiene **3 vulnerabilidades de stdlib** que `go1.26.12` corrige: `bash scripts/check.sh` abortaba en `govulncheck` con exit 3 y `make check` estaba **en rojo en local**. CI salía verde porque `setup-go` resuelve la última 1.26.x en vez de la del `toolchain`, así que el rojo local no se veía en el PR anterior. | **Corregido.** `toolchain go1.26.12`. Verificado: antes el gate se paraba en govulncheck; después, `check.sh` completo en verde. |
| nit | `go.mod` (`go 1.26.0`) | La directiva `go` sigue en `1.26.0` aunque el código se compila con 1.26.12: es correcto (la directiva `go` es el mínimo del módulo, no el toolchain), y se deja como está para no subir el mínimo que exige a quien consuma el módulo. | **Sin cambio**, y anotado aquí para que no se lea como olvido. |

## Veredicto

Aprobar → **cumplido**. Es un cambio de una línea que arregla un rojo real del gate local, verificado antes/después con el propio gate y separado del resto de tareas justo por tocar un fichero compartido. No cambia comportamiento observable del binario, no toca ninguna fuente ni ningún contrato, y CI lo comprueba en las dos plataformas.

### Not verified

- Que `govulncheck` siga limpio mañana: depende de la base de datos de vulnerabilidades, no de este cambio. El gate lo volverá a decir.
- La coherencia entre el toolchain fijado y el que resuelve `setup-go` en CI: no se ha tocado el workflow; con la línea nueva ambos apuntan a 1.26.12, pero el workflow sigue sin fijar la versión explícitamente (mejora posible en una tarea de CI, fuera de este cambio).
