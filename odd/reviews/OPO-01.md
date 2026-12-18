# Review report: OPO-01

- **Reviewer:** subagente de review independiente (`jd-judge-a`, contexto limpio, solo lectura) + ronda de correcciones aplicada por `gentle-ai-worker`
- **Date:** 2026-12-11
- **Scope reviewed:** `dev..8ffe726` en `al/ola2-04-oposiciones`: `internal/source/oposiciones/`, `internal/app/jobs.go`, `internal/cli/jobs.go`, el vocabulario nuevo en `internal/model/employment.go`, los goldens y el feature map

## Hallazgos

| Severity | File:line | Finding | Proposal |
|---|---|---|---|
| **major** | `internal/source/oposiciones/parse.go` | **Pérdida silenciosa de convocatorias.** `cardSplit` parte el cuerpo solo por `<div class="convocatoria`. Si la etiqueta de apertura de una tarjeta deja de casar —el riesgo que SPIKE-04 señala como principal— su contenido se fusiona con el segmento anterior, la tarjeta rota nunca genera segmento y el comando devuelve **N−1 convocatorias con código 0**. Los tests de mutación cubrían enlace, estado y plazas ilegibles (que fallan alto), pero no este modo, el único que devuelve *menos* datos sin avisar. | **Corregido.** Tras extraer, se cuentan los enlaces del cuerpo completo y se aborta con `source_changed` si el total no cuadra con el número de tarjetas (hoy 126 = 126 = 126). Test de mutación que rompe una clase de contenedor y exige el código 7: antes devolvía 125 en silencio. |
| minor | `internal/app/jobs.go` | `--group` no validaba su vocabulario mientras `--status` y `--shift` sí: `--group A9` devolvía cero resultados con código 0, que es justo el «filtro que responde vacío sin decir nada» que la tarea prohíbe. El esquema además anunciaba un grupo «E» que la fuente no publica. | **Corregido.** Validado contra los seis observados con el mismo error de uso que lista los válidos; el «E» fuera del esquema. |
| minor | `internal/app/jobs.go` | `--shift diversidad_funcional` era un valor válido que ninguna tarjeta puede producir: existía el filtro, se anunciaba en el error de uso y devolvía siempre cero. | **Corregido.** Retirado del conjunto válido de este comando; el token del modelo se queda para las bolsas (OPO-03). Ayuda, mensaje de error y conjunto válido dicen lo mismo. |
| minor | rama frente a `dev` | El diff frente a `dev` presenta una reversión de `.github/workflows/ci.yml` que no es de esta tarea: la rama se cortó antes de que entrara el cambio de CI. | **Aclarado, sin cambios.** GitHub aplica al mergear solo los commits de la PR, que no tocan `ci.yml`; el árbol resultante conserva el cambio de CI. Rebasear obligaría a force-push sin aportar nada. |
| nit | `internal/source/oposiciones/parse.go` | Una convocatoria repetida dos veces en el listado **aborta todo el comando** con código 7 en vez de deduplicar. | **Mantenido a propósito** y fijado con test de mutación: deduplicar en silencio sería decidir por el lector cuál de las dos vale. |
| nit | `--open` | El worker definió `--open` como `plazo_instancias`. El revisor lo considera defendible: es el único estado en que se pueden presentar instancias. Deja fuera las de `publicacion_bases` y no conoce la fecha exacta del plazo, que vive en la ficha (OPO-02). | **Aceptado** y documentado en la ayuda del flag y en el feature map. |

## Veredicto

Approve after one correction round → **cumplido**. El revisor verificó el corazón del trabajo contra evidencia independiente, no contra sí mismo: el parser coincide **126 de 126** con el JSON derivado del SPIKE; la trampa de las cabeceras está neutralizada estructuralmente (el parser ni las lee) y fijada con el caso real de Aparejador/a, cuya cabecera dice «PROM. INTERNA» y cuyo turno es Libre; la identidad es la terna `(anyo, nconv, idconv)` en todos los caminos, con tres casos de `idconv` repetido; los vocabularios son cerrados, totales y ruidosos ante un valor nuevo (probado con «Fase inventada»); y la política de datos está impuesta por estructura —el cliente exporta solo `Fetch` y `SourceURL`, y un test escanea el paquete buscando las URLs de las listas de admitidos.

El major era exactamente el fallo que un test tiene que cazar antes de que la web cambie: perder convocatorias sin error. Ahora es imposible sin un código 7.

### Not verified

- Comportamiento en vivo contra `w3.alicante.es`: el test `live` existe tras la etiqueta pero no se ejecutó en la review.
- Las fichas (`oposicion.php`), el historial de estados, los documentos y `jobs show`: son de OPO-02, no de esta unidad.
- `make e2e` y el arnés de capturas: llegan con su propia tarea.
- Los códigos 5, 6 y 7 están afirmados por tests, no comprobados a mano contra el servidor real.
