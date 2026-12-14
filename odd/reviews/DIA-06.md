# DIA-06 · review

`towing` y `lost-found`, con la vigilancia `service-online`. Rama
`al/dia-06-grua-perdidos`. Ola 6B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra las tres capturas servidas en
`127.0.0.1` y tiendas aisladas. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez no encontró bloqueantes y confirmó con el
binario lo que más importaba: las **tasas** se sirven verbatim, agrupadas por
los encabezados de la propia ficha, con su remisión a la ordenanza fiscal y
sin una sola línea de cálculo ni de elección «según el caso» (el test rechaza
hasta la palabra «total» en el aviso); el **horario del depósito** llega
exclusivamente del índice local de `places`, sin segundo parser ni copia de
«Nunca cierra.», y con el índice vacío responde `depot: null` con el aviso que
toca; los tres parsers pinnean su forma (`node-type-tramites`,
`node-type-equipamientos` vía el paquete `equip` que ya existía, y
`node-type-contenidos`) y cortan con `source_changed` cuando se pierde
cualquier parte servida; el **tri-estado** del anuncio es coherente en todo el
camino (solo `true` y `null`), y la sonda lee solo por los clientes cableados,
lleva el par P-07 y propaga el error tipado.

Lo que sí había era **un defecto de fondo en el motor** y cuatro
contradicciones documentales nacidas de la edición a mitad de vuelo. Todo
corregido.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/watch/engine.go` | **La vigilancia no podía avisar de la transición 0 → 1**, que es su razón de ser: una ejecución sin entradas devolvía sin guardar estado, así que la primera ejecución que veía el servicio se tomaba por baseline silenciosa y las siguientes veían el mismo ancla. Reproducido con el binario: dos ejecuciones, ni un evento. Y no era un defecto de esta sonda: lo sufría cualquier tipo cuya primera tanda viniera vacía. | **Corregido en el motor**: una ejecución sin entradas **también es una ejecución** y persiste su referencia vacía, de modo que la siguiente que vea una entrada compare contra algo y **entregue** el evento. Contratos intactos (primera vez = baseline; cambio de ancla o de huella = un aviso por sink; entrega fallida no mueve el estado). Test `TestRunZeroEntriesThenOneDeliversTheTransition` y demo extremo a extremo con la captura reescrita: ejecución 1 guarda la referencia y no avisa, ejecución 2 **entrega el aviso**, ejecución 3 «sin cambios». |
| JD-A-002 | media | `docs/feature-map.md` (filas `## towing` y `## lost-found`) | Decían en Estado «T8 sin cablear», cuando T8 está cableado (Log L7, sonda en `internal/app/watch.go`, `Pending` caído). Contradicción dentro del mismo PR. | **Corregido**: ambas filas dicen «T1-T8». |
| JD-A-003 | aviso | `docs/feature-map.md` (fila `## lost-found`) | Afirmaba que una página que pierde «el anuncio, el Horario o la oficina» sale con código 7. Tras el tri-estado, la pérdida del anuncio **no** es código 7: se sirve con el hecho nulo y lo vigila `service-online`. | **Corregido**: el código 7 cubre procedimiento, horario y oficina; el anuncio tiene su propia frase. |
| JD-A-004 | aviso | `README.md` | La tabla de tipos seguía con `service-online · fuente pendiente (DIA-06)`. | **Corregido** en el README (y en la ayuda de `watch` y en la fila del Feature Map, que ya lo estaban). `ecopoint`/`water` se dejan como están: es deuda de otras tareas, anotada abajo. |
| JD-A-005 | aviso | `internal/app/towing.go`, `internal/cli/towing.go`, descripción MCP, `schemas/towing.json`, goldens y Feature Map | El aviso afirmaba que **la web** dice que «en breve» habrá una plataforma de consulta por matrícula, y **ninguna de las dos capturas de la grúa contiene esa frase** (0 coincidencias de «breve»/«matrícula»/«plataforma»). Venía del inventario del ARRANQUE, no de la página: atribuir a una fuente un texto que no lleva es exactamente lo prohibido. | **Corregido en los seis sitios**: «el inventario del proyecto registra que el Ayuntamiento anunció una plataforma…, pero las fichas capturadas el 2026-12-13 no publican ese anuncio». Verificado con grep: la única «en breve» que queda es la de **objetos perdidos**, y esa **sí** está en su captura (`<p>En breve dispondremos de un portal on line…`). |
| JD-A-006 | aviso | `internal/app/watch.go` | El «asunto por defecto» documentado era **inalcanzable** (`Spec.Validate` exige asunto siempre) y un solo asunto no puede estrechar los dos textos («portal on line» y «matrícula» no coocurren). | **Corregido con una decisión explícita**: **una página por vigilancia y el asunto elige la página** («matrícula» → ficha del depósito, «portal» → objetos perdidos; ninguno o ambos = error de validación que nombra los dos). Sin default muerto, y descrito en la ayuda de `towing` y de `watch`, con tres tests nuevos. |
| JD-A-007 | sugerencia | `internal/app/watch.go` | El comentario decía que una consulta publicada fuera del campo de anexos «es una web cambiada (código 7)»: no lo es, la sonda quedaría en silencio. Y la rama de la grúa **no** aplicaba los marcadores de promesa que sí tiene la de objetos perdidos: un anexo que dijera «en breve» habría salido como «disponible». | **Corregido**: el comentario dice lo que pasa (y lo que no se ve), y la comprobación de promesa («en breve», «próximamente») guarda **las dos** ramas, con test. |

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0** (gofmt, vet,
  staticcheck, govulncheck, tests, arquitectura, `scan_pii`, `check_legal`,
  `lint_comments`, `check_feature_map`, goldens y `check_pdf_engine` sin
  `pdftotext`).
- Con el binario y tiendas aisladas, contra las tres capturas en 127.0.0.1:
  `towing` (dónde, tasas verbatim por grupos, remisión, documentación, anexo y
  el bloque del depósito o el aviso de índice vacío), `lost-found` (procedimiento
  párrafo a párrafo, horario, oficina y el anuncio como hecho), `--json`,
  rechazos con código 2, y la vigilancia `service-online` disponible (ya sin
  «fuente pendiente») con la transición 0 → 1 entregando su aviso.
- `git diff docs/legal.md`: las celdas de **Firma** de SRC-GRUA y SRC-PERDIDOS
  son byte a byte las de antes; las lecturas del 2026-12-13 están anotadas con
  sus bytes y tipos de contenido, los paquetes declarados y «por decidir» en
  **19** con la lista cuadrada.

## Seguimiento que este PR deja anotado (no lo arregla)

`ecopoint` (DIA-01) y `water` (DIA-04) siguen marcados como «fuente
pendiente» en la tabla de tipos nombrando tareas ya **hechas**, y sus fuentes
no se pueden vigilar con datos: el calendario de ecopuntos es un PDF imagen y
los cortes no se publican por calle. El rótulo engaña. La corrección honesta
es cambiar el `Pending` por la razón (o retirar el tipo), y va en la tarea de
pulido de vigilancias, no en este PR.

También queda fuera del alcance del PR el texto de `docs/ARRANQUE.md` §2, que
es del dueño y cita su mensaje: no se toca.
