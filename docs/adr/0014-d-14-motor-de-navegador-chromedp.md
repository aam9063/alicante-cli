# D-14 · Motor de navegador: chromedp

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»).

## Contexto

Tramitar (D-07) y las vistas de la sede necesitan un navegador real. La
alternativa `playwright-go` obliga a descargar su driver y navegadores propios,
lo que rompe el objetivo de un único binario Go. SPIKE-10
(`docs/ARRANQUE.md` §15) es la prueba de campo de chromedp contra Chrome local,
CDP remoto y Browserbase.

## Decisión

chromedp (Go puro, un binario). Alternativa: `playwright-go`, que necesita
descargar su driver y navegadores; solo si SPIKE-10 encuentra algo que chromedp
no hace.

## Consecuencias

- `go.mod` declara `github.com/chromedp/chromedp` y todo uso vive en
  `internal/browser` (`browser.go`, `act.go`, `read.go`): `internal/archtest`
  (`rules.go`) impone que solo `internal/browser` importe chromedp y que
  `internal/tramitar` siga siendo puro (sin navegador ni red).
- `internal/cli/do.go` lleva el comando `procedures do` y no habla con Chrome
  directamente: pasa por el caso de uso y la política de `internal/tramitar`.
- La verificación punta a punta es `make browser-e2e` (Chrome headless contra la
  sede falsa de `testdata/tramitar/`, build tag `browser`).
- La reabertura de la decisión exige un informe de SPIKE-10 que nombre lo que
  chromedp no hace; no se cambia por preferencia.
