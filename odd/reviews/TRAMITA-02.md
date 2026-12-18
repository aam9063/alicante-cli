# TRAMITA-02 · review

El navegador de `tramitar`: `internal/browser/` con chromedp para los proveedores
`local` y `cdp`, la regla de archtest «solo `internal/browser` importa
chromedp», la sede falsa sintética en `testdata/tramitar/`, el test con build tag
`browser` contra `httptest` en `127.0.0.1`, el objetivo `make browser-e2e` y el
job de CI en ubuntu. Se acota además el loopback de la política de `tramitar` a
las rutas de AutoFirma (Log L3 de la tarea) para que la sede falsa en loopback
pueda ser sede. Rama `al/tramita-02`, worktree `alicante-cli-wt/tramita-02`, ola
2B. Commits `e02531b` (tarea), `e9fe8ff` (arreglo de `staticcheck`), `1a871e8`
(ronda de correcciones) y el del informe.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con sondas propias en copias scratch bajo `%TEMP%` y Chrome real
(`C:/Program Files/Google/Chrome/Application/chrome.exe`). Dos rondas: revisión
completa y re-judgment enfocada de los hallazgos.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda encontró un **bypass real de la salvaguarda 2 (HIGH)**: `Fill` escribía por
índice posicional sobre una lista de elementos distinta de la que `Fields()`
había juzgado (el filtro de `fillJS` no comprobaba visibilidad), de modo que con
un `<input type="password">` invisible delante, `GuardWrite` aprobaba el campo de
texto y el valor caía en el password. Se cerró con un único filtro compartido
(`editableJS`) y re-verificación dentro de la página de los cinco atributos
juzgados antes de escribir, fijado con el password invisible como primer campo
de `testdata/tramitar/form.html` y con `TestE2EInPageVerification`. La re-revisión (ronda 2) verificó los 11 hallazgos: 10 verificados y 1 corroborado (JD-A-005: el
arreglo de la sonda de asentado está confirmado por sonda viva del juez —cero
evaluaciones en la página de identificación— aunque no tiene test de regresión
en el repo; anotado como seguimiento, no bloqueante). Sin hallazgos nuevos por
encima de cosmético.

Verificación tras la ronda: `gofmt -l` limpio, `go vet` y `staticcheck` limpios
en los tres paquetes, `go test ./internal/browser/... ./internal/tramitar/...
./internal/archtest/... -count=1` en verde, `make browser-e2e` en verde con
Chrome real, `scripts/scan_pii.sh` y `scripts/lint_comments.sh` OK, y `bash
scripts/check.sh > check.log 2>&1; echo EXIT=$?` → **EXIT=0** (7m 17s). La
verificación con el binario de los comandos `procedures do` llega en
TRAMITA-03/04: esta tarea no añade CLI. `check.log` queda restaurado al estado de
`dev` y fuera del PR (JD-A-008).

Incidentes declarados: (1) al diagnosticar `check_feature_map.sh` en la primera
implementación hubo ~20 invocaciones de solo lectura de `bin/alicante` contra
endpoints reales del Ayuntamiento, acotadas, sin escrituras y sin 403/anti-bot;
anotado en el Log (L5) y en la descripción del PR. (2) El revisor ejecutó
`taskkill //F //IM chrome.exe` al limpiar sus propias sondas, lo que mató
cualquier Chrome abierto en la máquina del dueño; ningún fichero del repo se
tocó.

## Hallazgos

### Ronda 1

- **JD-A-001 · alto · `internal/browser/act.go` + `read.go`.** `Fill` escribía
  por índice sobre una lista de elementos con un filtro distinto al de
  `Fields()` (sin comprobar visibilidad), permitiendo escribir en un campo no
  juzgado —un `password` invisible— tras pasar `GuardWrite`. *Corregido:* un
  solo filtro `editableJS` compartido y re-verificación en página de tag, tipo,
  nombre, `autocomplete` y etiqueta antes de escribir; si falta o cambia, no se
  escribe nada y sale un error tipado. Pinned con el campo invisible en
  `form.html` y `TestE2EInPageVerification`.

- **JD-A-002 · medio · `internal/browser/browser.go` + `internal/tramitar/policy.go`.**
  El `Detail` de los fallos de `Open` llevaba el error crudo de chromedp con la
  URL `ws://` completa y llega a stderr por `cli`. *Corregido:*
  `tramitar.RedactURLs(text)` redacta URLs embebidas (esquema + host, sin
  userinfo/camino/query/fragmento) y se aplica en `detailOf` y en el mensaje
  interno; `TestCDPDialFailureRedacted` comprueba `Message` y `Detail` sin token
  ni camino.

- **JD-A-003 · medio · `internal/tramitar/policy.go`.** `"afirma"` no es
  subcadena de `"autofirma"`: una página local `/autofirma` en loopback con la
  sede declarando el loopback quedaba como sede. *Corregido:* los marcadores de
  identificación (`eidas`, `autofirma`) se aplican también al camino en
  minúsculas de cualquier host, con filas nuevas en `TestClassifyURLCases`.

- **JD-A-004 · bajo · `internal/browser/read.go`.** Los marcadores de fase por
  subcadena cruda clasificaban `/confirmacion` (contiene «firma») y
  `/asignacion` (contiene «sign») como `signature`, y no se quitaba el fragmento.
  *Corregido:* `tramitar.Tokenize` exportado y marcadores por tokens completos,
  query y fragmento fuera; `TestPhaseFromPathTokens` con 15 filas.

- **JD-A-005 · bajo · `internal/browser/browser.go` + `act.go`.** La sonda de
  asentado tocaba el documento en páginas de identificación o fuera de sede.
  *Corregido:* solo corre si `ClassifyURL` es `URLSede`; corroborado por sonda
  viva del revisor (cero evaluaciones en la página de identificación). Sin test
  de regresión en el repo: seguimiento.

- **JD-A-006 · bajo · `internal/browser/browser.go`.** Al fallar `startLocal` o
  el proveedor, `Open` no cancelaba el contexto padre del TTL. *Corregido:*
  `openOn(parent, pcancel, …)` cancela en todas las ramas de error;
  `TestOpenFailureCancelsTTLParent` lo fija.

- **JD-A-007 · bajo · `internal/browser/act.go`.** `clickJS` pulsaba por índice
  sobre una consulta posterior; una página dinámica podía desviar el clic.
  *Corregido:* re-verificación de la etiqueta juzgada dentro de la página antes
  de `click()`, con plegado de acentos y punto medio; si no casa, no pulsa nada.

- **JD-A-008 · nit · `check.log`.** El log de build se había commiteado vacío y
  ensuciaba el diff. *Corregido:* restaurado al estado de `dev` y fuera del PR.

- **JD-A-009 · nit · `odd/tasks/TRAMITA-02-navegador.md`.** La cita de S5 se
  etiquetaba como §8 y vive en §10 («Calidad y tests»). *Corregido:* etiqueta
  corregida, cita intacta.

- **JD-A-010 · bajo (proceso) · Log.** Las ~20 invocaciones de solo lectura
  contra endpoints reales durante el diagnóstico de `check_feature_map.sh` no
  estaban registradas. *Corregido:* anotadas en el Log (L5) y en el PR, con el
  fallo de entorno honesto (en el entorno del worker `check_feature_map.sh` con
  el binario real se colgaba, exit 124; el gate del padre pasó `check_feature_map`
  en verde en las tres pasadas).

- **JD-A-011 · nit · `internal/archtest/rules.go`.** La regla de chromedp no
  miraba `TestImports`/`XTestImports`. *Corregido:* barre también los imports de
  test; el módulo scratch añade un `_test.go` de `internal/cli` con chromedp
  cazado (exactamente 1) y `internal/browser` permitido.

### Ronda 2 (re-judgment)

- **JD-A-001 a JD-A-011:** 10/corregidos verificados, JD-A-005 corroborado.
  Sin hallazgos nuevos por encima de cosmético (residuo de puntuación al final
  de una URL en `RedactURLs`: sobre-redacción conservadora, sin fuga posible).
