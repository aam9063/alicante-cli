# PUB-02 · review del código (`bulletin bop`)

Implementación de `bulletin bop` tras el corte de decisión de `PUB-02.md`.
Rama `al/pub-02-bop-code`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario ejecutado y el servidor MCP consultado.

## Veredicto

**Aprobado tras corregir.** La primera pasada devolvió «cambios necesarios» con
tres hallazgos altos, todos reales y todos de contrato visible para la persona o
el agente: `--offline` se rechazaba nombrando el BOE, `--until` hablaba del
sumario del BOE, y la herramienta MCP `bulletin_list` no aceptaba `bop` (un
agente que lo pedía recibía sumarios del BOE en silencio). Además la caída al
listado del portal cuando no hay índice **no puede producir nunca una fila BOP**,
y se ha quitado: sin índice, la respuesta lo dice y propone `regs sync`.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | alta | `internal/cli/bulletin.go` | `bulletin bop --offline` se rechazaba con el mensaje del BOE, aunque el BOP lee el índice local persistente y S5 dice que `--offline` lo cubre. | **Corregido**: el BOP acepta `--offline` y sirve desde el índice; verificado con el binario (14 anuncios sin red). |
| JD-A-002 | alta | `internal/cli/bulletin.go` | `--until` respondía con el texto del BOE en la rama BOP. | **Corregido**: cada rama nombra la suya; el BOP explica que se filtra con `--since`. |
| JD-A-003 | alta | `internal/mcp/tools_normativa.go` | La herramienta `bulletin_list` no tenía `bop` en el enum y enrutaba cualquier valor distinto de `dogv` a BOE: un agente pedía el BOP y recibía sumarios del BOE sin error. | **Corregido**: `bop` en el enum y su rama en el handler. |
| JD-A-004 | media | `internal/app/bulletin.go` | La caída al listado del portal hacía una petición que no puede rendir: `Regulation.Bulletin` solo lo rellena el parseo del PDF. Su aviso, además, implicaba que el Ayuntamiento no publica referencias. | **Corregido**: no hay caída. Sin índice disponible, error de uso que dice que el índice es la única fuente de las referencias y propone `alicante regs sync`. |
| JD-A-005 | media | `internal/app/bulletin.go` | Una norma sin número de boletín entraba con `"number": ""`, que el esquema prohíbe (`minLength: 1`). | **Corregido**: sin número o sin fecha no entra (S6), con un caso en el test. |
| JD-A-006 | media | `internal/store/regs_read.go` | `ListRegulations` no tenía test: su contrato de orden y de columnas solo se ejercitaba por el índice falso de `app`. | **Corregido**: `TestListRegulationsOrdersByBulletinDate`, con boletín más nuevo primero y las normas sin fecha al final. |
| JD-A-007 | aviso | `internal/app/bulletin.go` | `meta.source_url` acababa siendo la página de la última norma escaneada, así que la procedencia declarada cambiaba entre ejecuciones. | **Corregido**: `source_url` es la página de normativa, estable. |
| JD-A-008 | aviso | `internal/cli/bulletin.go` | Los comentarios decían que `bop` y `dogv` «stay visible holes»: los dos responden. | **Corregido**. |
| JD-A-009 | aviso | `internal/app/bulletin.go` | `--since` en el futuro daba lista vacía, mientras BOE y DOGV lo rechazan como error de uso. | **Corregido**: el BOP lo rechaza igual. |
| JD-A-010 | sugerencia | `internal/app/bulletin_test.go` | El test no cubría `--grep`, `--limit`, la norma sin número ni `--offline` con índice. | **Corregido**: `TestBulletinBOPHonoursTheFilters` cubre los cuatro. |
| JD-A-011 | sugerencia | `odd/reviews/PUB-02-code.md` | Faltaba este informe (S8). | **Corregido**: es este fichero. |

## Verificación

- `bash scripts/check.sh`: **exit 0**.
- **Con el binario**: `bulletin bop` sirve 14 referencias (la más reciente, el IBI
  del BOP nº 227 del 27-11-2026) ordenadas de más nueva a más vieja; `--offline`
  hace lo mismo sin red; `--until` y `--since` en el futuro son errores de uso con
  el texto del BOP; `bulletin anuncio-raro` sale 2 nombrando los tres boletines.
- **Nada de red al BOP**: el paquete no conoce `dip-alicante.es`; la única
  lectura es el índice local (`regs sync`) y, sin índice, no hay petición.
- Esquema: los items validan contra `schemas/bulletin_entry.json` (el número ya
  no puede ir vacío).
- MCP: `bulletin_list` acepta `bop` y responde con sus referencias.

## Riesgo

`Risk: item 3` — el cambio añade un método al índice (`RegsIndex.Regulations`,
implementado por el store y por el índice falso de los tests), toca el handler
MCP compartido de los boletines y el texto de uso de la fila. Los goldens de
BOE y DOGV no cambian; el del BOP es nuevo.

## Seguimiento

- `bulletin bop` depende de `regs sync` para tener datos: es el precio de la
  decisión de no listar el BOP en origen, y el aviso lo dice.
