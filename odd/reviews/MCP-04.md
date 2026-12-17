# MCP-04 · review

Las herramientas de tramitar en el servidor MCP tras `--allow-tramitar`: el
registro con opción (`tramitar_plan`, `tramitar_status` y `tramitar_shot` de
lectura; `tramitar_start`, `tramitar_fill` y `tramitar_click` `Mutating` →
`destructiveHint: true`), la elicitation de MCP para presentar (sin
`confirm` del agente), la exigencia de `--token` con `--http` y la conexión de
la flag en la raíz de composición. Rama `al/mcp-04`, worktree
`alicante-cli-wt/mcp-04`, ola 8, cierre de la Ola 2B + MCP-04 que pidió el
dueño. Commits `232382a` (tarea), `06d44ac` (ronda de correcciones) y el del
informe.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario construido y sondas stdio `tools/list` con
`XDG_DATA_HOME` temporal. Dos rondas.

## Veredicto

**Aprobado tras dos rondas de correcciones. Listo para mergear.** La primera
ronda verificó con el binario el contrato completo: sin la flag 53 herramientas,
ninguna de tramitar y todas `readOnlyHint: true`; con `--allow-tramitar`
exactamente las seis de tramitar (`plan/status/shot` de lectura;
`start/fill/click` con `destructiveHint: true`), nunca las de cita; el agente no
puede presentar sin confirmación humana (el `confirm` del agente se rechaza como
argumento desconocido antes de tocar la sesión; la elicitation va en dos pasadas:
primera sin pulsar, `input_required` con la captura y el resumen, y solo un
«acepto» pulsa una vez; declinar o un cliente sin elicitation → 
`confirmation_required` (2) con el comando de la CLI; botón de firma → 
`signature_button` (2) y jamás se pulsa; `tramitar_fill` rechaza campos
prohibidos → `forbidden_field` (2)); sin lógica de la política en
`internal/mcp` (todo delega en `internal/app`); nunca se filtra la URL de
conexión; `--http --allow-tramitar` sin `--token` → `usage` (2) antes de abrir
socket; `scripts/check.sh` en verde. La ronda de correcciones cerró los seis
hallazgos bajos/nits (registro de elicitaciones pendientes one-shot con token de
`crypto/rand`, instrucciones del servidor según el registro, lista real de 53
tools en el Feature Map, tests con `XDG_DATA_HOME` temporal, Log al día y mensaje
de elicitación sin el `--confirm` de CLI). La re-judgment verificó los seis como
cerrados y con test; tres residuales nuevos no bloquean: JD-A-R2-001 (LOW: sobre
HTTP sin estado, un reintento de elicitación llega en otra sesión efímera y la
primera pasada se repite; es fail-safe —nunca pulsa sin la respuesta aceptada—,
pero la elicitación de presentar no se puede completar por HTTP; seguimiento),
JD-A-R2-002 (NIT: un reintento con argumentos inválidos consume la elicitación
pendiente y obliga a preguntar otra vez) y JD-A-R2-003 (NIT: el comando de CLI
que sugiere el mensaje lleva el texto del botón sin comillas; con espacios hay
que entrecomillarlo).

Verificación tras la ronda: `gofmt -l` limpio, `go vet` y `staticcheck` limpios
en `internal/mcp`, `internal/cli`, `internal/app`; `go test` de
mcp/cli/app/archtest en verde; `scripts/lint_comments.sh` y `scripts/scan_pii.sh`
OK; `bash scripts/check.sh > check.log 2>&1; echo EXIT=$?` → **EXIT=0** (9m 8s;
`check.log` no entra en el PR). Sondeo stdio con el binario: 53 tools sin flag,
59 con flag (53 + 6), instrucciones «solo lectura» sin flag y con las de tramitar
y la elicitation con flag. El catálogo sigue vacío: `tramitar_plan`/`start`
responden `not_found` (4) honesto hasta TRAMITA-05/DEP-08.

## Hallazgos

### Ronda 1

- **JD-A-001 · bajo · `internal/mcp/tools_tramitar_test.go`.**
  `TestTramitarStatusOfAnUnknownSessionIsNotFound` resolvía el directorio de
  datos real del dueño al no fijar `XDG_DATA_HOME`. *Corregido:* los 16 tests de
  tools de tramitar fijan `XDG_DATA_HOME` temporal (y
  `TestInitializeInstructionsMatchTheRegistry` también).

- **JD-A-002 · bajo · `internal/mcp/tools_tramitar.go` + `server.go`.**
  Un cliente que mandaba `input_responses` en una primera llamada pulsaba un
  botón que presenta sin que el servidor hubiera emitido ninguna elicitación, y
  un reintento duplicado podía pulsar dos veces. *Corregido:* registro de
  elicitaciones pendientes por sesión con token de estado de `crypto/rand`,
  one-shot (se borra bajo mutex antes de ejecutar) y TTL de 15 min con purga;
  solo se honran respuestas contra una entrada pendiente que case; una primera
  llamada con `input_responses` y un reintento repetido se sirven como primera
  pasada y no pulsan nada. Tests: primera con respuestas forjadas, reintento
  aceptado que pulsa una sola vez, unidad del registro (one-shot, forjadas,
  ajenas, vacías, caducadas).

- **JD-A-003 · bajo · `internal/mcp/server.go`.** Las instrucciones de
  `initialize` decían «solo lectura» siempre. *Corregido:* derivadas del
  registro; test `TestInitializeInstructionsMatchTheRegistry` y sondeo vivo.

- **JD-A-004 · bajo · `docs/feature-map.md` (fila `mcp`).** Decía 28
  herramientas de lectura cuando el registro sirve 53. *Corregido:* regenerada
  la lista exacta de las 53 (más las 6 de tramitar con la flag), comprobada
  contra `tools/list` del binario.

- **JD-A-005 · nit · `odd/tasks/MCP-04-allow-tramitar.md`.** El Log L3 daba la
  conexión de `cmd/alicante/main.go` por pendiente aunque estaba en el commit.
  *Corregido:* L3 lo registra como hecho en `232382a` y L4 añade la evidencia de
  la ronda.

- **JD-A-006 · nit · mensaje de elicitación.** El mensaje de la política
  («repite con `--confirm`») es de CLI y el `tramitar_click` de MCP no tiene
  `confirm`. *Corregido:* el mensaje de elicitación lo compone la capa de MCP
  sin esa cláusula, nombrando la captura, el «sí» y la alternativa real de la
  CLI; pinned en el test de aceptación.

### Ronda 2 (re-judgment)

- **JD-A-001 a JD-A-006:** los seis verificados como cerrados y con test.
  Residuales nuevos no bloqueantes: JD-A-R2-001 (LOW, HTTP sin estado: la
  elicitación de presentar no se puede completar por HTTP porque el reintento
  cae en otra sesión efímera; fail-safe, nunca pulsa sin la respuesta aceptada;
  seguimiento), JD-A-R2-002 (NIT, reintento con argumentos inválidos consume la
  elicitación pendiente) y JD-A-R2-003 (NIT, el comando de CLI del mensaje no
  entrecomilla el texto del botón).
