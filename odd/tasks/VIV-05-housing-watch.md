# VIV-05 · las vigilancias de vivienda: `housing-call`, `housing-renewal` y `housing-promo`

Ola 5B (vivienda). Vigilancias del motor que ya existe (WATCH-01/02): tipos
`housing-call`, `housing-renewal` y `housing-promo`. Rama
`al/viv-05-watch`.

## Specs

**S1 — `docs/ARRANQUE.md` §15, fila del backlog (verbatim):**

> | VIV-05 | Vigilancias `housing-promo`, `housing-call` y `housing-renewal` |

**S2 — `docs/ARRANQUE.md` §15, tabla de vigilancias (§5.3, extracto de los tres
tipos, verbatim de la tabla de `internal/watch/kind.go`):**

> {Kind: "housing-promo", Min: Every1Day, SubjectKind: SubjectGrep}

> {Kind: "housing-call", Min: Every1Day, SubjectKind: SubjectGrep}

> {Kind: "housing-renewal", Min: Every1Day, SubjectKind: SubjectEnrolmentDate}

**S3 — `AGENTS.md` §5.1, restricción dura de vivienda (verbatim):**

> | `housing` no acepta ni guarda ingresos, unidad de convivencia ni situación de la persona; ninguna salida dice "cumples" o "tienes derecho"; cada estado de promoción lleva `status_date` y al menos una evidencia con URL | `internal/app/housing_test.go` + golden |

**S4 — `docs/ARRANQUE.md` §5, reglas de vivienda (verbatim):**

> - Vivienda: lista requisitos con su cita, pero nunca concluyas si alguien cumple o tiene derecho; eso lo decide el Patronato o la Generalitat. Da siempre la fecha del estado de una promoción y su fuente. No pidas ingresos ni datos de la unidad de convivencia.

**S5 — `AGENTS.md` §5.1, restricciones duras generales (verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` |

> | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |

**S6 — el límite del dueño (verbatim):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S7 — el dueño preguntó por esta tarea (verbatim):**

> viv 05 porque no?

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Sonda de `housing-call`: las convocatorias de vivienda del Ayuntamiento (HousingCalls), una entrada por convocatoria abierta/cerrada con su estado y el par P-07 | S1, S2 | `internal/app/watch.go` |
| T2 | Sonda de `housing-renewal`: con la fecha de alta del asunto (`SubjectEnrolmentDate`), el recordatorio de renovación calculado con la misma aritmética de VIV-02 (aniversario real) | S1, S2 | `internal/app/watch.go` |
| T3 | Quitar las marcas `Pending` de los tipos cableados y actualizar los tests que las pinnean | S2 | `internal/watch/kind.go` + tests |
| T4 | `housing-promo`: **segunda pasada**, cuando VIV-03 esté en `dev` — la sonda que mira las noticias de las promociones de la lista curada | S1, S2 | `internal/app/watch.go` |

## Log

**L1 · el dueño preguntó por qué no estaba (verbatim):**

> viv 05 porque no?

**L2 · no había bloqueo, solo orden.** Las fuentes de `housing-call` (VIV-04) y
`housing-renewal` (VIV-02) están en `dev`; `housing-promo` necesita la lista
curada y el parser de noticias de **VIV-03**, que está en vuelo. Se arranca ya
con las dos primeras y `housing-promo` entra tras el merge de VIV-03, en la
misma rama.

**L3 · qué vigila cada una.**

- `housing-call`: si aparece una convocatoria nueva o cambia el estado de una
  (el ancla es la convocatoria con su fecha y su URL).
- `housing-renewal`: con la fecha de alta en el asunto, el día en que toca
  renovar — con el **aniversario real** (29 de febrero → 28 de febrero dos
  años después, como en VIV-02).
- `housing-promo`: una noticia nueva sobre una promoción de la lista curada.

**L4 · P-07 y nada personal.** Las entradas llevan solo el par P-07 (título y
URL de lo que publica la fuente) y la fecha; la fecha de alta del asunto de
`housing-renewal` vive en la configuración local de la persona, no en la salida
ni en un sink.

**L5 · primera pasada: `housing-call` y `housing-renewal` cableadas.** Los
dos tipos dejan de estar `Pending` en la tabla (`housing-promo` sigue
pendiente de VIV-03); la ayuda de `watch` y su fila del Feature Map lo
dicen. `housing-call` lee el cruce de `housing calls` (pmva + BDNS + DOGV,
acotado por el título publicado plegado) y responde una entrada por
convocatoria con su id, su estado — «abierta»/«cerrada» según la aritmética
del caso de uso, «desconocido» cuando la fuente no publica plazo —, el día
de la fuente y el par P-07; una fuente que no publica nada responde cero
entradas (dato, que el motor guarda como referencia 0 → 1) y una fuente que
falla viaja con su error tipado, nunca como silencio. `housing-renewal` es
aritmética local, sin red: reutiliza `housingCensusValidityEnd` (el
aniversario real de VIV-02, 2024-02-29 → 2026-02-28), el estado es el día
de renovación calculado — nunca una decisión ni un derecho — y el id se
deriva de la fecha de alta y del día de renovación; la fecha de alta no
sale del asunto en ningún otro campo (el título no la lleva, P-07) y una
fecha inválida responde el error de validación tipado. Verificado
test-first (5 pruebas de sonda en `internal/app/watch_test.go`, tabla en
`internal/watch/kind_test.go`, motor en `internal/watch/engine_test.go`),
`scripts/check.sh` en verde, y con el binario contra un servidor en
loopback con las capturas (XDG aislados): `housing-call` ve 3 convocatorias
y `housing-renewal` con alta 2024-02-29 resuelve `renovacion-censo-
2024-02-29-2026-02-28`.

**L6 · segunda pasada: `housing-promo` cableada.** El tipo deja de estar
`Pending` en la tabla, la ayuda de `watch` y su fila del Feature Map lo
dicen, y la entrada `## housing` declara las tres vigilancias con lo que
mira cada una. La sonda recorre la lista curada (datos del repositorio:
ninguna promoción fuera de ella) y lee la última evidencia de cada una a
través del cliente nuevo de `internal/source/promociones/` (cliente.go:
un RFC3339 por pieza, 24 h de caché, la URL canónica reescrita con
`ALICANTE_BASE_URL_SRC_PROMO` para el arnés de capturas), nunca HTML otra
vez; la entrada lleva el id derivado del slug («promocion-<slug>»), el
estado que la lista sirve, el día que la evidencia publica (el de su
propio sello article:published_time, truncado a medianoche) y el par P-07
de la pieza (su dc:title y su URL). El asunto acota sobre el título
publicado y el nombre plegados, como en `housing-call`; una noticia que
el portal ya no sirve (404) no produce entrada (dato, que el motor guarda
como referencia 0 → 1) y una pieza que pierde su forma o una petición
bloqueada viajan con el error tipado de la fuente, nunca como silencio.
Verificado test-first (4 pruebas de sonda en `internal/app/watch_test.go`
contra un servidor en loopback con las capturas, tabla en
`internal/watch/kind_test.go`, motor en `internal/watch/engine_test.go`,
cliente en `internal/source/promociones/client_test.go`), `go build ./...`
y `go test ./internal/... ./cmd/...` en verde, `scripts/check.sh` en verde,
y con el binario contra un servidor en loopback con las capturas (XDG
aislados): `housing-promo` con asunto «vivienda» ve las 4 promociones de
la lista (porton-entrega entregada 2026-04-01, san-gabriel en_obras
2026-01-12, ceuta licitacion 2025-03-13, rabasa en_obras 2025-04-04) y
`watch add --type housing-promo` ya no responde «fuente pendiente».

**L7 · ronda de revisión (JD-A, una ronda).**

- **JD-A-001 y JD-A-002 (medias) — el ancla del motor.** El motor ancla en
  `entries[0]` y lee la lista como «más nuevo primero», pero las dos sondas de
  listado devolvían el orden de la lista curada / del cruce: un cambio en una
  entrada que no fuera la primera (una convocatoria nueva en BDNS o DOGV, un
  re-sello de una promoción que no abre la lista) **no entregaba nada**, y en
  silencio. Corregido ordenando las dos sondas por día descendente, con el
  orden pinneado en los tests. Es el mismo tipo de fallo que el estado vacío
  del motor en DIA-06: la vigilancia existe para avisar del cambio más
  probable, y era justo el que se perdía.
- **JD-A-003**: la pasada dos estaba sin commitear; entra en el commit de la
  rama.
- **JD-A-004**: el Feature Map decía «abierto/cerrado/null» y la sonda emite
  «desconocido»; corregido el texto.
- **JD-A-005**: la «caché de 24 h» del cliente de noticias es en memoria y el
  cliente se crea por pasada: cada pieza se pide una vez por ejecución y la
  ventana no cruza dos ejecuciones. El comentario lo dice ahora tal cual.
