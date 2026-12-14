# DIA-06 · `towing` y `lost-found`: depósito, tasas y objetos perdidos

Ola 6B (vida diaria). Comandos `towing` (atajo `grua`) y `lost-found` (atajo
`objetos-perdidos`). Fuentes SRC-GRUA y SRC-PERDIDOS, más el horario del
depósito desde SRC-EQUIP. Rama `al/dia-06-grua-perdidos`.

## Specs

**S1 — `docs/ARRANQUE.md` §5, filas de los comandos (verbatim):**

> | `towing` | `grua` | Depósito de vehículos: dónde, teléfonos, horario, documentación y tasas según el caso. Cuando exista la consulta por matrícula, se añade |

> | `lost-found` | `objetos-perdidos` | Oficina, horario y procedimiento |

**S2 — `docs/ARRANQUE.md` §2, filas de las fuentes (verbatim):**

> | SRC-GRUA | Grúa y depósito municipal de vehículos | Dónde está el depósito, teléfonos, horarios, documentación y tasas por caso (mal estacionado, inmovilizado, robado recuperado, en subasta). No hay consulta por matrícula en línea: la web dice que "en breve" habrá una plataforma | Fichas de trámite HTML; tasas en la ordenanza fiscal | **[V]** fichas; vigilar cuándo sale la consulta en línea |

> | SRC-PERDIDOS | Objetos perdidos (Policía Local) | Oficina, horario y cómo se devuelven los objetos. Consulta en línea anunciada ("en breve"), todavía no existe | HTML | **[V]** |

**S3 — `docs/ARRANQUE.md` §15, fila del backlog (verbatim):**

> | DIA-06 | `towing` y `lost-found` (fichas y tasas; vigilancia `service-online`) |

**S4 — `docs/ARRANQUE.md` §5, reglas que tocan a estos comandos (verbatim):**

> - La salida legible es la de por defecto y `--json` es el contrato.
> - Nada de datos personales. Lo que la fuente no publica va en `meta.notice`.

**S5 — `AGENTS.md` §5.1, restricciones duras que el PR tiene que dejar en verde
(verbatim):**

> | Cada fuente vive en un solo paquete: `internal/source/<fuente>/`. Ningún otro paquete conoce su HTML, RSS, JSON o PDF | `internal/archtest` (test de imports) |

> | `cli`, `mcp` y `tui` solo hablan con `internal/app` | `internal/archtest` |

> | Todo comando que imprime datos tiene renderer legible, golden de texto y golden de JSON | `internal/cli/render_test.go` |

> | La salida de cada comando valida contra su JSON Schema; los golden files están al día | `make golden` en `make check` |

> | Todo comando de `--help` tiene entrada en `docs/feature-map.md` | `scripts/check_feature_map.sh` |

**S6 — `AGENTS.md` §5.1, gate legal (verbatim):**

> | Una fuente sin fila firmada en `docs/legal.md` no puede tener paquete en `internal/source/` | `scripts/check_legal.sh` |

**S7 — el límite del dueño (verbatim de su mensaje de la ola):**

> LÍMITES: nada inventado (lo que la fuente no publica va en meta.notice); no firmes ni reescribas la firma de docs/legal.md (anota las lecturas en origen con fecha, P-12); ante 403/WAF/anti-bot/timeout, para y pregunta con la URL exacta; no `git push --force` sin autorización; no toques main; nada escucha en 0.0.0.0 en tests; un test con PDF debe pasar sin pdftotext.

**S8 — el dueño fijó el orden de la ola (verbatim):**

> 2) Ola 6B, en este orden: DIA-05 ZBE (la ordenanza ya está en normativa; falta la FAQ), DIA-02 equipamientos, DIA-03 callejero, DIA-04 cortes de agua, DIA-06 grúa y objetos perdidos. Cada una: captura en origen primero (una petición por recurso) y, si la forma no está, SPIKE antes de escribir el parser.

## Tasks

| T | Qué | Specs | Ruta |
|---|---|---|---|
| T1 | Capturas en origen de las tres fichas y su ficha de captura | S2, S7 | `testdata/grua/`, `testdata/perdidos/` |
| T2 | `internal/source/grua`: parser de la ficha de trámite (dónde, tasas verbatim, documentación, anexos) | S2, S5 | `internal/source/grua/` |
| T3 | `internal/source/perdidos`: parser de la página de contenido (procedimiento, horario, oficina, aviso de la consulta en línea) | S2, S5 | `internal/source/perdidos/` |
| T4 | `internal/app`: casos de uso `Towing` y `LostFound`, con el horario del depósito leído del paquete `equip` (DIA-02) y no duplicado | S1, S4 | `internal/app/towing.go`, `internal/app/lostfound.go` |
| T5 | `internal/cli`: cuerpos de los dos comandos, renders, `--json`, `--jsonl`, esquemas y goldens | S1, S4, S5 | `internal/cli/towing.go`, `internal/cli/lostfound.go` |
| T6 | Herramientas MCP de solo lectura y Feature Map de los dos | S5 | `internal/mcp/`, `docs/feature-map.md` |
| T7 | Lecturas en origen anotadas en las filas SRC-GRUA y SRC-PERDIDOS (sin tocar la firma) | S6, S7 | `docs/legal.md` |
| T8 | Vigilancia `service-online` (cuándo aparece la consulta por matrícula y el portal de objetos perdidos) | S3 | `internal/watch/` |

## Log

**L1 · captura en origen del 2026-12-13 (tres peticiones, una por recurso, todas 200).**
Ficha de trámite de la retirada (70 423 B), ficha de equipamiento del depósito
(66 396 B) y página de objetos perdidos (61 643 B). Anonimizadas las tres.

**L2 · son TRES formas distintas, no una con modos.** La ficha de la grúa es
`node-type-tramites` (campos `field-tramite-*`), la del depósito es
`node-type-equipamientos` y la de objetos perdidos es `node-type-contenidos`
(cuerpo Drupal estándar). `towing` y `lost-found` llevan **parser propio**, y
el horario del depósito se lee del paquete `internal/source/equip` que ya
existe (DIA-02) en vez de copiar su parser: una sola fuente, un solo parser.

**L3 · las tasas se citan, no se calculan.** La ficha publica las tarifas en
`<li>` y remite a la ordenanza fiscal. El comando sirve las líneas publicadas
verbatim, con su remisión, y no suma, no redondea ni elige «según el caso»
por nadie: el caso lo dice la persona.

**L4 · el horario del depósito llega por otra ficha.** «Nunca cierra.» está en
el equipamiento, no en la ficha del trámite. Se sirve con su fuente y su
fecha; si el índice de `places` no tiene el equipamiento, `meta.notice` lo
dice en vez de inventar un horario.

**L5 · lo que ninguna de las dos publica.** La consulta por matrícula y la
consulta de objetos perdidos en línea están anunciadas («en breve») y **no
existen**: `meta.notice` lo dice y la vigilancia `service-online` queda para
avisar cuando aparezcan. La oficina de objetos perdidos no publica teléfono
propio ni tasas.

**L6 · T8 (`service-online`) se queda sin cablear en esta ola (decisión del
worker, 2026-12-13).** El tipo ya existe desde WATCH-02 en
`internal/watch/kind.go`, con su intervalo mínimo (7 días), su forma de
asunto y su marcador `Pending: "DIA-06"`; el contenido del aviso ya cumple
P-07 (el motor de `internal/watch/engine.go` sirve solo el par título/URL
recortado). Cablear las dos páginas exige añadir la sonda al mapa de
`watchProbes` y al armado del `Runner` en `internal/app/watch.go`, que no
está en las superficies de edición autorizadas de DIA-06 (las de `internal/
app` son `towing.go`, `lostfound.go`, `notices.go` y sus dos tests).
Poner la sonda en otro sitio (una segunda vía dentro de `internal/watch/`, u
otro punto de composición) sería exactamente el «segundo mecanismo» que el
encargo prohíbe. La fila del tipo se queda como está (pendiente de DIA-06):
`watch run --type service-online` sigue fallando cerrado con el error de uso
que nombra la tarea, que es honesto; no se toca `internal/watch/`. La
cableación queda para una ola con `internal/app/watch.go` en superficie.

**L7 · T8 (`service-online`) cableada (worker, tras L6, con
`internal/app/watch.go` en superficie esta vez).** La sonda entra en el mapa
de `watchProbes` (`internal/app/watch.go`) y cae el marcador
`Pending: "DIA-06"` de `internal/watch/kind.go`: `watch run --type
service-online` consulta hoy. **Qué vigila:** las dos páginas cuyo servicio
en línea está anunciado y no existe — la consulta por matrícula del depósito
(SRC-GRUA, la ficha de trámite) y la consulta de objetos perdidos en línea
(SRC-PERDIDOS) —, leídas por los clientes ya cableados en `App` (`a.towing`,
`a.perdidos`); la sonda no vuelve a parsear HTML. **El asunto** es el filtro
de texto plano del tipo (SubjectGrep), aplicado plegado (tildes y
mayúsculas, el `filter.Fold` de la casa) sobre el texto que dispara la
detección; vacío, el valor por defecto documentado es el propio wording que
las capturas publican para cada servicio: «portal on line» en la página de
objetos perdidos y «matrícula» en la ficha. **Promesa o servicio:** la página
de perdidos lleva la promesa en el mismo wording («En breve dispondremos…»),
así que un párrafo del portal que aún lleva «en breve» o «próximamente» es
solo el anuncio y no es entrada; la ficha no publica wording de promesa, así
que la señal es un enlace de su campo de anexos cuya etiqueta nombra la
matrícula. Mientras ambas páginas solo prometen, la sonda responde cero
entradas (dato, no error) y el motor, tal como está, registra el paso 0 → 1
cuando una aparece. **Cada entrada** lleva id estable por página, estado
«disponible», el día de la «Última actualización» si la fuente lo publica y
**solo el par P-07** (el título que escribe la página y la URL de la
página): nunca contenido de terceros ni el texto del anuncio como si fuera
servicio. **Límites honestos:** una consulta publicada fuera del campo de
anexos de la ficha o fuera de un párrafo «portal on line» de la página es
una web cambiada (código 7) o queda sin ver; el wording que documentan las
capturas es lo que la sonda vigila, y el asunto de la persona lo estrecha.
Quedan fuera de las superficies de esta tarea y siguen nombrando DIA-06
como pendiente (stale ahora): la línea de ayuda del tipo en el `watchLong`
de `internal/cli/watch.go` y la fila de `watch` de `docs/feature-map.md`,
más la fila de la fuente en `docs/ARRANQUE.md` §15, que el dueño cierra al
revisar la ola.

**L8 · Corrección de la revisión adversa (worker, tras L7; seis hallazgos
JD-A, ninguno bloqueante).**
- **JD-A-001 (el 0 → 1 ahora produce un evento).** El motor
  (`internal/watch/engine.go`) ya no se va sin guardar cuando la sonda
  responde cero entradas: esa ejecución guarda el estado de la vigilancia
  con la referencia vacía (id y hash vacíos, el sello de la ejecución, los
  mismos campos que siempre guarda) y su notice lo dice («se guarda la
  referencia y se avisará cuando la publique»). Así, la primera ejecución
  que ve una entrada compara contra esa referencia y **entrega** el evento
  por los sinks, en vez de tomarla por línea base. El resto del contrato
  no cambia: la primera ejecución con entradas sigue siendo línea base
  sin aviso, un cambio de ancla o de huella entrega una vez por sink, y un
  sink que falla no mueve el estado. Test nuevo:
  `TestRunZeroEntriesThenOneDeliversTheTransition`
  (`internal/watch/engine_test.go`); `TestRunEmptySource` pasa a fijar
  además que la ejecución vacía guarda la referencia vacía.
- **JD-A-002/JD-A-003/JD-A-004 (documentación al día).** Las filas
  `## towing` y `## lost-found` de `docs/feature-map.md` dicen hoy
  «T1-T8» (T8 está cableado desde L7) y la fila de `lost-found` corrige la
  forma de la puerta: el código 7 cubre procedimiento, «Horario» y
  oficina; si lo que la página pierde es el anuncio del portal, se sirve
  con el hecho sin fijar (`online_query_announced: null`, notice de
  `LostFoundOnlineUnpublishedNotice`) y lo vigila `service-online`. La
  fila de `service-online` de README.md ya no dice «fuente pendiente».
- **JD-A-005 (atribución honesta).** Ninguna de las dos capturas de
  `testdata/grua/` contiene el anuncio («en breve», «matrícula»,
  «plataforma»: comprobado con grep). La notice de `towing`
  (`TowingNoOnlineLookupNotice`), su ayuda (`internal/cli/towing.go`), la
  descripción de la herramienta MCP y la fila del Feature Map dicen ahora
  que el **inventario del proyecto** registra el anuncio del Ayuntamiento
  y que las fichas capturadas el 2026-12-13 no lo publican; nunca se
  atribuye a una página una redacción que no lleva.
- **JD-A-006 (semántica elegida: una página por vigilancia).** El asunto
  es obligatorio por la forma del tipo (SubjectGrep, que la tabla de
  `internal/watch/kind.go` fija y esta ronda no toca), así que el valor
  por defecto vacío era inalcanzable; y un asunto no puede estrechar las
  dos páginas a la vez («portal on line» y «matricula» nunca coinciden).
  La sonda queda: **una vigilancia vigila una sola página** y el asunto
  plegado la nombra — «matrícula» selecciona la ficha del depósito (la
  señal es un anexo cuya etiqueta nombra la matrícula), «portal» la página
  de objetos perdidos (la señal es un párrafo con «portal on line» sin
  promesa). Un asunto que no nombra ninguna (o nombra las dos) es error de
  validación que cita las dos redacciones, y la sonda no lee ninguna
  página para él: no queda ningún valor por defecto inalcanzable en el
  código. La semántica está en la ayuda de `towing` y de `watch`
  (`internal/cli/watch.go`, línea del tipo) y en esta fila; la ayuda de
  `lost-found` no menciona la vigilancia y queda como está.
  Tests: `TestWatchServiceOnlineProbeSelectsThePageWithTheSubject` y
  `TestWatchServiceOnlineProbeRequiresASubjectThatNamesOnePage`
  (`internal/app/watch_test.go`), que sustituyen al de estrechar con el
  asunto.
- **JD-A-007 (sonda honesta).** El comentario de la comprobación de la
  ficha ya no dice que una consulta fuera del campo de anexos es «una web
  cambiada (código 7)": el parser sigue casando la forma capturada y la
  sonda respondería cero entradas en silencio; el comentario dice qué no
  se ve. Y la comprobación de promesa («en breve», «próximamente») se
  aplica a las dos ramas: un anexo que anuncia la consulta como promesa ya
  no se reporta como «disponible»
  (`TestWatchServiceOnlineProbeTakesAPromiseForNoService`).
- **Quedan fuera de las superficies de esta ronda y siguen llevando la
  frase sustituida por JD-A-005 (para regenerar en otra ola):** el pin
  `towingNotice` de `internal/cli/towing_test.go` y los goldens
  `internal/cli/testdata/golden/towing.{txt,json,jsonl}` (la muestra que
  fijan lleva su propia copia del texto), y la `description` de
  `schemas/towing.json`. Los tests siguen en verde porque los goldens
  fijan una muestra propia, no la notice real del binario.
