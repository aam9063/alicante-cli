# PUB-06 · review

`bulletin dogv`: un día sin publicación no es «la web cambió». Rama
`al/pub-06-dogv-empty`.

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario ejecutado contra un servidor local de capturas.

## Veredicto

**Aprobado tras corregir.** La primera pasada devolvió «cambios necesarios» con
un hallazgo medio de comportamiento que era real: la excepción se había escrito
como «cabecera sin número y sin fecha», que se tragaba también un
`{"error":"fallo interno","codigo":500}` servido con 200 y lo presentaba como
«el DOGV no publicó número». Ahora la excepción es **solo el documento vacío que
la fuente envía de verdad** (las tres secciones presentes y literalmente
`null`), y todo lo demás sigue siendo código 7 con su issue.

## Hallazgos

| ID | Severidad | Dónde | Qué era | Estado |
|---|---|---|---|---|
| JD-A-001 | media (puerta de CI) | `odd/reviews/PUB-06.md` | Faltaba el informe (S8/T4); `require_review.sh` lo pide con el ID en el título. | **Corregido**: es este fichero. |
| JD-A-002 | media | `internal/source/dogv/parse.go` | La detección del día vacío aceptaba cualquier 200 sin cabecera numérica: un sobre de error o una forma nueva se habrían presentado como «fin de semana», silenciando un 7 que debía abrir issue. | **Corregido**: `isEmptyDocument` exige que `cabecera`, `disposiciones` y `fechaSumario` estén presentes y sean literalmente `null`; cualquier otra cosa cae en el error de siempre. Test de tabla con seis bordes, incluido el sobre de error. |
| JD-A-003 | baja | `internal/cli/bulletin.go` | El comentario «The BOE branch keeps the PUB-03 output byte for byte» quedó falso: el pie con `meta.notice` es compartido y el golden del BOE cambió. | **Corregido**: el comentario dice ahora lo que pasa y por qué. |
| JD-A-004 | sugerencia | `internal/source/dogv/parse_test.go` | La tabla de formas rotas no fijaba el borde exacto de la excepción. | **Corregido**: los seis casos nuevos incluyen «cabecera sin número + disposiciones `null` + fecha presente → 7» y «cabecera `null` + disposiciones `[]` → 7». |
| JD-A-005 | sugerencia | spec S4 | S4 decía «nulo/vacío» y el código solo acepta `null`. | **Corregido**: S4 dice ahora la forma exacta y por qué no se amplía a `[]`. |

## Verificación

- `bash scripts/check.sh`: **exit 0**.
- **Con el binario** (reloj del sistema, domingo 2026-12-13):
  `bulletin dogv --since 2026-12-12` → **exit 0**, sin anuncios y pie con «El
  DOGV no publicó número en 2 de esos días (fin de semana o festivo)»;
  `--json` con el aviso en `meta.notice`; `--since 2026-12-11` con un día
  laborable sigue sirviendo lo que la fuente publica.
- Formas rotas: `{"error":"fallo interno","codigo":500}` con 200 → **exit 7**
  (antes daba 0); cabecera sin número y fecha presente → 7; `{}` → 7; sección
  ausente → 7.
- Captura `testdata/publicaciones/dogv/dia_vacio.json`: es el cuerpo real del
  2026-12-12, sin datos sensibles.
- Goldens de `bulletin` y `bulletin-dogv` al día; el resto de la suite intacta.

## Riesgo

`Risk: item 3` — el cambio toca el render compartido de los boletines (el pie
con `meta.notice`), que también usa `bulletin boe`; sus goldens se actualizaron
y el comportamiento es el mismo salvo la línea del aviso, que el resto de filas
ya imprime. El parser gana un caso estricto y no relaja ninguno.

## Seguimiento

- Ninguno abierto. El `dogv` en día laborable ya no da código 7: el fallo que se
  veía el 2026-12-12 era un sábado leído como forma rota.
