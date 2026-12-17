# Servidor MCP (`docs/mcp.md`)

> Fuente de verdad: el registro real, no la memoria. Este fichero deriva de
> `internal/mcp` (`registry.go`, `tools_*.go`, `resources.go`, `prompts.go`,
> `http.go`, `server.go`), del comando `internal/cli/mcp.go` y de
> [docs/ARRANQUE.md](ARRANQUE.md) §9. La lista de herramientas se contó desde
> `internal/mcp/tools_*.go`: **53 herramientas de lectura hoy** (comprobado
> nombre a nombre; el binario no arranca un servidor en esta documentación,
> se deriva del registro y de `registry_test.go`).
>
> Referencias: [docs/cli-spec.md](cli-spec.md) (sobre de §6.1, sobre de error
> de §6.3 y `handoff` de §6.4, que son los mismos que responde cada
> herramienta), [docs/feature-map.md](feature-map.md).

## 1. Arranque y transportes

`alicante mcp` (grupo HERRAMIENTAS) es el comando que sirve el servidor; su
cuerpo vive en `internal/cli/mcp.go` y el servidor en `internal/mcp`. La ayuda
del comando (verbatim del `Long` registrado) presenta los tres usos:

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

## 2. Las reglas de ARRANQUE §9 (verbatim)

Citadas verbatim de [docs/ARRANQUE.md](ARRANQUE.md) §9. Son el contrato que el registro impone:

> - `appointments_book` y `appointments_cancel` **no** existen en MCP en la v1 (D-05). El agente da el comando de CLI a la persona o lo ejecuta solo si su propio harness pide confirmación humana.

> - **Tramitar en MCP, solo con `alicante mcp --allow-tramitar`** (D-16). Sin el flag, ninguna de estas herramientas se registra. Con él: `tramitar_plan`, `tramitar_status` y `tramitar_shot` (lectura); `tramitar_start`, `tramitar_fill` y `tramitar_click` marcadas `destructiveHint: true`. `tramitar_click` sobre un botón que presenta **no acepta un `confirm` del agente**: pide confirmación a la persona por *elicitation* de MCP, enseñando la captura y el resumen; si el cliente no soporta elicitation, devuelve `confirmation_required` y el agente tiene que pedirle a la persona que ejecute el `click --confirm` en la CLI. Las salvaguardas de 5.5 son las mismas en MCP.

> - Transporte HTTP copiado de trafico-cli (loopback por defecto, token fuera de loopback). Con `--http`, `--allow-tramitar` exige además `--token`.

> - Cada herramienta de lectura declara `readOnlyHint: true`. Un test recorre el registro y falla si, sin `--allow-tramitar`, aparece alguna herramienta mutante (`Mutating` flag, como en tus otros proyectos), y otro comprueba que con el flag solo aparecen las de tramitar y nunca las de cita.

### Cómo lo impone el registro (`internal/mcp/registry.go`)

- `add()` **rechaza** `appointments_book` y `appointments_cancel` siempre, con cualquier flag (D-05): el agente le da a la persona el comando de CLI.
- Un tool con `Mutating: true` se rechaza salvo que el servidor se construyó con `--allow-tramitar` (D-16). Sin el flag, las seis de tramitar ni siquiera existen como nombres.
- Otras comprobaciones del registro: nombre no vacío, handler presente, esquema de entrada presente, descripción presente, y nombres duplicados rechazados.
- Las anotaciones al SDK las pone `sdkTool` en `server.go`: toda herramienta declara `readOnlyHint: true` salvo las mutantes, que además llevan `destructiveHint: true`.
- Cada respuesta de herramienta es el JSON del contrato de la CLI: el sobre de §6.1 en éxito y el de §6.3 en error tipado ([docs/cli-spec.md](cli-spec.md)).

## 3. Herramientas de lectura (53 hoy)

Son todas las que registra `NewRegistry` sin `--allow-tramitar`, contadas desde los ficheros `internal/mcp/tools_*.go` (4 + 6 + 9 + 7 + 18 + 9 = 53). Todas con `readOnlyHint: true`. Nombres en inglés, descripciones en español.

**Cita y trámites — `tools_cita.go`, `tools_tramites.go` (10)**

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

Divergencias honestas frente a la lista de §9 del ARRANQUE (el plan histórico):

- §9 nombra `transit_arrivals`, `air` y `grants_list` que hoy no existen con ese nombre en el registro (o no tienen herramienta MCP); el registro real responde `bus_arrivals`, y `aire`/`subvenciones` no tienen herramienta MCP todavía.
- §9 no nombra varias que sí existen hoy (`zbe`, `water_outages`, `housing_*`, `sports_*`, `report_issue`, `lost_found`, `places`, `street`…). La lista de arriba es el registro; la de §9 es el plan de la v1.
- `farmacias` de guardia (la fila 25 del índice) **no tiene herramienta MCP hoy**.

## 4. Herramientas de tramitar (solo con `--allow-tramitar`)

Seis (MCP-04, D-16), en `internal/mcp/tools_tramitar.go`, en el orden del registro: tres de lectura y tres mutantes (`Mutating: true` ⇒ `readOnlyHint: false` + `destructiveHint: true`). Todas adaptan `internal/app`: el catálogo, la sesión y las diez salvaguardas las decide la capa de aplicación, no este fichero. Nunca sale en una respuesta la URL de conexión del navegador (salvaguarda 7).

| Herramienta | Lectura/escritura | Qué hace |
|---|---|---|
| `tramitar_plan` | lectura | El plan de un trámite del catálogo (id de `procedures_search` o `procedures do list`): pasos, dominios de identificación y de sede, lo que la persona debe tener a mano y las diez salvaguardas. Argumento `browser`: `none`, `agent`, `cli` o `auto`. |
| `tramitar_status` | lectura | El estado en vivo de una sesión de `tramitar_start`: fase (`identification`, `form`, `signature`, `receipt`, `page`, `outside`), lo que toca ahora y, en formulario, campos y botones de la página. |
| `tramitar_shot` | lectura | Captura de la página de una sesión para que la persona revise antes de su sí; en dominio de identificación o fuera de sede el guard la rechaza. |
| `tramitar_start` | **escritura** (`destructiveHint`) | Abre la sesión en el navegador del CLI; responde el identificador de sesión. La persona se identifica y firma en la ventana, no el agente. |
| `tramitar_fill` | **escritura** (`destructiveHint`) | Escribe en los campos del formulario los datos que la persona confirmó, en orden; nunca en campos de contraseña, PIN, OTP, tarjeta o IBAN (`forbidden_field`); los valores no se devuelven nunca. |
| `tramitar_click` | **escritura** (`destructiveHint`) | Pulsa una vez el botón cuyo texto salió en `tramitar_status`; la elicitación y el flujo de confirmación están abajo. |

### El flujo de `tramitar_click` (elicitation, SEP-2322)

El sí de la persona cruza por la **elicitation de la conexión MCP, nunca por un argumento del agente**. Tal como está implementado (protocolo 2026-07-28: el servidor no puede iniciar una petición mientras sirve una):

1. **Primera pasada sin `confirm`:** un botón de navegación pasa; uno que **presenta el trámite** se rechaza sin pulsar nada y la capa de aplicación adjunta a su error la captura de lo que se presentaría.
2. **Cliente sin capacidad de elicitation:** la herramienta responde `confirmation_required` (código 2) con el comando que la persona ejecuta: `alicante procedures do click <sesión> <texto> --confirm`, tras revisar lo que se va a presentar.
3. **Cliente con elicitation:** la herramienta responde un *input-required* (SEP-2322) con la petición `confirmar` y el esquema `{confirm: boolean}` («Márcalo solo si la persona revisó la captura de lo que se va a presentar y dijo sí»). El cliente cumple la elicitation — su handler pregunta a la persona — y **repite la llamada** con la respuesta; el servidor la honra solo contra la elicitation pendiente de esa sesión (un intento que llega con respuestas sin elicitation pendiente es una primera pasada limpia: se vuelve a preguntar, nada se pulsa).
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
- `cita_preparar` (arg `gestion`, requerido) — «prepárame una cita»: lista servicios con `appointments_services`, consulta huecos con `appointments_slots`/`appointments_next` y enseña el comando exacto `alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM --profile NOMBRE --confirm`; la reserva la ejecuta la persona (D-05).

## 7. Identidad del servidor

De `internal/mcp/server.go`: nombre e identidad de la implementación con `Title: "Ayuntamiento de Alicante"`, la versión del binario en `initialize`, instrucciones del servidor derivadas del registro, y un registro de elicitations pendientes que vive mientras el servidor sirve (una misma instancia de servidor y registro para ambas transportes). El registro recorre el mismo servidor en stdio y en HTTP: mismas herramientas con sus anotaciones, mismos resources y mismos prompts.

## 8. Pendientes declarados

- El proveedor de navegador `browserbase` de `tramitar_start` **no está disponible todavía** (TRAMITA-06): responde `browser_unavailable` y remite a `local`, `cdp` con `ALICANTE_BROWSER_CDP`, o el handoff.
- `farmacias` y las filas señaladas en §3 sin herramienta MCP: pendientes, no se inventan.
- El smoke de servidor (`make mcp-smoke`) es la verificación punta a punta del contrato; esta página documenta el registro y las salvaguardas tal como están en el código.
