# alicante-cli

![alicante-cli en la terminal: la TUI, oposiciones con el plazo abierto, cómputo de plazos y salida --json](docs/assets/launch.gif)

El Ayuntamiento de Alicante desde la terminal y desde cualquier agente: **CLI**
con TUI, salida legible y contrato `--json`/`--jsonl`, y **servidor MCP**
(stdio y HTTP) para conectar la misma información a un agente.

**Web del proyecto:** [alicante-cli.vercel.app](https://alicante-cli.vercel.app)

Reúne lo que el Ayuntamiento de Alicante publica o deja consultar sin
identificarse — cita previa, trámites, normativa, edictos, boletines,
oposiciones, plenos, contratos, subvenciones, tributos, vivienda, deportes,
movilidad, aire, playas y vida diaria — lo normaliza a JSON estable y lo sirve
a personas y agentes. **Lectura por defecto**; `--json` es el contrato.

**Versión actual: `0.2.1`** (2026-12-22) · MIT · Go 1.26 · [CHANGELOG](CHANGELOG.md)

> **Aviso de no oficial.** Este programa es un proyecto independiente y sin
> relación oficial con el Ayuntamiento de Alicante ni con ningún concesionario
> de sus servicios: no los representa ni les sustituye. Todo lo que sirve lee
> lo que esas fuentes publican o dejan consultar sin identificarse, y la
> versión oficial de cualquier dato es siempre la de su fuente. La atribución
> viaja en cada respuesta (`attribution` en `meta`) y la fila legal de cada
> fuente está en [`docs/legal.md`](docs/legal.md).

## Índice

- [Qué puede hacer](#qué-puede-hacer)
- [Instalación](#instalación)
- [Inicio rápido](#inicio-rápido)
- [La TUI](#la-tui)
- [Comandos por grupo](#comandos-por-grupo)
- [`--json`: el contrato](#---json-el-contrato)
- [MCP: servidor para agentes](#mcp-servidor-para-agentes)
- [Tramitar: tú te identificas y firmas](#tramitar-tú-te-identificas-y-firmas)
- [Vigilancias (`watch` / `vigilar`)](#vigilancias-watch--vigilar)
- [Diagnóstico y entorno](#diagnóstico-y-entorno)
- [Verificación y desarrollo](#verificación-y-desarrollo)
- [Documentación](#documentación)
- [Licencia y atribución](#licencia-y-atribución)

## Qué puede hacer

- **CLI de lectura** con 9 grupos y más de 30 comandos, cada uno con salida
  legible, `--json`/`--jsonl`, esquema JSON y goldens; **75 esquemas** viajan
  dentro del binario (`alicante schema NOMBRE`).
- **TUI** (`alicante` sin argumentos en una terminal): banner de la Explanada,
  índice agrupado, buscador universal `/` y **pantalla de lectura para todas
  las filas con cuerpo**.
- **Servidor MCP**: 67 herramientas sin flags (62 de lectura + 5 mutantes) y 73
  con `--allow-tramitar`, por stdio o HTTP con token.
- **Tramitar** con navegador bajo salvaguardas: tú te identificas con Cl@ve o
  certificado y firmas tú; el CLI nunca pide ni escribe credenciales, nunca
  pulsa un botón de firma y presentar exige tu «sí» con `--confirm`.
- **Vigilancias** (`watch`) que vuelven a mirar una fuente y avisan por
  `stdout`, fichero, escritorio, SMTP, Telegram, ntfy o webhook.
- **Honestidad como contrato**: lo que una fuente no publica se dice en
  `meta.notice` o `meta.stale`, nunca se inventa; las fuentes viven cada una en
  su paquete (`internal/source/<fuente>/`) y solo `internal/httpx` habla HTTP.
- **Privacidad por diseño**: sin datos personales de terceros en `testdata/`,
  caché ni avisos; las escrituras frente a terceros (reservar/anular cita,
  presentar en `tramitar`) solo ocurren tras el «sí» de la persona.

## Instalación

### Binario de la release (recomendado)

Cada release `v*` publica en [GitHub Releases](https://github.com/aam9063/alicante-cli/releases)
los binarios para **linux, macOS y Windows** en **amd64 y arm64** y un
`checksums.txt` con el sha256:

- Linux/macOS: `alicante_v0.2.1_<os>_<arch>.tar.gz` (`linux`/`darwin` × `amd64`/`arm64`)
- Windows: `alicante_v0.2.1_windows_<arch>.zip` (`amd64`/`arm64`)
- `checksums.txt`

```sh
# Linux/macOS con scripts/install.sh (POSIX sh): detecta OS/arquitectura,
# descarga, verifica el sha256 contra checksums.txt e instala en
# ${ALICANTE_INSTALL_DIR:-$HOME/.local/bin}
sh scripts/install.sh --help               # ayuda, sin red
sh scripts/install.sh                      # la última release
sh scripts/install.sh --version v0.2.1     # una concreta
ALICANTE_INSTALL_DIR=/usr/local/bin sh scripts/install.sh
```

En **Windows**, descarga el zip de la release, descomprímelo y pon
`alicante.exe` en una carpeta del `PATH` (por ejemplo `%USERPROFILE%\bin`).
Verifica el sha256 con `sha256sum` (Git Bash) o `Get-FileHash` (PowerShell)
contra `checksums.txt`. El binario no está firmado con certificado de código,
así que SmartScreen puede pedir confirmación la primera vez.

### Homebrew y Scoop (plantillas preparadas)

Las plantillas están en [`packaging/homebrew/`](packaging/homebrew/) y
[`packaging/scoop/`](packaging/scoop/). El workflow de release las publica en
cuanto existan el tap/bucket del dueño y el secret `HOMEBREW_TAP_GITHUB_TOKEN`;
mientras no existan, esa publicación se salta sin fallar (los comandos de abajo
fallarán hasta que el tap/bucket exista):

```sh
brew tap aam9063/tap https://github.com/aam9063/homebrew-tap && brew install aam9063/tap/alicante
scoop bucket add aam9063 https://github.com/aam9063/scoop-bucket && scoop install aam9063/alicante
```

### Con Go

Con **Go 1.26** instalado, en Linux, macOS o Windows:

```sh
go install github.com/aam9063/alicante-cli/cmd/alicante@latest
```

Deja el binario en `$(go env GOPATH)/bin` (o en `GOBIN`, si lo tienes
definido); esa carpeta tiene que estar en el `PATH`.

### Compilar desde el código

Requiere **Go 1.26** (`go.mod`):

```sh
make build        # deja el binario en bin/alicante (bin/alicante.exe en Windows)
# o directamente, fijando la versión que muestra el binario:
go build -ldflags "-X main.version=0.2.1" -o bin/alicante ./cmd/alicante
```

## Inicio rápido

```sh
alicante doctor                   # diagnóstico local, sin red (config, datos, caché, esquemas)
alicante --help                   # índice agrupado de todos los comandos
alicante                          # en terminal: TUI; en tubería/CI: el índice sin color
alicante help citas               # ayuda por tema (citas, normativa, empleo, vivienda, deportes,
                                  # dinero, ciudad, vida-diaria, herramientas)

alicante boletin --json | head -40       # BOE de hoy filtrado por Ayuntamiento de Alicante (alias: boletin)
alicante boletin bop                     # referencias al BOP que publica la normativa municipal
alicante edictos --limit 5               # tablón de edictos (títulos; nunca guarda el cuerpo de terceros)
alicante oposiciones list --json         # convocatorias de empleo público
alicante vivienda census --json          # censo de demandantes, con la URL directa del tramitador
alicante tramites search empadronamiento # fichas de trámite con su handoff

alicante search cita --in commands       # buscador universal (comandos y artículos de normativa)
alicante schema envelope                 # esquemas del contrato servidos desde el binario
alicante skills                          # SKILL.md para agentes
```

Ejemplo de resultado en texto y en JSON:

```sh
alicante boletin --json | jq '.meta.stale, .meta.attribution, (.data | length)'
```

Antes de actuar sobre una respuesta, mira `meta.stale` y `meta.notice`: lo que
la fuente no publica —o lo que no se pudo leer— se dice ahí.

## La TUI

`alicante` sin argumentos, con **stdin y stdout en una terminal** y sin
`--json`/`--jsonl`, abre la interfaz de terminal:

- **Banner**: el mosaico ondulado de la Explanada (azul marino, crema y rosa,
  D-15) con el nombre en letras de bloque; se revela con una animación corta.
- **Índice agrupado** con atajos numéricos (1–31) y el pie
  `/  buscar en todo       ?  ayuda       q  salir`.
- **Teclas**: números del índice para abrir un grupo; `↑`/`↓` o `j`/`k` para
  moverte; `enter` para abrir la fila; `esc` para volver; `pgup`/`pgdn` para
  recorrer la pantalla; `?` ayuda; `/` buscador universal; `q` sale.
  El desplazamiento es **con teclado** (la rueda del ratón no se captura).
- **Pantallas de lectura** para todas las filas con cuerpo: cita, trámites,
  tramitar (pantalla de sesión en vivo), normativa, edictos, oposiciones,
  urbanismo, boletín, noticias, agenda, bolsas, vivienda, deportes, pleno,
  contratos, subvenciones, presupuesto, tributos, inhábiles, bus, tram, aire,
  playas, farmacias, reciclaje, agua, ZBE, grúa, equipamientos, objetos
  perdidos, aviso y acceder.
  - `plazo`, `calle` y `acceder` son **pantallas informativas honestas**: su
    caso de uso exige una entrada que la interfaz no puede pedir (una fecha,
    un texto o una sección), así que muestran el uso, los límites y los avisos
    legales sin inventar ni consultar la fuente.
  - `parking`, `reservar` y `escolar` aún no tienen cuerpo en la CLI y muestran
    su línea de uso.
- **Sin banner ni color** en tubería, CI, agentes o con `--json`/`--jsonl`:
  `alicante | head` imprime el índice en texto plano, byte a byte el mismo
  bloque. `NO_COLOR=1` deja el dibujo en rampa de sombras sin escapes ANSI;
  `ALICANTE_NO_BANNER=1` quita el banner y el nombre, nunca el índice.
- **Preview sin terminal**: `make preview` (con `NO_COLOR=1` y las capturas de
  `testdata/`) renderiza el inicio a 80x24 y 120x40, una pantalla de grupo y el
  detalle de un comando a stdout.

## Comandos por grupo

Cada fila del índice tiene nombre en inglés y alias en español; la descripción
y el estado exactos de cada comando están en
[`docs/feature-map.md`](docs/feature-map.md). La ayuda completa de cada uno sale
con `alicante <comando> --help` y `alicante help TEMA`.

### CITAS Y TRÁMITES

- **`cita`** (`appointments`): `servicios`, `dias`, `horas`, `proxima`,
  `reservar`, `ver`, `anular`. Las consultas son de lectura; **reservar y
  anular** salen solo con `--confirm` tras tu «sí» (sin `--confirm` son
  simulación con los datos personales enmascarados y no tocan la red). Los
  perfiles opcionales viven en un fichero `0600`.
- **`tramites`** (`procedures`): `search` y `show` de las fichas de trámite,
  con la documentación, el lugar y el `handoff` (enlace y métodos) para
  identificarte tú.
- **`tramitar`** (`procedures do`): `list`, `plan`, `start`, `status`, `fill`,
  `click`, `shot`, `close`. Ver [Tramitar](#tramitar-tú-te-identificas-y-firmas).
- **`acceder`** (`access`): enlace de la carpeta ciudadana para identificarte
  tú; no sigue nunca la identificación (la pantalla TUI es informativa).

### NORMATIVA Y PUBLICACIONES

- **`normativa`** (`regs`): `list`, `show`, `sync`, `search`, `drafts`. El
  índice local (SQLite + FTS5) se llena con `normativa sync`; `show` sirve los
  artículos tal cual y `search` busca con fragmentos.
- **`urbanismo`**: normativa urbanística y criterios de interpretación.
- **`edictos`**: tablón de anuncios y edictos (título, fecha y enlace; nunca
  indexa ni guarda el cuerpo de terceros).
- **`boletin`** (`bulletin`): `boe`, `dogv` y `bop`; anuncios del
  Ayuntamiento en cada boletín oficial.
- **`noticias`** y **`agenda`**: noticias y eventos del portal municipal.

### EMPLEO PÚBLICO

- **`oposiciones`** (`jobs`): `list`, `show` y `cross` (cruce con edictos,
  boletines y convocatorias); `bolsas` (`jobs pools`): bolsas de empleo
  temporal.

### VIVIENDA

- **`vivienda`** (`housing`): `programs`, `requirements`, `census`, `calls`,
  `promotions`. Cita requisitos y evidencias con su fuente; **nunca decide si
  cumples algo ni pide ingresos, unidad de convivencia o situación personal**.
  - `census` devuelve en `handoff.url` la **URL directa del tramitador** que
    publica cada ficha (el programa no lo llama, no rellena la solicitud y no
    presenta nada: te identificas tú y sigues por tu cuenta).

### DEPORTES

- `calendario`, `cursos`, `natacion`, `pista`, `precios`, `devoluciones`,
  `entidades`, `instalaciones`, `cuenta`. `reservar` y `escolar` están
  pendientes de cuerpo en la CLI.

### AYUNTAMIENTO Y DINERO PÚBLICO

- `pleno` (sesiones y orden del día), `contratos` (PLACSP), `subvenciones`
  (BDNS), `presupuesto`, `tributos`, `inhabiles` (calendario de días
  inhábiles) y `plazo` (cómputo de plazos de la Ley 39/2015 con ese
  calendario).

### CIUDAD

- `bus` (GTFS del NAP; necesita `ALICANTE_NAP_TOKEN` si el portal lo pide),
  `tram`, `aire` y `playas`. `parking` está pendiente de fuente.

### VIDA DIARIA

- `farmacias` (handoff al buscador oficial del Colegio de Farmacéuticos),
  `reciclaje` (ecopuntos, ecoparques y enseres por handoff), `agua` (handoff
  al canal oficial), `zbe` (cita la ordenanza y el BOP; no dice «puedes
  entrar»), `grua` (tasas, depósito y documentación), `equipamientos`
  (`places` + `places sync`), `calle` (callejero oficial), `objetos-perdidos`
  y `aviso` (canales publicados para avisos e incidencias).

### HERRAMIENTAS

- `buscar` (`search`): buscador universal sobre comandos y artículos de
  normativa indexados.
- `vigilar` (`watch`): vigilancias con sinks. Ver [Vigilancias](#vigilancias-watch--vigilar).
- `doctor` y `doctor --clean`: diagnóstico local y limpieza de sesiones de
  tramitar.
- `mcp`: servidor MCP (stdio o HTTP). Ver [MCP](#mcp-servidor-para-agentes).
- `skills`: la `SKILL.md` del producto para agentes, embebida en el binario.
- `schema`: los 75 esquemas JSON del contrato, byte a byte.

## `--json`: el contrato

Todo comando que imprime datos tiene salida legible y `--json` (o `--jsonl`,
un sobre por línea) con el mismo sobre de respuesta: `schema_version`, `data` y
`meta`. Los esquemas viven en [`schemas/`](schemas/) y viajan dentro del
binario: `alicante schema NAME` sirve cada uno byte a byte; `alicante schema`
lista los disponibles. Los goldens de texto y JSON de cada comando están en
`internal/cli/testdata/golden/`.

```json
{
  "schema_version": "1",
  "data": [
    {
      "id": "https://sedeelectronica.alicante.es/documento_edicto.php?guid=…",
      "source": "SRC-EDICTOS",
      "retrieved_at": "2026-12-10T09:12:03+01:00",
      "title": "Anuncio de rectificación de error en el anuncio relativo a la convocatoria",
      "url": "https://sedeelectronica.alicante.es/documento_edicto.php?guid=…"
    }
  ],
  "meta": {
    "retrieved_at": "2026-12-10T09:12:03+01:00",
    "stale": false,
    "attribution": "Ayuntamiento de Alicante",
    "notice": "Los edictos pueden contener nombres y documentos de terceros: se muestran al vuelo y no se guardan."
  }
}
```

- **`meta`**: `source`, `retrieved_at`, `age_seconds`, `stale`, `attribution`,
  `notice` (cuando hay algo honesto que decir: rango acotado, día sin número,
  fuente que no publica un campo, etc.).
- **Códigos de salida estables**: `0` éxito, `1` error interno, `2` uso, `3`
  acción de la persona (identificación/firma), `4` no encontrado, `5` la fuente
  no responde, bloquea o pide esperar, `6` sin conexión, sin datos en caché con
  `--offline` o sin navegador, `7` fuente cambiada (`source_changed`), `130`
  interrumpido con Ctrl+C en Linux y macOS.
- **`--offline` y `--refresh`** donde el comando tenga caché: la caché por
  fuente vive en memoria o en disco según el comando; `doctor` dice las rutas.

## MCP: servidor para agentes

![El servidor MCP de alicante-cli en Claude: cómo empadronarse y qué oposiciones tienen el plazo abierto](docs/assets/mcp.gif)

El mismo binario es un **servidor MCP** que expone los casos de uso de la CLI a
agentes, con el mismo contrato JSON y las mismas salvaguardas.

```sh
alicante mcp                                      # stdio (por defecto)
alicante mcp --http                               # HTTP en http://127.0.0.1:7861/mcp
alicante mcp --http --http-addr 0.0.0.0:9000 --token <secreto>
alicante mcp --http --allow-tramitar --token <secreto>
```

- **Transportes**: `stdio` (para clientes MCP locales) y **streamable HTTP**
  (`--http`, endpoint `/mcp`). La dirección por defecto es loopback
  (`127.0.0.1:7861`).
- **Token**: fuera de loopback es obligatorio y falla cerrado antes de abrir
  el socket; con `--http --allow-tramitar` el token es obligatorio también en
  loopback. Se toma de `--token` o `ALICANTE_MCP_TOKEN`, se compara en tiempo
  constante y nunca se imprime ni se registra. El anuncio del puerto va a
  stderr.
- **Herramientas**:
  - **67 sin flags**: **62 de lectura** (`readOnlyHint: true`) que cubren todas
    las familias de la CLI (citas, trámites, normativa, urbanismo, empleo,
    boletines, pleno, contratos, subvenciones, presupuesto, tributos,
    inhábiles, plazo, noticias/agenda, bus/tram/aire/playas, ZBE,
    equipamientos, calle, grúa, objetos perdidos, avisos, agua, vivienda,
    deportes, bolsas, reciclaje, farmacias, `doctor`, `search`, `watch_list`)
    y **5 mutantes** (`destructiveHint: true`): `appointments_book`,
    `appointments_cancel`, `watch_add`, `watch_run`, `watch_remove`.
  - **73 con `--allow-tramitar`**: se añaden solo las seis de tramitar
    (`tramitar_plan`, `tramitar_status`, `tramitar_shot` de lectura;
    `tramitar_start`, `tramitar_fill`, `tramitar_click` destructivas).
- **Elicitation**: `appointments_book`, `appointments_cancel` y el
  `tramitar_click` que presenta **no aceptan un `confirm` del agente**: piden
  el «sí» de la persona por *elicitation* de MCP (con el resumen enmascarado o
  la captura de lo que se va a presentar). Si el cliente no soporta
  elicitation, responden `confirmation_required` (código 2) con el comando
  exacto de la CLI que la persona puede ejecutar. La confirmación es de un
  solo uso y va atada a la operación elicitada.
- **Resources**: `alicante://regs/<id>` y
  `alicante://regs/<id>/articles/<n>` sirven el texto indexado de la normativa
  (sin red; error si la norma no tiene artículos indexados).
- **Prompts**: `normativa_pregunta`, `oposicion_estado` y `cita_preparar`.
- Un **test de paridad** recorre las familias de la CLI y falla si alguna no
  tiene herramienta MCP, salvo las excepciones documentadas (`mcp`, `skills`,
  `schema` y los comandos sin cuerpo `parking`, `book` y `school`).

### Conectar tu agente

Con `alicante` instalado y en el `PATH`:

| Agente | Cómo se conecta |
|---|---|
| Claude Code | `claude mcp add alicante --scope user -- alicante mcp` |
| Codex | `codex mcp add alicante -- alicante mcp` |
| GitHub Copilot (CLI y VS Code) | `copilot mcp add alicante -- alicante mcp` |
| OpenCode | `opencode mcp add alicante -- alicante mcp` |
| Gemini CLI | `gemini mcp add -s user alicante alicante mcp` |
| Pi | `pi mcp add alicante -- alicante mcp` |
| Muse Code | bloque `mcp_servers` de `~/.config/muse/settings.json` ([ejemplo](docs/mcp.md#muse-code)) |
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

Si el agente no encuentra el programa, pon en `command` la ruta completa del
binario. **Instinct** no tiene, por ahora, una forma documentada de añadir un
servidor MCP propio.

Para los agentes que leen skills (Claude Code, Codex, GitHub Copilot, OpenCode,
Gemini CLI, Muse Code…), instala también la que enseña a usar la CLI (necesita
Node):

```sh
npx skills add aam9063/alicante-cli -g
```

Los detalles de cada agente, la instalación de la skill sin Node, la lista
completa de herramientas y sus salvaguardas están en [`docs/mcp.md`](docs/mcp.md).

## Tramitar: tú te identificas y firmas

`tramitar` (la fila del índice; el comando canónico es `procedures do`) hace
un trámite con navegador **contigo delante**: tú te identificas con Cl@ve o
certificado y firmas tú. El CLI no pide, guarda ni escribe contraseñas, PIN,
OTP ni certificados, **no pulsa nunca un botón de firma** y presentar exige tu
«sí» con `--confirm` (o la elicitation de MCP).

```sh
alicante procedures do list
alicante procedures do plan empadronamiento
alicante procedures do start empadronamiento       # abre Chrome en la URL de inicio
alicante procedures do status <sesión> --json      # fase, campos y botones leídos en vivo
alicante procedures do fill <sesión> …
alicante procedures do click <sesión> "Siguiente"  # presentar exige --confirm
alicante procedures do shot <sesión>
alicante procedures do close <sesión>
```

**Catálogo actual (3 trámites recorridos de verdad)**:

| ID | Trámite | Notas |
|---|---|---|
| `deportes-inscripcion-actividades` | Inscripción en actividades deportivas municipales (w2.alicante.es) | Recorrido el 2026-12-18; pago y justificante no observados |
| `deportes-reserva-instalaciones` | Reserva de instalaciones deportivas municipales (w2.alicante.es) | Recorrido el 2026-12-18; pago y justificante no observados |
| `empadronamiento` | Certificado de empadronamiento (BPM, trámite ES02) | Recorrido real con certificado digital el 2026-12-21; sin pago; Cl@ve no recorrido |

- **Proveedores**: `local` (abre Chrome o Chromium visible en tu equipo) y
  `cdp` (`ALICANTE_BROWSER_CDP` conecta a un Chrome que ya tengas abierto).
  `browserbase` es **no-go por decisión del proyecto**: no hay navegador
  remoto ni tramitación autónoma; el flujo es abrir la URL de inicio para que
  **tú** te identifiques y sigas. Si un proveedor no está disponible responde
  `browser_unavailable` (código 6) con el `handoff`.
- **Salvaguardas** (todas con tests):
  1. En dominios de identificación (Cl@ve, FNMT, eIDAS, AutoFirma y la entrada
     de `w2`/`bpm` sin sesión) no se lee el DOM, no se escribe y no se hacen
     capturas.
  2. Nunca se escribe en campos de contraseña, PIN, PUK, OTP, códigos, tarjeta,
     CVV o IBAN.
  3. Nunca se pulsan botones de firma; en la fase de firma la CLI no pulsa
     ningún botón (el «Firma con sello de órgano» de `empadronamiento` lo
     pulsas tú).
  4. Los botones que presentan exigen `--confirm`; sin él: código 2 con una
     captura para revisar.
  5. Adjuntar archivos lo hace la persona en la ventana.
  6. Fuera de los dominios de la sede del trámite la sesión pasa a `outside` y
     se para.
  7. La URL de conexión del navegador nunca sale en la salida: vive en un
     fichero `0600` dentro del directorio de sesión (`0700`) y se borra con
     `close`, con la caducidad (20 minutos por defecto, `--ttl-minutes` de 5 a
     60) o con `alicante doctor --clean` junto al perfil y las capturas.
  8. Los campos y botones se leen en vivo de la página; nunca se rellenan a
     ciegas.
  9. Una acción por comando, sin bucles ni reintentos de clic.
  10. Sin navegador disponible: código 6 y el `handoff`, que siempre funciona.

En MCP, las seis herramientas de tramitar solo se registran con
`--allow-tramitar`, y `tramitar_click` que presenta pide el «sí» por
elicitation.

## Vigilancias (`watch` / `vigilar`)

Una vigilancia es una pregunta guardada que el CLI vuelve a mirar cuando la
ejecutas: si la entrada que define la vigilancia cambió desde la última
ejecución, entrega un aviso a los canales que hayas pedido.

```sh
# Guardar una vigilancia
alicante watch add --type notice --subject ordenanza --every 30m --sink stdout

# Ver las guardadas (sin red)
alicante watch list

# Ejecutar una (o todas): la primera ejecución guarda la referencia y no avisa
alicante watch run                       # todas
alicante watch run vigilancia-notice-ordenanza

# Borrar
alicante watch rm vigilancia-notice-ordenanza
```

- Las vigilancias viven en la configuración local `config.toml` (permisos
  `0600`); el estado de «última entrada vista» (identificador y hash, nunca
  contenido) vive en la base local.
- Un aviso solo lleva el **título recortado** (≤120 caracteres, una línea) y la
  **URL oficial**: nunca el texto de la fuente ni datos de terceros.
- Cada tipo tiene un intervalo mínimo; `--every` menor es rechazado con el
  mínimo del tipo.

### Tipos y sus intervalos mínimos

| Tipo | Intervalo mínimo | Asunto |
|---|---|---|
| `appointment` | 15 min | `<área>-<cola>` (por ejemplo `S-H`) |
| `job` | 1 h | `AÑO/NCONV` (por ejemplo `2025/34`) |
| `jobs-new` | 6 h | texto plano |
| `notice` | 30 min | texto plano (título del edicto) |
| `regs` | 1 día | texto plano |
| `bulletin` | 6 h | texto plano (anuncios del Ayuntamiento en el BOE) |
| `council` | 6 h | texto plano (término de búsqueda en la orden del día del pleno) |
| `contracts` | 6 h | texto plano |
| `taxes` | 1 día | sin asunto (recordatorio local, sin red) |
| `ecopoint` | 1 día | texto plano (sonda real del calendario de ecopuntos) |
| `water` | 6 h | texto plano · *sin sonda: la fuente no publica cortes; `watch run` lo dice* |
| `service-online` | 7 días | «matrícula» (depósito) o «portal» (objetos perdidos) |
| `housing-promo`, `housing-call`, `housing-renewal` | 1 día | texto / fecha de alta |
| `sports-window`, `sports-course`, `sports-grant` | 1 día | texto plano |
| `track` | 6 h | texto (ficha y página de contenidos de la pista) |
| `sports-school` | 6 h | deporte-categoría · *pendiente (DEP-05): `watch run` no lo consulta todavía* |

### Sinks: canales de aviso y variables de entorno

`--sink` es repetible; los sinks que necesitan credenciales las leen del
entorno **en el momento del envío** y **fallan cerrado** si falta la suya
(error de uso 2 que nombra la variable; nada se envía por otro canal ni en
silencio).

| Sink | Variable(s) de entorno | Notas |
|---|---|---|
| `stdout` | — | una línea legible por aviso |
| `file` | `ALICANTE_WATCH_FILE` | ruta de un JSONL: un objeto JSON por aviso |
| `desktop` | — | notificador del SO (`notify-send`, `osascript` o `powershell`); si falta, error claro |
| `smtp` | `ALICANTE_WATCH_SMTP_HOST`<br>`ALICANTE_WATCH_SMTP_PORT`<br>`ALICANTE_WATCH_SMTP_FROM`<br>`ALICANTE_WATCH_SMTP_TO`<br>`ALICANTE_WATCH_SMTP_USER`<br>`ALICANTE_WATCH_SMTP_PASS` | las seis obligatorias; asunto = título y cuerpo = título + URL |
| `telegram` | `ALICANTE_WATCH_TELEGRAM_TOKEN`<br>`ALICANTE_WATCH_TELEGRAM_CHAT` | Bot API: un mensaje por aviso (título + URL) |
| `ntfy` | `ALICANTE_WATCH_NTFY_TOPIC`<br>`ALICANTE_WATCH_NTFY_SERVER` (opcional, por defecto `https://ntfy.sh`)<br>`ALICANTE_WATCH_NTFY_TOKEN` (opcional) | título en la cabecera `Title`, enlace en `Click` |
| `webhook` | `ALICANTE_WATCH_WEBHOOK_URL` | POST JSON genérico con el aviso |

```sh
export ALICANTE_WATCH_NTFY_TOPIC=mi-tema-privado
alicante watch add --type job --subject 2025/34 --every 1h --sink ntfy
alicante watch run
```

## Diagnóstico y entorno

```sh
alicante doctor               # texto: versión, runtime, config, perfiles, datos, caché,
                              # esquemas y sesiones de tramitar; sin red
alicante doctor --json        # el mismo diagnóstico como sobre §6.1
alicante doctor --clean       # borra la raíz sesiones/ de tramitar (ficha, conexión,
                              # perfil y capturas) y muestra el diagnóstico
```

- `doctor` no consulta fuentes ni Cl@ve: no se hace red solo para decir si algo
  responde. `--clean` hace únicamente el cierre best-effort del navegador de
  las sesiones guardadas (loopback en `local`, endpoint CDP configurado en
  `cdp`) y borra la carpeta de sesiones; nunca toca configuración, caché ni
  base local.
- `doctor` incluye la comprobación `tramitar-sessions` con cuántas sesiones hay
  y la pista `alicante doctor --clean`.

Variables de entorno más usadas:

| Variable | Para qué |
|---|---|
| `ALICANTE_MCP_TOKEN` | token del servidor MCP HTTP (o `--token`); obligatorio fuera de loopback |
| `ALICANTE_NAP_TOKEN` | token del portal NAP para el GTFS del bus, si el portal lo pide |
| `ALICANTE_DEBUG=1` | diagnóstico a **stderr** únicamente (con `argv` redactado: `--token` y semejantes se enmascaran) |
| `ALICANTE_NO_BANNER=1` | quita banner y nombre en la TUI (nunca el índice) |
| `NO_COLOR=1` | TUI sin color (rampa de sombras en el banner); en tubería nunca hay color |
| `ALICANTE_BROWSER=local\|cdp\|browserbase` | proveedor de navegador de `tramitar` (también `--provider`) |
| `ALICANTE_BROWSER_CDP` | endpoint CDP (`ws://…`) del Chrome abierto con `--remote-debugging-port` |
| `ALICANTE_BROWSER_LIVE_URL` | URL de vista en directo para `cdp` |
| `ALICANTE_WATCH_*` | credenciales de los sinks de `watch` (ver tabla) |

## Verificación y desarrollo

```sh
make build        # bin/alicante (Windows: bin/alicante.exe)
make check        # gate completo: gofmt, vet, staticcheck, govulncheck, tests,
                  # arquitectura, legal, feature map, escáner de PII, comentarios
make test         # go test ./...
make e2e          # el binario contra las capturas de testdata/, sin red
make golden       # tests de goldens (texto y JSON por comando)
make tui-smoke    # teatest de la TUI con goldens 80x24 y 120x40
make mcp-smoke    # cliente MCP del SDK: tools/list, readOnlyHint y llamadas
make browser-e2e  # tramitar contra la sede falsa con Chrome (build tag browser)
make preview      # render sin terminal de la TUI (NO_COLOR)
make preview-color # pantallas con color y el banner como PNG
make bench        # benchmarks de parsers y rendimiento
```

- **Stack**: Go 1.26, cobra, go-toml/v2, `modernc.org/sqlite` con FTS5, MCP Go
  SDK, Bubble Tea + Lipgloss, chromedp y GoReleaser.
- **Estructura**: `cmd/alicante` (raíz de composición y tests e2e),
  `internal/{cli,mcp,tui,app,httpx,source/*,model,filter,deadline,pdftext,search,tramitar,browser,store,watch,output,errs,config,agentdocs,archtest}`,
  `assets/banner/`, `tools/`, `schemas/`, `testdata/<fuente>/`, `docs/`, `odd/`,
  `scripts/`, `packaging/`.
- **Reglas duras** en `AGENTS.md` §5.1 que impone el CI: cada fuente en su
  paquete, solo `internal/httpx` importa `net/http`, `cli`/`mcp`/`tui` solo
  hablan con `internal/app`, salvaguardas de `tramitar` con tests, banner/color
  solo en terminal, sin datos personales en `testdata/`, `docs/legal.md`
  firmado por fuente, etc.
- **Tests sin red**: en modo test `httpx` falla si el host no es `127.0.0.1`;
  todo se prueba con capturas de `testdata/` y dobles locales.
- **Añadir un comando**: copia el patrón de `notices` (caso de uso en
  `internal/app/`, comando en `internal/cli/`, render, esquema, golden,
  entrada en el Feature Map y herramienta MCP).

## Documentación

- [`docs/ARRANQUE.md`](docs/ARRANQUE.md) — arranque, fuentes, principios y backlog.
- [`docs/feature-map.md`](docs/feature-map.md) — mapa de funcionalidades: dónde
  está cada comando, su estado, trampas y verificación.
- [`docs/sources.md`](docs/sources.md) — cada fuente: URLs, formato, caché y
  trampas observadas.
- [`docs/legal.md`](docs/legal.md) — fila legal por fuente, con su firma.
- [`docs/cli-spec.md`](docs/cli-spec.md) — contrato de la CLI y pendientes declarados.
- [`docs/mcp.md`](docs/mcp.md) — registro de herramientas, resources, prompts
  y salvaguardas del servidor MCP.
- [`docs/adr/`](docs/adr/) — decisiones de arquitectura (D-01..D-23).
- [`docs/glossary.md`](docs/glossary.md) — glosario de términos.
- [`docs/spikes/`](docs/spikes/) — informes de investigación de fuentes.
- [`odd/tasks/`](odd/tasks/) y [`odd/reviews/`](odd/reviews/) — tareas y revisiones
  adversariales por ola; [`CHANGELOG.md`](CHANGELOG.md) — cambios por versión.

## Licencia y atribución

MIT (fichero [`LICENSE`](LICENSE); titular «alicante-cli contributors»). Los
datos que sirve el CLI pertenecen a sus fuentes oficiales: Ayuntamiento de
Alicante, Patronato Municipal de la Vivienda, BOE, DOGV, BOP, PLACSP, BDNS,
MITRAMS/NAP («Powered by MITRAMS»), GVA (aire), el Colegio de Farmacéuticos de
Alicante (enlazado, no extraído), entre otras. La fila de cada fuente, su
licencia y su base legal están en [`docs/legal.md`](docs/legal.md).

Este proyecto no está afiliado ni respaldado por el Ayuntamiento de Alicante
ni por ninguno de sus concesionarios. Ante cualquier duda sobre un dato
oficial, consulta siempre la fuente original.
