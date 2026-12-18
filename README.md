# alicante-cli

El Ayuntamiento de Alicante desde la terminal: cita previa, trámites, edictos,
normativa, oposiciones, plenos, contratos, subvenciones, tributos y vida diaria,
normalizado a JSON estable y servido a personas y agentes. Lectura por defecto;
`--json` es el contrato.

```text
$ alicante          # sin argumentos y con terminal: TUI con banner e índice
$ alicante | head   # sin terminal (tubería, CI, agente): el índice, byte a byte el mismo bloque
```

> **Aviso de no oficial.** Este programa es un proyecto independiente y sin
> relación oficial con el Ayuntamiento de Alicante ni con ningún concesionario
> de sus servicios: no los representa ni les sustituye. Todo lo que sirve lee
> lo que esas fuentes publican o dejan consultar sin identificarse, y la
> versión oficial de cualquier dato es siempre la de su fuente. La atribución
> viaja en cada respuesta (`attribution` en `meta`) y las filas legales de cada
> fuente están en `docs/legal.md`.

> **Documentación viva:** `docs/ARRANQUE.md` (arranque, fuentes y backlog),
> `docs/feature-map.md` (dónde está cada funcionalidad) y `docs/legal.md`
> (base legal de cada fuente). Pendientes por escribir: `docs/sources.md`,
> `cli-spec.md`, `mcp.md`, `adr/` y `glossary.md`.

## Capturas reales

El índice, capturado con el binario del propio repositorio:

```text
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
       noticias · agenda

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
       instalaciones · cuenta · natacion · precios · devoluciones

  AYUNTAMIENTO Y DINERO PÚBLICO
   18  pleno       Próximo pleno y órdenes del día
   19  contratos   Licitaciones (PLACSP)
   20  subvenciones Convocatorias (BDNS)
   21  presupuesto Presupuesto y modificaciones
   22  tributos    Calendario del contribuyente
   23  plazo       Días inhábiles y cómputo de plazos
       inhabiles   Días inhábiles en Alicante

  CIUDAD
   24  bus · tram · parking · aire · playas

  VIDA DIARIA
   25  farmacias   Farmacias de guardia ahora
   26  reciclaje   Ecopuntos, ecoparques y enseres
   27  agua        Cortes de agua programados
   28  zbe         Zona de Bajas Emisiones
   29  grua        Grúa y depósito de vehículos
   30  equipamientos Equipamientos, horarios y si abren ahora
   31  calle · objetos-perdidos · aviso

  HERRAMIENTAS
       buscar · vigilar · doctor · mcp · skills · schema

  /  buscar en todo       ?  ayuda       q  salir
```

El buscador universal (el índice de comandos funciona sin sincronizar nada;
los artículos de normativa salen del índice local que llena `normativa sync`):

```text
$ alicante search cita --in commands
Búsqueda universal · «cita» · 1 resultado

Comandos
   1  cita · CITAS Y TRÁMITES · atajo 1
    Cita previa: huecos, reservar, anular

Fuente: Ayuntamiento de Alicante · índice local · consultado hace menos de un minuto
```

Una pantalla de la TUI (renderizada con `make preview`, el mecanismo del propio
repositorio para enseñar la pantalla sin terminal; es la misma pantalla que
`make tui-smoke` verifica con teatest):

```text
=== pantalla del grupo (atajo 1) ===

  CITAS Y TRÁMITES

  >  1  cita        Cita previa: huecos, reservar, anular
     2  tramites    Catálogo de trámites y fichas
     3  tramitar    Hacer un trámite con navegador (tú te identificas y firmas)
     4  acceder     Enlaces a tu carpeta ciudadana
  Uso: alicante cita --help
  ↑/↓  mover       enter  abrir       esc  volver       q  salir
```

## Instalación

### Compilar

```sh
make build        # deja el binario en bin/alicante
```

### Binario de una release (GoReleaser)

Cada release `v*` publica archivos para linux, macOS y Windows en amd64 y
arm64 (`alicante_<tag>_<os>_<arch>.tar.gz`, zip en Windows), `checksums.txt`
con el sha256 y el changelog filtrado. La primera release la dispara el dueño
etiquetando `main`: aquí no se ha publicado ninguna todavía.

### `scripts/install.sh`

POSIX sh: detecta OS y arquitectura, descarga el archivo de la release (o de la
que se le pase), verifica el sha256 contra `checksums.txt` y lo instala en
`${ALICANTE_INSTALL_DIR:-$HOME/.local/bin}`:

```sh
sh scripts/install.sh --help               # ayuda, sin red
sh scripts/install.sh                      # la última release
sh scripts/install.sh --version v0.1.0     # una concreta
ALICANTE_INSTALL_DIR=/usr/local/bin sh scripts/install.sh
```

Windows no lo maneja este script: usa el zip de la release o Scoop.

### Homebrew y Scoop (preparados, requieren el tap del dueño)

Las plantillas están en `packaging/homebrew/` y `packaging/scoop/` y el
workflow de release las publica solas en cuanto existan el repositorio del
tap/bucket y el secret `HOMEBREW_TAP_GITHUB_TOKEN` (los dos README de
`packaging/` dicen exactamente qué hay que crear y qué variables fijar).
Mientras el tap no exista, la publicación de Homebrew y Scoop se salta sin
fallar y la release de los binarios no depende de ella:

```sh
brew tap aam9063/tap https://github.com/aam9063/homebrew-tap && brew install aam9063/tap/alicante
scoop bucket add aam9063 https://github.com/aam9063/scoop-bucket && scoop install aam9063/alicante
```

(Esos dos comandos **fallarán** hasta que el dueño cree los repositorios: no se
ha inventado ninguno.)

## Los grupos del índice

Un comando por fila del índice, con nombre en inglés y alias en español; la
descripción de cada fila y su estado exacto están en `docs/feature-map.md`.

- **CITAS Y TRÁMITES** — `cita` (huecos, reservar, anular; las escrituras solo
  con `--confirm` tras el «sí» de la persona), `tramites` (catálogo y fichas),
  `tramitar` (sesiones con navegador: tú te identificas y firmas; el catálogo
  está vacío hasta el recorrido real del dueño), `acceder` (carpeta ciudadana).
- **NORMATIVA Y PUBLICACIONES** — `normativa` (`list`, `show`, `sync`,
  `search`, `drafts`), `urbanismo`, `edictos`, `boletin` (BOE y DOGV hechos;
  BOP pendiente), `noticias`, `agenda`.
- **EMPLEO PÚBLICO** — `oposiciones` (`list`, `show`, `cross`), `bolsas`.
- **VIVIENDA** — `vivienda` (`programs`, `requirements`, `census`, `calls`,
  `promotions`); cita requisitos y evidencias, nunca concluye elegibilidad.
- **DEPORTES** — `calendario`, `cursos`, `natacion`, `instalaciones`,
  `cuenta`, `pista`, `precios`, `devoluciones`, `entidades`; `reservar` y
  `escolar` todavía pendientes.
- **AYUNTAMIENTO Y DINERO PÚBLICO** — `pleno`, `contratos` (PLACSP),
  `subvenciones` (BDNS), `presupuesto`, `tributos`, `inhabiles`, `plazo`
  (cómputo de la Ley 39/2015 con el calendario de la Sede).
- **CIUDAD** — `bus` (GTFS del NAP; necesita `ALICANTE_NAP_TOKEN`), `tram`,
  `aire`, `playas`; `parking` pendiente.
- **VIDA DIARIA** — `farmacias` (handoff al buscador del Colegio), `reciclaje`,
  `agua` (handoff), `zbe` (cita la ordenanza, no interpreta), `grua`,
  `equipamientos`, `calle`, `objetos-perdidos`, `aviso`.
- **HERRAMIENTAS** — `buscar`, `vigilar`, `doctor`, `mcp`, `skills`, `schema`.

## `--json`: el contrato

Cada comando que imprime datos tiene salida legible y `--json` con el mismo
sobre (`schema_version`, `data`, `meta`), validado contra su esquema en
`schemas/`; `alicante schema NAME` sirve cada esquema byte a byte desde el
binario. Ejemplo real de la forma (tomado de los goldens de `edictos`, que
salen de las capturas de `testdata/edictos/`):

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

Antes de actuar sobre una respuesta, mira `meta.stale` y `meta.notice`: lo que
la fuente no publica se dice ahí, nunca se inventa.

## MCP: servidor para agentes

```sh
alicante mcp                                    # stdio, solo herramientas de lectura
alicante mcp --http --token <secreto>           # HTTP en 127.0.0.1:7861/mcp
alicante mcp --allow-tramitar --http --token <secreto>
```

- Sin `--allow-tramitar`, todas las herramientas son de lectura
  (`readOnlyHint: true`); `book` y `cancel` de cita no se registran nunca.
- Con `--allow-tramitar` se registran las seis herramientas de tramitar y la
  confirmación de la persona viaja por elicitation del protocolo, nunca por un
  `confirm` del agente.
- Resources de normativa (`alicante://regs/{id}` y sus artículos) y prompts
  (`normativa_pregunta`, `oposicion_estado`, `cita_preparar`).

## Tramitar: la persona se identifica y firma

`tramitar` (alias `tramites do`) hace un trámite con navegador bajo las
salvaguardas del proyecto: la persona se identifica (Cl@ve o certificado) y
firma ella misma; el CLI no pide, guarda ni escribe contraseñas, PIN, OTP ni
certificados, y no pulsa nunca un botón de firma. Presentar exige `--confirm`
tras el «sí» explícito de la persona.

**El catálogo de trámites está vacío todavía** (hasta el recorrido real del
dueño, TRAMITA-05/DEP-08): `procedures do list` sirve una lista vacía con su
`meta.notice` y `plan`/`start` responden 4 para cualquier ID. Es lo que existe
hoy; cuando el catálogo entre, cada trámite llega con su fila legal firmada.

## Vigilancias (`watch`, alias `vigilar`)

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
- Cada tipo tiene un intervalo mínimo (la tabla de `docs/ARRANQUE.md` §5.3);
  `--every` menor es rechazado con el mínimo del tipo.
- Los tipos cuya fuente todavía no existe se guardan, pero `watch run` no los
  consulta: nombra la tarea pendiente en vez de inventar una consulta.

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
| `ecopoint` | 1 día | texto plano · *pendiente (DIA-01): `watch run` no lo consulta todavía* |
| `water` | 6 h | texto plano · *pendiente (DIA-04): `watch run` no lo consulta todavía* |
| `service-online` | 7 días | una consulta por vigilancia: «matrícula» (depósito) o «portal» (objetos perdidos) |
| `housing-promo`, `housing-call`, `housing-renewal` | 1 día | texto / fecha de alta (cableados en VIV-05) |
| `sports-window`, `sports-course`, `sports-grant` | 1 día | texto plano |
| `track` | 6 h | texto (la ficha y la página de contenidos de la pista) |
| `sports-school` | 6 h | deporte-categoría · *pendiente (DEP-05): `watch run` no lo consulta todavía* |

## Sinks: canales de aviso y sus variables de entorno

`--sink` es repetible: una vigilancia puede avisar por varios canales. Los
sinks que necesitan credenciales las leen del entorno **en el momento del
envío** y **fallan cerrado** cuando falta la suya: un error de uso (código 2)
que nombra la variable, y nada se envía por otro canal ni en silencio.

| Sink | Variable(s) de entorno | Notas |
|---|---|---|
| `stdout` | — | una línea legible por aviso en la salida |
| `file` | `ALICANTE_WATCH_FILE` | ruta de un JSONL: un objeto JSON por aviso |
| `desktop` | — | notificador del SO (`notify-send`, `osascript` o `powershell`); si falta el binario, error claro |
| `smtp` | `ALICANTE_WATCH_SMTP_HOST`<br>`ALICANTE_WATCH_SMTP_PORT`<br>`ALICANTE_WATCH_SMTP_FROM`<br>`ALICANTE_WATCH_SMTP_TO`<br>`ALICANTE_WATCH_SMTP_USER`<br>`ALICANTE_WATCH_SMTP_PASS` | las seis variables son obligatorias; el asunto es el título y el cuerpo, título y URL |
| `telegram` | `ALICANTE_WATCH_TELEGRAM_TOKEN`<br>`ALICANTE_WATCH_TELEGRAM_CHAT` | Bot API: un mensaje por aviso (título + URL) |
| `ntfy` | `ALICANTE_WATCH_NTFY_TOPIC`<br>`ALICANTE_WATCH_NTFY_SERVER` (opcional, por defecto `https://ntfy.sh`)<br>`ALICANTE_WATCH_NTFY_TOKEN` (opcional) | el título viaja en la cabecera `Title`, el enlace en `Click` |
| `webhook` | `ALICANTE_WATCH_WEBHOOK_URL` | POST JSON genérico con el aviso |

Ejemplo con credenciales propias (nunca se guardan en el repositorio ni en la
config):

```sh
export ALICANTE_WATCH_NTFY_TOPIC=mi-tema-privado
export ALICANTE_WATCH_SMTP_HOST=smtp.example.invalid
export ALICANTE_WATCH_SMTP_PORT=587
export ALICANTE_WATCH_SMTP_FROM=yo@example.invalid
export ALICANTE_WATCH_SMTP_TO=yo@example.invalid
export ALICANTE_WATCH_SMTP_USER=yo
export ALICANTE_WATCH_SMTP_PASS='...'    # en el shell, nunca en un fichero del repo

alicante watch add --type job --subject 2025/34 --every 1h --sink ntfy --sink smtp
alicante watch run
```

## Contrato para agentes

```sh
alicante watch list --json        # sobre §6.1 con las vigilancias guardadas
alicante watch run --jsonl        # un sobre por línea, una ejecución por línea
# Los esquemas viven en schemas/watch.json (la vigilancia guardada),
# schemas/watch_event.json (el aviso de cada sink) y schemas/watch_run.json
# (la respuesta de `watch run`); `alicante schema watch` los sirve desde el binario.
```

Códigos de salida de la fila (`docs/ARRANQUE.md` §6.3): `0` éxito (mira
`meta.stale` y `meta.notice`), `2` uso o credencial de sink ausente, `4`
vigilancia inexistente, `5`/`6` fuente caída o sin red, `7` fuente con forma
inesperada.

## Verificación

```sh
make check        # gofmt, vet, staticcheck, govulncheck, tests, arquitectura, escáneres
make e2e          # el binario contra las capturas de testdata/, sin red
```

Las vigilancias se prueban solo con dobles locales (`httptest`, un binario de
notificación falso en el PATH y un servidor SMTP mínimo en `127.0.0.1`): ningún
test toca la red.

## Licencia y atribución

MIT (fichero `LICENSE`; titular «alicante-cli contributors»). Los datos que
sirve el CLI pertenecen a sus fuentes oficiales: Ayuntamiento de Alicante,
BOE, DOGV, PLACSP, BDNS, MITRAMS/NAP («Powered by MITRAMS»), GVA (aire) y el
Colegio de Farmacéuticos de Alicante (enlazado, no extraído), entre otras; la
fila de cada fuente, su licencia y su base legal están en `docs/legal.md`.
