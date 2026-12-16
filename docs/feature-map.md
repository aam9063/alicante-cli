# Mapa de funcionalidades

Dónde vive cada cosa y cómo reproducirla, para que un aviso vago («la búsqueda de ordenanzas no encuentra nada») se convierta en un camino de reproducción y un paquete. Lo describe `AGENTS.md` §3 y lo comprueba `scripts/check_feature_map.sh` contra el contrato real, el índice agrupado de §5.4 (`--help` ya no lista comandos: `internal/cli` la sustituyó por el índice, y el golden lo prueba): **todo nombre de fila del índice de `alicante` tiene aquí su entrada — cabecera «## <comando>» o «## <comando> (alias: <name>)», con el alias en cualquier posición de la lista — y se ejecuta**: el check corre `alicante <name>` y falla si responde «Comando desconocido» (P-14).

El árbol de comandos ya existe (UX-02): un comando por fila del índice de `docs/ARRANQUE.md` §5.4, con nombre en inglés y alias en español (D-01). Los **cuerpos** todavía no: cada comando responde con el error de uso de §6.3 hasta que llegue su ola, y así lo dice el campo `Estado` de cada entrada. El PR que implementa un cuerpo actualiza su entrada **en el mismo PR**: si no está aquí, el check falla y el comando no está terminado.

Los flags comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--since`, `--until`, `--grep`, `--refresh`, `--offline`, `--lang`, `--quiet`) los acepta todo comando desde su registro; las entradas no los repiten. La raíz de familia `sports` (alias `deportes`) va oculta: el índice muestra sus filas y las rutas anidadas de §5.1 (`sports calendario`) reenvían al comando de fila, así que `sports` no es fila del índice y no lleva entrada propia.

## Pantalla de inicio de la TUI (UX-01)

`alicante` sin argumentos, con stdin y stdout en terminal y sin `--json`/`--jsonl`, abre la TUI con el índice agrupado (S8); en tubería, en CI o para un agente sigue imprimiendo el índice, byte a byte el mismo bloque.

- Qué se ve: el nombre `ALICANTE-CLI` en letras de bloque, el dibujo del banner (mosaico ondulado de la Explanada, Benacantil con el castillo de Santa Bárbara y cielo nocturno, D-15) revelado con una animación corta, y el índice agrupado con su pie «`/  buscar en todo       ?  ayuda       q  salir`».
- Teclas: los números del índice (1-31) abren el grupo de esa fila con la fila bajo el cursor; `↑/↓`, `j/k` mueven el cursor o recorren el cuerpo, `enter` abre el comando seleccionado, `esc` vuelve un nivel y en el inicio sale, `?` abre la ayuda sobre la pantalla actual y `q` sale desde cualquier pantalla.
- Supresión: `ALICANTE_NO_BANNER=1` quita el banner y el nombre, nunca el índice; `NO_COLOR=1` deja el dibujo en rampa de sombras sin ningún escape de color (S2). El banner nunca sale en tubería, con `--json`, en CI ni para un agente.
- Código: `internal/tui` (pantalla, `name.go`, `banner.go` y el arte generado `banner_gen.go` con `go generate ./internal/tui`), `tools/img2blocks.go` (genera el arte a 44, 66 y 88 columnas dibujando la escena en la rejilla de celdas de cada ancho) y `tools/drawbanner` (la escena, y su rasterizado determinista en `assets/banner/banner.png`). El índice vive en `internal/cli/index.go` y cruza a la TUI por la raíz de composición (`cmd/alicante`), porque `cli`, `mcp` y `tui` no se importan entre sí (AGENTS.md §5.1).
- Verificación: `make tui-smoke` (teatest con goldens de pantalla a 80x24 y 120x40 en `internal/tui/testdata/golden/`, y `smoke-group-*.txt` y `smoke-node-*.txt` con una pantalla por grupo y el detalle de un comando a 80x24, leídos del modelo porque el flujo de teatest se agota al sondearlo), `internal/tui/navigate_test.go` (navegación, pila de pantallas y fuente caída), `internal/tui/banner_test.go` (`TestBannerSpellsTheName` y las supresiones) y el test punta a punta de `cmd/alicante/main_test.go`.
- Preview sin terminal: `make preview` (o `go run ./tools/tuipreview`) rinde el inicio en 80x24 y 120x40, la pantalla de un grupo y el detalle de un comando a stdout, con `NO_COLOR=1` y las capturas de `testdata/`; es la misma pantalla, sin color, para enseñarla en un chat o un documento.
- Trampas conocidas: el arte del banner lleva el color truecolor incrustado en el código generado; `NO_COLOR` no lo limpia, conmuta a la variante `bannerPlain` sin escapes. **El arte de cada ancho se dibuja en la rejilla que ese ancho comparte con la terminal (44x11, 66x17 y 88x22 celdas, una celda por media celda) con la escena de `tools/drawbanner/banner`; el PNG de 176x44 de `assets/banner/banner.png` es solo el dibujo maestro y se valida contra la misma escena al generar — remuestrearlo rompería el mosaico en barras y chevrones, y lo impiden `TestBannerArtIsTheSceneOfItsGrid` y `TestBannerMosaicFollowsTheDrawing` en `internal/tui/banner_test.go`. La amplitud de la onda del mosaico es una banda entera en el dibujo maestro y tres cuartos de banda en cualquier rejilla más gruesa: allí una banda mide una o dos filas, y con la amplitud del dibujo cada fila alternaría colores y el mosaico sería un damero; lo pinza `TestBannerMosaicReadsAsBands`.** Los goldens de pantalla llevan el volcado del renderizador: regenerarlos con `go test ./internal/tui -update-golden`, nunca a mano.

## Formato de cada entrada

```markdown
## <comando> (alias: <alias>)
- Qué es (para la persona): <una línea>
- Subcomandos y flags: <...>
- Cómo reproducir: `ALICANTE_FIXTURES=1 bin/alicante <...> --json`
- Herramienta MCP: <nombre> (readOnlyHint: true) | ninguna
- Grupo del índice: <grupo> · número de atajo
- Pantalla TUI: <ruta de teclas> | ninguna
- Buscable con `search`: sí (índice <...>) | no
- Código: internal/app/<archivo>.go → internal/source/<fuente>/
- Fuente: <ID de ARRANQUE §2> · <URL> · caché <TTL>
- Fila legal: docs/legal.md#<fuente> (firmada el <fecha>)
- Esquema: schemas/<nombre>.json
- Capturas: testdata/<fuente>/<archivos>
- Trampas conocidas: <...>
- Estado: <hecho | pendiente (Ola N · <ID>)>
```

---

## CITAS Y TRÁMITES

## appointments (alias: cita)
- Qué es (para la persona): Cita previa: huecos, reservar, anular.
- Subcomandos y flags: las siete maneras de §5.1 están hechas. Lectura: `services [--area LETRA]`, `days SERVICE [--from AAAA-MM-DD]`, `slots SERVICE --date AAAA-MM-DD`, `next SERVICE [--before AAAA-MM-DD] [--morning\|--afternoon]` (CITA-01, CITA-02). Escritura: `book SERVICE --date --time --profile NAME\|--from-file F [--confirm]`, `cancel --code --document [--confirm]` y la consulta `show --code --document` (CITA-03). Los subcomandos se despachan dentro del comando de fila (`alicante cita servicios`, `alicante cita dias`, `alicante cita horas`, `alicante cita proxima`), así el árbol no añade comandos visibles fuera del índice (P-14).
- Cómo reproducir: `ALICANTE_BASE_URL_CITA=http://127.0.0.1:<puerto>/ bin/alicante cita servicios --json`, `… bin/alicante cita dias R-A --from 2026-12-11 --json`, `… bin/alicante cita horas R-A --date 2026-12-10 --json` y `… bin/alicante cita proxima R-A --morning --json` contra las capturas de `testdata/cita/` servidas en loopback (los tests lo hacen en `internal/cli/appointments_test.go`; el arnés `make e2e` llega con su tarea). En la terminal `--offline` es error de uso y `--json --jsonl` también.
- Herramienta MCP: `appointments_services`, `appointments_slots`, `appointments_next`, `appointment_show` (readOnlyHint: true); `book`/`cancel` no se registran nunca (D-05). Llega con MCP-01.
- Grupo del índice: CITAS Y TRÁMITES · atajo 1.
- Pantalla TUI: `1` (CITAS Y TRÁMITES) → `enter` en «cita» abre los servicios, cada servicio sus días con hueco y cada día sus huecos; solo lectura (reservar y anular son del CLI con `--confirm`).
- Buscable con `search`: no todavía.
- Código: `internal/app/appointments.go` → `internal/source/cita/` (client.go, parse.go).
- Fuente: SRC-CITA · `citaprevia.alicante.es/citaprevia/` · caché en proceso: 24 h (áreas y gestiones) y 2 min (huecos); además, cortesía de 2 min por gestión y día en la capa de app con el reloj inyectado (`--refresh` la reconsulta a propósito).
- Fila legal: docs/legal.md#SRC-CITA (firmada el 2026-12-11).
- Esquema: `schemas/appointment_service.json`, `schemas/appointment_day.json`, `schemas/appointment_slot.json`, `schemas/appointment.json` · goldens `internal/cli/testdata/golden/appointments-services.txt`, `appointments-services.json`, `appointments-services.jsonl`, `appointments-days.txt`, `appointments-days.json`, `appointments-days.jsonl`, `appointments-slots.txt`, `appointments-slots.json`, `appointments-slots.jsonl`, `appointments-next.txt`, `appointments-next.json`, `appointments-next.jsonl`, `appointments-book.txt`, `appointments-book.json`, `appointments-book.jsonl`, `appointments-show.txt`, `appointments-show.json`, `appointments-cancel.txt` y `appointments-cancel.json`.
- Capturas: `testdata/cita/servicio.json` (4 áreas elegidas para enseñar los email nulos, `"."` y el CP con relleno), `cola.json` (R íntegra), `cola-Y.json` (Y íntegra, con teléfonos y correos sustituidos), `citas-disponibles-2026-12-11.json` (día vacío: 200 con `[]`), `headers-resumen.txt`, `chunk-QQCODXCQ.js` y `chunk-BGAE7MYP-excerpt.js` (SPIKE-01).
- Trampas conocidas: **el token `SERVICE` se escribe ÁREA-COLA (por ejemplo `R-A`) y es una unión de alicante-cli**: la fuente no tiene ningún código compuesto, la cita se identifica con el par (`idServicio`, `idCola`) y el id de la cola es **local a su área** (Y tiene su propia K), así que el par viaja siempre junto (el contrato del modelo lo dice en `schemas/appointment_service.json`); **la corrección del ARRANQUE §4 está aquí, no en docs/ARRANQUE.md** (L5): `AppointmentService` lleva `area_id` + `queue_id`, no `code`; **`Appointment` lleva el par real (`area_id`, `queue_id`) más el `code` de la cita** (la corrección de CITA-03, que la fija `internal/model/contract_test.go`); la forma antigua con `service_code` ya no existe en el modelo ni en `schemas/appointment.json`; `email` llega `null` **o `"."`** — ambos son ausencia; `codigoPostal` llega con relleno de espacios (se recorta y se une a la oficina); el teléfono a veces va dentro del texto de la dirección; `descripcion` trae HTML dentro (se limpia conservando el texto); un día sin huecos es **200 con `[]`**, no un error (T5); no hay endpoint de días (se pregunta día a día, horizonte `maxCitas`, 15 observado), y de ahí el recorrido de CITA-02; `colaRestringida: true` = solo teléfono, hoy sin ningún valor observado: se trata como dato vivo por gestión, nunca como catálogo; las áreas sin gestiones hoy (D Deportes, X Sanidad) no aparecen en el listado, y un `--area` que `/servicio` no nombra sale exit 4 con la lista de áreas válidas (la letra se normaliza igual que el token `SERVICE`: minúsculas y espacios de sobra valen); `cita horas` **valida el área contra `/servicio`** antes de preguntar la disponibilidad (mismo exit 4; la caché de 24 h del listado la amortiza), porque en la API real un par desconocido puede responder un `[]` que se leería como «día vacío»; **en `cita horas` la cola no se valida aparte**: la fuente no tiene endpoint que la compruebe sola (la cola pertenece al área), así que un par (`área`, `cola`) con área válida pero cola inexistente puede responder un día vacío — queda como dato, no como error de uso; las dos maneras que recorren el horizonte (`dias`, `proxima`) sí validan la cola contra `/cola`, porque necesitan el `maxCitas` de esa gestión; sin `--area` el listado hace una petición `/cola` por área (el slot por host de `internal/httpx` las serializa y la caché de 24 h las amortiza); `--offline` es error de uso (sin caché persistente no hay nada que servir); la consulta de huecos de la misma gestión y día no se repite antes de 2 min (capa de app, con el reloj inyectado y avisado en `meta.notice`; tras `--refresh` se guarda la respuesta fresca y la siguiente consulta en la ventana sirve esa); **las escrituras salen solo con `--confirm`**: `crear-cita-previa` (`cita reservar`) y `cancelar-cita-previa` (`cita anular`) se llaman únicamente con `--confirm` tras el «sí» de la persona, una sola vez y sin reintentos; sin `--confirm` son simulación (exit 0 con el cuerpo que se enviaría, datos personales enmascarados y nada en la red: es el contrato de ARRANQUE §5.1/§15, y AGENTS.md §5.1 lo describe igual desde la review de CITA-03); **no hay endpoint de días** (CITA-02): `cita dias` y `cita proxima` recorren el horizonte de la gestión (su `maxCitas`, publicado por `/cola`) **un día por petición**, en orden y de una en una, y el recorrido no puede pasarse de ese horizonte: el último día consultable es **hoy + `maxCitas`** (con el reloj inyectado), `--from` no mueve ese fin, y un `--from` anterior a mañana es error de uso, igual que un `--before` anterior a mañana en `cita proxima`; una gestión sin `maxCitas` para el recorrido con `source_changed` (exit 7) en vez de inventarse un límite (P-04); `cita dias` empieza mañana con el reloj inyectado cuando no hay `--from`, y las dos reutilizan la cortesía de 2 minutos de `cita horas` día a día (un día ya preguntado en la ventana no se vuelve a preguntar); una cola que el listado de su área no nombra es `not_found` (exit 4) con las colas válidas, igual que el `--area` del listado, porque el recorrido necesita el horizonte de la gestión; sin ningún día con hueco en el horizonte el resultado es vacío con `meta.notice` (nunca un error), y lo mismo `cita proxima` sin hueco que encaje, nombrando el motivo (`--before` o el horizonte); en `--jsonl`, un recorrido que acaba vacío (`cita dias` sin ningún día con hueco, `cita proxima` sin hueco que encaje) escribe **una línea** con `data: []` y el meta con su `notice`, no cero bytes; `cita proxima` entiende por mañana las horas **anteriores a las 14:00** y por tarde las de **las 14:00 en adelante** (`--morning` y `--afternoon` excluyentes, error de uso), `--before` es **inclusivo** y una fecha anterior a mañana es error de uso; los flags de una manera de la fila dados a otra son error de uso, nunca se ignoran en silencio: `--date` a `dias` o `servicios`; `--from` a `horas`, `servicios` o `proxima`; `--before`, `--morning` y `--afternoon` a `dias`, `horas` o `servicios`; los flags de CITA-03 (`--code`, `--document`, `--document-type`, `--profile`, `--from-file`, `--time`, `--confirm`) a `servicios`/`dias`/`horas`/`proxima`; `--area` a `reservar`/`ver`/`anular`; `--from-file` a `ver`; y `--refresh` y `--limit` en `reservar`/`ver`/`anular` (nada de esta fila se guarda en caché y las tres contestan una única cita); en `reservar`, `--document-type` dado por la persona gana sobre el tipo que la forma del documento sugiere y sobre el `document_type` del perfil; una gestión con `needs_reason` y un perfil sin `reason` es error de uso antes de enviar nada; `--from-file` es para un fichero con **un** perfil (más de uno es error de uso; el formato es una tabla `[[profiles]]` con `name`, `document`, `document_type`, `given_name`, `family_name`, `second_family_name`, `phone`, `email` y `reason`, y su fichero lleva permisos 0600); **`impuestos` siempre va `false` en el cuerpo de la reserva**: la fuente pregunta si la persona está exenta del impuesto municipal de la cita y el CLI no decide eso por nadie (decisión documentada de CITA-03, a confirmar contra una captura anonimizada de una reserva real); **la simulación muestra nombre y apellidos en claro y enmascara documento (`***678Z*`), teléfono (solo los últimos tres dígitos) y correo (solo el dominio)**: el nombre es lo que la persona necesita para reconocer lo que se enviaría como suyo, y los otros tres son los datos con los que un tercero podría actuar (P-07); **las respuestas de `crear-cita-previa`, `consultar-cita-previa` y `cancelar-cita-previa` no están observadas** (observarlas exigiría escribir): se leen a la defensiva (lo que el cuerpo nombra queda, el resto `null`), y tras una escritura **enviada** una respuesta ilegible o vacía es un error (exit 7) que dice que la escritura se envió, que no se repita `--confirm` y que se compruebe con `cita ver` — nunca un éxito silencioso; los valores personales (`documento`, `documentoIdentidad`, `telefono`, `correo`) que un cuerpo de error ecoe se enmascaran antes de llegar al `detail` de stderr (misma idea que las query de `internal/httpx`); un POST nunca sigue una redirección (307/308 repetirían la escritura): la 3xx vuelve clasificada a la capa de fuente.
- Estado: hecho (Ola 2 · CITA-01, CITA-02 y CITA-03 · las siete maneras en texto, `--json` y `--jsonl`; la herramienta MCP llega con MCP-01).

## procedures (alias: tramites)
- Qué es (para la persona): Catálogo de trámites y fichas.
- Subcomandos y flags: `search [TEXT] [--area]`, `show ID`. Sin subcomando, `alicante tramites` lista el catálogo entero (es `search` sin texto). Los dos subcomandos se despachan dentro del comando de fila, así el árbol no añade comandos visibles fuera del índice (P-14) y la ruta `procedures do …` de la Ola 2B conserva su propio camino.
- Cómo reproducir: `ALICANTE_BASE_URL_TRAMITES=http://127.0.0.1:<puerto>/ bin/alicante tramites search --json` y `ALICANTE_BASE_URL_TRAMITES_PORTAL=http://127.0.0.1:<puerto>/ bin/alicante tramites show 1793 --json` contra las capturas de `testdata/sede/` servidas en loopback (dos servidores: catálogo en uno, fichas en el otro; el arnés `make e2e` llega con su tarea). Los tests lo hacen en `internal/cli/procedures_test.go`.
- Herramienta MCP: `procedures_search`, `procedure_show` (readOnlyHint: true), llega con MCP-01.
- Grupo del índice: CITAS Y TRÁMITES · atajo 2.
- Pantalla TUI: `1` (CITAS Y TRÁMITES) → `enter` en «tramites» abre el catálogo y cada entrada su ficha, con documentos y `handoff`.
- Buscable con `search`: no todavía (el índice de trámites no entra en el buscador en esta rebanada; UX-03 lo declara en su aviso).
- Código: `internal/app/procedures.go` → `internal/source/tramites/` (client.go, parse.go).
- Fuente: SRC-TRAMITES · catálogo `https://sedeelectronica.alicante.es/servicios.php` · fichas `www.alicante.es` · caché de 24 h **dentro del proceso** (catálogo y fichas, namespaces `tramites` y `tramites-ficha`); sin caché persistente.
- Fila legal: docs/legal.md#SRC-TRAMITES (firmada el 2026-12-11).
- Esquema: `schemas/procedure.json` · goldens `internal/cli/testdata/golden/procedures-search.txt`, `procedures-search.json`, `procedures-show.txt` y `procedures-show.json`.
- Capturas: `testdata/sede/servicios.html` (catálogo recortado: 5 de los 35 epígrafes, con las cabeceras `h3[data-epigrafe]` conservadas aunque el `div.epigrafe` quedó en el recorte) y `testdata/sede/ficha-tramite-empadronamiento.html` (ficha Drupal node/1793).
- Trampas conocidas: el área viene del agrupamiento del catálogo (`div.epigrafe` + su `h3` con `data-epigrafe`), nunca se adivina en el título (SPIKE-02); el recorte de la captura elimina el `div.epigrafe` de algunos grupos, así que el parser toma el `h3[data-epigrafe]` como frontera de grupo; la ficha es Drupal con campos `field-tramite-*` (descripción, documentación, con-certificado, enlace, lugar de presentación): lo que la página no da sale `null`, nunca inventado (P-04); **el enlace al tramitador observado del padrón lleva `texpcod=ES03`, no `ES02` como dice el ARRANQUE §2.1** (dato observado 10-12-2026, SPIKE-02): manda lo observado; corregir el ARRANQUE queda fuera de este PR; el título de la ficha puede no coincidir con el del catálogo (padrón: «Altas y modificaciones…» en el catálogo, «Altas y cambios de domicilio…» en la ficha): `search` enseña el del catálogo y `show` el de la ficha, que es el registro canónico; `auth` y `handoff` se derivan de lo que enseña la página: enlace al tramitador → `clave` + handoff con `methods: ["clave","certificate"]`, `instructions` literal de §6.4, `clave_status: unknown` y `checked_at: null` (este programa nunca consulta Cl@ve); sin enlace online → `auth: "none"` y sin handoff; enlace online que no es el tramitador → `auth: "certificate"` solo si el campo con-certificado dice «Sí», y sin handoff; **el tramitador `bpm.alicante.es` no se abre nunca, en producción también**: el código solo compara el host para clasificar (test T6 en `internal/source/tramites/client_test.go` y `internal/app/procedures_test.go`), y cada petición de esta fuente lleva `AllowedHosts` fijado a los hosts de sus dos bases (`sedeelectronica.alicante.es` y `www.alicante.es` en producción): `internal/httpx` lo impone en la URL inicial y en cada salto de redirección **antes de abrir socket** (fuera de lista → error `outside_sede`, exit 2, en modo test y en producción; bloqueado por `TestClientSheetRedirectToTheTramitadorIsRefused` y `internal/httpx/allowlist_test.go`); una entrada de catálogo cuyo id no es node id y cuyo enlace no vive en esos hosts (la fila de Urbanismo) no se consulta: `show` devuelve lo que el catálogo ya da (título, enlace, `auth`, handoff) sin pedir nada, con `retrieved_at` y `meta.retrieved_at` fechados por el catálogo (bloqueado por `TestClientSheetOutsideEntryIsNotFetched` y `TestProceduresShowTramitadorEntryMakesZeroFichaRequests`); la identificación y la firma son de la persona (P-10); `documents[]` son los `<li>` del campo `field-tramite-documentacion` (prosa con requisitos: sus `url` salen `null` en esta captura; los PDF descargables de «Información complementaria» no son ese campo y no entran); el `id` es el número de node de Drupal, o la URL entera cuando el catálogo enlaza directo al servicio (Urbanismo), nada inventado; en `search` los `documents`, `places` y `auth` de las fichas no consultadas salen `null`, y `online_url` solo cuando el propio catálogo enlaza al tramitador; `source_url` del item es el enlace que el catálogo da para ese trámite y `meta.source_url` es el catálogo entero (en `show`, la dirección canónica de la ficha); `--json` y `--jsonl` juntas son error de uso, `--limit` negativo también, y **`--offline` es error de uso** (sin caché persistente no hay nada que servir: ejecuta sin `--offline`); `--refresh` ignora la caché del proceso, vacía de nacimiento en una invocación del CLI; un `search` sin resultados sale 0, no es error.
- Estado: hecho (Ola 2 · SEDE-03 · `search`/`show` en texto, `--json` y `--jsonl`, `--area`, handoff §6.4; la herramienta MCP llega con MCP-01). También es la raíz de familia de `procedures do …` (§5.1).

## do (alias: tramitar)
- Qué es (para la persona): Hacer un trámite con navegador (tú te identificas y firmas).
- Subcomandos y flags: `list`, `plan ID [--browser none|agent|cli]`, `start ID [--provider local|cdp|browserbase]`, `status SESSION`, `fill SESSION --data JSON`, `click SESSION TEXT [--confirm]`, `shot SESSION`, `close SESSION`.
- Cómo reproducir: sin implementar todavía; cuando llegue, `make browser-e2e` (sede falsa de `testdata/tramitar/`) y `go test ./internal/tramitar/...` para la política sin navegador.
- Herramienta MCP: solo con `--allow-tramitar` (D-16): `tramitar_plan`, `tramitar_status`, `tramitar_shot` (lectura); `tramitar_start`, `tramitar_fill`, `tramitar_click` (`destructiveHint: true`; el click que presenta exige elicitation).
- Grupo del índice: CITAS Y TRÁMITES · atajo 3.
- Pantalla TUI: ninguna todavía (la vista de sesión llega con TRAMITA-07).
- Buscable con `search`: no todavía.
- Código: pendiente → `internal/tramitar/` (política y catálogo) y `internal/browser/` (chromedp, §8.2/§8.3).
- Fuente: SRC-BPM · `bpm.alicante.es/OAC/TramitadorExt.jsp` · sesiones en vivo, sin caché.
- Fila legal: pendiente (docs/legal.md todavía no tiene filas firmadas).
- Esquema: pendiente (sesiones y justificantes aún sin esquema en `schemas/`).
- Capturas: ninguna todavía.
- Trampas conocidas: detrás de Cl@ve no se puede mirar sin identificarse; la URL de conexión no sale nunca en la salida.
- Estado: pendiente (Ola 2B · TRAMITA-01..08). Ruta anidada de §5.1: `procedures do …`.

## access (alias: acceder)
- Qué es (para la persona): Enlace de la carpeta ciudadana para identificarte tú.
- Subcomandos y flags: `access SECTION` (una palabra que identifique un solo contenido: `padron`, `tributos`, `multas`, `expedientes`; mayúsculas y tildes no importan).
- Cómo reproducir: `ALICANTE_BASE_URL_SEDE=<servidor-de-capturas> bin/alicante access padron --json`.
- Herramienta MCP: `access_link` (readOnlyHint: true) — pendiente (MCP-01).
- Grupo del índice: CITAS Y TRÁMITES · atajo 4.
- Pantalla TUI: ninguna todavía (llega con TUI-01).
- Buscable con `search`: no todavía.
- Código: `internal/app/access.go` → `internal/source/sede/` (carpeta.go).
- Fuente: SRC-SEDE (`/carpeta-ciudadana/`) · `sedeelectronica.alicante.es` · caché de 7 días **dentro del proceso** (namespace `sede-carpeta`); sin caché persistente.
- Fila legal: docs/legal.md#SRC-SEDE (firmada el 2026-12-11).
- Esquema: `schemas/access.json` (la entidad) y `schemas/handoff.json` (el handoff de §6.4, reutilizado).
- Capturas: `testdata/sede/carpeta-ciudadana.html` (página completa, SPIKE-02).
- Trampas conocidas: **desviación del charter (S6)**: ARRANQUE §5.1 lista cinco secciones (padrón, tributos, multas, expedientes, notificaciones), pero la landing capturada enumera **cuatro** («Tributos municipales», «Datos de empadronamiento», «Multas de tráfico», «Expedientes municipales y registro municipal de entrada y salida») y solo hay **una** URL de entrada: la página no ofrece un enlace por sección y no publica un apartado de notificaciones; mandan las cuatro secciones observadas, y `notificaciones` se rechaza con un aviso que lo dice (sin URL inventada). SECTION encaja por palabra con mayúsculas y tildes plegadas; un token que encaja con varios contenidos (p. ej. `municipales`) es error de uso que nombra los candidatos, y uno que encaja con ninguno lista los cuatro publicados (ambos exit 2). El enlace de la página (`identifica-clave.php`, resuelto a URL absoluta) va como dato en `handoff.url`: **nunca se pide esa ruta**, ni credenciales, ni `CARPETA_SID`; un test con servidor falso falla si el binario la pide. La landing fuera de la forma documentada (sin la lista de los cuatro, sin el enlace de acceso, contenido distinto) para con `source_changed` (exit 7): nunca sale una lista vacía que se leería como «la carpeta está vacía». `--offline` es error de uso (sin caché persistente no hay nada que servir) y `--json --jsonl` juntas también. La página enlaza además `https://tributos.alicante.es` (sitio propio de tributos), que esta tarea no consulta.
- Estado: hecho (Ola 2 · SEDE-04 · texto, `--json`, `--jsonl`; la herramienta MCP llega con MCP-01).

## NORMATIVA Y PUBLICACIONES

## regs (alias: normativa)
- Qué es (para la persona): Ordenanzas, reglamentos y ordenanzas fiscales.
- Subcomandos y flags: `list [--area SLUG] [--kind TIPO] [--year AAAA]` (más los comunes de §5.2), `show ID [--article N]`, `search TEXTO [--kind] [--area]`, `sync`, `drafts [--refresh]` — list/show/sync/search llegaron con NORM-01/NORM-02/NORM-03/NORM-04 y `drafts` con NORM-05.
- Cómo reproducir: `ALICANTE_BASE_URL_NORMATIVA=http://127.0.0.1:<puerto> bin/alicante regs list --json` contra las capturas de `testdata/normativa/` y `ALICANTE_BASE_URL_PROYECTOS=http://127.0.0.1:<puerto> bin/alicante regs drafts --json` contra las de `testdata/proyectos/`, ambas servidas en loopback (el arnés `make e2e` llega con su tarea).
- Herramienta MCP: `regs_list`, `regs_search`, `reg_show`, `regs_drafts` (readOnlyHint: true) — llegan con MCP-01.
- Grupo del índice: NORMATIVA Y PUBLICACIONES · atajo 5.
- Pantalla TUI: grupo NORMATIVA Y PUBLICACIONES → `enter` en «normativa» lista las normas, y `enter` en una abre su detalle con la referencia del boletín y sus artículos tal cual los indexó `normativa sync`; los artículos se recorren artículo a artículo con `↑/↓` y `pgup/pgdn` dentro de la misma pantalla (TUI-02). Sin índice o sin la norma, la pantalla lo dice y sugiere `alicante normativa sync`; nunca muestra una norma vacía como si la fuente no tuviera artículos.
- Buscable con `search`: sí (índice regs, el FTS5 del índice local; llega con UX-03).
- Código: `internal/app/regs.go` → `internal/source/normativa/` (client.go, parse.go, parse_ficha.go, drafts.go, drafts_client.go); comando `internal/cli/regs.go`. El motor de extracción de los PDF (NORM-02) vive en `internal/pdftext/`: sello CSV, motor por capas (`pdftotext` xpdf/poppler si el binario existe, Go puro de reserva), calidad (`ok`/`low`/`none`) y partición por artículos a posteriori por regex; `regs` todavía no lo consume.
- Fuente: SRC-NORMA (y SRC-PROY para `drafts`) · portada `www.alicante.es/es/normativa` (154 normas, un único listado Drupal sin paginación) y 20 filtros por área `www.alicante.es/es/normativa/<área>` (SPIKE-03 §2) · caché 24 h **dentro del proceso** (namespace `normativa-listado`); `drafts` sale de `w3.alicante.es/ayuntamiento/iniciativas-normativas/` (65 iniciativas de la ROP vigente, una sola página sin paginación, SPIKE-URB-PROY §4) · caché 1 h dentro del proceso (namespace `normativa-proyectos`); `w3` no publica `robots.txt`, así que la cortesía la impone el código (P-06).
- Fila legal: docs/legal.md#SRC-NORMA y docs/legal.md#SRC-PROY (firmadas el 2026-12-11; no se firma desde el código).
- Esquema: `schemas/regulation.json`, `schemas/article.json`, `schemas/draft_regulation.json`.
- Capturas: `testdata/normativa/listado/` (portada + 20 áreas, con sus `*.entries.json`) y `testdata/normativa/ficha.*.html` (15 fichas), capturadas por SPIKE-03; `testdata/proyectos/listado/` (portada de gobierno abierto, página puente y listado de iniciativas con sus `entries.json`) y `testdata/proyectos/pdf/` (los 3 documentos de proyecto), capturadas por SPIKE-URB-PROY.
- Trampas conocidas: el tipo es una taxonomía de dos niveles (`h3.lineage-item`, portada y áreas); la tabla que lo mapea al vocabulario `kind`/`subkind` de ARRANQUE §4 es cerrada y un tipo nuevo para con `source_changed` (exit 7), igual que una fila que pierde su id `node-normativa-<n>`, su alias o su título. La portada y las áreas no llevan fechas: `--year` no puede filtrar todavía (aviso en `meta.notice`) y nunca se inventa una fecha (P-04). La referencia de publicación (BOP) solo vive dentro del PDF (SPIKE-03 §3): `regs list` entrega `bulletin: null` y `unverified_publication: true` (P-05) hasta que NORM-02/NORM-03 lean el PDF; el sello vertical de validación (CSV) de esos PDF sale como letras sueltas y habrá que limpiarlo. `--area` solo admite los 20 slugs documentados (18 áreas + `el-ayuntamiento` + `la-ciudad`, su unión es exactamente la portada); `--kind` solo admite el vocabulario de §4; ambos fuera de catálogo son error de uso (exit 2). `--offline` es error de uso: la caché del listado vive dentro del proceso y no hay caché persistente. `--since` y `--until` también son error de uso (exit 2): el listado no publica fechas, así que no pueden filtrar nada y responder con todo el corpus sería un no-op silencioso. **Pendiente para el PR siguiente:** `Regulation` no tiene campo de URL en ARRANQUE §4, así que ni el texto ni el JSON llevan la dirección de la ficha de cada norma (`source_url` es la del listado); añadirla exige modelo, esquema y golden en un PR de esquema aparte (AGENTS §6). El texto enseña el PDF de la ficha cuando la fuente lo da. El parser de ficha (`parse_ficha.go`, base de `regs show`) exige tipo completo, áreas, última actualización y al menos un PDF; el Servicio responsable es el único campo opcional (una ficha puede llevar dos). `--json` y `--jsonl` juntas son error de uso; `--limit` negativo también. El extractor de PDF vive en `internal/pdftext` (NORM-02) y `regs` todavía no lo consume: motor por capas (pdftotext si está, Go puro si no), sello CSV limpiado y partición de artículos por regex; `extraction_quality` mide sobre los artículos elegidos, no sobre toda mención, y su límite conocido es que una referencia en prosa capitalizada puede robar el hueco de un número (filtrar cabeceras a mitad de línea rompería `normas-urbanisticas-v7`, 169 → 93), con los recuentos por PDF como guardia.
- Estado: `list`, `show`, `sync`, `search` y `drafts` hechos (Ola 3 · NORM-01 a NORM-05) con texto, `--json` y `--jsonl`; la herramienta MCP llega con MCP-01.
- Búsqueda local (NORM-04): `regs search TEXTO [--kind] [--area] [--limit N]` consulta el FTS del índice que llena `sync`, pliega acentos y mayúsculas (`limites` encuentra «límites»), filtra por tipo y área de la norma, y devuelve por cada acierto el título de la norma, el artículo, su camino y el fragmento con el comando exacto que lo abre (`alicante normativa show <id> --article <n>`). No toca la red: si el índice está vacío lo dice con el aviso de ejecutar `regs sync`, que es distinto de «la ordenanza no dice eso». Trampa: `limit` cero significa todos los aciertos, no ninguno (SQLite leería `LIMIT 0` como vacío); `--json` y `--jsonl` juntos son error de uso.
- Proyectos de reglamentos (NORM-05): `regs drafts [--refresh]` devuelve las 65 iniciativas del listado de `w3.alicante.es/ayuntamiento/iniciativas-normativas/` en el orden de la página, cada una con su fase actual del vocabulario de ARRANQUE §4 (`consulta_previa`, `exposicion_publica`, `aprobacion_inicial`, `aprobacion_definitiva`), su plazo (la fecha que la frase de la exposición pública lleva, `null` si no la trae) y el enlace de esa fase. La tabla que mapea las clases de las fases del portal (`aprobacion_inicial`, `exposicion_publica`, `aprobacion_definitiva`, `publicacion_bop`) al vocabulario de §4 es cerrada (T2): una fase nueva para con `source_changed` (exit 7); `publicacion_bop` no tiene fase propia en §4, así que la tabla la mapea a `aprobacion_definitiva`, que es la que acredita. Las dos formas de la fase definitiva (fecha simple, 26 ítems, y «No hubo alegaciones…», 37) se contestan igual; cuando la frase de la fase actual no lleva enlace (4 ítems) el enlace sale de la fase anterior más reciente que sí lo lleva. El `id` se deriva del título y del día de la aprobación inicial, porque tres modificaciones del IBI repiten el título con días distintos y el listado no da ningún id estable. Trampas: una fila sin fases no se puede contestar sin inventar fase y url: se cuenta y se deja fuera con un aviso que dice cuántas, sin perder el resto del listado; una fecha incoherente de la fuente (hay una publicación antes de su aprobación) se reproduce tal cual y nunca se corrige (P-04); `--offline`, `--json` con `--jsonl` y los filtros `--area/--kind/--year/--grep/--limit/--since/--until` son error de uso (el listado se entrega entero). El enlace del documento de proyecto de las 3 iniciativas en tramitación (`descarga-documento.php?r=SGP&a=YYYY&e=N`) se conserva tal cual en el parser (sin resolverlo ni pedirlo), pero el modelo de §4 no lleva campo de documentos: salir en el JSON exige un PR de esquema aparte (AGENTS §6), igual que la URL de ficha de `regs list`. El histórico por corporaciones (4 páginas en `anteriores/…`) queda para cuando el MVP lo pida.
- Ficha e índice local (NORM-03): `regs sync` recorre el listado, descarga el PDF de cada norma, lo extrae con `internal/pdftext`, guarda el `sha256` y el texto por artículos en la base local, y salta lo que ya tiene el mismo hash; respeta el `Crawl-delay: 10` entre peticiones, así que una primera pasada tarda minutos y las siguientes son incrementales. `regs show ID [--article N]` lee de ese índice: la norma completa o un artículo, con su referencia BOP cuando el PDF la trae (y `unverified_publication: true` cuando no), el aviso de que la versión oficial es la del boletín, y `--offline` sirviendo solo del índice con error honesto si está vacío. La base vive en la ruta de datos de CORE-02 (0700) y solo se abre cuando `show` o `sync` la necesitan; `list` nunca la toca. Trampa: la fecha del BOP sale del PDF en prosa castellana y sin ella la norma queda sin referencia, nunca con una inventada. La pasada incremental salta por identidad (`id` + URL del PDF) y comprueba el `sha256` después de descargar: un PDF reemplazado en la misma URL necesita `--refresh`, porque bajar los 154 en cada pasada costaría más de 25 minutos con el `Crawl-delay: 10`. `regs show` sirve siempre el sello de consulta que escribió `sync`, nunca uno inventado.

## urban (alias: urbanismo)
- Qué es (para la persona): Normativa urbanística y criterios de interpretación.
- Subcomandos y flags: `urban [--kind TIPO] [--grep TEXTO] [--limit N]` · `urban show SLUG` (`list` y `show` ocultos; el índice presenta la fila).
- Cómo reproducir: `ALICANTE_BASE_URL_NORMATIVA=<host-de-capturas> bin/alicante urban --json` (la página es una sola; en CI sirve las capturas de `testdata/urbanismo/` por loopback, igual que `make e2e`).
- Herramienta MCP: ninguna todavía (la fila no tiene búsqueda local).
- Grupo del índice: NORMATIVA Y PUBLICACIONES · atajo 6.
- Pantalla TUI: ninguna.
- Buscable con `search`: no (el índice regs de `regs sync` todavía no recorre el listado urbanístico).
- Código: internal/app/urban.go → internal/source/normativa/ (misma forma Drupal del mismo portal: la fila legal SRC-URB nombra ese paquete compartido; sin paquete nuevo que importe a otro).
- Fuente: SRC-URB · `www.alicante.es/es/contenidos/normativa-urbanistica-municipal` · caché 24 h.
- Fila legal: docs/legal.md#SRC-URB (firmada el 2026-12-11).
- Esquema: schemas/regulation.json.
- Capturas: testdata/urbanismo/ (listado con `entries.json`, 8 fichas con `fichas.entries.json`, 2 PDF).
- Trampas conocidas: la página de contenidos no es una vista: es una página Drupal con tres bloques h2 (Ordenanzas 12, Instrucciones 14, Criterios interpretativos 7) y las anotaciones oficiales (BOP, «Entra en vigor…», expediente URCI) en texto plano tras el enlace; una fila o sección que ya no case para con `source_changed` (exit 7). El `kind` de la fila sale del bloque h2 (tabla cerrada): es grueso — el bloque Ordenanzas mezcla reguladoras y fiscales — y el tipo fino de dos niveles y el PDF oficial salen en `urban show SLUG` (mismo parser de ficha que `regs`). El modelo de §4 no lleva columnas para el grupo, el servicio responsable, la última actualización ni el expediente URCI: salen en el texto legible y quedan fuera del JSON (un PR de esquema aparte los añadiría, AGENTS §6). `--area` y `--year` se registran solo para rechazarse con error de uso (el listado no tiene páginas de área ni fechas); `--offline` también es error de uso (sin caché persistente). Sin BOP en la fuente: cada fila sale `unverified_publication: true` y el enlace al PDF oficial va en la ficha (P-05).
- Estado: implementado (URB-01).

## notices (alias: edictos)
- Qué es (para la persona): Tablón de anuncios y edictos.
- Subcomandos y flags: `notices [--municipal|--others] [--since] [--until] [--grep TEXT]` (más los comunes de §5.2).
- Cómo reproducir: `ALICANTE_FIXTURES=1 bin/alicante notices --json` (hoy: `ALICANTE_BASE_URL_EDICTOS=http://127.0.0.1:<puerto>/edictos.rss bin/alicante edictos --json` contra la captura de `testdata/edictos/` servida en loopback; el arnés `make e2e` llega con su tarea).
- Herramienta MCP: `notices_list` (readOnlyHint: true), llega con MCP-01.
- Grupo del índice: NORMATIVA Y PUBLICACIONES · atajo 7.
- Pantalla TUI: grupo NORMATIVA Y PUBLICACIONES → `enter` en «edictos» lista los edictos con su fecha; nunca copia el cuerpo de terceros (P-07).
- Buscable con `search`: no todavía (los edictos no tienen índice en esta rebanada; UX-03 lo declara en su aviso).
- Código: `internal/app/notices.go` → `internal/source/edictos/` (client.go, parse.go).
- Fuente: SRC-EDICTOS · `https://sedeelectronica.alicante.es/rss/rss20/edictos.rss` · TTL de 15 min **dentro del proceso** (real en MCP y la TUI, que viven lo bastante: un test lo prueba en `internal/app/notices_test.go`); sin caché persistente para edictos, porque P-07 prohíbe guardar cuerpos con nombres de terceros.
- Fila legal: docs/legal.md#SRC-EDICTOS (firmada el 2026-12-11).
- Esquema: `schemas/notice.json` · goldens `internal/cli/testdata/golden/notices.txt` y `notices.json`.
- Capturas: `testdata/edictos/edictos.rss` (10 items, ISO-8859-1, CRLF).
- Trampas conocidas: el feed es ISO-8859-1 a tres niveles (cabecera, declaración XML y bytes): el parser honra la declaración y un test lo prueba (SPIKE-02); si la declaración dice Latin-1 pero los bytes traen UTF-8 (0xC2/0xC3 seguido de byte de continuación), el parser para con `source_changed` en vez de transcodificar a ciegas; el expediente no tiene campo propio, vive dentro del `title` (`OVSA2026000361-189/26`, `MEJD2026000007`, `A01-2026000023`, `VPRI/2026/03/014/0008/00`…): los prefijos aceptados son genéricos (letras de área con dígitos opcionales + año 20xx + correlativo, y la familia con barras) para que un área nueva funcione sin cambiar el parser — lo que no encaje en esas familias sale `null`, nunca inventado (P-04) — y si un título trae dos expedientes se queda el primero (el de más a la izquierda), decisión documentada aquí y no negociada en la salida; `raw_title` queda intacto byte a byte (salvo el espacio exterior) y `title` colapsa el espacio interior si la fuente parte el título en varias líneas; los edictos llevan nombres y documentos de terceros: se muestran al vuelo, no se indexan ni se guardan (P-07, test en `internal/app/notices_test.go`); `--municipal` y `--others` son excluyentes (error de uso); `--json` y `--jsonl` juntas son error de uso, y `--limit` negativo también; **`--offline` es error de uso en este comando**: sin caché persistente no hay nada que servir (ejecuta la consulta sin `--offline`); `--refresh` ignora la caché del proceso, que en una invocación del CLI está vacía de nacimiento; un `--grep` sin resultados sale 0, no es error; el ajuste al ancho de la terminal está **pendiente (UX-04)**: hoy el título sale en una línea sin cortar, sea cual sea su longitud, y `meta.retrieved_at` y los `retrieved_at` de los items comparten precisión de segundos.
- Estado: hecho (Ola 2 · SEDE-01 · texto, `--json`, `--jsonl`, filtros; la herramienta MCP llega con MCP-01).

## news (alias: noticias)
- Qué es (para la persona): Noticias del Ayuntamiento, con su entradilla y su fecha de publicación.
- Subcomandos y flags: `news [--since] [--until] [--grep TEXT] [--limit N]` (más los comunes de §5.2).
- Cómo reproducir: `ALICANTE_BASE_URL_WEB=http://127.0.0.1:<puerto> bin/alicante noticias --json` contra las capturas de `testdata/sede/` servidas en loopback.
- Herramienta MCP: `news` (readOnlyHint: true), llega con MCP-01.
- Grupo del índice: NORMATIVA Y PUBLICACIONES · sin atajo (fila sin número, como `inhabiles`).
- Pantalla TUI: ninguna todavía (llega con TUI-01).
- Buscable con `search`: no (las noticias no están en ningún índice de `search`; lo decidió UX-03: solo entran los índices que existen).
- Código: `internal/app/news.go` → `internal/source/web/` (client.go, parse_news.go).
- Fuente: SRC-NEWS · `https://www.alicante.es/es/noticias` · TTL de 15 min dentro del proceso; sin caché persistente.
- Fila legal: docs/legal.md#SRC-NEWS (firmada el 2026-12-11).
- Esquema: `schemas/news_item.json` · goldens `internal/cli/testdata/golden/news-list.txt`, `news-list.json` y `news-list.jsonl`.
- Capturas: `testdata/sede/noticias.html` (32 filas del listado, pager de 118 páginas) y `testdata/sede/noticias-destacadas.xml`.
- Trampas conocidas: el feed `/es/noticias-destacadas.xml` trae **solo las destacadas** y `/es/noticias.xml` no existe (404), así que «todas las noticias» es un recorrido paginado (`?page=N`, 32 filas por página según la captura, 118 páginas anunciadas): se pide una página por petición, con tope de 10 páginas (`MaxPages`), y `meta.notice` dice cuántas se leyeron y dónde está el resto (T5); la fecha del listado es prosa en castellano («Publicada el 10 Dic 2026») y se lee con el mapa de meses abreviados, siempre a medianoche en hora de Madrid, sin inventar la hora que la fuente no da (P-04); una fila sin entradilla sale `summary: null`; un listado sin filas o con una fila sin título para con `source_changed` (código 7) en vez de devolver menos noticias en silencio; `--offline` es error de uso (sin caché persistente no hay nada que servir); `--json` y `--jsonl` juntas son error de uso.
- Estado: hecho (Ola 2 · PUB-01 · texto, `--json`, `--jsonl`, filtros; la herramienta MCP llega con MCP-01).

## events (alias: agenda)
- Qué es (para la persona): Agenda municipal: qué pasa en Alicante y cuándo, con sus fechas, horas y categoría.
- Subcomandos y flags: `events [--since] [--until] [--grep TEXT] [--limit N]` (más los comunes de §5.2).
- Cómo reproducir: `ALICANTE_BASE_URL_WEB=http://127.0.0.1:<puerto> bin/alicante agenda --json` contra la captura de `testdata/sede/agenda.html` servida en loopback.
- Herramienta MCP: `events` (readOnlyHint: true), llega con MCP-01.
- Grupo del índice: NORMATIVA Y PUBLICACIONES · sin atajo (fila sin número, como `inhabiles`).
- Pantalla TUI: ninguna todavía (llega con TUI-01).
- Buscable con `search`: no (la agenda no está en ningún índice de `search`; lo decidió UX-03: solo entran los índices que existen).
- Código: `internal/app/news.go` → `internal/source/web/` (client.go, parse_agenda.go).
- Fuente: SRC-NEWS · `https://www.alicante.es/es/agenda` · TTL de 6 h dentro del proceso; sin caché persistente.
- Fila legal: docs/legal.md#SRC-NEWS (firmada el 2026-12-11).
- Esquema: `schemas/event.json` · goldens `internal/cli/testdata/golden/events-list.txt`, `events-list.json` y `events-list.jsonl`.
- Capturas: `testdata/sede/agenda.html` (tres bloques: hoy, semana y mes) y `testdata/sede/agenda.xml` (33 items, sin fechas en campos).
- Trampas conocidas: las fechas legibles por máquina están **solo** en el atributo `content` de `date-display-start`/`date-display-end` (ISO-8601 con zona) y se leen de ahí, no del texto en castellano (SPIKE-02 §7); las horas son texto libre del editor (« - 10:00 h», «a 21:30 h») y se conservan tal cual en `start_time`/`end_time` (P-04); la misma actividad aparece en más de un bloque (hoy y semana): se deduplica por su alias de URL; la categoría es el último `<h2>` del bloque anterior a la fila, y una fila sin encabezado previo sale `category: null`; `--since`/`--until` filtran por **solape** con [starts_at, ends_at], así que un evento de tres meses que empezó antes sigue estando en la ventana (T2); `events` ordena por la fecha de inicio y deja al final los eventos sin fecha, en el orden de la página; una página sin bloques de agenda para con `source_changed` (código 7); `--offline` es error de uso; `--json` y `--jsonl` juntas son error de uso.
- Estado: hecho (Ola 2 · PUB-01 · texto, `--json`, `--jsonl`, filtros; la herramienta MCP llega con MCP-01).

## bulletin (alias: boletin)
- Qué es (para la persona): los anuncios del Ayuntamiento en cada boletín oficial; el BOE y el DOGV responden, el BOP llega con PUB-02.
- Subcomandos y flags: `bulletin bop|boe|dogv [--since] [--grep]` más los comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--refresh`, `--offline`). Los tres cuerpos están hechos: el BOE responde también sin boletín indicado (`alicante bulletin`, `alicante boletin`); `bop` sirve las **referencias al BOP que publica el Ayuntamiento** (no un listado del BOP: su `robots.txt` prohíbe las rutas y `/bop2/` da 403); `dogv` sirve el número del día y, en un día sin publicación, lo dice sin error.
- Cómo reproducir: `ALICANTE_BASE_URL_BOE=http://127.0.0.1:<puerto>/ bin/alicante bulletin boe --json` y `ALICANTE_BASE_URL_DOGV=http://127.0.0.1:<puerto>/ bin/alicante bulletin dogv --json` contra las capturas de `testdata/publicaciones/boe/` y `testdata/publicaciones/dogv/` servidas en loopback (los arneses de los tests están en `internal/source/boe/client_test.go`, `internal/source/dogv/client_test.go`, `internal/cli/bulletin_test.go` e `internal/cli/bulletin_dogv_test.go`; el arnés `make e2e` llega con su tarea).
- Herramienta MCP: `bulletin_list` (readOnlyHint: true) · llega con MCP-01.
- Grupo del índice: NORMATIVA Y PUBLICACIONES · atajo 8.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/bulletin.go` → `internal/source/boe/` (client.go, parse.go, filter.go) y `internal/source/dogv/` (client.go, parse.go, filter.go); el BOP iría a `internal/source/bop/` (pendiente).
- Fuente: EXT-BOE · API REST de datos abiertos del BOE (`https://www.boe.es/datosabiertos/api/boe/sumario/AAAAMMDD`, y la tabla auxiliar `/datos-auxiliares/departamentos`) · caché 6 h por día dentro del proceso (§7.2: boletines) y 24 h para el catálogo de departamentos; y EXT-DOGV · API del portal del DOGV (`https://dogv.gva.es/dogv-portal/dogv?date=YYYY-MM-DD&lang=es`) · caché 6 h por día dentro del proceso (§7.2: boletines). Ambas **sin caché persistente** (P-07: nada de los boletines se escribe en disco ni en la base local).
- Fila legal: docs/legal.md#EXT-BOE (firmada el 2026-12-11; aviso legal, condiciones y `robots.txt` leídos el 2026-12-10, SPIKE-05) y docs/legal.md#EXT-DOGV (firmada el 2026-12-11; aviso legal y `robots.txt` leídos el 2026-12-10, SPIKE-05).
- Esquema: `schemas/bulletin_entry.json` · goldens `internal/cli/testdata/golden/bulletin.txt` y `bulletin.json` (BOE) y `bulletin-dogv.txt` y `bulletin-dogv.json` (DOGV).
- Capturas: `testdata/publicaciones/boe/` (SPIKE-05, 2026-12-10: `sumario20261014.raw.json` es la forma real de la API; `sumario20261014.json` es un extracto aplanado que **no** se parsea; `departamentos.json`, `api.txt`, `aviso_legal.txt`, `robots.txt`, `robots_counts.txt`) y `testdata/publicaciones/dogv/` (SPIKE-05, 2026-12-10: `api_dogv_date.json` y `api_latest.json` son la forma real del listado por fecha; `api_organismos.json` es el catálogo de organismos recortado con «Ayuntamiento de Alicante» id 8720; `api_search*.json` son los tres 400 del POST de búsqueda sin confirmar; `api_map.txt`, `avis_legal.txt`, `robots.txt`, `frontend.resultat.html`, `resultat.form.txt`, `api_id.json`).
- Trampas conocidas: la API del BOE no filtra por emisor, el filtro es cliente (SPIKE-05 §2.3): el departamento «Administración Local» (9525) se resuelve contra el **catálogo de departamentos que la propia API sirve** (fuente de verdad del emisor: un código que no esté en el catálogo no entra nunca) y el título se ancla a «del Ayuntamiento de Alicante/Alacant»; «(Alicante/Alacant)» entre paréntesis es de otros ayuntamientos de la provincia (Rafal) y los organismos con «Alicante» en el nombre (Universidad, Fiscalía, INSS) no entran: lo pinzan `TestMunicipal*` y `TestBulletinEmisorCriterionPinned`. Un día sin el Ayuntamiento es una lista vacía con su `meta`, nunca un error. La API del BOE sirve el sumario de un día por petición: `--since` se acota a **7 días** (se conservan los más recientes) y `meta.notice` lo dice; `--until` no se aplica (código 2). `item` y `departamento` aparecen como objeto o como array (la captura trae las dos formas) y el parser acepta ambas. La `url_xml` de cada anuncio del BOE está prohibida por `robots.txt`: se usa `url_html`.

  Del DOGV (SPIKE-05 §4): el emisor es el **nombre exacto del catálogo de organismos que la propia API sirve** («Ayuntamiento de Alicante», id 8720, captura `api_organismos.json`), comparado contra el campo `organismo` de cada disposición: otros ayuntamientos (Catarroja, Xirivella), organismos municipales con entrada propia (Patronato Municipal de Educación Infantil) y cuerpos con «Alicante» en el nombre (Universidad) no entran nunca; lo pinzan `TestEmisorCriterionIsTheCatalogue` y `TestBulletinDogvEmisorCriterionPinned`, y un día sin el Ayuntamiento (el capturado, 10-12-2026) es una lista vacía con su `meta`. El DOGV publica cada anuncio en valenciano y en castellano: se pide **lang=es** y se sirve esa edición sola, sin traducir ni fusionar títulos, y `meta.notice` lo dice (S6). **Ningún PDF sale en la salida**: `robots.txt` del DOGV prohíbe todo el árbol `/datos/`, así que `pdf_url` es siempre null; la URL de cada anuncio es la página del buscador por signatura (`dogv.gva.es/es/resultat-dogv?signatura=AAAA/N`). La fecha fiable es `fechaSumario` (`dd-mm-yyyy`); `cabecera.fecha` va en valenciano aunque se pida lang=es, y `fechaPublicacion` de cada ítem va en `dd/mm/yyyy`. El POST `/dogv/search` (listado por emisor vía API) quedó **sin confirmar**: rechazó los tres formatos de fecha probados (400 ×3, capturas `api_search*.json`), así que el filtro de emisor es cliente sobre el listado por fecha. La respuesta cruda del catálogo de organismos (`/busquedaAvanzada/organismosEmisores`) no se capturó entera: el criterio se fija con la captura recortada (nombre + id 8720) y el paquete no la descarga; si la API sirviera otra grafía del emisor, ese día responde vacío en vez de adivinar. Lo que el DOGV responde para un día sin número (404 u otra cosa) no está capturado: cualquier no-2xx sale `source_changed` (código 7, enlace a la issue prellenada), igual que en el BOE. `--since` se acota a 7 días y `meta.notice` lo dice; `--offline` es error de uso (sin caché persistente); `--json` y `--jsonl` juntas son error de uso.
- Estado: hecho el BOE (Ola 4 · PUB-03) y el DOGV (Ola 4 · PUB-04; texto, `--json`, `--jsonl`, `--since`, `--grep`, `--limit`; la herramienta MCP llega con MCP-01); pendiente BOP (PUB-02).

## EMPLEO PÚBLICO

## jobs (alias: oposiciones)
- Qué es (para la persona): Convocatorias, estados y listas.
- Subcomandos y flags: `jobs list [--year] [--status] [--group] [--shift] [--open]`, `jobs show AÑO/NCONV [--json] [--jsonl]` y `jobs cross AÑO/NCONV [--json] [--jsonl]` o el lote acotado `jobs cross [--open] [--year AAAA] [--limit N]` (más los comunes de §5.2); la fila responde en seco (`alicante oposiciones`) con el mismo listado; los subcomandos van ocultos como `list` (P-14).
- Cómo reproducir: `ALICANTE_BASE_URL_OPOSICIONES=http://127.0.0.1:<puerto>/ bin/alicante oposiciones --json`, `bin/alicante jobs show 2025/18 --json` y `ALICANTE_BASE_URL_BOE=<...> ALICANTE_BASE_URL_DOGV=<...> ALICANTE_BASE_URL_EDICTOS=<...>/edictos.rss bin/alicante jobs cross 2024/35 --json` contra las capturas de `testdata/oposiciones/`, `testdata/publicaciones/boe/`, `testdata/publicaciones/dogv/` y `testdata/edictos/` servidas en loopback (los tests de `internal/cli/jobs_test.go` las levantan: listado en la raíz, ficha en `oposicion.php`, sumario y departamentos en `/datosabiertos/`, DOGV en `/dogv-portal/` y el tablón en `edictos.rss`; el arnés `make e2e` llega con su tarea).
- Herramienta MCP: `jobs_list`, `job_show`, `job_cross` (readOnlyHint: true), llegan con MCP-02.
- Grupo del índice: EMPLEO PÚBLICO · atajo 9.
- Pantalla TUI: grupo EMPLEO PÚBLICO → `enter` en «oposiciones» lista las convocatorias con año, estado y plazas, y `enter` en una abre su ficha con el estado y el historial de estados observado por este programa, cada entrada con su fecha y con la misma frase que el CLI (TUI-02); sin observaciones anteriores, la pantalla lo dice.
- Buscable con `search`: no todavía (las oposiciones no tienen índice en esta rebanada; UX-03 lo declara en su aviso).
- Código: `internal/app/jobs.go` → `internal/source/oposiciones/` (client.go, parse.go, ficha.go).
- Fuente: SRC-OPO · `w3.alicante.es/rrhh/oposiciones/` · caché 1 h **dentro del proceso** (real en MCP y la TUI, que viven lo bastante: un test lo prueba en `internal/source/oposiciones/client_test.go`); sin caché persistente todavía.
- Fila legal: docs/legal.md#SRC-OPO (firmada el 2026-12-11).
- Esquema: `schemas/job_call.json` para el listado, `schemas/job_show.json` para `jobs show` y `schemas/job_cross.json` para `jobs cross` · goldens `internal/cli/testdata/golden/jobs-list.txt`, `jobs-list.json`, `jobs-show.txt`, `jobs-show.json`, `jobs-show.jsonl`, `jobs-cross.txt`, `jobs-cross.json`, `jobs-cross.jsonl`, `jobs-cross-batch.txt` y `jobs-cross-batch.json`.
- Capturas: `testdata/oposiciones/` (SPIKE-04: el listado completo de 126 tarjetas con sus entradas derivadas, 8 fichas, índice de una lista de admitidos sin nombres, robots y aviso legal; las páginas de listas con nombres no están y no se descargarán).
- Trampas conocidas: las cabeceras de sección no casan con sus entradas y están truncadas a 60 caracteres: el parser no las lee ni las guarda, el turno, el grupo, el acceso y el estado salen de cada tarjeta (SPIKE-04 §5, test en `internal/source/oposiciones/parse_test.go`); la identidad es la terna `(anyo, nconv, idconv)` del enlace porque `idconv` se reutiliza entre años y hasta dentro de un año; el vocabulario de estados es cerrado de ocho valores con la errata de la fuente «Fecha primer exámen», normalizado a tokens (`publicacion_bases`… `calificacion_global`) y `--status` filtra por token (un valor desconocido es error de uso que lista los válidos), igual que `--group`, que solo admite los grupos que la fuente publica (A1, A2, B, C1, C2, OAP: el «E» del esquema no está publicado y un grupo inventado como A9 es error de uso, no un listado vacío); el turno admite compuestos (`libre_diversidad_funcional`, `estabilizacion_diversidad_funcional`) que se quedan como un solo valor, y «Promoción Interadministrativa» es turno propio; el token `diversidad_funcional` existe en el modelo para la futura fuente de bolsas (OPO-03) pero ninguna tarjeta de este listado lo publica, así que `--shift diversidad_funcional` es error de uso y no un filtro que solo puede devolver cero; el parser cuenta los enlaces del listado y aborta con `source_changed` si no casan con el número de tarjetas: si una tarjeta pierde su contenedor, el fallo es ruidoso (código 7) y nunca una lista de N−1 en silencio; una convocatoria repetida en el listado aborta con código 7 en lugar de deduplicar (decisión de la review de OPO-01, fijada con test de mutación); `--open` significa que el plazo de instancias está abierto (`plazo_instancias`), el único estado en que se puede pedir plaza; `--year` es el `anyo` del enlace de la tarjeta, nunca el año del OEP de origen que imprime la ficha; `--json` y `--jsonl` juntas son error de uso, y `--limit` negativo también; **`--offline` es error de uso en estos comandos**: sin caché persistente no hay nada que servir (ejecuta la consulta sin `--offline`); un `--grep` sin resultados sale 0, no es error; las listas de admitidos y excluidos llevan nombres y documentos de personas: el paquete no tiene método que las pida ni acepta sus URL (test en `internal/source/oposiciones/parse_test.go`), y los `documents[]` de `jobs show` nunca llevan el enlace de una lista de admitidos, de notas ni del tribunal (test en `internal/source/oposiciones/ficha_test.go`).
- Cruce con boletines (OPO-04): `jobs cross AÑO/NCONV` y el lote acotado `jobs cross --open --year AAAA --limit N` cruzan cada convocatoria con el tablón de edictos, el BOE y el DOGV. La regla es la de S2 de OPO-04: cada coincidencia es explicable —por identificador (el AÑO/NCONV como dos términos consecutivos del título) o por título normalizado (mayúsculas, tildes y puntuación plegadas, y **todos** los términos del título de la convocatoria dentro del del anuncio; el plegado no lematiza: «bombero» no casa con «bomberos»)— y la salida dice cómo casó (`matched_by` y `detail`); un parecido de título que no llega a la regla es silencio con su nota, nunca un «quizá». **El BOP no se pide nunca** (decisión del propietario del 2026-12-11): el cruce solo clasifica los enlaces que la ficha ya publica (`links[]` con `bulletin`, `reference`, `number` y `date` extraídos del propio enlace, nulos si el enlace no los trae; las páginas de bases no son referencias a boletines). BOE y DOGV se consultan **solo por los días que la ficha enlaza** (una petición educada por día distinto, con el mismo camino por día, criterio de emisor y caché en proceso de `bulletin boe` y `bulletin dogv`: no se duplica nada de PUB-03/PUB-04), y el tablón se lee una vez por comando sobre lo que ya sirve `notices`, mostrado al vuelo sin indexar (P-07). Una fuente caída no rompe el cruce (S6): su `check` sale `checked: false` con la nota de qué no se pudo comprobar, `meta.notice` lo dice y el comando sale 0; solo la ficha de la convocatoria falla el comando (su código de §6.3). En lote, una ficha que no se pudo leer va en el `error` de su item y el lote sigue. El lote se acota (S7): sin `--limit`, a 5 convocatorias; con `--limit`, al valor pedido; el tope se dice en `meta.notice` y las fichas del tope son todo lo que se pide. El cruce no graba observaciones en el historial de estados: eso es de `jobs show`. Un cruce sin identificador y sin filtros de lote es error de uso (exit 2), igual que un identificador junto con `--open`/`--year`, `--limit` negativo y `--offline` (sin caché persistente no hay nada que servir).
- Historial observado (S5 de OPO-02): el `history` de `jobs show` es lo que **este CLI ha visto cambiar**, no la historia de la fuente; cada entrada lleva `observed_at` (la fecha de la lectura que la vio, truncada al segundo) y vive en `job_status_history` de la base local (ARRANQUE §7.3); una lectura que ve el mismo estado que la última observación no añade entrada, la primera lectura deja una sola entrada con `history_observed: false` y la salida lo dice (texto y `meta`); no se rellena con estados inventados ni se deduce del orden de los documentos: la sección «Historial del proceso selectivo» de la ficha no se lee (S5). El estado actual sale de la cabecera «Fase actual» de la ficha (los ocho rótulos observados están en `internal/source/oposiciones/ficha.go`; un rótulo nuevo es `source_changed`, código 7). Un identificador `YEAR/NCONV` desconocido sale con el código 4 («no encontrada», cita el sitio) y uno mal formado (sin `/`, partes no numéricas) con el 2 de uso (S9); nunca un objeto vacío con código 0.
- Estado: `jobs list`, `jobs show` y `jobs cross` hechos (Ola 4 · OPO-01, OPO-02 y OPO-04); `jobs pools` con OPO-03. También es la raíz de familia de `jobs pools` (§5.1).

## pools (alias: bolsas)
- Qué es (para la persona): Bolsas de empleo temporal: las convocatorias activas, su estado y sus documentos.
- Subcomandos y flags: sin subcomandos (§5.1 define `jobs pools` sin flags). Flags: `--year AAAA` y `--grep TEXTO` (los filtros que el listado permite con los hechos de SPIKE-04; se aplican sobre lo leído y `meta.notice` lo dice), más los comunes `--json`, `--jsonl`, `--limit`, `--refresh`.
- Cómo reproducir: `ALICANTE_BASE_URL_BOLSAS=http://127.0.0.1:<puerto>/ bin/alicante bolsas --json` y `bin/alicante jobs pools --json` contra las capturas de `testdata/oposiciones/bolsas/` servidas en loopback (los tests de `internal/cli/pools_test.go` las levantan: listado en la raíz y ficha en `bolsa.php`; el arnés `make e2e` llega con su tarea).
- Herramienta MCP: ninguna (llega con MCP-02).
- Grupo del índice: EMPLEO PÚBLICO · atajo 10.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/pools.go` → `internal/source/bolsas/` (client.go, parse.go, ficha.go).
- Fuente: SRC-BOLSAS · `w3.alicante.es/rrhh/bolsas/` (la página municipal `www.alicante.es/es/contenidos/empleo-temporal-ayuntamiento` enlaza aquí) · caché 1 h **dentro del proceso**, igual que oposiciones (§7.2 deja el TTL sin fijar; la hermana cambia al mismo ritmo).
- Fila legal: docs/legal.md#SRC-BOLSAS (firmada el 2026-12-11, con «sin lectura en origen»: aviso legal y robots de SPIKE-04 §6).
- Esquema: `schemas/job_pool.json` · goldens `internal/cli/testdata/golden/pools-list.txt`, `pools-list.json` y `pools-list.jsonl`.
- Capturas: `testdata/oposiciones/bolsas/` (SPIKE-04 §6: página municipal, listado con una bolsa activa y ficha de esa bolsa; las páginas de listas con nombres no están y no se descargarán).
- Trampas conocidas: la serie de bolsas es distinta de la de oposiciones dentro del mismo `w3.alicante.es`: el `nconv` empieza en 501 y el `idconv` en 1, y la identidad es la terna `(anyo, nconv, idconv)` del enlace; las tarjetas del listado no llevan «Plazas», así que `seats` sale a null; los estados y turnos son vocabularios cerrados copiados de la fuente (un rótulo nuevo es `source_changed`, código 7); una lista sin bolsas activas es un resultado válido (exit 0, lista vacía y `meta`), pero una página sin el contenedor `<main>` o con enlaces y tarjetas que no casan es código 7, nunca una lista corta en silencio; el estado y los documentos de cada convocatoria salen de su ficha (`bolsa.php`), una petición educada más por bolsa con la misma caché, y un fallo de ficha para todo el comando; **`--offline` es error de uso** (sin caché persistente no hay nada que servir); `--json` y `--jsonl` juntas y `--limit` negativo son error de uso; **S4**: una bolsa es una lista de personas — este comando sirve convocatorias, estados y documentos, nunca integrantes, puntuaciones ni identificadores: el paquete no tiene método que pida las páginas de listas (test en `internal/source/bolsas/parse_test.go`), los `documents[]` nunca llevan un enlace de lista, notas ni tribunal aunque la ficha los enlace (test en `internal/source/bolsas/ficha_test.go`) y las claves JSON de la salida son exactamente las del modelo (test en `internal/cli/pools_test.go`).
- Estado: hecho (Ola 4 · OPO-03). Ruta anidada de §5.1: `jobs pools` (misma orden, misma salida).

## VIVIENDA

## housing (alias: vivienda)
- Qué es (para la persona): Censo, programas, promociones y convocatorias. Responde `programs`, `requirements PROGRAMA`, `census`, `calls` y `promotions`.
- Subcomandos y flags: `programs [--limit N] [--refresh] [--offline]`, `requirements PROGRAMA [--refresh] [--offline]`, `census [--inscription-date AAAA-MM-DD] [--refresh] [--offline]`, `calls [--open] [--refresh] [--offline]`, `promotions [--status ESTADO] [--neighbourhood BARRIO] [--regime REGIMEN] [--json] [--jsonl]` (ocultos como los de `bus`; la raíz responde con la lista de subcomandos y sale 2 sin uno válido). Las vigilancias de `watch` ya miran estas fuentes (las tres cableadas en VIV-05): `housing-promo` vigila las noticias de las promociones de la lista curada (una entrada por promoción cuya noticia el portal sigue publicando, con el estado que la lista sirve, el día que la evidencia publica y el par P-07 de la noticia), `housing-call` vigila las convocatorias (una entrada por convocatoria, con su estado «abierta»/«cerrada»/«desconocido» (desconocido cuando la fuente no publica plazo) y el par P-07) y `housing-renewal` el recordatorio de renovación con la fecha de alta como asunto.
- Cómo reproducir: `ALICANTE_BASE_URL_PMVA=http://127.0.0.1:<puerto> bin/alicante housing programs --json` · `ALICANTE_BASE_URL_PMVA=http://127.0.0.1:<puerto> bin/alicante housing requirements emancipacion --json` (atajo `vivienda requisitos emancipacion`) · `ALICANTE_BASE_URL_PMVA=http://127.0.0.1:<puerto> bin/alicante housing census --json` y `… housing census --inscription-date 2025-03-14` (atajo `vivienda censo`) · `ALICANTE_BASE_URL_PMVA=http://127.0.0.1:<puerto> ALICANTE_BASE_URL_BDNS=http://127.0.0.1:<puerto2> ALICANTE_BASE_URL_DOGV=http://127.0.0.1:<puerto3> bin/alicante housing calls --json` y `… housing calls --open` (atajo `vivienda convocatorias`), con la noticia y las bases del Bono de `testdata/convocatorias/` servidas en loopback y un servidor de BDNS y DOGV montado por los tests de `internal/cli/housing_test.go` (la búsqueda y el detalle del API, y el número del día, montados en la prueba; nunca la red real).
- Herramienta MCP: `housing_programs`, `housing_requirements`, `housing_census`, `housing_calls`, `housing_promotions` (readOnlyHint: true).
- Grupo del índice: VIVIENDA · atajo 11.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice vivienda: programas, promociones y convocatorias en caché).
- Código: `internal/cli/housing.go` → `internal/app/housing.go`, `internal/app/housing_census.go`, `internal/app/housing_calls.go` y `internal/app/housing_promotions.go` → `internal/source/pmva/` (el cruce de `calls` reutiliza además los clientes de `internal/source/bdns/` — con su filtro de emisor — y `internal/source/dogv/`, que ya existen; `promotions` sirve la lista curada de `internal/source/promociones/`, datos del repositorio, sin red).
- Fuente: SRC-PMVA · `https://www.alicante.es/es/contenidos/alquiler-viviendas-sociales` (programas), las **cinco fichas de trámite del censo** — inscripción `/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal`, renovación `/es/tramites/renovacion-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato`, modificación `/es/tramites/modificacion-datos-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del`, baja de la persona `/es/tramites/baja-persona-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal` y baja de la unidad `/es/tramites/baja-toda-unidad-convivencial-censo-demandantes-viviendas-publicas-arrendamiento-del` (dos slug truncados como los publica el portal; uno inventado responde 403 con «Página no encontrada»), una petición educada por ficha — y `https://www.alicante.es/sites/default/files/documentos/202409/bases-censo-demandantes-vivienda.pdf` (bases generales, 70 páginas con capa de texto; se lee con el motor disponible de `internal/pdftext` — el propio en Go o `pdftotext` si está instalado; si esta máquina no puede decodificar el texto del PDF, la respuesta sirve los requisitos de la página y lo dice en `meta.notice` con el enlace, y con `pdftotext` aparecen las citas de las cláusulas) · TTL 24 h · **`calls` (VIV-04) cruza tres fuentes**: la **noticia del Bono** `https://www.alicante.es/es/noticias/bases-ayudas-destinadas-al-alquiler-vivienda` (200, `node-type-noticias`, cuerpo en `field-name-field-noticia-contenido`: cuantía, condiciones, plazo con sus dos fechas —14 de mayo a 12 de junio de 2026— y canal) y **las bases del Bono** `https://www.alicante.es/sites/default/files/documentos/202605/bases-aprobadas-jgl-28-04-2026.pdf` (JGL 28-04-2026, 9 páginas con capa de texto; se lee con el motor disponible — el propio en Go no la decodifica y responde el aviso de «no se han podido leer en esta máquina», `pdftotext` sí), **EXT-BDNS** (el cliente existente con su filtro de emisor `nivel2 = ALICANTE` + `nivel3 = AYUNTAMIENTO DE ALICANTE`, acotado después por el título publicado: solo entran las convocatorias cuyo título lleva vivienda, viviendas, alquiler, lloguer, habitatge o habitatges — la acotación se declara en `meta.notice` con lo leído y lo que entró, nunca una etiqueta de vivienda que no se pueda mostrar) y **EXT-DOGV** (el cliente existente: el número del día, solo los anuncios del Ayuntamiento tras su criterio de emisor, acotados por el mismo título publicado) · TTL 24 h el portal, 6 h BDNS y DOGV · la Generalitat publica su propio Bono por ejercicio (no por municipio) y no existe listado por municipio de EVha ni del Registro de Vivienda (SPIKE-14): lo dice `meta.notice`.
- Fuente: SRC-PROMO · la **lista curada** es datos del repositorio (`internal/source/promociones/list.go`); cada estado se sostiene en la noticia del portal capturada en `testdata/promociones/` que lo dice — `…/es/noticias/alicante-termina-15-viviendas-alquiler-joven-del-porton-casco-antiguo` (El Portón: obras terminadas y selección de inquilinos iniciada — evidencia anterior, historia, 2025-12-15), `…/es/noticias/patronato-vivienda-da-10-primeras-llaves-viviendas-jovenes-porton` (El Portón: primeras 10 llaves entregadas — evidencia del estado servido, 2026-04-01; El Portón es una entrada con estas dos evidencias en orden de publicación), `…/es/noticias/alicante-acelera-obras-14-viviendas-jovenes-san-gabriel-darlas-verano` (San Gabriel en obras, 2026-01-12), `…/es/noticias/alicante-construira-32-viviendas-sociales-calle-ceuta-35-millones` (calle Ceuta a concurso, 2025-03-13) y `…/es/noticias/alicante-acoge-rabasa-promocion-viviendas-alquiler-asequible-del-plan-vive` (Plan Vive Rabasa en obras, 2025-04-04) —; el parser de una noticia (`internal/source/promociones/parse.go`) comprueba la lista contra las capturas y lo reutiliza la vigilancia `housing-promo` de VIV-05 · sin red y sin caché: la lista se sirve del repositorio, con el sello de revisión del 2026-12-14 como `retrieved_at`.
- Fila legal: `docs/legal.md#SRC-PMVA` (firmada el 2026-12-11; lecturas en origen del 2026-12-14 anotadas en la fila) · SRC-PROMO: `docs/legal.md#SRC-PROMO` (firmada el 2026-12-11, lecturas en origen del 2026-12-14 anotadas en la fila).
- Esquema: `schemas/housing_program_cited.json` para el ítem que sirve `housing programs` (VIV-01: requisitos citados, agrupados y con su cita, más el handoff; el patrón de DIA-04 con `water`) y `schemas/housing_requirement.json` para el ítem de `housing requirements PROGRAMA` (VIV-01) y `schemas/housing_census_step.json` para cada ítem que sirve `housing census` (VIV-02: los cinco trámites, cada uno con lo que su ficha publica, el handoff y — en la renovación — el recordatorio de renovación; archivo propio creado para el comando, sin reescribir ningún esquema de dev). `schemas/housing_program.json` es **solo** la entidad de §4 que `internal/model` valida y que `alicante schema housing_program` sirve: el contrato de la entidad no se toca en VIV-01. `schemas/housing_call.json` para cada ítem que sirve `housing calls` (VIV-04: la convocatoria con su `kind` — `bdns`, `bono` o `dogv` —, su `status_date` — la fecha que publica la fuente —, su evidencia con URL y su `open` aritmético — null sin plazo publicado —; archivo propio creado para el comando, sin reescribir ningún esquema de dev). `schemas/housing_program.json` es **solo** la entidad de §4 que `internal/model` valida y que `alicante schema housing_program` sirve: el contrato de la entidad no se toca en VIV-01. `schemas/housing_promotion_item.json` para cada ítem que sirve `housing promotions` (VIV-03: la promoción con su estado publicado, su `status_date` y su evidencia — la noticia capturada con su URL, su fecha y la frase publicada que sostiene el estado; archivo propio creado para el comando: `schemas/housing_promotion.json` ya existía en dev como entidad de §4 y no se reescribe).
- Capturas: `testdata/vivienda/alquiler-viviendas-sociales.html` y `testdata/vivienda/bases-censo-demandantes-vivienda.pdf` (SPIKE-14, 2026-12-14), y `testdata/censo/` — las cinco fichas de trámite del censo con su ficha de captura (VIV-02, 2026-12-14); la copia de la ficha de alta que VIV-01 guardó como `testdata/vivienda/censo-solicitud-inscripcion.html` se unificó en VIV-02 con la de `testdata/censo/inscripcion.html` (misma página, una sola captura, la de VIV-02) · `testdata/convocatorias/` — la noticia del Bono y las bases PDF con su ficha de captura (VIV-04, 2026-12-14) · `testdata/promociones/` — las cinco noticias que sostienen los estados de la lista curada, con su ficha de captura (VIV-03, 2026-12-14): `porton-fin.html`, `porton-entrega.html`, `san-gabriel.html`, `ceuta.html` y `rabasa.html`, cada una una página `node-type-noticias` con el cuerpo en `field-name-field-noticia-contenido`, la fecha escrita dentro del primer párrafo y `article:published_time` en la cabecera.
- Trampas conocidas: los requisitos del PDF viven en cláusulas numeradas (8ª, 9ª común y por programa en los apartados A/B/C, 12ª necesidad, 13ª límite IPREM, 19ª variación de datos, 20ª vigencia) y los de la página son prosa y listas: se citan tal cual, nunca resumidos; el PDF lleva el sello PortaFirmas en las 70 páginas y el parser limpia ese bloque con la forma exacta de la captura (un cambio de sello es código 7); las fichas del censo enlazan un tramitador con identificación (Cl@ve) en otro dominio (`bpmpmv.alicante.es/OAC/TramitadorExt.jsp…`) que el comando nunca llama ni sugiere — su URL no sale en ninguna salida, pinneado en los tres niveles: la presentación es handoff con los canales publicados; el censo no publica el estado del expediente de una persona y `meta.notice` lo dice; el recordatorio de renovación es aritmética sobre la frase publicada de la ficha de renovación («Las inscripciones mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de alta. La renovación deberá solicitarse dentro del periodo de vigencia.»): con `--inscription-date AAAA-MM-DD` calcula hasta cuándo llega la vigencia y **la fecha no se guarda, se escribe ni se cachea en ningún sitio** (la consulta a la fuente no lleva ningún campo con ella y ningún store se abre, pinneado en `internal/app/housing_test.go` y `internal/cli/housing_test.go`); el fin del bienio nunca cae después del aniversario de la alta: si el año del fin no tiene ese día (alta el 29-02 de un año bisiesto), la vigencia acaba el último día de ese mes (2024-02-29 → 2026-02-28) y el render lo dice con una cláusula corta; una fecha de alta posterior a hoy se sirve igual (la aritmética va sobre la regla publicada) y el render pide comprobarla; el tramitador con identificación es requisito de forma de cada ficha (`WantsIdentification`): perderlo de `field-tramite-enlace` es código 7; una ficha que pierde un campo que su captura documenta (título, descripción, apartado de observaciones, modelos, enlace, bases o documentación según la ficha, o la regla de dos años en la renovación) es código 7 — la renovación no publica bases ni documentación y la modificación no publica bases: esa es su forma, no un error; `housing` nunca decide si alguien cumple requisitos ni pide ingresos, unidad de convivencia ni situación de la persona (§5.1, golden + `internal/app/housing_test.go`); un programa que no existe se responde con las publicadas (código 4), sin adivinar; si el motor disponible no puede decodificar el texto del PDF de las bases (máquina sin `pdftotext`), la respuesta no falla: sirve los requisitos de la página con su cita y `meta.notice` dice qué no se ha podido leer, por qué y el enlace al PDF (con `pdftotext` aparecen las citas de las cláusulas); falla con `source_changed` (7) solo cuando la página también se pierde o cuando el motor externo leyó el PDF y las cláusulas ya no salen; no hay un listado oficial único de promociones: la lista es **curada y versionada en el repositorio** (`internal/source/promociones/list.go`, con su comentario de cómo añadir una entrada), cada estado lleva su fuente y su fecha, y se sostiene en la noticia capturada que lo dice — un estado nuevo de una promoción conocida es una evidencia nueva al final de su entrada, nunca una entrada nueva: la entrada lleva UNA promoción con sus evidencias en orden de publicación (El Portón es una entrada con dos — la de las obras terminadas, 2025-12-15, es historia y el render lo dice; el estado servido es el de la última, las llaves entregadas, 2026-04-01) (VIV-03, decisión del dueño); cada evidencia lleva las dos fechas que su noticia publica — la del meta (`article:published_time`) y la que escribe el texto — y el render dice cuál es cuál cuando no coinciden; los filtros `--status`, `--neighbourhood` y `--regime` son literales (encaje sin acentos ni mayúsculas sobre lo publicado) y un estado o régimen que no es uno de los publicados — o que va más allá de uno publicado («entregada hoy») — se responde con error de uso (código 2) que nombra los publicados; `--refresh` y `--offline` no cambian nada (la lista es datos del repositorio, sin red) y se rechazan con código 2; en `promotions`, ningún ítem sale sin `status_date` y su evidencia con URL, pinneado por test en `internal/app/housing_test.go`, `internal/app/housing_promotions_test.go` e `internal/source/promociones/list_test.go` (AGENTS §5.1); el inventario del dueño (ARRANQUE §2) registra un estado posterior de calle Ceuta (32 VPP adjudicadas en septiembre de 2026, 6 para el Patronato) sin noticia capturada que lo respalde: la lista curada no lo sirve — solo sirve lo que una captura de testdata/promociones/ respalda — y `meta.notice` lo declara. En `calls`: el estado abierto o cerrado es **aritmética sobre las fechas publicadas y la fecha de hoy, no una decisión** — `open` es null cuando la fuente no publica plazo y `--open` no asume ninguna apertura — y `meta.notice` lo declara; la acotación de BDNS y del DOGV es por el título publicado (palabras declaradas en `meta.notice`, nunca una etiqueta que no se pueda mostrar); las bases del Bono no se decodifican con el motor propio (máquina sin `pdftotext`): la respuesta lleva lo que la noticia publica — la cuantía, las condiciones y el plazo, donde está la fecha — y `meta.notice` lo dice con el enlace al PDF; una noticia que pierde un campo que su captura documenta (título, cuerpo, cuantía, plazo con sus dos fechas, condiciones, bases o enlaces, o el sello de fecha) es código 7; `meta.notice` dice además que no existe listado por municipio de EVha ni del Registro de Vivienda y que la Generalitat publica su propio Bono por ejercicio, no por municipio.
- Estado: hecho para `programs`, `requirements PROGRAMA`, `census`, `calls` y `promotions` (Ola 5B · VIV-01, VIV-02, VIV-04 y VIV-03).

## DEPORTES

`calendar`, `courses`, `track`, `book`, `school` y `entities` son comandos de primer nivel y filas del índice; la raíz oculta `sports` (alias `deportes`) sostiene las rutas anidadas de §5.1 (`sports calendar`, …), que reenvían al mismo cuerpo.

## calendar (alias: calendario)
- Qué es (para la persona): la línea de tiempo de la temporada deportiva municipal — ventanas de la página de actividades (preinscripción online, sorteo, pago, vacantes por público y la matriculación de verano) y plazos de cada trámite del listado de la Concejalía (Deporte Escolar, reservas de temporada de entidades, campus, subvenciones) — cada una con su fuente, su texto literal y su enlace. No preinscribe, matricula ni reserva nada.
- Subcomandos y flags: sin subcomandos; `--season AAAA-AAAA` y `--for personas|menores|entidades`, más los comunes de §5.2 (`--json`, `--jsonl`, `--refresh`, `--offline`). `--json` y `--jsonl` son excluyentes; `--offline` sin caché en proceso responde `source_unavailable` con **código 6**; un `--for` desconocido es error de uso con **código 2** que nombra las tres audiencias.
- Cómo reproducir: `ALICANTE_BASE_URL_DEP_WEB=<servidor de capturas> bin/alicante sports calendar --season 2026-2027 --json` (httptest con `testdata/dep-web/`); `bin/alicante deportes calendario` es la misma fila por la ruta anidada de §5.1.
- Herramienta MCP: `sports_calendar` (readOnlyHint: true).
- Grupo del índice: DEPORTES · atajo 12.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice deportes: fechas y normas en caché).
- Código: internal/app/sports_calendar.go → internal/source/dep-web/ (calendar.go).
- Fuente: SRC-DEP-WEB · `https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas` y `https://www.alicante.es/es/tramites/deportes` · caché 24 h.
- Fila legal: docs/legal.md#SRC-DEP-WEB (firmada el 2026-12-11; lecturas en origen del 2026-12-15 anotadas).
- Esquema: `schemas/sports-calendar.json`.
- Capturas: `testdata/dep-web/` (`actividades-deportivas.html` y `tramites-deportes.html`, del 2026-12-15, anonimizadas con los tokens de `scripts/scan_pii.sh`).
- Trampas conocidas: el año que una ventana no escribe (pago, por ejemplo) se toma de la temporada que la página nombra (`Nueva Temporada de invierno 2026-2027`) y nunca de la fecha de captura; si falta, sale `null`; la audiencia se toma de lo que dice el título o la etiqueta (`entidades`, `menores`); la entrada que no nombra público queda sin audiencia y sale para cualquiera, sin etiquetarla «personas»; el año de la matriculación de verano sale del encabezado `CALENDARIO DE VERANO AAAA`; las filas sin plazo publicado no salen; las fechas se ordenan por su inicio y las que no traen fecha van al final.
- Estado: hecha (DEP-01 · T1-T3).

## courses (alias: cursos)
- Qué es (para la persona): el catálogo de actividades y cursos de la temporada — cada actividad (acuáticas y físicas) con el tramo de edad que su descripción publica, el nivel cuando la fuente lo nombra y la descripción literal, y la tabla de precios sin bonificar del calendario de gradas. La fuente no atribuye instalación a cada actividad y la salida lo dice.
- Subcomandos y flags: sin subcomandos; `--age N`, `--family acuaticas|fisicas`, `--level TEXTO`, `--facility TEXTO` (aceptado: la fuente no atribuye instalación y la respuesta va vacía con el aviso) y comunes de §5.2 (`--json`, `--jsonl`, `--refresh`, `--offline`). `--offline` sin caché en proceso responde `source_unavailable` con **código 6**; una edad negativa o una familia desconocida son error de uso con **código 2**.
- Cómo reproducir: `ALICANTE_BASE_URL_DEP_WEB=<servidor de capturas> bin/alicante sports courses --age 4 --json` (httptest con `testdata/dep-catalogo/`); `bin/alicante deportes cursos` es la misma fila por la ruta anidada de §5.1.
- Herramienta MCP: `sports_courses` (readOnlyHint: true).
- Grupo del índice: DEPORTES · atajo 13.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice deportes: cursos de la temporada en caché).
- Código: internal/app/sports_courses.go → internal/source/dep-web/ (courses.go).
- Fuente: SRC-DEP-WEB · los tres PDF que enlaza `https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas` (descripción acuática, descripción física, calendario de precios de gradas) · caché 24 h.
- Fila legal: docs/legal.md#SRC-DEP-WEB (firmada el 2026-12-11; lecturas en origen del 2026-12-15 anotadas).
- Esquema: `schemas/sports-courses.json`.
- Capturas: `testdata/dep-catalogo/` (los tres PDF del 2026-12-15 y sus textos extraídos en origen, pasados a UTF-8 y anonimizados con los tokens de `scripts/scan_pii.sh`; ficha de captura en su README).
- Trampas conocidas: el lector Go de `internal/pdftext` (el de una máquina sin `pdftotext`, como el runner de ubuntu) extrae el PDF acuático con los encabezados detrás de sus descripciones y el físico en otro orden: el parser exige la maqueta de la captura (prefijo del documento y orden de los pares) y, si no la encuentra, **degrada con aviso y el enlace al PDF**, nunca sirve una descripción a la actividad equivocada; los precios son sin bonificar (las bonificaciones exigen empadronamiento); las filas de precio se agrupan por bloques que vuelven a empezar en `LUNES Y MIÉRCOLES` porque el lector Go mete las dos tablas seguidas; la temporada sale del encabezado `CUATRIMESTRE AAAA/AAAA` o, si el lector no lo trae, del rango de fechas del calendario.
- Estado: hecha (DEP-02 · T1-T3).

## swim (alias: natacion)
- Qué es (para la persona): la natación y las actividades acuáticas municipales de la temporada — natación por niveles (preescolar, infantil, cadete, juvenil, adultos, mayores), aquagym, natación para embarazadas y la actividad acuática adaptada — con su tramo de edad publicado y el precio del calendario. Es el atajo de `courses` con la familia acuática fijada.
- Subcomandos y flags: sin subcomandos; `--age N` y comunes de §5.2 (`--json`, `--jsonl`, `--refresh`, `--offline`). `--offline` sin caché → **código 6**; edad negativa → **código 2**.
- Cómo reproducir: `ALICANTE_BASE_URL_DEP_WEB=<servidor de capturas> bin/alicante sports swim --age 4 --json`; `bin/alicante deportes natacion` es la misma fila por la ruta anidada de §5.1.
- Herramienta MCP: `sports_swim` (readOnlyHint: true).
- Grupo del índice: DEPORTES · sin atajo de número (la fila comparte la del índice con `instalaciones`, `cuenta` y `natacion`).
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice deportes: cursos de la temporada en caché).
- Código: internal/app/sports_courses.go (SportsSwim) → internal/source/dep-web/ (courses.go).
- Fuente: SRC-DEP-WEB · los mismos tres PDF de `courses`.
- Fila legal: docs/legal.md#SRC-DEP-WEB.
- Esquema: `schemas/sports-courses.json` (el mismo ítem del catálogo).
- Capturas: `testdata/dep-catalogo/`.
- Trampas conocidas: las de `courses`; la actividad adaptada sale del pie del calendario de precios (`Actividad acuática adaptada`) y no lleva tramo de edad porque la fuente no lo publica.
- Estado: hecha (DEP-02 · T1-T3).

## prices (alias: precios)
- Qué es (para la persona): el precio público de las instalaciones deportivas, citado de la ordenanza artículo por artículo — las bonificaciones (con su porcentaje y si exigen empadronamiento en Alicante) y los bloques de la tabla de tarifas, verbatim, con la referencia de BOP de la ordenanza. No resume ni concluye elegibilidad.
- Subcomandos y flags: sin subcomandos; `--activity TEXTO` (sobre el título del bloque y su texto), `--resident` (solo bonificaciones que exigen empadronamiento) y comunes de §5.2 (`--json`, `--jsonl`, `--refresh`, `--offline`). `--offline` sin caché → **código 6**.
- Cómo reproducir: `ALICANTE_BASE_URL_DEP_WEB=<servidor de capturas> bin/alicante sports prices --json` (httptest con `testdata/dep-norma/`); `bin/alicante deportes precios` es la misma fila por la ruta anidada de §5.1.
- Herramienta MCP: `sports_prices` (readOnlyHint: true).
- Grupo del índice: DEPORTES · sin atajo de número (la fila comparte la del índice con `instalaciones`, `cuenta`, `natacion` y `devoluciones`).
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice deportes: fechas y normas en caché).
- Código: internal/app/sports_prices.go → internal/source/dep-web/ (norma.go).
- Fuente: SRC-DEP-WEB · `https://www.alicante.es/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales` y su PDF `…/ppinstadep.pdf` · caché 24 h.
- Fila legal: docs/legal.md#SRC-DEP-WEB y #SRC-DEP-NORMA (firmadas el 2026-12-11; lecturas en origen del 2026-12-16 anotadas).
- Esquema: `schemas/sports-prices.json`.
- Capturas: `testdata/dep-norma/` (fichas, índice y los dos PDF del 2026-12-16; los HTML anonimizados con los tokens de `scripts/scan_pii.sh`; ficha de captura en su README).
- Trampas conocidas: el texto de los PDF se colapsa antes de parsear (el motor Go sin `pdftotext` da un token por línea); las secciones se anclan en `A.1.1.`, `A.1.2.`/`B) Cuadro de Tarifas`, `ARTÍCULO 6º` y los encabezados romanos; si la maqueta no es la de la captura, **degrada con aviso y enlace** (nunca inventa un precio); las bonificaciones del 50 % exigen empadronamiento en Alicante (o licencia federativa por club, donde el texto lo dice).
- Estado: hecha (DEP-04 · T1-T3).

## refund (alias: devoluciones)
- Qué es (para la persona): las reglas de baja, devolución de precios públicos y anulación de reservas — citadas artículo por artículo del reglamento de uso y de la ordenanza, con su texto literal y su enlace — y el trámite de devolución de la sede como handoff (lo presenta la persona).
- Subcomandos y flags: sin subcomandos; comunes de §5.2 (`--json`, `--jsonl`, `--refresh`, `--offline`). `--offline` sin caché → **código 6**.
- Cómo reproducir: `ALICANTE_BASE_URL_DEP_WEB=<servidor de capturas> bin/alicante sports refund --json`; `bin/alicante deportes devoluciones` es la misma fila.
- Herramienta MCP: `sports_refund` (readOnlyHint: true).
- Grupo del índice: DEPORTES · sin atajo de número (comparte la fila con `precios`).
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice deportes: normas en caché).
- Código: internal/app/sports_prices.go (SportsRefund) → internal/source/dep-web/ (norma.go).
- Fuente: SRC-DEP-WEB · `…/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante` + `…/202201/reglamento-instal-deport-municip.pdf`, y la ordenanza · caché 24 h.
- Fila legal: docs/legal.md#SRC-DEP-NORMA y #SRC-DEP-WEB.
- Esquema: `schemas/sports-refund.json`.
- Capturas: `testdata/dep-norma/`.
- Trampas conocidas: las reglas salen de partir el texto por los encabezados `Artículo N`/`ARTÍCULO Nº` y quedarse con las frases que nombran devolución, anulación, baja o reintegro; si el motor no lee la maqueta de alguna norma, se degrada con aviso y enlace; el trámite es handoff, nunca se presenta.
- Estado: hecha (DEP-04 · T1-T3).

## track (alias: pista, atletismo)
- Qué es (para la persona): la pista de atletismo del Estadio Joaquín Villar — horario con su periodo y aviso vigente, quién puede entrar y cómo, los precios y bonificaciones citados del protocolo, las normas de pista y gimnasio, y los cierres que la fuente publica (hoy ninguno, y se dice). No publica `open_now`: la fuente no da el estado en vivo.
- Subcomandos y flags: `status|hours|rules|tickets|closures` (sección opcional; `status` por defecto) y comunes de §5.2 (`--json`, `--jsonl`, `--refresh`, `--offline`). `--json` y `--jsonl` son excluyentes; `--offline` sin caché en proceso responde `source_unavailable` con **código 6**; una sección desconocida es error de uso con **código 2** que nombra las cinco.
- Cómo reproducir: `ALICANTE_BASE_URL_DEP_WEB=<servidor de capturas> bin/alicante sports track tickets --json` (httptest con `testdata/dep-pista/`); `bin/alicante pista` y `bin/alicante deportes pista` son la misma fila por sus alias y la ruta anidada de §5.1.
- Herramienta MCP: `sports_track` (readOnlyHint: true).
- Grupo del índice: DEPORTES · atajo 14.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice deportes: instalaciones y normas en caché).
- Código: internal/app/sports_track.go → internal/source/dep-web/ (parse_track.go, parse_protocol.go).
- Fuente: SRC-DEP-PISTA · `https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar`, `…/es/contenidos/pista-atletismo` y el protocolo PDF que la ficha enlaza · caché 24 h.
- Fila legal: docs/legal.md#SRC-DEP-PISTA (firmada el 2026-12-11; lecturas en origen del 2026-12-15 anotadas).
- Esquema: `schemas/sports-track.json` (`open_now` siempre `null`, `closures` vacío mientras la fuente no publique cierres).
- Capturas: `testdata/dep-pista/` (ficha, protocolo de 7 páginas con capa de texto y página `contenidos`, del 2026-12-15; teléfonos y correos con los tokens de `scripts/scan_pii.sh`; ficha de captura en su README).
- Trampas conocidas: el horario recurrente no lleva año (`1-oct → 15-jun` se sirve como `--10-01 → --06-15`, nunca un año inventado); no hay horario de verano publicado ni cierres por competición (se dicen, no se inventan); la URL del protocolo PDF y la de la noticia de horarios cambian de sufijo entre temporadas, así que la vigilancia `track` mira la ficha y la página `contenidos`; las bonificaciones se citan del protocolo sin concluir elegibilidad; el nombre del estadio lleva el nombre de la persona a quien está dedicado — es el topónimo oficial, nunca un campo de persona.
- Estado: hecha (DEP-09 · T1-T3). Vigilancia `track` activa (6 h).

## book (alias: reservar)
- Qué es (para la persona): Pistas, abonos e inscripciones (tu cuenta).
- Subcomandos y flags: sin subcomandos todavía (§5.1 define `sports book` / `sports enrol` como handoff a la plataforma).
- Cómo reproducir: sin implementar todavía; cuando llegue será handoff (y candidato a `tramitar` con navegador, D-21).
- Herramienta MCP: ninguna.
- Grupo del índice: DEPORTES · atajo 15.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: pendiente.
- Fuente: SRC-DEP-PLAT · `w2.alicante.es/ciudadano/` · TTL sin fijar en §7.2.
- Fila legal: pendiente (docs/legal.md todavía no tiene filas firmadas).
- Esquema: `schemas/handoff.json`.
- Capturas: ninguna todavía.
- Trampas conocidas: la plataforma solo admite personas dadas de alta en persona; su pantalla de entrada es dominio de identificación en `internal/tramitar`.
- Estado: pendiente (Ola 5C · DEP-08). Ruta anidada de §5.1: `sports book`.

## school (alias: deporte-escolar, escolar)
- Qué es (para la persona): Deporte Escolar: calendarios y clasificaciones.
- Subcomandos y flags: `school [calendars|standings|schedule|rules] [--sport] [--category]`.
- Cómo reproducir: `ALICANTE_FIXTURES=1 bin/alicante school calendars --json` (el cuerpo llega con la Ola 5C).
- Herramienta MCP: ninguna.
- Grupo del índice: DEPORTES · atajo 16.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice deportes: calendarios en caché).
- Código: pendiente.
- Fuente: SRC-DEP-ESC · `deporte-escolar.alicante.es` · TTL sin fijar en §7.2.
- Fila legal: pendiente (docs/legal.md todavía no tiene filas firmadas).
- Esquema: pendiente.
- Capturas: ninguna todavía.
- Trampas conocidas: el Deporte Escolar nunca guarda ni muestra nombres de deportistas (menores).
- Estado: pendiente (Ola 5C · DEP-05). Ruta anidada de §5.1: `sports school`.

## entities (alias: entidades)
- Qué es (para la persona): Reservas de temporada, eventos, campus, subvenciones.
- Subcomandos y flags: `entities [reservations|events|campus|grants]`.
- Cómo reproducir: `ALICANTE_FIXTURES=1 bin/alicante entities reservations --json` (el cuerpo llega con la Ola 5C).
- Herramienta MCP: ninguna.
- Grupo del índice: DEPORTES · atajo 17.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice deportes: fechas y normas en caché).
- Código: pendiente.
- Fuente: SRC-DEP-ENT y SRC-DEP-SUBV · sede electrónica y fichas de trámite · TTL sin fijar en §7.2.
- Fila legal: pendiente (docs/legal.md todavía no tiene filas firmadas).
- Esquema: pendiente.
- Capturas: ninguna todavía.
- Trampas conocidas: la presentación es en la sede con firma: handoff, sin escritura desde aquí.
- Estado: pendiente (Ola 5C · DEP-06). Ruta anidada de §5.1: `sports entities`.

## AYUNTAMIENTO Y DINERO PÚBLICO

## council (alias: pleno)
- Qué es (para la persona): Próximo pleno, sesiones y órdenes del día.
- Subcomandos y flags: `next`, `sessions [--year]`, `show ID`; flags del lote: `--limit`, `--json`, `--jsonl`, `--refresh`, `--offline` (rechazada: la fuente no tiene caché persistente).
- Cómo reproducir: `ALICANTE_BASE_URL_PLENO=http://127.0.0.1:PUERTO/ayuntamiento/plenos/ bin/alicante council sessions --json` contra un servidor que sirva `testdata/publicaciones/pleno/` (los tests lo hacen en `internal/cli/council_test.go` y `internal/app/council_test.go`).
- Herramienta MCP: `council_next`, `council_show` (readOnlyHint: true; llegan con MCP-01).
- Grupo del índice: AYUNTAMIENTO Y DINERO PÚBLICO · atajo 18.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice council, órdenes del día en caché; la herramienta llega con MCP-01).
- Código: `internal/app/council.go` → `internal/source/pleno/` (client.go, parse.go, agenda.go).
- Fuente: SRC-PLENO · índice `w3.alicante.es/ayuntamiento/plenos/?anyo=AAAA` · PDF del orden del día `descarga-documento.php?tipo=1&fecha=DD%2FMM%2FAAAA&sesion=N` · caché 6 h.
- Fila legal: `docs/legal.md` SRC-PLENO (firmada el 2026-12-11; lecturas en origen anotadas el 2026-12-12, P-12).
- Esquema: `schemas/council_session.json`.
- Capturas: `testdata/publicaciones/pleno/` (`w3_plenos_fila.html`, `w3_plenos.txt`, `w3_plenos2025.txt`, `orden_del_dia_20261126_s1.pdf`, cabeceras).
- Trampas conocidas: la clave de sesión es `(fecha, sesion)` del `href`, nunca la posición (un mismo día lleva 2–3 sesiones y el 04-12-2026 va con `sesion=2`); el identificador es `pleno-AAAA-MM-DD-sN`; el año del listado sale del encabezado de la página, no de la consulta; el orden del día es el PDF leído con `internal/pdftext` y numera como el PDF (`I-1.1.`); el motor Go puro no sabe leer el cuerpo de los PDF de PortaFirmas (solo el bloque del sello): sin `pdftotext` en la máquina el PDF es `source_changed` (7), nunca un orden del día vacío; el índice no publica hora de la sesión ni enlace al directo (vienen en la noticia de `www.alicante.es`, sin captura estructurada, no se inventan); `next` mira solo la página que el índice sirve por defecto, no busca en años vecinos.
- Estado: hecho (Ola 4 · PLENO-01 · T1–T4; la herramienta MCP llega con MCP-01).

## contracts (alias: contratos)
- Qué es (para la persona): Licitaciones del Ayuntamiento en PLACSP.
- Subcomandos y flags: `contracts [--open] [--min-budget IMPORTE] [--type CODIGO]`; flags del lote: `--limit`, `--json`, `--jsonl`, `--refresh`, `--offline` (rechazada: la fuente no tiene caché persistente).
- Cómo reproducir: `ALICANTE_BASE_URL_PLACSP=http://127.0.0.1:PUERTO bin/alicante contracts --json` contra un servidor que sirva `testdata/publicaciones/placsp/` (los tests lo hacen en `internal/cli/contracts_test.go` y `internal/app/contracts_test.go`).
- Herramienta MCP: `contracts_list` (readOnlyHint: true; llega con MCP-01).
- Grupo del índice: AYUNTAMIENTO Y DINERO PÚBLICO · atajo 19.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/contracts.go` → `internal/source/placsp/` (client.go, parse.go, filter.go).
- Fuente: EXT-PLACSP · `contrataciondelestado.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom` (ATOM/CODICE) · caché 6 h.
- Fila legal: `docs/legal.md` EXT-PLACSP (firmada el 2026-12-11; aviso legal y `robots.txt` leídos en origen el 2026-12-12, P-12).
- Esquema: `schemas/placsp_tender.json` (el de `schemas/tender.json` es el marcador de la entidad SRC-TRANSP del estatuto, que esta implementación sustituye).
- Capturas: `testdata/publicaciones/placsp/licitaciones.fixture.atom.txt` (derivada, 2026-12-12: 5 entradas reales de otros órganos, de la copia truncada del feed, + la **entrada real del Ayuntamiento**, 69/26, de la copia completa que el propietario descargó después; sin entradas derivadas; teléfonos, correos y NIE ocultos con tokens) y las lecturas del portal (`aviso_legal.html`, `robots.txt`, rechazos del WAF).
- Trampas conocidas: el criterio de emisor es el **DIR3** que publica el feed en `cac:LocatedContractingParty/cac:Party` (`L01030149`), nunca el parecido del nombre; los DIR3 de la cadena `ParentLocatedParty` son de otros órganos y no se leen; los organismos autónomos del Ayuntamiento quedan pendientes de derivar del propio feed. El canal sirve ficheros de 500 entradas encadenados con `rel="next"`: el comando lee **solo la primera página** (la más reciente) y no rastrea (P-12: `robots.txt` con `Disallow: /`). El plazo es solo `TenderSubmissionDeadlinePeriod`: las mismas entradas llevan `DocumentAvailabilityPeriod` y `ParticipationRequestReceptionPeriod`. La primera copia de la captura va con la codificación doble del texto («Ã³») y las cinco entradas de otros órganos la conservan; la entrada real del Ayuntamiento (69/26), de la segunda copia, llega en UTF-8 limpio: el parser sirve los bytes tal cual (P-04) y el render legible plega los saltos de línea del título. `--type` compara el `TypeCode` de CODICE tal cual (el vocabulario real de la captura: 1, 2, 3, 7, 8, 50).
- Estado: hecho (Ola 5 · CONT-01 · T2–T4; la herramienta MCP llega con MCP-01).

## grants (alias: subvenciones)
- Qué es (para la persona): Convocatorias de subvenciones del Ayuntamiento y sus organismos en la BDNS.
- Subcomandos y flags: `grants [--open]`; flags del lote: `--limit`, `--json`, `--jsonl`, `--refresh`, `--offline` (rechazada: la fuente no tiene caché persistente).
- Cómo reproducir: `ALICANTE_BASE_URL_BDNS=http://127.0.0.1:PUERTO bin/alicante grants --json` contra un servidor que sirva `testdata/bdns/` (los tests lo hacen en `internal/cli/grants_test.go` y `internal/app/grants_test.go`).
- Herramienta MCP: ninguna todavía (`grants_list` readOnlyHint llega con MCP-01).
- Grupo del índice: AYUNTAMIENTO Y DINERO PÚBLICO · atajo 20.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/grants.go` → `internal/source/bdns/` (client.go, parse.go, filter.go).
- Fuente: EXT-BDNS · `infosubvenciones.es` API REST JSON (`/bdnstrans/api/convocatorias/busqueda?vpd=GE` y `/bdnstrans/api/convocatorias?numConv=…`) · caché 6 h.
- Fila legal: `docs/legal.md` EXT-BDNS (firmada el 2026-12-11; aviso legal y `robots.txt` leídos en origen el 2026-12-12, P-12).
- Esquema: `schemas/bdns_grant.json` (el de `schemas/grant.json` es el marcador de la entidad §4 del estatuto, que no alcanza a llevar los campos del órgano que el criterio de emisor publica; esta implementación lo sustituye).
- Capturas: `testdata/bdns/` (12-12-2026: dos páginas de la búsqueda y el detalle de la 948274 de Almoradí, con sus cabeceras; el shell de la SPA, el `robots.txt` rechazado por el WAF y el aviso legal del propio portal).
- Trampas conocidas: el criterio de emisor es el par que la API publica en cada fila — `nivel2` (municipio: `ALICANTE`) y `nivel3` (órgano: `AYUNTAMIENTO DE ALICANTE`) — comparado exacto, **nunca el parecido del título** (las capturas llevan convocatorias de Almoradí cuyo extracto se publica en el B.O.P. de Alicante); los organismos autónomos del Ayuntamiento quedan pendientes de derivar de la propia API (SPIKE-08) y entran añadiendo su `nivel3` a `internal/source/bdns/filter.go`, nunca aflojando el criterio; el `nivel2` del Ayuntamiento no salió en la ventana de captura (las dos páginas llevan las convocatorias del día, ninguna del emisor) y su lado positivo lleva test construido. La lectura es acotada: **dos páginas de la búsqueda** (las más recientes, page 0 y 1) y **un detalle por convocatoria que pasa el criterio**, cada una una petición por ventana de caché; el API reporta 67083 páginas y nada las recorre. La búsqueda trae filas finas (sin plazo ni importe ni URL): el plazo (`fechaInicioSolicitud`/`fechaFinSolicitud`), el importe (`presupuestoTotal`) y los beneficiarios vienen del detalle, y una convocatoria sin plazo publicado se sirve con nulos — la captura 948274 publica el suyo solo como prosa (`textInicio`/`textFin`), que no se interpreta. `--open` filtra por el plazo publicado (cubre hoy); si la fuente no publica plazo, meta.notice lo dice y no se inventa ninguna apertura. La URL es la ficha de la convocatoria en el portal (`bdnstrans/GE/es/convocatorias/<código>`, la ruta de la propia aplicación del portal); el detalle trae además `anuncios` y `documentos`, **vacíos en la captura**: su forma no está documentada y no se lee hasta tener captura. El aviso legal manda citar «Origen de los datos: Intervención General de la Administración del Estado» (la `attribution` lo lleva literal) y el API estampa en cada respuesta su advertencia de datos dinámicos (en `meta.notice`). Para capturas futuras: el `robots.txt` del host **no existe** (el WAF de Hacienda responde «Autorización Requerida») y los ficheros estáticos de la SPA exigen `Referer` («Acceso Denegado» sin él); el API no lo necesita.
- Estado: hecho (Ola 5 · SUBV-01 · T1–T4; la herramienta MCP llega con MCP-01).

## budget (alias: presupuesto)
- Qué es (para la persona): Presupuesto, modificaciones de crédito y liquidación del ejercicio que publica el portal de gobierno abierto, cada documento con su fecha y su enlace, y los importes por capítulo de los PDF «resumen por capítulos» del presupuesto municipal.
- Subcomandos y flags: `budget [--year AAAA]` (y la fila en pelo, `alicante presupuesto`); flags comunes `--limit`, `--grep`, `--refresh`, `--json`, `--jsonl`; `--offline` es error de uso (sin caché persistente no hay nada que servir) y `--json --jsonl` juntas también.
- Cómo reproducir: `ALICANTE_BASE_URL_TRANSPARENCIA=<servidor-de-capturas> bin/alicante budget --year 2025 --json` (y `presupuesto`); sin red, contra las capturas de `testdata/transparencia/` (los tests lo hacen en `internal/cli/budget_test.go` y `internal/app/budget_test.go`).
- Herramienta MCP: ninguna todavía (`budget_list` readOnlyHint llega con MCP-01).
- Grupo del índice: AYUNTAMIENTO Y DINERO PÚBLICO · atajo 21.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/budget.go` → `internal/source/transparencia/`.
- Fuente: SRC-TRANSP · `www.alicante.es/es/gobierno-abierto` · caché 6 h (aplica la fila de «boletines, pleno, contratos, subvenciones» de §7.2 por ser portal de publicación) **dentro del proceso** (namespace `transparencia`); sin caché persistente.
- Fila legal: SRC-TRANSP (docs/legal.md, firmada el 2026-12-11; aviso legal y `robots.txt` leídos en origen el 2026-12-12, TRIB-02).
- Esquema: `schemas/budget_item.json`.
- Capturas: `testdata/transparencia/` (página del portal, listado de presupuestos, página del ejercicio 2025, listado de modificaciones y los dos PDF «resumen por capítulos» de 2025, TRIB-02, 2026-12-12) más el aviso legal y el `robots.txt` del portal (capturados por TRIB-01 en `testdata/tributos/`).
- Trampas conocidas: el portal publica el presupuesto **por ejercicio** como una página de documentos (listado «Presupuestos generales», una fila por ejercicio: 2018–2026, la prórroga de 2022 cuenta como ejercicio 2023) y las modificaciones como expedientes enlazados (listado «Modificaciones presupuestarias», el año va en cada título); los importes por capítulo solo están en los PDF «Ingresos/Gastos resumen por capítulos» de la sección municipal, que la fuente baja y lee con `pdftext` (los mismos títulos existen en cada organismo autónomo y ahí son solo enlaces). `--year` sin coincidencia es lista vacía (exit 0), no error. Nada se calcula (S6): ni totales fuera del publicado, ni desviaciones, ni porcentajes de ejecución. Solo se conoce la forma de la página de ejercicio capturada (2025); una página de otro año con otra forma para con `source_changed` (exit 7) en vez de inventarse. Sin `pdftotext` en la máquina, el motor Go extrae el texto de esos PDF pero no separa sus filas de capítulo: el comando sirve igualmente la documentación del ejercicio y las modificaciones (exit 0) y lo dice en `meta.notice` con la razón, y `source_changed` queda para una página cuya forma cambió, nunca para un motor que no puede leer. La fila legal está firmada «sin lectura en origen»; el aviso legal y el `robots.txt` se leyeron el 2026-12-12 (TRIB-02) y están anotados en la fila.
- Estado: implementado (Ola 5 · TRIB-02).

## taxes (alias: tributos)
- Qué es (para la persona): Calendario del contribuyente: periodos de pago voluntario por tributo y fecha de cargo de los domiciliados.
- Subcomandos y flags: `taxes calendar [--year]` (y la fila en pelo, `alicante tributos`); flags comunes `--limit`, `--grep`, `--refresh`, `--json`, `--jsonl`; `--offline` es error de uso (sin caché persistente no hay nada que servir) y `--json --jsonl` juntas también.
- Cómo reproducir: `ALICANTE_BASE_URL_TRIBUTOS=<servidor-de-capturas> bin/alicante tributos calendario --json` (y `taxes calendar`); sin red, contra las capturas de `testdata/tributos/`.
- Herramienta MCP: ninguna todavía (`taxes_calendar` readOnlyHint llega con MCP-01).
- Grupo del índice: AYUNTAMIENTO Y DINERO PÚBLICO · atajo 22.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/taxes.go` → `internal/source/tributos/`.
- Fuente: SRC-TRIB (`/es/contenidos/calendario-del-contribuyente`) · `www.alicante.es` · caché 7 días (calendario fiscal, §7.2) **dentro del proceso** (namespace `tributos`); sin caché persistente.
- Fila legal: SRC-TRIB (docs/legal.md, firmada el 2026-12-11; aviso legal y `robots.txt` leídos en origen el 2026-12-12, TRIB-01).
- Esquema: `schemas/tax_period.json`.
- Capturas: `testdata/tributos/calendario-del-contribuyente.html` (página completa, TRIB-01, 2026-12-12) más el `robots.txt` y el aviso legal del portal.
- Trampas conocidas: la página publica el calendario **recurrente**, «de cada año», sin año ni selector de año: las fechas que sirve el comando llevan el año pedido (`--year`) o el de la consulta, y así lo dice `meta.notice`; no se inventa un año y no se computa nada (la regla de traslado al día hábil posterior viaja como la nota que la página publica: el cómputo es PLZ-01, `deadline`). Una fila sin periodo ni fecha de cargo legibles, una tabla que falta o una lista de plazos sin la forma capturada paran con `source_changed` (exit 7): nunca se devuelve menos de lo que la página lista. El identificador es el slug del nombre del tributo más el año, nunca la posición de la fila. La sección «Sistemas especiales de pago» (fraccionamiento IBI en 6 plazos) entra como periodos solo con fecha de cargo. El pago y los recibos son handoff; este comando solo muestra el calendario.
- Estado: implementado (Ola 5 · TRIB-01).

## holidays (alias: inhabiles)
- Qué es (para la persona): Días inhábiles en Alicante y comprobación de una fecha.
- Subcomandos y flags: `holidays [--year]` / `holidays check FECHA`.
- Cómo reproducir: `ALICANTE_BASE_URL_SEDE=<servidor-de-capturas> bin/alicante inhabiles --json` y `bin/alicante inhabiles check 2026-01-01 --json`.
- Herramienta MCP: ninguna todavía (`holidays` readOnlyHint llega con MCP-01).
- Grupo del índice: AYUNTAMIENTO Y DINERO PÚBLICO · fila sin número de atajo.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/holidays.go` → `internal/source/sede/`.
- Fuente: SRC-SEDE (`/inhabiles.php`) · `sedeelectronica.alicante.es` · caché de 7 días **dentro del proceso** (namespace `sede-inhabiles`); sin caché persistente.
- Fila legal: SRC-SEDE (docs/legal.md, firmada el 2026-12-11).
- Esquema: `schemas/holiday.json` (días) y `schemas/holiday-check.json` (veredicto de `check`).
- Capturas: `testdata/sede/inhabiles.html` (página completa, SPIKE-02).
- Trampas conocidas: la página publica solo el año en curso (2026 en la captura); una fecha fuera de los años publicados nunca sale como «hábil»: el comando avisa de que no tiene ese calendario y hasta qué año llega (exit 4), y los años cubiertos viajan en `meta.notice` («años publicados: 2026») y en el pie del texto. Una entrada de la lista que el parser no entiende (sin dos puntos tras `</strong>`, fecha imposible como «30 de febrero de 2026», mes desconocido) para el parse con `source_changed` (exit 7): nunca se devuelve menos de lo que la página lista. Una redirección a un host fuera de la lista de permitidos sale `outside_sede` (exit 2). `scope` solo cuando la página lo marca («(Fiesta Comunidad)» → autonómico, «(Fiesta Local)» → local); si no lo marca, null. Los sábados y domingos del año son inhábiles por la regla que la propia página enuncia. Fechas en prosa castellana («1 de enero de 2026»), sin ISO en el HTML. `holidays check` no admite `--year`, `--grep` ni `--limit` (error de uso).
- Estado: implementado (Ola 2 · SEDE-02).

## deadline (alias: plazo)
- Qué es (para la persona): Cómputo de plazos de la Ley 39/2015 con el calendario de días inhábiles de la Sede.
- Subcomandos y flags: `deadline --from DATE --days N [--business|--natural]|--months N|--years N`.
- Cómo reproducir: `ALICANTE_BASE_URL_SEDE=<servidor-de-capturas> bin/alicante plazo --from 2026-01-01 --days 3 --json` y `bin/alicante plazo --from 2026-01-15 --months 1`.
- Herramienta MCP: ninguna todavía (`deadline_compute` readOnlyHint llega con MCP-01).
- Grupo del índice: AYUNTAMIENTO Y DINERO PÚBLICO · atajo 23.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/deadline.go` → `internal/deadline/` (puro: sin red, sin reloj implícito, §8.2).
- Fuente: SRC-SEDE (`/inhabiles.php`) · `sedeelectronica.alicante.es` · caché 7 días (inhábiles).
- Fila legal: SRC-SEDE (docs/legal.md, firmada el 2026-12-11).
- Esquema: la vista JSON es la propia de la fila, `DeadlineView` en `internal/app` (sin cambio en `internal/model` ni en `schemas/`); los días del calendario salen en `holidays` con `schemas/holiday.json`.
- Capturas: `testdata/sede/inhabiles.html` (página completa, SPIKE-02).
- Trampas conocidas: cada paso del cómputo cita su artículo de la Ley 39/2015 (30.1 exclusiones, 30.2 naturales explícitos, 30.3 inicio y mes sin día equivalente, 30.4 prórroga del último día inhábil); el modo `--business` es el defecto de los plazos por días (art. 30.1) y `--natural` nunca sale por defecto (art. 30.2); agosto se cuenta como hábil y la salida lo dice cuando el cómputo lo toca, con su art. 43.4 (S7: ninguna fuente capturada lo declara inhábil para Alicante); `--days`, `--months` y `--years` son excluyentes (una cantidad por consulta) y `--business`/`--natural` solo aplican a `--days`; una fecha de `--from` o un vencimiento fuera de los años publicados es error tipado (exit 4) que lista los años cubiertos, igual que `holidays`, y el cómputo no continúa (S6); `--offline` es error de uso (la fuente no tiene caché persistente); `--json` y `--jsonl` juntas son error de uso.
- Estado: implementado (Ola 3 · PLZ-01).

- Interpretación documentada (PLZ-01): el vencimiento por meses o años se ancla al número de día de la notificación (de fecha a fecha: notificado el 15, vence el 15; notificado el 31 de enero, el 28 de febrero por el art. 30.3), que es la lectura dominante y la que hace coherente la regla del día sin equivalente. El «día siguiente» como primer día contado se aplica igual en días y en meses, así que vence = notificación + cantidad. La cita del paso de inicio es el art. 30.3 en todos los casos: ese artículo rige los plazos de meses y años, y para los días la regla del día siguiente llega por doctrina, no por los arts. 30.1-30.4; se cita el 30.3 porque es el único que la enuncia.

## CIUDAD

## bus
- Qué es (para la persona): Autobuses urbanos: paradas, horarios programados y rutas.
- Subcomandos y flags: `bus stops [--grep TEXTO] [--limit N]` · `bus arrivals --stop PARADA [--at HH:MM] [--limit N]` · `bus route CODIGO [--limit N]` (más los comunes de §5.2: `--json`, `--jsonl`, `--refresh`; `--offline` es error de uso). Sin subcomando la fila se niega con la lista; un subcomando desconocido también (exit 2). `--stop` es el identificador de la parada (o un texto que case con un solo nombre); `--at HH:MM` fija la hora de referencia (por defecto, la del reloj); `--since`/`--until`/`--grep` en las vistas que no los leen son error de uso.
- Cómo reproducir: `ALICANTE_BASE_URL_BUS=<doble local>/descarga ALICANTE_NAP_TOKEN=… bin/alicante bus stops --json` (el doble local sirve el paso 1 con `enlaceDescarga` y el paso 2 con el ZIP GTFS; los tests lo hacen en `internal/cli/bus_test.go` e `internal/source/movilidad/bus_test.go`).
- Herramienta MCP: `bus_stops`, `bus_arrivals`, `bus_route` (readOnlyHint: true; la fila `transit_arrivals` de §9 se sirve con estas tres).
- Grupo del índice: CIUDAD · atajo 24.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/bus.go` → `internal/source/movilidad/` (bus.go, el cliente de dos pasos; gtfs.go, el parser que comparte con el tram).
- Fuente: SRC-MOV · conjunto NAP 1392 «Autobuses urbanos de Alicante», publicado por Vectalia / UTE MIA (`https://nap.transportes.gob.es/ConjuntoDato/Detail/1392`; descarga: `https://nap.transportes.gob.es/api/v2/fichero/1607/descarga` con cabecera `ApiKey`) · caché de 7 días **dentro del proceso** (el GTFS se republica por mes: una ventana de minutos no compra nada y una de meses serviría un horario cambiado; sin caché persistente).
- Fila legal: docs/legal.md#SRC-MOV (lecturas en origen del 2026-12-13 anotadas por el dueño; licencia: la LDA del NAP, reutilización con la atribución «Powered by MITRAMS» y su enlace; las condiciones propias de Vectalia **no están publicadas**).
- Esquema: `schemas/bus_stop.json` (paradas, con sus líneas) y `schemas/bus_arrival.json` (pasadas programadas; `bus arrivals`) · goldens `internal/cli/testdata/golden/bus-stops.txt`, `bus-stops.json`, `bus-stops.jsonl`, `bus-arrivals.txt`, `bus-arrivals.json`, `bus-arrivals.jsonl`, `bus-route.txt` y `bus-route.json`.
- Capturas: `testdata/tram/google_transit.zip` sirve de carga GTFS estándar en los tests con el doble local (el GTFS real del bus se captura el día que el dueño ejecute con su token; no hay captura de bus en `testdata/`).
- Trampas conocidas: **flujo de dos pasos del NAP**: paso 1 `GET /api/v2/fichero/1607/descarga` con la cabecera `ApiKey` (el Swagger la declara como esquema `JWT: {type: apiKey, name: ApiKey, in: header}`; sin ella el NAP responde 401), que contesta `{"success":true,"data":{"enlaceDescarga":"https://…amazonaws.com/…"}}`; paso 2 descargar esa URL prefirmada de S3 **sin la cabecera** y solo si su host es el que la respuesta nombra (la lista de hosts se deriva de la respuesta, nunca de un literal). **El token solo viene del entorno**: `ALICANTE_NAP_TOKEN` se lee en el momento de la llamada, nunca se guarda, se registra, se imprime ni se escribe; sin la variable el comando responde el fallo de credencial de la casa (exit 3) nombrando la variable y el conjunto 1392, y un 401 se cuenta como credencial rechazada, no como host bloqueado. **Sin GTFS-Realtime**: los horarios son los publicados, no llegadas en vivo, y `meta.notice` lo dice con esas palabras; no se calculan retrasos ni posiciones. **Licencia y atribución**: la LDA del NAP pide la atribución «Powered by MITRAMS» con enlace; las condiciones propias de Vectalia no están publicadas y se dice en `meta.notice`. El horario cruza medianoche con horas 24, 25… tal como el feed las publica; el día de servicio sale del calendario del propio horario; una parada o línea que no casa es `not_found` (exit 4) o vacío con su aviso, nunca un error de red; `--json` y `--jsonl` juntas son error de uso, y `--limit` negativo también.
- Estado: hecho (Ola 6 · MOV-01 · texto, `--json`, `--jsonl`, las tres vistas, refusals y herramienta MCP).

## tram
- Qué es (para la persona): El TRAM: paradas y próximos tranvías.
- Subcomandos y flags: `tram [--route CODIGO] [--stop TEXTO] [--at HH:MM]` (más los comunes de §5.2). Sin `--stop`, lista las paradas con sus líneas; con `--stop TEXTO` (subcadena en el nombre, sin regex) muestra, para cada parada que casa, los próximos del día de servicio; `--route CODIGO` casa el nombre corto de la línea (1, 2, 3, 4, 5, 9) o el `route_id` del horario; `--at HH:MM` fija la hora de referencia (por defecto, la del reloj).
- Cómo reproducir: `ALICANTE_FIXTURES=1 bin/alicante tram --json` (hoy: `ALICANTE_BASE_URL_TRAM=http://127.0.0.1:<puerto>/google_transit.zip bin/alicante tram --json` y `... tram --stop luceros --at 12:00 --json` contra la captura de `testdata/tram/` servida en loopback; el arnés `make e2e` llega con su tarea). Los tests lo hacen en `internal/cli/tram_test.go`.
- Herramienta MCP: ninguna.
- Grupo del índice: CIUDAD · atajo 24.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/app/tram.go` → `internal/source/movilidad/` (client.go, gtfs.go).
- Fuente: SRC-MOV · `http://www.tramalicante.es/google_transit_feed/google_transit.zip` · caché de 24 h **dentro del proceso** (un horario que cambia por temporada, no por minuto); sin caché persistente.
- Fila legal: docs/legal.md#SRC-MOV (el paquete `internal/source/movilidad/` se declara en la fila SRC-MOV; la anota el coordinador — la licencia propia del feed no está publicada, y el conjunto vive también en el NAP bajo la LDA del MITRAMS).
- Esquema: `schemas/stop.json` (paradas, con sus rutas) y `schemas/arrival.json` (pasadas; `--stop`) · goldens `internal/cli/testdata/golden/tram.txt`, `tram.json`, `tram.jsonl`, `tram-departures.txt` y `tram-departures.json`.
- Capturas: `testdata/tram/google_transit.zip` (GTFS oficial del operador, 2026-12-13: agency, calendar, calendar_dates, trips, stop_times de 1,7 MB, stops, routes y shapes).
- Trampas conocidas: **GTFS estático, sin tiempo real** (verificado el 2026-12-13): «próximos» significa según el horario publicado y `meta.notice` lo dice con esas palabras; no se calculan retrasos ni posiciones. **La hora es la del horario**: los tiempos son los de `stop_times.txt` floreados a HH:MM, y una carrera que cruza medianoche conserva la hora de horario que publica el feed (24, 25…), sin rebatirla al día siguiente. **El día de servicio sale del calendario del propio horario** (`calendar` + `calendar_dates`, excepciones 1 y 2): una parada sin servicio hoy lo dice, y un día sin servicio tampoco es error. **El ZIP se lee en memoria**: una descarga entera (330 KB) y 1,7 MB de `stop_times` por consulta, dentro del TTL; un ZIP o un CSV con forma inesperada (columna que falta, fila rota, hora o fecha ilegible, id repetido, rango de calendario disparatado) para con `source_changed` (exit 7), nunca se adivina. Una parada o ruta que no casa es vacío con su aviso, nunca un error; `--offline` es error de uso (sin caché persistente); `--json` y `--jsonl` juntas son error de uso, y `--limit` negativo también; `--at` exige HH:MM (usa `model.ParseClock`) y en el JSON los próximos salen como items `arrival` propios (uno por pasada, cada uno con su parada), no anidados en la parada. El feed va en UTF-8 sin BOM con CRLF y las horas pueden llegar a 27 h (27:xx del último tranvía).
- Estado: hecho (Ola 6 · MOV-02 · texto, `--json`, `--jsonl`, filtros; sin herramienta MCP — §9 no la lista).

## parking
- Qué es (para la persona): Parkings públicos.
- Subcomandos y flags: sin subcomandos todavía (§5.1 lo condiciona a SPIKE-07 y H-01).
- Cómo reproducir: `ALICANTE_FIXTURES=1 bin/alicante parking --json` (el cuerpo llega con la Ola 6, si H-01 lo aprueba).
- Herramienta MCP: ninguna.
- Grupo del índice: CIUDAD · atajo 24.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: pendiente → `internal/source/movilidad/` (§8.3).
- Fuente: SRC-MOV · `movilidad.alicante.es` · caché 60 s (parkings).
- Fila legal: pendiente (docs/legal.md todavía no tiene filas firmadas).
- Esquema: `schemas/parking.json`.
- Capturas: ninguna todavía.
- Trampas conocidas: el backend de «Alicante se mueve» es desconocido; API [S] en SPIKE-07.
- Estado: pendiente (Ola 6 · MOV-03).

## air (alias: aire)
- Qué es (para la persona): la calidad del aire por estación y hora: contaminantes y meteorología tal como los mide la red, con unidad y banda de índice.
- Subcomandos y flags: sin subcomandos; `--station` (una sola estación, por código `03014006` o nombre) más las comunes de §5.2 (`--json`, `--jsonl`, `--refresh`, `--offline`; `--limit`/`--grep`/`--since`/`--until` se reciben pero la fila no las usa). `--json` y `--jsonl` son excluyentes. `--offline` es error de uso (la fuente no tiene caché persistente).
- Cómo reproducir: `ALICANTE_BASE_URL_AIRE=<servidor de capturas> bin/alicante air --json` (patrón `make e2e`: un httptest con `testdata/aire/mediciones-ultimos-2000.csv` servido como `text/csv`; sin servidor no hay red en los tests).
- Herramienta MCP: ninguna en esta ola (llega con su tarea; §9 no lista `air` como herramienta MCP todavía).
- Grupo del índice: CIUDAD · atajo 24.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice de comandos, fila 24: `aire`).
- Código: internal/app/air.go → internal/source/aire/.
- Fuente: SRC-AIRE-M (la página municipal solo describe el servicio, no publica lecturas) y EXT-AIRE · `https://dadesobertes.gva.es/dataset/a6cb2dcf-7c08-42b1-957f-0ec7cdd16ab4/resource/20e3d8ff-ee72-47fe-95c6-c36a134648a5/download/medidas-de-contaminacion-por-horas-ultimos-2000-registros.csv` (una petición GET anónima) · caché 24 h (el portal declara «actualización diaria» en el título del conjunto).
- Fila legal: docs/legal.md EXT-AIRE, la anota el coordinador (ENV-01 S8: licencia CC-BY del portal, `robots.txt`, y que la página municipal no publica lecturas).
- Esquema: `schemas/air_reading.json` (completado por ENV-01 solo con lo que el portal publica).
- Capturas: `testdata/aire/mediciones-ultimos-2000.csv` (CSV del portal, capturado el 2026-12-13, 2000 filas, sin datos personales).
- Trampas conocidas: el CSV va separado por `;` con comillas y 12 columnas fijas (una cabecera distinta sale con código 7); la provincia «Alicante/Alacant» cubre toda la provincia (Alcoi, Elx, Villena...), así que el filtro de estaciones es el código `03014*`, no la provincia; la hora es solar (`hh:mm` tal cual) y no se convierte a la hora local: se dice en `meta.notice`; el dato es provisional hasta que lo valida el Centro de Control, y también se dice en `meta.notice`; las estaciones del Puerto están en la misma red (03014011-03014015) y entran por defecto; la unidad llega con varias grafías (`ug/m3`, `µg/m³`, `C`, `ºC`, `l/m2`...) y se sirve tal cual (P-04); el `valor` se sirve como el token publicado (texto), no como número; una fila con `valor` vacío o «Sin datos» no entra (S5); el `color` puede ser literalmente «Sin datos» cuando el parámetro no lleva banda.
- Estado: hecha (ENV-01 · T1-T4).

## beaches (alias: playas)
- Qué es (para la persona): Estado de las playas: bandera de baño, calidad del agua y tiempo que publica la plataforma de la concesionaria del servicio de agua.
- Subcomandos y flags: sin subcomandos; comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--grep`, `--refresh`, `--offline`). `--json` y `--jsonl` son excluyentes.
- Cómo reproducir: `ALICANTE_BASE_URL_PLAYAS=<servidor de capturas> bin/alicante beaches --json` (patrón `make e2e`: un httptest con `testdata/playas/` envuelto como lo sirve el cable; sin servidor no hay red en los tests).
- Herramienta MCP: `beaches` (readOnlyHint: true).
- Grupo del índice: CIUDAD · atajo 24.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/app/beaches.go → internal/source/playas/.
- Fuente: SRC-PLAYAS · `https://idrometeo.es/services/swMapa.svc/ObtenerCostasYPlayasGeoJSon?pLoginID=18&pIdioma=es-ES` (una petición GET anónima) · caché 1 h (TTL propuesto por ENV-02; §7.2 no lo fija, pendiente de ratificación del dueño).
- Fila legal: docs/legal.md#SRC-PLAYAS (firmada el 2026-12-11; lectura en origen anotada el 2026-12-12, SPIKE-07).
- Esquema: `schemas/beach.json` (completado por ENV-02 solo con lo que la plataforma publica).
- Capturas: `testdata/playas/playas.json` (GeoJSON interior ya un-quoteado, 10 features, sin `UsuarioPublica`) y `testdata/playas/headers-playas.txt`.
- Trampas conocidas: la respuesta es un string JSON doblemente codificado (se un-quotea antes de parsear); el primer feature es el polígono de costa (`Tipo` «Costa», `Nombre` «Costa Blanca (ALC)») y se descarta por `Tipo` con cinturón por nombre vacío; la bandera llega `null` fuera de temporada (2026-12-12) y los enteros 1/2/3 son verde/amarilla/roja según `infoplayas.js` (`ICON_BANYO`), cualquier otra forma sale con código 7; no hay bloque de ocupación ni aforo; `NivelPH` siempre `null` en la captura (el pH ausente se dice en `meta.notice`, no se rellena); el correo del operador (`UsuarioPublica`) no se lee ni se sirve (P-07); `Servicios`/`Equipamientos`/`CertificadosCalidad` van vacíos en la captura y su forma por elemento no está capturada: no se modela.
- Estado: hecha (ENV-02 · T2-T4).

## VIDA DIARIA

## pharmacies (alias: farmacias)
- Qué es (para la persona): dónde consultar las farmacias de guardia de Alicante.
- Subcomandos y flags: `pharmacies [--date D] [--zone Z] [--near CALLE]` (los flags se reciben y se usan para redactar la instrucción; el dato no lo sirve este programa).
- Cómo reproducir: `bin/alicante farmacias` y `bin/alicante farmacias --json`.
- Herramienta MCP: `pharmacies`, llega con MCP-01.
- Grupo del índice: VIDA DIARIA · atajo 25.
- Pantalla TUI: ninguna todavía (llega con TUI-01).
- Buscable con `search`: sí (índice de comandos) cuando llegue UX-03.
- Código: `internal/app/pharmacies.go` → `internal/cli/pharmacies.go`. **Sin paquete de fuente**: no se lee la fuente.
- Fuente: EXT-FARMA · `https://cofalicante.com/farmacias-de-guardia/` · sin peticiones.
- Fila legal: docs/legal.md#EXT-FARMA. **no-go para el API y go para el enlace**: el aviso legal del Colegio prohíbe extraer y reutilizar su base de datos, así que el comando entrega el buscador oficial y el teléfono.
- Esquema: `schemas/handoff.json` (el objeto de §6.4) · goldens `pharmacies.txt` y `pharmacies.json`.
- Capturas: el spike `docs/spikes/SPIKE-12-farmacias.md` conserva la forma del endpoint y los hechos medidos; las capturas del API se retiraron al conocer el aviso legal.
- Trampas conocidas: el Colegio publica el turno por un API REST propio y **sus condiciones no permiten reutilizarlo**, así que servirlo aquí queda fuera hasta que haya autorización escrita; el turno cambia a las 09:30 (00:09 en algunas localidades como Torrevieja, según su propio roster) y el teléfono del Colegio es el único dato de contacto que el API no da. `--near` necesita el callejero oficial, que aún no está integrado: se dice en la respuesta.
- Estado: hecho como handoff (Ola 2 · FARMA-01 · fallback de no-go de SPIKE-12). El servicio del turno queda pendiente de autorización del Colegio.

## recycling (alias: reciclaje)
- Qué es (para la persona): lo que la página del Ayuntamiento publica en texto del ecoparque (dos localizaciones, horario y las dos listas de residuos admitidos) y el handoff de la recogida de enseres; el calendario de ecopuntos no se sirve (la concesionaria lo publica como PDF imagen) y `meta.notice` lo dice con la causa y el enlace.
- Subcomandos y flags: sin subcomandos; comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--grep`, `--refresh`, `--offline`). `--json` y `--jsonl` son excluyentes; `--grep` filtra por texto en la localización, el horario o los residuos; `--offline` sin caché en proceso responde `source_unavailable` con **código 6** (no es un error de uso).
- Cómo reproducir: `ALICANTE_BASE_URL_ECO=<servidor de capturas> bin/alicante recycling --json` (patrón `make e2e`: un httptest con `testdata/eco/`; sin servidor no hay red en los tests).
- Herramienta MCP: ninguna (§9 no la lista; no se registra).
- Grupo del índice: VIDA DIARIA · atajo 26.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/app/recycling.go → internal/source/eco/.
- Fuente: SRC-ECO · `https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos` (una petición GET anónima) · caché 24 h (página estática de contenido municipal; su propio sello «Última actualización» llega en `meta.published_at`). El handoff de enseres cita SRC-ENSERES (canales documentados en ARRANQUE §2.1: teléfono de servicio y web de la concesionaria); su solicitud es escritura: solo handoff, sin POST.
- Fila legal: docs/legal.md#SRC-ECO (firmada el 2026-12-11; la celda «Paquete» de la fila la anota el coordinador).
- Esquema: `schemas/eco_point.json` (completado por DIA-01 solo con lo que la página publica en texto: ecoparque y handoff de enseres, `oneOf` por `kind`).
- Capturas: `testdata/eco/ecoparque-y-ecopuntos.html` (página del Ayuntamiento, leída en origen el 2026-12-13, teléfonos enmascarados).
- Trampas conocidas: la página escribe «Barítono Paco Latorre» donde la calle se llama «Barón Paco Latorre» (sic): se sirve tal cual la escribe la página (P-04, no se corrige la fuente); el horario y las dos localizaciones viven en una sola frase que se parte en tres piezas y cualquier otra redacción sale con código 7; las dos listas de residuos se publican una vez para el servicio y las llevan las dos localizaciones servidas; el calendario semanal de ecopuntos es un PDF imagen (`calendario-ecopunto.pdf` en `tuhacesalicante.com/quienes-somos/ecopunto/`, sin capa de texto, comprobado el 2026-12-13): no se parsea ni se inventa día ni horario, y `meta.notice` lleva la causa y el enlace.
- Estado: hecha (DIA-01 · T1-T4; el calendario de ecopuntos queda fuera por la forma del PDF, la causa en `meta.notice`).

## water (alias: agua)
- Qué es (para la persona): el canal oficial de los cortes de agua programados, como handoff: el mapa que la concesionaria enlaza y su teléfono de averías 24 h. No hay lista de cortes que mostrar: la página no la publica, y lo que la fuente no publica va en `meta.notice`.
- Subcomandos y flags: `water outages` (atajo `agua cortes`) más los comunes de §5.2 (`--refresh`, `--offline`, `--json`, `--jsonl`). `--street` existe y se rechaza con código 2: la fuente no publica cortes por calle y no hay lista oficial que filtrar (L4). Sin subcomando o con uno desconocido, código 2. `--json` y `--jsonl` son excluyentes.
- Cómo reproducir: `ALICANTE_BASE_URL_AGUA=<servidor de capturas> bin/alicante water outages --json` (patrón `make e2e`: un httptest con `testdata/agua/`; sin servidor no hay red en los tests).
- Herramienta MCP: `water_outages` (readOnlyHint: true).
- Grupo del índice: VIDA DIARIA · atajo 27.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/app/water.go → internal/source/agua/.
- Fuente: EXT-AGUA · `https://www.aguasdealicante.es/cortes-programados` (una petición GET anónima, el único host que toca el paquete) · caché 6 h (§7.2: «cortes de agua» 6 h).
- Fila legal: docs/legal.md#EXT-AGUA (firmada el 2026-12-11; lectura en origen del 2026-12-13 anotada en la fila, licencia pendiente de fijar).
- Esquema: `schemas/water_handoff.json` para el ítem que sirve el comando (`kind: handoff` con el canal, el teléfono y la intro publicados y el objeto `handoff` de §6.4; goldens `water.txt`, `water.json`, `water.jsonl`). `schemas/water_outage.json` sigue siendo **solo** la entidad normalizada de §4 que servirá el tipo `water` de WATCH-02: este comando no la sirve hoy porque la página no publica ningún corte, y el contrato de la entidad no se toca.
- Capturas: `testdata/agua/cortes-programados.html` (página completa de la concesionaria, leída en origen el 2026-12-13, teléfonos enmascarados) con su ficha en `testdata/agua/README.md`.
- Trampas conocidas: la página no publica ninguna lista de cortes por calle, fecha u hora (no hay tabla, ni lista, ni RSS, ni JSON): el detalle vive en el dashboard externo de ArcGIS (`amaem.maps.arcgis.com`), enlazado desde la página, y NO se consume (otro host, API sin documentar). `--street` se rechaza, nunca se simula un filtro. El artículo lleva un `<script>` del portal (jQuery) que no es contenido y no se sirve. El teléfono sale tal como lo publica el párrafo (en la captura va enmascarado). Solo lectura: ninguna petición escribe contra la concesionaria (AGENTS 5.1); las alertas del propio servicio se enlazan, no se replican.
- Estado: hecha (DIA-04 · T2-T6; T1 la captura llegó con la ola).

## zbe (alias: zbe)
- Qué es (para la persona): qué dice la ordenanza de la Zona de Bajas Emisiones para tu caso, citada — artículos de la ordenanza desde el índice local de normativa y preguntas frecuentes del portal — y el handoff del alta. No interpreta: cita; nunca dice "puedes entrar" o "no puedes".
- Subcomandos y flags: `zbe [--label 0|ECO|C|B|none] [--resident]` más los comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--grep`, `--refresh`, `--offline`). `--json` y `--jsonl` son excluyentes; `--label` (0 es CERO; none es «sin etiqueta»/«sin distintivo») y `--resident` son una selección literal sobre el texto publicado, nunca un veredicto; `--grep` filtra por texto en la referencia, el encabezamiento o el texto del pasaje.
- Cómo reproducir: `ALICANTE_BASE_URL_ZBE=<servidor de capturas> bin/alicante zbe --json` (patrón `make e2e`: un httptest con `testdata/zbe/`; sin servidor no hay red en los tests). La ordenanza llega del índice local que `regs sync` llena; con el índice vacío solo se sirve la FAQ y `meta.notice` lo dice con la causa.
- Herramienta MCP: `zbe` (readOnlyHint: true).
- Grupo del índice: VIDA DIARIA · atajo 28.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/app/zbe.go → internal/source/zbe/ (FAQ) + índice local de `regs` (ordenanza, SRC-NORMA).
- Fuente: SRC-ZBE · `https://www.alicante.es/es/contenidos/preguntas-frecuentes-zbe-alicante` (una petición GET anónima) · caché 24 h (página estática de contenido municipal; su sello propio llega en `meta.published_at` desde `og:updated_time`). La ordenanza vive en SRC-NORMA (Pleno de 30-12-2024, BOP nº 5 de 9-1-2025): el comando solo la lee del índice local, nunca la inventa.
- Fila legal: docs/legal.md#SRC-ZBE (firmada el 2026-12-11; lecturas en origen del 2026-12-13 anotadas en la fila).
- Esquema: `schemas/zbe.json` (`oneOf` por pasaje — FAQ o artículo — y handoff del alta; goldens `zbe.txt`, `zbe.json`, `zbe.jsonl`).
- Capturas: `testdata/zbe/preguntas-frecuentes-zbe-alicante.html` (página completa del Ayuntamiento, leída en origen el 2026-12-13, teléfonos y correo institucional enmascarados) con su ficha en `testdata/zbe/README.md`.
- Trampas conocidas: el comando nunca interpreta (S2/S3): la cita no es un permiso ni una prohibición y el render lleva la línea de que este programa no decide el acceso; la página escribe la pregunta 10 con un «1» fuera del `<strong>` («1<strong>0.»), el parser lo reconoce y una forma distinta sale con código 7; la URL de la plataforma de control de la ZBE no está publicada todavía («se dispondrá», dice la propia página): va en `meta.notice` y el handoff apunta a la página y al OAC (Plaza del Ayuntamiento, nº 5, 1º piso); la selección de `--label` casa letras B/C/ECO y «CERO» como palabras completas (el «eco» de «económico» no es la etiqueta ECO) y descarta los marcadores de enumeración de la ordenanza («2.b)», «2.c)»), que no son etiquetas; `--resident` es literal sobre el término publicado y por eso también sirve la pregunta de las empresas **no** residentes («residente» casa dentro de «no residentes»): la notice declara el filtro aplicado y el pasaje va con su referencia, así que se lee por lo que dice, no como respuesta a la consulta; las letras de la ordenanza y su BOP solo salen de los valores guardados por `regs sync`.
- Estado: hecha (Ola 6B · DIA-05 · T1-T6).

## towing (alias: grua)
- Qué es (para la persona): El depósito municipal de vehículos: dónde está, las tasas publicadas según el caso, la documentación a presentar y el horario del depósito. Las tasas se citan, no se calculan: el comando no suma importes ni elige «según el caso» por nadie.
- Subcomandos y flags: sin subcomandos y sin argumentos (§5.1 define `towing` sin flags). Comunes de §5.2 (`--refresh`, `--offline`, `--json`, `--jsonl`; `--json` y `--jsonl` son excluyentes). Un argumento posicional o `--grep`/`--limit`/`--since`/`--until` se rechazan con exit 2: la ficha es una sola y no hay lista que filtrar.
- Cómo reproducir: `ALICANTE_BASE_URL_GRUA=<servidor de capturas> bin/alicante towing --json` (patrón `make e2e`: un httptest con `testdata/grua/`; sin servidor no hay red en los tests).
- Herramienta MCP: `towing` (readOnlyHint: true).
- Grupo del índice: VIDA DIARIA · atajo 29.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/cli/towing.go → internal/app/towing.go → internal/source/grua/ (ficha de trámite) + índice local de equipamientos (internal/app/places.go, tabla `facilities`) para el horario del depósito.
- Fuente: SRC-GRUA · `https://www.alicante.es/es/tramites/retirada-del-deposito-municipal-vehiculo-que-ha-sido-retirado-encontrarse-mal-estacionado` (una petición GET anónima) · caché 24 h (fichas de trámite; §7.2). El horario del depósito vive en otra ficha (SRC-EQUIP, `deposito-municipal-vehiculos-babel`): llega del índice local de `places sync`, con su fuente y su fecha; con el índice sin la ficha no se inventa ningún horario y `meta.notice` lo dice.
- Fila legal: docs/legal.md#SRC-GRUA (firmada el 2026-12-11; lecturas en origen del 2026-12-13 anotadas en la fila; la licencia queda pendiente).
- Esquema: `schemas/towing.json` (el ítem único de trámite con el bloque `depot` del índice; goldens `towing.txt`, `towing.json`, `towing.jsonl`).
- Capturas: `testdata/grua/retirada-deposito-mal-estacionado.html` (ficha de trámite completa, leída en origen el 2026-12-13, teléfonos enmascarados), `testdata/grua/deposito-municipal-vehiculos-babel.html` (ficha de equipamiento del depósito, misma fecha) y `testdata/perdidos/objetos-perdidos.html` (la tercera de la ola), con su ficha en `testdata/grua/README.md`.
- Trampas conocidas: son TRES tipos de contenido distintos en la misma ola — la ficha de grúa es `node-type-tramites` (campos `field-tramite-*`), la del depósito `node-type-equipamientos` (SRC-EQUIP, ya parseada) y la de objetos perdidos `node-type-contenidos` —, así que `towing` y `lost-found` llevan parser propio y no comparten forma (DIA-06 L2); el horario del depósito no está en la ficha de trámite («Nunca cierra.» está en el equipamiento): se sirve con su fuente y su fecha del índice local, nunca duplicado a mano (L4); las tasas son las de la propia ficha, citadas verbatim con su remisión a la ordenanza fiscal: no se calculan ni se resumen (L3); no hay consulta por matrícula en línea: el inventario del proyecto registra que el Ayuntamiento anunció una plataforma para esa consulta, pero las fichas capturadas el 2026-12-13 no publican ese anuncio (JD-A-005); va en `meta.notice` y la vigilancia `service-online` (asunto «matrícula», una consulta por vigilancia) avisa cuando aparezca; los teléfonos de la ficha van enmascarados en la captura (`[[TELEFONO_OCULTO]]`).
- Estado: hecha (Ola 6B · DIA-06 · T1-T8).

## places (alias: equipamientos)
- Qué es (para la persona): Bibliotecas, centros sociales, mercados, oficinas, polideportivos y museos: dirección, teléfono, horario y, si lo pides, si está abierto ahora. El inventario lo construye `places sync` en un índice local; el portal no publica ningún listado de equipamientos.
- Subcomandos y flags: `places [--kind TIPO] [--open-now]` más los comunes de §5.2 (`--grep`, `--limit`, `--json`, `--jsonl`); `places show ID [--open-now]`; `places sync [--refresh]` (y `--offline`, que falla con el sobre de source_unavailable, exit 6). `--json` y `--jsonl` son excluyentes; `--limit` negativo es error de uso. `places` y `places show` **nunca tocan la red**: leen el índice local; el listado y la ficha rechazan `--refresh`/`--offline` (y `show` rechaza los filtros del listado) porque no pueden cambiar nada, en lugar de hacerse los silenciosos. `--kind` compara con el tipo publicado de la ficha («Bibliotecas»), sin acentos ni mayúsculas; `--grep` busca en el índice FTS de las fichas (nombre, tipo, dirección, horario, descripción y barrio), plegado. `--open-now` es aritmética honesta sobre el horario publicado: solo cuando el texto encaja con una forma reconocible (temporadas «Invierno»/«Verano (desde 15 de junio … hasta 15 de septiembre)», bloques por sala «Sala adultos:», rangos de días con horas «De lunes a viernes, de 9:30 h a 20:00 h», cierres «Sábados, domingos y festivos, cerrado»); si no encaja, `open_now` sale `null` y `meta.notice` lo dice — nunca se adivina, y los festivos no se detectan (la notice lo declara). Con el índice vacío la respuesta es exit 0 con la notice que manda a `places sync`.
- Cómo reproducir: `ALICANTE_BASE_URL_EQUIP=<servidor de capturas> bin/alicante places sync` (una vez; respeta el Crawl-delay: 10) y después `bin/alicante places --open-now --json` (patrón `make e2e`: un httptest con `testdata/equip/`; sin servidor no hay red en los tests).
- Herramienta MCP: `places` y `place_show` (readOnlyHint: true). `places sync` escribe el índice local y no se expone como herramienta.
- Grupo del índice: VIDA DIARIA · atajo 30.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía (el buscador universal solo indexa comandos y normativa).
- Código: internal/cli/places.go → internal/app/places.go, internal/app/places_sync.go → internal/source/equip/ + índice local (tabla `facilities` de internal/store, migración 4).
- Fuente: SRC-EQUIP · `www.alicante.es/es/equipamientos/<slug>` (ficha de equipamiento, Drupal 10, `node-type-equipamientos`) · caché 24 h (fichas; §7.2). No hay listado: `/es/equipamientos` responde 404, `/es/directorio` es un listado de departamentos, JSON:API está deshabilitado y la búsqueda facetada devuelve 2 de 11 bibliotecas (SPIKE-13); el inventario se descubre desde los enlaces hermanos del bloque de contenido relacionado de cada ficha, con `Crawl-delay: 10` del `robots.txt` entre peticiones, e incremental por sha256 (patrón `regs sync`).
- Fila legal: docs/legal.md#SRC-EQUIP (firmada el 2026-12-11; lecturas en origen del 2026-12-13 anotadas en la fila).
- Esquema: `schemas/place.json` (ficha y fila del listado; goldens `places.txt`, `places.json`, `places.jsonl`, `places-empty.txt`, `places-show.txt`, `places-show.json`, `places-show.jsonl`, `places-sync.txt`, `places-sync.json`).
- Capturas: `testdata/equip/biblioteca-central-florida-babel.html` (ficha completa leída en origen el 2026-12-13, correo y teléfonos enmascarados) con su ficha en `testdata/equip/README.md`.
- Trampas conocidas: el horario no está en formato de máquina — es texto libre por temporada y por sala; lo que la ficha no publica (correo, teléfono, piso, CP, barrio, sello) sale `null`, nunca inventado (P-04); `published_at` viene de `og:updated_time` y `changed_at` del «Última actualización» de la barra lateral (dd/mm/aaaa); la ficha enlaza sus fichas hermanas en el bloque de contenido relacionado y el sincronizador las sigue a todas: una hermana que el portal ya no sirve cuenta como fallida y no detiene el recorrido; una ficha que deja de tener la forma capturada para el parser con código 7; los enlaces hermanos se recogen de toda la página, no solo del bloque, así que un enlace ajeno al bloque podría entrar en el recorrido; la sincronización salta lo ya guardado con el mismo sha256 del cuerpo, y la segunda pasada es casi instantánea.
- Estado: hecha (Ola 6B · DIA-02 · T2-T7).

## street (alias: calle)
- Qué es (para la persona): Callejero oficial de la Guía Urbana: busca el texto sobre el catálogo oficial de vías de guiaurbana.alicante.es y sirve los candidatos con su nombre oficial (en mayúsculas, tal como lo escribe el callejero) y su código oficial, más la geometría del primer candidato: su caja en UTM huso 30N (EPSG:25830), tal como la publica la fuente y sin convertir.
- Subcomandos y flags: `street TEXTO [--limit N] [--refresh] [--offline]` más los comunes (`--json`, `--jsonl`; `--json` y `--jsonl` son excluyentes). Varios palabras se unen con espacios. Sin texto, error de uso (exit 2); `--limit` negativo, error de uso (exit 2). `--grep`, `--since` y `--until` se rechazan (exit 2) porque no pueden cambiar nada: la búsqueda es el texto indicado y el servicio ya responde con su orden. Una consulta sin resultados sale 0 y lo dice (el servicio responde 200 con la lista vacía).
- Cómo reproducir: `ALICANTE_BASE_URL_GUIA=<servidor de capturas> bin/alicante street mayor --json` (patrón `make e2e`: un httptest en 127.0.0.1 con `testdata/guia/`; sin servidor no hay red en los tests).
- Herramienta MCP: `street` (readOnlyHint: true).
- Grupo del índice: VIDA DIARIA · atajo 31.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía (la ola no añade el callejero al buscador universal).
- Código: internal/cli/street.go → internal/app/street.go → internal/source/guia/ + índice local de equipamientos (internal/app/places.go, tabla `facilities` de internal/store).
- Fuente: SRC-GUIA · `guiaurbana.alicante.es/callejero/servicios/direccion/` (el mismo host del visor; el servicio se descubrió en el bundle de la SPA, `/main-77JJRPKB.js`, decisión del dueño S8: la vía SRC-OPEN del callejero CSV queda fuera de esta ola) · caché 7 días para las dos lecturas (§7.2 no nombra ventana para el callejero; elegida la de los datos estáticos, decisión en `odd/tasks/DIA-03-street.md` L6).
- Fila legal: docs/legal.md#SRC-GUIA (firmada el 2026-12-11; lecturas en origen del 2026-12-13 anotadas en la fila; la licencia queda pendiente).
- Esquema: `schemas/street.json` (candidato, resumen de geometría y equipamiento cercano; goldens `street.txt`, `street.json`, `street.jsonl`, `street-empty.txt`, `street-empty.json`).
- Capturas: `testdata/guia/direccion-mayor.json`, `testdata/guia/direccion-sin-resultados.json`, `testdata/guia/direccion-C3985-geojson.json` (leídas en origen el 2026-12-13) con su ficha en `testdata/guia/README.md`.
- Trampas conocidas: el visor es una SPA Angular y su HTML no lleva ni una calle; el servicio vive en el bundle (`/main-77JJRPKB.js`) y es el mismo host (ruta relativa `/callejero/servicios/direccion/`), así que no hay fuente nueva que declarar; el servicio no publica barrio ni distrito (el GeoJSON no trae `properties`) ni una relación de equipamientos cercanos: va a `meta.notice`, y los cercanos salen solo del índice local de `places` (DIA-02) por distancia en UTM, radio de 500 m sobre el trazo, y solo si el índice tiene filas; las coordenadas son UTM (EPSG:25830), no WGS84: nunca se convierten (DIA-03 L4); el nombre oficial llega en mayúsculas; una consulta sin resultados responde 200 con la lista vacía y es un éxito (exit 0), no un error.
- Estado: hecha (Ola 6B · DIA-03 · T3-T6).

## lost-found (alias: objetos-perdidos)
- Qué es (para la persona): La oficina de objetos perdidos de la Policía Local: su procedimiento, su horario y su dirección, tal como los publica la página.
- Subcomandos y flags: sin subcomandos y sin argumentos (§5.1 define `lost-found` sin flags). Comunes de §5.2 (`--refresh`, `--offline`, `--json`, `--jsonl`; `--json` y `--jsonl` son excluyentes). Un argumento posicional o `--grep`/`--limit`/`--since`/`--until` se rechazan con exit 2: el procedimiento es uno solo y no hay lista que filtrar.
- Cómo reproducir: `ALICANTE_BASE_URL_PERDIDOS=<servidor de capturas> bin/alicante lost-found --json` (patrón `make e2e`: un httptest con `testdata/perdidos/`; sin servidor no hay red en los tests).
- Herramienta MCP: `lost_found` (readOnlyHint: true).
- Grupo del índice: VIDA DIARIA · atajo 31.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/cli/lostfound.go → internal/app/lostfound.go → internal/source/perdidos/.
- Fuente: SRC-PERDIDOS · `https://www.alicante.es/es/contenidos/objetos-perdidos` (una petición GET anónima) · caché 24 h (página estática de contenido municipal, como las otras páginas de contenido del portal; su sello propio llega en `meta.published_at` desde `og:updated_time`).
- Fila legal: docs/legal.md#SRC-PERDIDOS (firmada el 2026-12-11; lecturas en origen del 2026-12-13 anotadas en la fila; la licencia queda pendiente).
- Esquema: `schemas/lost_found.json` (el ítem único de procedimiento; goldens `lost-found.txt`, `lost-found.json`, `lost-found.jsonl`).
- Capturas: `testdata/perdidos/objetos-perdidos.html` (página completa, leída en origen el 2026-12-13) con su ficha en `testdata/grua/README.md`.
- Trampas conocidas: la página es `node-type-contenidos`, no una ficha de trámite: otro parser propio (DIA-06 L2); el anuncio del portal en línea se sirve como lo que es, un hecho sobre la página («la página anuncia que…», campo `online_query_announced`), nunca como un servicio disponible (L5): hoy no hay ninguna consulta en línea de objetos perdidos y `meta.notice` lo dice; la oficina no publica teléfono propio ni tasas: van a `meta.notice`, nunca inventados; la devolución por correo, por la Policía Local del municipio de los documentos o por el consulado es lo que la propia página escribe, párrafo a párrafo; una página que pierde el procedimiento, el «Horario» o la oficina sale con código 7 (la forma capturada es la única que el parser sirve), pero si lo que pierde es el anuncio del portal no es código 7: el hecho se sirve sin fijar (`online_query_announced: null`, con la notice de que la página ya no lo publica) y la vigilancia `service-online` (asunto «portal», una consulta por vigilancia) vigila el anuncio y avisa cuando se haga real (JD-A-003).
- Estado: hecha (Ola 6B · DIA-06 · T1-T8).

## report-issue (alias: aviso)
- Qué es (para la persona): Los canales oficiales para avisar de una incidencia o pedir información, tal como los publica la ficha de trámite. Presentar el aviso es una escritura que la persona hace en el canal que elija: este programa no envía nada — ni el formulario, ni una llamada, ni ninguna comunicación con las concesionarias — y ningún canal se elige por nadie.
- Subcomandos y flags: sin subcomandos y sin argumentos (§5.1 define `report-issue` sin flags). Comunes de §5.2 (`--refresh`, `--offline`, `--json`, `--jsonl`; `--json` y `--jsonl` son excluyentes). Un argumento posicional o `--grep`/`--limit`/`--since`/`--until` se rechazan con exit 2: la respuesta es un handoff único y no hay lista que filtrar.
- Cómo reproducir: `ALICANTE_BASE_URL_INCIDENCIAS=<servidor de capturas> bin/alicante report-issue --json` (patrón `make e2e`: un httptest con `testdata/avisos/`; sin servidor no hay red en los tests).
- Herramienta MCP: `report_issue` (readOnlyHint: true).
- Grupo del índice: VIDA DIARIA · atajo 31 (comparte fila con `calle` y `objetos-perdidos`).
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/cli/reportissue.go → internal/app/reportissue.go → internal/source/incidencias/.
- Fuente: SRC-INC · `https://www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion` (una petición GET anónima; el inventario nombra `/es/node/8136`, que hoy responde 301 a esta ficha) · caché 24 h (fichas de trámite; §7.2).
- Fila legal: docs/legal.md#SRC-INC (firmada el 2026-12-11; lectura en origen del 2026-12-14 anotada en la fila; el aviso legal del portal queda pendiente de fijar).
- Esquema: `schemas/issue_channel.json` (cada canal con su texto, sus enlaces y sus teléfonos publicados, más el item de handoff del formulario; `oneOf` por `kind`; goldens `report-issue.txt`, `report-issue.json`, `report-issue.jsonl`).
- Capturas: `testdata/avisos/avisos-incidencias-y-solicitud-informacion.html` (ficha de trámite completa, leída en origen el 2026-12-14 vía `/es/node/8136` 301, teléfonos enmascarados) con su ficha en `testdata/avisos/README.md`.
- Trampas conocidas: los canales viven en la PROSA de `field-name-field-tramite-descripcion`, no en campos — la lista «¿Dónde pueden presentarse?» (formulario, redes del SAIC, teléfono 010, OAC con cita previa y Sede Electrónica) y, en un párrafo aparte, los canales de las concesionarias (Aguas de Alicante para alcantarillado e imbornales, limpieza «Tú haces Alicante» con WhatsApp y teléfono, y plagas de la Mancomunidad de l'Alacantí) —, así que el parser los cita tal cual: en el orden de la página, agrupados solo como la página los agrupa, sin reordenar «por tipo de incidencia» ni elegir cuál te toca (no hay catálogo de incidencias en la fuente); el elemento del OAC lleva dos enlaces publicados (las OAC y la Instancia General) y los dos se sirven; el canal de limpieza lleva dos teléfonos (WhatsApp y teléfono) y los dos se sirven; `/es/node/8136` (la URL del inventario) responde 301 a la ficha: el comando sirve la del destino y la notice lo dice; los teléfonos se sirven tal como la página los escribe y la captura los enmascara (`[[TELEFONO_OCULTO]]`): los tests fijan la forma, nunca los dígitos; un POST no existe en ningún camino: presentar es una escritura en un formulario ajeno (P-03) y el cliente solo lee (un GET al único host de la ficha).
- Estado: hecha (Ola 6 · ENV-03 · T2-T6; T1 la captura llegó con la tarea).

## HERRAMIENTAS

## search (alias: buscar)
- Qué es (para la persona): Buscador universal: comandos, normativa, trámites y más.
- Subcomandos y flags: `search TEXT [--in commands,regs,procedures,jobs,notices,council] [--limit N]`.
- Cómo reproducir: `bin/alicante search cita --json` (comandos, sin índice previo), `bin/alicante search "terrazas ruido" --json` (artículos; el índice lo llena `regs sync`) y `bin/alicante search cita --in council --json` (el aviso de que los plenos no tienen índice). Los tests lo hacen en `internal/cli/search_test.go` (texto, `--json`, `--jsonl`, goldens `internal/cli/testdata/golden/search.txt`, `search.json` y `search.jsonl`) y en `internal/app/search_test.go` (el caso de uso contra un índice real en temp).
- Herramienta MCP: `search` (readOnlyHint: true) — llega con MCP-01.
- Grupo del índice: HERRAMIENTAS · sin atajo de número.
- Pantalla TUI: ninguna todavía (el `/` de la TUI llega con TUI-01).
- Buscable con `search`: no (es el propio buscador).
- Código: `internal/app/search.go` (caso de uso; el pliegue vive en `internal/filter`) ← `internal/cli/search.go` (cuerpo, render y la proyección del índice de comandos de `internal/cli/index.go` a la app con `app.WithCommandIndex`).
- Fuente: ninguna (índices locales: sin red; si el bloque de normativa no da resultados, el aviso propone `alicante regs sync`; si el índice no está sincronizado no se inventa nada, P-04).
- Fila legal: pendiente (no consulta ninguna web; docs/legal.md todavía no tiene filas firmadas).
- Esquema: pendiente (los tipos del resultado son la vista propia de `internal/app`, sin cambio de modelo ni de esquema; el JSON no lleva esquema dedicado todavía).
- Capturas: ninguna (índices locales, sin red).
- Trampas conocidas: **el alcance de esta rebanada son los dos índices que existen** (L2 de odd/tasks/UX-03-search.md): los comandos (el índice agrupado de §5.4, una entrada por clave de fila, con grupo, atajo y fila) y los artículos de normativa (el FTS5 que llena `regs sync`, reutilizando `SearchArticlesIn`). El pliegue de mayúsculas, tildes y valenciano vive en `internal/filter` (`inhabil` encuentra `inhabiles` y `inhàbils`); la coincidencia es por token, subcadena del texto plegado de alias + nombre + descripción. `--in` es vocabulario cerrado: un valor fuera es error de uso; `procedures`, `jobs`, `notices` y `council` se aceptan y el aviso nombra lo que falta («Sin índice todavía: …»), nunca se finge que se buscaron. El bloque de comandos va siempre primero y el de artículos después, en una sola lista; `--limit` corta la lista en el orden. La consulta solo de artículos devuelve el fragmento y el comando que abre el artículo (`alicante normativa show <id> --article <n>`). `--grep`, `--since` y `--until` son error de uso (el texto a buscar es el argumento); `--json --jsonl` también; un texto vacío también. Con `--in commands` la respuesta no lleva el aviso de `regs sync` ni la fuente de normativa en `meta`.
- Estado: hecho (UX-03 · comandos y artículos en texto, `--json` y `--jsonl`; trámites, oposiciones, edictos y plenos entran cuando cada uno tenga su índice; la TUI llega con TUI-01 y la herramienta MCP con MCP-01).

## watch (alias: vigilar)
- Qué es (para la persona): Vigilancias que avisan cuando algo cambia.
- Subcomandos y flags: `watch add --type TIPO --subject ASUNTO --every PERIODO --sink CANAL [--sink CANAL...] [--id ID]`, `watch list`, `watch run [ID]`, `watch rm ID`. `--every` es una duración (`30m`, `6h`, `24h`); `--sink` es repetible (`file`, `stdout`, `desktop`, `smtp`, `telegram`, `ntfy`, `webhook`).
- Cómo reproducir: `bin/alicante watch list` (sin red), `bin/alicante watch add --type notice --subject ordenanza --every 30m --sink stdout` y `bin/alicante watch run` contra `ALICANTE_BASE_URL_EDICTOS` (doble `httptest` en los tests); con `--json`/`--jsonl` los sobre de §6.1. Los tests lo hacen en `internal/cli/watch_test.go` (texto, sobre, goldens `internal/cli/testdata/golden/watch-*.txt|json|jsonl`) y en `internal/app/watch_test.go` (caso de uso, reloj fijo y estado en memoria).
- Herramienta MCP: ninguna.
- Grupo del índice: HERRAMIENTAS · sin atajo de número.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/watch/` (motor, tipos, intervalos, sinks y cargas HTTP) ← `internal/app/watch.go` (caso de uso: probes por tipo, credenciales del entorno, config 0600 y `store.watch_state`) ← `internal/cli/watch.go` (cuerpo, render y goldens).
- Fuente: ninguna propia (vigila las fuentes ya servidas por tipo, §5.3; los tipos con fuente pendiente —`ecopoint`, `water`, `sports-*`, `track`, `sports-school`— se registran con su intervalo y su asunto, y `watch run` rechaza consultarlos nombrando su tarea, no se inventa nada; los tres tipos de vivienda están cableados desde VIV-05: `housing-promo` lee las noticias de las promociones de la lista curada a través del cliente de `internal/source/promociones/` — una entrada por promoción cuya noticia el portal sigue publicando, con el estado que la lista sirve, el día que la evidencia publica y el par P-07; una noticia que el portal ya no sirve no produce entrada, dato que el motor guarda como referencia 0 → 1 —, `housing-call` lee el cruce de `housing calls` — pmva + BDNS + DOGV, acotado por el título publicado plegado — y `housing-renewal` es aritmética local sin red sobre la fecha de alta del asunto, con el mismo aniversario real de VIV-02).
- Fila legal: pendiente (no consulta ninguna web nueva; los sinks apuntan a donde la persona configure).
- Esquema: `schemas/watch.json` (la vigilancia guardada) y `schemas/watch_event.json` (el aviso que entrega un sink).
- Capturas: ninguna todavía (los dobles de test viven en el código: `httptest` para webhook/telegram/ntfy, binario falso en el PATH para desktop, servidor SMTP mínimo en 127.0.0.1).
- Trampas conocidas: un aviso nunca incluye datos personales, ni el texto completo de un edicto con nombres de terceros, ni documento o teléfono — solo título recortado (≤120 caracteres, una línea) y enlace oficial (P-07). Las calles de `water`/`ecopoint` viven solo en la config local 0600 (S4). Un sink sin su credencial FALLA CERRADO (código 2) con el nombre de la variable; nunca envía por otro canal ni silencia:
  - `file`: `ALICANTE_WATCH_FILE`
  - `webhook`: `ALICANTE_WATCH_WEBHOOK_URL`
  - `smtp`: `ALICANTE_WATCH_SMTP_HOST`, `ALICANTE_WATCH_SMTP_PORT`, `ALICANTE_WATCH_SMTP_FROM`, `ALICANTE_WATCH_SMTP_TO`, `ALICANTE_WATCH_SMTP_USER`, `ALICANTE_WATCH_SMTP_PASS`
  - `telegram`: `ALICANTE_WATCH_TELEGRAM_TOKEN`, `ALICANTE_WATCH_TELEGRAM_CHAT`
  - `ntfy`: `ALICANTE_WATCH_NTFY_TOPIC`, `ALICANTE_WATCH_NTFY_SERVER` (opcional), `ALICANTE_WATCH_NTFY_TOKEN` (opcional)
  - `desktop`: ninguna (usa el notificador del SO: `notify-send`, `osascript` o `powershell`; si falta, error claro)
  - `stdout`: ninguna
- Estado: hecho (Ola 7 · WATCH-01, WATCH-02 · motor, tipos de §5.3 con intervalos mínimos, P-07 en el contenido y todos los sinks con dobles locales; la TUI del índice llega con TUI-01 y la herramienta MCP con MCP-01).


## doctor
- Qué es (para la persona): Diagnóstico de la instalación: versión, configuración, perfiles, base local, caché y esquemas.
- Subcomandos y flags: `doctor` (§5.1), sin subcomandos propios; acepta las comunes `--json` y `--jsonl` (excluyentes).
- Cómo reproducir: `bin/alicante doctor` (texto, un bloque por estado: problemas, lo que falta, lo no comprobado y lo correcto) y `bin/alicante doctor --json` (sobre de §6.1 con `schemas/doctor.json`); goldens en `internal/cli/testdata/golden/doctor.{txt,json}`.
- Herramienta MCP: `doctor` (readOnlyHint: true).
- Grupo del índice: HERRAMIENTAS · sin atajo de número.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice comandos: nombre, alias y descripción).
- Código: `internal/app/doctor.go` (caso de uso) → `internal/cli/doctor.go` (cuerpo de la fila, OPS-03).
- Fuente: ninguna: lee la instalación local y no hace red.
- Fila legal: no aplica (no lee ninguna fuente).
- Esquema: `schemas/doctor.json`.
- Capturas: ninguna.
- Trampas conocidas: **no comprueba las fuentes ni Cl@ve** y lo dice como «sin comprobar» a propósito: no se hace red solo para responder si algo contesta. Un fichero que no existe es `missing`, no un error (los valores por defecto rigen). El diagnóstico del dueño de la instalación no sale de la máquina: son rutas locales.
- Estado: hecho (OPS-03); `doctor --clean` sigue pendiente con tramitar.
## mcp
- Qué es (para la persona): Servidor MCP para agentes.
- Subcomandos y flags: `mcp [--http] [--http-addr host:puerto] [--token <secreto>] [--allow-tramitar]` (MCP-03: `--http` sirve el mismo servidor por HTTP en `127.0.0.1:7861/mcp` por defecto; `--http-addr` cambia la dirección, y fuera de loopback `--token` es obligatorio: sin él, error de uso y el socket no se abre; `--token` acepta también el entorno `ALICANTE_MCP_TOKEN`; `--http-addr` y `--token` sin `--http` son error de uso, porque stdio es el transporte por defecto; `--allow-tramitar` se rechaza con un error de uso que nombra MCP-04 hasta entonces, también con `--http`).
- Cómo reproducir: `bin/alicante mcp` con un cliente MCP por stdio (inicialice, tools/list, tools/call contra capturas en loopback con `ALICANTE_BASE_URL_EDICTOS` y `ALICANTE_BASE_URL_OPOSICIONES`; resources/list, resources/templates/list, resources/read de una norma indexada, prompts/list y prompts/get); por HTTP, `bin/alicante mcp --http [--token <secreto>]` y el cliente del SDK contra `http://127.0.0.1:7861/mcp` (initialize y tools/list sobre HTTP; sin token o con token equivocado la respuesta es 401); cuando llegue su tarea, `make mcp-smoke`.
- Herramienta MCP: es el servidor entero (§9). Registradas hoy (28, todas readOnlyHint: true): `appointments_services`, `appointments_slots`, `appointments_next`, `appointment_show`, `procedures_search`, `procedure_show`, `access_link`, `notices_list`, `regs_list`, `regs_search`, `reg_show`, `regs_drafts`, `urban_regs_search`, `jobs_list`, `job_show`, `bulletin_list` (boe|dogv), `council_next`, `council_show`, `contracts_list`, `budget_show`, `taxes_calendar`, `holidays`, `deadline_compute`, `news`, `events`, `beaches`, `doctor`, `search`. Esperan a su tarea: `grants_list` (SUBV-01), `transit_arrivals` y `air` (Ola 6). Nunca en MCP: `appointments_book`, `appointments_cancel` (D-05). Con MCP-04: `tramitar_plan`, `tramitar_status`, `tramitar_shot` (lectura) y `tramitar_start`, `tramitar_fill`, `tramitar_click` (destructiveHint) solo con `--allow-tramitar` (D-16).
- Resources: plantillas `alicante://regs/{id}` y `alicante://regs/{id}/articles/{n}` (§9), mimeType `text/plain; charset=utf-8`, que leen el índice local de normativa por el mismo caso de uso que `regs show` y sirven el texto indexado byte por byte, sin reescribir (una norma es el texto de cada artículo con una línea en blanco entre artículos). Si el índice no tiene la norma o el número está fuera de rango, responden el error de resource no encontrado de SEP-2164 (código -32602) con la URI pedida, nunca contenido vacío ni el artículo más cercano. El índice lo rellena `regs sync`, que se ejecuta desde la CLI.
- Prompts: `normativa_pregunta` (tema), `oposicion_estado` (convocatoria AÑO/NCONV) y `cita_preparar` (gestión). Plantillas que arman el mensaje del agente y no ejecutan nada: la de cita dice que la reserva la hace la persona con el CLI y `--confirm` (D-05); la de oposición, que el historial es lo que este programa ha observado; la de normativa apunta a `regs_search` y a los dos resources.
- Grupo del índice: HERRAMIENTAS · sin atajo de número.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: `internal/mcp/` (registro con salvaguardas, servidor sobre el SDK oficial, adaptadores por fila; `http.go` con las decisiones del transporte HTTP: dirección, token y comparación en tiempo constante) + `internal/httpx/serve.go` (el resguardo de 401, el `http.Server` con límites y el anuncio, porque solo `httpx` puede importar `net/http`) + `internal/cli/mcp.go` (cuerpo de la fila) → el gancho `cli.RunMCP` lo instala `cmd/alicante/main.go`, porque cli y mcp no se importan (AGENTS.md §5.1; `internal/mcp` es la única excepción a la regla de `internal/httpx`, fijada en `internal/archtest`).
- Fuente: ninguna (expone las herramientas de §9, cada una habla con internal/app).
- Fila legal: pendiente (docs/legal.md todavía no tiene filas firmadas).
- Esquema: el sobre de §6.1/§6.3 de cada comando (la respuesta de cada herramienta es el JSON del contrato de su comando de CLI).
- Capturas: las de cada fuente (`testdata/edictos/`, `testdata/oposiciones/`, …): las herramientas se prueban contra ellas en loopback.
- Trampas conocidas: stdout es el canal del protocolo en stdio: ni el índice, ni el banner, ni una línea de diagnóstico (el SDK manda sus logs a stderr; en HTTP stdout queda libre y el anuncio del puerto va a stderr); sin `--allow-tramitar`, ninguna herramienta es mutante y `book`/`cancel` de cita no se registran nunca; `regs sync` (que escribe el índice) no es herramienta de lectura, el agente lo ejecuta desde la CLI; los resources sirven el texto del índice local, nunca la red, y una norma sin artículos indexados responde error en vez de contenido vacío; en HTTP, el destino por defecto es `127.0.0.1:7861`, escuchar fuera de loopback exige `--token` (el token se compara en tiempo constante con `crypto/subtle` sobre resúmenes SHA-256, nunca se imprime ni se registra, y una petición sin token o equivocada responde 401 con el mismo cuerpo fijo, que no revela si el token existía); la sesión HTTP es sin estado y responde JSON, así que un cliente no debe abrir el flujo SSE independiente (el cliente del SDK lo desactiva con `DisableStandaloneSSE`); la defensa anti rebinding DNS del SDK está siempre activa y no se desactiva.
- Estado: hecho el servidor stdio, su registro de lectura, los resources de normativa y los prompts, y el transporte HTTP con su token (Ola 8 · MCP-01/MCP-02/MCP-03); tramitar (MCP-04) pendiente, que con `--http` exigirá además `--token` en loopback (§9).

## skills
- Qué es (para la persona): Skills para agentes: la SKILL.md del producto.
- Subcomandos y flags: `skills`, sin subcomandos ni flags propios (§5.1). `--json` y `--jsonl` son error de uso (código 2): la skill es un documento Markdown, no el `data` de §6.1, y no hay fuente que nombrar en `meta`.
- Cómo reproducir: `bin/alicante skills` imprime `internal/agentdocs/SKILL.md` byte por byte (golden `internal/cli/testdata/golden/skills.txt`, idéntico al fichero); `bin/alicante skills > SKILL.md` lo deja listo para el directorio de skills de un agente; `bin/alicante skills --json; echo $?` sale 2.
- Herramienta MCP: ninguna (no es una fuente de datos; §9 no la lista).
- Grupo del índice: HERRAMIENTAS · sin atajo de número.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice comandos: nombre, alias y descripción).
- Código: `internal/agentdocs/` (embed de `SKILL.md` y su frontmatter) → `internal/app/skills.go` (caso de uso) → `internal/cli/skills.go` (cuerpo de la fila, AGENT-01).
- Fuente: ninguna (documento embebido en el binario, sin red ni caché).
- Fila legal: no aplica (no lee ninguna fuente).
- Esquema: no aplica (documento Markdown, no `data` de §6.1).
- Capturas: ninguna.
- Trampas conocidas: el documento solo promete lo que el binario hace, así que los comandos que siguen siendo stubs (`tramitar`, `vivienda`, `deportes`, `reciclaje`, `vigilar`, `doctor`) no aparecen y la skill dice qué hacer cuando un comando contesta que no está implementado; la rúbrica es la de AGENTS.md §7 y las evals viven en `evals/alicante/` con su fecha.
- Estado: hecho (Ola 8 · AGENT-01).

## schema
- Qué es (para la persona): Esquemas JSON de la salida: el contrato del producto, servido desde el binario.
- Subcomandos y flags: `schema NAME` (§5.1). Sin nombre es error de uso (código 2) que lista los disponibles. `--json` y `--jsonl` se aceptan y no cambian nada: el documento ya es JSON (§6.2).
- Cómo reproducir: `bin/alicante schema beach` imprime `schemas/beach.json` **byte por byte** (un test lo compara con el fichero); `bin/alicante schema envelope`; `bin/alicante schema no-existe; echo $?` sale 2 listando los nombres.
- Herramienta MCP: ninguna (no es una fuente de datos; §9 no la lista).
- Grupo del índice: HERRAMIENTAS · sin atajo de número.
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: sí (índice comandos: nombre, alias y descripción).
- Código: `schemas/embed.go` (el paquete `schemas` embebe los `*.json` del propio directorio del contrato) → `internal/app/schema.go` (caso de uso) → `internal/cli/schema.go` (cuerpo de la fila, OPS-02).
- Fuente: ninguna (los esquemas viajan dentro del binario).
- Fila legal: no aplica (no lee ninguna fuente).
- Esquema: la respuesta **es** el esquema, sin sobre (§6.2, la excepción documentada).
- Capturas: ninguna.
- Trampas conocidas: el comando no envuelve la respuesta en §6.1 a propósito; el nombre es el del fichero sin `.json`; un esquema nuevo está disponible en cuanto se versiona en `schemas/` (lo embebe el build, sin paso de generación).
- Estado: hecho (OPS-02).

## help (alias: ayuda)
- Qué es (para la persona): Índice agrupado y guías por tema.
- Subcomandos y flags: `help [TEMA]` (temas: citas, normativa, empleo, vivienda, deportes, dinero, ciudad, vida-diaria, herramientas).
- Cómo reproducir: `bin/alicante` o `bin/alicante help` (imprime el índice agrupado, golden en `internal/cli/testdata/golden/index.txt`); `bin/alicante help cita` imprime la guía del comando.
- Herramienta MCP: ninguna.
- Grupo del índice: HERRAMIENTAS · sin atajo de número.
- Pantalla TUI: ninguna todavía (la tecla `?` del índice llega con TUI-01).
- Buscable con `search`: no todavía.
- Código: `internal/cli/cli.go` (`registerHelp`, `helpFunc`) → hecho en UX-02.
- Fuente: ninguna (nace del árbol de comandos).
- Fila legal: pendiente (docs/legal.md todavía no tiene filas firmadas).
- Esquema: pendiente.
- Capturas: ninguna todavía.
- Trampas conocidas: ninguna conocida.
- Estado: hecho (Ola 1 · UX-02).

## facilities (alias: instalaciones)
- Qué es (para la persona): las instalaciones deportivas municipales de la Concejalía de Deportes — dirección, horario publicado y cómo se reserva — tal como la Guía de Instalaciones Deportivas del portal las publica en texto; para las piscinas, además las líneas de la noticia de horarios de baño libre con sus fechas de entrada en vigor y sus estados («CERRADA al baño libre»). No publica estado de apertura en vivo: la fuente no lo da, `open_now` sale `null` y la salida lo dice con el horario y su enlace.
- Subcomandos y flags: sin subcomandos; `--kind TIPO` (tipo publicado de la ficha, sin acentos ni mayúsculas), `--open-now` (aceptado y sin efecto de cálculo: la fuente no publica el estado en vivo, `meta.notice` lo dice) y comunes de §5.2 (`--json`, `--jsonl`, `--limit`, `--grep`, `--refresh`, `--offline`). `--json` y `--jsonl` son excluyentes; `--offline` sin caché en proceso responde `source_unavailable` con **código 6**.
- Cómo reproducir: `ALICANTE_BASE_URL_DEP_WEB=<servidor de capturas> bin/alicante sports facilities --json` (un httptest con `testdata/dep-web/`); `bin/alicante deportes instalaciones` es el mismo comando por la ruta anidada de §5.1.
- Herramienta MCP: `sports_facilities` (readOnlyHint: true).
- Grupo del índice: DEPORTES · sin atajo de número (la fila comparte la del índice con `cuenta`).
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/app/sports_facilities.go → internal/source/dep-web/.
- Fuente: SRC-DEP-WEB · `https://www.alicante.es/es/equipamientos/deportes` (la Guía, + 27 fichas y la noticia de horarios que las piscinas enlazan; una petición por recurso, 10 s entre peticiones) · caché 24 h.
- Fila legal: docs/legal.md#SRC-DEP-WEB (firmada el 2026-12-11).
- Esquema: `schemas/sports-facilities.json` (DEP-03 solo con lo que las fichas y la noticia publican en texto; `open_now` const null).
- Capturas: `testdata/dep-web/` (30 recursos del 2026-12-15, una petición por recurso, 10 s entre peticiones; teléfonos y correos con los tokens de `scripts/scan_pii.sh`; ficha de captura en su README).
- Trampas conocidas: el horario de las piscinas no está en su ficha: el campo remite a la noticia `…/es/noticias/horario-bano-libre-piscinas-municipales-4` (el sufijo `-4` cambia: se vigila la página que la contiene, SPIKE-15 §8); las fechas de entrada en vigor no llevan año y se resuelven con el año que la propia noticia sella; varias fichas no publican horario ni «Lugar y forma de reserva» y salen `null`; el nombre oficial de algunas instalaciones lleva el nombre de la persona a quien está dedicada — es el nombre de la instalación, nunca un campo de persona, y ningún dato de contacto sale del comando.
- Estado: hecha (DEP-03 · T1-T2).

## account (alias: cuenta)
- Qué es (para la persona): cómo darse de alta como persona usuaria de la Concejalía de Deportes — la plataforma de gestiones con lo que permite, los diez puntos de tramitación donde el alta se hace en persona, la documentación que hay que llevar y la regla para clubes y entidades. La entrada en la plataforma la hace la persona: handoff, nunca una identificación de este programa.
- Subcomandos y flags: sin subcomandos; comunes de §5.2 (`--json`, `--jsonl`, `--refresh`, `--offline`). `--json` y `--jsonl` son excluyentes; `--offline` sin caché en proceso responde `source_unavailable` con **código 6**.
- Cómo reproducir: `ALICANTE_BASE_URL_DEP_WEB=<servidor de capturas> bin/alicante sports account --json`; `bin/alicante deportes cuenta` es el mismo comando por la ruta anidada de §5.1.
- Herramienta MCP: `sports_account` (readOnlyHint: true).
- Grupo del índice: DEPORTES · sin atajo de número (la fila comparte la del índice con `instalaciones`).
- Pantalla TUI: ninguna todavía.
- Buscable con `search`: no todavía.
- Código: internal/app/sports_account.go → internal/source/dep-web/.
- Fuente: SRC-DEP-WEB · `https://www.alicante.es/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes` (una petición GET anónima) · caché 24 h.
- Fila legal: docs/legal.md#SRC-DEP-WEB (firmada el 2026-12-11).
- Esquema: `schemas/sports-account.json` (DEP-03 solo con lo que la ficha del trámite publica en texto).
- Capturas: `testdata/dep-web/alta-usuario.html` (2026-12-15, con el correo institucional y los teléfonos con los tokens de `scripts/scan_pii.sh`).
- Trampas conocidas: la plataforma `w2.alicante.es/ciudadano/` es dominio de identificación (AGENTS §5.1): el comando sirve su URL como handoff y nunca la abre, la lee ni le escribe; la aplicación no está habilitada para entidades deportivas (los clubes van a las oficinas centrales) y lo dice la propia ficha; la documentación del menor exige el documento de su padre/madre/tutor y la acreditación de filiación — tipos de documento, nunca nombres; ningún dato de contacto ni de persona sale del comando.
- Estado: hecha (DEP-03 · T1-T2).
