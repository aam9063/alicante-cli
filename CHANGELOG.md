# Changelog

Formato de [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); la
gestión de versiones sigue [SemVer](https://semver.org/lang/es/). Las entradas
de los cambios del esquema (`schema_version`, P-09) van en este fichero, en su
propio grupo cuando aplica.

La primera release es la **0.1.0** (2026-12-18): la dispara el dueño con un
tag `v*` en `main` (REL-01).

## [Unreleased]

## [0.2.2] - 2026-12-23

### Changed

- La skill (`alicante skills`) cubre tramitar con navegador, vivienda, deportes, ZBE,
  vida diaria y vigilancias; nombra los comandos que actúan y pide el «sí» antes de cada
  uno, no concluye si alguien cumple un requisito y lanza cada consulta una vez (AGENT-02).
- `alicante COMANDO --help` lista todas las opciones del comando y las comunes.

### Fixed

- `cursos` y `natacion` vuelven a responder: la web cambió el PDF de precios por dos, uno
  por cuatrimestre. El programa sigue ahora los enlaces de la página, da los precios de
  los dos y, si falta un calendario, sirve las actividades y avisa. Cada precio sale de su
  columna; una tabla que no se lee entera no se sirve.
- `zbe --label` incluye siempre lo publicado sobre la restricción de acceso al casco
  antiguo, que no depende de la etiqueta, y lo dice en `meta.notice`.
- `subvenciones` y `vivienda convocatorias` ya no dicen que la fuente ha cambiado cuando
  BDNS contesta con una página de error: salen con `upstream_unavailable` (código 5).

## [0.2.1] - 2026-12-22

### Changed

- `--lang` con un idioma desconocido sale con código 2, y `--lang va` avisa por stderr de
  que la salida aún no está traducida (CORE-05).

### Fixed

- `presupuesto` responde en todos los ejercicios que publica el portal (2016-2026) y
  no solo en 2025. Lee las distintas redacciones de la fecha de aprobación; cuando la
  página no la da (2018, 2023 y 2026), `approved_on` va a `null` y la respuesta dice
  por qué. Los importes por capítulo también salen de los PDF titulados sin tilde o
  sin «por», y uno escaneado ya no tumba la consulta (TRIB-03).
- `boletin` ya no falla cuando el rango incluye un día sin BOE (un domingo): ese
  día no aporta anuncios, los demás se conservan y `meta.notice` dice qué días no
  tienen sumario. Un 404 con otra forma sigue siendo `source_changed` (PUB-07).
- `cita dias --from` con una fecha posterior al horizonte de la gestión sale con código 2
  y nombra el último día consultable, en vez de una lista vacía con `retrieved_at` en el
  año 1 (CITA-04).
- `noticias` vuelve a funcionar contra el portal real: lee solo la vista de
  noticias y no las del menú, «Más consultadas» y «Por temas». Tampoco sigue el
  paginador de «Por temas», que repetía las mismas noticias, y `meta.notice` dice
  de qué día es la más antigua que publica el portal (SEDE-05).
- `bolsas` ya no falla cuando una bolsa pasa a «Listas provisionales»: comparte con
  `oposiciones` los ocho estados, las ocho fases de la ficha y los siete turnos. Un
  rótulo desconocido sigue siendo `source_changed` (OPO-05).
- `schema` sin nombre lista los esquemas disponibles, y `boletin bop` sin resultados dice
  «en las referencias» (CORE-05).
- El aviso de los perfiles de cita dice cómo se borran; citaba un comando que no existe. El
  README corrige los códigos de salida y ya no documenta `ALICANTE_FIXTURES`, que nunca
  hizo nada (CORE-05).

## [0.2.0] - 2026-12-22

### Added

- Pantallas TUI de solo lectura para todas las filas del índice con cuerpo (TUI-04 a TUI-11): urbanismo, boletín, noticias y agenda; bolsas; vivienda; deportes; pleno, contratos y subvenciones; presupuesto, tributos, plazo e inhábiles; bus, tram, aire y playas; vida diaria (farmacias, reciclaje, agua, zbe, grúa, equipamientos, calle, objetos perdidos y aviso) y acceder. Renderizan los mismos hechos y palabras que la salida legible del CLI, con `meta`, atribución y avisos honestos, estados vacíos sin inventar datos y lecturas en vivo de los casos de uso; `plazo`, `calle` y `acceder` son pantallas informativas honestas (no consultan la fuente) porque su caso de uso exige una entrada que la interfaz no puede pedir. Seam interno `WithSportsSource` para probar las pantallas de Deportes.
- `tramitar`: el catálogo suma el **certificado de empadronamiento** (BPM `ES02`, recorrido real con certificado digital el 2026-12-21), con su URL de inicio, botones observados y lo no observado dicho (sin pago; Cl@ve no recorrido). Salvaguardas nuevas: toda URL de `bpm.alicante.es` se clasifica como identificación salvo la página exacta del tramitador con token `h`; la fase de firma («Firma con sello de órgano» / «Firmado N de M») se detecta solo en trámites con `NeedsSignature` y `click`/`fill` la rechazan — la firma/sello lo hace la persona. Fila legal SRC-BPM anotada (aviso legal del portal leído y `robots.txt` 404, con el límite honesto de que no lista `bpm.alicante.es`).
- `vivienda census` (y `housing census`) devuelve en `handoff.url` la URL directa
  del tramitador de identificación que publica cada una de las cinco fichas del
  censo (el `href` exacto de su `field-tramite-enlace`): la persona se identifica
  con certificado o Cl@ve y sigue por su cuenta. El render de texto y la pantalla
  TUI muestran «Enlace al tramitador: <url>» con su instrucción corta, `--json` y
  `--jsonl` la llevan en el contrato, y los avisos, la ayuda y la descripción MCP
  de `housing_census` dejan de decir que el tramitador «no se llama ni se enlaza»:
  el programa no lo llama, no rellena la solicitud y no presenta nada. Perder el
  enlace del tramitador en la ficha sigue siendo `source_changed` (código 7)
  (VIV-06).

### Changed

- El banner de la TUI es ahora el mosaico de la Explanada a todo el ancho, en azul
  marino, crema y rosa, con las ondas de semicírculos del pavimento real (D-15).
- `doctor --clean` (TRAMITA-09): borra entera la raíz `sesiones/` de tramitar
  (ficha, fichero 0600 de conexión, perfil y capturas de todas las sesiones)
  con cierre best-effort del navegador de cada sesión, sin tocar la
  configuración, la caché ni la base local; `doctor` añade la comprobación
  `tramitar-sessions` con el recuento de sesiones y la pista honesta
  `alicante doctor --clean`. Sin cambio en `schemas/doctor.json`.
- El proveedor `browserbase` de tramitar es **no-go por decisión del dueño**
  (TRAMITA-06): se sigue aceptando el nombre, pero responde
  `browser_unavailable` (código 6) con un mensaje honesto (no se ofrece
  navegador remoto ni se tramita por ti: `local` o `cdp` abren la URL de
  inicio en tu navegador para que te identifiques con Cl@ve o certificado y
  sigas tú, o se usa el handoff) y deja de prometer una tarea pendiente. Sin
  cambio de esquema.

### Schema

- `schemas/housing_census_step.json` añade `handoff.url`, opcional y nullable
  (`type: ["string","null"]`, `minLength: 1`), con la URL directa del
  tramitador de identificación que enlaza la ficha: la persona se identifica
  con certificado o Cl@ve y sigue por su cuenta, y el programa no lo llama ni
  rellena el formulario. Las descripciones del esquema dejan de decir que el
  ítem nunca lleva ese enlace. El cambio es aditivo — los ítems sin `url`
  siguen validando y los goldens no cambian — así que `schema_version` sigue
  en `"1"` (VIV-06, P-09).

## [0.1.0] - 2026-12-18

### Added

- Índice agrupado de la terminal (UX-02) y `help TEMA` por tema; `alicante`
  sin argumentos abre la TUI con banner, índice y buscador universal (UX-01,
  TUI-01, TUI-03) y en tubería o CI imprime el mismo índice sin color.
- Comandos de lectura contra las fuentes del Ayuntamiento, cada uno con
  salida legible, `--json`/`--jsonl`, esquema JSON y goldens:
  - **Citas y trámites**: `cita` (huecos, reservar, anular; las escrituras
    solo con `--confirm` tras el «sí» de la persona), `tramites` (catálogo y
    fichas), `tramitar`/`procedures do` (sesiones con navegador), `acceder`.
  - **Normativa y publicaciones**: `normativa` (`list`, `show`, `sync`,
    `search`, `drafts`), `urbanismo`, `edictos`, `boletin` (BOE y DOGV; BOP
    pendiente), `noticias`, `agenda`.
  - **Empleo público**: `oposiciones` (`list`, `show`, `cross`), `bolsas`.
  - **Vivienda**: `vivienda` (`programs`, `requirements`, `census`, `calls`,
    `promotions`).
  - **Deportes**: `calendario`, `cursos`, `natacion`, `instalaciones`,
    `cuenta`, `pista`, `precios`, `devoluciones`, `entidades`.
  - **Ayuntamiento y dinero público**: `pleno`, `contratos` (PLACSP),
    `subvenciones` (BDNS), `presupuesto`, `tributos`, `inhabiles`, `plazo`
    (cómputo de la Ley 39/2015).
  - **Ciudad**: `bus` (GTFS del NAP, con `ALICANTE_NAP_TOKEN`), `tram`,
    `aire`, `playas`.
  - **Vida diaria**: `farmacias` (handoff), `reciclaje`, `agua` (handoff),
    `zbe` (cita la ordenanza, no interpreta), `grua`, `equipamientos`
    (`places` + `places sync`), `calle`, `objetos-perdidos`, `aviso`.
- Buscador universal `search` sobre los índices que existen: comandos y
  artículos de normativa (`regs sync`); trámites, oposiciones, edictos y
  plenos entran cuando tengan índice propio.
- Vigilancias `watch` (Ola 7): tipos con intervalo mínimo, sinks `stdout`,
  `file`, `desktop`, `smtp`, `telegram`, `ntfy` y `webhook`; un aviso lleva
  solo título recortado y URL oficial, nunca datos de terceros.
- Servidor MCP (Ola 8): stdio y HTTP con token, resources de normativa y
  prompts; 67 herramientas sin flags (62 de lectura y 5 mutantes) y 73 con
  `--allow-tramitar` (MCP-05). Los huecos de lectura de la CLI quedan
  cerrados (`grants_list`, `air`, `tram_stops`, `tram_arrivals`, `pools_list`,
  `recycling_ecoparks`, `recycling_bulky`, `pharmacies`), y las vigilancias
  entran con `watch_list`, `watch_add`, `watch_run` y `watch_remove`.
  `appointments_book` y `appointments_cancel` siempre se registran como
  escrituras de cita: nunca aceptan un `confirm` del agente, piden el sí de la
  persona por elicitation de MCP con el resumen (gestión, fecha, hora,
  oficina y documento enmascarado) y sin soporte responden
  `confirmation_required` con el comando exacto de la CLI; tras el sí envían
  una sola petición. Con `--allow-tramitar` se añaden solo las seis de
  tramitar. Un test de paridad recorre las familias de la CLI y falla si
  alguna no tiene herramienta MCP salvo las excepciones documentadas.
- `alicante skills` (la SKILL.md del producto para agentes) y `alicante
  schema NAME` (los esquemas viajan dentro del binario).
- `doctor`: diagnóstico de la instalación local, sin red.
- Distribución (REL-01): `.goreleaser.yaml` (linux/darwin/windows ×
  amd64/arm64, `CGO_ENABLED=0`, ldflags con `-X main.version`), el workflow
  `release.yml` con tags `v*`, `scripts/install.sh`, plantillas de Homebrew
  y Scoop en `packaging/`, `LICENSE` (MIT, «alicante-cli contributors») y
  este `CHANGELOG.md`.
- **Tramitar** completo (Ola 2B): política pura con su tabla de tests en
  castellano y valenciano (P-13), navegador con chromedp (`local` y `cdp`),
  las seis sesiones `procedures do start|status|fill|click|shot|close` con
  sesiones `0700`/`0600` y caducidad, la pantalla de la sesión en la TUI
  (TRAMITA-07) y las seis herramientas MCP tras `--allow-tramitar` con
  elicitation para presentar (MCP-04). Primeras dos entradas reales del
  catálogo (DEP-08), de Deportes en `w2.alicante.es`: reserva de instalaciones
  e inscripción en actividades, con la regla de identificación de `w2` acotada
  al subárbol observado `/ciudadano/deportes/…` (el pago y el justificante no
  se observaron: no se pulsó «Pagar»).
- **TUI**: buscador universal en la TUI (TUI-03) y pantalla de la sesión de
  tramitar (TRAMITA-07).
- **Operación**: `ALICANTE_DEBUG=1` (diagnóstico solo a stderr, con `--token`
  enmascarado en el `argv`), vigilancia `ecopoint` activada con su sonda real
  y `water` con nota honesta (sin sonda: la fuente no publica cortes), y
  `docs/sources.md`, `cli-spec.md`, `mcp.md`, `docs/adr/` (D-01..D-22) y
  `docs/glossary.md`.

### Changed

- `alicante schema` dejó de ser un stub (OPS-02): sirve cada esquema byte a
  byte y lista los disponibles cuando falta el nombre.

### Pendiente (se dice, no se inventa)

- El catálogo de `tramitar` tiene hoy los dos trámites de Deportes de
  `w2.alicante.es` (DEP-08); el certificado de empadronamiento (TRAMITA-05) y
  el resto del catálogo esperan el recorrido real del dueño, y la fila legal
  de SRC-BPM sigue pendiente de firma. En esos dos trámites, la pasarela de
  pago y el justificante no se observaron (no se pulsó «Pagar») y nada queda
  registrado hasta pagar. El proveedor `browserbase` (TRAMITA-06) espera
  SPIKE-10/H-01.
- Fuentes y comandos pendientes declarados en el backlog: BOP (PUB-02),
  `parking` (MOV-03), Deporte Escolar (DEP-05), la plataforma de datos
  abiertos (SRC-01) y los índices de búsqueda que faltan.
- La versión del binario es `0.1.0` (primera release, tag `v0.1.0`).
