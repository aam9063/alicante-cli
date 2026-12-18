# Review TUI-02

Revisión del detalle de norma y de convocatoria en la TUI sobre `aa5fc1c..HEAD`
en `al/tui-02`.

## Veredicto

**Apto.** Las dos pantallas nuevas funcionan con el diseño de TUI-01 intacto: los
datos cruzan por el loader inyectado, la navegación es la misma pila, y **todos
los goldens anteriores quedaron byte a byte iguales** (solo se añaden dos). El
texto de la norma es el del índice y las dos frases honestas están donde deben.
Una nota: el cableado real (`cmd/alicante/screens.go`) no tiene test permanente,
porque el escritor no podía tocar esa superficie de test; queda como seguimiento.

## Verificación ejecutada

- `go test ./internal/tui/ ./internal/cli/ ./internal/archtest/ -count=1` → los
  tres `ok`; `archtest` verde (`internal/tui` sigue sin importar `internal/app`).
- `bash scripts/check.sh` con el código de salida **real** → verde.
- `git status internal/tui/testdata/golden/` → solo los **dos ficheros nuevos**;
  `smoke-group-*`, `smoke-node-cita-*`, `smoke-80x24*` y `smoke-120x40*` sin tocar.
- Goldens nuevos leídos enteros: la norma con su referencia de BOP y sus
  artículos navegables; la convocatoria con su estado y el historial con fecha
  por entrada y la cabecera «observado por este programa».
- Lectura del código con hipótesis hostiles en el camino de anclas (`step`,
  `jumpAnchor`, `anchorRow`) y en el paso de errores de las dos pantallas.

## Hallazgos

**Sin bloqueos.**

1. **El camino de anclas no cambia nada fuera de la pantalla de norma.** *Hecho
   observado.* `step()` recorre artículos solo cuando el nodo trae anclas; en el
   resto del árbol cae en el `move()` de TUI-01, con lo que el cursor de los
   grupos y de las pantallas de ítems se comporta igual que antes. Los goldens
   anteriores intactos son la prueba.
2. **El texto de la norma es el indexado, y cuando no hay norma se dice.**
   *Hecho observado.* La nota de la pantalla vacía no es un texto propio del
   escritor: pasa tal cual el mensaje del caso de uso, que nombra la norma y
   manda a sincronizar. Nada de artículos inventados ni de una norma vacía.
   Corrigió además una frase inexacta que venía de TUI-01 («el índice local está
   vacío»), que confundía índice vacío con listado vacío: ahora cada caso tiene
   su frase.
3. **El historial repite la frase del CLI.** *Hecho observado.* «Historial de
   estados observado por este programa · el más antiguo primero» y, si no hay
   observaciones anteriores, la misma frase que `jobs show`: es la misma verdad
   en la terminal y en el CLI, en vez de dos redacciones distintas.
4. **Mi spec tenía un error y el escritor lo corrigió.** *Hecho observado.* Yo
   escribí `alicante normativa sincronizar`; el comando real es
   `alicante normativa sync`. Usó el real en la pantalla y en el Feature Map. Es
   la decisión correcta: una sugerencia que no existe es peor que ninguna.
5. **Seguimiento: el cableado real no tiene test permanente.** *Hecho observado y
   declarado.* `cmd/alicante/screens.go` (`regulationDetail`, `jobDetail`) solo se
   ejercitó con un test de scratch que se borró, porque esa superficie no estaba
   en las del escritor. Los tests de la TUI usan un loader de fixture, que es lo
   correcto para el render, pero deja el pegamento de la raíz de composición sin
   pinza. **Seguimiento**: un test en `cmd/alicante` que siembre el índice en un
   XDG de scratch y llame a los dos loaders. No lo hice ahora para no abrir
   superficie en una tarea de TUI.
6. **Un riesgo menor, ya conocido.** `cmd/alicante/main.go` cierra `a.Close()`
   pero el handle del historial de `jobs` vive hasta que termina el proceso; es
   la nota que dejé en OPO-02 y sigue pendiente para cuando haya un proceso largo
   (el servidor MCP ya lo es).

## Lo que no se pudo verificar

- **La TUI en un terminal real**: esta sesión no tiene TTY. Se verificó con los
  goldens de pantalla y con el modelo a tamaño fijo, como en TUI-01.
- **120x40**: no se añadió, y el escritor lo justificó: las dos pantallas
  desplazan cuerpo, una ventana más ancha no aporta nada que el golden de 80x24
  no pinte ya. Es la lectura correcta de la tarea («si aportan algo»).
