# MCP-01 · servidor stdio con las herramientas de la sección 9

Rama: `al/mcp-01` · Ola 8 de ARRANQUE §15

## Specs

**S1.** ARRANQUE §9, verbatim: «`alicante mcp` arranca un servidor stdio. Herramientas **solo de lectura**: `appointments_services`, `appointments_slots`, `appointments_next`, `appointment_show`, `procedures_search`, `procedure_show`, `access_link`, `notices_list`, `regs_list`, `regs_search`, `reg_show`, `regs_drafts`, `urban_regs_search`, `jobs_list`, `job_show`, `bulletin_list`, `council_next`, `council_show`, `contracts_list`, `grants_list`, `budget_show`, `taxes_calendar`, `holidays`, `deadline_compute`, `news`, `events`, `transit_arrivals` (Ola 6), `air`, `beaches`, `doctor`.»

**S2.** ARRANQUE §9, verbatim: «Cada herramienta de lectura declara `readOnlyHint: true`. Un test recorre el registro y falla si, sin `--allow-tramitar`, aparece alguna herramienta mutante (`Mutating` flag, como en tus otros proyectos), y otro comprueba que con el flag solo aparecen las de tramitar y nunca las de cita.»

**S3.** ARRANQUE §9, verbatim: «`appointments_book` y `appointments_cancel` **no** existen en MCP en la v1 (D-05). El agente da el comando de CLI a la persona o lo ejecuta solo si su propio harness pide confirmación humana.»

**S4.** ARRANQUE §9, verbatim: «`search` (buscador universal) es una herramienta más de lectura.»

**S5.** ARRANQUE §9, verbatim: «**Tramitar en MCP, solo con `alicante mcp --allow-tramitar`** (D-16). Sin el flag, ninguna de estas herramientas se registra.» Las herramientas de `tramitar` pertenecen a su propia tarea (MCP-04) y las de cita **no se registran nunca**: esta tarea no implementa ninguna.

**S6.** **Solo se registra la herramienta cuyo caso de uso existe hoy.** De la lista de §9 faltan, porque su tarea está pendiente: `grants_list` (SUBV-01), `transit_arrivals`, `air` y `beaches` (Ola 6). No se registran herramientas que devolverían «no implementado»: un agente que llama a una herramienta tiene que recibir datos o un error honesto de la fuente, no un aviso de tarea pendiente. El Feature Map dice cuáles hay y cuáles esperan.

**S7.** AGENTS.md §5.1, restricciones duras que esta tarea toca, verbatim: «`cli`, `mcp` y `tui` solo hablan con `internal/app`»; «Sin `--allow-tramitar`, ninguna herramienta MCP es mutante (todas `readOnlyHint: true`); con él, solo aparecen las de tramitar; `book`/`cancel` de cita no se registran nunca»; «stdout solo lleva el resultado; diagnóstico a stderr». **Ojo**: con un servidor stdio, `stdout` es el canal del protocolo: ni un `fmt.Print` de diagnóstico puede ir ahí. La `m` de `mcp` no imprime el índice ni el banner.

**S8.** ARRANQUE §9, verbatim: «Transporte HTTP copiado de trafico-cli (loopback por defecto, token fuera de loopback). Con `--http`, `--allow-tramitar` exige además `--token`.» y «Resources: `alicante://regs/<id>` …» y «Prompts: …». **Esta tarea es solo stdio**: HTTP es MCP-03, resources y prompts son MCP-02.

**S9.** El transporte es el **SDK oficial de MCP para Go**, que está en el stack de §4 («MCP Go SDK oficial (stdio y HTTP)»). Si hay que añadirlo a `go.mod`, se añade y se dice en el informe con su versión; no se implementa el protocolo a mano.

**S10.** AGENTS.md §3, verbatim: «todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP, pantalla de TUI o fuente **actualiza el Feature Map en el mismo PR**». Informe de review en `odd/reviews/MCP-01.md`.

## Tasks

| ID | Specs | Qué | Ruta |
|---|---|---|---|
| T1 | S2, S5, S7, S9 | Paquete `internal/mcp`: registro de herramientas con su `readOnlyHint`/`Mutating`, servidor stdio sobre el SDK, y la salvaguarda de `--allow-tramitar` (sin él, ninguna mutante; `book`/`cancel` nunca) | `internal/mcp/` |
| T2 | S1, S6 | Adaptadores de las herramientas de lectura que existen hoy, hablando **solo** con `internal/app` y devolviendo el contrato JSON de cada comando | `internal/mcp/` |
| T3 | S7 | Cuerpo real de `alicante mcp`: `--allow-tramitar` rechazado hasta MCP-04, stdout limpio (el protocolo), diagnóstico a stderr | `internal/cli/` |
| T4 | S2, S6, S10 | Los dos tests del registro (el de mutantes y el de cita) y la fila del Feature Map con la lista de herramientas y las que esperan | `internal/mcp/`, `docs/feature-map.md` |

## Log

- **L1** (petición del humano, verbatim): «Continúa alicante-cli siguiendo la hoja de ruta. [...] Sigue con TUI-01 y las olas 4–6 más MCP-01; task → verificación con el binario → odd/reviews/<ID>.md → PR a dev → merge cuando el CI esté verde. No pares, no preguntes.»
- **L2** (estado al abrir la tarea, `dev` = 339beaa): ola 4 cerrada, ola 5 con CONT-01, TRIB-01 y TRIB-02 hechos, y el gate `check_pdf_engine.sh` en `check.sh`. `mcp` sigue como stub; `internal/mcp` no existe, y `internal/archtest/rules.go` tiene un `TODO(MCP-01)` que manda poner esos tests en `internal/mcp/registry_test.go`.
- **L3** (por qué esta tarea ahora): no necesita ninguna fuente externa. Las que quedan de la ola 5 y la ola 6 dependen de fuentes que hoy no se pueden leer (portal de datos abierto caído, SPIKE-07 sin documento, BDNS sin captura).
- **L4** (decisión de wiring, resuelta por el humano): el cuerpo de `mcp` no puede importar `internal/mcp` (§5.1 lo impone `internal/archtest`, igual que cli↔tui). El humano aprobó la vía A: el gancho `cli.RunMCP` (la forma del `RunTUI` que ya existe) se instala en `cmd/alicante/main.go`, que entra en las superficies de edición solo para esto. El gancho lleva `(version, []app.SearchCommand, stdin, stdout, stderr)` para que la herramienta `search` case comandos como lo hace la CLI. Si el gancho no está, el cuerpo responde un error interno (§6.3, código 1) en vez de hacer panic. `internal/archtest/rules.go` solo cambia en el TODO(MCP-01), nunca en la regla.
- **L5** (elección de `--allow-tramitar`): el flag se registra y se rechaza con un error de uso que nombra MCP-04 (código 2, sobre de §6.3 en texto y en --json). Se eligió registrar y rechazar, y no omitir el flag, porque un flag del contrato de §9 que se ignorara en silencio enseñaría menos al agente que el rechazo con la tarea nombrada (§5.2); cuando MCP-04 aterrice, el check se convierte en el wiring de D-16.
- **L6** (herramientas registradas y omitidas): registradas las 26 de lectura cuyo caso de uso existe hoy (lista en docs/feature-map.md#mcp). Omitidas: `grants_list` (SUBV-01), `transit_arrivals`, `air` y `beaches` (Ola 6) y `doctor` (sin caso de uso en internal/app) — S6: ninguna herramienta responde «no implementado». `regs sync` no es herramienta: escribe el índice local, y el registro solo admite lectura.
