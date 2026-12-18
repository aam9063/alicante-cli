# VIV-05 · review

Las tres vigilancias de vivienda: `housing-call`, `housing-renewal` y
`housing-promo`. Rama `al/viv-05-watch`. Ola 5B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra las capturas servidas en `127.0.0.1` y
tiendas aisladas. Dos pasadas en la misma rama (pasada uno: `housing-call` y
`housing-renewal`; pasada dos: `housing-promo`, tras el merge de VIV-03) y una
ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** Lo confirmado con el binario: **`housing-renewal`**
calcula el día con el **aniversario real** (`2024-02-29` → id
`renovacion-censo-2024-02-29-2026-02-28`, no el 1 de marzo), el estado es el
día de renovar y nunca una decisión, la fecha de alta vive solo en la config
`0600` y viaja únicamente dentro del id (P-07 respetado), y una fecha inválida
da el error de validación tipado. **`housing-promo`** ve las cuatro promociones
de la lista curada, **no inventa** promociones fuera de ella, un 404 no produce
entrada ni error, un cambio de forma viaja como `source_changed`, y la
transición 0 → 1 entrega. El **cliente nuevo** es educado, con allowlist por
host, reescritura de origen solo bajo el portal, 404 → `found=false` y la
clasificación de fallos de la casa. La **tabla de tipos** deja sin `Pending`
solo los tres de vivienda —`ecopoint`, `water`, `sports-*`, `track` intactos
en `kind.go`, tests y ayuda—, y la **resolución del conflicto** en `## housing`
del Feature Map no perdió nada de VIV-03 ni duplicó nada.

El defecto de fondo era el **contrato de ancla del motor**: las dos sondas de
listado devolvían la lista en orden curado/cruce, y `pickAnchor` lee
`entries[0]` como «más nuevo primero». El caso más probable de cada vigilancia
—una convocatoria nueva, un estado nuevo de una promoción no-ancla— **no
entregaba evento**, y en silencio. Corregido.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/app/watch.go` (`housing-promo`) | La sonda devolvía las entradas en el orden de la lista curada y el motor solo entrega si cambia la huella de `entries[0]`. Demostrado con el binario: re-sellar **san-gabriel** (no ancla) daba «Sin cambios»; re-sellar **porton-entrega** (ancla) entregaba el aviso. Un cambio de estado de calle Ceuta o Rabasa —la adjudicación que el propio inventario anticipa— **nunca se habría avisado**. | **Corregido**: la sonda ordena por día **descendente** (el ancla es lo más nuevo), con el orden pinneado en el test (el test ahora busca por id y comprueba aparte que la primera entrada es la de fecha más reciente). |
| JD-A-002 | media | `internal/app/watch.go` (`housing-call`) | Igual: la sonda respetaba el orden del cruce (Bono, BDNS, DOGV) y una **convocatoria nueva** en BDNS o DOGV —el caso titular de la tarea— se insertaba después del ancla y no se entregaba. | **Corregido** con el mismo `housingCallNewestFirst` (orden estable por día descendente), y el test adaptado: busca cada entrada por su id y pinnea el orden nuevo. |
| JD-A-003 | aviso | rama | La **pasada dos no estaba commiteada**: `housing-promo`, el cliente de noticias y L6 vivían solo en el árbol de trabajo. | **Corregido**: entra en el commit de la rama (el PR lleva las dos pasadas). |
| JD-A-004 | aviso | `docs/feature-map.md` | La fila decía estado «abierto/cerrado/**null**» y la sonda emite la palabra «desconocido», nunca null. | **Corregido**: el texto dice «abierta»/«cerrada»/«desconocido» y cuándo. |
| JD-A-005 | sugerencia | `internal/app/watch.go` (y L6) | La «caché de 24 h» del cliente de noticias es **en memoria** y el cliente se crea por pasada: cada pieza se pide una vez por ejecución y la ventana no cruza dos ejecuciones. | **Corregido**: el comentario de la sonda y el Log lo dicen tal cual. |

## Nota de proceso

La rama acumula **dos pasadas** del mismo task (pasada uno: dos sondas; pasada
dos: `housing-promo` cuando VIV-03 entró en `dev`), con una resolución manual
del conflicto en el `## housing` del Feature Map: **HEAD** (la versión de
VIV-03, más completa) **más la frase de las vigilancias** de la rama. El juez
comprobó que no se perdió nada de VIV-03 ni se duplicó.

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde; `bash scripts/check.sh > check.log 2>&1` → **EXIT=0**.
- Con el binario y tiendas aisladas, contra `testdata/promociones/` en
  127.0.0.1: `watch add --type housing-promo …` ya no dice «fuente
  pendiente»; `watch run` pasa de «primera ejecución» a **entregar el aviso**
  cuando la pieza cambia, con su par P-07. `housing-renewal --subject
  2024-02-29` → `2026-02-28`. `housing-call` → una entrada por convocatoria,
  estado «abierta»/«cerrada»/«desconocido».
- Tabla de tipos: solo los tres de vivienda sin `Pending`; los demás pendientes
  sin tocar, con sus tests y la ayuda de `watch` actualizada.
