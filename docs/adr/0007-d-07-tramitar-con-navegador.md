# D-07 · Modo tramitar con navegador: sí, con las salvaguardas de 5.5 como código

## Estado

Aceptada (tabla de decisiones de `docs/ARRANQUE.md` §16 «Decisiones abiertas»;
decidida el 10-12-2026, Ola 2B).

## Contexto

Algunos trámites solo se pueden hacer identificado en la sede (`w2.alicante.es/
ciudadano/`), con Cl@ve o certificado. La persona se identifica y firma ella
misma; el programa solo rellena y pulsa bajo confirmación explícita. Las
salvaguardas del ARRANQUE §5.5 (no leer ni escribir ni capturar en dominios de
identificación, no tocar campos de contraseña/PIN/OTP, presentar con código 2
sin `--confirm`, parar en `outside`) se piden «como código».

## Decisión

**Sí (decidido el 10-12-2026)**, Ola 2B, con las salvaguardas de 5.5 como código.

## Consecuencias

- La política vive en `internal/tramitar/policy.go` y la fija la tabla de casos
  de `internal/tramitar/policy_test.go` (castellano y valenciano).
- `internal/tramitar` es puro (sin navegador ni red; lo comprueba
  `internal/archtest`); el navegador está aislado en `internal/browser` (D-14).
- El comando es `procedures do` (D-17) en `internal/cli/do.go`; el catálogo de
  trámites con sus dominios y fases está en
  `internal/tramitar/catalog/catalog.go` (el empadronamiento será el primer
  trámite certificado cuando el propietario lo recorra, pendiente de SPIKE-09 y
  TRAMITA-05).
- Solo se añade un trámite al catálogo después de que el propietario lo haya
  recorrido de verdad (AGENTS.md §5.2); nunca se añade una excepción a la
  política para que un trámite «pase».
- La verificación punta a punta es `make browser-e2e` (Chrome headless contra la
  sede falsa de `testdata/tramitar/`, build tag `browser`) y la política sin
  navegador con `go test ./internal/tramitar/...`.
