# D-03 · Lenguaje: Go

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

El repositorio ya tiene en Go todo el andamiaje de contrato, vigilancias, MCP y
TUI, heredado del patrón de trafico-cli. Python tiene mejores librerías de PDF,
pero el riesgo real del proyecto (extraer bien el texto de las ordenanzas) se
acota en SPIKE-03 (`docs/spikes/SPIKE-03-normativa.md`) con una salida de
emergencia (`pdftotext` opcional).

## Decisión

Go (8.1). Se reabre solo si SPIKE-03 sale mal.

## Consecuencias

- Todo el código es Go: `cmd/alicante`, `internal/{cli,mcp,tui,app,httpx,
  source/*,model,filter,deadline,pdftext,search,tramitar,browser,store,watch,
  output,errs,config,agentdocs,archtest}`; `go.mod` declara `go 1.26.0`.
- Un solo binario: sin Node ni Playwright; el navegador va dentro vía chromedp
  (D-14).
- Si SPIKE-03 saliera mal en Go puro y `pdftotext` no valiera, D-03 se reabre;
  hasta entonces `internal/pdftext` cubre la extracción de PDF.
- Las verificaciones pasan por el binario y por `make check`
  (gofmt, vet, staticcheck, govulncheck, tests, arquitectura), no por
  herramientas de otro ecosistema.
