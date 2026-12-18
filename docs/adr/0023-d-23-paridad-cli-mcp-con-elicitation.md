# D-23 · Paridad total CLI ↔ MCP, también escrituras de cita y vigilancias, con elicitation

## Estado

Aceptada por decisión del dueño del 2026-12-18 (MCP-05). Supera a
[D-05](0005-d-05-reserva-de-cita-fuera-de-mcp.md); D-16 sigue vigente para
tramitar.

## Contexto

El dueño pidió que MCP «tenga lo mismo que la CLI y vayan de la mano al mismo
ritmo», y eligió la opción «Paridad total, también escrituras de cita y
watch». Hasta MCP-05 faltaban seis familias de lectura (subvenciones, aire,
TRAM, bolsas, reciclaje y farmacias) y las vigilancias; D-05 prohibía las
escrituras de cita en MCP y una restricción dura de AGENTS.md §5.1 fijaba que
sin `--allow-tramitar` ninguna herramienta MCP fuese mutante.

## Decisión

MCP sirve las mismas familias que la CLI, con las salvaguardas de siempre:

- Las seis familias de lectura que faltaban tienen herramienta de lectura
  (`grants_list`, `air`, `tram_stops`, `tram_arrivals`, `pools_list`,
  `recycling_ecoparks`, `recycling_bulky`, `pharmacies`) y las vigilancias
  tienen `watch_list` (lectura), `watch_add`, `watch_run` y `watch_remove`.
- `appointments_book` y `appointments_cancel` se registran siempre, marcadas
  `destructiveHint: true`; nunca leen un `confirm` del agente: piden el sí de
  la persona por elicitation de MCP enseñando el resumen (gestión/servicio,
  fecha, hora, oficina y documento enmascarado como lo enmascara la CLI) y,
  tras aceptar, ejecutan el mismo caso de uso de `internal/app` que la CLI
  (una sola petición, sin reintentos). Sin soporte de elicitation responden
  `confirmation_required` (2) con el comando exacto de la CLI.
- La elicitación pendiente se ata a la operación elicitada con el patrón de
  RES-01: token de estado emitido por el servidor, one-shot, snapshot de los
  argumentos; un reintento forjado o de otra operación no actúa ni consume la
  entrada válida.
- `tramitar_*` sigue solo con `--allow-tramitar` (D-16 no cambia), y su
  `tramitar_click` que presenta mantiene la misma elicitation.
- `watch_add`, `watch_run` y `watch_remove` son mutantes pero no piden
  elicitation donde la CLI no lleva `--confirm`; `watch_remove` declara
  `destructiveHint` y `watch_run` no añade escrituras de red más allá de los
  sinks que la persona configuró al motor.
- Un test de paridad recorre las familias de `internal/cli/commands.go` y falla
  si una familia no tiene herramienta MCP salvo las excepciones documentadas
  (infraestructura local y comandos pendientes sin cuerpo).

## Consecuencias

- `internal/mcp/registry.go` admite sin flag solo las cinco mutantes
  documentadas (`appointments_book`, `appointments_cancel`, `watch_add`,
  `watch_run`, `watch_remove`); el resto de mutantes exige `--allow-tramitar`.
- `appointments_book` y `appointments_cancel` no pueden registrarse sin sus
  manejadores de elicitation y operación.
- `internal/mcp/registry_test.go`, `internal/mcp/parity_test.go` y
  `internal/mcp/tools_cita_write_test.go` fijan la regla, la paridad y los
  casos de elicitation (acepta, declina, sin soporte, `confirm` rechazado,
  token forjado y operación cruzada).
- AGENTS.md §5.1, su línea de «Nunca» en §9, `docs/mcp.md` y
  `docs/feature-map.md` recogen la decisión; `docs/ARRANQUE.md` no se edita y
  el bullet obsoleto de §9/D-05 queda sustituido por este ADR y por el Log de
  MCP-05.
