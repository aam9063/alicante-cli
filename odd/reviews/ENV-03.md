# ENV-03 · review

`report-issue`: los canales oficiales para avisar de incidencias, y nada más.
Rama `al/env-03-report`. Ola 6.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra la captura servida en `127.0.0.1` y
tiendas aisladas. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** Sin bloqueantes ni hallazgos medios. Lo que el
dueño marcó como crítico se comprobó con evidencia y aguanta:

- **Ninguna vía puede escribir.** El cliente hace **un GET** sobre un host
  único con allowlist por petición (`TestClientFetchPerformsOneGETOnItsOwnHost`
  cuenta exactamente 1 petición y exige `GET`), un salto de redirección fuera
  de la lista se rechaza antes de abrir socket, y CLI y MCP hablan solo con
  `internal/app` (archtest). Ningún paquete menciona los hosts de las
  concesionarias salvo como dato publicado.
- **Los canales se citan, no se clasifican.** Contra la captura: **9 ítems**
  (5 canales generales + 3 de concesionarias en su orden y agrupación propias +
  el handoff), etiquetas y direcciones fieles, ningún teléfono donde la página
  no lo publica (los canales 0, 1, 3 y 4 salen con `phones: []`), el 010 queda
  en el texto y además como teléfono, y los tests fijan la **forma** del
  teléfono, nunca los dígitos (la captura los enmascara).
- **El handoff** usa el ancla que la ficha rotula FORMULARIO, `level: low` es
  defendible (avisar no pide identificación) y las instrucciones dicen que el
  aviso es de la persona y que este programa no envía nada. `meta.notice`
  lleva el **301** de `/es/node/8136`.
- **Contrato**: `aviso` byte-idéntico a `report-issue`, goldens iguales a la
  salida real, todos los rechazos con código 2 y stdout vacío, `--offline` sin
  caché con código 6.

Los dos avisos que sí tocaban la honestidad de lo servido se corrigieron.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | aviso | `internal/source/incidencias/parse.go` (`cleanText`) | El strip de etiquetas metía un espacio en cada frontera de tag: se servía `«…del siguiente FORMULARIO .»` y `«(OAC) , con modelo…»` donde la ficha **renderiza** `FORMULARIO.` y `(OAC), con modelo`. No se perdía contenido, pero la promesa «verbatim» no era exacta. | **Corregido**: el espacio que deja el strip delante de la puntuación de cierre se colapsa; tests y goldens actualizados al texto que la página muestra. |
| JD-A-002 | aviso | `internal/source/incidencias/parse.go` (`linkRe`, `channelsOf`) | Un enlace se podía **perder en silencio**: solo se leían `href="…"` con comillas dobles y toda ancla con etiqueta o dirección vacía se descartaba sin más, así que el canal se habría servido **sin su enlace** con la lista presentada como completa. | **Corregido**: se leen las dos formas de comilla; un ancla ilegible corta con `source_changed`; y si el número de `<a` del ítem no coincide con los enlaces leídos, también. Test `TestParseDoesNotDropAnAnchorInSilence` (vacía la etiqueta del FORMULARIO y exige código 7). |
| JD-A-004 | aviso | `internal/app/reportissue_test.go` | El comentario del test decía que la captura no publica enlace para el canal de limpieza; **sí lo publica** (`tuhacesalicante.com/atencion-al-ciudadano`). | **Corregido**: el comentario dice la verdad y remite al test del parser y al golden, que ya lo fijaban. |
| JD-A-003 | aviso | `internal/source/incidencias/parse.go` (`listAfter`) | Toma el primer `<ul>` tras el marcador sin confirmar que sea la lista de canales; una lista nueva interpuesta se serviría como canales. Mitigado porque el encabezado y el párrafo «Además» están pineados textualmente y lo servido seguiría siendo contenido de la página. | **Anotado**: sigue así, con el riesgo acotado; si el portal añade una lista antes, el texto servido será el suyo y la vigilancia de forma lo delatará en la próxima captura. |
| JD-A-005 | aviso | `internal/archtest/rules.go` vs `AGENTS.md` §5.1 | La fila de restricciones duras promete una «lista de hosts de solo lectura» en `internal/archtest` que **no existe** en el repo. | **Hueco preexistente**, ya anotado con DIA-04; no lo introduce este PR. La garantía real aquí es la allowlist de un host más el test del GET único. |
| JD-A-006 | sugerencia | `internal/app/reportissue.go` | El ítem del handoff degrada en silencio a `time.Time{}` si el sello del meta no parsea. | **Anotado**: hoy inalcanzable (el meta lo construye el mismo caso de uso). |
| JD-A-007 | sugerencia | `internal/source/incidencias/live_test.go` | El test live se gatea solo por build tag, no por `ALICANTE_LIVE=1`. | **Anotado**: es el patrón de **todas** las fuentes del repo (también `agua`); cambiarlo solo aquí sería incoherente. |

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde (43 paquetes).
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0** (gofmt, vet,
  staticcheck, govulncheck, tests, arquitectura, `scan_pii`, `check_legal`,
  `lint_comments`, `check_feature_map`, goldens y `check_pdf_engine` sin
  `pdftotext`).
- Con el binario y tiendas aisladas, contra la captura en 127.0.0.1:
  `report-issue` (los dos listados en el orden de la ficha, con enlaces y
  teléfonos como los escribe, el bloque de handoff y el aviso con el 301),
  `--json`, `--jsonl`, `aviso` idéntico, un rechazo con código 2 y `--offline`
  con código 6.
- `git diff docs/legal.md`: la celda de Firma de SRC-INC es byte a byte la de
  antes; la fila anota la lectura en origen del 2026-12-14 (el 301 del nodo del
  inventario, HTTP 200, 84 782 bytes, `node-type-tramites`, los canales en la
  prosa de la descripción) y pasa «Paquete» a `internal/source/incidencias/`;
  la licencia sigue **pendiente** (P-12) y «por decidir» baja a 18 con la lista
  cuadrada.

## Nota de transparencia del implementador

En su **primera** pasada completa de tests vio un fallo en `internal/cli` que
no se reprodujo en cinco pasadas limpias después, y lo reportó como observación
no reproducida en vez de callarlo. Es el síntoma conocido de la contención de
puertos loopback cuando un `go test` anterior sigue vivo; la ejecución del
padre, sin nada en paralelo, cierra en verde.
