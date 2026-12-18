# SPIKE-15 · Fuentes de deportes

Lectura en origen del **2026-12-15**. Dos superficies distintas:

- `www.alicante.es` (Concejalía de Deportes): **26 peticiones** anónimas, una por
  recurso, 10 s entre peticiones (`robots.txt`: `Crawl-delay: 10`), ninguna 403 ni
  429 ni anti-bot; un 301 de slug. Tamaños medidos con `curl -w`.
- `deporte-escolar.alicante.es`: **parada por 429** (ver §7).
- `w2.alicante.es/ciudadano/`: **sin respuesta observable** — fetch fallido, estado
  desconocido (ver §8). No se insistió.

El registro de las 26 peticiones a `www.alicante.es` (URL, estado y bytes) está en §9.
Las capturas en crudo se tomaron en un directorio de trabajo y **no se versionan en
este PR**: cada tarea de la ola guardará las suyas, anonimizadas, en
`testdata/<fuente>/` con su ficha de captura.

Lo que sigue es lo que publican las páginas, no una interpretación.

**Alcance que fija el dueño (2026-12-15, verbatim):** «no quiero ningun nombre de
ninguna persona sea menor o adulto. Solo quiero calendario de apertura y cierre de
instalaciones, y para poder tramitar reserva de las mismas. Y claro direccion de
cada instalacion y calendario de actividades y competiciones deportivas en la
ciudad de alicante».

Consecuencias: la ola 5C se ordena alrededor de **instalaciones (dirección,
apertura/cierre, reserva)** y **calendario de actividades y competiciones**; ningún
nombre de persona entra en ningún paquete, ni de menores ni de adultos.

## 1. SRC-DEP-WEB — actividades y calendario de la temporada

- **Slug canónico:** `/es/contenidos/actividades-deportivas-municipales` responde
  **301** (cuerpo vacío): el vigente es
  `https://www.alicante.es/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas`
  — **200, 25 401 B**, `node-type-contenidos`, `og:updated_time`
  2026-11-16.
- **Publica** en el propio HTML: requisitos (alta como usuario registrado), catálogo
  por edades en prosa (acuáticos desde 12 meses; sala desde 16; mayores en activo
  desde 63), **las ventanas de la temporada** y **18 ficheros PDF** (algunos con
  sufijos de versión `_1`/`_2`/`_3`/`_5`, que es la razón de que 9 programas den 18
  enlaces: normas de acceso a sala y libre ×4, piscinas ×2, piscina Babel ×2, y el
  resto de uno en uno).
- **Ventanas capturadas (texto de la página, invierno 2026-2027):** preinscripción
  online 17-8 → 17-9-2026; sorteo 21-9-2026 (primer número 5.226); pago 21 → 24-9;
  vacantes online desde 29-9 (adultos) y 1-10-2026 (menores), 9:00. Verano 2026:
  matriculación directa desde 25-5-2026.
- **PDF (patrón `/sites/default/files/documentos/<YYYYMM>/<nombre>[_<n>].pdf`):**
  descripciones acuáticas y físicas (202503), plazo de matriculación 1º cuatrimestre
  2026-2027 (202405), calendario-precios-apertura de gradas 1º cuatrimestre (202406),
  actividades piscina Tossal y Babel (202503), actividades físicas sala/aire libre
  (202503), normas de acceso (202410), condiciones generales (202409),
  preguntas frecuentes (202409) e información de verano (202604).
  **Los sufijos de versión (`_1`, `_2`, `_5`) y la carpeta `<YYYYMM>` cambian cada
  temporada: la vigilancia sigue la página, nunca una URL de PDF.**
- **PDF de verano verificado:** `…/202604/actividades_deportivas_verano_2026_1.pdf`,
  1 página con capa de texto (maqueta de cartel: los datos salen desordenados;
  precios 52,20 € aquagym, 43,50 € natación menores, 18,80 € GAP).
- **Defecto de la fuente:** la página publica un enlace roto a un fichero local
  (`href="http://file:///C:/Users/<usuario>/Downloads/normas_de_acceso_sala_y_libre.pdf"`,
  redactado el nombre de usuario). No se sigue ni se sirve; ese mismo documento se
  enlaza bien en su URL de `sites/default/files`.
- **No publica:** plazas ni cupos (no aparecen en la página; lo probable es que
  estén dentro de `w2`, tras login, pero eso no se observó), catálogo en JSON, un PDF
  único por temporada.

## 2. SRC-DEP-PISTA — Estadio de Atletismo «Joaquín Villar»

- **Ficha de equipamiento:**
  `https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar` —
  **200, 25 196 B**, `node-type-equipamientos`, `og:updated_time` 2026-07-04.
- **Protocolo de uso (PDF):**
  `…/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf`
  — **200, 366 574 B**, `application/pdf`, **7 páginas con capa de texto** (título
  «PROTOCOLO DE USO DEL ESTADIO DE ATLETISMO JOAQUÍN VILLAR A PARTIR DEL 1 DE ABRIL
  DE 2026»). La fila legal que decía «el PDF del protocolo no se pudo abrir» queda
  resuelta: se lee.
- **Publica (protocolo):** usos y usuarios (prioridad a federados de atletismo y
  triatlón; entidades inscritas; prohibidas las clases particulares); registro de
  usuarios con **10 puntos de tramitación presenciales**; **las entidades no usan la
  plataforma online** (compran por correo con liquidación); tarifa de entrada
  **2,35 €** (un uso); **abonos 5/10/20/30 usos: 9,60 / 18,15 / 33,40 / 48,65 €**,
  caducidad **9 meses**; bonificaciones **50 %** (empadronados <26 y >63, discapacidad
  ≥33 %, familias numerosas) y **100 %** (élite/GVA, Alto Nivel/CSD, Plan ADO,
  licencia por club de la ciudad); orden de calles y normas de pista y de gimnasio
  (≥16 años, toalla, 2 h).
- **Página `contenidos` de la pista:** `https://www.alicante.es/es/contenidos/pista-atletismo`
  — **200, 20 747 B**, `node-type-contenidos`, `og:updated_time` 2025-05-20. Es
  **corta**: apunta a la ficha, al reglamento, a la ordenanza, al alta de usuario y a
  la ordenanza de precios. **No** lleva horario propio.
- **Ficha (horario general):** 1-oct → 15-jun (L-D 8:15–14:15; L-J 15:30–17:15 y
  18:45–21:45; V 15:30–21:45) y un **aviso de reajuste desde el 13-7-2026**
  (identificación a la entrada; gimnasio: grupos >8 con autorización previa, máx. 16
  por grupo, aforo 24, sin mochilas).
- **No publica:** horario de verano en la ficha (el protocolo dice que «podrán sufrir
  variaciones»), `open_now`, disponibilidad de calles por franja, ni un calendario de
  cierres por competición (los eventos salen en §5).

## 3. Las instalaciones: la Guía de Equipamientos Deportivos (lo que pidió el dueño)

- **Índice por tipo:** `https://www.alicante.es/es/contenidos/instalaciones-deportivas-municipales`
  — **200, 21 782 B**, `node-type-contenidos`, `og:updated_time` 2025-07-01. Agrupa:
  Pabellones/Polideportivos/Campos, Piscinas Deportivas, Pista de Atletismo, Pistas de
  Pádel y Zona Deportiva de la Playa de San Juan.
- **Sub-páginas por tipo (todas 200, `node-type-contenidos`):**
  `…/contenidos/pabellones-polideportivos-y-campos-futbol` (22 100 B),
  `…/contenidos/piscinas-deportivas-municipales` (22 445 B),
  `…/contenidos/zona-deportiva-playa-san-juan` (21 656 B), `…/contenidos/pista-atletismo`.
  Cada una enlaza a las fichas y describe el **procedimiento de reserva** (alta previa
  como usuario registrado; personas usuarias por `w2`; entidades por la sede).
- **La guía:** `https://www.alicante.es/es/equipamientos/deportes` — **200, 24 486 B**
  — enlaza **27 fichas** `/es/equipamientos/<slug>` (28 enlaces, uno es la guía a sí
  misma): 2 piscinas municipales, el complejo Monte Tossal, 10 polideportivos,
  4 pabellones, 3 campos de fútbol, 2 ciudades deportivas, el centro de
  tecnificación, el estadio de atletismo, la zona deportiva de la playa y las
  2 oficinas (central y de atención al público). **Es el inventario que el portal no
  publica en `/es/equipamientos`.**
- **Forma de cada ficha (`node-type-equipamientos`):** `field-name-field-equipamiento-horario`,
  `field-equipamiento-tipo`, `field-equipamiento-descripcion`,
  `field-equipamiento-masinfo`, `field-contacto`, `field-contacto-email`, y la
  ubicación desglosada: `field-ubicacion-tipocalle`, `-calle`, `-numero`,
  `-codigo-postal`, `-geolocalizacion`, `-guia-urbana`, `-telefono`.
  Ejemplo (Monte Tossal): Foguerer Romeu Zarandieta 2, 03005.
- **Horarios de apertura y cierre:** no están en la ficha de las piscinas; el campo
  `field-equipamiento-horario` remite a la noticia
  `https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4`
  — **200, 19 940 B**, `node-type-noticias`, cuerpo en
  `field-name-field-noticia-contenido`: horario por piscina, con **fecha de entrada en
  vigor** por instalación («a partir del 7 de septiembre» en Luis Asensi; «a partir
  del 28 de septiembre» en Vía Parque) y estados como «PISCINA EXTERIOR: CERRADA al
  baño libre». **Es una noticia, no un campo**: para el calendario de apertura y
  cierre hay que modelar la variante de temporada y la fecha de entrada en vigor, y
  la vigilancia debe mirar esta página (la URL lleva sufijo `-4`, o sea que cambia).
- La noticia y las fichas traen teléfono y correo institucionales. Las capturas en
  crudo no se versionan aquí; cuando una tarea las guarde en `testdata/<fuente>/`,
  esos dos datos van con los tokens de `scripts/scan_pii.sh`
  (`[[TELEFONO_OCULTO]]`/`[[CORREO_OCULTO]]`), como el resto de capturas del repo.
- **No publica:** un calendario de apertura/cierre estructurado (solo notas por
  noticia), ni disponibilidad de pistas (va dentro de `w2`).

## 4. Plazos de la temporada: trámites y subvenciones (SRC-DEP-ENT / SRC-DEP-SUBV)

- **Hub de trámites:** `https://www.alicante.es/es/tramites/deportes` — **200, 22 986 B**.
  Es un **Views de 30 filas** con `views-field-title`, `views-field-field-tramite-plazo`
  y `views-field-field-tramite-canal`: **el plazo va emparejado al título en la misma
  fila**, sin heurística. Pares capturados (texto literal de la fila):
  - Inscripción de equipos del Deporte Escolar Municipal → **De 14 Sep 2026 hasta 19 Dic 2026**
    (el ARRANQUE §2 cita 14-9 → 20-10-2026: **discrepancia a reconciliar** leyendo la
    ficha; se anota, no se decide aquí).
  - Reservas de temporada 2026 en pistas del Área Deportiva de la Playa de San Juan
    (entidades) → **De 10 Mar 2026 hasta 24 Mar 2026**.
  - Reservas para campus deportivos en Instalaciones Municipales → **De 18 Feb 2026
    hasta 10 Mar 2026**.
  - Reservas de temporada 2026-2027 (pabellones, polideportivos, campos y piscinas;
    entidades) → fila presente, plazo no extraído en esta pasada.
  - Subvenciones Deporte Federado 2026 – Requerimiento justificación → **De 2 Dic 2026
    hasta 23 Dic 2026**.
  - Sin plazo en la fila: gestiones online para ciudadanos, bonificaciones por
    razones médicas, devolución por baja, organización de eventos, alta de usuario,
    facturas FACe y las resoluciones de subvenciones 2026 (Élite, Cheste, Alto Nivel,
    Deporte Escolar, Deportes Náuticos, Escuelas Deportivas, Transporte, Turismo
    Deportivo).
- **Hub de subvenciones:** `…/es/contenidos/subvenciones-ambito-del-deporte` — **200,
  20 959 B**, `node-type-contenidos`, `og:updated_time` 2026-12-01.
- **Bases de reservas 2026-2027 (PDF):**
  `…/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf`
  — **200, 246 345 B**, `application/pdf`, con capa de texto (empieza por «BASES PARA
  EL REGISTRO DEL TRÁMITE DE SOLICITUD DE RESERVAS DE TEMPORADA, PARA ENTIDADES EN
  INSTALACIONES DEPORTIVAS MUNICIPALES DE ALICANTE, TEMPORADA 2026-2027»).
- **No publican:** estado de la solicitud de una entidad, adjudicaciones por
  instalación ni listado de resoluciones en el hub (las resoluciones están en fichas).

## 5. Competiciones y eventos en la ciudad

- **Calendario anual de eventos deportivos:**
  `https://www.alicante.es/es/contenidos/calendario-anual-eventos-deportivos` — **200,
  20 935 B**, `node-type-contenidos`, `og:updated_time` 2026-11-04. Prosa (plan anual,
  «documentos vivos» que pueden variar) y enlaces a los dos calendarios vigentes y al
  trámite para organizar eventos.
- **Calendario vigente:**
  `https://www.alicante.es/es/contenidos/eventos-deportivos-2026` — **200, 21 534 B**
  (y `…/eventos-deportivos-2027` — **200, 21 896 B**). Estructura HTML: encabezado por
  mes (NOVIEMBRE), y por evento el día, el nombre, una descripción y la instalación
  (p. ej. «22 · Carrera de las ciudades contra el Cáncer de Páncreas · … con meta en el
  estadio Municipal de Atletismo "Joaquín Villar"»).
- **No publica:** fechas de competiciones escolares (`deporte-escolar.alicante.es`,
  §7), ni un feed.

## 6. SRC-DEP-NORMA — ordenanza y reglamento

- **Índice:** `https://www.alicante.es/es/normativa/deportes` — **200, 18 638 B**:
  reglamento de uso, ordenanza de precios públicos, ordenanza de escuelas deportivas,
  reglamento del Consejo Local de Deportes y tarjeta ciudadana.
- **Ordenanza de precios:**
  `…/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales` —
  **200, 20 266 B**, `node-type-normativa`, `og:updated_time` 2016-02-03; PDF
  `…/documentos/normativa-municipal/precio-publico-utilizacion-instalaciones-deportivas-municipales/ppinstadep.pdf`.
- **Reglamento de uso:**
  `…/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante`
  — **200, 19 381 B**, `node-type-normativa`, `og:updated_time` 2022-01-21; PDF
  `…/documentos/202201/reglamento-instal-deport-municip.pdf`.
- **El número de BOP no está en el HTML de las fichas**: la fila de ARRANQUE cita
  BOP nº 244 de 24-12-2021 para el reglamento; se confirma en el PDF, no aquí.

## 7. SRC-DEP-ESC — Deporte Escolar (bloqueado por 429)

- **Plataforma: no es del Ayuntamiento.** `deporte-escolar.alicante.es` es un SaaS de
  terceros (**Clupik**, antes Levrade/MiLeyenda): pie «Powered by Clupik», assets en
  `cdn.leverade.com`, login de gestores por OAuth contra `clupik.pro`, apps oficiales
  de Levrade. Las modificaciones de partido van por **Google Forms** externo.
- **Peticiones:** `/` → redirige a `/en/` (200); `/es/section/baloncesto` (200, HTML
  estático con normativa y enlaces); **`https://deporte-escolar.alicante.es/es/tournaments`
  → HTTP 429 Too Many Requests** a la tercera petición del host. **Parada de la
  fuente.**
- **Publica (visto):** secciones por deporte (pádel, ajedrez, atletismo, bádminton,
  tenis de mesa, baloncesto, balonmano, fútbol sala, hockey patines, judo, natación,
  voleibol), con normativa, formularios y circulares; noticias en `/posts/news/<id>`;
  calendario por fecha `/{es,en}/calendar?date=YYYY-MM-DD`; y formas de torneo
  `/{en}/tournament/<tid>/ranking/<rid>`, `…/match/<mid>/results`, `/{en}/team/<id>`.
- **Sin verificar (429):** la forma de `/es/tournaments` (calendarios, horarios,
  resultados, clasificaciones) y si las páginas interiores llevan nombres de
  deportistas. La portada solo muestra nombres de club y categoría.
- **Con la decisión del dueño del 2026-12-15, la duda de los nombres deja de ser un
  riesgo de producto: no entra ningún nombre de persona, ni de menores ni de adultos.**
  Lo que sí hace falta de esta fuente es el **calendario de competiciones escolares**,
  y eso sigue necesitando una captura que hoy no se puede hacer (429).

## 8. SRC-DEP-PLAT — `w2.alicante.es/ciudadano/` (no se pudo observar)

- `https://w2.alicante.es/ciudadano/` y `https://w2.alicante.es/ciudadano/home.php`:
  **fetch fallido, estado desconocido** (dos recursos, sin cuerpo ni código). No se
  observó nada de la plataforma; no se insistió: su entrada es **dominio de
  identificación** en `internal/tramitar` (AGENTS §5.1).
- **Los hechos de handoff (DEP-03) sí están capturados** en el portal municipal:
  `https://www.alicante.es/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes`
  — **200, 23 089 B**, `node-type-tramites`, `og:updated_time` 2025-11-18: alta
  **presencial** en 10 puntos de tramitación (estadio de atletismo, ciudad deportiva,
  complejo Monte Tossal, pabellón central, Florida Babel, Luis Asensi, Vía Parque,
  Ciudad Jardín, Rubén Berenguer Ayala, campo El Cabo); mayor de edad con DNI/NIE o
  pasaporte, menor con su documento y el de su padre/madre/tutor; **la aplicación no
  está habilitada para entidades**; clubes y entidades, en las oficinas centrales.
- **FAQ (PDF):** `…/documentos/202509/guia-basica-preguntas-frecuentes-1.pdf` — **200,
  974 694 B**, 1 página con capa de texto: número de usuaria = DNI/NIE con letra en
  mayúscula (o el número de persona usuaria); la clave por defecto es la fecha de
  nacimiento de 8 dígitos; la recuperación es **presencial**. Publica además que la
  temporada de invierno va por **preinscripción + sorteo** y dos cuatrimestres
  renovables, y el verano por matriculación directa. Lo de la clave por defecto se
  cita como parte del handoff («si no puedes entrar, acude en persona»): **nunca se
  prueba ni se automatiza**.
- **No hay ninguna página pública de disponibilidad de pistas** en lo leído.

### Adenda 2026-12-18 (DEP-08): observado por el propietario

- **Entrada:** `https://w2.alicante.es/ciudadano/` → Deportes / «Instalaciones
  deportivas municipales»: formulario **Usuario + Clave + «Entrar»** («No conozco
  mi clave de acceso») y, a la derecha, **«Acceder mediante certificado digital»**.
  Aviso «Nuevo portal web de Deportes»: mantendrá usuario/clave y certificado
  digital, añadirá Cl@ve, y usuario/clave pedirá doble factor (código de un solo
  uso por email o SMS; hay que tener email o móvil en Mi cuenta > Datos
  Personales). El propietario entró con **certificado**.
- **Tras el login:** `https://w2.alicante.es/ciudadano/deportes/reservas/home.php`
  con los iconos *Reserva de Instalaciones*, *Inscripción en Actividades*, *Compra
  de Abonos*, *Mi Cuenta* y *Ayuda*; «Inicio» arriba a la izquierda y «Cerrar
  Sesión» arriba a la derecha.
- **Reserva de instalaciones:**
  `https://w2.alicante.es/ciudadano/deportes/reservas/instalaciones/`: «Paso 1-
  Fecha» (calendario), «Paso 2- Instalación», «Paso 3- Horario» (rejilla por pista
  con horas como 17:00-18:30, 18:30-20:00, 20:00-21:30 y avisos «no disponible»)
  y «Paso 4- Confirmación» (instalación, dirección, teléfono, fecha y horario,
  importe y total a pagar; p. ej. Padel 2 · POLIDEPORTIVO TOMBOLA · 18/12/2026 ·
  18:30-20:00 · 10.80 €). Botones: **«Continuar >>»** y **«Reservar >>»**.
- **Inscripción en actividades:**
  `https://w2.alicante.es/ciudadano/deportes/reservas/actividades/`: «Deportes –
  Actividades», «Actividades con plazas libres», tabla **Actividad | Descripción |
  Plazas**, enlace «Filtrar resultados»; ficha
  `…/actividades/actividad.php?actividad=<ID>` con Nombre, Descripción, Periodo
  (p. ej. 20/10/2026–28/01/2027), Horario (días y centro), Tarifas (importe y
  €/día) y botón **«Iniciar la inscripción»**.
- **Pago (ambos flujos):** tras «Reservar >>» / «Iniciar la inscripción» →
  `https://w2.alicante.es/ciudadano/deportes/reservas/pago/home.php` (la reserva con
  parámetros `?tipo=1&centro_reserva=6&recurso_reserva=5&division_reserva=0&fecha_reserva=18%2F12%2F2026&hora_inicio_reserva=18%3A30&hora_fin_reserva=20%3A00`):
  «Deportes – Pago online», datos de la reserva/inscripción, campo «Importe a
  pagar» y botón **«Pagar»**; aviso de que tras pulsar «Pagar» hay 30 minutos
  para finalizar el pago (la plaza queda reservada temporalmente; si no se
  finaliza queda libre; si se paga pasados los 30 minutos la pasarela puede
  cobrar pero la reserva/inscripción no queda registrada). **No se pulsó
  «Pagar»**: el dominio de la pasarela bancaria y el justificante **no están
  observados**, y nada queda registrado hasta pagar.
- **Sin observar:** la pasarela de pago, el justificante y «Inicio» de la
  plataforma tras el login fuera del árbol de Deportes. Las capturas del
  recorrido llevan datos personales: no se versionan (redactadas como `[oculto]`).

## Decisiones que salen de aquí

1. **Orden de la ola con el alcance que fijó el dueño:** primero instalaciones
   (dirección, apertura/cierre y reserva) → **DEP-03** (instalaciones + cuenta) y
   **DEP-09** (pista y vigilancia `track`); después **DEP-01/DEP-02** (calendario y
   catálogo de actividades); **DEP-04** (precios y devoluciones desde los PDF de la
   ordenanza y el reglamento); **DEP-06** (entidades y subvenciones desde el Views de
   `/es/tramites/deportes`); **DEP-07** (las cuatro vigilancias).
2. **Parser-ready ya:** DEP-02 (página de actividades + PDF por programa, con capa de
   texto), DEP-03 (`/es/equipamientos/deportes` → 28 fichas con ubicación y horario, y
   el alta de usuario), DEP-04 (ordenanza y reglamento: ficha + PDF), DEP-06 (Views de
   trámites con plazo por fila + bases de reservas de entidades), DEP-09 (ficha del
   estadio + protocolo de 7 páginas), y el calendario de eventos (§5).
3. **Sin verificar:** la forma de `deporte-escolar.alicante.es/es/tournaments` (429) y
   cualquier cosa de `w2` (fetch fallido). **DEP-05** espera a una captura con ≥60 s
   entre peticiones o al navegador del propietario; **DEP-08** (catálogo de
   `tramitar`) espera a que el propietario recorra un trámite real.
4. **Probes de vigilancia:** las URLs de PDF (**`documentos/<YYYYMM>/…_<n>.pdf`**) y
   la noticia de horarios (**sufijo `-4`**) cambian; se vigila siempre la página que
   las contiene. Toda sonda de listado devuelve sus entradas ordenadas por día
   **descendente** (el motor ancla en `entries[0]`).
5. **Ningún nombre de persona** en ningún paquete ni salida (dueño, 2026-12-15); los
   datos de Deporte Escolar los sirve un tercero (Clupik/Levrade) y las modificaciones
   de partido van por Google Forms: la fila legal de SRC-DEP-ESC debe decirlo.

## 9. Registro de las peticiones a `www.alicante.es` (2026-12-15)

Todas anónimas, en este orden, con 10 s entre una y otra (salvo los PDF, que no
llevan espera añadida en el guion: el guion duerme 10 s también tras ellos).
`curl -w '%{http_code} %{size_download}'`, compresión aceptada.

| # | URL (`https://www.alicante.es` + …) | Estado | Bytes |
|---|---|---|---|
| 1 | `/es/contenidos/pista-atletismo` | 200 | 20 747 |
| 2 | `/es/contenidos/subvenciones-ambito-del-deporte` | 200 | 20 959 |
| 3 | `/es/normativa/deportes` | 200 | 18 638 |
| 4 | `/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales` | 200 | 20 266 |
| 5 | `/es/normativa/reglamento-uso-instalaciones-deportivas-municipales-del-ayuntamiento-alicante` | 200 | 19 381 |
| 6 | `/es/tramites/deportes` | 200 | 22 986 |
| 7 | `/es/contenidos/calendario-anual-eventos-deportivos` | 200 | 20 935 |
| 8 | `/es/contenidos/actividades-deportivas-municipales-cursos-y-actividades-fisicas` | 200 | 25 401 |
| 9 | `/es/contenidos/actividades-deportivas-municipales` | 301 | 0 |
| 10 | `/es/equipamientos/estadio-atletismo-joaquin-villar` | 200 | 25 196 |
| 11 | `/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf` | 200 | 366 574 |
| 12 | `/sites/default/files/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf` | 200 | 246 345 |
| 13 | `/sites/default/files/documentos/202509/guia-basica-preguntas-frecuentes-1.pdf` | 200 | 974 694 |
| 14 | `/es/contenidos/instalaciones-deportivas-municipales` | 200 | 21 782 |
| 15 | `/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes` | 200 | 23 089 |
| 16 | `/es/contenidos/pabellones-polideportivos-y-campos-futbol` | 200 | 22 100 |
| 17 | `/es/contenidos/piscinas-deportivas-municipales` | 200 | 22 445 |
| 18 | `/es/contenidos/zona-deportiva-playa-san-juan` | 200 | 21 656 |
| 19 | `/es/contenidos/eventos-deportivos-2026` | 200 | 21 534 |
| 20 | `/es/contenidos/eventos-deportivos-2027` | 200 | 21 896 |
| 21 | `/es/equipamientos/deportes` | 200 | 24 486 |
| 22 | `/es/noticias/horario-bano-libre-piscinas-municipales-4` | 200 | 19 940 |
| 23 | `/es/equipamientos/complejo-piscinas-monte-tossal-jose-antonio-chicoy` | 200 | 23 713 |
| 24 | `/es/equipamientos/piscina-municipal-luis-asensi-antigua-cochera-tranvias` | 200 | 23 040 |
| 25 | `/es/equipamientos/piscina-municipal-parque` | 200 | 22 555 |
| 26 | `/es/equipamientos/zona-deportiva-playa-san-juan` | 200 | 21 654 |

Fuera de `www.alicante.es`: dos peticiones a `https://deporte-escolar.alicante.es`
(`/` y `/es/section/baloncesto`, 200, bytes desconocidos — la herramienta del
explorador no los reporta) y la tercera, `https://deporte-escolar.alicante.es/es/tournaments`,
429; y dos intentos a `w2.alicante.es/ciudadano/` y `/ciudadano/home.php`, ambos con
fetch fallido y estado desconocido.
