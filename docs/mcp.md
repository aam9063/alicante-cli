# Servidor MCP (`docs/mcp.md`)

> Fuente de verdad: el registro real, no la memoria. Este fichero deriva de
> `internal/mcp` (`registry.go`, `tools_*.go`, `resources.go`, `prompts.go`,
> `http.go`, `server.go`) y de `internal/cli/mcp.go`. La lista de herramientas
> se contó nombre a nombre contra el registro y `internal/mcp/registry_test.go`:
> **67 herramientas sin flags** (62 de lectura y 5 mutantes) y **73 con
> `--allow-tramitar`** (las 67 más las 6 de tramitar). La decisión del dueño
> del 2026-12-18 (MCP-05) sustituye al bullet de `docs/ARRANQUE.md` §9/D-05 sin
> editar `docs/ARRANQUE.md`; vive en el Log de `odd/tasks/MCP-05-paridad.md`,
> en el ADR 0023, en `AGENTS.md` §5.1 y aquí.
>
> Referencias: [docs/cli-spec.md](cli-spec.md) (sobre de §6.1, sobre de error
> de §6.3 y `handoff` de §6.4, que son los mismos que responde cada
> herramienta), [docs/feature-map.md](feature-map.md),
> [docs/adr/0023-d-23-paridad-cli-mcp-con-elicitation.md](adr/0023-d-23-paridad-cli-mcp-con-elicitation.md).

## 1. Arranque y transportes

`alicante mcp` (grupo HERRAMIENTAS) es el comando que sirve el servidor; su
cuerpo vive en `internal/cli/mcp.go` y el servidor en `internal/mcp`. La ayuda
del comando presenta los tres usos:

>   alicante mcp                       (un agente conecta por stdio)
>   alicante mcp --http                (el mismo servidor en http://127.0.0.1:7861/mcp)
>   alicante mcp --http --http-addr 0.0.0.0:9000 --token <secreto>

### stdio (por defecto)

- La entrada y la salida estándar son el canal del protocolo (SDK MCP oficial de Go, `modelcontextprotocol/go-sdk/mcp`).
- **stdout lleva solo tramas del protocolo**: el comando no imprime índice, banner ni diagnóstico propio; todo el diagnóstico va a stderr.
- Flags que no aplican en stdio son error de uso, no silencio: si se pasa `--http-addr` o `--token` sin `--http`, el comando responde «--http-addr y --token solo tiene sentido con --http» con el código de uso.

### `--http` (streamable HTTP)

Implementado en `internal/mcp/http.go` (MCP-03, D-11), tal como está hoy:

- **Dirección por defecto: loopback.** `127.0.0.1:7861` (`DefaultHTTPAddr`); el endpoint es `/mcp`. `--http-addr` cambia la dirección en forma `host:puerto`.
- **El token es obligatorio fuera de loopback y falla cerrado.** `HTTPOptions.validate` se ejecuta antes de abrir ningún socket: una dirección no loopback (incluidos `0.0.0.0` y `:puerto`, que no cuentan como loopback) sin `--token`/`ALICANTE_MCP_TOKEN` es un error de uso y **el socket no se abre**. Loopback son solo `127.0.0.0/8`, `::1` y `localhost`.
- **`--allow-tramitar` con `--http` exige además el token, también en loopback** (comprobación propia de `internal/cli/mcp.go`): sin él, error de uso y sin socket.
- El token se compara en **tiempo constante** (SHA-256 de ambos valores vía `crypto/subtle`) y **nunca se imprime ni se registra**; se toma de `--token` o de la variable `ALICANTE_MCP_TOKEN` (la persona lo provee; el binario no inventa ni persiste ninguno). El anuncio del puerto va a stderr.
- El transporte es **sin estado y con respuestas JSON** (`Stateless: true`, `JSONResponse: true`): una petición, una respuesta, sin flujo SSE que mantener abierto. Límite de cuerpo 1 MiB. La defensa anti DNS-rebinding del SDK (403 ante Host no local) queda activa y nunca se desactiva.
- Sin token configurado (loopback por defecto) el guard de bearer ni se instala: no hay secreto que presentar. Con token, el check de `Authorization: Bearer` es el middleware más externo: una petición sin autenticar no llega al protocolo.

### Conectar tu agente

Con `alicante` en el `PATH`, por stdio y sin puertos ni tokens:

| Agente | Cómo se conecta |
|---|---|
| Claude Code | `claude mcp add alicante --scope user -- alicante mcp` |
| Codex | `codex mcp add alicante -- alicante mcp` |
| GitHub Copilot (CLI y VS Code) | `copilot mcp add alicante -- alicante mcp` |
| OpenCode | `opencode mcp add alicante -- alicante mcp` |
| Gemini CLI | `gemini mcp add -s user alicante alicante mcp` |
| Pi | `pi mcp add alicante -- alicante mcp` |
| Muse Code | bloque `mcp_servers` de `~/.config/muse/settings.json` ([ejemplo](#muse-code)) |
| Claude Desktop, Cursor y otros | el JSON `mcpServers` de abajo |

```json
{
  "mcpServers": {
    "alicante": {
      "command": "alicante",
      "args": ["mcp"]
    }
  }
}
```

Comprobado el 2026-12-23 con la v0.2.1 y configuraciones aisladas en Windows: Codex 0.180.0,
OpenCode 1.19.6, Gemini CLI 0.74.1 y Pi 1.11.0 arrancan el servidor y conectan;
Claude Code 2.1.357 y GitHub Copilot CLI 1.0.129 registran la entrada (la
conexión no se probó en esa sesión). Muse Code, VS Code, Cursor y Claude Desktop
siguen su documentación, sin ejecutarlos.

- **Ruta**: un cliente gráfico no siempre hereda el `PATH` de la terminal. Si no
  encuentra el programa, pon en `command` la ruta completa, la que dan
  `command -v alicante` o, en Windows, `where.exe alicante`:
  `C:\\Users\\<tú>\\bin\\alicante.exe`, con las barras dobles del JSON.
- **Si el fichero ya existe**, añade solo la entrada `alicante` dentro de
  `mcpServers` (o de `mcp_servers`); no lo sustituyas.
- **Tramitar**: las seis herramientas de tramitar solo aparecen si el servidor
  arranca con `alicante mcp --allow-tramitar` (§4).
- **Codex**: la entrada queda en `~/.codex/config.toml`, que comparten la CLI, la
  extensión del IDE y la aplicación de escritorio
  ([documentación](https://learn.chatgpt.com/docs/extend/mcp)).
- **GitHub Copilot**: la entrada queda en `~/.copilot/mcp-config.json`. VS Code
  documenta ese mismo fichero para Copilot, así que no hace falta otra receta; el
  `.vscode/mcp.json` antiguo usa la clave `servers`, no `mcpServers`
  ([documentación](https://code.visualstudio.com/docs/agents/reference/mcp-configuration)).
  Hace falta una versión con `copilot mcp`; en una antigua, usa `/mcp add` dentro
  de la sesión. El agente en la nube de GitHub corre en otra máquina y no ve el
  binario de la tuya.
- **OpenCode**: la 1.x escribe en la configuración global. La documentación de la
  2.x pide `--global` para eso; sin él, solo vale para el proyecto
  ([documentación](https://opencode.ai/docs/mcp-servers/)).
- **Gemini CLI**: en una carpeta sin confianza el servidor sale desactivado.
- **Instinct**: no publica una forma de añadir un servidor MCP propio, así que no
  hay receta que dar.

#### Muse Code

No documenta un `muse mcp add`: el servidor se declara en
`~/.config/muse/settings.json`, o en `$XDG_CONFIG_HOME/muse/settings.json` si esa
variable existe
([documentación](https://dev.meta.ai/docs/muse-code/extending)):

```json
{
  "schema_version": 1,
  "mcp_servers": {
    "alicante": {
      "transport": "stdio",
      "command": "alicante",
      "args": ["mcp"],
      "mode": "optional"
    }
  }
}
```

Sin `schema_version` Muse Code rechaza el fichero. `mode` es `required` por
defecto y aborta la sesión si el servidor no arranca; con `optional` solo avisa.

#### La skill

La skill enseña al agente a consultar con la CLI y a reservar cita solo con tu
«sí». Con Node:

```sh
npx skills add aam9063/alicante-cli -g          # elige los agentes de una lista
```

Sin Node, la sirve el propio binario. `~/.agents/skills` lo leen Codex, GitHub
Copilot, OpenCode, Gemini CLI y Muse Code; para Claude Code, cambia `.agents` por
`.claude`:

```sh
mkdir -p ~/.agents/skills/alicante
alicante skills > ~/.agents/skills/alicante/SKILL.md
```

En Windows, desde PowerShell, deja la redirección a `cmd`: el `>` de Windows
PowerShell 5.1 cambia la codificación y el fichero ya no empieza por `---`.

```powershell
mkdir -Force "$env:USERPROFILE\.agents\skills\alicante"
cmd /c 'alicante skills > "%USERPROFILE%\.agents\skills\alicante\SKILL.md"'
```

#### Si el agente no sabe preguntar

Reservar o anular una cita y presentar un trámite piden tu «sí» por
*elicitation*. Con un cliente que no la soporta la herramienta no actúa: responde
`confirmation_required` con el comando exacto para que lo ejecutes tú (§4).

## 2. Las reglas y la decisión del dueño (2026-12-18)

De `docs/ARRANQUE.md` §9 siguen vigentes **tramitar** (D-16), el **transporte
HTTP** (D-11) y la salvaguarda de siempre: el `confirm` del agente no vale
nunca; la persona dice sí por *elicitation* de MCP.

> - **Tramitar en MCP, solo con `alicante mcp --allow-tramitar`** (D-16). Sin el flag, ninguna de estas herramientas se registra. Con él: `tramitar_plan`, `tramitar_status` y `tramitar_shot` (lectura); `tramitar_start`, `tramitar_fill` y `tramitar_click` marcadas `destructiveHint: true`. `tramitar_click` sobre un botón que presenta **no acepta un `confirm` del agente**: pide confirmación a la persona por *elicitation* de MCP, enseñando la captura y el resumen; si el cliente no soporta elicitation, devuelve `confirmation_required` y el agente tiene que pedirle a la persona que ejecute el `click --confirm` en la CLI. Las salvaguardas de 5.5 son las mismas en MCP.

> - Transporte HTTP copiado de trafico-cli (loopback por defecto, token fuera de loopback). Con `--http`, `--allow-tramitar` exige además `--token`.

El bullet de §9 que prohibía `appointments_book`/`appointments_cancel` (D-05)
queda **sustituido por la decisión del dueño del 2026-12-18** (S1 de
MCP-05), sin editar `docs/ARRANQUE.md`:

> a ver quiero que tenga lo mismo que la cli y vayan de la mano al mismo ritmo
>
> Paridad total, también escrituras de cita y watch

La parte que **no** cambia: las escrituras contra terceros son siempre tras el
«sí» de la persona; en MCP ese sí viaja por elicitation y un `confirm` del
agente se rechaza como argumento desconocido. Con `--allow-tramitar` solo se
añaden las seis herramientas de tramitar.

### Cómo lo impone el registro (`internal/mcp/registry.go`)

- Sin `--allow-tramitar`, las **únicas** herramientas mutantes son
  `appointments_book` y `appointments_cancel` (siempre con sus manejadores de
  elicitation y operación: el registro rechaza una que no los traiga) y
  `watch_add`, `watch_run` y `watch_remove` (escrituras locales de la
  configuración de vigilancias, sin `--confirm` en la CLI). Cualquier otra
  herramienta mutante se rechaza con el error de registro.
- Con `--allow-tramitar` se añaden exactamente las seis de tramitar (D-16):
  las tres de lectura y las tres mutantes de `destructiveHint`.
- Otras comprobaciones del registro: nombre no vacío, handler presente,
  esquema de entrada presente, descripción presente, y nombres duplicados
  rechazados.
- Las anotaciones al SDK las pone `sdkTool` en `server.go`: toda herramienta
  de lectura declara `readOnlyHint: true`; toda mutante declara
  `readOnlyHint: false` y `destructiveHint: true`.
- Cada respuesta de herramienta es el JSON del contrato de la CLI: el sobre de
  §6.1 en éxito y el de §6.3 en error tipado ([docs/cli-spec.md](cli-spec.md)).
- `internal/mcp/parity_test.go` recorre las familias de
  `internal/cli/commands.go` y falla si una familia no tiene herramienta MCP
  salvo las excepciones documentadas: `mcp`, `skills`, `schema` (infraestructura
  local, no fuentes de datos) y `parking` (MOV-03), `book` (DEP-08) y `school`
  (DEP-05) (comandos de la CLI pendientes, sin cuerpo todavía). El mensaje
  nombra la familia y la herramienta que falta.

## 3. Herramientas de lectura (62 sin flags, 65 con `--allow-tramitar`)

Todas con `readOnlyHint: true`. Nombres en inglés, descripciones en español.

**Citas y trámites — `tools_cita.go`, `tools_tramites.go` (10)**

- `appointments_services` · `appointments_slots` · `appointments_next` · `appointment_show`
- `procedures_search` · `procedure_show` · `access_link` · `jobs_list` · `job_show` · `search` (buscador universal, sobre el índice de comandos)

**Normativa y publicaciones — `tools_normativa.go` (9)**

- `notices_list` · `regs_list` · `regs_search` · `reg_show` · `regs_drafts` · `urban_regs_search` · `news` · `events` · `bulletin_list`

**Ayuntamiento y dinero público — `tools_dinero.go` (7)**

- `council_next` · `council_show` · `contracts_list` · `budget_show` · `taxes_calendar` · `holidays` · `deadline_compute`

**Ciudad y vivienda — `tools_ciudad.go` (18)**

- `bus_stops` · `bus_arrivals` · `bus_route` · `beaches` · `places` · `place_show` · `street` · `towing` · `lost_found` · `report_issue` · `doctor` · `zbe` · `water_outages` · `housing_programs` · `housing_census` · `housing_requirements` · `housing_calls` · `housing_promotions`

**Deportes — `tools_deportes.go` (9)**

- `sports_facilities` · `sports_account` · `sports_track` · `sports_calendar` · `sports_courses` · `sports_swim` · `sports_prices` · `sports_refund` · `sports_entities`

**Huecos de paridad cerrados en MCP-05 — `tools_gaps.go` (8)**

- `grants_list` (subvenciones, BDNS) · `air` (calidad del aire, estaciones de Alicante)
- `tram_stops` · `tram_arrivals` (el TRAM: paradas y próximos del horario GTFS; dos herramientas espejo de las dos vistas del comando `tram`, que no tiene subcomandos propios)
- `pools_list` (bolsas de empleo temporal; sirve convocatorias, estados y documentos, nunca los integrantes)
- `recycling_ecoparks` · `recycling_bulky` (lo que el comando `recycling` sirve: las localizaciones del ecoparque y el handoff de enseres; el calendario semanal de ecopuntos no se sirve porque la concesionaria lo publica como PDF imagen y `meta.notice` lo dice)
- `pharmacies` (handoff al buscador y teléfono del Colegio; nunca el turno copiado)

**Vigilancias — `tools_watch.go` (1 de lectura)**

- `watch_list` (las vigilancias guardadas; sin red)

Divergencias honestas frente a la lista histórica de §9 del ARRANQUE:

- §9 nombra `transit_arrivals`, que en el registro real es `bus_arrivals` (MOV-01); `air` y `grants_list` ya existen desde MCP-05.
- §9 no nombraba varias que ya existían (`zbe`, `water_outages`, `housing_*`, `sports_*`, `report_issue`, `lost_found`, `places`, `street`…) ni las de MCP-05 (`tram_*`, `pools_list`, `recycling_*`, `pharmacies`, `watch_*`).

## 4. Herramientas mutantes y escrituras con elicitation

### Citas: `appointments_book` y `appointments_cancel` (siempre registradas)

Dos herramientas mutantes (`destructiveHint: true`) en `tools_cita_write.go`,
siempre registradas como en la CLI, con las salvaguardas de la decisión del
dueño:

- **Nunca leen un argumento `confirm` del agente**: el esquema no lo lleva y el
  lector de argumentos lo rechaza como argumento desconocido (uso 2).
- **La persona dice sí por elicitation de MCP**. El resumen que ve lleva la
  gestión/servicio (nombre y `ÁREA-COLA`), fecha, hora, oficina y el documento
  **enmascarado como lo enmascara la CLI** (`***678Z*`). Nunca el documento en
  claro.
- **Sin soporte de elicitation** del cliente responden
  `confirmation_required` (2) con el comando exacto de la CLI
  (`alicante cita reservar … --confirm` / `alicante cita anular --code … --document … --confirm`).
- **Tras aceptar**, ejecutan el mismo caso de uso de `internal/app` que la CLI
  (`AppointmentBook`/`AppointmentCancel` con `Confirm: true`): una sola
  petición, sin reintentos. Declinar, cancelar o aceptar sin marcar el booleano
  no envía nada.
- **Elicitación atada a la operación** (patrón RES-01): el servidor emite un
  token de estado aleatorio, lo gasta una sola vez y guarda el snapshot de los
  argumentos de la operación; un reintento con token forjado o que nombra otra
  operación (otra fecha, otro perfil, otro código…) se sirve como primera
  pasada, no actúa y **no consume** la elicitación válida. Los argumentos se
  validan antes de consumir el token.

### Vigilancias: `watch_add`, `watch_run`, `watch_remove` (siempre registradas)

Espejo de los subcomandos `add`, `run` y `rm` de la CLI sobre las mismas
funciones de `internal/app` (`WatchAdd`, `WatchRun`, `WatchRemove`), con
`destructiveHint: true` y `watch_list` de lectura. **No piden elicitation donde
la CLI no lleva `--confirm`** (ninguno de los cuatro subcomandos lo lleva): un
`confirm` del agente sería argumento desconocido. `watch_run` no añade ninguna
escritura de red: el motor solo lee las fuentes servidas y entrega por los
sinks que la persona configuró al guardar la vigilancia (un sink sin su
credencial falla cerrado). En MCP el sink `stdout` no escribe en el canal del
protocolo: va a `io.Discard` y el recuento queda en el resultado.

### Tramitar: solo con `--allow-tramitar` (D-16)

Seis (MCP-04), en `tools_tramitar.go`: tres de lectura y tres mutantes
(`destructiveHint: true`). Todas adaptan `internal/app`: el catálogo, la sesión
y las diez salvaguardas las decide la capa de aplicación, no este fichero.
Nunca sale en una respuesta la URL de conexión del navegador (salvaguarda 7).

| Herramienta | Lectura/escritura | Qué hace |
|---|---|---|
| `tramitar_plan` | lectura | El plan de un trámite del catálogo (`id` de `procedures_search` o `procedures do list`): pasos, dominios de identificación y de sede, lo que la persona debe tener a mano y las diez salvaguardas. Argumento `browser`: `none`, `agent`, `cli` o `auto`. |
| `tramitar_status` | lectura | El estado en vivo de una sesión de `tramitar_start`: fase (`identification`, `form`, `signature`, `receipt`, `page`, `outside`), lo que toca ahora y, en formulario, campos y botones de la página. |
| `tramitar_shot` | lectura | Captura de la página de una sesión para que la persona revise antes de su sí; en dominio de identificación o fuera de sede el guard la rechaza. |
| `tramitar_start` | **escritura** (`destructiveHint`) | Abre la sesión en el navegador del CLI; responde el identificador de sesión. La persona se identifica y firma en la ventana, no el agente. |
| `tramitar_fill` | **escritura** (`destructiveHint`) | Escribe en los campos del formulario los datos que la persona confirmó, en orden; nunca en campos de contraseña, PIN, OTP, tarjeta o IBAN (`forbidden_field`); los valores no se devuelven nunca. |
| `tramitar_click` | **escritura** (`destructiveHint`) | Pulsa una vez el botón cuyo texto salió en `tramitar_status`; un botón que presenta exige elicitation y un botón de firma no se pulsa nunca. |

### El flujo de `tramitar_click` (elicitation, SEP-2322)

El sí de la persona cruza por la **elicitation de la conexión MCP, nunca por un argumento del agente**. Tal como está implementado (protocolo 2026-07-28: el servidor no puede iniciar una petición mientras sirve una):

1. **Primera pasada sin `confirm`:** un botón de navegación pasa; uno que **presenta el trámite** se rechaza sin pulsar nada y la capa de aplicación adjunta a su error la captura de lo que se presentaría.
2. **Cliente sin capacidad de elicitation:** la herramienta responde `confirmation_required` (código 2) con el comando que la persona ejecuta: `alicante procedures do click <sesión> <texto> --confirm`, tras revisar lo que se va a presentar.
3. **Cliente con elicitation:** la herramienta responde un *input-required* (SEP-2322) con la petición `confirmar` y el esquema `{confirm: boolean}` («Márcalo solo si la persona revisó la captura de lo que se va a presentar y dijo sí»). El cliente cumple la elicitation — su handler pregunta a la persona — y **repite la llamada** con la respuesta; el servidor la honra solo contra la elicitation pendiente (token de estado emitido por el servidor, one-shot, y snapshot de la sesión y el texto exacto del botón; un intento con respuestas sin elicitación pendiente o de otra operación es una primera pasada limpia: se vuelve a preguntar, nada se pulsa y no se consume la entrada válida).
4. **Veredicto:** aceptar con el booleano marcado pulsa el botón **una vez**; declinar, cancelar o aceptar sin marcarlo no pulsa nada y lo dice, con la captura a mano.

Salvaguardas que el handler respeta tal cual: un botón de firma (`signature_button`) no se pulsa nunca, ni aquí ni por elicitation; el argumento `confirm` del agente se rechaza como argumento desconocido, sea cual sea su valor; sin reintentos (un clic que no cambia la página se para). El mensaje de la elicitation lo escribe esta capa y nunca arrastra la cláusula «repite con `--confirm`» del rechazo de la CLI, para que un agente no intente inventarse el flag.

## 5. Resources

Dos plantillas de resource (MCP-02, `internal/mcp/resources.go`), MIME `text/plain; charset=utf-8`, de solo lectura. Sirven el texto **indexado** de la normativa — el índice lo rellena `alicante regs sync`, que se ejecuta desde la CLI, nunca desde el servidor — byte por byte, sin resumir ni parafrasear:

- `alicante://regs/{id}` — la norma completa, artículo a artículo en el orden de la norma, artículos separados por línea en blanco.
- `alicante://regs/{id}/articles/{n}` — un artículo concreto, tal cual.

Honestidad de los errores: un URI fuera de las dos formas es error de uso; un número de artículo fuera de rango (o una norma/artículo sin texto indexado) responde error — nunca el artículo más cercano, nunca un contenido vacío — con la sugerencia de ejecutar `alicante regs sync`.

## 6. Prompts

Tres plantillas de prompt (MCP-02, `internal/mcp/prompts.go`). Arman el mensaje del agente y **no ejecutan nada** (sin datos inventados, sin red, sin promesas que la CLI no cumpla):

- `normativa_pregunta` (arg `tema`, requerido) — «¿qué dice la normativa municipal de Alicante sobre…?»: busca con `regs_search` y cita el texto exacto de los dos resources; si el índice no contiene nada, se dice tal cual: no inventar, no resumir, no parafrasear.
- `oposicion_estado` (arg `convocatoria`, requerido; formato `AÑO/NCONV`, p. ej. `2025/34`) — «¿cómo va mi oposición?»: consulta con `job_show` y presenta el historial **tal como este programa lo ha observado**, no lo deducido.
- `cita_preparar` (arg `gestion`, requerido) — «prepárame una cita»: lista servicios con `appointments_services`, consulta huecos con `appointments_slots`/`appointments_next`, y si la persona dice sí llama a `appointments_book` (o `appointments_cancel` para anular), que le preguntan por elicitation y nunca aceptan un `confirm` del agente; si el cliente no soporta elicitation, le da el comando exacto `alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM --profile NOMBRE --confirm` para que lo ejecute ella.

## 7. Identidad del servidor

De `internal/mcp/server.go`: nombre e identidad de la implementación con `Title: "Ayuntamiento de Alicante"`, la versión del binario en `initialize`, instrucciones del servidor derivadas del registro (siempre nombran `appointments_book`/`appointments_cancel` y las de watch con sus salvaguardas; con `--allow-tramitar` añaden las de tramitar), y un registro de elicitations pendientes que vive mientras el servidor sirve (una misma instancia de servidor y registro para ambas transportes). El registro recorre el mismo servidor en stdio y en HTTP: mismas herramientas con sus anotaciones, mismos resources y mismos prompts.

## 8. Pendientes declarados

- El proveedor de navegador `browserbase` de `tramitar_start` está **fuera de alcance por decisión del dueño** (2026-12-21): no hay navegador remoto ni trámite autónomo. El enum de `provider` lo sigue aceptando, y responde `browser_unavailable` (código 6) con un mensaje honesto que remite a `local`, `cdp` con `ALICANTE_BROWSER_CDP` (el CLI abre la URL de inicio en el navegador de la persona para que se identifique con Cl@ve o certificado y siga ella) o al handoff. Sin cambio de esquema. `--allow-tramitar` sigue solo como flag de `mcp`, como está declarado.
- Los comandos de la CLI sin cuerpo todavía (`parking` de MOV-03, `book` de DEP-08 y `school` de DEP-05) no tienen herramienta MCP: están en la lista de excepciones documentada del test de paridad y saldrán de ella cuando su tarea implemente el comando y su herramienta.
- `transit_arrivals` de la lista histórica de §9 es `bus_arrivals` en el registro real (MOV-01).
- El bullet de `docs/ARRANQUE.md` §9/D-05 que decía que `appointments_book` y `appointments_cancel` no existen en MCP queda **sustituido por la decisión del dueño del 2026-12-18** (ADR 0023 y Log de MCP-05) sin editar `docs/ARRANQUE.md`.
- Las herramientas de vigilancias no piden elicitation porque la CLI no lleva `--confirm` en `watch add/run/rm`; un `confirm` del agente se rechaza como argumento desconocido.
- El smoke de servidor (`make mcp-smoke`) es la verificación punta a punta del contrato; esta página documenta el registro y las salvaguardas tal como están en el código.
