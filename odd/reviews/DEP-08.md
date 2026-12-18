# DEP-08 · review

Las dos primeras entradas **reales** del catálogo de `tramitar`, tras el
recorrido del dueño del 2026-12-18 por `w2.alicante.es/ciudadano/` con
certificado digital: `deportes-reserva-instalaciones` (Paso 1 Fecha → Paso 2
Instalación → Paso 3 Horario → Paso 4 Confirmación; «Continuar >>»,
«Reservar >>», «Pagar») y `deportes-inscripcion-actividades` (listado de
actividades con plazas, ficha de la actividad, «Iniciar la inscripción»,
«Pagar»), ambas con sede `w2.alicante.es`, métodos `clave`/`certificate`, sin
firma y con comentarios honestos de que **la pasarela de pago y el justificante
no se observaron** (no se pulsó «Pagar») y de que nada queda registrado hasta
pagar. Incluye el **acotado de la regla de identificación de `w2`**: cualquier
camino de `w2.alicante.es` sigue siendo identificación salvo el subárbol
observado `/ciudadano/deportes/…`, que solo es sede si el trámite declara
`w2.alicante.es` (si no, `outside`), con limpieza del camino y escapes
codificados (`..`, `%2e`, `%2f`, `%5c`, barra invertida) para que una travesía
no saque una página de identificación del dominio protegido. Tests, goldens del
CLI regenerados (catálogo real), MCP/TUI adaptados, y docs fechadas:
`docs/legal.md` SRC-DEP-PLAT (anotación 2026-12-18 **sin tocar la firma**,
P-12), adenda en `SPIKE-15` §8, `docs/sources.md` y `docs/feature-map.md`. Rama
`al/dep-08`, worktree `alicante-cli-wt/dep-08`. Commits `d5c4d48` (tarea, ya
rebasada sobre `dev`), `1dbc7ee` (ronda de correcciones) y el del informe.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con sondas propias `ClassifyURL` (16 URLs adversarias), de
bloqueo real de ficheros en Windows y el binario con `XDG_DATA_HOME` temporal.
Dos rondas.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda verificó que el acotado de `w2` es correcto y de hecho **más estricto**
que antes en el resto de caminos (`/es/inicio` pasa a identificación), que las
dos entradas del catálogo contienen solo lo observado y que la honestidad del
catálogo vacío se conserva en los tests con catálogo inyectado; encontró un
defecto **medio** y un **bajo**: (JD-A-001) `TramitarClose` y las limpiezas de
caducada/corrupta hacían `os.RemoveAll` de una sola vez justo tras terminar
Chrome, y en Windows Chrome aún vacía el perfil, así que el directorio con el
perfil, las capturas y el fichero `0600` de conexión quedaba en disco con un
error interno genérico (código 1) — la salvaguarda 7 rota en el caso real que el
propio e2e del repo ya documentaba; (JD-A-002) `isIdentification` probaba el
prefijo sobre el camino crudo, así que `…/deportes/../ciudadano/home.php` o
`…/deportes%2freservas/` clasificaban como sede páginas que resuelven a la
entrada. La ronda de correcciones los cerró: reintento acotado (20×250 ms,
inyectable) en `close`, caducidad, ficha corrupta y arranque fallido, con
borrado garantizado de conexión y ficha si el perfil se resiste y error tipado
`browser_unavailable` (6) con la ruta sobrante; y limpieza de camino + escaneo
conservador de escapes antes del prefijo. La re-judgment reprodujo el RED y el
GREEN con los mensajes del Log, probó el reintento contra un bloqueo **real** de
fichero en Windows (cierre en 0,78 s), el fallo persistente (código 6, conexión y
ficha borradas) y una matriz de 16 URLs adversarias sin regresiones. Dos INFO
nuevos no bloquean: JD-A-R2-001 (el mensaje de «conexión y ficha borradas» no
comprueba el error de `os.Remove` en un caso extremo con la ficha bloqueada por
un tercero; Chrome nunca la bloquea) y JD-A-R2-002 (falta en el Log la nota del
flake pre-existente `TestPoolsRowAliasAndFamilyPathPrintTheSame`, documentado ya
en `odd/errores-y-autocorrecciones.md` §B2/§D). Notas: JD-A-003 (el sufijo de
sede cubre subdominios de `w2.alicante.es`, pre-existente y fuera de alcance),
JD-A-004 (T5 predecía código 3 para `start`; lo observado y honesto es salida 0
con fase `identification`: se mantiene lo observado) y JD-A-005 (la sonda de
`start` abrió Chrome contra la entrada real de `w2`, navegación de solo lectura
sin identificarse, autorizada por T5 y declarada en el Log; ninguna regla
rota).

Verificación tras la ronda: `gofmt -l internal/` limpio; `go vet` y `staticcheck`
limpios; `go test ./internal/tramitar/... ./internal/app/... ./internal/cli/...
./internal/mcp/... ./internal/tui/... ./internal/archtest/... -count=1` en verde;
`make golden` en verde; `scripts/lint_comments.sh`, `scripts/scan_pii.sh` y
`scripts/check_legal.sh` OK; `bash scripts/check.sh > check.log 2>&1; echo
EXIT=$?` → **EXIT=0** dos veces (10m 32s y 8m 41s). Sonda con `XDG_DATA_HOME`
temporal: `do start deportes-reserva-instalaciones --json` → 0 con fase
`identification`; `do close <id> --json` → 0, `closed: true`, sin restos de la
sesión. `docs/legal.md`: solo la anotación de la fila `SRC-DEP-PLAT`, firma y
resto de filas intactas; ninguna captura ni dato personal en el repo.
`check.log` fuera del PR.

## Hallazgos

- **JD-A-001 · medio · `internal/app/tramitar_sesiones.go`.** `TramitarClose` y
  las limpiezas de caducada/corrupta borraban el directorio de la sesión de una
  sola vez justo tras terminar el Chrome local; en Windows el perfil aún se
  estaba volcando y `RemoveAll` fallaba → directorio con perfil, capturas y
  fichero `0600` de conexión persistente y error interno genérico (salvaguarda 7
  rota). *Corregido:* reintento acotado (20×250 ms, seam inyectable
  `WithTramitarRemoveRetry`) en `close`, caducidad, ficha corrupta y arranque
  fallido; si persiste, se borran conexión y ficha igualmente y se devuelve
  `browser_unavailable` (6) con la ruta restante; cuatro tests que fallan sin el
  arreglo.

- **JD-A-002 · bajo · `internal/tramitar/policy.go`.** El prefijo
  `/ciudadano/deportes/` se probaba sobre `u.Path` crudo: `..`, `%2e%2e`, `%2f`
  clasificaban como sede páginas que resuelven a la entrada. *Corregido:*
  `isW2SportsPath`/`hasDotSegments` con `path.Clean` y trato conservador de
  escapes y barra invertida antes del prefijo; los cuatro casos en la tabla de
  política; fresco el resto de la tabla.

- **JD-A-003 · nit (pre-existente).** Declarar `w2.alicante.es` como sede cubre
  también sus subdominios (`matchesSede` por sufijo); igual que antes del
  cambio; fuera de alcance, anotado.

- **JD-A-004 · nit (spec vs observación).** T5 predecía código 3 en `do start`;
  lo observado y honesto es salida 0 con fase `identification`. Se mantiene lo
  observado y se anota para que nadie lo «corrija».

- **JD-A-005 · nit (sonda en vivo).** La sonda de `start` abrió Chrome real
  contra la pantalla de entrada de `w2` (navegación de solo lectura, sin
  identificarse), autorizada en T5 y declarada en el Log.

### Ronda 2 (re-judgment)

- **JD-A-001 y JD-A-002:** cerrados con RED/GREEN reproducido y sondas propias
  (bloqueo real de Windows, fallo persistente, 16 URLs adversarias). Nuevos
  INFO: JD-A-R2-001 (el mensaje de borrado no comprueba el error de `os.Remove`
  de la ficha/conexión si un tercero las bloquea) y JD-A-R2-002 (falta en el Log
  la nota del flake pre-existente `TestPoolsRowAliasAndFamilyPathPrintTheSame`,
  ya documentado en `odd/errores-y-autocorrecciones.md` §B2/§D).
