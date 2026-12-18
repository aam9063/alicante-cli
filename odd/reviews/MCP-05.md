# MCP-05 · review

Paridad total CLI ↔ MCP por decisión del dueño (2026-12-18): las herramientas de
lectura que faltaban (`grants_list`, `air`, `tram_stops`, `tram_arrivals`,
`pools_list`, `recycling_ecoparks`, `recycling_bulky`, `pharmacies`), las
vigilancias (`watch_list`, `watch_add`, `watch_run`, `watch_remove`) y las
**escrituras de cita** `appointments_book` y `appointments_cancel` (siempre
registradas, `destructiveHint: true`, nunca leen un `confirm` del agente: piden
el sí de la persona por **elicitation** con el resumen enmascarado y sin
soporte devuelven `confirmation_required` (2) con el comando exacto de la CLI;
la elicitación pendiente va atada a la operación elicitada, incluidos los campos
resueltos del perfil). `tramitar_*` sigue solo con `--allow-tramitar` (D-16). Un
**test de paridad** recorre las familias de la CLI y falla si alguna no tiene su
herramienta MCP salvo las excepciones de infraestructura local documentadas.
Docs: fila nueva de `AGENTS.md` §5.1 (y la línea «Nunca» de §9 coherente),
`docs/mcp.md` reescrito con los recuentos reales (67 herramientas sin flag: 62
de lectura + 5 mutantes; 73 con `--allow-tramitar`), ADR 0005 marcado superado y
ADR 0023 nuevo, Feature Map, README y CHANGELOG. `docs/ARRANQUE.md` y
`docs/legal.md` sin tocar. Rama `al/mcp-05`, worktree `alicante-cli-wt/mcp-05`.
Commits `9334916` (tarea, ya rebasada sobre `dev`), `a9f0d66` (ronda de
correcciones) y el del informe.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario y sondas stdio JSON-RPC propias con
`XDG_DATA_HOME` temporal. Dos rondas (la segunda, de correcciones bajas,
verificada por tests y por el padre, no re-juzgada).

## Veredicto

**Aprobado tras corregir. Listo para mergear.** La revisión verificó con el
binario: `tools/list` sin flags = **67** herramientas (62 `readOnlyHint` + 5
`destructiveHint`: `appointments_book`, `appointments_cancel`, `watch_add`,
`watch_run`, `watch_remove`) y con `--allow-tramitar` = **73** (solo se añaden
las seis de tramitar); `appointments_book` con un `confirm` del agente →
`usage` (2) «Argumento desconocido: «confirm»» y **cero escrituras** (la fuente
ni envía la petición sin confirmación); `mcp --http --allow-tramitar` sin
`--token` → 2 antes de abrir socket; la sintaxis de los comandos de CLI que
ofrece el rechazo coincide con `internal/cli/appointments.go`; el test de
paridad no es tautológico (lee la tabla real `commandSpecs` y mata excepciones
muertas); el seam `WatchRunQuery.Output` no cambia el camino de la CLI. Sin
defectos materiales; los cinco hallazgos fueron bajos/nits y se corrigieron:
el snapshot elicitado incluye los campos resueltos del perfil (si el perfil
cambia entre la vista previa y el reintento, no se escribe: primera pasada
nueva, con test que falla sin el arreglo), `serviceToken` normaliza como la CLI
(`r-a` reserva por MCP igual que por CLI), el test de prompt se renombró, y el
flake conocido de `bolsas`/`TestTaxesCalendarEndToEnd`
(`sameAnswerWithoutFreshness` no limpiaba `retrieved_at` por ítem) queda
arreglado antes de la release. La decisión sobre el CHANGELOG (JD-A-001): el
bullet de MCP-05 se queda en `[0.1.0]` porque la etiqueta `v0.1.0` se crea
**después** de este merge; anotado en el Log L4.

Verificación tras la ronda: `gofmt -l internal/` limpio; `go vet` y `staticcheck`
limpios; `go test ./internal/mcp/... ./internal/cli/... ./internal/app/...
./internal/archtest/... -count=1` en verde; `scripts/lint_comments.sh` y
`scripts/scan_pii.sh` OK; `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?`
→ **EXIT=0** dos veces (10m 27s y la ronda 2). `scripts/check_feature_map.sh`
se cuelga en el entorno del worker igual que en `dev` (lo pasa el gate del
padre). `check.log` fuera del PR.

## Hallazgos

- **JD-A-001 · bajo · `CHANGELOG.md`.** El bullet de MCP-05 quedó en `[0.1.0]`
  y el spec pedía `[Unreleased]`. *Resuelto por decisión:* la etiqueta `v0.1.0`
  se pone después de este merge, así que `0.1.0` contiene MCP-05; anotado en el
  Log L4.

- **JD-A-002 · bajo · `internal/mcp/tools_cita_write.go`.** El snapshot de la
  elicitación hasheaba los argumentos, pero la escritura honrada re-resolvía el
  perfil del disco: un perfil editado entre la vista previa y el reintento
  enviaría datos que la persona no confirmó. *Corregido:* los campos resueltos
  de la persona (los del resumen enmascarado) entran en el snapshot elicitado y
  se re-resuelven en el reintento; si cambiaron, no se escribe y se sirve una
  primera pasada nueva con el resumen actualizado; test del cambio de perfil
  entre vista previa y reintento que falla sin el arreglo.

- **JD-A-003 · nit · `internal/mcp/args.go` (`serviceToken`).** No normalizaba
  como `parseServiceToken` de la CLI (`r-a` fallaba por MCP). *Corregido:*
  `TrimSpace`/`ToUpper` como la CLI, con test.

- **JD-A-004 · nit · `internal/mcp/prompts_test.go`.** Nombre de test obsoleto
  (`…SaysThePersonBooksWithConfirm`). *Corregido:*
  `TestTheCitaPromptSaysTheWritesAskByElicitation`.

- **JD-A-005 · bajo (flake no atribuido, pre-existente) · `internal/cli`.** Un
  fallo aislado de `bolsas` con un `retrieved_at` real por segundo de reloj;
  causa conocida (`sameAnswerWithoutFreshness` no limpiaba la frescura por
  ítem, `odd/errores-y-autocorrecciones.md` §B5). *Corregido:*
  `sameAnswerWithoutFreshness` limpia frescura en todos los niveles del JSON;
  `TestPoolsRowAliasAndFamilyPathPrintTheSame` y `TestTaxesCalendarEndToEnd`
  con `-count=5` en verde.
