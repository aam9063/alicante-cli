# DIA-04 · review

`water outages`: el canal oficial de los cortes, como handoff. Rama
`al/dia-04-water`. Ola 6B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra la captura servida en `127.0.0.1` y
tiendas aisladas. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** Lo esencial aguantó y se comprobó contra el
binario, no leyendo el código: el teléfono y el enlace del mapa salen **del
párrafo y del `href` que la página publica**, sin hardcodear nada; el
`<script>` de jQuery del portal no puede filtrarse a la intro (se elimina
antes de leer el artículo y hay test de marcadores); toda pérdida de forma
conocida —artículo, botón, teléfono, encabezado— para en `source_changed` con
código 7 en vez de servir una respuesta parcial; la respuesta no implica
ningún corte ni ningún filtro, y el aviso nombra las ausencias cada vez. La
disciplina de solo lectura es demostrable: un GET sobre un host con allowlist
por petición, redirecciones fuera de host rechazadas antes de abrir socket, y
ningún camino rechazado toca la red.

Los avisos eran de dos clases: uno real (un `--street` vacío se ignoraba en
silencio y llegaba a la red) y cuatro de contrato y de registro. Todos
cerrados salvo el patrón preexistente de los posicionales.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | aviso | `internal/cli/water.go` | `--street ""` y `--street "   "` se **ignoraban en silencio**: exit 0, respuesta completa y petición a la fuente, contra el «se rechaza, no se ignora» de L4. | **Corregido**: se mira `flag.Changed`; un `--street` explícito sin valor sale con código 2 **antes de cualquier petición**. Test `TestWaterStreetEmptyIsRefusedNotIgnored` con los dos valores. |
| JD-A-002 | aviso | `odd/tasks/DIA-04-water.md` (Log L6) | El Log afirmaba que `schemas/water_outage.json` había quedado como `oneOf` con la rama del handoff: el registro contradecía al diff. | **Corregido**: el Log cuenta lo que se embarcó y por qué se descartó el `oneOf` (mutaba un contrato publicado que ya consumen `internal/model` y `alicante schema`). |
| JD-A-003 | aviso | `internal/source/agua/parse.go` (`emergencyPhone`) | Servía **cualquier** texto tras el último `:`: un párrafo que creciera con otro dato se habría servido como «teléfono» con exit 0. | **Corregido**: guarda de forma (≥6 dígitos y solo caracteres de un número publicado, más la forma enmascarada de la captura); un párrafo con otro `:` para con código 7. Test que muta la captura. |
| JD-A-004 | sugerencia | `internal/app/water.go` (instrucciones del handoff) | Quien leyera solo el objeto `handoff` no veía la ausencia (ni calle, ni fecha, ni hora): vivía solo en `meta.notice`. | **Corregido**: la frase entra en las instrucciones; goldens regenerados. |
| JD-A-005 | sugerencia | `internal/mcp/server_test.go` | La tool estaba registrada y pinneada, pero **ningún test la llamaba**: un handler roto habría pasado en verde. | **Corregido**: `TestWaterOutagesAnswersTheFixture` la llama contra la captura y comprueba el ítem único, `EXT-AGUA`, la frescura y el enlace del mapa. De paso, el app de fixtures de MCP aísla `XDG_DATA_HOME`. |
| JD-A-006 | sugerencia | `internal/cli/water.go` | Posicionales de más en `water outages` se ignoran. | **No corregido a propósito**: es el patrón preexistente de `street` y de otras filas, y no es una regresión de este PR. Anotado para una tarea de pulido de la superficie de comandos. |

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0** (gofmt, vet,
  staticcheck, govulncheck, tests, arquitectura, `scan_pii` con su
  autoprueba, `check_legal`, `lint_comments`, `check_feature_map`, goldens y
  `check_pdf_engine` sin `pdftotext`).
- Con el binario y tiendas aisladas, contra la captura en 127.0.0.1:

```
$ alicante water outages
Cortes de agua programados · solo handoff
… (intro publicada)
Canal oficial: https://amaem.maps.arcgis.com/apps/dashboards/6e98…
Teléfono de averías e incidencias (24 h, 365 días): [[TELEFONO_OCULTO]]
Fuente: Aguas de Alicante · consultado hace menos de un minuto
… (aviso con las ausencias)                                    → EXIT=0

$ alicante water outages --street mayor
La concesionaria no publica cortes por calle en esta página: no hay ninguna
lista de cortes con calle, fecha u hora que filtrar, así que este comando no
simula el filtro. …                                              → EXIT=2
$ alicante water outages --street ""                              → EXIT=2
$ alicante water outages --offline      (caché vacía)             → EXIT=6
$ alicante agua cortes                                            ≡ water outages
```

- `schemas/water_outage.json`: **byte a byte** como en `dev` (la entidad
  `model.WaterOutage`, que valida `internal/model` y sirve
  `alicante schema`); el ítem del comando tiene su propio
  `schemas/water_handoff.json`, y el Feature Map nombra el correcto para cada
  cosa.
- `git diff docs/legal.md`: la celda de Firma de EXT-AGUA es byte a byte la de
  antes; la fila anota la lectura en origen del 2026-12-13 (HTTP 200,
  160 161 bytes, Liferay 7, un `journal-content-article` con el enlace del
  dashboard y el teléfono, nada por calle), la licencia sigue **pendiente**
  (P-12) y «por decidir» baja a 21 con la lista cuadrada.

## Carencia previa que este PR encuentra (no la arregla)

`AGENTS.md` §5.1 describe una «lista de hosts de solo lectura» en
`internal/archtest` que hoy **no existe**. La protección vigente es que
`httpx` solo hace GET por defecto, la allowlist por petición de cada cliente y
el test propio de este paquete, que fija el método GET, el host único y el
rechazo de una redirección fuera de la lista. Cuando esa lista se construya,
`www.aguasdealicante.es` y `guiaurbana.alicante.es` son candidatas a entrar.
