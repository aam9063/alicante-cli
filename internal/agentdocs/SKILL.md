---
name: alicante
description: Cita previa, trámites, edictos, normativa, oposiciones, plenos, contratos, subvenciones, tributos, plazos, vivienda, deportes, movilidad y vida diaria (playas, reciclaje, grúa, farmacias) del Ayuntamiento de Alicante con la CLI alicante.
---

# alicante

`alicante` consulta lo que el Ayuntamiento de Alicante publica, sin
identificarse. Casi todo es lectura. Actúan solo estos comandos, y ninguno sin
el «sí» de la persona en esta conversación:

- `cita reservar` y `cita anular`: una cita previa.
- `tramitar start`, `fill`, `click` y `close`: un trámite en la sede, con
  navegador. `close` borra la sesión, aunque esté a medias.
- `vigilar add`, `run` y `rm`: vigilancias guardadas en su equipo y sus avisos.
- `doctor --clean`: borra todas las sesiones de `tramitar`.
- `mcp`: arranca un servidor que se queda en marcha.

Cada comando escribe su resultado en stdout y los diagnósticos en stderr. Si un
comando contesta «Este comando todavía no está implementado» (hoy `parking`,
`reservar` y `escolar`), dilo y ofrece la web oficial, en vez de inventar la
respuesta. Si dudas de una opción, `alicante COMANDO --help` las lista todas.

## Reglas

- Pide `--json` cuando vayas a parsear. Antes de decir «ahora» o «hoy», mira
  `meta.retrieved_at`, `meta.age_seconds` y `meta.stale`: con `stale` en true la
  respuesta viene de una caché caducada y hay que decirlo, no esconderlo. Sin
  `--json`, ese dato es el pie («consultado hace…»). Di la hora de la consulta.
- Cita la fuente con `meta.attribution`. Si hay `meta.notice`, reprodúcela: dice
  qué se leyó y qué no. Lo que la fuente no publica no aparece: no calcules
  vencimientos ni cuentes los días que quedan, no derives importes ni deduzcas
  estados. Si un campo viene a null (por ejemplo `in_force_from`), dilo y cita lo
  que el propio texto publicado sí diga.
- Nunca reserves ni anules una cita sin el «sí» explícito de la persona en esta
  conversación. Enséñale antes fecha, hora, oficina y gestión. Sin `--confirm`
  el comando es una simulación: muestra lo que enviaría con el documento, el
  teléfono y el correo enmascarados, y no envía nada; úsala para enseñar lo que
  se va a enviar. Pasa `--confirm` solo tras ese «sí», y una vez.
- Nunca pidas ni guardes contraseñas, PIN de Cl@ve, códigos ni certificados. Si
  la respuesta es un `handoff` (por ejemplo en `acceder`), pasa el enlace y las
  instrucciones tal cual: esa identificación la hace la persona.
- Tramitar: antes de empezar, enseña `tramitar plan ID --json`, di qué hay que
  tener preparado y pide permiso. La persona se identifica y firma ella misma en
  la ventana; adjuntar archivos también es cosa suya. Pide solo los datos que
  pidan los campos de `status`.
  - Una acción por comando, y mira `phase` después de cada una. En
    `identification` y en `signature`, espera a la persona: no rellenes ni
    pulses.
  - Antes de un `click` que presente (Presentar, Enviar, Solicitar, Pagar…),
    haz `shot`, enséñale la captura y los datos que se van a enviar, di que la
    sesión queda abierta y hasta cuándo, y espera.
    Pasa `--confirm` solo tras su «sí» a eso concreto, y una vez. El permiso
    para empezar no es permiso para presentar.
  - En `outside`, para y pregunta. Si un `click` no cambia la página, tampoco
    lo repitas.
  - Al acabar, o si lo deja, ofrece el justificante y cierra con `close`.
  - Sin navegador, o con el código 6, da el `handoff`: siempre funciona.
- Vigilancias: antes de crear una, di qué vigila, cada cuánto y por qué canal
  avisa, y espera el «sí». No se ejecutan solas: hay que programar
  `vigilar run`. Las claves de los canales van en variables de entorno que pone
  la persona; no se las pidas en la conversación.
- Vivienda: da los requisitos con su cita, pero no concluyas si alguien los
  cumple o tiene derecho: lo decide el Patronato de la Vivienda. No pidas
  ingresos ni datos de la unidad de convivencia, y si te los dan, no los uses
  para concluir ni para elegir: enumera todos los programas con sus requisitos
  citados, sin decir cuál le conviene ni descartar ninguno. Una promoción va con
  la fecha de su estado y su fuente.
- Deportes: da las fechas de la temporada con su fuente. Los precios y las
  bonificaciones se citan de la ordenanza, sin calcular el importe final. La
  inscripción y la entrada en la cuenta las hace la persona.
- ZBE: da el artículo o la pregunta frecuente en su cita literal, sin resumirla
  antes ni después. No digas «puedes entrar» ni «no puedes», tampoco con otras
  palabras («tu etiqueta está entre las que pueden circular»). Cita también la
  restricción de acceso al Casco Antiguo que trae la salida: no depende de la
  etiqueta.
- Al citar una norma, da su título, el artículo y la referencia de publicación
  (BOP o DOGV, número y fecha) y di que la versión oficial es la del boletín. No
  interpretes: cita. `regs show ID --article N` sirve el artículo, no un resumen.
- Si un edicto trae datos de otras personas, no los repitas: resume y enlaza.
  `notices` da el título recortado, la fecha y el enlace, nunca el texto entero:
  no ofrezcas más ni comentes plazos que no has leído, y copia el enlace tal cual.
- Farmacias de guardia: di siempre la fecha del turno y la fuente, y recomienda
  llamar antes de ir. Si `meta.stale` es true, la fuente falla o el comando
  responde con un `handoff` al Colegio, no adivines: da el teléfono del Colegio
  de Farmacéuticos que el propio comando imprime (`farmacias` lo trae en el
  handoff o en `meta.notice`). Ante una emergencia, 112.
- Código 7 (`source_changed`): la web del Ayuntamiento cambió de forma. Díselo a
  la persona y no reintentes en bucle. Si el error trae un enlace de issue,
  pásalo; si no, ofrece la ficha del trámite y la sede oficial. Código 5
  (`rate_limited`, `blocked`) o 6 (`network`): para, informa y propón
  reintentar más tarde; no martillees la fuente.
- Código 2: mira `error.type`. Con `usage`, corrige los argumentos o di que ese
  comando aún no existe. Los demás son un límite, no un error tuyo: no lo
  corrijas ni lo rodees. `confirmation_required` pide el «sí» de la persona, no
  añadir `--confirm` por tu cuenta; con `signature_button` y `forbidden_field`
  le toca a la persona, y con `outside_sede`, para. Código 4: lo pedido no existe
  en la fuente; dilo, sin aproximar.
- Consultar no necesita permiso: todo lo que no esté en la lista de arriba es
  lectura y puedes ejecutarlo para responder. Lanza cada consulta una sola vez:
  guarda la salida en un fichero temporal ya la primera vez
  (`alicante oposiciones --json > salida.json`), busca en él todo lo que
  necesites y bórralo al acabar. Los edictos y los datos de la persona (los de
  `cita ver`, por ejemplo) no se guardan en ningún fichero. `tramitar status` sí
  se repite: es la forma de ver en qué fase está la persona.
- Una búsqueda de normativa necesita el índice local: si `regs search` avisa de
  que está vacío, se rellena con `alicante regs sync` (lee la web y los PDF).
  La primera vez puede pasar de una hora: responde con lo que tengas, ofrécelo y
  no lo lances sin que te digan que sí. Guarda lo que va leyendo y, si se corta,
  sigue donde iba. Los equipamientos funcionan igual, con
  `alicante equipamientos sync`, y tarda minutos. `jobs show` guarda además, en
  la base local, el historial de estados que va observando.

## Recetas

**Cita previa**

- Gestiones que admiten cita: `alicante cita servicios [--area LETRA] --json`; en las demás órdenes, `SERVICIO` es `area_id`-`queue_id`, por ejemplo `B-B`
- Primer hueco: `alicante cita proxima SERVICIO [--before AAAA-MM-DD] [--morning|--afternoon] --json`
- Días con hueco: `alicante cita dias SERVICIO [--from AAAA-MM-DD] --json`
- Horas de un día: `alicante cita horas SERVICIO --date AAAA-MM-DD --json`
- Cita ya reservada: `alicante cita ver --code CODIGO --document DOCUMENTO --json`
- Reservar, primero en simulación: `alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM --profile NOMBRE --json`; con el «sí» de la persona, la misma orden con `--confirm`. El perfil lo guarda ella en su equipo; si no tiene, usa `--from-file` con un fichero temporal, con su permiso, y bórralo al acabar.
- Anular: `alicante cita anular --code CODIGO --document DOCUMENTO --json`, y con `--confirm` tras el «sí».

**Trámites y sede**

- Buscar un trámite: `alicante tramites search "empadronamiento" --json`
- Ficha de un trámite: `alicante tramites show ID --json`
- Enlaces de la carpeta ciudadana (identificación de la persona): `alicante acceder padron --json`

**Tramitar con navegador**

- Trámites disponibles: `alicante tramitar list --json`; para los demás, la ficha y su enlace oficial.
- Plan, sin abrir nada: `alicante tramitar plan empadronamiento --json`
- Con permiso para empezar: `alicante tramitar start empadronamiento --json`
- Fase, campos y botones: `alicante tramitar status SESION --json`
- Rellenar: `alicante tramitar fill SESION --data '{"ETIQUETA":"VALOR"}' --json`
- Avanzar: `alicante tramitar click SESION "Siguiente" --json`
- Captura para la persona: `alicante tramitar shot SESION --json`
- Presentar, solo tras su «sí» a la captura: `alicante tramitar click SESION "TEXTO DEL BOTÓN" --confirm --json`
- Cerrar: `alicante tramitar close SESION --json`

**Normativa y publicaciones**

- Índice de normativa: `alicante normativa list --json`, y para la búsqueda por texto `alicante regs sync` una vez y luego `alicante regs search "música terraza" --json`
- Artículo concreto: `alicante regs show ID --article N --json`
- Consultas públicas: `alicante regs drafts --json`
- Normativa urbanística: `alicante urbanismo [--kind TIPO] --json` y `alicante urbanismo show SLUG --json`
- Edictos: `alicante edictos [--grep EXPEDIENTE]`, sin `--json`: la lista cabe así en una sola lectura
- Noticias y agenda: `alicante noticias --json`, `alicante agenda --json`
- Boletines: `alicante boletin [--since AAAA-MM-DD] [--grep TEXTO] --json` (BOE) y `alicante bulletin dogv --json`

**Empleo público**

- Convocatorias: `alicante oposiciones [--open] [--year AAAA] --json`
- Estado de una convocatoria: `alicante jobs show 2025/34 --json` (el historial es lo que este programa ha observado)
- Cruce con los boletines: `alicante jobs cross 2025/34 --json`
- Bolsas de empleo temporal: `alicante bolsas [--year AAAA] --json` (convocatorias y estados, nunca integrantes)

**Vivienda**

- Programas y cómo apuntarse: `alicante vivienda programas --json`
- Requisitos de un programa, con su cláusula: `alicante vivienda requisitos PROGRAMA --json` (`PROGRAMA` es el `id` que da `programas`)
- Censo de demandantes: `alicante vivienda censo --json`
- Convocatorias: `alicante vivienda convocatorias [--open] --json`
- Promociones y en qué punto están: `alicante vivienda promociones --json`

**Deportes**

- Fechas de inscripción: `alicante calendario [--for menores] --json`
- Actividades por edad: `alicante natacion --age 5 --json`, `alicante cursos --age 5 --json`
- Pista de atletismo: `alicante pista hours --json` (la fuente no publica si está abierta ahora: da el horario)
- Instalaciones: `alicante instalaciones [--kind piscinas] --json` (la primera vez tarda minutos)
- Precios y bonificaciones: `alicante precios [--activity TEXTO] [--resident] --json`
- Clubes: `alicante entidades [reservations|events|campus|grants] --json`

**Dinero público**

- Pleno: `alicante pleno --json`, `alicante council sessions --json`, `alicante council show ID --json`
- Licitaciones: `alicante contratos [--open] [--min-budget IMPORTE] --json`
- Subvenciones: `alicante subvenciones [--open] --json`
- Presupuesto: `alicante presupuesto [--year AAAA] --json`
- Calendario del contribuyente: `alicante tributos --json`
- Días inhábiles: `alicante inhabiles [--year AAAA] --json`
- Cómputo de un plazo: `alicante plazo --from AAAA-MM-DD --days 10 --business --json`

**Ciudad y vida diaria**

- Playas y aire: `alicante playas [--grep NOMBRE] --json`, `alicante aire [--station NOMBRE] --json`
- TRAM: `alicante tram --stop NOMBRE [--at HH:MM] --json` (horario publicado, no tiempo real)
- Autobús: `alicante bus arrivals --stop PARADA --json` (necesita `ALICANTE_NAP_TOKEN`, que pone la persona)
- Ecoparques y enseres: `alicante reciclaje --json`
- Cortes de agua: `alicante agua cortes --json` (canal oficial; la fuente no publica una lista)
- Zona de Bajas Emisiones: `alicante zbe --json`
- Grúa y objetos perdidos: `alicante grua --json`, `alicante objetos-perdidos --json`
- Bibliotecas, mercados, oficinas: `alicante equipamientos [--kind TIPO] [--open-now] --json`
- Avisar de una incidencia: `alicante aviso --json` (los canales; el aviso lo envía la persona)
- Farmacias de guardia: `alicante farmacias [--date AAAA-MM-DD] [--zone LOCALIDAD] --json`

**Herramientas**

- Buscar en comandos y normativa indexada: `alicante buscar TEXTO --json`
- Vigilancias guardadas: `alicante vigilar list --json`
- Crear una, tras el «sí»: `alicante vigilar add --type notice --subject TEXTO --every 30m --sink stdout`; los tipos y sus intervalos salen en `alicante vigilar --help`
- Estado de la instalación: `alicante doctor --json`
- Llevar la CLI a un agente: `alicante mcp` sirve lo mismo por MCP. Reservar, anular y presentar piden allí el «sí» a la persona; las herramientas de tramitar solo están con `--allow-tramitar`.
