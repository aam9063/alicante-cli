# DEP-01 · review

El calendario de la temporada deportiva: `sports calendar [--season] [--for
personas|menores|entidades]` (alias `deportes calendario`), que cruza la página de
actividades (ventanas de la temporada) con el listado de trámites de la Concejalía
(una fila por trámite con su plazo). Rama `al/dep-01`, worktree
`alicante-cli-wt/dep-01`, ola 5C (deportes).

Revisor: subagente de contexto limpio, solo lectura, rol adversarial
(`jd-judge-a`), con el binario contra las capturas servidas en `127.0.0.1`. Una
ronda de correcciones.

## Veredicto

**Aprobado tras corregir.** El juez verificó ejecutando: `check.sh` en verde,
`gofmt`/`go vet`/`staticcheck` limpios, `scan_pii`, `check_legal`,
`check_feature_map` y `check_pdf_engine` en verde; contra las capturas, las 16
entradas servidas y las **11 filas de plazo** del listado (ninguna perdida ni mal
leída, con las abreviaturas de mes en castellano), la preinscripción
2026-08-17 → 2026-09-17, el sorteo 2026-09-21, el pago 2026-09-21 → 2026-09-24
(año tomado de la temporada que la página nombra) y las vacantes 2026-09-29
(personas) y 2026-10-01 (menores); el alias imprime lo mismo; `--for` desconocido
sale con código 2 nombrando las tres audiencias y `--offline` sin caché con
código 6; el contrato `--json`/`--jsonl` correcto; la ordenación por fecha de
inicio con las entradas sin fecha al final.

## Hallazgos

- **JD-A-001 · alto · ventana de verano ignorada.** La página publica «CALENDARIO
  DE VERANO 2026 · Matriculación online: desde el 25 de mayo, a partir de las 9
  horas» y el parser solo leía las cinco ventanas de invierno: se perdía en
  silencio. *Corregido:* el verano se parsea como ventana `matriculacion` con el
  año del encabezado `CALENDARIO DE VERANO AAAA`, con su test y en el esquema
  del comando.

- **JD-A-002 · medio · audiencia inventada.** Las entradas que la fuente no
  clasifica salían etiquetadas `for:["personas"]`, contradiciendo la decisión del
  Log («lo que no se puede clasificar sale para todos») y `--for entidades`
  escondía el campus o las subvenciones de Alto Nivel. *Corregido:* lo que no
  tiene público queda con `for: []`, pasa cualquier `--for` y no se etiqueta una
  audiencia que la fuente no escribió; el esquema y los textos lo dicen.

- **JD-A-003 · medio · la guarda de la temporada no guardaba.** El comentario
  decía que perder la temporada para el parseo y el código no lo hacía. *Corregido:*
  si la página no nombra la temporada, el parseo para con `source_changed`.

- **JD-A-004 · medio · nombre de usuario de Windows en las capturas.** El HTML
  publicado por el portal enlaza `file:///C:/Users/<usuario>/Downloads/...` y
  arrastra `author-<usuario>` en tres capturas de `testdata/dep-web/`.
  *Corregido:* anonimizado con el token `[[USUARIO_OCULTO]]` en las tres. Queda
  anotado como deuda que `scripts/scan_pii.sh` no caza usuarios ni rutas locales.

- **JD-A-005 · bajo · comentario de `TestFamilyRoutesRunTheRow`.** Cita como
  ejemplo `deportes calendario`, ya implementado. *Corregido:* el comentario
  nombra ejemplos vigentes.

- **JD-A-006 · bajo · comentario en `SportsSource`.** La línea «The sports
  calendar (DEP-01)» había quedado pegada a `FetchTrackProtocol`. *Corregido:*
  separada.

- **JD-A-007 · bajo · `--season` mal formada.** `--season 2027` respondía 0
  entradas y código 0. *Corregido:* es error de uso (código 2) que pide la forma
  AAAA-AAAA.

- **JD-A-008 · bajo · huecos en los tests.** Nada fijaba el orden con entradas
  sin fecha, la forma inválida de `dayOf` ni las fechas de las 11 filas de plazo.
  *Corregido:* tests añadidos (`TestParseTramitesCalendarDatesEveryRow`,
  `TestDayOfNeverInventsADate`, `TestSportsCalendarUndatedEntriesGoLast`).

- **JD-A-009 · bajo · frescura del bloque meta.** Tomaba `retrieved_at` y `stale`
  solo de la página de actividades. *Corregido:* la lectura más antigua sella la
  respuesta y cualquiera de las dos páginas la marca `stale`.

- **JD-A-010 · bajo · faltaba este informe.** *Corregido:* este fichero.

- **JD-A-011 · bajo · cabecera de `internal/mcp/tools_deportes_test.go`.**
  Decía «the two deportes tools» con cuatro ya. *Corregido.*
