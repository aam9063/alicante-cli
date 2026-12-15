# VIV-03 · review

`housing promotions`: la lista curada de promociones, cada estado con su
evidencia. Rama `al/viv-03-promos`. Ola 5B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra las capturas servidas en `127.0.0.1` y
tiendas aisladas. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez confirmó lo que el dueño marcó como duro:
`schemas/housing_promotion.json` (la entidad §4) está **byte-idéntico a `dev`**
y el ítem del comando vive en su fichero nuevo; la celda de Firma de SRC-PROMO
no se toca y las lecturas del 2026-12-14 cuadran con los ficheros commiteados,
con «por decidir» bajando de 16 a 15; la **regla dura** (estado con
`status_date` y al menos una evidencia con URL) está pinneada sobre los **datos
reales**, no sobre structs a mano; cada frase y fecha es verbatim de su captura
(incluido el `&nbsp;` del portal en la dateline, que `\s` no casa sin plegar
U+00A0); el parser corta con `source_changed` cuando falta una parte; los
filtros son literales plegados; la tool MCP tiene **test stdio** y deja los XDG
vacíos; y ninguna salida dice «cumples» ni lleva datos personales.

Las dos medias eran **de veracidad**, no de forma, y se resolvieron con una
decisión de diseño: El Portón es **una** promoción con **dos** evidencias.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/source/promociones/list.go` | La entrada de El Portón de 2025-12-15 se servía como **«entregada · 2025-12-15»**, pero su captura no dice entregada: dice que las obras **terminaron** y que empieza el proceso de selección, con el objetivo de entregar las llaves en febrero. El vocabulario publicado (§4) **no tiene «terminada»**, así que el estado se estiraba en silencio y la frase citada debajo lo contradecía. `--status entregada` devolvía dos entradas de El Portón como si ambas acreditaran una entrega. | **Corregido**: El Portón es **una entrada con dos evidencias** en orden de publicación — la de las obras terminadas como historial y la de las llaves entregadas (2026-04-01) como evidencia del estado servido; el estado y `status_date` salen de la **última**. El render marca las anteriores como historial y el comentario de «cómo añadir una entrada» dice que un estado nuevo de una promoción conocida es una evidencia nueva en su entrada. |
| JD-A-002 | media | `internal/app/housing_promotions.go`, `schemas/housing_promotion_item.json` | La regla del Log L5 —cuando las dos fechas que trae una pieza difieren, **se dicen las dos**— se cumplía en el parser pero **no en la respuesta**: el ítem solo llevaba `article:published_time` y la fecha escrita en el texto (que es justo donde difieren las dos de El Portón: 13-12-2025 y 31-03-2026) nunca aparecía. El README afirmaba «las dos se sirven» cuando todavía no era cierto. | **Corregido**: cada evidencia lleva **las dos** fechas (`date` del meta y `dateline` del texto, campo nuevo en el esquema del ítem, que es nuevo en esta rama); el render las muestra cuando difieren y dice cuál es cuál, y los tres goldens se regeneraron. |
| JD-A-003 | aviso | `internal/app/housing_promotions.go` | `--status "entregada hoy"` pasaba el filtro de vocabulario (aceptaba contención en los dos sentidos) y respondía «0 promociones» con código 0 — la respuesta vacía que parece dato que el propio rechazo quiere evitar. | **Corregido**: el filtro va en un solo sentido, como el emparejador; un estado fuera del vocabulario sale con **código 2** nombrándolo. |
| JD-A-004 | aviso | `internal/source/promociones/list.go` | El doc comment prometía «una entrada por promoción» y había **cinco entradas para cuatro promociones** (El Portón dos veces), así que `--status entregada` decía «2 promociones». | **Corregido** por la unificación de JD-A-001: **4 entradas = 4 promociones**, y el comentario del tipo describe los dos campos (varias evidencias en orden de publicación). |
| JD-A-005 | aviso | `testdata/promociones/README.md` | La columna de **bytes** no coincidía con los ficheros commiteados (ni explicaba qué medía). | **Corregido**: recalculada desde los ficheros commiteados (67 188 / 68 850 / 69 697 / 67 472 / 67 181) y con una línea que dice qué mide (el tamaño commiteado, con el comentario de captura y el barrido). |
| JD-A-006 | aviso | `docs/feature-map.md`, `internal/app/housing_promotions.go` | El ARRANQUE §2 dice de calle Ceuta «32 VPP adjudicadas en septiembre de 2026» y el comando sirve `licitacion · 2025-03-13` sin decir nada de la discrepancia. | **Corregido sin servir lo no capturado**: la lista solo sirve lo que una captura sostiene; la discrepancia se declara en las trampas del Feature Map, en una frase del aviso y en el Log L8. |
| JD-A-007 | aviso | `internal/app/housing_test.go`, `internal/source/promociones/list.go` | AGENTS.md §5.1 dice que la regla dura de vivienda está pinneada en `internal/app/housing_test.go` y el pin real vivía en `housing_promotions_test.go` y `list_test.go`: puntero roto. | **Corregido**: `housing_test.go` tiene su propio pin de la regla dura para los datos curados de promociones, y el comentario de `list.go` nombra los tres ficheros. |
| JD-A-008 | sugerencia | `internal/cli/housing.go` | `--refresh` y `--offline` se aceptaban como no-ops silenciosos. | **Corregido**: código 2 con la razón (la lista es dato del repositorio: ni red ni caché). |
| JD-A-009 | sugerencia | `internal/source/promociones/list_test.go` | El test que contrasta cada estado con su captura solo miraba la primera evidencia. | **Corregido**: recorre **todas** las evidencias de todas las entradas (ahora que una entrada puede tener dos, importa). |

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde; `go test ./internal/model/` verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0**.
- Con el binario y tiendas aisladas: `housing promotions` → **4 promociones**,
  El Portón con sus dos evidencias y las dos fechas de cada una;
  `--status entregada` → **1** (El Portón, 2026-04-01); `--status "entregada
  hoy"` → código 2; `--refresh` → código 2; `--json` con `date` y `dateline`
  por evidencia; grep de «cumples»/«tienes derecho»: ausente.
- `git diff dev -- schemas/`: solo el fichero nuevo del ítem (la entidad §4
  intacta). `git diff docs/legal.md`: firma de SRC-PROMO byte a byte la de
  `dev`; lecturas anotadas y «por decidir» en 15 con la lista cuadrada.
