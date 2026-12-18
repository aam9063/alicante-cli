# DEUDA-01 · Deuda pequeña: `TestZbe*` aislado, `ALICANTE_DEBUG` real y vigilancias `ecopoint`/`water`

Rama `al/deuda-01` (worktree `alicante-cli-wt/deuda-01`) desde `dev` · tres
arreglos acotados que la sesión dejó anotados como deuda:

1. `TestZbe*` en `internal/app` resuelve el directorio de datos real del dueño
   (usa `app.New` sin `XDG_DATA_HOME` temporal ni índice inyectado; hallado en
   la sonda de TUI-03 y ajeno a esos PRs).
2. `ALICANTE_DEBUG` no está implementado aunque AGENTS.md §2 lo documenta
   (`docs/cli-spec.md` ya lo declara pendiente en §3 y en la lista final).
3. `ecopoint` y `water` siguen en `Pending` en `internal/watch/kind.go`
   nombrando tareas ya hechas (DIA-01 y DIA-04).

TRAMITA-07 (vista TUI de la sesión de tramitar) queda fuera de esta tarea, para
su PR propio.

## Specs

- **S1** — Tabla de verificación (AGENTS.md §2), verbatim:
  > | Logs | stderr con `ALICANTE_DEBUG=1` (nunca en stdout) |

- **S2** — Vigilancias (docs/ARRANQUE.md §5.3), verbatim:
  > | `ecopoint` | El ecopunto pasa mañana por mi barrio | 1 día |
  > | `water` | Corte de agua programado en una calle guardada | 6 h |

  Y la regla de datos personales de las calles guardadas (docs/ARRANQUE.md §5.3), verbatim:
  > Las calles guardadas para `water` o `ecopoint` viven solo en la config local `0600` y nunca salen en un aviso más allá del nombre de la calle que la propia persona eligió (P-07).

- **S3** — Fila de la ola (docs/ARRANQUE.md §15 «Ola 7: vigilancias»), verbatim:
  > | WATCH-02 | Tipos de la tabla 5.3 (incluidos `ecopoint`, `water`, `taxes` y `service-online`), con intervalos mínimos y P-07 en el contenido del aviso |

- **S4** — Gotcha del dueño (2026-12-15), verbatim:
  > - El motor de vigilancias compara SOLO entries[0] (el ancla): toda sonda de listado antepone una entrada `resumen` (tamaño + hash del conjunto). Patrón obligatorio.

- **S5** — Lo que hoy dice la spec pública de la CLI (docs/cli-spec.md), verbatim:
  > **Pendiente, se dice honestamente:** `ALICANTE_DEBUG` aparece en [AGENTS.md](../AGENTS.md) §2 («Logs: stderr con `ALICANTE_DEBUG=1`») pero **no está implementado**: no hay ninguna referencia en el código ni flag `--debug` en la raíz. El diagnóstico de hoy va siempre a stderr vía `internal/output.Warnf`; cuando exista el log de depuración, esta fila se actualizará.
  > - `ALICANTE_DEBUG` / log de depuración: **no implementado** (§3).

- **S6** — Lo que la fuente de agua publica (docs/legal.md fila EXT-AGUA y DIA-04), verbatim (resumen del repo):
  > Cortes de agua: la web de Aguas de Alicante solo publica un botón a un dashboard de ArcGIS y el teléfono 900 720 720; no hay calles ni fechas.

- **S7** — Límites del dueño (2026-12-16), verbatim:
  > LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anotá las lecturas en origen con fecha, P-12); no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; ningún nombre de persona.

- **S8** — Restricciones duras aplicables (AGENTS.md §5.1), verbatim:
  > | Ningún test de PR toca la red | `httpx` en modo test falla si el host no es `127.0.0.1` |
  > | stdout solo lleva el resultado; diagnóstico a stderr | Test punta a punta que captura ambos flujos |
  > | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |
  > | Todo comando visible está en un grupo del índice; el índice y la ayuda coinciden con su golden | `internal/cli/help_test.go` |
  > | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

## Tasks

- T1 · S7 · escritor `gentle-ai-worker` · `internal/app/zbe_test.go`: los `TestZbe*` dejan de resolver/crear el directorio real de datos (fijar `t.Setenv("XDG_DATA_HOME", t.TempDir())` o inyectar un índice/temporal según el patrón que ya usan los demás tests de `internal/app`), y auditar el resto de tests de `internal/app` por si queda alguno más sin aislar; sin cambios de conducta de producto · commit: (pendiente)
- T2 · S1, S5, S8 · escritor `gentle-ai-worker` · `ALICANTE_DEBUG`: implementar el log de depuración por variable de entorno `ALICANTE_DEBUG=1` (valores que cuenta como activado: `1`/`true`; cualquier otro = apagado): líneas de diagnóstico **solo a stderr** (nunca en stdout), con el criterio que ya usa `internal/output.Warnf`; cubrir al menos los puntos útiles de verdad (p. ej. resolución de rutas/config, peticiones HTTP del cliente, decisiones de caché/fixtures) sin ensuciar la salida normal ni los tests existentes; actualizar `docs/cli-spec.md` (quitar `ALICANTE_DEBUG` de pendientes y documentarlo) y su golden si aplica; tests que capturen stdout y stderr con la variable puesta y sin ella (stdout idéntico, stderr con/sin líneas) · commit: (pendiente)
- T3 · S2, S3, S4, S6 · escritor `gentle-ai-worker` · vigilancias: activar `ecopoint` (quitar `Pending: "DIA-01"` y registrar la sonda real con datos de `internal/source/eco` vía `internal/app`, **anteponiendo la entrada `resumen`** al frente del listado como exige el motor, y con las entradas ordenadas de forma que el ancla `entries[0]` sea estable y significativa según el patrón de las vigilancias ya activas; tests con fixtures de `testdata/`, sin red). Para `water`: la fuente no publica listado de cortes (S6, DIA-04 es handoff), así que no se inventa sonda; se quita el `Pending: "DIA-04"` que nombra una tarea ya hecha y se documenta con honestidad en `kind.go` y en `docs/feature-map.md` que `water` no tiene sonda porque la fuente no publica datos, con el enlace/teléfono de handoff; si el motor lo requiere, dejar el tipo declarado con esa nota sin activarlo · commit: (pendiente)
- T4 · S1–S8 · escritor `gentle-ai-worker` · `docs/feature-map.md` al día en lo tocado (vigilancias, `ALICANTE_DEBUG` si figura); `gofmt`/`go vet`/`staticcheck`/`go test` de los paquetes tocados (`internal/app`, `internal/cli`, `internal/watch`, `internal/output`, `internal/archtest`), `bash scripts/lint_comments.sh`, `bash scripts/scan_pii.sh`, `make golden` si cambia alguna salida; comprobar que el directorio real de datos del dueño no se toca al correr los tests; Log con la evidencia · commit: (pendiente)

## Log

L1 (orden del dueño, 2026-12-18, verbatim):
> vale pues empieza por el 1

L2 (contexto del punto 2 de la lista que fijó el dueño): la deuda enumerada era «`TestZbe*` en `internal/app` toca/crea el directorio real de datos (pre-existente en `dev`); `ALICANTE_DEBUG` no implementado aunque AGENTS.md lo cita; `ecopoint`/`water` siguen `Pending` en vigilancias; falta TRAMITA-07 (vista TUI de la sesión de tramitar)». TRAMITA-07 queda fuera de esta tarea.

L3 (decisión técnica del agente, 2026-12-18): `ALICANTE_DEBUG=1` activa diagnóstico a stderr en el proceso (sin flag nuevo: AGENTS §2 solo cita la variable); con la variable apagada la salida es byte a byte la de hoy. `water` no recibe sonda inventada: la fuente no publica cortes (S6), así que el tipo queda documentado como sin sonda y la persona tiene el handoff; `ecopoint` sí se activa con la entrada `resumen` al frente (S4).

L4 (escritor `gentle-ai-worker`, 2026-12-18 · evidencia observada, no supuesta):

- **T1 (S7) · TestZbe* aislado.** RED observado: con el código de base, `go test ./internal/app/ -run TestZbe -count=1` movió el mtime de `%APPDATA%/alicante-cli/alicante.db-shm` (10:45:19.161 → 11:10:25.858): `Zbe` → `a.localIndex()` → `config.ResolvePaths(nil)` + `EnsureDirs` + `store.Open` contra la base real del dueño, porque los tests construían `&App{zbe: s, now: fixedClock()}` sin índice inyectado. GREEN: `newZbeStubApp` inyecta ahora un `fakeRegsIndex` vacío cuando el test no pasa uno (el patrón de `regs_show_usecase_test.go`; `doctor_test`/`places_test` aíslan igual con temporales o inyección); repetido el mismo comando, los mtimes del directorio real no cambian. Auditoría del resto de `internal/app`: los tests que abren tienda (doctor, jobs, watch, places, street, sports, tramitar-sesiones) ya aislaban con `XDG_DATA_HOME`/`t.TempDir()` o inyectaban índice/tienda; `zbe_test.go` era el único agujero. Prueba final: mtime de `%APPDATA%/alicante-cli` antes y después de `go test ./internal/app/ -count=1` completo — idénticos (`C:\Users\alber\AppData\Roaming/alicante-cli 2026-12-18 11:21:04.989605400 +0100`, `alicante.db 2026-12-13 19:12:14.574663000 +0100`, `config.toml 2026-12-17 15:47:35.386680700 +0100`; sin `-shm`/`-wal` creados), `diff` vacío.
- **T2 (S1, S5, S8) · ALICANTE_DEBUG.** Implementado en `internal/output/debug.go`: `DebugEnabled` cuenta como activado solo `1` y `true` (sin distinguir mayúsculas; `0`, `false`, `yes`, `2`, vacío o sin poner = apagado); `Debugf` escribe solo a stderr con el prefijo `debug: ` y `DebugfTo(w, …)` para quien posee su stderr (`cli.Main`). Puntos cableados (los que nombran L3 del dueño): arranque del proceso en `cli.Main` (versión y argv), resolución de la ruta de la base local en `app.localIndex` y `app.watchState` (`internal/app/regs_index.go`, `internal/app/watch.go`), y decisiones del cliente HTTP en `internal/httpx/httpx.go`: servicio de caché dentro de TTL, decisión de `--offline` (sirve/no tiene nada), petición guardada en caché, inicio de cada intento (método + URL recortada), HTTP status y duración por intento. Las URLs van por `redactedURL` (sin userinfo, `documentoIdentidad`/`documento` enmascarados); cuerpo y cabeceras nunca. RED observado: `TestMainDebugStderrNeverStdout` falló la primera vez (`stderr with the variable on is empty`) porque `Debugf` escribía al stderr del proceso y no al stream que `Main` recibe; con `DebugfTo` quedó verde. GREEN observado: `TestMainDebugStderrNeverStdout` (stdout idéntico byte a byte con la variable puesta y sin ella, stderr con/sin líneas), `TestDebugEnabledParsesTheVariable`, `TestDebugfWritesStderrOnlyWhenEnabled`, `TestDebugfAddsTheNewline` (internal/output), `TestFetchDebugLinesForRequestAndCache`, `TestFetchDebugOfflineDecision`, `TestFetchWithoutDebugWritesNothing` (internal/httpx). Sin la variable, el paquete httpx completo y toda la suite siguen en verde (las líneas desaparecen, no hay ni un byte extra). Documentación: `docs/cli-spec.md` §3 gana la fila `ALICANTE_DEBUG` en la tabla de variables de entorno y se quita del «Pendiente» de §3 y de la lista final de §9; no hay golden de este documento, ninguna salida comprobada cambia.
- **T3 (S2, S3, S4, S6) · vigilancias.** `internal/watch/kind.go`: `ecopoint` pierde `Pending: "DIA-01"` y `water` pierde `Pending: "DIA-04"` (tarea hecha); `water` gana un campo `Note` con la nota honesta («la concesionaria no publica una lista de cortes: la página es solo handoff (mapa y teléfono, DIA-04)»), un nuevo acceso `PendingNote` y una respuesta cerrada nueva en `internal/watch/errors.go` (`noteSource`, mismo tipo de uso, código 2) que el motor (`internal/watch/engine.go`) responde antes del error de composición: `watch run water` no consulta nada y lo dice, sin sonda inventada (S6). Sonda real de `ecopoint` en `internal/app/watch.go`: lee por el caso de uso `Recycling` (fuente `internal/source/eco`), una entrada por localización publicada (id derivado, frase de horario como estado, par P-07 con la URL municipal), asunto plegado sobre el nombre de la localización, y **la entrada `resumen` al frente** (tamaño + hash del conjunto filtrado, `sportsWithDigest`) porque el motor compara solo `entries[0]` (S4, patrón obligatorio de las sondas ya activas); el calendario semanal de la concesionaria es un PDF imagen y NO se vigila ni se inventa día ni horario. RED/GREEN observados: `TestRunPendingSourceNamesTask` (internal/watch) falló en el estado intermedio (ecopoint servido sin sonda → error de composición) y quedó verde con la tabla final; `TestGoldenWatchListText` falló al cambiar el sufijo de `water` y se regeneró (`go test ./internal/cli/ -run TestGoldenWatchListText -update`): la fila del golden pasa a `Tipo: water · sin sonda (…) · Periodo: cada 6h0m0s`. Nuevos tests: `TestPendingNotes` (internal/watch), `TestWatchEcopointProbeAnswersTheLocationsAndTheDigest` y `TestWatchEcopointRunDeliversWhenTheScheduleMoves` (internal/app: ancla `resumen`, filtrado plegado y entrega del evento cuando el horario se mueve, con stub de la página, sin red), `TestWatchRunEcopointProbesTheMunicipalPage` (internal/cli, punta a punta contra `testdata/eco/ecoparque-y-ecopuntos.html` en loopback: primera ejecución guarda la referencia sin avisar, segunda entrega tras mover el horario) y `TestWatchRunWaterAnswersItsNote` (texto y `--json`, usage/2). El texto de ayuda de `watch` (`internal/cli/watch.go`) describe las dos filas nuevas; no hay golden de la ayuda larga, solo del listado (regenerado).
- **T4 (S1–S8) · verificación.** `gofmt -l internal/` vacío (tras `gofmt -w` de los paquetes tocados); `go vet ./internal/app/ ./internal/cli/ ./internal/watch/ ./internal/output/ ./internal/httpx/ ./internal/archtest/` limpio (exit 0); `staticcheck` sobre los cinco paquetes limpio (exit 0); `go test ./internal/app/... ./internal/cli/... ./internal/watch/... ./internal/output/... ./internal/archtest/... -count=1` todo `ok` (cli 39.4 s incluido); `make golden` en verde (única diferencia de golden: la fila de `water` ya descrita); `bash scripts/lint_comments.sh` → OK; `bash scripts/scan_pii.sh` → OK; `make build` deja `bin/alicante.exe`. Prueba manual del binario con directorios temporales (`XDG_DATA_HOME`/`XDG_CONFIG_HOME` en `mktemp -d`, sin red): `ALICANTE_DEBUG=1 bin/alicante recycling --offline --json` sale 6, stdout solo el sobre de error `source_unavailable`, stderr con `debug: alicante 0.1.0: argv [recycling --offline --json]` y `debug: httpx: GET https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos: modo sin red: la caché no tiene nada que servir`; sin la variable, el mismo comando deja el stdout byte a byte idéntico (`diff` vacío) y el stderr a 0 bytes.
- Cobertura de specs: S1 (log a stderr, nunca stdout), S5 (fila de cli-spec actualizada, pendiente retirado), S8 (stdout/diagnóstico separados, tests que capturan ambos flujos, sin red en ningún test nuevo), S2 (las calles de `water`/`ecopoint` solo en config 0600: nada nuevo guarda la sonda, solo lee), S3 (los tipos de la tabla 5.3 con su intervalo mínimo intacto), S4 (ancla `resumen` al frente en `ecopoint`, patrón de las sondas ya activas), S6 (ninguna sonda inventada para `water`; nota honesta con el handoff y DIA-04). `docs/feature-map.md` actualizado en las filas `watch`, `recycling` y `water`.
