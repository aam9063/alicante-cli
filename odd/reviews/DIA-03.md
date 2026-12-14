# DIA-03 · review

`street`: el callejero oficial de la Guía Urbana, con la geometría en el
sistema de la fuente y los equipamientos cercanos del índice local. Rama
`al/dia-03-street`. Ola 6B.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra un servidor de capturas en
`127.0.0.1` y tiendas aisladas; la proyección verificada con un cálculo
independiente. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** Lo delicado aguantó: la proyección UTM 30N es la
serie estándar correcta (GRS80, k0 0,9996, meridiano central −3°, falso esta y
falso norte) y coincide con una implementación independiente a **<0,1 mm** en
ocho puntos del huso, incluido el meridiano central exacto (E = 500000,0000),
con ida y vuelta estable a <0,05 m; y **nunca se sirve**: la caja sale del
parse sin tocar y los equipamientos cercanos llevan solo `distance_m`. El
camino de cercanos lee únicamente el índice local de `places` — ninguna
petición de red — y declara cada ausencia (sin coordenadas, sin fecha, fuera
del radio, índice vacío o ilegible) en `meta.notice`. El cliente pide como
mucho dos veces, cero dentro de la ventana de caché, valida el código de vía
antes de construir la URL y responde `source_changed` con enlace de reporte
a cualquier pérdida de forma, incluido un GeoJSON de otro tipo. La superficie
del comando se comporta como pide la casa y el atajo 31 coincide con el
ARRANQUE.

El hallazgo que sí importaba era de **contrato**: los goldens pintaban como
elegida una vía distinta de la que el binario elige, y ningún test podía
verlo. Corregido, y el test punta a punta ahora lo impide. Los demás eran un
campo que podía salir vacío contra su propio esquema, mi propia corrección de
la prosa legal y tres frases.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media | `internal/cli/street_test.go` (muestra de los goldens) + `internal/cli/testdata/golden/street*` | Los goldens marcaban `chosen: true` en **CALLE MAYOR (C3985)** y servían su geometría, mientras la app marca el **primero del orden del servicio** (PASEO MAYOR, C3984): una salida que el binario nunca produce. Nacieron de construir la muestra a mano en torno a la única geometría capturada, y ningún test lo detectaba porque el e2e no deserializaba `chosen`. | **Corregido**: la muestra sigue la regla real, los cinco goldens regenerados, y el test punta a punta exige **exactamente un** candidato elegido, que sea C3984 y que la geometría servida sea la de ese código. |
| JD-A-002 | aviso | `internal/app/street.go` (`streetNearby`) + `schemas/street.json` | Una fila del índice sin fecha de sincronía servía `indexed_at: ""`, que no valida contra el `format: date-time` del propio esquema. Hoy no es alcanzable por `places sync` (siempre escribe la fecha), pero nada defendía el contrato. | **Corregido**: `indexed_at` es **nullable**; la ficha se sirve igual (es un equipamiento real) con `null`, el aviso cuenta las filas sin fecha, y hay test (`TestStreetNearbyWithoutADateServesNullAndSaysSo`). |
| JD-A-003 | aviso | `docs/legal.md` | Mi propia corrección de la prosa «por decidir» quedó incoherente: decía 27 y enumeraba 26, y seguía listando SRC-ECO y SRC-ZBE, que ya tienen paquete. | **Corregido**: recalculado **desde las celdas `Paquete` de la tabla** (22 pendientes, lista exacta) y fuera la frase redundante que introduje. `check_legal` en verde. |
| JD-A-004 | sugerencia | `internal/app/street.go` (aviso) | El aviso decía «a menos de 500 m» y el código incluye d = 500; con el redondeo al metro, una ficha a 499,9999 m salía como `distance_m: 500`. | **Corregido**: el aviso dice «a 500 m o menos», que es lo que el código aplica. |
| JD-A-005 | sugerencia | `internal/source/guia/parse.go` | El comentario de `itoa` quedó duplicado por la edición del staticcheck S1016. | **Corregido**: una sola frase. La línea en sí (`Suggestion(hit)`) es correcta y mínima: conversión entre dos structs de forma idéntica en el mismo paquete, sin cambio de comportamiento. |

## Verificación

- `go build ./...`; `go test -timeout 300s -count=1 ./internal/... ./cmd/...`
  verde.
- `bash scripts/check.sh > check.log 2>&1` → **EXIT=0** (gofmt, vet,
  staticcheck, govulncheck, tests, arquitectura, `scan_pii`, `check_legal`,
  `lint_comments`, `check_feature_map`, goldens y `check_pdf_engine` sin
  `pdftotext`).
- Con el binario y `XDG_DATA_HOME`/`XDG_CONFIG_HOME` aislados, contra las
  capturas servidas en 127.0.0.1:

```
$ alicante street mayor
Callejero oficial · «MAYOR» · 5 candidatos
 1  PASEO MAYOR · código C3984 ← geometría servida
…
Geometría de PASEO MAYOR (C3984):
    Tipo: MultiLineString · CRS: EPSG:25830 (UTM huso 30N)
    Caja: E 719939.1434, N 4247045.1857 → E 720205.9981, N 4247213.413
Cerca del trazo (radio 500 m, índice local de `places`):
    Sin equipamientos cercanos en el índice local.

$ alicante street mayor --json | grep -ci "latitude\|longitude\|wgs84"   → 0
$ alicante street zzzzqqq; echo $?                                        → 0 (no encontrada ≠ error)
```

- `git diff docs/legal.md`: la celda de firma («firmada el 2026-12-11 ·
  Albert (aam9063) · …») es byte a byte la de antes; la fila SRC-GUIA anota
  las lecturas en origen del 2026-12-13 (las tres respuestas con sus bytes y
  el bundle donde se descubrió el servicio) y pasa la celda «Paquete» a
  `internal/source/guia/`, con la licencia **pendiente** (P-12).

## Nota sobre el alcance de S1

`docs/ARRANQUE.md` §5 pide «nombre oficial, barrio o distrito y equipamientos
cercanos», y el servicio **solo publica el nombre y el código**: el GeoJSON no
trae `properties`. El comando sirve lo que hay y declara la ausencia, que es lo
que decidió el dueño al elegir esta fuente (L3). Si algún día el callejero
publica el distrito, entra por la misma fila sin cambiar el contrato.
