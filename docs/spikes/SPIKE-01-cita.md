# SPIKE-01 · Cita previa: confirmar los endpoints de consulta

- **Fecha de consulta:** 10-12-2026 (las fechas `Date:` de todas las respuestas del servidor son de ese día). Ronda de corrección del review: mismo día por la tarde (12:08–12:10 GMT, ver §10.1).
- **Dominios:** `citaprevia.alicante.es` (app y API) y `www.alicante.es` (aviso legal y robots).
- **Método:** `curl` en línea de comandos, una petición cada vez, sin reintentos, sin paralelismo, con `User-Agent: alicante-cli/0.0-spike (+https://github.com/aam9063/alicante-cli)` en todas.
- **Volumen:** 8 peticiones de API de consulta y 14 del shell (robots, HTML de la app, `main-*.js`, 10 chunks JS y el JSON de i18n: 1 + 1 + 11 + 1 = 14) a `citaprevia.alicante.es`; 2 a `www.alicante.es` (robots y aviso legal). Total: 24. **Ninguna petición de escritura.** Ningún 403, 429 ni página anti-bot.
- **Cobertura:** T1–T6 del task; specs S1–S5. Solo consulta (L2).

## 1. Marco legal (T1)

| Qué | Dónde | Qué dice | Fecha de consulta |
|---|---|---|---|
| `robots.txt` de `citaprevia.alicante.es` | `https://citaprevia.alicante.es/robots.txt` | **No existe: 404** (`text/html; charset=iso-8859-1`, Apache; cabecera capturada en `testdata/cita/headers-resumen.txt`). Sin robots no hay reglas de rastreo publicadas para ese host | 10-12-2026, 11:47 |
| `robots.txt` de `www.alicante.es` | `https://www.alicante.es/robots.txt` | Drupal estándar: `Crawl-delay: 10`, `Disallow` sobre rutas internas de Drupal (`/includes/`, `/misc/`, `/modules/`…). Nada menciona `/citaprevia` ni su API (viven en otro host) | 10-12-2026 |
| Aviso legal del dominio | `http://www.alicante.es/es/contenidos/aviso-legal` (es el enlace que la propia app de cita pone en su pie) | Titularidad municipal: «Todos ellos son propiedad de Ayuntamiento de Alicante, si no se indica lo contrario. Pueden ser **reproducidos libremente y para fines no lucrativos** (…) siempre y cuando se cite la fuente de la información» (represión de la modificación de la web y sus contenidos). No menciona rastreo ni API | 10-12-2026, 11:52 |

Lectura para alicante-cli: lectura anónima con atribución de fuente encaja con el aviso; el `Crawl-delay: 10` de `www` no alcanza a la API de cita (otro host), pero la postura de P-06 (una petición a la vez, sin bucles) va más allá de todo lo publicado. La fila firmada de `docs/legal.md` es del propietario; este spike solo aporta la evidencia.

## 2. La app

`https://citaprevia.alicante.es/citaprevia/` es una SPA Angular (título «Cita Previa Online - Excmo. Ayto. de Alicante», `<base href="/citaprevia/">`, build del 24-11-2026 según `Last-Modified`). El pie de la app enlaza el aviso legal de `www.alicante.es`. La configuración de la API está en el chunk del servicio: `var g={production:!1,apiUrl:"/citaprevia/api"}` (ese chunk quedó capturado íntegro en `testdata/cita/chunk-QQCODXCQ.js`).

**Ojo con los chunks:** las capturas de JS en `testdata/cita/` validan el build del 24-11-2026 (`Last-Modified` del asset, idéntico en ambos chunks también en la ronda de corrección). Un rebuild de la SPA cambia el hash del nombre del chunk y puede cambiar la lógica: las afirmaciones estructurales de este informe valen para ese build, no para el servicio a futuro.

## 3. Endpoints de consulta confirmados (T2)

Base: `https://citaprevia.alicante.es/citaprevia/api` · Todos **GET** · `Content-Type: application/json` (sin `charset`) · Respuestas con cabecera `Vary: Origin, Access-Control-Request-Method, Access-Control-Request-Headers` (CORS preparado) · Sin caché apreciable (cada respuesta llega fresca). Cabeceras capturadas crudas en `testdata/cita/headers-resumen.txt` (ronda de corrección; en la ronda original se observaron en vivo y no se guardaron).

| Endpoint | Params observados | Status | Forma |
|---|---|---|---|
| `GET /servicio` | — | 200 | Array de servicios (áreas con cita) |
| `GET /cola?idServicio=<id>` | `idServicio` (letra de `servicio`) | 200 | Array de gestiones (colas) del servicio |
| `GET /tipos-documento` | — | 200 | Array de tipos de documento |
| `GET /citas-disponibles?idServicio=<s>&idCola=<c>&fecha=<yyyy-mm-dd>` | los tres | 200 | Array de horas `"HH:MM:SS"` |

### 3.1 `GET /citaprevia/api/servicio` — las áreas

Devuelve las 18 áreas con cita. Nombres de campo reales: `id` (una letra), `nombre`, `nombreValenciano`, `nombreIngles`, `direccion` (+ `Valenciano`, `Ingles`), `codigoPostal`, `email`, `telefono`.

```json
[{"id":"B","nombre":"Biciescuela/Taller patinetes eléctricos","nombreValenciano":"Biciescola/Taller patinets elèctrics","nombreIngles":"Bike school/Electric scooter workshop","direccion":"C/ Arzobispo Loaces 13, 4ª planta","codigoPostal":"03003","email":"[[CORREO_OCULTO]]","telefono":"[[TELEFONO_OCULTO]]"},
 {"id":"A","nombre":"Bomberos",...,"email":null},
 {"id":"D","nombre":"Deportes",...},
 {"id":"P","nombre":"Distritos (Participación Ciudadana)",...,"direccion":".","codigoPostal":".    ","email":".","telefono":"."}]
```

Lista completa de `id` observados: A Bomberos, B Biciescuela, D Deportes, F Fiestas, G Hacienda-Plusvalía, I Inmigración, K Educación, J Responsabilidad Patrimonial, O OMIC-Consumo, P Distritos, R Tráfico, S SAIC, T Tesorería, U Urbanismo, V Ocupación vía pública, W Vados-TED, X Sanidad, Y Servicios Sociales.

Trampas observadas: `email` puede ser `null` o el punto `.`; `codigoPostal` llega con relleno de espacios (`".    "`); la dirección puede traer el teléfono pegado al final del texto; y un servicio puede existir sin gestiones hoy (ver 3.2).

### 3.2 `GET /citaprevia/api/cola?idServicio=<id>` — las gestiones

Nombres de campo reales: `id` (letra, **local al servicio**), `idServicio`, `nombre`/`nombreValenciano`/`nombreIngles`, `descripcion` (+ variantes, con HTML incrustado), `maxCitas` (número), `motivo` (bool), `bono` (bool), `colaRestringida` (bool).

```json
[{"id":"A","idServicio":"R","nombre":"SANCIONES","nombreValenciano":"SANCIONS","nombreIngles":"PENALTIES","descripcion":"SANCIONES","maxCitas":15,"motivo":false,"bono":false,"colaRestringida":false}]
```

Casos vistos: `R` → 1 gestión (`A` SANCIONES, `motivo:false`; captura en `testdata/cita/cola.json`); `Y` (Servicios Sociales) → 5 gestiones de registro (`K`, `L`, `M`, `N`, `P`; captura de la ronda de corrección en `testdata/cita/cola-Y.json`, con los teléfonos y correos de las oficinas sustituidos por `[[TELEFONO_OCULTO]]`/`[[CORREO_OCULTO]]`), todas `maxCitas:15, motivo:true, colaRestringida:false` en la ronda original —visto en vivo, sin captura—; `D` (Deportes) y `X` (Sanidad) → `[]` (visto en vivo, sin captura; servicio sin gestiones online hoy). `D` vacía es relevante para la ola de deportes: la cita de deportes no pasa por esta API.

### 3.3 `GET /citaprevia/api/tipos-documento`

```json
[{"id":"1","tipoDocumento":"NIF"},{"id":"2","tipoDocumento":"NIE"},{"id":"3","tipoDocumento":"PASAPORTE"},{"id":"4","tipoDocumento":"CIF"}]
```

La app los ordena en cliente por `Number(id)` ascendente.

### 3.4 `GET /citaprevia/api/citas-disponibles?idServicio=R&idCola=A&fecha=2026-12-10`

Array plano de horas del día, `"HH:MM:SS"`:

```json
["09:00:00","11:15:00","11:30:00","11:45:00","12:00:00","12:15:00","12:30:00","12:45:00"]
```

(Ese array de 8 horas del 2026-12-10: visto en vivo, sin captura.)

Día sin hueco (domingo 2026-12-13, pedido una sola vez; visto en vivo, sin captura): **200 con `[]`**, no error. La forma de día vacío quedó capturada en la ronda de corrección (2026-12-11: `testdata/cita/citas-disponibles-2026-12-11.json`, 200 con `[]`). La fecha se pide en `yyyy-mm-dd`; la app JS acepta escribir `dd-mm-yyyy` y convierte antes de llamar (mismo formato en crear-cita-previa; ambos verbatim en `testdata/cita/chunk-QQCODXCQ.js`). El cliente recorta a `HH:MM` (`map(n=>n.substring(0,5))`, verbatim en ese chunk).

## 4. Gestiones y `colaRestringida` (T3)

- **Cómo se nombran las gestiones:** en el vocabulario de la app, **gestión = cola**. El formulario Angular llama `idGestion` al campo que se rellena con `cola.id` y la respuesta de crear/consultar cita mapea `gestion: t.cola.nombre`, `idGestion: t.cola.id`. No hay un código compuesto `ÁREA-GESTIÓN`: una cita se identifica con el par (`idServicio`, `idCola`), dos letras separadas (`R` + `A` = Sanciones de Tráfico). El `id` de cola es **local al servicio** (`Y` tiene su propia gestión `K`), así que el par es obligatorio, nunca la letra sola.
- **Qué es `colaRestringida`:** flag por gestión. En la UI, cuando es `true` la app **oculta el panel de elección de fecha y hora** (`m(e.showProcedencia||!(e.selectedGestion!=null&&e.selectedGestion.colaRestringida)?13:-1)`, recorte verbatim en el bloque 1 de `testdata/cita/chunk-BGAE7MYP-excerpt.js`) y con él toda la reserva en línea: es la cola «solo por teléfono» del inventario (ARRANQUE §2.1). El `es.json` de i18n no tiene ningún texto «restringida»; el comportamiento está solo en el template. En las 4 colas muestreadas (`R`, `Y`, y las vacías `D`, `X`) no apareció ningún `true` (ver «lo que no se confirmó»).
- **¿Hay endpoint de días que el charter no conozca?** **No.** El chunk del servicio, capturado íntegro en `testdata/cita/chunk-QQCODXCQ.js`, define exactamente 7 llamadas y ninguna es de días: `getServicios` (`/servicio`), `getGestiones` (`/cola?idServicio=`), `obtenerTipoDocumento` (`/tipos-documento`), `obtenerCitasDisponibles` (`/citas-disponibles?…`), `insertarCitaPrevia` (`POST /crear-cita-previa`), `consultarCita` (`GET /consultar-cita-previa?…`) y `anularCita` (`POST /cancelar-cita-previa`). Además, el calendario Angular (`chunk-BGAE7MYP.js`) marca `hayCitas` con **una llamada a `obtenerCitasDisponibles(idServicio, idGestion, fecha)` por cada día visible** (`checkAvailability` por celda del mes, verbatim en el bloque 2 de `testdata/cita/chunk-BGAE7MYP-excerpt.js`), dentro de la ventana `[mañana, mañana+maxCitas]`. El charter lo tenía bien: no hay endpoint de días; se pregunta día a día.

## 5. Cortesía: coste y límites (T4)

- **Coste de una consulta útil.** «Próximo hueco de una gestión» = 1 × `/servicio` (cacheable, casi estático) + 1 × `/cola?idServicio=` + N × `/citas-disponibles` (un día por petición, desde mañana hasta encontrar hueco o agotar `maxCitas` días de horizonte). `maxCitas` observado siempre 15, así que el peor caso por gestión es **17 peticiones**; el caso típico mucho menos si el primer día tiene huecos.
- **Lo que hace la web oficial:** el calendario del formulario dispara una petición por celda del mes visible (~30 peticiones seguidas de navegador en un movimiento de página). Nuestra disciplina de «una petición a la vez» es más educada que la propia web; con caché por fuente y consulta secuencial día a día no se llega ni a la mitad de lo que un navegador normal genera.
- **Cabeceras de límite:** ninguna. Ni `X-RateLimit-*`, ni `Retry-After`, ni `429` (captura cruda de los cuatro endpoints y del 404 de robots en `testdata/cita/headers-resumen.txt`). Servidor: Apache (la cabecera `Server` del API no da versión; el 404 de robots sí reveló `Apache/2.4.6 (CentOS) OpenSSL/1.0.1e-fips mod_fcgid/2.3.9 mod_jk/1.2.42`, capturado). No hay documentación pública de límites que se haya podido citar.
- **Sin 403, 429 ni anti-bot** en las 8 peticiones de API, pese a un User-Agent no de navegador y a intervalos de 5–10 s.

## 6. Los endpoints que no se tocaron (L2/S4)

El mismo chunk JS —capturado íntegro en `testdata/cita/chunk-QQCODXCQ.js`, así que la forma es verificable, no de memoria; un rebuild la invalida— fija su forma; quedan **sin confirmar contra el servidor**:

- `GET /citaprevia/api/consultar-cita-previa?codigoCita=<c>&tipoDocumento=<t>&documentoIdentidad=<d>` → la app mapea la respuesta a `{idCita, idServicio, servicio×3, idGestion, gestion×3, oficina×3, fecha:"dd/MM/yyyy", hora:"HH:MM", codCita, nombre, apellidos, nif, telefono, email}`. Es de lectura pero exige los datos de una cita real: sin cita de prueba no hay forma honesta de comprobarlo.
- `POST /crear-cita-previa` (cuerpo: `idServicio, idCola, fecha yyyy-mm-dd, hora HH:MM:SS, documento, tipoDocu, nombre, apellido1, apellido2, telefono, correo, motivo, impuestos, procedencia`) y `POST /cancelar-cita-previa` (cuerpo: `codigoCita, tipoDocumento, documentoIdentidad`). **Escritura: prohibido por S4/L2, ni siquiera «para ver qué responde».**
- El formulario Angular también enseña validaciones útiles para H-01/Ola 2: teléfono con patrón y `maxLength(10)`, comentario `maxLength(110)` y obligatorio cuando `motivo:true`, `tipo_solicitante==="E"` vacía el segundo apellido, y `impuestos==="S"` se envía como booleano.

## 7. Lo que no se confirmó

1. **Un valor real de `colaRestringida:true`.** El flag existe, la UI lo usa para ocultar la reserva en línea, pero en las colas muestreadas (`R` y `Y`, y las vacías `D` y `X`) no salió ninguno. Saber qué gestiones son «solo teléfono» hoy exige leer la cola de las 18 áreas (18 peticiones) o esperar a la vigilancia: no se hizo por cortesía. **Consecuencia para el diseño:** el CLI debe tratar el flag como dato vivo por gestión, nunca como catálogo estático.
2. **`consultar-cita-previa` en vivo** (necesita código + documento de una cita real). Su forma exacta de respuesta sí está en el JS, pero el mapping no prueba ni códigos de error ni el caso «cita inexistente».
3. **Límites del servidor.** No hay cabeceras ni documentación: el «como mucho cada 15 min por gestión» de P-11 sigue siendo una decisión nuestra, no una regla del servidor.
4. **Comportamiento del API ante parámetros mal formados** (`idServicio` inexistente, fecha fuera de horizonte, `fecha` en otro formato). No se provocaron errores a propósito: cada sondeo de error habría sido una petición más y ninguna era necesaria para H-01 de lectura.
5. **`bono` e `impuestos`/`procedencia`.** Solo vistos `bono:false`; el flujo `impuestos` (¿qué gestión lo usa?) no se llega a ver sin recorrer el formulario con datos.
6. **Si `citas-disponibles` rechaza fechas más allá de `maxCitas` días** o fechas pasadas: no probado (evitado por cortesía).

## 8. Capturas guardadas (T5)

En `testdata/cita/`, recortadas y anonimizadas (sin documentos, teléfonos, correos ni nombres reales; el gate `scripts/scan_pii.sh` pasa sobre ellas):

- `servicio.json` — respuesta de `/servicio` recortada a 4 áreas (B, A, D, P) elegidas para enseñar: `email` nulo, `email="."`, `codigoPostal` con relleno. Correos y teléfonos sustituidos por `[[CORREO_OCULTO]]`/`[[TELEFONO_OCULTO]]` y las direcciones sin el teléfono final.
- `cola.json` — respuesta íntegra de `/cola?idServicio=R` (una gestión, sin datos personales).
- `headers-resumen.txt` — cabeceras crudas de la ronda de corrección: el 404 de robots y los cuatro endpoints de consulta (`servicio`, ambas `cola`, `tipos-documento`, `citas-disponibles`). `Content-Type: application/json` sin `charset`, `Vary` del trío CORS, `Server: Apache` en el API (el 404 revela la versión), sin `X-RateLimit-*` ni `Retry-After` ni `Cache-Control`.
- `chunk-QQCODXCQ.js` — el chunk del servicio íntegro (2.862 B, build del 24-11-2026): los 7 métodos del API con su URL, la conversión de fechas, el mapeo de `consultar-cita-previa` y los cuerpos de crear y cancelar.
- `chunk-BGAE7MYP-excerpt.js` — recortes verbatim del chunk del formulario/calendario (42.716 B; SHA-256 del fichero completo anotado en la cabecera del recorte): el `if` de `colaRestringida` que oculta el panel de fecha, `checkAvailability` (una llamada por día dentro de `[mañana, mañana+maxDiasCitas]`) y la petición del array de horas.
- `cola-Y.json` — respuesta íntegra de `/cola?idServicio=Y` (5 gestiones de registro, ronda de corrección; teléfonos y correos de las oficinas sustituidos por `[[TELEFONO_OCULTO]]`/`[[CORREO_OCULTO]]`).
- `citas-disponibles-2026-12-11.json` — respuesta de un día sin hueco en la ronda de corrección: 200 con `[]`.

## 9. Qué debería decir la fila de H-01 (propuesta, sin firmar)

- **Fuente:** `citaprevia.alicante.es/citaprevia/`, API JSON anónima en `/citaprevia/api`; sin `robots.txt` en ese host (404); aviso legal de `www.alicante.es` leído el 10-12-2026 (reproducción libre no lucrativa citando fuente).
- **Paquete:** `internal/source/cita/`.
- **Dato:** 18 áreas (`/servicio`), gestiones por área (`/cola?idServicio=`, letra local al área; gestión = cola), tipos de documento (NIF/NIE/pasaporte/CIF), huecos por día (`/citas-disponibles?idServicio&idCola&fecha`, array de `HH:MM:SS`, día vacío = `[]`). Sin endpoint de días: se pregunta día a día, horizonte `maxCitas` (15 observado).
- **Estado:** `go condicionado` — lectura [V] en origen; escritura (crear/anular) y `consultar-cita-previa` sin verificar en servidor.
- **Cortesía:** sin límites publicados; `maxCitas` días × 1 petición por día es el peor caso por gestión; P-11 (15 min por gestión en vigilancia) es decisión propia, no del servidor.
- **Salvaguardas:** `colaRestringida:true` = solo teléfono (oculta la reserva en línea); `motivo:true` exige comentario; las colas de registro (Servicios Sociales) dicen en su descripción que la cita es solo para presentar documentación.

## 10. Registro de peticiones (orden real)

| # | Host | Petición | Resultado |
|---|---|---|---|
| 1 | citaprevia | GET `/robots.txt` | 404 |
| 2 | citaprevia | GET `/citaprevia/` | 200 (HTML de la SPA) |
| 3–13 | citaprevia | GET `main-*.js`, 10 `chunk-*.js` (incluido `chunk-QQCODXCQ.js`, el del API) | 200 (assets estáticos) |
| 14 | citaprevia | GET `/citaprevia/assets/i18n/es.json` | 200 |
| 15 | citaprevia | GET `/citaprevia/api/servicio` | 200 |
| 16 | citaprevia | GET `/citaprevia/api/cola?idServicio=R` | 200 |
| 17 | citaprevia | GET `/citaprevia/api/tipos-documento` | 200 |
| 18 | citaprevia | GET `/citaprevia/api/citas-disponibles?…&fecha=2026-12-10` | 200 |
| 19 | citaprevia | GET `/citaprevia/api/cola?idServicio=D` | 200 `[]` |
| 20 | citaprevia | GET `/citaprevia/api/cola?idServicio=Y` | 200 (5 gestiones) |
| 21 | citaprevia | GET `/citaprevia/api/cola?idServicio=X` | 200 `[]` |
| 22 | citaprevia | GET `/citaprevia/api/citas-disponibles?…&fecha=2026-12-13` | 200 `[]` |
| 23 | www | GET `/robots.txt` | 200 |
| 24 | www | GET `/es/contenidos/aviso-legal` | 200 |

Las peticiones de API (15–22) fueron una a una con esperas de 5 s entre ellas; los assets del shell (2–14) son ficheros estáticos públicos que cualquier navegador carga al abrir la página.

### 10.1 Ronda de corrección (10-12-2026, 12:08–12:10 GMT)

El review pidió capturas que la ronda original no guardó (cabeceras, chunks). Se hicieron 8 peticiones nuevas, todas de lectura, una a la vez con esperas de 5–6 s, la misma UA honesta, sin reintentos y sin escrituras; ningún 403 ni 429:

| # | Host | Petición | Resultado |
|---|---|---|---|
| R1 | citaprevia | GET `/robots.txt` | 404 (cabeceras en `headers-resumen.txt`) |
| R2 | citaprevia | GET `/citaprevia/api/servicio` | 200 (cabeceras) |
| R3 | citaprevia | GET `/citaprevia/api/cola?idServicio=R` | 200 (cabeceras) |
| R4 | citaprevia | GET `/citaprevia/api/tipos-documento` | 200 (cabeceras) |
| R5 | citaprevia | GET `/citaprevia/api/citas-disponibles?idServicio=R&idCola=A&fecha=2026-12-11` | 200 `[]` (cabeceras y cuerpo) |
| R6 | citaprevia | GET `/citaprevia/api/cola?idServicio=Y` | 200, 5 gestiones (cabeceras y cuerpo → `cola-Y.json`) |
| R7 | citaprevia | GET `/citaprevia/chunk-QQCODXCQ.js` | 200 → `chunk-QQCODXCQ.js` |
| R8 | citaprevia | GET `/citaprevia/chunk-BGAE7MYP.js` | 200 → recortes en `chunk-BGAE7MYP-excerpt.js` |

Ambos chunks siguen con `Last-Modified: Tue, 24 Nov 2026 12:53:43 GMT`, el mismo build que la ronda original.
