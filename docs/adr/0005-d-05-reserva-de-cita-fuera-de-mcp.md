# D-05 · Reservar cita desde MCP: no en la v1

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El servidor MCP lo consume un agente. Delegar en el agente una escritura frente
al servidor de citas (reservar o anular) sin una persona en el bucle rompe la
salvaguarda de confirmación humana. `docs/ARRANQUE.md` §9 lo fija: el agente da
el comando de CLI a la persona o lo ejecuta solo si su propio harness pide
confirmación humana.

## Decisión

No en la v1.

## Consecuencias

- `appointments_book` y `appointments_cancel` no existen como herramientas MCP:
  `internal/mcp/registry.go` las rechaza siempre (no se registran ni sin ni con
  `--allow-tramitar`).
- `internal/mcp/registry_test.go` y `internal/mcp/tools_tramitar_test.go` tienen
  tests que fijan que esos dos nombres nunca aparecen en el registro.
- La escritura de citas vive solo en la CLI: `appointments` (alias `cita`) con
  los subcomandos de reservar y anular, que exigen `--confirm` tras el «sí» de
  la persona (AGENTS.md §5.1; `internal/cli/appointments.go`,
  `internal/cli/appointments_test.go`).
- Las herramientas MCP de citas son de lectura (`readOnlyHint: true`): huecos,
  días y servicios.
