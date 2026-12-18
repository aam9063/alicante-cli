# D-05 · Reservar cita desde MCP: no en la v1

## Estado

**Superada por decisión del dueño 2026-12-18** (ver [ADR 0023](0023-d-23-paridad-cli-mcp-con-elicitation.md) y `odd/tasks/MCP-05-paridad.md` S1). El texto de abajo se conserva como historia de la decisión original; `docs/ARRANQUE.md` no se edita.

## Contexto

El servidor MCP lo consume un agente. Delegar en el agente una escritura frente
al servidor de citas (reservar o anular) sin una persona en el bucle rompe la
salvaguarda de confirmación humana. `docs/ARRANQUE.md` §9 lo fija: el agente da
el comando de CLI a la persona o lo ejecuta solo si su propio harness pide
confirmación humana.

## Decisión

No en la v1.

## Consecuencias

- (Histórico, superado el 2026-12-18) `appointments_book` y
  `appointments_cancel` no existían como herramientas MCP.
- Desde MCP-05 (decisión del dueño 2026-12-18) sí existen, siempre registradas,
  marcadas `destructiveHint` y con elicitation obligatoria: nunca aceptan un
  `confirm` del agente, piden el sí de la persona con el resumen (gestión,
  fecha, hora, oficina y documento enmascarado) y sin soporte de elicitation
  responden `confirmation_required` (2) con el comando exacto de la CLI. Tras
  el sí ejecutan el mismo caso de uso de `internal/app` que la CLI, una sola
  petición y sin reintentos. Ver `internal/mcp/tools_cita_write.go`,
  `internal/mcp/registry_test.go` y `docs/mcp.md`.
- La escritura de citas de la CLI sigue viviendo en `appointments` (alias
  `cita`) con `--confirm` tras el «sí» de la persona (AGENTS.md §5.1;
  `internal/cli/appointments.go`).
