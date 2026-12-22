# Contrato de la CLI (`docs/cli-spec.md`)

> Fuente de verdad: el binario y el código, no este documento. Este fichero
> deriva de `internal/cli`, `internal/output`, `internal/errs` y del binario
> ejecutado (`make build`; `bin/alicante --help`). Si este documento y el
> binario se contradicen, manda el binario; aquí se dice qué queda pendiente.
>
> Cómo reproducir lo que se documenta: `make build` y después
> `bin/alicante --help` (índice agrupado), `bin/alicante <comando> --json`
> (contrato), `echo $?` (códigos de salida). Referencias: [docs/ARRANQUE.md](ARRANQUE.md)
> (§5.1 comandos, §6 contrato para agentes), [docs/feature-map.md](feature-map.md)
> (comando → fuente → código).

## 1. Modos de arranque

`alicante` sin argumentos decide por terminal, no por flag:

- **Persona en terminal** (stdin y stdout terminales, sin `--json` ni `--jsonl`, hook de TUI instalado): abre la TUI (`internal/tui`). Esto es el hook `RunTUI` que instala `cmd/alicante`; `internal/cli` no puede importar `internal/tui`.
- **Cualquier otro caso** (tubería, CI, agente, `--json`): imprime el **índice agrupado** a stdout. Es el mismo bloque que la ayuda de la raíz: `alicante --help` y `alicante help` a secas imprimen el índice.

Observado con el binario: `bin/alicante --help` imprime exactamente el índice agrupado con su cabecera `ALICANTE-CLI · el Ayuntamiento de Alicante desde la terminal v0.1.0` y el pie `  /  buscar en todo       ?  ayuda       q  salir`.

## 2. Grupos, comandos y alias

Cada comando tiene un **nombre inglés** (D-01) y **alias en español**, que son los que muestra el índice. Los grupos y sus filas viven en `internal/cli/index.go` (`indexGroups`, orden congelado por golden en `internal/cli/testdata/golden/index.txt`); la tabla de registro es `internal/cli/commands.go`.

| Grupo (id de `help TEMA`) | Comando (alias del índice) | Atajo TUI |
|---|---|---|
| `citas` — CITAS Y TRÁMITES | `appointments` (`cita`) · `procedures` (`tramites`) · `do` (`tramitar`) · `access` (`acceder`) | 1–4 |
| `normativa` — NORMATIVA Y PUBLICACIONES | `regs` (`normativa`) · `urban` (`urbanismo`) · `notices` (`edictos`) · `bulletin` (`boletin`) · `news` (`noticias`) · `events` (`agenda`) | 5–8; `noticias`/`agenda` sin atajo |
| `empleo` — EMPLEO PÚBLICO | `jobs` (`oposiciones`) · `pools` (`bolsas`) | 9–10 |
| `vivienda` — VIVIENDA | `housing` (`vivienda`) | 11 |
| `deportes` — DEPORTES | `calendar` (`calendario`) · `courses` (`cursos`) · `track` (`pista`, `atletismo`) · `book` (`reservar`) · `school` (`escolar`, `deporte-escolar`) · `entities` (`entidades`) | 12–17; `swim` (`natacion`), `prices` (`precios`), `refund` (`devoluciones`), `facilities` (`instalaciones`), `account` (`cuenta`) sin atajo |
| `dinero` — AYUNTAMIENTO Y DINERO PÚBLICO | `council` (`pleno`) · `contracts` (`contratos`) · `grants` (`subvenciones`) · `budget` (`presupuesto`) · `taxes` (`tributos`) · `deadline` (`plazo`) · `holidays` (`inhabiles`) | 18–23; `holidays` sin atajo |
| `ciudad` — CIUDAD | `bus` · `tram` · `parking` · `air` (`aire`) · `beaches` (`playas`) | 24 |
| `vida-diaria` — VIDA DIARIA | `pharmacies` (`farmacias`) · `recycling` (`reciclaje`) · `water` (`agua`) · `zbe` · `towing` (`grua`) · `places` (`equipamientos`) · `street` (`calle`) · `lost-found` (`objetos-perdidos`) · `report-issue` (`aviso`) | 25–31 |
| `herramientas` — HERRAMIENTAS | `search` (`buscar`) · `watch` (`vigilar`) · `doctor` · `mcp` · `skills` · `schema` | sin atajo |

Notas verificadas en el código:

- `help [TEMA]` (alias `ayuda`), grupo `herramientas`: sin tema imprime el índice; con el id de un grupo imprime esa sección; con un comando o alias imprime su página de ayuda. La ruta de familia repite el cuerpo: `procedures do` == `tramitar`, `jobs pools` == `bolsas`, `sports calendar` == `calendario` (el builder cuelga un comando de ruta bajo la raíz de familia y re-despacha).
- Un comando desconocido responde: `Comando desconocido: «zzz». Ejecuta `alicante help` para ver el índice.` con el código 2 (observado con `bin/alicante zzz`).
- `doctor` no lleva subcomandos propios; su flag `--clean` borra entera la raíz `sesiones/` de tramitar (ficha, fichero 0600 de conexión, perfil y capturas de todas las sesiones) antes de diagnosticar, sin tocar la configuración, la caché ni la base local, y un argumento posicional sigue siendo error de uso (2). La comprobación `tramitar-sessions` cuenta las sesiones abiertas y nombra `alicante doctor --clean`.
- La lista completa y con enlaces a fuentes es [docs/feature-map.md](feature-map.md).

## 3. Flags globales (persistentes)

Registrados en `internal/cli/cli.go` (`addCommonFlags`), como flags persistentes de la raíz: los acepta **cualquier** comando. Se listan tal como imprime cobra:

| Flag | Tipo | Descripción (verbatim de `--help`) |
|---|---|---|
| `--json` | bool | `escribe la salida como JSON del contrato` |
| `--jsonl` | bool | `escribe la salida como JSONL, un resultado por línea` |
| `--limit` | int | `limita el número de resultados` |
| `--since` | string | `solo resultados desde esta fecha (AAAA-MM-DD)` |
| `--until` | string | `solo resultados hasta esta fecha (AAAA-MM-DD)` |
| `--grep` | string | `filtra por texto plano, sin expresiones regulares` |
| `--refresh` | bool | `ignora la caché y vuelve a consultar la fuente` |
| `--offline` | bool | `usa solo la caché y el índice local, sin red` |
| `--lang` | string | `idioma de la salida: es o va; va aún no está traducido y sale en castellano (D-09)` (por defecto `es`; otro valor sale con código 2) |
| `--quiet` | bool | `silencia los mensajes de progreso` |

Flags y variables de entorno específicas de `mcp`: [docs/mcp.md](mcp.md).

### Variables de entorno

| Variable | Efecto | Dónde está |
|---|---|---|
| `NO_COLOR` | **Pendiente.** Referida en `internal/cli/cli.go` solo como comentario: «NO_COLOR and ALICANTE_NO_BANNER never reach this decision: they only change what the home screen draws». El efecto real lo implementa `internal/tui/banner.go`: `NO_COLOR` a cualquier valor desactiva el ANSI y el banner cae a su rampa de sombras. | `internal/tui/banner.go` |
| `ALICANTE_NO_BANNER` | A cualquier valor quita el banner de la pantalla de inicio de la TUI, nombre incluido; nunca quita el índice. Solo afecta a la TUI. | `internal/tui/banner.go` |
| `ALICANTE_MCP_TOKEN` | Token del transporte HTTP del servidor MCP cuando no se pasa `--token`. | `internal/cli/mcp.go` |
| `ALICANTE_BROWSER_CDP` | Endpoint `ws://…` del proveedor de navegador `cdp` en tramitar. | `internal/browser/browser.go` |
| `ALICANTE_DEBUG` | Activa el log de depuración con el valor `1` o `true` (sin distinguir mayúsculas en `true`); cualquier otro valor lo deja apagado. Las líneas de diagnóstico van **solo a stderr**, nunca a stdout (§8); con la variable sin poner, la salida de hoy queda byte a byte igual. La línea de arranque repite el argv con los valores de los flags con secreto enmascarados (`--token ***`, también en la forma `--token=…`; por defensa, cualquier flag cuyo nombre lleve token/secret/password queda enmascarado) y nunca imprime el valor. Puntos cableados: el arranque del proceso (versión y argv, en `Main`), la resolución de la ruta de la base local (índice de normativa y estado de las vigilancias, en `internal/app`), y el cliente HTTP de las fuentes (`internal/httpx`): decisión de caché y de `--offline`, inicio y fin de cada intento con método, URL recortada (sin userinfo y con los valores P-07 de la consulta enmascarados), estado HTTP y duración. | `internal/output/debug.go`, `internal/cli/cli.go`, `internal/app/regs_index.go`, `internal/app/watch.go`, `internal/httpx/httpx.go` |

**Pendiente también:** ARRANQUE §5.2 menciona `--allow-tramitar` como flag global del CLI; hoy solo existe como flag de `mcp` (`internal/cli/mcp.go`). No hay flag global `--allow-tramitar` en `addCommonFlags`.

## 4. Sobre de éxito (ARRANQUE §6.1)

Citado verbatim de [docs/ARRANQUE.md](ARRANQUE.md) §6.1:

> Igual que trafico-cli: texto legible por defecto, `--json` para un único valor, stderr para diagnóstico. Toda respuesta:
>
> ```json
> {
>   "schema_version": "1",
>   "data": [...],
>   "meta": {
>     "source": "SRC-OPO",
>     "source_url": "https://w3.alicante.es/rrhh/oposiciones/",
>     "retrieved_at": "2026-12-10T09:12:03+01:00",
>     "published_at": null,
>     "age_seconds": 0,
>     "stale": false,
>     "license": null,
>     "attribution": "Ayuntamiento de Alicante",
>     "notice": null
>   }
> }
> ```

Implementación: `internal/output/output.go`. Comportamiento exacto verificado en el código y sus tests:

- `schema_version` se **fuerza** siempre a `"1"` (`output.SchemaVersion`), llame como llame el comando.
- `data` es **siempre** un array; un resultado vacío imprime `"data": []` y el comando sale 0.
- `meta` lleva exactamente estos nueve campos: `source`, `source_url`, `retrieved_at`, `published_at`, `age_seconds`, `stale`, `license`, `attribution`, `notice`. Lo que la fuente no da queda `null` (P-04).
- `age_seconds` lo calcula `Meta.WithAge` de un reloj explícito (nunca `time.Now` dentro del paquete); una edad negativa (desfase de reloj) se recorta a 0; `retrieved_at` imparsable ⇒ `age_seconds: null`.
- `stale` lo pone la capa de aplicación aplicando el TTL de cada fuente; `WithAge` no lo toca, de modo que la frescura no puede falsearse combinando ambos.
- Con `--json` la salida es un único valor con sangría de dos espacios y newline final.

### `--jsonl`

Citado verbatim de [docs/ARRANQUE.md](ARRANQUE.md) §6.1:

> Con `--jsonl`, cada línea es un sobre completo de §6.1: `{"schema_version":"1","data":[<un elemento>],"meta":{...}}`. La repetición de `meta` en cada línea es deliberada (P-08): un agente que empieza a leer a mitad del flujo ve igualmente `source`, `retrieved_at`, `age_seconds` y `stale`, y las líneas de un mismo lote nunca se contradicen (la edad se calcula una vez). Un resultado vacío no emite ninguna línea y el comando sale 0.

Implementación (`output.JSONL`): cada elemento de `data` sale compacto en su propia línea, cada línea lleva el mismo bloque `meta` del lote, y un sobre sin datos no escribe ninguna línea (el comando sigue saliendo 0).

## 5. Errores y códigos de salida (ARRANQUE §6.3)

Citado verbatim de [docs/ARRANQUE.md](ARRANQUE.md) §6.3:

> ```json
> {"error": {"type": "auth_required", "message": "Este trámite exige identificarse.", "exit_code": 3, "handoff": {...}}}
> ```
>
> | Código | Tipos | Significado |
> |---|---|---|
> | 0 | | Éxito (mira `meta.stale` y `meta.notice`) |
> | 1 | `internal` | Error inesperado (solo se muestra el tipo) |
> | 2 | `usage`, `cancelled`, `confirmation_required`, `phone_only`, `forbidden_field`, `signature_button`, `outside_sede` | Argumentos inválidos, falta `--confirm`, la gestión solo se pide por teléfono, o una salvaguarda de tramitar ha parado la acción |
> | 3 | `auth_required`, `person_action_required` | Hace falta Cl@ve o certificado (trae `handoff`), o la sesión de tramitar espera a la persona (identificarse, firmar, adjuntar) |
> | 4 | `not_found` | Cita, norma, convocatoria, sesión o vigilancia inexistente |
> | 5 | `rate_limited`, `blocked`, `upstream_unavailable` | 429, 403, página anti-bot o 5xx tras reintentos |
> | 6 | `network`, `source_unavailable`, `browser_unavailable` | Sin red y sin caché; o no hay navegador, proveedor o sesión para tramitar (vuelve al `handoff`) |
> | 7 | `source_changed` | La web cambió de forma (404 en URL conocida, HTML o JSON con forma inesperada). Mensaje con enlace a issue prellenada |
> | 130 | | Interrumpido |

Implementación (`internal/errs/errs.go`, `internal/cli/cli.go`), verificada:

- El mapa tipo→código de `errs.ExitCode` es exactamente la tabla: 1 `internal`; 2 `usage` `cancelled` `confirmation_required` `phone_only` `forbidden_field` `signature_button` `outside_sede`; 3 `auth_required` `person_action_required`; 4 `not_found`; 5 `rate_limited` `blocked` `upstream_unavailable`; 6 `network` `source_unavailable` `browser_unavailable`; 7 `source_changed`; 130 (`CodeInterrupted`, señal, sin sobre). Tipo desconocido ⇒ 1 como `internal`.
- El sobre de error se serializa a **stdout cuando hay `--json`**, y a **stderr como mensaje de texto** en modo legible. Observado con el binario: `bin/alicante zzz --json` imprime `{"error":{"type":"usage","message":"Comando desconocido: «zzz». Ejecuta `alicante help` para ver el índice.","exit_code":2}}` a stdout y sale 2.
- `internal` (y cualquier tipo fuera de la tabla) imprime siempre el mensaje genérico `Error inesperado.` en JSON, nunca la causa ni el `handoff`; la causa real va a stderr (campo `Detail`, que **nunca** se serializa en el sobre).
- El campo `handoff` del sobre es el objeto de §6.4 (solo con `omitempty`).
- El código 130 no lleva sobre: el proceso fue interrumpido por una señal.

## 6. Objeto `handoff` (ARRANQUE §6.4)

Citado verbatim de [docs/ARRANQUE.md](ARRANQUE.md) §6.4:

> ```json
> "handoff": {
>   "required": true,
>   "level": "high",
>   "methods": ["clave", "certificate"],
>   "url": "https://sedeelectronica.alicante.es/...",
>   "alternatives": [{"method": "certificate", "url": "..."}],
>   "instructions": "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
>   "clave_status": "ok | degraded | down | unknown",
>   "checked_at": "..."
> }
> ```

Implementación: `internal/output/handoff.go`; los campos serializados son exactamente los del ejemplo (`required`, `level`, `methods`, `url`, `alternatives`, `instructions`, `clave_status`, `checked_at`; `alternatives` lleva `method` y `url`). El `handoff` viaja dentro del sobre de error de §6.3 y es siempre una acción que la persona hace ella (identificarse, firmar, adjuntar): ningún flujo la sustituye.

## 7. `schema` (ARRANQUE §6.2)

Citado verbatim de [docs/ARRANQUE.md](ARRANQUE.md) §6.2:

> `alicante schema <nombre>` imprime el JSON Schema. Los tests validan la salida real contra él.

Implementación (`internal/cli/schema.go`, `internal/app/schema.go`), verificada:

- `alicante schema NOMBRE` escribe el documento byte por byte a stdout (el mismo fichero versionado en `schemas/`, incrustado en el binario; sin red).
- Es la **excepción** del contrato: imprime el esquema, no el sobre de §6.1. `--json` y `--jsonl` se aceptan y no cambian nada.
- Sin nombre (o con más de uno): error de uso que lista los disponibles; observado con el binario, sale 2 con `Indica un esquema: `alicante schema NOMBRE`, por ejemplo `alicante schema envelope`. Los disponibles son access, …, zbe.` en stderr.
- Los esquemas viven en `schemas/*.json` (por ejemplo `envelope.json`, `appointment.json`, `notice.json`, `handoff.json`); la validación de salida real contra ellos la hace `make golden`.

## 8. stdout vs stderr

Regla (§6.1 y AGENTS §5.1): **stdout solo lleva el resultado; el diagnóstico va a stderr.** Verificada en el código:

- `Main` recibe los dos flujos explícitos: resultado a stdout, diagnósticos (`output.Warnf`, mensajes de error en modo texto, `Detail`) a stderr. Sin terminal el mismo código corre: un agente o CI ve exactamente el modo texto.
- En `--json` el sobre de error sale por stdout (es el contrato); en modo legible, por stderr.
- El banner y el color solo con terminal en stdin y stdout; nunca con `--json`, en tubería o en CI (`internal/tui/banner_test.go` + test punta a punta). `NO_COLOR` y `ALICANTE_NO_BANNER` solo cambian lo que dibuja la pantalla de inicio, nunca el modo de salida.
- La TUI de inicio solo se abre con terminales en ambos extremos y sin `--json`/`--jsonl` (§1); en cualquier otro caso lo que sale por stdout es texto plano parseable.

## 9. Pendientes declarados

Nada inventado; lo que el binario no hace, se dice:

- `--allow-tramitar` como flag global del CLI: **no implementado**; solo existe en `mcp` (§3 y [docs/mcp.md](mcp.md)). El dueño decidió el 2026-12-21 dejarlo como está.
- El proveedor de navegador `browserbase` de tramitar (`--provider browserbase` en `procedures do start`/`tramitar iniciar` y `ALICANTE_BROWSER=browserbase`) está **fuera de alcance por decisión del dueño** (2026-12-21): no hay navegador remoto ni trámite autónomo. El nombre se sigue aceptando, pero responde `browser_unavailable` (código 6) con un mensaje honesto: `local` o `cdp` abren la URL de inicio en tu navegador para que te identifiques con Cl@ve o certificado y sigas tú, o se usa el handoff. Ningún esquema cambia.
- El código 7 (`source_changed`) con enlace a issue prellenada es el contrato de §6.3; su verificación punta a punta depende del recorrido en vivo, no se cubre aquí.
