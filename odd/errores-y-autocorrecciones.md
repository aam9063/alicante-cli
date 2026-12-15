# Errores cometidos y autocorrecciones

Registro honesto de los errores de esta sesión (ola 6B, ola 6 y arranque de la
ola 5B), cómo se detectaron y qué se hizo. Se actualiza conforme aparecen más.

Formato de cada entrada: **qué pasó**, **cómo se detectó**, **por qué pasó**,
**corrección**, y **qué queda** para que no se repita.

---

## A. Errores que toqué en el código o en los datos del dueño

### A1 · Un borrador de DIA-02 escribió en tu base local real

- **Qué pasó**: un borrador intermedio de `places` cayó en `localIndex()` desde
  los tests y escribió **dos filas de prueba** en
  `%APPDATA%\alicante-cli\alicante.db`, y de paso migró esa base a
  `user_version` 4.
- **Cómo se detectó**: lo declaró el worker en su informe; lo verifiqué yo
  abriendo la base: `user_version` 4 (el esquema que embarca el código),
  `facilities` y `facilities_fts` **vacías**, y las tablas de normativa
  (15 normas, 129 artículos) y de vigilancias intactas.
- **Por qué pasó**: el caso de uso abre la base local por defecto si no le
  inyectan adaptador, y el test no lo aislaba.
- **Corrección**: el bug se arregló de raíz (un adaptador inyectado ya no cae en
  el índice real) y los tests de CLI fijan `XDG_DATA_HOME` a un directorio
  temporal —en Windows `config/paths.go` honra XDG antes de `%APPDATA%`.
- **Qué queda**: el incidente está escrito en `odd/reviews/DIA-02.md`, no
  tapado, y la regla «un test no toca la base real» viaja en cada encargo.

### A2 · Puse el atajo equivocado en una tarea

- **Qué pasó**: en `odd/tasks/DIA-03-street.md` escribí «atajo 29» cuando el
  ARRANQUE §5.4 dice `31 calle · objetos-perdidos · aviso`.
- **Cómo se detectó**: el worker lo reportó y mantuvo el 31; lo comprobé contra
  el ARRANQUE.
- **Por qué pasó**: copié el número de la fila vecina sin verificar.
- **Corrección**: el Feature Map quedó con 31 y la tarea refleja por qué.
- **Qué queda**: los números de índice se verifican en la tabla del ARRANQUE,
  no se recuerdan.

### A3 · La FAQ de la ZBE perdía una pregunta en silencio

- **Qué pasó**: mi primer parser devolvía **12** preguntas en vez de 13: la
  número 10 está escrita por el portal como `<p>1<strong>0. ¿Qué pasa…` (el «1»
  fuera de la negrita) y mi regla, que exigía el `<strong>` completo, la
  descartaba y se tragaba su encabezado como cola de la respuesta 9.
- **Cómo se detectó**: el test que fijaba 13 preguntas falló (`got 12`).
- **Por qué pasó**: regla demasiado estricta contra una página con erratas.
- **Corrección**: la cabecera se reconoce aunque fuera de la negrita quede el
  dígito del número; test propio para la pregunta 10 y para que no se trague
  su encabezado. Después la revisión encontró que la misma regla podía
  promocionar un año en negrita («2026») a «Pregunta 202»: ahora el separador
  tras el número es obligatorio.
- **Qué queda**: los dos tests (`TestParseReadsQuestionTenWithThePublishedMarkup`,
  `TestParseDoesNotPromoteABareNumberToQuestion`).

### A4 · `--label none` no servía nada

- **Qué pasó**: la selección literal de la etiqueta «sin etiqueta» buscaba
  «sin etiqueta»/«sin distintivo», pero la página escribe el caso dentro de la
  pregunta («…mi vehículo **no tiene** etiqueta ambiental?»), así que
  `--label none` salía vacío.
- **Cómo se detectó**: lo reportó el worker y lo vi con el binario.
- **Corrección**: la forma negativa publicada también cuenta; test de los dos
  casos y golden actualizado.

### A5 · El aviso de `towing` atribuía a la web un texto que no lleva

- **Qué pasó**: el aviso decía «la web del Ayuntamiento dice que «en breve»
  habrá una plataforma» para consultar por matrícula. **Ninguna de las dos
  capturas de la grúa contiene esa frase**: el dato venía del inventario del
  ARRANQUE, no de la página.
- **Cómo se detectó**: lo marcó la revisión adversarial (JD-A-005) y lo
  verifiqué con `grep` sobre la captura.
- **Corrección**: la atribución se reescribió en los **seis** sitios (aviso,
  ayuda, descripción MCP, esquema, goldens y Feature Map): «el inventario del
  proyecto registra que el Ayuntamiento anunció una plataforma… pero las
  fichas capturadas el 2026-12-13 no publican ese anuncio». La única «en breve»
  que queda es la de objetos perdidos, que **sí** está en su captura.
- **Por qué pasó**: mi tarea decía «lo que la fuente no publica va en
  `meta.notice`», pero no prohibía explícitamente atribuirle a la página algo
  que dijera el inventario. Es mi hueco de instrucción.
- **Qué queda**: la verificación con `grep` sobre la captura antes de atribuir
  una frase a una fuente.

### A6 · La URL prefirmada de S3 se imprimía en el error

- **Qué pasó**: en `bus`, la URL prefirmada del NAP **es su propia autorización**
  (lleva `X-Amz-Signature` en la query) y llegaba al texto del error en
  cualquier fallo del paso 2. El `ALICANTE_NAP_TOKEN` nunca se filtró, pero eso
  era una capacidad equivalente en un canal loggable.
- **Cómo se detectó**: revisión adversarial (JD-A-001), reproducido con un 403
  sobre un doble local.
- **Corrección**: `redactPresigned` deja host y camino y quita la query, en los
  dos caminos que metían el enlace en un error; test que exige que ni la firma
  ni la credencial AWS salgan y que el host sobreviva.
- **Por qué pasó**: mi encargo hablaba del token, no de la URL firmada; el
  hueco era de la tarea.
- **Qué queda**: regla anotada en memoria: la URL prefirmada es credencial y se
  redacta siempre.

### A7 · Reescribí dos veces un esquema publicado (y las dos lo corregí yo)

- **Qué pasó**: en DIA-04 el worker convirtió `schemas/water_outage.json` —que
  ya existía como contrato de la entidad `model.WaterOutage`— en un `oneOf` para
  meter el ítem del comando. Lo rechacé y lo partí: `water_outage.json` volvió
  byte a byte a `dev` y el ítem del comando tiene `water_handoff.json`. **En
  VIV-01 lo volvió a pasar** con `schemas/housing_program.json` (entidad del
  modelo → `oneOf` con el ítem servido).
- **Cómo se detectó**: DIA-04 a mano investigando el diff; VIV-01 igual, al
  revisar `git diff schemas/` antes de la revisión.
- **Por qué pasó**: mis tareas decían «añade `schemas/x.json`» pero **no**
  prohibían tocar uno que ya existía y que consume `internal/model` (su test de
  contrato valida contra él y `alicante schema` lo sirve).
- **Corrección**: `housing_program.json` restaurado byte a byte y el ítem del
  comando en `housing_program_cited.json`.
- **Qué queda**: pendiente añadir a la plantilla de todas las tareas de ahora
  en adelante: «si el esquema ya existe en `dev`, **no** se reescribe: el ítem
  nuevo lleva su propio fichero». Mientras tanto lo escribo a mano en cada
  tarea, y aun así volvió a pasar una segunda vez (VIV-01): la lección es que
  una instrucción en el encargo no sustituye a una comprobación en el gate.

### A8 · La prosa «por decidir» de `docs/legal.md` dos veces mal

- **Qué pasó**: al anotar SRC-GUIA edité la frase que enumera las fuentes «por
  decidir» y quedó diciendo 27 cuando enumeraba 26, y además dejando dentro
  SRC-ECO y SRC-ZBE, que ya tenían paquete. Era un error mío heredando el de
  otras tareas.
- **Cómo se detectó**: lo marcó la revisión adversarial (JD-A-003 de DIA-03).
- **Corrección**: recalculada **desde las celdas `Paquete` de la tabla** (no a
  mano): 22, y después 21, 19, 18, 17 según fueron entrando fuentes.
- **Qué queda**: el recuento se deriva de la tabla cada vez, nunca se teclea de
  memoria.

### A9 · El texto servido no era el que la página muestra

- **Qué pasó**: en `report-issue`, el `cleanText` metía un espacio en cada
  frontera de etiqueta: se servía «…del siguiente FORMULARIO **.**» y
  «(OAC) , con modelo» donde la ficha renderiza «FORMULARIO.» y «(OAC), con
  modelo». La promesa «verbatim» no era exacta.
- **Cómo se detectó**: revisión adversarial (JD-A-001 de ENV-03).
- **Corrección**: se colapsa el espacio delante de la puntuación de cierre;
  tests y goldens al texto real.

### A10 · Un enlace se podía perder en silencio

- **Qué pasó**: el parser de canales solo leía `href="…"` con comillas dobles y
  descartaba sin ruido toda ancla con etiqueta vacía: un cambio de comillas en
  el portal habría servido el canal **sin su enlace** con la lista presentada
  como completa.
- **Cómo se detectó**: revisión adversarial (JD-A-002 de ENV-03).
- **Corrección**: se leen las dos formas de comilla, un ancla ilegible corta con
  `source_changed`, y la discrepancia entre anclas y enlaces leídos también.
  Test que vacía la etiqueta del FORMULARIO.

### A11 · Sin `pdftotext`, `housing requirements` no servía nada

- **Qué pasó**: las bases del censo son un PDF de 70 páginas que el motor Go de
  `internal/pdftext` no puede decodificar (solo lee el sello de PortaFirmas). En
  una máquina sin `pdftotext` —la mayoría— el comando salía con **código 5 y
  stdout vacío**, aunque la página de programas **ya publica los requisitos de
  cada programa en prosa** y esa sí se leyó.
- **Cómo se detectó**: lo comprobé con el binario y el PATH sin `/mingw64/bin`.
  El worker lo había reportado como riesgo asumible; la comprobación propia
  mostró que era una tarea inservible en la mayoría de las máquinas.
- **Corrección (hecha y verificada con el binario)**: degradar honesto — se sirve
  lo que se leyó (los requisitos del apartado, con su cita y su procedencia) y
  `meta.notice` dice que las cláusulas de las bases no se pudieron leer aquí
  porque el motor propio no decodifica el texto de ese PDF, da el enlace
  publicado, cuenta las citas servidas («1 grupo de la página y 0 de las
  bases») y dice que con `pdftotext` instalado vuelven. Se falla solo si no
  queda nada legible (página perdida → `source_changed`), y un PDF **leído** sin
  cláusulas sigue dando `source_changed`.
  Comprobado en los cuatro casos: con `pdftotext` → cláusulas 8ª, 9ª, 12ª, 13ª,
  19ª, 20ª; con el PATH sin `/mingw64/bin` → exit 0 con los requisitos de la
  página y el aviso (y en `--json` dentro del sobre); `housing programs` igual
  en los dos casos; y `check_pdf_engine.sh` ya lista `./internal/source/pmva/`.
- **Por qué pasó**: mi tarea decía «un test con PDF debe pasar sin `pdftotext`»
  —y pasa— pero no decía que **el comando** tiene que seguir sirviendo lo que
  se pueda leer sin él.
- **Resto que quedó**: la descripción de la tool MCP seguía diciendo «extraídas
  del PDF con el motor propio»; la corregí yo (ya no promete el motor propio,
  dice «el motor disponible» y que si la máquina no puede leer el PDF se sirve
  solo la página con su aviso).


### A12 · El apartado del programa se podía callar en silencio (VIV-01)

- **Qué pasó**: en `housing requirements`, si el encabezado del apartado de la
  cláusula 9ª del PDF dejaba de plegarse al nombre publicado del programa
  (por ejemplo «C. Programa de Emancipación…»), el emparejamiento devolvía
  «no encontrado» y el código **lo saltaba sin más**: la respuesta salía con
  los requisitos comunes y las demás cláusulas, **sin el apartado del programa
  pedido, sin error y sin aviso**. Y el comentario del código decía «el aviso
  lleva el resto» cuando ningún aviso llevaba nada.
- **Cómo se detectó**: revisión adversarial (JD-A-001 de VIV-01).
- **Por qué pasó**: escribí la tarea pidiendo «requisitos citados cláusula por
  cláusula» pero no pedí que **una ausencia sea ruidosa**; el worker la
  convirtió en un `continue` y yo no la vi en el diff antes de la revisión.
- **Corrección**: si las bases publican apartados y ninguno encaja con el
  programa pedido, corte con `source_changed` nombrando en el detalle los
  apartados que sí publica; con test.

### A13 · Tres cosas de documentación que decían de más (VIV-01)

- **El Feature Map** decía que la ficha del censo «se lee para el handoff», y
  el comando **no la lee**: el handoff sale de la página de programas. Lo marcó
  la revisión (JD-A-003).
- **La ayuda** imprimía **backticks literales** (`\`programs\``) porque la
  concatenación pensada para Markdown salía cruda en terminal (JD-A-004).
- **El aviso** no decía que los programas de la Generalitat quedan fuera (la
  fila del ARRANQUE habla de «Patronato y Generalitat»); se podía leer como que
  el comando los sirve (JD-A-005).
- **Corrección**: los tres corregidos en la ronda; el aviso nombra ahora el
  alcance real.

### A14 · El corte de cláusulas del PDF podía hacer pánico (VIV-01)

- **Qué pasó**: `clausesOf` cortaba `cleaned[headingEnd:end]`; si en otra
  captura las últimas ocurrencias de dos cláusulas se cruzan, `end` queda antes
  de `headingEnd` y el corte va al revés → **pánico** en vez del fallo tipado.
  Además el encabezado buscaba el primer punto en todo el cuerpo y hay
  cláusulas sin punto final (la 27ª), así que se tragaba prosa.
- **Cómo se detectó**: revisión adversarial (JD-A-002 de VIV-01).
- **Corrección**: guarda de orden (devuelve vacío → `source_changed`) y el
  encabezado cierra en su primera línea cuando no hay punto.


### A15 · El 29 de febrero daba un día de más en la fecha de vigencia (VIV-02)

- **Qué pasó**: el recordatorio de renovación del censo calculaba el fin de la
  vigencia con `AddDate(2,0,0)` de Go. Sobre `2024-02-29` eso devuelve
  **2026-03-01** (Go normaliza), pero un periodo de dos años contado desde el
  29-02-2024 termina el **2026-02-28** porque ese año no hay 29. Y la ficha
  advierte que no renovar supone la baja de oficio: un día de más habría dicho
  a alguien que seguía dentro del periodo cuando ya no.
- **Cómo se detectó**: revisión adversarial (JD-A-001 de VIV-02), con el
  binario: `--inscription-date 2024-02-29` imprimía 2026-03-01.
- **Por qué pasó**: usé la aritmética cómoda de la biblioteca sin pensar en el
  caso bisiesto, y la tarea no pedía un test de fechas de fin de mes.
- **Corrección**: el fin es el **aniversario real**, y si ese año no existe el
  día, acaba el último día del mes; la línea del recordatorio dice que se
  ajustó. Test de tabla con el 29 de febrero (`2024-02-29 → 2026-02-28`,
  `2020-02-29 → 2022-02-28`) y con casos de 31 que no necesitan tope.

### A16 · Dos capturas divergentes de la misma ficha

- **Qué pasó**: la ficha de alta del censo se capturó dos veces (VIV-01 en
  `testdata/vivienda/censo-solicitud-inscripcion.html`, VIV-02 en
  `testdata/censo/inscripcion.html`) y cada capa leía la suya; si derivaban,
  las capas discrepaban en silencio.
- **Cómo se detectó**: revisión adversarial (JD-A-004 de VIV-02).
- **Corrección**: se conserva una y todos los tests leen ese fichero.

### A17 · Un handler MCP sin ninguna ejecución en tests

- **Qué pasó**: `housing_census` estaba pinneado por nombre y orden, pero
  **ningún test lo llamaba**: si el argumento `inscription_date` se rompía, un
  agente recibía un recordatorio solo-regla sin señal de error.
- **Cómo se detectó**: revisión adversarial (JD-A-002 de VIV-02).
- **Corrección**: test stdio con y sin fecha y con fecha inválida. Es la deuda
  que ya había anotado en D y que esta vez mordió en mi propia tool.


### A18 · La víspera dejé un test sin formatear y el gate paró en 0 s (VIV-04)

- **Qué pasó**: tras editar `internal/app/housing_test.go` a mano, el
  `check.sh` salió con **EXIT=1 en 0 segundos**: `gofmt found unformatted
  files`. La primera puerta del gate es el formato y para antes de compilar.
- **Cómo se detectó**: la primera línea del log; comprobé además que no era el
  TMPDIR del harness (B1) sino solo el formato.
- **Corrección**: `gofmt -w` y relanzar; verde.
- **Qué queda**: `gofmt` tras **cada** edit, no al final; y cuando un gate
  devuelve rojo en 0 s, la primera lectura es la primera línea del log.

### A19 · «El DOGV no publicó número el día :» y «1 convocatorias servidas» (VIV-04)

- **Qué pasó**: dos cosas del aviso, que es la superficie de honestidad: en un
  día sin publicación del DOGV la fecha llegaba vacía («el día :»), y el aviso
  del filtro `--open` llamaba «servidas» a las convocatorias que **quedan
  fuera**, con plurales para conteos de uno («1 convocatorias», «1 entraron»).
- **Cómo se detectó**: revisión adversarial (JD-A-002 y JD-A-003 de VIV-04).
- **Corrección**: se usa el día pedido cuando la fuente no trae fecha, y los
  conteos tienen concordancia (`housingCalls*Noun`); la frase dice cuántas
  quedan fuera y por qué.
- **Por qué pasó**: escribí el aviso con `fmt.Fprintf` y plurales fijos; los
  tests fijaban fragmentos de la frase, no la fecha ni la concordancia.


### A20 · El estado «entregada» decía más que su evidencia (VIV-03)

- **Qué pasó**: la entrada curada de El Portón de 2025-12-15 se servía con
  estado «entregada», pero su captura solo dice que las obras **terminaron** y
  que empieza el proceso de selección (las llaves, «en febrero»). El
  vocabulario publicado no tiene «terminada» y el estado se estiró en silencio;
  encima había **dos** entradas para la misma promoción, así que `--status
  entregada` devolvía dos.
- **Cómo se detectó**: revisión adversarial (JD-A-001 y JD-A-004 de VIV-03).
- **Corrección**: El Portón es **una** promoción con **dos** evidencias en
  orden de publicación; el estado y la fecha salen de la última, y las
  anteriores se marcan como historial. La regla para quien añade una entrada:
  un estado nuevo de una promoción conocida es **una evidencia nueva en su
  entrada**.
- **Por qué pasó**: escribí la lista a mano mirando «lo que se sabe» de cada
  promoción y no contrastando cada estado con la **frase** de la captura que lo
  sostiene.

### A21 · La regla de las dos fechas no llegaba a la persona (VIV-03)

- **Qué pasó**: el parser leía las dos fechas de cada noticia (la del texto y
  `article:published_time`) y el Log decía que cuando difieren «se dicen las
  dos», pero el ítem servido solo llevaba la del meta: la del texto —que es
  justo donde difieren las dos de El Portón— nunca aparecía. El README afirmaba
  «las dos se sirven» cuando no era cierto.
- **Cómo se detectó**: revisión adversarial (JD-A-002 de VIV-03).
- **Corrección**: cada evidencia lleva `date` y `dateline`; el render las
  muestra cuando difieren y dice cuál es cuál.
- **Por qué pasó**: puse la regla en el parser y en los tests, y **no** en la
  salida que se sirve; el README describió la intención, no el estado.


### A22 · Las sondas de listado no respetaban el orden del ancla (VIV-05)

- **Qué pasó**: el motor de vigilancias ancla en `entries[0]` y lee la lista
  como «más nuevo primero» (`pickAnchor`). Las dos sondas nuevas de listado
  (`housing-call`, `housing-promo`) devolvían el orden de la lista curada / del
  cruce, así que un cambio en una entrada que no fuera la primera **no
  entregaba evento** — y en silencio: una convocatoria nueva en BDNS o DOGV, o
  el cambio de estado de una promoción que no abre la lista, nunca se habrían
  avisado. El juez lo demostró con el binario re-sellando una pieza no-ancla.
- **Cómo se detectó**: revisión adversarial (JD-A-001 y JD-A-002 de VIV-05).
- **Corrección**: las dos sondas ordenan por **día descendente**
  (`housingCallNewestFirst`) y el orden quedó pinneado en los tests.
- **Por qué pasó**: leí la firma de la sonda y no el contrato de orden del
  motor. Es el mismo patrón que el estado vacío de DIA-06: la vigilancia existe
  para avisar del cambio más probable, y era justo el que se perdía.
- **Qué queda**: cuando se añada una sonda de listado nueva, **ordenar por día
  descendente** es parte del contrato del motor (y los tests deben comprobarlo,
  buscando las entradas por id y pinneando el orden aparte).

---

## B. Errores de método, de arnés y de git

### B1 · Borré el `TMPDIR` del harness

- **Qué pasó**: hice `rm -rf /tmp/gpzAoT5t` (creyendo que era un temporal más
  del worker) y con eso borré el directorio temporal que usa el harness y donde
  `go build` crea su work dir. El `check.sh` que lanzé justo después murió en
  **0 segundos** con `go: creating work dir: … cannot find the file specified` y
  `EXIT=1`.
- **Cómo se detectó**: la primera línea del log.
- **Corrección**: recreé el directorio (`mkdir -p`), `go build` volvió a pasar y
  el gate salió verde.
- **Qué queda**: no se toca el TMPDIR del harness, pero **sí** los
  subdirectorios que dejan los workers dentro (`pmva-e2e.*`, `pmva-xdg-*`): se
  borran por nombre, nunca el directorio padre.

### B2 · Maté un `check.sh` y dejé su `go test` vivo

- **Qué pasó**: cancelé un `check.sh` con `job_stop` y relancé otro; el hijo
  `go test` de la tanda cancelada siguió corriendo y **retuvo los puertos
  loopback** que usan los tests de `internal/cli`. La tanda nueva falló en
  `TestPoolsRowAliasAndFamilyPathPrintTheSame` y `TestTaxesCalendarEndToEnd`.
  Primero sospeché de mi cambio y llegué a hacer un `git stash` para
  comparar —diagnóstico equivocado que costó tiempo.
- **Cómo se detectó**: aislando los tests y viendo que pasaban solos, y después
  identificando los procesos vivos.
- **Corrección**: matar el árbol antes de relanzar; no correr dos gates a la vez.
- **Qué queda**: además, esos dos tests son **flaky por otra razón** —ver B6—.

### B3 · Dejé servidores de fixtures escuchando y el worktree no se podía borrar

- **Qué pasó**: pasó **cinco veces** (puertos 8791, 8793, 18701, 18790, 18479):
  levantaba un `python -m http.server` para probar el binario y me olvidaba de
  matarlo. Después `git worktree remove` fallaba con `Permission denied` /
  `Device or resource busy`.
- **Corrección**: matar por PID con `taskkill //PID <pid> //F` y reintentar; a
  veces el directorio queda 4 KB vacío y se va al rato.
- **Qué queda**: el servidor de pruebas se mata **en el mismo comando** que lo
  arranca, no en otro turno.

### B4 · Editaba un worktree mientras un worker trabajaba en él

- **Qué pasó**: en DIA-06 apliqué mi cambio del tri-estado en el mismo worktree
  donde corría el worker de T8; su `go build` empezó a fallar y se quedó en un
  bucle de «esperando a que se asiente».
- **Cómo se detectó**: lo dijo su estado (`SETTLED`/`unsettled`) y el suyo era
  un reporte limpio de que había interferencia.
- **Corrección**: esperé a que terminara y volví a lanzar la verificación con el
  árbol quieto.
- **Qué queda**: una sola mano por worktree; los cambios del padre van después.

### B5 · Los tests de DIA-02 fallaban y tardé en dar con la causa

- **Qué pasó**: los dos tests de «tres invocaciones iguales» fallaron, parecían
  relacionados con mi cambio (el `git stash` me dio la razón de forma engañosa),
  y la causa real era doble: (1) la contención de puertos de B2 en una
  comprobación, y (2) que **`sameAnswerWithoutFreshness` no limpia el
  `retrieved_at` de cada ítem**, así que si una invocación cruza el segundo de
  reloj, fallan.
- **Corrección**: no toqué esos tests (son preexistentes); está anotado como
  deuda para una tarea propia.
- **Qué queda**: advertido que una pasada en rojo aislada no identifica la
  causa; hay que repetir en limpio antes de atribuirla.

### B6 · Dos peticiones al mismo recurso en la captura de la ZBE

- **Qué pasó**: para la FAQ de la ZBE usé primero la herramienta de lectura y
  después `curl` sobre la misma URL: **dos peticiones** al mismo recurso cuando
  la disciplina es una.
- **Cómo se detectó**: al revisar mis propias llamadas.
- **Corrección**: a partir de ahí, una sola petición y trabajar con lo que
  devuelve (leer el contenido guardado en vez de volver a pedirlo).
- **Qué queda**: cuando el portal responde **301**, seguirlo es otra petición:
  si se conoce la URL final, pedirla directo (así se hizo en los avisos y en
  `bus`).

### B7 · Mala ruta de Windows en los scripts de extracción

- **Qué pasó**: el primer script de Python sobre la captura falló con
  `FileNotFoundError` porque git-bash `/tmp` no es la ruta que ve el Python de
  Windows.
- **Corrección**: `cygpath -w` para pasar la ruta real. Pasó dos veces más.

### B8 · `git add -N .` sobre todo el árbol

- **Qué pasó**: usé `git add -N .` para ver el `--stat` de los ficheros nuevos;
  eso deja entradas *intent-to-add* en el índice.
- **Corrección**: no afectó porque después hice `git add -A` del conjunto
  correcto, pero es un atajo sucio: con `git status` y `git diff --stat` sin
  índice se veía igual.

### B9 · El primer worker de DIA-03 se colgó a mitad

- **Qué pasó**: 30 minutos parado con un `bash` abierto (`timeout`). Dejó
  `internal/source/guia/` al 90 %, sin compilar (imports rotos y llamadas a un
  helper inexistente).
- **Corrección**: rescaté lo válido, arreglé el paquete en línea (imports,
  `errors.As` en vez de `errs.As`, y el `parseGeometry` que fallaba con un error
  de JSON en vez de decir «no es un MultiLineString») y relancé **otro** worker
  con el paquete fuente ya verde y notas operativas (timeouts explícitos,
  `check.sh` en segundo plano a fichero, matar servidores).

### B10 · Barrí superficies de edición que dejaban fuera trabajo obligatorio

- **Qué pasó**: en DIA-06 la tarea T8 (vigilancia `service-online`) exigía tocar
  `internal/app/watch.go`, que no estaba en mis superficies; el worker **hizo
  bien** en no inventar un mecanismo paralelo y en reportarlo como `partial`.
- **Corrección**: lancé un segundo encargo **solo** para T8 con las superficies
  correctas.
- **Qué queda**: las superficies se derivan de la tarea entera, no del paquete
  que se me ocurrió primero.

### B11 · No hubo un `SPIKE-14` antes de planear vivienda

- **Qué pasó**: al arrancar vivienda el tablero pedía parser para fuentes que
  no estaban mapeadas (el ARRANQUE decía «estructura en SPIKE-14», que no
  existía).
- **Corrección**: descubrimiento acotado primero (7 peticiones, una por
  recurso), `docs/spikes/SPIKE-14-vivienda.md` escrito **antes** de cualquier
  línea de código, y dos decisiones de alcance preguntadas al dueño antes de
  diseñar (`housing promotions` y `housing calls`).


### B13 · Un worker no escribió los tests primero (VIV-04)

- **Qué pasó**: en `housing calls` el worker **no siguió test-first**: compuso
  los tests a la vez que la implementación y lo declaró como excepción en su
  informe («tests were composed together with the implementation… no
  intended-failure run was captured beforehand»), en vez de inventar un RED que
  no había observado. Los tests existen, se probaron contra las capturas y los
  goldens se generaron y verificaron byte a byte, pero no hay evidencia de que
  fallaran antes.
- **Cómo se detectó**: lo reportó él mismo, con honestidad, y lo verifiqué en
  su resumen.
- **Por qué pasó**: mi encargo pedía «test-first» en el contexto general pero no
  lo repetía como condición del encargo de esa tarea, a diferencia de las
  anteriores donde sí lo pedía explícitamente.
- **Qué queda**: pedir el RED observado de forma explícita en cada encargo, y
  anotarlo en el informe de la tarea como excepción cuando no lo haya, tal como
  pasó aquí.

---

## C. Lo que aprendí y quedó escrito

1. **Verificar con el binario, no con el informe**: el `housing requirements`
   roto sin `pdftotext`, la «en breve» falsa de `towing` y el texto con espacio
   antes del punto salieron al ejecutar, no al leer el resumen.
2. **El juez adversarial encuentra lo que los tests no**: los dos hallazgos
   medios de cada ronda siempre fueron de contrato o de fidelidad del texto.
3. **Un contrato publicado no se reescribe** (dos veces lo mismo).
4. **Una tarea debe decir qué NO hacer con lo que ya existe**: no reescribir
   esquemas, no re-parsear lo que ya está, no atribuir a la fuente lo que dice
   el inventario.
5. **Una sola mano por worktree** y **un solo gate a la vez**.
6. **Limpiar en el mismo comando**: servidor abajo, `bin/alicante` fuera,
   temporales borrados.
7. **Capturar en origen con disciplina**: una petición por recurso, respetar
   `Crawl-delay`, y seguir un 301 es otra petición.

## D. Deuda que este registro deja a la vista (no arreglada)

- `TestPoolsRowAliasAndFamilyPathPrintTheSame` y `TestTaxesCalendarEndToEnd`
  son flaky porque `sameAnswerWithoutFreshness` no limpia el `retrieved_at` de
  cada ítem.
- `scripts/check_pdf_engine.sh` no incluía `./internal/source/pmva/` (en
  corrección con VIV-01).
- Templates de tareas: falta la línea «si el esquema ya existe en `dev`, no se
  reescribe».
- `internal/source/movilidad/gtfs.go`: integridad referencial asimétrica
  (`trip→route_id`/`service_id` colgantes no paran).
- `ecopoint` y `water` siguen marcadas «fuente pendiente» en
  `internal/watch/kind.go` nombrando tareas ya hechas.
- `AGENTS.md` §5.1 promete una lista de hosts de solo lectura en
  `internal/archtest` que no existe.
- Las tools MCP no tienen test de handler (`mcp-smoke` no está en el Makefile).
