# ENV-02 · review

`beaches` (alias `playas`), Ola 6 de ARRANQUE §15. Rama `al/env-02-playas`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), sobre el árbol completo y con el binario ejecutado contra un
doble local que sirve la captura envuelta como la sirve el cable.

## Veredicto

**Aprobado tras corregir.** El cambio salió «aprobado con reservas»: el
hallazgo era una frase del aviso que afirmaba una causa que la fuente no
publica («fuera de temporada no hay bandera») y que en agosto habría hecho creer
a la persona que la ausencia era estacional cuando podía ser una parada de
publicación. Corregido a texto neutro —y con él el texto de ayuda y los
goldens—, más dos sugerencias menores. La captura, el parser y la salida se
verificaron con el binario.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | aviso (no bloqueante, pedido antes del merge) | `internal/app/beaches.go` | El aviso añadía siempre «(fuera de temporada no hay bandera)». La plataforma no dice por qué falta un campo, y en temporada una parada de publicación se lee igual en el cable: el programa habría inventado la causa (S5, P-04). | **Corregido**: «La plataforma no publica ahora mismo la bandera de baño de ninguna playa leída.», con el motivo escrito en el código. Se ajustaron también el texto de ayuda y los tres goldens. |
| JD-A-002 | sugerencia | `testdata/playas/headers-playas.txt` | La cabecera guardaba el valor de `Set-Cookie: ASP.NET_SessionId`. No es dato personal y hay precedente en otras capturas, pero no aporta nada al fixture. | **Corregido aquí**: el valor se sustituye por `[SCRUBBED]`. Queda como seguimiento que `make fixtures-scrub` vacíe cookies en todas las capturas de una vez. |
| JD-A-003 | sugerencia | `internal/cli/beaches.go` | Dos párrafos de comentario casi idénticos en `beachDate`. | **Corregido**: sobra uno. |
| JD-A-004 | entregable | `odd/reviews/ENV-02.md` | Faltaba el informe (S12/T5). | **Corregido**: es este fichero. |

## Decisiones de la revisión que se aceptan

- **`required` del esquema**: `schemas/beach.json` mantiene los cuatro campos
  base como obligatorios porque `internal/model/schemas_test.go` valida la
  entidad `Beach` de §4 —todavía un stub— contra él, y `internal/model` no es
  superficie de esta tarea. La forma estricta de la fila la pinzan el golden
  byte a byte, la validación de esquema y el e2e. El revisor lo consideró
  correcto y acotado a que la tarea de la entidad §4 endurezca el fichero.
- **`internal/app/notices.go`**: el diff es exactamente el import, el campo
  `playas` y su wiring en `New()`. Sin hallazgo.

## Verificación

- `bash scripts/check.sh`: **exit 0**, `==> check: OK`.
- **Con el binario** y un doble local que sirve la captura envuelta como la
  sirve el cable: `beaches --json` → exit 0, 9 playas, `flag: null`,
  `ph: null`, `published_at: 2026-12-12T22:40:00+01:00`, `meta.source`
  `SRC-PLAYAS`, atribución que nombra la concesionaria y `idrometeo.es`, y
  `meta.notice` con lo que la plataforma no publica.
- Alias `playas` → el mismo render; `--offline --json` → `source_unavailable`
  con exit 6 real; `--json --jsonl` → exit 2.
- Sin `UsuarioPublica` ni el correo del centro de control en la captura, en el
  parser ni en la salida (un test alimenta el parser con el bloque presente y
  comprueba que no entra).
- La bandera se prueba con los tres enteros y con una forma rara, y el pH con
  `null` y con número: no depende de la captura de invierno.
- `live_test.go` con build tag `live`; ningún test de PR sale de loopback.

## Riesgo

`Risk: item 3` — la fila toca código compartido: `internal/cli/commands.go`
(la tabla `bodies`), el `App` de `internal/app` con tres líneas, el registro de
herramientas MCP (27) y `docs/legal.md` (la evidencia de la fila, sin tocar la
firma). El golden de cada comando no cambió salvo los de `beaches`, y
`internal/archtest` sigue verde: la única superficie nueva es el paquete de la
fuente.

## Seguimiento

- `make fixtures-scrub` podría vaciar los valores de cookie de todas las
  cabeceras capturadas (JD-A-002).
- El TTL de la fuente es 1 h, elegido en la tarea porque §7.2 no lo fija; queda
  anotado en el Feature Map para que el dueño lo ratifique.
- La correspondencia `ICON_BANYO` (1 verde, 2 amarilla, 3 roja) se cita del JS
  de la interfaz de la plataforma; la captura es de invierno y no trae la
  bandera publicada.
