# Review TUI-01

Revisión sobre `ba25407..HEAD` en `al/tui-01` (pantallas por grupo y detalle de
cita y trámite, más `make preview`).

## Veredicto

**Apto**, con una corrección ya aplicada en este PR: el resultado de una carga
abandonada aterrizaba sobre otra pantalla (hallazgo 1), corregido y pinzado con
un test que se observó en rojo y en verde. Las restricciones duras que el cambio
toca siguen en pie y el camino sin terminal del CLI queda idéntico, comprobado
con un diferencial contra el commit base. Queda un límite honesto: la interfaz
no se vio en un terminal real en esta sesión.

## Quién revisa

**Revisión corrida por el orquestador, no por un agente de contexto limpio.**
Se intentaron las dos vías previstas y las dos quedaron cerradas, y se dice tal
cual en lugar de fingir un revisor separado:

- El verificador independiente no se admite para este cambio: solo corre para un
  cambio que declare un ítem de riesgo alto de la lista de Task Size, y este no
  tiene ninguno (lo peor que puede pasar es que una pantalla muestre otra cosa y
  se vea en la propia pantalla; hay tests y goldens que lo cubren).
- La revisión nativa de RDD no está debida: `assess` devuelve
  `risk: medium`, `reviewDue: false` (`under_budget`), `changedPaths: 15`.

Por eso la revisión se hizo leyendo el diff completo con hipótesis hostiles
contra el código nuevo, y sus hallazgos están abajo con la evidencia de cada
uno. Un revisor de otro modelo sigue siendo la pieza que falta.

## Alcance

`internal/tui` (pantalla de grupo, pantalla de datos, pila de navegación,
loader inyectado), `cmd/alicante` (raíz de composición y adaptador a los casos
de uso), cuatro goldens nuevos, `tools/tuipreview` y `Makefile`, y el Feature
Map. Fuera de alcance: la búsqueda `/` de la TUI (UX-03/TUI-03), el detalle de
norma y de oposición (TUI-02), y la vista de sesión de `tramitar` (TRAMITA-07).

## Verificación ejecutada

- `bash scripts/check.sh` → `==> check: OK` (gofmt, build, vet, staticcheck,
  govulncheck, `go test ./...`, `tui-smoke`, `lint_comments`, `scan_pii` con su
  self-test, `check_legal`, `check_feature_map`).
- `go test ./internal/tui/ ./internal/cli/ ./internal/archtest/ -count=1` → los
  tres `ok`.
- `go test ./internal/tui/ -run TestSmoke -v` → inicio en 80x24 y 120x40, inicio
  sin banner, tres pantallas de grupo y una pantalla de datos.
- Diferencial del camino sin terminal, compilando `ba25407` en un directorio de
  scratch y comparando stdout+stderr+código de salida: `alicante`, `alicante
  --json`, `alicante cita --help`, `alicante regs --help` y `alicante buscar
  cita` → **idénticos**.
- `NO_COLOR=1 ALICANTE_FIXTURES=1 go run ./tools/tuipreview` → el inicio, la
  pantalla del grupo y el detalle de cita con las capturas de `testdata/` (la
  fuente real es `SRC-CITA`, con la hora de lectura en la nota).

## Hallazgos

**Sin bloqueos.** Uno confirmado y corregido en este mismo PR.

1. **El resultado de una carga abandonada aterrizaba en otra pantalla.**
   *Causa confirmada.* Si la persona pulsa `enter` en un servicio y vuelve con
   `esc` antes de que el loader responda, el `nodeMsg` que llega después
   sustituía el nodo de la pantalla que está mirando: se veía la lista de días
   encima de la de servicios. **Corregido** con una generación de pantalla
   (`loadSeq`) que sube en `push` y en `pop`: el resultado que no es de la
   pantalla viva se descarta, y `pop` apaga el estado de carga.
   *Evidencia*: `TestResultOfAnAbandonedLoadIsDropped` falla sin la guarda
   (imprime la lista de días en la pantalla de servicios) y pasa con ella; el
   par rojo/verde se observó en esta sesión.

2. **Los goldens de las pantallas se leen del modelo, no de teatest.** *Decidido
   y documentado.* El flujo de salida de teatest lo agota quien lo sondea, así
   que un segundo `WaitFor` depende del momento en que repinta el renderizador
   (lo dice el propio comentario de `quitAfterRender`, que ya estaba en el
   repo): la primera versión de estos tests se quedó esperando en vacío. La
   pantalla que fija el golden es la que la persona alcanza de verdad —el estado
   final del modelo a tamaño fijo—, y así queda escrito en `smoke_test.go`. El
   camino de teatest sigue cubriendo el inicio, que es lo que ya pinzaba.

3. **El atajo numérico ya no abre la línea de uso, abre el grupo de la fila.**
   *Cambio pedido por S8*, y sin perder lo anterior: la pantalla del grupo
   muestra la línea de uso de la fila bajo el cursor, así que los tests que ya
   existían (`TestShortcutSelectsRowAndShowsUsage`,
   `TestShortcutDigitsCommitOnEnter`) siguen pasando **sin editarlos**. Ningún
   test se tocó para tapar una regresión.

4. **`make preview` entra en este PR.** *Pedido del propietario durante la
   tarea* (L4/S13): la interfaz solo se abre con terminal en stdin y stdout, así
   que la preview se rinde desde el modelo con `NO_COLOR=1` y las capturas, y se
   sirve sin terminal para enseñarla en un chat o un documento. Es una
   herramienta (`tools/`), no producto: no añade comando ni flag visible.

5. **La TUI lee de la red, con el caché de cada fuente.** *Hecho observado.* El
   adaptador de `cmd/alicante` crea un `App` y llama a los casos de uso, que son
   los mismos del CLI: heredan `httpx`, TTL, `--refresh`/`--offline` por omisión
   y sus salvaguardas. Ninguna pantalla puede escribir: el adaptador solo nombra
   casos de uso de lectura (`AppointmentServices/Days/Slots`, `Procedures`,
   `Procedure`, `Regs`, `Jobs`, `Notices`), y reservar, anular o presentar
   siguen en el CLI con `--confirm`.

6. **El banner no coincidía con su dibujo (L6, S14).** *Causa confirmada.* Dos
   defectos encadenados. Primero, `tools/img2blocks.go` muestreaba la imagen de
   704x176 un píxel por celda: a 88 columnas cada celda cubre 8x8 px y a 66
   10,67 px (2,67 celdas del dibujo, no entero), así que el mosaico salía con
   barras verticales y chevrones (moiré). Corregido dibujando cada ancho **en su
   propia rejilla** desde la escena única (`tools/drawbanner/banner`), sin
   remuestrear: 44x11, 66x17 y 88x22 celdas, y el PNG maestro se valida contra
   la misma escena al generar. Segundo, aun sin moiré el mosaico seguía siendo
   un damero: el dibujo tesela sus baldosas y su onda mueve las bandas una banda
   entera, lo que se lee como bandas a 44 filas pero a 22 (o 17) convierte cada
   fila en una alternancia de colores cada 3-7 celdas. Corregido escalando la
   amplitud de la onda a la rejilla (tres cuartos de banda fuera del dibujo
   maestro; el PNG no cambia ni un byte). *Evidencia*: `TestBannerMosaicReadsAsBands`
   falla con el arte anterior en 11 filas (18 cambios de color por fila a 44
   columnas) y pasa después; `TestBannerArtIsTheSceneOfItsGrid` y
   `TestBannerMosaicFollowsTheDrawing` pinzan el arte contra la escena; y el PNG
   rendido se miró al lado de `assets/banner/banner.png` en las dos iteraciones.

7. **Trabajo de banner en un solo commit.** *Riesgo de revisión aceptado.* La
   extracción de la escena, la generación por rejilla y el escalado de la
   amplitud viajan juntos (947 líneas) porque la corrección se hizo sobre la
   rejilla ya compartida; separarlos exigía inventar un estado intermedio que
   nunca pasó por revisión. Se avisa en el PR como carga de revisión.

## Lo que no se pudo verificar

- **La TUI en un terminal real.** Esta sesión no tiene TTY: no se observó la
  animación del banner ni el repintado interactivo con el binario, solo el
  modelo a tamaño fijo y la preview en texto. Queda para la primera pasada del
  propietario en su terminal.
- Una fuente lenta de verdad: el `contexto` acotado (30 s) está en el código y
  una fuente caída está cubierta por test, pero el tiempo de espera no se midió
  contra el servidor real.
