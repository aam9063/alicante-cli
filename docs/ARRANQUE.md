# alicante-cli: documento de arranque

Versión 0.5.1 · 10 de diciembre de 2026 · Estado: diseño. Cambios en la 0.5.1: **pista de atletismo** (Estadio Joaquín Villar) como módulo propio dentro de Deportes. Cambios en la 0.5: grupo **Deportes** completo (cursos y natación con su calendario de preinscripción y sorteo, reservas y abonos, Deporte Escolar, trámites de entidades, subvenciones deportivas, precios, bonificaciones y devoluciones). Cambios en la 0.4: grupo **Vivienda** (censo municipal de demandantes, programas del Patronato, promociones públicas y protegidas con su estado, Plan Vive y Registro de Vivienda de la Generalitat, Bono Alquiler Joven, recordatorio de renovación). Cambios en la 0.3: **farmacias de guardia** y un grupo nuevo de **vida diaria** (ecopuntos y enseres, cortes de agua, ZBE, grúa y depósito, objetos perdidos, equipamientos y horarios, callejero, deportes). Cambios en la 0.2: entra el modo **tramitar** (rellenar formularios de la sede con la persona identificada) y se define la **experiencia de terminal** (banner, índice, buscador, salida legible), tomando como referencia trafico-cli tal como está hoy en `main` (PR #91). Ningún código de este documento se ha ejecutado todavía.

> Este documento es la fuente de verdad para crear el repositorio. Lo leen tus agentes en gentle-shell (Pi) con ODD y RDD. Si algo de aquí contradice a `AGENTS.md`, manda `AGENTS.md` y se corrige este documento en un PR.

---

## 0. Cómo usar este documento

1. Haz la Ola 0 (sección 15): gate legal por fuente (H-01), comprobar gentle-ai y gentle-shell (H-02), proteger `main` (H-04) y los SPIKE sobre las webs reales. SPIKE-09 (tramitador) lo haces tú identificado, con un agente mirando solo las páginas de fuera de Cl@ve.
2. Crea el repo `aam9063/alicante-cli` desde el esqueleto de `trafico-cli` (OPS-01) y copia este archivo como `docs/ARRANQUE.md` y `AGENTS.md` en la raíz.
3. Abre gentle-shell en la carpeta del repo y pega el prompt de la sección 17.
4. Autoriza ola por ola. Los agentes commitean, pushean, abren PR contra `dev` y lo mergean con CI en verde. `dev` → `main` solo lo haces tú.

**Cómo leer las marcas de verificación de la sección 2:**

- **[V]** verificado en origen el 9 o 10 de diciembre de 2026 (página oficial leída o copia de la página oficial).
- **[A]** lo documenta `alc-connect` (README del 8 de diciembre de 2026). No lo hemos comprobado nosotros: lo confirma su SPIKE antes de escribir código.
- **[S]** existe, pero el formato o la API se averigua en su SPIKE.

Desde el entorno donde se escribió este documento no se pudo abrir `www.alicante.es` ni `citaprevia.alicante.es` directamente (bloqueo de red y robots no legible), así que todo lo marcado [A] o [S] se toca primero en un SPIKE con el navegador o `curl` del propietario.

---

## 1. Qué es y para qué sirve

**alicante-cli** es una herramienta de línea de comandos y un servidor MCP, open source (MIT), que reúne en un solo binario todo lo que el Ayuntamiento de Alicante publica o deja consultar sin identificarse: cita previa, trámites, tablón de edictos, normativa municipal (ordenanzas, reglamentos, ordenanzas fiscales, normativa urbanística), oposiciones y bolsas de empleo, plenos, contratación, subvenciones, presupuestos y datos abiertos, calendario fiscal, días inhábiles y plazos, y la capa de ciudad (autobús, TRAM, parkings, calidad del aire, playas). Lo normaliza a JSON estable y lo sirve a agentes de IA con vigilancias que avisan al móvil. Y cuando un trámite exige identificarse, **te acompaña a tramitarlo**: abre la sede en un navegador, tú te identificas y firmas, y el agente rellena el formulario con los datos que le das y solo presenta cuando dices que sí.

Ejemplos de uso real con un agente:

- "Busca el primer hueco de cita para empadronamiento y resérvamelo para el jueves por la mañana." (reserva solo con confirmación explícita)
- "¿Qué dice la ordenanza de convivencia cívica sobre ruido en terrazas? Cítame el artículo."
- "¿Ha salido ya la lista provisional de admitidos de Economista? Avísame cuando cambie de estado."
- "¿Hay algún edicto hoy que mencione mi expediente A01-2026000023?"
- "¿Qué se vota en el próximo pleno?"
- "¿Qué licitaciones de más de 100.000 € tiene abiertas el Ayuntamiento esta semana?"
- "¿Cuándo pago el IBI este año y qué plazo tengo si me notifican hoy?"
- "¿Cuánto le queda al autobús en mi parada y qué parking del centro tiene plazas libres?"
- "¿Qué bandera tiene hoy la playa de San Juan y cómo está el aire en Rabasa?"
- "Pídeme el certificado de empadronamiento: ábreme la sede, yo entro con Cl@ve y tú rellenas lo demás." (la persona se identifica y firma; el agente rellena y presenta solo tras su "sí")

Y para una persona, sin agente: `alicante` a secas abre la interfaz con su banner, un índice de todo lo que hay agrupado por temas y un buscador que encuentra igual un comando que un artículo de una ordenanza o una oposición.

### 1.1 Lo que NO hace (no objetivos)

- No se identifica nunca en nombre de nadie. Ni Cl@ve, ni certificado, ni PIN. Sin navegador, devuelve el enlace exacto (handoff); con navegador (modo `tramitar`), la persona se identifica ella misma en la ventana.
- No firma nunca, no escribe en campos de contraseña, PIN, código de verificación, tarjeta o IBAN, y no adjunta archivos por la persona. Presentar algo (enviar, registrar, solicitar, pagar) exige `--confirm` tras el "sí" expreso (sección 5.5).
- No tramita en nombre de otra persona sin apoderamiento: el modo `tramitar` es para quien está delante.
- No reserva citas en bucle ni "caza" huecos. Las vigilancias de cita solo avisan; la reserva siempre la confirma la persona (P-11).
- No da asesoramiento jurídico. Cita la norma con su fuente y fecha; no interpreta.
- No guarda datos personales de terceros que aparezcan en edictos o boletines (P-07).
- No es oficial ni está afiliado al Ayuntamiento.

### 1.2 Por qué es distinta de lo que ya existe

**alc-connect** (`github.com/adriaansaeez/alc-connect`, MIT, Python, último commit el 8 de diciembre de 2026) ya tiene un módulo de Alicante. Esto es lo que hace hoy, según su README:

| Área | alc-connect (Alicante) | alicante-cli |
|---|---|---|
| Cita previa | servicios, días, horas, próxima, reservar, consultar, anular | Lo mismo, más vigilancia de huecos que solo avisa |
| Catálogo de trámites y fichas | Sí | Sí |
| Handoff a la carpeta ciudadana | Sí | Sí |
| Estado de Cl@ve | Sí | Sí, dentro de `doctor` |
| Tablón de edictos (RSS) | Sí | Sí, con búsqueda por texto y vigilancia |
| Días inhábiles | Sí | Sí, más cálculo de plazos (arts. 30 a 32 LPAC) |
| Noticias y agenda | Sí | Sí |
| Tramitar con navegador | Sí (piloto empadronamiento, Python + Playwright) | **Sí (Ola 2B)**: mismas salvaguardas como tests de CI, Go + chromedp sin Node, confirmación por *elicitation* en MCP y catálogo de trámites probado uno a uno |
| Experiencia de terminal | Rótulo pixel art al ejecutar `alc` sin argumentos; salida solo JSON | **Banner animado, índice agrupado, buscador universal, salida legible por defecto y TUI** (sección 5.4) |
| **Servidor MCP** | No | **Sí, desde la v1** |
| **Normativa municipal con texto y búsqueda** | No | **Sí: índice, texto por artículo, búsqueda local, versiones** |
| **Normativa urbanística** | No | **Sí** |
| **Oposiciones y bolsas (estados, listas, fechas)** | No | **Sí, con vigilancia de cambio de estado** |
| **BOP de Alicante, BOE, DOGV filtrados al Ayuntamiento** | No | **Sí** |
| **Pleno y Junta de Gobierno (convocatorias, orden del día)** | No | **Sí** |
| **Contratación (PLACSP) y subvenciones (BDNS)** | No | **Sí** |
| **Presupuestos, transparencia y datos abiertos** | No | **Sí** |
| **Calendario del contribuyente** | No | **Sí** |
| **Bus, TRAM, parkings, aire, playas** | No | **Sí (Ola 6)** |
| **Farmacias de guardia** | No | **Sí (Ola 2, si SPIKE-12 y H-01 dan go)** |
| **Vivienda: censo, programas, promociones y su estado, Plan Vive, ayudas al alquiler** | No | **Sí (Ola 5B)** |
| **Deportes: cursos y natación, reservas, Deporte Escolar, trámites de entidades, subvenciones** | No (sí tiene pistas libres en Aspe vía Deporsite) | **Sí (Ola 5C)** |
| **Vida diaria: ecopuntos, enseres, cortes de agua, ZBE, grúa, objetos perdidos, equipamientos, callejero** | No | **Sí (Ola 6B)** |
| **Vigilancias con avisos al móvil** | No | **Sí** |
| **TUI** | No | **Sí** |
| Municipios | Novelda, Monforte, Aspe, Alicante | Solo Alicante, y a fondo |

Conclusión honesta: en cita previa y en tramitar no se les adelanta, porque ya lo tienen. Donde se gana es en **profundidad sobre Alicante**, **MCP**, **normativa y publicaciones oficiales**, **empleo público**, **vigilancias** y **una terminal que se usa sin leer el manual**. El orden del backlog sale de ahí: las Olas 2 y 2B igualan lo que ellos tienen y las Olas 3 a 5 son lo que ellos no tienen.

Sobre su código: es MIT. **No se copia código.** Su README sirve como pista de por dónde mirar; cada endpoint se confirma en nuestro SPIKE y se documenta en `docs/sources.md` con nuestra propia evidencia. Si alguna vez se reutiliza un fragmento, se conserva su aviso de copyright (lo exige la MIT) y se anota en `NOTICE`.

---

## 2. Fuentes (inventario)

Código DIR3 del Ayuntamiento de Alicante: **L01030149** [V] (aparece en el identificador de los documentos firmados del Pleno, `ES_L01030149_2026_...`). Sirve para filtrar PLACSP, BDNS y boletines.

### 2.1 Servicios municipales propios

| ID | Fuente | Qué da | Acceso | Estado |
|---|---|---|---|---|
| SRC-CITA | Cita previa `citaprevia.alicante.es/citaprevia/` | 18 áreas, gestiones, días y horas libres, crear, consultar y anular cita | App Angular con API JSON anónima en `/citaprevia/api` (`servicio`, `cola?idServicio=`, `tipos-documento`, `citas-disponibles?idServicio&idCola&fecha`, `crear-cita-previa`, `consultar-cita-previa`, `cancelar-cita-previa`). Sin endpoint de días: se pregunta día a día. Algunas colas son solo por teléfono (`colaRestringida`). La cita se identifica con código + documento | [A] SPIKE-01 |
| SRC-SEDE | Sede electrónica `sedeelectronica.alicante.es` | Catálogo de servicios (`/servicios.php`), días inhábiles (`/inhabiles.php`), carpeta ciudadana (handoff Cl@ve vía SAML) | PHP propia, HTML | [A] SPIKE-02 |
| SRC-EDICTOS | Tablón de anuncios y edictos | ~80 entradas vivas, categorías "Edictos Municipales" y "Edictos publicados por otros organismos" | RSS 2.0 `/rss/rss20/edictos.rss` (ISO-8859-1 según alc-connect) | **[V]** canal y 80 entradas leídas el 9-12-2026 |
| SRC-TRAMITES | Fichas de trámite en `www.alicante.es` | Descripción, documentación, lugares, enlace al tramitador `bpm.alicante.es/OAC/TramitadorExt.jsp?texpcod=...` | Drupal, HTML | [A] SPIKE-02 |
| SRC-BPM | Tramitador online `bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=<código>&useClave=true` (empadronamiento: `ES02` según alc-connect) | Formularios de solicitud tras identificarse con Cl@ve o certificado; firma y justificante | Navegador (modo `tramitar`). Los campos se leen en vivo: detrás de Cl@ve no se puede mirar sin identificarse | [A] SPIKE-09, hecho **con el propietario identificado delante** |
| SRC-NORMA | Normativa municipal `www.alicante.es/es/normativa/<área>` | Ordenanzas fiscales (impuestos, tasas, precios públicos, contribuciones especiales), ordenanzas reguladoras, reglamentos, estatutos, decretos e instrucciones, por área temática. El portal de gobierno abierto cuenta más de 150 normas publicadas | Listado HTML por área + PDF en `/sites/default/files/documentos/...`. Cada PDF lleva cabecera con aprobación y BOP de publicación | **[V]** páginas por área y PDF localizados; extracción de texto en SPIKE-03 |
| SRC-URB | Normativa urbanística `www.alicante.es/es/contenidos/normativa-urbanistica-municipal` y `w3.alicante.es/urbanismo/normativa/descarga_documento.php?codigo=N` | Ordenanzas urbanísticas, instrucciones, criterios de interpretación con número de expediente | HTML + PDF | **[V]** existen; formato en SPIKE-03 |
| SRC-PROY | Proyectos de reglamentos y ordenanzas, consultas públicas previas | Normas en tramitación y exposición pública | Portal de gobierno abierto, HTML | **[V]** sección existe; SPIKE-03 |
| SRC-OPO | Oposiciones `w3.alicante.es/rrhh/oposiciones/` | Convocatorias de 2019 a 2025 con grupo, turno, plazas, acceso y estado (Publicación bases, Plazo instancias, Fin plazo instancias, Listas provisionales, Listas definitivas, Fecha primer examen, Calificación oposición, Calificación global). Ficha en `oposicion.php?anyo=YYYY&nconv=N&idconv=M` | HTML | **[V]** estructura y patrón de URL leídos el 9-12-2026; las cabeceras de sección no siempre casan con sus entradas (ojo al parsear) |
| SRC-BOLSAS | Empleo temporal y bolsas `www.alicante.es/es/contenidos/empleo-temporal-ayuntamiento` | Convocatorias de bolsas | HTML | [S] SPIKE-04 |
| SRC-OOAA | Organismos autónomos (Patronato de Educación Infantil, Vivienda, Turismo y Playas, Cultura, Agencia Local de Desarrollo) | Sus propias convocatorias y tablones | HTML disperso | [S] SPIKE-04, fuera del MVP |
| SRC-PLENO | Pleno y Junta de Gobierno Local | Convocatoria y orden del día del Pleno (PDF firmado), enlace al directo de YouTube, actas | PDF en `/sites/default/files/documentos/AAAAMM/...` + noticia por sesión | **[V]** PDF de orden del día de sesiones de 2026 localizados; índice en SPIKE-05 |
| SRC-TRANSP | Portal de gobierno abierto `www.alicante.es/es/gobierno-abierto` | Indicadores ITA, presupuestos, modificaciones de crédito, liquidaciones, contratos, convenios, subvenciones concedidas, novedades | HTML + PDF | **[V]** portal y novedades leídos |
| SRC-OPEN | Datos abiertos `datosabiertos.alicante.es` | Pocos conjuntos y sobre todo fiscales: IBI, IVTM, IAE, vados, veladores, callejero oficial (CSV y XLS), con licencias mezcladas (ODbL, CC BY, sin especificar) | Portal Drupal tipo DKAN; si expone API CKAN se confirma en SPIKE-06 | **[V]** portal y conjuntos; API [S] |
| SRC-TRIB | Calendario del contribuyente y oficina virtual tributaria | Periodos voluntarios de IBI, IVTM, IAE, vados, basura; regla de traslado al hábil siguiente | HTML. Pago y recibos: handoff | **[V]** página existe |
| SRC-NEWS | Noticias y agenda de `www.alicante.es` | Noticias por concejalía y agenda municipal | HTML Drupal | [A] SPIKE-02 |
| SRC-MOV | "Alicante se mueve" `movilidad.alicante.es` | Tiempos de paso de bus por parada, plazas libres en parkings de concesión municipal, incidencias, cámaras (imagen fija), calidad del aire, eventos | Web y app; backend desconocido | **[V]** existe; API [S] SPIKE-07, y H-01 decide si se puede usar |
| SRC-INC | Avisos de incidencias (SAIC) y "Tú haces Alicante" | Formulario web de avisos; app y WhatsApp de limpieza | Formulario (escritura) | **[V]** existen. Fuera de la v1 como escritura; solo se dan los canales (handoff) |
| SRC-AIRE-M | Calidad del aire municipal | Tres estaciones automáticas (El Pla, Florida Babel, Rabasa) más seis del Puerto | HTML + informes PDF | **[V]** |
| SRC-PLAYAS | Playas | Banderas azules 2026 (San Juan, El Postiguet, El Saladar, Tabarca), informes de calidad del agua en temporada | HTML + PDF | **[V]**; estado diario de bandera en SPIKE-07 |
| SRC-PMVA | Patronato Municipal de la Vivienda (organismo autónomo; Plaza Santísima Faz, 5) | Censo de demandantes de vivienda pública en arrendamiento: requisitos (inscripción previa en el Registro de Demanda de Vivienda de la Comunitat Valenciana, empadronamiento...), alta por declaración responsable, vigencia de dos años con renovación dentro de plazo y baja de oficio si no se renueva. Programas: Arrendamiento General, Emancipación para Jóvenes, Intergeneracional para jóvenes y para mayores, con concurso abierto de forma permanente y adjudicación según disponibilidad. Bases genéricas del censo (Junta General de 6-8-2024). Programa de Alquiler Asequible de pisos privados cedidos. Arrendamiento de locales comerciales. Acuerdos del Consejo Rector y de la Junta General | Fichas de trámite, PDF de solicitud y bases, noticias de la Concejalía de Vivienda (HTML) | **[V]** fichas, bases y noticias; estructura en SPIKE-14 |
| SRC-PROMO | Promociones de vivienda pública y protegida en Alicante | Estado de cada promoción: El Portón (15 de alquiler joven, entregadas en 2026), San Gabriel (14 de alquiler joven, en obras), calle Ceuta en San Blas (32 VPP adjudicadas en septiembre de 2026, 6 para el Patronato), solares cedidos al Plan Vive (más de 220 viviendas), Rabasa (34 adosadas del Plan Vive, alquiler desde 580 €/mes), y promociones VPP privadas o cooperativas cuando pasan por el Ayuntamiento | **No hay un listado oficial único**: el estado sale de noticias municipales, acuerdos del Patronato, perfil de contratante y boletines. Cada dato lleva su fuente y su fecha | **[V]** noticias; tratamiento en SPIKE-14 |
| SRC-BONO | Bono Alquiler Joven municipal | Convocatoria anual del Ayuntamiento (en 2026, hasta 400 € al mes, 248.000 € en total) | Convocatoria en la sede y en BDNS | **[V]** noticia de 2026; se cruza con EXT-BDNS |
| SRC-ECO | Ecoparques y ecopuntos `www.alicante.es/es/contenidos/ecoparque-y-ecopuntos` | Los ecopuntos son móviles: cada día están en un sitio distinto, de mañana o de tarde, con calendario semanal publicado. Ecoparques (Avenida de Elche y Villafranqueza) con horarios y residuos admitidos | HTML + PDF | **[V]** páginas; formato del calendario en SPIKE-13 |
| SRC-ENSERES | Recogida de enseres y limpieza ("Tú haces Alicante", Netial) | Reglas (todos los días salvo vísperas de festivo; dos enseres pequeños o uno grande por solicitud, junto al contenedor el día elegido) y canales: teléfono 900 729 729, WhatsApp 670 086 411, app y web | HTML | **[V]**. La solicitud es escritura en un servicio de la concesionaria: solo handoff |
| SRC-ZBE | Zona de Bajas Emisiones | Ordenanza (Pleno de 30-12-2024, BOP nº 5 de 9-1-2025), anillos, restricciones permanentes solo en el Anillo I (Casco Antiguo), preguntas frecuentes, alta en la plataforma de control | Ordenanza en SRC-NORMA + FAQ HTML | **[V]** |
| SRC-GRUA | Grúa y depósito municipal de vehículos | Dónde está el depósito, teléfonos, horarios, documentación y tasas por caso (mal estacionado, inmovilizado, robado recuperado, en subasta). No hay consulta por matrícula en línea: la web dice que "en breve" habrá una plataforma | Fichas de trámite HTML; tasas en la ordenanza fiscal | **[V]** fichas; vigilar cuándo sale la consulta en línea |
| SRC-PERDIDOS | Objetos perdidos (Policía Local) | Oficina, horario y cómo se devuelven los objetos. Consulta en línea anunciada ("en breve"), todavía no existe | HTML | **[V]** |
| SRC-EQUIP | Equipamientos y directorio municipal `www.alicante.es/es/equipamientos/...` y `/es/directorio/...` | Bibliotecas (red municipal), centros sociales y comunitarios, mercados, cementerio, museos, oficinas (OAC, SAIC, Oficina de Información Urbanística), con dirección, teléfono, horario y enlace a la Guía Urbana | HTML Drupal | **[V]** existen; estructura en SPIKE-13 |
| SRC-GUIA | Guía Urbana y mapas municipales (incluye `pgou.alicante.es`) | Callejero, capas de equipamientos, planeamiento (PGMOU, PGOU87), catastro | Visor SIG; servicios WMS/WFS o API por confirmar | [S] SPIKE-13 |
| SRC-DEP-WEB | Concejalía de Deportes en `www.alicante.es` (área temática Deportes, trámites de la Concejalía) | Programa de actividades y cursos por temporada (natación por edades desde 12 meses, aquagym, actividad acuática adaptada, pádel, pilates, yoga, marcha nórdica, mayores en activo...), calendario de preinscripción, sorteo y matrícula, cursos de verano, instalaciones y protocolos de uso (por ejemplo, Estadio de Atletismo Joaquín Villar), preguntas frecuentes | HTML + PDF | **[V]** páginas y PDF de la temporada 2026-2027 |
| SRC-DEP-PLAT | Plataforma de gestiones en línea para personas usuarias `w2.alicante.es/ciudadano/` | Reservas de pádel y vóley playa, inscripción en actividades y cursillos, abonos (piscinas, estadio de atletismo), pagos y anulaciones. Solo para personas dadas de alta como usuarias en la Concejalía (número de usuario y clave); el alta se hace en persona en las instalaciones. No vale para entidades | Aplicación con usuario y clave | **[V]** existe y es solo con usuario: handoff y, tras SPIKE-15, candidata a `tramitar` (su pantalla de entrada se trata como dominio de identificación) |
| SRC-DEP-ESC | Deporte Escolar Municipal `deporte-escolar.alicante.es` | Normativa, calendarios, horarios, clasificaciones, formularios y noticias de los Campeonatos del Deporte Escolar Municipal; inscripción de equipos por centros, clubes y entidades (temporada 2026-2027: del 14-9 al 20-10-2026) | Web propia | **[V]** existe; formato en SPIKE-15 |
| SRC-DEP-ENT | Trámites de entidades deportivas en la sede | Reservas de temporada en pabellones, polideportivos, campos y piscinas (2026-2027: del 18-2 al 10-3-2026), pistas del Área Deportiva de la Playa de San Juan, campus de verano, autorización de eventos deportivos en instalaciones, vía pública o espacios naturales, otras reservas y anulaciones | Fichas de trámite + bases PDF; presentación en la sede con firma | **[V]** fichas y bases |
| SRC-DEP-SUBV | Subvenciones deportivas | Convocatorias 2026: Deporte Escolar, Deporte Federado (plazo 29-5 a 12-6-2026), Escuelas Deportivas, Alto Nivel, equipos senior; requisitos (inscripción en el Registro de Entidades Deportivas de la Comunitat Valenciana...), requerimientos de subsanación y resoluciones | Fichas de trámite con su tramitación fechada + BOP + BDNS | **[V]**; se cruza con `grants` |
| SRC-DEP-PISTA | Estadio de Atletismo "Joaquín Villar" (calle Hondón de las Nieves; ficha `www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar`) | Pista sintética de ocho calles homologada, aforo de 2.685 espectadores, gimnasio de uso restringido, vestuarios. Horario general del 1 de octubre al 15 de junio y horarios especiales (verano 2026: de lunes a viernes de 8:15 a 13:30 y de 16:30 a 21:45, fines de semana cerrado). Protocolo de uso vigente desde el 1-4-2026, con reajustes desde el 13-7-2026: uso reservado principalmente a entrenamientos y competiciones de federados y a entidades, uso libre con entrada o abono, registro de personas usuarias, precios públicos, autorización de uso de la pista para entidades | Ficha de equipamiento HTML + PDF del protocolo + avisos en noticias de Deportes | **[V]** ficha, protocolo y avisos localizados; el PDF del protocolo no se pudo abrir desde aquí: se lee en SPIKE-15 |
| SRC-DEP-NORMA | Normas del deporte municipal | Reglamento de Uso de las Instalaciones Deportivas Municipales (BOP nº 244 de 24-12-2021) y Ordenanza del precio público por la utilización de instalaciones deportivas, con bonificaciones solo para personas empadronadas y régimen de anulación de reservas | Dentro de SRC-NORMA | **[V]** |

### 2.2 Fuentes externas que publican sobre el Ayuntamiento

| ID | Fuente | Qué da | Acceso | Estado |
|---|---|---|---|---|
| EXT-BOP | Boletín Oficial de la Provincia de Alicante (Diputación) | Ordenanzas y su aprobación definitiva, bases de oposiciones, calendario fiscal, presupuestos | Web de la Diputación; buscador y PDF por anuncio | [S] SPIKE-05: cómo listar por fecha y emisor sin certificado |
| EXT-BOE | BOE, API de datos abiertos | Sumario diario (extractos de convocatorias de empleo del Ayuntamiento), legislación consolidada (LBRL, LPAC, TRLRHL, Ley 19/2013) | API REST oficial; ya usada en tramites-cli | **[V]** API conocida |
| EXT-DOGV | DOGV | Extractos de convocatorias y bases del Ayuntamiento, calendario laboral autonómico | Web con buscador por signatura (`dogv.gva.es/es/resultat-dogv?signatura=AAAA/N`) y PDF | [S] SPIKE-05 |
| EXT-PLACSP | Plataforma de Contratación del Sector Público | Licitaciones del Ayuntamiento (su perfil de contratante está en PLACSP según el pliego de 2026), adjudicaciones, contratos menores | Sindicación ATOM oficial (`contrataciondelestado.es/sindicacion/...`), 500 entradas por fichero encadenadas con `next`, actualización diaria | **[V]** formato documentado por Hacienda; filtro por órgano en SPIKE-08 |
| EXT-BDNS | Base de Datos Nacional de Subvenciones (infosubvenciones.es) | Convocatorias y concesiones del Ayuntamiento | API REST JSON pública | **[V]** existe; filtro por órgano en SPIKE-08 |
| EXT-GTFS-BUS | Autobús urbano (Vectalia) en el Punto de Acceso Nacional de transporte | GTFS estático, 29 rutas | Descarga con registro en el NAP (cabecera de autenticación) | **[V]** existe; licencia en H-01 |
| EXT-GTFS-TRAM | TRAM d'Alacant (FGV) | GTFS estático | Descarga con token por parámetro | **[V]** existe; licencia y token en H-01 |
| EXT-AIRE | Red Valenciana de Vigilancia y Control de la Contaminación Atmosférica (GVA) | Índice de calidad del aire por estación, horario | Web `rvvcca.pica.gva.es`; API [S] | [S] SPIKE-07 |
| EXT-AEMET | AEMET OpenData | Predicción municipal y avisos | API con clave gratuita del usuario | Conocida; opcional (Ola 6) |
| EXT-EXTR | Cita de extranjería (Policía) | Enlace desde la web municipal a `icp.administracionelectronica.gob.es` | Solo enlace (handoff). No se automatiza | **[V]** enlace |
| EXT-FARMA | Farmacias de guardia: Colegio Oficial de Farmacéuticos de Alicante (COF, `cofalicante.com`, teléfono 965 123 123), que fija los turnos de la provincia, incluidas las zonas de Torrellano, El Altet y Arenales del Sol; y el buscador nacional del Consejo General (`farmaceuticos.com/farmacias-de-guardia/alicante/`), que dice trabajar con los datos oficiales del COF | Farmacias de guardia por día y zona, con dirección, teléfono y horario de guardia | Web del COF o del Consejo; formato y si hay calendario descargable en SPIKE-12 | [S] SPIKE-12. **No es del Ayuntamiento**: fila legal propia |
| EXT-GVA-VIV | Generalitat: Registro de Vivienda de la Comunitat Valenciana (Decreto 106/2021) y Entidad Valenciana de Vivienda y Suelo (EVha): adjudicaciones del parque público, convocatorias de alquiler asequible, Plan Vive | Requisito previo del censo municipal; convocatorias y promociones en Alicante; procedimientos de adjudicación (baremación, urgencia) | Webs de la GVA (`habitatge.gva.es`, EVha) y DOGV | [S] SPIKE-14 |
| EXT-AGUA | Aguas de Alicante (empresa mixta) | Cortes de suministro programados (los publica en su web) y teléfono de averías 900 717 717 | Web; formato en SPIKE-13 | [S]. Alertas por SMS o correo del propio servicio: se enlazan, no se replican |

### 2.3 Atribución y reutilización

- Cada respuesta lleva `source` (ID de la tabla), `source_url`, `retrieved_at` y, si la fuente la da, `published_at`.
- Datos abiertos: la licencia de cada conjunto se copia tal cual en `meta.license`. Si es "no especificada", se dice.
- Texto de normas: se cita con su referencia de publicación (BOP número y fecha) y con aviso de que la versión oficial es la publicada en el boletín.
- H-01 fija, fuente por fuente, si se puede usar, con qué condiciones y quién lo firma (sección 13).

---

## 3. Principios no negociables

| ID | Principio |
|---|---|
| P-01 | **Texto legible por defecto** en stdout; con `--json`, un único valor JSON (o JSONL con `--jsonl`). Diagnóstico solo en stderr. |
| P-02 | **Códigos de salida estables** y sobre de error JSON (sección 6.3). |
| P-03 | **Lectura por defecto.** Las únicas escrituras frente a terceros son reservar y anular cita y presentar en el modo `tramitar`, siempre con `--confirm` tras el "sí" de la persona. En MCP, reservar y anular no existen, y tramitar solo con `--allow-tramitar` y confirmación por *elicitation* (sección 9). Todo lo demás es local: config, caché, índice, vigilancias. |
| P-04 | **Fiel a la fuente.** Ningún campo se inventa: si no viene, `null`. El texto original se conserva en `raw_*`. |
| P-05 | **Atribución y referencia oficial siempre** (2.3). Una norma sin referencia de publicación se marca `unverified_publication: true`. |
| P-06 | **Educado con el servidor.** User-Agent propio `alicante-cli/<versión> (+repo)`, sin fingir navegador. Caché por fuente (sección 7.2). Reintentos solo ante 5xx y conexión caída, 3 como máximo con espera creciente. Nunca reintenta 403, 429 ni páginas anti-bot. Una petición a la vez por host. |
| P-07 | **Datos personales fuera.** Lo que la persona da para una cita (DNI/NIE, teléfono, correo) no se guarda salvo que lo pida (`profile`, en config `0600`). Los edictos y boletines pueden contener nombres y documentos de terceros: se muestran al vuelo, no se indexan ni se guardan en la base local, y las vigilancias solo guardan el identificador y el hash de la entrada. |
| P-08 | **Frescura visible.** `meta.retrieved_at`, `meta.published_at`, `meta.age_seconds`, `meta.stale`. Un agente nunca da como "ahora" un dato viejo sin decirlo. |
| P-09 | **El esquema es un contrato** con `schema_version`. Cambios en PR aparte y en el CHANGELOG. |
| P-10 | **La identidad y la firma son de la persona.** Sin navegador, `handoff` (6.4) y código 3. Con navegador, la persona se identifica y firma en la ventana; en las páginas de identificación el programa no lee, no escribe y no hace capturas. |
| P-11 | **Citas justas.** La vigilancia de huecos consulta como mucho cada 15 minutos por gestión, nunca reserva sola y se apaga cuando la persona reserva o pasa la fecha. Lo mismo vale para cursos, sorteos y reservas deportivas: las vigilancias avisan de que se abre un plazo o hay plaza; nunca preinscriben, matriculan ni reservan solas. |
| P-12 | **Fuente legal antes que fuente cómoda.** Ninguna fuente entra en código sin su fila firmada en `docs/legal.md` (H-01). |
| P-13 | **Las salvaguardas de tramitar son código, no consejos.** Lista de campos prohibidos, botones de firma, botones que presentan, dominios de identificación y dominios de la sede viven en `internal/tramitar/policy.go` y cada regla tiene su test. Ningún agente puede desactivarlas por flag ni por prompt. |
| P-14 | **Se usa sin leer el manual.** Cada comando tiene salida legible pensada para leerse (no un volcado de JSON), aparece en el índice de su grupo y se encuentra con el buscador. Si no está en el índice, no está terminado. |

---

## 4. Modelo de datos normalizado

Todos los objetos llevan `id` estable, `source`, `source_url` y `retrieved_at`. Fechas en ISO 8601 con zona; la salida legible usa la hora de Madrid.

| Entidad | Campos clave |
|---|---|
| `AppointmentService` | `code` (`ÁREA-GESTIÓN`), `area`, `name`, `office`, `phone_only`, `days_ahead`, `needs_reason` |
| `AppointmentSlot` | `service_code`, `date`, `time`, `queue_id`, `office` |
| `Appointment` | `code`, `service_code`, `date`, `time`, `office`, `status` (el documento nunca se devuelve completo: se enmascara `***1234*`) |
| `Procedure` | `id`, `title`, `area`, `description`, `documents[]`, `places[]`, `online_url`, `auth` (`none`, `clave`, `certificate`), `handoff` |
| `Notice` (edicto) | `id`, `title`, `category` (`municipal`, `other_body`), `published_at`, `url`, `expediente` (si viene en el título), `raw_title` |
| `Regulation` | `id`, `title`, `kind` (`ordenanza_fiscal`, `ordenanza`, `reglamento`, `estatutos`, `instruccion`, `criterio_urbanistico`, `decreto`, `otra`), `subkind` (impuesto, tasa, precio público...), `area`, `approved_by`, `approved_at`, `bulletin` (`{name: "BOP", number, date}`), `in_force_from`, `pdf_url`, `sha256`, `articles[]` |
| `Article` | `regulation_id`, `number`, `heading`, `text`, `path` (título/capítulo/sección) |
| `DraftRegulation` | `title`, `stage` (`consulta_previa`, `exposicion_publica`, `aprobacion_inicial`, `aprobacion_definitiva`), `deadline`, `url` |
| `JobCall` (oposición) | `year`, `nconv`, `idconv`, `title`, `group` (A1...OAP), `shift` (`libre`, `promocion_interna`, `movilidad`, `estabilizacion`, `diversidad_funcional`...), `seats`, `access` (`oposicion`, `concurso`, `concurso_oposicion`), `status`, `status_history[]`, `documents[]` |
| `BulletinEntry` | `bulletin` (`BOP`, `BOE`, `DOGV`), `number`, `date`, `issuer`, `title`, `kind`, `url`, `pdf_url` |
| `CouncilSession` | `body` (`pleno`, `jgl`), `number`, `kind` (`ordinaria`, `extraordinaria`, `urgente`), `date`, `agenda[]`, `stream_url`, `minutes_url` |
| `Tender` | `placsp_id`, `title`, `type`, `status`, `budget`, `deadline`, `awardee`, `url` |
| `Grant` | `bdns_code`, `title`, `budget`, `open_from`, `open_to`, `beneficiaries`, `url` |
| `TaxPeriod` | `tax`, `from`, `to`, `direct_debit_date`, `rule_note` |
| `Holiday` | `date`, `scope` (`nacional`, `autonomico`, `local`), `name`, `source` |
| `Deadline` | ver `tramites-cli` `docs/plazos.md`: mismo vocabulario (`assumed`, `provisional`, `pending_human_decision`...) |
| `Stop`, `Arrival`, `Parking`, `AirReading`, `Beach` | Ola 6, se define tras SPIKE-07 |
| `PharmacyDuty` | `date`, `from`, `to` (la guardia puede cruzar medianoche), `zone`, `name`, `address`, `phone`, `lat`, `lon` (si la fuente los da), `source`, `retrieved_at` |
| `EcoPoint` | `date`, `shift` (`morning`, `afternoon`), `location`, `district`, `accepted[]` |
| `WaterOutage` | `streets[]`, `from`, `to`, `reason`, `url` |
| `SportsActivity` | `id`, `season`, `name`, `family` (`acuatica`, `sala`, `aire_libre`, `adaptada`, `mayores`), `min_age`, `max_age`, `level`, `facility`, `days[]`, `time`, `price` (con cita a la ordenanza), `bonus_note`, `enrolment` (`sorteo`, `directa`) |
| `SportsWindow` | `kind` (`preinscripcion`, `sorteo`, `matricula`, `renovacion`, `reserva_temporada`, `inscripcion_escolar`, `subvencion`), `audience` (`personas`, `menores`, `entidades`), `from`, `to`, `opens_at_time`, `source_url` |
| `TrackStatus` | `date`, `open_now` (bool o `null` si no se puede saber), `hours_today[]`, `schedule_period` (`general`, `verano`, `festivo`, `especial`), `closures[]` (competiciones, obras, avisos con fecha y fuente), `protocol_version` (fecha del protocolo vigente), `access` (`federado`, `entidad`, `entrada`, `abono`), `source_urls[]` |
| `SportsFacility` | `id`, `name`, `kind` (`piscina`, `pabellon`, `polideportivo`, `campo`, `pistas`, `estadio`), `address`, `phone`, `hours[]`, `bookable_online` (bool), `rules_url` |
| `HousingProgram` | `id`, `name`, `owner` (`PMVA`, `EVha`, `Ayuntamiento`), `target` (`jovenes`, `mayores`, `general`, `vulnerables`, `universitarios`...), `regime` (`alquiler_social`, `alquiler_asequible`, `venta_vpp`, `alquiler_opcion_compra`, `ayuda_alquiler`), `requirements[]` (cada uno con `text` y `source_url`), `how_to_apply` (`handoff`), `open` |
| `HousingPromotion` | `id`, `name`, `neighbourhood`, `promoter` (`PMVA`, `Plan Vive/EVha`, `cooperativa`, `privada VPP`), `units_total`, `units_public`, `regime`, `target`, `rent_from`, `status` (`planificada`, `licitacion`, `adjudicada_obra`, `en_obras`, `adjudicacion_a_demandantes`, `entregada`), `status_date`, `evidence[]` (`{url, date, kind: noticia\|acuerdo\|contrato\|boletin}`) |
| `Facility` | `id`, `kind` (`biblioteca`, `centro_social`, `mercado`, `oficina`, `deportivo`, `museo`...), `name`, `address`, `phone`, `hours[]`, `exceptions[]`, `map_url` |

---

## 5. Diseño de la CLI

Binario `alicante` (D-02). Comandos en inglés con alias en español (D-01). Salida legible en español.

### 5.1 Comandos

| Comando | Alias | Qué hace |
|---|---|---|
| `appointments services [--area]` | `cita servicios` | Gestiones con cita, oficina, si es solo por teléfono |
| `appointments days SERVICE [--from]` | `cita dias` | Días con hueco |
| `appointments slots SERVICE --date` | `cita horas` | Horas libres de un día |
| `appointments next SERVICE [--before] [--morning\|--afternoon]` | `cita proxima` | Primer hueco que encaja |
| `appointments book SERVICE --date --time --profile NAME \| --from-file F [--confirm]` | `cita reservar` | Reserva. Sin `--confirm` es simulación y devuelve lo que enviaría (sin datos personales en claro) |
| `appointments show --code --document` | `cita ver` | Consulta una cita |
| `appointments cancel --code --document [--confirm]` | `cita anular` | Anula. Sin `--confirm`, simula |
| `procedures search [TEXT] [--area]` / `procedures show ID` | `tramites` | Catálogo y ficha, con `handoff` si es online |
| `access SECTION` | `acceder` | Enlace de la carpeta ciudadana (padrón, tributos, multas, expedientes, notificaciones) |
| `notices [--municipal\|--others] [--since] [--grep TEXT]` | `edictos` | Tablón de edictos |
| `regs list [--kind] [--area]` | `normativa` | Índice de normativa municipal |
| `regs show ID [--article N]` | | Norma completa o un artículo, con referencia BOP |
| `regs search TEXT [--kind] [--area]` | | Búsqueda en el índice local (FTS) con fragmento y artículo |
| `regs drafts` | `normativa proyectos` | Normas en consulta pública o exposición |
| `regs sync` | | Descarga e indexa (incremental por `sha256`) |
| `urban regs list\|show\|search` | `urbanismo` | Normativa urbanística y criterios de interpretación |
| `jobs list [--year] [--status] [--group] [--shift] [--open]` | `oposiciones` | Convocatorias de oposición |
| `jobs show YEAR/NCONV` | | Ficha, documentos y estado, con historial de estados visto por nosotros |
| `jobs pools` | `bolsas` | Bolsas de empleo temporal |
| `bulletin bop\|boe\|dogv [--since] [--grep]` | `boletin` | Anuncios del Ayuntamiento en cada boletín |
| `council next` / `council sessions [--year]` / `council show ID` | `pleno` | Próximo pleno, sesiones, orden del día |
| `contracts [--open] [--min-budget] [--type]` | `contratos` | Licitaciones del Ayuntamiento en PLACSP |
| `grants [--open]` | `subvenciones` | Convocatorias en BDNS |
| `budget [--year]` | `presupuesto` | Presupuesto, modificaciones de crédito, liquidación |
| `data list` / `data get ID [--resource]` | `datos` | Datos abiertos municipales |
| `taxes calendar [--year]` | `tributos calendario` | Periodos de pago voluntario |
| `holidays [--year]` / `holidays check DATE` | `inhabiles` | Días inhábiles en Alicante |
| `deadline --from DATE --days N [--business\|--natural] \| --months N` | `plazo` | Cómputo de plazos con el calendario de Alicante (reutiliza el motor de tramites-cli, D-08) |
| `news [-n] [--grep]` / `events [--from] [--to] [--grep]` | `noticias`, `agenda` | Noticias y agenda |
| `bus stops\|arrivals\|route` | | Ola 6 |
| `tram stops\|next` | | Ola 6 |
| `parking` | | Ola 6, si SPIKE-07 y H-01 lo permiten |
| `air [--station]` / `beaches` | `aire`, `playas` | Ola 6 |
| `report-issue` | `aviso` | Canales oficiales para avisar de incidencias (solo enlaces y teléfonos) |
| `pharmacies [--now\|--date D] [--zone Z] [--near CALLE]` | `farmacias` | Farmacias de guardia de Alicante (EXT-FARMA). Por defecto, las de ahora mismo |
| `recycling ecopoints [--date] [--district]` / `recycling ecoparks` / `recycling bulky` | `reciclaje ecopuntos`, `ecoparques`, `enseres` | Dónde está el ecopunto hoy o mañana, ecoparques y qué admiten, cómo pedir la recogida de enseres (handoff) |
| `water outages [--street]` | `agua cortes` | Cortes de agua programados (EXT-AGUA) |
| `zbe [--label 0\|ECO\|C\|B\|none] [--resident]` | `zbe` | Qué dice la ordenanza de la ZBE para tu caso, citando el artículo; alta en la plataforma (handoff). No interpreta: cita |
| `towing` | `grua` | Depósito de vehículos: dónde, teléfonos, horario, documentación y tasas según el caso. Cuando exista la consulta por matrícula, se añade |
| `lost-found` | `objetos-perdidos` | Oficina, horario y procedimiento |
| `places [--kind] [--open-now] [--grep]` / `places show ID` | `equipamientos` | Bibliotecas, centros sociales, mercados, oficinas, polideportivos, museos: dirección, teléfono, horario y si está abierto ahora |
| `street NOMBRE` | `calle` | Callejero oficial (SRC-OPEN y SRC-GUIA): nombre oficial, barrio o distrito y equipamientos cercanos |
| `housing programs` | `vivienda programas` | Programas del Patronato y de la Generalitat con requisitos citados de sus bases y cómo apuntarse (handoff) |
| `housing promotions [--status] [--neighbourhood] [--regime]` | `vivienda promociones` | Promociones públicas y protegidas en Alicante con su estado y la evidencia de cada estado (fuente y fecha) |
| `housing calls [--open]` | `vivienda convocatorias` | Convocatorias abiertas: censo municipal, Bono Alquiler Joven, convocatorias de EVha y del Plan Vive en Alicante |
| `housing requirements PROGRAMA` | `vivienda requisitos` | Lista de requisitos de un programa, artículo por artículo de sus bases. No decide si alguien cumple |
| `housing census` | `vivienda censo` | Cómo inscribirse, renovar, modificar datos o darse de baja (handoff, y candidato a `tramitar`), con el recordatorio de renovación |
| `sports calendar [--season] [--for personas\|menores\|entidades]` | `deportes calendario` | Todas las fechas clave de la temporada en una línea de tiempo: preinscripción, sorteo, matrícula por grupos, renovación de cuatrimestre, cursos de verano, Deporte Escolar, reservas de temporada de entidades, subvenciones |
| `sports courses [--age N] [--family] [--facility] [--level]` | `deportes cursos` | Catálogo de actividades y cursos de la temporada, con horarios, instalación y precio citado; `--age 4` devuelve lo que puede hacer un niño de 4 años |
| `sports swim [--age N]` | `deportes natacion` | Atajo de `courses` para natación y actividades acuáticas, incluida la adaptada |
| `sports facilities [--kind] [--open-now]` | `deportes instalaciones` | Instalaciones con dirección, horario, normas de uso y si se reservan en línea |
| `sports account` | `deportes cuenta` | Cómo darse de alta como persona usuaria (en persona, dónde y con qué), recuperar la clave y entrar en la plataforma (handoff) |
| `sports book` / `sports enrol` | `deportes reservar`, `deportes inscribir` | Handoff a la plataforma para reservar, inscribirse o comprar abonos; con navegador, `tramitar` (D-21) |
| `sports prices [--activity] [--resident]` | `deportes precios` | Precio público y bonificaciones, artículo por artículo de la ordenanza; las bonificaciones solo para personas empadronadas |
| `sports refund` | `deportes devoluciones` | Reglas de baja, devolución de precios públicos y anulación de reservas con sus plazos, citadas; trámite de devolución por handoff |
| `sports track [status\|hours\|rules\|tickets\|closures]` | `pista`, `atletismo` | Pista de atletismo Joaquín Villar: si está abierta ahora y hasta qué hora, horario de hoy y de la semana con su periodo (general, verano, festivos), cierres por competición u obras, quién puede entrar y cómo (federados, entidades, entrada, abono), registro de usuario, precios citados de la ordenanza y normas del protocolo vigente (con su fecha) |
| `sports school [calendars\|standings\|schedule\|rules] [--sport] [--category]` | `deporte-escolar` | Deporte Escolar Municipal: calendarios, horarios, clasificaciones y normativa |
| `sports entities [reservations\|events\|campus\|grants]` | `deportes entidades` | La parte burocrática de clubes, centros y asociaciones: plazos, documentación exigida, bases y enlace al trámite de cada cosa |
| `procedures do list` | `tramitar lista` | Trámites del catálogo que se pueden hacer con navegador, con lo que hay que tener preparado |
| `procedures do plan ID [--browser none\|agent\|cli]` | `tramitar plan` | Plan según el navegador del que llama: enlace, pasos para su propio navegador o sesión movida por el CLI |
| `procedures do start ID [--provider local\|cdp\|browserbase]` | `tramitar iniciar` | Abre la sesión y devuelve `session.id`, fase y, si es remota, la vista en directo |
| `procedures do status SESSION` | `tramitar estado` | Fase (`identification`, `form`, `signature`, `receipt`, `page`, `outside`), campos y botones de la página, y qué toca ahora |
| `procedures do fill SESSION --data JSON` | `tramitar rellenar` | Rellena por `ref` o por etiqueta. Rechaza campos prohibidos |
| `procedures do click SESSION TEXT [--confirm]` | `tramitar pulsar` | Pulsa un botón. Los que presentan exigen `--confirm`; los de firma, nunca |
| `procedures do shot SESSION` | `tramitar captura` | PNG de la página para enseñársela a la persona (nunca en identificación) |
| `procedures do close SESSION` | `tramitar cerrar` | Cierra y borra perfil, capturas y URL de conexión |
| `search TEXT [--in commands,regs,procedures,jobs,notices,council]` | `buscar` | Buscador universal: comandos, artículos de normativa, trámites, oposiciones, edictos y plenos en una sola lista ordenada |
| `help [TEMA]` | `ayuda` | Índice agrupado y guías por tema (`alicante help citas`) |
| *(sin argumentos)* | | En una terminal abre la interfaz (5.4). En una tubería, para un agente o en CI imprime el índice agrupado |
| `watch add\|list\|run\|rm` | `vigilar` | Vigilancias (5.3) |
| `doctor` | | Alcance de cada fuente, estado de Cl@ve, caché, versión de esquema |
| `schema NAME` / `skills` / `mcp [--http] [--bind] [--token] [--allow-tramitar]` / `tui` / `version` | | Agentes y utilidades. El transporte HTTP es el de trafico-cli (loopback por defecto, token obligatorio fuera de loopback) |

### 5.2 Flags comunes

`--json`, `--jsonl`, `--limit`, `--since`, `--until`, `--grep` (texto plano, sin regex por defecto), `--refresh` (ignora caché), `--offline` (solo caché e índice), `--lang es|va` (D-09), `--quiet`.

### 5.3 Vigilancias

| Tipo | Ejemplo | Intervalo mínimo |
|---|---|---|
| `appointment` | Hueco para `S-H` antes del 20-12 por la mañana | 15 min |
| `job` | Cambio de estado de `2025/34` | 1 h |
| `jobs-new` | Nueva convocatoria del grupo A1 | 6 h |
| `notice` | Edicto con "A01-2026000023" | 30 min |
| `regs` | Norma nueva o modificada, o nueva consulta pública | 1 día |
| `bulletin` | Anuncio del Ayuntamiento en BOP que contenga "ordenanza" | 6 h |
| `council` | Orden del día del próximo pleno publicado | 6 h |
| `contracts` | Licitación nueva de tipo servicios > 50.000 € | 6 h |
| `ecopoint` | El ecopunto pasa mañana por mi barrio | 1 día |
| `water` | Corte de agua programado en una calle guardada | 6 h |
| `taxes` | Recordatorio: empieza o acaba el periodo voluntario de IBI, IVTM, IAE, vados o basura | 1 día (recordatorio local, sin red) |
| `service-online` | Sale la consulta en línea de grúa o de objetos perdidos | 7 días |
| `housing-promo` | Una promoción cambia de estado (por ejemplo, abre adjudicación a demandantes) o aparece una nueva | 1 día |
| `housing-call` | Abre una convocatoria de vivienda o de ayuda al alquiler en Alicante | 1 día |
| `sports-window` | Se abre (o quedan 48 h para que cierre) una preinscripción, un sorteo, una matrícula, una reserva de temporada o una inscripción del Deporte Escolar | 1 día |
| `sports-course` | Aparece publicado un curso que encaja con una edad e instalación dadas | 1 día |
| `sports-grant` | Abre, se requiere subsanación o se resuelve una subvención deportiva | 1 día |
| `track` | La pista cambia de horario, cierra por una competición u obra, o se publica un protocolo nuevo | 6 h |
| `sports-school` | Cambia el calendario o la clasificación de una categoría del Deporte Escolar | 6 h |
| `housing-renewal` | La inscripción en el censo caduca en 30 días (fecha de alta que introduce la persona; recordatorio local, sin red) | 1 día |

La fecha de alta en el censo para `housing-renewal` se guarda sola, sin ningún otro dato de la unidad de convivencia. Las calles guardadas para `water` o `ecopoint` viven solo en la config local `0600` y nunca salen en un aviso más allá del nombre de la calle que la propia persona eligió (P-07).

Sinks: los mismos de trafico-cli (ntfy, Telegram, webhook, stdout). Un aviso nunca incluye datos personales: ni documento, ni teléfono, ni texto completo de un edicto con nombres de terceros (solo título recortado y enlace).

---

### 5.4 Experiencia de terminal: banner, índice, buscador y salida legible

La referencia es trafico-cli tal como está hoy en `main` (PR #91): `trafico` sin argumentos en una terminal abre la interfaz con el banner animado de media celda generado desde un PNG (`tools/img2blocks.go` → `internal/tui/banner_gen.go`), el nombre en letras de bloque, el menú "¿Qué quieres saber?", el buscador con `/`, `esc` para volver y `q` para salir; en una tubería imprime la ayuda; y la salida de cada comando es texto legible por defecto con `--json` para el contrato. Aquí se copia ese esqueleto y se amplía en tres cosas que con 30 comandos hacen falta: **índice agrupado**, **buscador universal** y **ayuda por temas**.

**Banner (UX-01).**

- Dibujo propio en `assets/banner/banner.png`; `tools/img2blocks.go` calcula la misma escena en varios anchos con bloques de Unicode (mitades, cuadrantes y octavos), animación de revelado y versión sin color para terminales de 256 colores.
- Nombre `ALICANTE-CLI` en letras FIGlet estándar, encima del dibujo, con un test que fija las letras (como `TestBannerSpellsTheName`).
- Motivo propio y reconocible de la ciudad, y distinto del de alc-connect (que usa la Senyera, el castillo, la playa con palmeras, la uva y el turrón). El mosaico ondulado de la Explanada a todo el ancho, en azul marino, crema y rosa. Se dibuja nuevo; no se parte de fotos ni de obras de terceros (D-15).
- El banner solo sale para personas: nunca en una tubería, con `--json`, en CI ni para un agente. `NO_COLOR=1` lo deja sin color y `ALICANTE_NO_BANNER=1` lo quita.

**Índice agrupado (UX-02).** Es lo primero que se ve: en la pantalla de inicio de la TUI y en `alicante`, `alicante --help` y `alicante help` fuera de ella. Cobra tiene grupos de comandos (`AddGroup`/`GroupID`); se usan con una plantilla de ayuda propia:

```
ALICANTE-CLI · el Ayuntamiento de Alicante desde la terminal       v0.1.0

  CITAS Y TRÁMITES
    1  cita        Cita previa: huecos, reservar, anular
    2  tramites    Catálogo de trámites y fichas
    3  tramitar    Hacer un trámite con navegador (tú te identificas y firmas)
    4  acceder     Enlaces a tu carpeta ciudadana

  NORMATIVA Y PUBLICACIONES
    5  normativa   Ordenanzas, reglamentos y ordenanzas fiscales
    6  urbanismo   Normativa urbanística y criterios
    7  edictos     Tablón de anuncios y edictos
    8  boletin     BOP, BOE y DOGV del Ayuntamiento

  EMPLEO PÚBLICO
    9  oposiciones Convocatorias, estados y listas
   10  bolsas      Bolsas de empleo temporal

  VIVIENDA
   11  vivienda    Censo, programas, promociones y convocatorias

  DEPORTES
   12  calendario  Fechas de preinscripción, sorteo y matrícula
   13  cursos      Natación y actividades por edad e instalación
   14  pista       Pista de atletismo: abierta ahora, horario, abonos
   15  reservar    Pistas, abonos e inscripciones (tu cuenta)
   16  escolar     Deporte Escolar: calendarios y clasificaciones
   17  entidades   Reservas de temporada, eventos, campus, subvenciones

  AYUNTAMIENTO Y DINERO PÚBLICO
   18  pleno       Próximo pleno y órdenes del día
   19  contratos   Licitaciones (PLACSP)
   20  subvenciones Convocatorias (BDNS)
   21  presupuesto Presupuesto y modificaciones
   22  tributos    Calendario del contribuyente
   23  plazo       Días inhábiles y cómputo de plazos

  CIUDAD
   24  bus · tram · parking · aire · playas

  VIDA DIARIA
   25  farmacias   Farmacias de guardia ahora
   26  reciclaje   Ecopuntos, ecoparques y enseres
   27  agua        Cortes de agua programados
   28  zbe         Zona de Bajas Emisiones
   29  grua        Grúa y depósito de vehículos
   30  equipamientos Bibliotecas, mercados, oficinas: horarios
   31  calle · objetos-perdidos · aviso

  HERRAMIENTAS
       buscar · vigilar · doctor · mcp · skills · schema

  /  buscar en todo       ?  ayuda       q  salir
```

- Los números son atajos en la TUI (como `1`-`4` en trafico-cli) y el orden es fijo: un test compara el índice con su golden y falla si un comando visible no está en ningún grupo (P-14).
- Cada grupo tiene su pantalla en la TUI con sus subcomandos y una frase de qué hace cada uno, como las descripciones del menú de trafico-cli.
- Los nombres del índice son los alias en español; los comandos en inglés funcionan igual (D-01).

**Buscador universal (UX-03).** Una sola caja (`/` en la TUI, `alicante search` en la CLI, `search` en MCP) que busca a la vez en:

| Dónde | Cómo |
|---|---|
| Comandos, alias y descripciones del índice | Coincidencia difusa (pliegue de mayúsculas, tildes y valenciano: `inhabil` encuentra `inhàbils`) |
| Artículos de normativa y normativa urbanística | FTS5 del índice local (`regs sync`) |
| Catálogo de trámites | Índice local del catálogo |
| Oposiciones | Último listado en caché |
| Edictos y órdenes del día del Pleno | Solo lo que está en caché, sin guardar datos personales (P-07) |
| Equipamientos y calles | Índice local de equipamientos y callejero oficial |
| Vivienda | Programas, promociones y convocatorias en caché |
| Deportes | Cursos de la temporada, instalaciones, fechas y normas en caché |

Resultados agrupados por tipo, con la acción al pulsar `enter` (abrir la norma en el artículo, la ficha del trámite, la convocatoria, o ejecutar el comando). En la CLI, `alicante search "terrazas ruido"` devuelve la misma lista en texto o `--json`. Sin red: si el índice no está, lo dice y propone `alicante regs sync`.

**Salida legible (UX-04).** Como trafico-cli tras FORMAT-01: texto por defecto, `--json` para el contrato byte a byte de `schemas/`, `--pretty` oculto y obsoleto. Reglas de la salida legible:

- Encabezado de una línea con qué es y cuántos hay; tabla o fichas según el dato; pie con la fuente y la frescura ("Fuente: Ayuntamiento de Alicante · consultado hace 3 min").
- Fechas en español y hora de Madrid; importes con separador de miles; estados con color y con texto (nunca solo color).
- Se adapta al ancho de la terminal y no corta palabras a mitad.
- Los errores en texto dicen qué pasó y qué hacer en una frase; con `--json`, el sobre de 6.3.
- Golden de texto por comando, igual que los de JSON.

**TUI (TUI-01..03).** Pantalla de inicio (banner + índice), una pantalla por grupo, el buscador, y vistas de detalle para norma (con navegación por artículos), oposición (con historial de estados), cita (huecos por día) y sesión de tramitar (fase, campos, botones; la vista en directo se abre en el navegador). Llama a las mismas funciones de `internal/app` que la CLI y el MCP; no parsea nada por su cuenta.

### 5.5 Modo tramitar (rellenar formularios de la sede)

Regla de oro, la misma que alc-connect: **el agente que tiene navegador tramita; el que no, da el enlace. En los dos casos la persona se identifica y firma ella misma.**

| Quien llama | `--browser` | Qué hace el CLI |
|---|---|---|
| Agente o persona sin navegador | `none` (o `auto` sin nada configurado) | `plan` devuelve el `handoff`, los datos a tener preparados y las reglas |
| Agente con su propio navegador | `agent` | `plan` devuelve pasos, URL de inicio, dominios de identificación y de la sede, datos a pedir y reglas. El agente mueve su navegador; el CLI no toca nada |
| Agente sin navegador, CLI con navegador | `cli` (o `auto` con proveedor remoto configurado) | El CLI mueve el navegador con chromedp: `start`, `status`, `fill`, `click`, `shot`, `close` |

Proveedores (`--provider` o variable `ALICANTE_BROWSER`):

| Proveedor | Configuración | Vista en directo |
|---|---|---|
| `local` (por defecto) | Chrome o Chromium instalado (lo detecta `doctor`) | No hace falta: la ventana se abre en el ordenador de la persona |
| `cdp` | `ALICANTE_BROWSER_CDP=ws://...` | Solo si se da en `ALICANTE_BROWSER_LIVE_URL` |
| `browserbase` | `BROWSERBASE_API_KEY`, región UE por defecto, grabación de sesión desactivada | Sí, para mandarla por WhatsApp o Telegram |

Fases de `status`: `identification` (Cl@ve, eIDAS, FNMT, AutoFirma: el CLI no lee, no escribe, no captura), `form`, `signature`, `receipt`, `page` (sede sin formulario) y `outside` (otra web: parar y preguntar). Cada estado trae `next`, una frase con lo que toca, y `message_for_person`.

Salvaguardas (P-13), todas con test en `internal/tramitar/policy_test.go`:

1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.
2. Nunca se escribe en campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN, aunque el agente lo pida (se detectan por tipo, nombre, etiqueta y `autocomplete`).
3. Nunca se pulsan botones de firma ("Firmar", "AutoFirma", "Cl@ve Firma", "Sign").
4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen `--confirm`. Sin él: código 2 `confirmation_required` y una captura de lo que se va a presentar para enseñarla.
5. Adjuntar archivos lo hace la persona en la ventana.
6. Fuera de los dominios de la sede del trámite, la sesión pasa a `outside` y no hace nada más.
7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero `0600` que `close` borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.
8. Los campos del formulario no están escritos a mano: se leen en vivo (etiqueta, tipo, opciones, obligatorio), porque detrás de Cl@ve no se puede mirar sin identificarse y las sedes cambian.
9. Una acción por comando, sin bucles ni reintentos de clic. Si un clic no cambia la página, se dice y se para.
10. Sin navegador disponible: código 6 `browser_unavailable` y el `handoff`, que siempre funciona.

Catálogo de trámites (`internal/tramitar/catalog/`): cada trámite es un fichero con id, URL de inicio, dominios, si pide firma, datos a preparar y, si se sabe, el texto esperado de los botones. **Un trámite entra en el catálogo solo después de recorrerlo de verdad** con el propietario identificado (SPIKE-09): piloto certificado de empadronamiento; después volante colectivo, instancia general y domiciliación bancaria si SPIKE-09 lo confirma.

## 6. Contrato para agentes

### 6.1 Salida

Igual que trafico-cli: texto legible por defecto, `--json` para un único valor, stderr para diagnóstico. Toda respuesta:

```json
{
  "schema_version": "1",
  "data": [...],
  "meta": {
    "source": "SRC-OPO",
    "source_url": "https://w3.alicante.es/rrhh/oposiciones/",
    "retrieved_at": "2026-12-10T09:12:03+01:00",
    "published_at": null,
    "age_seconds": 0,
    "stale": false,
    "license": null,
    "attribution": "Ayuntamiento de Alicante",
    "notice": null
  }
}
```

Con `--jsonl`, cada línea es un sobre completo de §6.1: `{"schema_version":"1","data":[<un elemento>],"meta":{...}}`. La repetición de `meta` en cada línea es deliberada (P-08): un agente que empieza a leer a mitad del flujo ve igualmente `source`, `retrieved_at`, `age_seconds` y `stale`, y las líneas de un mismo lote nunca se contradicen (la edad se calcula una vez). Un resultado vacío no emite ninguna línea y el comando sale 0.

### 6.2 `schema`

`alicante schema <nombre>` imprime el JSON Schema. Los tests validan la salida real contra él.

### 6.3 Errores y códigos de salida

```json
{"error": {"type": "auth_required", "message": "Este trámite exige identificarse.", "exit_code": 3, "handoff": {...}}}
```

| Código | Tipos | Significado |
|---|---|---|
| 0 | | Éxito (mira `meta.stale` y `meta.notice`) |
| 1 | `internal` | Error inesperado (solo se muestra el tipo) |
| 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |
| 3 | `auth_required`, `person_action_required` | Hace falta Cl@ve o certificado (trae `handoff`), o la sesión de tramitar espera a la persona (identificarse, firmar, adjuntar) |
| 4 | `not_found` | Cita, norma, convocatoria, sesión o vigilancia inexistente |
| 5 | `rate_limited`, `blocked`, `upstream_unavailable` | 429, 403, página anti-bot o 5xx tras reintentos |
| 6 | `network`, `source_unavailable`, `browser_unavailable` | Sin red y sin caché; o no hay navegador, proveedor o sesión para tramitar (vuelve al `handoff`) |
| 7 | `source_changed` | La web cambió de forma (404 en URL conocida, HTML o JSON con forma inesperada). Mensaje con enlace a issue prellenada |
| 130 | | Interrumpido |

### 6.4 Objeto `handoff`

```json
"handoff": {
  "required": true,
  "level": "high",
  "methods": ["clave", "certificate"],
  "url": "https://sedeelectronica.alicante.es/...",
  "alternatives": [{"method": "certificate", "url": "..."}],
  "instructions": "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
  "clave_status": "ok | degraded | down | unknown",
  "checked_at": "..."
}
```

### 6.5 Skill embebida (`alicante skills`)

```markdown
---
name: alicante
description: Cita previa, trámites, edictos, normativa, oposiciones, plenos, contratos, subvenciones, tributos, plazos y movilidad del Ayuntamiento de Alicante con la CLI alicante.
---

# alicante

## Reglas
- Pide `--json` cuando parsees. Mira meta.retrieved_at y meta.stale antes de decir "ahora".
- Nunca reserves ni anules una cita sin el "sí" explícito de la persona en esta conversación. Enséñale antes fecha, hora, oficina y gestión.
- Nunca pidas ni guardes contraseñas, PIN de Cl@ve o certificados. Si sale `handoff`, pasa el enlace y las instrucciones tal cual.
- Al citar una norma, da su título, el artículo y la referencia de publicación (BOP número y fecha). Di que la versión oficial es la del boletín. No interpretes: cita.
- Si un edicto contiene datos de otras personas, no los repitas: resume y enlaza.
- Farmacias de guardia: di siempre la fecha del turno y la fuente, y recomienda llamar antes de ir. Si `meta.stale` es true o la fuente falla, no adivines: da el teléfono del Colegio de Farmacéuticos (965 123 123). Ante una emergencia, 112.
- ZBE: cita el artículo de la ordenanza; no digas "puedes entrar" o "no puedes".
- Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.
- Vivienda: lista requisitos con su cita, pero nunca concluyas si alguien cumple o tiene derecho; eso lo decide el Patronato o la Generalitat. Da siempre la fecha del estado de una promoción y su fuente. No pidas ingresos ni datos de la unidad de convivencia.
- Tramitar: pide permiso antes de empezar. La persona se identifica y firma ella misma; tú nunca escribes contraseñas, PIN ni códigos. Pide solo los datos de `plan.data`. Antes de cualquier `click` que presente, enseña la captura y lo que se va a enviar, y pasa `--confirm` solo tras su "sí". Si la fase es `outside`, para y pregunta. Al acabar, `close`.
- Si no tienes navegador o sale el código 6, da el `handoff`: siempre funciona.
- Código 7: la web del Ayuntamiento cambió. Díselo a la persona y no reintentes en bucle.
- Cita la fuente: "Datos del Ayuntamiento de Alicante" (o del boletín correspondiente).

## Recetas
- Primer hueco de padrón: `alicante appointments next <gestión> --json`
- ¿Qué dice la ordenanza sobre X?: `alicante regs search "X" --json` y luego `alicante regs show <id> --article <n>`
- Estado de una oposición: `alicante jobs show 2025/34 --json`
- Próximo pleno: `alicante council next --json`
- ¿Me afecta este edicto?: `alicante notices --grep "<expediente>" --json`
- Plazo desde una notificación: `alicante deadline --from <fecha> --days 10 --business --json`
- Buscar en todo: `alicante search "<texto>" --json`
- Farmacia de guardia ahora: `alicante pharmacies --now --json`
- ¿Dónde está hoy el ecopunto?: `alicante recycling ecopoints --date hoy --json`
- ¿Qué promociones de vivienda hay y en qué punto están?: `alicante housing promotions --json`
- Requisitos del programa de emancipación: `alicante housing requirements emancipacion-jovenes --json`
- ¿Qué natación hay para un niño de 5 años y cuándo se apunta?: `alicante sports swim --age 5 --json` y `alicante sports calendar --for menores --json`
- Plazos de un club para la próxima temporada: `alicante sports entities reservations --json`
- ¿Está abierta la pista de atletismo ahora?: `alicante sports track status --json` (si `open_now` es `null`, dilo y da el horario publicado)
- Certificado de empadronamiento con navegador: `alicante procedures do plan empadronamiento --browser cli --json`, después `start`, `status` cada 20-30 s hasta `form`, `fill`, `shot`, y `click ... --confirm` solo tras el sí
```

---

## 7. Configuración y almacenamiento

### 7.1 Rutas

XDG en Linux, equivalentes en macOS y Windows (igual que trafico-cli). Config TOML `0600`, escrituras atómicas.

### 7.2 Caché por fuente (valores iniciales; SPIKE los ajusta)

| Fuente | TTL |
|---|---|
| Servicios de cita, catálogo de trámites, índice de normativa | 24 h |
| Huecos de cita | 2 min (y nunca más de una consulta por gestión y día cada 2 min) |
| Edictos RSS | 15 min |
| Oposiciones | 1 h |
| Boletines, pleno, contratos, subvenciones | 6 h |
| Calendario fiscal, inhábiles | 7 días |
| Tiempos de bus, parkings, aire | 60 s |
| Farmacias de guardia | Hasta el próximo cambio de turno que indique la fuente, y nunca más de 6 h. Si la caché es de otro día, no se usa: se dice y se da el teléfono del COF |
| Ecopuntos, equipamientos, cortes de agua | 24 h, 24 h y 6 h |

### 7.3 Base local (SQLite, `modernc.org/sqlite`)

- `regulations`, `articles` con índice FTS5 para `regs search` (texto público, sin datos personales).
- `job_status_history` para el historial de estados que observamos.
- `watch_state` con identificador y hash de la última entrada vista. Nunca el contenido de edictos.
- `profiles` opcional para citas: cifrado no; se avisa de que vive en un fichero `0600` y se borra eliminando ese fichero o la entrada del perfil (no hay subcomando para ello).
- Sesiones de tramitar: **fuera de SQLite**. Un directorio temporal `0700` por sesión con la URL de conexión (`0600`), el perfil del navegador y las capturas. `close`, la caducidad o `alicante doctor --clean` lo borran entero. Nunca se guardan los datos que se rellenaron.

---

## 8. Arquitectura

### 8.1 Stack

| Pieza | Elección | Motivo |
|---|---|---|
| Lenguaje | **Go** (misma versión que trafico-cli) | Es tu esqueleto probado: cobra, salida, errores, config, watch, MCP y TUI ya existen y se copian. Los agentes copian el patrón existente (la capa de restricción más fuerte). Binario único y arranque rápido para MCP |
| CLI | `cobra` | |
| HTML | `golang.org/x/net/html` + selectores propios (o `goquery`, D-10) | |
| RSS | parser propio mínimo con `encoding/xml` y `charmap.ISO8859_1` | El RSS de la sede no es UTF-8 según alc-connect |
| PDF a texto | SPIKE-03 decide: Go puro (`ledongthuc/pdf` o similar) o `pdftotext` (poppler) opcional detectado en `doctor` | Los PDF municipales llevan un sello vertical de validación (CSV) que sale como letras sueltas: hay que limpiarlo |
| SQLite | `modernc.org/sqlite` con FTS5 | Sin CGO |
| MCP | `github.com/modelcontextprotocol/go-sdk` (misma versión que trafico-cli) | SDK oficial |
| TUI | Bubbletea + Lipgloss, con el banner y el menú de trafico-cli como base | |
| Banner | `tools/img2blocks.go` propio (escena geométrica → bloques de Unicode generados como código Go) | El binario no lleva decodificador de imágenes |
| Navegador (tramitar) | `github.com/chromedp/chromedp` (CDP en Go puro) | Sin Node ni Playwright: sigue siendo un binario. Habla con Chrome local, con cualquier CDP remoto y con Browserbase (que expone CDP). D-14 |
| Búsqueda difusa | Pliegue propio (mayúsculas, tildes, valenciano) + `sahilm/fuzzy` o equivalente para comandos; FTS5 para contenido | |
| Fechas | `time` con `time/tzdata` embebido | |
| Releases | GoReleaser, `install.sh`, Homebrew tap, Scoop | |

**Por qué no Python, aunque alc-connect lo use:** Python tiene mejores librerías de PDF, pero tú ya tienes en Go todo el andamiaje de contrato, vigilancias, MCP y TUI. El riesgo real del proyecto (extraer bien el texto de las ordenanzas) se acota en SPIKE-03 con una salida de emergencia (`pdftotext` opcional). Si SPIKE-03 sale mal en Go puro y `pdftotext` no te vale, se reabre D-03.

### 8.2 Capas

```
cli (cobra) ─┐
mcp ─────────┼─> app (casos de uso, la única puerta) ─> source/<id> (HTTP + parseo de UNA fuente)
tui ─────────┘          │                                    │
                        ├─> model, filter, deadline           └─> httpx (cliente común: UA, caché, reintentos, cortesía)
                        ├─> store (SQLite, FTS)
                        └─> watch (vigilancias y sinks)
```

- Cada `internal/source/<id>/` es el **único** paquete que conoce el formato de su fuente. Si el Ayuntamiento cambia una página, solo cambia ahí.
- `internal/httpx` es el **único** paquete que hace HTTP. Nadie más importa `net/http` (lo comprueba un test de arquitectura).
- `internal/app` es la única puerta para `cli`, `mcp` y `tui`.
- `internal/deadline` es puro (sin red, sin reloj implícito): recibe el calendario como dato.
- `internal/browser` es el **único** paquete que importa chromedp. `internal/tramitar` es la política (fases, campos prohibidos, botones) y es pura: recibe una página ya leída y decide; así sus reglas se prueban sin navegador.
- `internal/search` une el índice de comandos y los índices de contenido; no hace red.

### 8.3 Estructura del repositorio

```
alicante-cli/
├── AGENTS.md
├── CLAUDE.md                     una línea: @AGENTS.md
├── README.md                     aviso de no oficial, fuentes y atribución
├── LICENSE                       MIT
├── NOTICE                        solo si algún día se reutiliza código de terceros
├── CHANGELOG.md
├── go.mod                        module github.com/aam9063/alicante-cli
├── Makefile
├── .goreleaser.yaml
├── cmd/alicante/main.go
├── internal/
│   ├── cli/  mcp/  tui/
│   ├── app/
│   ├── httpx/
│   ├── source/
│   │   ├── cita/  sede/  edictos/  tramites/  normativa/  urbanismo/
│   │   ├── oposiciones/  pleno/  transparencia/  opendata/  tributos/  web/
│   │   ├── bop/  boe/  dogv/  placsp/  bdns/
│   │   └── gtfs/  movilidad/  aire/  playas/
│   ├── model/  filter/  deadline/  pdftext/  search/
│   ├── tramitar/                 política, fases y catalog/ (un fichero por trámite)
│   ├── browser/                  chromedp: local, cdp, browserbase
│   ├── store/  watch/  output/  errs/  config/
│   └── agentdocs/                SKILL.md y recetas embebidas
├── assets/banner/banner.png      dibujo propio (D-15)
├── tools/img2blocks.go           generador propio del arte del banner
├── schemas/
├── testdata/
│   └── <source>/                 capturas reales recortadas y anonimizadas
├── docs/
│   ├── ARRANQUE.md
│   ├── sources.md                resultado de los SPIKE: URL, formato, cabeceras, ejemplos
│   ├── legal.md                  gate H-01, una fila firmada por fuente
│   ├── feature-map.md            comando → fuente → código → cómo reproducir
│   ├── cli-spec.md
│   ├── mcp.md
│   └── adr/
├── odd/
│   ├── backlog.md
│   ├── tasks/
│   └── reviews/
├── evals/                        evals de la skill (AGENTS.md §7)
├── scripts/  (check.sh, require_review.sh, install.sh)
└── .github/workflows/ (ci.yml, release.yml)
```

---

## 9. MCP

`alicante mcp` arranca un servidor stdio. Herramientas **solo de lectura**:

`appointments_services`, `appointments_slots`, `appointments_next`, `appointment_show`, `procedures_search`, `procedure_show`, `access_link`, `notices_list`, `regs_list`, `regs_search`, `reg_show`, `regs_drafts`, `urban_regs_search`, `jobs_list`, `job_show`, `bulletin_list`, `council_next`, `council_show`, `contracts_list`, `grants_list`, `budget_show`, `taxes_calendar`, `holidays`, `deadline_compute`, `news`, `events`, `transit_arrivals` (Ola 6), `air`, `beaches`, `doctor`.

- `appointments_book` y `appointments_cancel` **no** existen en MCP en la v1 (D-05). El agente da el comando de CLI a la persona o lo ejecuta solo si su propio harness pide confirmación humana.
- `search` (buscador universal) es una herramienta más de lectura.
- **Tramitar en MCP, solo con `alicante mcp --allow-tramitar`** (D-16). Sin el flag, ninguna de estas herramientas se registra. Con él: `tramitar_plan`, `tramitar_status` y `tramitar_shot` (lectura); `tramitar_start`, `tramitar_fill` y `tramitar_click` marcadas `destructiveHint: true`. `tramitar_click` sobre un botón que presenta **no acepta un `confirm` del agente**: pide confirmación a la persona por *elicitation* de MCP, enseñando la captura y el resumen; si el cliente no soporta elicitation, devuelve `confirmation_required` y el agente tiene que pedirle a la persona que ejecute el `click --confirm` en la CLI. Las salvaguardas de 5.5 son las mismas en MCP.
- Transporte HTTP copiado de trafico-cli (loopback por defecto, token fuera de loopback). Con `--http`, `--allow-tramitar` exige además `--token`.
- Cada herramienta de lectura declara `readOnlyHint: true`. Un test recorre el registro y falla si, sin `--allow-tramitar`, aparece alguna herramienta mutante (`Mutating` flag, como en tus otros proyectos), y otro comprueba que con el flag solo aparecen las de tramitar y nunca las de cita.
- Resources: `alicante://regs/<id>` y `alicante://regs/<id>/articles/<n>` para que el agente cite texto exacto.
- Prompts: "¿qué dice la normativa sobre...?", "estado de mi oposición", "preparar una cita".
- MCP remoto por HTTP: desde MCP-03, copiado de trafico-cli (D-11).

---

## 10. Calidad y tests

| Nivel | Qué prueba | En CI |
|---|---|---|
| Unidad | Normalización de estados de oposición, parser de títulos de edicto (expediente), limpieza del sello CSV de los PDF, `deadline` | Sí |
| Parsers | Cada `source/<id>` contra capturas reales en `testdata/<id>/` | Sí |
| Contrato | Salida contra `schemas/` y golden files | Sí |
| Vigilancias | Dos capturas consecutivas dan exactamente los eventos esperados | Sí |
| Arquitectura | Solo `httpx` importa `net/http`; solo `source/*` importa `httpx`; `cli`, `mcp` y `tui` solo hablan con `app` | Sí |
| MCP | Sin `--allow-tramitar` ninguna herramienta mutante; con él, solo las de tramitar; `tramitar_click` que presenta pide elicitation; cada herramienta valida contra su esquema | Sí |
| Política de tramitar | `internal/tramitar`: tabla de casos por salvaguarda (campos prohibidos por tipo, nombre, etiqueta y `autocomplete`; botones de firma y de presentar en castellano y valenciano; dominios de identificación; fase `outside`) | Sí |
| Navegador | `internal/browser` contra una sede falsa en `httptest` (formulario, página de identificación simulada, firma, justificante) con Chrome headless; build tag `browser` | Job propio en ubuntu (los runners traen Chrome); no en macOS ni Windows |
| Terminal | Golden del índice y de la ayuda por grupo; test de que todo comando visible está en un grupo; golden de la salida legible por comando; TUI con teatest a tamaño fijo; banner sin color con `NO_COLOR` y ausente con `--json` o sin terminal | Sí |
| Punta a punta | Binario real, HOME temporal, `httptest` que sirve las capturas; códigos 3, 5, 6, 7 | Sí |
| En vivo | Una petición por fuente, validación de forma | Job `live`, solo a mano (`workflow_dispatch`); no bloquea PR ni abre issues |

Reglas:

- Test-first.
- Ningún test de PR toca la red.
- **Capturas anonimizadas.** Edictos y boletines tienen nombres y documentos de terceros: `make fixtures-scrub` los sustituye antes de versionar, y un test falla si encuentra patrones de DNI/NIE en `testdata/`.
- Cita previa: las capturas se toman solo de endpoints de consulta. Nunca se captura `crear-cita-previa` con datos reales; su test usa un servidor falso.
- Tramitar: ningún test usa la sede real ni Cl@ve. Las páginas de `bpm.alicante.es` que se guarden en `testdata/tramitar/` son las previas a identificarse o formularios vacíos guardados por el propietario en SPIKE-09, sin datos personales.
- `make check` = `gofmt`, `go vet`, `staticcheck`, `govulncheck`, tests, test de arquitectura, escáner de DNI en `testdata/`.

---

## 11. Flujo de trabajo: ODD con RDD en gentle-shell

Igual que trafico-cli (su `docs/ARRANQUE.md` §10), sin cambios de fondo:

- **ODD**: Authorize, Explore, Resolve uncertainty, Classify, Track, Implement, Close. Tareas grandes con `odd/tasks/<id>-<slug>.md` (plantilla de trafico §10.4) y copia en Engram.
- **RDD** activo: tras cada tarea, review gate con subagente de contexto limpio, solo lectura, otro modelo si es posible. Orden de revisión: corrección; P-03, P-07, P-10, P-11 y P-13 (escrituras, datos personales, identificación y firma, citas justas, salvaguardas de tramitar); P-04 y P-05 (fidelidad y referencia oficial); contrato y códigos; zonas horarias; tests; cortesía con el servidor. Informe en `odd/reviews/<id>.md`. Una ronda de correcciones; refactores grandes al backlog como `REF-<n>`.
- Delegación solo con motivo: escritores en paralelo sobre `source/<id>` distintos (superficies disjuntas por diseño), verificador independiente para CITA y WATCH.
- H-02 comprueba versiones de gentle-ai y gentle-shell antes de la Ola 1, porque cambian.

---

## 12. Git y CI

- Ramas: `main` (protegida, solo releases, solo humano) y `dev` (integración).
- Cada tarea nace de `dev` como `al/<id>-descripcion` o `fix/<descripcion>`. Rebase sobre `dev` antes del PR.
- El agente commitea, pushea, abre el PR contra `dev` y lo mergea con rebase cuando el CI está verde y el review gate tiene informe. La rama se borra al mergear.
- Nunca push ni merge a `main`.
- CI: copia de `trafico-cli/.github/workflows/ci.yml` (matriz ubuntu, macos, windows; `make check`; job `review-report` con `scripts/require_review.sh`; job `live`, solo a mano, con `ALICANTE_LIVE=1 go test -tags live ./...`). Prefijos de ID para el gate: `H|SPIKE|OPS|CORE|MODEL|SRC|CITA|SEDE|TRAMITA|FARMA|DIA|VIV|DEP|NORM|URB|OPO|PUB|PLENO|CONT|SUBV|TRIB|PLZ|MOV|ENV|WATCH|MCP|TUI|UX|AGENT|QA|REL|REF|CHORE`.

---

## 13. Gate legal (H-01)

`docs/legal.md` con una fila por fuente, mismo formato que el `legal.md` de iberdrola-cli: texto legal leído en origen y fecha, robots.txt, condiciones de reutilización, datos personales, decisión (go / go condicionado / no-go), condiciones, **firma del propietario**. Un agente puede preparar la tabla; no puede firmarla.

Puntos que H-01 tiene que mirar sí o sí:

| Fuente | Qué mirar |
|---|---|
| Todas las de `alicante.es` | Aviso legal y condiciones de reutilización del portal; robots.txt de cada subdominio; Ley 37/2007 de reutilización |
| SRC-CITA | Que reservar por API para uno mismo no contradiga las condiciones del servicio; límite de consultas; la resolución del Síndic de Greuges de 2025 sobre lo difícil que es conseguir cita en Alicante (argumento a favor de vigilancias que avisan y en contra de cualquier cosa que acapare huecos) |
| SRC-EDICTOS, EXT-BOP, EXT-BOE, EXT-DOGV | Datos personales en edictos de notificación: finalidad limitada de esa publicación (RGPD y LPAC art. 44). Por eso P-07: mostrar al vuelo, no indexar |
| SRC-MOV | Si los datos en tiempo real tienen licencia o condiciones; si la API es interna, no-go hasta que se publique o se pida permiso |
| EXT-GTFS-BUS, EXT-GTFS-TRAM | Condiciones de registro y token del NAP y de FGV; si permiten redistribuir el GTFS o solo descargarlo cada usuario |
| SRC-OPEN | Licencia por conjunto (hay ODbL, CC BY y sin especificar) |
| EXT-PLACSP, EXT-BDNS | Condiciones de reutilización de Hacienda e IGAE |
| EXT-FARMA | Aviso legal y condiciones de uso de la web del COF de Alicante y de `farmaceuticos.com`; si hay que pedir permiso para reutilizar el turno de guardias (es una corporación de derecho público, no el Ayuntamiento). Si es no-go, `pharmacies` se queda en enlace oficial + teléfono |
| EXT-AGUA | Condiciones de la web de Aguas de Alicante |
| SRC-GUIA | Condiciones del visor y de sus servicios de mapas |
| SRC-DEP-* | Condiciones de la plataforma `w2.alicante.es/ciudadano/` y de `deporte-escolar.alicante.es`; si las clasificaciones del Deporte Escolar (que incluyen menores y centros) se pueden reutilizar y con qué nivel de detalle. Por defecto: equipos y centros sí, nombres de menores nunca |
| SRC-PMVA, SRC-PROMO, EXT-GVA-VIV | Condiciones de las webs del Patronato y de la Generalitat. Datos socioeconómicos: `housing requirements` no recoge ni guarda ingresos, unidad de convivencia ni situación de la persona (P-07); solo enseña requisitos citados |
| Modo tramitar (SRC-BPM) | Condiciones de uso de la sede y de Cl@ve (identificación del interesado; actuar por otro solo con apoderamiento, Ley 39/2015 arts. 5 y 9); que la persona se identifica y firma ella misma; anti-bot de la sede |
| Modo tramitar con navegador remoto | RGPD: quien ofrezca el agente con un navegador en la nube es responsable o encargado del tratamiento (base jurídica, información a la persona, contrato con el proveedor, datos en la UE, grabación desactivada). Con `local` no hay tercero en medio. El README y `plan` lo explican antes de empezar |

---

## 14. Riesgos

| Riesgo | Mitigación |
|---|---|
| alc-connect ya cubre cita previa de Alicante | No competir ahí: igualar en la Ola 2 y ganar con normativa, empleo, publicaciones, MCP y vigilancias |
| La web del Ayuntamiento cambia (Drupal, PHP propio, app Angular) | Un paquete por fuente, código 7, capturas reales, job `live` a mano |
| Extracción de PDF mala (columnas, sello CSV, tablas fiscales) | SPIKE-03 con 10 normas reales y métrica de calidad; `pdftotext` opcional; texto marcado `extraction_quality` |
| Citar una norma derogada o una versión vieja | `regs sync` compara `sha256` y fecha; cada artículo lleva referencia BOP; aviso fijo de que manda el boletín |
| Agente que reserva citas sin permiso | Sin reserva en MCP, `--confirm` obligatorio, regla en la skill, test de herramientas mutantes |
| Acaparar citas o parecer un bot de reventa | P-11: avisos sin reserva automática, intervalos mínimos, User-Agent honesto |
| Fuga de datos personales (propios o de terceros) | P-07, perfiles `0600`, edictos no indexados, escáner de DNI en `testdata/` |
| Bloqueo por anti-bot (403/429) | Sin reintento, código 5, caché, una petición a la vez por host |
| Que se use como si fuera oficial | Aviso en README, `doctor` y cada `meta.attribution` |
| Datos de movilidad tras una API interna | H-01 decide; si es no-go, la Ola 6 se queda en GTFS estático y aire |
| Tramitar presenta algo que la persona no quería | `--confirm` obligatorio, captura previa, elicitation en MCP, una acción por comando |
| El agente escribe credenciales o firma por la persona | Imposible por código (P-13) y por tests; la skill lo repite |
| Navegador remoto ve datos de la sesión | `local` por defecto, Browserbase solo con opt-in explícito, región UE, grabación desactivada, aviso en `plan` |
| La sede cambia el formulario o el flujo de Cl@ve | Campos leídos en vivo, fase `outside`, catálogo con fecha del último recorrido real, `doctor` avisa si un trámite lleva más de 90 días sin recorrerse |
| Cl@ve falla para la sede (le pasó a Novelda en diciembre de 2026 según alc-connect) | `doctor` y `plan` comprueban el estado de Cl@ve y ofrecen certificado como alternativa |
| Farmacia de guardia equivocada o caducada (es salud) | Nunca se da una caché de otro día; la salida lleva siempre la fecha del turno, la fuente y el teléfono del COF para confirmar; en la skill, "si es urgente, llama a la farmacia antes de ir; ante una emergencia, 112"; prueba en vivo de esta fuente, que se lanza a mano |
| Bots que acaparan plazas en sorteos, cursos o pistas | P-11 extendido: avisos, nunca inscripción ni reserva automática; sin consultas a la plataforma con la sesión de la persona salvo una acción suya |
| Datos de menores en el Deporte Escolar | Solo equipos, centros y categorías; nunca nombres de deportistas, ni en caché ni en avisos |
| Precio o bonificación mal aplicados | Se citan los artículos de la ordenanza y se dice siempre que la bonificación exige empadronamiento y se solicita aparte |
| Una promoción aparece con un estado viejo o mal deducido | Cada estado lleva `status_date` y sus evidencias; si la última evidencia tiene más de 90 días, sale `stale` y se dice; nunca se anuncia "abierta la adjudicación" sin una fuente oficial que lo diga |
| `requirements` se lee como "cumples" o "no cumples" | Solo lista requisitos con su cita; la skill prohíbe concluir elegibilidad y remite al Patronato (965 206 329 / 965 206 364) |
| La ordenanza ZBE se lee como permiso | `zbe` cita artículo y BOP, no dice "puedes entrar"; enlaza la plataforma oficial |
| La terminal bonita estorba a los agentes | El banner y el color solo con terminal en los dos extremos; `--json` y tuberías nunca los ven; tests que lo fijan |

---

## 15. Backlog

Prefijos: H, SPIKE, OPS, CORE, MODEL, SRC, CITA, SEDE, TRAMITA, FARMA, DIA, VIV, DEP, NORM, URB, OPO, PUB, PLENO, CONT, SUBV, TRIB, PLZ, MOV, ENV, WATCH, MCP, TUI, UX, AGENT, QA, REL, REF.

### Ola 0: preparación (propietario + agentes en modo exploración, sin código de producto)

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| H-01 | Gate legal por fuente (sección 13) | | `docs/legal.md` con una fila por fuente de la sección 2 y su firma |
| H-02 | Comprobar gentle-ai, gentle-shell y modo review | | Notas en `docs/adr/0001-workflow.md` |
| H-03 | Crear repo desde el esqueleto de trafico-cli | | Repo `aam9063/alicante-cli` con `main` y `dev` |
| H-04 | Proteger `main` | H-03 | Regla activa |
| SPIKE-01 | Cita previa: confirmar cada endpoint [A], forma de las respuestas, colas restringidas, cómo se nombran gestiones, cabeceras, límites. **Solo consulta**: no crear citas reales | H-01 fila CITA | `docs/sources.md#cita` y capturas en `testdata/cita/` |
| SPIKE-02 | Sede: catálogo, ficha de trámite, inhábiles, carpeta ciudadana (solo la URL de entrada), RSS de edictos (codificación), noticias y agenda | H-01 | `docs/sources.md#sede` y capturas |
| SPIKE-03 | Normativa: recorrer todas las áreas de `/es/normativa/`, contar normas, bajar 10 PDF variados (fiscal con tablas, reglamento largo, urbanística escaneada si la hay) y medir la extracción en Go puro frente a `pdftotext` | H-01 | Informe con tasa de artículos bien partidos por PDF y decisión de D-03/D-10 |
| SPIKE-04 | Oposiciones y bolsas: lista completa, fichas, documentos, estados reales, cabeceras de sección incoherentes, organismos autónomos | H-01 | `docs/sources.md#empleo` y capturas |
| SPIKE-05 | Publicaciones: cómo listar por fecha y emisor el BOP de Alicante sin certificado; BOE sumario y búsqueda por emisor; DOGV por signatura; índice de sesiones del Pleno | H-01 | `docs/sources.md#publicaciones` |
| SPIKE-06 | Datos abiertos: API del portal (si es CKAN/DKAN), lista de conjuntos, licencias | H-01 | `docs/sources.md#opendata` |
| SPIKE-07 | Ciudad: backend de `movilidad.alicante.es`, GTFS de bus y TRAM (registro, token, licencia), RVVCCA, estado de banderas en playas | H-01 | `docs/sources.md#ciudad` y decisión go/no-go por fuente |
| SPIKE-08 | PLACSP y BDNS: identificar el órgano del Ayuntamiento y de sus organismos autónomos (DIR3 L01030149 y los de los OOAA) en los ficheros ATOM y en la API de BDNS | H-01 | `docs/sources.md#dinero-publico` |
| SPIKE-09 | Tramitador BPM: el propietario hace él mismo el certificado de empadronamiento con Cl@ve mientras un agente observa **solo** las páginas fuera de identificación (URL, dominios, estructura de campos y botones, firma, justificante). Repetir con certificado digital. Lista de candidatos para el catálogo | H-01 fila tramitar | `docs/sources.md#tramitar` con dominios, fases y textos de botones; formularios vacíos en `testdata/tramitar/` |
| SPIKE-10 | Navegador en Go: chromedp contra Chrome local, contra un CDP remoto y contra Browserbase (sesión, vista en directo, región UE, grabación apagada), y que la vista en directo funciona desde el móvil (teclado incluido, Cl@ve Móvil pide teclear) | | Informe y decisión de D-14 |
| SPIKE-12 | Farmacias de guardia: cómo publica el COF el turno (web, PDF mensual, calendario, API interna), si el buscador del Consejo General usa los mismos datos, cobertura de las zonas de Alicante (ciudad, Torrellano, El Altet, Arenales, Tabarca), cuándo cambia el turno | H-01 fila FARMA | `docs/sources.md#farmacias` y go/no-go |
| SPIKE-13 | Vida diaria: calendario de ecopuntos, equipamientos y horarios, Guía Urbana (servicios de mapas), callejero del portal de datos abiertos, cortes de Aguas de Alicante, fichas de grúa y objetos perdidos | H-01 | `docs/sources.md#vida-diaria` |
| SPIKE-14 | Vivienda: fichas y PDF del Patronato (censo, renovación, modificación, programas), bases genéricas del censo, cómo publica el Patronato las asignaciones y los acuerdos de su Consejo Rector, si EVha y el Registro de Vivienda tienen listados públicos de convocatorias por municipio, y cómo reconstruir el estado de cada promoción con evidencias | H-01 | `docs/sources.md#vivienda` con la lista inicial de promociones y sus evidencias |
| SPIKE-15 | Deportes: estructura de las páginas de actividades por temporada (y de sus PDF), ficha y protocolo del Estadio de Atletismo (horarios por periodo, cómo se anuncian cierres y competiciones, tipos de entrada y abono), calendario de la temporada, `deporte-escolar.alicante.es` (calendarios, clasificaciones, formato), la plataforma `w2.alicante.es/ciudadano/` (qué se ve sin entrar, cómo es la entrada, si hay disponibilidad pública de pistas) y la lista de trámites de entidades y subvenciones con sus fechas. El propietario entra con su cuenta si tiene una; el agente no ve la pantalla de entrada | H-01 | `docs/sources.md#deportes` y candidatos al catálogo de `tramitar` |
| SPIKE-11 | Banner: dibujar `assets/banner/banner.png` (D-15) y pasarlo por `img2blocks` a 44, 66 y 88 columnas | | Capturas en 80x24, 120x40 y 256 colores |

### Ola 1: núcleo

| ID | Tarea | Criterio de aceptación |
|---|---|---|
| OPS-01 | Esqueleto desde trafico-cli: módulo, Makefile, `check.sh`, CI, `require_review.sh` con los prefijos nuevos | `make check` verde en los tres SO |
| CORE-01 | Salida, sobre de error, códigos de 6.3, objeto `handoff` | Golden files por código |
| CORE-02 | Config TOML, XDG, escrituras atómicas, perfiles `0600` | Tests de permisos |
| CORE-03 | `httpx`: UA, caché por fuente, reintentos, sin reintento en 403/429/anti-bot, una petición por host | Tests con `httptest` |
| CORE-04 | Store SQLite con FTS5 y migraciones | Test de búsqueda con acentos y valenciano |
| MODEL-01 | Modelos de la sección 4 y JSON Schema | Validación en CI |
| UX-02 | Índice agrupado (grupos de cobra, plantilla de ayuda propia, `help TEMA`), `alicante` sin argumentos fuera de terminal | Golden del índice; test de comando visible sin grupo |
| UX-04 | Salida legible por defecto, `--json`, pie de fuente y frescura, ancho de terminal | Golden de texto y JSON por comando |
| QA-01 | Restricciones duras de AGENTS.md §5.1: test de arquitectura, escáner de DNI en `testdata/`, test de herramientas MCP mutantes, `check_legal.sh`, `check_feature_map.sh`, `lint_comments.sh` | Cada check falla con un caso malo a propósito |

### Ola 2: paridad con lo que ya existe (lo más usado)

| ID | Tarea |
|---|---|
| CITA-01 | `appointments services` y alias por palabras |
| CITA-02 | `days`, `slots`, `next` con filtros de mañana/tarde y `--before` |
| CITA-03 | `book` y `cancel` con simulación por defecto y `--confirm`; `show` |
| SEDE-01 | `notices` (RSS, codificación, expediente en título, `--grep`) |
| SEDE-02 | `holidays` y `holidays check` |
| SEDE-03 | `procedures search/show` con `handoff` |
| SEDE-04 | `access` y estado de Cl@ve en `doctor` |
| PUB-01 | `news` y `events` |
| UX-01 | Banner (SPIKE-11) y pantalla de inicio de la TUI con el índice |
| FARMA-01 | `pharmacies` (ahora, por fecha, por zona), con su prueba en vivo; si SPIKE-12 da no-go, enlace oficial + teléfono |
| UX-03 | Buscador universal (`search`, `/` en la TUI, herramienta MCP) sobre comandos y catálogo; se amplía solo con cada índice nuevo |
| TUI-01 | Pantallas por grupo y detalle de cita y trámite |

### Ola 2B: tramitar (paridad con alc-connect, con salvaguardas como tests)

| ID | Tarea |
|---|---|
| TRAMITA-01 | `internal/tramitar`: política y fases, puras, con su tabla de tests (P-13) |
| TRAMITA-02 | `internal/browser` con chromedp: `local` y `cdp` |
| TRAMITA-03 | `procedures do list/plan` con `--browser none\|agent\|cli` |
| TRAMITA-04 | `start/status/fill/click/shot/close`, sesiones `0700`, caducidad |
| TRAMITA-05 | Catálogo: certificado de empadronamiento (piloto, tras SPIKE-09) |
| TRAMITA-06 | Proveedor `browserbase` con vista en directo (tras SPIKE-10 y H-01) |
| TRAMITA-07 | TUI: vista de sesión de tramitar |
| TRAMITA-08 | Más trámites del catálogo, uno por PR, cada uno recorrido de verdad |

### Ola 3: normativa (la diferencia principal)

| ID | Tarea |
|---|---|
| NORM-01 | `regs list` desde todas las áreas, con tipo, subtipo y referencia BOP |
| NORM-02 | `pdftext` con limpieza del sello CSV y partición por artículos |
| NORM-03 | `regs sync` incremental y `regs show [--article]` |
| NORM-04 | `regs search` con FTS y fragmentos |
| NORM-05 | `regs drafts` (consultas públicas, exposición pública, aprobaciones) |
| URB-01 | Normativa urbanística y criterios de interpretación |
| PLZ-01 | `deadline` reutilizando el motor de tramites-cli con el calendario de Alicante (D-08) |

### Ola 4: empleo público y publicaciones

| ID | Tarea |
|---|---|
| OPO-01 | `jobs list` con filtros y normalización de estados |
| OPO-02 | `jobs show` con documentos e historial observado |
| OPO-03 | `jobs pools` |
| OPO-04 | Cruce con edictos, BOP, BOE y DOGV para cada convocatoria |
| PUB-02 | `bulletin bop` |
| PUB-03 | `bulletin boe` (sumario filtrado por emisor) |
| PUB-04 | `bulletin dogv` |
| PLENO-01 | `council sessions/show/next` con orden del día desde el PDF |

### Ola 5: dinero público

| ID | Tarea |
|---|---|
| CONT-01 | `contracts` desde la sindicación ATOM de PLACSP |
| SUBV-01 | `grants` desde BDNS |
| TRIB-01 | `taxes calendar` |
| TRIB-02 | `budget` (presupuesto, modificaciones, liquidación) |
| SRC-01 | `data list/get` del portal de datos abiertos |

### Ola 5B: vivienda

| ID | Tarea |
|---|---|
| VIV-01 | `housing programs` y `housing requirements` (requisitos citados de las bases; sin decidir elegibilidad) |
| VIV-02 | `housing census` (handoff y recordatorio de renovación) |
| VIV-03 | `housing promotions` con estados y evidencias, alimentado por noticias, Patronato, PLACSP y boletines |
| VIV-04 | `housing calls` (Bono Alquiler Joven, EVha, Plan Vive) cruzado con BDNS y DOGV |
| VIV-05 | Vigilancias `housing-promo`, `housing-call` y `housing-renewal` |
| VIV-06 | Catálogo de `tramitar`: inscripción y renovación en el censo, tras recorrerlo el propietario (SPIKE-09) |

### Ola 5C: deportes

| ID | Tarea |
|---|---|
| DEP-01 | `sports calendar` (todas las ventanas de la temporada, para personas, menores y entidades) |
| DEP-02 | `sports courses` y `sports swim` (catálogo por edad, familia, instalación y nivel) |
| DEP-03 | `sports facilities` y `sports account` |
| DEP-04 | `sports prices` y `sports refund` (ordenanza y reglamento citados) |
| DEP-09 | `sports track` (abierta ahora, horarios por periodo, cierres, acceso, abonos y protocolo) y vigilancia `track` |
| DEP-05 | `sports school` (calendarios, horarios, clasificaciones, normativa) |
| DEP-06 | `sports entities` (reservas de temporada, eventos, campus, subvenciones con requisitos y documentos) |
| DEP-07 | Vigilancias `sports-window`, `sports-course`, `sports-grant`, `sports-school` |
| DEP-08 | Catálogo de `tramitar`: reserva de pádel o vóley playa e inscripción en un curso en la plataforma, tras SPIKE-15 y con la entrada tratada como identificación |

### Ola 6: ciudad (solo lo que H-01 apruebe)

| ID | Tarea |
|---|---|
| MOV-01 | Bus: paradas y horarios desde GTFS |
| MOV-02 | TRAM: paradas y próximos desde GTFS |
| MOV-03 | Tiempos reales y parkings (si SPIKE-07 y H-01 dan go) |
| ENV-01 | `air` (estaciones municipales y RVVCCA) |
| ENV-02 | `beaches` |
| ENV-03 | `report-issue` (solo canales) |

### Ola 6B: vida diaria

| ID | Tarea |
|---|---|
| DIA-01 | `recycling` (ecopuntos por fecha y barrio, ecoparques, enseres por handoff) |
| DIA-02 | `places` (equipamientos con horario y "abierto ahora", excepciones por festivo y verano) |
| DIA-03 | `street` (callejero oficial) |
| DIA-04 | `water outages` |
| DIA-05 | `zbe` (artículos de la ordenanza + FAQ + handoff a la plataforma) |
| DIA-06 | `towing` y `lost-found` (fichas y tasas; vigilancia `service-online`) |

### Ola 7: vigilancias

| ID | Tarea |
|---|---|
| WATCH-01 | Motor y sinks copiados de trafico-cli |
| WATCH-02 | Tipos de la tabla 5.3 (incluidos `ecopoint`, `water`, `taxes` y `service-online`), con intervalos mínimos y P-07 en el contenido del aviso |

### Ola 8: agentes y publicación

| ID | Tarea |
|---|---|
| MCP-01 | Servidor stdio con las herramientas de la sección 9 |
| MCP-02 | Resources de normativa y prompts |
| MCP-03 | Transporte HTTP (copia de trafico-cli) |
| MCP-04 | `--allow-tramitar` con elicitation para presentar |
| TUI-02 | Detalle de norma con navegación por artículos y de oposición con historial |
| TUI-03 | Buscador de la TUI sobre todos los índices |
| AGENT-01 | SKILL.md, recetas, `skills` y evals (`evals/`, AGENTS.md §7) |
| TUI-01 | TUI: cita, normativa, oposiciones, edictos |
| REL-01 | GoReleaser, `install.sh`, Homebrew, Scoop, README con capturas |

**Ruta corta para salir antes:** si tienes prisa por publicar, la v0.1 pública es Ola 1 + Ola 2 (con banner, índice y buscador) + NORM-01..04 + OPO-01..02 + MCP-01. La v0.2 añade la Ola 2B (tramitar con empadronamiento). La v0.1 ya enseña lo que alc-connect no tiene; la v0.2 iguala lo que sí tiene, con mejor terminal y MCP.

---

## 16. Decisiones abiertas

| ID | Decisión | Recomendación |
|---|---|---|
| D-01 | Comandos en inglés o español | Inglés con alias en español, como trafico-cli; salida en español |
| D-02 | Nombre del binario y del repo | `alicante` y `aam9063/alicante-cli` (alternativa: `alacant`) |
| D-03 | Lenguaje | Go (8.1). Se reabre solo si SPIKE-03 sale mal |
| D-04 | Licencia | MIT |
| D-05 | ¿Reservar cita desde MCP? | No en la v1 |
| D-06 | ¿Guardar perfiles para citas? | Sí, opcional, `0600`, borrable |
| D-07 | ¿Modo tramitar con navegador? | **Sí (decidido el 10-12-2026)**, Ola 2B, con las salvaguardas de 5.5 como código |
| D-08 | Motor de plazos | Extraer `internal/plazos` de tramites-cli a un módulo Go compartido y usarlo aquí |
| D-09 | ¿Salida en valenciano? | `--lang va` en la v1.1; la web municipal ya tiene versión `/va/` |
| D-10 | Parser HTML | `x/net/html` + helpers; `goquery` si SPIKE-02 lo justifica |
| D-11 | MCP remoto | Sí, copiando el transporte HTTP de trafico-cli (MCP-03) |
| D-12 | ¿Ampliar a otros municipios? | No. El foco en Alicante es la ventaja frente a alc-connect |
| D-13 | Modelo del implementador y del revisor | Distintos; decidir con la tasa de hallazgos aceptados (como D-04 de trafico-cli) |
| D-14 | Motor de navegador | chromedp (Go puro, un binario). Alternativa: `playwright-go`, que necesita descargar su driver y navegadores; solo si SPIKE-10 encuentra algo que chromedp no hace |
| D-15 | Motivo del banner | Mosaico de la Explanada a todo el ancho, dibujo propio. Distinto del de alc-connect |
| D-16 | ¿Tramitar en MCP? | Solo con `--allow-tramitar` y elicitation para presentar; nunca por defecto |
| D-17 | Nombre del subcomando | `procedures do` con alias `tramitar` (alternativa: `tramitar` como comando de primer nivel en inglés `file`) |
| D-18 | ¿Farmacias de guardia aunque no sean del Ayuntamiento? | Sí, por uso diario, con fila legal propia (EXT-FARMA) y salvaguardas de frescura; si no hay go, enlace y teléfono |
| D-19 | ¿Solicitar recogida de enseres o avisar de incidencias desde la CLI? | No: son escrituras en canales de la concesionaria o del SAIC. Handoff con enlace, WhatsApp y teléfono |
| D-20 | ¿Comprobador de requisitos de vivienda ("¿cumplo?")? | No: solo lista de requisitos citados. Decidir elegibilidad con datos socioeconómicos de la persona es asesoramiento y tratamiento de datos sensibles |
| D-21 | ¿Reservar pistas e inscribir en cursos desde la CLI? | Solo con `tramitar` y el navegador: la persona entra en su cuenta y paga; la CLI rellena y pulsa "reservar" o "inscribir" con `--confirm`. Sin API pública no se automatiza más |
| D-22 | ¿Nombres de deportistas del Deporte Escolar? | No: equipos, centros y categorías |

---

## 17. Prompt de arranque para gentle-shell

```
Lee docs/ARRANQUE.md, docs/sources.md, docs/legal.md y AGENTS.md.
Trabajamos con ODD (Authorize, Explore, Resolve uncertainty, Classify,
Track, Implement, Close) y RDD activo. Test-first.

Autorizo la Ola 1 (sección 15). Solo las fuentes con fila firmada en
docs/legal.md pueden aparecer en código.

Orden:
1. OPS-01.
2. Cuando cierre, en paralelo si las superficies son disjuntas:
   CORE-01, CORE-02 y CORE-03.
3. Después: CORE-04, MODEL-01, UX-02, UX-04 y QA-01.

Reglas:
- Si la tarea es grande, odd/tasks/<id>-<slug>.md con la plantilla de
  trafico-cli §10.4 antes de escribir código.
- make check en verde y review gate (sección 11) antes de cerrar.
- Ningún test de PR toca la red. Las capturas de testdata/ están
  anonimizadas.
- Rama al/<id>-descripcion desde dev, rebase, PR contra dev, merge con
  rebase con CI verde. Nunca main.
- Para y pregunta ante cualquier punto de "Cuándo parar y preguntar"
  de AGENTS.md.

Al terminar cada tarea: qué cambió, cómo lo verificaste y qué dijo la
review, en tres líneas.
```

---

## 18. Fuentes consultadas (9 y 10 de diciembre de 2026)

- alc-connect: README, README del módulo de Alicante, `docs/tramitar.md` y árbol del repo en el commit `02702c8` (8-12-2026), clonado en lectura.
- trafico-cli en `main` el 10-12-2026 (merge del PR #91): `cmd/trafico/main.go`, `internal/cli/root.go`, `internal/tui/{tui,banner,views}.go`, `tools/img2blocks.go`, README (Terminal UI, MCP por HTTP).
- chromedp: `https://github.com/chromedp/chromedp`
- Farmacias de guardia: `https://www.farmaceuticos.com/farmacias-de-guardia/alicante/`, ficha del COF de Alicante en el Consejo General, `https://www.cofalicante.com`
- Ecoparque y ecopuntos, limpieza y enseres, ZBE (FAQ y ordenanza), grúa y depósito (fichas de trámite), objetos perdidos, bibliotecas, instalaciones deportivas: páginas de `www.alicante.es` consultadas el 10-12-2026
- Aguas de Alicante: compromisos de servicio (cortes programados publicados en su web)
- Estadio de Atletismo Joaquín Villar: ficha de equipamiento, protocolo de uso (PDF de enero de 2026, vigente desde el 1-4-2026), aviso de reajustes desde el 13-7-2026, horarios de julio y agosto de 2026, noticias de la renovación de la pista y del alumbrado
- Deportes: "Actividades deportivas municipales" (temporada 2026-2027 y verano 2026), "Gestiones online para ciudadanos", alta como usuario registrado, preguntas frecuentes, Programa de Actividad Acuática Adaptada 2026-2027, instalaciones y Zona Deportiva de la Playa de San Juan, trámites de la Concejalía de Deportes (reservas de temporada, campus, eventos, Deporte Escolar, subvenciones 2026), protocolo del Estadio de Atletismo Joaquín Villar, `deporte-escolar.alicante.es`
- Vivienda: fichas del censo de demandantes del Patronato Municipal de la Vivienda, "Alquiler de viviendas sociales", noticias de la Concejalía de Vivienda de 2026 (El Portón, San Gabriel, calle Ceuta, Plan Vive en Rabasa, Bono Alquiler Joven, PGE con nueve parcelas para 1.300 viviendas de alquiler social), Decreto 106/2021 del Registro de Vivienda de la Comunitat Valenciana
- Tablón de edictos, RSS de la sede: `https://sedeelectronica.alicante.es/rss/rss20/edictos.rss`
- Oposiciones: `https://w3.alicante.es/rrhh/oposiciones/` y `https://www.alicante.es/es/contenidos/oposiciones`
- Normativa municipal por áreas: `https://www.alicante.es/es/normativa/el-ayuntamiento`, `/hacienda`, `/medio-ambiente`, `/seguridad-ciudadana`, `/servicios-sociales`, `/cultura-y-ocio`, `/comercio-consumo-sanidad`, `/la-ciudad`
- Normativa urbanística: `https://www.alicante.es/es/contenidos/normativa-urbanistica-municipal`
- Portal de gobierno abierto: `https://www.alicante.es/es/gobierno-abierto`
- Datos abiertos: `https://datosabiertos.alicante.es`
- Orden del día de plenos de 2026 en `https://www.alicante.es/sites/default/files/documentos/...`
- Calendario del contribuyente: `https://www.alicante.es/es/contenidos/calendario-del-contribuyente`
- Avisos de incidencias: `https://www.alicante.es/es/node/8136`
- Alicante se mueve: `https://movilidad.alicante.es` (noticias municipales sobre la plataforma)
- Calidad del aire: `https://www.alicante.es/es/contenidos/calidad-del-aire`, `https://rvvcca.pica.gva.es`
- Playas con bandera azul 2026: `https://www.alicante.es/es/node/956`
- Calendario laboral 2026 de Alicante: `https://www.alicante.es/es/node/46905`
- PLACSP, datos abiertos de licitaciones: página de Hacienda y ficha en datos.gob.es
- BDNS: ficha en datos.gob.es (API REST JSON)
- GTFS: Mobility Database (Vectalia, FGV) y Transitland
- MCP Go SDK: `https://github.com/modelcontextprotocol/go-sdk`
- Síndic de Greuges, resolución sobre cita previa del Ayuntamiento de Alicante (expediente 2025/03632)
- trafico-cli (`docs/ARRANQUE.md`, `AGENTS.md`, CI) como plantilla de proceso y esqueleto
