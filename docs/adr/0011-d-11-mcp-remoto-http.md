# D-11 · MCP remoto: sí, transporte HTTP copiado de trafico-cli

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El servidor MCP stdio sirve a un agente en la misma máquina; un transporte HTTP
permite clientes remotos sin duplicar el registro de herramientas. MCP-03
(`docs/ARRANQUE.md` §15) fija la tarea: copiar el transporte HTTP de trafico-cli.

## Decisión

Sí, copiando el transporte HTTP de trafico-cli (MCP-03).

## Consecuencias

- `alicante mcp` sin `--http` arranca stdio; con `--http` escucha por defecto en
  loopback (`127.0.0.1`, puerto de desarrollo documentado en la ayuda de
  `internal/cli/mcp.go`) y `--http-addr` lo cambia.
- `--token` nunca lo genera el binario: lo aporta la persona por flag o
  `ALICANTE_MCP_TOKEN`; sin token el comando responde con error.
- Con `--http`, `--allow-tramitar` exige además el token: sin él el comando
  responde un error en lugar de abrir escritura sin autenticar.
- El transporte HTTP vive en `internal/mcp/http.go` (con su `http_test.go`);
  `internal/archtest` fija la excepción que permite a `internal/mcp` usar
  `net/http` para este transporte.
- El diagnóstico (logs) va siempre a stderr, nunca al canal del protocolo.
