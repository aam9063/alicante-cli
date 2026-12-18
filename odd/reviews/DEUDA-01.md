# DEUDA-01 · review

Tres arreglos de deuda anotados en sesiones anteriores: los `TestZbe*` de
`internal/app` dejan de abrir el directorio real de datos del dueño; `ALICANTE_DEBUG`
se implementa de verdad (diagnóstico solo a stderr, con los flags secretos
enmascarados) y `docs/cli-spec.md` lo documenta; la vigilancia `ecopoint` se
activa con su sonda real y la entrada `resumen` al frente, y `water` queda
declarada con una nota honesta y sin sonda inventada (la concesionaria no
publica cortes). De paso se arregla el plural «1 entradas» del digest y el flake
de `TestHousingPromotionsServesOnBothPaths` (`age_seconds` en la comparación).
Rama `al/deuda-01`, worktree `alicante-cli-wt/deuda-01`. Commits `d1129dd`
(tarea), `2d42115` (ronda de correcciones) y el del informe. TRAMITA-07 (vista
TUI de sesión de tramitar) queda fuera, para su PR propio.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario construido y sondas propias. Dos rondas.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda verificó el aislamiento de los tests por mtime del directorio real
(idéntico antes y después), el `ALICANTE_DEBUG` byte a byte (stdout igual con la
variable puesta o no; stderr vacío apagado; MCP stdio limpio), la sonda `ecopoint`
con el ancla `resumen` (tamaño + hash del conjunto filtrado) y la entrega del
evento al moverse el horario, y `water` respondiendo la nota honesta con código
2 sin sonda. Pero encontró un defecto **crítico introducido por el propio
`ALICANTE_DEBUG`** (JD-A-001): la línea de arranque volcaba el `argv` completo, y
`alicante mcp --http --token <secreto>` imprimía el bearer del MCP tal cual en
stderr, precisamente cuando la persona enciende el debug para diagnosticar el
servidor. La ronda de correcciones lo cerró con `redactArgv` (`--token S` y
`--token=S` → `***`, y por defecto cualquier flag cuyo nombre lleve
token/secret/password/passwd/apikey/credential), con tests y sondas del binario;
de paso arregló el plural del digest (JD-A-003) y el flake de vivienda (JD-A-002,
`age_seconds` fuera de la comparación sin debilitar la equivalencia
inglés/alias). La re-judgment verificó los tres como cerrados, probó formas
adversarias del `argv` (flag al final sin valor, `=`, repetido, posicional
«token») y dejó una sugerencia no bloqueante: `--tokenx` también se enmascara
(sobre-enmascarado, dirección segura). Hallazgo pre-existente declarado en el
Log, fuera de este PR: `TestEveryVisibleCommandHasGroupAndIndexRow` abre la base
real del dueño de forma transitoria (abre/cierra, WAL temporal, sin datos
personales).

Verificación tras la ronda: `gofmt -l internal/` limpio; `go vet` y `staticcheck`
limpios; `go test ./internal/cli/... ./internal/app/... ./internal/output/...
./internal/archtest/... -count=1` en verde (dos pasadas); `make golden` en verde
(`watch-list.txt` con la única diferencia intencionada); `scripts/lint_comments.sh`
y `scripts/scan_pii.sh` OK; `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?`
→ **EXIT=0** (9m 36s; el gate previo a la ronda también verde). El directorio real
de datos no se tocó (mtimes idénticos). `check.log` queda en el estado de `dev` y
fuera del PR.

## Hallazgos

### Ronda 1

- **JD-A-001 · crítico · `internal/cli/cli.go`.** Con `ALICANTE_DEBUG=1`,
  `alicante mcp --http --token <secreto>` imprimía el bearer del MCP en la línea
  `argv` de stderr, contra la promesa de `internal/cli/mcp.go` («El token … nunca
  se imprime») y contra el contrato de la tarea. *Corregido:* `redactArgv`
  enmascara el valor de `--token` en sus dos formas y, defensivamente, cualquier
  flag largo cuyo nombre lleve token/secret/password/passwd/apikey/credential;
  tests y sondas del binario con el secreto ausente de stderr; con el debug
  apagado, stderr vacío y stdout byte a byte igual.

- **JD-A-003 · sugerencia (pre-existente, aflorado por `ecopoint`) ·
  `internal/app/watch.go`.** El título del digest decía «1 entradas».
  *Corregido:* singular/plural («1 entrada» / «N entradas»); la huella de estado
  (tamaño|hash) y el ancla no cambian; test del singular y del plural.

- **JD-A-002 · bajo (pre-existente) · `internal/cli/housing_test.go`.**
  `TestHousingPromotionsServesOnBothPaths` fallaba cuando el reloj de pared
  cruzaba un segundo entre las dos invocaciones `--json` porque comparaba
  `meta.age_seconds`. *Corregido:* la comparación ignora solo `age_seconds`
  (calculado del reloj); `retrieved_at`, `data` y stderr se siguen comparando
  enteros; `-count=3` en verde.

### Ronda 2 (re-judgment)

- **JD-A-001, JD-A-002, JD-A-003:** cerrados con evidencia observada; formas
  adversarias del `argv` probadas por el re-juez; JD-A-R2-001 (sugerencia: los
  nombres tipo `--tokenx` se sobre-enmascaran, seguro) queda anotado como
  residual aceptado.
