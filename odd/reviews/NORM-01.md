# Review NORM-01

Revisión independiente de contexto limpio (agente de verificación distinto del
escritor, solo lectura) sobre `origin/dev...al/norm-01-regs`, más la ronda de
correcciones que el escritor aplicó después y la verificación del parche por el
padre con el binario.

## Alcance

Commits `eaf3564` (firma legal), `dbe4981` (`internal/source/normativa/`),
`44f491a` (`App.Regs`), `11d5692` (cuerpo de la fila `regs`, goldens y Feature
Map), `55ee31c` y `f199734` (documentación y corrección).

Specs revisadas: S1–S9 y tareas T1–T4 de `odd/tasks/NORM-01-regs-list.md`. Todo
se comprueba contra `testdata/normativa/`, capturado por SPIKE-03: ninguna
petición sale a la red.

## Verificación ejecutada

- `go test ./...` → verde, incluido `internal/archtest`.
- `bash scripts/check.sh` → `check: OK` (gofmt, build, vet, staticcheck,
  govulncheck, tests, arquitectura, `lint_comments`, `scan_pii` con su
  self-test, `check_legal`, `check_feature_map`, goldens).
- `go test ./internal/source/normativa/ -v` → 35 tests PASS: portada y cuatro
  áreas comparadas entrada por entrada con los `*.entries.json`, las 15 fichas,
  caché, `--offline`, 2xx que para con `source_changed`, redirección a host
  ajeno y User-Agent.
- Binario contra las capturas en loopback (`ALICANTE_BASE_URL_NORMATIVA`, con
  `charset=utf-8` como el portal):
  - `regs list --json` → 154 normas, `bulletin: null`,
    `unverified_publication: true`, aviso P-05 en `meta.notice`.
  - `--area hacienda` → 42; las 20 áreas suman 212 entradas con duplicados y
    154 ids únicos, que es la unión de S3.
  - Errores de uso con exit 2: `--kind` fuera de catálogo, `--area` fuera de
    catálogo, `--offline`, `--json --jsonl`, `--limit -1`, `--year -5` y, tras
    la corrección, `--since`/`--until`.
  - `source_changed` por el binario: tipo desconocido y fila sin
    `node-normativa-<n>` → exit 7 con el sobre de error en stdout.
- Fila legal `docs/legal.md:43`: celdas coherentes con SPIKE-03 §1 (aviso legal
  del portal, `robots.txt` del 21-04-2023 con `Crawl-delay: 10`, Ley 37/2007
  leída el 2026-12-11) y celda de firma con el consentimiento literal del
  chat.
- Ficheros fuera de la superficie declarada: `internal/app/notices.go` (+3
  líneas: campo, `New()` e import) e `internal/cli/help_test.go` (quitar
  `normativa` de la lista de comandos sin cuerpo). Ambos son el sitio donde
  viven el `App` y la prueba, no una ampliación de alcance.

## Hallazgos

**Bloqueante (corregido).**

1. **`--since` y `--until` se ignoraban en silencio con exit 0.** Reproducido
   con el binario: `regs list --since 2026-01-01 --json` devolvía las 154 normas
   y no decía nada, aunque el `--help` común promete filtrar por fecha. El
   listado no publica fechas (SPIKE-03 §3), así que el no-op silencioso era la
   peor respuesta posible. **Corregido** en `f199734`: ambos son ahora error de
   uso, nombran la causa y la vía que los hará posibles (el PDF de NORM-03);
   `TestRegsRefusesTheDateWindowItCannotApply` lo fija por el binario.

**Advisories (atendidos).**

2. **El parser de ficha buscaba PDFs en toda la página.** No hay ningún PDF
   fuera de los campos de documento y anexos en las 15 capturas, así que no era
   un defecto vivo, pero dependía de una premisa no escrita. Acotarlo por divs
   se probó y se descartó: el marcado real deja la modificación del decreto en
   `field-normativa-anexos` y una heurística de profundidad rompía las capturas.
   **Corregido de otra forma**: un test guarda la premisa
   (`TestCapturedFichasKeepEveryPDFInsideTheDocumentFields`), de modo que un PDF
   suelto en una ficha futura falla en vez de convertirse en documento fantasma.
3. **Ninguna URL por norma en la salida.** Confirmado como decisión correcta
   bajo S6/S9: `Regulation` no tiene campo de URL en ARRANQUE §4 y añadirlo pide
   modelo, esquema y golden en un PR de esquema aparte (AGENTS §6). Queda
   anotado en el Feature Map, en las trampas de `regs`, para que el PR siguiente
   no lo pierda.
4. **Comentario contradictorio** en `RegsQuery.Year` («cero o negativo no
   filtra» junto a «negativo es error»). Reescrito: cero no filtra, negativo es
   error de uso.
5. **La celda «Decisión» de `SRC-NORMA` dice `go` con una condición operativa
   dentro.** Se deja tal cual y se señala al responsable: la condición
   (`Crawl-delay: 10`, una petición por host, caché) está impuesta en código, a
   diferencia de las filas aún `go condicionado` por falta de firma.

## Veredicto

**Aprobada.** S1–S9 cumplidas con evidencia ejecutada; el bloqueante y dos de
las advertencias están corregidos y cubiertos por tests que fallaban antes del
parche; la tercera es una decisión documentada y la cuarta una observación para
el responsable. La suite completa y el gate del repositorio quedan en verde
sobre la cabeza final.

Riesgo del cambio: **item 3** (dos comandos públicos nuevos y su contrato JSON)
e **item 5** (una fila legal firmada por delegación expresa del responsable,
citada en la propia celda y revocable). Verificado por el gate del repositorio y
por esta revisión independiente. La revisión nativa del proveedor no llegó a
ejecutarse en esta sesión (`start` no acepta la entrada de la fachada), así que
no sustituye a esta.
