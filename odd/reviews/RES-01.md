# RES-01 · review

Cierre de los residuales no bloqueantes de las reviews de MCP-04 y TRAMITA-04: la
elicitación pendiente de MCP indexada por el token de estado que emite el
servidor y **atada a la operación elicitada** (sesión + texto exacto del botón),
de modo que funciona sobre HTTP sin estado y no se puede trasplantar un «sí» a
otra sesión u otro botón; la validación de argumentos antes de consumir el
token; el comando de CLI sugerido con entrecomillado POSIX (comillas simples,
`;`, `"`, `$`); la re-clasificación de la URL alrededor de la sonda de asentado
y de las firmas del clic, con seams que fijan sin Chrome que no se evalúa JS en
una página de identificación o fuera de sede; y el comentario de
`tramitarStoredProviderOf` con el caso del CDP propio en bucle explícito. Rama
`al/res-01`, worktree `alicante-cli-wt/res-01`. Commits `8b4d737` (tarea),
`9dcab9a` (ronda de correcciones) y el del informe.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con Chrome real (`make browser-e2e`) y pruebas de mutación sobre
copias del árbol en `%TEMP%`. Dos rondas.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda verificó que los cinco residuales se cerraban con tests reales (el HTTP sin
estado con el transporte real del SDK, no tautológico) pero encontró un defecto
**alto introducido por el propio arreglo** (JD-A-001): el token se había
indexado solo por sí mismo, sin atarlo a lo que la elicitación enseñaba, así que
un agente con un token sin gastar de «Presentar solicitud» en la sesión S1 podía
reintentar con otra sesión u otro botón que presenta —y, sobre el proceso HTTP
compartido, cruzar clientes— y pulsar lo que la persona nunca vio. La ronda de
correcciones lo cerró: la entrada pendiente guarda un snapshot de la operación
(sesión + texto exacto) tomado del mismo lector de argumentos que validó el
manejador, y `take(token, op)` solo honra y consume con coincidencia exacta; un
reintento que no casa se sirve como primera pasada y **no** gasta la entrada
válida. Cerrados también el escape de comillas simples del comando sugerido
(JD-A-002), la re-clasificación alrededor de la sonda de asentado (JD-A-003), el
Log con la evidencia del gate (JD-A-004) y el seam que fija que las guardas
corren antes de evaluar JS (JD-A-005, con dos mutaciones que reproducen la
sensibilidad). La re-judgment verificó los cinco como cerrados y confirmó las
mutaciones. Un NIT nuevo no bloqueante: un botón que empiece por `-` haría que la
CLI lo lea como flag en el comando sugerido (la comilla no lo evita; quedan
anotado como residual aceptado, sin riesgo de pulsar nada).

Verificación tras la ronda: `gofmt -l internal/` limpio; `go vet` y `staticcheck`
limpios; `go test ./internal/mcp/... ./internal/browser/... ./internal/app/...
./internal/archtest/... -count=1` en verde; `make browser-e2e` en verde con
Chrome real; `scripts/lint_comments.sh` y `scripts/scan_pii.sh` OK; `bash
scripts/check.sh > check.log 2>&1; echo EXIT=$?` → **EXIT=0** (9m 58s; el gate
previo a la ronda también verde). `check.log` queda en el estado de `dev` y fuera
del PR.

## Hallazgos

- **JD-A-001 · alto · `internal/mcp/elicitation.go`, `server.go`,
  `tools_tramitar.go`.** El token pendiente autorizaba cualquier pulsación que
  presenta, no la elicitada: se podía trasplantar el «sí» a otra sesión u otro
  botón, incluso entre clientes sobre HTTP sin estado. *Corregido:* snapshot de
  la operación elicitada (sesión + texto del botón) al emitir, `take(token, op)`
  exige coincidencia exacta; un reintento que no casa es primera pasada y no
  consume la entrada válida; tests de cruce de sesión y de botón por stdio y
  sobre HTTP sin estado real, con el retry legítimo pulsando una sola vez.

- **JD-A-002 · medio · `internal/mcp/tools_tramitar.go` (`cliQuote`).** El
  comando sugerido entrecomillaba con comillas simples sin escapar las comillas
  simples internas: una etiqueta como `Presentar d'acte final` rompía el comando
  y permitía inyección. *Corregido:* escape POSIX de comillas simples y set
  seguro documentado; tests con apóstrofe y metacaracteres (`;`, `"`, `$`) en los
  dos caminos del mensaje.

- **JD-A-003 · bajo · `internal/browser/act.go`.** La sonda de asentado se
  ejecutaba entre la clasificación previa y la posterior: una navegación a
  identificación en esa ventana tocaba aún una propiedad del DOM. *Corregido:*
  re-clasificación inmediatamente antes y después de la sonda; comentario honesto
  de que la ventana guarda-evalúa es inherente y la clasificación la acota.

- **JD-A-004 · bajo · `odd/tasks/RES-01-residuales.md`.** El Log decía que se
  había omitido `check.sh` «por orden del dueño», sin respaldo. *Corregido:* L3
  y L4 registran quién corrió el gate, cuándo y con qué resultado (el padre,
  EXIT=0, 12m 11s antes de la ronda; y de nuevo antes del PR).

- **JD-A-005 · bajo · `internal/browser`.** Nada fijaba que `Click` llame a la
  guarda antes de evaluar JS. *Corregido:* seams `locateURL`/`evaluateJS` y
  `TestClickNeverEvaluatesAScriptOnAnIdentificationOrOutsidePage` (cuatro
  escenarios); el re-juez reprodujo con dos mutaciones que el test falla al quitar
  las guardas.

### Ronda 2 (re-judgment)

- **JD-A-001 a JD-A-005:** cerrados con evidencia reproducible; JD-A-R2-001
  (LOW, NIT: etiqueta que empieza por `-` en el comando sugerido) queda anotado
  como residual aceptado, no bloquea.
