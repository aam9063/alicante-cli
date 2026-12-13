# DIA-05 · review

`zbe`: la ordenanza de la Zona de Bajas Emisiones y su FAQ, citadas, con el
alta como handoff. Rama `al/dia-05-zbe`. Ola 6B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra un servidor loopback que sirve la
captura commiteada. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El contrato principal aguantó: todo lo que el
comando sirve sale de una captura o del índice local, la FAQ va verbatim con
su número de pregunta, la ordenanza solo entra desde el índice de `regs` con
la causa en `meta.notice` cuando falta, el handoff no promete nada que el
programa haga y la frase del portal que lee como permiso se sirve **solo**
entre «guillemets» y con su «Pregunta N». El revisor encontró dos cosas que
habrían salido al usarla de verdad: la selección literal por etiqueta casaba
con los marcadores de enumeración de la ordenanza real («2.b)», «2.c)») y una
norma guardada **sin** artículos indexados se servía en silencio, como si la
respuesta estuviera completa. Las dos corregidas con su test, más el pulido
de los avisos: la etiqueta de política «(P-03)» salía en la salida de la
persona, la regla que lee la pregunta 10 abría la puerta a promocionar un año
en negrita a «Pregunta 202», el esquema exigía rúbrica no vacía cuando la
partición la deja opcional, y el builder de la herramienta MCP vivía fuera de
su fichero.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/app/zbe.go` (`zbeWordMatches`) | `--label C` y `--label B` casaban con los marcadores de enumeración del texto **real** de la ordenanza («2.b) El texto refundido de la Ley sobre Tráfico…», «2.c) Real Decreto 1052/2022…»): servían el artículo 3 como pasaje que «menciona la etiqueta C» y `meta.notice` lo repetía. Falso positivo determinista sobre los datos commiteados. | **Corregido**: un término que cierra un enumerador (letra seguida de «)» o tras el punto de una enumeración) no es etiqueta; test `TestZbeLabelDoesNotMatchEnumeratorMarkers` con el artículo real y control positivo (el artículo que sí enumera «B, C, ECO y CERO» sigue casando). |
| JD-A-002 | media | `internal/app/zbe.go` (`zbeOrdinance`) | Norma guardada sin artículos indexados: la respuesta servía la FAQ con «Ordenanza: …» en la notice y **ni una palabra** de que no se sirvió ningún artículo; parecía completa. | **Corregido**: cuarto estado de fallo con su causa («no tiene ningún artículo indexado: ejecuta `regs sync` de nuevo»); test `TestZbeStoredNormWithoutArticlesSaysSo`. |
| JD-A-003 | aviso | `internal/app/zbe.go` (handoff y notice), goldens | La etiqueta interna de política «(P-03)» salía literal en el texto de la persona, en los tres goldens, en `--jsonl` y en la herramienta MCP. | **Corregido**: las etiquetas quedan en los comentarios; además el golden ya no **duplica** la frase del handoff, usa `app.ZbeHandoffInstructions`, así que no puede derivar de producción. |
| JD-A-004 | aviso | `internal/source/zbe/parse.go` (`numberedRe`) | Un párrafo en negrita que fuera solo un año («2026») se promovía a «Pregunta 202» con pregunta «6» y se tragaba la prosa siguiente como respuesta, sin fallar como forma nueva. | **Corregido**: el separador tras el número es obligatorio («1. ¿…?»); test `TestParseDoesNotPromoteABareNumberToAQuestion`. La captura sigue dando sus 13 preguntas. |
| JD-A-005 | aviso | `schemas/zbe.json` | `heading` con `minLength: 1` frente a `model.Article.Heading *string` (nil permitido por la partición): un artículo guardado sin rúbrica produciría JSON que viola el propio esquema. | **Corregido**: `heading` es cadena sin mínimo, con la razón escrita en el esquema. |
| JD-A-006 | aviso | `internal/mcp/registry.go` → `internal/mcp/tools_ciudad.go` | `toolZbe` vivía en `registry.go` con un comentario que justificaba la ubicación por la superficie de edición del PR, contra el layout `tools_*.go`, y dejaba el doc comment de `readTools` («in §9 order») desactualizado. | **Corregido**: el builder se mudó a `tools_ciudad.go` y se registra en orden, entre `toolBeaches` y `toolDoctor`. La conveniencia de una superficie de edición no se normaliza (§5.3). |
| JD-A-007 | aviso | `internal/app/zbe.go`, `docs/feature-map.md`, test e2e | `--resident` sirve también la pregunta de las empresas **no** residentes, porque «residente» casa dentro de «no residentes». | **Documentado, no ocultado**: es selección literal y la notice nombra el filtro, pero ahora la trampa está escrita en el Feature Map y en el comentario del test, con el motivo de la decisión (excluir negaciones se llevaría por delante menciones honestas). |
| JD-A-008 | sugerencia | `internal/cli/zbe_test.go` (`sampleZbeResult`) | El golden emparejaba la identidad publicada real («Artículo 3 · …, BOP nº 5 de 9-1-2025») con rúbrica y texto inventados. | **Aceptado con razón**: el pasaje de muestra reutiliza la fixture **preexistente** `zbeStored()` de `internal/app/regs_show_usecase_test.go` (NORM-03), no contenido nuevo de este PR; el golden se construye con structs para no violar `archtest`, y el contrato que pinnea es la forma, no el texto de la ordenanza. Queda anotado para cuando la fixture compartida se regenere desde el PDF. |
| JD-A-009 | aviso | raíz del repo | `check.log` sin trazar del gate del autor. | **Corregido**: borrado antes de commitear (y no se versiona: es salida de `check.sh`). |
| JD-A-010 | sugerencia | tamaño del PR | ~3.600 líneas en un PR (≈2.200 de código y tests + 941 de la captura), por encima de la guía de 400. | **Aceptado con razón**: la convención del proyecto es una tarea = un PR atómico; el peso lo pone la captura completa (precedente `testdata/eco/`) y los tres tests por capa que exige §5.1. La carga de revisión va declarada en el cuerpo del PR y las tres zonas que más atención piden son las heurísticas del parser, el matcher literal de etiquetas y la composición de la notice. |

## Verificación

- `go build ./...` OK; `go test -count=1 ./internal/... ./cmd/...` verde (sin caché).
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0**: gofmt, vet, staticcheck,
  govulncheck, tests, arquitectura, `scan_pii`, `check_legal`, `lint_comments`,
  `check_feature_map`, goldens y `check_pdf_engine` **sin `pdftotext` en el PATH**.
- Con el binario, contra la captura servida en 127.0.0.1:
  - `zbe --label ECO` → solo «Pregunta 13», entre « », con la notice de que la
    ordenanza no está en el índice y la línea «Este programa no decide sobre
    el acceso».
  - `zbe --label none` → «Pregunta 5», «Pregunta 10» y el handoff (la página
    escribe el caso sin etiqueta dentro de la pregunta).
  - `zbe --label X` → código 2 con el mensaje que enumera los seis valores.
  - `zbe --offline` → código 6 (sin caché en un proceso nuevo).
- `git diff docs/legal.md`: la celda de firma («firmada el 2026-12-11 · Albert
  (aam9063) · …») es byte a byte la de antes; solo cambian la celda del
  paquete (`zbe/ (por decidir)` → `internal/source/zbe/`, que es lo que
  `check_legal.sh` compara con el directorio real) y la celda de texto, que
  anota las lecturas en origen del 2026-12-13 y deja la licencia como
  **pendiente** (P-12).
