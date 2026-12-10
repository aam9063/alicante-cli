# Fila legal por fuente (H-01)

El gate legal de `docs/ARRANQUE.md` §13 y de `AGENTS.md` §5.1: **ninguna fuente entra en código sin su fila firmada aquí**. Lo comprueba `scripts/check_legal.sh` en `make check`.

- Un agente puede preparar la tabla, leer el aviso legal, el `robots.txt` y las condiciones de reutilización, y proponer una decisión.
- **Firmar no lo hace un agente.** La firma es del responsable del proyecto, con fecha.
- Mientras una fuente no tenga fila firmada, su paquete no puede existir en `internal/source/`.

## Columnas

| Columna | Qué va |
|---|---|
| Fuente | ID del inventario (`SRC-CITA`, `EXT-BOP`, …), el mismo de `docs/ARRANQUE.md` §2 |
| Texto legal leído | URL del aviso legal o de las condiciones, y la fecha en que se leyó |
| `robots.txt` | Si permite la ruta que usamos, con la fecha de consulta |
| Reutilización | Qué permite la licencia o las condiciones; si no lo dice, se escribe «no especificado» |
| Datos personales | Qué datos de terceros aparecen y cómo se tratan (P-07) |
| Decisión | `go`, `go condicionado` o `no-go` |
| Condiciones | Límites que el código debe respetar (intervalo, atribución, no indexar…) |
| Firma | Quién firma y cuándo. Sin esto la fila no vale |

## Estado

Todavía no hay ninguna fuente en código, así que no hay ninguna fila que firmar. Este fichero existe para que el gate esté en verde con el inventario vacío y para que la primera fuente que llegue lo haga **añadiendo su fila firmada en el mismo PR**, no después.
