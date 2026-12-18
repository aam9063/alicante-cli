# D-16 · Tramitar en MCP: solo con `--allow-tramitar` y elicitation para presentar

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

Un agente no debe poder iniciar escrituras en la sede por defecto. La
salvaguarda de AGENTS.md §5.1 pide que sin el flag ninguna herramienta MCP sea
mutante, que `tramitar_click` que presenta pida confirmación a la persona por
elicitation y que no acepte un `confirm` del agente.

## Decisión

Solo con `--allow-tramitar` y elicitation para presentar; nunca por defecto.

## Consecuencias

- `internal/mcp/registry.go` registra las herramientas de tramitar solo con la
  opción `WithAllowTramitar` (MCP-04): sin el flag, una herramienta mutante
  devuelve el error «mutating tool … refused without --allow-tramitar».
- Con el flag: `tramitar_plan`, `tramitar_status` y `tramitar_shot` van de
  lectura; `tramitar_start`, `tramitar_fill` y `tramitar_click` van marcadas
  `destructiveHint: true` (`internal/mcp/tools_tramitar.go`).
- `tramitar_click` sobre un botón que presenta no acepta un `confirm` del
  agente: pide confirmación a la persona por elicitation de MCP
  (`internal/mcp/elicitation.go`); si el cliente no soporta elicitation,
  devuelve `confirmation_required` y el agente tiene que pedirle a la persona
  que ejecute el `click --confirm` en la CLI.
- Las salvaguardas de ARRANQUE §5.5 son las mismas en MCP; las fija
  `internal/mcp/registry_test.go` junto a la política de `internal/tramitar`.
- En transporte HTTP (D-11), `--allow-tramitar` exige además `--token`.
