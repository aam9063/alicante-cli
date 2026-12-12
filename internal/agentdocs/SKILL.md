---
name: alicante
description: Cita previa, trámites, edictos, normativa, oposiciones, plenos, contratos, subvenciones, tributos, plazos y movilidad del Ayuntamiento de Alicante con la CLI alicante.
---

# alicante

`alicante` consulta lo que el Ayuntamiento de Alicante publica, sin
identificarse. Es de lectura salvo reservar o anular una cita previa, y eso
nunca ocurre sin el «sí» de la persona en esta conversación. Cada comando
escribe su resultado en stdout y los diagnósticos en stderr.

Todo lo que no aparece aquí no lo hace este programa: si un comando contesta
«Este comando todavía no está implementado», dilo y ofrece la web oficial, en
vez de inventar la respuesta.

## Reglas

- Pide `--json` cuando vayas a parsear. Antes de decir «ahora» o «hoy», mira
  `meta.retrieved_at`, `meta.age_seconds` y `meta.stale`: con `stale` en true la
  respuesta viene de una caché caducada y hay que decirlo, no esconderlo.
- Cita la fuente con `meta.attribution`. Si hay `meta.notice`, reprodúcela: dice
  qué se leyó y qué no. Lo que la fuente no publica no aparece: no calcules
  vencimientos, no derives importes ni deduzcas estados. Si un campo viene a
  null (por ejemplo `in_force_from`), dilo y cita lo que el propio texto
  publicado sí diga.
- Nunca reserves ni anules una cita sin el «sí» explícito de la persona en esta
  conversación. Enséñale antes fecha, hora, oficina y gestión. Sin `--confirm`
  el comando es una simulación: muestra lo que enviaría con el documento, el
  teléfono y el correo enmascarados, y no toca la red; úsala para enseñar lo que
  se va a enviar. Pasa `--confirm` solo tras ese «sí», y una vez.
- Nunca pidas ni guardes contraseñas, PIN de Cl@ve, códigos ni certificados. Si
  la respuesta es un `handoff` (por ejemplo en `acceder`), pasa el enlace y las
  instrucciones tal cual: esa identificación la hace la persona.
- Al citar una norma, da su título, el artículo y la referencia de publicación
  (BOP o DOGV, número y fecha) y di que la versión oficial es la del boletín. No
  interpretes: cita. `regs show ID --article N` sirve el artículo, no un resumen.
- Si un edicto trae datos de otras personas, no los repitas: resume y enlaza.
  `notices` da el título recortado, la fecha y el enlace, nunca el texto entero.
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
- Código 2: los argumentos no valen, o el comando no está implementado todavía.
  Corrige los argumentos o di que ese comando aún no existe. Código 4: lo pedido
  no existe en la fuente; dilo, sin aproximar.
- Consultar no necesita permiso: todo lo que no sea reservar o anular una cita
  es lectura y puedes ejecutarlo para responder.
- Una búsqueda de normativa necesita el índice local: si `regs search` avisa de
  que está vacío, se rellena con `alicante regs sync` (lee la web y los PDF).
  Ese índice es lo único que `regs sync` escribe; `jobs show` guarda además, en
  la base local, el historial de estados que va observando.

## Recetas

**Cita previa**

- Gestiones que admiten cita: `alicante cita servicios [--area LETRA] --json`
- Primer hueco: `alicante cita proxima SERVICIO [--before AAAA-MM-DD] [--morning|--afternoon] --json`
- Días con hueco: `alicante cita dias SERVICIO [--from AAAA-MM-DD] --json`
- Horas de un día: `alicante cita horas SERVICIO --date AAAA-MM-DD --json`
- Cita ya reservada: `alicante cita ver --code CODIGO --document DOCUMENTO --json`
- Reservar, primero en simulación: `alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM --profile NOMBRE --json`; con el «sí» de la persona, la misma orden con `--confirm`.
- Anular: `alicante cita anular --code CODIGO --document DOCUMENTO --json`, y con `--confirm` tras el «sí».

**Trámites y sede**

- Buscar un trámite: `alicante tramites search "empadronamiento" --json`
- Ficha de un trámite: `alicante tramites show ID --json`
- Enlaces de la carpeta ciudadana (identificación de la persona): `alicante acceder padron --json`

**Normativa y publicaciones**

- Índice de normativa: `alicante normativa list --json`, y para la búsqueda por texto `alicante regs sync` una vez y luego `alicante regs search "música terraza" --json`
- Artículo concreto: `alicante regs show ID --article N --json`
- Consultas públicas: `alicante regs drafts --json`
- Normativa urbanística: `alicante urbanismo [--kind TIPO] --json` y `alicante urbanismo show SLUG --json`
- Edictos: `alicante edictos [--grep EXPEDIENTE] --json`
- Noticias y agenda: `alicante noticias --json`, `alicante agenda --json`
- Boletines: `alicante boletin [--since AAAA-MM-DD] [--grep TEXTO] --json` (BOE) y `alicante bulletin dogv --json`

**Empleo público**

- Convocatorias: `alicante oposiciones [--open] [--year AAAA] --json`
- Estado de una convocatoria: `alicante jobs show 2025/34 --json` (el historial es lo que este programa ha observado)
- Cruce con los boletines: `alicante jobs cross 2025/34 --json`
- Bolsas de empleo temporal: `alicante bolsas [--year AAAA] --json` (convocatorias y estados, nunca integrantes)

**Dinero público**

- Pleno: `alicante pleno --json`, `alicante council sessions --json`, `alicante council show ID --json`
- Licitaciones: `alicante contratos [--open] [--min-budget IMPORTE] --json`
- Subvenciones: `alicante subvenciones [--open] --json`
- Presupuesto: `alicante presupuesto [--year AAAA] --json`
- Calendario del contribuyente: `alicante tributos --json`
- Días inhábiles: `alicante inhabiles [--year AAAA] --json`
- Cómputo de un plazo: `alicante plazo --from AAAA-MM-DD --days 10 --business --json`

**Vida diaria y herramientas**

- Farmacias de guardia: `alicante farmacias [--date AAAA-MM-DD] [--zone LOCALIDAD] --json`
- Buscar en todo: `alicante buscar TEXTO --json`
- Llevar la CLI a un agente: `alicante mcp` sirve el servidor MCP de solo lectura por stdio
