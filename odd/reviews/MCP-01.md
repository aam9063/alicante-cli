# Review MCP-01

Revisión del servidor MCP stdio sobre `main..HEAD` en `al/mcp-01`.

## Veredicto

**Apto.** El servidor arranca por stdio con el SDK oficial, registra **26
herramientas de lectura** (todas con `readOnlyHint: true`), los resguardos de §9
los impone el propio registro, y **§5.1 quedó intacto**: `internal/cli` no
importa `internal/mcp` porque el cruce se hace con un hook en la raíz de
composición, igual que la TUI. `archtest` vuelve a verde.

## La decisión de wiring, que fue mía

El escritor paró en el límite correcto: el cuerpo del comando `mcp` necesita el
servidor, y §5.1 prohíbe que `internal/cli` importe `internal/mcp`. Había dos
caminos y elegí el que **no debilita una restricción dura**:

- **A (aplicada)**: `cmd/alicante/main.go` instala `cli.RunMCP`, el mismo patrón
  que `cli.RunTUI`. Doce líneas en la raíz de composición, `archtest` intacto.
- **B (descartada)**: dejar que `cli` importe `mcp` y abrir el `archtest` para que
  las tres capas de presentación se importen entre sí. Habría ahorrado un fichero
  y habría dejado §5.1 y AGENTS.md mintiendo.

Si el servidor nulo (hook sin instalar) el comando responde error interno, no
revienta: hay test.

## Verificación ejecutada

- `go test ./internal/mcp/ ./internal/cli/ ./internal/archtest/ -count=1` → los
  tres `ok`; **`archtest` pasa**, que era el único rojo del corte anterior.
- `bash scripts/check.sh` con el código de salida **real** → verde.
- `bash scripts/scan_pii.sh` → `OK`.
- **Mi propia prueba del protocolo**, sin fiarme del informe: el binario con dos
  tramas por `stdin` (`initialize` y `tools/list`) y la sesión abierta →
  **26 herramientas, todas con `readOnlyHint: true`, y cero líneas que no sean
  JSON-RPC en `stdout`.** El escritor reporta 39.744 bytes de protocolo y 0
  bytes no-protocolo con el cliente del SDK; mi medición coincide en lo que
  importa.
- Lectura del código en los resguardos del registro y en el esquema de
  argumentos de las herramientas.

## Hallazgos

**Sin bloqueos.**

1. **`stdout` es el protocolo, y se puede medir.** *Hecho observado, mío.* Ni el
   índice, ni el banner, ni un solo `fmt.Print`: el comando entrega `stdout` al
   servidor y todo el diagnóstico va a `stderr` (los logs del SDK incluidos).
   Mi primera medición dio 0 bytes porque **cerraba `stdin` de inmediato** y el
   servidor termina la sesión antes de contestar: no es un defecto —un cliente
   MCP real mantiene la sesión—, pero conviene saberlo para no leer un falso
   negativo.
2. **Las herramientas que faltan están ausentes a propósito, y con test.**
   *Hecho observado.* `grants_list` (SUBV-01), `transit_arrivals`, `air` y
   `beaches` (Ola 6) no se registran porque su caso de uso no existe: una
   herramienta que contesta «no implementado» es peor que una que no está en la
   lista. `doctor` tampoco, porque aún no tiene caso de uso en `internal/app`.
   Un test fija el conjunto exacto y falla si aparece una de más.
3. **`appointments_book` y `appointments_cancel` no existen como herramienta.**
   *Hecho observado.* D-05: reservar y anular son de la persona. El registro
   rechaza esos nombres **bajo cualquier flag**, y hay test por cada resguardo:
   una herramienta mutante sin `--allow-tramitar` no se registra, un nombre
   duplicado tampoco.
4. **`--allow-tramitar` se registra y se rechaza, no se ignora.** *Decisión
   declarada.* La flag existe en §9 (D-16) y su contrato está en la ayuda; en
   esta tarea se acepta y se responde un error de uso que dice que llega con
   MCP-04. La alternativa —no registrarla— haría que un agente viera un flag
   desconocido y no aprendiera nada.
5. **Una dependencia nueva, y es la del stack.** *Hecho observado.*
   `github.com/modelcontextprotocol/go-sdk v1.9.1`, el SDK oficial que §4 nombra
   («MCP Go SDK oficial (stdio y HTTP)»). Se declara en el PR; no se implementó
   el protocolo a mano.

## Límites de esta tarea

- **No hay prueba con un cliente MCP de terceros** (Claude Desktop, etc.): se
  probó con el cliente del SDK, que es el mismo protocolo. Queda para la primera
  vez que alguien lo conecte.
- **Resources y prompts** son MCP-02; **HTTP con token** es MCP-03; **tramitar**
  es MCP-04. Este corte es solo stdio y solo lectura.
