# TRAMITA-03 · review

`procedures do list` y `procedures do plan ID [--browser none|agent|cli]` (alias
`tramitar lista` / `tramitar plan`): el tipo de trámite y el registro **vacío**
en `internal/tramitar/catalog/`, el caso de uso en `internal/app/` con catálogo
inyectable, los subcomandos en `internal/cli/`, esquemas nuevos y goldens. Rama
`al/tramita-03`, worktree `alicante-cli-wt/tramita-03`, ola 2B. Commits
`177fa80` (tarea) y `aeef8a2` (ronda de correcciones).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario construido (`make build`) y sondas propias. Una
ronda de correcciones.

## Veredicto

**Aprobado tras corregir. Sin defectos materiales.** El juez probó con el
binario: `procedures do list` → lista vacía con `meta.notice` honesto (el
catálogo está vacío por regla hasta el recorrido real del dueño, nada inventado),
`--json` con `data: []`, `--jsonl` sin líneas y salida 0 (§6.1); `plan
empadronamiento --browser cli --json` → `not_found`, código 4, con el mensaje
honesto del catálogo vacío; `--browser nope` → código 2 (stderr; con `--json`,
sobre `usage` en stdout); `--json --jsonl` → 2; alias `tramitar lista`/`tramitar
plan` y `procedures do` a secas → lista; `schema tramitar_list`/`tramitar_plan`
sirven los esquemas nuevos; ningún backtick literal en la salida de texto; los
errores van a stderr y el resultado a stdout. Los tres modos de `plan`
(`none`/`agent`/`cli`) y `auto` responden lo que dice §5.5 sin tocar el
navegador ni embeber ninguna URL de conexión; ningún paso invita a pulsar un
botón de firma ni a presentar sin `--confirm`; `Validate` se aplica en runtime
en `TramitarList` y `TramitarPlan`; `internal/mcp` sin cambios (ninguna
herramienta MCP: eso es MCP-04); `help_test.go` mueve el ejemplo «no
implementado» de `tramitar` a `parking` (un hueco real) sin perder la intención;
`check_feature_map.sh` verificado en offline (51 nombres del índice resuelven
con `--help`). Único hallazgo sustantivo, JD-A-001 (medio, deriva de tests),
corregido con un pin verbatim en `internal/app`; JD-A-002..006 bajos/nits,
corregidos.

Verificación tras la ronda: `gofmt -l` limpio, `go vet` y `staticcheck` limpios,
`go test ./internal/app/... ./internal/cli/... ./internal/tramitar/...
./internal/archtest/... | ./internal/mcp/...` en verde, `go test ./... -run
Golden` en verde sin regenerar goldens, `scripts/lint_comments.sh` y
`scripts/scan_pii.sh` OK, `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?`
→ **EXIT=0**. `check.log` queda en el estado de `dev` y fuera del PR.

## Hallazgos

- **JD-A-001 · medio · `internal/cli/do_test.go` / `internal/app/tramitar_test.go`.**
  Las diez frases de salvaguarda y la base de dominios de identificación estaban
  copiadas a mano en el test de CLI mientras el runtime las lee de
  `tramitar.Safeguards()`/`IdentificationDomains()`, y ningún test comparaba las
  dos: un cambio de redacción en la política habría dejado todo verde con
  goldens que ya no representan la salida real. *Corregido:*
  `TestTramitarPlanRulesAreTheSafeguardsVerbatim` fija en `internal/app` que
  `Plan.Rules` es exactamente `tramitar.Safeguards()` (elemento a elemento, en
  orden) en los tres modos y que los dominios de identificación del plan `agent`
  llevan `tramitar.IdentificationDomains()` en orden; la copia de `internal/cli`
  queda solo para el test de esquema (la capa no puede importar
  `internal/tramitar`) y su comentario lo dice.

- **JD-A-002 · bajo · `internal/tramitar/catalog/catalog_test.go`.**
  `TestLookupMatchesWholeIDOnly` era vacío sobre el registro siempre vacío (todo
  devuelve `false` pase lo que pase). *Corregido:* la comparación se extrae a
  `lookupIn(entries []Entry, id string)` (que `Lookup` llama con `All()`) y el
  test la ejerce sobre una tabla construida a mano: id exacto encontrado, prefijo
  no encontrado, distinta caja no encontrada, id vacío no encontrado.

- **JD-A-003 · bajo · `internal/app/tramitar.go` (`handoffOf`).**
  El `handoff` fijaba `methods [clave, certificate]` y `alternatives` vacío para
  todo trámite futuro, sin campo en `Entry` para corregirlo tras el recorrido.
  *Corregido:* `Entry.Methods []string` (valores `clave`/`certificate`) y
  `Entry.Alternatives []Alternative{Method, URL}` opcionales, validados en
  `Validate`; `handoffOf` usa los del trámite si vienen y si no el valor por
  defecto, y convierte las alternativas a la forma de §6.4; tests de los dos
  caminos.

- **JD-A-004 · nit · `internal/app/tramitar.go`.** Bloque `if mode == ""`
  duplicado e inalcanzable. *Corregido:* eliminado.

- **JD-A-005 · nit · `internal/app/tramitar.go`.** Los dominios de
  identificación (base de la política + extras del trámite) se concatenaban sin
  deduplicar. *Corregido:* dedup conservando el orden de primera aparición, con
  test.

- **JD-A-006 · nit · `docs/feature-map.md` (fila `do`, línea «Fuente»).** Decía
  `SRC-BPM · bpm.alicante.es/...` aunque `list`/`plan` sirven hoy del catálogo
  local y no contactan con bpm. *Corregido:* la línea anota que hoy el catálogo
  es local (sin contacto con bpm hasta las sesiones de TRAMITA-04), conservando
  la referencia legal a SRC-BPM.
