# TRAMITA-07 · review

La vista de la TUI para la sesión de tramitar: una pantalla nueva
(`internal/tui/session.go`) tras un seam inyectable de sesiones sobre
`internal/app` (los seis casos de uso de TRAMITA-04) que muestra la fase con
`next` y `message_for_person`, los campos leídos en vivo (ref, etiqueta, tipo,
obligatorio; nunca valores y con los prohibidos y los de fichero filtrados por
`app.TramitarFieldShowable` → `tramitar.CheckField`), los botones visibles y la
URL de vista en directo solo si la sesión es remota (la URL de conexión no se
muestra y la TUI no lanza navegadores ni comandos); acciones iniciar, estado,
rellenar (prompt de dos pasos que muestra el rechazo de campo prohibido),
pulsar (con un sí explícito de la persona antes de un botón que presenta; los de
firma no se pulsan), captura y cerrar (con su propia confirmación); el catálogo
vacío se dice honesto nombrando `alicante procedures do list`. Rama
`al/tramita-07`, worktree `alicante-cli-wt/tramita-07`. Commits `94198a5`
(tarea), `74009a4` (ronda de correcciones) y el del informe.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con sondas propias `teatest`/scratch en `%TEMP%` y `XDG_DATA_HOME`
temporal. Dos rondas.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda encontró un defecto **alto** (JD-A-001): la leyenda del pie y la
documentación decían «`s` estado · `r` rellenar», pero el manejador de teclas
ataba `r` a refrescar el estado, abría el prompt de rellenar solo con una `f`
sin documentar y no trataba `s` — siguiendo la propia pista de la pantalla, la
acción de rellenar quedaba inalcanzable en la única pantalla que escribe en la
sede. La ronda de correcciones puso la leyenda y el código de acuerdo (`s`
estado, `r` rellenar, `f` alias) y la re-judgment comprobó que el test que lo
fija falla contra el código anterior. Cerrados también: el test del camino
búsqueda→sesión (JD-A-002, con el fallback honesto sin seam), el comentario
obsoleto de `cmd/alicante/screens.go` que decía que la interfaz nunca presenta
(JD-A-003, ahora describe la pantalla de sesión y su compuerta del sí), el
comentario de `TramitarFieldShowable` («más estricto que el listado de `status`
de la CLI», con el hueco del renderer de la CLI anotado como seguimiento fuera de
esta tarea, JD-A-004), la guarda de generación de `sesMsg` (JD-A-005, con el
bump explícito en `openTramitar` y la redundancia documentada honesta) y la nota
de sesión anterior al re-entrar (`alicante procedures do status <id>` /
`close <id>`, JD-A-006). La re-judgment verificó los seis como cerrados, con los
tests en rojo contra el código de la tarea y el Log honesto (incluido el
«RED: no aplica» de los dos tests de cobertura). Dos observaciones de prosa no
bloqueantes: la nota de sesión anterior es una línea larga sin envolver (la TUI
no envuelve; convención ya existente) y los comentarios nuevos reutilizan el
espacio de ids `JD-A-00n` que ya usaba `internal/app/tramitar_sesiones.go`.

Verificación tras la ronda: `gofmt -l internal/ cmd/` limpio; `go vet` y
`staticcheck` limpios en `internal/tui` e `internal/app`; `go test
./internal/tui/... ./internal/app/... ./internal/archtest/... -count=1` en verde;
`make tui-smoke` en verde; `scripts/lint_comments.sh` y `scripts/scan_pii.sh` OK;
`bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` → **EXIT=0** (9m 51s; el
gate previo a la ronda también verde). El directorio real de datos no se tocó
(`XDG_DATA_HOME` temporal en las pruebas de sesión). `check.log` queda en el
estado de `dev` y fuera del PR.

## Hallazgos

- **JD-A-001 · alto · `internal/tui/session.go`.** La leyenda del pie y la
  documentación decían «`s` estado · `r` rellenar», pero `r` refrescaba el
  estado, rellenar solo se abría con una `f` sin documentar y `s` no hacía nada:
  rellenar quedaba inalcanzable siguiendo la pista de la pantalla. *Corregido:*
  `s` refresca el estado y `r` abre el prompt de rellenar (`f` alias); leyenda,
  goldens, Feature Map y Log de acuerdo; `TestSessionKeysMatchTheLegend`
  (falla contra el código anterior).

- **JD-A-002 · medio · `internal/tui`.** El camino búsqueda→sesión se afirmaba
  en el Log y en el Feature Map sin ningún test. *Corregido:*
  `TestSearchHitTramitarOpensTheSessionScreen` recorre `/` → consulta → envío →
  enter en el acierto → pantalla de sesión → inicio → «Fase: form», y
  `TestSearchHitTramitarWithoutSeamStaysHonest` fija el fallback sin seam.

- **JD-A-003 · medio · `cmd/alicante/screens.go`.** El comentario del paquete
  decía que la interfaz nunca presenta ni escribe; falso tras TRAMITA-07.
  *Corregido:* describe la pantalla de sesión como la excepción que escribe
  sobre los seis casos de uso, con la compuerta del sí explícito de la persona
  para presentar y los botones de firma nunca; reservar y anular citas siguen
  solo en la CLI.

- **JD-A-004 · bajo · `internal/app/tramitar_sesiones.go`.**
  `TramitarFieldShowable` afirmaba paridad exacta con lo que enseña la CLI, pero
  el renderer de `status` de la CLI no filtra los campos prohibidos. *Corregido:*
  el comentario dice que es el conjunto que una pantalla puede mostrar (más
  estricto que la CLI) y el hueco del renderer de la CLI queda anotado en el Log
  como seguimiento fuera de esta tarea; sin cambio de conducta.

- **JD-A-005 · nit · `internal/tui/session.go`.** El comentario de la guarda de
  generación de `sesMsg` prometía más de lo que hacía. *Corregido:* bump
  explícito de `loadSeq` en `openTramitar` y comentario preciso (el re-juez
  comprobó que `push()` ya lo subía: redundante pero inofensivo, y así se dice);
  `TestSessionLateAnswerAfterReEntryIsDropped`.

- **JD-A-006 · bajo · `internal/tui/session.go`.** Una sesión iniciada en una
  visita anterior quedaba invisible (y su navegador vivo su TTL). *Corregido:*
  al re-entrar, `sessionPreviousNote` muestra una línea honesta con el id, los
  comandos `alicante procedures do status <id>` / `close <id>` y que si no
  caduca sola; se renderiza en el catálogo sin tapar el aviso de catálogo vacío
  y se limpia al cerrar; `TestSessionReEntryNamesThePreviousSession`.

### Ronda 2 (re-judgment)

- **JD-A-001 a JD-A-006:** los seis cerrados en código y con test que falla
  contra el código de la tarea; material de la ronda (teclas, nota de re-entrada,
  tests del camino de búsqueda, comentarios) auditado sin defectos; dos
  observaciones de prosa no bloqueantes (línea de nota sin envolver; reutilización
  de ids `JD-A-00n` en comentarios).
