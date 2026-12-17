# TRAMITA-04 · review

Los seis subcomandos de sesión de `tramitar`: `procedures do
start|status|fill|click|shot|close` (alias `tramitar
iniciar|estado|rellenar|pulsar|captura|cerrar`), el almacén de sesiones `0700`
con fichero `0600` de la URL de conexión y la caducidad que se cierra sola. Rama
`al/tramita-04`, worktree `alicante-cli-wt/tramita-04`, ola 2B. Commits
`0db12cb` (tarea) y `73f949c` (ronda de correcciones).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario construido y Chrome real (`make browser-e2e`) y
sondas propias con `XDG_DATA_HOME` temporal (nunca el directorio real del
dueño). Dos rondas: revisión completa y re-judgment enfocada.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda no tuvo CRITICAL; encontró un ALTO (JD-A-001: al caducar la sesión se
borraba el directorio pero el Chrome local lanzado seguía vivo y ya no había
forma de terminarlo, porque el fichero `0600` con la conexión se borraba con la
ficha), dos medios (JD-A-002: la reconexión no fijaba la pestaña y podía
engancharse a un `about:blank` nuevo; JD-A-003: «cambió la página» era igualdad
de URL, así que un POST a la misma URL se reportaba como «no ha cambiado la
página» aunque el trámite se hubiera presentado) y cuatro bajos más dos nits. La
ronda de correcciones los cerró todos, y de paso arregló un fallo real de
raíz: chromedp usaba transporte por tubería y Chrome no escribía
`DevToolsActivePort`, así que la URL de conexión de una sesión local no existía;
`startLocal` lanza ahora `--remote-debugging-port=0` con `remote.WebSocket`. La
re-judgment verificó los nueve hallazgos como cerrados y con test que falla
contra la API anterior, incluidos los dos e2e nuevos con Chrome real
(`TestE2EReconnectLandsOnTheStoredTargetAndTerminateStopsIt`,
`TestE2ESameURLPostChangesThePage`); dos NIT residuales no bloquean (una ventana
TOCTOU de firma de página, de la misma clase que la de `Fields()/Buttons()`; y
que un registro corrupto con endpoint de bucle puede terminar un navegador CDP
propio de la persona, acotado a bucle y documentado como tradeoff a favor de la
salvaguarda 7).

Verificación tras la ronda: `gofmt -l` limpio, `go vet` y `staticcheck` limpios
en `internal/app`, `internal/cli`, `internal/browser`, `internal/tramitar`;
`go test` de app/cli/browser/tramitar/archtest/mcp en verde; `make browser-e2e`
en verde con Chrome real (4,1 s); `scripts/lint_comments.sh` y
`scripts/scan_pii.sh` OK; `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?`
→ **EXIT=0**; el directorio real `%APPDATA%/alicante-cli` no se tocó (los tests
usan `XDG_DATA_HOME` temporal). `check.log` queda en el estado de `dev` y fuera
del PR. El catálogo sigue vacío: `start <id>` responde `not_found` (4) honesto
hasta TRAMITA-05/DEP-08.

## Hallazgos

### Ronda 1

- **JD-A-001 · alto · `internal/app/tramitar_sesiones.go`.** La rama de
  caducidad hacía `os.RemoveAll` y nada más: el Chrome local lanzado en `start`
  seguía vivo y el fichero `0600` de la conexión se borraba con la ficha, así
  que ningún comando posterior podía terminarlo (la salvaguarda 7 fallaba para
  el navegador). *Corregido:* la limpieza reconecta y termina el navegador
  (`Terminate` en `local`, `Disconnect` en `cdp`) antes de borrar; test que
  exige `terminated`.

- **JD-A-002 · medio · `internal/app/tramitar_sesiones.go` +
  `internal/browser/browser.go`.** La reconexión abría un contexto chromedp sin
  objetivo fijado: con una ventana visible y pestañas de Cl@ve, el siguiente
  `status`/`fill`/`click` podía caer en un `about:blank` nuevo. *Corregido:* se
  guarda el `target_id` CDP en la ficha y se reconecta con `WithTargetID`; e2e
  con Chrome real que aterriza en la misma página y el mismo target.

- **JD-A-003 · medio · `internal/app/tramitar_sesiones.go` +
  `internal/browser/act.go`.** «Cambió la página» = igualdad de `CurrentURL`;
  un POST a la misma URL (típico en `TramitadorExt.jsp`) salía con «El clic no
  ha cambiado la página» y `changed` ausente aunque el trámite estuviera
  presentado. *Corregido:* `Click` devuelve `(bool, error)` y el veredicto es
  URL + firma (longitud y hash del texto del cuerpo) leída antes y después solo
  en páginas de sede; `changed` sin `omitempty` (JD-A-008 de paso). Sigue habiendo
  un solo intento, sin reintentos.

- **JD-A-005 · bajo · `internal/app/tramitar_sesiones.go`.** Una ficha
  `sesion.json` ilegible se respondía `not_found` y el directorio quedaba para
  siempre (perfil, capturas y una conexión viva). *Corregido:* la ficha
  corrupta se trata como caducada: termina si el fichero de conexión es de
  bucle, borra el directorio y responde `browser_unavailable` (6) con el
  mensaje honesto; tests de bucle, remoto y sin conexión.

- **JD-A-006 · bajo · `internal/browser/browser.go`.** Al reconectar, la URL
  guardada en el fichero `0600` ganaba sin validar esquema ni host. *Corregido:*
  `local` exige `ws`/`wss` en bucle; `cdp` exige que la URL guardada sea
  exactamente `ALICANTE_BROWSER_CDP` (si falta o difiere → 6); tests de las
  formas válidas y rechazadas.

- **JD-A-007 · bajo · `internal/app/tramitar_sesiones.go`.** Los errores de
  sesión de tipo `person_action_required` (3) y `browser_unavailable` (6) no
  llevaban el objeto `handoff` de §6.4 que promete §6.3. *Corregido:*
  `tramitarWithHandoff` adjunta `handoffOf(entry)` cuando el trámite está en el
  catálogo; test con el caso negativo de catálogo vacío; los goldens reales
  (catálogo vacío) no cambian.

- **JD-A-009 · bajo · `internal/browser/e2e_test.go`.** `make browser-e2e` no
  ejercitaba la reconexión: pasaba sin tocar el camino real. *Corregido:* dos
  e2e con Chrome real: reconexión por `ConnectionURL()` al mismo target con
  `Terminate` posterior (y un tercer intento que da 6) y POST a la misma URL que
  cuenta como cambio.

- **JD-A-004 · nit · `internal/app/tramitar_sesiones.go`.** Campo muerto
  `terminateOnEnd` (asignado dos veces y nunca leído). *Corregido:* eliminado;
  la semántica vive en `Session.attached`.

- **JD-A-008 · nit · `internal/app/tramitar_sesiones.go`.** `Changed` llevaba
  `omitempty` y un clic estéril no emitía `changed:false`. *Corregido:* sin
  `omitempty`, con test y descripción del esquema al día.

### Ronda 2 (re-judgment)

- **JD-A-001 a JD-A-009:** los nueve verificados como cerrados, con tests que
  fallan contra la API anterior. Material nuevo de la ronda (endpoint DevTools
  local, validación del endpoint guardado, firma de página del clic, handoff en
  3/6, limpieza de ficha corrupta) auditado sin defectos. Dos NIT residuales no
  bloqueantes: JD-A-R2-001 (ventana sub-segundo entre la guarda y la firma
  previa al clic, misma clase que la de `Fields()/Buttons()`, expone solo
  longitud y hash) y JD-A-R2-002 (el comentario del código no detalla que un
  registro corrupto con endpoint de bucle puede terminar un CDP propio de la
  persona; acotado a bucle y documentado como tradeoff).
