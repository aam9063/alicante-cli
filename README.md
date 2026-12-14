# alicante-cli

El Ayuntamiento de Alicante desde la terminal: cita previa, trámites, edictos,
normativa, oposiciones, plenos, contratos, subvenciones, tributos y vida diaria,
normalizado a JSON estable y servido a personas y agentes. Lectura por defecto;
`--json` es el contrato.

> Documentación viva en `docs/ARRANQUE.md` (arranque, fuentes y backlog),
> `docs/feature-map.md` (dónde está cada funcionalidad) y `docs/legal.md`
> (base legal de cada fuente).

## Instalación y construcción

```sh
make build        # deja el binario en bin/alicante
```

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
| `council` | 6 h | sin asunto propio (la orden del día del próximo pleno) |
| `contracts` | 6 h | texto plano |
| `taxes` | 1 día | sin asunto (recordatorio local, sin red) |
| `ecopoint` | 1 día | texto plano · *fuente pendiente (DIA-01)* |
| `water` | 6 h | texto plano · *fuente pendiente (DIA-04)* |
| `service-online` | 7 días | una consulta por vigilancia: «matrícula» (depósito) o «portal» (objetos perdidos) |
| `housing-promo`, `housing-call`, `housing-renewal` | 1 día | texto / fecha de alta · *ola 5B* |
| `sports-window`, `sports-course`, `sports-grant` | 1 día | texto plano · *ola 5C* |
| `track`, `sports-school` | 6 h | texto / deporte-categoría · *ola 5C* |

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
# (la respuesta de `watch run`); `alicante schema` todavía es un stub. 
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
