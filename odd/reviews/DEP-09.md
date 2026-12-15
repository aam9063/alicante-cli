# DEP-09 · review

La pista de atletismo del Estadio Joaquín Villar y la vigilancia `track`:
`sports track [status|hours|rules|tickets|closures]` con alias `pista` y `atletismo`,
el paquete de fuente en `internal/source/dep-web/` (ficha, protocolo PDF y página
`contenidos`), el esquema `schemas/sports-track.json`, la tool MCP `sports_track` y
la vigilancia `track` activada. Rama `al/dep-09`, worktree
`alicante-cli-wt/dep-09`, ola 5C (deportes).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), sobre los dos commits de la rama y con el binario contra las
capturas servidas en `127.0.0.1`. Una ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez comprobó ejecutando: `archtest` (11.4 s),
`internal/tui`, `lint_comments.sh` y `check_feature_map.sh` en verde; la celda de
firma de `docs/legal.md` de la fila SRC-DEP-PISTA idéntica byte a byte a `dev` con
sus 10 columnas; `open_now` es `null` en las cinco secciones y la salida lo dice; el
periodo se sirve sin año inventado (`--10-01 → --06-15`); la tarifa del protocolo es
la del PDF (entrada 2,35 €, abonos de 5/10/20/30 usos a 9,60/18,15/33,40/48,65 € con
caducidad de 9 meses); las bonificaciones se citan sin concluir elegibilidad; una
sección desconocida sale con código 2 nombrando las cinco; `--offline` sin caché con
código 6; la tool MCP es de solo lectura y su test llama al handler; y el tipo `track`
ya no está en `Pending` y su sonda devuelve las dos páginas estables ordenadas por
día descendente.

## Hallazgos

- **JD-A-001 · aviso (flaky preexistente, ajeno a este PR) ·
  `internal/cli/taxes_test.go:166`.** `TestTaxesCalendarEndToEnd` falló dos veces en
  ejecuciones completas del paquete `internal/cli` en esta rama y luego pasó en
  cuatro completas, en aislamiento (8/8) y en `dev` (2/2). El normalizador
  `sameAnswerWithoutFreshness` solo borra `meta.retrieved_at` y `meta.age_seconds`,
  así que otro campo dependiente de la frescura difiere y el test no imprime el
  diff. Es el flaky ya anotado en el estado del roadmap; no se toca aquí y queda
  como deuda con la pista de la causa.

- **JD-A-002 · aviso · `docs/legal.md` (fila SRC-DEP-PISTA).** La celda «Paquete»
  seguía diciendo «dep-pista/ (por decidir)» cuando la columna nombra el paquete que
  consume la fuente. *Corregido:* «internal/source/dep-web/ (la pista, misma
  fuente)». Firma y número de columnas intactos (`check_legal.sh` en verde).

- **JD-A-003 · sugerencia · `internal/app/sports_track.go` y
  `schemas/sports-track.json`.** El campo `Links` era superficie muerta: el caso de
  uso nunca rellena `links` ni lee la página `contenidos` (la lee la vigilancia).
  *Corregido:* se quitan el campo `Links` y la propiedad `links` del esquema.

- **JD-A-004 · sugerencia · `internal/source/dep-web/parse_track.go:219`.** Una
  noticia de aviso sin año resolvía la fecha con el `og:updated_time` de la página,
  que es el día en que el portal tocó la página, no el del aviso (roza el «no
  inventar»). *Corregido:* sin año explícito la fecha queda vacía (`notice.date`
  `null`), con su test(`TestAvisoDateOfNeverInventsAYear`).

- **JD-A-005 · sugerencia · `internal/source/dep-web/parse_protocol.go`.** El
  comentario de `Engine`/`Quality` decía que eran «las marcas que lleva la
  respuesta» y la respuesta no las lleva. *Corregido:* el comentario dice lo que
  ocurre (el cliente las registra con la lectura y la respuesta no las sirve).

## Ronda 2 · lo que cazó el CI de ubuntu (sin `pdftotext`)

El PR falló en el runner de ubuntu y pasó en windows y en local. Causa: en local
está `/mingw64/bin/pdftotext` y el motor del repo lo prefiere; el runner de ubuntu
no lo tiene y cae al lector Go de `internal/pdftext`, que sirve el texto con un
token por línea (`PROTOCOLO\n \nDE\n \nUSO…`) y con un espacio antes de los dos
puntos de la tarifa (`Entrada 1 uso : 2,35€`). El parser buscaba las marcas
literales sobre el texto sin colapsar los saltos de línea y respondía
`source_changed`. Eso violaba la regla dura de que un test con PDF pase sin
`pdftotext`.

*Corregido:* el texto del protocolo se normaliza colapsando los espacios en
blanco (`spaceRuns`), el título se lee como primera frase (vale para las dos
maquetas) y las dos regex de tarifa toleran el espacio antes de los dos puntos.
Se añadió `TestParseTrackProtocolIsLayoutIndependent`, que parsea la misma
captura en las dos maquetas y exige los mismos hechos; la suite de `dep-web`,
`app` y `mcp` se verificó con `PATH` sin `pdftotext` (motor Go) y con él.
